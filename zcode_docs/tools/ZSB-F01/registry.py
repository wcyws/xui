#!/usr/bin/env python3
"""ZSB-F01 — Accepted artifact registry and freshness ledger.

Pure data processing over the frozen accepted artifact set:

* **Accepted input set** = every git-tracked blob under ``zcode_docs/artifacts/**``
  and ``zcode_docs/receipts/**`` at the frozen mailbox base commit, read
  exclusively from the object store via git plumbing (never the working tree).
* **Registry** — one row per accepted *artifact* file (``zcode_docs/artifacts/**``):
  producer ID parsed from the path, artifact path / sha256 / size, the source
  base embedded in the artifact's own meta/provenance, and the per-file input
  paths + hashes the artifact itself declares.
* **Freshness ledger** — for each declared input, the exact referenced blob is
  compared at two points only: the declared input path at the declared source
  base vs. the same path at the recorded current main HEAD. Statuses are
  ``unchanged`` / ``changed`` / ``missing`` / ``unknown`` and nothing else; no
  validity, readiness or priority judgement is made anywhere.

Provenance is parsed only from mechanically recognised containers (fixed
allow-list below). Anything not matching is recorded as ``unknown``; intent is
never derived. Ambiguity (several distinct embedded base commits, several
candidate repo roots verifying for one declared path) is recorded as
``unknown``, never resolved by choice.

Provenance gate — all verified BEFORE any output byte is written (on failure
the process exits non-zero with no output):

1. the declared mailbox base is an ancestor of ``HEAD`` (right lineage) and no
   path under the scan prefixes changed between the mailbox base and ``HEAD``
   except this task's own outputs;
2. the working tree is clean apart from this task's own output paths
   (self-output exclusion, same spirit as the ZSB-A12 recursion guard);
3. every scanned blob's ``HEAD``/index blob equals its pinned mailbox-base
   blob (no dirty source: the worktree cannot disagree with the pinned set);
4. the recorded main HEAD commit object exists in the object store;
5. every declared git/artifact input resolves at its exact frozen base and its
   recorded hash matches (mismatch, missing input, malformed artifact JSON or
   a malformed recognised container all fail);
6. row set reconciles exactly with ``git ls-tree`` at the mailbox base.

Determinism — no wall-clock, no host paths, no environment reads, no map
iteration order: every collection is explicitly sorted, JSON is emitted with
``sort_keys=True`` and a trailing newline, TSV fields can never contain a tab
or newline and rows never end in a tab.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys

TASK_ID = "ZSB-F01"

SCAN_PATHS = ("zcode_docs/artifacts", "zcode_docs/receipts")
ROW_PREFIX = "zcode_docs/artifacts/"
# self outputs (and the receipt) are the only paths exempt from the dirty check
SELF_EXEMPT_PREFIXES = (
    "zcode_docs/tools/ZSB-F01/",
    "zcode_docs/artifacts/ZSB-F01/",
)
SELF_EXEMPT_PATHS = ("zcode_docs/receipts/ZSB-F01.md",)

PRODUCER_RE = re.compile(r"^zcode_docs/artifacts/(ZSB-[A-Z][0-9]{2})/")
SHA40_RE = re.compile(r"^[0-9a-f]{40}$")
SHA256_RE = re.compile(r"^[0-9a-f]{64}$")
SHA1_RE = re.compile(r"^[0-9a-f]{40}$")
HEADER_BASE_RE = re.compile(r"^#\s*source_base=([0-9a-f]{40})\s*$", re.M)
HEADER_SCAN_LINES = 10

# keys whose string value may embed a frozen source-base commit
BASE_KEYS = (
    "source_base",
    "source_base_commit",
    "source_commit",
    "base_commit",
    "commit",
)
# recognised per-file declared-input containers (fixed allow-list)
CONTAINER_KEYS = ("input_files", "source_files")
PATH_KEYS = ("path", "webRel")
HASH_KEYS = ("sha256", "sha", "blob_sha1")
# deterministic repo-root candidates tried, in this order, when resolving a
# declared input path against its frozen base (hash-verified, never guessed)
ROOT_CANDIDATES_DEFAULT = ("", "web/", "zcode_docs/")
ROOT_CANDIDATES_WEBREL = ("web/",)
RESOLUTION_LABEL = {
    "": "as-declared",
    "web/": "web-prefixed",
    "zcode_docs/": "zcode_docs-prefixed",
}

STATUS_ORDER = ("unchanged", "changed", "missing", "unknown")


class GateError(Exception):
    """Provenance-gate failure: exit non-zero, write nothing."""


# ---------------------------------------------------------------- git plumbing
def git(repo: str, args: list[str], check: bool = True) -> bytes | None:
    p = subprocess.run(["git", "-C", repo, *args], capture_output=True)
    if check and p.returncode != 0:
        raise GateError(
            "git %s failed: %s" % (" ".join(args), p.stderr.decode(errors="replace"))
        )
    return p.stdout if p.returncode == 0 else None


def blob_oid(repo: str, commit: str, path: str) -> str | None:
    out = git(repo, ["ls-tree", "--full-tree", commit, "--", path])
    if out is None:
        return None
    lines = [ln for ln in out.decode().splitlines() if ln.strip()]
    if not lines:
        return None
    meta = lines[0].split("\t")[0]
    _mode, otype, oid = meta.split()
    return oid if otype == "blob" else None


def blob_bytes(repo: str, oid: str) -> bytes:
    return git(repo, ["cat-file", "blob", oid])


def list_tree(repo: str, commit: str, path: str) -> list[str]:
    out = git(repo, ["ls-tree", "-r", "--full-tree", commit, "--", path])
    entries = []
    for line in out.decode().splitlines():
        if not line.strip():
            continue
        meta, fpath = line.split("\t", 1)
        _mode, otype, _oid = meta.split()
        if otype == "blob":
            entries.append(fpath)
    return sorted(entries)


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


# ------------------------------------------------------------- provenance gate
def gate_repo_state(repo: str, mailbox_base: str, main_head: str) -> dict:
    head = git(repo, ["rev-parse", "HEAD"]).decode().strip()
    if git(repo, ["merge-base", "--is-ancestor", mailbox_base, head],
           check=False) is None:
        raise GateError(
            "declared mailbox base %s is not an ancestor of HEAD %s"
            % (mailbox_base, head)
        )

    status = git(repo, ["status", "--porcelain"]).decode()
    dirty = []
    for line in status.splitlines():
        if not line.strip():
            continue
        fpath = line[3:].strip('"').split(" -> ")[-1]
        if fpath.startswith(SELF_EXEMPT_PREFIXES) or fpath in SELF_EXEMPT_PATHS:
            continue
        dirty.append(fpath)
    if dirty:
        raise GateError("working tree dirty outside self outputs: %s" % sorted(dirty))

    # nothing under the scan prefixes may have changed between the mailbox
    # base and HEAD except this task's own outputs
    drifted = []
    for scan in SCAN_PATHS:
        out = git(repo, ["diff", "--name-only", mailbox_base, head, "--", scan])
        for fpath in [ln for ln in out.decode().splitlines() if ln.strip()]:
            if fpath.startswith(SELF_EXEMPT_PREFIXES) or fpath in SELF_EXEMPT_PATHS:
                continue
            drifted.append(fpath)
    if drifted:
        raise GateError(
            "frozen accepted inputs modified between mailbox base and HEAD: %s"
            % sorted(drifted)
        )

    for scan in SCAN_PATHS:
        for fpath in list_tree(repo, mailbox_base, scan):
            if blob_oid(repo, head, fpath) != blob_oid(repo, mailbox_base, fpath):
                raise GateError("pinned blob drift for %s" % fpath)

    if git(repo, ["cat-file", "-e", main_head + "^{commit}"], check=False) is None:
        raise GateError("main head commit %s missing from object store" % main_head)
    return {"head": head, "main_head": main_head}


# ------------------------------------------------------------ provenance parse
def parse_json_provenance(doc: object, fname: str) -> dict:
    """Extract embedded source base + declared inputs from a JSON artifact."""
    result = {
        "base": None,
        "base_keys": [],
        "base_candidates": [],
        "ambiguous": False,
        "inputs": [],
    }
    if not isinstance(doc, dict):
        return result

    containers: list[tuple] = [("<root>", doc)]
    meta = doc.get("meta")
    prov = doc.get("provenance")
    if isinstance(meta, dict):
        containers.append(("meta", meta))
        if isinstance(meta.get("provenance"), dict):
            containers.append(("meta.provenance", meta["provenance"]))
    if isinstance(prov, dict):
        containers.append(("provenance", prov))

    cands: list[tuple[str, str]] = []
    for where, cont in containers:
        for key in BASE_KEYS:
            val = cont.get(key)
            if isinstance(val, str) and SHA40_RE.match(val):
                cands.append(("%s.%s" % (where, key), val))
    result["base_candidates"] = sorted({v for _, v in cands})
    if len(result["base_candidates"]) == 1:
        result["base"] = result["base_candidates"][0]
        result["base_keys"] = sorted(k for k, v in cands if v == result["base"])
    elif len(result["base_candidates"]) > 1:
        result["ambiguous"] = True

    items: list[dict] = []
    holders = [meta if isinstance(meta, dict) else None, doc]
    for holder in holders:
        if not isinstance(holder, dict):
            continue
        for ckey in CONTAINER_KEYS:
            val = holder.get(ckey)
            if val is None:
                continue
            if not isinstance(val, list) or not val:
                raise GateError("malformed provenance container %s" % ckey)
            where = "meta.%s" % ckey if holder is meta else ckey
            for e in val:
                items.append(_parse_input_entry(e, where))
    # a file literally named provenance.json whose root carries an `entries`
    # list of per-file {path, sha256, source_base} records is itself an input
    # manifest (ZSB-A12 shape); each entry pins its own source base
    if fname == "provenance.json":
        ents = doc.get("entries")
        if isinstance(ents, list):
            for e in ents:
                items.append(_parse_input_entry(e, "entries"))
    result["inputs"] = items
    return result


def _parse_input_entry(entry: object, where: str) -> dict:
    if not isinstance(entry, dict):
        raise GateError("malformed entry in %s" % where)
    pkeys = [k for k in PATH_KEYS if k in entry]
    hkeys = [k for k in HASH_KEYS if k in entry]
    if len(pkeys) != 1 or len(hkeys) != 1:
        raise GateError(
            "malformed entry in %s: need exactly one path key %s and one hash key %s"
            % (where, PATH_KEYS, HASH_KEYS)
        )
    pk, hk = pkeys[0], hkeys[0]
    pval, hval = entry[pk], entry[hk]
    if not isinstance(pval, str) or not pval:
        raise GateError("malformed path in %s" % where)
    if not isinstance(hval, str):
        raise GateError("malformed hash in %s" % where)
    if hk == "blob_sha1":
        if not SHA1_RE.match(hval):
            raise GateError("malformed blob_sha1 in %s" % where)
    elif not SHA256_RE.match(hval):
        raise GateError("malformed %s in %s" % (hk, where))
    ebase = entry.get("source_base")
    if ebase is not None and not (isinstance(ebase, str) and SHA40_RE.match(ebase)):
        raise GateError("malformed entry source_base in %s" % where)
    return {
        "container": where,
        "path_key": pk,
        "declared_path": pval,
        "hash_kind": hk,
        "declared_hash": hval,
        "entry_source_base": ebase,
    }


def parse_text_provenance(raw: bytes) -> dict:
    """Extract ``# source_base=<sha>`` comment headers from a text artifact."""
    text = raw.decode("utf-8", errors="replace")
    head = "\n".join(text.splitlines()[:HEADER_SCAN_LINES])
    found = sorted(set(HEADER_BASE_RE.findall(head)))
    return {
        "base": found[0] if len(found) == 1 else None,
        "base_keys": ["# source_base="] if len(found) == 1 else [],
        "base_candidates": found,
        "ambiguous": len(found) > 1,
        "inputs": [],
    }


# ------------------------------------------------------------------ freshness
def classify_declared_input(repo: str, main_head: str, spec: dict | None) -> dict:
    """Single comparison entry point (also used by the fixture self-test).

    ``spec=None`` -> ``unknown`` (provenance not mechanically parseable).
    Otherwise the declared path is resolved against its frozen base (hash
    verified), then compared path-for-path with the same path at main HEAD.
    """
    if spec is None:
        return {
            "declared_path": None,
            "resolved_repo_path": None,
            "resolution": None,
            "status": "unknown",
            "base_blob_sha1": None,
            "main_head_blob_sha1": None,
        }
    base = spec["entry_source_base"]
    roots = (
        ROOT_CANDIDATES_WEBREL
        if spec["path_key"] == "webRel"
        else ROOT_CANDIDATES_DEFAULT
    )
    matches = []
    for root in roots:
        repo_path = root + spec["declared_path"]
        oid = blob_oid(repo, base, repo_path)
        if oid is None:
            continue
        if spec["hash_kind"] == "blob_sha1":
            ok = oid == spec["declared_hash"]
        else:
            ok = sha256_hex(blob_bytes(repo, oid)) == spec["declared_hash"]
        if ok:
            matches.append((repo_path, oid))
    if not matches:
        existing = [r + spec["declared_path"] for r in roots
                    if blob_oid(repo, base, r + spec["declared_path"]) is not None]
        if existing:
            raise GateError(
                "declared input hash mismatch at frozen base %s for %s (exists as %s)"
                % (base, spec["declared_path"], existing)
            )
        raise GateError(
            "declared input missing at frozen base %s: %s (tried %s)"
            % (base, spec["declared_path"], list(roots))
        )
    if len(matches) > 1:
        # several candidate roots verify: mechanically ambiguous -> unknown
        return {
            "declared_path": spec["declared_path"],
            "resolved_repo_path": None,
            "resolution": "ambiguous",
            "status": "unknown",
            "base_blob_sha1": None,
            "main_head_blob_sha1": None,
        }
    repo_path, base_oid = matches[0]
    head_oid = blob_oid(repo, main_head, repo_path)
    if head_oid is None:
        status = "missing"
    elif head_oid == base_oid:
        status = "unchanged"
    else:
        status = "changed"
    return {
        "declared_path": spec["declared_path"],
        "resolved_repo_path": repo_path,
        "resolution": RESOLUTION_LABEL[repo_path[: -len(spec["declared_path"])]]
        if repo_path != spec["declared_path"]
        else "as-declared",
        "status": status,
        "base_blob_sha1": base_oid,
        "main_head_blob_sha1": head_oid,
    }


# ------------------------------------------------------------------ registries
def scan_inputs(repo: str, mailbox_base: str) -> dict:
    paths = []
    for scan in SCAN_PATHS:
        paths.extend(list_tree(repo, mailbox_base, scan))
    paths = sorted(set(paths))
    inputs = []
    for fpath in paths:
        oid = blob_oid(repo, mailbox_base, fpath)
        data = blob_bytes(repo, oid)
        inputs.append({"path": fpath, "sha256": sha256_hex(data)})
    return {"paths": paths, "inputs": inputs}


def build(repo: str, mailbox_base: str, main_head: str) -> dict:
    gate_repo_state(repo, mailbox_base, main_head)
    scan = scan_inputs(repo, mailbox_base)
    artifact_paths = [p for p in scan["paths"] if p.startswith(ROW_PREFIX)]
    receipt_paths = [p for p in scan["paths"] if p not in set(artifact_paths)]

    # reconcile with ls-tree before anything else
    for scan_dir, subset in ((SCAN_PATHS[0], artifact_paths), (SCAN_PATHS[1], receipt_paths)):
        listed = list_tree(repo, mailbox_base, scan_dir)
        if sorted(subset) != listed:
            raise GateError("row set does not reconcile with ls-tree of %s" % scan_dir)

    digest = hashlib.sha256()
    for item in scan["inputs"]:
        digest.update(("%s\n%s\n" % (item["path"], item["sha256"])).encode())

    rows = []
    comparisons = []
    unknown_files = []
    for fpath in artifact_paths:
        oid = blob_oid(repo, mailbox_base, fpath)
        data = blob_bytes(repo, oid)
        m = PRODUCER_RE.match(fpath)
        producer = m.group(1) if m else "unknown"
        if fpath.endswith(".json"):
            try:
                doc = json.loads(data)
            except ValueError as exc:
                raise GateError("malformed artifact JSON %s: %s" % (fpath, exc))
            prov = parse_json_provenance(doc, fpath.rsplit("/", 1)[-1])
        else:
            prov = parse_text_provenance(data)

        specs = []
        for entry in prov["inputs"]:
            ebase = entry["entry_source_base"] or prov["base"]
            if ebase is None:
                continue  # no base -> not comparable -> unknown at file level
            spec = dict(entry)
            spec["entry_source_base"] = ebase
            spec["source_base_scope"] = "entry" if entry["entry_source_base"] else "file"
            specs.append(spec)

        if prov["ambiguous"]:
            prov_status = "ambiguous"
        elif prov["base"] is None:
            prov_status = "none"
        elif not specs:
            prov_status = "base_only"
        else:
            prov_status = "parsed"

        counts = {s: 0 for s in STATUS_ORDER}
        declared = []
        for spec in specs:
            verdict = classify_declared_input(repo, main_head, spec)
            counts[verdict["status"]] += 1
            declared.append(
                {
                    "container": spec["container"],
                    "path_key": spec["path_key"],
                    "declared_path": spec["declared_path"],
                    "hash_kind": spec["hash_kind"],
                    "declared_hash": spec["declared_hash"],
                    "source_base": spec["entry_source_base"],
                    "source_base_scope": spec["source_base_scope"],
                    "resolved_repo_path": verdict["resolved_repo_path"],
                    "resolution": verdict["resolution"],
                }
            )
            comparisons.append(
                {
                    "artifact": fpath,
                    "producer": producer,
                    "declared_path": spec["declared_path"],
                    "path_key": spec["path_key"],
                    "hash_kind": spec["hash_kind"],
                    "declared_hash": spec["declared_hash"],
                    "source_base": spec["entry_source_base"],
                    "source_base_scope": spec["source_base_scope"],
                    "resolved_repo_path": verdict["resolved_repo_path"],
                    "resolution": verdict["resolution"],
                    "base_blob_sha1": verdict["base_blob_sha1"],
                    "main_head_blob_sha1": verdict["main_head_blob_sha1"],
                    "status": verdict["status"],
                }
            )

        comparable = sum(counts[s] for s in STATUS_ORDER if s != "unknown")
        if specs and comparable == 0:
            file_status = "unknown"
        elif specs:
            present = [s for s in STATUS_ORDER if counts[s] > 0]
            file_status = present[0] if len(present) == 1 else "mixed"
        else:
            file_status = "unknown"
        if file_status == "unknown":
            unknown_files.append(fpath)

        rows.append(
            {
                "producer": producer,
                "path": fpath,
                "size_bytes": len(data),
                "sha256": sha256_hex(data),
                "provenance": {
                    "status": prov_status,
                    "source_base": prov["base"],
                    "source_base_keys": prov["base_keys"],
                    "declared_input_count": len(specs),
                    "declared_inputs": declared,
                },
                "freshness": {
                    "unchanged": counts["unchanged"],
                    "changed": counts["changed"],
                    "missing": counts["missing"],
                    "unknown": counts["unknown"],
                    "status": file_status,
                },
            }
        )

    if len(rows) != len(artifact_paths):
        raise GateError("row count %d != artifact file count %d"
                        % (len(rows), len(artifact_paths)))
    comparisons.sort(key=lambda c: (c["artifact"], c["declared_path"], c["hash_kind"]))
    rows.sort(key=lambda r: r["path"])

    input_counts = {s: 0 for s in STATUS_ORDER}
    for c in comparisons:
        input_counts[c["status"]] += 1
    file_counts = {s: 0 for s in list(STATUS_ORDER) + ["mixed"]}
    for r in rows:
        file_counts[r["freshness"]["status"]] += 1
    prov_counts = {}
    for r in rows:
        prov_counts[r["provenance"]["status"]] = (
            prov_counts.get(r["provenance"]["status"], 0) + 1
        )

    meta = {
        "task_id": TASK_ID,
        "mailbox_base": mailbox_base,
        "main_head_compared": main_head,
        "main_head_source": "origin/main verified by run.sh via git rev-parse "
        "(run aborts on drift); commit object existence re-verified in-tool",
        "accepted_input_definition": (
            "every git-tracked blob under zcode_docs/artifacts/** and "
            "zcode_docs/receipts/** at the mailbox base (git ls-tree at that "
            "commit, content read from the object store)"
        ),
        "row_scope": "one row per accepted artifact file (zcode_docs/artifacts/**)",
        "input_files": scan["inputs"],
        "input_file_count": len(scan["inputs"]),
        "artifact_file_count": len(artifact_paths),
        "receipt_file_count": len(receipt_paths),
        "inputs_sha256": digest.hexdigest(),
        "inputs_sha256_model": "sha256 over sorted 'path\\n<file-sha256>\\n' records",
        "distinct_source_bases": sorted(
            {r["provenance"]["source_base"] for r in rows
             if r["provenance"]["source_base"]}
        ),
        "main_head_zcode_docs_tracked_files": len(
            list_tree(repo, main_head, "zcode_docs")
        ),
        "provenance_parse_rules": {
            "base_keys": list(BASE_KEYS),
            "base_containers": ["<root>", "meta", "provenance", "meta.provenance"],
            "text_header": "# source_base=<40-hex> within first %d lines" % HEADER_SCAN_LINES,
            "declared_input_containers": list(CONTAINER_KEYS)
            + ["entries (file named provenance.json)"],
            "path_keys": list(PATH_KEYS),
            "hash_keys": list(HASH_KEYS),
            "repo_root_candidates": list(ROOT_CANDIDATES_DEFAULT),
            "resolution_rule": (
                "declared path resolved against its frozen base by trying root "
                "candidates in the fixed order and keeping the unique candidate "
                "whose blob hash equals the declared hash; no verifying candidate "
                "fails the gate; several verifying candidates are recorded unknown"
            ),
            "unparsed": (
                "artifacts without a recognised provenance container are recorded "
                "unknown; intent is never derived"
            ),
        },
        "freshness_status_model": (
            "per declared input: same path at declared source base vs the same "
            "path at main_head_compared -> unchanged (equal blob) / changed "
            "(both present, different blob) / missing (absent at main head) / "
            "unknown (provenance not mechanically parseable). File-level status "
            "is the single status when all its comparable inputs agree, else "
            "'mixed'; files with no comparable declared inputs are 'unknown'. "
            "Statuses only - no validity or readiness judgement."
        ),
        "counts": {
            "rows": len(rows),
            "producers": len({r["producer"] for r in rows}),
            "provenance_status": prov_counts,
            "file_freshness_status": file_counts,
            "declared_inputs": len(comparisons),
            "declared_input_status": input_counts,
        },
    }
    return {
        "meta": meta,
        "rows": rows,
        "comparisons": comparisons,
        "unknown_files": unknown_files,
    }


# ------------------------------------------------------------------- emitting
TSV_COLUMNS = (
    "producer",
    "path",
    "size_bytes",
    "sha256",
    "source_base",
    "provenance_status",
    "declared_inputs",
    "freshness_unchanged",
    "freshness_changed",
    "freshness_missing",
    "freshness_unknown",
    "freshness_status",
)


def tsv_field(value) -> str:
    if value is None:
        return ""
    text = str(value)
    if "\t" in text or "\n" in text or "\r" in text:
        raise GateError("TSV field contains tab/newline: %r" % text)
    return text


def render_tsv(rows: list[dict]) -> str:
    lines = ["\t".join(TSV_COLUMNS)]
    for r in rows:
        p, fr = r["provenance"], r["freshness"]
        fields = [
            r["producer"],
            r["path"],
            r["size_bytes"],
            r["sha256"],
            p["source_base"] or "",
            p["status"],
            p["declared_input_count"],
            fr["unchanged"],
            fr["changed"],
            fr["missing"],
            fr["unknown"],
            fr["status"],
        ]
        row = [tsv_field(f) for f in fields]
        if len(row) != len(TSV_COLUMNS):
            raise GateError("ragged TSV row for %s" % r["path"])
        if row[-1] == "":
            raise GateError("empty terminal TSV field for %s" % r["path"])
        lines.append("\t".join(row))
    return "\n".join(lines) + "\n"


def dump_json(obj: object) -> str:
    return json.dumps(obj, ensure_ascii=False, indent=2, sort_keys=True) + "\n"


def write_outputs(out_dir: str, built: dict) -> None:
    os.makedirs(out_dir, exist_ok=True)
    registry = {"meta": built["meta"], "rows": built["rows"]}
    freshness = {
        "meta": built["meta"],
        "status_counts": built["meta"]["counts"]["declared_input_status"],
        "file_status_counts": built["meta"]["counts"]["file_freshness_status"],
        "comparisons": built["comparisons"],
        "unknown_provenance_files": built["unknown_files"],
    }
    payloads = {
        "registry.json": dump_json(registry),
        "registry.tsv": render_tsv(built["rows"]),
        "freshness.json": dump_json(freshness),
    }
    # final in-memory validation before a single byte hits disk
    for name, text in payloads.items():
        if text.endswith("\t\n") or "\t\n" in text:
            raise GateError("trailing tab in %s" % name)
    parsed = json.loads(payloads["registry.json"])
    if len(parsed["rows"]) != built["meta"]["counts"]["rows"]:
        raise GateError("registry.json row count mismatch")
    tsv_lines = payloads["registry.tsv"].splitlines()
    if len(tsv_lines) != built["meta"]["counts"]["rows"] + 1:
        raise GateError("registry.tsv row count mismatch")
    for line in tsv_lines:
        if line.count("\t") != len(TSV_COLUMNS) - 1:
            raise GateError("ragged TSV row")
    for name, text in payloads.items():
        with open(os.path.join(out_dir, name), "w", encoding="utf-8") as fh:
            fh.write(text)


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox-base", required=True)
    ap.add_argument("--main-head", required=True)
    ap.add_argument("--out", required=True)
    ns = ap.parse_args()
    try:
        built = build(ns.repo, ns.mailbox_base, ns.main_head)
        write_outputs(ns.out, built)
    except GateError as exc:
        sys.stderr.write("ZSB-F01 provenance gate FAILED: %s\n" % exc)
        return 1
    summary = built["meta"]["counts"]
    print(json.dumps({"task_id": TASK_ID, "counts": summary}, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
