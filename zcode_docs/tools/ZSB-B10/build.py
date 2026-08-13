#!/usr/bin/env python3
"""ZSB-B10 -- Go import graph builder.

Produces a deterministic caller-package -> imported-package edge graph of the
Go module at a frozen read-only source-base commit.

Inputs:
    ``go list -json ./...`` metadata at the frozen source tree (offline,
    ``GOPROXY=off``, caches outside the repo). Each package's production
    ``Imports``, ``TestImports`` and ``XTestImports`` are used.

Determinism:
    Only import paths, package import paths and the module path are read; no
    absolute paths, timestamps or environment data are written. Edges are
    deduplicated by ``(caller, imported)`` and emitted in sorted order.

Classification (fixed):
    * ``local``       -- import path equals or is under the module path.
    * ``stdlib``      -- first path element has no dot and it is not local.
    * ``third_party`` -- first path element has a dot and it is not local.

Usage:
    python3 build.py --repo <git-repo> --source-base <commit> --out <artifacts-dir>
"""
from __future__ import annotations

import argparse
import csv
import hashlib
import io
import json
import os
import shutil
import subprocess
import sys
import tempfile


def git(repo: str, args: list[str], **kw) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args], **kw)


def extract_tree(repo: str, commit: str, dest: str) -> None:
    archive = subprocess.Popen(
        ["git", "-C", repo, "archive", commit], stdout=subprocess.PIPE
    )
    subprocess.check_call(["tar", "-x", "-C", dest], stdin=archive.stdout)
    archive.wait()


def parse_go_list_json(blob: bytes) -> list[dict]:
    text = blob.decode("utf-8")
    dec = json.JSONDecoder()
    i, n = 0, len(text)
    out = []
    while i < n:
        while i < n and text[i].isspace():
            i += 1
        if i >= n:
            break
        obj, end = dec.raw_decode(text, i)
        out.append(obj)
        i = end
    return out


def classify(imp: str, module_path: str) -> str:
    if imp == module_path or imp.startswith(module_path + "/"):
        return "local"
    first = imp.split("/", 1)[0]
    if "." in first:
        return "third_party"
    return "stdlib"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ns = ap.parse_args()

    commit = ns.source_base
    source_tree_sha = git(ns.repo, ["rev-parse", f"{commit}^{{tree}}"]).decode().strip()

    work = tempfile.mkdtemp(prefix="zsb-b10-")
    src_dir = os.path.join(work, "src")
    os.makedirs(src_dir)
    try:
        extract_tree(ns.repo, commit, src_dir)
        go_env = os.environ.copy()
        go_env["GOCACHE"] = "/tmp/.zsb-b10-gocache"
        go_env["GOPROXY"] = "off"
        go_env["GOFLAGS"] = "-mod=mod"

        proc = subprocess.run(
            ["go", "list", "-json", "./..."],
            cwd=src_dir, env=go_env,
            stdout=subprocess.PIPE, stderr=subprocess.PIPE,
        )
        raw_failures = [ln for ln in proc.stderr.decode("utf-8", "replace").splitlines() if ln.strip()]
        pkgs = parse_go_list_json(proc.stdout)
        go_version = subprocess.check_output(["go", "version"], text=True).strip()

        module_path = ""
        known = set()
        for p in pkgs:
            ip = p.get("ImportPath", "")
            known.add(ip)
            m = p.get("Module") or {}
            if m.get("Path"):
                module_path = m["Path"]

        # Build deduplicated edges keyed by (caller, imported).
        edges: dict[tuple[str, str], set[str]] = {}
        for p in pkgs:
            caller = p.get("ImportPath", "")
            for field, src_tag in (
                ("Imports", "production"),
                ("TestImports", "test"),
                ("XTestImports", "xtest"),
            ):
                for imp in p.get(field, []) or []:
                    key = (caller, imp)
                    edges.setdefault(key, set()).add(src_tag)

        edge_records = []
        for (caller, imp), srcs in edges.items():
            edge_records.append({
                "caller": caller,
                "imported": imp,
                "class": classify(imp, module_path),
                "sources": sorted(srcs),
            })
        edge_records.sort(key=lambda e: (e["caller"], e["imported"]))

        # Dangling local imports (local target not a known package).
        dangling_local = sorted({
            e["imported"] for e in edge_records
            if e["class"] == "local" and e["imported"] not in known
        })

        by_class = {"local": 0, "stdlib": 0, "third_party": 0}
        for e in edge_records:
            by_class[e["class"]] += 1

        # Distinct imported nodes by class.
        distinct_imported = {}
        for e in edge_records:
            distinct_imported.setdefault(e["class"], set()).add(e["imported"])
        distinct_by_class = {k: len(v) for k, v in sorted(distinct_imported.items())}

        def dump(path: str, obj) -> bytes:
            data = json.dumps(obj, ensure_ascii=False, indent=2, sort_keys=True)
            if not data.endswith("\n"):
                data += "\n"
            b = data.encode("utf-8")
            with open(path, "wb") as fh:
                fh.write(b)
            return b

        os.makedirs(ns.out, exist_ok=True)
        graph_bytes = dump(os.path.join(ns.out, "import_graph.json"), edge_records)
        graph_sha = hashlib.sha256(graph_bytes).hexdigest()

        # Navigation CSV (last column numeric to avoid trailing whitespace).
        buf = io.StringIO()
        w = csv.writer(buf, lineterminator="\n")
        w.writerow(["caller", "imported", "class", "sources", "caller_is_local"])
        for e in edge_records:
            w.writerow([
                e["caller"], e["imported"], e["class"],
                "+".join(e["sources"]),
                "1" if classify(e["caller"], module_path) == "local" else "0",
            ])
        csv_bytes = buf.getvalue().encode("utf-8")
        csv_sha = hashlib.sha256(csv_bytes).hexdigest()
        with open(os.path.join(ns.out, "import_graph.csv"), "wb") as fh:
            fh.write(csv_bytes)

        summary = {
            "task_id": "ZSB-B10",
            "issue": 350,
            "source_base": commit,
            "source_tree_sha": source_tree_sha,
            "module_path": module_path,
            "go_version": go_version,
            "tool": "go list -json ./...",
            "tool_flags": "GOPROXY=off; caches outside repo",
            "known_packages": len(known),
            "unique_edges": len(edge_records),
            "by_class": {k: by_class[k] for k in sorted(by_class)},
            "distinct_imported_by_class": distinct_by_class,
            "dangling_local_count": len(dangling_local),
            "dangling_local": dangling_local,
            "go_list_failures": len(raw_failures),
            "artifacts": {
                "import_graph.json": graph_sha,
                "import_graph.csv": csv_sha,
            },
        }
        dump(os.path.join(ns.out, "summary.json"), summary)

        print(json.dumps({
            "known_packages": summary["known_packages"],
            "unique_edges": summary["unique_edges"],
            "by_class": summary["by_class"],
            "dangling_local_count": summary["dangling_local_count"],
            "go_list_failures": summary["go_list_failures"],
            "import_graph_sha256": graph_sha,
        }, sort_keys=True))
        return 0
    finally:
        shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
