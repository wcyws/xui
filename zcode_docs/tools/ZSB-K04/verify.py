#!/usr/bin/env python3
"""ZSB-K04 independent verification: input hashes, key/count rebuild,
exact-byte join accounting, verbatim-record preservation and determinism,
written as a deliberately separate code path from build.py.

It re-reads the two frozen inputs straight from the mailbox commit's git
blobs (never from a mutable working tree), re-derives the whole join with
independent set algebra (not by reusing build.py functions), and checks the
four committed artifacts against the rebuild:

  * both input sha256 pins re-verified on the git blobs;
  * the J01 callable spine keys rebuilt from each record's canonical fields;
  * the J05 repository-relative path key universe rebuilt from the records;
  * the join rebuilt independently: callable joined iff its declaration
    file is byte-equal to a J05 path key;
  * callable_path_history.json keyed exactly by the joined callable set,
    each record's J01 evidence fields and J05 path record byte-identical to
    the frozen inputs;
  * path_callables.json keyed exactly by the matched path set, callables
    attached exactly once, verbatim preservation re-checked;
  * unmatched.json sections rebuilt independently;
  * summary.json counts equal the independent rebuild;
  * determinism: build.py run twice into two fresh temp dirs must produce
    byte-identical artifacts, byte-equal to the committed ones.

Exit 0 only if every check passes; any failure prints CHECK FAIL and exits 1.

Usage: verify.py --repo <root> --mailbox <commit> --artifacts <dir>
"""

import argparse
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile

INPUT_PINS = {
    "zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json":
    "8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133",
    "zcode_docs/artifacts/ZSB-J05/path_history_lineage.json":
    "be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a",
}

ARTIFACT_NAMES = ("callable_path_history.json", "path_callables.json",
                  "unmatched.json", "summary.json")

failures = []


def check(name, ok, detail=""):
    print("%-76s %s%s" % (name, "PASS" if ok else "FAIL",
                          (" -- " + detail) if (detail and not ok) else ""))
    if not ok:
        failures.append(name)


def blob_raw(repo, commit, path):
    return subprocess.check_output(
        ["git", "-C", repo, "cat-file", "blob", "%s:%s" % (commit, path)])


def canon_dump(obj):
    return (json.dumps(obj, sort_keys=True, indent=2, ensure_ascii=False)
            + "\n").encode("utf-8")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", required=True)
    ap.add_argument("--artifacts", required=True)
    args = ap.parse_args()

    # ---- inputs: git blobs + sha256 pins re-verified independently ----
    docs = {}
    for path, pin in sorted(INPUT_PINS.items()):
        raw = blob_raw(args.repo, args.mailbox, path)
        got = hashlib.sha256(raw).hexdigest()
        check("input %s sha256 pin" % path.split("/")[-2], got == pin,
              "got %s" % got)
        docs[path] = json.loads(raw.decode("utf-8"))

    j01 = docs["zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json"]
    j05 = docs["zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"]
    nb = j01["callable_neighborhoods"]
    paths = j05["paths"]

    # ---- committed artifacts: load + canonical-serialization round trip ----
    art = {}
    for name in ARTIFACT_NAMES:
        with open("%s/%s" % (args.artifacts, name), "rb") as fh:
            raw = fh.read()
        art[name] = json.loads(raw.decode("utf-8"))
        check("artifact %s bytes are canonical deterministic JSON" % name,
              canon_dump(art[name]) == raw)

    cph = art["callable_path_history.json"]["callable_path_history"]
    pc = art["path_callables.json"]["path_callables"]
    unm = art["unmatched.json"]["unmatched"]
    summ = art["summary.json"]

    # ---- independent key-universe rebuild (both sides) ----
    rebuilt_j01 = {}
    for k, rec in nb.items():
        c = rec["canonical"]
        p = c["position"]
        rebuilt_j01["|".join([c["package_path"], c["receiver"], c["name"],
                              c["kind"], "%s:%s:%s" % (p["file"], p["line"],
                                                       p["column"])])] = rec
    check("ZSB-J01 spine keys rebuilt byte-exactly from record fields (%d)"
          % len(rebuilt_j01),
          set(rebuilt_j01) == set(nb) and len(rebuilt_j01) == len(nb))

    decl_files = {}
    for k, rec in rebuilt_j01.items():
        decl_files.setdefault(rec["canonical"]["position"]["file"], []).append(k)
    j05_keys = set(paths)
    matched = set(decl_files) & j05_keys
    unjoined_decl = set(decl_files) - j05_keys
    unmatched_paths = j05_keys - set(decl_files)
    exp_joined = {k for f in matched for k in decl_files[f]}
    exp_unjoined = {k for f in unjoined_decl for k in decl_files[f]}
    check("join rebuild: %d/%d callables joined via %d exact byte-equal paths"
          % (len(exp_joined), len(rebuilt_j01), len(matched)),
          len(exp_joined) + len(exp_unjoined) == len(rebuilt_j01))

    # ---- callable_path_history.json == independent rebuild, verbatim ----
    check("callable_path_history keyed exactly by the joined callable set",
          set(cph) == exp_joined and len(cph) == len(exp_joined))
    ev_ok = path_ok = key_ok = True
    for k, out in cph.items():
        rec = rebuilt_j01[k]
        f = rec["canonical"]["position"]["file"]
        c = rec["call_neighborhood"]
        if out["canonical"] != rec["canonical"] \
           or out["attached_inputs"] != rec["attached_inputs"] \
           or out["j01_provenance"] != \
           rec["i01_dossier"]["provenance_facts"]["provenance"] \
           or out["call_neighborhood_counts"] != {
               "incoming_edge_count": len(c["incoming_edges"]),
               "incoming_site_count": c["incoming_site_count"],
               "outgoing_edge_count": len(c["outgoing_edges"]),
               "outgoing_site_count": c["outgoing_site_count"]}:
            ev_ok = False
        if out["j05_path_record"] != paths[f]:
            path_ok = False
        if out["path_join"] != {"declaration_file": f,
                                "join_rule": "exact_byte_equal_path_string",
                                "repository_relative_path": f}:
            key_ok = False
    check("every joined record carries the J01 evidence verbatim", ev_ok)
    check("every joined record carries the J05 path record verbatim", path_ok)
    check("every path_join block states the exact byte-equal rule", key_ok)

    # ---- path_callables.json == independent rebuild, verbatim ----
    check("path_callables keyed exactly by the matched path set",
          set(pc) == matched and len(pc) == len(matched))
    attached = []
    pc_ok = pc_path_ok = True
    for f, out in pc.items():
        exp_keys = sorted(decl_files[f])
        if out["callable_count"] != len(exp_keys) \
           or [c["callable_key"] for c in out["callables"]] != exp_keys:
            pc_ok = False
        if out["j05_path_record"] != paths[f]:
            pc_path_ok = False
        for entry in out["callables"]:
            rec = rebuilt_j01[entry["callable_key"]]
            if entry["canonical"] != rec["canonical"]:
                pc_ok = False
            attached.append(entry["callable_key"])
    check("path->callables lists == independent rebuild, J01 canonical verbatim",
          pc_ok)
    check("path_callables J05 path records verbatim", pc_path_ok)
    check("every joined callable attached exactly once across both views",
          sorted(attached) == sorted(exp_joined))

    # ---- unmatched.json rebuilt independently ----
    got_cd = sorted(i["callable_key"] for i in unm["callables_without_exact_j05_path"])
    check("unmatched callables == independent rebuild (%d)" % len(exp_unjoined),
          got_cd == sorted(exp_unjoined))
    got_fd = sorted(i["declaration_file"]
                    for i in unm["declaration_files_without_exact_j05_path"])
    check("unmatched declaration files == independent rebuild (%d)"
          % len(unjoined_decl), got_fd == sorted(unjoined_decl))
    got_pd = sorted(i["path"] for i in unm["j05_paths_without_callable_declaration"])
    check("unmatched J05 paths == independent rebuild (%d)"
          % len(unmatched_paths), got_pd == sorted(unmatched_paths))
    producers_ok = all(
        i["producers_present"] == [t for t in ("ZSB-G09", "ZSB-I04", "ZSB-I05")
                                   if paths[i["path"]]["producers"][t]["present"]]
        for i in unm["j05_paths_without_callable_declaration"])
    check("unmatched J05 path producer presence facts verbatim", producers_ok)

    # ---- summary/unmatched/counts == independent rebuild ----
    exp_summary = {
        ("callables", "joined"): len(exp_joined),
        ("callables", "total"): len(rebuilt_j01),
        ("callables", "unjoined"): len(exp_unjoined),
        ("declaration_files", "distinct"): len(decl_files),
        ("declaration_files", "matched"): len(matched),
        ("declaration_files", "unmatched"): len(unjoined_decl),
        ("paths", "matched"): len(matched),
        ("paths", "total"): len(paths),
        ("paths", "unmatched"): len(unmatched_paths),
    }
    bad = [k for k, v in exp_summary.items() if summ["counts"][k[0]][k[1]] != v]
    check("summary counts equal the independent rebuild", not bad, str(bad))
    exp_unm_counts = {
        "callables_without_exact_j05_path": len(exp_unjoined),
        "declaration_files_without_exact_j05_path": len(unjoined_decl),
        "j05_paths_without_callable_declaration": len(unmatched_paths),
        "j05_paths_total": len(paths),
        "zsb_j01_callables_total": len(rebuilt_j01),
    }
    check("unmatched.json counts equal the independent rebuild",
          all(art["unmatched.json"]["counts"][k] == v
              for k, v in exp_unm_counts.items()))
    check("callable_path_history counts equal the independent rebuild",
          art["callable_path_history.json"]["counts"] ==
          {"callables_joined": len(exp_joined),
           "declaration_files_matched": len(matched)})
    check("path_callables counts equal the independent rebuild",
          art["path_callables.json"]["counts"] ==
          {"callables_attached": len(exp_joined),
           "paths_matched": len(matched)})
    check("summary input hashes equal the frozen pins",
          {i["path"]: i["sha256"] for i in summ["inputs"]} == INPUT_PINS)
    check("summary check ledger is all-pass",
          all(v == "pass" for v in summ["checks"].values())
          and len(summ["checks"]) == 8)

    # ---- determinism: two fresh isolated builds, byte-equal to committed ----
    tmp = tempfile.mkdtemp(prefix="zsb-k04-verify.")
    try:
        outs = []
        for i in (1, 2):
            od = os.path.join(tmp, "build%d" % i)
            subprocess.check_call(
                [sys.executable,
                 os.path.join(os.path.dirname(os.path.abspath(__file__)),
                              "build.py"),
                 "--repo", args.repo, "--out", od],
                stdout=subprocess.DEVNULL)
            outs.append(od)
        det_ok = True
        for name in ARTIFACT_NAMES:
            a = open(os.path.join(outs[0], name), "rb").read()
            b = open(os.path.join(outs[1], name), "rb").read()
            c = open(os.path.join(args.artifacts, name), "rb").read()
            if not (a == b == c):
                det_ok = False
        check("two fresh isolated builds byte-identical and byte-equal to the "
              "committed artifacts", det_ok)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)

    print()
    if failures:
        print("VERIFY FAILED: %d check(s): %s" % (len(failures), failures))
        return 1
    print("VERIFY OK: input hashes, independent join/accounting rebuild, "
          "verbatim preservation and determinism all passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
