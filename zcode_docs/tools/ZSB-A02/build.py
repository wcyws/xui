#!/usr/bin/env python3
"""ZSB-A02 — Bidirectional call-edge index builder.

Produces caller→callee, callee→caller, and cross-PM mechanical views of the
active call edges, plus a dangling-ID check against the ownership catalog. All
inputs are read via ``git show`` from a frozen source-base commit (cwd-independent).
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

EDGES = "docs/catalog/active_call_edges.csv"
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
    ns = ap.parse_args()

    edges_raw = read_blob(ns.repo, ns.source_base, EDGES)
    own_raw = read_blob(ns.repo, ns.source_base, OWNERSHIP)
    edges = list(csv.DictReader(io.StringIO(edges_raw.decode("utf-8-sig"))))
    own_ids = {r["function_id"] for r in csv.DictReader(io.StringIO(own_raw.decode("utf-8-sig")))}

    # Deterministic de-duplicated pair set.
    pairs = sorted({(r["caller_function"], r["callee_function"]) for r in edges})

    caller_to_callee = defaultdict(list)
    callee_to_caller = defaultdict(list)
    for caller, callee in pairs:
        caller_to_callee[caller].append(callee)
        callee_to_caller[callee].append(caller)

    def dump_map(m):
        return [{"function": k, "related": sorted(set(v))} for k, v in sorted(m.items())]

    cross_pm = [
        {
            "caller_function": r["caller_function"], "callee_function": r["callee_function"],
            "active_caller_pm": r["active_caller_pm"], "active_callee_pm": r["active_callee_pm"],
        }
        for r in sorted(edges, key=lambda x: (x["caller_function"], x["callee_function"]))
        if r["active_cross_pm"].strip().lower() == "true"
    ]

    seen_ids = {i for pair in pairs for i in pair}
    dangling = sorted(seen_ids - own_ids)

    inputs = {
        "active_call_edges.csv": sha256(edges_raw),
        "active_function_ownership.csv": sha256(own_raw),
    }
    summary = {
        "source_base": ns.source_base,
        "inputs": inputs,
        "edge_rows": len(edges),
        "unique_pairs": len(pairs),
        "cross_pm_edges": len(cross_pm),
        "dangling_ids": dangling,
        "dangling_count": len(dangling),
        "caller_functions": len(caller_to_callee),
        "callee_functions": len(callee_to_caller),
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [
        ("caller_to_callee.json", dump_map(caller_to_callee)),
        ("callee_to_caller.json", dump_map(callee_to_caller)),
        ("cross_pm_edges.json", cross_pm),
        ("summary.json", summary),
    ]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")

    # TSV pair list (deterministic).
    with open(os.path.join(ns.out, "unique_pairs.tsv"), "w", encoding="utf-8") as fh:
        fh.write("caller_function\tcallee_function\n")
        for caller, callee in pairs:
            fh.write(f"{caller}\t{callee}\n")

    print(json.dumps({k: summary[k] for k in
                      ("edge_rows", "unique_pairs", "cross_pm_edges", "dangling_count")}, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
