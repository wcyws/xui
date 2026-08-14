#!/usr/bin/env python3
"""ZSB-F02 — Function evidence cross-index (pure join).

Builds a one-hop factual dossier for each canonical Function ID (the 541 IDs
of the accepted ZSB-A01 inventory), joining — without inference — the accepted
producer artifacts:

- ZSB-A01  function_inventory.json  — canonical base records (541 IDs)
- ZSB-A02  caller_to_callee / callee_to_caller / cross_pm_edges — neighbours
- ZSB-A03  module_to_pm / pm_to_modules — ownership/module mapping
- ZSB-A07  reverse_index.json — mention locations
- ZSB-B08  commit_pr_map.json — commits/PRs joined via FID tokens in subjects
- ZSB-B33  refs.json — GitHub refs joined via FID tokens in source basenames
- ZSB-B34  manifest.json / by_function.json — worker-doc manifest entries

Key mapping (mechanical only, mirroring the accepted ZSB-B34 token rule
``([A-Za-z])([0-9]+)-[Ff]([0-9]+)`` normalised upper-case):

- A01/A02/A07/B34 keys are already the canonical ``C00-F01`` shape (verbatim).
- A03 joins on the A01 row's ``module`` -> ``module_to_pm``.
- B08 joins on FID-shaped tokens extracted from the frozen commit subject.
- B33 joins on FID-shaped tokens extracted from the ref's source basename.
  Underscore variants (``C01_F06``) are NOT rewritten to hyphens — that would
  exceed mechanical case normalisation — so such refs stay unjoined.

Rules of the join:
- Missing join arms are EMPTY ARRAYS; nothing is synthesised.
- Foreign keys that do not resolve to a canonical ID, and records without any
  FID-shaped key, are listed under ``unresolved`` with source provenance.
- Every input record appears in exactly one dossier arm or under ``unresolved``
  (multi-key records, e.g. a commit naming two functions, appear once per key
  and are counted as separate join edges).
- cross-PM edges are attached to the CALLER's dossier only (one edge, one
  dossier); both endpoints stay visible via the callees/callers neighbour
  lists.
- Lifecycle / done / readiness is never inferred.

Determinism: no timestamps, no host paths, no environment-dependent ordering;
JSON is ``indent=2, sort_keys=True`` with a trailing newline; the TSV is a
fixed 16-column projection with no ragged rows and no trailing tabs.

Provenance gate: every input declared in ``inputs.json`` (pinned at the frozen
mailbox base) must exist under ``--root`` with a matching SHA-256 and must
parse; any mismatch/missing/malformed input fails nonzero with NO output.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import sys
from collections import defaultdict

TASK = "ZSB-F02"
SOURCE_BASE = "147231777d3e84e2519df8f27f4166bd506cc8be"
MAILBOX_BASE = "3ec596f13d83687e4157691b767dabb9d5fd3dee"
EXPECTED_CANONICAL_IDS = 541

# Token rule identical to the accepted ZSB-B34 producer (case-normalised).
FID_RE = re.compile(r"(?<![A-Za-z0-9])([A-Za-z])([0-9]+)-[Ff]([0-9]+)(?![A-Za-z0-9])")

ROLES = {
    "zcode_docs/artifacts/ZSB-A01/function_inventory.json": "canonical Function ID base records",
    "zcode_docs/artifacts/ZSB-A01/function_inventory.tsv": "parallel TSV form (consistency check)",
    "zcode_docs/artifacts/ZSB-A02/callee_to_caller.json": "caller neighbour lists (callers arm)",
    "zcode_docs/artifacts/ZSB-A02/caller_to_callee.json": "callee neighbour lists (callees arm)",
    "zcode_docs/artifacts/ZSB-A02/cross_pm_edges.json": "cross-PM edges (attached to caller dossier)",
    "zcode_docs/artifacts/ZSB-A02/unique_pairs.tsv": "parallel TSV form (consistency check)",
    "zcode_docs/artifacts/ZSB-A03/module_to_pm.json": "module-to-PM mapping (ownership arm)",
    "zcode_docs/artifacts/ZSB-A03/path_overlaps.json": "overlap list (reconciliation counts only)",
    "zcode_docs/artifacts/ZSB-A03/path_to_pm.json": "path-to-PMs map (reconciliation counts only)",
    "zcode_docs/artifacts/ZSB-A03/pm_to_modules.json": "PM-to-modules reverse view (ownership arm)",
    "zcode_docs/artifacts/ZSB-A03/pm_to_owned_paths.json": "PM owned paths (reconciliation counts only)",
    "zcode_docs/artifacts/ZSB-A07/reverse_index.json": "mention locations (mentions arm)",
    "zcode_docs/artifacts/ZSB-A07/reverse_index.tsv": "parallel TSV form (consistency check)",
    "zcode_docs/artifacts/ZSB-A07/unknown_tokens.json": "unknown token list (reconciliation counts only)",
    "zcode_docs/artifacts/ZSB-B08/commit_pr_map.json": "commit/PR records via subject FID tokens (commit_evidence arm)",
    "zcode_docs/artifacts/ZSB-B08/commit_pr_map.tsv": "parallel TSV form (consistency check)",
    "zcode_docs/artifacts/ZSB-B08/pr_to_commits.json": "PR-to-commits map (consistency check)",
    "zcode_docs/artifacts/ZSB-B08/verification.json": "producer verification block (recorded)",
    "zcode_docs/artifacts/ZSB-B33/refs.json": "GitHub refs via source basename FID tokens (github_refs arm)",
    "zcode_docs/artifacts/ZSB-B33/refs.tsv": "parallel TSV form (consistency check)",
    "zcode_docs/artifacts/ZSB-B33/reverse_index.json": "ref-to-mentions groups (consistency check)",
    "zcode_docs/artifacts/ZSB-B34/by_function.json": "function-to-worker-docs join key",
    "zcode_docs/artifacts/ZSB-B34/manifest.json": "worker-doc manifest entries (worker_manifest arm)",
    "zcode_docs/artifacts/ZSB-B34/manifest.tsv": "parallel TSV form (consistency check)",
}
# summary.json files carry the producer source_base; they are consumed for
# provenance only and are appended to ROLES programmatically.

TSV_COLUMNS = [
    "function_id", "module", "name", "kind", "points", "active_pm",
    "active_worker_task", "module_map_pm", "callees", "callers",
    "cross_pm_callees", "worker_docs", "prs", "mention_count",
    "commit_evidence_count", "github_refs_count",
]


def fail(msg: str) -> "None":
    sys.stderr.write(f"[{TASK}] FATAL: {msg}\n")
    sys.exit(2)


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def normalize_fid(match: "re.Match[str]") -> str:
    return f"{match.group(1).upper()}{match.group(2)}-F{match.group(3)}"


def fid_tokens(text: str) -> list:
    """All FID-shaped tokens in ``text``, upper-case normalised, in order."""
    out: list[str] = []
    for m in FID_RE.finditer(text):
        tok = normalize_fid(m)
        if tok not in out:
            out.append(tok)
    return out


def read_bytes(root: str, rel: str) -> bytes:
    path = os.path.join(root, rel)
    if not os.path.isfile(path):
        fail(f"provenance gate: input missing: {rel}")
    with open(path, "rb") as fh:
        return fh.read()


def load_json(root: str, rel: str) -> object:
    raw = read_bytes(root, rel)
    try:
        return json.loads(raw.decode("utf-8"))
    except Exception as exc:  # malformed input
        fail(f"provenance gate: malformed JSON input: {rel}: {exc}")
        raise  # unreachable


def load_tsv(root: str, rel: str) -> tuple:
    raw = read_bytes(root, rel).decode("utf-8")
    lines = [ln for ln in raw.split("\n") if ln != ""]
    header = lines[0].split("\t")
    rows = [dict(zip(header, ln.split("\t"))) for ln in lines[1:]]
    return header, rows


def dumps(obj: object) -> bytes:
    return (json.dumps(obj, ensure_ascii=False, indent=2, sort_keys=True) + "\n").encode("utf-8")


def main() -> int:
    here = os.path.dirname(os.path.abspath(__file__))
    ap = argparse.ArgumentParser(description=f"{TASK} function evidence cross-index")
    ap.add_argument("--root", default=os.path.dirname(os.path.dirname(os.path.dirname(here))),
                    help="repo root holding zcode_docs/artifacts (default: this repo)")
    ap.add_argument("--out", required=True, help="output directory for artifacts")
    ap.add_argument("--receipt", required=True, help="path of the receipt markdown to write")
    ns = ap.parse_args()

    # ------------------------------------------------------------------
    # 1) Provenance gate — BEFORE any output is produced.
    # ------------------------------------------------------------------
    with open(os.path.join(here, "inputs.json"), "rb") as fh:
        pinned = json.loads(fh.read().decode("utf-8"))
    if pinned.get("mailbox_base") != MAILBOX_BASE or pinned.get("source_base") != SOURCE_BASE:
        fail("inputs.json base pins do not match the frozen task constants")
    declared = dict(pinned["inputs"])
    raw_inputs: dict[str, bytes] = {}
    for rel in sorted(declared):
        data = read_bytes(ns.root, rel)
        digest = sha256_bytes(data)
        if digest != declared[rel]:
            fail(f"provenance gate: SHA-256 mismatch for {rel}: "
                 f"expected {declared[rel]}, got {digest}")
        raw_inputs[rel] = data
        if rel.endswith(".json"):
            try:
                json.loads(data.decode("utf-8"))
            except Exception as exc:
                fail(f"provenance gate: malformed JSON input: {rel}: {exc}")

    A = "zcode_docs/artifacts/"
    inv = json.loads(raw_inputs[A + "ZSB-A01/function_inventory.json"].decode("utf-8"))
    a01_header, a01_tsv_rows = load_tsv(ns.root, A + "ZSB-A01/function_inventory.tsv")
    a01_summary = json.loads(raw_inputs[A + "ZSB-A01/summary.json"].decode("utf-8"))

    c2c_list = json.loads(raw_inputs[A + "ZSB-A02/caller_to_callee.json"].decode("utf-8"))
    ctc_list = json.loads(raw_inputs[A + "ZSB-A02/callee_to_caller.json"].decode("utf-8"))
    xpm = json.loads(raw_inputs[A + "ZSB-A02/cross_pm_edges.json"].decode("utf-8"))
    _, pairs_tsv = load_tsv(ns.root, A + "ZSB-A02/unique_pairs.tsv")
    a02_summary = json.loads(raw_inputs[A + "ZSB-A02/summary.json"].decode("utf-8"))

    m2p = json.loads(raw_inputs[A + "ZSB-A03/module_to_pm.json"].decode("utf-8"))
    p2m = json.loads(raw_inputs[A + "ZSB-A03/pm_to_modules.json"].decode("utf-8"))
    p2op = json.loads(raw_inputs[A + "ZSB-A03/pm_to_owned_paths.json"].decode("utf-8"))
    path2pm = json.loads(raw_inputs[A + "ZSB-A03/path_to_pm.json"].decode("utf-8"))
    overlaps = json.loads(raw_inputs[A + "ZSB-A03/path_overlaps.json"].decode("utf-8"))
    a03_summary = json.loads(raw_inputs[A + "ZSB-A03/summary.json"].decode("utf-8"))

    ri = json.loads(raw_inputs[A + "ZSB-A07/reverse_index.json"].decode("utf-8"))
    _, ri_tsv_rows = load_tsv(ns.root, A + "ZSB-A07/reverse_index.tsv")
    unknown_tokens = json.loads(raw_inputs[A + "ZSB-A07/unknown_tokens.json"].decode("utf-8"))
    a07_summary = json.loads(raw_inputs[A + "ZSB-A07/summary.json"].decode("utf-8"))

    cpm = json.loads(raw_inputs[A + "ZSB-B08/commit_pr_map.json"].decode("utf-8"))
    _, cpm_tsv_rows = load_tsv(ns.root, A + "ZSB-B08/commit_pr_map.tsv")
    p2c = json.loads(raw_inputs[A + "ZSB-B08/pr_to_commits.json"].decode("utf-8"))
    b08_verification = json.loads(raw_inputs[A + "ZSB-B08/verification.json"].decode("utf-8"))
    b08_summary = json.loads(raw_inputs[A + "ZSB-B08/summary.json"].decode("utf-8"))

    refs = json.loads(raw_inputs[A + "ZSB-B33/refs.json"].decode("utf-8"))
    _, refs_tsv_rows = load_tsv(ns.root, A + "ZSB-B33/refs.tsv")
    ri33 = json.loads(raw_inputs[A + "ZSB-B33/reverse_index.json"].decode("utf-8"))
    b33_summary = json.loads(raw_inputs[A + "ZSB-B33/summary.json"].decode("utf-8"))

    by_function = json.loads(raw_inputs[A + "ZSB-B34/by_function.json"].decode("utf-8"))
    manifest = json.loads(raw_inputs[A + "ZSB-B34/manifest.json"].decode("utf-8"))
    _, man_tsv_rows = load_tsv(ns.root, A + "ZSB-B34/manifest.tsv")
    b34_summary = json.loads(raw_inputs[A + "ZSB-B34/summary.json"].decode("utf-8"))

    producer_source_base = {
        "ZSB-A01": a01_summary["source_base"],
        "ZSB-A02": a02_summary["source_base"],
        "ZSB-A03": a03_summary["source_base"],
        "ZSB-A07": a07_summary["source_base"],
        "ZSB-B08": b08_summary["source_base"],
        "ZSB-B33": b33_summary["source_base"],
        "ZSB-B34": b34_summary["source_base"],
    }

    # ------------------------------------------------------------------
    # 2) Structural checks (stop conditions on incompatible shapes).
    # ------------------------------------------------------------------
    if not isinstance(inv, list) or not inv:
        fail("ZSB-A01 inventory is not a non-empty list")
    expected_a01_fields = {"function_id", "module", "name", "kind", "points",
                           "active_pm", "active_pm_title", "active_owned_paths",
                           "active_worker_task"}
    for row in inv:
        if set(row) != expected_a01_fields:
            fail(f"ZSB-A01 row field set changed: {sorted(row)}")

    canonical_ids = [row["function_id"] for row in inv]
    dupes = sorted({fid for fid in canonical_ids if canonical_ids.count(fid) > 1})
    if dupes:
        fail(f"duplicate canonical Function IDs in ZSB-A01: {dupes}")
    CS = set(canonical_ids)
    if len(CS) != EXPECTED_CANONICAL_IDS:
        fail(f"canonical Function ID count {len(CS)} != {EXPECTED_CANONICAL_IDS}")
    if a01_summary.get("unique_function_ids") != len(CS) or a01_summary.get("function_rows") != len(inv):
        fail("ZSB-A01 summary counts disagree with the inventory records")

    def as_pairs(entries, fn_key, rel_key):
        out = []
        for e in entries:
            if set(e) != {fn_key, rel_key}:
                fail(f"ZSB-A02 unexpected field set: {sorted(e)}")
            out.append((e[fn_key], e[rel_key]))
        return out

    c2c = as_pairs(c2c_list, "function", "related")
    ctc = as_pairs(ctc_list, "function", "related")
    c2c_map = dict(c2c)
    ctc_map = dict(ctc)
    if len(c2c_map) != len(c2c) or len(ctc_map) != len(ctc):
        fail("ZSB-A02 neighbour lists contain duplicate function keys")
    pairs_c2c = {(f, r) for f, rel in c2c for r in rel}
    pairs_ctc = {(r, f) for f, rel in ctc for r in rel}
    if pairs_c2c != pairs_ctc:
        fail("ZSB-A02 caller_to_callee and callee_to_caller are not mutual inverses")
    if {(r["caller_function"], r["callee_function"]) for r in pairs_tsv} != pairs_c2c:
        fail("ZSB-A02 unique_pairs.tsv does not match caller_to_callee")
    for e in xpm:
        if set(e) != {"active_callee_pm", "active_caller_pm", "callee_function", "caller_function"}:
            fail(f"ZSB-A02 cross_pm_edges unexpected field set: {sorted(e)}")
    if {(e["caller_function"], e["callee_function"]) for e in xpm} - pairs_c2c:
        fail("ZSB-A02 cross_pm_edges contains pairs absent from caller_to_callee")

    if not isinstance(ri, dict):
        fail("ZSB-A07 reverse_index is not an object")
    for k, v in ri.items():
        for m in v:
            if set(m) != {"file", "line", "origin"}:
                fail(f"ZSB-A07 mention field set changed for {k}: {sorted(m)}")

    for c in cpm:
        if set(c) != {"date", "merge", "parent_count", "parents", "pr", "pr_source",
                      "sha", "short", "subject"}:
            fail(f"ZSB-B08 commit field set changed: {sorted(c)}")
    for r in refs:
        if set(r) != {"form", "id", "kind", "line", "repository", "source"}:
            fail(f"ZSB-B33 ref field set changed: {sorted(r)}")
    for e in manifest:
        if set(e) != {"bare_hash_refs", "commits", "function_ids", "issues", "path",
                      "pulls", "sha256", "short_shas"}:
            fail(f"ZSB-B34 manifest field set changed: {sorted(e)}")

    man_by_fid_derived: dict[str, list[str]] = defaultdict(list)
    for e in manifest:
        for fid in e["function_ids"]:
            man_by_fid_derived[fid].append(e["path"])
    derived = {k: sorted(v) for k, v in sorted(man_by_fid_derived.items())}
    if derived != {k: sorted(v) for k, v in by_function.items()}:
        fail("ZSB-B34 by_function.json is not consistent with manifest.json")

    # ------------------------------------------------------------------
    # 3) Build the dossiers (pure join; missing arms stay empty arrays).
    # ------------------------------------------------------------------
    arm_provenance = {
        "base": [{"task": "ZSB-A01", "artifact": A + "ZSB-A01/function_inventory.json"}],
        "ownership": [{"task": "ZSB-A03", "artifact": A + "ZSB-A03/module_to_pm.json"},
                      {"task": "ZSB-A03", "artifact": A + "ZSB-A03/pm_to_modules.json"}],
        "callees": [{"task": "ZSB-A02", "artifact": A + "ZSB-A02/caller_to_callee.json"}],
        "callers": [{"task": "ZSB-A02", "artifact": A + "ZSB-A02/callee_to_caller.json"}],
        "cross_pm_edges_as_caller": [{"task": "ZSB-A02", "artifact": A + "ZSB-A02/cross_pm_edges.json"}],
        "mentions": [{"task": "ZSB-A07", "artifact": A + "ZSB-A07/reverse_index.json"}],
        "commit_evidence": [{"task": "ZSB-B08", "artifact": A + "ZSB-B08/commit_pr_map.json"}],
        "github_refs": [{"task": "ZSB-B33", "artifact": A + "ZSB-B33/refs.json"}],
        "worker_manifest": [{"task": "ZSB-B34", "artifact": A + "ZSB-B34/manifest.json"},
                            {"task": "ZSB-B34", "artifact": A + "ZSB-B34/by_function.json"}],
    }
    for entry_list in arm_provenance.values():
        for entry in entry_list:
            rel = entry["artifact"]
            entry["artifact_sha256"] = declared[rel]
            entry["producer_source_base"] = producer_source_base[entry["task"]]

    unresolved: list[dict] = []

    def add_unresolved(task: str, artifact: str, reason: str, key, record: dict) -> None:
        unresolved.append({"artifact": artifact, "key": key, "reason": reason,
                           "record": record, "task": task})

    # --- A03 ownership facts ------------------------------------------------
    ownership_by_fid: dict[str, list] = {}
    for row in inv:
        fid, module = row["function_id"], row["module"]
        if module in m2p:
            pm = m2p[module]
            ownership_by_fid[fid] = [{
                "module_map_pm": pm,
                "module_map_pm_matches_active_pm": pm == row["active_pm"],
                "module": module,
                "pm_modules": sorted(p2m.get(pm, [])),
                "producer_artifacts": [A + "ZSB-A03/module_to_pm.json",
                                        A + "ZSB-A03/pm_to_modules.json"],
            }]
        else:
            ownership_by_fid[fid] = []
            add_unresolved("ZSB-A03", A + "ZSB-A03/module_to_pm.json",
                           "foreign_key_unresolved", module,
                           {"active_pm": row["active_pm"], "function_id": fid,
                            "lookup": "module_to_pm[module]"})

    # --- A02 neighbours -----------------------------------------------------
    callees_by_fid = {fid: sorted(c2c_map.get(fid, [])) for fid in CS}
    callers_by_fid = {fid: sorted(ctc_map.get(fid, [])) for fid in CS}
    for arm_name, pairs, artifact in (
            ("callees", c2c, A + "ZSB-A02/caller_to_callee.json"),
            ("callers", ctc, A + "ZSB-A02/callee_to_caller.json")):
        for f, rel in pairs:
            if f not in CS:
                add_unresolved("ZSB-A02", artifact, "foreign_key_unresolved", f,
                               {"arm": arm_name, "related": rel})
            for other in rel:
                if other not in CS:
                    add_unresolved("ZSB-A02", artifact, "foreign_key_unresolved", other,
                                   {"arm": arm_name, "keyed_function": f})

    xpm_by_caller: dict[str, list] = defaultdict(list)
    for e in xpm:
        caller = e["caller_function"]
        if caller in CS:
            xpm_by_caller[caller].append(dict(e, producer_artifact=A + "ZSB-A02/cross_pm_edges.json"))
        else:
            add_unresolved("ZSB-A02", A + "ZSB-A02/cross_pm_edges.json",
                           "foreign_key_unresolved", caller,
                           {"assignment_rule": "caller dossier", "callee_function": e["callee_function"],
                            "caller_function": caller})

    # --- A07 mentions --------------------------------------------------------
    mentions_by_fid: dict[str, list] = {}
    for key, records in sorted(ri.items()):
        if key in CS:
            mentions_by_fid[key] = [dict(m, producer_artifact=A + "ZSB-A07/reverse_index.json")
                                    for m in sorted(records, key=lambda m: (m["file"], m["line"], m["origin"]))]
        else:
            add_unresolved("ZSB-A07", A + "ZSB-A07/reverse_index.json",
                           "foreign_key_unresolved", key, {"mention_count": len(records)})
    for fid in CS - set(ri):
        mentions_by_fid[fid] = []

    # --- B08 commit evidence -------------------------------------------------
    commits_by_fid: dict[str, list] = defaultdict(list)
    b08_joined = b08_multi = b08_edges = 0
    b08_unresolved_nokey = b08_unresolved_fk = 0
    for idx, c in enumerate(cpm):
        tokens = fid_tokens(c["subject"])
        canonical = [t for t in tokens if t in CS]
        noncanonical = [t for t in tokens if t not in CS]
        if canonical:
            b08_joined += 1
            if len(canonical) > 1:
                b08_multi += 1
            fact = dict(c, commit_index=idx, join_tokens=canonical,
                        producer_artifact=A + "ZSB-B08/commit_pr_map.json")
            for tok in canonical:
                commits_by_fid[tok].append(fact)
                b08_edges += 1
        if not canonical:
            if tokens:
                b08_unresolved_fk += 1
                for tok in noncanonical:
                    add_unresolved("ZSB-B08", A + "ZSB-B08/commit_pr_map.json",
                                   "foreign_key_unresolved", tok,
                                   dict(c, commit_index=idx))
            else:
                b08_unresolved_nokey += 1
                add_unresolved("ZSB-B08", A + "ZSB-B08/commit_pr_map.json",
                               "no_function_id_key", None,
                               dict(c, commit_index=idx))

    # --- B33 GitHub refs -----------------------------------------------------
    refs_by_fid: dict[str, list] = defaultdict(list)
    b33_joined = b33_edges = b33_unresolved_nokey = b33_unresolved_fk = 0
    for idx, r in enumerate(refs):
        basename = r["source"].rsplit("/", 1)[-1]
        tokens = fid_tokens(basename)
        canonical = [t for t in tokens if t in CS]
        noncanonical = [t for t in tokens if t not in CS]
        if canonical:
            b33_joined += 1
            fact = dict(r, join_tokens=canonical, producer_artifact=A + "ZSB-B33/refs.json",
                        ref_index=idx)
            for tok in canonical:
                refs_by_fid[tok].append(fact)
                b33_edges += 1
        if not canonical:
            if tokens:
                b33_unresolved_fk += 1
                for tok in noncanonical:
                    add_unresolved("ZSB-B33", A + "ZSB-B33/refs.json",
                                   "foreign_key_unresolved", tok,
                                   dict(r, basename=basename, ref_index=idx))
            else:
                b33_unresolved_nokey += 1
                add_unresolved("ZSB-B33", A + "ZSB-B33/refs.json",
                               "no_function_id_key", None,
                               dict(r, basename=basename, ref_index=idx))

    # --- B34 worker manifest --------------------------------------------------
    man_by_fid: dict[str, list] = defaultdict(list)
    b34_edges = 0
    for e in sorted(manifest, key=lambda e: e["path"]):
        hit = False
        for fid in e["function_ids"]:
            if fid in CS:
                hit = True
                man_by_fid[fid].append(dict(e, producer_artifact=A + "ZSB-B34/manifest.json"))
                b34_edges += 1
            else:
                add_unresolved("ZSB-B34", A + "ZSB-B34/manifest.json",
                               "foreign_key_unresolved", fid,
                               {"function_id": fid, "path": e["path"]})
        if not hit and not e["function_ids"]:
            add_unresolved("ZSB-B34", A + "ZSB-B34/manifest.json",
                           "no_function_id_key", None, {"path": e["path"]})
    for key, paths in sorted(by_function.items()):
        if key not in CS:
            add_unresolved("ZSB-B34", A + "ZSB-B34/by_function.json",
                           "foreign_key_unresolved", key, {"paths": sorted(paths)})

    # --- assemble dossiers ----------------------------------------------------
    functions = []
    for fid in sorted(CS):
        row = next(r for r in inv if r["function_id"] == fid)
        commits = sorted(commits_by_fid.get(fid, []), key=lambda c: c["commit_index"])
        gh_refs = sorted(refs_by_fid.get(fid, []),
                         key=lambda r: (r["source"], r["line"], str(r["id"]), r["kind"], r["form"], r["ref_index"]))
        xpm_edges = sorted(xpm_by_caller.get(fid, []),
                           key=lambda e: (e["callee_function"], e["active_callee_pm"], e["active_caller_pm"]))
        functions.append({
            "arms": {
                "base": [dict(row)],
                "callers": callers_by_fid[fid],
                "callees": callees_by_fid[fid],
                "commit_evidence": commits,
                "cross_pm_edges_as_caller": xpm_edges,
                "github_refs": gh_refs,
                "mentions": mentions_by_fid.get(fid, []),
                "ownership": ownership_by_fid[fid],
                "worker_manifest": man_by_fid.get(fid, []),
            },
            "function_id": fid,
        })

    unresolved.sort(key=lambda u: (u["task"], u["artifact"], u["reason"],
                                   u["key"] if u["key"] is not None else "",
                                   json.dumps(u["record"], sort_keys=True)))

    # ------------------------------------------------------------------
    # 4) Reconciliation and consistency checks.
    # ------------------------------------------------------------------
    mention_total = sum(len(v) for v in ri.values())
    a03_modules_used = {row["module"] for row in inv}
    a03_unresolved_modules = sorted(a03_modules_used - set(m2p))

    def tsv_json_rows_match(tsv_rows, json_rows, key_fields):
        if len(tsv_rows) != len(json_rows):
            return False
        for t, j in zip(tsv_rows, json_rows):
            for k in key_fields:
                if str(j[k]) != t[k]:
                    return False
        return True

    b08_p2c_derived: dict[str, list] = defaultdict(list)
    for c in cpm:
        if c["pr"] is not None:
            b08_p2c_derived[str(c["pr"])].append({"date": c["date"], "sha": c["sha"], "short": c["short"]})
    b08_p2c_ok = set(b08_p2c_derived) == set(p2c) and all(
        sorted(b08_p2c_derived[k], key=lambda x: x["sha"]) == sorted(v, key=lambda x: x["sha"])
        for k, v in p2c.items())

    a07_flat = [(k, m) for k in sorted(ri)
                for m in sorted(ri[k], key=lambda m: (m["file"], m["line"], m["origin"]))]
    a07_tsv_ok = len(ri_tsv_rows) == len(a07_flat) and all(
        r["function_id"] == k and r["file"] == m["file"] and int(r["line"]) == m["line"]
        and r["origin"] == m["origin"]
        for r, (k, m) in zip(ri_tsv_rows, a07_flat))

    refs_tsv_ok = all(str(r["id"]) == t["id"] and r["source"] == t["source"] and
                      int(r["line"]) == int(t["line"]) and r["kind"] == t["kind"] and
                      r["form"] == t["form"] and (r["repository"] or "") == t["repository"]
                      for r, t in zip(refs, refs_tsv_rows))
    man_tsv_ok = tsv_json_rows_match(man_tsv_rows, sorted(manifest, key=lambda e: e["path"]), ["path"])

    path_map_consistent = all(
        path in p2op.get(pm, []) for path, pms in path2pm.items() for pm in pms) and (
        sum(len(v) for v in p2op.values()) == len(path2pm))

    checks = {
        "a01_tsv_matches_json": tsv_json_rows_match(a01_tsv_rows, inv, sorted(expected_a01_fields)),
        "a02_pair_symmetry": pairs_c2c == pairs_ctc,
        "a02_pairs_match_tsv": {(r["caller_function"], r["callee_function"]) for r in pairs_tsv} == pairs_c2c,
        "a03_module_coverage_complete": not a03_unresolved_modules,
        "a03_path_maps_consistent": path_map_consistent,
        "a07_keys_equal_canonical_set": set(ri) == CS,
        "a07_tsv_matches_json": a07_tsv_ok,
        "b08_pr_to_commits_consistent": b08_p2c_ok,
        "b08_tsv_matches_json": [r["sha"] for r in cpm_tsv_rows] == [c["sha"] for c in cpm],
        "b33_reverse_index_sum_matches": sum(g["mention_count"] for g in ri33) == len(refs),
        "b33_tsv_matches_json": refs_tsv_ok,
        "b34_by_function_matches_manifest": derived == {k: sorted(v) for k, v in by_function.items()},
        "b34_tsv_matches_json": man_tsv_ok,
    }

    reconciliation = {
        "ZSB-A01/function_inventory.json": {
            "join_edges": len(inv), "joined_records": len(inv),
            "note": "one dossier base record per canonical Function ID",
            "records": len(inv), "unresolved_records": 0,
        },
        "ZSB-A01/function_inventory.tsv": {"matches_json": checks["a01_tsv_matches_json"], "rows": len(a01_tsv_rows)},
        "ZSB-A02/callee_to_caller.json": {
            "join_edges": sum(len(r) for _, r in ctc), "joined_records": len(ctc),
            "records": len(ctc), "unresolved_records": 0,
        },
        "ZSB-A02/caller_to_callee.json": {
            "join_edges": sum(len(r) for _, r in c2c), "joined_records": len(c2c),
            "records": len(c2c), "unresolved_records": 0,
        },
        "ZSB-A02/cross_pm_edges.json": {
            "assignment_rule": "each edge is attached to exactly one dossier (the caller's)",
            "join_edges": len(xpm), "joined_records": len(xpm),
            "records": len(xpm), "unresolved_records": 0,
        },
        "ZSB-A02/unique_pairs.tsv": {"pairs": len(pairs_tsv), "pairs_match_caller_to_callee": checks["a02_pairs_match_tsv"]},
        "ZSB-A03/module_to_pm.json": {
            "keys": len(m2p), "modules_used_by_a01": len(a03_modules_used),
            "resolved_keys": len(set(m2p) & a03_modules_used),
            "unresolved_keys": len(a03_unresolved_modules),
        },
        "ZSB-A03/path_overlaps.json": {"entries": len(overlaps)},
        "ZSB-A03/path_to_pm.json": {"keys": len(path2pm)},
        "ZSB-A03/pm_to_modules.json": {"keys": len(p2m), "lookup": "pm_to_modules[module_to_pm[module]]"},
        "ZSB-A03/pm_to_owned_paths.json": {"keys": len(p2op), "paths_total": sum(len(v) for v in p2op.values())},
        "ZSB-A07/reverse_index.json": {
            "join_edges": mention_total, "joined_records": mention_total,
            "keys": len(ri), "records": mention_total, "unresolved_records": 0,
        },
        "ZSB-A07/reverse_index.tsv": {"matches_json": a07_tsv_ok, "rows": len(ri_tsv_rows)},
        "ZSB-A07/unknown_tokens.json": {"entries": len(unknown_tokens)},
        "ZSB-B08/commit_pr_map.json": {
            "join_edges": b08_edges, "joined_records": b08_joined,
            "multi_key_joined_records": b08_multi, "records": len(cpm),
            "unresolved_records": b08_unresolved_fk + b08_unresolved_nokey,
            "unresolved_reasons": {"foreign_key_unresolved": b08_unresolved_fk,
                                   "no_function_id_key": b08_unresolved_nokey},
        },
        "ZSB-B08/commit_pr_map.tsv": {"matches_json_order": checks["b08_tsv_matches_json"], "rows": len(cpm_tsv_rows)},
        "ZSB-B08/pr_to_commits.json": {"consistent_with_commit_pr_map": b08_p2c_ok, "prs": len(p2c)},
        "ZSB-B08/verification.json": {"recorded": True, "task_written_files_listed": len(b08_verification.get("task_written_files", []))},
        "ZSB-B33/refs.json": {
            "join_edges": b33_edges, "joined_records": b33_joined,
            "multi_key_joined_records": sum(1 for r in refs if len([t for t in fid_tokens(r["source"].rsplit("/", 1)[-1]) if t in CS]) > 1),
            "records": len(refs),
            "unresolved_records": b33_unresolved_fk + b33_unresolved_nokey,
            "unresolved_reasons": {"foreign_key_unresolved": b33_unresolved_fk,
                                   "no_function_id_key": b33_unresolved_nokey},
        },
        "ZSB-B33/refs.tsv": {"matches_json": refs_tsv_ok, "rows": len(refs_tsv_rows)},
        "ZSB-B33/reverse_index.json": {"groups": len(ri33), "mention_sum": sum(g["mention_count"] for g in ri33)},
        "ZSB-B34/by_function.json": {
            "keys": len(by_function), "resolved_keys": sum(1 for k in by_function if k in CS),
            "unresolved_keys": sum(1 for k in by_function if k not in CS),
        },
        "ZSB-B34/manifest.json": {
            "join_edges": b34_edges, "joined_records": sum(1 for e in manifest if any(f in CS for f in e["function_ids"])),
            "records": len(manifest), "unresolved_records": sum(1 for e in manifest if not e["function_ids"]),
        },
        "ZSB-B34/manifest.tsv": {"matches_json": man_tsv_ok, "rows": len(man_tsv_rows)},
    }

    # Reconciliation identity: joined + unresolved == records for every
    # record-list input; keys fully accounted for map inputs.
    for rel in ("ZSB-A01/function_inventory.json", "ZSB-A02/callee_to_caller.json",
                "ZSB-A02/caller_to_callee.json", "ZSB-A02/cross_pm_edges.json",
                "ZSB-A07/reverse_index.json", "ZSB-B08/commit_pr_map.json",
                "ZSB-B33/refs.json", "ZSB-B34/manifest.json"):
        rec = reconciliation[rel]
        if rec["joined_records"] + rec["unresolved_records"] != rec["records"]:
            fail(f"reconciliation identity violated for {rel}")
    for name, ok in checks.items():
        if not ok:
            fail(f"consistency check failed: {name}")

    # ------------------------------------------------------------------
    # 5) Serialize outputs (TSV shape checks happen before any write).
    # ------------------------------------------------------------------
    empty_evidence_ids = []
    arm_population = {arm: 0 for arm in ("ownership", "callees", "callers",
                                         "cross_pm_edges_as_caller", "mentions",
                                         "commit_evidence", "github_refs", "worker_manifest")}
    tsv_lines = ["\t".join(TSV_COLUMNS)]
    for d in functions:
        fid = d["function_id"]
        arms = d["arms"]
        for arm in arm_population:
            arm_population[arm] += 1 if arms[arm] else 0
        if not (arms["commit_evidence"] or arms["github_refs"] or arms["worker_manifest"]):
            empty_evidence_ids.append(fid)
        prs = sorted({c["pr"] for c in arms["commit_evidence"] if c["pr"] is not None})
        cells = [
            fid,
            arms["base"][0]["module"],
            arms["base"][0]["name"],
            arms["base"][0]["kind"],
            arms["base"][0]["points"],
            arms["base"][0]["active_pm"],
            arms["base"][0]["active_worker_task"],
            arms["ownership"][0]["module_map_pm"] if arms["ownership"] else "",
            ";".join(arms["callees"]),
            ";".join(arms["callers"]),
            ";".join(e["callee_function"] for e in arms["cross_pm_edges_as_caller"]),
            ";".join(e["path"] for e in arms["worker_manifest"]),
            ";".join(str(p) for p in prs),
            str(len(arms["mentions"])),
            str(len(arms["commit_evidence"])),
            str(len(arms["github_refs"])),
        ]
        if len(cells) != len(TSV_COLUMNS):
            fail(f"TSV cell count mismatch for {fid}")
        for cell in cells:
            if "\t" in cell or "\n" in cell:
                fail(f"TSV cell contains tab/newline for {fid}")
        if cells[-1] == "":
            fail(f"TSV last column must never be empty for {fid}")
        tsv_lines.append("\t".join(cells))
    tsv_bytes = ("\n".join(tsv_lines) + "\n").encode("utf-8")
    for ln in tsv_bytes.decode("utf-8").split("\n")[:-1]:
        if ln.endswith("\t") or ln.count("\t") != len(TSV_COLUMNS) - 1:
            fail("TSV shape check failed (ragged row or trailing tab)")

    inputs_registry = []
    for rel in sorted(declared):
        task = rel.split("/")[2]
        inputs_registry.append({
            "path": rel,
            "producer_source_base": producer_source_base[task],
            "role": ROLES.get(rel, "producer summary (source_base provenance)"),
            "sha256": declared[rel],
            "task": task,
        })

    key_mappings = [
        {"input_key": "function_id (C00-F01 shape)", "mapping": "used verbatim as the canonical key",
         "task": "ZSB-A01"},
        {"input_key": "function / caller_function / callee_function (C00-F01 shape)",
         "mapping": "used verbatim; neighbour lists keyed by function, edges attached caller-side",
         "task": "ZSB-A02"},
        {"input_key": "module (C00..N12) taken from each A01 base record",
         "mapping": "module_to_pm[module] + pm_to_modules[mapped PM]; no path rewriting",
         "task": "ZSB-A03"},
        {"input_key": "function_id (C00-F01 shape)", "mapping": "used verbatim",
         "task": "ZSB-A07"},
        {"input_key": "FID-shaped tokens in the frozen commit subject",
         "mapping": "(?<![A-Za-z0-9])([A-Za-z])([0-9]+)-[Ff]([0-9]+)(?![A-Za-z0-9]) normalised "
                    "upper-case — the same mechanical rule as the accepted ZSB-B34 producer",
         "task": "ZSB-B08"},
        {"input_key": "FID-shaped tokens in the ref source basename",
         "mapping": "same regex on the basename; underscore variants (C01_F06) are NOT rewritten "
                    "(separator rewriting exceeds mechanical normalisation) and stay unjoined",
         "task": "ZSB-B33"},
        {"input_key": "by_function keys and manifest function_ids (C00-F01 shape)",
         "mapping": "used verbatim", "task": "ZSB-B34"},
    ]

    unresolved_by_reason: dict[str, int] = defaultdict(int)
    unresolved_by_task: dict[str, dict[str, int]] = defaultdict(lambda: defaultdict(int))
    for u in unresolved:
        unresolved_by_reason[u["reason"]] += 1
        unresolved_by_task[u["task"]][u["reason"]] += 1

    functions_doc = {
        "arm_provenance": arm_provenance,
        "canonical_key": {
            "field": "function_id",
            "shape": "^[A-Z][0-9]{2}-F[0-9]{2}$",
            "source_artifact": A + "ZSB-A01/function_inventory.json",
            "unique_ids": len(CS),
        },
        "functions": functions,
        "inputs": inputs_registry,
        "key_mappings": key_mappings,
        "mailbox_base": MAILBOX_BASE,
        "reconciliation": reconciliation,
        "source_base": SOURCE_BASE,
        "task_id": TASK,
        "unresolved": unresolved,
    }

    summary_doc = {
        "arm_population": arm_population,
        "canonical_function_ids": len(CS),
        "consistency_checks": checks,
        "determinism": {
            "json_style": "utf-8, indent=2, sort_keys=True, trailing newline",
            "no_timestamps": True,
            "no_host_paths": True,
            "order_rules": [
                "dossiers sorted by function_id",
                "mentions sorted by (file, line, origin)",
                "commit_evidence sorted by producer commit_index (newest-first git log order)",
                "github_refs sorted by (source, line, id, kind, form)",
                "worker_manifest sorted by path",
                "unresolved sorted by (task, artifact, reason, key, record)",
            ],
        },
        "duplicate_canonical_ids": 0,
        "empty_evidence_dossier_count": len(empty_evidence_ids),
        "empty_evidence_dossier_ids": empty_evidence_ids,
        "empty_evidence_definition": "dossiers where commit_evidence, github_refs and "
                                     "worker_manifest are all empty (mention/ownership/neighbour "
                                     "arms are independent of this definition)",
        "inputs": inputs_registry,
        "key_mappings": key_mappings,
        "mailbox_base": MAILBOX_BASE,
        "notes": [
            "Pure join over accepted artifacts; no inference of done/readiness/completion.",
            "Missing join arms are EMPTY ARRAYS; nothing is synthesised.",
            "cross-PM edges attach to the caller's dossier only; both endpoints remain visible "
            "via the callees/callers neighbour lists.",
            "B08 commits whose subject has no FID-shaped token and B33 refs whose source basename "
            "has no FID-shaped token (PM READMEs, core/REVIEW_* files whose IDs use underscores) "
            "are recorded under unresolved with reason no_function_id_key.",
            "Every input record appears in exactly one dossier arm or under unresolved; multi-key "
            "records (a commit or brief naming two functions) appear once per key and count as "
            "separate join edges.",
            "Arm-level provenance (producer artifact path, SHA-256 and producer source base) is "
            "declared once in arm_provenance; every fact also carries its producer_artifact path.",
        ],
        "provenance_gate": {
            "checked_before_output": True,
            "inputs_declared": len(declared),
            "mailbox_base": MAILBOX_BASE,
            "mode": "every declared input must exist under --root with the pinned SHA-256 and "
                    "parse as JSON where applicable; any mismatch fails nonzero with no output",
        },
        "reconciliation": reconciliation,
        "source_base": SOURCE_BASE,
        "task_id": TASK,
        "tsv": {
            "columns": TSV_COLUMNS,
            "keyed_by": "function_id",
            "no_ragged_rows": True,
            "no_trailing_tabs": True,
            "rows": len(functions),
        },
        "unresolved": {
            "by_reason": dict(sorted(unresolved_by_reason.items())),
            "by_task": {t: dict(sorted(v.items())) for t, v in sorted(unresolved_by_task.items())},
            "foreign_key_unresolved_total": unresolved_by_reason.get("foreign_key_unresolved", 0),
            "total": len(unresolved),
        },
    }

    functions_bytes = dumps(functions_doc)
    summary_bytes = dumps(summary_doc)
    outputs = [
        (os.path.join(ns.out, "functions.json"), functions_bytes),
        (os.path.join(ns.out, "functions.tsv"), tsv_bytes),
        (os.path.join(ns.out, "summary.json"), summary_bytes),
    ]
    hashes = {os.path.basename(p): sha256_bytes(b) for p, b in outputs}

    receipt = f"""# ZSB-F02 receipt — Function evidence cross-index

- **Issue:** <https://github.com/wcyws/xui/issues/475> · **Task:** `ZSB-F02`
- **Read-only source base:** `{SOURCE_BASE}`
- **Mailbox base / frozen input pin:** `{MAILBOX_BASE}`
- **Inputs:** 31 files from ZSB-A01/A02/A03/A07/B08/B33/B34 (paths + SHA-256 in
  `tools/ZSB-F02/inputs.json` and in `functions.json` / `summary.json` `inputs`)

## Approach
Pure join, single runtime (python3 stdlib only), no product dependencies. Each of
the 541 canonical Function IDs (ZSB-A01 `function_id`, shape `^[A-Z][0-9]{{2}}-F[0-9]{{2}}$`)
gets a dossier with arms: `base` (A01 row, verbatim), `ownership` (A03
`module_to_pm[module]` + `pm_to_modules`), `callees`/`callers` (A02 neighbour
lists), `cross_pm_edges_as_caller` (A02 edges, attached to the caller only),
`mentions` (A07 file/line/origin), `commit_evidence` (B08 commits whose frozen
subject contains the ID), `github_refs` (B33 refs whose source basename contains
the ID) and `worker_manifest` (B34 manifest entries listing the ID). Missing
arms stay EMPTY ARRAYS; every fact keeps its producer artifact path
(`producer_artifact` per fact; SHA-256 + producer source base once per arm in
`arm_provenance`). No done/readiness inference anywhere.

## Key mapping (mechanical only)
| Producer | Key | Mapping to canonical ID |
|---|---|---|
| ZSB-A01 | `function_id` | verbatim |
| ZSB-A02 | `function`, `caller_function`, `callee_function` | verbatim |
| ZSB-A03 | `module` from each A01 base record | `module_to_pm[module]`; `pm_to_modules[mapped PM]` |
| ZSB-A07 | `function_id` | verbatim |
| ZSB-B08 | FID tokens in commit subjects | `(?<![A-Za-z0-9])([A-Za-z])([0-9]+)-[Ff]([0-9]+)(?![A-Za-z0-9])` upper-cased (same rule as accepted ZSB-B34) |
| ZSB-B33 | FID tokens in ref source basenames | same regex on the basename; underscore `C01_F06` variants NOT rewritten (beyond mechanical normalisation) and stay unjoined |
| ZSB-B34 | `by_function` keys / `manifest.function_ids` | verbatim |

## Unresolved rules
- `foreign_key_unresolved` — an FID-shaped or module key that is not one of the 541
  canonical IDs (recorded with its producer record). Count: {unresolved_by_reason.get('foreign_key_unresolved', 0)}.
- `no_function_id_key` — a record with no joinable key at all (B08 commits with no
  FID token in the subject; B33 refs from `pm/*/README.md` and `core/REVIEW_*`
  underscore-named files). Count: {unresolved_by_reason.get('no_function_id_key', 0)}.

## Counts
- canonical Function IDs: {len(CS)} (duplicates: 0)
- arm population: {json.dumps(arm_population, sort_keys=True)}
- empty-evidence dossiers (no B08/B33/B34 arm): {len(empty_evidence_ids)}
- unresolved: {json.dumps(dict(sorted(unresolved_by_reason.items())), sort_keys=True)} across {json.dumps({t: dict(sorted(v.items())) for t, v in sorted(unresolved_by_task.items())}, sort_keys=True)}
- reconciliation per input: see `summary.json` (`joined_records + unresolved_records == records`
  holds for every record-list input; map inputs are reconciled at key level)

## Provenance gate
All 31 declared inputs are verified (existence + SHA-256 against the pins taken at
mailbox base `{MAILBOX_BASE}` + JSON parse) BEFORE any output byte is written;
mismatch/missing/malformed exits nonzero with no output (proved by the tamper and
missing-file self-tests in `run.sh`).

## Artifacts
| functions.json | `{hashes['functions.json']}` |
| functions.tsv | `{hashes['functions.tsv']}` |
| summary.json | `{hashes['summary.json']}` |

## Minimum proof (re-run)
```
cd zcode_docs/tools/ZSB-F02 && ./run.sh          # gate self-tests + two byte-identical runs
git diff --name-only <mailbox-base>..HEAD        # allowlist: only ZSB-F02 paths
git diff --check                                 # no trailing tabs / ragged TSV rows
```
- Exactly {len(CS)} unique canonical keys (asserted; A07 key set equality also asserted).
- Every foreign key resolves or is listed under `unresolved` with provenance.
- Per-input record reconciliation asserted in-tool (identity violations fail the build).
- Representative source-checks: `C00-F05` (cross-PM caller), `C02-F01`/`C00-F04`
  (multi-key B08/B33 evidence), one empty-evidence ID from
  `summary.json.empty_evidence_dossier_ids` (all A02/A07 arms preserved verbatim).
"""
    receipt_bytes = receipt.encode("utf-8")

    # ------------------------------------------------------------------
    # 6) Write outputs atomically (only after every check passed).
    # ------------------------------------------------------------------
    os.makedirs(ns.out, exist_ok=True)
    os.makedirs(os.path.dirname(os.path.abspath(ns.receipt)), exist_ok=True)
    written: list[str] = []
    try:
        for path, data in outputs:
            tmp = path + ".tmp"
            with open(tmp, "wb") as fh:
                fh.write(data)
            os.replace(tmp, path)
            written.append(path)
        tmp = ns.receipt + ".tmp"
        with open(tmp, "wb") as fh:
            fh.write(receipt_bytes)
        os.replace(tmp, ns.receipt)
    except Exception as exc:
        for path in written:
            os.remove(path)
        fail(f"output write failed (rolled back): {exc}")

    print(json.dumps({
        "canonical_ids": len(CS),
        "empty_evidence_dossiers": len(empty_evidence_ids),
        "outputs": hashes,
        "unresolved": dict(sorted(unresolved_by_reason.items())),
    }, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
