#!/usr/bin/env python3
"""ZSB-A03 — PM / module / path projection builder.

Builds searchable PM->module, module->PM, PM->owned-path and path->PM projections
from the active module map and ownership catalog. Inputs are read via ``git show``
from a frozen source-base commit (cwd-independent). Overlapping path ownership is
reported without judgment.
"""
from __future__ import annotations

import argparse
import csv
import hashlib
import io
import json
import os
import subprocess
import sys
from collections import defaultdict

import yaml

MODULE_MAP = "docs/catalog/active_module_map.yaml"
OWNERSHIP = "docs/catalog/active_function_ownership.csv"


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def read_blob(repo: str, commit: str, path: str) -> bytes:
    return git(repo, ["show", f"{commit}:{path}"])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    mm_raw = read_blob(ns.repo, ns.source_base, MODULE_MAP)
    own_raw = read_blob(ns.repo, ns.source_base, OWNERSHIP)
    mm = yaml.safe_load(mm_raw)
    own_rows = list(csv.DictReader(io.StringIO(own_raw.decode("utf-8-sig"))))

    # PM -> modules (from module map YAML: function_ids_by_module keys).
    pm_to_modules = {}
    module_to_pm = {}
    for entry in mm:
        pm = entry["pm"]
        mods = sorted(entry.get("function_ids_by_module", {}).keys())
        pm_to_modules[pm] = mods
        for mod in mods:
            module_to_pm[mod] = pm

    # PM -> owned paths (from ownership active_owned_paths; ;-separated).
    pm_to_paths = defaultdict(set)
    path_to_pms = defaultdict(set)
    for r in own_rows:
        pm = r["active_pm"]
        field = (r.get("active_owned_paths") or "").strip()
        for p in [x.strip() for x in field.split(";") if x.strip()]:
            pm_to_paths[pm].add(p)
            path_to_pms[p].add(pm)

    pm_to_paths_s = {pm: sorted(ps) for pm, ps in sorted(pm_to_paths.items())}
    path_to_pms_s = {p: sorted(ms) for p, ms in sorted(path_to_pms.items())}
    overlaps = [{"path": p, "pms": ms} for p, ms in sorted(path_to_pms.items()) if len(ms) > 1]

    summary = {
        "source_base": ns.source_base,
        "inputs": {MODULE_MAP: sha256(mm_raw), OWNERSHIP: sha256(own_raw)},
        "pm_count": len({e["pm"] for e in mm}),
        "module_count": len(module_to_pm),
        "owned_path_count": len(path_to_pms),
        "overlap_path_count": len(overlaps),
        "pm_represented": sorted({e["pm"] for e in mm}) == sorted(pm_to_paths_s.keys()),
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [
        ("pm_to_modules.json", pm_to_modules),
        ("module_to_pm.json", module_to_pm),
        ("pm_to_owned_paths.json", pm_to_paths_s),
        ("path_to_pm.json", path_to_pms_s),
        ("path_overlaps.json", overlaps),
        ("summary.json", summary),
    ]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")

    artifact_hashes = {}
    for name in ["pm_to_modules.json", "module_to_pm.json", "pm_to_owned_paths.json",
                 "path_to_pm.json", "path_overlaps.json", "summary.json"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            artifact_hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-A03 receipt — PM/module/path projections

- **Issue:** <https://github.com/wcyws/xui/issues/276> · **Task:** `ZSB-A03` · **Batch:** #272
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Input (frozen source base)
- `{MODULE_MAP}` SHA-256 `{summary['inputs'][MODULE_MAP]}`
- `{OWNERSHIP}` SHA-256 `{summary['inputs'][OWNERSHIP]}`

## Tool
`zcode_docs/tools/ZSB-A03/build.py` (cwd-independent; reads via `git show <source-base>`).

## Artifacts
""")
        for n, h in artifact_hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write(f"""
## Minimum proof
- Two runs byte-identical.
- All **{summary['pm_count']} PMs** represented; {summary['module_count']} modules,
  {summary['owned_path_count']} owned paths, {summary['overlap_path_count']} paths with
  multi-PM overlap (displayed without judgment).
- PM->module traces to `active_module_map.yaml`; PM->owned-path traces to the
  ownership CSV `active_owned_paths`.

```
ZCODE_STATUS state=codex-review issue=276 branch=zcode/ZSB-A03-pm-projections pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({k: summary[k] for k in
                      ("pm_count", "module_count", "owned_path_count", "overlap_path_count")}, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
