#!/usr/bin/env python3
"""Repeatable structural audit for XPanel Spec v2.0."""
from __future__ import annotations

import csv
import json
import sys
from collections import defaultdict, deque
from pathlib import Path

try:
    import yaml
except ImportError as exc:
    raise SystemExit("PyYAML is required: pip install pyyaml") from exc

ROOT = Path(__file__).resolve().parents[1]


def load_json(name: str):
    return json.loads((ROOT / name).read_text(encoding="utf-8-sig"))


def load_yaml(name: str):
    return yaml.safe_load((ROOT / name).read_text(encoding="utf-8-sig"))


def load_csv(name: str):
    with (ROOT / name).open(newline="", encoding="utf-8-sig") as f:
        return list(csv.DictReader(f))


def check(condition: bool, label: str, detail: str = "") -> tuple[str, bool, str]:
    return label, bool(condition), detail


def main() -> int:
    functions = load_json("function_catalog.json")
    workers = load_yaml("worker_packages.yaml")
    manifest = load_yaml("program_manifest.yaml")
    module_edges = load_csv("module_edges.csv")
    call_edges = load_csv("call_edges.csv")

    results: list[tuple[str, bool, str]] = []
    ids = [f["id"] for f in functions]
    by_id = {f["id"]: f for f in functions}
    modules = {f["module"] for f in functions}
    pm_by_module: dict[str, set[str]] = defaultdict(set)
    for f in functions:
        pm_by_module[f["module"]].add(f["pm"])

    results.append(check(len(ids) == len(set(ids)), "function_ids_unique"))
    results.append(check(all(len(v) == 1 for v in pm_by_module.values()), "module_single_pm_owner"))
    results.append(check(len(modules) == manifest["metrics"]["modules"], "module_count", str(len(modules))))
    results.append(check(len(functions) == manifest["metrics"]["functions"], "function_count", str(len(functions))))
    results.append(check(sum(int(f["points"]) for f in functions) == manifest["metrics"]["function_points"], "function_points"))

    all_calls_valid = all(c in by_id for f in functions for c in f.get("calls", []))
    all_callers_valid = all(c in by_id for f in functions for c in f.get("called_by", []))
    results.append(check(all_calls_valid, "all_calls_valid"))
    results.append(check(all_callers_valid, "all_callers_valid"))
    results.append(check(all(f.get("called_by") or f.get("entry_actor") for f in functions), "all_functions_have_entry"))
    results.append(check(all(f.get("test") for f in functions), "all_functions_have_tests"))
    results.append(check(all(f.get("debug_event") for f in functions), "all_functions_have_debug_event"))

    edge_pairs = {(e["caller_function"], e["callee_function"]) for e in call_edges}
    catalog_pairs = {(f["id"], c) for f in functions for c in f.get("calls", [])}
    results.append(check(edge_pairs == catalog_pairs, "call_edges_match_catalog", f"csv={len(edge_pairs)} catalog={len(catalog_pairs)}"))
    results.append(check(len(call_edges) == manifest["metrics"]["direct_call_edges"], "call_edge_count"))
    results.append(check(len(module_edges) == manifest["metrics"]["module_edges"], "module_edge_count"))

    worker_ids: list[str] = []
    worker_ok = True
    package_ok = True
    for wp in workers:
        funcs = wp.get("functions", [])
        worker_ids.extend(funcs)
        package_ok &= 1 <= len(funcs) <= 6
        package_ok &= int(wp.get("points", 0)) <= 14
        package_ok &= len({by_id[f]["pm"] for f in funcs if f in by_id}) <= 1
        package_ok &= len({by_id[f]["module"] for f in funcs if f in by_id}) <= 1
        for fid in funcs:
            if fid not in by_id or by_id[fid].get("implementation_owner") != "Worker" or by_id[fid].get("calls"):
                worker_ok = False
    results.append(check(worker_ok, "worker_functions_are_owned_leaves"))
    results.append(check(package_ok, "worker_packages_bounded"))
    results.append(check(len(worker_ids) == len(set(worker_ids)), "worker_functions_assigned_once"))
    catalog_worker_ids = {f["id"] for f in functions if f.get("implementation_owner") == "Worker"}
    results.append(check(set(worker_ids) == catalog_worker_ids, "worker_catalog_package_coverage"))
    results.append(check(len(workers) == manifest["metrics"]["worker_packages"], "worker_package_count"))

    # Module DAG.
    adjacency: dict[str, set[str]] = defaultdict(set)
    indegree = {m: 0 for m in modules}
    for e in module_edges:
        s, d = e["source_module"], e["destination_module"]
        if d not in adjacency[s]:
            adjacency[s].add(d)
            indegree[d] = indegree.get(d, 0) + 1
            indegree.setdefault(s, 0)
    q = deque(sorted(m for m, n in indegree.items() if n == 0))
    seen = 0
    while q:
        m = q.popleft(); seen += 1
        for d in adjacency.get(m, ()):
            indegree[d] -= 1
            if indegree[d] == 0:
                q.append(d)
    results.append(check(seen == len(indegree), "module_graph_acyclic", f"visited={seen}/{len(indegree)}"))

    # Adapter checks derived from function names and catalog.
    handlers = [f for f in functions if f["name"].startswith("Handle")]
    handler_repo_bypass = [f["id"] for f in handlers if any(c.startswith("C01-") for c in f.get("calls", []))]
    results.append(check(not handler_repo_bypass, "http_handlers_no_repository_bypass", ",".join(handler_repo_bypass)))

    metrics = manifest["metrics"]
    results.append(check(metrics["pm_lanes"] == len(manifest["pm_lanes"]), "pm_lane_count"))
    results.append(check(metrics["requirements"] == len(manifest["requirements"]), "requirement_count"))

    failed = 0
    for label, ok, detail in results:
        print(f"{'PASS' if ok else 'FAIL'} {label}" + (f" — {detail}" if detail else ""))
        failed += not ok
    print(f"\nSummary: {len(results)-failed}/{len(results)} checks passed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
