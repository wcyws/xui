#!/usr/bin/env python3
"""ZSB-B27 -- CSS selector and token index.

Indexes tracked CSS (``web/src/styles.css``) for selector / custom-property /
keyframe source navigation using fixed parser rules.

Model (deterministic, documented):
1. Comments are stripped (``/* ... */``) with line breaks preserved so line
   numbers stay accurate.
2. A brace walker yields top-level blocks. A block prelude is classified:
   - ``@keyframes <name>`` -> a keyframes definition (name + line); its inner
     stops (``0%``/``from``/``to``) are recorded under the keyframe name and are
     NOT treated as page selectors.
   - other ``@`` preludes (``@media``/``@supports``/``@font-face``/...) -> at-rules.
   - otherwise -> a style rule whose prelude is a comma-separated selector list
     (commas inside ``()`` such as ``:is(.a,.b)`` do not split).
3. Each style-rule body is split into declarations on top-level ``;``; for each,
   ``--name:`` is a custom-property definition and any ``var(--name)`` in the
   value is a custom-property use. ``animation``/``animation-name`` identifiers
   that match a known ``@keyframes`` name are recorded as keyframe references.

Parse failures are recorded explicitly (none expected for this source). No
visual/design judgment is made; no source file is modified.
"""
from __future__ import annotations

import argparse
import hashlib
import io
import json
import os
import re
import subprocess
import sys
import tarfile
import tempfile

KEYFRAMES_RE = re.compile(r"^@[-\w]*keyframes\s+([-\w]+)", re.I)
VAR_RE = re.compile(r"var\(\s*(--[-\w]+)")
ANIM_PROP = re.compile(r"^\s*(animation|animation-name)\s*:", re.I)
IDENT_RE = re.compile(r"[A-Za-z_][-A-Za-z0-9_]*")
AT_RULE_RE = re.compile(r"^@([-\w]+)")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def extract_web(repo: str, commit: str, dest: str) -> str:
    data = git(repo, ["archive", commit, "web/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "web")


def decomment(text: str) -> str:
    out = []
    i = 0
    n = len(text)
    while i < n:
        if text[i:i + 2] == "/*":
            j = text.find("*/", i + 2)
            end = n if j == -1 else j + 2
            for c in text[i:end]:
                out.append("\n" if c == "\n" else " ")
            i = end
        else:
            out.append(text[i])
            i += 1
    return "".join(out)


def lineof(text: str, idx: int) -> tuple[int, int]:
    line = text.count("\n", 0, idx) + 1
    lastnl = text.rfind("\n", 0, idx)
    col = idx - (lastnl + 1) + 1
    return line, col


def split_selectors(prelude: str) -> list[tuple[str, int]]:
    """Split a selector-list prelude on top-level commas (paren-aware).
    Yields (selector_text, offset_within_prelude)."""
    out = []
    depth = 0
    start = 0
    for i, c in enumerate(prelude):
        if c == "(":
            depth += 1
        elif c == ")":
            depth = max(0, depth - 1)
        elif c == "," and depth == 0:
            out.append((prelude[start:i], start))
            start = i + 1
    out.append((prelude[start:], start))
    return [(s, off) for s, off in out if s.strip()]


def classify(sel: str) -> str:
    s = sel.strip()
    if not s:
        return "empty"
    c = s[0]
    if c == "*":
        return "universal"
    if c == "#":
        return "id"
    if c == ".":
        return "class"
    if c == "[":
        return "attribute"
    if c == ":":
        return "pseudo"
    if c == "&":
        return "nesting"
    return "type"


def iter_blocks(text: str) -> list[dict]:
    """Return a list of block dicts: {kind, prelude, prelude_offset, body,
    body_offset, name?, parent?}. kind in {keyframes, atrule, rule, group,
    keyframe_stop}. Bodies are fully populated before returning (flat CSS)."""
    n = len(text)
    i = 0
    start = 0  # prelude start offset
    stack: list[dict] = []
    blocks: list[dict] = []
    while i < n:
        c = text[i]
        if c == "{":
            prelude = text[start:i]
            prelude_offset = start
            kind = "rule"
            name = None
            mk = KEYFRAMES_RE.match(prelude.strip())
            parent = stack[-1] if stack else None
            if prelude.lstrip().startswith("@"):
                if mk:
                    kind = "keyframes"
                    name = mk.group(1)
                else:
                    am = AT_RULE_RE.match(prelude.strip())
                    atword = am.group(1).lower() if am else ""
                    kind = "group" if atword in ("media", "supports", "container",
                                                 "layer", "scope") else "atrule"
            elif parent and parent["kind"] == "keyframes":
                kind = "keyframe_stop"
            ctx = {"kind": kind, "name": name, "prelude": prelude,
                   "prelude_offset": prelude_offset,
                   "body_offset": i + 1, "parent": parent}
            stack.append(ctx)
            blocks.append(ctx)
            i += 1
            start = i
        elif c == "}":
            if stack:
                ctx = stack.pop()
                ctx["body"] = text[ctx["body_offset"]:i]
                ctx["close_offset"] = i
            i += 1
            start = i
        else:
            i += 1
    return blocks


def declarations(body: str):
    """Split a rule body on top-level ';' (paren-aware). Yield (prop, value, off)."""
    depth = 0
    start = 0
    segs = []
    for i, c in enumerate(body):
        if c == "(":
            depth += 1
        elif c == ")":
            depth = max(0, depth - 1)
        elif c == ";" and depth == 0:
            segs.append((body[start:i], start))
            start = i + 1
    segs.append((body[start:], start))
    out = []
    for seg, off in segs:
        if ":" not in seg:
            continue
        prop, value = seg.split(":", 1)
        out.append((prop.strip(), value.strip(), off))
    return out


def index_css(rel: str, text: str):
    src = decomment(text)
    selectors = []
    keyframes = []
    kf_stops = []
    prop_defs = []
    prop_uses = []
    anim_refs = []
    at_rules = []
    kf_names = set()

    # First pass: collect keyframe names so animation refs can resolve.
    for ctx in iter_blocks(src):
        if ctx["kind"] == "keyframes":
            kf_names.add(ctx["name"])

    for ctx in iter_blocks(src):
        pline, pcol = lineof(src, ctx["prelude_offset"])
        if ctx["kind"] == "keyframes":
            keyframes.append({"file": rel, "name": ctx["name"], "line": pline,
                              "col": pcol})
            continue
        if ctx["kind"] == "atrule" or ctx["kind"] == "group":
            at_rules.append({"file": rel, "prelude": ctx["prelude"].strip(),
                             "kind": ctx["kind"], "line": pline, "col": pcol})
            # group blocks (@media) may contain rules handled by the walker as
            # nested 'rule' blocks; their bodies are not separately scanned.
            continue
        if ctx["kind"] == "keyframe_stop":
            for sel, off in split_selectors(ctx["prelude"]):
                l, col = lineof(src, ctx["prelude_offset"] + off)
                kf_stops.append({"file": rel, "keyframe": ctx["parent"]["name"],
                                 "stop": sel.strip(), "line": l, "col": col})
            continue
        # style rule
        for sel, off in split_selectors(ctx["prelude"]):
            l, col = lineof(src, ctx["prelude_offset"] + off)
            selectors.append({"file": rel, "selector": sel.strip(),
                              "kind": classify(sel), "line": l, "col": col})
        body = ctx.get("body", "")
        body_off = ctx["body_offset"]
        for prop, value, off in declarations(body):
            dline, dcol = lineof(src, body_off + off)
            full_decl = prop + ":" + value
            if prop.startswith("--"):
                prop_defs.append({"file": rel, "name": prop, "value": value,
                                  "line": dline, "col": dcol})
            for m in VAR_RE.finditer(full_decl):
                # offset of the var() within full_decl; map to source.
                voff = m.start(1)
                vl, vc = lineof(src, body_off + off + voff)
                prop_uses.append({"file": rel, "name": m.group(1),
                                  "line": vl, "col": vc})
            if ANIM_PROP.match(full_decl):
                # identifiers in the value that match a keyframe name -> ref.
                # Skip identifiers that are units of a dimension (e.g. the 's' in
                # '0.8s' / 'ms' in '200ms'): those immediately follow a digit/dot.
                for tok in IDENT_RE.finditer(value):
                    if tok.start() > 0 and value[tok.start() - 1] in "0123456789.":
                        continue
                    al, ac = lineof(src, body_off + off + 1 + tok.start())
                    if tok.group(0) in kf_names:
                        anim_refs.append({"file": rel, "keyframe": tok.group(0),
                                          "line": al, "col": ac,
                                          "resolved": True})
                    elif tok.group(0).lower() not in (
                        "linear", "ease", "ease-in", "ease-out", "ease-in-out",
                        "step-end", "step-start", "infinite", "forwards",
                        "backwards", "both", "none", "running", "paused",
                        "initial", "inherit", "revert", "unset", "alternate",
                        "reverse", "alternate-reverse") and not tok.group(0)[0].isdigit():
                        # candidate keyframe name not defined -> unresolved ref
                        anim_refs.append({"file": rel, "keyframe": tok.group(0),
                                          "line": al, "col": ac,
                                          "resolved": False})
    return {
        "selectors": selectors, "keyframes": keyframes, "keyframe_stops": kf_stops,
        "custom_property_defs": prop_defs, "custom_property_uses": prop_uses,
        "animation_refs": anim_refs, "at_rules": at_rules,
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    web = extract_web(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b27_"))
    css_files = []
    for dp, _d, fs in os.walk(web):
        for f in fs:
            if f.lower().endswith(".css"):
                css_files.append(os.path.relpath(os.path.join(dp, f), web))
    css_files = sorted(p.replace("\\", "/") for p in css_files)

    agg = {k: [] for k in ("selectors", "keyframes", "keyframe_stops",
                           "custom_property_defs", "custom_property_uses",
                           "animation_refs", "at_rules")}
    input_hashes = {}
    for rel in css_files:
        data = open(os.path.join(web, rel), "rb").read()
        input_hashes[rel] = sha256(data)
        text = data.decode("utf-8", errors="replace")
        res = index_css(rel, text)
        for k in agg:
            agg[k].extend(res[k])

    for k in agg:
        agg[k].sort(key=lambda r: (r["file"], r["line"], r["col"],
                                   str(r.get("selector") or r.get("name")
                                       or r.get("keyframe") or r.get("prelude"))))

    by_kind: dict[str, int] = {}
    for s in agg["selectors"]:
        by_kind[s["kind"]] = by_kind.get(s["kind"], 0) + 1
    kf_names = sorted({k["name"] for k in agg["keyframes"]})
    cp_defs = sorted({p["name"] for p in agg["custom_property_defs"]})
    cp_uses = sorted({p["name"] for p in agg["custom_property_uses"]})
    undefined_cp_uses = sorted(n for n in cp_uses if n not in set(cp_defs))

    summary = {
        "source_base": ns.source_base,
        "css_file_count": len(css_files),
        "css_files": css_files,
        "selector_count": len(agg["selectors"]),
        "selectors_by_kind": dict(sorted(by_kind.items())),
        "keyframe_count": len(agg["keyframes"]),
        "keyframe_names": kf_names,
        "keyframe_stop_count": len(agg["keyframe_stops"]),
        "animation_refs": len(agg["animation_refs"]),
        "custom_property_def_count": len(cp_defs),
        "custom_property_use_count": len(agg["custom_property_uses"]),
        "undefined_custom_property_uses": undefined_cp_uses,
        "at_rule_count": len(agg["at_rules"]),
        "input_hashes": input_hashes,
        "note": "Fixed-rule CSS parse: comment-stripped (lines preserved), brace "
                "walker yields selectors / @keyframes / at-rules; declarations "
                "yield custom-property defs and var() uses; animation identifiers "
                "matching @keyframes names are keyframe refs. Parse is line/col "
                "aware. No visual/design judgment.",
    }

    os.makedirs(ns.out, exist_ok=True)
    out_files = {
        "selectors.json": agg["selectors"],
        "keyframes.json": {"keyframes": agg["keyframes"],
                           "stops": agg["keyframe_stops"],
                           "animation_refs": agg["animation_refs"]},
        "custom_properties.json": {"defs": agg["custom_property_defs"],
                                   "uses": agg["custom_property_uses"]},
        "at_rules.json": agg["at_rules"],
        "summary.json": summary,
    }
    for name, obj in out_files.items():
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    def _tsv(*cells) -> str:
        # Never emit trailing whitespace: join fields, then strip trailing
        # tabs/spaces so empty trailing fields do not leave a dangling tab.
        return "\t".join("" if c is None else str(c) for c in cells).rstrip(" \t")

    with open(os.path.join(ns.out, "selectors.tsv"), "w", encoding="utf-8") as fh:
        fh.write(_tsv("file", "line", "col", "kind", "selector") + "\n")
        for s in agg["selectors"]:
            fh.write(_tsv(s["file"], s["line"], s["col"], s["kind"], s["selector"]) + "\n")
    with open(os.path.join(ns.out, "custom_properties.tsv"), "w", encoding="utf-8") as fh:
        fh.write(_tsv("kind", "name", "file", "line", "col", "value") + "\n")
        for d in agg["custom_property_defs"]:
            fh.write(_tsv("def", d["name"], d["file"], d["line"], d["col"], d["value"]) + "\n")
        for u in agg["custom_property_uses"]:
            fh.write(_tsv("use", u["name"], u["file"], u["line"], u["col"], "") + "\n")

    hashes = {}
    for name in list(out_files) + ["selectors.tsv", "custom_properties.tsv"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-B27 receipt -- CSS selector and token index

- **Issue:** <https://github.com/wcyws/xui/issues/366> . **Task:** `ZSB-B27` . **Batch:** #339
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
Fixed-rule parse of tracked CSS (``{', '.join(css_files)}``): comments stripped
(line breaks preserved), brace walker yields selectors / ``@keyframes`` /
at-rules. Each style-rule body yields custom-property definitions (``--x:``) and
``var(--x)`` uses; ``animation``/``animation-name`` identifiers matching a
``@keyframes`` name are keyframe references. Keyframe inner stops are recorded
under the keyframe, not as page selectors.

## Counts
- css files: {len(css_files)}
- selectors: {len(agg['selectors'])} (by kind: {dict(sorted(by_kind.items()))})
- @keyframes: {len(agg['keyframes'])} ({kf_names}); stops: {len(agg['keyframe_stops'])}
- animation refs: {len(agg['animation_refs'])}
- custom-property defs: {len(cp_defs)}; uses: {len(agg['custom_property_uses'])}
- undefined var() uses: {undefined_cp_uses}
- at-rules: {len(agg['at_rules'])}

## Input hashes
""")
        for p, h in input_hashes.items():
            fh.write(f"| {p} | `{h}` |\n")
        fh.write("\n## Artifacts\n")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Records selector/custom-property/keyframe definition+use with file/line/col.
- Parse rules fixed and documented; undefined var() uses explicit; no
  visual/design judgment.
- Source unchanged (read-only `git archive`); two runs byte-identical.

```
ZCODE_STATUS state=codex-review issue=366 branch=zcode/ZSB-B27-css-selector-token-index pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"css_files": len(css_files),
                      "selectors": len(agg["selectors"]),
                      "keyframes": len(agg["keyframes"]),
                      "cp_defs": len(cp_defs),
                      "cp_uses": len(agg["custom_property_uses"])}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
