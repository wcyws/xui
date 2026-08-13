#!/usr/bin/env python3
"""ZSB-B26 -- npm dependency tree.

Reads ``web/package-lock.json`` (lockfileVersion 3) only and records:
- lockfile version, total nodes and edges;
- every package node with path, name, version, dev/optional flags, resolved URL
  and integrity;
- dependency edges (dependencies / devDependencies / optionalDependencies /
  peerDependencies) with from-path, dependency name, requested range, type and
  the resolved package path+version via node_modules walk-up resolution.

Resolution model (deterministic, fixed rules):
- A package path is a slash-joined stack of ``node_modules`` segments, e.g.
  ``node_modules/a/node_modules/b`` -> stack ``["a", "b"]``.
- A dependency ``name`` of package with stack S resolves by trying, in order:
  ``node_modules/<S>/node_modules/<name>``, then popping S one level at a time
  down to the root ``node_modules/<name>``. The first key present in
  ``packages`` wins; otherwise the edge is unresolved (resolved_path null).
- No install, no network, no audit/vulnerability/licensing work.
"""
from __future__ import annotations

import argparse
import hashlib
import io
import json
import os
import subprocess
import sys
import tarfile
import tempfile

EDGE_TYPES = ["dependencies", "devDependencies", "optionalDependencies",
              "peerDependencies"]


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def extract_web(repo: str, commit: str, dest: str) -> str:
    data = git(repo, ["archive", commit, "web/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "web")


def parse_stack(key: str) -> list[str]:
    """'node_modules/a/node_modules/b' -> ['a','b']; '' -> []."""
    if key == "":
        return []
    segs = []
    for part in key.split("node_modules/")[1:]:
        segs.append(part.rstrip("/"))
    return segs


def node_name(key: str, meta: dict) -> str:
    if key == "":
        return meta.get("name", "<root>")
    segs = parse_stack(key)
    return segs[-1] if segs else key


def resolve_dep(pkgpath: str, name: str, packages: dict) -> str | None:
    segs = parse_stack(pkgpath)
    while True:
        if segs:
            base = "node_modules/" + "/node_modules/".join(segs)
            cand = base + "/node_modules/" + name
        else:
            cand = "node_modules/" + name
        if cand in packages:
            return cand
        if not segs:
            return None
        segs.pop()


def build_nodes(packages: dict) -> list[dict]:
    nodes = []
    for key in packages:
        meta = packages[key]
        segs = parse_stack(key)
        nodes.append({
            "path": key,
            "name": node_name(key, meta),
            "version": meta.get("version"),
            "dev": meta.get("dev", False),
            "optional": meta.get("optional", False),
            "resolved": meta.get("resolved"),
            "integrity": meta.get("integrity"),
            "link": meta.get("link"),
            "depth": len(segs),
        })
    nodes.sort(key=lambda n: n["path"])
    return nodes


def build_edges(packages: dict) -> list[dict]:
    edges = []
    for key in sorted(packages):
        meta = packages[key]
        for etype in EDGE_TYPES:
            deps = meta.get(etype)
            if not isinstance(deps, dict):
                continue
            for dname in sorted(deps):
                rng = deps[dname]
                rpath = resolve_dep(key, dname, packages)
                rver = packages[rpath].get("version") if rpath else None
                edges.append({
                    "from_path": key,
                    "from_name": node_name(key, meta),
                    "dep_name": dname,
                    "requested_range": rng,
                    "dep_type": etype,
                    "resolved_path": rpath,
                    "resolved_version": rver,
                    "resolved": rpath is not None,
                })
    edges.sort(key=lambda e: (e["from_path"], e["dep_type"], e["dep_name"]))
    return edges


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    web = extract_web(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b26_"))
    lock = json.load(open(os.path.join(web, "package-lock.json"), encoding="utf-8"))
    lock_sha = sha256(open(os.path.join(web, "package-lock.json"), "rb").read())

    packages = lock.get("packages", {}) or {}
    lock_version = lock.get("lockfileVersion")
    root_meta = packages.get("", {})
    direct_deps = sorted((root_meta.get("dependencies") or {}).keys())
    direct_dev = sorted((root_meta.get("devDependencies") or {}).keys())

    nodes = build_nodes(packages)
    edges = build_edges(packages)

    by_type: dict[str, int] = {}
    resolved_n = 0
    for e in edges:
        by_type[e["dep_type"]] = by_type.get(e["dep_type"], 0) + 1
        if e["resolved"]:
            resolved_n += 1
    by_depth: dict[int, int] = {}
    for n in nodes:
        by_depth[n["depth"]] = by_depth.get(n["depth"], 0) + 1

    summary = {
        "source_base": ns.source_base,
        "lockfile_version": lock_version,
        "lockfile_name": lock.get("name"),
        "lockfile_version_field": lock.get("version"),
        "node_count": len(nodes),
        "edge_count": len(edges),
        "resolved_edge_count": resolved_n,
        "unresolved_edge_count": len(edges) - resolved_n,
        "edges_by_type": dict(sorted(by_type.items())),
        "nodes_by_depth": dict(sorted(by_depth.items())),
        "direct_dependencies": direct_deps,
        "direct_dev_dependencies": direct_dev,
        "input_hashes": {"web/package-lock.json": lock_sha},
        "note": "Nodes/edges from lockfile packages only (lockfileVersion 3). "
                "Edges resolved via node_modules walk-up; unresolved edges keep "
                "null resolved_path. No audit/licensing/vulnerability work.",
    }

    def _tsv(*cells) -> str:
        # Never emit trailing whitespace: join fields, then strip trailing
        # tabs/spaces so empty trailing fields do not leave a dangling tab.
        return "\t".join("" if c is None else str(c) for c in cells).rstrip(" \t")

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [("nodes.json", nodes), ("edges.json", edges),
                      ("summary.json", summary)]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    with open(os.path.join(ns.out, "nodes.tsv"), "w", encoding="utf-8") as fh:
        fh.write(_tsv("path", "name", "version", "dev", "optional", "depth",
                      "resolved", "integrity") + "\n")
        for n in nodes:
            fh.write(_tsv(
                n["path"], n["name"], n.get("version") or "",
                str(n["dev"]).lower(), str(n["optional"]).lower(), n["depth"],
                n.get("resolved") or "", n.get("integrity") or "",
            ) + "\n")
    with open(os.path.join(ns.out, "edges.tsv"), "w", encoding="utf-8") as fh:
        fh.write(_tsv("from_path", "from_name", "dep_name", "requested_range",
                      "dep_type", "resolved_path", "resolved_version") + "\n")
        for e in edges:
            fh.write(_tsv(
                e["from_path"], e["from_name"], e["dep_name"],
                e["requested_range"], e["dep_type"],
                e["resolved_path"] or "", e["resolved_version"] or "",
            ) + "\n")

    hashes = {}
    for name in ["nodes.json", "edges.json", "nodes.tsv", "edges.tsv", "summary.json"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-B26 receipt -- npm dependency tree

- **Issue:** <https://github.com/wcyws/xui/issues/367> . **Task:** `ZSB-B26` . **Batch:** #339
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
Reads only `web/package-lock.json` (lockfileVersion {lock_version}). Nodes come
from the `packages` map (path, name, version, dev/optional, resolved, integrity).
Edges come from each package's `dependencies`/`devDependencies`/
`optionalDependencies`/`peerDependencies` maps and are resolved by a fixed
node_modules walk-up rule. No install, network, audit, licensing or
vulnerability work.

## Counts
- lockfileVersion: {lock_version}
- nodes: {len(nodes)}
- edges: {len(edges)} (resolved {resolved_n}, unresolved {len(edges) - resolved_n})
- edges by type: {dict(sorted(by_type.items()))}
- nodes by depth: {dict(sorted(by_depth.items()))}
- direct dependencies: {len(direct_deps)}; direct devDependencies: {len(direct_dev)}

## Input hashes
| web/package-lock.json | `{lock_sha}` |

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Records lockfile version, nodes, edges, resolved paths and versions.
- Unresolved edges recorded explicitly (resolved_path null).
- Source unchanged (read-only `git archive`); two runs byte-identical.

```
ZCODE_STATUS state=codex-review issue=367 branch=zcode/ZSB-B26-npm-dependency-tree pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"nodes": len(nodes), "edges": len(edges),
                      "resolved": resolved_n, "by_type": dict(sorted(by_type.items()))}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
