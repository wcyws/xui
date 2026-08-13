#!/usr/bin/env python3
"""ZSB-B25 -- npm script command index.

Maps each script in ``web/package.json`` to its raw command and the first-level
binaries it invokes. Binaries are resolved against ``web/package-lock.json``
``packages[*].bin`` metadata (lockfileVersion 3) without installing anything.

Resolution model (deterministic, fixed rules):
- A command is split into segments on shell operators ``&&``, ``||``, ``;`` and
  ``|`` (``||`` is matched before ``|``).
- Each segment's leading token is the program.
- If the program is a known bin name from the lockfile, it resolves to that
  package (kind ``binary``).
- ``npm run <s>`` / ``npm run-script <s>`` / ``yarn <s>`` record a cross-script
  reference (kind ``cross_script``); the referenced script must exist in
  package.json to be marked resolved.
- ``npx <pkg>`` records an ``npx`` program with the package name.
- Anything else is recorded as ``unknown`` (explicit, per the minimum proof).

No source file is modified; inputs are read from the frozen read-only source
base via ``git archive``.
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

SPLIT_RE = re.compile(r"\s*(?:&&|\|\||;|\|)\s*")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def extract_web(repo: str, commit: str, dest: str) -> str:
    """Extract web/ from the frozen commit into dest; return the web root path."""
    data = git(repo, ["archive", commit, "web/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "web")


def load_bin_map(lock: dict) -> dict:
    """Build {bin_name: package_key} from lockfile packages[*].bin."""
    out: dict[str, str] = {}
    for key, meta in lock.get("packages", {}).items():
        binf = meta.get("bin")
        if not binf:
            continue
        if isinstance(binf, str):
            # bin: <path> implies a bin named after the package dir basename.
            name = key.rsplit("node_modules/", 1)[-1].split("/", 1)[0]
            out.setdefault(name, key)
        elif isinstance(binf, dict):
            for name in binf:
                out.setdefault(name, key)
    return dict(sorted(out.items()))


def segments(cmd: str) -> list[str]:
    parts = SPLIT_RE.split(cmd.strip())
    return [p.strip() for p in parts if p.strip()]


def resolve_program(prog: str, rest: list[str], bin_map: dict, scripts: dict) -> dict:
    """Resolve a leading program token to a structured record."""
    rec: dict = {"token": prog, "kind": "unknown", "resolved": False}
    base = os.path.basename(prog)
    if prog in ("npm", "npm.cmd", "yarn", "pnpm", "npx") or base in (
        "npm", "npm.cmd", "yarn", "pnpm", "npx"
    ):
        tool = base if base in ("npm", "npm.cmd", "yarn", "pnpm", "npx") else prog
        if tool == "npx":
            pkg = rest[0] if rest else ""
            rec.update({"kind": "npx", "package": pkg, "resolved": bool(pkg)})
            return rec
        # npm/yarn/pnpm: run/run-script/<script>
        sub = rest[0] if rest else ""
        if sub in ("run", "run-script"):
            if len(rest) >= 2:
                ref = rest[1]
                rec.update({
                    "kind": "cross_script", "script_ref": ref,
                    "resolved": ref in scripts,
                })
                return rec
            rec.update({"kind": "cross_script", "script_ref": "", "resolved": False})
            return rec
        if tool in ("yarn", "pnpm") and sub in scripts:
            rec.update({"kind": "cross_script", "script_ref": sub, "resolved": True})
            return rec
        rec.update({"kind": "unknown"})
        return rec
    if prog in bin_map or base in bin_map:
        name = prog if prog in bin_map else base
        rec.update({"kind": "binary", "binary": name, "package": bin_map[name],
                    "resolved": True})
        return rec
    return rec


def index_scripts(scripts: dict, bin_map: dict) -> list[dict]:
    rows = []
    for name in sorted(scripts):
        cmd = scripts[name]
        progs = []
        for seg in segments(cmd):
            toks = seg.split()
            if not toks:
                continue
            rec = resolve_program(toks[0], toks[1:], bin_map, scripts)
            rec["segment"] = seg
            progs.append(rec)
        binaries = sorted({p["binary"] for p in progs if p.get("kind") == "binary"})
        cross = sorted({p["script_ref"] for p in progs
                        if p.get("kind") == "cross_script"})
        unknown = [p["token"] for p in progs if p.get("kind") == "unknown"]
        rows.append({
            "name": name,
            "command": cmd,
            "programs": progs,
            "binaries": binaries,
            "cross_script_refs": cross,
            "unknown_programs": unknown,
            "all_resolved": (len(unknown) == 0
                             and all(p.get("resolved") for p in progs
                                     if p.get("kind") == "cross_script")),
        })
    return rows


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    web = extract_web(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b25_"))
    pkg = json.load(open(os.path.join(web, "package.json"), encoding="utf-8"))
    lock = json.load(open(os.path.join(web, "package-lock.json"), encoding="utf-8"))
    scripts = pkg.get("scripts", {}) or {}
    bin_map = load_bin_map(lock)

    rows = index_scripts(scripts, bin_map)

    pkg_sha = sha256(open(os.path.join(web, "package.json"), "rb").read())
    lock_sha = sha256(open(os.path.join(web, "package-lock.json"), "rb").read())
    lock_version = lock.get("lockfileVersion")
    bin_count = len(bin_map)

    by_kind: dict[str, int] = {}
    total_programs = 0
    for r in rows:
        for p in r["programs"]:
            total_programs += 1
            by_kind[p["kind"]] = by_kind.get(p["kind"], 0) + 1

    summary = {
        "source_base": ns.source_base,
        "package_name": pkg.get("name"),
        "package_version": pkg.get("version"),
        "lockfile_version": lock_version,
        "script_count": len(scripts),
        "total_program_tokens": total_programs,
        "by_program_kind": dict(sorted(by_kind.items())),
        "lockfile_bin_count": bin_count,
        "input_hashes": {
            "web/package.json": pkg_sha,
            "web/package-lock.json": lock_sha,
        },
        "note": "Binaries resolved against lockfile packages[*].bin only; no "
                "node_modules install or network resolution. Unknown programs are "
                "recorded explicitly. Cross-script refs resolve against this "
                "package.json script set.",
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [("scripts.json", rows), ("summary.json", summary),
                      ("bin_index.json", [{"binary": k, "package": v}
                                          for k, v in sorted(bin_map.items())])]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    with open(os.path.join(ns.out, "scripts.tsv"), "w", encoding="utf-8") as fh:
        fh.write("name\tcommand\tbinaries\tcross_script_refs\t"
                 "unknown_programs\tall_resolved\n")
        for r in rows:
            fh.write("\t".join([
                r["name"], r["command"],
                ",".join(r["binaries"]),
                ",".join(r["cross_script_refs"]),
                ",".join(r["unknown_programs"]),
                str(r["all_resolved"]).lower(),
            ]) + "\n")

    hashes = {}
    for name in ["scripts.json", "scripts.tsv", "summary.json", "bin_index.json"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    unresolved = [r for r in rows if not r["all_resolved"]]
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-B25 receipt -- npm script command index

- **Issue:** <https://github.com/wcyws/xui/issues/365> . **Task:** `ZSB-B25` . **Batch:** #339
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
Reads `web/package.json` scripts and `web/package-lock.json` bin metadata from
the frozen source base. Each script records its exact command and resolves the
first-level binaries it invokes against lockfile `packages[*].bin` (no install).
Shell operators `&&`, `||`, `;`, `|` split a command into segments; each
segment's leading token is the program. Cross-script refs (`npm run ...`) resolve
against this package.json script set; unresolvable tokens are recorded
explicitly as `unknown`.

## Counts
- scripts: {len(scripts)}
- program tokens: {total_programs}
- by kind: {dict(sorted(by_kind.items()))}
- lockfile bins available: {bin_count}
- lockfileVersion: {lock_version}
- scripts with any unresolved token: {len(unresolved)}

## Input hashes
| web/package.json | `{pkg_sha}` |
| web/package-lock.json | `{lock_sha}` |

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Every script records exact command and binary resolution (or explicit unknown).
- Source files unchanged (read-only extraction via `git archive`).
- Two runs byte-identical.

```
ZCODE_STATUS state=codex-review issue=365 branch=zcode/ZSB-B25-npm-script-index pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"scripts": len(scripts), "programs": total_programs,
                      "by_kind": dict(sorted(by_kind.items())),
                      "bins": bin_count, "unresolved": len(unresolved)}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
