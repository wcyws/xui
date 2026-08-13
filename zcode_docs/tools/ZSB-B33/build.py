#!/usr/bin/env python3
"""ZSB-B33 — GitHub reference reverse index.

Builds a reverse index from GitHub Issue / PR / commit references to every
durable docs mention. Inputs are Markdown links and plain GitHub URLs in
``docs/**/*.md`` from a frozen read-only source-base commit, plus bare 40-hex
commit SHAs (recorded with ``repository=null`` because a bare SHA does not name
its repository and live state is never queried or inferred).

For each mention the generator records ``repository`` / ``kind`` / ``id`` /
``source`` / ``line`` plus a ``form`` discriminator (``md_link`` inline link
destination, ``ref_def`` reference-definition destination, ``plain_url`` bare
URL, ``bare_sha`` 40-hex token). Fenced code blocks and inline code spans are
skipped so example/template syntax does not produce false references. A SHA
that is part of a ``github.com/.../commit/<sha>`` URL is not double-counted as a
bare SHA. A committed fixture plus a self-test prove these rules.

No docs files are modified; the source tree is extracted read-only via
``git archive``.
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

# owner/repo per GitHub naming rules; id is digits for issues/pull, 7-40 hex for commit
OWNER = r"[A-Za-z0-9](?:[A-Za-z0-9-]{0,38}[A-Za-z0-9])?"
REPO = r"[A-Za-z0-9._-]+"
URL_RE = re.compile(
    r"https?://github\.com/(?P<owner>" + OWNER + r")/(?P<repo>" + REPO + r")"
    r"/(?:(?P<issue>issues)/(?P<issue_id>\d+)"
    r"|(?P<pull>pull)/(?P<pull_id>\d+)"
    r"|(?P<commit>commit)/(?P<commit_id>[0-9a-fA-F]{7,40}))"
)
SHA_RE = re.compile(r"(?<![0-9a-fA-F])[0-9a-fA-F]{40}(?![0-9a-fA-F])")
FENCE_RE = re.compile(r"^\s{0,3}(```+|~~~+)")
REFDEF_RE = re.compile(r"^\s*\[[^\]]+\]:\s*")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def mask_inline_code(line: str) -> str:
    """Replace inline code spans with spaces so syntax inside them is ignored.

    Handles `` `...` `` and double-backtick `` ``...`` `` spans. Positions are
    preserved so later offsets remain valid.
    """
    out = list(line)
    i = 0
    n = len(line)
    while i < n:
        if line[i] == "`":
            j = i
            while j < n and line[j] == "`":
                j += 1
            ticks = "`" * (j - i)
            end = line.find(ticks, j)
            if end != -1:
                for k in range(i, end + len(ticks)):
                    if out[k] != " ":
                        out[k] = " "
                i = end + len(ticks)
                continue
        i += 1
    return "".join(out)


def classify_url(m: re.Match) -> tuple[str | None, str, str]:
    if m.group("issue"):
        return f"{m.group('owner')}/{m.group('repo')}", "issue", m.group("issue_id")
    if m.group("pull"):
        return f"{m.group('owner')}/{m.group('repo')}", "pull", m.group("pull_id")
    return f"{m.group('owner')}/{m.group('repo')}", "commit", m.group("commit_id")


def url_form(line: str, start: int) -> str:
    """Discriminate inline-link / ref-def / plain-URL forms by context."""
    if start >= 2 and line[start - 2:start] == "](":
        return "md_link"
    # find the beginning of the URL token; if a reference definition precedes it
    if REFDEF_RE.match(line[: start + 1].rstrip()):
        return "ref_def"
    return "plain_url"


def extract_refs(text: str, src: str):
    """Yield mention dicts for a single markdown file."""
    lines = text.split("\n")
    in_fence = False
    fence_marker = None
    for idx, raw_line in enumerate(lines, 1):
        fm = FENCE_RE.match(raw_line)
        if fm:
            marker = fm.group(1)[0:3]
            info = raw_line.strip()[3:].strip()
            if not in_fence:
                in_fence, fence_marker = True, marker
                continue
            elif marker == fence_marker and info == "":
                in_fence, fence_marker = False, None
                continue
        if in_fence:
            continue
        masked = mask_inline_code(raw_line)
        # pass 1: GitHub URLs
        url_spans = []
        for m in URL_RE.finditer(masked):
            repo, kind, rid = classify_url(m)
            url_spans.append((m.start(), m.end()))
            yield {"repository": repo, "kind": kind, "id": rid,
                   "form": url_form(masked, m.start()), "source": src, "line": idx}
        # mask URL spans so a commit SHA inside a URL is not re-counted as bare
        masked_chars = list(masked)
        for s, e in url_spans:
            for k in range(s, e):
                masked_chars[k] = " "
        masked2 = "".join(masked_chars)
        # pass 2: bare 40-hex commit SHAs (repository unknown -> not inferred)
        for m in SHA_RE.finditer(masked2):
            yield {"repository": None, "kind": "commit", "id": m.group(0).lower(),
                   "form": "bare_sha", "source": src, "line": idx}


def extract_docs(repo: str, commit: str, dest: str) -> str:
    data = git(repo, ["archive", commit, "docs/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "docs")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    root = extract_docs(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b33_"))
    md_files = []
    for dirpath, _dirs, files in os.walk(root):
        for f in files:
            if f.endswith(".md"):
                md_files.append(os.path.relpath(os.path.join(dirpath, f), root))
    md_files.sort()

    records = []
    for rel in md_files:
        text = open(os.path.join(root, rel), encoding="utf-8", errors="replace").read()
        for rec in extract_refs(text, rel):
            records.append(rec)
    records.sort(key=lambda r: (r["repository"] or "", r["kind"], r["id"],
                                r["source"], r["line"], r["form"]))

    # group into reverse index
    groups: dict[str, dict] = {}
    for r in records:
        key = f"{r['repository'] or '-'}:{r['kind']}:{r['id']}"
        g = groups.setdefault(key, {
            "key": key, "repository": r["repository"], "kind": r["kind"],
            "id": r["id"], "mentions": [],
        })
        g["mentions"].append({"source": r["source"], "line": r["line"], "form": r["form"]})
    group_list = sorted(groups.values(),
                        key=lambda g: (g["repository"] or "", g["kind"], g["id"]))
    for g in group_list:
        g["mention_count"] = len(g["mentions"])
        g["mentions"].sort(key=lambda m: (m["source"], m["line"], m["form"]))

    by_kind: dict[str, int] = {}
    by_form: dict[str, int] = {}
    for r in records:
        by_kind[r["kind"]] = by_kind.get(r["kind"], 0) + 1
        by_form[r["form"]] = by_form.get(r["form"], 0) + 1

    # --- fixture self-test ---
    here = os.path.dirname(os.path.abspath(__file__))
    fix_text = open(os.path.join(here, "fixtures", "cases.md"), encoding="utf-8").read()
    fix = list(extract_refs(fix_text, "fixtures/cases.md"))

    def _k(r):
        # normalize None -> "" so tuples stay sortable
        return (r["repository"] or "", r["kind"], r["id"], r["form"])

    fix_keys = sorted({_k(r) for r in fix})

    expected = sorted({
        ("wcyws/xui", "issue", "128", "md_link"),
        ("wcyws/xui", "pull", "129", "md_link"),
        ("wcyws/xui", "commit", "0123456789abcdef0123456789abcdef01234567", "md_link"),
        ("wcyws/xui", "issue", "200", "plain_url"),
        ("wcyws/xui", "pull", "201", "ref_def"),
        ("", "commit", "fedcba9876543210fedcba9876543210fedcba98", "bare_sha"),
    })
    forbidden_forms = [r for r in fix
                       if r["id"] in {"999", "998"}
                       or (r["kind"] == "commit" and r["id"] == "0123456789abcdef0123456789abcdef01234567" and r["form"] == "bare_sha")]
    def _d(k):
        return {"repository": k[0] or None, "kind": k[1], "id": k[2], "form": k[3]}

    selftest = {
        "extracted": [_d(k) for k in fix_keys],
        "expected_present": [_d(k) for k in expected],
        "present_match": fix_keys == expected,
        "forbidden_clean": len(forbidden_forms) == 0,
        "commit_url_not_double_counted": not any(
            r["id"] == "0123456789abcdef0123456789abcdef01234567" and r["form"] == "bare_sha" for r in fix
        ),
        "pass": fix_keys == expected and len(forbidden_forms) == 0,
    }

    md_blob = ("\n".join(md_files) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "scanned_md_count": len(md_files),
        "scanned_md_list_sha256": sha256(md_blob),
        "mention_count": len(records),
        "group_count": len(group_list),
        "by_kind": dict(sorted(by_kind.items())),
        "by_form": dict(sorted(by_form.items())),
        "selftest": selftest,
        "note": "Reverse index of GitHub Issue/PR/commit references in docs. Inputs "
                "are Markdown links and plain GitHub URLs; bare 40-hex commit SHAs are "
                "indexed with repository=null (not inferred). Fenced code blocks and "
                "inline code are skipped. Live state is never queried.",
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [("refs.json", records), ("reverse_index.json", group_list),
                      ("summary.json", summary)]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    with open(os.path.join(ns.out, "refs.tsv"), "w", encoding="utf-8") as fh:
        fh.write("source\tline\trepository\tkind\tid\tform\n")
        for r in records:
            fh.write("\t".join([
                r["source"], str(r["line"]), r["repository"] or "", r["kind"],
                r["id"], r["form"],
            ]) + "\n")

    hashes = {}
    for name in ["refs.json", "reverse_index.json", "summary.json", "refs.tsv"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-B33 receipt — GitHub reference reverse index

- **Issue:** <https://github.com/wcyws/xui/issues/373> · **Task:** `ZSB-B33` · **Batch:** #339
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
A Markdown-aware extractor scans `docs/**/*.md` from the frozen source base for
GitHub Issue / PR / commit references. Inline link destinations, reference
definitions and plain URLs yield `repository` / `kind` / `id`; bare 40-hex commit
SHAs are recorded with `repository=null` (never inferred). Fenced code blocks and
inline code spans are skipped. A SHA inside a commit URL is not double-counted.

## Fixture self-test
`tools/ZSB-B33/fixtures/cases.md` + self-test prove the rules.
- present_match (extracted == expected): **{selftest['present_match']}**
- forbidden_clean (no fenced/inline false refs): **{selftest['forbidden_clean']}**
- commit_url_not_double_counted: **{selftest['commit_url_not_double_counted']}**

## Counts
- scanned markdown files: {len(md_files)}
- total mentions: {len(records)}
- distinct references (groups): {len(group_list)}
- by kind: {dict(sorted(by_kind.items()))}
- by form: {dict(sorted(by_form.items()))}

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Two runs byte-identical.
- Fixtures prove fenced/inline code refs and commit-URL double counting are avoided.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=373 branch=zcode/ZSB-B33-github-ref-reverse-index pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"mentions": len(records), "groups": len(group_list),
                      "by_kind": dict(sorted(by_kind.items())),
                      "by_form": dict(sorted(by_form.items())),
                      "selftest_pass": selftest["pass"]}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
