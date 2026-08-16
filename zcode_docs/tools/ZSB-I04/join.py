#!/usr/bin/env python3
"""ZSB-I04 — Repository-path evidence dossier (exact-path navigation join).

Joins the three accepted navigation bundles

  * ZSB-G08  zcode_docs/artifacts/ZSB-G08/docs_navigation.json
             (accepted documentation / Function evidence: per-path docs facts,
              Function-ID entries, GitHub reference tokens, repo assets)
  * ZSB-H10  zcode_docs/artifacts/ZSB-H10/declarations_provenance.json
             (Go declaration provenance: per-declaration file/last-touch facts)
  * ZSB-H11  zcode_docs/artifacts/ZSB-H11/commands_provenance.json
             (executable / script provenance: CLI commands, flagsets, flags,
              alias bindings, file scripts, npm scripts, package bins,
              ZSB-R05 runtime invocations)

into ONE path-keyed navigation index: for every exact repo-relative path any
producer holds a record for, a dossier that preserves each producer record
and its provenance verbatim and records explicitly (present=false) every
producer that holds no record for that path.  Plus reverse indices
(Function ID -> paths, reference token -> paths, command -> paths) that
invert the forward dossiers exactly.

Path equality is byte-for-byte repo-relative string equality ONLY.  No
basename, case-folding, prefix or similarity join exists in this file.

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists.
  2. All three frozen inputs are extracted from the pinned mailbox commit's
     blobs (git show <commit>:<path>, never a mutable working tree); each
     SHA-256 must equal its frozen pin (--pin PATH=SHA256 overrides exist
     ONLY so gate-test.sh can re-pin deliberately tampered content and prove
     the structural gates fire; they are never used for real output).
  3. Strict parse: any duplicate JSON object key anywhere is a hard stop.
  4. Per-producer structural integrity from the frozen bytes only (see the
     gate functions below: count agreement, key reconstruction, internal
     inversion symmetry, referenced-path containment).
  5. Cross-producer exact-path collision gates: for a path recorded by both
     ZSB-H10 and ZSB-H11, the last-touch commit tuples must be identical;
     every blob identity declared twice for the same exact path must agree.
  6. Record ledger: every producer record is accounted in exactly one
     location (path dossier / reverse-index entry / records_without_repo_path);
     a duplicate or unaccounted record id is a hard stop.
  7. Reverse-index inversion equality: by_function_id, by_reference_token and
     by_command must invert the forward dossiers exactly, in both directions.

No freshness, ownership, completeness, coverage or quality claim is made;
this is navigation data only.  python3 stdlib only; nothing is executed.
"""

import argparse
import hashlib
import json
import os
import subprocess
import sys

MAILBOX_DEFAULT = "4c1132bbde7e53c1d1a878986e899f23442e7c33"
SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"

INPUTS = [
    ("ZSB-G08", "zcode_docs/artifacts/ZSB-G08/docs_navigation.json",
     "f154bf0dfe872c2a35f95383398bdca7ff131f2df65dea1e4761e99141987635",
     "accepted documentation/Function evidence (per-path docs facts, "
     "Function-ID entries, reference tokens, repo assets)"),
    ("ZSB-H10", "zcode_docs/artifacts/ZSB-H10/declarations_provenance.json",
     "d6831da059d522972677b872b9484825be1457d8c2b07314d126b4d90109d78d",
     "Go declaration provenance (declaration positions + file last-touch "
     "commit/PR facts)"),
    ("ZSB-H11", "zcode_docs/artifacts/ZSB-H11/commands_provenance.json",
     "d1bac60f1fe6780ef6f8fdfa1f25d0a1c44fa9355e6daddf31a7e94cc60a3d25",
     "executable/script provenance (CLI commands, flagsets, flags, alias "
     "bindings, file scripts, npm scripts, package bins, R05 invocations)"),
]
PIN_BY_PATH = {p: s for _, p, s, _ in INPUTS}


class GateFail(Exception):
    pass


def fail(msg):
    raise GateFail("GATE FAIL: " + msg)


def load_strict(text, label):
    """json.loads that hard-stops on any duplicate object key."""
    def hook(pairs):
        seen = set()
        for k, _ in pairs:
            if k in seen:
                fail("duplicate object key %r in %s" % (k, label))
            seen.add(k)
        return dict(pairs)
    return json.loads(text, object_pairs_hook=hook)


def git(repo, *args):
    proc = subprocess.run(["git", "-C", repo] + list(args),
                          capture_output=True)
    if proc.returncode != 0:
        fail("git %s failed: %s" % (" ".join(args[:2]),
                                    proc.stderr.decode("utf-8", "replace").strip()))
    return proc.stdout


# --------------------------------------------------------------------------
# Gate 1/2: repo, mailbox, blob extraction, digest pins
# --------------------------------------------------------------------------

def extract_inputs(repo, mailbox, pin_overrides):
    blobs = {}
    for task, path, pin, _role in INPUTS:
        want = pin_overrides.get(path, pin)
        try:
            raw = git(repo, "show", "%s:%s" % (mailbox, path))
        except GateFail:
            fail("input %s missing from mailbox commit %s" % (path, mailbox))
        got = hashlib.sha256(raw).hexdigest()
        if got != want:
            fail("hash mismatch for %s: got %s, pinned %s" % (path, got, want))
        blobs[task] = load_strict(raw.decode("utf-8"), path)
    return blobs


# --------------------------------------------------------------------------
# Gate 4a: ZSB-G08 internal integrity
# --------------------------------------------------------------------------

def gate_g08(g):
    c = g["counts"]
    paths, funcs, toks = g["paths"], g["functions"], g["reference_tokens"]
    if len(paths) != c["paths_indexed"]:
        fail("G08 paths_indexed disagrees: %d records vs declared %s"
             % (len(paths), c["paths_indexed"]))
    if len(funcs) != c["function_entries"]:
        fail("G08 function_entries disagrees: %d records vs declared %s"
             % (len(funcs), c["function_entries"]))
    if len(toks) != c["reference_tokens"]:
        fail("G08 reference_tokens disagrees: %d records vs declared %s"
             % (len(toks), c["reference_tokens"]))

    totals = {k: 0 for k in ("fenced_code_blocks", "function_mentions",
                             "headings", "inline_code_spans", "links_out",
                             "references", "tables")}
    fwd_fid = {}   # path -> fid -> sorted lines (from path records)
    fwd_tok = {}   # path -> token -> count
    for p, rec in paths.items():
        if set(rec.keys()) != set(totals.keys()):
            fail("G08 path record for %s has unexpected field set %s"
                 % (p, sorted(rec.keys())))
        for m in rec["function_mentions"]:
            if m["origin"] not in ("docs", "source-comment"):
                fail("G08 mention at %s has unknown origin %r" % (p, m["origin"]))
            fwd_fid.setdefault(p, {}).setdefault(m["function_id"], []).append(m["line"])
        for r in rec["references"]:
            fwd_tok.setdefault(p, {})[r["normalized_token"]] = \
                fwd_tok.get(p, {}).get(r["normalized_token"], 0) + 1
        for k in totals:
            totals[k] += len(rec[k])

    for k, v in totals.items():
        if v != c["record_totals"][k]:
            fail("G08 record_totals.%s disagrees: recomputed %d vs declared %s"
                 % (k, v, c["record_totals"][k]))

    # internal inversion symmetry: functions.mention_lines <-> path mentions
    rev_fid = {}
    for fid, fr in funcs.items():
        lines_total = sum(len(x) for x in fr["mention_lines"].values())
        if lines_total != fr["doc_mention_count"] + fr["source_comment_mention_count"]:
            fail("G08 function %s mention_lines count %d != doc %d + source-comment %d"
                 % (fid, lines_total, fr["doc_mention_count"],
                    fr["source_comment_mention_count"]))
        for p in fr["mention_lines"]:
            if p not in paths:
                fail("G08 function %s references unknown path %s" % (fid, p))
            rev_fid.setdefault(fid, {})[p] = sorted(fr["mention_lines"][p])
    fwd_from_rev = {}
    for fid, pv in rev_fid.items():
        for p, lines in pv.items():
            fwd_from_rev.setdefault(p, {}).setdefault(fid, []).extend(lines)
    for p in set(fwd_fid) | set(fwd_from_rev):
        a = {k: sorted(v) for k, v in fwd_fid.get(p, {}).items()}
        b = {k: sorted(v) for k, v in fwd_from_rev.get(p, {}).items()}
        if a != b:
            fail("G08 function/paths mention inversion broken at %s" % p)

    # reference tokens: every normalized_token exists; mention lines match
    # the per-path reference records exactly (path set and lines)
    tok_lines = {}  # token -> path -> sorted lines
    for p, rec in paths.items():
        for r in rec["references"]:
            tok_lines.setdefault(r["normalized_token"], {}).setdefault(p, []).append(r["line"])
    for t, tr in toks.items():
        for p in tr["mention_lines"]:
            if p not in paths:
                fail("G08 token %s references unknown path %s" % (t, p))
        rev_lines = {p: sorted(v) for p, v in tr["mention_lines"].items()}
        fwd_lines = {p: sorted(v) for p, v in tok_lines.get(t, {}).items()}
        if rev_lines != fwd_lines:
            fail("G08 token %s mention lines disagree with path records" % t)
        n = sum(len(v) for v in tr["mention_lines"].values())
        if n != tr["mention_count"]:
            fail("G08 token %s mention_count %s != %d mention lines"
                 % (t, tr["mention_count"], n))
    for t, pv in tok_lines.items():
        if t not in toks:
            fail("G08 path records reference unknown token %s" % t)

    for a in g["repo_assets"]:
        if a["path"] in paths:
            fail("G08 repo asset %s also indexed as a path record" % a["path"])


# --------------------------------------------------------------------------
# Gate 4b: ZSB-H10 internal integrity
# --------------------------------------------------------------------------

def gate_h10(h):
    decls = h["declarations"]
    c = h["counts"]
    if len(decls) != c["declarations_carried"]:
        fail("H10 declarations_carried disagrees: %d vs %s"
             % (len(decls), c["declarations_carried"]))
    join_counts = {"exact_path_match": 0, "no_g09_file_record": 0}
    last_touch_by_file = {}
    files = {}
    for key, rec in decls.items():
        can = rec["canonical"]
        pos = can["position"]
        rebuilt = "|".join([can["package_path"], can["receiver"], can["name"],
                            can["kind"], "%s:%d:%d" % (pos["file"], pos["line"],
                                                       pos["column"])])
        if rebuilt != key:
            fail("H10 declaration key does not reconstruct exactly: %r vs %r"
                 % (rebuilt, key))
        if rec["provenance"]["file"] != pos["file"]:
            fail("H10 declaration %s provenance.file != canonical position file" % key)
        j = rec["provenance"]["g09_file_join"]
        if j not in join_counts:
            fail("H10 declaration %s has unknown g09_file_join %r" % (key, j))
        join_counts[j] += 1
        lt = json.dumps(rec["provenance"]["file_last_touch"], sort_keys=True)
        prev = last_touch_by_file.setdefault(pos["file"], lt)
        if prev != lt:
            fail("H10 file %s carries conflicting last-touch facts across its "
                 "declarations" % pos["file"])
        files.setdefault(pos["file"], []).append(key)
    if join_counts != c["by_declaration_file_join"]:
        fail("H10 by_declaration_file_join disagrees: recomputed %s vs declared %s"
             % (join_counts, c["by_declaration_file_join"]))
    if len(files) != c["distinct_declaration_files"]:
        fail("H10 distinct_declaration_files disagrees: %d vs %s"
             % (len(files), c["distinct_declaration_files"]))
    return files


# --------------------------------------------------------------------------
# Gate 4c: ZSB-H11 internal integrity
# --------------------------------------------------------------------------

def gate_h11(h):
    c = h["counts"]
    files = h["files"]
    cli = h["cli"]
    for p, rec in files.items():
        if rec["path"] != p:
            fail("H11 files key %r does not equal record path %r" % (p, rec["path"]))
    if len(files) != c["distinct_g10_source_paths"]:
        fail("H11 distinct_g10_source_paths disagrees: %d vs %s"
             % (len(files), c["distinct_g10_source_paths"]))
    if len(files) != c["paths_joined_to_g09_file_records"]:
        fail("H11 paths_joined_to_g09_file_records disagrees: %d vs %s"
             % (len(files), c["paths_joined_to_g09_file_records"]))

    seen = set()
    for sf in cli["source_files"]:
        p = sf["path"]
        if p in seen:
            fail("H11 duplicate cli source file record for %s" % p)
        seen.add(p)
        if p not in files:
            fail("H11 cli source file %s has no file record" % p)
        if sf["blob_sha1_at_mailbox_base"] != files[p]["g10_declared_blob_sha1"]:
            fail("H11 blob identity for %s disagrees between cli.source_files "
                 "and files" % p)
    if len(seen) != c["cli_source_paths"]:
        fail("H11 cli_source_paths disagrees: %d vs %s" % (len(seen), c["cli_source_paths"]))
    if len(cli["commands"]) != c["cli_commands"]:
        fail("H11 cli_commands disagrees: %d vs %s"
             % (len(cli["commands"]), c["cli_commands"]))
    if len(cli["flagsets"]) != c["cli_flagsets"]:
        fail("H11 cli_flagsets disagrees: %d vs %s"
             % (len(cli["flagsets"]), c["cli_flagsets"]))
    if len(cli["alias_bindings"]) != c["cli_alias_bindings"]:
        fail("H11 cli_alias_bindings disagrees: %d vs %s"
             % (len(cli["alias_bindings"]), c["cli_alias_bindings"]))

    names = set()
    flag_entries = 0
    for cmd in cli["commands"]:
        nm = cmd["name"]
        if nm in names:
            fail("H11 duplicate cli command name %r" % nm)
        names.add(nm)
        cps = set(cmd["paths"])
        if not cps or not cps <= set(files):
            fail("H11 command %s references paths without file records: %s"
                 % (nm, sorted(cps - set(files))))
        if cmd["dispatch"]["file"] not in cps:
            fail("H11 command %s dispatch file not in its declared paths" % nm)
        if cmd["flagset"] is not None and cmd["flagset"]["file"] not in cps:
            fail("H11 command %s flagset file not in its declared paths" % nm)
        for f in cmd["flags"]:
            if f["file"] not in cps:
                fail("H11 command %s flag %s file not in its declared paths"
                     % (nm, f["name"]))
            flag_entries += 1
        if set(cmd["path_provenance"].keys()) != cps:
            fail("H11 command %s path_provenance keys != declared paths" % nm)
        for pp, pv in cmd["path_provenance"].items():
            if pv["path"] != pp or pv["blob_sha1"] != files[pp]["g10_declared_blob_sha1"]:
                fail("H11 command %s path_provenance for %s disagrees with the "
                     "file record" % (nm, pp))
    if flag_entries != c["cli_flag_entries"]:
        fail("H11 cli_flag_entries disagrees: %d vs %s"
             % (flag_entries, c["cli_flag_entries"]))
    cmd_names = names
    for ab in cli["alias_bindings"]:
        if ab["canonical"] not in cmd_names:
            fail("H11 alias %r points at unknown command %r"
                 % (ab["alias"], ab["canonical"]))
    for fs in cli["flagsets"]:
        if fs["file"] not in files:
            fail("H11 flagset at %s:%s has no file record" % (fs["file"], fs["line"]))
        key = (fs["file"], fs["line"], fs["name"], fs["name_kind"])
        if key in {(x["file"], x["line"], x["name"], x["name_kind"])
                   for x in cli["flagsets"] if x is not fs}:
            fail("H11 duplicate flagset identity %s" % repr(key))

    fscripts = h["file_scripts"]["files"]
    if len(fscripts) != c["file_scripts"]:
        fail("H11 file_scripts disagrees: %d vs %s"
             % (len(fscripts), c["file_scripts"]))
    fs_paths = set()
    for fs in fscripts:
        p = fs["path"]
        if p in fs_paths:
            fail("H11 duplicate file script record for %s" % p)
        fs_paths.add(p)
        if p not in files:
            fail("H11 file script %s has no file record" % p)
        if fs["blob_sha1"] != files[p]["g10_declared_blob_sha1"]:
            fail("H11 blob identity for %s disagrees between file_scripts and "
                 "files" % p)
        if fs["path_provenance"]["path"] != p:
            fail("H11 file script %s path_provenance.path mismatch" % p)

    nscripts = h["npm_scripts"]["scripts"]
    if len(nscripts) != c["npm_scripts"]:
        fail("H11 npm_scripts disagrees: %d vs %s" % (len(nscripts), c["npm_scripts"]))
    snames = set()
    for ns in nscripts:
        if ns["name"] in snames:
            fail("H11 duplicate npm script name %r" % ns["name"])
        snames.add(ns["name"])
        if ns["repo_path_provenance"]["join"] != "no_declared_repo_path":
            fail("H11 npm script %s declares an unexpected repo-path join %r"
                 % (ns["name"], ns["repo_path_provenance"]["join"]))
    bins = h["npm_scripts"]["bins"]
    if len(bins) != c["npm_bins"]:
        fail("H11 npm_bins disagrees: %d vs %s" % (len(bins), c["npm_bins"]))
    bnames = set()
    for b in bins:
        if b["binary"] in bnames:
            fail("H11 duplicate npm bin binary %r" % b["binary"])
        bnames.add(b["binary"])
        if b["package_path_provenance"]["join"] != "no_g09_file_record":
            fail("H11 npm bin %s declares an unexpected package join %r"
                 % (b["binary"], b["package_path_provenance"]["join"]))
    r05 = h["classifications"]["zsb_r05_runtime_invocations"]
    if len(r05["items"]) != c["r05_runtime_invocations"] or \
            r05["count"] != c["r05_runtime_invocations"]:
        fail("H11 r05_runtime_invocations disagrees with items")


# --------------------------------------------------------------------------
# Gate 5: cross-producer exact-path collision gates
# --------------------------------------------------------------------------

def gate_cross(g, h10, h11, h10_files):
    cross = {}
    for p in set(h10_files) & set(h11["files"]):
        lt10 = h10["declarations"][h10_files[p][0]]["provenance"]["file_last_touch"]
        lt11 = h11["files"][p]["g09_b07_last_touch"]
        if lt10 != lt11:
            fail("conflicting exact-path fact at %s: ZSB-H10 last-touch %s "
                 "!= ZSB-H11 last-touch %s" % (p, lt10, lt11))
        cross[p] = lt10
    # H11 internal double-declared blob identities must agree (files record
    # is the anchor; cli.source_files / file_scripts / command provenance
    # were already compared against it by gate_h11).
    for p, rec in h11["files"].items():
        if rec["g10_declared_blob_sha1"] != rec["g09_b01_tree"]["object_sha"]:
            fail("conflicting exact-path fact at %s: ZSB-H11 declares blob "
                 "%s (ZSB-G10) and %s (ZSB-G09 B01 tree) for the same path"
                 % (p, rec["g10_declared_blob_sha1"],
                    rec["g09_b01_tree"]["object_sha"]))
    # ZSB-G08 declares no blob/commit identity for any path, so no G08
    # cross-producer identity conflict is possible; recorded as a fact.
    return cross


# --------------------------------------------------------------------------
# Assembly
# --------------------------------------------------------------------------

class Ledger:
    def __init__(self):
        self.locations = {}

    def add(self, record_id, location):
        if record_id in self.locations:
            fail("record %s accounted twice (at %s and %s)"
                 % (record_id, self.locations[record_id], location))
        self.locations[record_id] = location


def build(repo, mailbox, pin_overrides):
    blobs = extract_inputs(repo, mailbox, pin_overrides)
    g, h10, h11 = blobs["ZSB-G08"], blobs["ZSB-H10"], blobs["ZSB-H11"]

    gate_g08(g)
    h10_files = gate_h10(h10)
    gate_h11(h11)
    cross_last_touch = gate_cross(g, h10, h11, h10_files)

    led = Ledger()

    # ---------------- forward dossiers ----------------
    union = sorted(set(g["paths"])
                   | {a["path"] for a in g["repo_assets"]}
                   | set(h10_files)
                   | set(h11["files"]))
    paths_out = {}
    for p in union:
        entry = {"producers": {}}

        # ZSB-G08
        if p in g["paths"]:
            led.add("ZSB-G08:path_record:%s" % p, "paths[%s].producers.ZSB-G08.record" % p)
            entry["producers"]["ZSB-G08"] = {
                "present": True,
                "record_kind": "docs_navigation.paths[p] (fenced_code_blocks, "
                               "function_mentions, headings, inline_code_spans, "
                               "links_out, references, tables)",
                "record": g["paths"][p],
            }
        else:
            asset = next((a for a in g["repo_assets"] if a["path"] == p), None)
            if asset is not None:
                led.add("ZSB-G08:repo_asset:%s" % p,
                        "paths[%s].producers.ZSB-G08.record" % p)
                entry["producers"]["ZSB-G08"] = {
                    "present": True,
                    "record_kind": "docs_navigation.repo_assets[]",
                    "record": asset,
                }
            else:
                entry["producers"]["ZSB-G08"] = {"present": False}

        # ZSB-H10
        if p in h10_files:
            keys = sorted(h10_files[p])
            for k in keys:
                led.add("ZSB-H10:declaration:%s" % k,
                        "paths[%s].producers.ZSB-H10.declarations" % p)
            entry["producers"]["ZSB-H10"] = {
                "present": True,
                "record_kind": "declarations_provenance.declarations[<canonical key>]",
                "declaration_keys": keys,
                "declarations": {k: h10["declarations"][k] for k in keys},
                "file_last_touch":
                    h10["declarations"][keys[0]]["provenance"]["file_last_touch"],
            }
        else:
            entry["producers"]["ZSB-H10"] = {"present": False}

        # ZSB-H11
        if p in h11["files"]:
            led.add("ZSB-H11:file_record:%s" % p,
                    "paths[%s].producers.ZSB-H11.file_record" % p)
            h11sec = {
                "present": True,
                "record_kind": "commands_provenance.files[p] (verbatim)",
                "file_record": h11["files"][p],
            }
            sf = next((x for x in h11["cli"]["source_files"] if x["path"] == p), None)
            if sf is not None:
                led.add("ZSB-H11:cli_source_file_record:%s" % p,
                        "paths[%s].producers.ZSB-H11.cli_source_file_record" % p)
                h11sec["cli_source_file_record"] = sf
            fsrec = next((x for x in h11["file_scripts"]["files"]
                          if x["path"] == p), None)
            h11sec["file_script_command"] = \
                "file-script:%s" % p if fsrec is not None else None
            flagsets_here = [x for x in h11["cli"]["flagsets"] if x["file"] == p]
            for x in flagsets_here:
                led.add("ZSB-H11:cli_flagset_record:%s:%s:%s" % (x["file"], x["line"], x["name"]),
                        "paths[%s].producers.ZSB-H11.cli_flagsets" % p)
            h11sec["cli_flagsets"] = sorted(
                flagsets_here,
                key=lambda x: (x["file"], x["line"], x["name"], x["name_kind"]))
            cmds = sorted(
                "cli:%s:%s" % (h11["cli"]["binary"], c["name"])
                for c in h11["cli"]["commands"] if p in c["paths"])
            h11sec["cli_commands"] = cmds
            entry["producers"]["ZSB-H11"] = h11sec
        else:
            entry["producers"]["ZSB-H11"] = {"present": False}

        paths_out[p] = entry

    # ---------------- reverse indices ----------------
    by_fid = {}
    for fid in sorted(g["functions"]):
        led.add("ZSB-G08:function_entry:%s" % fid,
                "reverse_indices.by_function_id[%s].record" % fid)
        fr = g["functions"][fid]
        by_fid[fid] = {
            "paths": sorted(fr["mention_lines"]),
            "doc_mention_count": fr["doc_mention_count"],
            "source_comment_mention_count": fr["source_comment_mention_count"],
            "record": fr,
        }
    by_tok = {}
    for t in sorted(g["reference_tokens"]):
        led.add("ZSB-G08:reference_token:%s" % t,
                "reverse_indices.by_reference_token[%s].record" % t)
        tr = g["reference_tokens"][t]
        by_tok[t] = {
            "paths": sorted(tr["mention_lines"]),
            "mention_count": tr["mention_count"],
            "record": tr,
        }

    def cmd_key(binary, name):
        return "cli:%s:%s" % (binary, name)

    by_cmd = {}
    for c in sorted(h11["cli"]["commands"], key=lambda x: x["name"]):
        k = cmd_key(h11["cli"]["binary"], c["name"])
        led.add("ZSB-H11:cli_command_record:%s" % k,
                "reverse_indices.by_command[%s].record" % k)
        for f in c["flags"]:
            led.add("ZSB-H11:cli_flag_entry:%s:%s:%s" % (k, f["flagset"], f["name"]),
                    "reverse_indices.by_command[%s].record.flags" % k)
        by_cmd[k] = {
            "kind": "cli-command",
            "binary": h11["cli"]["binary"],
            "paths": sorted(set(c["paths"])),
            "no_repo_path": False,
            "record": c,
        }
    for fs in sorted(h11["file_scripts"]["files"], key=lambda x: x["path"]):
        k = "file-script:%s" % fs["path"]
        led.add("ZSB-H11:file_script_record:%s" % fs["path"],
                "reverse_indices.by_command[%s].record" % k)
        by_cmd[k] = {
            "kind": "file-script",
            "binary": None,
            "paths": [fs["path"]],
            "no_repo_path": False,
            "record": fs,
        }
    for ns in sorted(h11["npm_scripts"]["scripts"], key=lambda x: x["name"]):
        k = "npm-script:%s" % ns["name"]
        led.add("ZSB-H11:npm_script_record:%s" % ns["name"],
                "reverse_indices.by_command[%s].record" % k)
        by_cmd[k] = {
            "kind": "npm-script",
            "binary": None,
            "paths": [],
            "no_repo_path": True,
            "no_repo_path_reason": ns["repo_path_provenance"],
            "record": ns,
        }

    # ---------------- records without a repo path ----------------
    rwrp = {
        "ZSB-G08": {"count": 0, "records": [],
                    "note": "every ZSB-G08 record is anchored at an exact "
                            "repo-relative path (paths[], functions[]."
                            "mention_lines keys, reference_tokens[]."
                            "mention_lines keys, repo_assets[].path)"},
        "ZSB-H10": {"count": 0, "records": [],
                    "note": "every ZSB-H10 declaration record is anchored at "
                            "its canonical.position.file exact path; the single "
                            "unmatched G01 cross-reference item is preserved "
                            "verbatim at the top level of repo_path_dossiers.json"},
        "ZSB-H11": {
            "cli_alias_bindings": sorted(h11["cli"]["alias_bindings"],
                                         key=lambda x: (x["alias"], x["canonical"])),
            "npm_bins": sorted(h11["npm_scripts"]["bins"],
                               key=lambda x: x["binary"]),
            "r05_runtime_invocations": sorted(
                h11["classifications"]["zsb_r05_runtime_invocations"]["items"],
                key=lambda x: x["label"]),
            "classification": "CLI alias bindings are command-token mappings, "
                              "npm package bins reference node_modules package "
                              "paths that are not tracked git paths, and "
                              "ZSB-R05 runtime invocations are observations of "
                              "the frozen binary carrying no repo path; none is "
                              "joined by inference",
        },
    }
    for ab in rwrp["ZSB-H11"]["cli_alias_bindings"]:
        led.add("ZSB-H11:cli_alias_binding_record:%s" % ab["alias"],
                "records_without_repo_path.ZSB-H11.cli_alias_bindings")
    for b in rwrp["ZSB-H11"]["npm_bins"]:
        led.add("ZSB-H11:npm_bin_record:%s" % b["binary"],
                "records_without_repo_path.ZSB-H11.npm_bins")
    for it in rwrp["ZSB-H11"]["r05_runtime_invocations"]:
        led.add("ZSB-H11:r05_runtime_invocation_record:%s" % it["label"],
                "records_without_repo_path.ZSB-H11.r05_runtime_invocations")

    um = h10["unmatched_g01_cross_references"]
    for it in um["items"]:
        led.add("ZSB-H10:unmatched_g01_cross_reference_item:%s" % it["canonical_key"],
                "repo_path_dossiers.unmatched_g01_cross_references")

    # ---------------- ledger completeness ----------------
    expected = 0
    expected += len(g["paths"]) + len(g["functions"]) + len(g["reference_tokens"]) \
        + len(g["repo_assets"])
    expected += len(h10["declarations"]) + len(um["items"])
    expected += len(h11["files"]) + len(h11["cli"]["source_files"]) \
        + len(h11["cli"]["commands"]) + len(h11["cli"]["flagsets"]) \
        + len(h11["cli"]["alias_bindings"]) + sum(len(c["flags"]) for c in h11["cli"]["commands"]) \
        + len(h11["file_scripts"]["files"]) + len(h11["npm_scripts"]["scripts"]) \
        + len(h11["npm_scripts"]["bins"]) \
        + len(h11["classifications"]["zsb_r05_runtime_invocations"]["items"])
    if len(led.locations) != expected:
        fail("record ledger incomplete: %d accounted vs %d producer records"
             % (len(led.locations), expected))

    # ---------------- gate 7: inversion equality ----------------
    inv_fid = {}
    for fid, e in by_fid.items():
        for p in e["paths"]:
            inv_fid.setdefault(p, set()).add(fid)
    fwd_fid = {}
    for p, e in paths_out.items():
        g08 = e["producers"].get("ZSB-G08", {})
        rec = g08.get("record") if g08.get("record_kind", "").startswith(
            "docs_navigation.paths") else None
        if rec:
            s = {m["function_id"] for m in rec["function_mentions"]}
            if s:
                fwd_fid[p] = s
    if {p: v for p, v in sorted(inv_fid.items())} != \
            {p: v for p, v in sorted(fwd_fid.items())}:
        bad = sorted(set(inv_fid) | set(fwd_fid))
        for p in bad:
            if inv_fid.get(p, set()) != fwd_fid.get(p, set()):
                fail("by_function_id does not invert the forward dossiers "
                     "exactly at %s (reverse-only %s, forward-only %s)"
                     % (p, sorted(inv_fid.get(p, set()) - fwd_fid.get(p, set())),
                        sorted(fwd_fid.get(p, set()) - inv_fid.get(p, set()))))
        fail("by_function_id inversion path sets differ")

    inv_tok = {}
    for t, e in by_tok.items():
        for p in e["paths"]:
            inv_tok.setdefault(p, set()).add(t)
    fwd_tok = {}
    for p, e in paths_out.items():
        g08 = e["producers"].get("ZSB-G08", {})
        rec = g08.get("record") if g08.get("record_kind", "").startswith(
            "docs_navigation.paths") else None
        if rec:
            s = {r["normalized_token"] for r in rec["references"]}
            if s:
                fwd_tok[p] = s
    if dict(sorted(inv_tok.items())) != dict(sorted(fwd_tok.items())):
        fail("by_reference_token does not invert the forward dossiers exactly")

    inv_cmd = {}
    for k, e in by_cmd.items():
        for p in e["paths"]:
            inv_cmd.setdefault(p, set()).add(k)
    fwd_cmd = {}
    for p, e in paths_out.items():
        h11p = e["producers"].get("ZSB-H11", {})
        if h11p.get("present"):
            keys = set(h11p.get("cli_commands", []))
            if h11p.get("file_script_command"):
                keys.add(h11p["file_script_command"])
            if keys:
                fwd_cmd[p] = keys
    if dict(sorted(inv_cmd.items())) != dict(sorted(fwd_cmd.items())):
        fail("by_command does not invert the forward dossiers exactly")

    # ---------------- counts ----------------
    def presence(producers):
        return tuple(sorted(t for t, v in producers.items() if v.get("present")))

    combo = {}
    for p, e in paths_out.items():
        combo[presence(e["producers"])] = combo.get(presence(e["producers"]), 0) + 1

    counts = {
        "path_accounting": {
            "union_paths_total": len(union),
            "by_producer": {
                "ZSB-G08": sum(1 for p in union if paths_out[p]["producers"]["ZSB-G08"]["present"]),
                "ZSB-H10": sum(1 for p in union if paths_out[p]["producers"]["ZSB-H10"]["present"]),
                "ZSB-H11": sum(1 for p in union if paths_out[p]["producers"]["ZSB-H11"]["present"]),
            },
            "by_producer_combination": {
                "|".join(k): v for k, v in sorted(combo.items())
            },
        },
        "record_ledger": {
            "total_producer_records": len(led.locations),
            "ZSB-G08": {
                "path_records": len(g["paths"]),
                "function_entries": len(g["functions"]),
                "reference_tokens": len(g["reference_tokens"]),
                "repo_assets": len(g["repo_assets"]),
                "total": len(g["paths"]) + len(g["functions"])
                         + len(g["reference_tokens"]) + len(g["repo_assets"]),
            },
            "ZSB-H10": {
                "declarations": len(h10["declarations"]),
                "unmatched_g01_cross_reference_items": len(um["items"]),
                "total": len(h10["declarations"]) + len(um["items"]),
            },
            "ZSB-H11": {
                "file_records": len(h11["files"]),
                "cli_source_file_records": len(h11["cli"]["source_files"]),
                "cli_command_records": len(h11["cli"]["commands"]),
                "cli_flagset_records": len(h11["cli"]["flagsets"]),
                "cli_flag_entries": sum(len(c["flags"]) for c in h11["cli"]["commands"]),
                "cli_alias_binding_records": len(h11["cli"]["alias_bindings"]),
                "file_script_records": len(h11["file_scripts"]["files"]),
                "npm_script_records": len(h11["npm_scripts"]["scripts"]),
                "npm_bin_records": len(h11["npm_scripts"]["bins"]),
                "r05_runtime_invocation_records":
                    len(h11["classifications"]["zsb_r05_runtime_invocations"]["items"]),
                "total": len(h11["files"]) + len(h11["cli"]["source_files"])
                         + len(h11["cli"]["commands"]) + len(h11["cli"]["flagsets"])
                         + len(h11["cli"]["alias_bindings"])
                         + sum(len(c["flags"]) for c in h11["cli"]["commands"])
                         + len(h11["file_scripts"]["files"])
                         + len(h11["npm_scripts"]["scripts"])
                         + len(h11["npm_scripts"]["bins"])
                         + len(h11["classifications"]["zsb_r05_runtime_invocations"]["items"]),
            },
            "ledger_unique": True,
            "ledger_complete": True,
            "ledger_note": "every producer record id is assigned exactly one "
                           "location by construction and verified: path "
                           "dossier (exact path), reverse-index entry, "
                           "records_without_repo_path, or nested inside its "
                           "verbatim command record (cli flag entries); the "
                           "single ZSB-H10 unmatched G01 cross-reference item "
                           "cross-references a declaration already keyed and "
                           "is never double counted",
        },
        "producer_count_agreement": {
            "ZSB-G08": {
                "paths_indexed": [len(g["paths"]), g["counts"]["paths_indexed"]],
                "function_entries": [len(g["functions"]), g["counts"]["function_entries"]],
                "reference_tokens": [len(g["reference_tokens"]), g["counts"]["reference_tokens"]],
                "record_totals": {
                    k: [sum(len(r[k]) for r in g["paths"].values()),
                        g["counts"]["record_totals"][k]]
                    for k in sorted(g["counts"]["record_totals"])
                },
                "agree": True,
            },
            "ZSB-H10": {
                "declarations_carried": [len(h10["declarations"]), h10["counts"]["declarations_carried"]],
                "distinct_declaration_files": [len(h10_files), h10["counts"]["distinct_declaration_files"]],
                "by_declaration_file_join": [
                    {k: sum(1 for r in h10["declarations"].values()
                            if r["provenance"]["g09_file_join"] == k)
                     for k in sorted(h10["counts"]["by_declaration_file_join"])},
                    h10["counts"]["by_declaration_file_join"],
                ],
                "agree": True,
            },
            "ZSB-H11": {
                "distinct_g10_source_paths": [len(h11["files"]), h11["counts"]["distinct_g10_source_paths"]],
                "cli_commands": [len(h11["cli"]["commands"]), h11["counts"]["cli_commands"]],
                "cli_flagsets": [len(h11["cli"]["flagsets"]), h11["counts"]["cli_flagsets"]],
                "cli_flag_entries": [sum(len(c["flags"]) for c in h11["cli"]["commands"]),
                                     h11["counts"]["cli_flag_entries"]],
                "cli_alias_bindings": [len(h11["cli"]["alias_bindings"]), h11["counts"]["cli_alias_bindings"]],
                "cli_source_paths": [len(h11["cli"]["source_files"]), h11["counts"]["cli_source_paths"]],
                "file_scripts": [len(h11["file_scripts"]["files"]), h11["counts"]["file_scripts"]],
                "npm_scripts": [len(h11["npm_scripts"]["scripts"]), h11["counts"]["npm_scripts"]],
                "npm_bins": [len(h11["npm_scripts"]["bins"]), h11["counts"]["npm_bins"]],
                "r05_runtime_invocations": [len(h11["classifications"]["zsb_r05_runtime_invocations"]["items"]),
                                            h11["counts"]["r05_runtime_invocations"]],
                "agree": True,
            },
        },
        "cross_producer_exact_path_facts": {
            "paths_in_both_ZSB-H10_and_ZSB-H11": sorted(cross_last_touch),
            "last_touch_agreement": {p: True for p in sorted(cross_last_touch)},
            "paths_in_all_three_producers": sorted(
                p for p in union
                if paths_out[p]["producers"]["ZSB-G08"]["present"]
                and paths_out[p]["producers"]["ZSB-H10"]["present"]
                and paths_out[p]["producers"]["ZSB-H11"]["present"]),
            "ZSB-G08_identity_facts": "ZSB-G08 declares no blob or commit "
                                      "identity for any path, so no "
                                      "ZSB-G08 cross-producer identity "
                                      "conflict is possible",
        },
        "reverse_index_totals": {
            "by_function_id": len(by_fid),
            "by_reference_token": len(by_tok),
            "by_command": {
                "total": len(by_cmd),
                "cli-command": sum(1 for v in by_cmd.values() if v["kind"] == "cli-command"),
                "file-script": sum(1 for v in by_cmd.values() if v["kind"] == "file-script"),
                "npm-script": sum(1 for v in by_cmd.values() if v["kind"] == "npm-script"),
            },
            "inversion_equality": {
                "by_function_id": "exact",
                "by_reference_token": "exact",
                "by_command": "exact",
            },
        },
        "records_without_repo_path": {
            "ZSB-G08": 0,
            "ZSB-H10": 0,
            "ZSB-H11": len(rwrp["ZSB-H11"]["cli_alias_bindings"])
                       + len(rwrp["ZSB-H11"]["npm_bins"])
                       + len(rwrp["ZSB-H11"]["r05_runtime_invocations"]),
        },
    }

    meta = {
        "task_id": "ZSB-I04",
        "generator": "zcode_docs/tools/ZSB-I04",
        "mailbox_base_commit": mailbox,
        "source_base_commit": SOURCE_BASE,
        "source_base_role": "read-only source base (issue #556 frozen "
                            "contract) used only by source-check.sh spot "
                            "checks; this join consumes frozen mailbox blobs "
                            "only and re-checks nothing about file content",
        "determinism": "output depends only on the frozen input bytes: JSON "
                       "with all object keys sorted, explicit stable sorts "
                       "for every array, indent 2, UTF-8, trailing newline; "
                       "no timestamps, host paths, environment data or "
                       "runtime versions; two fresh isolated runs are "
                       "byte-identical",
        "inputs": [
            {"task": t, "path": p, "role": role,
             "sha256": pin_overrides.get(p, pin)}
            for t, p, pin, role in INPUTS
        ],
        "producers": {
            "ZSB-G08": {
                "artifact_path": INPUTS[0][1],
                "sha256": pin_overrides.get(INPUTS[0][1], INPUTS[0][2]),
                "generator": g["meta"]["generator"],
                "mailbox_base_commit": g["meta"]["mailbox_base_commit"],
                "source_base_commit": g["meta"]["source_base_commit"],
                "source_base_role": g["meta"]["source_base_role"],
            },
            "ZSB-H10": {
                "artifact_path": INPUTS[1][1],
                "sha256": pin_overrides.get(INPUTS[1][1], INPUTS[1][2]),
                "generator": h10["meta"]["generator"],
                "mailbox_base_commit": h10["meta"]["mailbox_base_commit"],
                "source_base_commit": h10["meta"]["source_base_commit"],
                "source_base_commit_role": h10["meta"]["source_base_commit_role"],
                "role": h10["meta"]["role"],
            },
            "ZSB-H11": {
                "artifact_path": INPUTS[2][1],
                "sha256": pin_overrides.get(INPUTS[2][1], INPUTS[2][2]),
                "generator": h11["meta"]["generator"],
                "mailbox_base_commit": h11["meta"]["mailbox_base_commit"],
                "source_base_commit": h11["meta"]["source_base_commit"],
                "source_base_commit_role": h11["meta"]["source_base_commit_role"],
                "execution_policy": h11["meta"]["execution_policy"],
            },
        },
        "join_model": {
            "path_equality": "byte-for-byte repo-relative string equality "
                             "only; no basename, case-folding, prefix or "
                             "similarity join exists in this join",
            "producer_record_preservation": "each producer record is carried "
                                            "verbatim in exactly one location "
                                            "(its exact-path dossier, its "
                                            "reverse-index entry, "
                                            "records_without_repo_path, or "
                                            "nested inside its verbatim "
                                            "command record) with the "
                                            "producer's own provenance "
                                            "attached in meta.producers",
            "explicit_absence": "a producer holding no record for a path is "
                                "recorded as present=false on that path's "
                                "dossier",
            "no_judgment": "no freshness, ownership, completeness, coverage "
                           "or quality claim; navigation index only",
            "guessed_joins": "none",
        },
    }

    dossiers = {
        "counts": counts,
        "meta": meta,
        "paths": paths_out,
        "records_without_repo_path": rwrp,
        "unmatched_g01_cross_references": um,
    }
    reverse = {
        "meta": {
            "task_id": "ZSB-I04",
            "generator": "zcode_docs/tools/ZSB-I04",
            "mailbox_base_commit": mailbox,
            "inputs": meta["inputs"],
            "inversion_contract": "each reverse family maps an exact key to "
                                  "exactly the set of repo-relative paths "
                                  "whose forward dossier holds that key "
                                  "(verified in both directions before any "
                                  "output byte is written)",
            "path_equality": meta["join_model"]["path_equality"],
        },
        "by_function_id": by_fid,
        "by_reference_token": by_tok,
        "by_command": by_cmd,
    }
    return dossiers, reverse


def dump(obj):
    return (json.dumps(obj, sort_keys=True, indent=2,
                       ensure_ascii=False) + "\n").encode("utf-8")


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_DEFAULT)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--pin", action="append", default=[], metavar="PATH=SHA256",
                    help="gate-test only: re-pin one input path to a new "
                         "sha256 so structural gates can be exercised on "
                         "deliberately tampered content")
    args = ap.parse_args()

    pin_overrides = {}
    for spec in args.pin:
        if "=" not in spec:
            fail("--pin expects PATH=SHA256, got %r" % spec)
        p, s = spec.split("=", 1)
        pin_overrides[p] = s

    git(args.repo, "rev-parse", "--git-dir")  # gate 1: is a git work tree
    git(args.repo, "cat-file", "-e", args.mailbox + "^{commit}")

    dossiers, reverse = build(args.repo, args.mailbox, pin_overrides)

    os.makedirs(args.out_dir, exist_ok=True)
    for name, obj in (("repo_path_dossiers.json", dossiers),
                      ("reverse_indices.json", reverse)):
        tmp = os.path.join(args.out_dir, name + ".tmp")
        with open(tmp, "wb") as f:
            f.write(dump(obj))
        os.replace(tmp, os.path.join(args.out_dir, name))
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateFail as e:
        print(str(e), file=sys.stderr)
        sys.exit(1)
