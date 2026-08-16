#!/usr/bin/env python3
"""ZSB-J03: Go test topology to production-reference navigation (Issue #568).

Deterministic pure-stdlib join (python3 only; no Go toolchain, no network)
linking every ZSB-E03 production-symbol test reference site to its
producer-recorded top-level test/helper enclosure:

  inputs (frozen pins, verified as mailbox-commit blobs AND on disk when the
  checkout sits at the mailbox base):
    zcode_docs/artifacts/ZSB-E03/test_references.json   (3259 reference sites)
    zcode_docs/artifacts/ZSB-E11/test_topology.json     (418 entrypoints,
                                                         132 run/fuzz sites)
    zcode_docs/artifacts/ZSB-H06/tests.json             (418 test records)
    zcode_docs/artifacts/ZSB-H06/helpers.json           (145 helper records)

  outputs (written only after EVERY gate passes; otherwise exit 1, no output):
    test_reference_neighborhoods.json  (418 entrypoint neighborhoods)
    helper_reference_neighborhoods.json(145 helper neighborhoods)
    unmatched.json                     (references with no producer-recorded
                                        enclosure, each with explicit reason)
    summary.json                       (full reconciliation + gate results)

Join rule (exact identity only, never name-only, never lexical proximity):
a ZSB-E03 reference joins an enclosure iff ALL of
  (a) exact repo path -- the reference file is one of the 70 frozen *_test.go
      files, byte-identical at the producer base (772d0bb9...) and the frozen
      source base (64499df...);
  (b) test package identity -- the file's package clause (independently
      re-derived from the frozen source) equals the reference's recorded
      test_package/test_kind AND the enclosure record's package identity;
  (c) enclosing function name/kind -- the producer-recorded
      enclosing_function/enclosing_function_kind equal the name and prefix
      kind of the unique top-level function declaration whose extent contains
      the reference position;
  (d) unique declaration identity proven from the frozen source -- the
      enclosing declaration is resolved by byte-exact extent containment of
      the recorded reference position (strings/comments/rune literals
      masked), and its declared-name token position equals the enclosure
      record's recorded position. Same-name methods (e.g. two `Get` funcs on
      different receivers in one file) are disambiguated ONLY by this source
      identity; a name that matches no producer record stays unmatched.
Nested t.Run/b.Run/f.Fuzz facts stay navigation children of their top-level
entrypoint enclosure (ZSB-E11 attribution, preserved verbatim); a reference
is NEVER attributed to a subtest: ZSB-E03 records only the top-level
enclosure and no producer records a per-reference subtest chain, so none is
invented here.

Navigation only: no coverage, adequacy, causality, behavior, quality or
completeness claim is made or implied.

All gates run BEFORE any output byte is written; on any failure the tool
exits 1 and writes nothing (Issue #568 stop conditions). --pin overrides
exist for the negative gate-test harness ONLY and are never used for real
output.
"""

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys

# ---------------------------------------------------------------------------
# Frozen pins.
# ---------------------------------------------------------------------------

TASK_ID = "ZSB-J03"
GENERATOR = "zcode_docs/tools/ZSB-J03"

MAILBOX_BASE = "f1bb635d31e3da06173821511014686e59c4bbea"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
EARLIER_PRODUCER_BASE = "772d0bb93401e62d52b9eaa272c89b810f413de6"  # E03/E11

INPUT_PINS = [
    ("zcode_docs/artifacts/ZSB-E03/test_references.json",
     "efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b",
     "ZSB-E03"),
    ("zcode_docs/artifacts/ZSB-E11/test_topology.json",
     "63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59",
     "ZSB-E11"),
    ("zcode_docs/artifacts/ZSB-H06/tests.json",
     "3632805073da9f55fb4b69f98f278964209d2940cfa184b3aeb223b7b868df37",
     "ZSB-H06"),
    ("zcode_docs/artifacts/ZSB-H06/helpers.json",
     "b5b2b29b6af5317fac76570436333ac14b4198e9f71e6987163db86ae744e798",
     "ZSB-H06"),
]

ENTRYPOINT_KINDS = ("benchmark", "example", "fuzz", "test")

MODULE_PATH = "github.com/wcyws/xui"

NAVIGATION_NOTE = (
    "navigation facts only: enclosure and reference-site identities with "
    "producer-recorded evidence; no coverage, adequacy, causality, behavior, "
    "quality, currentness or completeness claim")

JOIN_MODEL = (
    "exact identity join: (a) reference file within the frozen 70-file "
    "*_test.go scope, byte-identical at the producer base "
    "772d0bb93401e62d52b9eaa272c89b810f413de6 and the frozen source base "
    "64499dfa7abd49c73d9ecd6303c161071d4614cb; (b) test package identity "
    "re-derived from the frozen source package clause and agreeing with the "
    "reference and the enclosure record; (c) enclosing function name/kind "
    "agreeing with the unique top-level declaration whose byte-exact extent "
    "(comments/strings/rune literals masked) contains the recorded reference "
    "position; (d) declared-name token position equal to the enclosure "
    "record's recorded position. Name-only, package-only, similarity and "
    "lexical-proximity joins are never performed; references are never "
    "attributed to subtests (no producer records a per-reference subtest "
    "chain; nested Run/Fuzz facts remain verbatim navigation children of "
    "their top-level entrypoint enclosure)"
)

DETERMINISM_NOTE = (
    "stable JSON: object keys sorted, lists sorted by stable record keys "
    "(file, line, column, then name/declaration key), indent 2, trailing "
    "newline; no timestamps, host paths, environment data or runtime "
    "versions; two fresh isolated runs are byte-identical")

IDENT_BYTES = set(b"abcdefghijklmnopqrstuvwxyz"
                  b"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_")

SELECTOR_RE = re.compile(rb"[A-Za-z_][A-Za-z0-9_]*"
                         rb"(\.[A-Za-z_][A-Za-z0-9_]*)*\.(Run|Fuzz)[ \t]*\(")

# ---------------------------------------------------------------------------
# Fail-fast helper: every stop condition funnels through here. Outputs are
# written only at the very end, so a gate failure leaves no output bytes.
# ---------------------------------------------------------------------------


def fail(msg):
    print(f"zsb-j03: GATE FAIL: {msg}", file=sys.stderr)
    sys.exit(1)


def sha256_hex(data):
    return hashlib.sha256(data).hexdigest()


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


def test_go_files_at(repo, commit):
    out = git(repo, "ls-tree", "-r", "--name-only", commit).stdout
    return sorted(ln.strip() for ln in out.split("\n")
                  if ln.strip().endswith("_test.go"))


def scoped_hash(repo, commit, files):
    """Producer recipe: sha256 over 'relpath\\n<content-sha256>\\n' sorted."""
    buf = []
    for p in files:
        buf.append(p + "\n" + sha256_hex(blob_at(repo, commit, p)) + "\n")
    return sha256_hex("".join(buf).encode("utf-8"))


# ---------------------------------------------------------------------------
# Independent Go source rebuild (stdlib scanner; comments, strings, raw
# strings and rune literals masked so tokens/braces are real code only).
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


def linecol(text, idx):
    ln = text.count(b"\n", 0, idx) + 1
    ls = text.rfind(b"\n", 0, idx) + 1
    return ln, idx - ls + 1


def parse_go_file(text, path):
    """Return (package_name, package_line, [func dicts]) rebuilt from source.

    A func record: name, receiver source text, kind (prefix rule),
    kw_line/kw_column (the `func` keyword), line/column (declared-name token),
    kw_idx/open_idx/close_idx (byte offsets; extent = kw_idx..close_idx).
    """
    masked = mask_code(text)
    pkgm = re.search(rb"(?m)^package[ \t]+([A-Za-z_][A-Za-z0-9_]*)", masked)
    if not pkgm:
        fail(f"no package clause found in {path} at the frozen source base")
    pkg = pkgm.group(1).decode()
    pkg_line = masked[:pkgm.start()].count(b"\n") + 1

    funcs = []
    for fm in re.finditer(rb"(?m)^func([ \t(])", masked):
        i = fm.start()
        j = fm.end() - 1
        while masked[j:j + 1] in (b" ", b"\t"):
            j += 1
        recv = ""
        if masked[j:j + 1] == b"(":
            depth = 0
            x = j
            while x < len(masked):
                ch = masked[x:x + 1]
                if ch == b"(":
                    depth += 1
                elif ch == b")":
                    depth -= 1
                    if depth == 0:
                        break
                x += 1
            recv = masked[j + 1:x].decode(errors="replace").strip()
            j = x + 1
            while masked[j:j + 1] in (b" ", b"\t"):
                j += 1
        k = j
        while k < len(masked) and (masked[k] in IDENT_BYTES or masked[k] >= 0x80):
            k += 1
        name = masked[j:k].decode(errors="replace")
        if not name:
            fail(f"unparseable top-level func name in {path} at offset {i}")
        nl, nc = linecol(text, j)

        # body open brace: first '{' at paren/bracket depth 0 (skips struct
        # literals inside the signature)
        x = k
        pd = 0
        open_idx = None
        while x < len(masked):
            ch = masked[x:x + 1]
            if ch in (b"(", b"["):
                pd += 1
            elif ch in (b")", b"]"):
                pd -= 1
            elif ch == b"{" and pd == 0:
                open_idx = x
                break
            x += 1
        close_idx = None
        if open_idx is not None:
            bd = 0
            x = open_idx
            while x < len(masked):
                ch = masked[x:x + 1]
                if ch == b"{":
                    bd += 1
                elif ch == b"}":
                    bd -= 1
                    if bd == 0:
                        close_idx = x
                        break
                x += 1
        if close_idx is None:
            fail(f"unbalanced func body in {path} near line {nl} ({name})")

        if name.startswith("Test"):
            kind = "test"
        elif name.startswith("Benchmark"):
            kind = "benchmark"
        elif name.startswith("Fuzz"):
            kind = "fuzz"
        elif name.startswith("Example"):
            kind = "example"
        else:
            kind = "helper"
        kw_line, kw_col = linecol(text, i)
        funcs.append({
            "name": name, "receiver": recv, "kind": kind,
            "kw_line": kw_line, "kw_column": kw_col,
            "line": nl, "column": nc,
            "kw_idx": i, "open_idx": open_idx, "close_idx": close_idx,
        })

    # Gate: no two top-level declarations share (name, declared position);
    # and extents never overlap (a reference position must resolve to at
    # most one enclosure).
    seen = set()
    for fn in funcs:
        key = (fn["name"], fn["line"], fn["column"])
        if key in seen:
            fail(f"ambiguous top-level enclosure: duplicate declaration "
                 f"identity {key} in {path}")
        seen.add(key)
    ordered = sorted(funcs, key=lambda f: f["kw_idx"])
    for a, b in zip(ordered, ordered[1:]):
        if not (a["close_idx"] < b["kw_idx"]):
            fail(f"ambiguous top-level enclosure: overlapping declaration "
                 f"extents in {path}: {a['name']} and {b['name']}")
    return pkg, pkg_line, ordered


def ident_at(text, idx):
    """Identifier bytes starting at idx (must start on an identifier byte)."""
    if not (text[idx] in IDENT_BYTES or text[idx] >= 0x80):
        return None
    j = idx
    n = len(text)
    while j < n and (text[j] in IDENT_BYTES or text[j] >= 0x80):
        j += 1
    return text[idx:j].decode(errors="replace")


# ---------------------------------------------------------------------------
# Main build.
# ---------------------------------------------------------------------------


def main():
    ap = argparse.ArgumentParser(description="ZSB-J03 deterministic join")
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--pin", action="append", default=[],
                    help="path=sha256 pin override (gate-test harness only)")
    args = ap.parse_args()

    repo = args.repo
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
    for path, pin, _ in INPUT_PINS:
        data = blob_at(repo, mailbox, path)
        got = sha256_hex(data)
        if got != pins[path]:
            fail(f"input hash mismatch for {path}: got {got}, "
                 f"pinned {pins[path]}")
        inputs[path] = json.loads(data.decode())

    e03 = inputs["zcode_docs/artifacts/ZSB-E03/test_references.json"]
    e11 = inputs["zcode_docs/artifacts/ZSB-E11/test_topology.json"]
    h06t = inputs["zcode_docs/artifacts/ZSB-H06/tests.json"]
    h06h = inputs["zcode_docs/artifacts/ZSB-H06/helpers.json"]

    # --- base compatibility (recomputed, never trusted from the Issue) -----
    if e03["meta"]["source_base_commit"] != EARLIER_PRODUCER_BASE:
        fail("E03 meta source_base_commit drift")
    if e11["meta"]["source_base_commit"] != EARLIER_PRODUCER_BASE:
        fail("E11 meta source_base_commit drift")
    for art, name in ((h06t, "tests.json"), (h06h, "helpers.json")):
        if art["meta"]["source_base_commit"] != SOURCE_BASE:
            fail(f"H06 {name} meta source_base_commit drift")
    if e03["meta"]["module_path"] != MODULE_PATH or \
            e11["meta"]["module_path"] != MODULE_PATH:
        fail("module path drift")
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

    files_prod = test_go_files_at(repo, EARLIER_PRODUCER_BASE)
    files_src = test_go_files_at(repo, SOURCE_BASE)
    if files_prod != files_src:
        fail("frozen *_test.go file scope differs between producer and "
             "source bases")
    test_files = files_src
    if len(test_files) != 70 or e03["meta"]["test_go_file_count"] != 70 or \
            e11["meta"]["test_go_file_count"] != 70:
        fail("frozen test scope file count drift (expected 70)")
    for f in test_files:
        if blob_at(repo, EARLIER_PRODUCER_BASE, f) != \
                blob_at(repo, SOURCE_BASE, f):
            fail(f"test file not byte-identical across bases: {f}")
    scoped_src = scoped_hash(repo, SOURCE_BASE, test_files)
    scoped_prod = scoped_hash(repo, EARLIER_PRODUCER_BASE, test_files)
    if scoped_src != scoped_prod:
        fail("scoped test-file hash differs across producer/source bases")
    if scoped_src != e03["meta"]["test_go_files_sha256"] or \
            scoped_src != e11["meta"]["test_go_files_sha256"]:
        fail("scoped test-file hash drift vs producer meta")
    for ent in e11["meta"]["input_files"]:
        got = sha256_hex(blob_at(repo, SOURCE_BASE, ent["path"]))
        if got != ent["sha256"]:
            fail(f"E11 per-file input hash drift: {ent['path']}")

    # --- independent source rebuild ---------------------------------------
    src = {}  # path -> {pkg, test_pkg, external, text, starts, funcs}
    ep_count = {"test": 0, "benchmark": 0, "fuzz": 0, "example": 0}
    helper_count = 0
    internal_files = 0
    external_files = 0
    for f in test_files:
        text = blob_at(repo, SOURCE_BASE, f)
        pkg, pkg_line, funcs = parse_go_file(text, f)
        d = f.rsplit("/", 1)[0] if "/" in f else ""
        base = MODULE_PATH + ("/" + d if d else "")
        external = pkg.endswith("_test")
        test_pkg = base + "_test" if external else base
        starts = [0]
        for ln in text.split(b"\n")[:-1]:
            starts.append(starts[-1] + len(ln) + 1)
        src[f] = {"pkg": pkg, "pkg_line": pkg_line, "test_pkg": test_pkg,
                  "external": external, "text": text, "starts": starts,
                  "funcs": funcs}
        for fn in funcs:
            if fn["kind"] == "helper":
                helper_count += 1
            else:
                ep_count[fn["kind"]] += 1
        if external:
            external_files += 1
        else:
            internal_files += 1
    top_level_count = helper_count + sum(ep_count.values())

    e11m = e11["meta"]
    if top_level_count != e11m["top_level_function_count"]:
        fail(f"source rebuild top-level function count {top_level_count} != "
             f"E11 meta {e11m['top_level_function_count']}")
    if helper_count != e11m["helper_function_count"]:
        fail(f"source rebuild helper count {helper_count} != E11 meta "
             f"{e11m['helper_function_count']}")
    for k in ep_count:
        if ep_count[k] != e11m["entrypoint_counts"][k]:
            fail(f"source rebuild entrypoint kind count drift ({k})")
    h_model = h06h["helper_model"]
    if h_model["e11_top_level_function_count"] != top_level_count or \
            h_model["e11_helper_function_count"] != helper_count:
        fail("H06 helper_model E11 anchors disagree with the source rebuild")
    if h_model["f09_lifecycle_bearing_helper_count"] != len(h06h["helpers"]):
        fail("H06 helper_model anchor vs helpers length drift")

    # per-file package identity agreement with E03's test_files summary
    e03_tf = {t["file"]: t for t in e03["test_files"]}
    if sorted(e03_tf) != test_files:
        fail("E03 test_files summary scope drift")
    for f in test_files:
        want = ("external" if src[f]["external"] else "internal",
                src[f]["test_pkg"])
        got = (e03_tf[f]["test_kind"], e03_tf[f]["test_package"])
        if want != got:
            fail(f"package derivation conflict for {f}: source {want} vs "
                 f"E03 {got}")

    # source func lookup helpers
    func_by_id = {}   # (file, name, line, column) -> func
    for f, m in src.items():
        for fn in m["funcs"]:
            key = (f, fn["name"], fn["line"], fn["column"])
            if key in func_by_id:
                fail(f"ambiguous enclosure identity {key}")
            func_by_id[key] = fn

    def byte_idx(f, line, column):
        m = src[f]
        if line < 1 or line > len(m["starts"]):
            fail(f"position out of file bounds: {f}:{line}:{column}")
        idx = m["starts"][line - 1] + column - 1
        if idx >= len(m["text"]):
            fail(f"position out of file bounds: {f}:{line}:{column}")
        return idx

    def enclosing_func(f, line, column):
        """Unique top-level function whose declaration extent contains the
        position, proven from the frozen source (or None)."""
        idx = byte_idx(f, line, column)
        hit = None
        for fn in src[f]["funcs"]:
            if fn["kw_idx"] <= idx <= fn["close_idx"]:
                if hit is not None:
                    fail(f"ambiguous enclosure: {f}:{line}:{column} inside "
                         f"both {hit['name']} and {fn['name']}")
                hit = fn
        return hit, idx

    # --- E11 entrypoints vs source rebuild vs H06 tests --------------------
    e11_eps = e11["entrypoints"]
    e11_by_id = {}
    e11_by_file = {}
    for ep in e11_eps:
        key = (ep["file"], ep["name"], ep["line"], ep["column"])
        if key in e11_by_id:
            fail(f"duplicate E11 entrypoint identity {key}")
        e11_by_id[key] = ep
        e11_by_file.setdefault(ep["file"], []).append(ep)
    if len(e11_eps) != e11m["entrypoint_counts"]["total"]:
        fail("E11 entrypoint count drift vs meta")

    h06_tests = h06t["tests"]
    h06_by_id = {}
    for t in h06_tests:
        key = (t["file"], t["name"], t["line"], t["column"])
        if key in h06_by_id:
            fail(f"duplicate H06 test record identity {key}")
        h06_by_id[key] = t
    if sorted(e11_by_id) != sorted(h06_by_id):
        fail("H06/E11 entrypoint identity sets disagree")

    field_map = [
        ("file", "file"), ("name", "name"), ("line", "line"),
        ("column", "column"), ("kind", "kind"),
        ("package_path", "package_path"), ("package_name", "package_name"),
        ("test_package_kind",
         lambda t: t["production_package_navigation"]["test_package_kind"]),
        ("parameter_count", "parameter_count"),
        ("parameter_type", "parameter_type"),
        ("matches_go_test_signature", "matches_go_test_signature"),
        ("run_fuzz_site_count", "run_fuzz_site_count"),
    ]
    for key, ep in e11_by_id.items():
        t = h06_by_id[key]
        for a, b in field_map:
            bv = b(t) if callable(b) else t.get(b, "<absent>")
            av = ep.get(a, "<absent>")
            if av != bv:
                fail(f"H06/E11 shared topology disagreement at {key}: "
                     f"{a}: {av} != {bv}")
        if t["entrypoint_id"] != f"{ep['package_path']}.{ep['name']}":
            fail(f"H06 entrypoint_id drift at {key}")
        fn = func_by_id.get(key)
        if fn is None or fn["kind"] != ep["kind"]:
            fail(f"entrypoint declared-name position mismatch vs frozen "
                 f"source: {key}")
        m = src[ep["file"]]
        if m["test_pkg"] != ep["package_path"] or \
                m["external"] != (ep["test_package_kind"] == "external"):
            fail(f"entrypoint package identity mismatch vs source: {key}")

    # E11 run/fuzz sites: full position checks + enclosure agreement
    sites = e11["run_fuzz_sites"]
    if len(sites) != e11m["run_fuzz_site_count"]:
        fail("E11 run_fuzz_site_count drift")
    site_pos = set()
    sites_by_ep_key = {}
    for s in sites:
        f, ln, col = s["file"], s["line"], s["column"]
        if (f, ln, col) in site_pos:
            fail(f"duplicate E11 run/fuzz site identity {(f, ln, col)}")
        site_pos.add((f, ln, col))
        idx = byte_idx(f, ln, col)
        seg = src[f]["text"][idx:idx + 64]
        if not SELECTOR_RE.match(seg):
            fail(f"run/fuzz site position check failed at {f}:{ln}:{col}")
        enc = s["enclosing_function"]
        if enc["kind"] != "entrypoint":
            fail(f"run/fuzz site enclosed by non-entrypoint at {f}:{ln}:{col}")
        if enc["file"] != f:
            fail(f"run/fuzz site enclosure file drift at {f}:{ln}:{col}")
        fn, _ = enclosing_func(f, ln, col)
        if fn is None or fn["name"] != enc["name"] or \
                fn["line"] != enc["line"] or fn["kind"] not in ENTRYPOINT_KINDS:
            fail(f"run/fuzz site enclosure identity disagreement at "
                 f"{f}:{ln}:{col}")
        ep_key = (f, fn["name"], fn["line"], fn["column"])
        if ep_key not in e11_by_id:
            fail(f"run/fuzz site enclosing entrypoint not indexed: {ep_key}")
        attr = s["entrypoints"]
        if s["entrypoint_unresolved"] or len(attr) != 1:
            fail(f"run/fuzz site attribution is not a resolved singleton at "
                 f"{f}:{ln}:{col}")
        if attr[0] != f"{e11_by_id[ep_key]['package_path']}." \
                     f"{e11_by_id[ep_key]['name']}":
            fail(f"run/fuzz site attribution disagrees with lexical "
                 f"enclosure at {f}:{ln}:{col}")
        sites_by_ep_key.setdefault(ep_key, []).append(s)

    # per-entrypoint site counts agree with meta fields and with H06
    h06_sites_by_key = {}
    for t in h06_tests:
        key = (t["file"], t["name"], t["line"], t["column"])
        if len(t["run_fuzz_sites"]) != t["run_fuzz_site_count"]:
            fail(f"H06 run_fuzz_site_count drift at {key}")
        for s in t["run_fuzz_sites"]:
            h06_sites_by_key.setdefault(key, set()).add(
                (s["file"], s["line"], s["column"]))
    for key, lst in sites_by_ep_key.items():
        ep = e11_by_id[key]
        if len(lst) != ep["run_fuzz_site_count"]:
            fail(f"E11 entrypoint run_fuzz_site_count drift at {key}")
        if h06_sites_by_key.get(key, set()) != \
                {(s["file"], s["line"], s["column"]) for s in lst}:
            fail(f"H06/E11 run/fuzz site sets disagree at {key}")
    for key, pos_set in h06_sites_by_key.items():
        if key not in sites_by_ep_key and pos_set:
            fail(f"H06 run/fuzz sites with no E11 counterpart at {key}")
    if sum(len(v) for v in sites_by_ep_key.values()) != len(sites):
        fail("run/fuzz site accounting drift")

    # non-testing Run/Fuzz lookalike + unresolved facts (accounted, never
    # navigation children)
    non_testing = e11["non_testing_run_fuzz_calls"]
    if len(non_testing) != e11m["non_testing_run_fuzz_call_count"]:
        fail("E11 non_testing_run_fuzz_call_count drift")
    for nt in non_testing:
        f, ln, col = nt["file"], nt["line"], nt["column"]
        idx = byte_idx(f, ln, col)
        if not SELECTOR_RE.match(src[f]["text"][idx:idx + 64]):
            fail(f"non-testing run call position check failed at "
                 f"{f}:{ln}:{col}")
    if e11["unresolved_facts"] or e11m["unresolved_fact_count"] != 0:
        fail("E11 unresolved facts present")

    # --- H06 helpers vs source rebuild --------------------------------------
    helpers = h06h["helpers"]
    hp_by_id = {}
    for h in helpers:
        key = (h["file"], h["name"], h["line"], h["column"])
        if key in hp_by_id:
            fail(f"duplicate H06 helper record identity {key}")
        if h["kind"] != "helper":
            fail(f"H06 helper record kind drift at {key}")
        fn = func_by_id.get(key)
        if fn is None or fn["kind"] != "helper":
            fail(f"helper declared-name position mismatch vs frozen source: "
                 f"{key}")
        hp_by_id[key] = h
    if len(helpers) != 145:
        fail(f"H06 helper record count drift (expected 145, got "
             f"{len(helpers)})")

    # --- E03 intake + join --------------------------------------------------
    e03m = e03["meta"]
    if len(e03["declarations"]) != e03m["declaration_count"]:
        fail("E03 declaration_count drift")
    refs = []
    for dec in e03["declarations"]:
        if dec["test_reference_count"] != len(dec["references"]):
            fail(f"E03 per-declaration test_reference_count drift for "
                 f"{dec['package_path']}|{dec['receiver']}|{dec['name']}")
        for r in dec["references"]:
            refs.append((dec, r))
    if len(refs) != e03m["test_reference_count"]:
        fail(f"E03 meta test_reference_count {e03m['test_reference_count']} "
             f"!= actual {len(refs)}")
    if sum(t["production_reference_count"] for t in e03["test_files"]) != \
            len(refs):
        fail("E03 per-file production_reference_count view drift")

    seen_ref_pos = {}
    role_counts = {}
    kind_counts = {}
    tk_counts = {"internal": 0, "external": 0}
    joined_ep_refs = 0
    joined_hp_refs = 0
    unmatched_ptl = []
    unmatched_hp = []
    ep_refs = {key: [] for key in e11_by_id}
    hp_refs = {key: [] for key in hp_by_id}

    def decl_view(dec):
        return {
            "package_path": dec["package_path"], "receiver": dec["receiver"],
            "name": dec["name"], "kind": dec["kind"],
            "declaration_file": dec["declaration_file"],
            "declaration_line": dec["declaration_line"],
            "declaration_column": dec["declaration_column"],
        }

    for dec, r in sorted(refs, key=lambda x: (
            x[1]["file"], x[1]["line"], x[1]["column"],
            x[0]["package_path"], x[0]["receiver"], x[0]["name"],
            x[0]["kind"])):
        rfile, rline, rcol = r["file"], r["line"], r["column"]
        pos = (rfile, rline, rcol)
        if pos in seen_ref_pos:
            fail(f"duplicate E03 reference identity {pos} (declaration "
                 f"{seen_ref_pos[pos]})")
        seen_ref_pos[pos] = (dec["package_path"], dec["receiver"],
                             dec["name"], dec["kind"])
        if rfile not in src:
            fail(f"reference path outside the frozen test scope: {rfile}")
        m = src[rfile]
        if r["test_package"] != m["test_pkg"] or \
                r["test_kind"] != ("external" if m["external"]
                                   else "internal"):
            fail(f"package derivation conflict at {rfile}:{rline}:{rcol}: "
                 f"E03 {r['test_kind']}/{r['test_package']} vs source "
                 f"{m['test_pkg']}")
        if m["external"]:
            if r["package_under_test"] + "_test" != r["test_package"]:
                fail(f"package_under_test derivation conflict at "
                     f"{rfile}:{rline}:{rcol}")
        elif r["package_under_test"] != r["test_package"]:
            fail(f"package_under_test derivation conflict at "
                 f"{rfile}:{rline}:{rcol}")
        role_counts[r["role"]] = role_counts.get(r["role"], 0) + 1
        kind_counts[r["enclosing_function_kind"]] = \
            kind_counts.get(r["enclosing_function_kind"], 0) + 1
        tk_counts[r["test_kind"]] += 1

        fn, idx = enclosing_func(rfile, rline, rcol)
        token = ident_at(m["text"], idx)
        if token is None:
            fail(f"E03 reference position is not an identifier token at "
                 f"{rfile}:{rline}:{rcol}")

        ek = r["enclosing_function_kind"]
        if ek == "package_top_level":
            if r["enclosing_function"] != "":
                fail(f"package_top_level reference carries a name at "
                     f"{rfile}:{rline}:{rcol}")
            if fn is not None:
                fail(f"package_top_level reference position lies inside "
                     f"top-level function {fn['name']} at "
                     f"{rfile}:{rline}:{rcol}")
            unmatched_ptl.append((dec, r, token))
            continue
        if r["enclosing_function"] == "":
            fail(f"non-package_top_level reference has empty enclosure name "
                 f"at {rfile}:{rline}:{rcol}")
        if fn is None:
            fail(f"reference position resolves to no top-level function: "
                 f"{rfile}:{rline}:{rcol} claims enclosure "
                 f"{r['enclosing_function']!r} ({ek})")
        if fn["name"] != r["enclosing_function"] or fn["kind"] != ek:
            fail(f"enclosure identity disagreement at {rfile}:{rline}:{rcol}: "
                 f"E03 claims {r['enclosing_function']!r}/{ek}, source "
                 f"proves {fn['name']!r}/{fn['kind']}")

        key = (rfile, fn["name"], fn["line"], fn["column"])
        if fn["kind"] in ENTRYPOINT_KINDS:
            if key not in e11_by_id:
                fail(f"entrypoint enclosure not producer-recorded (E11) at "
                     f"{key}")
            ep_refs[key].append((dec, r, token))
            joined_ep_refs += 1
        else:
            h = hp_by_id.get(key)
            if h is None:
                unmatched_hp.append((dec, r, token, fn))
            else:
                hp_refs[key].append((dec, r, token))
                joined_hp_refs += 1

    if tk_counts["internal"] != e03m["internal_test_reference_count"] or \
            tk_counts["external"] != e03m["external_test_reference_count"]:
        fail("E03 internal/external reference count drift")
    total = len(refs)
    if joined_ep_refs + joined_hp_refs + len(unmatched_ptl) + \
            len(unmatched_hp) != total:
        fail("join accounting drift: partition does not cover the reference "
             "set exactly")

    # --- emit ----------------------------------------------------------------
    inputs_meta = [
        {"artifact_path": p, "artifact_sha256": pins[p],
         "producer_task_id": tid,
         "producer_source_base_commit":
             e03["meta"]["source_base_commit"] if tid == "ZSB-E03" else
             e11["meta"]["source_base_commit"] if tid == "ZSB-E11" else
             SOURCE_BASE}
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

    def extent_view(f, fn):
        m = src[f]
        ol, oc = linecol(m["text"], fn["open_idx"])
        cl, cc = linecol(m["text"], fn["close_idx"])
        return {
            "func_keyword_line": fn["kw_line"],
            "func_keyword_column": fn["kw_column"],
            "body_open_line": ol, "body_open_column": oc,
            "body_close_line": cl, "body_close_column": cc,
        }

    def pkg_view(f):
        m = src[f]
        return {
            "package_clause": m["pkg"],
            "package_line": m["pkg_line"],
            "test_package_path": m["test_pkg"],
            "test_package_kind": "external" if m["external"] else "internal",
            "derivation": ("module path + file directory + '_test' suffix "
                           "(external test package clause)") if m["external"]
                          else ("module path + file directory (internal "
                                "test package clause)"),
        }

    ENCLOSURE_PROOF_BASIS = (
        "unique top-level function declaration in the frozen source whose "
        "declaration extent (func keyword through matching closing brace, "
        "comments/strings/rune literals masked) contains the recorded "
        "reference positions; declaration identity additionally proven by "
        "the declared-name token position, which equals the enclosure "
        "record's recorded position")

    def ep_view(ep):
        v = {
            "entrypoint_id": f"{ep['package_path']}.{ep['name']}",
            "file": ep["file"], "line": ep["line"],
            "column": ep["column"], "name": ep["name"],
            "kind": ep["kind"], "package_path": ep["package_path"],
            "package_name": ep["package_name"],
            "test_package_kind": ep["test_package_kind"],
            "parameter_count": ep["parameter_count"],
            "matches_go_test_signature": ep["matches_go_test_signature"],
            "producer_records": ["ZSB-E11", "ZSB-H06"],
        }
        if "parameter_type" in ep:
            v["parameter_type"] = ep["parameter_type"]
        return v

    def ref_view(dec, r, token):
        return {
            "production_declaration": decl_view(dec),
            "reference": {
                "file": r["file"], "line": r["line"], "column": r["column"],
                "role": r["role"], "test_kind": r["test_kind"],
                "test_package": r["test_package"],
                "package_under_test": r["package_under_test"],
                "enclosing_function": r["enclosing_function"],
                "enclosing_function_kind": r["enclosing_function_kind"],
            },
            "source_position_check": {
                "referenced_identifier": token,
                "extent_containment": "inside the enclosure declaration "
                                      "extent at the frozen source base",
            },
        }

    test_neighborhoods = []
    for key in sorted(e11_by_id):
        ep = e11_by_id[key]
        t = h06_by_id[key]
        f = ep["file"]
        fn = func_by_id[key]
        site_list = sorted(sites_by_ep_key.get(key, []),
                           key=lambda s: (s["file"], s["line"], s["column"]))
        reflist = sorted(ep_refs[key],
                         key=lambda x: (x[1]["line"], x[1]["column"],
                                        x[0]["package_path"], x[0]["receiver"],
                                        x[0]["name"], x[0]["kind"]))
        test_neighborhoods.append({
            "entrypoint": ep_view(ep),
            "package_identity": pkg_view(f),
            "enclosure_identity_proof": {
                "basis": ENCLOSURE_PROOF_BASIS,
                "declared_name_position": {"line": fn["line"],
                                           "column": fn["column"]},
                "receiver": fn["receiver"],
                "kind_rule": "name prefix Test/Benchmark/Fuzz/Example else "
                             "helper",
                "declaration_extent": extent_view(f, fn),
                "unique_in_file": True,
                "matches_zsb_e11_entrypoint": True,
                "matches_zsb_h06_test_record": True,
            },
            "production_references": [
                ref_view(dec, r, token) for dec, r, token in reflist],
            "production_reference_count": len(reflist),
            "run_fuzz_sites": site_list,
            "run_fuzz_site_count": len(site_list),
            "h06_lifecycle_facts": t["lifecycle"],
        })

    helper_neighborhoods = []
    for key in sorted(hp_by_id):
        h = hp_by_id[key]
        f = h["file"]
        fn = func_by_id[key]
        reflist = sorted(hp_refs[key],
                         key=lambda x: (x[1]["line"], x[1]["column"],
                                        x[0]["package_path"], x[0]["receiver"],
                                        x[0]["name"], x[0]["kind"]))
        ident = {
            "file": h["file"], "line": h["line"], "column": h["column"],
            "name": h["name"], "kind": "helper",
            "producer_records": ["ZSB-H06"],
        }
        for fld in ("has_testing_param", "testing_param_name",
                    "testing_param_type"):
            if fld in h:
                ident[fld] = h[fld]
        helper_neighborhoods.append({
            "helper": ident,
            "package_identity": pkg_view(f),
            "enclosure_identity_proof": {
                "basis": ENCLOSURE_PROOF_BASIS,
                "declared_name_position": {"line": fn["line"],
                                           "column": fn["column"]},
                "receiver": fn["receiver"],
                "kind_rule": "name prefix Test/Benchmark/Fuzz/Example else "
                             "helper",
                "declaration_extent": extent_view(f, fn),
                "unique_in_file": True,
                "matches_zsb_h06_helper_record": True,
            },
            "production_references": [
                ref_view(dec, r, token) for dec, r, token in reflist],
            "production_reference_count": len(reflist),
            "h06_helper_facts": {
                "site_count": h["site_count"],
                "by_method": h["by_method"],
                "dynamic_receiver_count": h["dynamic_receiver_count"],
                "non_testing_lookalike_count": h["non_testing_lookalike_count"],
                "resolved_count": h["resolved_count"],
                "subtest_closure_site_count": h["subtest_closure_site_count"],
                "entrypoint_attribution": h["entrypoint_attribution"],
                "sites": h["sites"],
            },
        })

    unmatched_records = []
    for dec, r, token in sorted(unmatched_ptl,
                                key=lambda x: (x[1]["file"], x[1]["line"],
                                               x[1]["column"],
                                               x[0]["package_path"],
                                               x[0]["receiver"], x[0]["name"],
                                               x[0]["kind"])):
        unmatched_records.append({
            "production_declaration": decl_view(dec),
            "reference": {
                "file": r["file"], "line": r["line"], "column": r["column"],
                "role": r["role"], "test_kind": r["test_kind"],
                "test_package": r["test_package"],
                "package_under_test": r["package_under_test"],
                "enclosing_function": r["enclosing_function"],
                "enclosing_function_kind": r["enclosing_function_kind"],
            },
            "source_position_check": {"referenced_identifier": token},
            "reason": "package_top_level_enclosure",
            "evidence": (
                "the reference position lies inside no top-level function "
                "declaration extent at the frozen source base (verified "
                "byte-exact against the 64499df blobs); ZSB-E03 records "
                "enclosing_function_kind=package_top_level with no "
                "enclosure name, and no producer records a top-level "
                "enclosure for this site, so there is no producer-recorded "
                "enclosure to join -- recorded here, never dropped, never "
                "attributed by proximity"),
        })
    for dec, r, token, fn in sorted(unmatched_hp,
                                    key=lambda x: (x[1]["file"], x[1]["line"],
                                                   x[1]["column"],
                                                   x[0]["package_path"],
                                                   x[0]["receiver"],
                                                   x[0]["name"], x[0]["kind"])):
        key = (r["file"], fn["name"], fn["line"], fn["column"])
        unmatched_records.append({
            "production_declaration": decl_view(dec),
            "reference": {
                "file": r["file"], "line": r["line"], "column": r["column"],
                "role": r["role"], "test_kind": r["test_kind"],
                "test_package": r["test_package"],
                "package_under_test": r["package_under_test"],
                "enclosing_function": r["enclosing_function"],
                "enclosing_function_kind": r["enclosing_function_kind"],
            },
            "source_position_check": {"referenced_identifier": token},
            "reason": "helper_enclosure_not_producer_recorded",
            "evidence": {
                "source_proven_enclosure_identity": {
                    "file": key[0], "name": key[1],
                    "declared_name_position": {"line": key[2],
                                               "column": key[3]},
                    "receiver": fn["receiver"],
                    "kind": "helper",
                    "declaration_extent": extent_view(key[0], fn),
                    "note": "unique top-level declaration resolved by "
                            "extent containment of the reference position "
                            "(disambiguates same-name methods); no "
                            "ZSB-H06 helper record and no ZSB-E11 "
                            "entrypoint exists at this exact identity -- "
                            "ZSB-E11 publishes helper counts only "
                            "(351), never per-helper records; ZSB-H06 "
                            "enumerates 145 lifecycle-bearing helpers",
                },
            },
        })
    unmatched_records.sort(key=lambda u: (u["reference"]["file"],
                                          u["reference"]["line"],
                                          u["reference"]["column"],
                                          u["production_declaration"]
                                          ["package_path"],
                                          u["production_declaration"]
                                          ["receiver"],
                                          u["production_declaration"]["name"],
                                          u["production_declaration"]["kind"]))

    eps_with_refs = sum(1 for v in ep_refs.values() if v)
    hps_with_refs = sum(1 for v in hp_refs.values() if v)
    name_kind_counts = {}
    for s in sites:
        name_kind_counts[s["name_kind"]] = \
            name_kind_counts.get(s["name_kind"], 0) + 1
    summary = {
        "meta": meta,
        "base_compatibility": {
            "earlier_producer_base_is_ancestor_of_source_base": True,
            "intervening_diff_paths": sorted(inter),
            "intervening_diff_is_docs_only": not stray,
            "test_go_file_count": len(test_files),
            "test_go_files_byte_identical_across_bases": True,
            "scoped_test_go_files_sha256": scoped_src,
            "scoped_hash_matches_e03_meta": True,
            "scoped_hash_matches_e11_meta": True,
            "e11_input_files_per_file_hashes_verified": len(
                e11["meta"]["input_files"]),
        },
        "source_rebuild": {
            "files_parsed": len(src),
            "internal_test_files": internal_files,
            "external_test_files": external_files,
            "top_level_function_count": top_level_count,
            "entrypoint_counts": dict(sorted(ep_count.items())),
            "helper_function_count": helper_count,
            "matches_e11_meta_anchors": True,
            "matches_h06_helper_model_anchors": True,
        },
        "position_checks": {
            "e03_reference_identifier_positions": total,
            "e03_extent_attributions": total,
            "e11_entrypoint_declared_name_positions": len(e11_eps),
            "h06_helper_declared_name_positions": len(helpers),
            "e11_run_fuzz_site_positions": len(sites),
            "e11_non_testing_call_positions": len(non_testing),
            "failures": 0,
        },
        "shared_topology_agreement": {
            "e11_h06_entrypoint_identities_matching": len(e11_by_id),
            "e11_h06_entrypoint_field_agreement": True,
            "e11_h06_run_fuzz_site_sets_identical": True,
            "e11_source_entrypoint_positions_matching": len(e11_by_id),
            "h06_source_helper_positions_matching": len(hp_by_id),
            "run_site_attribution_singletons": len(sites),
        },
        "join_accounting": {
            "e03_references_total": total,
            "joined_to_entrypoint_enclosure": joined_ep_refs,
            "joined_to_helper_enclosure": joined_hp_refs,
            "unmatched_total": len(unmatched_records),
            "unmatched_reasons": {
                "package_top_level_enclosure": len(unmatched_ptl),
                "helper_enclosure_not_producer_recorded": len(unmatched_hp),
            },
            "partition_exact": (joined_ep_refs + joined_hp_refs +
                                len(unmatched_ptl) + len(unmatched_hp)
                                == total),
            "reference_identities_unique": len(seen_ref_pos) == total,
            "e11_entrypoints_accounted": len(e11_by_id),
            "e11_entrypoints_with_references": eps_with_refs,
            "e11_entrypoints_without_references": len(e11_by_id) -
                                                   eps_with_refs,
            "e11_run_fuzz_sites_accounted_as_children": len(sites),
            "e11_non_testing_run_fuzz_calls_accounted_not_children":
                len(non_testing),
            "h06_test_records_accounted": len(h06_by_id),
            "h06_helper_records_accounted": len(hp_by_id),
            "h06_helper_records_with_references": hps_with_refs,
            "h06_helper_records_without_references": len(hp_by_id) -
                                                      hps_with_refs,
            "duplicate_name_helper_enclosures_proven_by_extent": {
                "note": "same-name top-level methods in one file are never "
                        "joined by name; every join resolves the unique "
                        "declaration by extent + declared-name position",
            },
        },
        "distributions": {
            "e03_reference_roles": dict(sorted(role_counts.items())),
            "e03_enclosing_function_kinds": dict(sorted(kind_counts.items())),
            "e03_test_kinds": dict(sorted(tk_counts.items())),
            "e11_site_name_kinds": dict(sorted(name_kind_counts.items())),
        },
    }
    normalized_nk = dict(e11m["site_name_kind_counts"])
    for k, v in summary["distributions"]["e11_site_name_kinds"].items():
        if normalized_nk.get(k, 0) != v:
            fail("E11 site name-kind distribution drift")
    summary["distributions"]["e11_site_name_kinds"] = \
        dict(sorted(normalized_nk.items()))

    test_artifact = {
        "meta": meta,
        "neighborhood_model": (
            "one neighborhood per ZSB-E11 entrypoint (== ZSB-H06 test "
            "record, identities proven equal): the production references "
            "joined to that top-level enclosure and the ZSB-E11 nested "
            "Run/Fuzz facts attributed to it (verbatim producer children); "
            "ZSB-H06 lifecycle facts preserved verbatim"),
        "neighborhood_count": len(test_neighborhoods),
        "neighborhoods": test_neighborhoods,
    }
    helper_artifact = {
        "meta": meta,
        "neighborhood_model": (
            "one neighborhood per ZSB-H06 helper record: the production "
            "references joined to that top-level helper enclosure "
            "(identity proven from the frozen source); ZSB-H06 helper "
            "lifecycle facts preserved verbatim; helpers enclosing "
            "references but enumerated by no producer stay in "
            "unmatched.json"),
        "neighborhood_count": len(helper_neighborhoods),
        "neighborhoods": helper_neighborhoods,
    }
    unmatched_artifact = {
        "meta": meta,
        "unmatched_model": (
            "every ZSB-E03 reference that joins no producer-recorded "
            "enclosure, each with an explicit reason and evidence; "
            "nothing dropped, nothing guessed, no proximity attribution"),
        "unmatched_count": len(unmatched_records),
        "unmatched": unmatched_records,
    }

    outs = {
        "test_reference_neighborhoods.json": test_artifact,
        "helper_reference_neighborhoods.json": helper_artifact,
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
    print(f"zsb-j03: wrote {len(outs)} artifacts to {args.out_dir}: "
          f"{total} references = {joined_ep_refs} entrypoint-enclosed + "
          f"{joined_hp_refs} helper-enclosed + {len(unmatched_records)} "
          f"unmatched; {len(e11_by_id)} entrypoint neighborhoods; "
          f"{len(hp_by_id)} helper neighborhoods; {len(sites)} run/fuzz "
          f"children")


if __name__ == "__main__":
    main()
