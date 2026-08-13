#!/usr/bin/env python3
"""ZSB-B09 -- Go package inventory builder.

Produces a deterministic package-to-files/directories/docs index of the Go
module at a frozen read-only source-base commit.

Inputs:
    ``go list -json ./...`` executed against an ephemeral checkout of the
    frozen source tree. Go caches (GOCACHE/GOMODCACHE) live outside the repo
    and the network is disabled (``GOPROXY=off``) so the run is reproducible.

Determinism:
    The only data read from the live ``go list`` output that is non-volatile
    are import paths, the package name, the per-package source file names, the
    doc comment, and the module path. Absolute directories (``Dir``,
    ``Module.Dir``) are converted to module-relative paths and never persisted.
    No timestamps, absolute paths, or environment data are written. Two runs
    over the same source commit + Go version produce byte-identical output.

Usage:
    python3 build.py --repo <git-repo> --source-base <commit> --out <artifacts-dir>
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile


# Fields surfaced per package in the inventory (all deterministic).
def package_record(pkg: dict, module_root_abs: str) -> dict:
    abs_dir = pkg.get("Dir", "") or ""
    rel_dir = os.path.relpath(abs_dir, module_root_abs) if abs_dir else ""
    # Normalize the Windows-style "." for the module root.
    if rel_dir == ".":
        rel_dir = ""

    def sorted_files(key: str) -> list[str]:
        return sorted(pkg.get(key, []) or [])

    module = pkg.get("Module") or {}
    doc = pkg.get("Doc") or ""
    return {
        "import_path": pkg.get("ImportPath", ""),
        "name": pkg.get("Name", ""),
        "dir": rel_dir,
        "module_path": module.get("Path", ""),
        "go_files": sorted_files("GoFiles"),
        "cgo_files": sorted_files("CgoFiles"),
        "test_go_files": sorted_files("TestGoFiles"),
        "xtest_go_files": sorted_files("XTestGoFiles"),
        "ignored_go_files": sorted_files("IgnoredGoFiles"),
        "go_files_count": len(sorted_files("GoFiles")),
        "doc": doc,
    }


def git(repo: str, args: list[str], **kw) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args], **kw)


def extract_tree(repo: str, commit: str, dest: str) -> None:
    """Extract the exact tree at ``commit`` into ``dest`` (no .git)."""
    archive = subprocess.Popen(
        ["git", "-C", repo, "archive", commit], stdout=subprocess.PIPE
    )
    subprocess.check_call(["tar", "-x", "-C", dest], stdin=archive.stdout)
    archive.wait()


def parse_go_list_json(blob: bytes) -> list[dict]:
    """``go list -json ./...`` concatenates multiple JSON objects; decode them."""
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


def run_go_list(src_dir: str, env: dict) -> bytes:
    cmd = ["go", "list", "-json", "./..."]
    return subprocess.check_output(cmd, cwd=src_dir, env=env, stderr=subprocess.STDOUT)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True, help="git repo containing the source base")
    ap.add_argument("--source-base", required=True, help="frozen source commit SHA")
    ap.add_argument("--out", required=True, help="artifacts output directory")
    ns = ap.parse_args()

    commit = ns.source_base
    # Resolve the deterministic tree object SHA for the source (input fingerprint).
    source_tree_sha = git(repo=ns.repo, args=["rev-parse", f"{commit}^{{tree}}"]).decode().strip()

    work = tempfile.mkdtemp(prefix="zsb-b09-")
    src_dir = os.path.join(work, "src")
    os.makedirs(src_dir)
    try:
        extract_tree(ns.repo, commit, src_dir)

        go_env = os.environ.copy()
        # Caches outside the repo; offline to guarantee reproducibility.
        go_env["GOCACHE"] = "/tmp/.zsb-b09-gocache"
        go_env["GOPROXY"] = "off"
        go_env["GOFLAGS"] = "-mod=mod"
        blob = run_go_list(src_dir, go_env)
        pkgs = parse_go_list_json(blob)

        # The module root is the directory holding go.mod == the extract root.
        module_root_abs = src_dir

        records = [package_record(p, module_root_abs) for p in pkgs]
        records.sort(key=lambda r: r["import_path"])

        go_files_total = sum(r["go_files_count"] for r in records)
        test_files_total = sum(len(r["test_go_files"]) for r in records)
        xtest_files_total = sum(len(r["xtest_go_files"]) for r in records)
        cgo_files_total = sum(len(r["cgo_files"]) for r in records)
        ignored_files_total = sum(len(r["ignored_go_files"]) for r in records)
        with_doc = sum(1 for r in records if r["doc"])

        # Deterministic JSON encoding helper.
        def dump(path: str, obj) -> bytes:
            data = json.dumps(obj, ensure_ascii=False, indent=2, sort_keys=True)
            if not data.endswith("\n"):
                data += "\n"
            data_b = data.encode("utf-8")
            with open(path, "wb") as fh:
                fh.write(data_b)
            return data_b

        os.makedirs(ns.out, exist_ok=True)
        inv_path = os.path.join(ns.out, "package_inventory.json")
        inv_bytes = dump(inv_path, records)
        inv_sha = hashlib.sha256(inv_bytes).hexdigest()

        go_version = subprocess.check_output(["go", "version"], text=True).strip()

        summary = {
            "task_id": "ZSB-B09",
            "issue": 348,
            "source_base": commit,
            "source_tree_sha": source_tree_sha,
            "go_version": go_version,
            "tool": "go list -json ./...",
            "tool_flags": "GOPROXY=off; caches outside repo",
            "package_count": len(records),
            "packages_with_doc": with_doc,
            "go_files_total": go_files_total,
            "test_go_files_total": test_files_total,
            "xtest_go_files_total": xtest_files_total,
            "cgo_files_total": cgo_files_total,
            "ignored_go_files_total": ignored_files_total,
            "artifacts": {
                "package_inventory.json": inv_sha,
            },
        }
        dump(os.path.join(ns.out, "summary.json"), summary)

        # Navigation TSV. Columns ordered so the final column is always a
        # non-empty number (avoids trailing-whitespace / empty trailing field).
        # doc_first_line is whitespace-sanitized so it never contains a tab or
        # trailing space (avoids space-before-tab / trailing whitespace).
        def sanitize(text: str) -> str:
            return " ".join(text.split())

        tsv = []
        tsv.append("\t".join([
            "import_path", "dir", "name", "doc_first_line",
            "go_files_count", "test_go_files_count", "xtest_go_files_count",
        ]))
        for r in records:
            raw_first = (r["doc"].splitlines()[0] if r["doc"] else "")
            doc_first = sanitize(raw_first)
            tsv.append("\t".join([
                r["import_path"], r["dir"] or ".", r["name"], doc_first,
                str(r["go_files_count"]),
                str(len(r["test_go_files"])),
                str(len(r["xtest_go_files"])),
            ]))
        tsv_bytes = ("\n".join(tsv) + "\n").encode("utf-8")
        with open(os.path.join(ns.out, "package_inventory.tsv"), "wb") as fh:
            fh.write(tsv_bytes)
        tsv_sha = hashlib.sha256(tsv_bytes).hexdigest()
        summary["artifacts"]["package_inventory.tsv"] = tsv_sha
        # Re-emit summary now that it includes the TSV hash (deterministic order).
        dump(os.path.join(ns.out, "summary.json"), summary)

        print(json.dumps({
            "package_count": summary["package_count"],
            "go_files_total": summary["go_files_total"],
            "test_go_files_total": summary["test_go_files_total"],
            "source_tree_sha": summary["source_tree_sha"],
            "package_inventory_sha256": inv_sha,
        }, sort_keys=True))
        return 0
    finally:
        shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
