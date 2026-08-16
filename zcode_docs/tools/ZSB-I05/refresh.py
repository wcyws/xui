#!/usr/bin/env python3
"""ZSB-I05 — Current accepted mailbox lineage refresh (mailbox tree vs the ZSB-H12 baseline).

Pure data processing (python3 stdlib only). Everything is read from the git
object store via read-only plumbing (``ls-tree`` / ``cat-file`` /
``rev-parse`` / ``merge-base`` / ``diff`` / ``status``); the working tree is
never a source of truth and no ref is ever modified.

View built here:

* **Delta** — every git-tracked path under ``zcode_docs/artifacts/**`` and
  ``zcode_docs/receipts/**`` at the frozen mailbox commit ``4c1132bb`` is
  compared, path-for-path and sha256-for-sha256, with the accepted ZSB-H12
  lineage baseline (``zcode_docs/artifacts/ZSB-H12/accepted_lineage_refresh.json``,
  frozen sha256 ``4a3d1630…42dcde6``). Classification per path:
  ``added`` / ``removed`` / ``unchanged`` / ``changed`` — pure set membership
  plus sha256 equality, never a judgment. Accepted post-H12 H/G08 additions
  are distinguished mechanically by the producer task ID parsed from the path
  (``ZSB-Hnn`` / ``ZSB-Gnn``), never by name guesses. The added/removed/
  changed sets are re-derived by two independent tree-level routes
  (``ls-tree`` set arithmetic and ``git diff --diff-filter``) and must agree
  exactly with the JSON-baseline classification.
* **Forward lineage refresh** — one record per tracked path at the mailbox
  commit with its producer task ID (parsed from the path), blob/sha256/size,
  its ZSB-H12 baseline presence and its declared inputs. Declared-input
  edges come from exactly two mechanical sources, each labelled per edge:
  ``zsb-h12-baseline-row`` — the declared inputs of the accepted ZSB-H12
  lineage record, taken verbatim (never re-interpreted; only for identical
  blobs), with the original ZSB-H12 edge source preserved as
  ``h12_lineage_source`` (and any deeper prior source fields verbatim); and
  ``zsb-i05-mailbox-parse`` — the same fixed ZSB-F01 allow-list provenance
  rules re-applied to artifact files whose blob is NOT in the ZSB-H12
  baseline (added or changed). A recognised declared-input container that no
  recognised base key pins is preserved verbatim as an *unresolved*
  declaration (status ``declared_unresolved``); it is never joined by
  guessing a base.
* **Reverse lineage** — per resolved input repo path, the list of consuming
  artifacts (forward and reverse edge counts must agree exactly, and are
  asserted during the build).

Provenance parse rules = the ZSB-F01 allow-list, re-implemented verbatim
(same rules already used by the accepted ZSB-H12 baseline; base keys
``source_base``/``source_base_commit``/``source_commit``/``base_commit``/
``commit`` in containers ``<root>``/``meta``/``provenance``/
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
   under the scan prefixes changed between it and ``HEAD`` except this task's
   own outputs; the working tree is clean outside this task's own paths;
   every scanned path's ``HEAD`` blob equals its mailbox-commit blob;
2. both declared frozen inputs (ZSB-H12 accepted_lineage_refresh.json +
   reverse_consumers.json) are present at the mailbox commit, parse as JSON,
   and hash exactly to the frozen sha256 values;
3. the two ZSB-H12 inputs agree mechanically (equal meta and counts blocks;
   record/edge/unresolved counts reconcile between the two files) and the
   ZSB-H12 baseline re-scans exactly at its own declared mailbox base
   (every baseline record path exists there with the recorded blob sha1 +
   sha256, and the baseline path set equals the ``ls-tree`` scan of that
   commit); the baseline's own forward/reverse edge equality is re-proven;
4. the earlier Batch F source base ``1472317`` is an ancestor of the frozen
   source base ``64499df`` and their diff touches no production Go file
   (``*.go`` outside ``zcode_docs/``) and no frozen Web input (``web/**``)
   — the cross-base fact inherited verbatim from the accepted H12 baseline
   and re-verified, because retained baseline edges still resolve at the F
   base;
5. delta classification is one-to-one, the added/removed/changed sets are
   confirmed by the independent tree-diff route, and forward/reverse edge
   counts agree.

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

TASK_ID = "ZSB-I05"

# frozen facts (asserted, never discovered at run time; run.sh passes the
# mailbox commit, gate-test.sh may pass other commits to prove rejection)
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
MAILBOX_COMMIT = "4c1132bbde7e53c1d1a878986e899f23442e7c33"
H12_LINEAGE_PATH = "zcode_docs/artifacts/ZSB-H12/accepted_lineage_refresh.json"
H12_REVERSE_PATH = "zcode_docs/artifacts/ZSB-H12/reverse_consumers.json"
H12_LINEAGE_SHA256 = (
    "4a3d1630679e433a6dde12867896fd5f58c81ab9554f6003f12ff673942dcde6"
)
H12_REVERSE_SHA256 = (
    "930dfe4c5e599629e6db98e78c74a55ff0cf41d967e7df1b8ab7f69a1a4e1a83"
)
# cross-base fact (inherited from the accepted H12 baseline) to re-verify
# before any cross-base join of retained edges
F_SOURCE_BASE = "147231777d3e84e2519df8f27f4166bd506cc8be"

SCAN_PATHS = ("zcode_docs/artifacts", "zcode_docs/receipts")
ARTIFACT_PREFIX = "zcode_docs/artifacts/"
RECEIPT_PREFIX = "zcode_docs/receipts/"
# this task's own paths are the only ones exempt from the cleanliness checks
SELF_EXEMPT_PREFIXES = (
    "zcode_docs/tools/ZSB-I05/",
    "zcode_docs/artifacts/ZSB-I05/",
)
SELF_EXEMPT_PATHS = ("zcode_docs/receipts/ZSB-I05.md",)

ARTIFACT_PRODUCER_RE = re.compile(r"^zcode_docs/artifacts/(ZSB-[A-Z][0-9]{2})/")
RECEIPT_PRODUCER_RE = re.compile(r"^zcode_docs/receipts/(ZSB-[A-Z][0-9]{2})\.md$")
# post-H12 accepted merges are mechanically distinguishable by producer IDs
# ZSB-Hnn / ZSB-Gnn (the H01-H12 and G08 merges on top of the H12 baseline)
BATCH_HG_RE = re.compile(r"^ZSB-[HG][0-9]{2}$")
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

# lineage statuses (identical model to ZSB-H12; `declared_unresolved`
# preserves recognised-container declarations that no recognised base pins,
# instead of silently dropping them)
LINEAGE_STATUS_ORDER = (
    "parsed",
    "base_only",
    "declared_unresolved",
    "ambiguous",
    "none",
)
DELTA_STATUS_ORDER = ("added", "removed", "unchanged", "changed")

# I05 edge sources (the refresh of H12's two labelled sources)
EDGE_SOURCE_BASELINE = "zsb-h12-baseline-row"
EDGE_SOURCE_PARSE = "zsb-i05-mailbox-parse"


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

    for frozen in (SOURCE_BASE, F_SOURCE_BASE):
        if git(repo, ["cat-file", "-e", frozen + "^{commit}"], check=False) is None:
            raise GateError("frozen commit %s missing from object store" % frozen)


def gate_cross_base(repo: str) -> dict:
    """Re-verify the cross-base fact (inherited from the H12 baseline)
    before any cross-base join of retained edges.

    The earlier Batch F source base must be an ancestor of the frozen source
    base and their diff must touch no production Go file (``*.go`` outside
    ``zcode_docs/``) and no frozen Web input (``web/**``).
    """
    if git(repo, ["merge-base", "--is-ancestor", F_SOURCE_BASE, SOURCE_BASE],
           check=False) is None:
        raise GateError(
            "cross-base fact failed: %s is not an ancestor of %s"
            % (F_SOURCE_BASE, SOURCE_BASE)
        )
    out = git(repo, ["diff", "--name-only", F_SOURCE_BASE, SOURCE_BASE])
    files = sorted(ln for ln in out.decode().splitlines() if ln.strip())
    production = [
        p for p in files
        if p.startswith("web/") or (p.endswith(".go") and not p.startswith("zcode_docs/"))
    ]
    if production:
        raise GateError(
            "cross-base fact failed: %s..%s touches production files %s"
            % (F_SOURCE_BASE, SOURCE_BASE, production)
        )
    return {
        "earlier_batch_f_source_base": F_SOURCE_BASE,
        "ancestor_of_source_base": True,
        "diff_file_count": len(files),
        "diff_paths": files,
        "production_go_or_web_files_touched": production,
    }


def scan_paths(tree: dict[str, str]) -> list[str]:
    return sorted(
        p for p in tree
        if p.startswith(ARTIFACT_PREFIX) or p.startswith(RECEIPT_PREFIX)
    )


# ------------------------------------------------------- frozen H12 input gate
def load_h12_inputs(repo: str, trees: Trees, mailbox_commit: str) -> tuple[dict, dict]:
    """Read + hash-verify + parse both frozen ZSB-H12 inputs at the mailbox commit."""
    docs = []
    for path, want in (
        (H12_LINEAGE_PATH, H12_LINEAGE_SHA256),
        (H12_REVERSE_PATH, H12_REVERSE_SHA256),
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


def check_h12_consistency(lineage: dict, reverse: dict) -> None:
    """Mechanical agreement between the two declared ZSB-H12 inputs."""
    lmeta, rmeta = lineage["meta"], reverse["meta"]
    if lmeta != rmeta:
        raise GateError("ZSB-H12 lineage.meta and reverse_consumers.meta disagree")
    if lmeta.get("task_id") != "ZSB-H12":
        raise GateError("ZSB-H12 meta.task_id is %r" % lmeta.get("task_id"))
    if lmeta.get("source_base_commit") != SOURCE_BASE:
        raise GateError(
            "ZSB-H12 meta.source_base_commit %r != ZSB-I05 frozen source base %s"
            % (lmeta.get("source_base_commit"), SOURCE_BASE)
        )
    if lineage.get("counts") != reverse.get("counts"):
        raise GateError("ZSB-H12 lineage.counts and reverse_consumers.counts disagree")
    counts = lineage["counts"]
    records = lineage.get("records")
    if not isinstance(records, list):
        raise GateError("ZSB-H12 lineage records is not a list")
    if counts.get("mailbox_paths") != len(records):
        raise GateError(
            "ZSB-H12 counts.mailbox_paths %r != len(records) %d"
            % (counts.get("mailbox_paths"), len(records))
        )
    paths = [r.get("path") for r in records]
    if len(set(paths)) != len(paths):
        raise GateError("ZSB-H12 lineage records contain duplicate paths")
    if paths != sorted(paths):
        raise GateError("ZSB-H12 lineage records are not stably sorted by path")
    for r in records:
        lin = r.get("lineage")
        if not isinstance(lin, dict):
            raise GateError("ZSB-H12 lineage record %r has no lineage block" % r.get("path"))
        declared = lin.get("declared_input_count")
        if declared != lin.get("resolved_input_count", -1) + lin.get(
            "unresolved_input_count", -2
        ):
            raise GateError(
                "ZSB-H12 lineage record %s count fields disagree" % r.get("path")
            )
        if len(lin.get("declared_inputs") or []) != lin.get("resolved_input_count"):
            raise GateError(
                "ZSB-H12 lineage record %s resolved edge list/count disagree"
                % r.get("path")
            )
        if len(lin.get("unresolved_declared_inputs") or []) != lin.get(
            "unresolved_input_count"
        ):
            raise GateError(
                "ZSB-H12 lineage record %s unresolved edge list/count disagree"
                % r.get("path")
            )
    resolved_total = sum(
        r["lineage"]["resolved_input_count"] for r in records
    )
    unresolved_total = sum(
        r["lineage"]["unresolved_input_count"] for r in records
    )
    if counts.get("forward_resolved_edges") != resolved_total:
        raise GateError(
            "ZSB-H12 counts.forward_resolved_edges %r != recomputed %d"
            % (counts.get("forward_resolved_edges"), resolved_total)
        )
    if counts.get("forward_unresolved_declared") != unresolved_total:
        raise GateError(
            "ZSB-H12 counts.forward_unresolved_declared %r != recomputed %d"
            % (counts.get("forward_unresolved_declared"), unresolved_total)
        )


def verify_h12_baseline(repo: str, trees: Trees, lineage: dict, reverse: dict) -> dict:
    """Re-scan the ZSB-H12 baseline at its own declared mailbox base and
    re-prove its forward/reverse edge equality (from the frozen bytes only)."""
    base = lineage["meta"].get("mailbox_commit")
    if not (isinstance(base, str) and SHA40_RE.match(base)):
        raise GateError("ZSB-H12 meta.mailbox_commit is not a 40-hex commit: %r" % base)
    if git(repo, ["cat-file", "-e", base + "^{commit}"], check=False) is None:
        raise GateError("ZSB-H12 declared mailbox base %s missing from object store"
                        % base)
    base_tree = trees.tree(base)
    baseline_paths = scan_paths(base_tree)

    records = {r["path"]: r for r in lineage["records"]}
    if sorted(records) != baseline_paths:
        raise GateError(
            "ZSB-H12 baseline records do not rescan exactly at its declared "
            "mailbox base %s" % base
        )
    for path, rec in records.items():
        oid = base_tree[path]
        if rec.get("mailbox_blob_sha1") != oid:
            raise GateError(
                "ZSB-H12 baseline blob sha1 mismatch for %s at %s"
                % (path, base)
            )
        if rec.get("mailbox_sha256") != trees.sha256(oid):
            raise GateError(
                "ZSB-H12 baseline sha256 mismatch for %s at %s"
                % (path, base)
            )

    # re-prove the baseline's own forward/reverse edge equality
    forward = []
    unresolved = []
    for path in baseline_paths:
        lin = records[path]["lineage"]
        for e in lin["declared_inputs"]:
            forward.append(e)
        for e in lin["unresolved_declared_inputs"]:
            unresolved.append(e)
    reverse_map: dict[str, list[dict]] = {}
    for e in forward:
        rp = e.get("resolved_repo_path")
        if not isinstance(rp, str) or not rp:
            raise GateError("ZSB-H12 resolved edge without resolved_repo_path: %r" % e)
        reverse_map.setdefault(rp, []).append(e)
    rebuilt_inputs = []
    for rp in sorted(reverse_map):
        consumers = sorted(
            reverse_map[rp],
            key=lambda e: (e["consumer"], e["declared_path"], e["declared_hash"]),
        )
        rebuilt_inputs.append({
            "input_repo_path": rp,
            "consumer_count": len(consumers),
            "consumers": [
                {k: v for k, v in c.items() if k != "resolved_repo_path"}
                for c in consumers
            ],
        })
    declared_inputs = reverse.get("inputs")
    if not isinstance(declared_inputs, list):
        raise GateError("ZSB-H12 reverse_consumers inputs is not a list")
    if rebuilt_inputs != declared_inputs:
        raise GateError(
            "ZSB-H12 reverse_consumers.inputs does not equal the inversion of "
            "the accepted_lineage_refresh.json declared inputs"
        )
    declared_unresolved = reverse.get("unresolved")
    if not isinstance(declared_unresolved, list):
        raise GateError("ZSB-H12 reverse_consumers unresolved is not a list")
    if sorted(unresolved, key=_edge_sort_key) != sorted(
        declared_unresolved, key=_edge_sort_key
    ):
        raise GateError(
            "ZSB-H12 reverse_consumers.unresolved does not equal the "
            "accepted_lineage_refresh.json unresolved declarations"
        )
    return {
        "source_artifacts": [
            {"path": H12_LINEAGE_PATH, "sha256": H12_LINEAGE_SHA256},
            {"path": H12_REVERSE_PATH, "sha256": H12_REVERSE_SHA256},
        ],
        "baseline_task_id": "ZSB-H12",
        "baseline_mailbox_commit": base,
        "baseline_record_count": len(records),
        "baseline_rescanned_at_declared_base": True,
        "baseline_blob_hashes_reverified": True,
        "baseline_forward_resolved_edges": len(forward),
        "baseline_forward_unresolved_declared": len(unresolved),
        "baseline_forward_equals_reverse": True,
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
    if git(trees.repo, ["cat-file", "-e", base + "^{commit}"], check=False) is None:
        raise GateError(
            "declared input base %s missing from object store (for %s)"
            % (base, spec["declared_path"])
        )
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


def kind_of(path: str) -> str:
    if path.startswith(ARTIFACT_PREFIX):
        return "artifact"
    if path.startswith(RECEIPT_PREFIX):
        return "receipt"
    return "other"


def _edge_sort_key(e: dict) -> tuple:
    return (e["consumer"], e["declared_path"], e["declared_hash"])


def build(repo: str, mailbox_commit: str) -> dict:
    trees = Trees(repo)
    head = git(repo, ["rev-parse", "HEAD"]).decode().strip()
    gate_repo_state(repo, trees, mailbox_commit, head)
    cross_base = gate_cross_base(repo)

    lineage_in, reverse_in = load_h12_inputs(repo, trees, mailbox_commit)
    check_h12_consistency(lineage_in, reverse_in)
    baseline_meta = verify_h12_baseline(repo, trees, lineage_in, reverse_in)

    baseline_records = {r["path"]: r for r in lineage_in["records"]}
    baseline = {
        path: {
            "blob_sha1": rec["mailbox_blob_sha1"],
            "sha256": rec["mailbox_sha256"],
            "lineage": rec["lineage"],
        }
        for path, rec in baseline_records.items()
    }
    baseline_commit = baseline_meta["baseline_mailbox_commit"]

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

    # ---- delta (every path classified exactly once; mechanical hash compare) ----
    delta_records = []
    delta_counts = {s: 0 for s in DELTA_STATUS_ORDER}
    batch_hg_additions = 0
    added_by_producer: dict[str, int] = {}
    for path in sorted(set(mailbox) | set(baseline)):
        in_mbox, in_base = path in mailbox, path in baseline
        producer = producer_of(path)
        rec = {
            "path": path,
            "kind": kind_of(path),
            "producer_task_id": producer,
            "in_mailbox_tree": in_mbox,
            "in_h12_baseline": in_base,
            "h12_baseline_sha256": baseline[path]["sha256"] if in_base else None,
            "h12_baseline_blob_sha1": baseline[path]["blob_sha1"] if in_base else None,
            "mailbox_sha256": mailbox[path]["sha256"] if in_mbox else None,
            "mailbox_blob_sha1": mailbox[path]["blob_sha1"] if in_mbox else None,
        }
        if in_mbox and not in_base:
            status = "added"
        elif in_base and not in_mbox:
            status = "removed"
        elif mailbox[path]["sha256"] == baseline[path]["sha256"]:
            status = "unchanged"
        else:
            status = "changed"
        rec["status"] = status
        rec["batch_hg_addition"] = bool(
            status == "added" and BATCH_HG_RE.match(producer)
        )
        delta_counts[status] += 1
        if rec["batch_hg_addition"]:
            batch_hg_additions += 1
        if status == "added":
            key = "%s|%s" % (producer, rec["kind"])
            added_by_producer[key] = added_by_producer.get(key, 0) + 1
        delta_records.append(rec)
    if sum(delta_counts.values()) != len(delta_records):
        raise GateError("delta classification is not one-to-one")
    if len(delta_records) != len(set(r["path"] for r in delta_records)):
        raise GateError("delta classification is not one-to-one (duplicate paths)")

    # ---- independent verification of the delta sets (tree-diff route) ----
    base_tree = trees.tree(baseline_commit)
    baseline_scan = scan_paths(base_tree)
    if sorted(baseline) != baseline_scan:
        raise GateError("baseline path set does not equal its declared tree scan")
    diff_added, diff_removed, diff_changed = set(), set(), set()
    for scan in SCAN_PATHS:
        out = git(repo, ["diff", "--name-status", baseline_commit, mailbox_commit,
                         "--", scan])
        for line in out.decode().splitlines():
            if not line.strip():
                continue
            st, fpath = line.split("\t", 1)
            fpath = fpath.strip('"').split(" -> ")[-1]
            if st == "A":
                diff_added.add(fpath)
            elif st == "D":
                diff_removed.add(fpath)
            else:
                diff_changed.add(fpath)
    set_added = {p for p in mailbox_paths if p not in baseline}
    set_removed = {p for p in baseline if p not in mailbox}
    set_changed = {
        p for p in mailbox_paths
        if p in baseline and mailbox[p]["sha256"] != baseline[p]["sha256"]
    }
    if diff_added != set_added or diff_removed != set_removed or diff_changed != set_changed:
        raise GateError(
            "independent tree-diff route disagrees with the baseline-derived "
            "delta sets (A=%d/%d D=%d/%d M=%d/%d)"
            % (len(diff_added), len(set_added), len(diff_removed), len(set_removed),
               len(diff_changed), len(set_changed))
        )

    # ---- forward lineage refresh ----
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
            "kind": kind_of(path),
            "producer_task_id": producer,
            "mailbox_blob_sha1": info["blob_sha1"],
            "mailbox_sha256": info["sha256"],
            "size_bytes": info["size_bytes"],
            "h12_baseline_present": path in baseline,
            "h12_baseline_sha256": baseline[path]["sha256"] if path in baseline else None,
            "h12_baseline_blob_sha1": (
                baseline[path]["blob_sha1"] if path in baseline else None
            ),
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
                "added_files": 0,
                "changed_files": 0,
                "unchanged_files": 0,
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
        if base_rec["delta_status"] in ("added", "changed", "unchanged"):
            pidx[base_rec["delta_status"] + "_files"] += 1

        edges = []
        unresolved = []
        container_keys: list[str] = []
        retained_prior_lineage = None

        if base_rec["delta_status"] == "unchanged":
            # identical blob: retain the accepted ZSB-H12 lineage verbatim
            bl = baseline[path]["lineage"]
            lineage_status = bl.get("status")
            h12_source = bl.get("lineage_source")
            # H12's own prior-source chain field is carried through verbatim
            g06_source = bl.get("g06_lineage_source")
            record_source = (
                EDGE_SOURCE_BASELINE if h12_source is not None else None
            )
            source_base = bl.get("source_base")
            container_keys = list(bl.get("provenance_containers") or [])
            for e in bl.get("declared_inputs") or []:
                edge = dict(e)  # every declared/resolution field verbatim
                edge["h12_lineage_source"] = e.get("lineage_source")
                edge["lineage_source"] = EDGE_SOURCE_BASELINE
                # input presence is refreshed against THIS mailbox commit
                oid = mailbox_tree.get(edge["resolved_repo_path"])
                edge["input_mailbox_blob_sha1"] = oid
                edge["input_present_at_mailbox_commit"] = oid is not None
                edges.append(edge)
            for e in bl.get("unresolved_declared_inputs") or []:
                edge = dict(e)
                edge["h12_lineage_source"] = e.get("lineage_source")
                edge["lineage_source"] = EDGE_SOURCE_BASELINE
                unresolved.append(edge)
            if len(edges) != bl.get("resolved_input_count"):
                raise GateError(
                    "retained ZSB-H12 lineage edge count mismatch for %s" % path
                )
            if len(unresolved) != bl.get("unresolved_input_count"):
                raise GateError(
                    "retained ZSB-H12 unresolved count mismatch for %s" % path
                )
        elif base_rec["kind"] != "artifact":
            # receipts (added or changed): no mechanical declared-input parse
            # rule exists (F01's row scope is artifacts only) -> honestly none
            lineage_status = "none"
            h12_source = None
            g06_source = None
            record_source = None
            source_base = None
            if base_rec["delta_status"] == "changed":
                retained_prior_lineage = baseline[path]["lineage"]
        else:
            # added or changed artifact: apply the same fixed ZSB-F01
            # allow-list parse to the mailbox blob
            raw = trees.blob(info["blob_sha1"])
            if path.endswith(".json"):
                try:
                    doc = json.loads(raw)
                except ValueError as exc:
                    raise GateError("malformed artifact JSON %s: %s" % (path, exc))
                prov = parse_json_provenance(doc, path.rsplit("/", 1)[-1])
            else:
                prov = parse_text_provenance(raw)
            h12_source = None
            g06_source = None
            record_source = EDGE_SOURCE_PARSE
            if base_rec["delta_status"] == "changed":
                retained_prior_lineage = baseline[path]["lineage"]
            container_keys = prov["container_keys"]
            base = prov["base"]
            source_base = base

            if prov["ambiguous"]:
                lineage_status = "ambiguous"
            elif base is None and not prov["inputs"]:
                lineage_status = "none"
            elif base is None and prov["inputs"]:
                lineage_status = "declared_unresolved"
                for entry in prov["inputs"]:
                    unresolved.append({
                        "consumer": path,
                        "consumer_producer_task_id": producer,
                        "lineage_source": EDGE_SOURCE_PARSE,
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
                            "lineage_source": EDGE_SOURCE_PARSE,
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
                            oid = mailbox_tree.get(edge["resolved_repo_path"])
                            edge["input_mailbox_blob_sha1"] = oid
                            edge["input_present_at_mailbox_commit"] = oid is not None
                            edges.append(edge)
                else:
                    lineage_status = "base_only"

        status_counts[lineage_status] = status_counts.get(lineage_status, 0) + 1
        pidx["lineage_status_counts"][lineage_status] = (
            pidx["lineage_status_counts"].get(lineage_status, 0) + 1
        )
        pidx["resolved_input_edges"] += len(edges)
        pidx["unresolved_declared_inputs"] += len(unresolved)

        forward_edges.extend(edges)
        unresolved_records.extend(unresolved)

        if retained_prior_lineage is not None:
            base_rec["h12_baseline_lineage_retained"] = retained_prior_lineage

        lineage_records.append({
            **base_rec,
            "lineage": {
                "status": lineage_status,
                "lineage_source": record_source,
                "h12_lineage_source": h12_source,
                "g06_lineage_source": g06_source,
                "source_base": source_base,
                "provenance_containers": sorted(container_keys),
                "declared_input_count": len(edges) + len(unresolved),
                "resolved_input_count": len(edges),
                "unresolved_input_count": len(unresolved),
                "declared_inputs": sorted(
                    edges,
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
        (H12_LINEAGE_PATH, H12_LINEAGE_SHA256),
        (H12_REVERSE_PATH, H12_REVERSE_SHA256),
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
        "h12_baseline": baseline_meta,
        "cross_base_check": cross_base,
        "delta_model": (
            "path classified added/removed/unchanged/changed by set membership "
            "(mailbox tree vs the accepted ZSB-H12 lineage baseline records) "
            "and sha256 equality; the sets are independently re-derived from "
            "git diff --name-status between the ZSB-H12 baseline commit and "
            "the mailbox commit; batch_hg_addition is true only for added "
            "paths whose producer task ID (parsed from the path) matches "
            "ZSB-Hnn or ZSB-Gnn"
        ),
        "lineage_model": {
            "producer_rule": (
                "producer task ID parsed from the path "
                "(zcode_docs/artifacts/(ZSB-Xnn)/... or "
                "zcode_docs/receipts/(ZSB-Xnn).md); non-matching -> unknown"
            ),
            "edge_sources": {
                EDGE_SOURCE_BASELINE: (
                    "declared inputs taken verbatim from the accepted ZSB-H12 "
                    "lineage record of the identical blob (never re-interpreted; "
                    "the original ZSB-H12 edge source is preserved as "
                    "h12_lineage_source and every deeper prior source field is "
                    "kept verbatim; input presence is refreshed against "
                    "this mailbox commit)"
                ),
                EDGE_SOURCE_PARSE: (
                    "the fixed ZSB-F01 allow-list provenance rules re-applied "
                    "to artifact files whose blob is not in the ZSB-H12 "
                    "baseline (added or changed)"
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
        "h12_baseline_paths": len(baseline),
        "producers": len(producer_index),
        "unknown_producers": sorted(
            p for p in producer_index if p == "unknown"
        ),
        "delta": dict(delta_counts),
        "batch_hg_additions": batch_hg_additions,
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
        "retained_baseline_records": delta_counts["unchanged"],
        "reparsed_records": delta_counts["added"] + delta_counts["changed"],
    }

    checks = {
        "mailbox_commit_exists_and_ancestor_of_head": "pass",
        "worktree_clean_outside_self_outputs": "pass",
        "no_accepted_input_drift_mailbox_to_head": "pass",
        "frozen_inputs_present_and_hash_verified": "pass",
        "h12_inputs_parse_and_agree_mechanically": "pass",
        "h12_baseline_rescans_exactly_at_declared_base": "pass",
        "h12_baseline_forward_reverse_edges_agree": "pass",
        "f_base_ancestor_of_source_base_no_production_diff": "pass",
        "delta_classification_one_to_one": "pass",
        "delta_sets_independently_verified_by_tree_diff": "pass",
        "forward_reverse_edge_counts_agree": "pass",
    }

    return {
        "meta": meta,
        "counts": counts,
        "checks": checks,
        "delta_records": delta_records,
        "records": lineage_records,
        "producers": [producer_index[k] for k in sorted(producer_index)],
        "reverse_inputs": reverse_inputs,
        "unresolved": sorted(unresolved_records, key=_edge_sort_key),
    }


# ------------------------------------------------------------------- emitting
def dump_json(obj: object) -> str:
    return json.dumps(obj, ensure_ascii=False, indent=2, sort_keys=True) + "\n"


def write_outputs(out_dir: str, built: dict) -> None:
    meta, counts, checks = built["meta"], built["counts"], built["checks"]
    payloads = {
        "accepted_lineage_refresh.json": dump_json({
            "meta": meta,
            "counts": counts,
            "checks": checks,
            "h12_baseline": meta["h12_baseline"],
            "delta_records": built["delta_records"],
            "producers": built["producers"],
            "records": built["records"],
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
    refresh_json = json.loads(payloads["accepted_lineage_refresh.json"])
    if len(refresh_json["delta_records"]) != (
        counts["mailbox_paths"] + counts["delta"]["removed"]
    ):
        raise GateError("accepted_lineage_refresh.json delta record count mismatch")
    if len(refresh_json["records"]) != counts["mailbox_paths"]:
        raise GateError("accepted_lineage_refresh.json record count mismatch")
    if sum(
        len(r["lineage"]["declared_inputs"]) for r in refresh_json["records"]
    ) != counts["forward_resolved_edges"]:
        raise GateError("accepted_lineage_refresh.json resolved edge count mismatch")
    if sum(
        len(r["lineage"]["unresolved_declared_inputs"]) for r in refresh_json["records"]
    ) != counts["forward_unresolved_declared"]:
        raise GateError("accepted_lineage_refresh.json unresolved count mismatch")
    reverse_json = json.loads(payloads["reverse_consumers.json"])
    if sum(i["consumer_count"] for i in reverse_json["inputs"]) != counts[
        "forward_resolved_edges"
    ]:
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
        sys.stderr.write("ZSB-I05 provenance gate FAILED: %s\n" % exc)
        return 1
    print(json.dumps(
        {"task_id": TASK_ID, "mailbox_commit": ns.mailbox_commit,
         "counts": built["counts"]},
        sort_keys=True,
    ))
    return 0


if __name__ == "__main__":
    sys.exit(main())
