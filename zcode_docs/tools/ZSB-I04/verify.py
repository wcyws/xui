#!/usr/bin/env python3
"""ZSB-I04 independent verifier.

Re-derives the whole join from the three frozen input blobs (mailbox-commit
git blobs, digest-pinned) with fresh code and checks the committed artifacts
against it:

  1. frozen hash gates (the three inputs must hash to their pins)
  2. strict parse of inputs and of both committed artifacts
     (duplicate JSON object keys are a failure)
  3. independent path/count reconciliation: union path set, per-producer
     presence, record ledger totals, producer self-count agreement
  4. verbatim record preservation: every producer record carried in the
     committed dossiers / reverse indices equals its input record exactly
  5. exact-path reverse-index inversion equality, both directions, for
     by_function_id / by_reference_token / by_command, computed from the
     committed artifact bytes only
  6. records-without-repo-path and the unmatched G01 cross-reference block
     equal the producer bytes verbatim

Prints one PASS/FAIL line per family and exits non-zero on any failure.
python3 stdlib only.
"""

import argparse
import hashlib
import json
import subprocess
import sys

MAILBOX_DEFAULT = "4c1132bbde7e53c1d1a878986e899f23442e7c33"
INPUTS = [
    ("ZSB-G08", "zcode_docs/artifacts/ZSB-G08/docs_navigation.json",
     "f154bf0dfe872c2a35f95383398bdca7ff131f2df65dea1e4761e99141987635"),
    ("ZSB-H10", "zcode_docs/artifacts/ZSB-H10/declarations_provenance.json",
     "d6831da059d522972677b872b9484825be1457d8c2b07314d126b4d90109d78d"),
    ("ZSB-H11", "zcode_docs/artifacts/ZSB-H11/commands_provenance.json",
     "d1bac60f1fe6780ef6f8fdfa1f25d0a1c44fa9355e6daddf31a7e94cc60a3d25"),
]

RESULTS = []


def check(name, ok, detail=""):
    RESULTS.append((name, bool(ok), detail))


def strict_load(text, label):
    seen_stack = []

    def hook(pairs):
        keys = set()
        for k, _ in pairs:
            if k in keys:
                raise ValueError("duplicate object key %r in %s" % (k, label))
            keys.add(k)
        return dict(pairs)
    return json.loads(text, object_pairs_hook=hook)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_DEFAULT)
    ap.add_argument("--artifacts-dir", required=True)
    args = ap.parse_args()

    def git(*a):
        return subprocess.run(["git", "-C", args.repo] + list(a),
                              capture_output=True)

    # ---- 1/2: hash gates + strict parse of the three inputs ----
    data = {}
    for task, path, pin in INPUTS:
        p = git("show", "%s:%s" % (args.mailbox, path))
        if p.returncode != 0:
            check("input %s present in mailbox" % path, False)
            continue
        raw = p.stdout
        got = hashlib.sha256(raw).hexdigest()
        check("hash gate %s" % path, got == pin,
              "got %s pinned %s" % (got, pin))
        data[task] = strict_load(raw.decode("utf-8"), path)
    g, h10, h11 = data["ZSB-G08"], data["ZSB-H10"], data["ZSB-H11"]

    # ---- committed artifacts ----
    art = {}
    for name in ("repo_path_dossiers.json", "reverse_indices.json"):
        with open("%s/%s" % (args.artifacts_dir, name), "rb") as f:
            raw = f.read()
        try:
            art[name] = strict_load(raw.decode("utf-8"), name)
            check("committed %s parses strictly" % name, True)
        except Exception as e:  # noqa: BLE001
            check("committed %s parses strictly" % name, False, str(e))
            return finish()
    dos, rev = art["repo_path_dossiers.json"], art["reverse_indices.json"]

    # ---- 3: independent reconciliation ----
    h10_files = {}
    for k, v in h10["declarations"].items():
        h10_files.setdefault(v["canonical"]["position"]["file"], []).append(k)
    for f in h10_files:
        h10_files[f] = sorted(h10_files[f])
    union = sorted(set(g["paths"])
                   | {a["path"] for a in g["repo_assets"]}
                   | set(h10_files)
                   | set(h11["files"]))
    check("union path set equals committed dossiers",
          sorted(dos["paths"]) == union)

    def presence(task, p):
        if task == "ZSB-G08":
            return p in g["paths"] or any(a["path"] == p for a in g["repo_assets"])
        if task == "ZSB-H10":
            return p in h10_files
        return p in h11["files"]

    bad_presence = [p for p in union
                    if any(dos["paths"][p]["producers"][t].get("present") != presence(t, p)
                           for t in ("ZSB-G08", "ZSB-H10", "ZSB-H11"))]
    check("per-producer presence flags recomputed", not bad_presence,
          "differing: %s" % bad_presence[:5])

    combo = {}
    for p in union:
        key = "|".join(sorted(t for t in ("ZSB-G08", "ZSB-H10", "ZSB-H11")
                              if presence(t, p)))
        combo[key] = combo.get(key, 0) + 1
    check("path accounting counts match committed",
          dos["counts"]["path_accounting"]["union_paths_total"] == len(union)
          and dos["counts"]["path_accounting"]["by_producer_combination"] == combo
          and dos["counts"]["path_accounting"]["by_producer"] == {
              t: sum(1 for p in union if presence(t, p))
              for t in ("ZSB-G08", "ZSB-H10", "ZSB-H11")})

    led = dos["counts"]["record_ledger"]
    g08_total = len(g["paths"]) + len(g["functions"]) + \
        len(g["reference_tokens"]) + len(g["repo_assets"])
    h10_total = len(h10["declarations"]) + \
        len(h10["unmatched_g01_cross_references"]["items"])
    h11_total = len(h11["files"]) + len(h11["cli"]["source_files"]) + \
        len(h11["cli"]["commands"]) + len(h11["cli"]["flagsets"]) + \
        len(h11["cli"]["alias_bindings"]) + \
        sum(len(c["flags"]) for c in h11["cli"]["commands"]) + \
        len(h11["file_scripts"]["files"]) + len(h11["npm_scripts"]["scripts"]) + \
        len(h11["npm_scripts"]["bins"]) + \
        len(h11["classifications"]["zsb_r05_runtime_invocations"]["items"])
    check("record ledger totals recomputed",
          led["ZSB-G08"]["total"] == g08_total
          and led["ZSB-H10"]["total"] == h10_total
          and led["ZSB-H11"]["total"] == h11_total
          and led["total_producer_records"] == g08_total + h10_total + h11_total,
          "recomputed G08=%d H10=%d H11=%d" % (g08_total, h10_total, h11_total))

    pa = dos["counts"]["producer_count_agreement"]
    check("producer self-count agreement blocks recorded as agreeing",
          pa["ZSB-G08"]["agree"] and pa["ZSB-H10"]["agree"]
          and pa["ZSB-H11"]["agree"]
          and pa["ZSB-G08"]["paths_indexed"] == [len(g["paths"]),
                                                 g["counts"]["paths_indexed"]]
          and pa["ZSB-H10"]["declarations_carried"] ==
          [len(h10["declarations"]), h10["counts"]["declarations_carried"]]
          and pa["ZSB-H11"]["cli_commands"] ==
          [len(h11["cli"]["commands"]), h11["counts"]["cli_commands"]])

    # ---- 4: verbatim preservation ----
    bad = []
    for p in union:
        e = dos["paths"][p]
        pr = e["producers"]
        if p in g["paths"] and pr["ZSB-G08"]["record"] != g["paths"][p]:
            bad.append("G08 path record %s" % p)
        a = next((x for x in g["repo_assets"] if x["path"] == p), None)
        if a is not None and pr["ZSB-G08"]["record"] != a:
            bad.append("G08 repo asset %s" % p)
        if p in h10_files:
            if pr["ZSB-H10"]["declaration_keys"] != h10_files[p]:
                bad.append("H10 keys %s" % p)
            for k in h10_files[p]:
                if pr["ZSB-H10"]["declarations"][k] != h10["declarations"][k]:
                    bad.append("H10 declaration %s" % k)
        if p in h11["files"]:
            if pr["ZSB-H11"]["file_record"] != h11["files"][p]:
                bad.append("H11 file record %s" % p)
            sf = next((x for x in h11["cli"]["source_files"] if x["path"] == p),
                      None)
            got_sf = pr["ZSB-H11"].get("cli_source_file_record")
            if (sf is None) != (got_sf is None) or (sf is not None and got_sf != sf):
                bad.append("H11 source file %s" % p)
            fs = next((x for x in h11["file_scripts"]["files"] if x["path"] == p),
                      None)
            want_k = "file-script:%s" % p if fs is not None else None
            if pr["ZSB-H11"].get("file_script_command") != want_k:
                bad.append("H11 file script pointer %s" % p)
            want_fs = sorted([x for x in h11["cli"]["flagsets"] if x["file"] == p],
                             key=lambda x: (x["file"], x["line"], x["name"], x["name_kind"]))
            if pr["ZSB-H11"].get("cli_flagsets") != want_fs:
                bad.append("H11 flagsets %s" % p)
            want_cmds = sorted("cli:%s:%s" % (h11["cli"]["binary"], c["name"])
                               for c in h11["cli"]["commands"] if p in c["paths"])
            if pr["ZSB-H11"].get("cli_commands") != want_cmds:
                bad.append("H11 commands %s" % p)
    check("forward dossiers preserve producer records verbatim", not bad,
          "first issues: %s" % bad[:5])

    bad = []
    for fid, fr in g["functions"].items():
        e = rev["by_function_id"].get(fid)
        if e is None or e["record"] != fr or e["paths"] != sorted(fr["mention_lines"]):
            bad.append(fid)
    for t, tr in g["reference_tokens"].items():
        e = rev["by_reference_token"].get(t)
        if e is None or e["record"] != tr or e["paths"] != sorted(tr["mention_lines"]):
            bad.append(t)
    for c in h11["cli"]["commands"]:
        k = "cli:%s:%s" % (h11["cli"]["binary"], c["name"])
        e = rev["by_command"].get(k)
        if e is None or e["record"] != c or e["paths"] != sorted(set(c["paths"])):
            bad.append(k)
    for fs in h11["file_scripts"]["files"]:
        k = "file-script:%s" % fs["path"]
        e = rev["by_command"].get(k)
        if e is None or e["record"] != fs or e["paths"] != [fs["path"]]:
            bad.append(k)
    for ns in h11["npm_scripts"]["scripts"]:
        k = "npm-script:%s" % ns["name"]
        e = rev["by_command"].get(k)
        if e is None or e["record"] != ns or e["paths"] != [] or not e["no_repo_path"]:
            bad.append(k)
    check("reverse indices preserve producer records verbatim "
          "with exact path lists", not bad, "first issues: %s" % bad[:5])
    check("reverse index key sets are exact",
          sorted(rev["by_function_id"]) == sorted(g["functions"])
          and sorted(rev["by_reference_token"]) == sorted(g["reference_tokens"])
          and sorted(rev["by_command"]) == sorted(
              ["cli:%s:%s" % (h11["cli"]["binary"], c["name"])
               for c in h11["cli"]["commands"]]
              + ["file-script:%s" % x["path"] for x in h11["file_scripts"]["files"]]
              + ["npm-script:%s" % x["name"] for x in h11["npm_scripts"]["scripts"]]))

    # ---- 5: inversion equality from the committed bytes only ----
    fams = []
    inv_fid, fwd_fid = {}, {}
    for fid, e in rev["by_function_id"].items():
        for p in e["paths"]:
            inv_fid.setdefault(p, set()).add(fid)
    for p, e in dos["paths"].items():
        pr = e["producers"].get("ZSB-G08", {})
        if pr.get("present") and pr["record_kind"].startswith("docs_navigation.paths"):
            s = {m["function_id"] for m in pr["record"]["function_mentions"]}
            if s:
                fwd_fid[p] = s
    fams.append(("by_function_id", inv_fid, fwd_fid))

    inv_tok, fwd_tok = {}, {}
    for t, e in rev["by_reference_token"].items():
        for p in e["paths"]:
            inv_tok.setdefault(p, set()).add(t)
    for p, e in dos["paths"].items():
        pr = e["producers"].get("ZSB-G08", {})
        if pr.get("present") and pr["record_kind"].startswith("docs_navigation.paths"):
            s = {r["normalized_token"] for r in pr["record"]["references"]}
            if s:
                fwd_tok[p] = s
    fams.append(("by_reference_token", inv_tok, fwd_tok))

    inv_cmd, fwd_cmd = {}, {}
    for k, e in rev["by_command"].items():
        for p in e["paths"]:
            inv_cmd.setdefault(p, set()).add(k)
    for p, e in dos["paths"].items():
        pr = e["producers"].get("ZSB-H11", {})
        if pr.get("present"):
            s = set(pr.get("cli_commands", []))
            if pr.get("file_script_command"):
                s.add(pr["file_script_command"])
            if s:
                fwd_cmd[p] = s
    fams.append(("by_command", inv_cmd, fwd_cmd))

    for name, inv, fwd in fams:
        ok = set(inv) == set(fwd) and all(inv[p] == fwd[p] for p in inv)
        check("inversion equality %s (both directions, committed bytes)" % name, ok)

    # ---- 6: no-repo-path records + unmatched block verbatim ----
    r = dos["records_without_repo_path"]
    check("records_without_repo_path preserved verbatim",
          r["ZSB-H11"]["cli_alias_bindings"] == sorted(h11["cli"]["alias_bindings"],
                                                       key=lambda x: (x["alias"], x["canonical"]))
          and r["ZSB-H11"]["npm_bins"] == sorted(h11["npm_scripts"]["bins"],
                                                 key=lambda x: x["binary"])
          and r["ZSB-H11"]["r05_runtime_invocations"] == sorted(
              h11["classifications"]["zsb_r05_runtime_invocations"]["items"],
              key=lambda x: x["label"]))
    check("unmatched_g01_cross_references preserved verbatim",
          dos["unmatched_g01_cross_references"] == h10["unmatched_g01_cross_references"])

    # cross-producer last-touch facts
    cross = sorted(set(h10_files) & set(h11["files"]))
    ok = True
    for p in cross:
        lt10 = h10["declarations"][h10_files[p][0]]["provenance"]["file_last_touch"]
        lt11 = h11["files"][p]["g09_b07_last_touch"]
        ok = ok and lt10 == lt11
    check("cross-producer last-touch facts identical on %s" % ", ".join(cross), ok)

    return finish()


def finish():
    fails = 0
    for name, ok, detail in RESULTS:
        print(("PASS " if ok else "FAIL ") + name + (("  " + detail) if (not ok and detail) else ""))
        if not ok:
            fails += 1
    print("verify: %d checks, %d failed" % (len(RESULTS), fails))
    return 1 if fails else 0


if __name__ == "__main__":
    sys.exit(main())
