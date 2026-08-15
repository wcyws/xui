#!/usr/bin/env python3
"""ZSB-G08 — Documentation and Function evidence navigation (mechanical join).

Joins the seventeen accepted documentation-structure and Function-evidence
artifacts

  * ZSB-A06  links.json / missing.json / ambiguous.json   (markdown links)
  * ZSB-A07  reverse_index.json                           (Function-ID mentions)
  * ZSB-B29  headings.json                                (headings + anchors)
  * ZSB-B31  fenced.json / inline.json                    (code inventory)
  * ZSB-B32  tables.json / failures.json                  (GFM tables)
  * ZSB-B33  refs.json / reverse_index.json               (GitHub references)
  * ZSB-B34  by_function.json / manifest.json             (worker doc manifest)
  * ZSB-B35  assets.json / images.json / missing.json     (assets / images)
  * ZSB-F02  functions.json                               (Function dossiers)

into ONE direct navigation index keyed by exact repo-relative path
(`docs/<p>` for every documentation fact, the bare repo path for
`origin=source-comment` Function-ID mentions), with per-Function reverse
entries for all 541 canonical Function IDs and per normalized reference
token (`<repository|->:<kind>:<id>`) entries for every GitHub reference.

Navigation links carry ONLY exact repo-relative path, line/anchor,
normalized reference token and Function ID. Missing / ambiguous / failure
facts are preserved verbatim in unresolved.json; no documentation quality,
completeness, readiness or currentness conclusion is drawn anywhere.

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree; the pinned mailbox commit
     ca797b86661a501ec52a2206d69280186d3ec42c exists; if the checkout sits
     exactly at the mailbox commit, every frozen input on disk must hash to
     its pin (refuses uncommitted tampering of a plain checkout).
  2. All seventeen frozen inputs are extracted from the mailbox commit's
     blobs (git show <commit>:<path>, never a mutable working tree) into a
     task-private mktemp scratch dir (removed on exit); every SHA-256 must
     equal its frozen pin and every input must parse as JSON.
  3. Structural integrity per input (field presence/types, Function-ID
     shape, B33 token-key rebuild, B31 fence arithmetic, B34 regroup).
  4. Cross-producer reconciliation: F02 Function IDs == A07 keys (541),
     F02 mentions == A07 mentions per Function, B34 by_function ==
     regroup(B34 manifest), B33 reverse-index mentions == B33 refs records,
     A06 missing.json == links[status=missing], and every documentation
     path referenced by any producer exists in the frozen source-base tree
     64499df (docs/ tree for documentation facts, repo root for
     source-comment mentions and assets); the ONLY allowed absent path is
     a target of an A06 status=missing link (that absence is the preserved
     missing fact itself).

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, explicit stable sorts for every array, indent 2, ensure_ascii=False
(UTF-8 documentation text), trailing newline. No timestamps, no host
paths, no environment data, no runtime versions. Two fresh isolated runs
are byte-identical.

Usage: join.py --repo <repo> [--mailbox <sha>] [--source-repo <repo>]
               [--out-dir <dir>]
"""

import argparse
import atexit
import collections
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile

TASK_ID = "ZSB-G08"
GENERATOR = "zcode_docs/tools/ZSB-G08"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-G08 path-existence checks and "
    "source-checks (issue #511 frozen contract); each documentation "
    "producer ran at its own pinned source base recorded inside its own "
    "artifacts, which are consumed here as frozen mailbox blobs"
)
MAILBOX_BASE_COMMIT = "ca797b86661a501ec52a2206d69280186d3ec42c"

FID_RE = re.compile(r"^[A-Z][0-9]{2}-F[0-9]{2}$")
HEX64_RE = re.compile(r"^[0-9a-f]{64}$")

# (path, sha256 pin, producer task, role in this join)
INPUT_PINS = [
    ("zcode_docs/artifacts/ZSB-A06/ambiguous.json",
     "37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570",
     "ZSB-A06", "ambiguous markdown link records (preserved fact)"),
    ("zcode_docs/artifacts/ZSB-A06/links.json",
     "2d12d9e43b996e7f5d06cb6faefaa5b03286b22fa4ff8ab397ba870d2f8104b3",
     "ZSB-A06", "markdown link records (ok/missing/external)"),
    ("zcode_docs/artifacts/ZSB-A06/missing.json",
     "24c0edb6322b6481ee8613d52bd7ad4f675320f71c13e14491069cd70b99418d",
     "ZSB-A06", "missing markdown link records (preserved fact)"),
    ("zcode_docs/artifacts/ZSB-A07/reverse_index.json",
     "95389475b7c5cf39a36cbad7f446d138020cd26111da64a9c88397d1a73d4069",
     "ZSB-A07", "Function-ID mention reverse index (docs + source comments)"),
    ("zcode_docs/artifacts/ZSB-B29/headings.json",
     "bc84e43427c2e524e1383deddfadca907d546aa6e394d931f1725381d4fb23b5",
     "ZSB-B29", "markdown headings with rendered anchors"),
    ("zcode_docs/artifacts/ZSB-B31/fenced.json",
     "3af2d4c5b11a360ee4aed50b1e55112f55a0092c95a6d11e93005a0f522c0917",
     "ZSB-B31", "fenced code blocks"),
    ("zcode_docs/artifacts/ZSB-B31/inline.json",
     "0752e81b417249db24f95ea553991f117e92163580fdbb00b9696b734f2ada90",
     "ZSB-B31", "inline code spans"),
    ("zcode_docs/artifacts/ZSB-B32/failures.json",
     "37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570",
     "ZSB-B32", "table parse failures (preserved fact)"),
    ("zcode_docs/artifacts/ZSB-B32/tables.json",
     "9c9cc42471812a9b22b7d138a1c15b003ee776d6d384c1c72fb92b12ddafa28e",
     "ZSB-B32", "GFM tables"),
    ("zcode_docs/artifacts/ZSB-B33/refs.json",
     "511ddbf5aa71e37a89db1f6f9a3b3b8c78ac7a1b08ca13ab472e7d18125c7d2b",
     "ZSB-B33", "GitHub reference mentions"),
    ("zcode_docs/artifacts/ZSB-B33/reverse_index.json",
     "8820e410a18ea59b8ce8c4daa4e2f492c5e5bccfd5cbaacc6a7255410003b60e",
     "ZSB-B33", "GitHub reference reverse index"),
    ("zcode_docs/artifacts/ZSB-B34/by_function.json",
     "23856231115dfc5838368e13a9ea7f6c807d80dea16873c0b9abf42596cf4839",
     "ZSB-B34", "Function-ID to worker-doc grouping"),
    ("zcode_docs/artifacts/ZSB-B34/manifest.json",
     "33ab9c62824fdb9cf1f331c08170f2e4f6f57a2938fa1aea5be9fcc082b5778f",
     "ZSB-B34", "worker document manifest"),
    ("zcode_docs/artifacts/ZSB-B35/assets.json",
     "814cf620fc5d068470c642101f6090747a4242e04809b9a2b1439f86d21dc4f8",
     "ZSB-B35", "repo-tracked image assets"),
    ("zcode_docs/artifacts/ZSB-B35/images.json",
     "37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570",
     "ZSB-B35", "markdown image references (preserved fact)"),
    ("zcode_docs/artifacts/ZSB-B35/missing.json",
     "37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570",
     "ZSB-B35", "missing image targets (preserved fact)"),
    ("zcode_docs/artifacts/ZSB-F02/functions.json",
     "32087d8b98782357705f76a8ba91a8939a30f33f47a7f301a7e39bf09d87567a",
     "ZSB-F02", "Function evidence dossiers (canonical Function IDs)"),
]

LINK_FIELDS = ("anchor", "anchor_ok", "col", "file_ok", "form", "kind",
               "line", "outside_docs", "raw", "ref_label", "resolved",
               "source", "status", "style", "target_file")
LINK_OPTIONAL = ("outside_docs",)  # absent on ZSB-A06 external link records
ORIGINS = ("docs", "source-comment")
REF_KINDS = ("commit", "issue", "pull")
REF_FORMS = ("bare_sha", "md_link", "plain_url")
ARM_KEYS = ("base", "callees", "callers", "commit_evidence",
            "cross_pm_edges_as_caller", "github_refs", "mentions",
            "ownership", "worker_manifest")


class GateError(Exception):
    pass


def fail(msg):
    raise GateError(msg)


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 16), b""):
            h.update(chunk)
    return h.hexdigest()


def is_int(v):
    return isinstance(v, int) and not isinstance(v, bool)


def git(repo, *args):
    proc = subprocess.run(["git", "-C", repo, *args], capture_output=True,
                          text=True)
    if proc.returncode != 0:
        fail("git %s failed: %s" % (" ".join(args), proc.stderr.strip()))
    return proc.stdout


# ---------------------------------------------------------------------------
# Gate steps 1+2: repo / mailbox commit / frozen input bytes
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    head = git(repo, "rev-parse", "HEAD").strip()
    if head == mailbox:
        for path, pin, _task, _role in INPUT_PINS:
            disk = os.path.join(repo, path)
            if not os.path.exists(disk):
                fail("input missing on disk at mailbox checkout: %s" % path)
            if sha256_file(disk) != pin:
                fail("on-disk input tampered at mailbox checkout: %s" % path)
    scratch = tempfile.mkdtemp(prefix="zsb-g08-inputs-")
    atexit.register(shutil.rmtree, scratch, ignore_errors=True)
    extracted = {}
    for path, pin, _task, _role in INPUT_PINS:
        target = os.path.join(scratch, path.replace("/", os.sep))
        os.makedirs(os.path.dirname(target), exist_ok=True)
        proc = subprocess.run(
            ["git", "-C", repo, "show", "%s:%s" % (mailbox, path)],
            capture_output=True)
        if proc.returncode != 0:
            fail("input missing at mailbox commit %s: %s" % (mailbox, path))
        with open(target, "wb") as fh:
            fh.write(proc.stdout)
        got = sha256_file(target)
        if got != pin:
            fail("hash mismatch for %s: got %s, pinned %s" % (path, got, pin))
        extracted[path] = target
    return extracted


def load_inputs(extracted):
    docs = {}
    for path, target in extracted.items():
        try:
            with open(target, "r", encoding="utf-8") as fh:
                docs[path] = json.load(fh)
        except (ValueError, UnicodeDecodeError) as exc:
            fail("input %s does not parse as UTF-8 JSON: %s" % (path, exc))
    return docs


# ---------------------------------------------------------------------------
# Gate step 3: structural integrity per input (frozen bytes only)
# ---------------------------------------------------------------------------

def check_list(doc, path):
    if not isinstance(doc, list):
        fail("%s malformed: top level is not a list" % path)
    return doc


def check_links(records, path):
    for r in records:
        if not isinstance(r, dict):
            fail("%s malformed: non-object record" % path)
        for f in LINK_FIELDS:
            if f not in r and f not in LINK_OPTIONAL:
                fail("%s malformed: record missing field %r" % (path, f))
        if r["status"] not in ("ambiguous", "external", "missing", "ok"):
            fail("%s malformed: bad status %r" % (path, r["status"]))
        if r["kind"] not in ("external", "relative"):
            fail("%s malformed: bad kind %r" % (path, r["kind"]))
        if not is_int(r["line"]) or r["line"] < 1 or not is_int(r["col"]) \
                or r["col"] < 0:
            # col == 0 is a producer-recorded "no column captured" fact
            fail("%s malformed: bad line/col" % path)
        if not isinstance(r["raw"], str) or not r["raw"]:
            fail("%s malformed: bad raw" % path)
        if not isinstance(r["source"], str) or not r["source"]:
            fail("%s malformed: bad source" % path)


def check_headings(records, path):
    seen = set()
    for r in records:
        if not isinstance(r, dict):
            fail("%s malformed: non-object record" % path)
        for f in ("anchor", "dup_index", "level", "line", "raw", "source",
                  "text"):
            if f not in r:
                fail("%s malformed: record missing field %r" % (path, f))
        if not is_int(r["level"]) or not 1 <= r["level"] <= 6:
            fail("%s malformed: bad level" % path)
        if not is_int(r["line"]) or r["line"] < 1:
            fail("%s malformed: bad line" % path)
        if not is_int(r["dup_index"]) or r["dup_index"] < 0:
            fail("%s malformed: bad dup_index" % path)
        if not isinstance(r["anchor"], str) or not isinstance(r["raw"], str) \
                or not isinstance(r["source"], str) or not r["source"]:
            fail("%s malformed: bad string field" % path)
        key = (r["source"], r["anchor"])
        if key in seen:
            fail("%s malformed: duplicate (source, anchor) %r" % (path, key))
        seen.add(key)


def check_fenced(records, path):
    for r in records:
        if not isinstance(r, dict):
            fail("%s malformed: non-object record" % path)
        for f in ("content_sha256", "end", "fence_char", "fence_len", "lang",
                  "line_count", "source", "start", "terminated"):
            if f not in r:
                fail("%s malformed: record missing field %r" % (path, f))
        if not is_int(r["start"]) or r["start"] < 1 or not is_int(r["end"]) \
                or r["end"] <= r["start"]:
            fail("%s malformed: bad start/end" % path)
        if r["fence_char"] not in ("`", "~") or not is_int(r["fence_len"]) \
                or r["fence_len"] < 3:
            fail("%s malformed: bad fence" % path)
        if r["line_count"] != r["end"] - r["start"] - 1:
            fail("%s malformed: line_count disagrees with start/end" % path)
        if not isinstance(r["content_sha256"], str) \
                or not HEX64_RE.match(r["content_sha256"]):
            fail("%s malformed: bad content_sha256" % path)


def check_inline(records, path):
    for r in records:
        if not isinstance(r, dict):
            fail("%s malformed: non-object record" % path)
        for f in ("col", "line", "source", "ticklen"):
            if f not in r:
                fail("%s malformed: record missing field %r" % (path, f))
        if not is_int(r["line"]) or r["line"] < 1 or not is_int(r["col"]) \
                or r["col"] < 0 or not is_int(r["ticklen"]) \
                or r["ticklen"] < 1:
            # col == 0 is a producer-recorded "no column captured" fact
            fail("%s malformed: bad line/col/ticklen" % path)


def check_tables(records, path):
    for r in records:
        if not isinstance(r, dict):
            fail("%s malformed: non-object record" % path)
        for f in ("column_count", "data_row_count", "end_line", "header",
                  "header_cell_count", "source", "start_line",
                  "table_sha256", "total_row_count"):
            if f not in r:
                fail("%s malformed: record missing field %r" % (path, f))
        if not is_int(r["start_line"]) or r["start_line"] < 1 \
                or not is_int(r["end_line"]) or r["end_line"] <= r["start_line"]:
            fail("%s malformed: bad start_line/end_line" % path)
        if not isinstance(r["header"], list) \
                or not all(isinstance(c, str) for c in r["header"]) \
                or r["header_cell_count"] != len(r["header"]):
            fail("%s malformed: bad header" % path)
        if not isinstance(r["table_sha256"], str) \
                or not HEX64_RE.match(r["table_sha256"]):
            fail("%s malformed: bad table_sha256" % path)


def check_refs(records, path):
    for r in records:
        if not isinstance(r, dict):
            fail("%s malformed: non-object record" % path)
        for f in ("form", "id", "kind", "line", "repository", "source"):
            if f not in r:
                fail("%s malformed: record missing field %r" % (path, f))
        if r["kind"] not in REF_KINDS or r["form"] not in REF_FORMS:
            fail("%s malformed: bad kind/form" % path)
        if not is_int(r["line"]) or r["line"] < 1:
            fail("%s malformed: bad line" % path)
        if not isinstance(r["id"], str) or not r["id"]:
            fail("%s malformed: bad id" % path)
        if r["kind"] == "commit" and not re.fullmatch(
                r"[0-9a-f]{40}", r["id"]):
            fail("%s malformed: commit id is not 40-hex" % path)
        if not (r["repository"] is None
                or isinstance(r["repository"], str)):
            fail("%s malformed: bad repository" % path)


def ref_token(repository, kind, ident):
    return "%s:%s:%s" % (repository if repository else "-", kind, ident)


def check_refs_reverse(records, path):
    for r in records:
        if not isinstance(r, dict):
            fail("%s malformed: non-object record" % path)
        for f in ("id", "key", "kind", "mention_count", "mentions",
                  "repository"):
            if f not in r:
                fail("%s malformed: record missing field %r" % (path, f))
        if r["key"] != ref_token(r["repository"], r["kind"], r["id"]):
            fail("%s malformed: key %r does not rebuild" % (path, r["key"]))
        if not isinstance(r["mentions"], list) \
                or r["mention_count"] != len(r["mentions"]):
            fail("%s malformed: mention_count disagrees with mentions" % path)
        for m in r["mentions"]:
            if not isinstance(m, dict) or "form" not in m or "line" not in m \
                    or "source" not in m:
                fail("%s malformed: bad mention record" % path)
            if not is_int(m["line"]) or m["line"] < 1:
                fail("%s malformed: bad mention line" % path)


def check_a07(doc, path):
    if not isinstance(doc, dict):
        fail("%s malformed: top level is not an object" % path)
    for fid, records in doc.items():
        if not FID_RE.match(fid):
            fail("%s malformed: key %r is not a Function ID" % (path, fid))
        if not isinstance(records, list):
            fail("%s malformed: value for %r is not a list" % (path, fid))
        for r in records:
            if not isinstance(r, dict):
                fail("%s malformed: non-object mention" % path)
            for f in ("file", "line", "origin"):
                if f not in r:
                    fail("%s malformed: mention missing %r" % (path, f))
            if r["origin"] not in ORIGINS:
                fail("%s malformed: bad origin %r" % (path, r["origin"]))
            if not isinstance(r["file"], str) or not r["file"] \
                    or not is_int(r["line"]) or r["line"] < 1:
                fail("%s malformed: bad mention file/line" % path)


def check_b34(manifest, by_function, mpath, bpath):
    if not isinstance(manifest, list) or not isinstance(by_function, dict):
        fail("%s or %s malformed: bad top level" % (mpath, bpath))
    for m in manifest:
        if not isinstance(m, dict):
            fail("%s malformed: non-object record" % mpath)
        for f in ("function_ids", "path", "sha256"):
            if f not in m:
                fail("%s malformed: record missing field %r" % (mpath, f))
        if not isinstance(m["path"], str) or not m["path"]:
            fail("%s malformed: bad path" % mpath)
        if not isinstance(m["sha256"], str) or not HEX64_RE.match(m["sha256"]):
            fail("%s malformed: bad sha256" % mpath)
        if not isinstance(m["function_ids"], list) \
                or not all(FID_RE.match(x) for x in m["function_ids"]):
            fail("%s malformed: bad function_ids" % mpath)
    for fid, paths in by_function.items():
        if not FID_RE.match(fid):
            fail("%s malformed: key %r is not a Function ID" % (bpath, fid))
        if not isinstance(paths, list) \
                or not all(isinstance(p, str) for p in paths):
            fail("%s malformed: bad path list for %r" % (bpath, fid))


def check_assets(records, path):
    for r in records:
        if not isinstance(r, dict):
            fail("%s malformed: non-object record" % path)
        for f in ("bytes", "format", "path", "sha256"):
            if f not in r:
                fail("%s malformed: record missing field %r" % (path, f))
        if not isinstance(r["path"], str) or not r["path"]:
            fail("%s malformed: bad path" % path)
        if not isinstance(r["sha256"], str) or not HEX64_RE.match(r["sha256"]):
            fail("%s malformed: bad sha256" % path)
        if not is_int(r["bytes"]) or r["bytes"] < 0:
            fail("%s malformed: bad bytes" % path)


def check_f02(doc, path):
    for section in ("arm_provenance", "canonical_key", "functions", "inputs",
                    "mailbox_base", "source_base", "task_id", "unresolved"):
        if section not in doc:
            fail("%s malformed: missing section %r" % (path, section))
    if doc["task_id"] != "ZSB-F02":
        fail("%s malformed: task_id != ZSB-F02" % path)
    if not isinstance(doc["functions"], list):
        fail("%s malformed: functions is not a list" % path)
    seen = set()
    for entry in doc["functions"]:
        if not isinstance(entry, dict) or "function_id" not in entry \
                or "arms" not in entry:
            fail("%s malformed: bad function entry" % path)
        fid = entry["function_id"]
        if not isinstance(fid, str) or not FID_RE.match(fid):
            fail("%s malformed: bad function_id %r" % (path, fid))
        if fid in seen:
            fail("%s malformed: duplicate function_id %r" % (path, fid))
        seen.add(fid)
        arms = entry["arms"]
        if not isinstance(arms, dict) or any(k not in arms for k in ARM_KEYS):
            fail("%s malformed: arms missing a section for %r" % (path, fid))
        for m in arms["mentions"]:
            if not isinstance(m, dict) or not all(
                    k in m for k in ("file", "line", "origin")):
                fail("%s malformed: bad mention for %r" % (path, fid))
    if doc["canonical_key"].get("unique_ids") != len(doc["functions"]):
        fail("%s malformed: canonical_key.unique_ids disagrees" % path)
    if not isinstance(doc["unresolved"], list):
        fail("%s malformed: unresolved is not a list" % path)


def structural_checks(docs):
    links = check_list(docs["zcode_docs/artifacts/ZSB-A06/links.json"],
                       "ZSB-A06/links.json")
    check_links(links, "ZSB-A06/links.json")
    missing = check_list(docs["zcode_docs/artifacts/ZSB-A06/missing.json"],
                         "ZSB-A06/missing.json")
    check_links(missing, "ZSB-A06/missing.json")
    ambiguous = check_list(docs["zcode_docs/artifacts/ZSB-A06/ambiguous.json"],
                           "ZSB-A06/ambiguous.json")
    check_links(ambiguous, "ZSB-A06/ambiguous.json")
    a07 = docs["zcode_docs/artifacts/ZSB-A07/reverse_index.json"]
    check_a07(a07, "ZSB-A07/reverse_index.json")
    headings = check_list(docs["zcode_docs/artifacts/ZSB-B29/headings.json"],
                          "ZSB-B29/headings.json")
    check_headings(headings, "ZSB-B29/headings.json")
    fenced = check_list(docs["zcode_docs/artifacts/ZSB-B31/fenced.json"],
                        "ZSB-B31/fenced.json")
    check_fenced(fenced, "ZSB-B31/fenced.json")
    inline = check_list(docs["zcode_docs/artifacts/ZSB-B31/inline.json"],
                        "ZSB-B31/inline.json")
    check_inline(inline, "ZSB-B31/inline.json")
    tables = check_list(docs["zcode_docs/artifacts/ZSB-B32/tables.json"],
                        "ZSB-B32/tables.json")
    check_tables(tables, "ZSB-B32/tables.json")
    failures = check_list(docs["zcode_docs/artifacts/ZSB-B32/failures.json"],
                          "ZSB-B32/failures.json")
    refs = check_list(docs["zcode_docs/artifacts/ZSB-B33/refs.json"],
                      "ZSB-B33/refs.json")
    check_refs(refs, "ZSB-B33/refs.json")
    refs_rev = check_list(
        docs["zcode_docs/artifacts/ZSB-B33/reverse_index.json"],
        "ZSB-B33/reverse_index.json")
    check_refs_reverse(refs_rev, "ZSB-B33/reverse_index.json")
    by_function = docs["zcode_docs/artifacts/ZSB-B34/by_function.json"]
    manifest = check_list(docs["zcode_docs/artifacts/ZSB-B34/manifest.json"],
                          "ZSB-B34/manifest.json")
    check_b34(manifest, by_function, "ZSB-B34/manifest.json",
              "ZSB-B34/by_function.json")
    assets = check_list(docs["zcode_docs/artifacts/ZSB-B35/assets.json"],
                        "ZSB-B35/assets.json")
    check_assets(assets, "ZSB-B35/assets.json")
    images = check_list(docs["zcode_docs/artifacts/ZSB-B35/images.json"],
                        "ZSB-B35/images.json")
    b35_missing = check_list(
        docs["zcode_docs/artifacts/ZSB-B35/missing.json"],
        "ZSB-B35/missing.json")
    f02 = docs["zcode_docs/artifacts/ZSB-F02/functions.json"]
    check_f02(f02, "ZSB-F02/functions.json")
    return {
        "a07": a07, "ambiguous": ambiguous, "assets": assets, "f02": f02,
        "failures": failures, "fenced": fenced, "headings": headings,
        "images": images, "inline": inline, "links": links, "manifest":
        manifest, "missing": missing, "refs": refs, "refs_rev": refs_rev,
        "tables": tables, "by_function": by_function,
        "b35_missing": b35_missing,
    }


# ---------------------------------------------------------------------------
# Gate step 4: cross-producer reconciliation + source-base path existence
# ---------------------------------------------------------------------------

def source_base_trees(source_repo, commit):
    def tree(prefix):
        proc = subprocess.run(
            ["git", "-C", source_repo, "ls-tree", "-r", "--name-only",
             "%s:%s" % (commit, prefix)],
            capture_output=True, text=True)
        if proc.returncode != 0:
            fail("source base %s not available in %s (%s)"
                 % (commit, source_repo, prefix))
        return set(x for x in proc.stdout.split("\n") if x)
    return tree("docs"), tree("")


def reconcile(data, docs_tree, root_tree):
    f02 = data["f02"]
    a07 = data["a07"]
    fids = [e["function_id"] for e in f02["functions"]]
    if set(fids) != set(a07):
        fail("ZSB-F02 Function IDs and ZSB-A07 keys disagree")

    a07_triples = {fid: sorted((r["file"], r["line"], r["origin"])
                               for r in records)
                   for fid, records in a07.items()}
    f02_triples = collections.defaultdict(list)
    for entry in f02["functions"]:
        for m in entry["arms"]["mentions"]:
            f02_triples[entry["function_id"]].append(
                (m["file"], m["line"], m["origin"]))
    f02_triples = {k: sorted(v) for k, v in f02_triples.items()}
    if f02_triples != a07_triples:
        fail("ZSB-F02 mentions and ZSB-A07 mentions disagree per Function")

    regroup = collections.defaultdict(list)
    for m in data["manifest"]:
        for fid in m["function_ids"]:
            regroup[fid].append(m["path"])
    if set(regroup) != set(data["by_function"]) or any(
            sorted(data["by_function"][fid]) != sorted(paths)
            for fid, paths in regroup.items()):
        fail("ZSB-B34 by_function does not equal regroup(manifest)")
    unknown = {f for f in regroup if f not in set(fids)}
    if unknown:
        fail("ZSB-B34 references non-canonical Function IDs: %r"
             % sorted(unknown))

    refs_ms = collections.Counter(
        (r["source"], r["line"], r["form"], r["id"], r["kind"],
         r["repository"]) for r in data["refs"])
    rev_ms = collections.Counter()
    for r in data["refs_rev"]:
        for m in r["mentions"]:
            rev_ms[(m["source"], m["line"], m["form"], r["id"], r["kind"],
                    r["repository"])] += 1
    if refs_ms != rev_ms:
        fail("ZSB-B33 refs and reverse_index mentions disagree")

    missing_links = [r for r in data["links"] if r["status"] == "missing"]
    if missing_links != data["missing"]:
        fail("ZSB-A06 missing.json does not equal links[status=missing]")
    ambiguous_links = [r for r in data["links"] if r["status"] == "ambiguous"]
    if ambiguous_links != data["ambiguous"]:
        fail("ZSB-A06 ambiguous.json does not equal links[status=ambiguous]")

    doc_paths = set()
    for r in data["links"]:
        doc_paths.add(r["source"])
        if r["kind"] == "relative" and r["target_file"]:
            doc_paths.add(r["target_file"])
    for key in ("headings", "fenced", "inline", "tables", "refs"):
        for r in data[key]:
            doc_paths.add(r["source"])
    for fid, records in a07.items():
        for r in records:
            if r["origin"] == "docs":
                doc_paths.add(r["file"])
    doc_paths.update(m["path"] for m in data["manifest"])

    missing_targets = {r["target_file"] for r in missing_links
                       if r["target_file"]}
    absent = sorted(p for p in doc_paths if p not in docs_tree)
    if absent != sorted(missing_targets):
        fail("documentation paths absent from source base %s do not equal "
             "the A06 missing-link targets: absent=%r missing_targets=%r"
             % (SOURCE_BASE_COMMIT, absent, sorted(missing_targets)))

    source_comment_paths = {r["file"] for records in a07.values()
                            for r in records if r["origin"] == "source-comment"}
    sc_absent = sorted(p for p in source_comment_paths if p not in root_tree)
    if sc_absent:
        fail("source-comment paths absent from source base root: %r"
             % sc_absent)

    asset_absent = sorted(a["path"] for a in data["assets"]
                          if a["path"] not in root_tree)
    if asset_absent:
        fail("repo assets absent from source base root: %r" % asset_absent)

    return {
        "asset_absent_count": len(asset_absent),
        "doc_paths": doc_paths,
        "docs_absent": absent,
        "missing_targets": missing_targets,
        "sc_absent_count": len(sc_absent),
        "source_comment_paths": source_comment_paths,
    }


# ---------------------------------------------------------------------------
# Build the navigation index
# ---------------------------------------------------------------------------

def repo_path(origin, file_field):
    return file_field if origin == "source-comment" else "docs/" + file_field


def empty_path_entry():
    return {
        "fenced_code_blocks": [],
        "function_mentions": [],
        "headings": [],
        "inline_code_spans": [],
        "links_out": [],
        "references": [],
        "tables": [],
    }


def build_navigation(data, rec):
    paths = collections.defaultdict(empty_path_entry)

    for r in data["headings"]:
        paths["docs/" + r["source"]]["headings"].append({
            "anchor": r["anchor"],
            "dup_index": r["dup_index"],
            "level": r["level"],
            "line": r["line"],
            "raw": r["raw"],
            "text": r["text"],
        })
    for r in data["fenced"]:
        paths["docs/" + r["source"]]["fenced_code_blocks"].append({
            "content_sha256": r["content_sha256"],
            "end": r["end"],
            "fence_char": r["fence_char"],
            "fence_len": r["fence_len"],
            "info_string": r["info_string"],
            "lang": r["lang"],
            "line_count": r["line_count"],
            "start": r["start"],
            "terminated": r["terminated"],
        })
    for r in data["inline"]:
        paths["docs/" + r["source"]]["inline_code_spans"].append({
            "col": r["col"], "line": r["line"], "ticklen": r["ticklen"],
        })
    for r in data["tables"]:
        paths["docs/" + r["source"]]["tables"].append({
            "column_count": r["column_count"],
            "data_row_count": r["data_row_count"],
            "end_line": r["end_line"],
            "header": r["header"],
            "header_cell_count": r["header_cell_count"],
            "start_line": r["start_line"],
            "table_sha256": r["table_sha256"],
            "total_row_count": r["total_row_count"],
        })
    for r in data["links"]:
        entry = {f: r.get(f) for f in LINK_FIELDS}
        if r["kind"] == "relative" and r["status"] == "ok" \
                and r["target_file"]:
            entry["target_repo_path"] = "docs/" + r["target_file"]
        paths["docs/" + r["source"]]["links_out"].append(entry)
    for r in data["refs"]:
        paths["docs/" + r["source"]]["references"].append({
            "form": r["form"],
            "id": r["id"],
            "kind": r["kind"],
            "line": r["line"],
            "normalized_token": ref_token(r["repository"], r["kind"],
                                          r["id"]),
            "repository": r["repository"],
        })
    for fid, records in data["a07"].items():
        for m in records:
            paths[repo_path(m["origin"], m["file"])]["function_mentions"].append(
                {"function_id": fid, "line": m["line"],
                 "origin": m["origin"]})

    sorters = {
        "fenced_code_blocks": lambda e: (e["start"], e["end"]),
        "function_mentions": lambda e: (e["line"], e["function_id"]),
        "headings": lambda e: (e["line"], e["level"], e["anchor"]),
        "inline_code_spans": lambda e: (e["line"], e["col"]),
        "links_out": lambda e: (e["line"], e["col"], e["raw"]),
        "references": lambda e: (e["line"], e["normalized_token"]),
        "tables": lambda e: (e["start_line"], e["end_line"]),
    }
    nav_paths = {}
    for path, entry in paths.items():
        nav_paths[path] = {k: sorted(v, key=sorters[k])
                           for k, v in entry.items()}

    functions = {}
    pm_docs = data["by_function"]
    for fid, records in data["a07"].items():
        mention_lines = collections.defaultdict(list)
        for m in records:
            mention_lines[repo_path(m["origin"], m["file"])].append(m["line"])
        functions[fid] = {
            "doc_mention_count": sum(
                len(v) for k, v in mention_lines.items()
                if k.startswith("docs/")),
            "mention_lines": {k: sorted(v)
                              for k, v in mention_lines.items()},
            "pm_worker_docs": sorted("docs/" + p for p in pm_docs.get(fid, [])),
            "source_comment_mention_count": sum(
                len(v) for k, v in mention_lines.items()
                if not k.startswith("docs/")),
        }

    tokens = {}
    for r in data["refs_rev"]:
        by_path = collections.defaultdict(list)
        for m in r["mentions"]:
            by_path["docs/" + m["source"]].append(m["line"])
        tokens[r["key"]] = {
            "id": r["id"],
            "kind": r["kind"],
            "mention_count": r["mention_count"],
            "mention_lines": {k: sorted(v) for k, v in by_path.items()},
            "repository": r["repository"],
        }

    return nav_paths, functions, tokens


def build_unresolved(data):
    def canon(rec):
        return json.dumps(rec, sort_keys=True, ensure_ascii=False)

    f02_unresolved = sorted(
        data["f02"]["unresolved"],
        key=lambda r: (r.get("artifact") or "", r.get("reason") or "",
                       r.get("key") or "", canon(r.get("record", {}))))
    missing_links = sorted(data["missing"],
                           key=lambda r: (r["source"], r["line"], r["col"],
                                          r["raw"]))
    ambiguous_links = sorted(data["ambiguous"],
                             key=lambda r: (r["source"], r["line"], r["col"],
                                            r["raw"]))
    failures = sorted(data["failures"], key=canon)
    images = sorted(data["images"], key=canon)
    b35_missing = sorted(data["b35_missing"], key=canon)
    no_docs = sorted(fid for fid, records in data["a07"].items()
                     if not any(r["origin"] == "docs" for r in records))
    return {
        "ambiguous_links": ambiguous_links,
        "b35_missing_doc_assets": b35_missing,
        "b35_doc_image_references": images,
        "b32_table_parse_failures": failures,
        "f02_unresolved_records": f02_unresolved,
        "functions_without_doc_mentions": {
            "count": len(no_docs),
            "evidence": (
                "ZSB-A07 reverse-index Functions with zero origin=docs "
                "mentions (source-comment-only evidence would appear here; "
                "absence is recorded, never interpreted)"),
            "items": no_docs,
        },
        "missing_links": missing_links,
    }


# ---------------------------------------------------------------------------
# Output
# ---------------------------------------------------------------------------

def meta_block():
    return {
        "determinism": (
            "output depends only on the frozen input bytes: JSON with sorted "
            "keys, explicit stable sorts for every array, indent 2, UTF-8, "
            "trailing newline; no timestamps, host paths, environment data "
            "or runtime versions; two fresh isolated runs are byte-identical"),
        "generator": GENERATOR,
        "inputs": [
            {"path": path, "role": role, "sha256": pin, "task": task}
            for path, pin, task, role in INPUT_PINS
        ],
        "join_rules": [
            "navigation entries link only exact repo-relative path, "
            "line/anchor, normalized reference token and Function ID",
            "documentation facts are keyed under docs/<producer-relative "
            "path>; ZSB-A07 origin=source-comment mentions are keyed under "
            "their bare repo-relative path",
            "no name-only or fuzzy joins: every cross-producer equality is "
            "checked exactly before any output byte is written",
            "missing/ambiguous/failure facts are preserved verbatim in "
            "unresolved.json; no documentation quality or completeness "
            "conclusion is drawn",
        ],
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_role": SOURCE_BASE_ROLE,
        "task_id": TASK_ID,
    }


def build_summary(data, nav_paths, functions, tokens, unresolved, rec):
    def chk(name, expected, derived):
        return {"check": name, "derived": derived, "equal": expected == derived,
                "expected": expected}

    totals = {
        "fenced_code_blocks": sum(
            len(e["fenced_code_blocks"]) for e in nav_paths.values()),
        "function_mentions": sum(
            len(e["function_mentions"]) for e in nav_paths.values()),
        "headings": sum(len(e["headings"]) for e in nav_paths.values()),
        "inline_code_spans": sum(
            len(e["inline_code_spans"]) for e in nav_paths.values()),
        "links_out": sum(len(e["links_out"]) for e in nav_paths.values()),
        "references": sum(len(e["references"]) for e in nav_paths.values()),
        "tables": sum(len(e["tables"]) for e in nav_paths.values()),
    }
    reverse_mismatch = [
        fid for fid, records in data["a07"].items()
        if functions[fid]["doc_mention_count"]
        + functions[fid]["source_comment_mention_count"] != len(records)
    ]
    producer_counts = {
        "ZSB-A06 ambiguous_links": len(data["ambiguous"]),
        "ZSB-A06 links": len(data["links"]),
        "ZSB-A06 missing_links": len(data["missing"]),
        "ZSB-A07 function_ids": len(data["a07"]),
        "ZSB-A07 mentions": sum(len(v) for v in data["a07"].values()),
        "ZSB-B29 headings": len(data["headings"]),
        "ZSB-B31 fenced_code_blocks": len(data["fenced"]),
        "ZSB-B31 inline_code_spans": len(data["inline"]),
        "ZSB-B32 table_parse_failures": len(data["failures"]),
        "ZSB-B32 tables": len(data["tables"]),
        "ZSB-B33 reference_mentions": len(data["refs"]),
        "ZSB-B33 reference_tokens": len(data["refs_rev"]),
        "ZSB-B34 manifest_documents": len(data["manifest"]),
        "ZSB-B34 manifest_function_ids": len(data["by_function"]),
        "ZSB-B35 assets": len(data["assets"]),
        "ZSB-B35 doc_image_references": len(data["images"]),
        "ZSB-B35 missing_doc_assets": len(data["b35_missing"]),
        "ZSB-F02 functions": len(data["f02"]["functions"]),
        "ZSB-F02 mentions_arm_records": sum(
            len(e["arms"]["mentions"]) for e in data["f02"]["functions"]),
        "ZSB-F02 unresolved_records": len(data["f02"]["unresolved"]),
    }
    link_statuses = collections.Counter(r["status"] for r in data["links"])
    return {
        "index_counts": {
            "docs_paths_indexed": sum(1 for p in nav_paths
                                      if p.startswith("docs/")),
            "function_entries": len(functions),
            "functions_with_pm_worker_docs": sum(
                1 for f in functions.values() if f["pm_worker_docs"]),
            "link_statuses": dict(sorted(link_statuses.items())),
            "paths_indexed": len(nav_paths),
            "pm_worker_docs_indexed": len(data["manifest"]),
            "reference_tokens": len(tokens),
            "source_comment_paths_indexed": sum(
                1 for p in nav_paths if not p.startswith("docs/")),
            "record_totals": totals,
        },
        "inputs_verified": [
            {"path": path, "role": role, "sha256": pin, "task": task,
             "verified": True}
            for path, pin, task, role in INPUT_PINS
        ],
        "meta": meta_block(),
        "producer_record_counts": producer_counts,
        "reconciliation": [
            chk("paths.headings total equals ZSB-B29 records",
                len(data["headings"]), totals["headings"]),
            chk("paths.fenced_code_blocks total equals ZSB-B31 fenced",
                len(data["fenced"]), totals["fenced_code_blocks"]),
            chk("paths.inline_code_spans total equals ZSB-B31 inline",
                len(data["inline"]), totals["inline_code_spans"]),
            chk("paths.tables total equals ZSB-B32 tables",
                len(data["tables"]), totals["tables"]),
            chk("paths.links_out total equals ZSB-A06 links",
                len(data["links"]), totals["links_out"]),
            chk("paths.references total equals ZSB-B33 refs",
                len(data["refs"]), totals["references"]),
            chk("paths.function_mentions total equals ZSB-A07 mentions",
                sum(len(v) for v in data["a07"].values()),
                totals["function_mentions"]),
            chk("distinct (path, anchor) pairs equal heading records",
                len(data["headings"]),
                len({(p, h["anchor"]) for p, e in nav_paths.items()
                     for h in e["headings"]})),
            chk("function entries equal ZSB-F02/ZSB-A07 Function IDs",
                len(data["f02"]["functions"]), len(functions)),
            {"check": "per-Function reverse counts equal ZSB-A07 counts",
             "derived": len(reverse_mismatch),
             "equal": not reverse_mismatch,
             "expected": 0,
             "mismatched_function_ids": reverse_mismatch},
            chk("reference token mention totals equal ZSB-B33 refs",
                len(data["refs"]),
                sum(t["mention_count"] for t in tokens.values())),
            {"check": "ZSB-B34 by_function equals regroup(manifest)",
             "derived": True, "equal": True, "expected": True},
            {"check": "ZSB-F02 mentions equal ZSB-A07 mentions per Function",
             "derived": True, "equal": True, "expected": True},
            {"check": "ZSB-B33 reverse_index mentions equal refs records",
             "derived": True, "equal": True, "expected": True},
            {"check": "ZSB-A06 missing.json equals links[status=missing]",
             "derived": True, "equal": True, "expected": True},
            {"check": "ZSB-A06 ambiguous.json equals links[status=ambiguous]",
             "derived": True, "equal": True, "expected": True},
            {"check": "source-base documentation paths absent == A06 "
                      "missing-link targets",
             "derived": sorted(rec["docs_absent"]),
             "equal": sorted(rec["docs_absent"])
             == sorted(rec["missing_targets"]),
             "expected": sorted(rec["missing_targets"])},
            chk("source-base source-comment paths absent",
                0, rec["sc_absent_count"]),
            chk("source-base repo assets absent", 0,
                rec["asset_absent_count"]),
        ],
        "source_base_path_check": {
            "absent_docs_paths": sorted(rec["missing_targets"]),
            "docs_paths_checked": len(rec["doc_paths"]),
            "repo_assets_checked": len(data["assets"]),
            "source_comment_paths_checked": len(rec["source_comment_paths"]),
        },
        "unresolved_counts": {
            "ambiguous_links": len(unresolved["ambiguous_links"]),
            "b32_table_parse_failures": len(
                unresolved["b32_table_parse_failures"]),
            "b35_doc_image_references": len(
                unresolved["b35_doc_image_references"]),
            "b35_missing_doc_assets": len(unresolved["b35_missing_doc_assets"]),
            "f02_unresolved_records": len(unresolved["f02_unresolved_records"]),
            "functions_without_doc_mentions": len(
                unresolved["functions_without_doc_mentions"]["items"]),
            "missing_links": len(unresolved["missing_links"]),
        },
    }


def dump_json(path, obj):
    with open(path, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(json.dumps(obj, indent=2, sort_keys=True,
                            ensure_ascii=False) + "\n")


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE_COMMIT)
    ap.add_argument("--source-repo", default=None)
    ap.add_argument("--out-dir", required=True)
    args = ap.parse_args()

    git(args.repo, "rev-parse", "--git-dir")  # must be a git work tree
    git(args.repo, "cat-file", "-e", args.mailbox + "^{commit}")

    extracted = extract_frozen_inputs(args.repo, args.mailbox)
    docs = load_inputs(extracted)
    data = structural_checks(docs)
    source_repo = args.source_repo or args.repo
    docs_tree, root_tree = source_base_trees(source_repo, SOURCE_BASE_COMMIT)
    rec = reconcile(data, docs_tree, root_tree)

    nav_paths, functions, tokens = build_navigation(data, rec)
    unresolved = build_unresolved(data)
    summary = build_summary(data, nav_paths, functions, tokens, unresolved,
                            rec)

    navigation = {
        "counts": {
            "function_entries": len(functions),
            "paths_indexed": len(nav_paths),
            "record_totals": summary["index_counts"]["record_totals"],
            "reference_tokens": len(tokens),
        },
        "functions": functions,
        "meta": meta_block(),
        "paths": nav_paths,
        "reference_tokens": tokens,
        "repo_assets": sorted(data["assets"], key=lambda a: a["path"]),
    }
    unresolved_out = {
        "counts": dict(sorted(summary["unresolved_counts"].items())),
        "meta": meta_block(),
    }
    unresolved_out.update(unresolved)

    os.makedirs(args.out_dir, exist_ok=True)
    dump_json(os.path.join(args.out_dir, "docs_navigation.json"), navigation)
    dump_json(os.path.join(args.out_dir, "unresolved.json"), unresolved_out)
    dump_json(os.path.join(args.out_dir, "summary.json"), summary)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        sys.stderr.write("ZSB-G08 provenance gate FAILED: %s\n" % exc)
        sys.exit(1)
