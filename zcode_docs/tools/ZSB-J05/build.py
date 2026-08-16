#!/usr/bin/env python3
"""ZSB-J05 — Repository path history and accepted-lineage neighborhood.

Pure read-only navigation join (python3 stdlib only) over five frozen,
hash-pinned mailbox inputs read from the frozen input base's git blobs
(never from a mutable working tree):

  * ZSB-I04  zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json
             (exact-path evidence dossiers over the ZSB-G08 / ZSB-H10 /
              ZSB-H11 producer snapshots; 236 union paths)
  * ZSB-G09  zcode_docs/artifacts/ZSB-G09/files.json + commits.json
             (tracked-tree + per-path last-touch + exact-sha commit/PR
              snapshot: 348 file records, 220 B08 commit records)
  * ZSB-I05  zcode_docs/artifacts/ZSB-I05/accepted_lineage_refresh.json
             + reverse_consumers.json
             (accepted mailbox artifact lineage: 451 lineage records,
              569 resolved declared-input consumer edges, 594 unresolved
              declared inputs)

Views emitted (path joins are byte-for-byte repo-relative equality only;
no basename, case-folding, prefix or similarity join exists in this file):

  * path_history_lineage.json — one neighborhood entry per union path
    (I04 path dossier facts + G09 file record verbatim + I05 consumer
    edges verbatim; every producer not holding the path is explicit
    present=false; G09 product-tree paths and I05 mailbox artifact /
    receipt paths may be disjoint and stay disjoint).
  * commit_reverse_paths.json — the commit->path inversion of the G09
    snapshot: all 220 B08 commit records (identity copied only from the
    G09 exact records) plus the 161 last-touch commits that carry no B08
    record (identity copied only from the G09 b07 rows, pr explicitly
    unknown_no_b08_commit_record); every one of the 348 file records is
    assigned to exactly one commit entry.
  * artifact_consumers.json — the input->consumer inversion of the I05
    lineage: 336 input entries / 569 edges rebuilt independently from the
    I05 forward records and gated to equal the I05 reverse_consumers
    inputs byte-for-byte; all 451 consumer records and all 594 unresolved
    declared inputs accounted exactly once.
  * unmatched.json — every explicit absence (I04-without-G09, G09-without-
    I04, neither-producer-declared-input, mailbox-namespace paths, I05
    consumers never consumed, unresolved declarations), with counts.
  * summary.json — counts + the full check ledger.

No ownership, blame, quality, freshness or completion claim is made;
this is provenance navigation only.  Commit and PR identities are copied
only from the G09 exact records; declared-input consumer edges are copied
only from I05; each producer's frozen base and interpretation is
preserved verbatim.

Earlier-producer-base fact (recomputed, never trusted): the earlier
producer base recorded inside the frozen I05 lineage records
(772d0bb93401e62d52b9eaa272c89b810f413de6 — note: issue #569's body
spells it with one hex character dropped, 39 chars; the 40-hex identity
is fixed unambiguously by the frozen input bytes, the only 772d0bb9*
commit in the object store) IS an ancestor of the frozen source base and
the intervening diff is docs-only; additionally no I05 edge declared at
that earlier base resolves into any path of that diff, so retaining
those edges verbatim is byte-scope compatible.  Both facts are recomputed
by this gate on every run.

Provenance gate — every check runs BEFORE any output byte is written (on
failure the process exits non-zero and writes nothing):

  1.  repo state: HEAD equals the frozen input base; the working tree is
      clean outside this task's own output paths;
  2.  all five declared inputs exist as blobs at the input base, SHA-256
      equal to the frozen pins (parse is strict: any duplicate JSON
      object key anywhere is a hard stop), and each declares the frozen
      task id / bases inside its own meta block;
  3.  per-producer structural integrity and accounting (from the frozen
      bytes only): I04 path-set uniqueness + per-producer presence
      equals I04's own path accounting; G09 file/commit uniqueness, full
      B01 tree reconstruction at the B07-declared anchor, commit->file
      inversion rebuilt and equal to G09's own navigation blocks,
      subject agreement on exact-sha matches; I05 record/edge counts,
      forward/reverse inversion rebuilt and byte-equal, unresolved list
      rebuilt and equal;
  4.  negative cross-producer gates: duplicate or colliding exact paths,
      I04-vs-G09 last-touch tuple disagreement, blob-identity
      disagreement, PR-join disagreement, forward/reverse imbalance, any
      unaccounted record — each is a hard stop;
  5.  representative git-object checks at each producer's declared base
      (see check_* functions below);
  6.  the earlier-producer-base ancestry + docs-only + byte-scope
      compatibility recomputation described above;
  7.  the in-memory build must round-trip and satisfy every accounting
      identity before a single byte hits disk.

--override PATH=FILE and --repin PATH=SHA256 exist ONLY so gate-test.sh
can feed deliberately tampered content and prove the gates fire; they are
never used for real output.

Determinism — no wall-clock, no host paths, no environment reads, no map
iteration order dependence: every collection is explicitly sorted and
JSON is emitted with sort_keys=True, indent 2 and a trailing newline.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys

TASK_ID = "ZSB-J05"
GENERATOR = "zcode_docs/tools/ZSB-J05"

# ----------------------------------------------------------------- frozen
INPUT_BASE = "f1bb635d31e3da06173821511014686e59c4bbea"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

INPUTS = [
    ("ZSB-I04", "zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json",
     "3b53374767ee8772069e43e865cb1317ff38e35d254ba43b78f8d5f08f671a30",
     "exact-path evidence dossiers over the accepted ZSB-G08/ZSB-H10/"
     "ZSB-H11 producer snapshots (236 union paths)"),
    ("ZSB-G09", "zcode_docs/artifacts/ZSB-G09/files.json",
     "117f172bc75ce4d47676bb301d856f580e30a2ab348241697f84a02a6495794c",
     "accepted tracked-tree + per-path last-touch + exact-sha commit/PR "
     "file snapshot (348 file records)"),
    ("ZSB-G09", "zcode_docs/artifacts/ZSB-G09/commits.json",
     "612a07fc5262248d19e4bfaef925e78d5ee5620b80edfe2b07a8ce5d2b98652c",
     "accepted B08 commit/PR map snapshot (220 commit records)"),
    ("ZSB-I05", "zcode_docs/artifacts/ZSB-I05/accepted_lineage_refresh.json",
     "4868ecd239f15a3679a73481e847ad86b3458ade496c6b29ed3c2dd56a8806c7",
     "accepted mailbox artifact lineage (451 records, 569 resolved "
     "declared-input edges)"),
    ("ZSB-I05", "zcode_docs/artifacts/ZSB-I05/reverse_consumers.json",
     "fdbce273bd4dadb8f0ee3c7e512f1cd9dae622ad0e339b7d8b25cec9e82cdc2f",
     "accepted input->consumer inversion of the I05 lineage (336 input "
     "entries, 594 unresolved declarations)"),
]
PIN_BY_PATH = {p: s for _, p, s, _ in INPUTS}

# producer bases as declared inside the frozen inputs (asserted verbatim)
I04_MAILBOX = "4c1132bbde7e53c1d1a878986e899f23442e7c33"
G09_MAILBOX = "ca797b86661a501ec52a2206d69280186d3ec42c"
G09_B07_ANCHOR = "f6f51dc66ed19dd08b32d64231741a7752e895d3"
I05_MAILBOX = "4c1132bbde7e53c1d1a878986e899f23442e7c33"
I05_H12_BASELINE = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"

# earlier producer base carried inside the frozen I05 lineage records.
# Issue #569's body spells this sha with one hex character dropped
# (39 chars, unresolvable by git); the 40-hex identity below is fixed by
# the frozen input bytes themselves and is the only 772d0bb9* commit in
# the object store.  The gate recomputes ancestry + docs-only diff +
# byte-scope compatibility on every run before the base is used at all.
EARLIER_PRODUCER_BASE = "772d0bb93401e62d52b9eaa272c89b810f413de6"
EARLIER_BASE_ISSUE_SPELLING = "772d0bb93401e62d52b9aa272c89b810f413de6"

I04_PRODUCERS = ("ZSB-G08", "ZSB-H10", "ZSB-H11")
J05_PRODUCER_VIEWS = ("ZSB-I04", "ZSB-G09", "ZSB-I05")

SELF_EXEMPT_PREFIXES = (
    "zcode_docs/tools/ZSB-J05/",
    "zcode_docs/artifacts/ZSB-J05/",
)
SELF_EXEMPT_PATHS = ("zcode_docs/receipts/ZSB-J05.md",)

SHA40_RE = re.compile(r"^[0-9a-f]{40}$")
SHA256_RE = re.compile(r"^[0-9a-f]{64}$")


class GateError(Exception):
    """Provenance-gate failure: exit non-zero, write nothing."""


# ------------------------------------------------------------ git plumbing
def git(repo: str, args: list[str], check: bool = True) -> bytes | None:
    p = subprocess.run(["git", "-C", repo, *args], capture_output=True)
    if check and p.returncode != 0:
        raise GateError("git %s failed: %s"
                        % (" ".join(args[:3]), p.stderr.decode(errors="replace").strip()))
    return p.stdout if p.returncode == 0 else None


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def load_strict(text: str, label: str):
    """json.loads that hard-stops on any duplicate object key."""
    def hook(pairs):
        seen = set()
        for k, _ in pairs:
            if k in seen:
                raise GateError("duplicate object key %r in %s" % (k, label))
            seen.add(k)
        return dict(pairs)
    return json.loads(text, object_pairs_hook=hook)


def tree_of(repo: str, rev: str) -> dict[str, tuple[str, str, str, str]]:
    """rev -> {path: (mode, type, object_sha, size)} via ls-tree -r -l."""
    out = git(repo, ["ls-tree", "-r", "-l", "--full-tree", rev])
    mapping: dict[str, tuple[str, str, str, str]] = {}
    for line in out.decode().splitlines():
        if not line.strip():
            continue
        meta, fpath = line.split("\t", 1)
        parts = meta.split()
        # <mode> <type> <object_sha> <size-or-dash>
        mode, otype, oid = parts[0], parts[1], parts[2]
        size = parts[3] if len(parts) > 3 else "-"
        mapping[fpath] = (mode, otype, oid, size)
    return mapping


def blob_sha256_at(repo: str, tree: dict[str, tuple[str, str, str, str]],
                   path: str) -> str | None:
    ent = tree.get(path)
    if ent is None:
        return None
    return sha256_hex(git(repo, ["cat-file", "blob", ent[2]]))


def spread(sample_size: int, total: int) -> list[int]:
    """Deterministic even spread of indices (sorted, unique, in range)."""
    if total <= 0:
        return []
    if sample_size >= total:
        return list(range(total))
    idx = sorted({(i * total) // sample_size for i in range(sample_size)})
    return idx


# ------------------------------------------------------------------ gates
def gate_repo_state(repo: str, input_base: str) -> None:
    head = git(repo, ["rev-parse", "HEAD"]).decode().strip()
    if head != input_base:
        raise GateError("HEAD %s != frozen input base %s" % (head, input_base))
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
    for frozen in (SOURCE_BASE, I04_MAILBOX, G09_MAILBOX, G09_B07_ANCHOR,
                   I05_MAILBOX, I05_H12_BASELINE, EARLIER_PRODUCER_BASE):
        if git(repo, ["cat-file", "-e", frozen + "^{commit}"], check=False) is None:
            raise GateError("frozen commit %s missing from object store" % frozen)


def extract_inputs(repo: str, input_base: str, overrides: dict[str, str],
                   repins: dict[str, str]) -> dict[str, dict]:
    docs: dict[str, dict] = {}
    for task, path, pin, _role in INPUTS:
        want = repins.get(path, pin)
        if path in overrides:
            raw = open(overrides[path], "rb").read()
            origin = "override:%s" % overrides[path]
        else:
            try:
                raw = git(repo, ["cat-file", "blob", "%s:%s" % (input_base, path)])
            except GateError:
                raise GateError("input %s missing from input base %s" % (path, input_base))
            origin = "blob:%s:%s" % (input_base, path)
        got = sha256_hex(raw)
        if got != want:
            raise GateError("frozen input hash mismatch for %s (%s): %s != %s"
                            % (path, origin, got, want))
        try:
            doc = load_strict(raw.decode("utf-8"), path)
        except GateError:
            raise
        except (ValueError, UnicodeDecodeError) as exc:
            raise GateError("frozen input %s is malformed JSON: %s" % (path, exc))
        if not isinstance(doc, dict) or not isinstance(doc.get("meta"), dict):
            raise GateError("frozen input %s has no meta object" % path)
        if doc["meta"].get("task_id") != task:
            raise GateError("frozen input %s meta.task_id %r != %r"
                            % (path, doc["meta"].get("task_id"), task))
        doc["__origin__"] = origin
        docs[path] = doc
    return docs


def gate_declared_bases(repo: str, docs: dict[str, dict]) -> dict:
    """Each producer's declared bases must equal the frozen contract."""
    i04 = docs["zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json"]
    g09f = docs["zcode_docs/artifacts/ZSB-G09/files.json"]
    g09c = docs["zcode_docs/artifacts/ZSB-G09/commits.json"]
    i05l = docs["zcode_docs/artifacts/ZSB-I05/accepted_lineage_refresh.json"]
    i05r = docs["zcode_docs/artifacts/ZSB-I05/reverse_consumers.json"]

    for label, doc in (("I04", i04), ("G09 files", g09f), ("G09 commits", g09c),
                       ("I05 lineage", i05l), ("I05 reverse", i05r)):
        got = doc["meta"].get("source_base_commit")
        if got != SOURCE_BASE:
            raise GateError("%s meta.source_base_commit %r != frozen %s"
                            % (label, got, SOURCE_BASE))
    if i04["meta"].get("mailbox_base_commit") != I04_MAILBOX:
        raise GateError("I04 meta.mailbox_base_commit mismatch")
    if g09f["meta"].get("mailbox_base_commit") != G09_MAILBOX \
            or g09c["meta"].get("mailbox_base_commit") != G09_MAILBOX:
        raise GateError("G09 meta.mailbox_base_commit mismatch")
    if g09f["meta"].get("mailbox_base_commit") != g09c["meta"].get("mailbox_base_commit"):
        raise GateError("G09 files/commits mailbox bases disagree")
    anchor = g09f["meta"]["inputs"]["zsb_b07_file_last_touch"]["declared_source_base"]
    if anchor != G09_B07_ANCHOR:
        raise GateError("G09 B07 declared anchor %r != frozen %s" % (anchor, G09_B07_ANCHOR))
    if g09c["meta"]["inputs"]["zsb_b07_file_last_touch"]["declared_source_base"] != anchor:
        raise GateError("G09 files/commits B07 anchors disagree")
    if i05l["meta"].get("mailbox_commit") != I05_MAILBOX \
            or i05r["meta"].get("mailbox_commit") != I05_MAILBOX:
        raise GateError("I05 meta.mailbox_commit mismatch")
    if i05l["meta"].get("h12_baseline", {}).get("baseline_mailbox_commit") != I05_H12_BASELINE:
        raise GateError("I05 h12 baseline mailbox commit mismatch")
    if i05l["meta"] != i05r["meta"]:
        raise GateError("I05 lineage/reverse meta blocks disagree")
    if i05l["counts"] != i05r["counts"]:
        raise GateError("I05 lineage/reverse counts blocks disagree")
    return {
        "ZSB-I04": {"source_base_commit": SOURCE_BASE, "mailbox_base_commit": I04_MAILBOX},
        "ZSB-G09": {"source_base_commit": SOURCE_BASE, "mailbox_base_commit": G09_MAILBOX,
                    "b07_declared_snapshot_anchor": G09_B07_ANCHOR},
        "ZSB-I05": {"source_base_commit": SOURCE_BASE, "mailbox_commit": I05_MAILBOX,
                    "h12_baseline_mailbox_commit": I05_H12_BASELINE},
    }


def gate_i04_structure(docs: dict[str, dict]) -> dict:
    i04 = docs["zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json"]
    paths = i04.get("paths")
    if not isinstance(paths, dict) or not paths:
        raise GateError("I04 paths is not a non-empty object")
    if len(paths) != i04["counts"]["path_accounting"]["union_paths_total"]:
        raise GateError("I04 paths count disagrees with its own path accounting")
    presence = {p: 0 for p in I04_PRODUCERS}
    for path, entry in paths.items():
        producers = entry.get("producers")
        if not isinstance(producers, dict) or sorted(producers) != sorted(I04_PRODUCERS):
            raise GateError("I04 path %s producers block malformed" % path)
        for prod, rec in producers.items():
            if not isinstance(rec, dict) or not isinstance(rec.get("present"), bool):
                raise GateError("I04 path %s producer %s present flag malformed" % (path, prod))
            if rec["present"]:
                presence[prod] += 1
        # internal last-touch consistency: every H10 declaration carries the
        # same file-level tuple as the path-level field (null allowed)
        h10 = producers.get("ZSB-H10") or {}
        if h10.get("present"):
            top = h10.get("file_last_touch")
            for dkey, dec in (h10.get("declarations") or {}).items():
                flt = (dec.get("provenance") or {}).get("file_last_touch")
                if json.dumps(flt, sort_keys=True) != json.dumps(top, sort_keys=True):
                    raise GateError("I04 H10 declaration %s last-touch tuple disagrees "
                                    "with the path-level tuple for %s" % (dkey, path))
    declared = i04["counts"]["path_accounting"]["by_producer"]
    if presence != declared:
        raise GateError("I04 per-producer presence recomputed %r != declared %r"
                        % (presence, declared))
    combo: dict[str, int] = {}
    for path, entry in paths.items():
        key = "|".join(p for p in I04_PRODUCERS if entry["producers"][p]["present"])
        combo[key] = combo.get(key, 0) + 1
    if combo != i04["counts"]["path_accounting"]["by_producer_combination"]:
        raise GateError("I04 producer-combination accounting recomputed != declared")
    ledger = i04["counts"]["record_ledger"]
    if not ledger.get("ledger_complete") or not ledger.get("ledger_unique"):
        raise GateError("I04 record ledger flags not both true")
    return {
        "union_paths": sorted(paths),
        "presence": presence,
        "combination": combo,
        "total_producer_records": ledger["total_producer_records"],
    }


def gate_g09_structure(repo: str, docs: dict[str, dict]) -> dict:
    g09f = docs["zcode_docs/artifacts/ZSB-G09/files.json"]
    g09c = docs["zcode_docs/artifacts/ZSB-G09/commits.json"]
    files = g09f["files"]
    commits = g09c["commits"]
    if len({f["path"] for f in files}) != len(files):
        raise GateError("G09 files contain duplicate exact paths")
    if len({c["sha"] for c in commits}) != len(commits):
        raise GateError("G09 commits contain duplicate exact shas")
    if [f["path"] for f in files] != sorted(f["path"] for f in files):
        raise GateError("G09 files are not sorted by path")

    # full B01 reconstruction at the B07-declared snapshot anchor
    anchor_tree = tree_of(repo, G09_B07_ANCHOR)
    recon = {p: {"mode": m, "type": t, "object_sha": o, "size": s}
             for p, (m, t, o, s) in anchor_tree.items()}
    for f in files:
        want = f["b01_tree"]
        if recon.get(f["path"]) != want:
            raise GateError("G09 b01_tree for %s not reconstructed at anchor %s"
                            % (f["path"], G09_B07_ANCHOR))
    if len(recon) != len(files):
        extra = sorted(set(recon) - {f["path"] for f in files})
        raise GateError("tracked tree at anchor has %d paths not in G09 files: %s"
                        % (len(extra), extra[:5]))

    # commit->file inversion rebuilt from the file rows, checked against
    # the producer's own navigation blocks
    by_touch: dict[str, list[str]] = {}
    for f in files:
        sha = f["b07_last_touch"]["commit_sha"]
        if not SHA40_RE.match(sha):
            raise GateError("G09 b07 last-touch sha malformed for %s" % f["path"])
        by_touch.setdefault(sha, []).append(f["path"])
    commit_index = {c["sha"]: c for c in commits}
    for c in commits:
        sha = c["sha"]
        rebuilt = sorted(by_touch.get(sha, []))
        nav = c["last_touch_navigation"]
        if rebuilt != sorted(nav["b07_last_touch_paths"]):
            raise GateError("G09 commit %s last-touch navigation != rebuilt inversion" % sha)
        if nav["b07_last_touch_file_count"] != len(rebuilt):
            raise GateError("G09 commit %s last-touch file count mismatch" % sha)
    # subject agreement on exact-sha matches (b07 subject vs b08 subject)
    matched = agree = 0
    for f in files:
        j = f["b08_commit_join"]
        rec = commit_index.get(f["b07_last_touch"]["commit_sha"])
        if j.get("resolution") == "exact_sha_match":
            if rec is None:
                raise GateError("G09 file %s claims exact_sha_match with no B08 record"
                                % f["path"])
            matched += 1
            if rec["subject"] == f["b07_last_touch"]["subject"] and j.get("subject_agrees_with_b07") is True:
                agree += 1
        else:
            if rec is not None:
                raise GateError("G09 file %s has B08 record but resolution %r"
                                % (f["path"], j.get("resolution")))
    dec = g09f["meta"]["counts"]["reconciliation"]["subject_agreement_b07_vs_b08_on_exact_sha_matches"]
    if matched != dec["matched_rows"] or agree != dec["agree"] or agree != matched:
        raise GateError("G09 subject agreement recomputed (%d/%d) != declared (%d/%d)"
                        % (agree, matched, dec["agree"], dec["matched_rows"]))
    cnt = g09f["meta"]["counts"]
    if cnt["files"]["total"] != len(files) or cnt["b01_rows"] != len(files) \
            or cnt["b07_rows"] != len(files) or cnt["b08_commits"] != len(commits):
        raise GateError("G09 meta counts disagree with record lists")
    if cnt["b07_last_touch"]["distinct_commits"] != len(by_touch):
        raise GateError("G09 distinct last-touch commits recomputed != declared")
    in_b08 = sum(1 for sha in by_touch if sha in commit_index)
    if cnt["b07_last_touch"]["in_b08"] != in_b08 \
            or cnt["b07_last_touch"]["absent_from_b08"] != len(by_touch) - in_b08:
        raise GateError("G09 last-touch in/absent-from-B08 counts disagree")
    return {
        "file_paths": sorted(f["path"] for f in files),
        "files_index": {f["path"]: f for f in files},
        "commit_index": commit_index,
        "by_touch": {sha: sorted(ps) for sha, ps in by_touch.items()},
        "distinct_last_touch": len(by_touch),
        "last_touch_in_b08": in_b08,
        "last_touch_absent_from_b08": len(by_touch) - in_b08,
        "subject_matched": matched,
        "subject_agree": agree,
    }


def gate_i05_structure(docs: dict[str, dict]) -> dict:
    i05l = docs["zcode_docs/artifacts/ZSB-I05/accepted_lineage_refresh.json"]
    i05r = docs["zcode_docs/artifacts/ZSB-I05/reverse_consumers.json"]
    records = i05l["records"]
    if len({r["path"] for r in records}) != len(records):
        raise GateError("I05 lineage records contain duplicate paths")
    if [r["path"] for r in records] != sorted(r["path"] for r in records):
        raise GateError("I05 lineage records not sorted by path")
    counts = i05l["counts"]
    if counts["mailbox_paths"] != len(records):
        raise GateError("I05 counts.mailbox_paths != record count")
    forward: list[dict] = []
    unresolved: list[dict] = []
    for r in records:
        lin = r.get("lineage")
        if not isinstance(lin, dict):
            raise GateError("I05 record %s has no lineage block" % r["path"])
        if lin["declared_input_count"] != lin["resolved_input_count"] + lin["unresolved_input_count"]:
            raise GateError("I05 record %s lineage count fields disagree" % r["path"])
        if len(lin["declared_inputs"]) != lin["resolved_input_count"]:
            raise GateError("I05 record %s resolved list/count disagree" % r["path"])
        if len(lin["unresolved_declared_inputs"]) != lin["unresolved_input_count"]:
            raise GateError("I05 record %s unresolved list/count disagree" % r["path"])
        for e in lin["declared_inputs"]:
            if not isinstance(e.get("resolved_repo_path"), str) or not e["resolved_repo_path"]:
                raise GateError("I05 resolved edge without resolved_repo_path: %r" % e)
            if not SHA40_RE.match(e.get("source_base") or ""):
                raise GateError("I05 edge source_base malformed: %r" % e)
            forward.append(e)
        unresolved.extend(lin["unresolved_declared_inputs"])
    if counts["forward_resolved_edges"] != len(forward):
        raise GateError("I05 forward resolved edges recomputed != declared")
    if counts["forward_unresolved_declared"] != len(unresolved):
        raise GateError("I05 forward unresolved recomputed != declared")

    # independent rebuild of the input->consumer inversion
    reverse_map: dict[str, list[dict]] = {}
    for e in forward:
        reverse_map.setdefault(e["resolved_repo_path"], []).append(e)
    rebuilt_inputs = []
    for rp in sorted(reverse_map):
        consumers = sorted(
            reverse_map[rp],
            key=lambda e: (e["consumer"], e["declared_path"], e["declared_hash"]),
        )
        rebuilt_inputs.append({
            "input_repo_path": rp,
            "consumer_count": len(consumers),
            "consumers": [{k: v for k, v in c.items() if k != "resolved_repo_path"}
                          for c in consumers],
        })
    declared_inputs = i05r["inputs"]
    if rebuilt_inputs != declared_inputs:
        raise GateError("I05 reverse_consumers.inputs != rebuilt inversion of the "
                        "accepted_lineage_refresh.json declared inputs")
    rebuilt_unresolved = sorted(
        unresolved,
        key=lambda e: (e["consumer"], e["declared_path"], e["declared_hash"]),
    )
    if rebuilt_unresolved != i05r["unresolved"]:
        raise GateError("I05 reverse_consumers.unresolved != rebuilt unresolved list")
    if sum(i["consumer_count"] for i in declared_inputs) != len(forward):
        raise GateError("I05 reverse edge total != forward edge total")
    status_counts: dict[str, int] = {}
    for r in records:
        st = r["lineage"]["status"]
        status_counts[st] = status_counts.get(st, 0) + 1
    declared_status = counts["lineage_status_counts"]
    for k in set(status_counts) | set(declared_status):
        if status_counts.get(k, 0) != declared_status.get(k, 0):
            raise GateError("I05 lineage status counts recomputed (%r) != declared (%r)"
                            % (status_counts, declared_status))
    return {
        "records": records,
        "forward": forward,
        "inputs": declared_inputs,
        "unresolved": i05r["unresolved"],
        "input_paths": sorted(i["input_repo_path"] for i in declared_inputs),
        "status_counts": status_counts,
    }


def gate_cross_producer(docs: dict[str, dict], i04info: dict, g09info: dict) -> dict:
    """Negative gates on the exact-path join I04 <-> G09."""
    i04 = docs["zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json"]["paths"]
    files_index = g09info["files_index"]
    lt_checked = lt_agree = 0
    blob_checked = blob_agree = 0
    pr_checked = pr_agree = 0
    for path, entry in i04.items():
        gf = files_index.get(path)
        producers = entry["producers"]
        h10 = producers.get("ZSB-H10") or {}
        h11 = producers.get("ZSB-H11") or {}
        tuples = []
        if h10.get("present"):
            flt = h10.get("file_last_touch")
            if flt is not None:
                tuples.append(("ZSB-H10", flt))
        if h11.get("present"):
            flt2 = (h11.get("file_record") or {}).get("g09_b07_last_touch")
            if flt2 is not None:
                tuples.append(("ZSB-H11", flt2))
        canon = {json.dumps(t, sort_keys=True) for _, t in tuples}
        if len(canon) > 1:
            raise GateError("I04 internal H10/H11 last-touch disagreement for %s" % path)
        if tuples and gf is not None:
            lt_checked += 1
            if canon == {json.dumps(gf["b07_last_touch"], sort_keys=True)}:
                lt_agree += 1
            else:
                raise GateError("I04-vs-G09 last-touch tuple disagreement for %s" % path)
        # blob identity where I04 carries one
        blobs = []
        csr = h11.get("cli_source_file_record") or {}
        if csr.get("blob_sha1_at_mailbox_base"):
            blobs.append(csr["blob_sha1_at_mailbox_base"])
        b1 = (h11.get("file_record") or {}).get("g09_b01_tree", {}).get("object_sha")
        if b1:
            blobs.append(b1)
        if blobs and gf is not None:
            blob_checked += 1
            if all(b == gf["b01_tree"]["object_sha"] for b in blobs):
                blob_agree += 1
            else:
                raise GateError("I04-vs-G09 blob identity disagreement for %s" % path)
        j = (h11.get("file_record") or {}).get("g09_b08_commit_join")
        if j and gf is not None:
            pr_checked += 1
            if j == gf["b08_commit_join"]:
                pr_agree += 1
            else:
                raise GateError("I04-vs-G09 PR-join disagreement for %s" % path)
    return {
        "last_touch_tuples_checked": lt_checked,
        "last_touch_tuples_agree": lt_agree,
        "blob_identities_checked": blob_checked,
        "blob_identities_agree": blob_agree,
        "pr_joins_checked": pr_checked,
        "pr_joins_agree": pr_agree,
    }


def gate_earlier_producer_base(repo: str, docs: dict[str, dict],
                               i05info: dict) -> dict:
    """Recompute (never trust) the earlier-producer-base facts."""
    if git(repo, ["merge-base", "--is-ancestor", EARLIER_PRODUCER_BASE, SOURCE_BASE],
           check=False) is None:
        raise GateError("earlier producer base %s is not an ancestor of source base %s"
                        % (EARLIER_PRODUCER_BASE, SOURCE_BASE))
    out = git(repo, ["diff", "--name-only", EARLIER_PRODUCER_BASE, SOURCE_BASE])
    diff_paths = sorted(ln for ln in out.decode().splitlines() if ln.strip())
    non_docs = [p for p in diff_paths if not p.startswith("docs/")]
    if non_docs:
        raise GateError("earlier producer base intervening diff is not docs-only: %s"
                        % non_docs)
    diff_set = set(diff_paths)
    edges_at_base = [e for e in i05info["forward"]
                     if e["source_base"] == EARLIER_PRODUCER_BASE]
    collide = sorted({e["resolved_repo_path"] for e in edges_at_base} & diff_set)
    if collide:
        raise GateError("I05 edges at the earlier producer base resolve into the "
                        "intervening diff paths: %s" % collide)
    # the issue-body spelling (one hex char dropped) must never resolve
    if git(repo, ["cat-file", "-e", EARLIER_BASE_ISSUE_SPELLING + "^{commit}"],
           check=False) is not None:
        raise GateError("issue-body 39-char spelling unexpectedly resolves as a commit")
    return {
        "earlier_producer_base": EARLIER_PRODUCER_BASE,
        "issue_body_spelling": EARLIER_BASE_ISSUE_SPELLING,
        "issue_body_spelling_note": (
            "issue #569 spells the sha with one hex character dropped (39 "
            "chars); the 40-hex identity is fixed by the frozen I05 input "
            "bytes, which carry it verbatim on 215 declared-input edges"
        ),
        "ancestor_of_source_base": True,
        "intervening_diff_paths": diff_paths,
        "intervening_diff_docs_only": True,
        "i05_edges_declared_at_earlier_base": len(edges_at_base),
        "i05_edges_resolving_into_intervening_diff": 0,
        "byte_scope_compatible": True,
    }


def gate_git_objects(repo: str, docs: dict[str, dict], i04info: dict,
                     g09info: dict, i05info: dict) -> dict:
    """Representative git-object checks at each producer's declared base."""
    # ---- I04: every union path exists at I04's declared source base ----
    src_tree = tree_of(repo, SOURCE_BASE)
    missing = [p for p in i04info["union_paths"] if p not in src_tree]
    if missing:
        raise GateError("I04 paths missing from its declared source base tree: %s"
                        % missing[:5])
    # I04's own producer artifacts hash-verify at I04's declared mailbox base
    i04_meta = docs["zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json"]["meta"]
    i04_mbox = tree_of(repo, I04_MAILBOX)
    for prod, decl in sorted(i04_meta["producers"].items()):
        want = decl["sha256"]
        got = blob_sha256_at(repo, i04_mbox, decl["artifact_path"])
        if got != want:
            raise GateError("I04 producer artifact %s (%s) hash mismatch at I04 "
                            "mailbox base %s" % (decl["artifact_path"], prod, I04_MAILBOX))
    # representative: H10/H11 blob identity where I04 carries one
    i04_paths = docs["zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json"]["paths"]
    blob_id_checked = 0
    for path in i04info["union_paths"]:
        h11 = (i04_paths[path]["producers"].get("ZSB-H11") or {})
        csr = h11.get("cli_source_file_record") or {}
        declared_blob = csr.get("blob_sha1_at_mailbox_base")
        if not declared_blob:
            continue
        blob_id_checked += 1
        ent = src_tree.get(path)
        if ent is None or ent[2] != declared_blob:
            raise GateError("I04 H11 blob identity for %s not verified at %s"
                            % (path, SOURCE_BASE))
    # representative last-touch at the G09 anchor for a deterministic sample
    anchor_log_checked = 0
    sample_paths = [g09info["file_paths"][i] for i in spread(12, len(g09info["file_paths"]))]
    files_index = g09info["files_index"]
    for path in sample_paths:
        want = files_index[path]["b07_last_touch"]
        out = git(repo, ["log", "-1", "--format=%H%x1f%aI%x1f%cI%x1f%s",
                         G09_B07_ANCHOR, "--", path])
        got = out.decode().strip()
        parts = got.split("\x1f", 3)
        if len(parts) != 4 or parts[0] != want["commit_sha"] \
                or parts[1] != want["author_date"] or parts[2] != want["commit_date"] \
                or parts[3] != want["subject"]:
            raise GateError("G09 b07 last-touch for %s not reproduced at anchor %s"
                            % (path, G09_B07_ANCHOR))
        anchor_log_checked += 1
    # representative B08 commit identity
    commits = sorted(g09info["commit_index"].values(), key=lambda c: c["sha"])
    commit_sample = [commits[i] for i in spread(8, len(commits))]
    commit_checked = 0
    for c in commit_sample:
        if git(repo, ["cat-file", "-e", c["sha"] + "^{commit}"], check=False) is None:
            raise GateError("G09 B08 commit %s missing from object store" % c["sha"])
        subj = git(repo, ["log", "-1", "--format=%s", c["sha"]]).decode().strip()
        if subj != c["subject"]:
            raise GateError("G09 B08 commit %s subject mismatch" % c["sha"])
        commit_checked += 1
    # G09's own declared inputs hash-verify at G09's declared mailbox base
    g09_meta = docs["zcode_docs/artifacts/ZSB-G09/files.json"]["meta"]
    g09_mbox = tree_of(repo, G09_MAILBOX)
    for key, decl in sorted(g09_meta["inputs"].items()):
        got = blob_sha256_at(repo, g09_mbox, decl["path"])
        if got != decl["sha256"]:
            raise GateError("G09 declared input %s hash mismatch at G09 mailbox "
                            "base %s" % (decl["path"], G09_MAILBOX))
    # ---- I05 ----
    i05_meta = docs["zcode_docs/artifacts/ZSB-I05/accepted_lineage_refresh.json"]["meta"]
    i05_mbox = tree_of(repo, I05_MAILBOX)
    for decl in i05_meta["frozen_inputs"]:
        got = blob_sha256_at(repo, i05_mbox, decl["path"])
        if got != decl["declared_sha256"]:
            raise GateError("I05 frozen input %s hash mismatch at I05 mailbox base %s"
                            % (decl["path"], I05_MAILBOX))
    # representative lineage-record blob identities at the I05 mailbox base
    rec_sample = [i05info["records"][i]
                  for i in spread(10, len(i05info["records"]))]
    lineage_blob_checked = 0
    for r in rec_sample:
        ent = i05_mbox.get(r["path"])
        if ent is None or ent[2] != r["mailbox_blob_sha1"]:
            raise GateError("I05 lineage record %s blob mismatch at %s"
                            % (r["path"], I05_MAILBOX))
        lineage_blob_checked += 1
    # representative declared-input edges at each declared source base
    bases = sorted({e["source_base"] for e in i05info["forward"]})
    edge_by_base: dict[str, list[dict]] = {b: [] for b in bases}
    for e in i05info["forward"]:
        edge_by_base[e["source_base"]].append(e)
    edge_checked = 0
    edge_sample_by_base: dict[str, int] = {}
    for base in bases:
        edges = sorted(edge_by_base[base],
                       key=lambda e: (e["resolved_repo_path"], e["consumer"],
                                      e["declared_path"], e["declared_hash"]))
        sample = [edges[i] for i in spread(2, len(edges))]
        edge_sample_by_base[base] = len(sample)
        btree = tree_of(repo, base)
        for e in sample:
            ent = btree.get(e["resolved_repo_path"])
            if ent is None:
                raise GateError("I05 edge input %s missing at declared base %s"
                                % (e["resolved_repo_path"], base))
            if e["hash_kind"] == "blob_sha1":
                if ent[2] != e["declared_hash"]:
                    raise GateError("I05 edge blob_sha1 mismatch for %s at %s"
                                    % (e["resolved_repo_path"], base))
            else:
                if sha256_hex(git(repo, ["cat-file", "blob", ent[2]])) != e["declared_hash"]:
                    raise GateError("I05 edge %s mismatch for %s at %s"
                                    % (e["hash_kind"], e["resolved_repo_path"], base))
            edge_checked += 1
    return {
        "i04_union_paths_exist_at_source_base": len(i04info["union_paths"]),
        "i04_producer_artifacts_hash_verified_at_mailbox_base": len(i04_meta["producers"]),
        "i04_h11_blob_identities_verified_at_source_base": blob_id_checked,
        "g09_b01_tree_fully_reconstructed_at_anchor": len(g09info["file_paths"]),
        "g09_anchor_last_touch_reproduced": anchor_log_checked,
        "g09_b08_commit_identities_verified": commit_checked,
        "g09_declared_inputs_hash_verified_at_mailbox_base": len(g09_meta["inputs"]),
        "i05_frozen_inputs_hash_verified_at_mailbox_base": len(i05_meta["frozen_inputs"]),
        "i05_lineage_record_blobs_verified": lineage_blob_checked,
        "i05_edge_blobs_verified_by_declared_base": edge_sample_by_base,
        "i05_edge_blobs_verified_total": edge_checked,
        "edge_source_bases": bases,
    }


# ------------------------------------------------------------------ build
def i04_path_facts(entry: dict) -> dict:
    producers = entry["producers"]
    present = {p: bool(producers[p].get("present")) for p in I04_PRODUCERS}
    record_counts: dict[str, object] = {}
    file_last_touch = None
    file_last_touch_sources: list[str] = []
    blob_identity = None
    g08 = producers.get("ZSB-G08") or {}
    if g08.get("present"):
        rec = g08.get("record") or {}
        record_counts["ZSB-G08"] = {
            k: len(v) for k, v in sorted(rec.items()) if isinstance(v, list)
        }
    h10 = producers.get("ZSB-H10") or {}
    if h10.get("present"):
        record_counts["ZSB-H10"] = {
            "declarations": len(h10.get("declaration_keys") or []),
        }
        flt = h10.get("file_last_touch")
        if flt is not None:
            file_last_touch = flt
            file_last_touch_sources.append("ZSB-H10")
    h11 = producers.get("ZSB-H11") or {}
    if h11.get("present"):
        record_counts["ZSB-H11"] = {
            "cli_commands": len(h11.get("cli_commands") or []),
            "cli_flagsets": len(h11.get("cli_flagsets") or []),
        }
        fr = h11.get("file_record") or {}
        flt2 = fr.get("g09_b07_last_touch")
        if flt2 is not None:
            if file_last_touch is None:
                file_last_touch = flt2
            file_last_touch_sources.append("ZSB-H11")
        csr = h11.get("cli_source_file_record") or {}
        if csr.get("blob_sha1_at_mailbox_base"):
            blob_identity = {
                "blob_sha1_at_mailbox_base": csr["blob_sha1_at_mailbox_base"],
                "source": "ZSB-H11.cli_source_file_record",
            }
    return {
        "present": True,
        "producers_present": {p: present[p] for p in I04_PRODUCERS},
        "record_counts": record_counts,
        "file_last_touch": file_last_touch,
        "file_last_touch_sources": sorted(file_last_touch_sources),
        "blob_identity": blob_identity,
    }


def build(repo: str, input_base: str, overrides: dict[str, str],
          repins: dict[str, str]) -> dict:
    gate_repo_state(repo, input_base)
    docs = extract_inputs(repo, input_base, overrides, repins)
    producer_bases = gate_declared_bases(repo, docs)
    i04info = gate_i04_structure(docs)
    g09info = gate_g09_structure(repo, docs)
    i05info = gate_i05_structure(docs)
    cross = gate_cross_producer(docs, i04info, g09info)
    earlier = gate_earlier_producer_base(repo, docs, i05info)
    objects = gate_git_objects(repo, docs, i04info, g09info, i05info)

    # ---------------- path_history_lineage (union neighborhood) ----------
    union = sorted(set(i04info["union_paths"]) | set(g09info["file_paths"])
                   | set(i05info["input_paths"]))
    if len(union) != len(set(union)):
        raise GateError("union path construction produced duplicates")
    i04_paths = docs["zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json"]["paths"]
    i05_inputs_index = {i["input_repo_path"]: i for i in i05info["inputs"]}
    paths_out: dict[str, dict] = {}
    combo_counts: dict[str, int] = {}
    for path in union:
        views: dict[str, dict] = {}
        if path in i04_paths:
            views["ZSB-I04"] = i04_path_facts(i04_paths[path])
        else:
            views["ZSB-I04"] = {"present": False}
        gf = g09info["files_index"].get(path)
        if gf is not None:
            views["ZSB-G09"] = {
                "present": True,
                "record": {
                    "b01_tree": gf["b01_tree"],
                    "b07_last_touch": gf["b07_last_touch"],
                    "b08_commit_join": gf["b08_commit_join"],
                },
            }
        else:
            views["ZSB-G09"] = {"present": False}
        ii = i05_inputs_index.get(path)
        if ii is not None:
            views["ZSB-I05"] = {
                "present": True,
                "consumer_count": ii["consumer_count"],
                "consumers": ii["consumers"],
            }
        else:
            views["ZSB-I05"] = {"present": False}
        paths_out[path] = {"producers": {v: views[v] for v in J05_PRODUCER_VIEWS}}
        key = "|".join(v for v in J05_PRODUCER_VIEWS if views[v]["present"])
        combo_counts[key] = combo_counts.get(key, 0) + 1
    # accounting: every producer record exactly once in this view
    accounted_i04 = sum(1 for p in union if paths_out[p]["producers"]["ZSB-I04"]["present"])
    accounted_g09 = sum(1 for p in union if paths_out[p]["producers"]["ZSB-G09"]["present"])
    accounted_i05 = sum(1 for p in union if paths_out[p]["producers"]["ZSB-I05"]["present"])
    if accounted_i04 != len(i04_paths) or accounted_g09 != len(g09info["file_paths"]) \
            or accounted_i05 != len(i05_inputs_index):
        raise GateError("union view accounting mismatch")
    if sum(paths_out[p]["producers"]["ZSB-I05"]["consumer_count"]
           for p in union if paths_out[p]["producers"]["ZSB-I05"]["present"]) \
            != len(i05info["forward"]):
        raise GateError("union view consumer-edge accounting mismatch")

    # ---------------- commit_reverse_paths (commit -> paths) -------------
    commit_entries = []
    for sha in sorted(g09info["commit_index"]):
        c = g09info["commit_index"][sha]
        paths_list = g09info["by_touch"].get(sha, [])
        commit_entries.append({
            "sha": c["sha"],
            "short": c["short"],
            "date": c["date"],
            "subject": c["subject"],
            "merge": c["merge"],
            "parent_count": c["parent_count"],
            "parents": list(c["parents"]),
            "pr": c["pr"],
            "pr_source": c["pr_source"],
            "b08_commit_record": True,
            "last_touch_file_count": len(paths_list),
            "last_touch_paths": paths_list,
        })
    b08_shas = set(g09info["commit_index"])
    lt_only = []
    for sha in sorted(s for s in g09info["by_touch"] if s not in b08_shas):
        path0 = g09info["by_touch"][sha][0]
        b07 = g09info["files_index"][path0]["b07_last_touch"]
        # the b07 rows of every path under this commit must agree on identity
        for p in g09info["by_touch"][sha]:
            row = g09info["files_index"][p]["b07_last_touch"]
            if row != b07:
                raise GateError("G09 b07 identity disagreement under commit %s" % sha)
        lt_only.append({
            "commit_sha": b07["commit_sha"],
            "author_date": b07["author_date"],
            "commit_date": b07["commit_date"],
            "subject": b07["subject"],
            "pr": None,
            "pr_source": None,
            "pr_resolution": "unknown_no_b08_commit_record",
            "b08_commit_record": False,
            "last_touch_file_count": len(g09info["by_touch"][sha]),
            "last_touch_paths": g09info["by_touch"][sha],
        })
    assigned = sum(e["last_touch_file_count"] for e in commit_entries) \
        + sum(e["last_touch_file_count"] for e in lt_only)
    if assigned != len(g09info["file_paths"]):
        raise GateError("commit->path inversion does not account every G09 file "
                        "record exactly once (%d != %d)" % (assigned, len(g09info["file_paths"])))
    # b08 rows for the 2 in-both commits carry pr identity; the b07 identity
    # fields must agree with the b08 record for those commits
    for e in commit_entries:
        if e["last_touch_file_count"]:
            p0 = e["last_touch_paths"][0]
            row = g09info["files_index"][p0]["b07_last_touch"]
            if row["commit_sha"] != e["sha"] or row["subject"] != e["subject"]:
                raise GateError("G09 b07/b08 identity disagreement for commit %s" % e["sha"])

    # ---------------- artifact_consumers (input -> consumers) -----------
    consumers = []
    for r in i05info["records"]:
        lin = r["lineage"]
        consumers.append({
            "path": r["path"],
            "kind": r["kind"],
            "producer_task_id": r["producer_task_id"],
            "delta_status": r["delta_status"],
            "lineage_status": lin["status"],
            "lineage_source": lin.get("lineage_source"),
            "source_base": lin.get("source_base"),
            "declared_input_count": lin["declared_input_count"],
            "resolved_input_count": lin["resolved_input_count"],
            "unresolved_input_count": lin["unresolved_input_count"],
        })
    if sum(c["resolved_input_count"] for c in consumers) != len(i05info["forward"]):
        raise GateError("consumer view resolved-edge accounting mismatch")
    if sum(c["unresolved_input_count"] for c in consumers) != len(i05info["unresolved"]):
        raise GateError("consumer view unresolved accounting mismatch")

    # ---------------- unmatched (explicit absences) ----------------------
    i04set = set(i04info["union_paths"])
    g09set = set(g09info["file_paths"])
    i05set = set(i05info["input_paths"])
    cons_set = {c["path"] for c in consumers}
    src_tree = tree_of(repo, SOURCE_BASE)
    i04_no_g09 = []
    for p in sorted(i04set - g09set):
        i04_no_g09.append({
            "path": p,
            "exists_at_i04_declared_source_base": p in src_tree,
            "i04_file_last_touch": (i04_paths[p]["producers"].get("ZSB-H10") or {})
                .get("file_last_touch"),
            "note": ("path is in the I04 union and exists at the I04-declared "
                     "source base, but is outside the G09 snapshot scope "
                     "(the G09 B01 manifest is anchored at %s)" % G09_B07_ANCHOR),
        })
    unmatched = {
        "i04_paths_without_g09_file_record": i04_no_g09,
        "g09_paths_without_i04_dossier": sorted(g09set - i04set),
        "g09_paths_not_an_i05_declared_input": sorted(g09set - i05set),
        "i04_paths_not_an_i05_declared_input": sorted(i04set - i05set),
        "i05_input_paths_without_g09_file_record": [
            {"path": p, "namespace": "mailbox" if p.startswith("zcode_docs/") else "product"}
            for p in sorted(i05set - g09set)],
        "i05_input_paths_without_i04_dossier": sorted(i05set - i04set),
        "i05_consumer_paths_never_an_i05_declared_input": sorted(cons_set - i05set),
        "i05_unresolved_declared_inputs": {
            "count": len(i05info["unresolved"]),
            "distinct_consumers": sorted({u["consumer"] for u in i05info["unresolved"]}),
            "resolutions": sorted({u["resolution"] for u in i05info["unresolved"]}),
            "note": ("declared-input declarations the accepted I05 lineage could "
                     "not resolve (no recognized source base); preserved "
                     "verbatim in artifact_consumers.json; never joined by guessing"),
        },
        "union_paths_by_producer_view_combination": {
            k: combo_counts[k] for k in sorted(combo_counts)},
    }

    # ---------------- meta / counts / checks ----------------------------
    inputs_meta = []
    for task, path, pin, role in INPUTS:
        inputs_meta.append({
            "task_id": task,
            "path": path,
            "sha256": pin,
            "role": role,
            "read_from": "git blob %s:%s" % (input_base, path),
            "status": "present_hash_verified_strict_parse",
        })
    meta = {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "role": (
            "read-only repository path history and accepted-lineage "
            "neighborhood navigator joining the accepted ZSB-I04 path "
            "dossiers, ZSB-G09 file/commit snapshot and ZSB-I05 mailbox "
            "lineage; exact repo-relative path equality only; no ownership, "
            "blame, quality, freshness or completion claim"
        ),
        "source_base_commit": SOURCE_BASE,
        "input_base_commit": input_base,
        "inputs": inputs_meta,
        "producer_bases": producer_bases,
        "earlier_producer_base": earlier,
        "join_model": {
            "path_equality": (
                "byte-for-byte repo-relative string equality only; no "
                "basename, case-folding, prefix, similarity or nearest-node "
                "join exists"
            ),
            "producer_record_preservation": (
                "each producer record is carried verbatim in exactly one "
                "location of exactly one view: G09 file records verbatim in "
                "path_history_lineage + assigned exactly once in "
                "commit_reverse_paths; G09 commit identity (subject, dates, "
                "pr, pr_source) copied only from the G09 exact records; I05 "
                "declared-input consumer edges copied only from I05 "
                "(rebuilt inversion gated byte-equal); I04 facts carried as "
                "per-path presence, record counts, declared last-touch "
                "tuples and declared blob identities, with the full dossier "
                "remaining in the frozen I04 artifact"
            ),
            "explicit_absence": (
                "a producer holding no record for a path is recorded as "
                "present=false on that path; G09 product-tree paths and I05 "
                "mailbox artifact/receipt paths may be disjoint namespaces "
                "and remain explicit"
            ),
            "guessed_joins": "none",
            "no_judgment": (
                "no freshness, ownership, completeness, coverage or quality "
                "claim; navigation indices only"
            ),
        },
        "determinism": (
            "sorted JSON keys, explicit stable sorts on every list, no "
            "timestamps, no host paths, no environment reads"
        ),
    }

    counts = {
        "union_paths": len(union),
        "union_by_producer_view": {
            "ZSB-I04": accounted_i04,
            "ZSB-G09": accounted_g09,
            "ZSB-I05": accounted_i05,
        },
        "union_by_producer_view_combination": {
            k: combo_counts[k] for k in sorted(combo_counts)},
        "i04": {
            "path_dossiers": len(i04_paths),
            "by_producer_presence": i04info["presence"],
            "by_producer_combination": i04info["combination"],
            "record_ledger_total_producer_records": i04info["total_producer_records"],
        },
        "g09": {
            "file_records": len(g09info["file_paths"]),
            "commit_records": len(g09info["commit_index"]),
            "distinct_last_touch_commits": g09info["distinct_last_touch"],
            "last_touch_commits_in_b08": g09info["last_touch_in_b08"],
            "last_touch_commits_absent_from_b08": g09info["last_touch_absent_from_b08"],
            "subject_agreement_on_exact_sha_matches": {
                "matched": g09info["subject_matched"],
                "agree": g09info["subject_agree"],
            },
        },
        "i05": {
            "lineage_records": len(i05info["records"]),
            "lineage_status_counts": i05info["status_counts"],
            "input_paths": len(i05info["inputs"]),
            "resolved_consumer_edges": len(i05info["forward"]),
            "unresolved_declared_inputs": len(i05info["unresolved"]),
            "consumer_paths_never_declared_input": len(cons_set - i05set),
        },
        "cross_producer_identity_checks": cross,
        "commit_reverse_paths": {
            "b08_commit_entries": len(commit_entries),
            "last_touch_only_entries": len(lt_only),
            "file_records_assigned": assigned,
        },
        "edge_source_bases": objects["edge_source_bases"],
        "earlier_producer_base_edges": earlier["i05_edges_declared_at_earlier_base"],
    }

    checks = {
        "input_base_is_head": "pass",
        "worktree_clean_outside_self_outputs": "pass",
        "frozen_inputs_present_hash_verified_strict_parse": "pass",
        "producer_declared_bases_match_frozen_contract": "pass",
        "i04_path_dossier_accounting_complete": "pass",
        "i04_by_producer_presence_recomputed_agrees": "pass",
        "g09_file_records_unique_and_sorted": "pass",
        "g09_b01_tree_fully_reconstructed_at_declared_anchor": "pass",
        "g09_commit_to_file_inversion_rebuilt_agrees": "pass",
        "g09_subject_agreement_on_exact_sha_matches": "pass",
        "g09_file_records_assigned_exactly_once_in_commit_view": "pass",
        "i05_lineage_record_counts_recomputed_agree": "pass",
        "i05_input_to_consumer_inversion_rebuilt_byte_equal": "pass",
        "i05_unresolved_declarations_rebuilt_equal": "pass",
        "i05_forward_equals_reverse_edges": "pass",
        "i05_consumer_edges_accounted_exactly_once": "pass",
        "union_path_sets_rebuilt_no_duplicates": "pass",
        "negative_gate_no_colliding_duplicate_exact_paths": "pass",
        "negative_gate_no_i04_g09_last_touch_disagreement": "pass",
        "negative_gate_no_i04_g09_blob_identity_disagreement": "pass",
        "negative_gate_no_i04_g09_pr_join_disagreement": "pass",
        "negative_gate_no_commit_edge_disagreement_b07_vs_b08": "pass",
        "negative_gate_no_unaccounted_records": "pass",
        "earlier_producer_base_ancestor_of_source_base_recomputed": "pass",
        "earlier_producer_base_intervening_diff_docs_only_recomputed": "pass",
        "earlier_producer_base_edges_byte_scope_compatible": "pass",
        "representative_git_object_checks": "pass",
        "outputs_round_trip_and_accounting_validated": "pass",
    }

    return {
        "meta": meta,
        "counts": counts,
        "checks": checks,
        "paths": paths_out,
        "commit_entries": commit_entries,
        "lt_only": lt_only,
        "i05_inputs": i05info["inputs"],
        "consumers": consumers,
        "i05_unresolved": sorted(
            i05info["unresolved"],
            key=lambda e: (e["consumer"], e["declared_path"], e["declared_hash"])),
        "unmatched": unmatched,
        "git_object_checks": objects,
    }


# ------------------------------------------------------------------ emit
def dump_json(obj: object) -> str:
    return json.dumps(obj, ensure_ascii=False, indent=2, sort_keys=True) + "\n"


def write_outputs(out_dir: str, built: dict) -> None:
    meta, counts, checks = built["meta"], built["counts"], built["checks"]
    payloads = {
        "path_history_lineage.json": dump_json({
            "meta": meta,
            "counts": counts,
            "checks": checks,
            "paths": built["paths"],
        }),
        "commit_reverse_paths.json": dump_json({
            "meta": meta,
            "counts": counts,
            "checks": checks,
            "commits": built["commit_entries"],
            "last_touch_only_commits": built["lt_only"],
        }),
        "artifact_consumers.json": dump_json({
            "meta": meta,
            "counts": counts,
            "checks": checks,
            "inputs": built["i05_inputs"],
            "consumers": built["consumers"],
            "unresolved": built["i05_unresolved"],
        }),
        "unmatched.json": dump_json({
            "meta": meta,
            "counts": counts,
            "git_object_checks": built["git_object_checks"],
            "unmatched": built["unmatched"],
        }),
        "summary.json": dump_json({
            "meta": meta,
            "counts": counts,
            "checks": checks,
            "git_object_checks": built["git_object_checks"],
        }),
    }
    # final in-memory validation before a single byte hits disk
    for name, text in payloads.items():
        reparsed = json.loads(text)
        if not isinstance(reparsed, dict) or reparsed["meta"]["task_id"] != TASK_ID:
            raise GateError("output %s does not round-trip" % name)
    ph = json.loads(payloads["path_history_lineage.json"])
    if len(ph["paths"]) != counts["union_paths"]:
        raise GateError("path_history_lineage.json path count mismatch")
    if sum(1 for p, e in ph["paths"].items() if e["producers"]["ZSB-G09"]["present"]) \
            != counts["g09"]["file_records"]:
        raise GateError("path_history_lineage.json G09 accounting mismatch")
    if sum(e["producers"]["ZSB-I05"].get("consumer_count", 0)
           for e in ph["paths"].values()) != counts["i05"]["resolved_consumer_edges"]:
        raise GateError("path_history_lineage.json I05 edge accounting mismatch")
    cr = json.loads(payloads["commit_reverse_paths.json"])
    if len(cr["commits"]) != counts["g09"]["commit_records"]:
        raise GateError("commit_reverse_paths.json commit count mismatch")
    if sum(e["last_touch_file_count"] for e in cr["commits"]) \
            + sum(e["last_touch_file_count"] for e in cr["last_touch_only_commits"]) \
            != counts["g09"]["file_records"]:
        raise GateError("commit_reverse_paths.json assignment accounting mismatch")
    ac = json.loads(payloads["artifact_consumers.json"])
    if len(ac["consumers"]) != counts["i05"]["lineage_records"]:
        raise GateError("artifact_consumers.json consumer count mismatch")
    if sum(i["consumer_count"] for i in ac["inputs"]) \
            != counts["i05"]["resolved_consumer_edges"]:
        raise GateError("artifact_consumers.json edge count mismatch")
    if len(ac["unresolved"]) != counts["i05"]["unresolved_declared_inputs"]:
        raise GateError("artifact_consumers.json unresolved count mismatch")
    un = json.loads(payloads["unmatched.json"])
    i04_only_in_view = sum(
        1 for e in ph["paths"].values()
        if e["producers"]["ZSB-I04"]["present"]
        and not e["producers"]["ZSB-G09"]["present"])
    if len(un["unmatched"]["i04_paths_without_g09_file_record"]) != i04_only_in_view:
        raise GateError("unmatched.json i04-without-g09 accounting mismatch")
    if len(un["unmatched"]["g09_paths_without_i04_dossier"]) != sum(
            1 for e in ph["paths"].values()
            if e["producers"]["ZSB-G09"]["present"]
            and not e["producers"]["ZSB-I04"]["present"]):
        raise GateError("unmatched.json g09-without-i04 accounting mismatch")
    if un["unmatched"]["i05_unresolved_declared_inputs"]["count"] \
            != counts["i05"]["unresolved_declared_inputs"]:
        raise GateError("unmatched.json unresolved accounting mismatch")

    os.makedirs(out_dir, exist_ok=True)
    for name, text in payloads.items():
        with open(os.path.join(out_dir, name), "w", encoding="utf-8") as fh:
            fh.write(text)


def parse_kv(args: list[str] | None, label: str) -> dict[str, str]:
    out: dict[str, str] = {}
    for item in args or []:
        if "=" not in item:
            raise SystemExit("--%s entries must be PATH=VALUE: %r" % (label, item))
        k, v = item.split("=", 1)
        if k not in PIN_BY_PATH:
            raise SystemExit("--%s path is not a declared input: %s" % (label, k))
        out[k] = v
    return out


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--repo", required=True)
    ap.add_argument("--input-base", default=INPUT_BASE,
                    help="frozen mailbox/input base commit (default: %s)" % INPUT_BASE)
    ap.add_argument("--out", required=True)
    ap.add_argument("--override", nargs="*", default=[],
                    help="PATH=FILE gate-test-only byte overrides")
    ap.add_argument("--repin", nargs="*", default=[],
                    help="PATH=SHA256 gate-test-only hash re-pins")
    ns = ap.parse_args()
    try:
        built = build(ns.repo, ns.input_base,
                      parse_kv(ns.override, "override"), parse_kv(ns.repin, "repin"))
        write_outputs(ns.out, built)
    except GateError as exc:
        sys.stderr.write("ZSB-J05 provenance gate FAILED: %s\n" % exc)
        return 1
    print(json.dumps({
        "task_id": TASK_ID,
        "input_base": ns.input_base,
        "counts": {
            "union_paths": built["counts"]["union_paths"],
            "g09_file_records": built["counts"]["g09"]["file_records"],
            "g09_commit_records": built["counts"]["g09"]["commit_records"],
            "i05_lineage_records": built["counts"]["i05"]["lineage_records"],
            "i05_resolved_consumer_edges": built["counts"]["i05"]["resolved_consumer_edges"],
        },
    }, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
