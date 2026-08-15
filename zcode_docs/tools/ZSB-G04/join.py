#!/usr/bin/env python3
"""ZSB-G04: Go test lifecycle navigation (pure deterministic join).

Joins two accepted frozen artifacts into one navigation bundle:

  * ZSB-E11 test topology     (418 Test/Benchmark/Fuzz/Example entrypoints
                               + 132 typed t.Run/b.Run/f.Fuzz subtest sites)
  * ZSB-F09 test lifecycle    (276 testing.T/B/F Helper/Cleanup/TempDir/
                               Setenv/Parallel sites in 202 enclosures)

Pure join only: no Go compilation, no source re-analysis, no name-only
matching, no correctness or quality conclusion. Entrypoints join by exact
stable identity only: (file, name) plus the exact declared position
(line, column) both producers recorded for the same top-level function
declaration. Every joined fact carries its producer artifact path,
SHA-256 and declared source base. Unmatched/unknown records stay explicit
in unmatched.json; nothing is ever joined by name similarity.

All gates run BEFORE any output byte is written; on any failure the tool
exits nonzero and writes nothing (Issue stop condition).
"""

import hashlib
import json
import subprocess
import sys

# --------------------------------------------------------------------------
# Frozen pins (mailbox base commit + the two accepted input artifacts).
# --------------------------------------------------------------------------

MAILBOX_BASE = "ca797b86661a501ec52a2206d69280186d3ec42c"
BATCH_SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"  # declared source base of this batch

INPUT_PINS = [
    ("zcode_docs/artifacts/ZSB-E11/test_topology.json",
     "63f2e7819d46445ea75f584086dc77a56a0adb200e16b749deb759cdea003c59", "ZSB-E11"),
    ("zcode_docs/artifacts/ZSB-F09/test_lifecycle.json",
     "7d610de78ebb867eb8be58635b9f987b4d8eab0d93ec52473c3fd08387da8186", "ZSB-F09"),
]


def fail(msg):
    print(f"zsb-g04: GATE FAIL: {msg}", file=sys.stderr)
    sys.exit(1)


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


# --------------------------------------------------------------------------
# Git helpers (read-only against the frozen repo object store).
# --------------------------------------------------------------------------

def git(repo, *args) -> str:
    p = subprocess.run(["git", "-C", repo, *args], capture_output=True, text=True)
    if p.returncode != 0:
        fail(f"git {' '.join(args)} failed: {p.stderr.strip()}")
    return p.stdout


def commit_exists(repo, commit) -> bool:
    p = subprocess.run(["git", "-C", repo, "rev-parse", "--verify", "--quiet",
                        f"{commit}^{{commit}}"], capture_output=True, text=True)
    return p.returncode == 0


def blob_at(repo, commit, path) -> bytes:
    p = subprocess.run(["git", "-C", repo, "show", f"{commit}:{path}"],
                       capture_output=True)
    if p.returncode != 0:
        fail(f"blob missing at {commit}: {path}")
    return p.stdout


def test_go_files_at(repo, commit):
    """Every git-tracked *_test.go path at <commit> (ZSB-E11 input model:
    'every git-tracked *_test.go file ... nothing excluded')."""
    out = git(repo, "ls-tree", "-r", "--name-only", commit)
    return sorted(ln.strip() for ln in out.split("\n")
                  if ln.strip().endswith("_test.go"))


def scoped_hash(repo, commit, files):
    """sha256 over 'relpath\\n<content-sha256>\\n' records (files pre-sorted)
    -- the shared producer recipe behind meta.test_go_files_sha256."""
    buf = []
    for p in files:
        buf.append(p + "\n" + sha256_hex(blob_at(repo, commit, p)) + "\n")
    return sha256_hex("".join(buf).encode("utf-8"))


# --------------------------------------------------------------------------
# Sort keys (stable; derived only from record content).
# --------------------------------------------------------------------------

def site_key(s):
    return (s["file"], s["line"], s["column"], s["method"],
            s.get("classification", ""), s.get("site_form", ""))


def pos_key(r):
    return (r["file"], r["line"], r["column"], r.get("name", ""))


def main():
    if len(sys.argv) != 5:
        print("usage: join.py <repo> <mailbox-commit> <input-dir> <out-dir>",
              file=sys.stderr)
        sys.exit(2)
    repo, mailbox, input_dir, out_dir = sys.argv[1:5]
    if mailbox != MAILBOX_BASE:
        fail(f"mailbox commit {mailbox} != frozen pin {MAILBOX_BASE}")

    # ---- Gate 1: parse the two inputs, verify pinned hashes -----------------
    inputs = {}
    provenance = {}
    for path, pin_hash, task in INPUT_PINS:
        try:
            raw = open(f"{input_dir}/{path}", "rb").read()
        except OSError as e:
            fail(f"cannot read extracted input {path}: {e}")
        got = sha256_hex(raw)
        if got != pin_hash:
            fail(f"input hash mismatch for {path}: got {got}, pinned {pin_hash}")
        try:
            inputs[path] = json.loads(raw)
        except json.JSONDecodeError as e:
            fail(f"malformed JSON input {path}: {e}")
    for path, pin_hash, task in INPUT_PINS:
        declared_base = inputs[path].get("meta", {}).get("source_base_commit")
        if not declared_base:
            fail(f"input {path} declares no source_base_commit")
        provenance[path] = {
            "artifact_path": path,
            "artifact_sha256": pin_hash,
            "producer_task_id": task,
            "source_base_commit": declared_base,
        }

    P_E11 = provenance["zcode_docs/artifacts/ZSB-E11/test_topology.json"]
    P_F09 = provenance["zcode_docs/artifacts/ZSB-F09/test_lifecycle.json"]
    e11 = inputs["zcode_docs/artifacts/ZSB-E11/test_topology.json"]
    f09 = inputs["zcode_docs/artifacts/ZSB-F09/test_lifecycle.json"]
    e11m, f09m = e11["meta"], f09["meta"]

    # ---- Gate 2: producer meta compatibility (recomputed, not trusted) ------
    for f in ("module_path", "go_directive", "test_go_file_count",
              "test_go_files_sha256"):
        if e11m[f] != f09m[f]:
            fail(f"producers disagree on {f}: {e11m[f]!r} vs {f09m[f]!r}")

    e11_files = e11m["input_files"]
    f09_files = f09["test_files"]
    e11_by_path = {r["path"]: r["sha256"] for r in e11_files}
    f09_by_path = {r["file"]: r["sha256"] for r in f09_files}
    if len(e11_by_path) != len(e11_files) or len(f09_by_path) != len(f09_files):
        fail("duplicate paths inside a producer per-file input list")
    if e11_by_path != f09_by_path:
        fail("E11 input_files and F09 test_files disagree on (path, sha256)")

    declared_bases = {
        "ZSB-E11": P_E11["source_base_commit"],
        "ZSB-F09": P_F09["source_base_commit"],
    }
    shared_hash = e11m["test_go_files_sha256"]
    shared_count = e11m["test_go_file_count"]

    base_evidence = []
    bases = sorted(set(declared_bases.values()) | {BATCH_SOURCE_BASE})
    for b in bases:
        if not commit_exists(repo, b):
            fail(f"declared source base {b} is not present in the repo object store")
        files = test_go_files_at(repo, b)
        h = scoped_hash(repo, b, files)
        tasks = sorted(t for t, bb in declared_bases.items() if bb == b)
        entry = {
            "commit": b,
            "producer_tasks_declaring_it": tasks or ["(batch declared source base)"],
            "recomputed_test_go_file_count": len(files),
            "recomputed_test_go_files_sha256": h,
            "recomputed_file_set_equals_shared_input_list":
                files == sorted(e11_by_path),
            "matches_shared_declared_hash":
                h == shared_hash and len(files) == shared_count,
        }
        if not entry["matches_shared_declared_hash"] or \
           not entry["recomputed_file_set_equals_shared_input_list"]:
            fail(f"scoped test-Go inputs at {b} do not reproduce the shared "
                 f"declared hash {shared_hash} over {shared_count} files "
                 f"(got {h}, {len(files)} files)")
        base_evidence.append(entry)

    # F09-only extra scopes (go.mod/go.sum), verified at F09's declared base.
    f09_base = declared_bases["ZSB-F09"]
    gomod = sha256_hex(blob_at(repo, f09_base, "go.mod"))
    gosum = sha256_hex(blob_at(repo, f09_base, "go.sum"))
    if gomod != f09m["go_mod_sha256"] or gosum != f09m["go_sum_sha256"]:
        fail("F09 go.mod/go.sum do not reproduce the declared hashes at its base")

    # Cross-producer entrypoint-count anchor.
    if e11m["entrypoint_counts"]["total"] != f09m["test_entrypoint_function_count"]:
        fail("E11 entrypoint_counts.total != F09 test_entrypoint_function_count")

    compat = {
        "status": "compatible",
        "declared_source_bases": dict(sorted(declared_bases.items())),
        "distinct_declared_base_commits": sorted(set(declared_bases.values())),
        "shared_scope": {
            "module_path": e11m["module_path"],
            "go_directive": e11m["go_directive"],
            "test_go_file_count": shared_count,
            "test_go_files_sha256": shared_hash,
        },
        "compatibility_rule": (
            "the two producers declare distinct source base commits; the join is "
            "permitted only because both enumerate the identical 70 tracked "
            "*_test.go inputs with identical per-file sha256 (E11 meta.input_files "
            "== F09 test_files), declare the identical aggregate scoped hash, and "
            "this tool independently recomputes that scoped hash and file set from "
            "the frozen git object store at every declared base and at the batch "
            "source base; any mismatch is a hard stop"
        ),
        "recomputed_scoped_hash_evidence": base_evidence,
        "f09_extra_scopes_verified_at_f09_base": {
            "go_mod_sha256": gomod,
            "go_sum_sha256": gosum,
        },
        "entrypoint_count_anchor": {
            "e11_entrypoint_counts_total": e11m["entrypoint_counts"]["total"],
            "f09_test_entrypoint_function_count": f09m["test_entrypoint_function_count"],
            "equal": True,
        },
        "note": (
            "the analyzed source bases are separate commits, not ancestors of the "
            "mailbox base; the mailbox base carries the frozen input artifacts "
            "themselves, whose pinned blob hashes were verified by run.sh before "
            "this join started"
        ),
    }

    # ---- Gate 3: intra-E11 reconciliation ----------------------------------
    eps = e11["entrypoints"]
    run_sites = e11["run_fuzz_sites"]
    non_testing = e11["non_testing_run_fuzz_calls"]
    unresolved = e11["unresolved_facts"]

    if len(eps) != e11m["entrypoint_counts"]["total"]:
        fail("E11 entrypoint array length != entrypoint_counts.total")
    kind_counts = {}
    for x in eps:
        kind_counts[x["kind"]] = kind_counts.get(x["kind"], 0) + 1
    expected_kinds = {k: v for k, v in e11m["entrypoint_counts"].items()
                      if k != "total"}
    derived_kinds = {k: kind_counts.get(k, 0) for k in expected_kinds}
    for k in kind_counts:
        if k not in expected_kinds:
            fail(f"E11 entrypoint has unexpected kind {k!r}")
    if dict(sorted(derived_kinds.items())) != dict(sorted(expected_kinds.items())):
        fail(f"E11 entrypoint kind counts {derived_kinds} != meta {expected_kinds}")

    ep_by_key = {}
    ep_by_id = {}
    for x in eps:
        k = (x["file"], x["name"])
        if k in ep_by_key:
            fail(f"duplicate E11 entrypoint (file, name): {k}")
        ep_by_key[k] = x
        i = f"{x['package_path']}.{x['name']}"
        if i in ep_by_id:
            fail(f"duplicate E11 entrypoint id: {i}")
        ep_by_id[i] = x

    if len(run_sites) != e11m["run_fuzz_site_count"]:
        fail("E11 run_fuzz_sites length != meta run_fuzz_site_count")
    method_counts = {}
    name_kind_counts = {}
    range_loop_count = 0
    max_depth = 0
    helper_enclosed = 0
    per_ep_run = {}      # (file, name) -> [run sites]
    for s in run_sites:
        method_counts[s["method"]] = method_counts.get(s["method"], 0) + 1
        nk = s.get("name_kind")
        name_kind_counts[nk] = name_kind_counts.get(nk, 0) + 1
        if s.get("inside_range_loop"):
            range_loop_count += 1
        max_depth = max(max_depth, s["nesting_depth"])
        ef = s["enclosing_function"]
        if ef.get("kind") != "entrypoint":
            helper_enclosed += 1
            continue  # counted; hard-gated below against meta
        ep = ep_by_key.get((ef["file"], ef["name"]))
        if ep is None:
            fail(f"E11 run site {s['file']}:{s['line']} has unresolvable enclosing "
                 f"entrypoint ({ef['file']}, {ef['name']})")
        if ep["line"] != ef["line"]:
            fail(f"E11 run site {s['file']}:{s['line']} enclosing entrypoint line "
                 f"{ef['line']} != entrypoint record line {ep['line']}")
        if s.get("entrypoint_unresolved"):
            fail(f"E11 run site {s['file']}:{s['line']} is entrypoint_unresolved "
                 f"(exact attribution impossible; stop condition)")
        ids = s.get("entrypoints", [])
        if len(ids) != 1:
            fail(f"E11 run site {s['file']}:{s['line']} has {len(ids)} reaching "
                 f"entrypoints (expected exactly 1 for an entrypoint-enclosed site)")
        if ep_by_id.get(ids[0]) is not ep:
            fail(f"E11 run site {s['file']}:{s['line']} reaching entrypoint "
                 f"{ids[0]!r} disagrees with its enclosing entrypoint "
                 f"({ep['file']}, {ep['name']})")
        ek = (ep["file"], ep["name"])
        per_ep_run.setdefault(ek, []).append(s)
    if helper_enclosed != e11m["helper_enclosed_site_count"]:
        fail(f"E11 helper-enclosed run sites {helper_enclosed} != meta "
             f"helper_enclosed_site_count {e11m['helper_enclosed_site_count']}")
    run_total = method_counts.get("Run", 0)
    fuzz_total = method_counts.get("Fuzz", 0)
    if run_total != e11m["run_site_count"] or fuzz_total != e11m["fuzz_site_count"]:
        fail("E11 Run/Fuzz site split != meta run_site_count/fuzz_site_count")
    derived_name_kinds = {k: name_kind_counts.get(k, 0)
                          for k in e11m["site_name_kind_counts"]}
    for k in name_kind_counts:
        if k not in e11m["site_name_kind_counts"]:
            fail(f"E11 run site has unexpected name_kind {k!r}")
    if dict(sorted(derived_name_kinds.items())) != \
            dict(sorted(e11m["site_name_kind_counts"].items())):
        fail("E11 run site name_kind counts != meta site_name_kind_counts")
    if range_loop_count != e11m["sites_inside_range_loop_count"]:
        fail("E11 range-loop site count != meta sites_inside_range_loop_count")
    if max_depth != e11m["max_nesting_depth"]:
        fail("E11 max nesting depth != meta max_nesting_depth")

    # Parent/child: each entrypoint's run_fuzz_site_count == recomputed children.
    for x in eps:
        k = (x["file"], x["name"])
        if x["run_fuzz_site_count"] != len(per_ep_run.get(k, [])):
            fail(f"E11 entrypoint {k} run_fuzz_site_count "
                 f"{x['run_fuzz_site_count']} != recomputed "
                 f"{len(per_ep_run.get(k, []))}")
    if sum(len(v) for v in per_ep_run.values()) != len(run_sites):
        fail("E11 per-entrypoint run site sum != run_fuzz_sites total")
    if len(non_testing) != e11m["non_testing_run_fuzz_call_count"]:
        fail("E11 non_testing_run_fuzz_calls length != meta count")
    if len(unresolved) != e11m["unresolved_fact_count"]:
        fail("E11 unresolved_facts length != meta count")

    # ---- Gate 4: intra-F09 reconciliation ----------------------------------
    sites = f09["sites"]
    enclosures = f09["enclosures"]
    test_files = f09["test_files"]
    lookalikes = f09["lookalike_declarations"]

    if len(sites) != f09m["site_count"]:
        fail("F09 sites length != meta site_count")
    cls_counts, meth_counts, form_counts, bind_counts, cb_counts = {}, {}, {}, {}, {}
    for s in sites:
        c = s["classification"]
        cls_counts[c] = cls_counts.get(c, 0) + 1
        m = s["method"]
        if m not in meth_counts:
            meth_counts[m] = {"total": 0}
        meth_counts[m]["total"] += 1
        meth_counts[m].setdefault(c, 0)
        meth_counts[m][c] += 1
        form_counts[s["site_form"]] = form_counts.get(s["site_form"], 0) + 1
        b = s["receiver_binding"]
        bind_counts[b] = bind_counts.get(b, 0) + 1
        cb = s.get("callback")
        if cb is not None:
            cb_counts[cb["shape"]] = cb_counts.get(cb["shape"], 0) + 1
    derived_cls = {c: cls_counts.get(c, 0)
                   for c in f09m["classification_counts"]}
    for c in cls_counts:
        if c not in f09m["classification_counts"]:
            fail(f"F09 site has unexpected classification {c!r}")
    if dict(sorted(derived_cls.items())) != \
            dict(sorted(f09m["classification_counts"].items())):
        fail(f"F09 classification counts {derived_cls} != meta")
    # Normalize: meta lists all five methods (and all classifications) even
    # at count 0; derived maps only contain observed entries.
    norm = lambda v: {c: v.get(c, 0) for c in
                      ("total", "resolved", "dynamic_receiver", "non_testing_lookalike")}
    derived_methods = {m: norm(meth_counts.get(m, {}))
                       for m in f09m["method_counts"]}
    for m in meth_counts:
        if m not in f09m["method_counts"]:
            fail(f"F09 site has unexpected method {m!r}")
    meta_methods = {m: norm(v) for m, v in f09m["method_counts"].items()}
    if {m: dict(sorted(v.items())) for m, v in sorted(derived_methods.items())} != \
            {m: dict(sorted(v.items())) for m, v in sorted(meta_methods.items())}:
        fail(f"F09 method counts {derived_methods} != meta {meta_methods}")
    if dict(sorted(form_counts.items())) != dict(sorted(f09m["site_form_counts"].items())):
        fail("F09 site_form counts != meta")
    if dict(sorted(bind_counts.items())) != dict(sorted(f09m["receiver_binding_counts"].items())):
        fail("F09 receiver_binding counts != meta")
    if dict(sorted(cb_counts.items())) != dict(sorted(f09m["callback_shape_counts"].items())):
        fail(f"F09 callback shape counts {cb_counts} != meta")

    enc_by_key = {}
    for x in enclosures:
        k = (x["file"], x["name"])
        if k in enc_by_key:
            fail(f"duplicate F09 enclosure (file, name): {k}")
        enc_by_key[k] = x
    if len(enclosures) != f09m["enclosure_count"]:
        fail("F09 enclosures length != meta enclosure_count")
    enc_kind_counts = {}
    for x in enclosures:
        enc_kind_counts[x["kind"]] = enc_kind_counts.get(x["kind"], 0) + 1
    if dict(sorted(enc_kind_counts.items())) != \
            dict(sorted(f09m["enclosure_kind_counts"].items())):
        fail(f"F09 enclosure kind counts {enc_kind_counts} != meta")

    # Per-enclosure and per-file count reconciliation (parent/child).
    enc_sites = {k: [] for k in enc_by_key}
    file_sites = {}
    for s in sites:
        k = (s["file"], s["enclosing_function"])
        enc = enc_by_key.get(k)
        if enc is None:
            fail(f"F09 site {s['file']}:{s['line']}:{s['column']} resolves to no "
                 f"enclosure record ({k})")
        if s["enclosing_function_kind"] != enc["kind"]:
            fail(f"F09 site {s['file']}:{s['line']} enclosing_function_kind "
                 f"{s['enclosing_function_kind']} != enclosure kind {enc['kind']}")
        enc_sites[k].append(s)
        file_sites.setdefault(s["file"], []).append(s)
    for k, x in enc_by_key.items():
        ss = enc_sites[k]
        bym = {}
        r = d = n = 0
        for s in ss:
            bym[s["method"]] = bym.get(s["method"], 0) + 1
            if s["classification"] == "resolved":
                r += 1
            elif s["classification"] == "dynamic_receiver":
                d += 1
            elif s["classification"] == "non_testing_lookalike":
                n += 1
        if len(ss) != x["site_count"] or dict(sorted(bym.items())) != \
                dict(sorted(x["by_method"].items())):
            fail(f"F09 enclosure {k} site_count/by_method != recomputed")
        if (r, d, n) != (x["resolved_count"], x["dynamic_receiver_count"],
                         x["non_testing_lookalike_count"]):
            fail(f"F09 enclosure {k} classification counts != recomputed")
    if sum(len(v) for v in enc_sites.values()) != len(sites):
        fail("F09 enclosure site sums != sites total")

    tf_by_path = {r["file"]: r for r in test_files}
    if len(tf_by_path) != len(test_files):
        fail("duplicate paths in F09 test_files")
    if len(test_files) != f09m["test_go_file_count"]:
        fail("F09 test_files length != meta test_go_file_count")
    tk_counts = {}
    for r in test_files:
        ss = file_sites.get(r["file"], [])
        bym = {}
        rr = dd = nn = 0
        for s in ss:
            bym[s["method"]] = bym.get(s["method"], 0) + 1
            if s["classification"] == "resolved":
                rr += 1
            elif s["classification"] == "dynamic_receiver":
                dd += 1
            elif s["classification"] == "non_testing_lookalike":
                nn += 1
        if len(ss) != r["site_count"] or dict(sorted(bym.items())) != \
                dict(sorted(r["by_method"].items())):
            fail(f"F09 test_file {r['file']} site_count/by_method != recomputed")
        if (rr, dd, nn) != (r["resolved_count"], r["dynamic_receiver_count"],
                            r["non_testing_lookalike_count"]):
            fail(f"F09 test_file {r['file']} classification counts != recomputed")
        for s in ss:
            if s["test_kind"] != r["test_kind"] or s["test_package"] != r["test_package"]:
                fail(f"F09 site {s['file']}:{s['line']} test_kind/test_package "
                     f"disagrees with its test_files record")
        tk_counts[r["test_kind"]] = tk_counts.get(r["test_kind"], 0) + 1
    if tk_counts.get("internal", 0) != f09m["internal_test_file_count"] or \
       tk_counts.get("external", 0) != f09m["external_test_file_count"]:
        fail("F09 internal/external test file counts != meta")
    if len(lookalikes) != f09m["lookalike_declaration_count"]:
        fail("F09 lookalike_declarations length != meta count")

    # ---- Gate 5: cross-artifact join (exact identity only) ------------------
    enc_join = {}   # enclosure key -> {"status": ..., "entrypoint": ep|None}
    join_failures = {
        "f09_test_enclosures_without_exact_e11_entrypoint": [],
        "f09_test_enclosures_with_ambiguous_e11_entrypoint": [],
        "f09_helper_enclosures_colliding_with_e11_entrypoint": [],
        "note": ("gate-enforced empty: every join is by the exact stable "
                 "identifier (file, name) + exact declared position (line, "
                 "column); any violation stops the run with no artifact"),
    }
    for k, x in sorted(enc_by_key.items()):
        ep = ep_by_key.get(k)
        if x["kind"] == "test":
            if ep is None:
                join_failures["f09_test_enclosures_without_exact_e11_entrypoint"].append(k)
                continue
            if ep["kind"] != "test" or ep["line"] != x["line"] or \
                    ep["column"] != x["column"]:
                join_failures["f09_test_enclosures_without_exact_e11_entrypoint"].append(k)
                continue
            enc_join[k] = {"status": "matched_entrypoint", "entrypoint": ep}
        else:
            if ep is not None:
                join_failures["f09_helper_enclosures_colliding_with_e11_entrypoint"].append(k)
                continue
            enc_join[k] = {"status": "helper_not_an_entrypoint", "entrypoint": None}
    for key in ("f09_test_enclosures_without_exact_e11_entrypoint",
                "f09_helper_enclosures_colliding_with_e11_entrypoint"):
        if join_failures[key]:
            fail(f"exact join impossible for enclosures {join_failures[key]} "
                 f"(no unambiguous E11 entrypoint at the identical declared "
                 f"position; stop condition)")

    matched_keys = {k for k, v in enc_join.items()
                    if v["status"] == "matched_entrypoint"}
    if len({id(v["entrypoint"]) for v in enc_join.values()
            if v["entrypoint"] is not None}) != len(matched_keys):
        fail("one E11 entrypoint matched by more than one F09 enclosure")

    # Site-level attribution and parent/child cross checks.
    sites_in_tests, sites_in_helpers = [], []
    subtest_closure_sites = []
    for s in sites:
        k = (s["file"], s["enclosing_function"])
        j = enc_join[k]
        if j["status"] == "matched_entrypoint":
            sites_in_tests.append(s)
            if s.get("subtest_closure"):
                subtest_closure_sites.append(s)
        else:
            sites_in_helpers.append(s)
    for s in subtest_closure_sites:
        ep = enc_join[(s["file"], s["enclosing_function"])]["entrypoint"]
        if ep["run_fuzz_site_count"] < 1:
            fail(f"F09 subtest-closure site {s['file']}:{s['line']} sits in "
                 f"entrypoint ({ep['file']}, {ep['name']}) which E11 records "
                 f"with run_fuzz_site_count 0 (parent/child disagreement)")
    if len(sites_in_tests) + len(sites_in_helpers) != len(sites):
        fail("site attribution does not partition the site universe")
    if sum(enc_by_key[k]["site_count"] for k in matched_keys) != len(sites_in_tests):
        fail("matched-enclosure site_count sum != sites attributed to entrypoints")

    # ---- Assemble outputs ---------------------------------------------------
    def prov_list(*pv):
        return [dict(p) for p in pv]

    def enclosure_facts(x):
        # verbatim copy of the F09 enclosure record (all producer fields)
        out = {f: x[f] for f in sorted(x)}
        if isinstance(out.get("by_method"), dict):
            out["by_method"] = dict(sorted(out["by_method"].items()))
        return out

    # tests.json: one navigation record per E11 entrypoint (all 418).
    tests_out = []
    for x in sorted(eps, key=lambda r: (r["file"], r["line"], r["column"], r["name"])):
        k = (x["file"], x["name"])
        children = sorted(per_ep_run.get(k, []), key=site_key)
        rec = {f: x[f] for f in sorted(x)}   # verbatim E11 entrypoint record
        rec.update({
            "entrypoint_id": f"{x['package_path']}.{x['name']}",
            "run_fuzz_sites": children,
            "provenance": prov_list(P_E11),
        })
        enc = enc_by_key.get(k)
        if enc is not None and enc_join[k]["status"] == "matched_entrypoint":
            ss = sorted(enc_sites[k], key=site_key)
            rec["lifecycle"] = {
                "status": "matched_enclosure",
                "enclosure": enclosure_facts(enc),
                "site_count": enc["site_count"],
                "subtest_closure_site_count": sum(
                    1 for s in ss if s.get("subtest_closure")),
                "sites": ss,
            }
            rec["provenance"] = prov_list(P_E11, P_F09)
        else:
            rec["lifecycle"] = {
                "status": "no_lifecycle_sites",
                "site_count": 0,
                "subtest_closure_site_count": 0,
                "sites": [],
                "note": ("ZSB-F09 records no lifecycle site lexically inside this "
                         "entrypoint (F09 emits enclosures only for functions "
                         "enclosing at least one site)"),
            }
        tests_out.append(rec)

    # helpers.json: F09 helper enclosures with their lifecycle sites.
    helper_keys = sorted(k for k, v in enc_join.items()
                         if v["status"] == "helper_not_an_entrypoint")
    helpers_out = []
    for k in helper_keys:
        x = enc_by_key[k]
        ss = sorted(enc_sites[k], key=site_key)
        rec = enclosure_facts(x)   # verbatim F09 enclosure record (kind=helper)
        rec.update({
            "subtest_closure_site_count": sum(1 for s in ss if s.get("subtest_closure")),
            "sites": ss,
            "entrypoint_attribution": {
                "status": "not_derivable_from_inputs",
                "reason": ("neither input publishes helper->entrypoint call-graph "
                           "edges for lifecycle sites: ZSB-F09 attributes each site "
                           "only to its enclosing top-level function, and ZSB-E11 "
                           "publishes entrypoint attribution only for t.Run/b.Run/"
                           "f.Fuzz sites (meta.helper_enclosed_site_count = 0); no "
                           "attribution is guessed"),
            },
            "provenance": prov_list(P_F09),
        })
        helpers_out.append(rec)

    # unmatched.json: explicit unmatched/unknown records (never a join failure
    # -- those hard-stop above; these are facts of the two inputs).
    ep_matched_keys = {(v["entrypoint"]["file"], v["entrypoint"]["name"])
                       for v in enc_join.values()
                       if v["status"] == "matched_entrypoint"}
    no_lifecycle = [
        {
            "file": x["file"], "name": x["name"], "kind": x["kind"],
            "line": x["line"], "column": x["column"],
            "run_fuzz_site_count": x["run_fuzz_site_count"],
            "reason": ("ZSB-F09 records no lifecycle site inside this entrypoint "
                       "(no enclosure record joins to it)"),
        }
        for x in sorted(eps, key=lambda r: (r["file"], r["line"], r["column"], r["name"]))
        if (x["file"], x["name"]) not in ep_matched_keys
    ]
    helper_unmatched = [
        {
            "file": x["file"], "name": x["name"], "line": x["line"],
            "column": x["column"], "site_count": x["site_count"],
            "by_method": dict(sorted(x["by_method"].items())),
            "reason": ("enclosing top-level function of lifecycle sites is a "
                       "helper, not a go-test entrypoint; the inputs publish no "
                       "helper->entrypoint edge, so no entrypoint join exists"),
        }
        for x in sorted((enc_by_key[k] for k in helper_keys),
                        key=lambda r: (r["file"], r["line"], r["column"], r["name"]))
    ]
    helper_sites_unmatched = [
        {
            "file": s["file"], "line": s["line"], "column": s["column"],
            "method": s["method"], "classification": s["classification"],
            "enclosing_function": s["enclosing_function"],
            "immediate_function_kind": s["immediate_function_kind"],
            "subtest_closure": s["subtest_closure"],
            "reason": ("lifecycle site inside a helper enclosure: attributed to "
                       "the helper exactly (helpers.json), never guessed to an "
                       "entrypoint"),
        }
        for s in sorted(sites_in_helpers, key=site_key)
    ]
    dyn_sites = [
        {
            **{f: s[f] for f in sorted(s)},
            "reason": ("dynamic_receiver: the selection resolves to a "
                       "non-testing interface; the runtime target is unknown and "
                       "never guessed (classification preserved verbatim)"),
        }
        for s in sorted(sites, key=site_key)
        if s["classification"] == "dynamic_receiver"
    ]
    dyn_run_names = [
        {
            "file": s["file"], "line": s["line"], "column": s["column"],
            "method": s["method"], "name_kind": s["name_kind"],
            "name_expr": s["name_expr"],
            "entrypoint_id": s["entrypoints"][0],
            "reason": ("dynamic subtest name: recorded as the verbatim source "
                       "expression, never guessed (classification preserved)"),
        }
        for s in sorted(run_sites, key=site_key)
        if s["name_kind"] == "dynamic"
    ]
    unmatched = {
        "join_failures": join_failures,
        "e11_entrypoints_without_lifecycle_enclosure": no_lifecycle,
        "f09_helper_enclosures_without_entrypoint_attribution": helper_unmatched,
        "f09_sites_without_entrypoint_attribution": helper_sites_unmatched,
        "unknown_runtime_facts": {
            "f09_dynamic_receiver_sites": dyn_sites,
            "e11_dynamic_name_run_sites": dyn_run_names,
        },
        "preserved_not_joined": {
            "e11_non_testing_run_fuzz_calls": [
                {**r, "note": ("selector call named Run/Fuzz whose receiver is "
                               "not a testing pointer type; never a subtest")}
                for r in sorted(non_testing, key=site_key)],
            "e11_unresolved_facts": list(unresolved),
            "f09_lookalike_declarations": [
                {**r, "note": ("test-local declaration of one of the five "
                               "lifecycle method names; not a lifecycle site")}
                for r in sorted(lookalikes,
                                key=lambda r: (r["file"], r["line"], r["column"], r["name"]))],
        },
    }

    # ---- Counts ------------------------------------------------------------
    matched_ep_keys = sorted(ep_matched_keys)
    counts = {
        "e11_entrypoints": len(eps),
        "e11_entrypoint_kind_counts": dict(sorted(derived_kinds.items())),
        "e11_run_fuzz_sites": len(run_sites),
        "e11_run_sites": run_total,
        "e11_fuzz_sites": fuzz_total,
        "e11_run_site_name_kind_counts": dict(sorted(derived_name_kinds.items())),
        "e11_non_testing_run_fuzz_calls": len(non_testing),
        "e11_unresolved_facts": len(unresolved),
        "e11_entrypoints_with_run_fuzz_sites": len(per_ep_run),
        "f09_sites": len(sites),
        "f09_classification_counts": dict(sorted(derived_cls.items())),
        "f09_method_counts": {m: dict(sorted(v.items()))
                              for m, v in sorted(derived_methods.items())},
        "f09_enclosures": len(enclosures),
        "f09_enclosure_kind_counts": dict(sorted(enc_kind_counts.items())),
        "f09_test_files": len(test_files),
        "f09_lookalike_declarations": len(lookalikes),
        "join": {
            "test_enclosures_matched_to_entrypoints_exactly": len(matched_keys),
            "helper_enclosures_not_entrypoints": len(helper_keys),
            "sites_attributed_to_entrypoints": len(sites_in_tests),
            "sites_attributed_to_helpers_only": len(sites_in_helpers),
            "subtest_closure_lifecycle_sites": len(subtest_closure_sites),
            "entrypoints_holding_subtest_closure_lifecycle_sites": len({
                (enc_join[(s["file"], s["enclosing_function"])]["entrypoint"]["file"],
                 enc_join[(s["file"], s["enclosing_function"])]["entrypoint"]["name"])
                for s in subtest_closure_sites}),
            "entrypoints_with_lifecycle_enclosure": len(matched_ep_keys),
            "entrypoints_without_lifecycle_enclosure": len(no_lifecycle),
            "entrypoints_with_both_run_fuzz_and_lifecycle": len(
                {k for k in matched_keys
                 if enc_join[k]["entrypoint"]["run_fuzz_site_count"] > 0}),
        },
        "unmatched": {
            "e11_entrypoints_without_lifecycle_enclosure": len(no_lifecycle),
            "f09_helper_enclosures_without_entrypoint_attribution": len(helper_unmatched),
            "f09_sites_without_entrypoint_attribution": len(helper_sites_unmatched),
            "f09_dynamic_receiver_sites": len(dyn_sites),
            "e11_dynamic_name_run_sites": len(dyn_run_names),
            "e11_non_testing_run_fuzz_calls": len(non_testing),
            "f09_lookalike_declarations": len(lookalikes),
            "join_failures": 0,
        },
    }

    meta = {
        "task_id": "ZSB-G04",
        "generator": "zcode_docs/tools/ZSB-G04",
        "runtime": "python3 stdlib only (pure join; no Go compilation)",
        "source_base_commit": BATCH_SOURCE_BASE,
        "source_base_commit_role": "declared source base of this batch (Issue #508)",
        "mailbox_base_commit": MAILBOX_BASE,
        "inputs": [provenance[p] for p, _, _ in INPUT_PINS],
        "source_base_compatibility": compat,
        "join_model": {
            "entrypoint_identity": (
                "an E11 entrypoint is identified by (file, name) with its exact "
                "declared position (line, column) and its id "
                "'package_path.name'; a F09 test enclosure joins ONLY on the "
                "full exact tuple (file, name, line, column, kind=test)"),
            "lifecycle_site_attribution": (
                "each F09 site carries (file, enclosing_function) and resolves "
                "to exactly one F09 enclosure; a matched test enclosure "
                "attributes its sites to the exactly-matched E11 entrypoint; "
                "helper enclosures keep their sites attributed to the helper "
                "only (the inputs publish no helper->entrypoint edge for "
                "lifecycle sites, so no attribution is guessed)"),
            "subtest_facts": (
                "E11 typed t.Run/b.Run/f.Fuzz sites (run_fuzz_sites) are "
                "preserved verbatim per entrypoint; F09 subtest_closure facts "
                "are preserved verbatim per site; the two are cross-checked "
                "(every subtest-closure lifecycle site sits in an entrypoint "
                "E11 records with run_fuzz_site_count >= 1) but never joined "
                "position-by-position (the producers record different "
                "positions: the Run call vs the lifecycle call inside it)"),
            "unmatched_rule": (
                "any record without an exact identity match stays in "
                "unmatched.json; never joined by name or similarity"),
            "classifications": (
                "producer classifications (test/example/benchmark/fuzz, "
                "helper, subtest run/fuzz sites, resolved/dynamic_receiver/"
                "non_testing_lookalike) are preserved verbatim; this join adds "
                "no reclassification"),
        },
        "determinism": (
            "stable JSON: all object keys sorted, lists sorted by stable "
            "record keys (file/line/column/... then name or method), indent 2, "
            "trailing newline; no timestamps, host paths or environment order"),
        "scope_note": (
            "navigation facts only; this bundle adds no coverage, isolation, "
            "quality, leak, dead-code or completion conclusion"),
    }

    summary = {
        "meta": meta,
        "counts": counts,
        "reconciliation": {
            "e11_intra": {
                "entrypoints_len_equals_meta_total": True,
                "entrypoint_kind_counts_equal_meta": True,
                "unique_entrypoint_keys_and_ids": True,
                "run_fuzz_sites_len_equals_meta": True,
                "run_fuzz_split_equals_meta": True,
                "name_kind_counts_equal_meta": True,
                "range_loop_and_nesting_equal_meta": True,
                "helper_enclosed_sites_equal_meta": True,
                "every_run_site_resolves_to_exactly_one_entrypoint": True,
                "every_run_site_reaching_entrypoints_attribute_agrees": True,
                "per_entrypoint_run_fuzz_site_counts_agree": {
                    "entrypoints_checked": len(eps),
                    "children_total": len(run_sites),
                },
                "non_testing_and_unresolved_counts_equal_meta": True,
            },
            "f09_intra": {
                "sites_len_equals_meta": True,
                "classification_counts_equal_meta": True,
                "method_counts_equal_meta": True,
                "site_form_counts_equal_meta": True,
                "receiver_binding_counts_equal_meta": True,
                "callback_shape_counts_equal_meta": True,
                "enclosures_len_equals_meta": True,
                "enclosure_kind_counts_equal_meta": True,
                "unique_enclosure_keys": True,
                "every_site_resolves_to_exactly_one_enclosure": True,
                "site_enclosing_function_kind_agrees_with_enclosure": True,
                "per_enclosure_site_and_classification_counts_agree": {
                    "enclosures_checked": len(enclosures), "sites_total": len(sites)},
                "per_test_file_counts_agree": {
                    "files_checked": len(test_files), "sites_total": len(sites)},
                "internal_external_file_counts_equal_meta": True,
                "lookalike_declaration_count_equals_meta": True,
            },
            "cross": {
                "shared_test_scope": {
                    "test_go_file_count": shared_count,
                    "test_go_files_sha256": shared_hash,
                    "per_file_lists_identical": True,
                    "recomputed_at_bases": [e["commit"] for e in base_evidence],
                    "all_reproduced": True,
                },
                "entrypoint_count_anchor": {
                    "e11_total": e11m["entrypoint_counts"]["total"],
                    "f09_test_entrypoint_function_count":
                        f09m["test_entrypoint_function_count"],
                    "equal": True,
                },
                "test_enclosure_to_entrypoint_join": {
                    "join_key": "(file, name, line, column) with kind=test on both sides",
                    "matched": len(matched_keys),
                    "without_exact_match": 0,
                    "ambiguous": 0,
                    "helper_collisions": 0,
                },
                "site_attribution_partition": {
                    "sites_total": len(sites),
                    "to_entrypoints": len(sites_in_tests),
                    "to_helpers_only": len(sites_in_helpers),
                    "sum_equals_total": True,
                },
                "parent_child_counts": {
                    "e11_run_children_total": len(run_sites),
                    "e11_entrypoints_with_run_children": len(per_ep_run),
                    "f09_site_children_total": len(sites),
                    "f09_enclosures_with_sites": len(enclosures),
                    "matched_enclosure_site_sum": len(sites_in_tests),
                    "helper_enclosure_site_sum": len(sites_in_helpers),
                    "subtest_closure_sites_all_in_run_bearing_entrypoints": True,
                },
            },
        },
        "unmatched_counts": counts["unmatched"],
        "e11_meta_anchors_preserved": {
            "top_level_function_count": e11m["top_level_function_count"],
            "helper_function_count": e11m["helper_function_count"],
            "note": ("E11 counts 351 helper functions but publishes no helper "
                     "list; F09 enumerates only the helpers enclosing lifecycle "
                     "sites; both facts are preserved without reconciliation "
                     "beyond the shared input scope"),
        },
    }

    tests_doc = {"meta": meta, "tests": tests_out}
    helpers_doc = {
        "meta": meta,
        "helper_model": {
            "e11_helper_function_count": e11m["helper_function_count"],
            "e11_top_level_function_count": e11m["top_level_function_count"],
            "f09_lifecycle_bearing_helper_count": len(helper_keys),
            "note": ("F09 emits an enclosure record only for top-level functions "
                     "enclosing at least one lifecycle site; helpers without "
                     "lifecycle sites are counted by E11 but enumerated by "
                     "neither producer, so they appear here only as the count "
                     "anchor above"),
        },
        "helpers": helpers_out,
    }
    unmatched_doc = {"meta": meta, "counts": counts["unmatched"], "unmatched": unmatched}

    # ---- Emit (only after every gate passed) -------------------------------
    import os
    os.makedirs(out_dir, exist_ok=True)
    for name, doc in (("tests.json", tests_doc), ("helpers.json", helpers_doc),
                      ("unmatched.json", unmatched_doc), ("summary.json", summary)):
        text = json.dumps(doc, sort_keys=True, indent=2, ensure_ascii=True) + "\n"
        with open(f"{out_dir}/{name}", "w", encoding="utf-8", newline="\n") as f:
            f.write(text)
    print(f"zsb-g04: wrote tests.json ({len(tests_out)} entrypoints), "
          f"helpers.json ({len(helpers_out)} helpers), unmatched.json, "
          f"summary.json (all gates passed)")


if __name__ == "__main__":
    main()
