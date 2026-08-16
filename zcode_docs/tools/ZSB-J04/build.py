#!/usr/bin/env python3
"""ZSB-J04 — Web route and symbol evidence neighborhood (issue #570).

Builds ONE disposable offline route/navigation neighborhood join over the two
accepted Web artifacts

  * ZSB-I03  zcode_docs/artifacts/ZSB-I03/web_symbol_dossier.json
             (accepted Web symbol evidence dossier: module / symbol /
             position exact-identity indexes with the verbatim H07/H08/H09
             producer records)
  * ZSB-E15  zcode_docs/artifacts/ZSB-E15/routes.json
             (accepted frozen route declarations, route tables, Link/NavLink
             navigation sites, dynamic/unresolved route/navigation facts,
             router module imports / statements / symbol usage / exports)

Outputs (written only after every gate passes):

  * route_symbol_neighborhoods.json — every E15 route table and route
    declaration carried verbatim exactly once, joined to the exact I03
    position (the producer route_key / table call site), the exact I03
    component symbol identity and the element JSX position.
  * navigation_sites.json           — every E15 navigation consumer fact
    (Link/NavLink sites, navigate calls/bindings, dynamic facts, unresolved
    facts, other router module imports, router imports/statements, router
    symbol usage sites, diagnostics) carried verbatim exactly once, joined
    to the exact I03 positions / module identities where the recorded
    fields agree.
  * unmatched.json                  — facts without a counterpart preserved
    explicitly: carries the react-router-dom export inventory (module-
    external, no web identity by definition) as its canonical slot, and
    lists router usage sites without an I03 position ONLY as closed-shape
    references to their single canonical navigation_sites.json records
    (single census: no duplicate site records).
  * summary.json                    — input pins, join census, exactly-once
    accounting, gate results.

Identity model (exact only; NO fuzzy symbol, basename or nearest-node
matching anywhere; NO URL resolution — route paths and Link/NavLink 'to'
values are never matched to each other and the router is never executed):

  * path normalization = the already-frozen convention ONLY: an E15
    web-relative 'src/<...>' module path maps to the I03 repo-relative form
    'web/src/<...>' by the exact 'web/' prefix rule. No other rewriting.
  * route identity      = the E15 producer route_key
                         '<module>:<line>:<column>' (exact string equality
                         with the I03 position key; the I03 anchor
                         convention for these positions is the producer
                         route_key itself).
  * route table identity= the E15 table_key joined to the I03 call position
                         key '<module>:<line>:<column>:<api>' where the I03
                         record's own (file, line, column, name) fields all
                         equal the E15 (module, line, column, api) fields.
  * navigation identity = the E15 nav_key '<module>:<line>:<column>'
                         (JSX '<' anchor) joined to the I03 JSX position
                         key '<module>:<line>:<column>:<api>' where the I03
                         record's (file, line, column, tag) fields all
                         equal the E15 (module, line, column, api) fields.
  * router usage site   = the E15 usage site (module, name, line, column;
                         column anchors the tag identifier / callee) joined
                         either (a) to the I03 position key
                         '<module>:<line>:<column>:<name>' when a record
                         there carries the identical (file, line, column,
                         name), or (b) for a JSX opening tag to the I03
                         '<module>:<line>:<column-1>:<name>' JSX position
                         whose producer-declared g07_site_record (the E13
                         tag-identifier record embedded verbatim in I03)
                         equals the usage site's (file, line, column, tag)
                         — the I03-declared anchor relation "the tag
                         identifier sits exactly one column later". Usage
                         sites with neither counterpart (JSX closing tags)
                         keep every fact in their single canonical
                         navigation_sites.json record and are referenced
                         (never duplicated) from unmatched.json.
  * component symbol    = '<component_module>::<component>' must exist as
                         an exact I03 symbol key; the E15 component_line
                         must equal EVERY I03 declaring-section line
                         (component / exports_local / type /
                         hook_definition; re-export sections restate the
                         identity at the re-export site and are never
                         line-compared — frozen I03 rule).
  * consumer component  = the I03 JSX record's verbatim g07_site_record
                         (file, consumer_component) -> exact symbol key.
  * attribute evidence  = I03 H09 sites whose verbatim f12_site fields
                         (file, element_line, element_column, tag) agree
                         with the nav site under the same declared
                         '<'-anchor relation (element_column == nav column
                         + 1); the dynamic expression text must equal the
                         E15 to_expression byte-for-byte.
  * module identity     = 'web/<web-relative module>' (exact I03 module
                         chapter key).

Hard gates (any failure exits 1 with NO output written or replaced):

  1. provenance: --repo is a git work tree; the pinned mailbox commit
     resolves to the pinned sha; if the checkout sits exactly at the
     mailbox commit the frozen inputs on disk must hash to their pins;
     inputs are extracted from the pinned mailbox blobs (never from a
     mutable working tree) and must hash to the frozen pins; producer ids
     (task ids + declared source bases) must match the frozen contract.
  2. earlier-producer base recomputation (never trusted from the issue
     text): the E15-declared source base 772d0bb9… must be a git ancestor
     of the frozen read-only source base 64499dfa…, the intervening diff
     must touch docs/ paths only, and the whole web/ subtree oid must be
     byte-identical at both commits.
  3. structural integrity of both inputs: required sections, producer
     internal count reconciliation against meta.counts, uniqueness of every
     exact key (duplicate exact key -> stop), key self-consistency (every
     route_key/nav_key/table_key == '<module>:<line>:<column>' of its own
     fields), web-relative path convention, parent/depth/route-table
     referential integrity; for I03 the module/symbol/position keys are
     INDEPENDENTLY REBUILT from each chapter's own fields, record ids are
     globally unique and the per-family census equals the declared one.
  4. exact-join gates: every E15 route key, route table call site and
     navigation site must land on the exact I03 position (scope drift ->
     stop); every joined component symbol must exist in I03 with full
     declaration-line agreement; the H07 echo of the E15 route declaration
     embedded in I03 must agree field-by-field with the E15 record; H08's
     echoed route identity must agree on path and linked component key.
  5. exactly-once census + fact-class preservation: every E15 record is
     carried exactly once across the four outputs; literal / dynamic /
     missing 'to' classes and literal / none / dynamic path classes, splat
     and params markers are recomputed from the carried facts and must
     equal the producer-declared meta.counts (silent loss or collapse of
     dynamic / unresolved / nested facts -> stop).
  5b. single emitted representation for router usage sites: every usage
     site appears as exactly one full record (its canonical
     navigation_sites.json slot); the unmatched.json entries are
     closed-shape references that resolve 1:1 to the canonical records
     with no I03 position (any duplicate full record, dangling/duplicate
     reference or dropped input site -> stop).

Fault injection (gate proof only; always fails closed before any output):
  --fault duplicate-key | path-drift | position-disagreement |
          component-disagreement | dynamic-collapse | accounting

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, explicit stable sorts for every array, indent 2, trailing newline.
No timestamps, no host paths, no environment data, no runtime versions.
Two fresh isolated runs are byte-identical.

Usage: build.py --repo <repo> [--mailbox <sha>] [--out-dir <dir>]
               [--fault <fault>]
"""

import argparse
import atexit
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile

TASK_ID = "ZSB-J04"
GENERATOR = "zcode_docs/tools/ZSB-J04"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base (issue #570 frozen contract); declared by the "
    "ZSB-I03 input meta.source_base_commit"
)
# ZSB-E15 declares the earlier producer base 772d0bb9…; the ancestry / diff
# scope / web-byte-scope compatibility is RECOMPUTED at build time (gate 2)
# instead of being trusted from the issue text.
EARLIER_PRODUCER_BASE = "772d0bb93401e62d52b9eaa272c89b810f413de6"
MAILBOX_BASE_COMMIT = "f1bb635d31e3da06173821511014686e59c4bbea"

INPUT_I03 = "zcode_docs/artifacts/ZSB-I03/web_symbol_dossier.json"
INPUT_E15 = "zcode_docs/artifacts/ZSB-E15/routes.json"
INPUT_PINS = [
    (INPUT_I03, "cb5cd17e235a1a5547fec22411950beb730794ea142523bff4a8a3e54eaabee5", "ZSB-I03"),
    (INPUT_E15, "235d9cc55a7422c42dfdb9fc0b4d88f24bd71a53955a950bc52e7c1f9a188fda", "ZSB-E15"),
]

WEB_PREFIX = "web/"
WEB_REL_PREFIX = "src/"

# I03 sections that DECLARE a symbol (carry its declaration line); the
# re-export section restates the identity at the re-export site and is
# never line-compared (frozen I03 identity model).
I03_DECLARING_SECTIONS = ("component", "exports_local", "type", "hook_definition")

# Single census for E15 router usage sites: join_status marking a site whose
# full record lives in its one canonical slot (navigation_sites.json
# router_symbol_usage) with no I03 counterpart; the unmatched.json index
# entry for such a site is a closed-shape REFERENCE with exactly these
# fields (any other shape is a duplicate-record stop condition).
USAGE_UNMATCHED_STATUS = "no_i03_position_at_recorded_coordinates"
USAGE_REF_FIELDS = ("canonical_artifact", "canonical_slot",
                    "canonical_site_key", "join_status")
USAGE_REF_SLOT_PREFIX = "router_symbol_usage[name="
USAGE_REF_SLOT_SUFFIX = "].sites"

# E15 families that must reconcile against meta.counts (recomputed -> equal).
E15_COUNT_RULES = {
    "route_declarations": ("len", "route_declarations"),
    "route_tables": ("len", "route_tables"),
    "route_declarations_jsx": ("count", ("route_declarations", lambda r: r.get("api") in ("Route",))),
    "route_elements_jsx": ("count", ("route_declarations", lambda r: (r.get("element") or {}).get("kind") == "jsx")),
    "route_elements_dynamic": ("count", ("route_declarations", lambda r: (r.get("element") or {}).get("kind") == "dynamic")),
    "navigation_link_navlink": ("len", "navigation_link_navlink"),
    "navigate_calls": ("len", "navigate_calls"),
    "navigate_bindings": ("len", "navigate_bindings"),
    "dynamic_facts": ("len", "dynamic_facts"),
    "unresolved_facts": ("len", "unresolved_facts"),
    "other_router_module_imports": ("len", "other_router_module_imports"),
    "router_imports": ("len", "router_imports"),
    "router_import_statements": ("len", "router_import_statements"),
    "router_exports": ("len", "router_exports"),
    "diagnostics": ("len", "diagnostics"),
}

DIE_EXIT_TAMPER = 1  # provenance/integrity failure: no output written


class GateError(Exception):
    pass


def fail(msg):
    raise GateError(msg)


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 16), b""):
            h.update(chunk)
    return h.hexdigest()


def git(repo, *args):
    proc = subprocess.run(["git", "-C", repo, *args], capture_output=True, text=True)
    return proc


def is_int(v):
    return isinstance(v, int) and not isinstance(v, bool)


def req_str(rec, field, where):
    v = rec.get(field)
    if not isinstance(v, str) or not v:
        fail("%s: missing/non-string field %r" % (where, field))
    return v


def req_int(rec, field, where):
    v = rec.get(field)
    if not is_int(v) or v < 1:
        fail("%s: missing/non-positive-int field %r" % (where, field))
    return v


def req_list(doc, field, where):
    v = doc.get(field)
    if not isinstance(v, list):
        fail("%s: section %r is not a list" % (where, field))
    return v


def req_dict(doc, field, where):
    v = doc.get(field)
    if not isinstance(v, dict):
        fail("%s: section %r is not an object" % (where, field))
    return v


def check_web_relative(module, where):
    if not module.startswith(WEB_REL_PREFIX):
        fail("%s: module %r outside the frozen web-relative '%s' convention"
             % (where, module, WEB_REL_PREFIX))


def normalized_module(module):
    return WEB_PREFIX + module


def add_unique(mapping, key, value, where):
    if key in mapping:
        fail("%s: duplicate exact key %r (duplicate exact key stop condition)" % (where, key))
    mapping[key] = value


def pos_key(module, line, column):
    return "%s:%d:%d" % (module, line, column)


# ---------------------------------------------------------------------------
# gate 1 — provenance
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    """Extract the two pinned inputs from the mailbox commit's blobs."""
    scratch = tempfile.mkdtemp(prefix="zsb-j04-inputs-")
    atexit.register(shutil.rmtree, scratch, True)
    for path, pin, _task in INPUT_PINS:
        blob = "%s:%s" % (mailbox, path)
        proc = subprocess.run(["git", "-C", repo, "cat-file", "blob", blob],
                              capture_output=True)
        if proc.returncode != 0:
            fail("cannot read frozen blob %s: %s" % (blob, proc.stderr.decode().strip()))
        out = os.path.join(scratch, path.replace("/", "_"))
        with open(out, "wb") as fh:
            fh.write(proc.stdout)
        got = sha256_file(out)
        if got != pin:
            fail("frozen input %s at mailbox %s hashes to %s, pinned %s (input drift)"
                 % (path, mailbox, got, pin))
    return scratch


def run_provenance_gate(args):
    proc = git(args.repo, "rev-parse", "--is-inside-work-tree")
    if proc.returncode != 0:
        fail("--repo %s is not a git work tree" % args.repo)
    resolved = git(args.repo, "rev-parse", args.mailbox).stdout.strip()
    if resolved != MAILBOX_BASE_COMMIT:
        fail("mailbox commit resolved to %s, pinned %s" % (resolved, MAILBOX_BASE_COMMIT))

    head_now = git(args.repo, "rev-parse", "HEAD").stdout.strip()
    if head_now == resolved:
        for path, pin, _task in INPUT_PINS:
            wt = os.path.join(args.repo, path)
            if not os.path.isfile(wt):
                fail("working tree at mailbox commit is missing input %s" % path)
            got = sha256_file(wt)
            if got != pin:
                fail("working-tree input %s hashes to %s, pinned %s (input drift)" % (path, got, pin))

    scratch = extract_frozen_inputs(args.repo, args.mailbox)
    docs = {}
    for path, _pin, _task in INPUT_PINS:
        src = os.path.join(scratch, path.replace("/", "_"))
        with open(src, "r", encoding="utf-8") as fh:
            try:
                docs[path] = json.load(fh)
            except json.JSONDecodeError as exc:
                fail("%s is not valid JSON: %s" % (path, exc))
    return docs


# ---------------------------------------------------------------------------
# gate 2 — earlier-producer base recomputation (never trusted)
# ---------------------------------------------------------------------------

def run_earlier_base_gate(repo):
    where = "earlier-producer base recomputation"
    proc = git(repo, "merge-base", "--is-ancestor", EARLIER_PRODUCER_BASE, SOURCE_BASE_COMMIT)
    if proc.returncode != 0:
        fail("%s: %s is NOT an ancestor of the frozen source base %s"
             % (where, EARLIER_PRODUCER_BASE[:12], SOURCE_BASE_COMMIT[:12]))

    proc = git(repo, "diff", "--name-only", EARLIER_PRODUCER_BASE, SOURCE_BASE_COMMIT)
    if proc.returncode != 0:
        fail("%s: git diff failed: %s" % (where, proc.stderr.strip()))
    paths = sorted(p for p in proc.stdout.splitlines() if p)
    if not all(p.startswith("docs/") for p in paths):
        fail("%s: intervening diff is NOT docs-only: %s" % (where, paths))

    oid_a = git(repo, "rev-parse", "%s:web" % EARLIER_PRODUCER_BASE).stdout.strip()
    oid_b = git(repo, "rev-parse", "%s:web" % SOURCE_BASE_COMMIT).stdout.strip()
    if not oid_a or not oid_b:
        fail("%s: cannot resolve web/ subtree oid at either base" % where)
    if oid_a != oid_b:
        fail("%s: web/ subtree oid differs between %s and %s (%s vs %s); "
             "byte-scope compatibility fails"
             % (where, EARLIER_PRODUCER_BASE[:12], SOURCE_BASE_COMMIT[:12], oid_a, oid_b))
    return {
        "commit": EARLIER_PRODUCER_BASE,
        "declared_by": "ZSB-E15 meta.source_base_commit",
        "recomputed_ancestor_of_source_base": True,
        "recomputed_intervening_diff_paths": paths,
        "recomputed_intervening_diff_docs_only": True,
        "recomputed_web_subtree_oid": oid_a,
        "recomputed_web_subtree_byte_identical": True,
        "note": ("ancestry, docs-only scope and web/ byte-scope compatibility "
                 "recomputed at build time from the git object store, not "
                 "trusted from the issue text"),
    }


# ---------------------------------------------------------------------------
# gate 3a — E15 structural integrity (keys rebuilt from the record fields)
# ---------------------------------------------------------------------------

def check_e15(doc):
    where = INPUT_E15
    meta = req_dict(doc, "meta", where)
    if meta.get("task_id") != "ZSB-E15":
        fail("%s: meta.task_id is %r" % (where, meta.get("task_id")))
    if meta.get("source_base_commit") != EARLIER_PRODUCER_BASE:
        fail("%s: meta.source_base_commit %r != the earlier producer base %r "
             "(producer identity disagreement)"
             % (where, meta.get("source_base_commit"), EARLIER_PRODUCER_BASE))
    if meta.get("router_module") != "react-router-dom":
        fail("%s: meta.router_module is %r" % (where, meta.get("router_module")))

    counts = req_dict(meta, "counts", where)

    # ---- route declarations ------------------------------------------------
    routes = req_list(doc, "route_declarations", where)
    route_by_key = {}
    for rd in routes:
        w = "%s route_declarations[%s]" % (where, rd.get("route_key"))
        module = req_str(rd, "module", w)
        line = req_int(rd, "line", w)
        column = req_int(rd, "column", w)
        rk = req_str(rd, "route_key", w)
        check_web_relative(module, w)
        if rk != pos_key(module, line, column):
            fail("%s: route_key %r != '<module>:<line>:<column>' of its own fields "
                 "(key self-consistency stop condition)" % (w, rk))
        add_unique(route_by_key, rk, rd, where + ": route_declarations")
        if req_str(rd, "path_kind", w) not in ("literal", "none", "dynamic", "missing"):
            fail("%s: unknown path_kind %r" % (w, rd["path_kind"]))
        if rd["path_kind"] == "literal" and not isinstance(rd.get("path"), str):
            fail("%s: path_kind literal without a string path" % w)
        if rd["path_kind"] == "none" and rd.get("path") is not None:
            fail("%s: path_kind none with a non-null path" % w)
        params = rd.get("path_params")
        if not isinstance(params, list) or not all(isinstance(p, str) for p in params):
            fail("%s: path_params is not a list of strings" % w)

    # ---- route tables -------------------------------------------------------
    tables = req_list(doc, "route_tables", where)
    table_by_key = {}
    for tb in tables:
        w = "%s route_tables[%s]" % (where, tb.get("table_key"))
        module = req_str(tb, "module", w)
        tk = req_str(tb, "table_key", w)
        check_web_relative(module, w)
        if tk != pos_key(module, req_int(tb, "line", w), req_int(tb, "column", w)):
            fail("%s: table_key %r != '<module>:<line>:<column>' of its own fields" % (w, tk))
        add_unique(table_by_key, tk, tb, where + ": route_tables")

    # ---- navigation sites ---------------------------------------------------
    navs = req_list(doc, "navigation_link_navlink", where)
    nav_by_key = {}
    for nv in navs:
        w = "%s navigation_link_navlink[%s]" % (where, nv.get("nav_key"))
        module = req_str(nv, "module", w)
        line = req_int(nv, "line", w)
        column = req_int(nv, "column", w)
        nk = req_str(nv, "nav_key", w)
        api = req_str(nv, "api", w)
        check_web_relative(module, w)
        if nk != pos_key(module, line, column):
            fail("%s: nav_key %r != '<module>:<line>:<column>' of its own fields "
                 "(key self-consistency stop condition)" % (w, nk))
        add_unique(nav_by_key, nk, nv, where + ": navigation_link_navlink")
        if req_str(nv, "to_kind", w) not in ("literal", "dynamic", "missing"):
            fail("%s: unknown to_kind %r" % (w, nv["to_kind"]))
        if nv["to_kind"] == "literal" and not isinstance(nv.get("to"), str):
            fail("%s: to_kind literal without a string to" % w)
        if nv["to_kind"] == "dynamic" and not isinstance(nv.get("to_expression"), str):
            fail("%s: to_kind dynamic without a to_expression" % w)

    # ---- dynamic facts -------------------------------------------------------
    dyn = req_list(doc, "dynamic_facts", where)
    dyn_by_nav = {}
    for df in dyn:
        w = "%s dynamic_facts[%s]" % (where, df.get("nav_key"))
        nk = req_str(df, "nav_key", w)
        add_unique(dyn_by_nav, nk, df, where + ": dynamic_facts")
        site = nav_by_key.get(nk)
        if site is None:
            fail("%s: nav_key %r resolves to no navigation site (referential integrity)" % (w, nk))
        if req_str(df, "module", w) != site["module"] or req_int(df, "line", w) != site["line"]:
            fail("%s: module/line disagree with the navigation site (producer identity disagreement)" % w)
        if df.get("expression") != site.get("to_expression") or \
                df.get("expression_kind") != site.get("to_expression_kind"):
            fail("%s: expression/expression_kind disagree with the site to facts "
                 "(dynamic fact preservation stop condition)" % w)

    # ---- empty-by-contract families -----------------------------------------
    for fam in ("navigate_calls", "navigate_bindings", "unresolved_facts",
                "other_router_module_imports"):
        req_list(doc, fam, where)

    # ---- router imports / statements -----------------------------------------
    imports = req_list(doc, "router_imports", where)
    stmts = req_list(doc, "router_import_statements", where)
    stmt_index = {}
    for st in stmts:
        w = "%s router_import_statements[%s:%s]" % (where, st.get("module"), st.get("line"))
        module = req_str(st, "module", w)
        line = req_int(st, "line", w)
        check_web_relative(module, w)
        add_unique(stmt_index, (module, line), st, where + ": router_import_statements")
    imp_index = {}
    for im in imports:
        w = "%s router_imports[%s:%s]" % (where, im.get("module"), im.get("local"))
        module = req_str(im, "module", w)
        line = req_int(im, "line", w)
        local = req_str(im, "local", w)
        check_web_relative(module, w)
        add_unique(imp_index, (module, line, local), im, where + ": router_imports")
        if (module, line) not in stmt_index:
            fail("%s: no router import statement at the same (module, line) "
                 "(producer identity disagreement)" % w)
        rt = im.get("resolved_to")
        if im.get("resolved_identity") is True:
            if not isinstance(rt, str) or not rt.startswith("react-router-dom::"):
                fail("%s: resolved_identity without a react-router-dom:: resolved_to" % w)

    # ---- router symbol usage --------------------------------------------------
    usage = req_list(doc, "router_symbol_usage", where)
    usage_total = 0
    for u in usage:
        name = req_str(u, "name", u.get("name") and "router_symbol_usage[%s]" % u.get("name") or where)
        w = "%s router_symbol_usage[%s]" % (where, name)
        sites = req_list(u, "sites", w)
        seen = set()
        for s in sites:
            sw = "%s site" % w
            module = req_str(s, "module", sw)
            line = req_int(s, "line", sw)
            column = req_int(s, "column", sw)
            check_web_relative(module, sw)
            if (module, line, column) in seen:
                fail("%s: duplicate usage site %s:%d:%d (duplicate exact key stop condition)"
                     % (sw, module, line, column))
            seen.add((module, line, column))
        if u.get("site_count") != len(sites):
            fail("%s: site_count %r != actual sites %d (producer count reconciliation)"
                 % (w, u.get("site_count"), len(sites)))
        usage_total += len(sites)

    # ---- router exports ---------------------------------------------------------
    exports = req_list(doc, "router_exports", where)
    export_names = set()
    for ex in exports:
        nm = req_str(ex, "name", "%s router_exports[%s]" % (where, ex.get("name")))
        if nm in export_names:
            fail("%s: duplicate router export name %r (duplicate exact key stop condition)" % (where, nm))
        export_names.add(nm)

    # ---- diagnostics ---------------------------------------------------------
    diagnostics = req_list(doc, "diagnostics", where)
    if diagnostics:
        fail("%s: %d blocking diagnostics present (producer stop condition)"
             % (where, len(diagnostics)))

    # ---- producer count reconciliation (accounting gate) ----------------------
    computed = {
        "route_declarations": len(routes),
        "route_tables": len(tables),
        "navigation_link_navlink": len(navs),
        "navigate_calls": len(doc["navigate_calls"]),
        "navigate_bindings": len(doc["navigate_bindings"]),
        "dynamic_facts": len(dyn),
        "unresolved_facts": len(doc["unresolved_facts"]),
        "other_router_module_imports": len(doc["other_router_module_imports"]),
        "router_imports": len(imports),
        "router_import_statements": len(stmts),
        "router_exports": len(exports),
        "diagnostics": len(diagnostics),
        "blocking_diagnostics": len(diagnostics),
        "use_navigate_bindings": len(doc["navigate_bindings"]),
        "route_declarations_jsx": sum(1 for r in routes if r.get("api") == "Route"),
        "route_elements_jsx": sum(1 for r in routes if (r.get("element") or {}).get("kind") == "jsx"),
        "route_elements_dynamic": sum(1 for r in routes if (r.get("element") or {}).get("kind") == "dynamic"),
        "navigation_sites": len(navs),
        "link_sites": sum(1 for n in navs if n.get("api") == "Link"),
        "navlink_sites": sum(1 for n in navs if n.get("api") == "NavLink"),
        "navigation_literal": sum(1 for n in navs if n.get("to_kind") == "literal"),
        "navigation_dynamic": sum(1 for n in navs if n.get("to_kind") == "dynamic"),
        "navigation_missing": sum(1 for n in navs if n.get("to_kind") == "missing"),
        "router_import_bindings": len(imports),
        "router_import_bindings_unresolved": sum(1 for i in imports if i.get("resolved_identity") is not True),
        "router_import_statements": len(stmts),
        "router_symbol_usage_sites": usage_total,
        "routes_path_literal": sum(1 for r in routes if r.get("path_kind") == "literal"),
        "routes_path_dynamic": sum(1 for r in routes if r.get("path_kind") == "dynamic"),
        "routes_no_path": sum(1 for r in routes if r.get("path_kind") == "none" and r.get("index") is not True),
        "routes_index": sum(1 for r in routes if r.get("index") is True),
        "routes_splat": sum(1 for r in routes if r.get("path_splat") is True),
        "routes_with_params": sum(1 for r in routes if r.get("path_params")),
        "path_params_total": sum(len(r.get("path_params") or []) for r in routes),
    }
    # Reconcile every producer-declared count against the recomputed value.
    # Families the producer does not declare (dynamic_facts, unresolved_facts,
    # router_exports) are reconciled by the exactly-once census gate instead.
    for k in sorted(counts):
        dec = counts.get(k)
        got = computed.get(k)
        if got is None or dec != got:
            fail("%s: meta.counts[%r]=%r disagrees with the recomputed value %r "
                 "(producer count reconciliation stop condition)" % (where, k, dec, got))

    # ---- nesting / route-table referential integrity ---------------------------
    for rk, rd in sorted(route_by_key.items()):
        w = "%s route_declarations[%s]" % (where, rk)
        parent = rd.get("parent_route_key")
        if parent is not None and parent not in route_by_key:
            fail("%s: parent_route_key %r resolves to no route declaration" % (w, parent))
        expected_depth = 0 if parent is None else route_by_key[parent]["depth"] + 1
        if rd.get("depth") != expected_depth:
            fail("%s: depth %r != parent depth + 1 (%r) (nesting identity disagreement)"
                 % (w, rd.get("depth"), expected_depth))
        if rd.get("route_table") not in table_by_key:
            fail("%s: route_table %r resolves to no route table" % (w, rd.get("route_table")))
        if parent is not None and route_by_key[parent]["module"] != rd["module"]:
            fail("%s: parent route in a different module (nesting identity disagreement)" % w)

    return {
        "routes": route_by_key,
        "tables": table_by_key,
        "navs": nav_by_key,
        "dyn": dyn_by_nav,
        "imports": imp_index,
        "stmts": stmt_index,
        "usage": usage,
        "exports": exports,
        "export_names": export_names,
        "computed_counts": computed,
    }


# ---------------------------------------------------------------------------
# gate 3b — I03 structural integrity (keys independently rebuilt)
# ---------------------------------------------------------------------------

def parse_position_key(key, where):
    parts = key.split(":")
    if len(parts) < 3 or not parts[1].isdigit() or not parts[2].isdigit():
        fail("%s: position key %r is not '<module>:<line>:<column>[:<name>]'"
             % (where, key))
    module = parts[0]
    name = ":".join(parts[3:]) if len(parts) > 3 else None
    if len(parts) > 3 and not name:
        fail("%s: position key %r has an empty name suffix" % (where, key))
    return module, int(parts[1]), int(parts[2]), name


def check_i03(doc):
    where = INPUT_I03
    meta = req_dict(doc, "meta", where)
    if meta.get("task_id") != "ZSB-I03":
        fail("%s: meta.task_id is %r" % (where, meta.get("task_id")))
    if meta.get("source_base_commit") != SOURCE_BASE_COMMIT:
        fail("%s: meta.source_base_commit %r != frozen %r (producer identity disagreement)"
             % (where, meta.get("source_base_commit"), SOURCE_BASE_COMMIT))
    if meta.get("artifact_kind") != "web-symbol-evidence-dossier":
        fail("%s: meta.artifact_kind is %r" % (where, meta.get("artifact_kind")))

    modules = req_dict(doc, "modules", where)
    symbols = req_dict(doc, "symbols", where)
    positions = req_dict(doc, "positions", where)

    # ---- module keys rebuilt ------------------------------------------------
    for path, m in sorted(modules.items()):
        w = "%s modules[%r]" % (where, path)
        if not path.startswith(WEB_PREFIX):
            fail("%s: module key %r is not repo-relative under web/" % (w, path))
        rel = req_str(m, "web_relative_module", w)
        norm = req_str(m, "normalized_module", w)
        if norm != WEB_PREFIX + rel or norm != path:
            fail("%s: normalized_module %r != 'web/' + web_relative_module %r / dict key "
                 "(module identity disagreement)" % (w, norm, rel))
        for sk in m.get("symbol_keys") or []:
            if sk not in symbols:
                fail("%s: symbol_keys entry %r resolves to no symbol chapter" % (w, sk))
        for pk in m.get("position_keys") or []:
            if pk not in positions:
                fail("%s: position_keys entry %r resolves to no position chapter" % (w, pk))

    # ---- symbol keys rebuilt --------------------------------------------------
    for key, s in sorted(symbols.items()):
        w = "%s symbols[%r]" % (where, key)
        module = req_str(s, "module", w)
        name = req_str(s, "name", w)
        if key != "%s::%s" % (module, name):
            fail("%s: symbol_key %r != '<module>::<name>' of its own fields "
                 "(key self-consistency stop condition)" % (w, key))
        check_web_relative(module, w)
        if normalized_module(module) not in modules:
            fail("%s: module %r has no I03 module chapter (module identity disagreement)" % (w, module))
        if req_str(s, "normalized_key", w) != WEB_PREFIX + key:
            fail("%s: normalized_key is not 'web/' + symbol_key" % w)
        anchor = s.get("g07_anchor")
        if anchor is not None and not isinstance(anchor, dict):
            fail("%s: g07_anchor is neither null nor an object" % w)

    # ---- position keys rebuilt ----------------------------------------------
    for key, p in sorted(positions.items()):
        w = "%s positions[%r]" % (where, key)
        module, _line, _column, name = parse_position_key(key, w)
        if req_str(p, "module", w) != module:
            fail("%s: position key module != chapter module field (key self-consistency)" % w)
        check_web_relative(module, w)
        if normalized_module(module) not in modules:
            fail("%s: module %r has no I03 module chapter" % (w, module))
        form = p.get("key_form")
        # H07 site families use 'module:line:column:name'; H08 fact keys use
        # the producer-declared optional ':kind' suffix form; route-element
        # and H09 positions are bare 'module:line:column'.
        if form == "module:line:column[:kind] (producer fact key)":
            pass
        elif name is None and form != "module:line:column":
            fail("%s: unsuffixed key %r declares key_form %r" % (w, key, form))
        elif name is not None and form != "module:line:column:name":
            fail("%s: suffixed key %r declares key_form %r" % (w, key, form))

    # ---- global record-id uniqueness + census --------------------------------
    record_ids = {}
    census = {}
    for scope, chapters in (("modules", modules), ("symbols", symbols), ("positions", positions)):
        for key, ch in sorted(chapters.items()):
            for ref in ch.get("records") or []:
                rid = ref.get("record_id")
                if not isinstance(rid, str) or not rid:
                    fail("%s %s[%r]: record without a record_id" % (where, scope, key))
                if rid in record_ids:
                    fail("%s: duplicate record id %r in %s[%r] and %s[%r] "
                         "(duplicate exact key stop condition)"
                         % (where, rid, scope, key, record_ids[rid][0], record_ids[rid][1]))
                record_ids[rid] = (scope, key)
                fam = "%s:%s" % (ref.get("producer"), ref.get("section"))
                census[fam] = census.get(fam, 0) + 1
    declared = meta.get("record_census") or {}
    for fam in sorted(set(declared) | set(census)):
        if declared.get(fam, 0) != census.get(fam, 0):
            fail("%s: record_census[%r]=%r != rebuilt %d (census stop condition)"
                 % (where, fam, declared.get(fam), census.get(fam, 0)))
    if meta.get("record_census_total") != len(record_ids):
        fail("%s: record_census_total %r != %d distinct record ids"
             % (where, meta.get("record_census_total"), len(record_ids)))

    # ---- site_record_refs resolve ---------------------------------------------
    for key, s in sorted(symbols.items()):
        for rid in s.get("site_record_refs") or []:
            if rid not in record_ids:
                fail("%s symbols[%r]: site_record_refs entry %r resolves to no record" % (where, key, rid))

    # ---- route position chapters embed their own key ---------------------------
    for key, p in sorted(positions.items()):
        for ref in p.get("records") or []:
            if ref.get("section") == "route_elements":
                rk = ((ref.get("record") or {}).get("route_declaration") or {}).get("route_key")
                if rk != key:
                    fail("%s positions[%r]: embedded route_declaration.route_key %r != position key"
                         % (where, key, rk))
            if ref.get("section") == "routes.g07_route_identities":
                rk = (ref.get("record") or {}).get("route_key")
                if rk != key:
                    fail("%s positions[%r]: echoed route_key %r != position key" % (where, key, rk))

    return {
        "modules": modules,
        "symbols": symbols,
        "positions": positions,
        "record_ids": set(record_ids),
        "census": census,
        "census_total": len(record_ids),
    }


# ---------------------------------------------------------------------------
# gate 4 — exact joins
# ---------------------------------------------------------------------------

def position_section_record(positions, key, section, where):
    p = positions.get(key)
    if p is None:
        fail("%s: no I03 position at the exact key %r (position scope drift stop condition)" % (where, key))
    hits = [r for r in p.get("records") or [] if r.get("section") == section]
    if len(hits) != 1:
        fail("%s: expected exactly one %s record at %r, found %d"
             % (where, section, key, len(hits)))
    return p, hits[0]


def element_jsx_candidates(h07, rd, route_by_key):
    """Element JSX site(s) of one route, selected ONLY from recorded fields.

    The E15 producer records no element position, but the route object window
    is bounded by producer-recorded lines: the next route declaration line in
    the same module and the route's own first child line. A component JSX
    site inside that window is the route's element site; zero or multiple
    candidates are exact-join stop conditions (never a fuzzy pick).
    """
    el = rd.get("element") or {}
    upper = None
    for rk2, rd2 in route_by_key.items():
        if rk2 == rd["route_key"] or rd2["module"] != rd["module"]:
            continue
        if rd2["line"] > rd["line"] and (upper is None or rd2["line"] < upper):
            upper = rd2["line"]
    for rk2, rd2 in route_by_key.items():
        if rd2.get("parent_route_key") == rd["route_key"]:
            if rd2["line"] > rd["line"] and (upper is None or rd2["line"] < upper):
                upper = rd2["line"]
    cands = []
    for f in h07.get("f10_jsx_reference_sites") or []:
        if f.get("file") != rd["module"] or f.get("tag") != el.get("component"):
            continue
        if f.get("line", 0) < rd["line"]:
            continue
        if upper is not None and f.get("line", 0) >= upper:
            continue
        cands.append(f)
    return cands


def run_join_gates(e15, i03):
    positions = i03["positions"]
    symbols = i03["symbols"]
    modules = i03["modules"]

    # ---- route declarations -------------------------------------------------
    for rk, rd in sorted(e15["routes"].items()):
        w = "join route %r" % rk
        p, h07_ref = position_section_record(positions, rk, "route_elements", w)
        _, h08_ref = position_section_record(positions, rk, "routes.g07_route_identities", w)
        h07 = h07_ref["record"]
        h08 = h08_ref["record"]

        # H07's embedded echo of the E15 declaration must agree field-by-field
        echo = h07.get("route_declaration") or {}
        for field in ("module", "line", "column", "route_key", "path", "path_kind",
                      "index", "parent_route_key", "depth", "route_table", "api"):
            if echo.get(field) != rd.get(field):
                fail("%s: I03 H07 echo field %r=%r != E15 %r (producer identity disagreement)"
                     % (w, field, echo.get(field), rd.get(field)))
        echo_el = echo.get("element") or {}
        el = rd.get("element") or {}
        for field in ("kind", "component", "component_module", "component_line", "component_declaration"):
            if echo_el.get(field) != el.get(field):
                fail("%s: I03 H07 echo element field %r=%r != E15 %r (producer identity disagreement)"
                     % (w, field, echo_el.get(field), el.get(field)))
        if echo.get("path_params") != rd.get("path_params") or echo.get("path_splat") != rd.get("path_splat"):
            fail("%s: I03 H07 echo path_params/path_splat disagree with E15" % w)

        # component symbol join (exact key + declaring-line agreement)
        comp_join = None
        if el.get("kind") == "jsx" and isinstance(el.get("component"), str) \
                and isinstance(el.get("component_module"), str):
            sk = "%s::%s" % (el["component_module"], el["component"])
            s = symbols.get(sk)
            if s is None:
                fail("%s: component symbol %r has no I03 symbol chapter "
                     "(component identity scope drift stop condition)" % (w, sk))
            declaring = {}
            for sec, rec in sorted((s.get("g07_anchor") or {}).get("sections", {}).items()):
                if sec in I03_DECLARING_SECTIONS and isinstance(rec.get("line"), int):
                    declaring[sec] = rec["line"]
            if not declaring:
                fail("%s: component symbol %r has no declaring section" % (w, sk))
            bad = {sec: ln for sec, ln in declaring.items() if ln != el.get("component_line")}
            if bad:
                fail("%s: E15 component_line %r disagrees with I03 declaring lines %r "
                     "(component/position disagreement stop condition)" % (w, el.get("component_line"), bad))
            if s.get("normalized_key") != WEB_PREFIX + sk:
                fail("%s: I03 normalized_key disagrees for %r" % (w, sk))
            if h07.get("joined_component", {}).get("symbol_key") != sk:
                fail("%s: I03 H07 joined_component.symbol_key != %r (identity disagreement)" % (w, sk))
            if echo.get("linked_component_key") != WEB_PREFIX + sk:
                fail("%s: I03 H07 echo linked_component_key != 'web/'+symbol_key" % w)
            if h08.get("linked_component_key") != WEB_PREFIX + sk:
                fail("%s: I03 H08 echoed linked_component_key != 'web/'+symbol_key" % w)
            if h08.get("path") != rd.get("path"):
                fail("%s: I03 H08 echoed path != E15 path (identity disagreement)" % w)
            comp_join = (sk, s, declaring)

            # element JSX site: the component's f10 reference site inside the
            # route object window bounded by recorded sibling/child lines
            cands = element_jsx_candidates(h07, rd, e15["routes"])
            if len(cands) != 1:
                fail("%s: %d candidate element JSX sites inside the route object window "
                     "(ambiguous/missing exact join stop condition)" % (w, len(cands)))
            jsx_key = "%s:%d:%d:%s" % (cands[0]["file"], cands[0]["line"],
                                       cands[0]["column"], cands[0]["tag"])
            jp = positions.get(jsx_key)
            if jp is None:
                fail("%s: element JSX position %r missing in I03 (position scope drift)" % (w, jsx_key))
            if not any(r.get("section") == "jsx_references" for r in jp.get("records") or []):
                fail("%s: element JSX position %r carries no jsx_references record" % (w, jsx_key))
        else:
            fail("%s: route element is not a jsx/local-component form; route element "
                 "interpretation would be required (required interpretation stop condition)" % w)

    # ---- route tables ---------------------------------------------------------
    for tk, tb in sorted(e15["tables"].items()):
        w = "join route table %r" % tk
        api = req_str(tb, "api", w)
        key = "%s:%d:%d:%s" % (tb["module"], tb["line"], tb["column"], api)
        p, ref = position_section_record(positions, key, "external_calls", w)
        rec = ref["record"]
        for field in ("file", "line", "column", "name"):
            expect = {"file": tb["module"], "line": tb["line"], "column": tb["column"], "name": api}[field]
            if rec.get(field) != expect:
                fail("%s: I03 call record field %r=%r != E15 %r (position disagreement stop condition)"
                     % (w, field, rec.get(field), expect))
        join = (rec.get("g07_joins") or {}).get("e15_route_table") or {}
        if join.get("table_key") != tk:
            fail("%s: I03 g07_joins.e15_route_table.table_key != E15 table_key (identity disagreement)" % w)

    # ---- navigation sites -------------------------------------------------------
    for nk, nv in sorted(e15["navs"].items()):
        w = "join navigation site %r" % nk
        api = req_str(nv, "api", w)
        key = "%s:%d:%d:%s" % (nv["module"], nv["line"], nv["column"], api)
        p, ref = position_section_record(positions, key, "jsx_references", w)
        rec = ref["record"]
        for field, expect in (("file", nv["module"]), ("line", nv["line"]),
                              ("column", nv["column"]), ("tag", api)):
            if rec.get(field) != expect:
                fail("%s: I03 JSX record field %r=%r != E15 %r (position disagreement stop condition)"
                     % (w, field, rec.get(field), expect))
        gsr = rec.get("g07_site_record") or {}
        if gsr.get("file") != nv["module"] or gsr.get("line") != nv["line"] \
                or gsr.get("column") != nv["column"] + 1 or gsr.get("tag") != api:
            fail("%s: I03 embedded g07_site_record disagrees with the '<'+1 identifier relation "
                 "(position disagreement stop condition)" % w)
        consumer = gsr.get("consumer_component")
        if not isinstance(consumer, str):
            fail("%s: I03 g07_site_record has no consumer_component (component identity stop condition)" % w)
        ck = "%s::%s" % (gsr.get("file"), consumer)
        if ck not in symbols:
            fail("%s: consumer component symbol %r missing in I03 (component identity scope drift)" % (w, ck))

        # attribute evidence: exact (file, element_line, element_column, tag)
        attr_sites = []
        for pk, pch in sorted(positions.items()):
            if not pk.startswith("%s:" % nv["module"]):
                continue
            for r in pch.get("records") or []:
                if r.get("producer") != "ZSB-H09":
                    continue
                f12 = (r.get("record") or {}).get("f12_site") or {}
                if f12.get("file") == nv["module"] and f12.get("element_line") == nv["line"] \
                        and f12.get("element_column") == nv["column"] + 1 and f12.get("tag") == api:
                    attr_sites.append((pk, r["record_id"], f12))
        to_sites = [a for a in attr_sites if a[2].get("attribute") == "to"]
        if len(to_sites) != 1:
            fail("%s: %d 'to' attribute sites for the exact element coordinates "
                 "(ambiguous/missing exact join stop condition)" % (w, len(to_sites)))
        f12 = to_sites[0][2]
        if nv["to_kind"] == "dynamic":
            if f12.get("expression_text") != nv.get("to_expression"):
                fail("%s: H09 to-attribute expression_text != E15 to_expression "
                     "(dynamic fact preservation stop condition)" % w)
        if f12.get("consumer_component") != consumer or \
                f12.get("consumer_component_module") != nv["module"]:
            fail("%s: H09 consumer disagrees with the H07 g07_site_record consumer "
                 "(component identity disagreement stop condition)" % w)

    # ---- router usage sites ------------------------------------------------------
    for u in e15["usage"]:
        name = u["name"]
        for s in u["sites"]:
            w = "join usage %s %s:%d:%d" % (name, s["module"], s["line"], s["column"])
            joined = None
            cand_a = "%s:%d:%d:%s" % (s["module"], s["line"], s["column"], name)
            pa = positions.get(cand_a)
            if pa is not None:
                ok = False
                for r in pa.get("records") or []:
                    rec = r.get("record") or {}
                    nm = rec.get("name") or rec.get("tag")
                    if rec.get("file") == s["module"] and rec.get("line") == s["line"] \
                            and rec.get("column") == s["column"] and nm == name:
                        ok = True
                if ok:
                    joined = (cand_a, "call_callee_or_node_start_column")
            if joined is None:
                cand_b = "%s:%d:%d:%s" % (s["module"], s["line"], s["column"] - 1, name)
                pb = positions.get(cand_b)
                if pb is not None:
                    for r in pb.get("records") or []:
                        if r.get("section") != "jsx_references":
                            continue
                        rec = r.get("record") or {}
                        gsr = rec.get("g07_site_record") or {}
                        if gsr.get("file") == s["module"] and gsr.get("line") == s["line"] \
                                and gsr.get("column") == s["column"] and gsr.get("tag") == name:
                            joined = (cand_b, "jsx_opening_tag_identifier_column")
            # no counterpart is NOT an error: closing-tag references are
            # preserved verbatim in their canonical navigation_sites.json
            # record and referenced (not duplicated) from unmatched.json

    # ---- module identities ----------------------------------------------------
    for module in sorted({m for (m, _l, _ln) in e15["imports"]} | {m for (m, _l) in e15["stmts"]}):
        if normalized_module(module) not in modules:
            fail("join router import: module %r has no I03 module chapter "
                 "(module identity scope drift stop condition)" % module)
    for (module, line, local), im in sorted(e15["imports"].items()):
        rt = im.get("resolved_to")
        if im.get("resolved_identity") is True:
            if rt.split("::", 1)[1] not in e15["export_names"]:
                fail("join router import %s:%d:%s: resolved_to %r names no router export"
                     % (module, line, local, rt))


# ---------------------------------------------------------------------------
# build
# ---------------------------------------------------------------------------

def build_outputs(e15, i03, earlier_base_info):
    positions = i03["positions"]
    symbols = i03["symbols"]
    modules = i03["modules"]

    children = {}
    for rk, rd in sorted(e15["routes"].items()):
        parent = rd.get("parent_route_key")
        if parent is not None:
            children.setdefault(parent, []).append(rk)
    for k in children:
        children[k].sort()

    # ---- route_symbol_neighborhoods ------------------------------------------
    route_tables = {}
    for tk, tb in sorted(e15["tables"].items()):
        api = tb["api"]
        call_key = "%s:%d:%d:%s" % (tb["module"], tb["line"], tb["column"], api)
        p, ref = position_section_record(positions, call_key, "external_calls", "table %r" % tk)
        rec = ref["record"]
        route_keys = sorted(rk for rk, rd in e15["routes"].items() if rd.get("route_table") == tk)
        route_tables[tk] = {
            "table_key": tk,
            "module": tb["module"],
            "normalized_module": normalized_module(tb["module"]),
            "line": tb["line"],
            "column": tb["column"],
            "api": api,
            "record": tb,
            "route_keys": route_keys,
            "i03_call_position_join": {
                "position_key": call_key,
                "record_id": ref["record_id"],
                "anchor_convention": p.get("anchor_convention"),
                "g07_joins_e15_route_table_table_key":
                    ((rec.get("g07_joins") or {}).get("e15_route_table") or {}).get("table_key"),
            },
            "join_status": "joined",
        }

    neighborhoods = {}
    for rk, rd in sorted(e15["routes"].items()):
        p, h07_ref = position_section_record(positions, rk, "route_elements", rk)
        _, h08_ref = position_section_record(positions, rk, "routes.g07_route_identities", rk)
        h07 = h07_ref["record"]
        el = rd["element"]
        sk = "%s::%s" % (el["component_module"], el["component"])
        s = symbols[sk]
        declaring = {sec: rec["line"] for sec, rec in sorted(
            (s.get("g07_anchor") or {}).get("sections", {}).items())
            if sec in I03_DECLARING_SECTIONS and isinstance(rec.get("line"), int)}
        cands = element_jsx_candidates(h07, rd, e15["routes"])
        jsx_key = "%s:%d:%d:%s" % (cands[0]["file"], cands[0]["line"],
                                   cands[0]["column"], cands[0]["tag"])
        jp = positions[jsx_key]
        jsx_rid = next(r["record_id"] for r in jp["records"] if r.get("section") == "jsx_references")
        neighborhoods[rk] = {
            "route_key": rk,
            "module": rd["module"],
            "normalized_module": normalized_module(rd["module"]),
            "line": rd["line"],
            "column": rd["column"],
            "declaration": rd,
            "path_facts": {
                "path": rd.get("path"),
                "path_kind": rd.get("path_kind"),
                "path_params": list(rd.get("path_params") or []),
                "path_splat": rd.get("path_splat"),
                "index": rd.get("index"),
            },
            "nesting": {
                "depth": rd.get("depth"),
                "parent_route_key": rd.get("parent_route_key"),
                "child_route_keys": list(children.get(rk, [])),
            },
            "route_table_key": rd.get("route_table"),
            "element_attributes": list(el.get("attributes") or []),
            "i03_position_join": {
                "position_key": rk,
                "record_ids": sorted(r["record_id"] for r in p["records"]),
                "anchor_convention": p.get("anchor_convention"),
                "h07_joined_component_symbol_key": (h07.get("joined_component") or {}).get("symbol_key"),
                "h08_echoed_linked_component_key": h08_ref["record"].get("linked_component_key"),
            },
            "component_symbol_join": {
                "component": el["component"],
                "component_module": el["component_module"],
                "component_declaration": el.get("component_declaration"),
                "component_line": el.get("component_line"),
                "symbol_key": sk,
                "normalized_symbol_key": s["normalized_key"],
                "normalized_component_module": normalized_module(el["component_module"]),
                "declaring_section_lines": declaring,
                "line_agreement": True,
                "i03_linked_route_keys": list((s.get("g07_anchor") or {}).get("linked_route_keys") or []),
                "i03_site_record_refs": list(s.get("site_record_refs") or []),
            },
            "element_jsx_join": {
                "position_key": jsx_key,
                "record_id": jsx_rid,
                "anchor_convention": jp.get("anchor_convention"),
                "tag": el["component"],
            },
            "join_status": "joined",
        }

    # ---- navigation_sites -------------------------------------------------------
    sites = {}
    for nk, nv in sorted(e15["navs"].items()):
        api = nv["api"]
        key = "%s:%d:%d:%s" % (nv["module"], nv["line"], nv["column"], api)
        p, ref = position_section_record(positions, key, "jsx_references", nk)
        rec = ref["record"]
        gsr = rec.get("g07_site_record") or {}
        ck = "%s::%s" % (gsr.get("file"), gsr.get("consumer_component"))
        cs = symbols[ck]
        attr_sites = []
        for pk, pch in sorted(positions.items()):
            if not pk.startswith("%s:" % nv["module"]):
                continue
            for r in pch.get("records") or []:
                if r.get("producer") != "ZSB-H09":
                    continue
                f12 = (r.get("record") or {}).get("f12_site") or {}
                if f12.get("file") == nv["module"] and f12.get("element_line") == nv["line"] \
                        and f12.get("element_column") == nv["column"] + 1 and f12.get("tag") == api:
                    attr_sites.append({
                        "position_key": pk,
                        "record_id": r["record_id"],
                        "attribute": f12.get("attribute"),
                        "assignment_kind": f12.get("assignment_kind"),
                        "expression_kind": f12.get("expression_kind"),
                        "expression_text": f12.get("expression_text"),
                        "literal_kind": f12.get("literal_kind"),
                        "value_text": f12.get("value_text"),
                        "consumer_component_key": ((r["record"].get("joins") or {}).get("consumer") or {}).get("component_key"),
                    })
        attr_sites.sort(key=lambda a: a["position_key"])
        to_site = next((a for a in attr_sites if a["attribute"] == "to"), None)
        sites[nk] = {
            "nav_key": nk,
            "module": nv["module"],
            "normalized_module": normalized_module(nv["module"]),
            "line": nv["line"],
            "column": nv["column"],
            "api": api,
            "record": nv,
            "to_facts": {
                "to_kind": nv.get("to_kind"),
                "to": nv.get("to"),
                "to_expression": nv.get("to_expression"),
                "to_expression_kind": nv.get("to_expression_kind"),
                "attribute_names": list(nv.get("attribute_names") or []),
            },
            "i03_jsx_position_join": {
                "position_key": key,
                "record_ids": sorted(r["record_id"] for r in p["records"]),
                "anchor_convention": p.get("anchor_convention"),
                "target_kind": rec.get("target_kind"),
                "external_module": rec.get("module"),
                "consumer_component_symbol_key": ck,
                "consumer_component_normalized_key": cs["normalized_key"],
                "consumer_component_source": "ZSB-H07 jsx_references g07_site_record (verbatim in I03)",
            },
            "i03_attribute_sites": attr_sites,
            "i03_to_attribute_site": to_site,
            "dynamic_fact_keys": sorted(dk for dk in e15["dyn"] if e15["dyn"][dk]["nav_key"] == nk),
            "join_status": "joined",
        }

    dynamic_facts = []
    for dk, df in sorted(e15["dyn"].items()):
        nv = e15["navs"][df["nav_key"]]
        key = "%s:%d:%d:%s" % (nv["module"], nv["line"], nv["column"], nv["api"])
        dynamic_facts.append({
            "nav_key": dk,
            "module": df["module"],
            "normalized_module": normalized_module(df["module"]),
            "record": df,
            "site_nav_key": df["nav_key"],
            "site_i03_jsx_position_key": key,
            "what": df.get("what"),
        })

    router_imports = []
    for (module, line, local), im in sorted(e15["imports"].items()):
        router_imports.append({
            "module": module,
            "normalized_module": normalized_module(module),
            "line": line,
            "local": local,
            "record": im,
            "i03_module_key": normalized_module(module),
            "router_export_name": (im.get("resolved_to") or "").split("::", 1)[1]
            if im.get("resolved_identity") is True and isinstance(im.get("resolved_to"), str)
            and im["resolved_to"].startswith("react-router-dom::") else None,
        })

    router_import_statements = []
    for (module, line), st in sorted(e15["stmts"].items()):
        router_import_statements.append({
            "module": module,
            "normalized_module": normalized_module(module),
            "line": line,
            "record": st,
            "i03_module_key": normalized_module(module),
        })

    router_symbol_usage = []
    usage_joined = 0
    usage_unmatched = []
    for u in sorted(e15["usage"], key=lambda x: x["name"]):
        name = u["name"]
        sites_out = []
        for s in sorted(u["sites"], key=lambda x: (x["module"], x["line"], x["column"])):
            joined_key = None
            anchor = None
            cand_a = "%s:%d:%d:%s" % (s["module"], s["line"], s["column"], name)
            pa = positions.get(cand_a)
            if pa is not None and any(
                (r.get("record") or {}).get("file") == s["module"]
                and (r.get("record") or {}).get("line") == s["line"]
                and (r.get("record") or {}).get("column") == s["column"]
                and ((r.get("record") or {}).get("name") or (r.get("record") or {}).get("tag")) == name
                for r in pa.get("records") or []
            ):
                joined_key, anchor = cand_a, "call_callee_or_node_start_column"
            else:
                cand_b = "%s:%d:%d:%s" % (s["module"], s["line"], s["column"] - 1, name)
                pb = positions.get(cand_b)
                if pb is not None and any(
                    r.get("section") == "jsx_references"
                    and ((r.get("record") or {}).get("g07_site_record") or {}).get("file") == s["module"]
                    and ((r.get("record") or {}).get("g07_site_record") or {}).get("line") == s["line"]
                    and ((r.get("record") or {}).get("g07_site_record") or {}).get("column") == s["column"]
                    and ((r.get("record") or {}).get("g07_site_record") or {}).get("tag") == name
                    for r in pb.get("records") or []
                ):
                    joined_key, anchor = cand_b, "jsx_opening_tag_identifier_column"
            entry = {
                "module": s["module"],
                "normalized_module": normalized_module(s["module"]),
                "line": s["line"],
                "column": s["column"],
                "i03_position_key": joined_key,
                "join_anchor": anchor,
                "join_status": "joined" if joined_key else USAGE_UNMATCHED_STATUS,
            }
            sites_out.append(entry)
            if joined_key:
                usage_joined += 1
            else:
                # single census: the full record lives ONLY in its canonical
                # slot (navigation_sites.json router_symbol_usage); the
                # unmatched.json index entry is a closed-shape REFERENCE to
                # that record, never a second copy of the site facts
                usage_unmatched.append({
                    "canonical_artifact": "navigation_sites.json",
                    "canonical_slot": "router_symbol_usage[name=%s].sites" % name,
                    "canonical_site_key": "%s:%d:%d" % (s["module"], s["line"], s["column"]),
                    "join_status": USAGE_UNMATCHED_STATUS,
                })
        router_symbol_usage.append({
            "name": name,
            "site_count": u.get("site_count"),
            "sites": sites_out,
        })

    router_exports = []
    for ex in sorted(e15["exports"], key=lambda x: x["name"]):
        router_exports.append({
            "name": ex["name"],
            "decl_key_resolved": ex.get("decl_key_resolved"),
            "reason": ("react-router-dom package export inventory: module-external by "
                       "definition, no ZSB-I03 web/src module/symbol/position identity "
                       "exists or is expected; producer fact preserved verbatim"),
            "record": ex,
        })

    return {
        "route_tables": route_tables,
        "neighborhoods": neighborhoods,
        "sites": sites,
        "dynamic_facts": dynamic_facts,
        "router_imports": router_imports,
        "router_import_statements": router_import_statements,
        "router_symbol_usage": router_symbol_usage,
        "usage_joined": usage_joined,
        "usage_unmatched": usage_unmatched,
        "router_exports": router_exports,
    }


# ---------------------------------------------------------------------------
# gate 5 — exactly-once census + fact-class preservation
# ---------------------------------------------------------------------------

def run_census_gate(built, e15_doc, e15):
    slots = {
        "ZSB-E15:route_tables": len(built["route_tables"]),
        "ZSB-E15:route_declarations": len(built["neighborhoods"]),
        "ZSB-E15:navigation_link_navlink": len(built["sites"]),
        "ZSB-E15:navigate_calls": len(e15_doc["navigate_calls"]),
        "ZSB-E15:navigate_bindings": len(e15_doc["navigate_bindings"]),
        "ZSB-E15:dynamic_facts": len(built["dynamic_facts"]),
        "ZSB-E15:unresolved_facts": len(e15_doc["unresolved_facts"]),
        "ZSB-E15:other_router_module_imports": len(e15_doc["other_router_module_imports"]),
        "ZSB-E15:router_imports": len(built["router_imports"]),
        "ZSB-E15:router_import_statements": len(built["router_import_statements"]),
        "ZSB-E15:router_symbol_usage_sites": sum(len(u["sites"]) for u in built["router_symbol_usage"]),
        "ZSB-E15:diagnostics": len(e15_doc["diagnostics"]),
        "ZSB-E15:router_exports": len(built["router_exports"]),
    }
    expected = {
        "ZSB-E15:route_tables": len(e15_doc["route_tables"]),
        "ZSB-E15:route_declarations": len(e15_doc["route_declarations"]),
        "ZSB-E15:navigation_link_navlink": len(e15_doc["navigation_link_navlink"]),
        "ZSB-E15:navigate_calls": len(e15_doc["navigate_calls"]),
        "ZSB-E15:navigate_bindings": len(e15_doc["navigate_bindings"]),
        "ZSB-E15:dynamic_facts": len(e15_doc["dynamic_facts"]),
        "ZSB-E15:unresolved_facts": len(e15_doc["unresolved_facts"]),
        "ZSB-E15:other_router_module_imports": len(e15_doc["other_router_module_imports"]),
        "ZSB-E15:router_imports": len(e15_doc["router_imports"]),
        "ZSB-E15:router_import_statements": len(e15_doc["router_import_statements"]),
        "ZSB-E15:router_symbol_usage_sites": sum(len(u["sites"]) for u in e15_doc["router_symbol_usage"]),
        "ZSB-E15:diagnostics": len(e15_doc["diagnostics"]),
        "ZSB-E15:router_exports": len(e15_doc["router_exports"]),
    }
    for k in sorted(set(slots) | set(expected)):
        if slots.get(k, 0) != expected.get(k, 0):
            fail("census mismatch for %r: carried %d, input %d (silent drop / duplicate stop condition)"
                 % (k, slots.get(k, 0), expected.get(k, 0)))

    # fact-class preservation (no collapse of literal/dynamic/missing classes)
    carried_to = {
        "literal": sum(1 for s in built["sites"].values() if s["to_facts"]["to_kind"] == "literal"),
        "dynamic": sum(1 for s in built["sites"].values() if s["to_facts"]["to_kind"] == "dynamic"),
        "missing": sum(1 for s in built["sites"].values() if s["to_facts"]["to_kind"] == "missing"),
    }
    for kind, n in sorted(carried_to.items()):
        if n != e15["computed_counts"].get("navigation_%s" % kind):
            fail("carried to_kind %r count %d != producer %r (dynamic-collapse stop condition)"
                 % (kind, n, e15["computed_counts"].get("navigation_%s" % kind)))
    if len(built["dynamic_facts"]) != len(e15_doc["dynamic_facts"]):
        fail("dynamic facts carried %d != input %d (silent loss of dynamic facts stop condition)"
             % (len(built["dynamic_facts"]), len(e15_doc["dynamic_facts"])))
    for fam in ("navigate_calls", "navigate_bindings", "unresolved_facts", "other_router_module_imports"):
        if len(e15_doc[fam]) != e15["computed_counts"][fam]:
            fail("family %r drifted" % fam)
    carried_path = {
        "literal": sum(1 for n in built["neighborhoods"].values() if n["path_facts"]["path_kind"] == "literal"),
        "none": sum(1 for n in built["neighborhoods"].values() if n["path_facts"]["path_kind"] == "none"),
        "dynamic": sum(1 for n in built["neighborhoods"].values() if n["path_facts"]["path_kind"] == "dynamic"),
    }
    if carried_path["literal"] != e15["computed_counts"]["routes_path_literal"] or \
            carried_path["dynamic"] != e15["computed_counts"]["routes_path_dynamic"]:
        fail("carried path classes disagree with the producer counts (fact-class preservation)")
    total = sum(slots.values())
    return slots, expected, total


# ---------------------------------------------------------------------------
# gate 5b — single emitted representation for router usage sites
# ---------------------------------------------------------------------------

def run_usage_single_census_gate(nav_doc, unmatched_doc, e15_doc):
    """Every E15 router usage site is carried as exactly ONE full record: its
    canonical slot in navigation_sites.json router_symbol_usage. The
    unmatched.json index lists sites without an I03 position ONLY as
    closed-shape references resolving 1:1 to those canonical records — never
    as second copies of the site facts (issue #570 exactly-once requirement).
    Fails closed on any duplicate full record, dangling/duplicate reference,
    dropped input site or reference that points at a joined record."""

    where = "gate 5b usage single census"
    canonical = {}
    for u in nav_doc["router_symbol_usage"]:
        for s in u["sites"]:
            key = (u["name"], s["module"], s["line"], s["column"])
            if key in canonical:
                fail("%s: usage site %r carried as a full record more than once "
                     "(exactly-once stop condition)" % (where, key))
            canonical[key] = s
    input_sites = {(u["name"], s["module"], s["line"], s["column"])
                   for u in e15_doc["router_symbol_usage"] for s in u["sites"]}
    if set(canonical) != input_sites:
        fail("%s: canonical usage-site set != E15 input usage-site set "
             "(dropped %r, extra %r — exactly-once stop condition)"
             % (where, sorted(input_sites - set(canonical)),
                sorted(set(canonical) - input_sites)))

    refs = set()
    for e in unmatched_doc["e15_router_symbol_usage_sites_without_i03_position"]:
        if not isinstance(e, dict) or sorted(e) != sorted(USAGE_REF_FIELDS):
            fail("%s: unmatched usage entry is not a closed-shape reference %r "
                 "(duplicate full-record stop condition)" % (where, e))
        slot = e["canonical_slot"]
        if e["canonical_artifact"] != "navigation_sites.json" or \
                not (isinstance(slot, str) and slot.startswith(USAGE_REF_SLOT_PREFIX)
                     and slot.endswith(USAGE_REF_SLOT_SUFFIX)):
            fail("%s: reference does not point at the canonical navigation slot: %r"
                 % (where, e))
        name = slot[len(USAGE_REF_SLOT_PREFIX):len(slot) - len(USAGE_REF_SLOT_SUFFIX)]
        parts = e["canonical_site_key"].rsplit(":", 2)
        if len(parts) != 3 or not parts[1].isdigit() or not parts[2].isdigit():
            fail("%s: canonical_site_key %r is not '<module>:<line>:<column>'"
                 % (where, e["canonical_site_key"]))
        key = (name, parts[0], int(parts[1]), int(parts[2]))
        if key in refs:
            fail("%s: duplicate reference %r (exactly-once stop condition)" % (where, key))
        refs.add(key)
        site = canonical.get(key)
        if site is None:
            fail("%s: reference %r resolves to no canonical record (dangling "
                 "reference stop condition)" % (where, key))
        if site["join_status"] != e["join_status"] or \
                site["join_status"] != USAGE_UNMATCHED_STATUS:
            fail("%s: reference %r disagrees with the canonical record join_status "
                 "(reference must name a site without an I03 position)" % (where, key))
    unmatched_canonical = {k for k, s in canonical.items() if s["join_status"] != "joined"}
    if refs != unmatched_canonical:
        fail("%s: unmatched references %r != canonical unmatched sites %r "
             "(accounting stop condition)" % (where, sorted(refs),
                                              sorted(unmatched_canonical)))
    return len(refs)


# ---------------------------------------------------------------------------
# fault injection (gate proof only; always fails closed before any output)
# ---------------------------------------------------------------------------

def inject_fault(docs, fault):
    e15 = docs[INPUT_E15]
    if fault == "duplicate-key":
        e15["route_declarations"].append(dict(e15["route_declarations"][0]))
    elif fault == "path-drift":
        victim = e15["navigation_link_navlink"][0]
        victim["module"] = "src2/" + victim["module"].split("/", 1)[1]
        victim["nav_key"] = victim["module"] + ":" + victim["nav_key"].split(":", 1)[1]
    elif fault == "position-disagreement":
        # pick a literal nav site (no dynamic fact referencing it) so the
        # fault reaches the exact-position join gate itself
        victim = next(n for n in e15["navigation_link_navlink"] if n["to_kind"] == "literal")
        victim["column"] += 1
        victim["nav_key"] = "%s:%d:%d" % (victim["module"], victim["line"], victim["column"])
    elif fault == "component-disagreement":
        victim = e15["route_declarations"][0]
        victim["element"]["component_line"] += 1
    elif fault == "dynamic-collapse":
        victim = next(n for n in e15["navigation_link_navlink"] if n["to_kind"] == "dynamic")
        victim["to_kind"] = "literal"
        victim["to"] = victim.pop("to_expression")
        victim["to_expression_kind"] = None
        e15["dynamic_facts"] = [d for d in e15["dynamic_facts"] if d["nav_key"] != victim["nav_key"]]
    elif fault == "accounting":
        e15["meta"]["counts"]["route_declarations"] += 1
    else:
        fail("unknown fault %r" % fault)


# ---------------------------------------------------------------------------
# emit
# ---------------------------------------------------------------------------

IDENTITY_MODEL = {
    "joins": [
        "path normalization: the already-frozen convention only — an E15 web-relative 'src/<...>' module path maps to the I03 repo-relative form 'web/src/<...>' by the exact 'web/' prefix rule; no other path rewriting",
        "route identity: the E15 producer route_key '<module>:<line>:<column>' joined by exact string equality to the I03 position key (the I03 anchor convention for those positions is the producer route_key itself)",
        "route table identity: the E15 (module, line, column, api) joined to the I03 call position key '<module>:<line>:<column>:<api>' where the I03 record's own (file, line, column, name) fields all equal the E15 fields; the I03-embedded g07_joins.e15_route_table.table_key must equal the E15 table_key",
        "navigation identity: the E15 nav_key '<module>:<line>:<column>' (JSX '<' anchor) joined to the I03 JSX position key '<module>:<line>:<column>:<api>' where the I03 record's (file, line, column, tag) fields all equal the E15 (module, line, column, api) fields",
        "router usage site identity: the E15 usage site (module, name, line, column) joined (a) to the I03 key '<module>:<line>:<column>:<name>' when a record there carries the identical (file, line, column, name), or (b) for a JSX opening tag to '<module>:<line>:<column-1>:<name>' when the I03-embedded E13 tag-identifier record (g07_site_record) equals the usage site's (file, line, column, tag) — the I03-declared relation 'the tag identifier sits exactly one column later'; closing-tag references have no counterpart: they are preserved verbatim in their single canonical navigation_sites.json record and unmatched.json carries closed-shape references to it, never duplicate records",
        "component symbol identity: '<component_module>::<component>' must exist as an exact I03 symbol key; the E15 component_line must equal every I03 declaring-section line (component / exports_local / type / hook_definition; re-export sections restate the identity at the re-export site and are never line-compared — frozen I03 rule); the I03 H07 joined_component.symbol_key and the H07/H08 echoed linked_component_key must equal 'web/'+symbol_key",
        "consumer component identity: the I03 JSX record's verbatim g07_site_record (file, consumer_component) -> the exact I03 symbol key '<file>::<consumer_component>'",
        "attribute evidence identity: I03 H09 sites whose verbatim f12_site (file, element_line, element_column, tag) agree with the nav site under the same declared '<'-anchor relation (element_column == nav column + 1); dynamic to-expressions must be byte-equal to the E15 to_expression",
        "module identity: 'web/<web-relative module>' exact I03 module chapter key (router imports / import statements)",
    ],
    "no_fuzzy_matching": ("no fuzzy symbol, basename or nearest-node matching; every join "
                          "is exact-string/exact-field equality; facts without a "
                          "counterpart keep every producer field in exactly one "
                          "canonical slot (router exports: unmatched.json; usage "
                          "sites without an I03 position: navigation_sites.json, "
                          "referenced — never duplicated — from unmatched.json)"),
    "no_url_resolution": ("route paths and Link/NavLink 'to' values are preserved "
                          "verbatim and never matched to each other; no URL is "
                          "resolved and the router is never executed; literal, "
                          "dynamic, missing, nested and unresolved facts are kept "
                          "as separate classes"),
    "no_quality_judgment": ("static navigation evidence only; no route validity, "
                            "reachability, UX, authorization, completeness or "
                            "behavior conclusion is drawn"),
}


def base_meta(docs):
    return {
        "determinism": ("output depends only on the frozen input bytes; no timestamps, "
                        "no host paths, no environment data, no runtime versions; two "
                        "fresh isolated runs are byte-identical"),
        "generator": GENERATOR,
        "identity_model": IDENTITY_MODEL,
        "inputs": [
            {"path": p, "producer_task": t, "sha256": pin,
             "producer_declared_source_base": (
                 docs[p].get("meta", {}).get("source_base_commit"))}
            for p, pin, t in INPUT_PINS
        ],
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "sorting": ("JSON keys sorted; every array stably sorted by its exact key "
                    "string / record id"),
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_role": SOURCE_BASE_ROLE,
        "task_id": TASK_ID,
    }


def emit(out_dir, payloads):
    os.makedirs(out_dir, exist_ok=True)
    for name, payload in payloads.items():
        path = os.path.join(out_dir, name)
        if os.path.exists(path):
            os.remove(path)
        with open(path, "w", encoding="utf-8") as fh:
            json.dump(payload, fh, indent=2, sort_keys=True)
            fh.write("\n")


def main(argv=None):
    ap = argparse.ArgumentParser(description="ZSB-J04 web route and symbol evidence neighborhood")
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE_COMMIT)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--fault", choices=["duplicate-key", "path-drift",
                                        "position-disagreement", "component-disagreement",
                                        "dynamic-collapse", "accounting"],
                    default=None,
                    help="fault injection for the negative gate proof; always exits 1 with no output")
    args = ap.parse_args(argv)

    docs = run_provenance_gate(args)
    if args.fault:
        inject_fault(docs, args.fault)

    earlier_base_info = run_earlier_base_gate(args.repo)

    i03_doc = docs[INPUT_I03]
    e15_doc = docs[INPUT_E15]
    e15 = check_e15(e15_doc)
    i03 = check_i03(i03_doc)
    run_join_gates(e15, i03)

    built = build_outputs(e15, i03, earlier_base_info)
    slots, expected, total = run_census_gate(built, e15_doc, e15)

    routes_meta = dict(base_meta(docs))
    routes_meta["artifact_kind"] = "web-route-symbol-neighborhoods"
    routes_meta["scope_note"] = ("route side: every ZSB-E15 route table and route "
                                 "declaration carried verbatim exactly once, joined to "
                                 "the exact ZSB-I03 position / component symbol / "
                                 "element JSX identities; navigation lookup only")
    routes_doc = {
        "meta": routes_meta,
        "route_tables": built["route_tables"],
        "neighborhoods": built["neighborhoods"],
    }

    nav_meta = dict(base_meta(docs))
    nav_meta["artifact_kind"] = "web-navigation-sites"
    nav_meta["scope_note"] = ("navigation consumer side: every ZSB-E15 navigation "
                              "site, navigate call/binding, dynamic/unresolved fact, "
                              "router import/statement/usage fact carried verbatim "
                              "exactly once, joined to the exact ZSB-I03 position / "
                              "module identities; navigation lookup only")
    nav_meta["earlier_producer_base"] = earlier_base_info
    nav_doc = {
        "meta": nav_meta,
        "sites": built["sites"],
        "dynamic_facts": built["dynamic_facts"],
        "navigate_calls": list(e15_doc["navigate_calls"]),
        "navigate_bindings": list(e15_doc["navigate_bindings"]),
        "unresolved_facts": list(e15_doc["unresolved_facts"]),
        "other_router_module_imports": list(e15_doc["other_router_module_imports"]),
        "diagnostics": list(e15_doc["diagnostics"]),
        "router_imports": built["router_imports"],
        "router_import_statements": built["router_import_statements"],
        "router_symbol_usage": built["router_symbol_usage"],
    }

    unmatched_meta = dict(base_meta(docs))
    unmatched_meta["artifact_kind"] = "web-route-navigation-unmatched"
    unmatched_meta["note"] = ("facts without a ZSB-I03 counterpart preserved verbatim; "
                              "router_exports carry their canonical slot here "
                              "(module-external by definition); router_symbol_usage "
                              "sites without an I03 position keep their single "
                              "canonical record in navigation_sites.json and are "
                              "listed here ONLY as closed-shape references to that "
                              "record, never as duplicate site records (single "
                              "census); no requiredness, correctness or quality "
                              "is inferred")
    unmatched_meta["usage_site_reference_note"] = (
        "router usage sites with no I03 position at the exact recorded "
        "coordinates: the I03 families anchor JSX opening tags ('<' anchor / "
        "tag identifier) and call callees, not closing-tag references; the "
        "producer fact is preserved verbatim exactly once in the canonical "
        "navigation_sites.json record (join_status %r); nothing is guessed "
        "and no second full record is emitted anywhere" % USAGE_UNMATCHED_STATUS)
    unmatched_doc = {
        "meta": unmatched_meta,
        "e15_router_exports_without_web_identity": built["router_exports"],
        "e15_router_symbol_usage_sites_without_i03_position": built["usage_unmatched"],
    }

    usage_ref_count = run_usage_single_census_gate(nav_doc, unmatched_doc, e15_doc)
    if usage_ref_count != len(built["usage_unmatched"]):
        fail("internal: usage reference count %d != unmatched index %d"
             % (usage_ref_count, len(built["usage_unmatched"])))

    summary = {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "bases": {
            "source_base_commit": SOURCE_BASE_COMMIT,
            "mailbox_base_commit": MAILBOX_BASE_COMMIT,
            "earlier_producer_base_recomputed": earlier_base_info,
        },
        "gates": {
            "input_sha256_pins_verified": True,
            "mailbox_commit_pinned": True,
            "earlier_producer_base_ancestor_recomputed": True,
            "earlier_producer_base_diff_docs_only": True,
            "earlier_producer_base_web_subtree_byte_identical": True,
            "structural_integrity_e15": True,
            "structural_integrity_i03_keys_rebuilt": True,
            "e15_producer_count_reconciliation": True,
            "i03_record_census_rebuilt": True,
            "duplicate_exact_key_none": True,
            "exact_position_joins": True,
            "component_symbol_line_agreement": True,
            "h07_echo_field_agreement": True,
            "fact_class_preservation_no_collapse": True,
            "exactly_once_census": True,
            "usage_site_single_census_references": True,
        },
        "inputs": [
            {"path": p, "producer_task": t, "sha256": pin}
            for p, pin, t in INPUT_PINS
        ],
        "join_counts": {
            "route_declarations_joined": len(built["neighborhoods"]),
            "route_tables_joined": len(built["route_tables"]),
            "component_symbols_joined": len({n["component_symbol_join"]["symbol_key"]
                                             for n in built["neighborhoods"].values()}),
            "navigation_sites_joined": len(built["sites"]),
            "navigation_consumer_components_joined": len({s["i03_jsx_position_join"]["consumer_component_symbol_key"]
                                                          for s in built["sites"].values()}),
            "to_attribute_sites_joined": sum(1 for s in built["sites"].values()
                                             if s["i03_to_attribute_site"] is not None),
            "dynamic_facts_carried": len(built["dynamic_facts"]),
            "router_usage_sites_joined": built["usage_joined"],
            "router_usage_sites_without_i03_position": len(built["usage_unmatched"]),
            "router_imports_joined": len(built["router_imports"]),
            "router_import_statements_joined": len(built["router_import_statements"]),
            "router_exports_carried": len(built["router_exports"]),
        },
        "e15_carried_census": dict(sorted(slots.items())),
        "e15_input_census": dict(sorted(expected.items())),
        "e15_records_total": total,
        "e15_producer_counts_recomputed": dict(sorted(e15["computed_counts"].items())),
        "i03_index": {
            "modules": len(i03["modules"]),
            "symbols": len(i03["symbols"]),
            "positions": len(i03["positions"]),
            "record_census_total": i03["census_total"],
        },
        "unmatched_summary": {
            "e15_router_exports_without_web_identity": len(built["router_exports"]),
            "e15_router_symbol_usage_sites_without_i03_position": len(built["usage_unmatched"]),
        },
        "scope_note": ("static navigation evidence join only; no route validity, "
                       "reachability, UX, authorization, completeness or behavior "
                       "judgment; no URL resolution; the router is never executed"),
    }

    emit(args.out_dir, {
        "route_symbol_neighborhoods.json": routes_doc,
        "navigation_sites.json": nav_doc,
        "unmatched.json": unmatched_doc,
        "summary.json": summary,
    })
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-j04: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
