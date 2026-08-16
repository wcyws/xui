#!/usr/bin/env python3
"""ZSB-K03: Go test reference to type evidence neighborhood (Issue #580).

Deterministic pure-stdlib join (python3 only; no Go toolchain, no network)
attaching ZSB-J02 named-type evidence records to the ZSB-J03 test/helper
production references that cite them:

  inputs (frozen pins, verified as mailbox-commit blobs AND on disk when the
  checkout sits at the mailbox base):
    zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json
    zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json
    zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json

  outputs (written only after EVERY gate passes; otherwise exit 1, no output):
    test_type_neighborhoods.json    (418 test enclosures preserved verbatim,
                                      joined type references attached)
    helper_type_neighborhoods.json  (145 helper enclosures preserved verbatim,
                                      joined type references attached)
    unmatched.json                  (callable, constant and non-type value
                                      references, each with an explicit reason)
    summary.json                    (full reconciliation + gate results)

Join rule (exact identity only, never name-only, never similarity):
a ZSB-J03 production reference joins a ZSB-J02 type record iff
  (a) the J03 production_declaration kind is "type" with an empty receiver
      (a Go named type has no receiver);
  (b) the referenced declaration identity -- (package_path, name,
      declaration file:line:column) -- equals EXACTLY ONE ZSB-J02
      neighborhood canonical identity;
  (c) that J02 record's own kind is in the J02 producer-recorded named-type
      kind set (alias, basic, interface, signature, struct, map, slice,
      array, pointer, chan).
Callable references (kind func/method), constant references (kind const)
and non-type value references (kind var) NEVER join a type record: each
stays explicit in unmatched.json with its reason. A "type" reference whose
exact identity matches a J02 non-type record is a producer identity
disagreement (hard stop); a "type" reference with no J02 record at the
exact identity stays explicit unmatched, never name-joined.

Test/helper enclosure records and every reference site are preserved
verbatim from ZSB-J03; joined type references additionally carry the J02
record key, its canonical block (verbatim) and its own e02_join status.

Frozen-source checks (exhaustive, in-build): every joined type declaration
position, every enclosure declared-name position and every joined reference
site is re-proven against the read-only source base 64499df blobs (name
token at the recorded position, `type`/`func` context, comments/strings/
rune literals masked).

Navigation only: no coverage, adequacy, causality, behavior, quality,
type-relatedness or completeness claim is made or implied; no inferred type
relation is ever produced.

All gates run BEFORE any output byte is written; on any failure the tool
exits 1 and writes nothing. --pin overrides exist for the negative
gate-test harness ONLY and are never used for real output.
"""

import argparse
import copy
import hashlib
import json
import os
import re
import subprocess
import sys

# ---------------------------------------------------------------------------
# Frozen pins.
# ---------------------------------------------------------------------------

TASK_ID = "ZSB-K03"
GENERATOR = "zcode_docs/tools/ZSB-K03"

MAILBOX_BASE = "eb03d87ab816e15115adffad8e271519542c1aab"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
EARLIER_PRODUCER_BASE = "772d0bb93401e62d52b9eaa272c89b810f413de6"  # E02/E03/E11

J03_TEST_PATH = "zcode_docs/artifacts/ZSB-J03/test_reference_neighborhoods.json"
J03_HELPER_PATH = "zcode_docs/artifacts/ZSB-J03/helper_reference_neighborhoods.json"
J02_TYPES_PATH = "zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json"

INPUT_PINS = [
    (J03_TEST_PATH,
     "7d05615367a39e1f106b6cf4e68b98a378ae2f6da6d3fd84633f39e5bb884858",
     "ZSB-J03"),
    (J03_HELPER_PATH,
     "32cdbc4aac6dfa4ad328eedf238ecb5a900c9c708a8e393104c7d68cef8a4e80",
     "ZSB-J03"),
    (J02_TYPES_PATH,
     "7ff1c7744eb362d4ce8293197a79267b5c5beeba7c9a9da1a266d792fddfd847",
     "ZSB-J02"),
]

MODULE_PATH = "github.com/wcyws/xui"

# J02 producer-recorded vocabularies (zcode_docs/tools/ZSB-J02 constants;
# pinned here, never read from an unpinned file).
NAMED_TYPE_KINDS = ("alias", "basic", "interface", "signature", "struct",
                    "map", "slice", "array", "pointer", "chan")
FUNCTION_SIGNATURE_KINDS = ("func", "method")
# ZSB-J03 producer-recorded production-declaration kind vocabulary.
J03_DECLARATION_KINDS = ("const", "func", "method", "type", "var")

NON_TYPE_UNMATCHED_REASONS = {
    "func": "callable_reference_not_a_type",
    "method": "callable_reference_not_a_type",
    "const": "constant_reference_not_a_type",
    "var": "value_reference_not_a_type",
}
TYPE_UNMATCHED_REASON = "type_reference_without_exact_j02_type_record"

NAVIGATION_NOTE = (
    "navigation facts only: exact-identity attachments of already-recorded "
    "type evidence to already-recorded test/helper reference sites; no "
    "coverage, adequacy, causality, behavior, quality, type-relatedness or "
    "completeness claim")

JOIN_MODEL = (
    "exact identity join: a ZSB-J03 test/helper production reference joins "
    "a ZSB-J02 type record iff the J03 production_declaration kind is "
    "\"type\" with an empty receiver and its (package_path, name, "
    "declaration file:line:column) equals exactly one ZSB-J02 neighborhood "
    "canonical identity whose kind is in the J02 producer-recorded "
    "named-type kind set (alias, basic, interface, signature, struct, map, "
    "slice, array, pointer, chan); callable (func/method), constant (const) "
    "and non-type value (var) references never join a type record and stay "
    "explicit in unmatched.json with reasons; a \"type\" reference whose "
    "exact identity matches a J02 non-type record is a producer identity "
    "disagreement (hard stop); a \"type\" reference with no J02 record at "
    "the exact identity stays explicit unmatched; name-only, package-only "
    "and similarity joins are never performed")

DETERMINISM_NOTE = (
    "stable JSON: object keys sorted, lists sorted by stable record keys "
    "(enclosure file, name, line, column; then reference line, column and "
    "declaration identity), indent 2, trailing newline; no timestamps, host "
    "paths, environment data or runtime versions; two fresh isolated runs "
    "are byte-identical")

IDENT_BYTES = set(b"abcdefghijklmnopqrstuvwxyz"
                  b"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_")


# ---------------------------------------------------------------------------
# Fail-fast helper: every stop condition funnels through here. Outputs are
# written only at the very end, so a gate failure leaves no output bytes.
# ---------------------------------------------------------------------------


def fail(msg):
    print(f"zsb-k03: GATE FAIL: {msg}", file=sys.stderr)
    sys.exit(1)


def sha256_hex(data):
    return hashlib.sha256(data).hexdigest()


def no_duplicate_object_keys(pairs):
    """json.loads object_pairs_hook: reject duplicate JSON object keys."""
    seen = set()
    for key, _ in pairs:
        if key in seen:
            fail(f"duplicate JSON object key {key!r} in an input file")
        seen.add(key)
    return dict(pairs)


def parse_json(data, label):
    try:
        return json.loads(data.decode("utf-8"),
                          object_pairs_hook=no_duplicate_object_keys)
    except (ValueError, UnicodeDecodeError) as exc:
        fail(f"input {label} is not valid UTF-8 JSON: {exc}")


# ---------------------------------------------------------------------------
# Read-only git access against the frozen object store.
# ---------------------------------------------------------------------------


def git(repo, *args, check=True):
    p = subprocess.run(["git", "-C", repo, *args], capture_output=True,
                       text=True)
    if check and p.returncode != 0:
        fail(f"git {' '.join(args)} failed: {p.stderr.strip()}")
    return p


def blob_at(repo, commit, path):
    p = subprocess.run(["git", "-C", repo, "show", f"{commit}:{path}"],
                       capture_output=True)
    if p.returncode != 0:
        fail(f"blob missing at {commit}: {path}")
    return p.stdout


def commit_exists(repo, commit):
    p = subprocess.run(["git", "-C", repo, "rev-parse", "--verify",
                        "--quiet", f"{commit}^{{commit}}"],
                       capture_output=True, text=True)
    return p.returncode == 0


def is_ancestor(repo, ancestor, descendant):
    p = subprocess.run(["git", "-C", repo, "merge-base", "--is-ancestor",
                        ancestor, descendant], capture_output=True, text=True)
    return p.returncode == 0


def diff_paths(repo, a, b):
    return [ln for ln in git(repo, "diff", "--name-only", a, b).stdout
            .split("\n") if ln.strip()]


# ---------------------------------------------------------------------------
# Independent Go source checks (stdlib only; comments, strings, raw strings
# and rune literals masked so tokens are real code bytes).
# ---------------------------------------------------------------------------


def mask_code(text):
    """Byte copy with every comment/string/rune byte replaced by a space
    (newlines preserved so line/column arithmetic stays exact)."""
    m = bytearray(text)
    n = len(text)
    i = 0
    while i < n:
        c = text[i:i + 1]
        if c == b"/" and text[i + 1:i + 2] == b"/":
            j = text.find(b"\n", i)
            j = n if j < 0 else j
            for k in range(i, j):
                m[k] = 32
            i = j
        elif c == b"/" and text[i + 1:i + 2] == b"*":
            j = text.find(b"*/", i + 2)
            j = n - 2 if j < 0 else j
            end = min(n, j + 2)
            for k in range(i, end):
                if m[k] != 10:
                    m[k] = 32
            i = end
        elif c == b'"':
            j = i + 1
            while j < n:
                if text[j:j + 1] == b"\\":
                    j += 2
                    continue
                if text[j:j + 1] == b'"':
                    break
                j += 1
            j = min(n, j + 1)
            for k in range(i, j):
                if m[k] != 10:
                    m[k] = 32
            i = j
        elif c == b"`":
            j = text.find(b"`", i + 1)
            j = n - 1 if j < 0 else j
            end = min(n, j + 1)
            for k in range(i, end):
                if m[k] != 10:
                    m[k] = 32
            i = end
        elif c == b"'":
            j = i + 1
            while j < n:
                if text[j:j + 1] == b"\\":
                    j += 2
                    continue
                if text[j:j + 1] == b"'":
                    break
                j += 1
            j = min(n, j + 1)
            for k in range(i, j):
                if m[k] != 10:
                    m[k] = 32
            i = j
        else:
            i += 1
    return bytes(m)


class SourceView:
    """Lazily loaded (text, masked, line-start table) for one frozen blob."""

    def __init__(self, path):
        self.path = path
        self.text = blob_at(REPO_GLOBAL, SOURCE_BASE, path)
        self.masked = mask_code(self.text)
        starts = [0]
        for ln in self.text.split(b"\n")[:-1]:
            starts.append(starts[-1] + len(ln) + 1)
        self.starts = starts

    def index_of(self, line, column):
        if line < 1 or line > len(self.starts):
            fail(f"position out of file bounds: {self.path}:{line}:{column}")
        idx = self.starts[line - 1] + column - 1
        if idx >= len(self.text):
            fail(f"position out of file bounds: {self.path}:{line}:{column}")
        return idx

    def ident_at(self, line, column):
        idx = self.index_of(line, column)
        if not (self.masked[idx] in IDENT_BYTES or self.masked[idx] >= 0x80):
            return None
        j = idx
        n = len(self.masked)
        while j < n and (self.masked[j] in IDENT_BYTES
                         or self.masked[j] >= 0x80):
            j += 1
        return self.masked[idx:j].decode(errors="replace")

    def line_prefix(self, line, column):
        line_start = self.starts[line - 1]
        idx = self.index_of(line, column)
        return self.masked[line_start:idx].strip()


def check_named_type_declaration(views, path, line, column, name, kind):
    v = views.get(path)
    if v is None:
        v = views[path] = SourceView(path)
    tok = v.ident_at(line, column)
    if tok != name or v.line_prefix(line, column) != b"type":
        fail(f"named-type declaration position check failed at the frozen "
             f"source base: {kind} {name} at {path}:{line}:{column} "
             f"(token {tok!r}, line prefix {v.line_prefix(line, column)!r}, "
             f"expected the type name preceded by the 'type' keyword)")


def check_enclosure_declaration(views, path, line, column, name):
    v = views.get(path)
    if v is None:
        v = views[path] = SourceView(path)
    tok = v.ident_at(line, column)
    line_start = v.starts[line - 1]
    if tok != name or v.masked[line_start:line_start + 4] != b"func":
        fail(f"enclosure position check failed at the frozen source base: "
             f"{name} at {path}:{line}:{column} (token {tok!r})")


def check_type_reference_site(views, path, line, column, name):
    v = views.get(path)
    if v is None:
        v = views[path] = SourceView(path)
    idx = v.index_of(line, column)
    tok = v.ident_at(line, column)
    if tok == name:
        return
    # qualified reference (e.g. install.Layout): the segment starting at
    # the recorded token must contain the referenced type name
    seg = v.masked[idx:idx + 96].split(b" ")[0]
    if name.encode() not in seg:
        fail(f"reference site identifier check failed at the frozen source "
             f"base: {name} at {path}:{line}:{column} (token {tok!r})")


REPO_GLOBAL = None  # set in main(); read-only access for SourceView


# ---------------------------------------------------------------------------
# Main build.
# ---------------------------------------------------------------------------


def main():
    global REPO_GLOBAL
    ap = argparse.ArgumentParser(description="ZSB-K03 deterministic join")
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--pin", action="append", default=[],
                    help="path=sha256 pin override (gate-test harness only)")
    args = ap.parse_args()

    repo = args.repo
    REPO_GLOBAL = repo
    mailbox = args.mailbox
    pins = {p: s for p, s, _ in INPUT_PINS}
    for ov in args.pin:
        if "=" not in ov:
            fail(f"bad --pin (expected path=sha256): {ov}")
        p, s = ov.split("=", 1)
        if p not in pins:
            fail(f"--pin for unknown input path: {p}")
        pins[p] = s

    # --- provenance gate ---------------------------------------------------
    inside = git(repo, "rev-parse", "--is-inside-work-tree",
                 check=False).stdout.strip()
    if inside != "true":
        fail(f"{repo} is not a git work tree")
    for c, label in ((SOURCE_BASE, "source base"),
                     (EARLIER_PRODUCER_BASE, "earlier producer base")):
        if not commit_exists(repo, c):
            fail(f"{label} commit {c} not found in {repo}")
    if not commit_exists(repo, mailbox):
        fail(f"mailbox commit {mailbox} not found")
    head_now = git(repo, "rev-parse", "HEAD").stdout.strip()
    if head_now == mailbox:
        for path, pin in pins.items():
            disk = os.path.join(repo, path)
            if not os.path.isfile(disk):
                fail(f"working tree at mailbox commit is missing input "
                     f"{path}")
            got = sha256_hex(open(disk, "rb").read())
            if got != pin:
                fail(f"working-tree input {path} hashes to {got}, "
                     f"pinned {pin}")

    inputs = {}
    for path, _pin, _tid in INPUT_PINS:
        data = blob_at(repo, mailbox, path)
        got = sha256_hex(data)
        if got != pins[path]:
            fail(f"input hash mismatch for {path}: got {got}, "
                 f"pinned {pins[path]}")
        inputs[path] = parse_json(data, path)

    j03t = inputs[J03_TEST_PATH]
    j03h = inputs[J03_HELPER_PATH]
    j02 = inputs[J02_TYPES_PATH]

    # --- base compatibility (recomputed, never trusted from the Issue) -----
    if j03t["meta"]["task_id"] != "ZSB-J03" or \
            j03h["meta"]["task_id"] != "ZSB-J03":
        fail("ZSB-J03 input task_id drift")
    if j02["task_id"] != "ZSB-J02":
        fail("ZSB-J02 input task_id drift")
    if j03t["meta"]["source_base_commit"] != SOURCE_BASE or \
            j03h["meta"]["source_base_commit"] != SOURCE_BASE or \
            j02["source_base_commit"] != SOURCE_BASE:
        fail("input meta source_base_commit drift (expected 64499df)")
    if j03t["meta"]["earlier_producer_base_commit"] != EARLIER_PRODUCER_BASE:
        fail("ZSB-J03 meta earlier_producer_base_commit drift")
    if j02["producer_source_base_commit"] != EARLIER_PRODUCER_BASE:
        fail("ZSB-J02 meta producer_source_base_commit drift")
    if j03t["meta"]["module_path"] != MODULE_PATH:
        fail("ZSB-J03 meta module path drift")
    if j03t["meta"] != j03h["meta"]:
        fail("the two ZSB-J03 inputs carry different meta blocks")
    go_mod = blob_at(repo, SOURCE_BASE, "go.mod").decode()
    gm = re.search(r"(?m)^module\s+(\S+)", go_mod)
    if not gm or gm.group(1) != MODULE_PATH:
        fail("go.mod module path mismatch at the frozen source base")
    if not is_ancestor(repo, EARLIER_PRODUCER_BASE, SOURCE_BASE):
        fail("earlier producer base is not an ancestor of the source base")
    inter = diff_paths(repo, EARLIER_PRODUCER_BASE, SOURCE_BASE)
    stray = [p for p in inter if not p.startswith("docs/")]
    if stray:
        fail(f"producer/source intervening diff is not docs-only: {stray}")

    # --- ZSB-J02 intake: independent key/count universe rebuild ------------
    hoods = j02["neighborhoods"]
    j02_keys = {}
    for key, rec in hoods.items():
        c = rec["canonical"]
        p = c["position"]
        rebuilt = "%s|%s|%s|%s|%s:%d:%d" % (c["package_path"], c["receiver"],
                                            c["name"], c["kind"], p["file"],
                                            p["line"], p["column"])
        if rebuilt != key:
            fail(f"ZSB-J02 neighborhood key {key!r} does not rebuild to its "
                 f"dict key ({rebuilt})")
        if key in j02_keys:
            fail(f"duplicate ZSB-J02 neighborhood dict key {key}")
        j02_keys[key] = rec
    if len(j02_keys) != len(hoods):
        fail("ZSB-J02 neighborhood key uniqueness drift")

    # identity index (package_path, name, file, line, column) -> records
    j02_by_identity = {}
    for key, rec in hoods.items():
        c = rec["canonical"]
        p = c["position"]
        ident = (c["package_path"], c["name"], p["file"], p["line"],
                 p["column"])
        j02_by_identity.setdefault(ident, []).append(rec)

    named_type_records = {}
    named_status_counts = {"named_type_attached": 0,
                           "named_type_without_e02_node": 0}
    other_status_counts = {}
    for key, rec in hoods.items():
        kind = rec["canonical"]["kind"]
        status = rec["e02_join"]["status"]
        if kind in NAMED_TYPE_KINDS:
            if status == "named_type_attached":
                named_status_counts["named_type_attached"] += 1
            elif status == "no_e02_node":
                named_status_counts["named_type_without_e02_node"] += 1
            else:
                fail(f"ZSB-J02 named-type record {key} carries unexpected "
                     f"e02_join status {status!r}")
            named_type_records[key] = rec
        elif kind in FUNCTION_SIGNATURE_KINDS:
            if status != "function_signature_node_joined_not_attached":
                fail(f"ZSB-J02 function-signature record {key} carries "
                     f"unexpected e02_join status {status!r}")
            other_status_counts[status] = \
                other_status_counts.get(status, 0) + 1
        else:
            if status != "no_e02_node":
                fail(f"ZSB-J02 non-type record {key} carries unexpected "
                     f"e02_join status {status!r}")
            other_status_counts["no_e02_node_non_type"] = \
                other_status_counts.get("no_e02_node_non_type", 0) + 1

    jc = j02["counts"]
    exp_counts = {
        "spine_declarations": len(hoods),
        "named_type_neighborhoods_attached":
            named_status_counts["named_type_attached"],
        "function_signature_nodes_joined_not_attached":
            other_status_counts.get(
                "function_signature_node_joined_not_attached", 0),
        "spine_declarations_without_e02_node":
            named_status_counts["named_type_without_e02_node"] +
            other_status_counts.get("no_e02_node_non_type", 0),
    }
    for field, want in exp_counts.items():
        if jc[field] != want:
            fail(f"ZSB-J02 counts block drift vs rebuild at {field}: "
                 f"recorded {jc[field]}, rebuilt {want}")

    named_identities = {i for i, recs in j02_by_identity.items()
                        if any(r["canonical"]["kind"] in NAMED_TYPE_KINDS
                               for r in recs)}

    # --- ZSB-J03 intake: enclosure + reference universe rebuild ------------
    def intake(side, doc):
        nbs = doc["neighborhoods"]
        if doc["neighborhood_count"] != len(nbs):
            fail(f"ZSB-J03 {side} neighborhood_count drift: "
                 f"{doc['neighborhood_count']} != {len(nbs)}")
        enc_key_field = "entrypoint" if side == "test" else "helper"
        enclosures = {}
        refs = []
        order_keys = []
        for nb in nbs:
            e = nb[enc_key_field]
            key = (e["file"], e["name"], e["line"], e["column"])
            if key in enclosures:
                fail(f"duplicate ZSB-J03 {side} enclosure identity {key}")
            enclosures[key] = nb
            order_keys.append(key)
            if nb["production_reference_count"] != \
                    len(nb["production_references"]):
                fail(f"ZSB-J03 {side} production_reference_count drift at "
                     f"enclosure {key}")
            for pr in nb["production_references"]:
                refs.append((key, pr))
        if order_keys != sorted(order_keys):
            fail(f"ZSB-J03 {side} neighborhood list order drift (expected "
                 f"stable sort by enclosure file, name, line, column)")
        return enclosures, refs, nbs

    test_enclosures, test_refs, test_nbs = intake("test", j03t)
    helper_enclosures, helper_refs, helper_nbs = intake("helper", j03h)
    if set(test_enclosures) & set(helper_enclosures):
        fail("ZSB-J03 test and helper enclosure identity sets overlap")

    site_seen = {}
    for side, refs in (("test", test_refs), ("helper", helper_refs)):
        for enc_key, pr in refs:
            r = pr["reference"]
            site = (r["file"], r["line"], r["column"])
            if site in site_seen:
                fail(f"duplicate reference site identity {site} "
                     f"(first seen on the {site_seen[site]} side)")
            site_seen[site] = side
            pd = pr["production_declaration"]
            if pd["kind"] not in J03_DECLARATION_KINDS:
                fail(f"ZSB-J03 production declaration kind outside the "
                     f"recorded vocabulary: {pd['kind']!r} at {site}")

    total_test = len(test_refs)
    total_helper = len(helper_refs)

    # --- exact-identity join -----------------------------------------------
    joined = {"test": [], "helper": []}      # (enc_key, pr, j02_key, rec)
    unmatched = {"test": [], "helper": []}   # (enc_key, pr, reason)
    joined_type_keys = set()
    views = {}

    for side, refs in (("test", test_refs), ("helper", helper_refs)):
        for enc_key, pr in refs:
            pd = pr["production_declaration"]
            r = pr["reference"]
            ident = (pd["package_path"], pd["name"], pd["declaration_file"],
                     pd["declaration_line"], pd["declaration_column"])
            if pd["kind"] != "type":
                unmatched[side].append(
                    (enc_key, pr, NON_TYPE_UNMATCHED_REASONS[pd["kind"]]))
                continue
            if pd["receiver"] != "":
                fail(f"a ZSB-J03 'type' reference carries a receiver "
                     f"({pd['receiver']!r}) at {r['file']}:{r['line']}:"
                     f"{r['column']}; a Go named type has no receiver")
            cands = j02_by_identity.get(ident, [])
            named = [rec for rec in cands
                     if rec["canonical"]["kind"] in NAMED_TYPE_KINDS]
            if len(named) > 1:
                kinds = sorted(rec["canonical"]["kind"] for rec in named)
                fail(f"ambiguous J02 named-type identity {ident}: "
                     f"{len(named)} records with kinds {kinds}")
            if named:
                rec = named[0]
                c = rec["canonical"]
                key = "%s|%s|%s|%s|%s:%d:%d" % (
                    c["package_path"], c["receiver"], c["name"], c["kind"],
                    c["position"]["file"], c["position"]["line"],
                    c["position"]["column"])
                joined[side].append((enc_key, pr, key, rec))
                joined_type_keys.add(key)
                continue
            if cands:
                kinds = sorted(rec["canonical"]["kind"] for rec in cands)
                fail(f"ZSB-J03/ZSB-J02 identity disagreement at {ident}: "
                     f"the J03 reference kind is 'type' but the J02 record "
                     f"kind(s) at the same declaration position: {kinds}")
            unmatched[side].append(
                (enc_key, pr, TYPE_UNMATCHED_REASON))

    # --- exhaustive frozen-source checks -----------------------------------
    named_checked = 0
    for key in sorted(named_type_records):
        c = named_type_records[key]["canonical"]
        p = c["position"]
        check_named_type_declaration(views, p["file"], p["line"],
                                     p["column"], c["name"], c["kind"])
        named_checked += 1
    enc_checked = 0
    for side, enclosures in (("test", test_enclosures),
                             ("helper", helper_enclosures)):
        for key in sorted(enclosures):
            e = enclosures[key]["entrypoint" if side == "test" else "helper"]
            check_enclosure_declaration(views, key[0], key[2], key[3],
                                        key[1])
            enc_checked += 1
    site_checked = 0
    for side in ("test", "helper"):
        for enc_key, pr, key, rec in joined[side]:
            r = pr["reference"]
            pd = pr["production_declaration"]
            check_type_reference_site(views, r["file"], r["line"],
                                      r["column"], pd["name"])
            site_checked += 1

    # --- accounting ---------------------------------------------------------
    reasons = {"test": {}, "helper": {}}
    for side in ("test", "helper"):
        for _enc, _pr, reason in unmatched[side]:
            reasons[side][reason] = reasons[side].get(reason, 0) + 1
    totals = {"test": total_test, "helper": total_helper}
    joined_counts = {"test": len(joined["test"]),
                     "helper": len(joined["helper"])}
    for side in ("test", "helper"):
        if joined_counts[side] + len(unmatched[side]) != totals[side]:
            fail(f"{side} join accounting drift: "
                 f"{joined_counts[side]} joined + {len(unmatched[side])} "
                 f"unmatched != {totals[side]} references")
    if len(site_seen) != total_test + total_helper:
        fail("reference site identity accounting drift")

    referenced_named_types = joined_type_keys
    unreferenced_named_types = (set(named_type_records)
                                - referenced_named_types)

    # --- emit ----------------------------------------------------------------
    def producer_meta(path, tid):
        doc = inputs[path]
        m = doc["meta"] if tid == "ZSB-J03" else doc
        return {
            "producer_task_id": tid,
            "producer_generator": m["generator"],
            "producer_mailbox_base_commit": m["mailbox_base_commit"],
            "producer_source_base_commit": m["source_base_commit"],
        }

    inputs_meta = [
        dict({"artifact_path": p, "artifact_sha256": pins[p]},
             **producer_meta(p, tid))
        for p, _s, tid in INPUT_PINS
    ]
    meta = {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "mailbox_base_commit": mailbox,
        "source_base_commit": SOURCE_BASE,
        "earlier_producer_base_commit": EARLIER_PRODUCER_BASE,
        "module_path": MODULE_PATH,
        "inputs": inputs_meta,
        "join_model": JOIN_MODEL,
        "navigation_only": NAVIGATION_NOTE,
        "determinism": DETERMINISM_NOTE,
    }

    def enclosure_block(side, nb):
        return copy.deepcopy(
            nb["entrypoint" if side == "test" else "helper"])

    def joined_ref_view(pr, key, rec):
        return {
            "production_declaration": copy.deepcopy(
                pr["production_declaration"]),
            "reference": copy.deepcopy(pr["reference"]),
            "source_position_check": copy.deepcopy(
                pr["source_position_check"]),
            "j02_type_join": {
                "status": "joined_exact_identity",
                "type_declaration_key": key,
                "j02_canonical": copy.deepcopy(rec["canonical"]),
                "j02_e02_join_status": rec["e02_join"]["status"],
                "j02_record": (f"{J02_TYPES_PATH}#neighborhoods[{key}]"),
            },
        }

    def type_neighborhoods(side, nbs, joined_for_side, model_text):
        joined_by_enc = {}
        for enc_key, pr, key, rec in joined_for_side:
            joined_by_enc.setdefault(enc_key, []).append((pr, key, rec))
        enc_key_field = "entrypoint" if side == "test" else "helper"
        out = []
        for nb in nbs:
            e = nb[enc_key_field]
            enc_key = (e["file"], e["name"], e["line"], e["column"])
            reflist = [joined_ref_view(pr, key, rec)
                       for pr, key, rec in joined_by_enc.get(enc_key, [])]
            record = {
                enc_key_field: enclosure_block(side, nb),
                "package_identity": copy.deepcopy(nb["package_identity"]),
                "enclosure_identity_proof": copy.deepcopy(
                    nb["enclosure_identity_proof"]),
                "production_reference_count":
                    nb["production_reference_count"],
                "type_reference_count": len(reflist),
                "type_references": reflist,
            }
            if side == "test":
                record["run_fuzz_sites"] = copy.deepcopy(
                    nb["run_fuzz_sites"])
                record["run_fuzz_site_count"] = nb["run_fuzz_site_count"]
                record["h06_lifecycle_facts"] = copy.deepcopy(
                    nb["h06_lifecycle_facts"])
            else:
                record["h06_helper_facts"] = copy.deepcopy(
                    nb["h06_helper_facts"])
            out.append(record)
        return {
            "meta": meta,
            "neighborhood_model": model_text,
            "neighborhood_count": len(out),
            "neighborhoods": out,
        }

    test_artifact = type_neighborhoods(
        "test", test_nbs, joined["test"],
        "one neighborhood per ZSB-J03 test reference enclosure (entrypoint, "
        "package identity, enclosure identity proof, ZSB-E11 run/fuzz "
        "children and ZSB-H06 lifecycle facts preserved verbatim): the "
        "production references of declared kind 'type' that joined a "
        "ZSB-J02 named-type record by exact identity, each carrying the "
        "joined record key and canonical block; callable, constant and "
        "non-type value references stay explicit in unmatched.json")

    helper_artifact = type_neighborhoods(
        "helper", helper_nbs, joined["helper"],
        "one neighborhood per ZSB-J03 helper reference enclosure (helper "
        "identity, package identity, enclosure identity proof and ZSB-H06 "
        "helper facts preserved verbatim): the production references of "
        "declared kind 'type' that joined a ZSB-J02 named-type record by "
        "exact identity, each carrying the joined record key and canonical "
        "block; callable, constant and non-type value references stay "
        "explicit in unmatched.json")

    def unmatched_view(side, enc_key, pr, reason):
        pd = pr["production_declaration"]
        r = pr["reference"]
        if reason in NON_TYPE_UNMATCHED_REASONS.values():
            evidence = (
                f"the ZSB-J03 producer records this reference's production "
                f"declaration as kind {pd['kind']!r} "
                f"({pd['package_path']}|{pd['receiver']}|{pd['name']} at "
                f"{pd['declaration_file']}:{pd['declaration_line']}:"
                f"{pd['declaration_column']}); only declared-kind 'type' "
                f"references join ZSB-J02 named-type records, and no "
                f"producer records a type relation for a "
                f"{pd['kind']}-kind declaration -- never joined by name, "
                f"package or similarity")
        else:
            evidence = (
                f"the ZSB-J03 producer records this reference's production "
                f"declaration as kind 'type' "
                f"({pd['package_path']}|{pd['name']} at "
                f"{pd['declaration_file']}:{pd['declaration_line']}:"
                f"{pd['declaration_column']}), but no ZSB-J02 neighborhood "
                f"canonical identity matches that exact "
                f"(package_path, name, file:line:column) and no "
                f"name-only or package-only join is ever performed")
        enc = enclosure_block(
            side, (test_enclosures if side == "test"
                   else helper_enclosures)[enc_key])
        return {
            "side": side,
            "enclosure": {
                "file": enc["file"], "name": enc["name"],
                "line": enc["line"], "column": enc["column"],
                "kind": enc["kind"],
            },
            "production_declaration": copy.deepcopy(pd),
            "reference": copy.deepcopy(r),
            "source_position_check": copy.deepcopy(
                pr["source_position_check"]),
            "reason": reason,
            "evidence": evidence,
        }

    unmatched_records = []
    for side in ("test", "helper"):
        for enc_key, pr, reason in unmatched[side]:
            unmatched_records.append(unmatched_view(side, enc_key, pr,
                                                    reason))
    unmatched_records.sort(key=lambda u: (
        u["side"], u["reference"]["file"], u["reference"]["line"],
        u["reference"]["column"],
        u["production_declaration"]["package_path"],
        u["production_declaration"]["receiver"],
        u["production_declaration"]["name"],
        u["production_declaration"]["kind"]))

    unmatched_artifact = {
        "meta": meta,
        "unmatched_model": (
            "every ZSB-J03 test/helper production reference that joins no "
            "ZSB-J02 type record, each with an explicit reason and "
            "producer-verbatim evidence; callable (func/method), constant "
            "(const) and non-type value (var) references never join a type "
            "record; a 'type' reference with no exact-identity ZSB-J02 "
            "counterpart stays here too; nothing dropped, nothing guessed, "
            "no name-only join"),
        "unmatched_count": len(unmatched_records),
        "counts": {
            "by_reason": {
                reason: sum(1 for u in unmatched_records
                            if u["reason"] == reason)
                for reason in sorted({u["reason"]
                                      for u in unmatched_records})
            },
            "by_side": {
                "test": len(unmatched["test"]),
                "helper": len(unmatched["helper"]),
            },
        },
        "unmatched": unmatched_records,
    }

    enc_with = {"test": 0, "helper": 0}
    for side in ("test", "helper"):
        seen_enc = {enc_key for enc_key, _pr, _k, _r in joined[side]}
        enc_with[side] = len(seen_enc)
    j02_kind_dist = {}
    for key in referenced_named_types:
        kind = named_type_records[key]["canonical"]["kind"]
        j02_kind_dist[kind] = j02_kind_dist.get(kind, 0) + 1
    decl_kind_dist = {"test": {}, "helper": {}}
    for side, refs in (("test", test_refs), ("helper", helper_refs)):
        for _enc, pr in refs:
            k = pr["production_declaration"]["kind"]
            decl_kind_dist[side][k] = decl_kind_dist[side].get(k, 0) + 1

    summary = {
        "meta": meta,
        "base_compatibility": {
            "earlier_producer_base_is_ancestor_of_source_base": True,
            "intervening_diff_paths": sorted(inter),
            "intervening_diff_is_docs_only": not stray,
            "go_mod_module_path": MODULE_PATH,
            "j03_meta_source_base_commit": SOURCE_BASE,
            "j02_meta_source_base_commit": SOURCE_BASE,
        },
        "input_rebuild": {
            "j03_test_neighborhoods": len(test_nbs),
            "j03_helper_neighborhoods": len(helper_nbs),
            "j03_test_references": total_test,
            "j03_helper_references": total_helper,
            "j03_reference_site_identities_unique": True,
            "j02_spine_keys": len(hoods),
            "j02_keys_rebuilt_byte_exact": len(j02_keys),
            "j02_counts_block_matches_rebuild": True,
        },
        "source_checks": {
            "named_type_declaration_positions_checked": named_checked,
            "enclosure_positions_checked": enc_checked,
            "joined_reference_site_positions_checked": site_checked,
            "failures": 0,
        },
        "join_accounting": {
            "test_side": {
                "reference_total": total_test,
                "joined_type_references": joined_counts["test"],
                "unmatched": len(unmatched["test"]),
                "unmatched_reasons": dict(sorted(
                    reasons["test"].items())),
                "partition_exact": (joined_counts["test"] +
                                    len(unmatched["test"]) == total_test),
                "enclosures_total": len(test_nbs),
                "enclosures_with_joined_type_references": enc_with["test"],
                "enclosures_without_joined_type_references":
                    len(test_nbs) - enc_with["test"],
            },
            "helper_side": {
                "reference_total": total_helper,
                "joined_type_references": joined_counts["helper"],
                "unmatched": len(unmatched["helper"]),
                "unmatched_reasons": dict(sorted(
                    reasons["helper"].items())),
                "partition_exact": (joined_counts["helper"] +
                                    len(unmatched["helper"]) ==
                                    total_helper),
                "enclosures_total": len(helper_nbs),
                "enclosures_with_joined_type_references":
                    enc_with["helper"],
                "enclosures_without_joined_type_references":
                    len(helper_nbs) - enc_with["helper"],
            },
            "both_sides": {
                "reference_total": total_test + total_helper,
                "joined_type_references": (joined_counts["test"] +
                                           joined_counts["helper"]),
                "unmatched": len(unmatched_records),
                "partition_exact": (
                    joined_counts["test"] + joined_counts["helper"] +
                    len(unmatched_records) == total_test + total_helper),
                "no_duplicate_attach": len(site_seen) ==
                total_test + total_helper,
            },
        },
        "j02_type_record_universe": {
            "spine_declarations": len(hoods),
            "named_type_records": len(named_type_records),
            "named_type_records_e02_attached":
                named_status_counts["named_type_attached"],
            "named_type_records_without_e02_node":
                named_status_counts["named_type_without_e02_node"],
            "distinct_named_types_referenced": len(referenced_named_types),
            "named_type_records_not_referenced_by_either_side":
                len(unreferenced_named_types),
            "referenced_named_type_kinds": dict(sorted(
                j02_kind_dist.items())),
            "note": "referenced/unreferenced is a property of the frozen "
                    "ZSB-J03 reference set, never a completeness claim "
                    "about the ZSB-J02 type universe",
        },
        "distributions": {
            "j03_production_declaration_kinds_test": dict(sorted(
                decl_kind_dist["test"].items())),
            "j03_production_declaration_kinds_helper": dict(sorted(
                decl_kind_dist["helper"].items())),
        },
    }

    outs = {
        "test_type_neighborhoods.json": test_artifact,
        "helper_type_neighborhoods.json": helper_artifact,
        "unmatched.json": unmatched_artifact,
        "summary.json": summary,
    }
    os.makedirs(args.out_dir, exist_ok=True)
    for name, obj in outs.items():
        data = json.dumps(obj, indent=2, sort_keys=True,
                          ensure_ascii=True) + "\n"
        with open(os.path.join(args.out_dir, name), "w",
                  encoding="utf-8", newline="\n") as fh:
            fh.write(data)
    print(f"zsb-k03: wrote {len(outs)} artifacts to {args.out_dir}: "
          f"{total_test + total_helper} references = "
          f"{joined_counts['test'] + joined_counts['helper']} joined type "
          f"references + {len(unmatched_records)} unmatched; "
          f"{len(test_nbs)} test enclosures, {len(helper_nbs)} helper "
          f"enclosures preserved verbatim; "
          f"{len(referenced_named_types)}/{len(named_type_records)} "
          f"ZSB-J02 named-type records referenced")


if __name__ == "__main__":
    main()
