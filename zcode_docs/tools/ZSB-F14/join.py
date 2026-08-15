#!/usr/bin/env python3
"""ZSB-F14 — Go type navigation bundle (pure join, no Go compilation).

Joins four accepted producer artifacts into one navigation bundle keyed by
canonical named type/interface identity:

  - ZSB-E02 (type dependency graph): declaration nodes, XUI->XUI structural
    dependency edges (outgoing + incoming) and non-XUI type references;
  - ZSB-E04 (struct fields/tags): named-struct field and tag records;
  - ZSB-E05 (interface catalog): explicit methods, embedded elements and
    expanded method sets of named interfaces;
  - ZSB-C02 (interface satisfaction): value/pointer satisfaction pairs.

Pure mechanical join of frozen JSON facts. No Go toolchain, no re-analysis of
source code, no inference: ownership, contracts, providers, consumers and
architecture are never concluded. Every fact container carries its producer
artifact path + sha256 + the producer's declared frozen source base commit.

Determinism: output depends only on the frozen input bytes — JSON with sorted
keys, arrays sorted by explicit stable rules (producer declaration order is
preserved where the producer declares order as a fact), no timestamps, no host
paths, no environment data, no random hashing iteration order.

Provenance gate (all checks run BEFORE any output byte is written; any failure
exits 1 with NO output):

  1. every frozen input file exists and its sha256 equals the frozen value;
     every JSON input parses; every TSV input has the frozen header/row count;
  2. the repo is a git work tree and every input path's blob at HEAD hashes to
     the frozen value (the inputs are the frozen mailbox-base content);
  3. each producer artifact is internally consistent (its own declared counts
     reconcile with its records);
  4. the four producers are input-compatible: identical module_path and
     go_directive where declared, and identical values for every equally
     scoped hash/count field that more than one producer declares.

Stop conditions (exit 1, no output): any gate failure above, a duplicate
canonical key inside a producer's joinable set, or an ambiguous join (one
producer record matching two registry nodes, or two producer records matching
one node). Records that fail exact-identity position verification are NOT
joined — they are emitted verbatim under explicit unmatched sections with the
failing evidence; identity is never resolved by name alone.

Usage:
  python3 join.py [--repo <repo-root>] [--out-dir <output-dir>]

Defaults derive from this script's location: repo root three directories up,
output in <repo>/zcode_docs/artifacts/ZSB-F14.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import subprocess
import sys
from pathlib import Path

TASK_ID = "ZSB-F14"
GENERATOR = "zcode_docs/tools/ZSB-F14"
# Declared batch source base (frozen batch contract); the four producers each
# declare their own frozen source base, recorded per producer below.
DECLARED_BATCH_SOURCE_BASE = "147231777d3e84e2519df8f27f4166bd506cc8be"
# Mailbox base whose tree carries the frozen input artifacts below.
MAILBOX_BASE = "3ec596f13d83687e4157691b767dabb9d5fd3dee"

# Frozen inputs: (task, repo-relative path, sha256 of exact file bytes).
FROZEN_INPUTS = [
    ("ZSB-E02", "zcode_docs/artifacts/ZSB-E02/nodes.json",
     "c4686ad0dcabc9816b66f76709421a68adedc50074e6253f0b233281edc51720"),
    ("ZSB-E02", "zcode_docs/artifacts/ZSB-E02/type_to_referenced.json",
     "3b3ba95fe7b60ea235818ab32dc5f4f655445349f4b3431fd5881832533116a3"),
    ("ZSB-E02", "zcode_docs/artifacts/ZSB-E02/referenced_to_type.json",
     "e1c4f7a0fde684e8af3f5d0c204c284bc6accbe664f5e92c1acad894f2b401e0"),
    ("ZSB-E02", "zcode_docs/artifacts/ZSB-E02/non_xui_type_references.json",
     "5076cfa3c0b5045c0a69455878949e6ca671f0c1da5c0c3f7e6eb1d447e9fe09"),
    ("ZSB-E02", "zcode_docs/artifacts/ZSB-E02/summary.json",
     "0ea83f0be4ae8d509318092abdfdc81fef9a934f3413353e8ed217aa635dc83b"),
    ("ZSB-E04", "zcode_docs/artifacts/ZSB-E04/structs.json",
     "57f25adde3cc9872a76e77977c15f211ad877c60aa13d23027c4a4df844812bf"),
    ("ZSB-E04", "zcode_docs/artifacts/ZSB-E04/fields.tsv",
     "fa78cdfab5da431069adccaaf91ba3490b502a4b893862761d5446df27147084"),
    ("ZSB-E05", "zcode_docs/artifacts/ZSB-E05/interfaces.json",
     "80280561ac1f5a5b1e0cf999356d194380d2433117149c0824aeea511db113a6"),
    ("ZSB-E05", "zcode_docs/artifacts/ZSB-E05/interfaces.tsv",
     "5762133342f3b22f52c27d162331806399b8db3427aed0329ad231d58bfa6d34"),
    ("ZSB-C02", "zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json",
     "d2173f5dc1db147347cf9c9264bbc3487de7d3a5e12e9cc613b7d0874bf20337"),
]

E04_FIELDS_TSV_COLUMNS = [
    "package_path", "struct_file", "struct_line", "struct_name", "struct_kind",
    "field_name", "field_line", "type", "exported", "embedded", "tag_keys",
    "tag_literal", "tag_present",
]
E05_INTERFACES_TSV_COLUMNS = [
    "package_path", "interface", "test_only", "declaration_file",
    "declaration_line", "declaration_column", "element", "name", "detail",
]

NAMED_TYPE_KINDS = ("alias", "basic", "interface", "signature", "struct")


class GateError(Exception):
    """Raised for any provenance/consistency/compatibility failure."""


def fail(msg: str) -> None:
    raise GateError(msg)


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def site_tuple(site: dict) -> tuple:
    return (site.get("file", ""), site.get("line", 0), site.get("column", 0))


def node_identity(node: dict) -> tuple:
    """Full E02 node identity tuple (never name-only)."""
    return (
        node["package_path"], node.get("receiver", ""), node["name"],
        node["kind"], node["file"], node["line"], node["column"],
    )


def canonical_key(package_path: str, name: str) -> str:
    return f"{package_path}.{name}"


def signature_key(node: dict) -> str:
    """Canonical E02 signature identity (documented join convention)."""
    if node.get("receiver"):
        return f"{node['package_path']}.({node['receiver']}).{node['name']}"
    return f"{node['package_path']}.{node['name']}"


# ---------------------------------------------------------------------------
# gate step 1 + 2: frozen inputs exist, hash-match on disk AND at git HEAD
# ---------------------------------------------------------------------------

def load_frozen_inputs(repo: Path) -> dict:
    inputs: dict[str, dict] = {}
    for task, rel, expected in FROZEN_INPUTS:
        path = repo / rel
        if not path.is_file():
            fail(f"input missing: {rel}")
        data = path.read_bytes()
        got = sha256_bytes(data)
        if got != expected:
            fail(f"input hash mismatch: {rel}: expected {expected}, got {got}")
        if rel.endswith(".json"):
            try:
                inputs[rel] = json.loads(data.decode("utf-8"))
            except (UnicodeDecodeError, json.JSONDecodeError) as exc:
                fail(f"input malformed JSON: {rel}: {exc}")
        else:
            inputs[rel] = data.decode("utf-8")
    return inputs


def gate_git_head_content(repo: Path) -> None:
    try:
        probe = subprocess.run(
            ["git", "-C", str(repo), "rev-parse", "--git-dir"],
            capture_output=True, text=True, check=False,
        )
    except OSError as exc:
        fail(f"git unavailable for provenance gate: {exc}")
    if probe.returncode != 0:
        fail(f"not a git work tree: {repo}")
    for _task, rel, expected in FROZEN_INPUTS:
        blob = subprocess.run(
            ["git", "-C", str(repo), "show", f"HEAD:{rel}"],
            capture_output=True, check=False,
        )
        if blob.returncode != 0:
            fail(f"input not present at git HEAD: {rel}")
        got = sha256_bytes(blob.stdout)
        if got != expected:
            fail(
                f"input at git HEAD does not match frozen mailbox base: {rel}: "
                f"expected {expected}, got {got}"
            )


# ---------------------------------------------------------------------------
# gate step 3: per-producer internal consistency
# ---------------------------------------------------------------------------

def check_e02_consistency(raw: dict) -> None:
    summary = raw["zcode_docs/artifacts/ZSB-E02/summary.json"]
    nodes = raw["zcode_docs/artifacts/ZSB-E02/nodes.json"]
    t2r = raw["zcode_docs/artifacts/ZSB-E02/type_to_referenced.json"]
    r2t = raw["zcode_docs/artifacts/ZSB-E02/referenced_to_type.json"]
    nx = raw["zcode_docs/artifacts/ZSB-E02/non_xui_type_references.json"]
    counts = summary["counts"]
    if len(nodes["nodes"]) != counts["node_count"]:
        fail("ZSB-E02 nodes.json length disagrees with summary node_count")
    if len(t2r["nodes"]) != counts["node_with_outgoing_count"]:
        fail("ZSB-E02 type_to_referenced length disagrees with summary")
    if len(r2t["types"]) != counts["referenced_type_count"]:
        fail("ZSB-E02 referenced_to_type length disagrees with summary")
    if len(nx["items"]) != counts["non_xui_reference_count"]:
        fail("ZSB-E02 non_xui_type_references length disagrees with summary")
    kind_counts: dict[str, int] = {}
    for entry in nodes["nodes"]:
        kind_counts[entry["node"]["kind"]] = kind_counts.get(entry["node"]["kind"], 0) + 1
    named_kinds = {k: v for k, v in kind_counts.items() if k in NAMED_TYPE_KINDS}
    if named_kinds != counts["named_type_kind_counts"]:
        fail("ZSB-E02 named-type kind counts disagree with summary")
    if sum(named_kinds.values()) != counts["named_type_count"]:
        fail("ZSB-E02 named_type_count disagrees with per-kind totals")
    if kind_counts.get("func", 0) != counts["function_count"]:
        fail("ZSB-E02 function_count disagrees with nodes")
    if kind_counts.get("method", 0) != counts["method_count"]:
        fail("ZSB-E02 method_count disagrees with nodes")


def check_e04_consistency(raw: dict) -> None:
    structs = raw["zcode_docs/artifacts/ZSB-E04/structs.json"]
    meta = structs["meta"]
    if len(structs["structs"]) != meta["struct_count"]:
        fail("ZSB-E04 structs.json length disagrees with meta struct_count")
    field_total = sum(s["field_count"] for s in structs["structs"])
    if field_total != meta["field_count"]:
        fail("ZSB-E04 summed field_count disagrees with meta field_count")
    tsv = raw["zcode_docs/artifacts/ZSB-E04/fields.tsv"]
    lines = tsv.splitlines()
    header = lines[0].split("\t")
    if header != E04_FIELDS_TSV_COLUMNS:
        fail(f"ZSB-E04 fields.tsv header mismatch: {header}")
    if len(lines) - 1 != meta["field_count"]:
        fail("ZSB-E04 fields.tsv row count disagrees with meta field_count")


def check_e05_consistency(raw: dict) -> None:
    interfaces = raw["zcode_docs/artifacts/ZSB-E05/interfaces.json"]
    meta = interfaces["meta"]
    items = interfaces["interfaces"]
    if len(items) != meta["interface_count"]:
        fail("ZSB-E05 interfaces.json length disagrees with meta interface_count")
    for field in ("explicit_method_count", "expanded_method_count",
                  "embedded_element_count"):
        total = sum(i[field] for i in items)
        if total != meta[field]:
            fail(f"ZSB-E05 summed {field} disagrees with meta")
    tsv = raw["zcode_docs/artifacts/ZSB-E05/interfaces.tsv"]
    lines = tsv.splitlines()
    if lines[0].split("\t") != E05_INTERFACES_TSV_COLUMNS:
        fail("ZSB-E05 interfaces.tsv header mismatch")
    element_counts: dict[str, int] = {}
    for row in lines[1:]:
        cells = row.split("\t")
        if len(cells) != len(E05_INTERFACES_TSV_COLUMNS):
            fail("ZSB-E05 interfaces.tsv row column-count mismatch")
        element_counts[cells[6]] = element_counts.get(cells[6], 0) + 1
    if element_counts.get("interface", 0) != meta["interface_count"]:
        fail("ZSB-E05 interfaces.tsv interface rows disagree with meta")
    for element, field in (("explicit_method", "explicit_method_count"),
                           ("expanded_method", "expanded_method_count"),
                           ("embedded_element", "embedded_element_count")):
        if element_counts.get(element, 0) != meta[field]:
            fail(f"ZSB-E05 interfaces.tsv {element} rows disagree with meta {field}")


def check_c02_consistency(raw: dict) -> None:
    sat = raw["zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json"]
    meta = sat["meta"]
    records = sat["records"]
    prod_keys = {
        (r["interface"]["package"], r["interface"]["name"])
        for r in records if not r["test_only"]
    }
    if len(prod_keys) != meta["inputs"]["named_interface_count"]:
        fail("ZSB-C02 distinct production interfaces disagree with meta inputs")
    seen = set()
    for r in records:
        key = (
            r["interface"]["package"], r["interface"]["name"],
            r["interface"]["file"], r["interface"]["line"],
            r["type"]["package"], r["type"]["name"],
            r["type"]["file"], r["type"]["line"], r["form"],
        )
        if key in seen:
            fail(f"ZSB-C02 duplicate satisfaction pair: {key}")
        seen.add(key)


# ---------------------------------------------------------------------------
# gate step 4: cross-producer input compatibility
# ---------------------------------------------------------------------------

def check_producer_compatibility(raw: dict) -> dict:
    e02m = raw["zcode_docs/artifacts/ZSB-E02/summary.json"]["meta"]
    e04m = raw["zcode_docs/artifacts/ZSB-E04/structs.json"]["meta"]
    e05m = raw["zcode_docs/artifacts/ZSB-E05/interfaces.json"]["meta"]
    c02m = raw["zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json"]["meta"]
    metas = {"ZSB-E02": e02m, "ZSB-E04": e04m, "ZSB-E05": e05m, "ZSB-C02": c02m}

    modules = {m["module_path"] for m in metas.values()}
    if len(modules) != 1:
        fail(f"module_path disagreement across producers: {modules}")
    directives = {m["go_directive"] for m in metas.values() if "go_directive" in m}
    if len(directives) != 1:
        fail(f"go_directive disagreement across producers: {directives}")

    # Normalize declared scoped input fields: ZSB-C02 nests its production
    # input facts under meta.inputs; the other producers declare them at the
    # meta top level. Lookup covers both positions.
    def declared(meta: dict, field: str):
        if field in meta:
            return meta[field]
        inputs = meta.get("inputs")
        if isinstance(inputs, dict) and field in inputs:
            return inputs[field]
        return None

    # Equally-scoped hash/count fields: every producer declaring the field
    # must carry the same value. prod_go_files_sha256 / prod_go_file_count
    # cover the production .go file set; go_mod_sha256 / go_sum_sha256 cover
    # the module files; input_go_files_sha256 / input_go_file_count cover the
    # declaring producer's own input scope (comparable when shared).
    comparable = [
        "prod_go_files_sha256", "prod_go_file_count",
        "go_mod_sha256", "go_sum_sha256",
        "input_go_files_sha256", "input_go_file_count",
    ]
    checks = []
    for field in comparable:
        values = {
            task: declared(meta, field)
            for task, meta in metas.items() if declared(meta, field) is not None
        }
        if len(values) > 1 and len(set(values.values())) != 1:
            fail(f"scoped input field {field} disagrees across producers: {values}")
        if len(values) > 1:
            checks.append({
                "field": field,
                "declared_by": sorted(values),
                "value": values[next(iter(sorted(values)))],
                "equal": True,
            })
    if not checks:
        fail("no comparable scoped input field found across producers")

    # The production-scope group (the producers declaring the identical
    # prod_go_files_sha256) must also agree on its package universe where
    # declared. ZSB-E05's packages list spans production + *_test.go packages
    # (a different scope) and is reported as a distinct scope fact instead of
    # being compared.
    prod_group = sorted(
        task for task, meta in metas.items() if declared(meta, "prod_go_files_sha256"))
    prod_packages = {
        task: tuple(meta["packages"]) for task, meta in metas.items()
        if declared(meta, "prod_go_files_sha256") and "packages" in meta
    }
    if len(set(prod_packages.values())) != 1:
        fail(
            "production-scope packages lists disagree: "
            + str({t: len(p) for t, p in prod_packages.items()})
        )
    prod_counts = {
        task: meta["package_count"] for task, meta in metas.items()
        if declared(meta, "prod_go_files_sha256") and "package_count" in meta
    }
    if len(set(prod_counts.values())) != 1:
        fail(f"production-scope package_count disagrees: {prod_counts}")
    checks.append({
        "field": "packages (production-scope group only)",
        "declared_by": sorted(prod_packages),
        "value": len(next(iter(prod_packages.values()))),
        "equal": True,
    })
    return {
        "verdict": "compatible",
        "module_path": sorted(modules)[0],
        "go_directive": sorted(directives)[0] if directives else None,
        "source_base_commits": {t: metas[t]["source_base_commit"] for t in sorted(metas)},
        "source_base_note": (
            "producers declare their own frozen source bases; ZSB-E02, ZSB-E04 "
            "and ZSB-C02 declare the identical production Go input hash "
            "(prod_go_files_sha256), proving the three production-scoped "
            "artifacts analyzed byte-identical production input; ZSB-E05 "
            "declares the same go.mod/go.sum hashes as ZSB-E02 over its wider "
            "production+test scope"
        ),
        "production_scope_group": prod_group,
        "equal_scope_checks": checks,
        "distinct_scope_facts": [
            {"producer": "ZSB-E05",
             "input_go_file_count": e05m["input_go_file_count"],
             "scope": "git-tracked production and *_test.go files"},
            {"producer": "ZSB-C02",
             "prod_go_file_count": c02m["inputs"]["prod_go_file_count"],
             "scope": "production files only"},
        ],
    }


# ---------------------------------------------------------------------------
# join
# ---------------------------------------------------------------------------

def producer_ref(rel: str, source_base: str) -> dict:
    expected = {p: h for _t, p, h in FROZEN_INPUTS}
    return {
        "artifact": rel,
        "sha256": expected[rel],
        "source_base_commit": source_base,
    }


def build_bundle(raw: dict) -> tuple[dict, dict]:
    e02_nodes_doc = raw["zcode_docs/artifacts/ZSB-E02/nodes.json"]
    e02_t2r = raw["zcode_docs/artifacts/ZSB-E02/type_to_referenced.json"]
    e02_r2t = raw["zcode_docs/artifacts/ZSB-E02/referenced_to_type.json"]
    e02_nx = raw["zcode_docs/artifacts/ZSB-E02/non_xui_type_references.json"]
    e02_base = e02_nodes_doc["provenance"]["source_base_commit"]
    e04_doc = raw["zcode_docs/artifacts/ZSB-E04/structs.json"]
    e04_base = e04_doc["meta"]["source_base_commit"]
    e05_doc = raw["zcode_docs/artifacts/ZSB-E05/interfaces.json"]
    e05_base = e05_doc["meta"]["source_base_commit"]
    c02_doc = raw["zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json"]
    c02_base = c02_doc["meta"]["source_base_commit"]

    # --- registries keyed by canonical identity + exact position ----------
    named_nodes: dict[str, dict] = {}
    node_by_identity: dict[tuple, dict] = {}
    for entry in e02_nodes_doc["nodes"]:
        node = entry["node"]
        ident = node_identity(node)
        if ident in node_by_identity:
            fail(f"ZSB-E02 duplicate node identity: {ident}")
        node_by_identity[ident] = node
        if node["kind"] in NAMED_TYPE_KINDS:
            key = canonical_key(node["package_path"], node["name"])
            if key in named_nodes:
                fail(f"ZSB-E02 duplicate canonical named-type key: {key}")
            named_nodes[key] = node
    if len(named_nodes) != 162:  # frozen producer count, re-verified by gate
        fail(f"ZSB-E02 named-type registry size {len(named_nodes)} != 162")

    struct_nodes = {k: v for k, v in named_nodes.items() if v["kind"] == "struct"}
    interface_nodes = {k: v for k, v in named_nodes.items() if v["kind"] == "interface"}

    # --- E04 named structs -------------------------------------------------
    e04_by_key: dict[str, dict] = {}
    e04_anonymous = []
    e04_named_unmatched = []
    for struct in e04_doc["structs"]:
        if struct["kind"] != "named":
            e04_anonymous.append(struct)
            continue
        key = canonical_key(struct["package_path"], struct["name"])
        node = struct_nodes.get(key)
        if (
            node is not None
            and node["file"] == struct["file"]
            and node["line"] == struct["line"]
        ):
            if key in e04_by_key:
                fail(f"ZSB-E04 duplicate named struct key: {key}")
            e04_by_key[key] = struct
        else:
            e04_named_unmatched.append({
                "struct": struct,
                "e02_node_at_same_canonical_key": node,
                "evidence": (
                    "no ZSB-E02 struct node with identical package_path, name, "
                    "file and line" if node is None else
                    "ZSB-E02 node at canonical key has different file/line "
                    f"(e02 {node['file']}:{node['line']} vs "
                    f"e04 {struct['file']}:{struct['line']})"
                ),
            })

    # --- E05 interfaces -----------------------------------------------------
    e05_by_key: dict[str, dict] = {}
    e05_unmatched_e02 = []
    for iface in e05_doc["interfaces"]:
        key = canonical_key(iface["package_path"], iface["name"])
        if key in e05_by_key:
            fail(f"ZSB-E05 duplicate interface key: {key}")
        e05_by_key[key] = iface
        node = interface_nodes.get(key)
        joined = (
            node is not None
            and node["file"] == iface["declaration_file"]
            and node["line"] == iface["declaration_line"]
        )
        if not joined:
            e05_unmatched_e02.append({
                "canonical_key": key,
                "interface": iface,
                "e02_node_at_same_canonical_key": node,
                "evidence": (
                    "no ZSB-E02 interface node at this canonical key "
                    "(ZSB-E05 includes *_test.go declarations; ZSB-E02 covers "
                    "production files only; test_only="
                    f"{iface['test_only']})"
                ),
            })

    # --- C02 satisfaction pairs ---------------------------------------------
    c02_joined = []
    c02_iface_unresolved = []
    c02_type_unresolved = []
    for record in c02_doc["records"]:
        iface = record["interface"]
        typ = record["type"]
        iface_key = canonical_key(iface["package"], iface["name"])
        iface_node = interface_nodes.get(iface_key)
        iface_e02 = iface_node is not None and (
            iface_node["file"] == iface["file"] and iface_node["line"] == iface["line"]
        )
        iface_e05 = iface_key in e05_by_key and (
            e05_by_key[iface_key]["declaration_file"] == iface["file"]
            and e05_by_key[iface_key]["declaration_line"] == iface["line"]
        )
        type_key = canonical_key(typ["package"], typ["name"])
        type_node = named_nodes.get(type_key)
        type_joined = type_node is not None and (
            type_node["file"] == typ["file"] and type_node["line"] == typ["line"]
        )
        if type_joined and "kind" in typ and typ["kind"] != type_node["kind"]:
            fail(f"ZSB-C02 type kind disagrees with ZSB-E02 node: {type_key}")
        if not (iface_e02 or iface_e05):
            c02_iface_unresolved.append({
                "record": record,
                "evidence": (
                    "interface side matches no ZSB-E02 interface node (package, "
                    "name, file, line) and no ZSB-E05 interface declaration "
                    "(package, name, declaration_file, declaration_line)"
                ),
            })
            continue
        if not type_joined:
            c02_type_unresolved.append({
                "record": record,
                "evidence": (
                    "type side matches no ZSB-E02 named-type node with identical "
                    "package, name, file and line; record test_only="
                    f"{record['test_only']}, type declared in {typ['file']} "
                    "(ZSB-E02 covers production files only)"
                ),
            })
            continue
        c02_joined.append({
            "record": record,
            "interface_key": iface_key,
            "type_key": type_key,
        })

    # --- universe of canonical keys -----------------------------------------
    universe: dict[str, dict] = {}
    for key, node in named_nodes.items():
        universe[key] = {
            "package_path": node["package_path"],
            "name": node["name"],
            "kind": node["kind"],
            "file": node["file"],
            "line": node["line"],
            "column": node["column"],
        }
    for key, iface in e05_by_key.items():
        if key in universe:
            continue
        universe[key] = {
            "package_path": iface["package_path"],
            "name": iface["name"],
            "kind": "interface",
            "file": iface["declaration_file"],
            "line": iface["declaration_line"],
            "column": iface["declaration_column"],
        }

    # --- E02 attachments ------------------------------------------------------
    outgoing_by_key: dict[str, list] = {}
    for entry in e02_t2r["nodes"]:
        node = entry["node"]
        if node["kind"] not in NAMED_TYPE_KINDS:
            continue
        key = canonical_key(node["package_path"], node["name"])
        if node_identity(node) != node_identity(named_nodes[key]):
            fail(f"ZSB-E02 outgoing source identity mismatch: {key}")
        outgoing_by_key[key] = entry["referenced"]
    incoming_by_key: dict[str, list] = {}
    for entry in e02_r2t["types"]:
        node = entry["type"]
        key = canonical_key(node["package_path"], node["name"])
        if node_identity(node) != node_identity(named_nodes[key]):
            fail(f"ZSB-E02 incoming target identity mismatch: {key}")
        incoming_by_key[key] = entry["referenced_by"]
    methods_by_key: dict[str, list] = {}
    for entry in e02_nodes_doc["nodes"]:
        node = entry["node"]
        if node["kind"] != "method":
            continue
        key = canonical_key(node["package_path"], node["receiver"])
        if key not in named_nodes:
            fail(f"ZSB-E02 method receiver outside named registry: {key}")
        methods_by_key.setdefault(key, []).append(node)
    node_site_counts = {
        canonical_key(e["node"]["package_path"], e["node"]["name"]): e["outgoing_site_count"]
        for e in e02_nodes_doc["nodes"]
        if e["node"]["kind"] in NAMED_TYPE_KINDS
    }
    nonxui_by_key: dict[str, list] = {}
    for item in e02_nx["items"]:
        source = item["source"]
        if source["kind"] not in NAMED_TYPE_KINDS:
            continue
        key = canonical_key(source["package_path"], source["name"])
        if node_identity(source) != node_identity(named_nodes[key]):
            fail(f"ZSB-E02 non-XUI source identity mismatch: {key}")
        nonxui_by_key.setdefault(key, []).append(item)

    # --- C02 attachments ------------------------------------------------------
    implements_by_key: dict[str, list] = {}
    implemented_by_key: dict[str, list] = {}
    for joined in c02_joined:
        record = joined["record"]
        implements_by_key.setdefault(joined["type_key"], []).append(record)
        implemented_by_key.setdefault(joined["interface_key"], []).append(record)
    # interface-side-attached facts for pairs whose type side is unmatched:
    # preserved on the interface dossier, flagged, never dropped.
    implemented_by_unresolved: dict[str, list] = {}
    for item in c02_type_unresolved:
        record = item["record"]
        iface = record["interface"]
        key = canonical_key(iface["package"], iface["name"])
        implemented_by_unresolved.setdefault(key, []).append(record)

    # --- assemble dossiers ------------------------------------------------------
    types_out: dict[str, dict] = {}
    for key in sorted(universe):
        ident = universe[key]
        dossier: dict = {
            "canonical_key": key,
            "package_path": ident["package_path"],
            "name": ident["name"],
            "kind": ident["kind"],
            "file": ident["file"],
            "line": ident["line"],
            "column": ident["column"],
        }
        present_in = ["ZSB-E02"] if key in named_nodes else []
        if key in e04_by_key:
            present_in.append("ZSB-E04")
        if key in e05_by_key:
            present_in.append("ZSB-E05")
        if key in implements_by_key or key in implemented_by_key \
                or key in implemented_by_unresolved:
            present_in.append("ZSB-C02")
        dossier["present_in"] = sorted(present_in)

        node = named_nodes.get(key)
        iface = e05_by_key.get(key)
        declaration: dict = {}
        if node is not None:
            declaration["zsb_e02"] = {
                "producer": producer_ref(
                    "zcode_docs/artifacts/ZSB-E02/nodes.json", e02_base),
                "node": dict(node),
                "outgoing_site_count": node_site_counts[key],
            }
        if iface is not None:
            declaration["zsb_e05"] = {
                "producer": producer_ref(
                    "zcode_docs/artifacts/ZSB-E05/interfaces.json", e05_base),
                "record": iface,
            }
        dossier["declaration"] = declaration

        methods = methods_by_key.get(key)
        dossier["methods"] = None if methods is None else {
            "producer": producer_ref(
                "zcode_docs/artifacts/ZSB-E02/nodes.json", e02_base),
            "model": ("ZSB-E02 method nodes whose package_path and receiver "
                      "base type name equal this canonical key"),
            "items": sorted(
                methods, key=lambda m: (m["file"], m["line"], m["column"], m["name"])),
        }

        outgoing = outgoing_by_key.get(key)
        incoming = incoming_by_key.get(key)
        nonxui = nonxui_by_key.get(key)
        dependencies: dict = {}
        if outgoing is not None or incoming is not None or nonxui is not None:
            if outgoing is not None:
                dependencies["outgoing"] = {
                    "producer": producer_ref(
                        "zcode_docs/artifacts/ZSB-E02/type_to_referenced.json",
                        e02_base),
                    "items": sorted(
                        (
                            {
                                "target_key": canonical_key(
                                    r["type"]["package_path"], r["type"]["name"]),
                                "target_kind": r["type"]["kind"],
                                "target": r["type"],
                                "role": r["role"],
                                "site_count": r["site_count"],
                                "sites": r["sites"],
                            }
                            for r in outgoing
                        ),
                        key=lambda i: (i["target_key"], i["role"],
                                       tuple(map(site_tuple, i["sites"]))),
                    ),
                }
            if incoming is not None:
                dependencies["incoming"] = {
                    "producer": producer_ref(
                        "zcode_docs/artifacts/ZSB-E02/referenced_to_type.json",
                        e02_base),
                    "source_key_model": (
                        "package_path.Name for func/type nodes; "
                        "package_path.(Receiver).Name for method nodes"
                    ),
                    "items": sorted(
                        (
                            {
                                "source_key": signature_key(r["source"]),
                                "source_kind": r["source"]["kind"],
                                "source": r["source"],
                                "role": r["role"],
                                "site_count": r["site_count"],
                                "sites": r["sites"],
                            }
                            for r in incoming
                        ),
                        key=lambda i: (i["source_key"], i["role"],
                                       tuple(map(site_tuple, i["sites"]))),
                    ),
                }
            if nonxui is not None:
                dependencies["non_xui_references"] = {
                    "producer": producer_ref(
                        "zcode_docs/artifacts/ZSB-E02/non_xui_type_references.json",
                        e02_base),
                    "model": ("references from this declaration to non-XUI "
                              "named types (category external | predeclared | "
                              "type_param); source identity equals this "
                              "dossier's ZSB-E02 node"),
                    "items": sorted(
                        (
                            {
                                "category": item["category"],
                                "type_text": item["type_text"],
                                "site": item["site"],
                            }
                            for item in nonxui
                        ),
                        key=lambda i: (i["category"], i["type_text"],
                                       site_tuple(i["site"])),
                    ),
                }
        dossier["dependencies"] = dependencies

        struct = e04_by_key.get(key)
        dossier["struct_fields"] = None if struct is None else {
            "producer": producer_ref(
                "zcode_docs/artifacts/ZSB-E04/structs.json", e04_base),
            "join_evidence": (
                "joined to the ZSB-E02 struct node by identical package_path, "
                "name, file and line"),
            "field_count": struct["field_count"],
            "fields": struct["fields"],
            "field_order": "producer declaration order (source order fact)",
        }
        # interface methods live in declaration.zsb_e05.record verbatim
        # (explicit_methods, embedded_elements, expanded_method_set, counts)

        satisfaction: dict = {}
        impl = implements_by_key.get(key)
        if impl is not None:
            satisfaction["implements"] = {
                "producer": producer_ref(
                    "zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json",
                    c02_base),
                "model": ("ZSB-C02 pairs whose type side is this canonical key "
                          "and whose interface side resolves to a canonical "
                          "key by exact identity"),
                "items": sorted(
                    (
                        {
                            "interface_key": canonical_key(
                                r["interface"]["package"], r["interface"]["name"]),
                            "form": r["form"],
                            "test_only": r["test_only"],
                            "interface": r["interface"],
                            "required": r["required"],
                            "provided": r["provided"],
                        }
                        for r in impl
                    ),
                    key=lambda i: (i["interface_key"], i["form"]),
                ),
            }
        by = implemented_by_key.get(key)
        unresolved_by = implemented_by_unresolved.get(key)
        if by is not None or unresolved_by is not None:
            items = []
            for r in by or []:
                items.append({
                    "type_key": canonical_key(r["type"]["package"], r["type"]["name"]),
                    "type_side_joined": True,
                    "form": r["form"],
                    "test_only": r["test_only"],
                    "type": r["type"],
                    "required": r["required"],
                    "provided": r["provided"],
                })
            for r in unresolved_by or []:
                items.append({
                    "type_key": None,
                    "type_side_joined": False,
                    "form": r["form"],
                    "test_only": r["test_only"],
                    "type": r["type"],
                    "required": r["required"],
                    "provided": r["provided"],
                })
            satisfaction["implemented_by"] = {
                "producer": producer_ref(
                    "zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json",
                    c02_base),
                "model": ("ZSB-C02 pairs whose interface side is this canonical "
                          "key; type_side_joined=false pairs are also listed "
                          "verbatim under unmatched (their type side has no "
                          "canonical key in the ZSB-E02 registry)"),
                "items": sorted(
                    items,
                    key=lambda i: (
                        i["type_key"] or canonical_key(
                            i["type"]["package"], i["type"]["name"]),
                        i["form"]),
                ),
            }
        dossier["satisfaction"] = satisfaction
        types_out[key] = dossier

    unmatched = {
        "zsb_e04_named_structs_without_e02_node": {
            "producer": producer_ref(
                "zcode_docs/artifacts/ZSB-E04/structs.json", e04_base),
            "reason_model": (
                "a ZSB-E04 kind=named struct that joins no ZSB-E02 struct node "
                "by identical package_path, name, file and line"),
            "items": sorted(
                e04_named_unmatched,
                key=lambda i: (i["struct"]["package_path"], i["struct"]["name"])),
        },
        "zsb_e05_interfaces_without_e02_node": {
            "producer": producer_ref(
                "zcode_docs/artifacts/ZSB-E05/interfaces.json", e05_base),
            "reason_model": (
                "a ZSB-E05 interface that joins no ZSB-E02 interface node by "
                "identical package_path, name, declaration_file and "
                "declaration_line; still keyed in types from ZSB-E05 alone"),
            "items": sorted(
                e05_unmatched_e02,
                key=lambda i: (i["interface"]["package_path"], i["interface"]["name"])),
        },
        "zsb_c02_pairs_with_unresolved_interface_side": {
            "producer": producer_ref(
                "zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json",
                c02_base),
            "reason_model": (
                "a ZSB-C02 record whose interface side matches neither a "
                "ZSB-E02 interface node nor a ZSB-E05 interface declaration "
                "by exact identity"),
            "items": sorted(
                c02_iface_unresolved,
                key=lambda i: (
                    i["record"]["interface"]["package"],
                    i["record"]["interface"]["name"],
                    i["record"]["type"]["package"],
                    i["record"]["type"]["name"],
                    i["record"]["form"])),
        },
        "zsb_c02_pairs_with_unresolved_type_side": {
            "producer": producer_ref(
                "zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json",
                c02_base),
            "reason_model": (
                "a ZSB-C02 record whose type side matches no ZSB-E02 "
                "named-type node by identical package, name, file and line "
                "(all such records are test_only and declared in *_test.go "
                "files outside the ZSB-E02 production scope); the interface "
                "side still carries the fact, flagged type_side_joined=false"),
            "items": sorted(
                c02_type_unresolved,
                key=lambda i: (
                    i["record"]["interface"]["package"],
                    i["record"]["interface"]["name"],
                    i["record"]["type"]["package"],
                    i["record"]["type"]["name"],
                    i["record"]["form"])),
        },
    }

    classifications = {
        "zsb_e04_anonymous_structs": {
            "producer": producer_ref(
                "zcode_docs/artifacts/ZSB-E04/structs.json", e04_base),
            "classification": (
                "ZSB-E04 kind=anonymous struct records carry no package-level "
                "name and therefore no canonical named-type identity; recorded "
                "verbatim, never keyed"),
            "items": sorted(
                e04_anonymous,
                key=lambda s: (s["package_path"], s["file"], s["line"], s["column"])),
        },
        "zsb_e02_signature_nodes": {
            "producer": producer_ref(
                "zcode_docs/artifacts/ZSB-E02/nodes.json", e02_base),
            "classification": (
                "ZSB-E02 func/method signature nodes are not named types and "
                "are not keyed; method nodes are attached to their receiver "
                "type dossier; func and method nodes both remain visible as "
                "dependency source identities inside incoming edges"),
            "func_count": sum(
                1 for e in e02_nodes_doc["nodes"] if e["node"]["kind"] == "func"),
            "method_count": sum(
                1 for e in e02_nodes_doc["nodes"] if e["node"]["kind"] == "method"),
            "methods_attached_to_type_dossiers": len(methods_by_key),
        },
    }

    counts = {
        "canonical_type_count": len(types_out),
        "by_kind": {},
        "present_in_counts": {
            "zsb_e02": sum(1 for d in types_out.values() if "ZSB-E02" in d["present_in"]),
            "zsb_e04_struct_fields": sum(
                1 for d in types_out.values() if d["struct_fields"] is not None),
            "zsb_e05_interface_methods": sum(
                1 for d in types_out.values() if "zsb_e05" in d["declaration"]),
            "zsb_c02_implements": sum(
                1 for d in types_out.values() if d["satisfaction"].get("implements")),
            "zsb_c02_implemented_by": sum(
                1 for d in types_out.values()
                if d["satisfaction"].get("implemented_by")),
        },
        "structs_with_fields": sum(
            1 for d in types_out.values() if d["struct_fields"] is not None),
        "interfaces_with_e05_methods": sum(
            1 for d in types_out.values() if "zsb_e05" in d["declaration"]),
        "types_with_methods": sum(
            1 for d in types_out.values() if d["methods"] is not None),
        "types_with_dependencies": sum(
            1 for d in types_out.values() if d["dependencies"]),
        "reconciliation": {
            "zsb_e02_named_types": {
                "total": len(named_nodes), "keyed": len(named_nodes),
                "unmatched": 0},
            "zsb_e02_signature_nodes": {
                "total": sum(1 for e in e02_nodes_doc["nodes"]
                             if e["node"]["kind"] in ("func", "method")),
                "keyed": 0,
                "classified_not_a_named_type": sum(
                    1 for e in e02_nodes_doc["nodes"]
                    if e["node"]["kind"] in ("func", "method"))},
            "zsb_e04_named_structs": {
                "total": len(e04_by_key) + len(e04_named_unmatched),
                "joined": len(e04_by_key),
                "unmatched": len(e04_named_unmatched)},
            "zsb_e04_anonymous_structs": {
                "total": len(e04_anonymous), "keyed": 0,
                "classified_no_named_identity": len(e04_anonymous)},
            "zsb_e05_interfaces": {
                "total": len(e05_by_key),
                "joined_to_e02": len(e05_by_key) - len(e05_unmatched_e02),
                "unmatched_to_e02": len(e05_unmatched_e02),
                "keyed_from_e05_alone": len(e05_unmatched_e02)},
            "zsb_c02_pairs": {
                "total": len(c02_doc["records"]),
                "joined_both_sides": len(c02_joined),
                "unmatched_type_side": len(c02_type_unresolved),
                "unmatched_interface_side": len(c02_iface_unresolved)},
        },
    }
    for key, dossier in types_out.items():
        counts["by_kind"][dossier["kind"]] = counts["by_kind"].get(dossier["kind"], 0) + 1

    return types_out, unmatched, classifications, counts


# ---------------------------------------------------------------------------
# meta + output
# ---------------------------------------------------------------------------

def input_table(raw: dict) -> list:
    table = []
    bases = {
        "ZSB-E02": raw["zcode_docs/artifacts/ZSB-E02/nodes.json"]["provenance"][
            "source_base_commit"],
        "ZSB-E04": raw["zcode_docs/artifacts/ZSB-E04/structs.json"]["meta"][
            "source_base_commit"],
        "ZSB-E05": raw["zcode_docs/artifacts/ZSB-E05/interfaces.json"]["meta"][
            "source_base_commit"],
        "ZSB-C02": raw["zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json"][
            "meta"]["source_base_commit"],
    }
    generators = {
        "ZSB-E02": raw["zcode_docs/artifacts/ZSB-E02/summary.json"]["meta"]["generator"],
        "ZSB-E04": raw["zcode_docs/artifacts/ZSB-E04/structs.json"]["meta"]["generator"],
        "ZSB-E05": raw["zcode_docs/artifacts/ZSB-E05/interfaces.json"]["meta"]["generator"],
        "ZSB-C02": raw["zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json"][
            "meta"]["generator"],
    }
    for task, rel, digest in FROZEN_INPUTS:
        table.append({
            "task_id": task,
            "path": rel,
            "sha256": digest,
            "producer_source_base_commit": bases[task],
            "producer_generator": generators[task],
        })
    return table


def build_meta(compatibility: dict) -> dict:
    return {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "declared_batch_source_base": DECLARED_BATCH_SOURCE_BASE,
        "mailbox_base": MAILBOX_BASE,
        "inputs": None,  # filled by caller (dict ordering handled by sort_keys)
        "input_compatibility": compatibility,
        "join_model": (
            "pure mechanical join of frozen producer facts; canonical key = "
            "package_path + '.' + name, valid only because each producer's "
            "joinable set is verified duplicate-free at that key and every "
            "join additionally requires exact position agreement: ZSB-E04 "
            "kind=named structs join ZSB-E02 struct nodes on package_path, "
            "name, file, line; ZSB-E05 interfaces join ZSB-E02 interface "
            "nodes on package_path, name, declaration_file, declaration_line; "
            "ZSB-C02 sides join on package, name, file, line (type side "
            "against the ZSB-E02 named-type registry, interface side against "
            "the ZSB-E02 interface nodes or ZSB-E05 declarations); no join is "
            "ever made by name alone, and any identity or kind disagreement "
            "is a hard stop"),
        "edge_identity_model": (
            "dependency edges and non-XUI references attach to a canonical "
            "key only when the producer's own node identity tuple "
            "(package_path, receiver, name, kind, file, line, column) equals "
            "the registry node's tuple exactly; incoming-edge source_key is "
            "package_path.Name for func/type nodes and "
            "package_path.(Receiver).Name for method nodes"),
        "provenance_model": (
            "every fact container in a dossier carries its producer artifact "
            "path, the frozen sha256 of that artifact and the producer's own "
            "declared frozen source base commit; producer declaration order "
            "is preserved where the producer declares source order as a fact "
            "(ZSB-E04 fields, ZSB-E05 method lists)"),
        "determinism": (
            "output depends only on the frozen input bytes: JSON with sorted "
            "keys, explicit stable sort rules for every array, no timestamps, "
            "no host paths, no environment data"),
        "not_recorded": (
            "no ownership, contract, provider, consumer, layering or "
            "architecture conclusions are drawn; the bundle only re-joins "
            "producer facts"),
    }


def dumps_json(obj: object) -> str:
    return json.dumps(obj, indent=2, sort_keys=True, ensure_ascii=True) + "\n"


def main(argv: list[str]) -> int:
    here = Path(__file__).resolve().parent
    default_repo = here.parents[2]
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--repo", default=str(default_repo),
                        help="xui repo root (default: derived from script location)")
    parser.add_argument("--out-dir", default=None,
                        help="output directory (default: <repo>/zcode_docs/artifacts/ZSB-F14)")
    args = parser.parse_args(argv)

    repo = Path(args.repo).resolve()
    out_dir = Path(args.out_dir).resolve() if args.out_dir else repo / "zcode_docs/artifacts/ZSB-F14"

    try:
        gate_git_head_content(repo)
        raw = load_frozen_inputs(repo)
        check_e02_consistency(raw)
        check_e04_consistency(raw)
        check_e05_consistency(raw)
        check_c02_consistency(raw)
        compatibility = check_producer_compatibility(raw)
        types_out, unmatched, classifications, counts = build_bundle(raw)
    except GateError as exc:
        print(f"{TASK_ID} gate failure (no output written): {exc}", file=sys.stderr)
        return 1

    meta = build_meta(compatibility)
    meta["inputs"] = input_table(raw)

    types_doc = {
        "meta": meta,
        "counts": counts,
        "types": types_out,
        "unmatched": unmatched,
        "classifications": classifications,
    }
    summary_doc = {
        "meta": meta,
        "counts": counts,
    }

    out_dir.mkdir(parents=True, exist_ok=True)
    (out_dir / "types.json").write_bytes(dumps_json(types_doc).encode("utf-8"))
    (out_dir / "summary.json").write_bytes(dumps_json(summary_doc).encode("utf-8"))
    print(f"{TASK_ID}: wrote {out_dir / 'types.json'} and {out_dir / 'summary.json'}")
    print(f"canonical types: {counts['canonical_type_count']}; "
          f"c02 joined {counts['reconciliation']['zsb_c02_pairs']['joined_both_sides']}"
          f"/{counts['reconciliation']['zsb_c02_pairs']['total']}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
