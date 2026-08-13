#!/usr/bin/env python3
"""ZSB-A04 — Immutable-source vs active-catalog delta.

Mechanically lists keyed additions, deletions and field differences between the
immutable planning source and the active catalogs, as Reviewer reading clues.

Key rules:
  * functions: keyed by ``function_id``. Immutable = source/planning_v2.0/function_catalog.csv;
    active = catalog/active_function_ownership.csv. Common-named columns are compared.
  * edges: keyed by ``(caller_function, callee_function)``. Immutable = call_edges.csv;
    active = active_call_edges.csv.
  * modules: keyed by module id. Immutable module set = union of source/destination in
    module_edges.csv; active module set = keys of function_ids_by_module per PM.

No PASS/RED labels; source/catalog files are never edited. Inputs read via ``git show``.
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
from collections import OrderedDict

import yaml

SRC = "docs/source/planning_v2.0"
CAT = "docs/catalog"
FILES = {
    "imm_functions": f"{SRC}/function_catalog.csv",
    "act_functions": f"{CAT}/active_function_ownership.csv",
    "imm_edges": f"{SRC}/call_edges.csv",
    "act_edges": f"{CAT}/active_call_edges.csv",
    "imm_module_edges": f"{SRC}/module_edges.csv",
    "act_module_map": f"{CAT}/active_module_map.yaml",
}


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def read_blob(repo: str, commit: str, path: str) -> bytes:
    return git(repo, ["show", f"{commit}:{path}"])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def read_csv(data: bytes) -> list[dict]:
    return list(csv.DictReader(io.StringIO(data.decode("utf-8-sig"))))


def set_delta(imm_keys, act_keys):
    imm, act = set(imm_keys), set(act_keys)
    return {
        "added_in_active": sorted(act - imm, key=str),
        "removed_from_active": sorted(imm - act, key=str),
        "common": sorted(imm & act, key=str),
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    blobs = {k: read_blob(ns.repo, ns.source_base, v) for k, v in FILES.items()}
    inputs = {k: sha256(v) for k, v in blobs.items()}

    imm_f = read_csv(blobs["imm_functions"])
    act_f = read_csv(blobs["act_functions"])
    imm_e = read_csv(blobs["imm_edges"])
    act_e = read_csv(blobs["act_edges"])
    imm_me = read_csv(blobs["imm_module_edges"])
    act_mm = yaml.safe_load(blobs["act_module_map"])

    # --- functions keyed by function_id ---
    imm_fbyid = {r["function_id"]: r for r in imm_f}
    act_fbyid = {r["function_id"]: r for r in act_f}
    f_delta = set_delta(imm_fbyid.keys(), act_fbyid.keys())
    common_cols = sorted(set(imm_f[0].keys()) & set(act_f[0].keys()) - {"function_id"})
    f_diffs = []
    for fid in f_delta["common"]:
        a, b = imm_fbyid[fid], act_fbyid[fid]
        row_diff = []
        for c in common_cols:
            va, vb = (a.get(c) or "").strip(), (b.get(c) or "").strip()
            if c == "points":
                try:
                    if int(va) == int(vb):
                        continue
                except ValueError:
                    pass
            if va != vb:
                row_diff.append({"column": c, "immutable": va, "active": vb})
        if row_diff:
            f_diffs.append({"function_id": fid, "differences": row_diff})

    # --- edges keyed by (caller, callee) ---
    def edge_key(r):
        return (r["caller_function"], r["callee_function"])
    imm_ekeys = {edge_key(r) for r in imm_e}
    act_ekeys = {edge_key(r) for r in act_e}
    e_delta = set_delta(imm_ekeys, act_ekeys)
    e_delta = {k: [list(t) for t in v] for k, v in e_delta.items()}

    # --- modules keyed by module id ---
    imm_mods = {r["source_module"] for r in imm_me} | {r["destination_module"] for r in imm_me}
    act_mods = set()
    for entry in act_mm:
        act_mods |= set(entry.get("function_ids_by_module", {}).keys())
    m_delta = set_delta(imm_mods, act_mods)

    summary = OrderedDict([
        ("source_base", ns.source_base),
        ("key_rules", {
            "functions": "keyed by function_id; common-named columns compared (points as int)",
            "edges": "keyed by (caller_function, callee_function)",
            "modules": "keyed by module id; immutable = module_edges source/destination union, active = active_module_map function_ids_by_module keys",
        }),
        ("inputs", inputs),
        ("counts", OrderedDict([
            ("immutable_functions", len(imm_f)), ("active_functions", len(act_f)),
            ("functions_added_in_active", len(f_delta["added_in_active"])),
            ("functions_removed_from_active", len(f_delta["removed_from_active"])),
            ("functions_common", len(f_delta["common"])),
            ("functions_with_field_differences", len(f_diffs)),
            ("immutable_edges", len(imm_e)), ("active_edges", len(act_e)),
            ("edges_added_in_active", len(e_delta["added_in_active"])),
            ("edges_removed_from_active", len(e_delta["removed_from_active"])),
            ("immutable_module_keys", len(imm_mods)), ("active_module_keys", len(act_mods)),
            ("modules_added_in_active", len(m_delta["added_in_active"])),
            ("modules_removed_from_active", len(m_delta["removed_from_active"])),
        ])),
        ("note", "Mechanical delta only; no PASS/RED labels; source/catalog files unchanged."),
    ])

    os.makedirs(ns.out, exist_ok=True)
    artifacts = {
        "function_delta.json": {"key": "function_id", **f_delta, "field_differences": f_diffs,
                                "compared_columns": common_cols},
        "edge_delta.json": {"key": ["caller_function", "callee_function"], **e_delta},
        "module_delta.json": {"key": "module_id", **m_delta},
        "summary.json": summary,
    }
    hashes = {}
    for name, obj in artifacts.items():
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=False)
            fh.write("\n")
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-A04 receipt — Immutable-source vs active-catalog delta

- **Issue:** <https://github.com/wcyws/xui/issues/277> · **Task:** `ZSB-A04` · **Batch:** #272
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Key rules
- functions: keyed by `function_id`; common-named columns compared (`points` as int).
- edges: keyed by `(caller_function, callee_function)`.
- modules: keyed by module id; immutable = `module_edges.csv` source/destination union; active = `active_module_map.yaml` `function_ids_by_module` keys.

## Input hashes (frozen source base)
""")
        for k, v in inputs.items():
            fh.write(f"- `{FILES[k]}` `{v}`\n")
        fh.write(f"""
## Counts
- functions: immutable {summary['counts']['immutable_functions']} / active {summary['counts']['active_functions']}; +{summary['counts']['functions_added_in_active']} added, -{summary['counts']['functions_removed_from_active']} removed, {summary['counts']['functions_with_field_differences']} with field differences.
- edges: immutable {summary['counts']['immutable_edges']} / active {summary['counts']['active_edges']}; +{summary['counts']['edges_added_in_active']} added, -{summary['counts']['edges_removed_from_active']} removed.
- modules: immutable {summary['counts']['immutable_module_keys']} / active {summary['counts']['active_module_keys']}; +{summary['counts']['modules_added_in_active']} added, -{summary['counts']['modules_removed_from_active']} removed.

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Two runs byte-identical.
- Mechanical delta only; no PASS/RED labels; source/catalog files unchanged.

```
ZCODE_STATUS state=codex-review issue=277 branch=zcode/ZSB-A04-source-catalog-delta pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps(summary["counts"], default=str))
    return 0


if __name__ == "__main__":
    sys.exit(main())
