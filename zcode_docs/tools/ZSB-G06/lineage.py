#!/usr/bin/env python3
"""ZSB-G06 — Accepted artifact lineage delta (mailbox tree vs the ZSB-F01 snapshot).

Pure data processing (python3 stdlib only). Everything is read from the git
object store via read-only plumbing (``ls-tree`` / ``cat-file`` /
``rev-parse`` / ``merge-base`` / ``diff`` / ``status``); the working tree is
never a source of truth and no ref is ever modified.

View built here:

* **Delta** — every git-tracked path under ``zcode_docs/artifacts/**`` and
  ``zcode_docs/receipts/**`` at the frozen mailbox commit ``ca797b8`` is
  compared, path-for-path and sha256-for-sha256, with the accepted ZSB-F01
  snapshot (``zcode_docs/artifacts/ZSB-F01/registry.json`` ->
  ``meta.input_files``, itself re-verified at F01's declared mailbox base).
  Classification per path: ``added`` / ``removed`` / ``unchanged`` /
  ``changed``; accepted Batch F additions are distinguished mechanically by
  the producer task ID parsed from the path (``ZSB-Fnn``), never by name
  guesses.
* **Forward lineage** — one record per tracked path at the mailbox commit
  with its producer task ID (parsed from the path), its blob/sha256/size,
  its F01-snapshot presence and its declared inputs. Declared-input edges
  come from exactly two mechanical sources, each labelled per edge:
  ``zsb-f01-registry-row`` — the declared inputs of the accepted F01
  registry rows, taken verbatim (never re-interpreted); and
  ``zsb-g06-mailbox-parse`` — the same fixed F01 allow-list provenance rules
  re-applied to artifact files that are NOT in the F01 snapshot. A
  recognised declared-input container that no recognised base key pins is
  preserved verbatim as an *unresolved* declaration (status
  ``declared_unresolved``); it is never joined by guessing a base.
* **Reverse lineage** — per resolved input repo path, the list of consuming
  artifacts (forward and reverse edge counts must agree exactly, and are
  asserted during the build).

Provenance parse rules = the ZSB-F01 allow-list, re-implemented verbatim
(base keys ``source_base``/``source_base_commit``/``source_commit``/
``base_commit``/``commit`` in containers ``<root>``/``meta``/``provenance``/
``meta.provenance``; text ``# source_base=<40-hex>`` in the first 10 lines;
declared-input containers ``input_files``/``source_files`` (root or meta)
and ``entries`` in a file literally named ``provenance.json``; exactly one
path key ``path``/``webRel`` and one hash key ``sha256``/``sha``/
``blob_sha1`` per entry; resolution against the declared frozen base by
root candidates ``""``, ``web/``, ``zcode_docs/`` — ``web/`` only for
``webRel`` — keeping the unique candidate whose blob hash equals the
declared hash). Anything outside the allow-list is recorded honestly
(``none`` / ``base_only``); intent is never derived.

Provenance gate — all verified BEFORE any output byte is written (on failure
the process exits non-zero and writes nothing):

1. the passed mailbox commit exists, is an ancestor of ``HEAD``, and no path
   under the scan prefixes changed between it and ``HEAD`` except this
   task's own outputs;
2. the working tree is clean outside this task's own tool/artifact/receipt
   paths;
3. every scanned path's ``HEAD`` blob equals its mailbox-commit blob;
4. both declared frozen inputs (ZSB-F01 registry.json + freshness.json) are
   present at the mailbox commit, parse as JSON, and hash exactly to the
   frozen sha256 values;
5. the two F01 inputs agree mechanically (equal meta blocks; row/comparison
   counts; declared-input ledger reconciles between the two files;
   ``main_head_compared`` equals this task's frozen read-only source base);
   and F01's own snapshot claim is re-verified at F01's declared mailbox
   base (every ``meta.input_files`` path exists there with the declared
   sha256, and F01's ``inputs_sha256`` digest recomputes);
6. every path classified exactly once; forward/reverse lineage edge counts
   agree.

Determinism — no wall-clock, no host paths, no environment reads, no map
iteration order: every collection is explicitly sorted and JSON is emitted
with ``sort_keys=True`` and a trailing newline.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys

TASK_ID = "ZSB-G06"

# frozen facts (asserted, never discovered at run time; run.sh passes the
# mailbox commit, selftest.sh may pass other commits to prove rejection)
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
MAILBOX_COMMIT = "ca797b86661a501ec52a2206d69280186d3ec42c"
F01_REGISTRY_PATH = "zcode_docs/artifacts/ZSB-F01/registry.json"
F01_FRESHNESS_PATH = "zcode_docs/artifacts/ZSB-F01/freshness.json"
F01_REGISTRY_SHA256 = (
    "1a903e483020b60aed477cbe2614da8be21f52d56e70375deafbf342d8fb4ba1"
)
F01_FRESHNESS_SHA256 = (
    "c9fe4174b1eb9e393858d9d46ffdc1c2a816bda689b8c22ec69a3d9471115579"
)

SCAN_PATHS = ("zcode_docs/artifacts", "zcode_docs/receipts")
ARTIFACT_PREFIX = "zcode_docs/artifacts/"
RECEIPT_PREFIX = "zcode_docs/receipts/"
# this task's own paths are the only ones exempt from the cleanliness checks
SELF_EXEMPT_PREFIXES = (
    "zcode_docs/tools/ZSB-G06/",
    "zcode_docs/artifacts/ZSB-G06/",
)
SELF_EXEMPT_PATHS = ("zcode_docs/receipts/ZSB-G06.md",)

ARTIFACT_PRODUCER_RE = re.compile(r"^zcode_docs/artifacts/(ZSB-[A-Z][0-9]{2})/")
RECEIPT_PRODUCER_RE = re.compile(r"^zcode_docs/receipts/(ZSB-[A-Z][0-9]{2})\.md$")
BATCH_F_RE = re.compile(r"^ZSB-F[0-9]{2}$")
SHA40_RE = re.compile(r"^[0-9a-f]{40}$")
SHA256_RE = re.compile(r"^[0-9a-f]{64}$")
HEADER_BASE_RE = re.compile(r"^#\s*source_base=([0-9a-f]{40})\s*$", re.M)
HEADER_SCAN_LINES = 10

# ---- ZSB-F01 provenance allow-list (verbatim, see module docstring) ----
BASE_KEYS = (
    "source_base",
    "source_base_commit",
    "source_commit",
    "base_commit",
    "commit",
)
CONTAINER_KEYS = ("input_files", "source_files")
PATH_KEYS = ("path", "webRel")
HASH_KEYS = ("sha256", "sha", "blob_sha1")
ROOT_CANDIDATES_DEFAULT = ("", "web/", "zcode_docs/")
ROOT_CANDIDATES_WEBREL = ("web/",)
RESOLUTION_LABEL = {
    "": "as-declared",
    "web/": "web-prefixed",
    "zcode_docs/": "zcode_docs-prefixed",
}

# G06 lineage statuses (superset of F01's provenance statuses; the extra
# `declared_unresolved` preserves recognised-container declarations that no
# recognised base pins, instead of silently dropping them)
LINEAGE_STATUS_ORDER = (
    "parsed",
    "base_only",
    "declared_unresolved",
    "ambiguous",
    "none",
)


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


class Trees:
    """Read-only path->blob-oid maps and blob contents, cached per commit."""

    def __init__(self, repo: str) -> None:
        self.repo = repo
        self._trees: dict[str, dict[str, str]] = {}
        self._blobs: dict[str, bytes] = {}
        self._sha256: dict[str, str] = {}

    def tree(self, commit: str) -> dict[str, str]:
        if commit not in self._trees:
            out = git(self.repo, ["ls-tree", "-r", "--full-tree", commit])
            mapping: dict[str, str] = {}
            for line in out.decode().splitlines():
                if not line.strip():
                    continue
                meta, fpath = line.split("\t", 1)
                _mode, otype, oid = meta.split()
                if otype == "blob":
                    mapping[fpath] = oid
            self._trees[commit] = mapping
        return self._trees[commit]

    def blob(self, oid: str) -> bytes:
        if oid not in self._blobs:
            self._blobs[oid] = git(self.repo, ["cat-file", "blob", oid])
        return self._blobs[oid]

    def sha256(self, oid: str) -> str:
        if oid not in self._sha256:
            self._sha256[oid] = hashlib.sha256(self.blob(oid)).hexdigest()
        return self._sha256[oid]


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


# ------------------------------------------------------------- provenance gate
def gate_repo_state(repo: str, trees: Trees, mailbox_commit: str, head: str) -> None:
    if git(repo, ["cat-file", "-e", mailbox_commit + "^{commit}"], check=False) is None:
        raise GateError("mailbox commit %s missing from object store" % mailbox_commit)
    if git(repo, ["merge-base", "--is-ancestor", mailbox_commit, head],
           check=False) is None:
        raise GateError(
            "mailbox commit %s is not an ancestor of HEAD %s" % (mailbox_commit, head)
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

    drifted = []
    for scan in SCAN_PATHS:
        out = git(repo, ["diff", "--name-only", mailbox_commit, head, "--", scan])
        for fpath in [ln for ln in out.decode().splitlines() if ln.strip()]:
            if fpath.startswith(SELF_EXEMPT_PREFIXES) or fpath in SELF_EXEMPT_PATHS:
                continue
            drifted.append(fpath)
    if drifted:
        raise GateError(
            "accepted inputs modified between mailbox commit %s and HEAD: %s"
            % (mailbox_commit, sorted(drifted))
        )

    mailbox_tree = trees.tree(mailbox_commit)
    head_tree = trees.tree(head)
    for fpath in scan_paths(mailbox_tree):
        if head_tree.get(fpath) != mailbox_tree[fpath]:
            raise GateError("pinned blob drift for %s between mailbox commit and HEAD"
                            % fpath)

    if git(repo, ["cat-file", "-e", SOURCE_BASE + "^{commit}"], check=False) is None:
        raise GateError("frozen source base %s missing from object store" % SOURCE_BASE)


def scan_paths(tree: dict[str, str]) -> list[str]:
    return sorted(
        p for p in tree
        if p.startswith(ARTIFACT_PREFIX) or p.startswith(RECEIPT_PREFIX)
    )


# ------------------------------------------------------- frozen F01 input gate
def load_f01_inputs(repo: str, trees: Trees, mailbox_commit: str) -> tuple[dict, dict]:
    """Read + hash-verify + parse both frozen F01 inputs at the mailbox commit."""
    docs = []
    for path, want in (
        (F01_REGISTRY_PATH, F01_REGISTRY_SHA256),
        (F01_FRESHNESS_PATH, F01_FRESHNESS_SHA256),
    ):
        oid = trees.tree(mailbox_commit).get(path)
        if oid is None:
            raise GateError("frozen input missing at mailbox commit: %s" % path)
        data = trees.blob(oid)
        got = sha256_hex(data)
        if got != want:
            raise GateError(
                "frozen input hash mismatch for %s: %s != declared %s"
                % (path, got, want)
            )
        try:
            doc = json.loads(data)
        except ValueError as exc:
            raise GateError("frozen input %s is malformed JSON: %s" % (path, exc))
        if not isinstance(doc, dict) or not isinstance(doc.get("meta"), dict):
            raise GateError("frozen input %s has no meta object" % path)
        docs.append(doc)
    return docs[0], docs[1]


def check_f01_consistency(registry: dict, freshness: dict) -> None:
    """Mechanical agreement between the two declared F01 inputs."""
    rmeta, fmeta = registry["meta"], freshness["meta"]
    if rmeta != fmeta:
        raise GateError("F01 registry.meta and freshness.meta disagree")
    if rmeta.get("task_id") != "ZSB-F01":
        raise GateError("F01 meta.task_id is %r" % rmeta.get("task_id"))
    if rmeta.get("main_head_compared") != SOURCE_BASE:
        raise GateError(
            "F01 meta.main_head_compared %r != ZSB-G06 frozen source base %s"
            % (rmeta.get("main_head_compared"), SOURCE_BASE)
        )
    files = rmeta.get("input_files")
    if not isinstance(files, list):
        raise GateError("F01 meta.input_files is not a list")
    if rmeta.get("input_file_count") != len(files):
        raise GateError(
            "F01 meta.input_file_count %r != len(input_files) %d"
            % (rmeta.get("input_file_count"), len(files))
        )
    rows = registry.get("rows")
    if not isinstance(rows, list):
        raise GateError("F01 registry rows is not a list")
    counts = rmeta.get("counts") or {}
    if counts.get("rows") != len(rows):
        raise GateError("F01 meta.counts.rows %r != len(rows) %d"
                        % (counts.get("rows"), len(rows)))
    if rmeta.get("artifact_file_count") != len(rows):
        raise GateError("F01 meta.artifact_file_count != len(rows)")
    comparisons = freshness.get("comparisons")
    if not isinstance(comparisons, list):
        raise GateError("F01 freshness comparisons is not a list")
    declared_total = sum(
        (r.get("provenance") or {}).get("declared_input_count", 0) for r in rows
    )
    if counts.get("declared_inputs") != len(comparisons):
        raise GateError("F01 meta.counts.declared_inputs != len(comparisons)")
    if declared_total != len(comparisons):
        raise GateError(
            "sum of F01 row declared_input_count %d != freshness comparisons %d"
            % (declared_total, len(comparisons))
        )
    # the declared-input ledger must agree file-for-file between the two inputs
    by_row = []
    for r in rows:
        for e in (r.get("provenance") or {}).get("declared_inputs", []):
            by_row.append((
                r["path"], e.get("declared_path"), e.get("hash_kind"),
                e.get("declared_hash"), e.get("source_base"),
                e.get("resolved_repo_path"),
            ))
    by_cmp = [
        (c.get("artifact"), c.get("declared_path"), c.get("hash_kind"),
         c.get("declared_hash"), c.get("source_base"), c.get("resolved_repo_path"))
        for c in comparisons
    ]
    if sorted(by_row) != sorted(by_cmp):
        raise GateError(
            "F01 registry rows and freshness comparisons disagree on the "
            "declared-input ledger"
        )


def verify_f01_snapshot(repo: str, trees: Trees, registry: dict) -> dict:
    """Re-verify F01's own snapshot claim at F01's declared mailbox base."""
    rmeta = registry["meta"]
    base = rmeta.get("mailbox_base")
    if not (isinstance(base, str) and SHA40_RE.match(base)):
        raise GateError("F01 meta.mailbox_base is not a 40-hex commit: %r" % base)
    if git(repo, ["cat-file", "-e", base + "^{commit}"], check=False) is None:
        raise GateError("F01 declared mailbox base %s missing from object store"
                        % base)
    base_tree = trees.tree(base)
    files = rmeta["input_files"]
    digest = hashlib.sha256()
    for item in files:
        if not isinstance(item, dict) or not isinstance(item.get("path"), str):
            raise GateError("malformed F01 meta.input_files entry: %r" % (item,))
        oid = base_tree.get(item["path"])
        if oid is None:
            raise GateError(
                "F01 snapshot path missing at F01 mailbox base %s: %s"
                % (base, item["path"])
            )
        got = trees.sha256(oid)
        if got != item.get("sha256"):
            raise GateError(
                "F01 snapshot hash mismatch at F01 mailbox base %s for %s: %s != %r"
                % (base, item["path"], got, item.get("sha256"))
            )
        digest.update(("%s\n%s\n" % (item["path"], item["sha256"])).encode())
    if digest.hexdigest() != rmeta.get("inputs_sha256"):
        raise GateError(
            "F01 meta.inputs_sha256 %r does not recompute (%s)"
            % (rmeta.get("inputs_sha256"), digest.hexdigest())
        )
    return {
        "mailbox_base": base,
        "input_file_count": len(files),
        "inputs_sha256": digest.hexdigest(),
        "artifact_file_count": rmeta.get("artifact_file_count"),
        "receipt_file_count": rmeta.get("receipt_file_count"),
    }


# ------------------------------------------------------------ provenance parse
def parse_json_provenance(doc: object, fname: str) -> dict:
    """F01 allow-list: embedded base + declared inputs from a JSON artifact."""
    result = {
        "base": None,
        "base_keys": [],
        "base_candidates": [],
        "ambiguous": False,
        "inputs": [],
        "container_keys": [],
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
            result["container_keys"].append(where)
            for e in val:
                items.append(_parse_input_entry(e, where))
    if fname == "provenance.json":
        ents = doc.get("entries")
        if isinstance(ents, list):
            result["container_keys"].append("entries")
            for e in ents:
                items.append(_parse_input_entry(e, "entries"))
    result["container_keys"] = sorted(set(result["container_keys"]))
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
        if not SHA40_RE.match(hval):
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
    """F01 allow-list: ``# source_base=<sha>`` comment headers (text files)."""
    text = raw.decode("utf-8", errors="replace")
    head = "\n".join(text.splitlines()[:HEADER_SCAN_LINES])
    found = sorted(set(HEADER_BASE_RE.findall(head)))
    return {
        "base": found[0] if len(found) == 1 else None,
        "base_keys": ["# source_base="] if len(found) == 1 else [],
        "base_candidates": found,
        "ambiguous": len(found) > 1,
        "inputs": [],
        "container_keys": [],
    }


def resolve_declared_input(trees: Trees, spec: dict) -> dict:
    """Resolve a declared input at its frozen base (hash-verified, F01 rule).

    Missing / hash-mismatched declarations fail the gate; several verifying
    root candidates are mechanically ambiguous and preserved unresolved.
    """
    base = spec["entry_source_base"]
    roots = (
        ROOT_CANDIDATES_WEBREL
        if spec["path_key"] == "webRel"
        else ROOT_CANDIDATES_DEFAULT
    )
    matches = []
    for root in roots:
        repo_path = root + spec["declared_path"]
        oid = trees.tree(base).get(repo_path)
        if oid is None:
            continue
        if spec["hash_kind"] == "blob_sha1":
            ok = oid == spec["declared_hash"]
        else:
            ok = trees.sha256(oid) == spec["declared_hash"]
        if ok:
            matches.append((repo_path, oid))
    if not matches:
        existing = [
            r + spec["declared_path"] for r in roots
            if trees.tree(base).get(r + spec["declared_path"]) is not None
        ]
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
        return {"resolved_repo_path": None, "resolution": "ambiguous", "base_blob_sha1": None}
    repo_path, base_oid = matches[0]
    prefix = repo_path[: -len(spec["declared_path"])]
    return {
        "resolved_repo_path": repo_path,
        "resolution": RESOLUTION_LABEL.get(prefix, "as-declared"),
        "base_blob_sha1": base_oid,
    }


# ------------------------------------------------------------------ build
def producer_of(path: str) -> str:
    m = ARTIFACT_PRODUCER_RE.match(path)
    if m:
        return m.group(1)
    m = RECEIPT_PRODUCER_RE.match(path)
    if m:
        return m.group(1)
    return "unknown"


def build(repo: str, mailbox_commit: str) -> dict:
    trees = Trees(repo)
    head = git(repo, ["rev-parse", "HEAD"]).decode().strip()
    gate_repo_state(repo, trees, mailbox_commit, head)

    registry, freshness = load_f01_inputs(repo, trees, mailbox_commit)
    check_f01_consistency(registry, freshness)
    snapshot_meta = verify_f01_snapshot(repo, trees, registry)

    snapshot = {
        item["path"]: item["sha256"] for item in registry["meta"]["input_files"]
    }
    rows_by_path = {row["path"]: row for row in registry["rows"]}

    mailbox_tree = trees.tree(mailbox_commit)
    mailbox_paths = scan_paths(mailbox_tree)
    mailbox = {}
    for p in mailbox_paths:
        oid = mailbox_tree[p]
        mailbox[p] = {
            "blob_sha1": oid,
            "sha256": trees.sha256(oid),
            "size_bytes": len(trees.blob(oid)),
        }

    # ---- delta (every path classified exactly once) ----
    delta_records = []
    delta_counts = {"added": 0, "removed": 0, "unchanged": 0, "changed": 0}
    batch_f_additions = 0
    added_by_producer: dict[str, int] = {}
    for path in sorted(set(mailbox) | set(snapshot)):
        in_mbox, in_snap = path in mailbox, path in snapshot
        producer = producer_of(path)
        kind = (
            "artifact" if path.startswith(ARTIFACT_PREFIX)
            else "receipt" if path.startswith(RECEIPT_PREFIX)
            else "other"
        )
        rec = {
            "path": path,
            "kind": kind,
            "producer_task_id": producer,
            "in_mailbox_tree": in_mbox,
            "in_f01_snapshot": in_snap,
            "snapshot_sha256": snapshot.get(path),
            "mailbox_sha256": mailbox[path]["sha256"] if in_mbox else None,
            "mailbox_blob_sha1": mailbox[path]["blob_sha1"] if in_mbox else None,
        }
        if in_mbox and not in_snap:
            status = "added"
        elif in_snap and not in_mbox:
            status = "removed"
        elif mailbox[path]["sha256"] == snapshot[path]:
            status = "unchanged"
        else:
            status = "changed"
        rec["status"] = status
        rec["batch_f_addition"] = bool(
            status == "added" and BATCH_F_RE.match(producer)
        )
        delta_counts[status] += 1
        if rec["batch_f_addition"]:
            batch_f_additions += 1
        if status == "added":
            key = "%s|%s" % (producer, kind)
            added_by_producer[key] = added_by_producer.get(key, 0) + 1
        delta_records.append(rec)
    if sum(delta_counts.values()) != len(delta_records):
        raise GateError("delta classification is not one-to-one")

    # ---- forward lineage ----
    lineage_records = []
    forward_edges: list[dict] = []
    unresolved_records: list[dict] = []
    status_counts = {s: 0 for s in LINEAGE_STATUS_ORDER}
    producer_index: dict[str, dict] = {}

    for path in mailbox_paths:
        producer = producer_of(path)
        info = mailbox[path]
        base_rec = {
            "path": path,
            "kind": (
                "artifact" if path.startswith(ARTIFACT_PREFIX)
                else "receipt" if path.startswith(RECEIPT_PREFIX)
                else "other"
            ),
            "producer_task_id": producer,
            "mailbox_blob_sha1": info["blob_sha1"],
            "mailbox_sha256": info["sha256"],
            "size_bytes": info["size_bytes"],
            "f01_snapshot_present": path in snapshot,
            "f01_snapshot_sha256": snapshot.get(path),
            "delta_status": next(
                r["status"] for r in delta_records if r["path"] == path
            ),
        }
        pidx = producer_index.setdefault(
            producer,
            {
                "producer_task_id": producer,
                "artifact_files": 0,
                "receipt_files": 0,
                "other_files": 0,
                "resolved_input_edges": 0,
                "unresolved_declared_inputs": 0,
                "lineage_status_counts": {s: 0 for s in LINEAGE_STATUS_ORDER},
            },
        )
        pidx[
            "artifact_files" if base_rec["kind"] == "artifact"
            else "receipt_files" if base_rec["kind"] == "receipt"
            else "other_files"
        ] += 1

        edges = []
        unresolved = []
        lineage_source = None
        source_base = None
        container_keys: list[str] = []

        if base_rec["kind"] != "artifact":
            # receipts: no mechanical declared-input parse rule exists (F01's
            # row scope is artifacts only) -> recorded honestly as none
            lineage_status = "none"
        elif path in rows_by_path and rows_by_path[path].get("sha256") == info["sha256"]:
            row = rows_by_path[path]
            prov = row.get("provenance") or {}
            lineage_source = "zsb-f01-registry-row"
            source_base = prov.get("source_base")
            for e in prov.get("declared_inputs", []):
                edge = {
                    "consumer": path,
                    "consumer_producer_task_id": producer,
                    "lineage_source": lineage_source,
                    "container": e.get("container"),
                    "path_key": e.get("path_key"),
                    "declared_path": e.get("declared_path"),
                    "hash_kind": e.get("hash_kind"),
                    "declared_hash": e.get("declared_hash"),
                    "source_base": e.get("source_base"),
                    "source_base_scope": e.get("source_base_scope"),
                    "resolved_repo_path": e.get("resolved_repo_path"),
                    "resolution": e.get("resolution"),
                }
                if e.get("resolved_repo_path") is None:
                    unresolved.append(edge)
                else:
                    edges.append(edge)
            declared_count = prov.get("declared_input_count", len(edges) + len(unresolved))
            if declared_count != len(edges) + len(unresolved):
                raise GateError(
                    "F01 row declared_input_count %r != edge count %d for %s"
                    % (declared_count, len(edges) + len(unresolved), path)
                )
            lineage_status = "parsed" if (edges or unresolved) else (
                prov.get("status") or "none"
            )
        else:
            # not in the F01 snapshot (or its bytes changed): apply the same
            # fixed F01 allow-list parse to the mailbox blob
            raw = trees.blob(info["blob_sha1"])
            if path.endswith(".json"):
                try:
                    doc = json.loads(raw)
                except ValueError as exc:
                    raise GateError("malformed artifact JSON %s: %s" % (path, exc))
                prov = parse_json_provenance(doc, path.rsplit("/", 1)[-1])
            else:
                prov = parse_text_provenance(raw)
            lineage_source = "zsb-g06-mailbox-parse"
            container_keys = prov["container_keys"]
            base = prov["base"]
            source_base = base

            if prov["ambiguous"]:
                lineage_status = "ambiguous"
            elif base is None and not prov["inputs"]:
                # no recognised container yielded entries (a recognised
                # container always yields entries) -> honestly none
                lineage_status = "none"
            elif base is None and prov["inputs"]:
                # recognised container, no recognised base: preserve every
                # declared entry verbatim, unresolved (never guess a base)
                lineage_status = "declared_unresolved"
                for entry in prov["inputs"]:
                    unresolved.append({
                        "consumer": path,
                        "consumer_producer_task_id": producer,
                        "lineage_source": lineage_source,
                        "container": entry["container"],
                        "path_key": entry["path_key"],
                        "declared_path": entry["declared_path"],
                        "hash_kind": entry["hash_kind"],
                        "declared_hash": entry["declared_hash"],
                        "source_base": None,
                        "source_base_scope": None,
                        "resolved_repo_path": None,
                        "resolution": "no_recognized_source_base",
                    })
            else:
                specs = []
                for entry in prov["inputs"]:
                    ebase = entry["entry_source_base"] or base
                    if ebase is None:
                        continue
                    spec = dict(entry)
                    spec["entry_source_base"] = ebase
                    spec["source_base_scope"] = (
                        "entry" if entry["entry_source_base"] else "file"
                    )
                    specs.append(spec)
                if specs:
                    lineage_status = "parsed"
                    for spec in specs:
                        verdict = resolve_declared_input(trees, spec)
                        edge = {
                            "consumer": path,
                            "consumer_producer_task_id": producer,
                            "lineage_source": lineage_source,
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
                        if verdict["resolved_repo_path"] is None:
                            unresolved.append(edge)
                        else:
                            edges.append(edge)
                else:
                    lineage_status = "base_only"

        status_counts[lineage_status] = status_counts.get(lineage_status, 0) + 1
        pidx["lineage_status_counts"][lineage_status] = (
            pidx["lineage_status_counts"].get(lineage_status, 0) + 1
        )
        pidx["resolved_input_edges"] += len(edges)
        pidx["unresolved_declared_inputs"] += len(unresolved)

        # presence of each resolved input path in the mailbox tree
        declared_inputs = []
        for edge in edges:
            oid = mailbox_tree.get(edge["resolved_repo_path"])
            edge = dict(edge)
            edge["input_mailbox_blob_sha1"] = oid
            edge["input_present_at_mailbox_commit"] = oid is not None
            declared_inputs.append(edge)
        forward_edges.extend(declared_inputs)
        for edge in unresolved:
            unresolved_records.append(edge)

        lineage_records.append({
            **base_rec,
            "lineage": {
                "status": lineage_status,
                "lineage_source": lineage_source,
                "source_base": source_base,
                "provenance_containers": sorted(container_keys),
                "declared_input_count": len(declared_inputs) + len(unresolved),
                "resolved_input_count": len(declared_inputs),
                "unresolved_input_count": len(unresolved),
                "declared_inputs": sorted(
                    declared_inputs,
                    key=lambda e: (
                        e["declared_path"], e["declared_hash"], e["container"] or ""
                    ),
                ),
                "unresolved_declared_inputs": sorted(
                    unresolved,
                    key=lambda e: (
                        e["declared_path"], e["declared_hash"], e["container"] or ""
                    ),
                ),
            },
        })

    # ---- reverse lineage (forward/reverse counts must agree) ----
    reverse_map: dict[str, list[dict]] = {}
    for edge in forward_edges:
        reverse_map.setdefault(edge["resolved_repo_path"], []).append(edge)
    reverse_inputs = []
    for input_path in sorted(reverse_map):
        consumers = sorted(
            reverse_map[input_path],
            key=lambda e: (
                e["consumer"], e["declared_path"], e["declared_hash"]
            ),
        )
        reverse_inputs.append({
            "input_repo_path": input_path,
            "consumer_count": len(consumers),
            "consumers": [
                {k: v for k, v in c.items() if k != "resolved_repo_path"}
                for c in consumers
            ],
        })
    reverse_edge_total = sum(r["consumer_count"] for r in reverse_inputs)
    if reverse_edge_total != len(forward_edges):
        raise GateError(
            "forward edges %d != reverse edges %d" % (len(forward_edges), reverse_edge_total)
        )

    # ---- meta ----
    artifact_count = sum(1 for p in mailbox_paths if p.startswith(ARTIFACT_PREFIX))
    receipt_count = sum(1 for p in mailbox_paths if p.startswith(RECEIPT_PREFIX))
    frozen_inputs = []
    for path, want in (
        (F01_REGISTRY_PATH, F01_REGISTRY_SHA256),
        (F01_FRESHNESS_PATH, F01_FRESHNESS_SHA256),
    ):
        oid = mailbox_tree[path]
        frozen_inputs.append({
            "path": path,
            "declared_sha256": want,
            "mailbox_sha256": trees.sha256(oid),
            "mailbox_blob_sha1": oid,
            "status": "present_hash_verified",
        })
    meta = {
        "task_id": TASK_ID,
        "source_base_commit": SOURCE_BASE,
        "mailbox_commit": mailbox_commit,
        "scope": (
            "every git-tracked path under zcode_docs/artifacts/** and "
            "zcode_docs/receipts/** at the mailbox commit (git ls-tree -r, "
            "content read from the object store)"
        ),
        "frozen_inputs": frozen_inputs,
        "frozen_input_status_model": (
            "each declared frozen input must be present at the mailbox commit "
            "and hash exactly to its declared sha256 (any mismatch, missing "
            "file or malformed JSON aborts with no output)"
        ),
        "f01_snapshot": {
            "source_artifact": F01_REGISTRY_PATH,
            "source_field": "meta.input_files",
            "source_sha256": F01_REGISTRY_SHA256,
            "mailbox_base_declared_by_f01": snapshot_meta["mailbox_base"],
            "snapshot_reverified_at_declared_base": True,
            "input_file_count": snapshot_meta["input_file_count"],
            "inputs_sha256": snapshot_meta["inputs_sha256"],
            "artifact_file_count": snapshot_meta["artifact_file_count"],
            "receipt_file_count": snapshot_meta["receipt_file_count"],
        },
        "delta_model": (
            "path classified added/removed/unchanged/changed by set membership "
            "(mailbox tree vs F01 meta.input_files) and sha256 equality; "
            "batch_f_addition is true only for added paths whose producer task "
            "ID (parsed from the path) matches ZSB-Fnn"
        ),
        "lineage_model": {
            "producer_rule": (
                "producer task ID parsed from the path "
                "(zcode_docs/artifacts/(ZSB-Xnn)/... or "
                "zcode_docs/receipts/(ZSB-Xnn).md); non-matching -> unknown"
            ),
            "edge_sources": {
                "zsb-f01-registry-row": (
                    "declared inputs taken verbatim from the accepted F01 "
                    "registry row of the identical blob (never re-interpreted)"
                ),
                "zsb-g06-mailbox-parse": (
                    "the fixed F01 allow-list provenance rules re-applied to "
                    "artifact files that are not in the F01 snapshot"
                ),
            },
            "parse_rules": "the ZSB-F01 provenance allow-list, verbatim",
            "resolution_rule": (
                "declared path resolved against its declared frozen base by "
                "trying root candidates '', 'web/', 'zcode_docs/' (web/ only "
                "for webRel) and keeping the unique candidate whose blob hash "
                "equals the declared hash; no verifying candidate fails the "
                "gate; several verifying candidates are preserved unresolved"
            ),
            "unresolved_model": (
                "recognised declared-input containers without a recognised "
                "base key, ambiguous resolutions, and receipts (no mechanical "
                "parse rule) are preserved explicitly; lineage is never "
                "inferred from names"
            ),
            "statuses": list(LINEAGE_STATUS_ORDER),
        },
        "determinism": (
            "sorted JSON keys, explicit stable sorts on every list, no "
            "timestamps, no host paths, no environment reads"
        ),
    }

    counts = {
        "mailbox_paths": len(mailbox_paths),
        "mailbox_artifact_files": artifact_count,
        "mailbox_receipt_files": receipt_count,
        "producers": len(producer_index),
        "unknown_producers": sorted(
            p for p in producer_index if p == "unknown"
        ),
        "delta": dict(delta_counts),
        "batch_f_additions": batch_f_additions,
        "added_by_producer": dict(sorted(added_by_producer.items())),
        "lineage_status_counts": {s: status_counts[s] for s in LINEAGE_STATUS_ORDER},
        "forward_resolved_edges": len(forward_edges),
        "forward_unresolved_declared": len(unresolved_records),
        "reverse_input_paths": len(reverse_inputs),
        "reverse_edges": reverse_edge_total,
        "forward_equals_reverse": len(forward_edges) == reverse_edge_total,
        "resolved_input_edges_by_lineage_source": {
            src: sum(1 for e in forward_edges if e["lineage_source"] == src)
            for src in sorted({e["lineage_source"] for e in forward_edges})
        },
    }

    checks = {
        "mailbox_commit_exists_and_ancestor_of_head": "pass",
        "worktree_clean_outside_self_outputs": "pass",
        "no_accepted_input_drift_mailbox_to_head": "pass",
        "frozen_inputs_present_and_hash_verified": "pass",
        "f01_inputs_parse_and_agree_mechanically": "pass",
        "f01_snapshot_reverified_at_declared_base": "pass",
        "delta_classification_one_to_one": "pass",
        "forward_reverse_edge_counts_agree": "pass",
    }

    return {
        "meta": meta,
        "counts": counts,
        "checks": checks,
        "delta_records": delta_records,
        "lineage_records": lineage_records,
        "producers": [producer_index[k] for k in sorted(producer_index)],
        "reverse_inputs": reverse_inputs,
        "unresolved": sorted(
            unresolved_records,
            key=lambda e: (
                e["consumer"], e["declared_path"], e["declared_hash"]
            ),
        ),
    }


# ------------------------------------------------------------------- emitting
def dump_json(obj: object) -> str:
    return json.dumps(obj, ensure_ascii=False, indent=2, sort_keys=True) + "\n"


def write_outputs(out_dir: str, built: dict) -> None:
    meta, counts, checks = built["meta"], built["counts"], built["checks"]
    payloads = {
        "accepted_delta.json": dump_json({
            "meta": meta,
            "f01_snapshot": meta["f01_snapshot"],
            "mailbox_tree": {
                "commit": meta["mailbox_commit"],
                "artifact_file_count": counts["mailbox_artifact_files"],
                "receipt_file_count": counts["mailbox_receipt_files"],
                "total_tracked_paths": counts["mailbox_paths"],
            },
            "counts": counts,
            "records": built["delta_records"],
        }),
        "lineage.json": dump_json({
            "meta": meta,
            "counts": counts,
            "producers": built["producers"],
            "records": built["lineage_records"],
        }),
        "reverse_consumers.json": dump_json({
            "meta": meta,
            "counts": counts,
            "inputs": built["reverse_inputs"],
            "unresolved": built["unresolved"],
        }),
        "summary.json": dump_json({
            "meta": meta,
            "counts": counts,
            "checks": checks,
        }),
    }
    # final in-memory validation before a single byte hits disk
    for name, text in payloads.items():
        reparsed = json.loads(text)
        if not isinstance(reparsed, dict) or "meta" not in reparsed:
            raise GateError("output %s does not round-trip" % name)
        if reparsed["meta"]["task_id"] != TASK_ID:
            raise GateError("output %s has wrong task id" % name)
    delta_json = json.loads(payloads["accepted_delta.json"])
    if len(delta_json["records"]) != counts["mailbox_paths"] + counts["delta"]["removed"]:
        raise GateError("accepted_delta.json record count mismatch")
    lineage_json = json.loads(payloads["lineage.json"])
    if len(lineage_json["records"]) != counts["mailbox_paths"]:
        raise GateError("lineage.json record count mismatch")
    reverse_json = json.loads(payloads["reverse_consumers.json"])
    if sum(i["consumer_count"] for i in reverse_json["inputs"]) != counts["forward_resolved_edges"]:
        raise GateError("reverse_consumers.json edge count mismatch")
    if len(reverse_json["unresolved"]) != counts["forward_unresolved_declared"]:
        raise GateError("reverse_consumers.json unresolved count mismatch")

    os.makedirs(out_dir, exist_ok=True)
    for name, text in payloads.items():
        with open(os.path.join(out_dir, name), "w", encoding="utf-8") as fh:
            fh.write(text)


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox-commit", required=True)
    ap.add_argument("--out", required=True)
    ns = ap.parse_args()
    try:
        built = build(ns.repo, ns.mailbox_commit)
        write_outputs(ns.out, built)
    except GateError as exc:
        sys.stderr.write("ZSB-G06 provenance gate FAILED: %s\n" % exc)
        return 1
    print(json.dumps(
        {"task_id": TASK_ID, "mailbox_commit": ns.mailbox_commit,
         "counts": built["counts"]},
        sort_keys=True,
    ))
    return 0


if __name__ == "__main__":
    sys.exit(main())
