#!/usr/bin/env python3
"""ZSB-G03 — Go interface consistency cross-index.

Deterministic mechanical cross-index (python3 stdlib only; no Go toolchain,
no network, no product dependencies) of two accepted mailbox artifacts:

  * ZSB-F03 `zcode_docs/artifacts/ZSB-F03/interfaces.json` — the accepted
    interface implementer/use dossier (95 joined symbols, 27 interface
    identities, 126 ZSB-C02 satisfaction pairs);
  * ZSB-F14 `zcode_docs/artifacts/ZSB-F14/types.json` — the accepted Go type
    navigation bundle (163 canonical named-type/interface dossiers).

No new source analysis is performed. Every emitted fact is either copied
verbatim from one of the two inputs or is an exact set difference between
them under the identity model below. Mismatches are mechanical set
differences only — never correctness, quality, ownership or architecture
judgments.

Identity model (no join is ever made by name alone):
  * a ZSB-F03 symbol joins a ZSB-F14 canonical key only on exact
    `package_path` + `name` equality, and the join additionally requires
    exact declaration `file` + `line` agreement and `kind` agreement
    (a disagreement is a hard stop: the identifier is not stable, so the
    run writes no output);
  * a satisfaction pair joins only on exact interface-side identity
    (package, name, file, line) + type-side identity (package, name, file,
    line) + form;
  * there is no fallback join; identities present in one artifact and not
    the other are emitted verbatim as explicit absent/unmatched records.

Provenance gate (runs before any output byte; any failure = exit 1, no
output written):
  1. the repo is a git work tree, the frozen mailbox-base commit exists,
     and each input path's blob at the mailbox-base commit hashes to its
     frozen sha256 (the mailbox-base content IS the frozen content);
  2. each on-disk input file exists and hashes to the same frozen sha256
     and parses as JSON;
  3. each input is internally consistent (every declared count in its
     meta/counts block is recomputed from its records; duplicate identity
     keys inside a joinable set are a hard stop);
  4. the two inputs are join-compatible (identical module_path and
     go_directive; identical declared ZSB-C02 pair record count).

Determinism: outputs depend only on the frozen input bytes — JSON with
sorted keys, an explicit stable sort rule for every emitted array, no
timestamps, no host paths, no environment data. Two runs produce
byte-identical files.

Usage:
  join.py [--repo <repo-root>] [--out-dir <dir>]
"""

import argparse
import hashlib
import json
import os
import subprocess
import sys

TASK_ID = "ZSB-G03"
GENERATOR = "zcode_docs/tools/ZSB-G03"
SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
MAILBOX_BASE_COMMIT = "ca797b86661a501ec52a2206d69280186d3ec42c"

F03_PATH = "zcode_docs/artifacts/ZSB-F03/interfaces.json"
F03_SHA = "f7bec316e8f6f4dd7fa3ba08cf826af082059b0ecf5999a549feb2e767c8d78e"
F14_PATH = "zcode_docs/artifacts/ZSB-F14/types.json"
F14_SHA = "7b9f246660f0b3a89a298b85f683c013b38d715d477a14e6435bb16c156beed2"

OUTPUT_FILES = ("interfaces.json", "test_only.json", "mismatches.json", "summary.json")

IDENTITY_MODEL = (
    "a ZSB-F03 symbol joins a ZSB-F14 canonical key only on exact "
    "package_path + name equality plus exact declaration file + line "
    "agreement and kind agreement (a disagreement is a hard stop with no "
    "output); a satisfaction pair joins only on exact interface-side "
    "identity (package, name, file, line) + type-side identity (package, "
    "name, file, line) + form; no join is made by name alone and there is "
    "no fallback join; identities present in only one artifact are emitted "
    "verbatim as explicit absent records"
)
CLASSIFICATION_PRESERVATION = (
    "form, test_only, kind, endpoint roles, c01 resolution flags, "
    "required/provided method sets, present_in lists, declared pair counts "
    "and reference-site facts are copied verbatim from the producers; "
    "nothing is re-derived, renamed or re-classified by this cross-index"
)
MISMATCH_MODEL = (
    "every entry in mismatches.json is a mechanical set difference between "
    "the two accepted artifacts under meta.identity_model, recorded with "
    "verbatim facts from both sides; no entry states or implies a "
    "correctness, quality, ownership, provider, consumer, layering or "
    "architecture judgment about either artifact or the source"
)
DETERMINISM = (
    "output depends only on the frozen input bytes: JSON with sorted keys, "
    "an explicit stable sort rule for every emitted array (producer arrays "
    "copied verbatim keep producer order), no timestamps, no host paths, "
    "no environment data; two runs produce byte-identical files"
)


def fail(message):
    sys.stderr.write("ZSB-G03 gate/join failure: %s\n" % message)
    sys.exit(1)


def sha256_bytes(data):
    return hashlib.sha256(data).hexdigest()


def git(repo, *args):
    proc = subprocess.run(
        ["git", "-C", repo] + list(args),
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    if proc.returncode != 0:
        fail("git %s failed: %s" % (" ".join(args[:2]), proc.stderr.decode("utf-8", "replace").strip()))
    return proc.stdout


# ---------------------------------------------------------------------------
# Provenance gate
# ---------------------------------------------------------------------------

def load_input(repo, path, frozen_sha):
    """Disk + mailbox-blob hash check, then JSON parse. Returns the document."""
    disk = os.path.join(repo, path)
    if not os.path.isfile(disk):
        fail("input missing on disk: %s" % path)
    with open(disk, "rb") as fh:
        data = fh.read()
    if sha256_bytes(data) != frozen_sha:
        fail("input sha256 mismatch on disk: %s (got %s, want %s)" % (path, sha256_bytes(data), frozen_sha))
    blob = git(repo, "show", "%s:%s" % (MAILBOX_BASE_COMMIT, path))
    blob_sha = sha256_bytes(blob)
    if blob_sha != frozen_sha:
        fail(
            "input sha256 mismatch at mailbox base %s: %s (got %s, want %s)"
            % (MAILBOX_BASE_COMMIT, path, blob_sha, frozen_sha)
        )
    try:
        return json.loads(data.decode("utf-8"))
    except ValueError as exc:
        fail("input does not parse as JSON: %s (%s)" % (path, exc))


def run_gate(repo, f03, f14):
    """Steps 3 and 4 of the gate: internal consistency + join compatibility."""
    symbols = f03["symbols"]
    interfaces = f03["interfaces"]
    pairs = f03["satisfaction_pairs"]
    counts = f03["meta"]["counts"]

    # --- ZSB-F03 internal consistency -------------------------------------
    if not isinstance(symbols, list) or not isinstance(interfaces, list) or not isinstance(pairs, list):
        fail("ZSB-F03 top-level record arrays malformed")

    sym_by_key = {}
    for s in symbols:
        key = s["symbol_key"]
        if key in sym_by_key:
            fail("ZSB-F03 duplicate symbol_key %s" % key)
        if key != "%s|%s" % (s["package_path"], s["name"]):
            fail("ZSB-F03 symbol_key not package|name for %s" % key)
        sym_by_key[key] = s
    if counts["joined_symbols"] != len(symbols):
        fail("ZSB-F03 counts.joined_symbols != len(symbols)")
    kind_counter = {}
    for s in symbols:
        kind_counter[s["kind"]] = kind_counter.get(s["kind"], 0) + 1
    if kind_counter != counts["joined_symbol_kinds"]:
        fail("ZSB-F03 counts.joined_symbol_kinds does not recompute")

    matched = [s for s in symbols if s["c01"]["resolution"] == "matched"]
    unmatched = [s for s in symbols if s["c01"]["resolution"] == "unmatched"]
    if len(matched) != counts["c01_matched_symbols"] or len(unmatched) != counts["c01_unmatched_symbols"]:
        fail("ZSB-F03 c01 matched/unmatched counts do not recompute")
    for s in matched:
        if s["test_only"]:
            fail("ZSB-F03 c01 matched symbol flagged test_only: %s" % s["symbol_key"])
        rc = s["c01"]["reference_count"]
        if rc != len(s["c01"]["reference_sites"]):
            fail("ZSB-F03 reference_count != len(reference_sites): %s" % s["symbol_key"])
    for s in unmatched:
        if not s["test_only"]:
            fail("ZSB-F03 c01 unmatched symbol not flagged test_only: %s" % s["symbol_key"])
        if s["c01"]["reference_count"] != 0 or s["c01"]["reference_sites"] != []:
            fail("ZSB-F03 unmatched symbol carries reference sites: %s" % s["symbol_key"])
    if len([s for s in matched if s["c01"]["reference_count"] == 0]) != counts["matched_symbols_with_zero_reference_sites"]:
        fail("ZSB-F03 counts.matched_symbols_with_zero_reference_sites does not recompute")

    iface_sites = 0
    type_only_sites = 0
    how_tags = {}
    for s in matched:
        for site in s["c01"]["reference_sites"]:
            how_tags[site["how"]] = how_tags.get(site["how"], 0) + 1
        roles = s["endpoint_roles"]
        if "interface" in roles:
            iface_sites += s["c01"]["reference_count"]
        elif "type" in roles:
            type_only_sites += s["c01"]["reference_count"]
    if iface_sites != counts["interface_reference_sites_joined"]:
        fail("ZSB-F03 counts.interface_reference_sites_joined does not recompute")
    if type_only_sites != counts["type_reference_sites_joined"]:
        fail("ZSB-F03 counts.type_reference_sites_joined does not recompute")
    if iface_sites + type_only_sites != counts["reference_sites_joined_total"]:
        fail("ZSB-F03 counts.reference_sites_joined_total does not recompute")
    if how_tags != counts["reference_site_how_tags"]:
        fail("ZSB-F03 counts.reference_site_how_tags does not recompute")

    pair_keys = set()
    pair_by_identity = {}
    forms = {}
    contexts = {}
    prod_forms = {}
    test_forms = {}
    both_matched = iface_only = both_unmatched = 0
    for p in pairs:
        pk = p["pair_key"]
        if pk in pair_keys:
            fail("ZSB-F03 duplicate pair_key %s" % pk)
        pair_keys.add(pk)
        if pk != "%s|%s|%s" % (p["interface_symbol_key"], p["type_symbol_key"], p["form"]):
            fail("ZSB-F03 pair_key format mismatch: %s" % pk)
        iface_sym = sym_by_key.get(p["interface_symbol_key"])
        type_sym = sym_by_key.get(p["type_symbol_key"])
        if iface_sym is None or type_sym is None:
            fail("ZSB-F03 pair endpoint symbol missing: %s" % pk)
        for side, sym, role in ((p["interface"], iface_sym, "interface"), (p["type"], type_sym, "type")):
            if role not in sym["endpoint_roles"]:
                fail("ZSB-F03 pair endpoint role missing on symbol %s" % sym["symbol_key"])
            if (side["package"], side["name"], side["file"], side["line"]) != (
                sym["package_path"],
                sym["name"],
                sym["declaration_file"],
                sym["declaration_line"],
            ):
                fail("ZSB-F03 pair endpoint identity disagrees with symbol declaration: %s" % pk)
            if side["test_only"] != sym["test_only"]:
                fail("ZSB-F03 pair endpoint test_only disagrees with symbol: %s" % pk)
        if p["type"]["kind"] != type_sym["kind"]:
            fail("ZSB-F03 pair type-side kind disagrees with symbol kind: %s" % pk)
        if p["form"] not in ("value", "pointer"):
            fail("ZSB-F03 unknown pair form %s" % p["form"])
        forms[p["form"]] = forms.get(p["form"], 0) + 1
        ctx = "test_only" if p["test_only"] else "production"
        contexts[ctx] = contexts.get(ctx, 0) + 1
        bucket = (prod_forms if ctx == "production" else test_forms)
        bucket[p["form"]] = bucket.get(p["form"], 0) + 1
        im = p["interface_c01_resolution"] == "matched"
        tm = p["type_c01_resolution"] == "matched"
        if im and tm:
            both_matched += 1
        elif im and not tm:
            iface_only += 1
        elif not im and not tm:
            both_unmatched += 1
        else:
            fail("ZSB-F03 pair with unmatched interface but matched type side: %s" % pk)
        identity = pair_identity(p)
        if identity in pair_by_identity:
            fail("ZSB-F03 duplicate pair identity %r" % (identity,))
        pair_by_identity[identity] = p
    if len(pairs) != counts["satisfaction_pairs"]:
        fail("ZSB-F03 counts.satisfaction_pairs != len(satisfaction_pairs)")
    if forms != counts["pairs_by_form"]:
        fail("ZSB-F03 counts.pairs_by_form does not recompute")
    if contexts != counts["pairs_by_context"]:
        fail("ZSB-F03 counts.pairs_by_context does not recompute")
    if prod_forms != counts["production_pairs_by_form"]:
        fail("ZSB-F03 counts.production_pairs_by_form does not recompute")
    if test_forms != counts["test_only_pairs_by_form"]:
        fail("ZSB-F03 counts.test_only_pairs_by_form does not recompute")
    if both_matched != counts["pairs_both_endpoints_c01_matched"]:
        fail("ZSB-F03 counts.pairs_both_endpoints_c01_matched does not recompute")
    if iface_only != counts["pairs_interface_endpoint_c01_matched_type_unmatched"]:
        fail("ZSB-F03 counts.pairs_interface_endpoint_c01_matched_type_unmatched does not recompute")
    if both_unmatched != counts["pairs_both_endpoints_c01_unmatched"]:
        fail("ZSB-F03 counts.pairs_both_endpoints_c01_unmatched does not recompute")

    iface_symbols = [s for s in symbols if s["kind"] == "interface"]
    if len(iface_symbols) != counts["joined_symbol_kinds"]["interface"]:
        fail("ZSB-F03 interface symbol count does not recompute")
    if len([s for s in iface_symbols if s["test_only"]]) != counts["test_only_interface_symbols"]:
        fail("ZSB-F03 counts.test_only_interface_symbols does not recompute")
    if len(interfaces) != counts["production_interface_declarations"]:
        fail("ZSB-F03 counts.production_interface_declarations != len(interfaces)")
    for rec in interfaces:
        sym = sym_by_key.get(rec["symbol_key"])
        if sym is None or sym["kind"] != "interface":
            fail("ZSB-F03 interfaces record without interface symbol: %s" % rec["symbol_key"])
        if rec["test_only"]:
            fail("ZSB-F03 interfaces array carries a test_only record: %s" % rec["symbol_key"])
        if (rec["package_path"], rec["name"], rec["declaration_file"], rec["declaration_line"]) != (
            sym["package_path"], sym["name"], sym["declaration_file"], sym["declaration_line"]
        ):
            fail("ZSB-F03 interfaces record identity disagrees with symbol: %s" % rec["symbol_key"])
        sub = [p for p in pairs if p["interface_symbol_key"] == rec["symbol_key"]]
        if len(sub) != rec["satisfaction_pair_count"]:
            fail("ZSB-F03 interfaces record satisfaction_pair_count does not recompute: %s" % rec["symbol_key"])
        by_form = {}
        for p in sub:
            by_form[p["form"]] = by_form.get(p["form"], 0) + 1
        if by_form != rec["satisfaction_pairs_by_form"]:
            fail("ZSB-F03 interfaces record satisfaction_pairs_by_form does not recompute: %s" % rec["symbol_key"])
        if len({p["type_symbol_key"] for p in sub}) != rec["distinct_type_symbols"]:
            fail("ZSB-F03 interfaces record distinct_type_symbols does not recompute: %s" % rec["symbol_key"])
        prod_ctx = len([p for p in sub if not p["test_only"]])
        if prod_ctx != rec["production_context_pairs"] or len(sub) - prod_ctx != rec["test_only_context_pairs"]:
            fail("ZSB-F03 interfaces record context pair counts do not recompute: %s" % rec["symbol_key"])
        if set(rec["satisfaction_pair_keys"]) != {p["pair_key"] for p in sub}:
            fail("ZSB-F03 interfaces record satisfaction_pair_keys do not recompute: %s" % rec["symbol_key"])

    # --- ZSB-F14 internal consistency -------------------------------------
    types = f14["types"]
    f14c = f14["counts"]
    if not isinstance(types, dict):
        fail("ZSB-F14 types map malformed")
    if len(types) != f14c["canonical_type_count"]:
        fail("ZSB-F14 counts.canonical_type_count != len(types)")
    by_kind = {}
    pi_e02 = pi_e04 = pi_e05 = pi_e05_alone = pi_e05_joined = pi_e02_decl = 0
    pi_c02ib = pi_c02impl = 0
    ib_total = 0
    impl_total = 0
    ib_joined = 0
    for key, t in types.items():
        if not isinstance(key, str) or t["canonical_key"] != key:
            fail("ZSB-F14 canonical_key disagrees with map key: %r" % key)
        if key != "%s.%s" % (t["package_path"], t["name"]):
            fail("ZSB-F14 canonical key not package_path.name: %s" % key)
        for field in ("kind", "file", "line", "column", "present_in"):
            if field not in t:
                fail("ZSB-F14 dossier missing field %s: %s" % (field, key))
        by_kind[t["kind"]] = by_kind.get(t["kind"], 0) + 1
        if "ZSB-E02" in t["present_in"]:
            pi_e02 += 1
        if t.get("struct_fields"):
            pi_e04 += 1
        has_e02_decl = bool(t["declaration"].get("zsb_e02"))
        has_e05_decl = bool(t["declaration"].get("zsb_e05"))
        if has_e02_decl:
            pi_e02_decl += 1
        if has_e05_decl:
            pi_e05 += 1
            if has_e02_decl:
                pi_e05_joined += 1
            else:
                pi_e05_alone += 1
        satisfaction = t.get("satisfaction") or {}
        ib = (satisfaction.get("implemented_by") or {}).get("items") or []
        impl = (satisfaction.get("implements") or {}).get("items") or []
        if ib:
            pi_c02ib += 1
        if impl:
            pi_c02impl += 1
        ib_total += len(ib)
        impl_total += len(impl)
        for item in ib:
            ty = item["type"]
            for field in ("package", "name", "file", "line"):
                if field not in ty:
                    fail("ZSB-F14 implemented_by type side missing %s on %s" % (field, key))
            if not isinstance(item["required"], list) or not isinstance(item["provided"], list):
                fail("ZSB-F14 implemented_by item missing method sets on %s" % key)
            if item["type_key"] is not None:
                ib_joined += 1
                if item["type_key"] != "%s.%s" % (ty["package"], ty["name"]):
                    fail("ZSB-F14 implemented_by type_key disagrees with type identity on %s" % key)
        for item in impl:
            for field in ("package", "name", "file", "line"):
                if field not in item["interface"]:
                    fail("ZSB-F14 implements interface side missing %s on %s" % (field, key))
            if item["interface_key"] != "%s.%s" % (item["interface"]["package"], item["interface"]["name"]):
                fail("ZSB-F14 implements interface_key disagrees with interface identity on %s" % key)
    if by_kind != f14c["by_kind"]:
        fail("ZSB-F14 counts.by_kind does not recompute")
    pi = f14c["present_in_counts"]
    if (
        pi["zsb_e02"] != pi_e02
        or pi["zsb_e04_struct_fields"] != pi_e04
        or pi["zsb_e05_interface_methods"] != pi_e05
        or pi["zsb_c02_implemented_by"] != pi_c02ib
        or pi["zsb_c02_implements"] != pi_c02impl
    ):
        fail("ZSB-F14 counts.present_in_counts does not recompute")
    rec = f14c["reconciliation"]
    c02pairs = rec["zsb_c02_pairs"]
    if c02pairs["total"] != ib_total:
        fail("ZSB-F14 reconciliation.zsb_c02_pairs.total != implemented_by item total")
    if c02pairs["joined_both_sides"] != ib_joined or c02pairs["joined_both_sides"] != impl_total:
        fail("ZSB-F14 reconciliation.zsb_c02_pairs.joined_both_sides does not recompute")
    if c02pairs["unmatched_type_side"] != len(f14["unmatched"]["zsb_c02_pairs_with_unresolved_type_side"]["items"]):
        fail("ZSB-F14 reconciliation unmatched_type_side != len(unmatched items)")
    if c02pairs["unmatched_interface_side"] != len(f14["unmatched"]["zsb_c02_pairs_with_unresolved_interface_side"]["items"]):
        fail("ZSB-F14 reconciliation unmatched_interface_side != len(unmatched items)")
    if rec["zsb_e02_named_types"]["keyed"] != pi_e02 or rec["zsb_e02_named_types"]["keyed"] != pi_e02_decl:
        fail("ZSB-F14 reconciliation.zsb_e02_named_types.keyed does not recompute")
    if rec["zsb_e05_interfaces"]["keyed_from_e05_alone"] != pi_e05_alone or rec["zsb_e05_interfaces"]["joined_to_e02"] != pi_e05_joined or rec["zsb_e05_interfaces"]["total"] != pi_e05:
        fail("ZSB-F14 reconciliation.zsb_e05_interfaces does not recompute")
    if len(f14["unmatched"]["zsb_e05_interfaces_without_e02_node"]["items"]) != rec["zsb_e05_interfaces"]["unmatched_to_e02"]:
        fail("ZSB-F14 reconciliation zsb_e05 unmatched count != len(unmatched items)")
    sig = f14["classifications"]["zsb_e02_signature_nodes"]
    if sig["func_count"] + sig["method_count"] != rec["zsb_e02_signature_nodes"]["total"]:
        fail("ZSB-F14 signature-node classification counts do not reconcile")
    if len(f14["classifications"]["zsb_e04_anonymous_structs"]["items"]) != rec["zsb_e04_anonymous_structs"]["total"]:
        fail("ZSB-F14 anonymous-struct classification counts do not reconcile")

    # --- cross-input compatibility ----------------------------------------
    f03_meta = f03["meta"]
    f14_meta = f14["meta"]
    if f03_meta["module_path"] != f14_meta["input_compatibility"]["module_path"]:
        fail("module_path disagrees between the two inputs")
    if f03_meta["go_directive"] != f14_meta["input_compatibility"]["go_directive"]:
        fail("go_directive disagrees between the two inputs")
    if counts["satisfaction_pairs"] != ib_total or ib_total != c02pairs["total"]:
        fail("declared ZSB-C02 pair record counts disagree between the two inputs")

    return {
        "symbols": symbols,
        "sym_by_key": sym_by_key,
        "interfaces": interfaces,
        "pairs": pairs,
        "pair_by_identity": pair_by_identity,
        "types": types,
        "ib_total": ib_total,
        "impl_total": impl_total,
        "ib_joined": ib_joined,
    }


# ---------------------------------------------------------------------------
# Cross-index computation
# ---------------------------------------------------------------------------

def pair_identity(pair):
    i = pair["interface"]
    t = pair["type"]
    return ((i["package"], i["name"], i["file"], i["line"]), (t["package"], t["name"], t["file"], t["line"]), pair["form"])


def build_common_meta(f03, f14, gate_facts):
    f03_meta = f03["meta"]
    f14_meta = f14["meta"]
    f14_c02 = next(x for x in f14_meta["inputs"] if x["task_id"] == "ZSB-C02")
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "role": (
            "deterministic mechanical cross-index of the accepted ZSB-F03 "
            "interface implementer/use dossier and the accepted ZSB-F14 Go "
            "type navigation bundle; no new source analysis, no "
            "re-type-checking, no name-only matching, no correctness judgment"
        ),
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_role": (
            "declared frozen read-only source base for ZSB-G03; this "
            "cross-index performs no source analysis — each input declares "
            "its own earlier producer source bases, recorded verbatim below"
        ),
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "inputs": {
            "interface_dossier": {
                "task_id": "ZSB-F03",
                "path": F03_PATH,
                "sha256": F03_SHA,
                "generator": f03_meta["generator"],
                "declared_source_base_commit": f03_meta["source_base_commit"],
                "declared_mailbox_base_commit": f03_meta["mailbox_base_commit"],
                "module_path": f03_meta["module_path"],
                "go_directive": f03_meta["go_directive"],
                "declared_counts": {
                    "joined_symbols": f03_meta["counts"]["joined_symbols"],
                    "satisfaction_pairs": f03_meta["counts"]["satisfaction_pairs"],
                    "production_interface_declarations": f03_meta["counts"]["production_interface_declarations"],
                    "test_only_interface_symbols": f03_meta["counts"]["test_only_interface_symbols"],
                },
            },
            "type_navigation_bundle": {
                "task_id": "ZSB-F14",
                "path": F14_PATH,
                "sha256": F14_SHA,
                "generator": f14_meta["generator"],
                "declared_batch_source_base_commit": f14_meta["declared_batch_source_base"],
                "declared_mailbox_base_commit": f14_meta["mailbox_base"],
                "module_path": f14_meta["input_compatibility"]["module_path"],
                "go_directive": f14_meta["input_compatibility"]["go_directive"],
                "declared_counts": {
                    "canonical_type_count": f14["counts"]["canonical_type_count"],
                    "by_kind": f14["counts"]["by_kind"],
                    "zsb_c02_pairs_total": f14["counts"]["reconciliation"]["zsb_c02_pairs"]["total"],
                },
            },
        },
        "input_compatibility": {
            "module_path_equal": True,
            "go_directive_equal": True,
            "zsb_c02_pair_record_count": {
                "zsb_f03_declared": f03_meta["counts"]["satisfaction_pairs"],
                "zsb_f14_implemented_by_items": gate_facts["ib_total"],
                "zsb_f14_declared_total": f14["counts"]["reconciliation"]["zsb_c02_pairs"]["total"],
                "equal": True,
            },
            "shared_upstream_input": {
                "artifact": "zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json",
                "zsb_f03_declared_sha256": f03_meta["inputs"]["satisfaction_matrix"]["sha256"],
                "zsb_f14_declared_sha256": f14_c02["sha256"],
                "equal": f03_meta["inputs"]["satisfaction_matrix"]["sha256"] == f14_c02["sha256"],
            },
        },
        "provenance_gate": gate_facts["provenance"],
        "identity_model": IDENTITY_MODEL,
        "classification_preservation": CLASSIFICATION_PRESERVATION,
        "mismatch_model": MISMATCH_MODEL,
        "determinism": DETERMINISM,
        "sort_rules": (
            "every emitted array is sorted by the identity tuple stated in "
            "its sort_model field (package_path, then name, then form; pair "
            "records by interface identity, then type identity, then form); "
            "producer arrays copied verbatim (required/provided method sets, "
            "reference sites, present_in lists, satisfaction_pair_keys) keep "
            "producer order"
        ),
    }


def compute(repo, f03, f14):
    state = run_gate(repo, f03, f14)
    symbols = state["symbols"]
    pairs = state["pairs"]
    types = state["types"]

    f14_by_id = {}
    for key, t in types.items():
        ident = (t["package_path"], t["name"])
        if ident in f14_by_id:
            fail("ZSB-F14 duplicate identity %r" % (ident,))
        f14_by_id[ident] = t
    f03_ids = {}
    for s in symbols:
        ident = (s["package_path"], s["name"])
        if ident in f03_ids:
            fail("ZSB-F03 duplicate identity %r" % (ident,))
        f03_ids[ident] = s

    # Forward join: every F03 symbol against the F14 canonical registry.
    joined = {}
    f03_absent = []
    position_checks = 0
    kind_checks = 0
    for s in symbols:
        ident = (s["package_path"], s["name"])
        t = f14_by_id.get(ident)
        if t is None:
            f03_absent.append(s)
            continue
        if t["kind"] != s["kind"]:
            fail("joined identity kind disagreement: %r f03=%s f14=%s" % (ident, s["kind"], t["kind"]))
        if (t["file"], t["line"]) != (s["declaration_file"], s["declaration_line"]):
            fail(
                "joined identity position disagreement: %r f03=%s:%s f14=%s:%s"
                % (ident, s["declaration_file"], s["declaration_line"], t["file"], t["line"])
            )
        kind_checks += 1
        position_checks += 1
        joined[ident] = (s, t)

    # Reverse join: every F14 canonical type against the F03 symbol set.
    f14_absent_idents = [t for ident, t in f14_by_id.items() if ident not in f03_ids]

    # F14 pair universe: implemented_by items (interface-side resolved by F14).
    f14_items_by_pair_identity = {}
    for key, t in types.items():
        satisfaction = t.get("satisfaction") or {}
        for item in (satisfaction.get("implemented_by") or {}).get("items") or []:
            iface_ident = (t["package_path"], t["name"], t["file"], t["line"])
            ty = item["type"]
            ty_ident = (ty["package"], ty["name"], ty["file"], ty["line"])
            pid = (iface_ident, ty_ident, item["form"])
            if pid in f14_items_by_pair_identity:
                fail("ZSB-F14 duplicate pair identity %r" % (pid,))
            f14_items_by_pair_identity[pid] = (t, item)
    f14_pair_idents = set(f14_items_by_pair_identity)
    f03_pair_idents = set(state["pair_by_identity"])
    f03_only_pairs = sorted(f03_pair_idents - f14_pair_idents)
    f14_only_pairs = sorted(f14_pair_idents - f03_pair_idents)

    # Per-pair classification comparison for identities present in both.
    classification_disagreements = []
    verbatim_equal_count = 0
    for pid in sorted(f03_pair_idents & f14_pair_idents):
        p = state["pair_by_identity"][pid]
        _, item = f14_items_by_pair_identity[pid]
        diffs = []
        if p["test_only"] != item["test_only"]:
            diffs.append("test_only")
        if p["required"] != item["required"]:
            diffs.append("required")
        if p["provided"] != item["provided"]:
            diffs.append("provided")
        if diffs:
            classification_disagreements.append(
                {
                    "pair_identity": render_pid(pid),
                    "fields": sorted(diffs),
                    "zsb_f03_values": {
                        "test_only": p["test_only"],
                        "required": p["required"],
                        "provided": p["provided"],
                    },
                    "zsb_f14_values": {
                        "test_only": item["test_only"],
                        "required": item["required"],
                        "provided": item["provided"],
                    },
                }
            )
        else:
            verbatim_equal_count += 1

    # Interface identities both directions.
    f03_iface_symbols = {i: f03_ids[i] for i in f03_ids if f03_ids[i]["kind"] == "interface"}
    f14_iface_types = {i: f14_by_id[i] for i in f14_by_id if f14_by_id[i]["kind"] == "interface"}
    interfaces_array_by_key = {rec["symbol_key"]: rec for rec in f03["interfaces"]}

    interface_records = []
    interface_joined_checks = 0
    for ident in sorted(f03_iface_symbols):
        s = f03_iface_symbols[ident]
        t = f14_iface_types.get(ident)
        if t is None:
            # Absent interface identity: explicit record, never a guess and
            # never a stop (the identity is also listed in mismatches.json).
            interface_records.append(
                {
                    "package_path": ident[0],
                    "name": ident[1],
                    "kind": "interface",
                    "f03_symbol_key": s["symbol_key"],
                    "f14_canonical_key": None,
                    "declaration_file": s["declaration_file"],
                    "declaration_line": s["declaration_line"],
                    "declaration_column_f14": None,
                    "test_only": s["test_only"],
                    "f03": {
                        "in_production_interfaces_array": s["symbol_key"] in interfaces_array_by_key,
                        "c01_resolution": s["c01"]["resolution"],
                        "c01_reference_count": s["c01"]["reference_count"],
                        "c01_reference_sites": s["c01"]["reference_sites"],
                        "endpoint_roles": s["endpoint_roles"],
                        "c02_record_counts": s["c02_record_counts"],
                    },
                    "f14": None,
                    "f14_presence": {
                        "present": False,
                        "canonical_key": None,
                        "evidence": "no ZSB-F14 interface-kind dossier at this exact identity (also recorded under mismatches.f03_symbols_absent_from_f14)",
                    },
                    "cross": None,
                }
            )
            continue
        array_rec = interfaces_array_by_key.get(s["symbol_key"])
        iface_pairs = [p for p in pairs if p["interface_symbol_key"] == s["symbol_key"]]
        by_form = {}
        for p in iface_pairs:
            by_form[p["form"]] = by_form.get(p["form"], 0) + 1
        prod_ctx = len([p for p in iface_pairs if not p["test_only"]])
        ib_items = (t.get("satisfaction") or {}).get("implemented_by", {}).get("items", [])
        impl_items = (t.get("satisfaction") or {}).get("implements", {}).get("items", [])
        e05 = (t["declaration"] or {}).get("zsb_e05")
        f03_pids = {pair_identity(p) for p in iface_pairs}
        f14_pids = set()
        for item in ib_items:
            ty = item["type"]
            f14_pids.add(
                (
                    (t["package_path"], t["name"], t["file"], t["line"]),
                    (ty["package"], ty["name"], ty["file"], ty["line"]),
                    item["form"],
                )
            )
        record = {
            "package_path": ident[0],
            "name": ident[1],
            "kind": "interface",
            "f03_symbol_key": s["symbol_key"],
            "f14_canonical_key": t["canonical_key"],
            "declaration_file": s["declaration_file"],
            "declaration_line": s["declaration_line"],
            "declaration_column_f14": t["column"],
            "test_only": s["test_only"],
            "f03": {
                "in_production_interfaces_array": array_rec is not None,
                "c01_resolution": s["c01"]["resolution"],
                "c01_reference_count": s["c01"]["reference_count"],
                "c01_reference_sites": s["c01"]["reference_sites"],
                "endpoint_roles": s["endpoint_roles"],
                "c02_record_counts": s["c02_record_counts"],
                "satisfaction_pair_count": len(iface_pairs),
                "satisfaction_pairs_by_form": {k: by_form[k] for k in sorted(by_form)},
                "distinct_type_symbols": len({p["type_symbol_key"] for p in iface_pairs}),
                "production_context_pairs": prod_ctx,
                "test_only_context_pairs": len(iface_pairs) - prod_ctx,
                "satisfaction_pair_stats_source": (
                    "copied verbatim from the ZSB-F03 interfaces array" if array_rec is not None
                    else "recomputed from the frozen ZSB-F03 satisfaction_pairs (identity is a test-only symbol, not in the ZSB-F03 production interfaces array)"
                ),
            },
            "f14": {
                "file": t["file"],
                "line": t["line"],
                "kind": t["kind"],
                "present_in": t["present_in"],
                "declaration_sources": sorted(t["declaration"].keys()),
                "explicit_method_count": e05["record"]["explicit_method_count"] if e05 else None,
                "embedded_element_count": e05["record"]["embedded_element_count"] if e05 else None,
                "expanded_method_count": e05["record"]["expanded_method_count"] if e05 else None,
                "implemented_by_item_count": len(ib_items),
                "implemented_by_items_with_resolved_type_side": len([i for i in ib_items if i["type_key"] is not None]),
                "implemented_by_items_with_unresolved_type_side": len([i for i in ib_items if i["type_key"] is None]),
                "implements_item_count": len(impl_items),
            },
            "cross": {
                "position_agrees": (s["declaration_file"], s["declaration_line"]) == (t["file"], t["line"]),
                "kind_agrees": s["kind"] == t["kind"],
                "pair_count_agrees": len(iface_pairs) == len(ib_items),
                "pair_identity_sets_equal": f03_pids == f14_pids,
                "f03_only_pair_identities": [render_pid(x) for x in sorted(f03_pids - f14_pids)],
                "f14_only_pair_identities": [render_pid(x) for x in sorted(f14_pids - f03_pids)],
            },
        }
        if array_rec is not None:
            record["f03"]["satisfaction_pair_keys"] = array_rec["satisfaction_pair_keys"]
        interface_joined_checks += 1
        interface_records.append(record)

    iface_set_equal = set(f03_iface_symbols) == set(f14_iface_types)

    # Test-only universe, both directions.
    f03_test_symbols = sorted(
        [s for s in symbols if s["test_only"]], key=lambda s: (s["package_path"], s["name"])
    )
    f03_test_symbol_records = []
    for s in f03_test_symbols:
        ident = (s["package_path"], s["name"])
        t = f14_by_id.get(ident)
        if t is not None:
            presence = {
                "present": True,
                "canonical_key": t["canonical_key"],
                "kind": t["kind"],
                "file": t["file"],
                "line": t["line"],
                "position_agrees": (s["declaration_file"], s["declaration_line"]) == (t["file"], t["line"]),
                "declaration_sources": sorted(t["declaration"].keys()),
                "evidence": (
                    "ZSB-F14 carries a canonical dossier for this identity "
                    "(declaration sources: %s) even though ZSB-F03 flags the symbol test_only" % ", ".join(sorted(t["declaration"].keys()))
                ),
            }
        else:
            presence = {
                "present": False,
                "canonical_key": None,
                "evidence": (
                    "no ZSB-F14 canonical key for this identity; ZSB-F14 keys "
                    "ZSB-E02 named types (production scope) plus ZSB-E05 "
                    "interface declarations, and ZSB-F03 flags this symbol "
                    "test_only (declared in a *_test.go file)"
                ),
            }
        f03_test_symbol_records.append(
            {
                "package_path": s["package_path"],
                "name": s["name"],
                "symbol_key": s["symbol_key"],
                "kind": s["kind"],
                "declaration_file": s["declaration_file"],
                "declaration_line": s["declaration_line"],
                "endpoint_roles": s["endpoint_roles"],
                "c02_record_counts": s["c02_record_counts"],
                "c01_resolution": s["c01"]["resolution"],
                "f14_presence": presence,
            }
        )

    f03_test_pairs = sorted([p for p in pairs if p["test_only"]], key=pair_sort_key)
    f03_test_pair_records = []
    for p in f03_test_pairs:
        pid = pair_identity(p)
        entry = {
            "pair_key": p["pair_key"],
            "form": p["form"],
            "interface": p["interface"],
            "type": p["type"],
            "interface_symbol_key": p["interface_symbol_key"],
            "type_symbol_key": p["type_symbol_key"],
            "interface_c01_resolution": p["interface_c01_resolution"],
            "type_c01_resolution": p["type_c01_resolution"],
            "f14_item": {"present": False},
        }
        hit = f14_items_by_pair_identity.get(pid)
        if hit is None:
            entry["f14_item"] = {
                "present": False,
                "evidence": "no ZSB-F14 implemented_by item with this exact interface identity + type identity + form",
            }
        else:
            t, item = hit
            entry["f14_item"] = {
                "present": True,
                "where": "implemented_by item on ZSB-F14 canonical key %s" % t["canonical_key"],
                "form": item["form"],
                "test_only": item["test_only"],
                "type_side_joined": item["type_key"] is not None,
                "type_key": item["type_key"],
                "required": item["required"],
                "provided": item["provided"],
                "form_equal": item["form"] == p["form"],
                "test_only_equal": item["test_only"] == p["test_only"],
                "required_provided_verbatim_equal": item["required"] == p["required"] and item["provided"] == p["provided"],
            }
        f03_test_pair_records.append(entry)

    # F14-flagged test-only identities.
    f14_e05_test_iface = []
    for key in sorted(types, key=lambda k: (types[k]["package_path"], types[k]["name"])):
        t = types[key]
        e05 = (t["declaration"] or {}).get("zsb_e05")
        if e05 and e05["record"]["test_only"]:
            rec = e05["record"]
            s = f03_ids.get((t["package_path"], t["name"]))
            f14_e05_test_iface.append(
                {
                    "package_path": t["package_path"],
                    "name": t["name"],
                    "canonical_key": t["canonical_key"],
                    "declaration_file": rec["declaration_file"],
                    "declaration_line": rec["declaration_line"],
                    "f03_presence": {
                        "present": s is not None,
                        "symbol_key": s["symbol_key"] if s else None,
                        "kind": s["kind"] if s else None,
                        "test_only": s["test_only"] if s else None,
                        "in_production_interfaces_array": (s is not None and s["symbol_key"] in interfaces_array_by_key),
                    },
                }
            )
    c02_test_type_identities = {}
    for pid, (t, item) in sorted(f14_items_by_pair_identity.items(), key=lambda kv: pair_sort_key_from_pid(kv[0])):
        if not item["test_only"]:
            continue
        ty = item["type"]
        ident = (ty["package"], ty["name"], ty["file"], ty["line"])
        slot = c02_test_type_identities.get(ident)
        if slot is None:
            slot = c02_test_type_identities[ident] = {"forms": [], "pair_identities": []}
        slot["forms"].append(item["form"])
        slot["pair_identities"].append(render_pid(pid))
    f14_c02_test_records = []
    for ident in sorted(c02_test_type_identities):
        slot = c02_test_type_identities[ident]
        s = f03_ids.get((ident[0], ident[1]))
        f14_c02_test_records.append(
            {
                "package_path": ident[0],
                "name": ident[1],
                "declaration_file": ident[2],
                "declaration_line": ident[3],
                "forms": sorted(slot["forms"]),
                "pair_identities": sorted(slot["pair_identities"]),
                "f03_presence": {
                    "present": s is not None,
                    "symbol_key": s["symbol_key"] if s else None,
                    "kind": s["kind"] if s else None,
                    "test_only": s["test_only"] if s else None,
                },
            }
        )

    # Mechanical mismatch sections.
    f03_absent_records = []
    for s in sorted(f03_absent, key=lambda s: (s["package_path"], s["name"])):
        f03_absent_records.append(
            {
                "package_path": s["package_path"],
                "name": s["name"],
                "symbol_key": s["symbol_key"],
                "kind": s["kind"],
                "test_only": s["test_only"],
                "declaration_file": s["declaration_file"],
                "declaration_line": s["declaration_line"],
                "endpoint_roles": s["endpoint_roles"],
                "c02_record_counts": s["c02_record_counts"],
                "c01_resolution": s["c01"]["resolution"],
            }
        )
    f14_absent_kinds = {}
    f14_absent_records = []
    for t in sorted(f14_absent_idents, key=lambda t: (t["package_path"], t["name"])):
        f14_absent_kinds[t["kind"]] = f14_absent_kinds.get(t["kind"], 0) + 1
        f14_absent_records.append(
            {
                "package_path": t["package_path"],
                "name": t["name"],
                "canonical_key": t["canonical_key"],
                "kind": t["kind"],
                "file": t["file"],
                "line": t["line"],
                "present_in": t["present_in"],
                "carries_zsb_c02_facts": bool((t.get("satisfaction") or {}).get("implemented_by", {}).get("items"))
                or bool((t.get("satisfaction") or {}).get("implements", {}).get("items")),
            }
        )
    f14_absent_with_c02 = len([r for r in f14_absent_records if r["carries_zsb_c02_facts"]])

    interfaces_array_difference = []
    for ident in sorted(set(f03_iface_symbols) - {tuple([r["package_path"], r["name"]]) for r in f03["interfaces"]}):
        s = f03_iface_symbols[ident]
        interfaces_array_difference.append(
            {
                "package_path": s["package_path"],
                "name": s["name"],
                "symbol_key": s["symbol_key"],
                "kind": s["kind"],
                "test_only": s["test_only"],
                "declaration_file": s["declaration_file"],
                "declaration_line": s["declaration_line"],
                "evidence": (
                    "interface symbol present in the ZSB-F03 symbols array but "
                    "absent from the ZSB-F03 production interfaces array "
                    "(ZSB-F03 counts.test_only_interface_symbols=%d)"
                    % f03["meta"]["counts"]["test_only_interface_symbols"]
                ),
            }
        )

    # Interface-side resolution set difference. The F14 universe of
    # interface-side-unresolved pairs is its own declared unmatched section;
    # the F03 universe is its own c01 resolution flag (both copied verbatim).
    f03_iface_unresolved = {pid for pid, p in state["pair_by_identity"].items() if p["interface_c01_resolution"] != "matched"}
    f14_iface_unresolved = set()
    for entry in f14["unmatched"]["zsb_c02_pairs_with_unresolved_interface_side"]["items"]:
        record = entry["record"]
        ty = record["type"]
        iface = record["interface"]
        f14_iface_unresolved.add(
            (
                (iface["package"], iface["name"], iface["file"], iface["line"]),
                (ty["package"], ty["name"], ty["file"], ty["line"]),
                record["form"],
            )
        )
    resolution_diff_records = []
    for pid in sorted(f03_iface_unresolved - f14_iface_unresolved):
        p = state["pair_by_identity"][pid]
        t, item = f14_items_by_pair_identity[pid]
        resolution_diff_records.append(
            {
                "pair_identity": render_pid(pid),
                "form": p["form"],
                "zsb_f03": {
                    "pair_key": p["pair_key"],
                    "interface_symbol_key": p["interface_symbol_key"],
                    "type_symbol_key": p["type_symbol_key"],
                    "interface": p["interface"],
                    "type": p["type"],
                    "interface_c01_resolution": p["interface_c01_resolution"],
                    "type_c01_resolution": p["type_c01_resolution"],
                    "test_only": p["test_only"],
                },
                "zsb_f14": {
                    "interface_canonical_key": t["canonical_key"],
                    "present_in": t["present_in"],
                    "declaration_sources": sorted(t["declaration"].keys()),
                    "type_key": item["type_key"],
                    "type_side_joined": item["type_key"] is not None,
                    "test_only": item["test_only"],
                },
                "difference": (
                    "the interface side of this pair carries no ZSB-C01 "
                    "production declaration record (ZSB-F03 reports it "
                    "unresolved) while ZSB-F14 keys the identity from a "
                    "ZSB-E05 declaration; both classifications are preserved "
                    "verbatim"
                ),
            }
        )

    # Declared-count comparisons (differences only; the full agreement matrix
    # lives in summary.json reconciliation).
    cc = f03["meta"]["counts"]
    fc = f14["counts"]["reconciliation"]
    declared_count_disagreements = []
    if cc["satisfaction_pairs"] != state["ib_total"]:
        declared_count_disagreements.append(
            {"field": "zsb_c02_pair_record_count", "zsb_f03": cc["satisfaction_pairs"], "zsb_f14": state["ib_total"]}
        )
    if cc["pairs_both_endpoints_c01_matched"] != fc["zsb_c02_pairs"]["joined_both_sides"]:
        declared_count_disagreements.append(
            {
                "field": "pairs_with_both_sides_resolved",
                "zsb_f03": cc["pairs_both_endpoints_c01_matched"],
                "zsb_f14": fc["zsb_c02_pairs"]["joined_both_sides"],
            }
        )
    if cc["pairs_interface_endpoint_c01_matched_type_unmatched"] + cc["pairs_both_endpoints_c01_unmatched"] != fc["zsb_c02_pairs"]["unmatched_type_side"]:
        declared_count_disagreements.append(
            {
                "field": "pairs_with_type_side_unresolved",
                "zsb_f03": cc["pairs_interface_endpoint_c01_matched_type_unmatched"] + cc["pairs_both_endpoints_c01_unmatched"],
                "zsb_f14": fc["zsb_c02_pairs"]["unmatched_type_side"],
            }
        )

    gate_facts = {
        "provenance": {
            "repo_is_git_work_tree": True,
            "mailbox_base_commit": MAILBOX_BASE_COMMIT,
            "mailbox_base_commit_present": True,
            "input_blobs_at_mailbox_base_match_frozen_sha256": True,
            "input_files_on_disk_match_frozen_sha256": True,
            "inputs_parse_as_json": True,
            "declared_counts_recomputed_and_verified": True,
            "duplicate_identity_check_passed": True,
        },
        "ib_total": state["ib_total"],
    }
    meta = build_common_meta(f03, f14, gate_facts)

    joined_count = len(joined)
    forward_reverse_agree = joined_count == len([i for i in f14_by_id if i in f03_ids])

    joined_interface_records = [r for r in interface_records if r["cross"] is not None]
    interfaces_doc = {
        "meta": meta,
        "counts": {
            "f03_interface_symbols": len(f03_iface_symbols),
            "f03_production_interfaces_array_records": len(f03["interfaces"]),
            "f03_test_only_interface_symbols": len([s for s in f03_iface_symbols.values() if s["test_only"]]),
            "f14_interface_kind_dossiers": len(f14_iface_types),
            "f14_interface_kind_dossiers_without_f03_symbol": len(set(f14_iface_types) - set(f03_iface_symbols)),
            "interface_identity_sets_equal": iface_set_equal,
            "interface_records": len(interface_records),
            "interface_records_absent_from_f14": len(interface_records) - len(joined_interface_records),
            "position_agreements_verified": interface_joined_checks,
            "kind_agreements_verified": interface_joined_checks,
            "per_interface_pair_count_agrees": all(r["cross"]["pair_count_agrees"] for r in joined_interface_records),
            "per_interface_pair_identity_sets_equal": all(r["cross"]["pair_identity_sets_equal"] for r in joined_interface_records),
            "pairs_total": len(pairs),
            "sort_model": "interfaces sorted by (package_path, name)",
        },
        "interfaces": interface_records,
    }

    test_only_doc = {
        "meta": meta,
        "counts": {
            "f03_test_only_symbols": len(f03_test_symbols),
            "f03_test_only_symbols_present_in_f14": len([r for r in f03_test_symbol_records if r["f14_presence"]["present"]]),
            "f03_test_only_symbols_absent_from_f14": len([r for r in f03_test_symbol_records if not r["f14_presence"]["present"]]),
            "f03_production_symbols_absent_from_f14": len(
                [s for s in symbols if not s["test_only"] and (s["package_path"], s["name"]) not in f14_by_id]
            ),
            "f03_test_only_pairs": len(f03_test_pairs),
            "f03_test_only_pairs_present_in_f14": len([r for r in f03_test_pair_records if r["f14_item"]["present"]]),
            "f03_test_only_pairs_with_f14_type_side_joined": len(
                [r for r in f03_test_pair_records if r["f14_item"].get("type_side_joined")]
            ),
            "f14_e05_test_only_interface_declarations": len(f14_e05_test_iface),
            "f14_c02_records_flagged_test_only": len(f14_c02_test_records),
            "f14_c02_test_type_identities_absent_from_f03_symbols": len(
                [r for r in f14_c02_test_records if not r["f03_presence"]["present"]]
            ),
            "sort_model": "symbol records sorted by (package_path, name); pair records by interface identity, then type identity, then form",
        },
        "f03_test_only_symbols": {
            "sort_model": "(package_path, name)",
            "items": f03_test_symbol_records,
        },
        "f03_test_only_pairs": {
            "sort_model": "interface (package_path, name, file, line), then type (package_path, name, file, line), then form",
            "items": f03_test_pair_records,
        },
        "f14_test_only_identities": {
            "zsb_e05_test_only_interface_declarations": {
                "model": "ZSB-F14 dossiers whose ZSB-E05 declaration record carries test_only=true",
                "sort_model": "(package_path, name)",
                "items": f14_e05_test_iface,
            },
            "zsb_c02_records_flagged_test_only": {
                "model": "distinct type-side identities of ZSB-C02 records inside the ZSB-F14 bundle flagged test_only=true (implemented_by items)",
                "sort_model": "(package_path, name, declaration_file, declaration_line)",
                "items": f14_c02_test_records,
            },
        },
    }

    mismatches_doc = {
        "meta": meta,
        "model": MISMATCH_MODEL,
        "counts": {
            "f03_symbols_absent_from_f14": len(f03_absent_records),
            "f03_symbols_absent_from_f14_all_test_only": all(r["test_only"] for r in f03_absent_records) if f03_absent_records else True,
            "f14_types_absent_from_f03_symbols": len(f14_absent_records),
            "f14_types_absent_from_f03_symbols_by_kind": {k: f14_absent_kinds[k] for k in sorted(f14_absent_kinds)},
            "f14_types_absent_from_f03_symbols_with_zsb_c02_facts": f14_absent_with_c02,
            "f03_interfaces_array_set_difference": len(interfaces_array_difference),
            "pair_identity_differences": len(f03_only_pairs) + len(f14_only_pairs),
            "pair_classification_disagreements": len(classification_disagreements),
            "interface_side_resolution_set_difference": len(resolution_diff_records),
            "declared_count_disagreements": len(declared_count_disagreements),
            "sort_model": "all item lists sorted by identity tuple (package_path, name / interface identity, type identity, form)",
        },
        "f03_symbols_absent_from_f14": {
            "model": (
                "ZSB-F03 joined symbols with no ZSB-F14 canonical key at the "
                "exact identity (package_path, name); recorded verbatim with "
                "the ZSB-F03 test_only flag — a scope fact, not a judgment"
            ),
            "sort_model": "(package_path, name)",
            "items": f03_absent_records,
        },
        "f14_types_absent_from_f03_symbols": {
            "model": (
                "ZSB-F14 canonical dossiers whose identity (package_path, "
                "name) is not a ZSB-F03 joined symbol; ZSB-F03 indexes "
                "ZSB-C02 satisfaction-pair endpoint symbols only — a scope "
                "fact, not a judgment"
            ),
            "sort_model": "(package_path, name)",
            "items": f14_absent_records,
        },
        "f03_interfaces_array_set_difference": {
            "model": (
                "set difference of the ZSB-F03 interface symbol set against "
                "the ZSB-F03 production interfaces array (both facts inside "
                "one accepted artifact, made explicit because the array "
                "excludes the test-only interface identity)"
            ),
            "sort_model": "(package_path, name)",
            "items": interfaces_array_difference,
        },
        "pair_identity_set_differences": {
            "model": (
                "satisfaction pairs (interface identity + type identity + "
                "form) present in exactly one artifact; a pair present in "
                "both with different classifications is listed under "
                "pair_classification_disagreements instead"
            ),
            "sort_model": "interface (package_path, name, file, line), then type (package_path, name, file, line), then form",
            "zsb_f03_only": [render_pid(x) for x in f03_only_pairs],
            "zsb_f14_only": [render_pid(x) for x in f14_only_pairs],
        },
        "pair_classification_disagreements": {
            "model": (
                "pairs present in both artifacts whose copied ZSB-C02 "
                "classifications (test_only, required, provided) differ "
                "between the artifacts; both sides recorded verbatim, no "
                "side is chosen"
            ),
            "sort_model": "pair identity string",
            "items": classification_disagreements,
        },
        "interface_side_resolution_set_difference": {
            "model": (
                "pairs whose interface side is reported unresolved by "
                "ZSB-F03 (no ZSB-C01 production declaration record) but "
                "resolved by ZSB-F14 (canonical key exists); both "
                "classifications preserved verbatim — a join-scope "
                "difference, not a correctness judgment"
            ),
            "sort_model": "interface (package_path, name, file, line), then type (package_path, name, file, line), then form",
            "zsb_f03_unresolved_count": len(f03_iface_unresolved),
            "zsb_f14_unresolved_count": len(f14_iface_unresolved),
            "items": resolution_diff_records,
        },
        "declared_count_disagreements": {
            "model": (
                "declared counts that disagree between the two artifacts "
                "after recomputation; the full agreement matrix is in "
                "summary.json reconciliation"
            ),
            "sort_model": "field name",
            "items": declared_count_disagreements,
        },
    }

    summary_doc = {
        "meta": meta,
        "counts": {
            "zsb_f03": {
                "joined_symbols": len(symbols),
                "interface_symbols": len(f03_iface_symbols),
                "production_interfaces_array_records": len(f03["interfaces"]),
                "test_only_symbols": len([s for s in symbols if s["test_only"]]),
                "satisfaction_pairs": len(pairs),
                "pairs_by_form": {
                    "value": len([p for p in pairs if p["form"] == "value"]),
                    "pointer": len([p for p in pairs if p["form"] == "pointer"]),
                },
                "pairs_by_context": {
                    "production": len([p for p in pairs if not p["test_only"]]),
                    "test_only": len([p for p in pairs if p["test_only"]]),
                },
            },
            "zsb_f14": {
                "canonical_types": len(types),
                "by_kind": {k: f14["counts"]["by_kind"][k] for k in sorted(f14["counts"]["by_kind"])},
                "implemented_by_items": state["ib_total"],
                "implements_items": state["impl_total"],
                "implemented_by_items_with_resolved_type_side": state["ib_joined"],
            },
        },
        "reconciliation": {
            "interfaces": {
                "zsb_f03_interface_symbols": len(f03_iface_symbols),
                "zsb_f14_interface_kind_dossiers": len(f14_iface_types),
                "identity_sets_equal": iface_set_equal,
                "zsb_f03_only": [list(i) for i in sorted(set(f03_iface_symbols) - set(f14_iface_types))],
                "zsb_f14_only": [list(i) for i in sorted(set(f14_iface_types) - set(f03_iface_symbols))],
            },
            "symbols_forward": {
                "model": "every ZSB-F03 joined symbol looked up in the ZSB-F14 canonical registry at the exact identity",
                "zsb_f03_symbols": len(symbols),
                "joined_into_zsb_f14": joined_count,
                "absent_from_zsb_f14": len(f03_absent_records),
                "absent_all_test_only": all(r["test_only"] for r in f03_absent_records) if f03_absent_records else True,
                "joined_position_agreements_verified": position_checks,
                "joined_kind_agreements_verified": kind_checks,
                "position_disagreements": 0,
                "kind_disagreements": 0,
            },
            "symbols_reverse": {
                "model": "every ZSB-F14 canonical dossier looked up in the ZSB-F03 joined symbol set at the exact identity",
                "zsb_f14_types": len(types),
                "present_as_zsb_f03_symbols": len(types) - len(f14_absent_records),
                "absent_from_zsb_f03_symbols": len(f14_absent_records),
                "absent_by_kind": {k: f14_absent_kinds[k] for k in sorted(f14_absent_kinds)},
                "absent_with_zsb_c02_facts": f14_absent_with_c02,
            },
            "forward_reverse_agree": {
                "forward_joined": joined_count,
                "reverse_present": len(types) - len(f14_absent_records),
                "equal": forward_reverse_agree,
            },
            "pairs": {
                "model": "satisfaction pair identity = interface identity (package, name, file, line) + type identity (package, name, file, line) + form",
                "zsb_f03_pairs": len(pairs),
                "zsb_f14_pairs": state["ib_total"],
                "identity_sets_equal": not f03_only_pairs and not f14_only_pairs,
                "zsb_f03_only_count": len(f03_only_pairs),
                "zsb_f14_only_count": len(f14_only_pairs),
                "forms": {
                    "value": {"zsb_f03": len([p for p in pairs if p["form"] == "value"]), "zsb_f14": len([1 for pid in f14_pair_idents if pid[2] == "value"])},
                    "pointer": {"zsb_f03": len([p for p in pairs if p["form"] == "pointer"]), "zsb_f14": len([1 for pid in f14_pair_idents if pid[2] == "pointer"])},
                },
                "contexts": {
                    "production": {"zsb_f03": len([p for p in pairs if not p["test_only"]]), "zsb_f14": len([1 for pid in f14_pair_idents if not f14_items_by_pair_identity[pid][1]["test_only"]])},
                    "test_only": {"zsb_f03": len([p for p in pairs if p["test_only"]]), "zsb_f14": len([1 for pid in f14_pair_idents if f14_items_by_pair_identity[pid][1]["test_only"]])},
                },
                "classifications_verbatim_equal_pairs": verbatim_equal_count,
                "classification_disagreement_pairs": len(classification_disagreements),
            },
            "side_resolution": {
                "model": "pair sides resolved by each artifact under its own producer rules (ZSB-F03: ZSB-C01 production declaration index; ZSB-F14: ZSB-E02 registry or ZSB-E05 declaration)",
                "both_sides_resolved": {
                    "zsb_f03": len([p for p in pairs if p["interface_c01_resolution"] == "matched" and p["type_c01_resolution"] == "matched"]),
                    "zsb_f14": state["ib_joined"],
                },
                "type_side_unresolved": {
                    "zsb_f03": len([p for p in pairs if p["type_c01_resolution"] != "matched"]),
                    "zsb_f14": len([1 for pid in f14_pair_idents if f14_items_by_pair_identity[pid][1]["type_key"] is None]),
                },
                "interface_side_unresolved": {
                    "zsb_f03": len([p for p in pairs if p["interface_c01_resolution"] != "matched"]),
                    "zsb_f14": 0,
                    "difference_recorded_in_mismatches": True,
                },
            },
        },
        "outputs": [
            {"path": "zcode_docs/artifacts/ZSB-G03/interfaces.json"},
            {"path": "zcode_docs/artifacts/ZSB-G03/test_only.json"},
            {"path": "zcode_docs/artifacts/ZSB-G03/mismatches.json"},
            {"path": "zcode_docs/artifacts/ZSB-G03/summary.json"},
        ],
        "not_recorded": (
            "no ownership, contract, provider, consumer, layering, "
            "architecture, quality, priority or currentness conclusion is "
            "drawn; the cross-index only re-joins and set-differences the "
            "two accepted artifacts"
        ),
    }
    return interfaces_doc, test_only_doc, mismatches_doc, summary_doc


def render_pid(pid):
    iface, ty, form = pid
    return "|".join([iface[0], iface[1], iface[2], str(iface[3]), ty[0], ty[1], ty[2], str(ty[3]), form])


def pair_sort_key(p):
    i, t = p["interface"], p["type"]
    return ((i["package"], i["name"], i["file"], i["line"]), (t["package"], t["name"], t["file"], t["line"]), p["form"])


def pair_sort_key_from_pid(pid):
    return pid


def main():
    parser = argparse.ArgumentParser(description="ZSB-G03 Go interface consistency cross-index")
    parser.add_argument("--repo", default=os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", ".."))
    parser.add_argument("--out-dir", default=None)
    args = parser.parse_args()
    repo = os.path.abspath(args.repo)
    out_dir = os.path.abspath(args.out_dir) if args.out_dir else os.path.join(repo, "zcode_docs", "artifacts", "ZSB-G03")

    inside = git(repo, "rev-parse", "--is-inside-work-tree").decode("utf-8").strip()
    if inside != "true":
        fail("%s is not a git work tree" % repo)
    git(repo, "cat-file", "-e", "%s^{commit}" % MAILBOX_BASE_COMMIT)

    f03 = load_input(repo, F03_PATH, F03_SHA)
    f14 = load_input(repo, F14_PATH, F14_SHA)

    docs = compute(repo, f03, f14)

    os.makedirs(out_dir, exist_ok=True)
    for name, doc in zip(OUTPUT_FILES, docs):
        data = (json.dumps(doc, indent=2, sort_keys=True) + "\n").encode("utf-8")
        with open(os.path.join(out_dir, name), "wb") as fh:
            fh.write(data)
    for name in OUTPUT_FILES:
        print(os.path.join(out_dir, name))


if __name__ == "__main__":
    main()
