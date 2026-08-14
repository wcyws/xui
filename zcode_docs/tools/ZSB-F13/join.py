#!/usr/bin/env python3
"""ZSB-F13: Go callable navigation bundle (pure deterministic join).

Joins three accepted frozen artifacts into one navigation bundle keyed by
canonical production callable:

  * ZSB-E01 call graph      (declarations/callers/callees/unresolved-dynamic)
  * ZSB-C01 production reference sites
  * ZSB-E03 test reference sites

Pure join only: no Go compilation, no source re-analysis, no name-only
matching (keys join by exact canonical identity), no correctness or
completion conclusion. Every joined fact carries its producer artifact
path, SHA-256 and declared source base. Unmatched keys stay explicit.

All gates run BEFORE any output byte is written; on any failure the tool
exits nonzero and writes nothing.
"""

import hashlib
import json
import re
import subprocess
import sys

# --------------------------------------------------------------------------
# Frozen pins (mailbox base commit + the six accepted input artifacts).
# --------------------------------------------------------------------------

MAILBOX_BASE = "3ec596f13d83687e4157691b767dabb9d5fd3dee"
BATCH_SOURCE_BASE = "147231777d3e84e2519df8f27f4166bd506cc8be"  # declared source base of this batch

INPUT_PINS = [
    ("zcode_docs/artifacts/ZSB-E01/caller_to_callee.json",
     "85c614f0c1100d2de5f2f9c4cd370494aaac419c87b0c52f5b834d9ac9c88cad", "ZSB-E01"),
    ("zcode_docs/artifacts/ZSB-E01/callee_to_caller.json",
     "c474a68be37700708844eee9b288f64c02fc62976b15a20d36bac5b7547feb49", "ZSB-E01"),
    ("zcode_docs/artifacts/ZSB-E01/summary.json",
     "16e2f2f7459ef83454fb4527303124cb672b40d9e871aa32b8bd195cf317193d", "ZSB-E01"),
    ("zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json",
     "0616b555116b0cb5fb2d87f8c0cccb6302c2ff88e86a71c28c4d7792d210a5a5", "ZSB-E01"),
    ("zcode_docs/artifacts/ZSB-E03/test_references.json",
     "efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b", "ZSB-E03"),
    ("zcode_docs/artifacts/ZSB-C01/references.json",
     "58d3b3f554c32440e2a9de8857d08ff2c05e26450a2e43c9be0f076f616b7162", "ZSB-C01"),
]

GENERATED_RE = re.compile(r"^// Code generated .* DO NOT EDIT\.$")


def fail(msg):
    print(f"zsb-f13: GATE FAIL: {msg}", file=sys.stderr)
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
        fail(f"input blob missing at {commit}: {path}")
    return p.stdout


def go_files_at(repo, commit):
    out = git(repo, "ls-tree", "-r", "--name-only", commit)
    files = [ln.strip() for ln in out.split("\n") if ln.strip().endswith(".go")]
    return sorted(files)


def is_generated(content: bytes) -> bool:
    for raw in content.split(b"\n"):
        line = raw.decode("utf-8", "replace").strip()
        if line == "":
            continue
        if line.startswith("package "):
            return False
        if GENERATED_RE.match(line):
            return True
    return False


def scoped_hash(repo, commit, files):
    """sha256 over 'relpath\\n<content-sha256>\\n' records (files pre-sorted)."""
    buf = []
    for p in files:
        buf.append(p + "\n" + sha256_hex(blob_at(repo, commit, p)) + "\n")
    return sha256_hex("".join(buf).encode("utf-8")), len(files)


# --------------------------------------------------------------------------
# Canonical identity.
# --------------------------------------------------------------------------

def ckey(d):
    return (d["package_path"], d["receiver"], d["name"], d["kind"])


def cid(k):
    # canonical dossier id "package_path:receiver:name:kind" (Go identifiers
    # and import paths contain no ':', so the 4 segments are unambiguous)
    pkg, recv, name, kind = k
    return f"{pkg}:{recv}:{name}:{kind}"


def site_sort_key(s):
    return (s.get("file", ""), s.get("line", 0), s.get("column", 0),
            json.dumps(s, sort_keys=True))


def main():
    if len(sys.argv) != 5:
        print("usage: join.py <repo> <mailbox-commit> <input-dir> <out-dir>", file=sys.stderr)
        sys.exit(2)
    repo, mailbox, input_dir, out_dir = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
    if mailbox != MAILBOX_BASE:
        fail(f"mailbox commit {mailbox} != frozen pin {MAILBOX_BASE}")

    # ---- Gate 1: parse the six inputs, verify pinned hashes ----------------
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
        declared_base = inputs[path].get("provenance", {}).get("source_base_commit") \
            or inputs[path].get("meta", {}).get("source_base_commit")
        if not declared_base:
            fail(f"input {path} declares no source_base_commit")
        provenance[path] = {
            "artifact_path": path,
            "artifact_sha256": pin_hash,
            "producer_task_id": task,
            "source_base_commit": declared_base,
        }

    P_C2C = provenance["zcode_docs/artifacts/ZSB-E01/caller_to_callee.json"]
    P_CTC = provenance["zcode_docs/artifacts/ZSB-E01/callee_to_caller.json"]
    P_SUM = provenance["zcode_docs/artifacts/ZSB-E01/summary.json"]
    P_UD = provenance["zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json"]
    P_E03 = provenance["zcode_docs/artifacts/ZSB-E03/test_references.json"]
    P_C01 = provenance["zcode_docs/artifacts/ZSB-C01/references.json"]

    e01_sum = inputs["zcode_docs/artifacts/ZSB-E01/summary.json"]
    e01_c2c = inputs["zcode_docs/artifacts/ZSB-E01/caller_to_callee.json"]
    e01_ctc = inputs["zcode_docs/artifacts/ZSB-E01/callee_to_caller.json"]
    e01_ud = inputs["zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json"]
    e03 = inputs["zcode_docs/artifacts/ZSB-E03/test_references.json"]
    c01 = inputs["zcode_docs/artifacts/ZSB-C01/references.json"]

    # E01 side files must reference the same provenance as their summary.
    for art, pv in ((e01_c2c, P_C2C), (e01_ctc, P_CTC), (e01_ud, P_UD)):
        if art.get("provenance", {}).get("source_base_commit") != P_SUM["source_base_commit"]:
            fail("E01 side artifact source_base_commit disagrees with summary.json")

    e01m, e03m, c01m = e01_sum["meta"], e03["meta"], c01["meta"]
    e01_counts = e01_sum["counts"]

    # ---- Gate 2: cross-producer meta compatibility -------------------------
    shared_fields = ["module_path", "go_directive", "prod_go_file_count",
                     "prod_go_files_sha256", "package_count"]
    for f in shared_fields:
        vals = {e01m[f], e03m[f], c01m[f]}
        if len(vals) != 1:
            fail(f"producers disagree on {f}: {sorted(vals)}")
    if e01m["packages"] != e03m["packages"] or e01m["packages"] != c01m["packages"]:
        fail("producers disagree on the package list")
    shared_prod_hash = e01m["prod_go_files_sha256"]

    declared_bases = {
        "ZSB-E01": P_SUM["source_base_commit"],
        "ZSB-E03": P_E03["source_base_commit"],
        "ZSB-C01": P_C01["source_base_commit"],
    }
    if declared_bases["ZSB-E01"] != declared_bases["ZSB-E03"]:
        fail("E01 and E03 declare different source base commits")

    # Recompute the scoped production-Go hash at every declared base and at
    # the batch source base; all must reproduce the shared declared hash.
    base_evidence = []
    bases = sorted(set(declared_bases.values()) | {BATCH_SOURCE_BASE})
    for b in bases:
        if not commit_exists(repo, b):
            fail(f"declared source base {b} is not present in the repo object store")
        gof = go_files_at(repo, b)
        prod = [p for p in gof if not p.endswith("_test.go")
                and not p.startswith("vendor/") and not p.startswith("zcode_docs/")
                and not is_generated(blob_at(repo, b, p))]
        prod = sorted(prod)
        h, n = scoped_hash(repo, b, prod)
        tasks = sorted(t for t, bb in declared_bases.items() if bb == b)
        entry = {
            "commit": b,
            "producer_tasks_declaring_it": tasks or ["(batch declared source base)"],
            "recomputed_prod_go_file_count": n,
            "recomputed_prod_go_files_sha256": h,
            "matches_shared_declared_hash": h == shared_prod_hash and n == e01m["prod_go_file_count"],
        }
        if not entry["matches_shared_declared_hash"]:
            fail(f"scoped production Go inputs at {b} do not reproduce the shared "
                 f"declared hash {shared_prod_hash} (got {h}, {n} files)")
        base_evidence.append(entry)

    # E03-only scopes (test files, go.mod, go.sum), verified at E03's base.
    e03_base = declared_bases["ZSB-E03"]
    gof = go_files_at(repo, e03_base)
    tests = sorted(p for p in gof if p.endswith("_test.go")
                   and not p.startswith("vendor/") and not p.startswith("zcode_docs/")
                   and not is_generated(blob_at(repo, e03_base, p)))
    th, tn = scoped_hash(repo, e03_base, tests)
    if th != e03m["test_go_files_sha256"] or tn != e03m["test_go_file_count"]:
        fail("E03 scoped test-file inputs do not reproduce the declared hash/count")
    gomod = sha256_hex(blob_at(repo, e03_base, "go.mod"))
    gosum = sha256_hex(blob_at(repo, e03_base, "go.sum"))
    if gomod != e03m["go_mod_sha256"] or gosum != e03m["go_sum_sha256"]:
        fail("E03 go.mod/go.sum do not reproduce the declared hashes")

    compat = {
        "status": "compatible",
        "declared_source_bases": {t: c for t, c in sorted(declared_bases.items())},
        "distinct_declared_base_commits": sorted(set(declared_bases.values())),
        "shared_scope": {
            "module_path": e01m["module_path"],
            "go_directive": e01m["go_directive"],
            "prod_go_file_count": e01m["prod_go_file_count"],
            "prod_go_files_sha256": shared_prod_hash,
            "package_count": e01m["package_count"],
        },
        "compatibility_rule": (
            "the three producers declare two distinct source base commits "
            "(ZSB-E01/ZSB-E03 vs ZSB-C01); the join is permitted only because the "
            "scoped production Go input hash declared by all three (and the "
            "package set, module path and go directive) is identical, and this "
            "tool independently recomputes that scoped hash from the frozen git "
            "object store at every declared base and at the batch source base; "
            "any mismatch is a hard stop"
        ),
        "recomputed_scoped_hash_evidence": base_evidence,
        "e03_extra_scopes_verified_at_e03_base": {
            "test_go_file_count": tn,
            "test_go_files_sha256": th,
            "go_mod_sha256": gomod,
            "go_sum_sha256": gosum,
        },
        "note": (
            "the analyzed source bases are separate commits, not ancestors of the "
            "mailbox base; the mailbox base carries the frozen input artifacts "
            "themselves, whose pinned blob hashes were verified by run.sh before "
            "this join started"
        ),
    }

    # ---- Gate 3: universe construction (exact canonical identity) ----------
    def load_decls(art, field_pkg="package_path"):
        return art["declarations"]

    c01_decls = c01["declarations"]
    e03_decls = e03["declarations"]

    def callable_subset(decls):
        out = {}
        dups = set()
        for d in decls:
            if d["kind"] not in ("func", "method"):
                continue
            k = ckey(d)
            if k in out:
                dups.add(k)
            out[k] = d
        return out, dups

    c01_call, c01_dups = callable_subset(c01_decls)
    e03_call, e03_dups = callable_subset(e03_decls)
    if c01_dups or e03_dups:
        fail(f"duplicate func/method canonical keys (exact identity impossible): "
             f"C01={sorted(map(str, c01_dups))} E03={sorted(map(str, e03_dups))}")
    if set(c01_call) != set(e03_call):
        fail("C01 and E03 func/method declaration key sets differ")
    universe = set(c01_call)
    if len(universe) != e01_counts["declaration_count"]:
        fail(f"universe size {len(universe)} != E01 declaration_count "
             f"{e01m['counts']['declaration_count']}")

    # Declaration positions must agree across all three producers.
    def pos_c(d):
        return (d["declaration_file"], d["declaration_line"], d["declaration_column"])

    for k, d in e03_call.items():
        if pos_c(d) != pos_c(c01_call[k]):
            fail(f"C01/E03 declaration position mismatch for {k}")

    callers = e01_c2c["callers"]
    callees = e01_ctc["callees"]
    ud_items = e01_ud["items"]
    if len(callers) != e01_counts["caller_count"]:
        fail("caller_to_callee entry count != summary caller_count")
    if len(callees) != e01_counts["callee_count"]:
        fail("callee_to_caller entry count != summary callee_count")

    init_keys = set()
    e01_positions = {}     # key -> {file,line,column}
    e01_observed_in = {}   # key -> [file names]

    def observe(d, src):
        k = ckey(d)
        if k[3] == "init":
            if k[2] != "<package-init>":
                fail(f"unexpected synthetic caller {k}")
            init_keys.add(k)
            return
        if k not in universe:
            fail(f"E01 {src} references non-callable key {k} (not in C01/E03 func/method set)")
        pos = (d["file"], d["line"], d["column"])
        prev = e01_positions.get(k)
        if prev is not None and prev != pos:
            fail(f"E01 internal declaration-position mismatch for {k}")
        if pos != pos_c(c01_call[k]):
            fail(f"E01 vs C01/E03 declaration position mismatch for {k} (from {src})")
        e01_positions[k] = pos
        e01_observed_in.setdefault(k, [])
        if src not in e01_observed_in[k]:
            e01_observed_in[k].append(src)

    fwd_edges = {}
    for e in callers:
        observe(e["caller"], "caller_to_callee.json")
        if e["outgoing_count"] != sum(c["site_count"] for c in e["callees"]):
            fail(f"outgoing_count != site sum for caller {ckey(e['caller'])}")
        for c in e["callees"]:
            observe(c["callee"], "callee_to_caller.json")
            k = (ckey(e["caller"]), ckey(c["callee"]))
            fwd_edges[k] = {"kind": c["kind"], "site_count": c["site_count"],
                            "sites": sorted(c["sites"], key=site_sort_key)}

    rev_edges = {}
    for e in callees:
        observe(e["callee"], "callee_to_caller.json")
        if e["incoming_count"] != sum(c["site_count"] for c in e["callers"]):
            fail(f"incoming_count != site sum for callee {ckey(e['callee'])}")
        for c in e["callers"]:
            observe(c["caller"], "caller_to_callee.json")
            k = (ckey(c["caller"]), ckey(e["callee"]))
            rev_edges[k] = {"kind": e["kind"], "site_count": c["site_count"],
                            "sites": sorted(c["sites"], key=site_sort_key)}

    if fwd_edges != rev_edges:
        fail("forward (caller_to_callee) and reverse (callee_to_caller) edges disagree")
    edge_total_sites = sum(v["site_count"] for v in fwd_edges.values())
    if edge_total_sites != e01_counts["resolved_call_site_count"]:
        fail("joined site total != summary resolved_call_site_count")
    if len(fwd_edges) != e01_counts["resolved_distinct_edge_count"]:
        fail("joined distinct edge count != summary resolved_distinct_edge_count")
    kind_site_counts = {}
    for v in fwd_edges.values():
        kind_site_counts[v["kind"]] = kind_site_counts.get(v["kind"], 0) + v["site_count"]
    if kind_site_counts != e01_counts["resolved_kind_counts"]:
        fail(f"edge kind site counts {kind_site_counts} != summary {e01m['counts']['resolved_kind_counts']}")

    # Unresolved/dynamic reconciliation.
    if len(ud_items) != e01_ud["unresolved_count"]:
        fail("unresolved item count mismatch inside unresolved_dynamic.json")
    if len(ud_items) != e01_counts["unresolved_dynamic_count"]:
        fail("unresolved item count != summary unresolved_dynamic_count")
    ud_by_caller = {}
    ud_cat_counts = {}
    for it in ud_items:
        k = ckey(it["caller"])
        observe(it["caller"], "unresolved_dynamic.json")
        ud_by_caller.setdefault(k, []).append(
            {"site": {f: it["site"][f] for f in sorted(it["site"])},
             # preserve every producer classification field verbatim
             # (fun_text always; callee_pkg present for external and most
             # interface_dispatch items, absent for builtin/func_value)
             **{f: it[f] for f in sorted(it) if f not in ("site", "caller")}})
        ud_cat_counts[it["category"]] = ud_cat_counts.get(it["category"], 0) + 1
    ud_expected = {k: v for k, v in e01_counts["unresolved_category_counts"].items() if v}
    if ud_cat_counts != ud_expected:
        fail(f"unresolved category counts {ud_cat_counts} != summary {ud_expected}")
    for lst in ud_by_caller.values():
        lst.sort(key=lambda r: site_sort_key(r["site"]))

    # C01 / E03 count reconciliation.
    c01_sites_total = sum(len(d["reference_sites"]) for d in c01_decls)
    if c01_sites_total != c01m["reference_site_count"]:
        fail("C01 reference site total != meta reference_site_count")
    if len(c01_decls) != c01m["declaration_count"]:
        fail("C01 declaration count != meta declaration_count")
    e03_sites_total = sum(len(d["references"]) for d in e03_decls)
    if e03_sites_total != e03m["test_reference_count"]:
        fail("E03 test reference total != meta test_reference_count")
    if len(e03_decls) != e03m["declaration_count"]:
        fail("E03 declaration count != meta declaration_count")
    tk_split = {}
    for d in e03_decls:
        for r in d["references"]:
            tk_split[r["test_kind"]] = tk_split.get(r["test_kind"], 0) + 1
    if tk_split.get("internal", 0) != e03m["internal_test_reference_count"] or \
       tk_split.get("external", 0) != e03m["external_test_reference_count"]:
        fail("E03 internal/external split != meta")
    tf = e03["test_files"]
    if sum(f["production_reference_count"] for f in tf) != e03m["test_reference_count"]:
        fail("E03 test_files production_reference_count sum != meta total")
    if sum(f["unresolved_use_count"] for f in tf) != e03m["unresolved_use_count"]:
        fail("E03 test_files unresolved_use_count sum != meta total")
    tfk = {}
    for f in tf:
        tfk[f["test_kind"]] = tfk.get(f["test_kind"], 0) + 1
    if tfk.get("internal", 0) != e03m["internal_test_file_count"] or \
       tfk.get("external", 0) != e03m["external_test_file_count"]:
        fail("E03 test file kind counts != meta")
    if len(tf) != e03m["test_go_file_count"]:
        fail("E03 test_files length != meta test_go_file_count")

    unmatched = {
        "e01_caller_entries_without_callable_dossier": [],
        "e01_callee_entries_without_callable_dossier": [],
        "e01_unresolved_items_without_attribution": [],
        "c01_func_method_keys_not_in_universe": [],
        "e03_func_method_keys_not_in_universe": [],
        "c01_non_callable_records": [],
        "e03_non_callable_records": [],
        "note": ("gate-enforced empty for func/method keys: every func/method key "
                 "of every producer joins by exact canonical identity; non-callable "
                 "C01/E03 records are preserved in full (not joined) in "
                 "callables.json#non_callable_declarations"),
    }
    if set(c01_call) - universe or set(e03_call) - universe:
        fail("unreachable: universe is the func/method key set")

    # ---- Assemble dossiers -------------------------------------------------
    def prov_list(*pv):
        return [dict(p) for p in pv]

    def decl_block(k):
        d = c01_call[k]
        block = {
            "package_path": k[0], "receiver": k[1], "name": k[2], "kind": k[3],
            "file": d["declaration_file"], "line": d["declaration_line"],
            "column": d["declaration_column"],
            "e01_observed": k in e01_positions,
        }
        if k in e01_positions:
            block["e01_observed_in"] = sorted(e01_observed_in[k])
            src_map = {"caller_to_callee.json": P_C2C,
                       "callee_to_caller.json": P_CTC,
                       "unresolved_dynamic.json": P_UD}
            srcs = [src_map[n] for n in sorted(e01_observed_in[k])]
            block["provenance"] = prov_list(P_SUM, *srcs)
        else:
            block["e01_declaration_unobserved_note"] = (
                "declared production callable per ZSB-E01 declaration_count "
                "reconciliation, but absent from every ZSB-E01 per-site artifact "
                "(no resolved in/out edges and no unresolved call attributed); "
                "declaration position carried from the joined C01/E03 records, "
                "whose positions agree with ZSB-E01 everywhere ZSB-E01 observes")
            block["provenance"] = prov_list(P_SUM, P_C01, P_E03)
        return block

    def caller_ref(c):
        k = ckey(c["caller"])
        return {
            "caller": cid(k),
            "package_path": k[0], "receiver": k[1], "name": k[2], "kind": k[3],
            "file": c["caller"]["file"], "line": c["caller"]["line"],
            "column": c["caller"]["column"],
            "site_count": c["site_count"],
            "sites": sorted(c["sites"], key=site_sort_key),
        }

    def callee_ref(c):
        k = ckey(c["callee"])
        return {
            "callee": cid(k),
            "package_path": k[0], "receiver": k[1], "name": k[2], "kind": k[3],
            "file": c["callee"]["file"], "line": c["callee"]["line"],
            "column": c["callee"]["column"],
            "edge_kind": c["kind"],
            "site_count": c["site_count"],
            "sites": sorted(c["sites"], key=site_sort_key),
        }

    c2c_by_key = {ckey(e["caller"]): e for e in callers}
    ctc_by_key = {ckey(e["callee"]): e for e in callees}

    def callers_block(k):
        e = ctc_by_key.get(k)
        if e is None:
            return {"caller_count": 0, "site_count": 0, "callers": [],
                    "absent_from": "ZSB-E01/callee_to_caller.json (zero resolved incoming edges)",
                    "provenance": prov_list(P_CTC)}
        cs = sorted((caller_ref(c) for c in e["callers"]), key=lambda r: r["caller"])
        return {"caller_count": len(cs),
                "site_count": e["incoming_count"],
                "callers": cs, "provenance": prov_list(P_CTC)}

    def callees_block(k):
        e = c2c_by_key.get(k)
        if e is None:
            return {"distinct_callee_count": 0, "site_count": 0, "callees": [],
                    "absent_from": "ZSB-E01/caller_to_callee.json (zero resolved outgoing edges)",
                    "provenance": prov_list(P_C2C)}
        cs = sorted((callee_ref(c) for c in e["callees"]), key=lambda r: r["callee"])
        return {"distinct_callee_count": len(cs),
                "site_count": e["outgoing_count"],
                "callees": cs, "provenance": prov_list(P_C2C)}

    def unresolved_block(k, items):
        cats = {}
        for r in items:
            cats[r["category"]] = cats.get(r["category"], 0) + 1
        return {"count": len(items),
                "category_counts": dict(sorted(cats.items())),
                "calls": items, "provenance": prov_list(P_UD)}

    def prod_ref_block(d):
        sites = sorted(d["reference_sites"], key=site_sort_key)
        how = {}
        for s in sites:
            how[s["how"]] = how.get(s["how"], 0) + 1
        return {"count": d["reference_count"],
                "how_counts": dict(sorted(how.items())),
                "sites": sites, "provenance": prov_list(P_C01)}

    def test_ref_block(d):
        sites = sorted(d["references"], key=site_sort_key)
        role, tk = {}, {}
        for s in sites:
            role[s["role"]] = role.get(s["role"], 0) + 1
            tk[s["test_kind"]] = tk.get(s["test_kind"], 0) + 1
        return {"count": d["test_reference_count"],
                "role_counts": dict(sorted(role.items())),
                "test_kind_counts": dict(sorted(tk.items())),
                "sites": sites, "provenance": prov_list(P_E03)}

    callables = {}
    zero_zero = 0
    for k in sorted(universe):
        prod = prod_ref_block(c01_call[k])
        test = test_ref_block(e03_call[k])
        ud_items_k = ud_by_caller.get(k, [])
        has_activity = (k in ctc_by_key or k in c2c_by_key or ud_items_k
                        or prod["count"] or test["count"])
        if not has_activity:
            zero_zero += 1
        callables[cid(k)] = {
            "canonical": {"package_path": k[0], "receiver": k[1],
                          "name": k[2], "kind": k[3]},
            "declaration": decl_block(k),
            "callers": callers_block(k),
            "callees": callees_block(k),
            "unresolved_calls": unresolved_block(k, ud_items_k),
            "production_references": prod,
            "test_references": test,
        }

    # Synthetic <package-init> callers (not production callables).
    init_section = {}
    for k in sorted(init_keys):
        entry = {
            "package_path": k[0], "receiver": "", "name": "<package-init>",
            "kind": "init", "synthetic": True,
            "synthetic_note": ("ZSB-E01 caller_model synthetic per-package caller "
                               "for calls outside every top-level FuncDecl; not a "
                               "declaration and not counted in declaration_count"),
        }
        e = c2c_by_key.get(k)
        if e is not None:
            cs = sorted((callee_ref(c) for c in e["callees"]), key=lambda r: r["callee"])
            entry["callees"] = {"distinct_callee_count": len(cs),
                                "site_count": e["outgoing_count"], "callees": cs,
                                "provenance": prov_list(P_C2C)}
        else:
            entry["callees"] = {"distinct_callee_count": 0, "site_count": 0,
                                "callees": [], "absent_from":
                                "ZSB-E01/caller_to_callee.json",
                                "provenance": prov_list(P_C2C)}
        entry["unresolved_calls"] = unresolved_block(k, ud_by_caller.get(k, []))
        init_section[cid(k)] = entry

    # Non-callable declarations (C01/E03 records preserved in full).
    def non_callable_records(decls):
        out = {}
        for d in decls:
            if d["kind"] in ("func", "method"):
                continue
            out.setdefault(ckey(d), []).append(d)
        return out

    c01_nc = non_callable_records(c01_decls)
    e03_nc = non_callable_records(e03_decls)
    if set(c01_nc) != set(e03_nc):
        fail("C01 and E03 non-callable declaration key sets differ")
    non_callable = {}
    nc_counts = {"c01_records": 0, "e03_records": 0, "c01_reference_sites": 0,
                 "e03_reference_sites": 0}
    for k in sorted(c01_nc):
        c_recs = sorted(c01_nc[k], key=pos_c)
        e_recs = sorted(e03_nc[k], key=pos_c)
        if len(c_recs) != len(e_recs):
            fail(f"non-callable key {k} has different record counts in C01 vs E03")
        for i, (cd, ed) in enumerate(zip(c_recs, e_recs)):
            if pos_c(cd) != pos_c(ed):
                fail(f"non-callable key {k}: C01/E03 declaration positions differ")
            ident = cid(k) + (f"#{i + 1}" if len(c_recs) > 1 else "")
            non_callable[ident] = {
                "canonical": {"package_path": k[0], "receiver": k[1],
                              "name": k[2], "kind": k[3]},
                "occurrence": i + 1 if len(c_recs) > 1 else 1,
                "duplicate_canonical_key": len(c_recs) > 1,
                "declaration": {"file": cd["declaration_file"],
                                "line": cd["declaration_line"],
                                "column": cd["declaration_column"],
                                "provenance": prov_list(P_C01, P_E03)},
                "production_references": prod_ref_block(cd),
                "test_references": test_ref_block(ed),
            }
            nc_counts["c01_records"] += 1
            nc_counts["e03_records"] += 1
            nc_counts["c01_reference_sites"] += len(cd["reference_sites"])
            nc_counts["e03_reference_sites"] += len(ed["references"])

    # ---- Counts ------------------------------------------------------------
    with_callers = sum(1 for k in universe if k in ctc_by_key)
    with_callees = sum(1 for k in universe if k in c2c_by_key)
    with_ud = sum(1 for k in universe if k in ud_by_caller)
    with_test = sum(1 for k in universe if e03_call[k]["references"])
    with_prod = sum(1 for k in universe if c01_call[k]["reference_sites"])
    kind_counts = {}
    for k in universe:
        kind_counts[k[3]] = kind_counts.get(k[3], 0) + 1
    observed = set(e01_positions)
    prod_sites_on_callables = sum(len(c01_call[k]["reference_sites"]) for k in universe)
    test_sites_on_callables = sum(len(e03_call[k]["references"]) for k in universe)

    counts = {
        "total_callables": len(universe),
        "callable_kind_counts": dict(sorted(kind_counts.items())),
        "e01_observed_callables": len(observed),
        "e01_unobserved_callables": len(universe) - len(observed),
        "callables_with_callers": with_callers,
        "zero_caller_callables": len(universe) - with_callers,
        "callables_with_callees": with_callees,
        "zero_callee_callables": len(universe) - with_callees,
        "callables_with_unresolved_calls": with_ud,
        "callables_with_test_references": with_test,
        "zero_test_reference_callables": len(universe) - with_test,
        "callables_with_production_references": with_prod,
        "zero_production_reference_callables": len(universe) - with_prod,
        "callables_with_no_joined_activity_at_all": zero_zero,
        "e01_resolved_edges": {
            "distinct_edge_count": len(fwd_edges),
            "site_count": edge_total_sites,
            "edge_kind_site_counts": dict(sorted(kind_site_counts.items())),
            "forward_reverse_consistent": True,
        },
        "e01_unresolved_dynamic": {
            "item_count": len(ud_items),
            "category_counts": dict(sorted(ud_cat_counts.items())),
        },
        "e01_init_callers": {
            "total": len(init_keys),
            "with_resolved_edges": len(init_keys & set(c2c_by_key)),
            "unresolved_only": len(init_keys - set(c2c_by_key)),
        },
        "joined_reference_sites": {
            "production_on_callables": prod_sites_on_callables,
            "production_on_non_callables": nc_counts["c01_reference_sites"],
            "production_total_c01": c01_sites_total,
            "test_on_callables": test_sites_on_callables,
            "test_on_non_callables": nc_counts["e03_reference_sites"],
            "test_total_e03": e03_sites_total,
        },
        "non_callable_declarations": {
            "distinct_canonical_keys": len(c01_nc),
            "duplicate_canonical_keys": sum(1 for k in c01_nc if len(c01_nc[k]) > 1),
            **nc_counts,
        },
        "e03_test_files": len(tf),
    }

    meta = {
        "task_id": "ZSB-F13",
        "generator": "zcode_docs/tools/ZSB-F13",
        "runtime": "python3 stdlib only (pure join; no Go compilation)",
        "source_base_commit": BATCH_SOURCE_BASE,
        "source_base_commit_role": "declared source base of this batch",
        "mailbox_base_commit": MAILBOX_BASE,
        "inputs": [provenance[p] for p, _, _ in INPUT_PINS],
        "source_base_compatibility": compat,
        "join_model": {
            "canonical_key": "package_path + receiver + name + kind (ZSB-E01/C01/E03 shared declaration_key model)",
            "callable_universe": ("the func/method declaration key set, which C01 and "
                                 "E03 enumerate identically and whose size equals "
                                 "ZSB-E01 summary declaration_count"),
            "join_rule": ("exact canonical identity only; name-only matching is never "
                          "used; any key without an exact match stays in "
                          "summary.json#unmatched instead of being joined"),
            "declaration_facts": ("ZSB-E01 observed positions where the per-site "
                                  "artifacts carry them; the remaining callables "
                                  "(E01-unobserved) carry the agreeing C01/E03 "
                                  "position and are flagged e01_observed=false"),
            "synthetic_init_callers": ("kept out of the callable keys; preserved in "
                                       "callables.json#init_callers"),
        },
        "determinism": ("stable JSON: all object keys sorted, lists sorted by "
                        "canonical key or site position, indent 2, trailing "
                        "newline; no timestamps, host paths or environment order"),
        "scope_note": ("navigation facts only; this bundle adds no correctness, "
                       "completion or coverage conclusion"),
    }

    summary = {
        "meta": meta,
        "counts": counts,
        "reconciliation": {
            "e01_caller_to_callee": {
                "entries": len(callers),
                "entries_in_callable_dossiers": len(callers) - len(init_keys & set(c2c_by_key)),
                "entries_in_init_callers": len(init_keys & set(c2c_by_key)),
                "outgoing_site_sum": edge_total_sites,
            },
            "e01_callee_to_caller": {
                "entries": len(callees),
                "entries_in_callable_dossiers": len(callees),
                "incoming_site_sum": edge_total_sites,
            },
            "e01_unresolved_dynamic": {
                "items": len(ud_items),
                "items_in_callable_dossiers": sum(len(v) for kk, v in ud_by_caller.items() if kk[3] != "init"),
                "items_in_init_callers": sum(len(v) for kk, v in ud_by_caller.items() if kk[3] == "init"),
            },
            "e01_summary_count_gates": "all passed (declaration/caller/callee/site/edge/kind/unresolved counts)",
            "forward_reverse_consistency": {
                "forward_edges": len(fwd_edges), "reverse_edges": len(rev_edges),
                "identical": True,
                "site_totals_equal": True,
            },
            "c01": {
                "declaration_records": len(c01_decls),
                "joined_to_callable_dossiers": len(c01_call),
                "preserved_as_non_callable": nc_counts["c01_records"],
                "reference_sites_total": c01_sites_total,
                "reference_sites_on_callables": prod_sites_on_callables,
                "reference_sites_on_non_callables": nc_counts["c01_reference_sites"],
            },
            "e03": {
                "declaration_records": len(e03_decls),
                "joined_to_callable_dossiers": len(e03_call),
                "preserved_as_non_callable": nc_counts["e03_records"],
                "reference_sites_total": e03_sites_total,
                "reference_sites_on_callables": test_sites_on_callables,
                "reference_sites_on_non_callables": nc_counts["e03_reference_sites"],
                "test_file_records": len(tf),
            },
        },
        "unmatched": unmatched,
        "e03_test_files": sorted(tf, key=lambda f: f["file"]),
        "e03_test_files_provenance": dict(P_E03),
    }

    callables_doc = {
        "meta": meta,
        "callables": callables,
        "init_callers": init_section,
        "non_callable_declarations": non_callable,
    }

    # ---- Emit (only after every gate passed) -------------------------------
    import os
    os.makedirs(out_dir, exist_ok=True)
    for name, doc in (("callables.json", callables_doc), ("summary.json", summary)):
        text = json.dumps(doc, sort_keys=True, indent=2, ensure_ascii=True) + "\n"
        with open(f"{out_dir}/{name}", "w", encoding="utf-8", newline="\n") as f:
            f.write(text)
    print(f"zsb-f13: wrote {out_dir}/callables.json and {out_dir}/summary.json "
          f"({len(universe)} callables, all gates passed)")


if __name__ == "__main__":
    main()
