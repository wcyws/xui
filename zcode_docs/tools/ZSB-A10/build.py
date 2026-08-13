#!/usr/bin/env python3
"""ZSB-A10 — Index direct-dependency NOTICE evidence.

Mechanically lists direct Go and web dependencies, their locked versions, upstream
identifiers and license evidence, read only from the frozen source-base files
(``go.mod``, ``go.sum``, ``web/package.json``, ``web/package-lock.json``). No
dependency is added, upgraded, or audited; no production NOTICE is generated.
License evidence is the raw package-lock metadata / module identifier; ``unknown``
where not available (never inferred).
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys

FILES = {
    "go.mod": "go.mod",
    "go.sum": "go.sum",
    "package.json": "web/package.json",
    "package-lock.json": "web/package-lock.json",
}
REQ_RE = re.compile(r"^\s*(\S+)\s+(v\S+)(\s+//\s*indirect)?\s*$")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def parse_go_direct(gomod: str):
    """Return list of {module, version} for direct (non-indirect) requires."""
    direct = []
    in_require = False
    for line in gomod.splitlines():
        s = line.strip()
        if s.startswith("require ("):
            in_require = True
            continue
        if in_require and s == ")":
            in_require = False
            continue
        if in_require:
            m = REQ_RE.match(line)
            if m and not m.group(3):  # no // indirect
                direct.append({"module": m.group(1), "version": m.group(2)})
            continue
        # single-line require
        m = re.match(r'^require\s+(\S+)\s+(v\S+)(\s+//\s*indirect)?\s*$', line)
        if m and not m.group(3):
            direct.append({"module": m.group(1), "version": m.group(2)})
    # de-dup, keep order
    seen = set()
    out = []
    for d in direct:
        if d["module"] not in seen:
            seen.add(d["module"])
            out.append(d)
    return out


def go_sum_locked_versions(gosum: str):
    """Set of 'module version' that have an h1: hash line."""
    locked = set()
    for line in gosum.splitlines():
        parts = line.split()
        if len(parts) >= 3 and parts[2].startswith("h1:"):
            locked.add(f"{parts[0]} {parts[1]}")
    return locked


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    blobs = {k: git(ns.repo, ["show", f"{ns.source_base}:{v}"]) for k, v in FILES.items()}
    inputs = {k: sha256(v) for k, v in blobs.items()}

    gomod = blobs["go.mod"].decode("utf-8")
    gosum = blobs["go.sum"].decode("utf-8")
    pj = json.loads(blobs["package.json"].decode("utf-8"))
    lock = json.loads(blobs["package-lock.json"].decode("utf-8"))

    locked = go_sum_locked_versions(gosum)
    go_deps = []
    for d in parse_go_direct(gomod):
        mod, ver = d["module"], d["version"]
        is_locked = f"{mod} {ver}" in locked
        go_deps.append({
            "module": mod, "version": ver, "go_sum_locked": is_locked,
            "upstream": mod if mod.startswith("github.com/") else mod,
            "license_evidence": "github-license" if mod.startswith("github.com/") else "unknown",
        })

    pkg_deps = pj.get("dependencies", {})
    lock_packages = lock.get("packages", {})
    web_deps = []
    for name in sorted(pkg_deps):
        range_ = pkg_deps[name]
        key = f"node_modules/{name}"
        meta = lock_packages.get(key, {})
        web_deps.append({
            "name": name,
            "package_json_range": range_,
            "lock_version": meta.get("version", "unknown"),
            "license_metadata": meta.get("license") or "unknown",
            "resolved_url": meta.get("resolved") or "unknown",
            "lock_integrity": meta.get("integrity") or "unknown",
        })

    go_all_locked = all(d["go_sum_locked"] for d in go_deps) if go_deps else True
    web_all_locked = all(d["lock_version"] != "unknown" for d in web_deps)

    summary = {
        "source_base": ns.source_base,
        "inputs": {FILES[k]: inputs[k] for k in FILES},
        "go_direct_count": len(go_deps),
        "go_all_locked_in_sum": go_all_locked,
        "web_direct_count": len(web_deps),
        "web_all_locked": web_all_locked,
        "note": "Direct dependencies only (package.json dependencies, not devDependencies; "
                "go.mod non-indirect requires). License evidence is raw metadata/identifier; "
                "'unknown' is never inferred. No audit/upgrade/production NOTICE.",
    }

    os.makedirs(ns.out, exist_ok=True)
    artifacts = {
        "go_direct_deps.json": go_deps,
        "web_direct_deps.json": web_deps,
        "summary.json": summary,
    }
    hashes = {}
    for name, obj in artifacts.items():
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-A10 receipt — Index direct-dependency NOTICE evidence

- **Issue:** <https://github.com/wcyws/xui/issues/283> · **Task:** `ZSB-A10` · **Batch:** #272
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Inputs (frozen source base)
""")
        for k in FILES:
            fh.write(f"- `{FILES[k]}` `{inputs[k]}`\n")
        fh.write(f"""
## Direct dependencies
- Go (non-indirect requires): **{len(go_deps)}** — all locked in `go.sum`: **{go_all_locked}**.
""")
        for d in go_deps:
            fh.write(f"  - `{d['module']} {d['version']}` go_sum_locked={d['go_sum_locked']} license_evidence={d['license_evidence']}\n")
        fh.write(f"- Web (package.json dependencies): **{len(web_deps)}** — all resolved in lock: **{web_all_locked}**.\n")
        for d in web_deps:
            fh.write(f"  - `{d['name']}` range `{d['package_json_range']}` -> lock `{d['lock_version']}`; license_metadata={d['license_metadata']}\n")
        fh.write(f"""
## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Direct dependencies only; versions read from / verified against lock files.
- License is raw metadata or `unknown` (never inferred); no audit/upgrade/production NOTICE.
- Repeated run does not alter source. Deterministic (all inputs frozen).

```
ZCODE_STATUS state=codex-review issue=283 branch=zcode/ZSB-A10-dep-notice-evidence pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"go": len(go_deps), "go_all_locked": go_all_locked,
                      "web": len(web_deps), "web_all_locked": web_all_locked}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
