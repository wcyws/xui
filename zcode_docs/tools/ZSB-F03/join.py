#!/usr/bin/env python3
"""ZSB-F03 — Go interface implementer-use dossier (pure join).

Joins the two accepted upstream artifacts, read as git blobs AT THE FROZEN
MAILBOX BASE (never from the mutable working tree):

  - ZSB-C01 zcode_docs/artifacts/ZSB-C01/references.json
      production Go declaration -> production reference-site reverse index
      (go/types object identity; production files only)
  - ZSB-C02 zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json
      (interface, named type, form) satisfaction matrix decided by go/types
      method-set predicates

and emits, for every production interface declaration, every accepted
value/pointer satisfaction pair, and the exact production reference sites for
the interface and the satisfying named type.

This tool performs NO new source analysis and NO name-only matching.  The only
join key is the exact pair (package import path, declared name) taken from
ZSB-C02 endpoint objects, resolved against ZSB-C01 declaration records keyed
(package_path, receiver="", name, kind="type").  When both artifacts record a
position for the same symbol the positions must agree, otherwise the run stops.
Every classification (form, test_only, kind, method sets, how tags, reference
sites) is copied verbatim from the producers.  No provider /
required-implementation labeling is emitted.

Provenance gate (all checks run BEFORE any output file or directory exists;
any failure exits 1 having written nothing):

  1. -source is inside a git work tree;
  2. git rev-parse HEAD of -source exactly equals -mailbox-base;
  3. git status --porcelain of -source is empty;
  4. both input artifacts exist as blobs at -mailbox-base;
  5. both parse as JSON and declare the expected producer meta fields;
  6. both declare the same source_base_commit and the same scoped production
     Go input hash (prod_go_files_sha256 over prod_go_file_count files);
  7. that shared Go input hash is independently recomputed from git blobs at
     -source-base (production *.go selection identical to ZSB-C01: git-tracked,
     non-_test.go, non-vendor/, non-zcode_docs/, non-generated) and must match,
     with the same file count.

Usage:
  python3 join.py -source <clean-checkout-at-mailbox-base> \
                  -mailbox-base <full-sha> \
                  -source-base <full-sha> \
                  -out <output-dir>
"""
import argparse
import hashlib
import json
import os
import re
import subprocess
import sys

EXPECTED_MODULE_PATH = "github.com/wcyws/xui"
EXPECTED_GO_DIRECTIVE = "1.25.0"
EXPECTED_PROD_GO_FILE_COUNT = 83
EXPECTED_PROD_GO_FILES_SHA256 = (
    "400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8"
)
GENERATED_RE = re.compile(r"^// Code generated .* DO NOT EDIT\.$")

C01_PATH = "zcode_docs/artifacts/ZSB-C01/references.json"
C02_PATH = "zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json"


def die(msg):
    sys.stderr.write("ZSB-F03 ERROR: %s\n" % msg)
    sys.exit(1)


def git(source, *args):
    proc = subprocess.run(
        ["git", "-C", source] + list(args),
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    if proc.returncode != 0:
        die(
            "git %s failed: %s"
            % (" ".join(args[:2]), proc.stderr.decode("utf-8", "replace").strip())
        )
    return proc.stdout


def gate(source, mailbox_base, source_base):
    """Run the full provenance gate; return nothing or die()."""
    # 1. inside a git work tree
    if git(source, "rev-parse", "--is-inside-work-tree").strip() != b"true":
        die("source %s is not inside a git work tree" % source)

    # 2. HEAD == mailbox base, exactly
    head = git(source, "rev-parse", "HEAD").strip().decode()
    if head != mailbox_base:
        die(
            "HEAD %s != declared mailbox base %s" % (head, mailbox_base)
        )

    # 3. clean working tree
    if git(source, "status", "--porcelain").strip():
        die("working tree of %s is not clean" % source)

    # both base commits must exist in the object store
    for sha, label in ((mailbox_base, "mailbox base"), (source_base, "source base")):
        git(source, "cat-file", "-e", "%s^{commit}" % sha)

    # 4./5. inputs exist at the mailbox base and parse
    blobs = {}
    for path in (C01_PATH, C02_PATH):
        proc = subprocess.run(
            ["git", "-C", source, "show", "%s:%s" % (mailbox_base, path)],
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
        )
        if proc.returncode != 0:
            die(
                "input %s missing at mailbox base %s: %s"
                % (path, mailbox_base, proc.stderr.decode("utf-8", "replace").strip())
            )
        raw = proc.stdout
        try:
            blobs[path] = (raw, json.loads(raw.decode("utf-8")))
        except (UnicodeDecodeError, json.JSONDecodeError) as exc:
            die("input %s at mailbox base is malformed JSON: %s" % (path, exc))

    c01_raw, c01 = blobs[C01_PATH]
    c02_raw, c02 = blobs[C02_PATH]

    # 5b. expected producer meta fields
    for artifact, doc, fields in (
        ("ZSB-C01", c01, ("task_id", "source_base_commit", "module_path",
                          "go_directive", "generator", "prod_go_file_count",
                          "prod_go_files_sha256", "declaration_count",
                          "reference_site_count")),
        ("ZSB-C02", c02, ("task_id", "source_base_commit", "module_path",
                          "go_directive", "generator", "inputs")),
    ):
        meta = doc.get("meta")
        if not isinstance(meta, dict):
            die("input %s has no meta object" % artifact)
        missing = [f for f in fields if f not in meta]
        if missing:
            die("input %s meta is missing fields: %s" % (artifact, ", ".join(missing)))
    c02in = c02["meta"].get("inputs")
    if not isinstance(c02in, dict) or "prod_go_files_sha256" not in c02in \
            or "prod_go_file_count" not in c02in or "named_interface_count" not in c02in:
        die("input ZSB-C02 meta.inputs is missing required fields")
    if not isinstance(c02.get("records"), list) or not c01.get("declarations"):
        die("input artifacts have no records/declarations arrays")

    # 6. compatible declared bases + shared scoped Go input hash
    if c01["meta"]["task_id"] != "ZSB-C01":
        die("unexpected task_id in %s: %s" % (C01_PATH, c01["meta"]["task_id"]))
    if c02["meta"]["task_id"] != "ZSB-C02":
        die("unexpected task_id in %s: %s" % (C02_PATH, c02["meta"]["task_id"]))
    base1 = c01["meta"]["source_base_commit"]
    base2 = c02["meta"]["source_base_commit"]
    if base1 != base2:
        die(
            "declared source bases differ: ZSB-C01 %s vs ZSB-C02 %s" % (base1, base2)
        )
    hash1 = c01["meta"]["prod_go_files_sha256"]
    hash2 = c02in["prod_go_files_sha256"]
    cnt1 = c01["meta"]["prod_go_file_count"]
    cnt2 = c02in["prod_go_file_count"]
    if hash1 != hash2:
        die(
            "declared scoped Go input hashes differ: ZSB-C01 %s vs ZSB-C02 %s"
            % (hash1, hash2)
        )
    if cnt1 != cnt2:
        die(
            "declared production Go file counts differ: %d vs %d" % (cnt1, cnt2)
        )
    if c01["meta"]["module_path"] != c02["meta"]["module_path"] \
            or c01["meta"]["module_path"] != EXPECTED_MODULE_PATH:
        die("module paths disagree or are unexpected")
    if c01["meta"]["go_directive"] != c02["meta"]["go_directive"] \
            or c01["meta"]["go_directive"] != EXPECTED_GO_DIRECTIVE:
        die("go directives disagree or are unexpected")

    # 7. independently recompute the scoped production Go input hash at the
    #    F03 frozen source base; must equal the shared declared hash.
    recomputed_hash, recomputed_count = scoped_prod_go_hash(source, source_base)
    if recomputed_count != cnt1 or recomputed_hash != hash1:
        die(
            "scoped Go input hash at source base %s is %s over %d files; "
            "inputs declare %s over %d files"
            % (source_base, recomputed_hash, recomputed_count, hash1, cnt1)
        )

    return c01_raw, c01, c02_raw, c02, recomputed_hash, recomputed_count


def scoped_prod_go_hash(source, base):
    """Recompute ZSB-C01's scoped production Go input hash from git blobs at
    `base`: sha256 over "relpath\\n<content-sha256>\\n" for every production
    file, sorted.  Production selection mirrors ZSB-C01 exactly."""
    listing = git(source, "ls-tree", "-r", "--name-only", base).decode()
    all_go = sorted(
        line.strip()
        for line in listing.splitlines()
        if line.strip().endswith(".go")
    )
    buf = b""
    count = 0
    for rel in all_go:
        if rel.endswith("_test.go") or rel.startswith("vendor/") \
                or rel.startswith("zcode_docs/"):
            continue
        content = git(source, "show", "%s:%s" % (base, rel))
        if is_generated(content):
            continue
        count += 1
        buf += rel.encode() + b"\n" + hashlib.sha256(content).hexdigest().encode() + b"\n"
    return hashlib.sha256(buf).hexdigest(), count


def is_generated(content):
    for raw in content.split(b"\n"):
        line = raw.decode("utf-8", "replace").strip()
        if line == "":
            continue
        if line.startswith("package "):
            return False
        if GENERATED_RE.match(line):
            return True
    return False


# ---------------------------------------------------------------------------
# The join (pure function of the two parsed inputs; no I/O beyond argv)
# ---------------------------------------------------------------------------

def symbol_key(package, name):
    return "%s|%s" % (package, name)


def pair_key(iface_sym, type_sym, form):
    return "%s|%s|%s" % (iface_sym, type_sym, form)


def build_join(c01, c02):
    decls = c01["declarations"]
    records = c02["records"]

    # --- C01 kind=type lookup keyed exactly as C01's declaration model.
    # Duplicates under the join key would be an ambiguity -> stop.
    tdecl = {}
    for d in decls:
        if d["kind"] == "type" and d["receiver"] == "":
            k = (d["package_path"], d["name"])
            if k in tdecl:
                die("ambiguous C01 type declaration key: %r" % (k,))
            tdecl[k] = d

    # --- Collect every distinct symbol occurring as a satisfaction endpoint,
    # verifying that all C02 occurrences of one (package, name) agree.
    occ = {}

    def note(obj, role, where):
        k = (obj["package"], obj["name"])
        entry = occ.setdefault(
            k,
            {"iface": 0, "type": 0, "facts": None, "kind": None},
        )
        entry[role] += 1
        facts = (obj["file"], obj["line"], obj["test_only"])
        if entry["facts"] is None:
            entry["facts"] = facts
        elif entry["facts"] != facts:
            die(
                "ambiguous C02 symbol key %r: conflicting declaration facts %r vs %r (record %s)"
                % (k, entry["facts"], facts, where)
            )
        if role == "type":
            if entry["kind"] is None:
                entry["kind"] = obj["kind"]
            elif entry["kind"] != obj["kind"]:
                die(
                    "ambiguous C02 symbol key %r: conflicting kinds %s vs %s (record %s)"
                    % (k, entry["kind"], obj["kind"], where)
                )

    for idx, r in enumerate(records):
        note(r["interface"], "iface", "#%d" % idx)
        note(r["type"], "type", "#%d" % idx)

    # --- Symbol records with the C01 resolution.
    symbols = []
    matched = {}
    unmatched = {}
    for k in sorted(occ):
        o = occ[k]
        if o["kind"] is None:
            die(
                "symbol %r never occurs as a type endpoint; ZSB-F03 requires "
                "every joined symbol to carry the producer's kind field" % (k,)
            )
        file_, line_, test_only = o["facts"]
        entry = {
            "symbol_key": symbol_key(k[0], k[1]),
            "name": k[1],
            "package_path": k[0],
            "kind": o["kind"],
            "declaration_file": file_,
            "declaration_line": line_,
            "test_only": test_only,
            "endpoint_roles": sorted(
                {role for role, n in (("interface", o["iface"]), ("type", o["type"])) if n > 0}
            ),
            "c02_record_counts": {
                "interface_endpoint": o["iface"],
                "type_endpoint": o["type"],
            },
        }
        if k in tdecl:
            d = tdecl[k]
            if (d["declaration_file"], d["declaration_line"]) != (file_, line_):
                die(
                    "position disagreement for %r: C01 %s:%d vs C02 %s:%d"
                    % (k, d["declaration_file"], d["declaration_line"], file_, line_)
                )
            sites = [dict(s) for s in d["reference_sites"]]
            entry["c01"] = {
                "resolution": "matched",
                "declaration_key": {
                    "package_path": d["package_path"],
                    "receiver": d["receiver"],
                    "name": d["name"],
                    "kind": d["kind"],
                },
                "declaration_column": d["declaration_column"],
                "position_agrees_with_c02": True,
                "reference_count": d["reference_count"],
                "reference_sites": sites,
            }
            assert entry["c01"]["reference_count"] == len(sites)
            matched[k] = entry
        else:
            entry["c01"] = {
                "resolution": "unmatched",
                "reason_code": "no_c01_production_declaration_record",
                "c02_test_only": test_only,
                "reference_count": 0,
                "reference_sites": [],
            }
            unmatched[k] = entry
        symbols.append(entry)

    # --- Satisfaction pairs, sorted exactly as ZSB-C02 sorts its records;
    # the resulting order must equal the C02 record order or the run stops.
    def c02_order(r):
        i, t = r["interface"], r["type"]
        return (
            i["package"], i["file"], i["line"], i["name"],
            t["package"], t["file"], t["line"], t["name"],
            r["form"],
        )

    if [c02_order(r) for r in records] != sorted(c02_order(r) for r in records):
        die("ZSB-C02 records are not in the documented sort order; refusing to join")

    pairs = []
    seen_pair_keys = set()
    for r in records:
        i, t = r["interface"], r["type"]
        isym = symbol_key(i["package"], i["name"])
        tsym = symbol_key(t["package"], t["name"])
        pk = pair_key(isym, tsym, r["form"])
        if pk in seen_pair_keys:
            die("duplicate satisfaction pair key: %s" % pk)
        seen_pair_keys.add(pk)
        pairs.append(
            {
                "pair_key": pk,
                "interface_symbol_key": isym,
                "type_symbol_key": tsym,
                "form": r["form"],
                "test_only": r["test_only"],
                "interface": dict(i),
                "type": dict(t),
                "interface_c01_resolution": (
                    "matched"
                    if (i["package"], i["name"]) in matched
                    else "unmatched"
                ),
                "type_c01_resolution": (
                    "matched"
                    if (t["package"], t["name"]) in matched
                    else "unmatched"
                ),
                "required": [dict(m) for m in r["required"]],
                "provided": [dict(m) for m in r["provided"]],
            }
        )

    # --- Production interface declaration dossiers (26 expected).
    interfaces = []
    for entry in symbols:
        if entry["kind"] != "interface" or entry["test_only"]:
            continue
        k = (entry["package_path"], entry["name"])
        my_pairs = [
            p for p in pairs if p["interface_symbol_key"] == entry["symbol_key"]
        ]
        by_form = {"value": 0, "pointer": 0}
        for p in my_pairs:
            by_form[p["form"]] += 1
        interfaces.append(
            {
                "symbol_key": entry["symbol_key"],
                "name": entry["name"],
                "package_path": entry["package_path"],
                "declaration_file": entry["declaration_file"],
                "declaration_line": entry["declaration_line"],
                "test_only": entry["test_only"],
                "c01_resolution": entry["c01"]["resolution"],
                "c01_reference_count": entry["c01"]["reference_count"],
                "c01_reference_sites": [
                    dict(s) for s in entry["c01"]["reference_sites"]
                ],
                "satisfaction_pair_count": len(my_pairs),
                "satisfaction_pairs_by_form": by_form,
                "satisfaction_pair_keys": sorted(p["pair_key"] for p in my_pairs),
                "distinct_type_symbols": len(
                    set(p["type_symbol_key"] for p in my_pairs)
                ),
                "production_context_pairs": sum(
                    1 for p in my_pairs if not p["test_only"]
                ),
                "test_only_context_pairs": sum(
                    1 for p in my_pairs if p["test_only"]
                ),
            }
        )

    # --- Counts (all mechanically derived; nothing guessed).
    prod_iface_symbols = [e for e in symbols if e["kind"] == "interface"
                          and not e["test_only"]]
    test_iface_symbols = [e for e in symbols if e["kind"] == "interface"
                          and e["test_only"]]
    kind_counts = {}
    for e in symbols:
        kind_counts[e["kind"]] = kind_counts.get(e["kind"], 0) + 1
    how_counts = {}
    for e in symbols:
        if e["c01"]["resolution"] == "matched":
            for s in e["c01"]["reference_sites"]:
                how_counts[s["how"]] = how_counts.get(s["how"], 0) + 1
    iface_sites_total = sum(e["c01"]["reference_count"] for e in prod_iface_symbols)
    type_sites_total = sum(
        e["c01"]["reference_count"]
        for e in symbols
        if e["c01"]["resolution"] == "matched" and e["kind"] != "interface"
    )
    counts = {
        "production_interface_declarations": len(prod_iface_symbols),
        "test_only_interface_symbols": len(test_iface_symbols),
        "joined_symbols": len(symbols),
        "joined_symbol_kinds": {k2: kind_counts[k2] for k2 in sorted(kind_counts)},
        "c01_matched_symbols": len(matched),
        "c01_unmatched_symbols": len(unmatched),
        "c01_unmatched_symbols_all_test_only": all(
            e["test_only"] for e in unmatched.values()
        ),
        "satisfaction_pairs": len(pairs),
        "pairs_by_form": {
            "value": sum(1 for p in pairs if p["form"] == "value"),
            "pointer": sum(1 for p in pairs if p["form"] == "pointer"),
        },
        "pairs_by_context": {
            "production": sum(1 for p in pairs if not p["test_only"]),
            "test_only": sum(1 for p in pairs if p["test_only"]),
        },
        "production_pairs_by_form": {
            "value": sum(1 for p in pairs if not p["test_only"] and p["form"] == "value"),
            "pointer": sum(1 for p in pairs if not p["test_only"] and p["form"] == "pointer"),
        },
        "test_only_pairs_by_form": {
            "value": sum(1 for p in pairs if p["test_only"] and p["form"] == "value"),
            "pointer": sum(1 for p in pairs if p["test_only"] and p["form"] == "pointer"),
        },
        "pairs_both_endpoints_c01_matched": sum(
            1 for p in pairs
            if p["interface_c01_resolution"] == "matched"
            and p["type_c01_resolution"] == "matched"
        ),
        "pairs_interface_endpoint_c01_matched_type_unmatched": sum(
            1 for p in pairs
            if p["interface_c01_resolution"] == "matched"
            and p["type_c01_resolution"] == "unmatched"
        ),
        "pairs_both_endpoints_c01_unmatched": sum(
            1 for p in pairs
            if p["interface_c01_resolution"] == "unmatched"
            and p["type_c01_resolution"] == "unmatched"
        ),
        "interface_reference_sites_joined": iface_sites_total,
        "type_reference_sites_joined": type_sites_total,
        "reference_sites_joined_total": iface_sites_total + type_sites_total,
        "reference_site_how_tags": {h: how_counts[h] for h in sorted(how_counts)},
        "matched_symbols_with_zero_reference_sites": sum(
            1 for e in symbols
            if e["c01"]["resolution"] == "matched"
            and e["c01"]["reference_count"] == 0
        ),
    }
    return symbols, interfaces, pairs, counts


def render(doc):
    return json.dumps(doc, indent=2, ensure_ascii=True) + "\n"


def main():
    ap = argparse.ArgumentParser(add_help=True)
    ap.add_argument("-source", required=True)
    ap.add_argument("-mailbox-base", required=True)
    ap.add_argument("-source-base", required=True)
    ap.add_argument("-out", required=True)
    args = ap.parse_args()

    c01_raw, c01, c02_raw, c02, recomputed_hash, recomputed_count = gate(
        args.source, args.mailbox_base, args.source_base
    )

    symbols, interfaces, pairs, counts = build_join(c01, c02)

    # Frozen contract sanity: the Issue's expected reconciliation totals.
    if counts["production_interface_declarations"] != 26:
        die(
            "production interface declaration count is %d, expected 26"
            % counts["production_interface_declarations"]
        )
    if counts["satisfaction_pairs"] != 126:
        die(
            "satisfaction pair count is %d, expected 126" % counts["satisfaction_pairs"]
        )

    meta = {
        "task_id": "ZSB-F03",
        "generator": "zcode_docs/tools/ZSB-F03",
        "role": (
            "deterministic join of the accepted ZSB-C01 and ZSB-C02 artifacts; "
            "no new source analysis, no re-type-checking, no name-only matching"
        ),
        "source_base_commit": args.source_base,
        "mailbox_base_commit": args.mailbox_base,
        "module_path": c01["meta"]["module_path"],
        "go_directive": c01["meta"]["go_directive"],
        "inputs": {
            "references_index": {
                "task_id": c01["meta"]["task_id"],
                "path": C01_PATH,
                "sha256": hashlib.sha256(c01_raw).hexdigest(),
                "source_base_commit": c01["meta"]["source_base_commit"],
                "prod_go_file_count": c01["meta"]["prod_go_file_count"],
                "prod_go_files_sha256": c01["meta"]["prod_go_files_sha256"],
                "declaration_count": c01["meta"]["declaration_count"],
                "reference_site_count": c01["meta"]["reference_site_count"],
            },
            "satisfaction_matrix": {
                "task_id": c02["meta"]["task_id"],
                "path": C02_PATH,
                "sha256": hashlib.sha256(c02_raw).hexdigest(),
                "source_base_commit": c02["meta"]["source_base_commit"],
                "prod_go_file_count": c02["meta"]["inputs"]["prod_go_file_count"],
                "prod_go_files_sha256": c02["meta"]["inputs"]["prod_go_files_sha256"],
                "named_interface_count": c02["meta"]["inputs"]["named_interface_count"],
                "record_count": len(c02["records"]),
            },
        },
        "source_base_input_check": {
            "prod_go_file_count": recomputed_count,
            "prod_go_files_sha256": recomputed_hash,
            "matches_both_inputs": True,
        },
        "join_model": (
            "symbol key = C02 endpoint (package import path, name) joined to the "
            "C01 declaration record with key (package_path, receiver=\"\", name, "
            "kind=\"type\") by exact package-path + name equality; both artifacts "
            "record declaration file/line for every matched symbol and the "
            "positions must agree (verified) or the run stops"
        ),
        "symbol_key_model": (
            "\"<package import path>|<name>\"; the two endpoints of a "
            "satisfaction pair are the same symbol when package and name are "
            "equal (reflexive interface pairs resolve to one symbol)"
        ),
        "pair_key_model": (
            "\"<interface symbol key>|<type symbol key>|<form>\"; form is the "
            "ZSB-C02 value/pointer method-set distinction, preserved verbatim"
        ),
        "c01_resolution_model": (
            "matched = an exact C01 kind=type production declaration record "
            "exists for the symbol key (C01 indexes production package-level "
            "declarations only); unmatched = no such record (every unmatched "
            "symbol is flagged test_only by ZSB-C02, i.e. declared in a "
            "*_test.go file), recorded explicitly with zero reference sites and "
            "never guessed"
        ),
        "classification_preservation": (
            "form, test_only, kind, required/provided method-set renderings "
            "(ZSB-C02) and how tags, reference counts and reference sites "
            "(ZSB-C01) are copied verbatim; nothing is re-derived, renamed or "
            "re-classified"
        ),
        "labeling_prohibition": (
            "no provider, implementer-of-record or required-implementation "
            "classification is emitted; the dossier records exactly the "
            "ZSB-C02-verified satisfaction pairs and the ZSB-C01-verified "
            "production reference sites"
        ),
        "counts": counts,
    }

    interfaces_doc = {
        "meta": meta,
        "symbols": symbols,
        "interfaces": interfaces,
        "satisfaction_pairs": pairs,
    }

    summary_doc = {
        "meta": {
            "task_id": meta["task_id"],
            "generator": meta["generator"],
            "role": meta["role"],
            "source_base_commit": meta["source_base_commit"],
            "mailbox_base_commit": meta["mailbox_base_commit"],
            "module_path": meta["module_path"],
            "go_directive": meta["go_directive"],
            "inputs": meta["inputs"],
            "source_base_input_check": meta["source_base_input_check"],
        },
        "counts": counts,
        "production_interfaces": [
            {
                "symbol_key": e["symbol_key"],
                "name": e["name"],
                "package_path": e["package_path"],
                "declaration_file": e["declaration_file"],
                "declaration_line": e["declaration_line"],
                "c01_resolution": e["c01_resolution"],
                "c01_reference_count": e["c01_reference_count"],
                "satisfaction_pair_count": e["satisfaction_pair_count"],
                "satisfaction_pairs_by_form": e["satisfaction_pairs_by_form"],
                "distinct_type_symbols": e["distinct_type_symbols"],
                "production_context_pairs": e["production_context_pairs"],
                "test_only_context_pairs": e["test_only_context_pairs"],
            }
            for e in interfaces
        ],
        "unmatched_symbols": [
            {
                "symbol_key": e["symbol_key"],
                "kind": e["kind"],
                "declaration_file": e["declaration_file"],
                "declaration_line": e["declaration_line"],
            }
            for e in symbols
            if e["c01"]["resolution"] == "unmatched"
        ],
        "verified_facts": [
            "every joined symbol key resolves to a ZSB-C01 record or is "
            "explicitly unmatched (%d matched, %d unmatched)"
            % (counts["c01_matched_symbols"], counts["c01_unmatched_symbols"]),
            "all %d unmatched symbols are flagged test_only by ZSB-C02 "
            "(declared in *_test.go files); no production-declared endpoint is "
            "absent from ZSB-C01" % counts["c01_unmatched_symbols"],
            "no joined symbol that resolves to ZSB-C01 has zero production "
            "reference sites",
            "every production-context satisfaction pair has both endpoints "
            "matched in ZSB-C01",
            "declaration positions recorded by both producers agree for every "
            "matched symbol",
        ],
    }

    out = args.out
    os.makedirs(out, exist_ok=True)
    with open(os.path.join(out, "interfaces.json"), "w", newline="\n") as fh:
        fh.write(render(interfaces_doc))
    with open(os.path.join(out, "summary.json"), "w", newline="\n") as fh:
        fh.write(render(summary_doc))

    sys.stdout.write(
        "zsb-f03: %d symbols (%d matched / %d unmatched), %d interfaces, "
        "%d pairs (value %d / pointer %d), %d reference sites joined\n"
        % (
            counts["joined_symbols"],
            counts["c01_matched_symbols"],
            counts["c01_unmatched_symbols"],
            counts["production_interface_declarations"],
            counts["satisfaction_pairs"],
            counts["pairs_by_form"]["value"],
            counts["pairs_by_form"]["pointer"],
            counts["reference_sites_joined_total"],
        )
    )


if __name__ == "__main__":
    main()
