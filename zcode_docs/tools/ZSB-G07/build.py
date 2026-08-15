#!/usr/bin/env python3
"""ZSB-G07 — Web navigation bundle (pure offline join, no re-analysis).

Joins nine accepted immutable Web-side artifacts into one navigation bundle
keyed by normalized module identity:

  - ZSB-B21 (module inventory): the 26 tracked web/** TS/TSX modules and
    their frozen per-file sha256 facts;
  - ZSB-B22 (import graph): import / export-from statements, binding lists
    and local TS-style resolution targets;
  - ZSB-B23 (export index): export declarations (named / reexport / default);
  - ZSB-C03 (consumers): TypeScript-checked export records with canonical
    (barrel-resolved) keys and per-consumer sites, plus external imports;
  - ZSB-E12 (type graph): named type declarations and exact type edges;
  - ZSB-E13 (JSX consumer graph): local components, JSX tag sites and
    TypeChecker-resolved canonical component keys;
  - ZSB-E14 (hook inventory): use* call sites, local hook definitions and
    symbol-resolved call->definition links;
  - ZSB-E15 (routes): react-router-dom route tables, route declarations,
    navigation links and dynamic navigation facts;
  - ZSB-E16 (CSS class crossindex): CSS class selectors vs literal
    className consumers.

Pure mechanical join of frozen JSON facts: no build, no TypeScript compiler,
no source re-analysis, no inference, no name-only matching. Ownership,
architecture, contracts, providers, consumers, readiness, quality, security,
compliance, dead-code and priority are never concluded.

Determinism: output depends only on the frozen input bytes read from the
pinned mailbox commit's git blobs — JSON with sorted keys, lists sorted by
explicit stable rules, indent 2 plus trailing newline, no timestamps, no
host paths, no environment data. Two runs produce byte-identical files.

Provenance gate (every check runs BEFORE any output byte is written; any
failure exits 1 with NO output):

  1. repo is a git work tree; the mailbox commit exists and equals the
     frozen pin; if HEAD is the mailbox commit the tree must be clean;
  2. every frozen input is read from the pinned mailbox blob, parses as
     JSON and hashes to its frozen sha256;
  3. producer source-base compatibility is RECOMPUTED, not trusted: every
     producer's declared input-file sha256 list is re-hashed from the git
     object store at the producer's declared source base, the aggregate
     input sha256 is recomputed with the producer's documented recipe
     (sha256 over sorted "<relpath>\\n<file-sha256>\\n" records), B21's 26
     module hashes are re-hashed at its base, and all 26 module files plus
     web/src/styles.css are proven byte-identical across every declared
     producer base and the task's frozen source base;
  4. per-producer internal reconciliation: every count a producer declares
     equals the records it ships (details: producer_reconciliation);
  5. cross-producer joins use exact normalized identities only (see
     identity_model): B23 named exports == C03 local exports on
     (module, name, line); B23 reexports == C03 reexports on
     (module, name, from-specifier, type_only); B22 resolved local
     bindings canonicalized through C03 records union B22 reexport
     bindings == the full C03 consumer triple set; E12 exported
     declarations, E13 exported components, E14 local hook definitions and
     E15 route element components are exact subsets of joined identities;
     every unmatched record is emitted explicitly, never guessed.

Usage:
  python3 build.py [--repo <repo-root>] [--out-dir <output-dir>]

Defaults derive from this script's location: repo root three directories
up, output in <repo>/zcode_docs/artifacts/ZSB-G07.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import subprocess
import sys
from pathlib import Path

TASK_ID = "ZSB-G07"
GENERATOR = "zcode_docs/tools/ZSB-G07"
KIND = "web-navigation-bundle"
# Frozen batch contract: read-only source base of this task.
DECLARED_SOURCE_BASE = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
# Mailbox base whose tree carries the frozen input artifacts below
# (current zcode/docs-mirror tip; PR target).
MAILBOX_BASE = "ca797b86661a501ec52a2206d69280186d3ec42c"

BASE_B = "f6f51dc66ed19dd08b32d64231741a7752e895d3"      # ZSB-B21/B22/B23
BASE_C = "7eb22808a8b23309b3a0672a36fb3e179f7bdccf"      # ZSB-C03
BASE_E = "772d0bb93401e62d52b9eaa272c89b810f413de6"      # ZSB-E12..E16

# Frozen inputs: (producer task, repo-relative path, sha256 of exact bytes).
FROZEN_INPUTS = [
    ("ZSB-B21", "zcode_docs/artifacts/ZSB-B21/module_inventory.json",
     "aec8cc190d16bb33187fcfa3c75727c64bcfc2f85eb952686a5870460d6f711c"),
    ("ZSB-B22", "zcode_docs/artifacts/ZSB-B22/import_graph.json",
     "09d54830d5d564c30e57bb2a134a85332a1b32e122917bea775498aba6d63e4f"),
    ("ZSB-B23", "zcode_docs/artifacts/ZSB-B23/exports.json",
     "24e8cf1aab04443bb13fb85c0b72c8f221e6b7b9ce2ce9c4ae77a012efe75f34"),
    ("ZSB-C03", "zcode_docs/artifacts/ZSB-C03/consumers.json",
     "5ed52a7d5024695534df1952e9ff1634f0d141c92ef1c59d644f8146a8d675cc"),
    ("ZSB-E12", "zcode_docs/artifacts/ZSB-E12/type_graph.json",
     "2ae11170ddc752877e57004994a6bed2eb66705662a62fd3e08d936a4b69718f"),
    ("ZSB-E13", "zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json",
     "1783fd83f7cae0d6f8424cb64bbfaf255558d403e0449689c23b9c78d5fd8396"),
    ("ZSB-E14", "zcode_docs/artifacts/ZSB-E14/hook_inventory.json",
     "bf2d2a4c4c2e16f085564938d96dfb013bd12bc42fce9bcfe2a772b6ff1ca6b4"),
    ("ZSB-E15", "zcode_docs/artifacts/ZSB-E15/routes.json",
     "235d9cc55a7422c42dfdb9fc0b4d88f24bd71a53955a950bc52e7c1f9a188fda"),
    ("ZSB-E16", "zcode_docs/artifacts/ZSB-E16/css-class-crossindex.json",
     "0f6fa14d587105c2636f1ee97a8cb46dbb06a30de7a831b02c63e5cc50ebd88e"),
]

PRODUCER_BASE = {
    "ZSB-B21": BASE_B, "ZSB-B22": BASE_B, "ZSB-B23": BASE_B,
    "ZSB-C03": BASE_C,
    "ZSB-E12": BASE_E, "ZSB-E13": BASE_E, "ZSB-E14": BASE_E,
    "ZSB-E15": BASE_E, "ZSB-E16": BASE_E,
}

CROSS_BASE_EVIDENCE_BASES = [BASE_B, BASE_C, BASE_E, DECLARED_SOURCE_BASE]

CSS_FILE = "web/src/styles.css"


class GateError(Exception):
    """A provenance/reconciliation gate failed: exit 1, write nothing."""


def die(msg: str) -> None:
    raise GateError(msg)


# ---------------------------------------------------------------- helpers

def run_git(repo: str, *args: str, check: bool = True):
    proc = subprocess.run(["git", "-C", repo, *args], capture_output=True)
    if check and proc.returncode != 0:
        die("git %s failed: %s" % (" ".join(args), proc.stderr.decode(errors="replace")))
    return proc


def blob(repo: str, commit: str, path: str) -> bytes | None:
    proc = run_git(repo, "show", "%s:%s" % (commit, path), check=False)
    return proc.stdout if proc.returncode == 0 else None


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def norm_mod(path: str) -> str:
    """Normalized module identity: repo-relative path under web/.

    Producers use two documented conventions: repo-relative 'web/src/...'
    (ZSB-B21/B22/B23/E16) and web-relative 'src/...' (ZSB-C03/E12/E13/
    E14/E15; declared in ZSB-E15 meta.path_convention). Normalization only
    ever prepends the exact 'web/' prefix when absent; it never edits,
    guesses or fuzzy-matches path segments.
    """
    if path.startswith("web/"):
        return path
    return "web/" + path


def sym_key(module: str, name: str) -> str:
    """Normalized symbol identity: '<normalized module>::<name>'."""
    return "%s::%s" % (norm_mod(module), name)


def norm_key(key: str) -> str:
    """Normalize a producer 'module::name' key."""
    module, sep, name = key.rpartition("::")
    if not sep:
        die("malformed producer symbol key (no '::'): %r" % key)
    return sym_key(module, name)


def prod_record(rec: dict, producer: str, **extra) -> dict:
    """Producer record verbatim + provenance + normalized join fields."""
    out = dict(rec)
    out["producer"] = producer
    for k, v in extra.items():
        out[k] = v
    return out


def clean_rec(obj):
    """Recursively normalize a copied record: sort dict keys, sort lists of
    dicts by their canonical JSON form (stable ordering), drop None values
    that only add noise? (kept: producer facts are preserved verbatim)."""
    if isinstance(obj, dict):
        return {k: clean_rec(obj[k]) for k in sorted(obj)}
    if isinstance(obj, list):
        items = [clean_rec(v) for v in obj]
        try:
            items.sort(key=lambda v: json.dumps(v, sort_keys=True))
        except TypeError:
            pass
        return items
    return obj


def json_bytes(obj) -> bytes:
    return (json.dumps(obj, indent=2, sort_keys=True,
                       ensure_ascii=False) + "\n").encode("utf-8")


def tsv_cell(v) -> str:
    s = "" if v is None else str(v)
    return s.replace("\\", "\\\\").replace("\t", "\\t").replace("\n", "\\n").replace("\r", "\\r")


def read_meta_file_list(doc: dict, producer: str):
    """Return (relpath_key, sha_key, files) for producers shipping input_files."""
    meta = doc.get("meta", doc)
    files = meta.get("input_files")
    if files is None:
        die("%s: missing meta.input_files" % producer)
    if files and "webRel" in files[0]:
        return "webRel", "sha", files
    if files and "path" in files[0]:
        return "path", "sha256", files
    die("%s: unknown input_files key convention" % producer)


# ---------------------------------------------------------------- gates

def gate_repo_and_inputs(repo: str):
    """Gate A: worktree, mailbox pin, clean-tree rule, 9 frozen input blobs.

    Input bytes are accepted only when the same frozen sha256 is present in
    three places: the working-tree file, the git HEAD blob and the pinned
    mailbox commit blob (the authoritative bytes used for the join, so the
    tool re-runs byte-identically even after this task's commit lands).
    """
    if run_git(repo, "rev-parse", "--is-inside-work-tree",
               check=False).stdout.strip() != b"true":
        die("%s is not a git work tree" % repo)
    if run_git(repo, "rev-parse", "--verify", "--quiet",
               "%s^{commit}" % MAILBOX_BASE, check=False).returncode != 0:
        die("mailbox commit %s not found in %s" % (MAILBOX_BASE, repo))
    head = run_git(repo, "rev-parse", "HEAD").stdout.decode().strip()
    if head == MAILBOX_BASE:
        for line in run_git(repo, "status", "--porcelain").stdout.decode().splitlines():
            if not line.startswith("??"):
                die("working tree has tracked modifications at the mailbox "
                    "commit: %s" % line.split(None, 1)[-1])
    docs = {}
    for producer, path, pin in FROZEN_INPUTS:
        # working tree copy
        disk = Path(repo) / path
        if not disk.is_file():
            die("input missing on disk: %s" % path)
        if sha256_bytes(disk.read_bytes()) != pin:
            die("on-disk hash mismatch for %s (expected frozen %s)" % (path, pin))
        # HEAD blob
        head_blob = blob(repo, "HEAD", path)
        if head_blob is None:
            die("input not present at git HEAD: %s" % path)
        if sha256_bytes(head_blob) != pin:
            die("input at git HEAD does not match frozen mailbox base: %s" % path)
        # pinned mailbox blob (authoritative join bytes)
        raw = blob(repo, MAILBOX_BASE, path)
        if raw is None:
            die("input missing at %s: %s" % (MAILBOX_BASE, path))
        got = sha256_bytes(raw)
        if got != pin:
            die("hash mismatch for %s: got %s, pinned %s" % (path, got, pin))
        try:
            docs[producer] = json.loads(raw)
        except ValueError as exc:
            die("input %s does not parse: %s" % (path, exc))
    return docs, head


def gate_source_base_compatibility(repo: str, docs: dict) -> dict:
    """Gate B: recompute every producer's input-hash provenance at its
    declared source base and prove the shared web tree is byte-identical
    across every declared base and the task source base."""
    evidence = {}

    # B21 module hashes at its own base.
    b21 = docs["ZSB-B21"]
    for m in b21["modules"]:
        raw = blob(repo, PRODUCER_BASE["ZSB-B21"], m["path"])
        if raw is None:
            die("B21 module missing at declared base: %s" % m["path"])
        if m["bytes"] != len(raw):
            die("B21 byte count mismatch for %s" % m["path"])
        if sha256_bytes(raw) != m["sha256"]:
            die("B21 sha256 mismatch for %s at %s" % (m["path"], PRODUCER_BASE["ZSB-B21"]))
    evidence["ZSB-B21"] = {
        "declared_source_base": PRODUCER_BASE["ZSB-B21"],
        "module_hashes_recomputed": len(b21["modules"]),
        "all_module_hashes_match": True,
    }

    # Producers with input_files + aggregate input sha.
    recipe = ("sha256 over sorted '<relpath>\\n<file-sha256>\\n' records "
              "(web-relative relpaths; declared by ZSB-E15 meta.input_hash_model "
              "and shared by ZSB-C03/E12/E13/E14/E16)")
    for producer in ("ZSB-C03", "ZSB-E12", "ZSB-E13", "ZSB-E14", "ZSB-E15", "ZSB-E16"):
        doc = docs[producer]
        meta = doc.get("meta", doc)
        rel_key, sha_key, files = read_meta_file_list(doc, producer)
        base = PRODUCER_BASE[producer]
        checked = 0
        for f in files:
            rel = f[rel_key]
            repo_rel = rel if rel.startswith("web/") else "web/" + rel
            raw = blob(repo, base, repo_rel)
            if raw is None:
                die("%s input file missing at %s: %s" % (producer, base, repo_rel))
            if sha256_bytes(raw) != f[sha_key]:
                die("%s input hash mismatch at %s: %s" % (producer, base, repo_rel))
            checked += 1
        recs = "".join(sorted("%s\n%s\n" % (f[rel_key], f[sha_key]) for f in files))
        aggregate = sha256_bytes(recs.encode("utf-8"))
        declared = meta["input_sha256"]
        if aggregate != declared:
            die("%s aggregate input_sha256 recomputed %s != declared %s"
                % (producer, aggregate, declared))
        evidence[producer] = {
            "declared_source_base": base,
            "input_files_rehashed": checked,
            "aggregate_input_sha256_recomputed": aggregate,
            "aggregate_input_sha256_matches": True,
        }

    # Cross-base identity of the shared web tree (26 modules + styles.css).
    b21 = docs["ZSB-B21"]
    shared = [m["path"] for m in b21["modules"]] + [CSS_FILE]
    per_file = {}
    for path in sorted(shared):
        ref = blob(repo, CROSS_BASE_EVIDENCE_BASES[0], path)
        if ref is None:
            die("shared web file missing at %s: %s" % (CROSS_BASE_EVIDENCE_BASES[0], path))
        ref_hash = sha256_bytes(ref)
        for base in CROSS_BASE_EVIDENCE_BASES[1:]:
            other = blob(repo, base, path)
            if other is None or sha256_bytes(other) != ref_hash:
                die("shared web file %s differs between declared bases" % path)
        per_file[path] = ref_hash
    evidence["shared_web_tree"] = {
        "bases_compared": list(CROSS_BASE_EVIDENCE_BASES),
        "files_proven_byte_identical": len(shared),
        "files": {p: per_file[p] for p in sorted(per_file)},
        "recipe": "git blob sha256 re-hashed at every declared producer base "
                  "and at the task source base " + DECLARED_SOURCE_BASE,
    }
    return evidence


def gate_producer_internal(docs: dict) -> dict:
    """Gate C: every producer's declared counts reconcile with its records."""
    rec = {}

    # ---- ZSB-B21
    d = docs["ZSB-B21"]
    mods = d["modules"]
    by_kind = {"ts": 0, "tsx": 0, "js": 0, "jsx": 0}
    for m in mods:
        by_kind[m["kind"]] += 1
    c = d["counts"]
    expect = {
        "total": len(mods) == c["total"],
        "ts": by_kind["ts"] == c["ts"],
        "tsx": by_kind["tsx"] == c["tsx"],
        "js": by_kind["js"] == c["js"],
        "jsx": by_kind["jsx"] == c["jsx"],
        "parsed": sum(1 for m in mods if m["parser_status"] == "parsed") == c["parsed"],
        "failed": sum(1 for m in mods if m["parser_status"] != "parsed") == c["failed"],
    }
    paths = [m["path"] for m in mods]
    if len(set(paths)) != len(paths):
        die("B21 duplicate module path")
    if d["parse_failures"] != [] or c["failed"] != 0:
        die("B21 declares parse failures")
    rec["ZSB-B21"] = {"declared": dict(sorted(c.items())), "recomputed": dict(sorted(by_kind.items())),
                      "checks": expect, "reconciled": all(expect.values())}

    # ---- ZSB-B22
    d = docs["ZSB-B22"]
    edges = d["edges"]
    c = d["counts"]
    stmt_import = sum(1 for e in edges if e["statement_type"] == "import")
    stmt_reexport = len(edges) - stmt_import
    kind_local = sum(1 for e in edges if e["specifier_kind"] == "local")
    kind_package = sum(1 for e in edges if e["specifier_kind"] == "package")
    resolved = sum(1 for e in edges if e["resolution"].get("resolved") is True)
    dangling = len(d["dangling_edges"])
    type_only = sum(1 for e in edges if e.get("type_only"))
    by_form = {}
    for e in edges:
        by_form[e["form"]] = by_form.get(e["form"], 0) + 1
    expect = {
        "edges": len(edges) == c["edges"],
        "imports": stmt_import == c["imports"],
        "reexports": stmt_reexport == c["reexports"],
        "local": kind_local == c["local"],
        "package": kind_package == c["package"],
        "builtin": (sum(1 for e in edges if e["specifier_kind"] == "builtin") == c["builtin"]),
        "type_only": type_only == c["type_only"],
        "resolved": resolved == c["resolved"],
        "dangling": dangling == c["dangling"],
        "by_form": dict(sorted(by_form.items())) == dict(sorted(c["by_form"].items())),
    }
    if not all(expect.values()):
        die("B22 count reconciliation failed: %r" % {k: v for k, v in expect.items() if not v})
    rec["ZSB-B22"] = {"declared": dict(sorted(c.items())),
                      "recomputed": {"edges": len(edges), "imports": stmt_import,
                                     "reexports": stmt_reexport, "local": kind_local,
                                     "package": kind_package, "resolved": resolved,
                                     "dangling": dangling, "type_only": type_only,
                                     "by_form": dict(sorted(by_form.items()))},
                      "checks": expect, "reconciled": True}

    # ---- ZSB-B23
    d = docs["ZSB-B23"]
    exps = d["exports"]
    c = d["counts"]
    by_cat, by_kind = {}, {}
    for e in exps:
        by_cat[e["category"]] = by_cat.get(e["category"], 0) + 1
        by_kind[e["kind"]] = by_kind.get(e["kind"], 0) + 1
    expect = {
        "total": len(exps) == c["total"],
        "by_category": dict(sorted(by_cat.items())) == dict(sorted(c["by_category"].items())),
        "by_kind": dict(sorted(by_kind.items())) == dict(sorted(c["by_kind"].items())),
    }
    if not all(expect.values()):
        die("B23 count reconciliation failed")
    if sum(by_cat.values()) != len(exps):
        die("B23 category sums")
    rec["ZSB-B23"] = {"declared": dict(sorted(c.items())),
                      "recomputed": {"total": len(exps), "by_category": dict(sorted(by_cat.items())),
                                     "by_kind": dict(sorted(by_kind.items()))},
                      "checks": expect, "reconciled": True}

    # ---- ZSB-C03
    d = docs["ZSB-C03"]
    c = dict(d["meta"]["counts"])
    exps = d["exports"]
    local = [e for e in exps if e["declaration"] == "local"]
    reexp = [e for e in exps if e["declaration"] != "local"]
    usage_counts = {"value": 0, "type": 0, "reexport": 0}
    for e in local:
        for x in e["consumers"]:
            if x["usage"] not in usage_counts:
                die("C03 unknown consumer usage %r" % x["usage"])
            usage_counts[x["usage"]] += 1
            if x["usage"] == "value" and x["type_only"]:
                die("C03 value consumer marked type_only")
            if x["usage"] == "type" and not x["type_only"]:
                die("C03 type consumer not marked type_only")
    val_cons = usage_counts["value"]
    type_cons = usage_counts["type"]
    reexp_cons = usage_counts["reexport"]
    expect = {
        "exports": len(exps) == c["exports"],
        "local_exports": len(local) == c["local_exports"],
        "reexport_records": len(reexp) == c["reexport_records"],
        "value_consumers": val_cons == c["value_consumers"],
        "type_consumers": type_cons == c["type_consumers"],
        "reexport_consumers": reexp_cons == c["reexport_consumers"],
        "external_imports": len(d["external_imports"]) == c["external_imports"],
        "unresolved_imports": len(d["unresolved_imports"]) == c["unresolved_imports"],
        "dynamic_imports": len(d["dynamic_imports"]) == c["dynamic_imports"],
        "wildcard_reexports": len(d["wildcard_reexports"]) == c["wildcard_reexports"],
        "namespace_imports": len(d["namespace_imports"]) == c["namespace_imports"],
        "diagnostics": len(d["diagnostics"]) == c["diagnostics"],
    }
    if not all(expect.values()):
        die("C03 count reconciliation failed")
    keys = [(norm_mod(e["module"]), e["name"]) for e in exps]
    if len(set(keys)) != len(keys):
        die("C03 duplicate (module, name) export record")
    rec["ZSB-C03"] = {"declared": dict(sorted(c.items())),
                      "recomputed": {"exports": len(exps), "local_exports": len(local),
                                     "reexport_records": len(reexp),
                                     "value_consumers": val_cons,
                                     "type_consumers": type_cons,
                                     "reexport_consumers": reexp_cons,
                                     "external_imports": len(d["external_imports"])},
                      "checks": expect, "reconciled": True}

    # ---- ZSB-E12
    d = docs["ZSB-E12"]
    c = dict(d["meta"]["counts"])
    decls, edges = d["declarations"], d["edges"]
    out_total = sum(x["out_edges"] for x in decls)
    in_total = sum(x["in_edges"] for x in decls)
    occ = sum(len(e["occurrences"]) for e in edges)
    by_role = {}
    for e in edges:
        by_role[e["role"]] = by_role.get(e["role"], 0) + 1
    # producers declare the full role vocabulary including zero-count roles
    by_kind = {}
    for x in decls:
        by_kind[x["kind"]] = by_kind.get(x["kind"], 0) + 1
    for role in c["edges_by_role"]:
        by_role.setdefault(role, 0)
    for kind in c["declarations_by_kind"]:
        by_kind.setdefault(kind, 0)
    dkeys = set(norm_key(x["key"]) for x in decls)
    if len(dkeys) != len(decls):
        die("E12 duplicate declaration key")
    for e in edges:
        if norm_key(e["from_key"]) not in dkeys or norm_key(e["to_key"]) not in dkeys:
            die("E12 edge endpoint outside declaration set: %s -> %s" % (e["from_key"], e["to_key"]))
    fwd = {}
    rev = {}
    for e in edges:
        fwd[e["from_key"]] = fwd.get(e["from_key"], 0) + 1
        rev[e["to_key"]] = rev.get(e["to_key"], 0) + 1
    for x in decls:
        if fwd.get(x["key"], 0) != x["out_edges"]:
            die("E12 out_edges mismatch for %s" % x["key"])
        if rev.get(x["key"], 0) != x["in_edges"]:
            die("E12 in_edges mismatch for %s" % x["key"])
    expect = {
        "declarations": len(decls) == c["declarations"],
        "declarations_by_kind": dict(sorted(by_kind.items())) == dict(sorted(c["declarations_by_kind"].items())),
        "edges": len(edges) == c["edges"],
        "edge_occurrences": occ == c["edge_occurrences"],
        "edges_by_role": dict(sorted(by_role.items())) == dict(sorted(c["edges_by_role"].items())),
        "forward_total": out_total == c["forward_total"],
        "reverse_total": in_total == c["reverse_total"],
        "forward_equals_reverse": out_total == in_total == len(edges),
        "external_references": len(d["external_references"]) == c["external_references"],
        "dynamic_facts": len(d["dynamic_facts"]) == c["dynamic_facts"],
        "unclassified_type_references": len(d["unclassified_type_references"]) == c["unclassified_type_references"],
        "unresolved_references": len(d["unresolved_references"]) == c["unresolved_references"],
        "diagnostics": len(d["diagnostics"]) == c["diagnostics"],
    }
    if not all(expect.values()):
        die("E12 count reconciliation failed")
    rec["ZSB-E12"] = {"declared": dict(sorted(c.items())),
                      "recomputed": {"declarations": len(decls), "edges": len(edges),
                                     "edge_occurrences": occ, "forward_total": out_total,
                                     "reverse_total": in_total,
                                     "edges_by_role": dict(sorted(by_role.items())),
                                     "declarations_by_kind": dict(sorted(by_kind.items()))},
                      "checks": expect, "reconciled": True}

    # ---- ZSB-E13
    d = docs["ZSB-E13"]
    c = dict(d["meta"]["counts"])
    comps = d["components"]
    ckeys = set(norm_key(x["component_key"]) for x in comps)
    if len(ckeys) != len(comps):
        die("E13 duplicate component key")
    local_sites = d["local_sites"]
    site_multiset = {}
    for s in local_sites:
        triple = (s["file"], s["line"], s["column"])
        site_multiset[triple] = site_multiset.get(triple, 0) + 1
    cons_multiset = {}
    use_per_key = {}
    for comp in comps:
        for x in comp["consumers"]:
            triple = (x["file"], x["line"], x["column"])
            cons_multiset[triple] = cons_multiset.get(triple, 0) + 1
            use_per_key[comp["component_key"]] = use_per_key.get(comp["component_key"], 0) + 1
    if site_multiset != cons_multiset:
        die("E13 component consumers != local sites (file,line,column) multiset")
    for comp in comps:
        if comp["jsx_tag_use_count"] != use_per_key.get(comp["component_key"], 0):
            die("E13 jsx_tag_use_count mismatch for %s" % comp["component_key"])
    for s in local_sites:
        if norm_key(s["canonical_key"]) not in ckeys:
            die("E13 local site canonical key outside component set: %s" % s["canonical_key"])
    site_by_key = {}
    for s in local_sites:
        site_by_key[s["canonical_key"]] = site_by_key.get(s["canonical_key"], 0) + 1
    for comp in comps:
        if site_by_key.get(comp["component_key"], 0) != comp["jsx_tag_use_count"]:
            die("E13 site count per canonical key mismatch: %s" % comp["component_key"])
    binding_kinds = {}
    for s in local_sites:
        binding_kinds[s["binding"]] = binding_kinds.get(s["binding"], 0) + 1
    for k in c["local_binding_kinds"]:
        binding_kinds.setdefault(k, 0)
    without_consumers = sorted(x["component_key"] for x in comps if x["jsx_tag_use_count"] == 0)
    intrinsic_tags = set(s.get("tag_name") or s["tag"] for s in d["intrinsic_sites"])
    external_tags = set("%s::%s" % (s.get("external_module"), s["tag"]) for s in d["external_sites"])
    tsx_inputs = d["meta"]["input_counts"].get("src_tsx")
    expect = {
        "tsx_files_in_program": tsx_inputs == c["tsx_files_in_program"],
        "component_declarations": len(comps) == c["component_declarations"],
        "components_exported": sum(1 for x in comps if x["exported"]) == c["components_exported"],
        "components_file_local": sum(1 for x in comps if not x["exported"]) == c["components_file_local"],
        "components_returning_jsx": sum(1 for x in comps if x["returns_jsx"]) == c["components_returning_jsx"],
        "components_used_as_jsx_tag": sum(1 for x in comps if x["used_as_jsx_tag"]) == c["components_used_as_jsx_tag"],
        "components_without_jsx_consumers": without_consumers == sorted(c["components_without_jsx_consumers"]),
        "jsx_element_sites": (len(d["intrinsic_sites"]) + len(local_sites) + len(d["external_sites"])) == c["jsx_element_sites"],
        "intrinsic_sites": len(d["intrinsic_sites"]) == c["intrinsic_sites"],
        "distinct_intrinsic_tags": len(intrinsic_tags) == c["distinct_intrinsic_tags"],
        "local_sites": len(local_sites) == c["local_sites"],
        "external_sites": len(d["external_sites"]) == c["external_sites"],
        "distinct_external_tags": len(external_tags) == c["distinct_external_tags"],
        "unresolved_sites": len(d["unresolved_sites"]) == c["unresolved_sites"],
        "dynamic_sites": len(d["dynamic_sites"]) == c["dynamic_sites"],
        "local_binding_kinds": dict(sorted(binding_kinds.items())) == dict(sorted(c["local_binding_kinds"].items())),
        "consumer_edges": sum(len(x["consumers"]) for x in comps) == c["consumer_edges"],
        "diagnostics": len(d["diagnostics"]) == c["diagnostics"],
        "consumer_site_multiset_equal": site_multiset == cons_multiset,
    }
    if not all(expect.values()):
        die("E13 count reconciliation failed: %r" % {k: v for k, v in expect.items() if not v})
    rec["ZSB-E13"] = {"declared": dict(sorted(c.items())),
                      "recomputed": {"component_declarations": len(comps),
                                     "components_exported": sum(1 for x in comps if x["exported"]),
                                     "local_sites": len(local_sites),
                                     "intrinsic_sites": len(d["intrinsic_sites"]),
                                     "external_sites": len(d["external_sites"]),
                                     "consumer_edges": sum(len(x["consumers"]) for x in comps),
                                     "local_binding_kinds": dict(sorted(binding_kinds.items())),
                                     "distinct_intrinsic_tags": len(intrinsic_tags),
                                     "distinct_external_tags": len(external_tags)},
                      "checks": expect, "reconciled": True}

    # ---- ZSB-E14
    d = docs["ZSB-E14"]
    c = dict(d["meta"]["counts"])
    calls = d["hook_calls"]
    defs = d["local_hook_definitions"]
    by_kind = {}
    for h in calls:
        by_kind[h["hook_kind"]] = by_kind.get(h["hook_kind"], 0) + 1
    by_kind["external_package"] = by_kind.get("external_package", 0) + len(d["external_package_use_calls"])
    by_kind.setdefault("unresolved", 0)
    for k in c["by_kind"]:
        by_kind.setdefault(k, 0)
    local_calls = [h for h in calls if h["hook_kind"] == "local_custom"]
    def_call_sum = sum(x["call_count"] for x in defs)
    if def_call_sum != len(local_calls):
        die("E14 local definition call_count sum != local call records")
    dkeys = set(norm_key(x["key"]) for x in defs)
    if len(dkeys) != len(defs):
        die("E14 duplicate hook definition key")
    for h in local_calls:
        r = h.get("resolved") or {}
        if sym_key(r.get("module", ""), r.get("name", "")) not in dkeys:
            die("E14 local call resolved outside definition set")
    local_by_name = {}
    for h in local_calls:
        local_by_name[h["call_name"]] = local_by_name.get(h["call_name"], 0) + 1
    for k in c["local_by_name"]:
        local_by_name.setdefault(k, 0)
    react_by_name = {}
    for h in calls:
        if h["hook_kind"] == "react_builtin":
            react_by_name[h["call_name"]] = react_by_name.get(h["call_name"], 0) + 1
    for k in c["react_builtin_by_name"]:
        react_by_name.setdefault(k, 0)
    ext_by_name = {}
    for h in d["external_package_use_calls"]:
        ext_by_name[h["call_name"]] = ext_by_name.get(h["call_name"], 0) + 1
    for k in c["external_by_name"]:
        ext_by_name.setdefault(k, 0)
    deps_status = {}
    for h in calls:
        deps_status[h["deps"]["status"]] = deps_status.get(h["deps"]["status"], 0) + 1
    for k in c["deps_status"]:
        deps_status.setdefault(k, 0)
    deps_elems = {"total": 0, "by_kind": {}, "identifier_resolved": 0, "identifier_unresolved": 0}
    for h in calls:
        for el in h["deps"].get("elements") or []:
            deps_elems["total"] += 1
            deps_elems["by_kind"][el.get("kind")] = deps_elems["by_kind"].get(el.get("kind"), 0) + 1
            if el.get("kind") == "identifier":
                if el.get("resolved"):
                    deps_elems["identifier_resolved"] += 1
                else:
                    deps_elems["identifier_unresolved"] += 1
    expect = {
        "hook_calls_total": len(calls) == c["hook_calls_total"],
        "by_kind": dict(sorted(by_kind.items())) == dict(sorted(c["by_kind"].items())),
        "local_hook_definitions": len(defs) == c["local_hook_definitions"],
        "local_calls_mapped_to_definitions": len(local_calls) == c["local_calls_mapped_to_definitions"],
        "definition_call_count_sum": def_call_sum == len(local_calls),
        "local_by_name": dict(sorted(local_by_name.items())) == dict(sorted(c["local_by_name"].items())),
        "react_builtin_by_name": dict(sorted(react_by_name.items())) == dict(sorted(c["react_builtin_by_name"].items())),
        "external_by_name": dict(sorted(ext_by_name.items())) == dict(sorted(c["external_by_name"].items())),
        "deps_status": dict(sorted(deps_status.items())) == dict(sorted(c["deps_status"].items())),
        "deps_elements": dict(sorted(deps_elems.items())) == dict(sorted(c["deps_elements"].items())),
        "unresolved_use_calls_list_empty": len(d["unresolved_use_calls"]) == 0,
        "diagnostics": len(d["diagnostics"]) == c["diagnostics"],
    }
    if not all(expect.values()):
        die("E14 count reconciliation failed")
    rec["ZSB-E14"] = {"declared": dict(sorted(c.items())),
                      "recomputed": {"hook_calls_total": len(calls),
                                     "by_kind": dict(sorted(by_kind.items())),
                                     "local_hook_definitions": len(defs),
                                     "local_calls_mapped_to_definitions": len(local_calls),
                                     "local_by_name": dict(sorted(local_by_name.items())),
                                     "react_builtin_by_name": dict(sorted(react_by_name.items())),
                                     "external_by_name": dict(sorted(ext_by_name.items())),
                                     "deps_status": dict(sorted(deps_status.items())),
                                     "deps_elements": deps_elems},
                      "checks": expect, "reconciled": True}

    # ---- ZSB-E15
    d = docs["ZSB-E15"]
    c = dict(d["meta"]["counts"])
    rds = d["route_declarations"]
    rkeys = set(r["route_key"] for r in rds)
    if len(rkeys) != len(rds):
        die("E15 duplicate route_key")
    for r in rds:
        if r["parent_route_key"] is not None and r["parent_route_key"] not in rkeys:
            die("E15 parent_route_key outside declaration set")
        if r["route_table"] not in set(t["table_key"] for t in d["route_tables"]):
            die("E15 route_declaration outside any route table")
    depth_ok = all(
        (r["parent_route_key"] is None and r["depth"] == 0) or
        (r["parent_route_key"] is not None and r["depth"] > 0)
        for r in rds)
    if not depth_ok:
        die("E15 depth/parent inconsistency")
    nav = d["navigation_link_navlink"]
    nav_keys = set(n["nav_key"] for n in nav)
    if len(nav_keys) != len(nav):
        die("E15 duplicate nav_key")
    els = [(r.get("element") or {}) for r in rds]
    navs = d["navigate_calls"]
    expect = {
        "blocking_diagnostics": len(d["diagnostics"]) == c["blocking_diagnostics"] == c["diagnostics"],
        "diagnostics": len(d["diagnostics"]) == c["diagnostics"],
        "route_declarations": len(rds) == c["route_declarations"],
        "route_tables": len(d["route_tables"]) == c["route_tables"],
        "route_elements_jsx": sum(1 for e in els if e.get("kind") == "jsx") == c["route_elements_jsx"],
        "route_declarations_jsx": sum(1 for r in rds if r.get("api") and r.get("element") is None) == c["route_declarations_jsx"],
        "route_elements_dynamic": sum(1 for e in els if e.get("kind") == "dynamic") == c["route_elements_dynamic"],
        "routes_index": sum(1 for r in rds if r["index"]) == c["routes_index"],
        "routes_no_path": sum(1 for r in rds if r["path"] is None and not r["index"]) == c["routes_no_path"],
        "routes_path_literal": sum(1 for r in rds if r["path_kind"] == "literal") == c["routes_path_literal"],
        "routes_path_dynamic": sum(1 for r in rds if r["path_kind"] == "dynamic") == c["routes_path_dynamic"],
        "routes_splat": sum(1 for r in rds if r["path_splat"]) == c["routes_splat"],
        "routes_with_params": sum(1 for r in rds if r["path_params"]) == c["routes_with_params"],
        "path_params_total": sum(len(r["path_params"]) for r in rds) == c["path_params_total"],
        "navigation_sites": len(nav) == c["navigation_sites"],
        "navlink_sites": sum(1 for n in nav if n["api"] == "NavLink") == c["navlink_sites"],
        "link_sites": sum(1 for n in nav if n["api"] == "Link") == c["link_sites"],
        "navigation_dynamic": sum(1 for n in nav if n["to_kind"] == "dynamic") == c["navigation_dynamic"],
        "navigation_literal": sum(1 for n in nav if n["to_kind"] == "literal") == c["navigation_literal"],
        "navigation_missing": sum(1 for n in nav if n["to_kind"] == "missing") == c["navigation_missing"],
        "navigate_calls": len(navs) == c["navigate_calls"],
        "use_navigate_bindings": len(d["navigate_bindings"]) == c["use_navigate_bindings"],
        "router_import_bindings": len(d["router_imports"]) == c["router_import_bindings"],
        "router_import_bindings_unresolved": sum(1 for r in d["router_imports"] if not r.get("resolved_identity")) == c["router_import_bindings_unresolved"],
        "router_import_statements": len(d["router_import_statements"]) == c["router_import_statements"],
        "other_router_module_imports": len(d["other_router_module_imports"]) == c["other_router_module_imports"],
        "dynamic_facts_list_matches_navigation_dynamic": len(d["dynamic_facts"]) == c["navigation_dynamic"],
        "route_tree_parents_resolve": True,
    }
    if not all(expect.values()):
        die("E15 count reconciliation failed: %r" % {k: v for k, v in expect.items() if not v})
    rex = set(r["name"] for r in d["router_exports"])
    for ri in d["router_imports"]:
        if not ri.get("resolved_identity") or ri["resolved_to"].split("::")[-1] not in rex:
            die("E15 router import not resolved into the locked router export surface")
    rec["ZSB-E15"] = {"declared": dict(sorted(c.items())),
                      "recomputed": {"route_declarations": len(rds),
                                     "route_tables": len(d["route_tables"]),
                                     "navigation_sites": len(nav),
                                     "router_import_bindings": len(d["router_imports"]),
                                     "router_import_statements": len(d["router_import_statements"]),
                                     "router_exports_records": len(d["router_exports"]),
                                     "routes_path_literal": sum(1 for r in rds if r["path_kind"] == "literal")},
                      "checks": expect,
                      "declared_only_not_recomputed": {
                          "router_symbol_usage_sites": c["router_symbol_usage_sites"],
                          "note": "aggregate usage-site count; no backing record list is shipped, so it is recorded, not recomputed"},
                      "reconciled": True}

    # ---- ZSB-E16
    d = docs["ZSB-E16"]
    c = dict(d["meta"]["counts"])
    sels = d["selectors"]
    defs_occ = sum(len(s["definitions"]) for s in sels)
    matched = sum(len(s["literal_consumers"]) for s in sels)
    unmatched = [t for t in d["literal_tokens"] if not t["matched"]]
    matched_tokens = sum(1 for t in d["literal_tokens"] if t["matched"])
    with_consumer = [s for s in sels if s["literal_consumers"]]
    without = d["css_classes_without_literal_consumer"]
    if defs_occ != c["css_class_occurrences"]:
        die("E16 selector definition occurrences != css_class_occurrences")
    if matched != matched_tokens or matched != c["matched_token_instances"]:
        die("E16 matched token/consumer mismatch")
    if len(with_consumer) + len(without) != len(sels):
        die("E16 with/without consumer split != unique class names")
    if set(s["class"] for s in with_consumer) & set(w["class"] for w in without):
        die("E16 class both with and without literal consumer")
    if len(d["selectors"]) != c["css_unique_class_names"]:
        die("E16 unique class names mismatch")
    attrs_by_form = {}
    for a in d["classname_attributes"]:
        attrs_by_form[a["value_form"]] = attrs_by_form.get(a["value_form"], 0) + 1
    for k in c["attributes_by_value_form"]:
        attrs_by_form.setdefault(k, 0)
    tokens_by_kind = {}
    for t in d["literal_tokens"]:
        tokens_by_kind[t["kind"]] = tokens_by_kind.get(t["kind"], 0) + 1
    for k in c["token_instances_by_kind"]:
        tokens_by_kind.setdefault(k, 0)
    unmatched_unique = len(set(t["token"] for t in unmatched))
    expect = {
        "css_rules_records": len(d["css_rules"]),
        "css_selector_rules": len(d["css_rules"]) == c["css_selector_rules"],
        "css_unique_class_names": len(sels) == c["css_unique_class_names"],
        "classname_attributes": len(d["classname_attributes"]) == c["classname_attributes"],
        "attributes_by_value_form": dict(sorted(attrs_by_form.items())) == dict(sorted(c["attributes_by_value_form"].items())),
        "literal_token_instances": len(d["literal_tokens"]) == c["literal_token_instances"],
        "token_instances_by_kind": dict(sorted(tokens_by_kind.items())) == dict(sorted(c["token_instances_by_kind"].items())),
        "matched_token_instances": matched == c["matched_token_instances"],
        "unmatched_token_instances": len(unmatched) == c["unmatched_token_instances"],
        "unmatched_unique_token_names": unmatched_unique == c["unmatched_unique_token_names"],
        "css_class_occurrences": defs_occ == c["css_class_occurrences"],
        "css_classes_with_literal_consumer": len(with_consumer) == c["css_classes_with_literal_consumer"],
        "css_classes_without_literal_consumer": len(without) == c["css_classes_without_literal_consumer"],
        "dynamic_expressions": len(d["dynamic_expressions"]) == c["dynamic_expressions"],
        "template_glued_fragments": len(d["template_glued_fragments"]) == c["template_glued_fragments"],
        "conditional_branch_sites": len(d["conditional_branch_sites"]) == c["conditional_branch_sites"],
        "non_attribute_classname_identifiers": len(d["non_attribute_classname_identifiers"]) == c["non_attribute_classname_identifiers"],
        "non_literal_values": len(d["non_literal_values"]) == c["non_literal_values"],
        "css_at_statements": len(d["css_at_statements"]) == 0,
        "internal_reconciliation_flags": all(bool(v) for v in c["reconciliation"].values()),
    }
    if not all(expect.values()):
        die("E16 count reconciliation failed: %r" % {k: v for k, v in expect.items() if not v})
    rec["ZSB-E16"] = {"declared": dict(sorted(c.items())),
                      "recomputed": {"css_rules": len(d["css_rules"]),
                                     "css_unique_class_names": len(sels),
                                     "classname_attributes": len(d["classname_attributes"]),
                                     "attributes_by_value_form": dict(sorted(attrs_by_form.items())),
                                     "literal_token_instances": len(d["literal_tokens"]),
                                     "token_instances_by_kind": dict(sorted(tokens_by_kind.items())),
                                     "matched_token_instances": matched,
                                     "unmatched_token_instances": len(unmatched),
                                     "unmatched_unique_token_names": unmatched_unique,
                                     "css_class_occurrences": defs_occ},
                      "checks": expect, "reconciled": True}

    for producer, r in rec.items():
        if not r["reconciled"]:
            die("%s internal reconciliation failed" % producer)
    return rec


# ---------------------------------------------------------------- join

def build_bundle(docs: dict) -> tuple[dict, dict, list]:
    """Join all producer facts into the module-keyed bundle.

    Returns (bundle, summary, tsv_rows). No output is written here; callers
    write only after every gate in this module has passed.
    """
    b21, b22, b23 = docs["ZSB-B21"], docs["ZSB-B22"], docs["ZSB-B23"]
    c03, e12, e13 = docs["ZSB-C03"], docs["ZSB-E12"], docs["ZSB-E13"]
    e14, e15, e16 = docs["ZSB-E14"], docs["ZSB-E15"], docs["ZSB-E16"]

    universe = {m["path"]: m for m in b21["modules"]}

    def require_module(path, producer, what):
        n = norm_mod(path)
        if n not in universe:
            die("%s %s references module outside the B21 universe: %s" % (producer, what, path))
        return n

    # ---- C03 export index by (module, name) and by canonical local key.
    c03_by_mn = {}
    for e in c03["exports"]:
        mn = (norm_mod(e["module"]), e["name"])
        if mn in c03_by_mn:
            die("C03 duplicate (module, name)")
        c03_by_mn[mn] = e
    c03_local_keys = set()
    for e in c03["exports"]:
        if e["declaration"] == "local":
            c03_local_keys.add(sym_key(e["canonical_module"], e["canonical_name"]))

    # ---- Join D1/D2: B23 named == C03 local on (module, name, line);
    #      B23 reexports == C03 reexports on (module, name, from, type_only).
    b23_named = set()
    for e in b23["exports"]:
        if e["category"] == "named_declaration":
            require_module(e["file"], "ZSB-B23", "export")
            b23_named.add((norm_mod(e["file"]), e["name"], e["line"]))
    c03_local_triples = set()
    for e in c03["exports"]:
        if e["declaration"] == "local":
            c03_local_triples.add((norm_mod(e["canonical_module"]), e["canonical_name"], e["line"]))
    if b23_named != c03_local_triples:
        die("join D1 failed: B23 named exports != C03 local exports on (module,name,line)")

    b23_reexp = set()
    for e in b23["exports"]:
        if e["category"] == "reexport":
            for b in e["bindings"]:
                b23_reexp.add((norm_mod(e["file"]), b["exported_name"], e["from"], bool(b["type_only"])))
    c03_reexp = set()
    for e in c03["exports"]:
        if e["declaration"] == "reexport":
            c03_reexp.add((norm_mod(e["module"]), e["name"], e["from_module"], bool(e["type_only"])))
    if b23_reexp != c03_reexp:
        die("join D2 failed: B23 reexport bindings != C03 reexport records")
    for e in c03["exports"]:
        if e["declaration"] != "local":
            k = sym_key(e["canonical_module"], e["canonical_name"])
            if k not in c03_local_keys:
                die("join D3 failed: C03 reexport canonical target is not a local export: %s" % k)

    # ---- Join D4: B22 resolved local bindings canonicalized through C03
    #      union B22 reexport bindings == full C03 consumer triple set.
    b22_import_bindings = set()
    b22_reexport_bindings = set()
    edge_records = []
    for e in b22["edges"]:
        src = require_module(e["file"], "ZSB-B22", "edge")
        rec = prod_record(e, "ZSB-B22", normalized_module=src)
        if e["specifier_kind"] == "local" and e["resolution"].get("resolved"):
            tgt = require_module(e["resolution"]["target"], "ZSB-B22", "resolution target")
            rec["normalized_target"] = tgt
            canon_bindings = []
            for b in e["bindings"]:
                mn = (tgt, b["source_name"])
                exp = c03_by_mn.get(mn)
                if exp is None:
                    die("join D4 failed: B22 binding (%s, %s) has no C03 export record" % (tgt, b["source_name"]))
                canon = sym_key(exp["canonical_module"], exp["canonical_name"])
                canon_bindings.append(dict(b, canonical_export=canon,
                                           canonical_module=norm_mod(exp["canonical_module"]),
                                           canonical_name=exp["canonical_name"]))
                triple = (src, norm_mod(exp["canonical_module"]), exp["canonical_name"])
                if e["statement_type"] == "import":
                    b22_import_bindings.add(triple)
                else:
                    b22_reexport_bindings.add(triple)
            rec["bindings"] = canon_bindings
        elif e["specifier_kind"] == "package":
            rec["normalized_target"] = None
        else:
            rec["normalized_target"] = e["resolution"].get("target")
        edge_records.append(rec)
    if b22_import_bindings & b22_reexport_bindings:
        die("join D4 failed: import/reexport binding triple sets overlap")
    c03_consumer_triples = set()
    for e in c03["exports"]:
        if e["declaration"] == "local":
            for x in e["consumers"]:
                c03_consumer_triples.add((norm_mod(x["module"]),
                                          norm_mod(e["canonical_module"]),
                                          e["canonical_name"]))
    if (b22_import_bindings | b22_reexport_bindings) != c03_consumer_triples:
        die("join D4 failed: canonicalized B22 bindings != C03 consumer triples")
    if len(b22_import_bindings) + len(b22_reexport_bindings) != len(c03_consumer_triples):
        die("join D4 failed: binding triple totals disagree")

    # ---- E12/E13/E14/E15 subset gates (D5-D8).
    e12_keys = set()
    for x in e12["declarations"]:
        k = norm_key(x["key"])
        if k in e12_keys:
            die("E12 duplicate key after normalization")
        e12_keys.add(k)
        require_module(x["file"], "ZSB-E12", "declaration")
        if x["exported"] and k not in c03_local_keys:
            die("join D5 failed: exported E12 declaration is not a C03 local export: %s" % k)
    e13_keys = set()
    e13_component_records = []
    for comp in e13["components"]:
        k = norm_key(comp["component_key"])
        if k in e13_keys:
            die("E13 duplicate component key")
        e13_keys.add(k)
        require_module(comp["module"], "ZSB-E13", "component")
        for x in comp["consumers"]:
            require_module(x["file"], "ZSB-E13", "component consumer")
        rec = prod_record(comp, "ZSB-E13", normalized_key=k,
                          joined_c03_local_export=(k in c03_local_keys))
        e13_component_records.append(rec)
    for s in e13["local_sites"] + e13["external_sites"]:
        require_module(s["file"], "ZSB-E13", "site")
    for s in e13["intrinsic_sites"]:
        require_module(s["file"], "ZSB-E13", "intrinsic site")
    e14_def_keys = set()
    for h in e14["local_hook_definitions"]:
        k = norm_key(h["key"])
        e14_def_keys.add(k)
        require_module(h["module"], "ZSB-E14", "hook definition")
        if k not in c03_local_keys:
            die("join D7 failed: E14 hook definition is not a C03 local export: %s" % k)
    for h in e14["hook_calls"] + e14["external_package_use_calls"]:
        require_module(h["module"], "ZSB-E14", "hook call")
    e15_component_links = []
    for r in e15["route_declarations"]:
        require_module(r["module"], "ZSB-E15", "route declaration")
        el = r.get("element") or {}
        comp_key = None
        if el.get("kind") == "jsx":
            comp_key = sym_key(el["component_module"], el["component"])
            if comp_key not in e13_keys:
                die("join D8 failed: route element component is not an E13 component: %s" % comp_key)
        e15_component_links.append((r["route_key"], comp_key))
    for n in d_nav(e15):
        require_module(n["module"], "ZSB-E15", "navigation link")
    for t in e15["route_tables"]:
        require_module(t["module"], "ZSB-E15", "route table")
    for df in e15["dynamic_facts"]:
        require_module(df["module"], "ZSB-E15", "dynamic fact")
    for ri in e15["router_imports"] + e15["router_import_statements"]:
        require_module(ri["module"], "ZSB-E15", "router import")
    for a in e16["classname_attributes"] + e16["literal_tokens"] + e16["dynamic_expressions"] + e16["template_glued_fragments"] + e16["conditional_branch_sites"]:
        require_module(a["file"], "ZSB-E16", "classname fact")
    for s in e16["selectors"]:
        for dfn in s["definitions"]:
            if norm_mod(dfn["file"]) != CSS_FILE:
                die("E16 class definition outside the CSS file: %s" % dfn["file"])
        for con in s["literal_consumers"]:
            require_module(con["file"], "ZSB-E16", "literal consumer")

    # ---- Join D9: C03 external import names ⊆ B22 package bindings; the
    #      scope difference (B22 covers vite.config.ts, C03 covers src/) is
    #      recorded explicitly, never guessed.
    b22_pkg = {}
    for e in b22["edges"]:
        if e["specifier_kind"] == "package":
            for b in e["bindings"]:
                b22_pkg[(norm_mod(e["file"]), e["specifier"], b["source_name"])] = e["line"]
    c03_ext = {}
    for r in c03["external_imports"]:
        for n in r["names"]:
            c03_ext[(norm_mod(r["module"]), r["specifier"], n)] = r["line"]
    if not set(c03_ext) <= set(b22_pkg):
        die("join D9 failed: C03 external import name without a B22 package binding")
    pkg_unmatched = sorted(set(b22_pkg) - set(c03_ext))

    # ---- Assemble module dossiers.
    modules = {}
    for path, m in sorted(universe.items()):
        modules[path] = {
            "path": path,
            "module_facts": prod_record(m, "ZSB-B21"),
            "imports": {"local": [], "external": [], "dangling": [], "imported_by": []},
            "external_imports_c03": [],
            "exports": {"local": [], "reexports": [], "default": []},
            "types": [],
            "components": [],
            "jsx_sites": {"local": [], "intrinsic": [], "external": []},
            "hooks": {"definitions": [], "calls": []},
            "router": {"imports": [], "import_statements": [], "route_tables": [],
                       "route_declarations": [], "navigation_links": [], "dynamic_facts": []},
            "css": {"classname_attributes": [], "literal_tokens": [], "classes": []},
        }

    for rec in edge_records:
        mod = modules[rec["normalized_module"]]
        if rec["specifier_kind"] == "package":
            mod["imports"]["external"].append(rec)
        elif rec["resolution"].get("resolved"):
            mod["imports"]["local"].append(rec)
            tgt = rec["normalized_target"]
            reverse = dict(rec)
            reverse["reverse_of"] = rec["normalized_module"]
            modules[tgt]["imports"]["imported_by"].append(reverse)
    for e in b22["dangling_edges"]:
        n = require_module(e["file"], "ZSB-B22", "dangling edge")
        modules[n]["imports"]["dangling"].append(prod_record(e, "ZSB-B22", normalized_module=n))
    for r in c03["external_imports"]:
        n = require_module(r["module"], "ZSB-C03", "external import")
        modules[n]["external_imports_c03"].append(prod_record(r, "ZSB-C03", normalized_module=n))

    # Exports: B23 statement record joined with the C03 record of the same
    # (module, name) identity; both producer records are preserved verbatim.
    b23_by_mn = {}
    for e in b23["exports"]:
        if e["category"] == "named_declaration":
            b23_by_mn[(norm_mod(e["file"]), e["name"])] = e
    for e in c03["exports"]:
        if e["declaration"] == "local":
            n = require_module(e["canonical_module"], "ZSB-C03", "local export")
            b23rec = b23_by_mn.get((n, e["canonical_name"]))
            if b23rec is None:
                die("join D1 bookkeeping failed for %s" % e["export_key"])
            rec = prod_record(e, "ZSB-C03",
                              normalized_key=sym_key(e["canonical_module"], e["canonical_name"]),
                              normalized_module=n,
                              joined_b23_named_declaration=b23rec)
            modules[n]["exports"]["local"].append(rec)
    b23_reexp_by_mn = {}
    for e in b23["exports"]:
        if e["category"] == "reexport":
            for b in e["bindings"]:
                b23_reexp_by_mn[(norm_mod(e["file"]), b["exported_name"])] = (e, b)
    for e in c03["exports"]:
        if e["declaration"] == "reexport":
            n = require_module(e["module"], "ZSB-C03", "reexport")
            pair = b23_reexp_by_mn.get((n, e["name"]))
            if pair is None:
                die("join D2 bookkeeping failed for %s" % e["export_key"])
            stmt, binding = pair
            rec = prod_record(e, "ZSB-C03",
                              normalized_module=n,
                              normalized_key=sym_key(e["canonical_module"], e["canonical_name"]),
                              joined_b23_reexport_statement=stmt,
                              joined_b23_binding=binding)
            modules[n]["exports"]["reexports"].append(rec)
    for e in b23["exports"]:
        if e["category"] == "default":
            n = require_module(e["file"], "ZSB-B23", "default export")
            joined = None
            note = ("no C03 counterpart: ZSB-C03 scope is web/src only "
                    "(src_ts=11, src_tsx=14) and this module is outside it")
            rec = prod_record(e, "ZSB-B23", normalized_module=n,
                              joined_c03_export=joined, join_note=note)
            modules[n]["exports"]["default"].append(rec)

    # Types (E12) with bidirectional edges.
    for x in e12["declarations"]:
        n = require_module(x["file"], "ZSB-E12", "declaration")
        k = norm_key(x["key"])
        out_e = [e for e in e12["edges"] if e["from_key"] == x["key"]]
        in_e = [e for e in e12["edges"] if e["to_key"] == x["key"]]
        if len(out_e) != x["out_edges"] or len(in_e) != x["in_edges"]:
            die("E12 edge bookkeeping failed for %s" % x["key"])
        rec = prod_record(x, "ZSB-E12", normalized_key=k, normalized_module=n,
                          out_edges=[dict(e, normalized_to_key=norm_key(e["to_key"])) for e in out_e],
                          in_edges=[dict(e, normalized_from_key=norm_key(e["from_key"])) for e in in_e],
                          joined_c03_local_export=(k in c03_local_keys))
        modules[n]["types"].append(rec)

    # Components (E13).
    for rec in e13_component_records:
        modules[norm_mod(rec["module"])]["components"].append(rec)
    for s in e13["local_sites"]:
        n = require_module(s["file"], "ZSB-E13", "local site")
        modules[n]["jsx_sites"]["local"].append(
            prod_record(s, "ZSB-E13", normalized_module=n, normalized_key=norm_key(s["canonical_key"])))
    for s in e13["intrinsic_sites"]:
        n = require_module(s["file"], "ZSB-E13", "intrinsic site")
        modules[n]["jsx_sites"]["intrinsic"].append(prod_record(s, "ZSB-E13", normalized_module=n))
    for s in e13["external_sites"]:
        n = require_module(s["file"], "ZSB-E13", "external site")
        modules[n]["jsx_sites"]["external"].append(prod_record(s, "ZSB-E13", normalized_module=n))

    # Hooks (E14): definitions and calls, plus exact call->definition links.
    for h in e14["local_hook_definitions"]:
        n = require_module(h["module"], "ZSB-E14", "hook definition")
        modules[n]["hooks"]["definitions"].append(
            prod_record(h, "ZSB-E14", normalized_module=n, normalized_key=norm_key(h["key"])))
    for h in e14["hook_calls"] + e14["external_package_use_calls"]:
        n = require_module(h["module"], "ZSB-E14", "hook call")
        link = None
        if h["hook_kind"] == "local_custom":
            r = h.get("resolved") or {}
            link = sym_key(r.get("module", ""), r.get("name", ""))
            if link not in e14_def_keys:
                die("E14 call link outside definition set")
        modules[n]["hooks"]["calls"].append(
            prod_record(h, "ZSB-E14", normalized_module=n, linked_definition_key=link))

    # Router + routes (E15).
    for ri in e15["router_imports"]:
        n = require_module(ri["module"], "ZSB-E15", "router import")
        modules[n]["router"]["imports"].append(prod_record(ri, "ZSB-E15", normalized_module=n))
    for st in e15["router_import_statements"]:
        n = require_module(st["module"], "ZSB-E15", "router import statement")
        modules[n]["router"]["import_statements"].append(prod_record(st, "ZSB-E15", normalized_module=n))
    for t in e15["route_tables"]:
        n = require_module(t["module"], "ZSB-E15", "route table")
        modules[n]["router"]["route_tables"].append(prod_record(t, "ZSB-E15", normalized_module=n))
    e15_key_by_route = dict(e15_component_links)
    for r in e15["route_declarations"]:
        n = require_module(r["module"], "ZSB-E15", "route declaration")
        el = (r.get("element") or {})
        comp_key = sym_key(el["component_module"], el["component"]) if el.get("kind") == "jsx" else None
        rec = prod_record(r, "ZSB-E15", normalized_module=n,
                          linked_component_key=comp_key)
        modules[n]["router"]["route_declarations"].append(rec)
    for nl in e15["navigation_link_navlink"]:
        n = require_module(nl["module"], "ZSB-E15", "navigation link")
        modules[n]["router"]["navigation_links"].append(prod_record(nl, "ZSB-E15", normalized_module=n))
    for df in e15["dynamic_facts"]:
        n = require_module(df["module"], "ZSB-E15", "dynamic fact")
        modules[n]["router"]["dynamic_facts"].append(prod_record(df, "ZSB-E15", normalized_module=n))

    # CSS (E16): module-side consumer facts; class-side crossindex at top level.
    for a in e16["classname_attributes"]:
        modules[norm_mod(a["file"])]["css"]["classname_attributes"].append(
            prod_record(a, "ZSB-E16", normalized_module=norm_mod(a["file"])))
    for t in e16["literal_tokens"]:
        modules[norm_mod(t["file"])]["css"]["literal_tokens"].append(
            prod_record(t, "ZSB-E16", normalized_module=norm_mod(t["file"])))
    consumers_by_module = {}
    for s in e16["selectors"]:
        for con in s["literal_consumers"]:
            consumers_by_module.setdefault(norm_mod(con["file"]), []).append(s["class"])
    for path, classes in consumers_by_module.items():
        modules[path]["css"]["classes"] = sorted(set(classes))

    # Stable sorting of every dossier list.
    def srt(recs, key):
        recs.sort(key=key)
        return recs

    js = lambda r: json.dumps(clean_rec(r), sort_keys=True)
    for path, mod in modules.items():
        mod["imports"]["local"] = srt(mod["imports"]["local"], lambda r: (r["normalized_target"], r["line"], js(r)))
        mod["imports"]["external"] = srt(mod["imports"]["external"], lambda r: (r["specifier"], r["line"], js(r)))
        mod["imports"]["dangling"] = srt(mod["imports"]["dangling"], lambda r: (r["line"], js(r)))
        mod["imports"]["imported_by"] = srt(mod["imports"]["imported_by"], lambda r: (r["reverse_of"], r["line"], js(r)))
        mod["external_imports_c03"] = srt(mod["external_imports_c03"], lambda r: (r["specifier"], r["line"], js(r)))
        mod["exports"]["local"] = srt(mod["exports"]["local"], lambda r: (r["normalized_key"], js(r)))
        mod["exports"]["reexports"] = srt(mod["exports"]["reexports"], lambda r: (r["name"], js(r)))
        mod["exports"]["default"] = srt(mod["exports"]["default"], lambda r: (r["line"], js(r)))
        mod["types"] = srt(mod["types"], lambda r: (r["normalized_key"], js(r)))
        mod["components"] = srt(mod["components"], lambda r: (r["normalized_key"], js(r)))
        mod["jsx_sites"]["local"] = srt(mod["jsx_sites"]["local"], lambda r: (r["normalized_key"], r["line"], r["column"], js(r)))
        mod["jsx_sites"]["intrinsic"] = srt(mod["jsx_sites"]["intrinsic"], lambda r: (r["line"], r["column"], js(r)))
        mod["jsx_sites"]["external"] = srt(mod["jsx_sites"]["external"], lambda r: (r["line"], r["column"], js(r)))
        mod["hooks"]["definitions"] = srt(mod["hooks"]["definitions"], lambda r: (r["normalized_key"], js(r)))
        mod["hooks"]["calls"] = srt(mod["hooks"]["calls"], lambda r: (r["line"], r["column"], r["call_name"], js(r)))
        for section in ("imports", "import_statements", "route_tables",
                        "route_declarations", "navigation_links", "dynamic_facts"):
            mod["router"][section] = srt(mod["router"][section], lambda r: (r.get("line", 0), js(r)))
        mod["css"]["classname_attributes"] = srt(mod["css"]["classname_attributes"], lambda r: (r["line"], r["column"], js(r)))
        mod["css"]["literal_tokens"] = srt(mod["css"]["literal_tokens"], lambda r: (r["line"], r["column"], r["token"], js(r)))

    # ---- Unmatched / out-of-scope records (explicit, never guessed).
    unmatched = {
        "b22_dangling_edges": [prod_record(e, "ZSB-B22") for e in b22["dangling_edges"]],
        "b22_package_bindings_without_c03_record": [
            {"module": m, "specifier": s, "name": n, "line": b22_pkg[(m, s, n)],
             "producer": "ZSB-B22",
             "note": "no ZSB-C03 counterpart: vite.config.ts is outside the ZSB-C03 web/src scope"}
            for (m, s, n) in pkg_unmatched],
        "b23_default_export_without_c03_record": [
            prod_record(e, "ZSB-B23") for e in b23["exports"] if e["category"] == "default"],
        "e12_declarations_not_exported": [
            prod_record(x, "ZSB-E12", normalized_key=norm_key(x["key"]))
            for x in e12["declarations"] if not x["exported"]],
        "e12_dynamic_facts": [prod_record(x, "ZSB-E12") for x in e12["dynamic_facts"]],
        "e12_external_references": [prod_record(x, "ZSB-E12") for x in e12["external_references"]],
        "e13_components_not_exported": [
            rec for rec in e13_component_records if not rec["joined_c03_local_export"]],
        "e14_external_package_use_calls": [prod_record(x, "ZSB-E14") for x in e14["external_package_use_calls"]],
        "e15_dynamic_facts": [prod_record(x, "ZSB-E15") for x in e15["dynamic_facts"]],
        "e16_unmatched_literal_tokens": [prod_record(t, "ZSB-E16") for t in e16["literal_tokens"] if not t["matched"]],
        "e16_css_classes_without_literal_consumer": [prod_record(w, "ZSB-E16") for w in e16["css_classes_without_literal_consumer"]],
        "e16_dynamic_expressions": [prod_record(x, "ZSB-E16") for x in e16["dynamic_expressions"]],
        "e16_template_glued_fragments": [prod_record(x, "ZSB-E16") for x in e16["template_glued_fragments"]],
        "e16_conditional_branch_sites": [prod_record(x, "ZSB-E16") for x in e16["conditional_branch_sites"]],
        "css_file_outside_b21_universe": {
            "path": CSS_FILE,
            "producer": "ZSB-E16",
            "note": "web/src/styles.css is a ZSB-E16 scope fact (css_files=1); "
                    "ZSB-B21 inventories .ts/.tsx/.js/.jsx modules only",
        },
    }

    meta = {
        "task_id": TASK_ID,
        "kind": KIND,
        "generator": GENERATOR,
        "declared_source_base_commit": DECLARED_SOURCE_BASE,
        "mailbox_base_commit": MAILBOX_BASE,
        "inputs": [
            {"producer_task": p, "path": path, "sha256": pin,
             "producer_declared_source_base": PRODUCER_BASE[p]}
            for p, path, pin in FROZEN_INPUTS
        ],
        "identity_model": {
            "module": "repo-relative path under web/ (prepend exact 'web/' prefix "
                      "to the web-relative 'src/...' convention declared by "
                      "ZSB-C03/E12/E13/E14/E15; ZSB-B21/B22/B23/E16 are already repo-relative)",
            "symbol": "'<normalized module>::<name>' (the canonical key model shared "
                      "by ZSB-C03 canonical_key, ZSB-E12 key, ZSB-E13 component_key, "
                      "ZSB-E14 key)",
            "joins": [
                "B23 named_declaration == C03 local export on (module, name, line)",
                "B23 reexport binding == C03 reexport record on (module, name, from-specifier, type_only); kind vocabularies differ per producer and are preserved separately",
                "B22 resolved local binding, canonicalized through the C03 record of its direct (module, name), union B22 reexport binding == the full C03 consumer triple set (consumer module, canonical module, name)",
                "E12 exported declarations, E13 exported components, E14 hook definitions: exact subsets of the joined C03 local export keys",
                "E15 route element components: exact subset of the E13 component keys",
                "C03 external import names: exact subset of the B22 package bindings",
            ],
            "no_fuzzy_matching": "every join requires an exact normalized identity; "
                                 "records without one stay in unmatched",
        },
        "source_base_compatibility": None,  # filled by caller
        "output_paths": [
            "zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json",
            "zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.tsv",
            "zcode_docs/artifacts/ZSB-G07/summary.json",
        ],
        "sorting": "JSON keys sorted; every list sorted by explicit canonical "
                   "rules (normalized key, then line/column, then canonical "
                   "JSON of the record); TSV rows sorted by all columns",
    }

    css_classes = []
    for s in e16["selectors"]:
        css_classes.append(prod_record(s, "ZSB-E16"))
    css_classes.sort(key=lambda r: r["class"])
    css_file = {
        "path": CSS_FILE,
        "producers": ["ZSB-E16"],
        "rules": len(e16["css_rules"]),
        "css_rules": [prod_record(r, "ZSB-E16") for r in sorted(e16["css_rules"], key=lambda r: (r["line"], r["selector"]))],
        "unique_classes": len(css_classes),
        "classes": css_classes,
    }

    external_packages = {
        "b22_package_edges": [rec for rec in edge_records if rec["specifier_kind"] == "package"],
        "c03_external_imports": [prod_record(r, "ZSB-C03") for r in c03["external_imports"]],
        "e15_router_exports": [prod_record(r, "ZSB-E15") for r in e15["router_exports"]],
        "e13_external_sites": [prod_record(s, "ZSB-E13") for s in e13["external_sites"]],
    }

    bundle = {
        "meta": meta,
        "modules": [modules[p] for p in sorted(modules)],
        "css_file": css_file,
        "external_packages": external_packages,
        "unmatched": unmatched,
    }

    # ---- Cross-link counts (bidirectional countability evidence).
    fwd_edges = sum(len(modules[p]["imports"]["local"]) for p in modules)
    rev_edges = sum(len(modules[p]["imports"]["imported_by"]) for p in modules)
    import_binding_rows = sum(len(r["bindings"]) for p in modules for r in modules[p]["imports"]["local"])
    e12_out = sum(len(t["out_edges"]) for p in modules for t in modules[p]["types"])
    e12_in = sum(len(t["in_edges"]) for p in modules for t in modules[p]["types"])
    consumer_rows = sum(len(e["consumers"]) for p in modules for e in modules[p]["exports"]["local"])
    comp_cons = sum(len(c["consumers"]) for p in modules for c in modules[p]["components"])
    jsx_local_rows = sum(len(modules[p]["jsx_sites"]["local"]) for p in modules)
    def_cons = sum(len(modules[p]["hooks"]["definitions"]) for p in modules)
    call_rows = sum(len(modules[p]["hooks"]["calls"]) for p in modules)
    css_defs = sum(len(c["definitions"]) for c in css_classes)
    css_cons = sum(len(c["literal_consumers"]) for c in css_classes)
    route_comp_links = sum(1 for p in modules for r in modules[p]["router"]["route_declarations"] if r["linked_component_key"])
    cross = {
        "import_edges_b22": {
            "forward_rows": fwd_edges, "reverse_rows": rev_edges,
            "equal": fwd_edges == rev_edges,
            "note": "one row per resolved local import/export-from statement "
                    "in the source dossier and the target dossier",
            "binding_level": {
                "b22_import_bindings_canonicalized": len(b22_import_bindings),
                "b22_reexport_bindings": len(b22_reexport_bindings),
                "disjoint": not (b22_import_bindings & b22_reexport_bindings),
                "c03_consumer_triples": len(c03_consumer_triples),
                "union_equals_c03": (b22_import_bindings | b22_reexport_bindings) == c03_consumer_triples,
                "dossier_consumer_rows": consumer_rows,
                "rows_equal_triples": consumer_rows == len(c03_consumer_triples),
            },
        },
        "exports_b23_c03": {
            "b23_named_triples": len(b23_named),
            "c03_local_triples": len(c03_local_triples),
            "set_equal": b23_named == c03_local_triples,
            "b23_reexport_bindings": len(b23_reexp),
            "c03_reexport_records": len(c03_reexp),
            "set_equal_reexports": b23_reexp == c03_reexp,
        },
        "type_edges_e12": {
            "forward": e12_out, "reverse": e12_in,
            "equal": e12_out == e12_in == len(e12["edges"]),
        },
        "jsx_consumers_e13": {
            "component_consumer_rows": comp_cons,
            "local_site_rows": jsx_local_rows,
            "equal": comp_cons == jsx_local_rows == len(e13["local_sites"]),
        },
        "hooks_e14": {
            "definitions": def_cons,
            "local_call_rows": sum(1 for p in modules for h in modules[p]["hooks"]["calls"]
                                   if h["hook_kind"] == "local_custom"),
            "definition_call_count_sum": sum(h["call_count"] for h in e14["local_hook_definitions"]),
            "equal": sum(1 for p in modules for h in modules[p]["hooks"]["calls"]
                         if h["hook_kind"] == "local_custom")
            == sum(h["call_count"] for h in e14["local_hook_definitions"]),
        },
        "routes_e15_e13": {
            "jsx_element_links": route_comp_links,
            "distinct_component_keys": len(set(k for _, k in e15_component_links if k)),
            "all_link_targets_are_components": all(k in e13_keys for _, k in e15_component_links if k),
        },
        "css_classes_e16": {
            "definition_occurrences": css_defs,
            "literal_consumer_rows": css_cons,
            "distinct_module_class_consumer_pairs": sum(
                len(modules[p]["css"]["classes"]) for p in modules),
            "definition_occurrences_equal_declared": css_defs == e16["meta"]["counts"]["css_class_occurrences"],
            "literal_consumers_equal_matched_tokens": css_cons == e16["meta"]["counts"]["matched_token_instances"],
        },
        "external_imports_b22_c03": {
            "b22_package_bindings": len(b22_pkg),
            "c03_external_names": len(c03_ext),
            "c03_subset_of_b22": set(c03_ext) <= set(b22_pkg),
            "b22_only": len(pkg_unmatched),
        },
        "universe_containment": {
            "b21_modules": len(universe),
            "all_producer_module_refs_inside_universe": True,
        },
    }

    summary = {
        "meta": meta,
        "counts": {
            "modules": len(modules),
            "b21_module_facts": len(b21["modules"]),
            "b22_edges": len(b22["edges"]),
            "b22_resolved_local_edges": fwd_edges,
            "b22_package_edges": len(external_packages["b22_package_edges"]),
            "b22_dangling_edges": len(b22["dangling_edges"]),
            "b23_export_statements": len(b23["exports"]),
            "c03_export_records": len(c03["exports"]),
            "c03_local_export_records": len(c03_local_triples),
            "c03_reexport_records": len(c03_reexp),
            "c03_consumer_rows": consumer_rows,
            "e12_type_declarations": len(e12["declarations"]),
            "e12_type_edges": len(e12["edges"]),
            "e13_components": len(e13["components"]),
            "e13_jsx_local_sites": len(e13["local_sites"]),
            "e13_jsx_intrinsic_sites": len(e13["intrinsic_sites"]),
            "e13_jsx_external_sites": len(e13["external_sites"]),
            "e14_hook_calls": len(e14["hook_calls"]),
            "e14_hook_definitions": def_cons,
            "e15_route_declarations": len(e15["route_declarations"]),
            "e15_route_tables": len(e15["route_tables"]),
            "e15_navigation_links": len(e15["navigation_link_navlink"]),
            "e16_css_rules": len(e16["css_rules"]),
            "e16_css_classes": len(css_classes),
            "e16_classname_attributes": len(e16["classname_attributes"]),
            "e16_literal_tokens": len(e16["literal_tokens"]),
            "tsv_rows": 0,  # filled by caller
        },
        "producer_reconciliation": None,  # filled by caller
        "cross_links": cross,
        "unmatched_counts": {k: (len(v) if isinstance(v, list) else 1)
                             for k, v in sorted(unmatched.items())},
    }

    # ---- TSV rows.
    rows = []

    def add(section, module, identity, kind, counterparty, line, producers):
        rows.append([section, module, identity, kind, counterparty,
                     "" if line is None else str(line), producers])

    for p in sorted(modules):
        m = modules[p]
        f = m["module_facts"]
        add("module", p, p, f["kind"], "", "", "ZSB-B21")
        for e in m["imports"]["local"]:
            for b in e["bindings"]:
                add("import-binding", p, b["source_name"], b["kind"], b.get("canonical_export", ""),
                    e["line"], "ZSB-B22+ZSB-C03")
            add("import-edge", p, e["specifier"], e["form"], e["normalized_target"],
                e["line"], "ZSB-B22")
        for e in m["imports"]["external"]:
            names = ",".join(sorted(b["source_name"] for b in e["bindings"]))
            add("external-import", p, e["specifier"], e["form"], names, e["line"], "ZSB-B22")
        for e in m["imports"]["dangling"]:
            add("dangling-import", p, e["specifier"], e["form"], e.get("attempted", ""),
                e["line"], "ZSB-B22")
        for e in m["imports"]["imported_by"]:
            add("imported-by", p, e["specifier"], e["form"], e["reverse_of"], e["line"], "ZSB-B22")
        for r in m["external_imports_c03"]:
            add("external-import-c03", p, r["specifier"], "named",
                ",".join(sorted(r["names"])), r["line"], "ZSB-C03")
        for e in m["exports"]["local"]:
            for c in e["consumers"]:
                add("export-consumer", norm_mod(c["module"]), e["canonical_name"],
                    c["usage"], e["normalized_key"], c["line"], "ZSB-C03")
            add("export-local", p, e["canonical_name"], e["kind"], e["normalized_key"],
                e["line"], "ZSB-B23+ZSB-C03")
        for e in m["exports"]["reexports"]:
            add("export-reexport", p, e["name"], e["kind"], e["normalized_key"],
                e["line"], "ZSB-B23+ZSB-C03")
        for e in m["exports"]["default"]:
            add("export-default", p, e.get("expr_hint") or "", e["kind"], "unmatched-c03",
                e["line"], "ZSB-B23")
        for t in m["types"]:
            add("type-declaration", p, t["name"], t["kind"],
                "exported" if t["exported"] else "not-exported", t["line"], "ZSB-E12")
            for e in t["out_edges"]:
                add("type-edge", p, t["name"], e["role"], e["normalized_to_key"],
                    e["occurrences"][0]["line"] if e["occurrences"] else "", "ZSB-E12")
        for c in m["components"]:
            add("component", p, c["name"], c["kind"],
                "exported" if c["joined_c03_local_export"] else "not-exported",
                c["line"], "ZSB-E13")
        for s in m["jsx_sites"]["local"]:
            add("jsx-local-site", p, s["tag"], s["binding"], s["normalized_key"],
                s["line"], "ZSB-E13")
        for s in m["jsx_sites"]["intrinsic"]:
            add("jsx-intrinsic-site", p, s.get("tag_name") or s["tag"], "intrinsic", "",
                s["line"], "ZSB-E13")
        for s in m["jsx_sites"]["external"]:
            add("jsx-external-site", p, s["tag"], "external", s.get("external_module", ""),
                s["line"], "ZSB-E13")
        for h in m["hooks"]["definitions"]:
            add("hook-definition", p, h["name"], h["declaration_kind"],
                "exported" if h["exported"] else "not-exported", h["line"], "ZSB-E14")
        for h in m["hooks"]["calls"]:
            add("hook-call", p, h["call_name"], h["hook_kind"],
                h.get("linked_definition_key") or "", h["line"], "ZSB-E14")
        for t in m["router"]["route_tables"]:
            add("route-table", p, t["table_key"], t["api"], "routes=%d" % t["route_count_direct"],
                t["line"], "ZSB-E15")
        for r in m["router"]["route_declarations"]:
            add("route", p, r["route_key"], r["path_kind"] + ("+index" if r["index"] else ""),
                r.get("linked_component_key") or "", r["line"], "ZSB-E15+ZSB-E13")
        for n in m["router"]["navigation_links"]:
            add("nav-link", p, n["nav_key"], n["api"], n.get("to_expression") or str(n.get("to")),
                n["line"], "ZSB-E15")
        for n in m["router"]["dynamic_facts"]:
            add("nav-dynamic-fact", p, n["nav_key"] if "nav_key" in n else "", n["what"],
                n["expression"], n["line"], "ZSB-E15")
        for a in m["css"]["classname_attributes"]:
            add("css-attribute", p, a["value_form"], "attribute", "", a["line"], "ZSB-E16")
        for t in m["css"]["literal_tokens"]:
            add("css-token", p, t["token"], "matched" if t["matched"] else "unmatched", "",
                t["line"], "ZSB-E16")
    for c in css_classes:
        first = min(d["line"] for d in c["definitions"])
        add("css-class", CSS_FILE, c["class"], "class",
            "consumers=%d" % len(c["literal_consumers"]), first, "ZSB-E16")
    rows.sort()
    return bundle, summary, rows


def d_nav(e15):
    return e15["navigation_link_navlink"]


# ---------------------------------------------------------------- main

def main(argv=None) -> int:
    ap = argparse.ArgumentParser(description="ZSB-G07 web navigation bundle join")
    ap.add_argument("--repo", default=None)
    ap.add_argument("--out-dir", default=None)
    args = ap.parse_args(argv)

    script_dir = Path(__file__).resolve().parent
    repo = args.repo or str(script_dir.parents[2])
    out_dir = Path(args.out_dir) if args.out_dir else (script_dir.parents[1] / "artifacts" / TASK_ID)

    try:
        docs, _head = gate_repo_and_inputs(repo)
        compat = gate_source_base_compatibility(repo, docs)
        producer_rec = gate_producer_internal(docs)
        bundle, summary, tsv_rows = build_bundle(docs)
    except GateError as exc:
        print("zsb-g07: GATE FAIL: %s" % exc, file=sys.stderr)
        return 1

    bundle["meta"]["source_base_compatibility"] = compat
    summary["meta"]["source_base_compatibility"] = compat
    summary["producer_reconciliation"] = producer_rec
    summary["counts"]["tsv_rows"] = len(tsv_rows)

    bundle_bytes = json_bytes(bundle)
    summary_bytes = json_bytes(summary)
    tsv = ["\t".join(["section", "module", "identity", "kind", "counterparty",
                      "line", "producers"])]
    tsv += ["\t".join(tsv_cell(c) for c in row) for row in tsv_rows]
    tsv_bytes = ("\n".join(tsv) + "\n").encode("utf-8")

    out_dir.mkdir(parents=True, exist_ok=True)
    for name, data in (("web-navigation-bundle.json", bundle_bytes),
                       ("web-navigation-bundle.tsv", tsv_bytes),
                       ("summary.json", summary_bytes)):
        (out_dir / name).write_bytes(data)
    for name in ("web-navigation-bundle.json", "web-navigation-bundle.tsv", "summary.json"):
        print("%s  %s" % (sha256_bytes((out_dir / name).read_bytes()), out_dir / name))
    return 0


if __name__ == "__main__":
    sys.exit(main())
