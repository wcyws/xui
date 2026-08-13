#!/usr/bin/env python3
"""ZSB-A01 — Function inventory index builder.

Reads the frozen ownership catalog from a read-only source-base commit and emits
deterministic JSON/TSV views. Inputs are read via ``git show`` so the tool is
cwd-independent; only the ``--out`` directory is written.

Usage:
  python3 build.py --repo <git-repo> --source-base <commit> --out <artifacts-dir>
"""
from __future__ import annotations

import argparse
import csv
import hashlib
import io
import json
import subprocess
import sys
from collections import Counter, defaultdict


CSV_PATH = "docs/catalog/active_function_ownership.csv"
# Columns surfaced in the inventory views (sensitive to quoting/comma issues).
COLUMNS = [
    "function_id", "module", "name", "kind", "points",
    "active_pm", "active_pm_title", "active_owned_paths", "active_worker_task",
]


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
    ns = ap.parse_args()

    raw = read_blob(ns.repo, ns.source_base, CSV_PATH)
    text = raw.decode("utf-8-sig")
    rows = list(csv.DictReader(io.StringIO(text)))

    # Stable row order: by function_id.
    rows.sort(key=lambda r: r["function_id"])
    ids = sorted({r["function_id"] for r in rows})
    pms = sorted({r["active_pm"] for r in rows})
    points_total = sum(int(r["points"]) for r in rows)

    per_pm = Counter(r["active_pm"] for r in rows)
    per_pm_points = Counter()
    for r in rows:
        per_pm_points[r["active_pm"]] += int(r["points"])
    per_module = Counter((r["active_pm"], r["module"]) for r in rows)

    inventory = []
    for r in rows:
        inventory.append({c: r.get(c, "") for c in COLUMNS})

    summary = {
        "source_base": ns.source_base,
        "input_path": CSV_PATH,
        "input_sha256": sha256(raw),
        "function_rows": len(rows),
        "unique_function_ids": len(ids),
        "pm_count": len(pms),
        "points_total": points_total,
        "per_pm": [
            {"pm": pm, "functions": per_pm[pm], "points": per_pm_points[pm]}
            for pm in pms
        ],
        "per_pm_module": [
            {"pm": pm, "module": mod, "functions": cnt}
            for (pm, mod), cnt in sorted(per_module.items())
        ],
    }

    # TSV: header + one deterministic line per function.
    tsv_buf = io.StringIO()
    tsv_buf.write("\t".join(COLUMNS) + "\n")
    for item in inventory:
        tsv_buf.write("\t".join(str(item[c]) for c in COLUMNS) + "\n")

    import os
    os.makedirs(ns.out, exist_ok=True)
    with open(os.path.join(ns.out, "function_inventory.json"), "w", encoding="utf-8") as fh:
        json.dump(inventory, fh, ensure_ascii=False, indent=2, sort_keys=True)
        fh.write("\n")
    with open(os.path.join(ns.out, "summary.json"), "w", encoding="utf-8") as fh:
        json.dump(summary, fh, ensure_ascii=False, indent=2, sort_keys=True)
        fh.write("\n")
    with open(os.path.join(ns.out, "function_inventory.tsv"), "w", encoding="utf-8") as fh:
        fh.write(tsv_buf.getvalue())

    print(json.dumps({
        "function_rows": summary["function_rows"],
        "unique_function_ids": summary["unique_function_ids"],
        "pm_count": summary["pm_count"],
        "points_total": summary["points_total"],
        "input_sha256": summary["input_sha256"],
    }, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
