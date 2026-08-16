#!/usr/bin/env python3
"""ZSB-K07 — Web route and navigation repository-path history (issue #584).

Builds ONE disposable offline join of the accepted ZSB-J04 web route /
navigation artifacts with the accepted ZSB-J05 repository path-history
lineage:

  * ZSB-J04  zcode_docs/artifacts/ZSB-J04/route_symbol_neighborhoods.json
             (route tables + route/symbol neighborhoods; module paths in
             the frozen web-relative 'src/<...>' form)
  * ZSB-J04  zcode_docs/artifacts/ZSB-J04/navigation_sites.json
             (Link/NavLink sites, dynamic facts, router import bindings /
             statements, router symbol usage sites, diagnostics — every
             navigation consumer fact, including the empty sections)
  * ZSB-J04  zcode_docs/artifacts/ZSB-J04/unmatched.json
             (react-router-dom export inventory — module-external by
             definition — and the reference-only entries for router usage
             sites without an I03 position)
  * ZSB-J05  zcode_docs/artifacts/ZSB-J05/path_history_lineage.json
             (repository-relative path key universe with the per-producer
             G09/I04/I05 lineage records)

Outputs (written only after every gate passes):

  * route_path_history.json      — every J04 route neighborhood and route
    table whose module paths all join, carried verbatim exactly once,
    joined to the exact J05 repository path history record.
  * navigation_path_history.json — every J04 navigation record (all
    sections, including the empty ones) whose module path joins, carried
    verbatim exactly once, joined to the exact J05 path history record.
  * unmatched.json               — everything not exactly joined: route /
    navigation records whose normalized module path is not a J05
    repository-relative path key (original J04 shape + explicit reason),
    plus the two J04 unmatched families carried VERBATIM with an explicit
    reason — never resolved, collapsed or re-classified.
  * summary.json                 — input pins, join census, exactly-once
    accounting, fact-class preservation, gate results.

Identity model (exact only; NO fuzzy, basename, suffix or nearest-key
matching anywhere; NO URL resolution — route paths and Link/NavLink 'to'
values are never matched to anything and the router is never executed):

  * path normalization = the already-frozen ZSB-J04 convention ONLY: a J04
    web-relative 'src/<...>' module path maps to the repository-relative
    form 'web/src/<...>' by the exact 'web/' prefix rule. No other
    rewriting (the rule is recorded verbatim by ZSB-J04 in
    route_symbol_neighborhoods.json meta.identity_model.joins[0] and is
    re-verified here on every module-path field of every record).
  * route/symbol join  = each record's own 'normalized_module' (and each
    neighborhood's component-symbol 'normalized_component_module') joined
    by exact byte-equal membership in the J05 'paths' key universe. A
    neighborhood is joined only when BOTH its own module and its
    component-symbol module join.
  * navigation join    = each navigation record's own 'normalized_module'
    joined by exact byte-equal membership in the J05 'paths' key universe
    (per usage site inside router_symbol_usage groups).
  * path history attach = a joined record references its J05
    repository-relative path key; the verbatim J05 lineage record is
    carried exactly once per artifact under 'path_history_records'.
  * non-joinables      = the J04 unmatched families stay unmatched here:
    the react-router-dom export inventory is module-external (no web/src
    module path exists or is expected) and the usage-site entries are
    closed-shape references to their single canonical navigation record —
    both carried verbatim with an explicit k07 reason.

Hard gates (any failure exits 1 with NO output written or replaced):

  1. provenance: --repo is a git work tree; --mailbox resolves to the
     pinned commit eb03d87a…; if the checkout sits exactly at the mailbox
     commit the frozen inputs on disk must hash to their pins; inputs are
     extracted from the pinned mailbox blobs (never from a mutable working
     tree) and must hash to the frozen pins.
  2. strict parse of all four inputs: duplicate-object-key detection at
     parse time (any duplicate key in the raw JSON bytes -> stop).
  3. structural integrity + INDEPENDENT KEY REBUILD, per input, from each
     record's own fields:
       J04 route side   — every route_key / table_key rebuilt as
                          '<module>:<line>:<column>', embedded declaration
                          field agreement, nesting inversion (parent /
                          children / depth), route-table membership
                          inversion, normalized_module == 'web/' + module;
       J04 nav side     — every nav_key rebuilt, embedded producer record
                          field agreement, dynamic-fact <-> site reference
                          closure, usage-site global key uniqueness +
                          site_count agreement + same-module import-binding
                          presence, i03_module_key == normalized_module,
                          empty-section exactness;
       J04 unmatched    — export name uniqueness + record agreement,
                          reference-only entries keep the frozen closed
                          shape and resolve 1:1 (name from canonical_slot,
                          position from canonical_site_key) to exactly the
                          usage sites carrying J04's
                          'no_i03_position_at_recorded_coordinates' status;
       J05 lineage      — keys unique and sorted, len(paths) ==
                          counts.union_paths, per-producer presence recount
                          == counts.union_by_producer_view, all declared
                          checks == 'pass'.
  4. normalization agreement: 'web/' + web-relative module ==
     normalized_module on EVERY module-path field (own module, component
     module, i03_module_key echoes); drift -> stop.
  5. exact byte-equal joins: membership in the J05 key universe only; a
     near-miss key (one byte different) must NOT join and must land in
     unmatched.json with an explicit reason (no fuzzy fallback anywhere).
  6. exactly-once census + verbatim carry + fact-class preservation:
     joined + unmatched == input totals per family (no silent drop, no
     duplicate attach — single census: a record appears exactly once,
     either joined or unmatched, never both); every carried record equals
     its J04 input record byte-for-byte (canonical JSON equality after
     removing only the added K07 fields); the J04 literal / dynamic /
     missing / nested / unresolved / reference-only fact classes are
     re-censused from the CARRIED UNION (joined + unmatched + verbatim
     carries) and must equal the input census (no collapse, no
     re-classification); the carried J05 lineage records equal the input
     records verbatim.

Fault injection (gate proof only; always fails closed before any output):
  --fault duplicate-key | key-drift | normalization-drift |
          duplicate-record | dropped-record | near-miss
  ('near-miss' is the non-join proof: the build still succeeds but the
  near-miss path's records MUST land in unmatched.json — gate-test.sh
  asserts exactly that).

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, frozen input list order for list sections, indent 2, trailing
newline. No timestamps, no host paths, no environment data, no runtime
versions. Two fresh isolated runs are byte-identical.

Usage: build.py --repo <repo> [--mailbox <sha>] --out-dir <dir>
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

TASK_ID = "ZSB-K07"
GENERATOR = "zcode_docs/tools/ZSB-K07"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base (issue #584 frozen contract); representative "
    "joined module paths are verified to exist at this base by "
    "source-check.sh, never modified by this task"
)
MAILBOX_BASE_COMMIT = "eb03d87ab816e15115adffad8e271519542c1aab"

INPUT_ROUTE = "zcode_docs/artifacts/ZSB-J04/route_symbol_neighborhoods.json"
INPUT_NAV = "zcode_docs/artifacts/ZSB-J04/navigation_sites.json"
INPUT_UNMATCHED = "zcode_docs/artifacts/ZSB-J04/unmatched.json"
INPUT_J05 = "zcode_docs/artifacts/ZSB-J05/path_history_lineage.json"
INPUT_PINS = [
    (INPUT_ROUTE,
     "514caa8ed7f97e2ff59306cd8b91c95d56639b5baf93370fd023bf0efabc47d7",
     "ZSB-J04"),
    (INPUT_NAV,
     "446cdc014055da32f63635362e317f23f0986866d9a999f958f2a5d625c3ef8f",
     "ZSB-J04"),
    (INPUT_UNMATCHED,
     "fa9db301e68d99f6c41ddad982e8de16b37a0d534fba43c6794be6c4d8723ef9",
     "ZSB-J04"),
    (INPUT_J05,
     "be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a",
     "ZSB-J05"),
]

# The frozen ZSB-J04 path normalization convention (J04 build.py WEB_PREFIX
# / WEB_REL_PREFIX, recorded verbatim in the J04 artifact meta).
WEB_PREFIX = "web/"
WEB_REL_PREFIX = "src/"

NORMALIZATION_RULE = (
    "frozen ZSB-J04 convention: a web-relative 'src/<...>' module path maps "
    "to the repository-relative form 'web/src/<...>' by the exact 'web/' "
    "prefix rule; no other rewriting"
)

# J04's reference-only usage-site unmatched family: closed-shape references
# (never a second full record) to the single canonical navigation_sites.json
# record of a usage site without an I03 position.
USAGE_NO_I03_STATUS = "no_i03_position_at_recorded_coordinates"
USAGE_REF_FIELDS = ("canonical_artifact", "canonical_slot",
                    "canonical_site_key", "join_status")

JOINED = "joined"
NO_J05_PATH = "no_j05_repository_path"

NAV_LIST_SECTIONS = ("diagnostics", "dynamic_facts", "navigate_calls",
                     "navigate_bindings", "other_router_module_imports",
                     "router_import_statements", "router_imports",
                     "unresolved_facts")

NAV_SECTION_LABELS = {
    "sites": ("navigation_sites.json", "sites"),
    "dynamic_facts": ("navigation_sites.json", "dynamic_facts"),
    "navigate_calls": ("navigation_sites.json", "navigate_calls"),
    "navigate_bindings": ("navigation_sites.json", "navigate_bindings"),
    "other_router_module_imports": ("navigation_sites.json",
                                    "other_router_module_imports"),
    "router_import_statements": ("navigation_sites.json",
                                 "router_import_statements"),
    "router_imports": ("navigation_sites.json", "router_imports"),
    "unresolved_facts": ("navigation_sites.json", "unresolved_facts"),
    "diagnostics": ("navigation_sites.json", "diagnostics"),
    "router_symbol_usage_sites": ("navigation_sites.json",
                                  "router_symbol_usage[name=*].sites"),
}

TO_KINDS = ("literal", "dynamic", "missing")
PATH_KINDS = ("literal", "dynamic", "none")

FAULTS = ("duplicate-key", "key-drift", "normalization-drift",
          "duplicate-record", "dropped-record", "near-miss")


class GateError(Exception):
    pass


def fail(msg):
    raise GateError(msg)


def git(repo, *args):
    return subprocess.run(["git", "-C", repo] + list(args),
                          capture_output=True)


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 16), b""):
            h.update(chunk)
    return h.hexdigest()


def load_strict(text, label):
    """json.loads that hard-stops on any duplicate object key (gate 2)."""

    def hook(pairs):
        seen = set()
        for k, _ in pairs:
            if k in seen:
                fail("%s: duplicate object key %r in the raw JSON bytes "
                     "(parse-time duplicate-key stop condition)" % (label, k))
            seen.add(k)
        return dict(pairs)

    return json.loads(text, object_pairs_hook=hook)


def req_str(doc, field, where):
    v = doc.get(field)
    if not isinstance(v, str) or not v:
        fail("%s: field %r is not a non-empty string" % (where, field))
    return v


def req_int(doc, field, where):
    v = doc.get(field)
    if not isinstance(v, int) or isinstance(v, bool):
        fail("%s: field %r is not an integer" % (where, field))
    return v


def req_dict(doc, field, where):
    v = doc.get(field)
    if not isinstance(v, dict):
        fail("%s: section %r is not an object" % (where, field))
    return v


def req_list(doc, field, where):
    v = doc.get(field)
    if not isinstance(v, list):
        fail("%s: section %r is not an array" % (where, field))
    return v


def check_web_relative(module, where):
    if not module.startswith(WEB_REL_PREFIX):
        fail("%s: module %r outside the frozen web-relative '%s' convention"
             % (where, module, WEB_REL_PREFIX))


def check_normalized(module, normalized, where):
    """Gate 4: the frozen 'web/' prefix rule must hold exactly."""
    check_web_relative(module, where)
    if normalized != WEB_PREFIX + module:
        fail("%s: normalized module %r disagrees with the frozen rule "
             "'%s' + %r (normalization drift)" % (where, normalized,
                                                  WEB_PREFIX, module))


def pos_key(module, line, column):
    return "%s:%d:%d" % (module, line, column)


def canonical(obj):
    return json.dumps(obj, sort_keys=True, ensure_ascii=True)


# ---------------------------------------------------------------------------
# gate 1 — provenance (mailbox blob extraction + sha256 pins)
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox, fault):
    """Extract the four pinned inputs from the mailbox commit's blobs."""
    scratch = tempfile.mkdtemp(prefix="zsb-k07-inputs-")
    atexit.register(shutil.rmtree, scratch, True)
    for path, pin, _task in INPUT_PINS:
        blob = "%s:%s" % (mailbox, path)
        proc = git(repo, "cat-file", "blob", blob)
        if proc.returncode != 0:
            fail("cannot read frozen blob %s: %s"
                 % (blob, proc.stderr.decode().strip()))
        out = os.path.join(scratch, path.replace("/", "_"))
        with open(out, "wb") as fh:
            fh.write(proc.stdout)
        got = sha256_file(out)
        if got != pin:
            fail("frozen input %s at mailbox %s hashes to %s, pinned %s "
                 "(input drift)" % (path, mailbox, got, pin))

    if fault == "duplicate-key":
        # inject a duplicate object key into the RAW bytes of one input;
        # the strict parse (gate 2) must refuse it.
        target = os.path.join(scratch, INPUT_NAV.replace("/", "_"))
        with open(target, "r", encoding="utf-8") as fh:
            raw = fh.read()
        anchor = '"router_imports": ['
        if anchor not in raw:
            fail("fault duplicate-key: anchor not found")
        raw = raw.replace(anchor, '"meta": null,\n  ' + anchor, 1)
        with open(target, "w", encoding="utf-8") as fh:
            fh.write(raw)

    docs = {}
    for path, _pin, _task in INPUT_PINS:
        src = os.path.join(scratch, path.replace("/", "_"))
        with open(src, "r", encoding="utf-8") as fh:
            text = fh.read()
        try:
            docs[path] = load_strict(text, path)
        except json.JSONDecodeError as exc:
            fail("%s is not valid JSON: %s" % (path, exc))
    return docs


def run_provenance_gate(args):
    proc = git(args.repo, "rev-parse", "--is-inside-work-tree")
    if proc.returncode != 0:
        fail("--repo %s is not a git work tree" % args.repo)
    resolved = git(args.repo, "rev-parse",
                   args.mailbox).stdout.decode().strip()
    if resolved != MAILBOX_BASE_COMMIT:
        fail("mailbox commit resolved to %s, pinned %s"
             % (resolved, MAILBOX_BASE_COMMIT))

    head_now = git(args.repo, "rev-parse", "HEAD").stdout.decode().strip()
    if head_now == resolved:
        for path, pin, _task in INPUT_PINS:
            wt = os.path.join(args.repo, path)
            if not os.path.isfile(wt):
                fail("working tree at mailbox commit is missing input %s"
                     % path)
            got = sha256_file(wt)
            if got != pin:
                fail("working-tree input %s hashes to %s, pinned %s "
                     "(input drift)" % (path, got, pin))

    return extract_frozen_inputs(args.repo, args.mailbox, args.fault)


# ---------------------------------------------------------------------------
# gate 3 — structural integrity + independent key rebuild (route side)
# ---------------------------------------------------------------------------

def gate_route_side(route_doc, fault):
    if route_doc.get("meta", {}).get("task_id") != "ZSB-J04":
        fail("%s: producer task_id is not ZSB-J04" % INPUT_ROUTE)
    hoods = req_dict(route_doc, "neighborhoods", INPUT_ROUTE)
    tables = req_dict(route_doc, "route_tables", INPUT_ROUTE)

    for name, section in (("neighborhoods", hoods), ("route_tables", tables)):
        if list(section) != sorted(section):
            fail("%s: section %s keys are not sorted" % (INPUT_ROUTE, name))

    if fault == "key-drift":
        k = sorted(hoods)[0]
        hoods[k]["line"] = hoods[k]["line"] + 1  # key not updated

    rebuilt_hood_keys = set()
    child_of = {}
    table_members = {}
    component_modules = {}
    for key, rec in hoods.items():
        where = "%s neighborhoods[%s]" % (INPUT_ROUTE, key)
        module = req_str(rec, "module", where)
        line = req_int(rec, "line", where)
        column = req_int(rec, "column", where)
        if key != pos_key(module, line, column):
            fail("%s: key does not rebuild as '<module>:<line>:<column>' "
                 "from its own fields (key drift)" % where)
        rebuilt_hood_keys.add(pos_key(module, line, column))
        check_normalized(module, req_str(rec, "normalized_module", where),
                         where)
        if req_str(rec, "route_key", where) != key:
            fail("%s: route_key field disagrees with the dict key" % where)

        decl = req_dict(rec, "declaration", where)
        if req_str(decl, "route_key", where) != key:
            fail("%s: declaration.route_key disagrees" % where)
        if (req_str(decl, "module", where), req_int(decl, "line", where),
                req_int(decl, "column", where)) != (module, line, column):
            fail("%s: declaration position disagrees with the record" % where)
        if decl.get("path_kind") not in PATH_KINDS:
            fail("%s: declaration.path_kind %r outside the frozen classes"
                 % (where, decl.get("path_kind")))

        table_key = req_str(rec, "route_table_key", where)
        if req_str(decl, "route_table", where) != table_key:
            fail("%s: declaration.route_table disagrees with "
                 "route_table_key" % where)
        table_members.setdefault(table_key, []).append(key)

        # nesting shape
        nesting = req_dict(rec, "nesting", where)
        parent = nesting.get("parent_route_key")
        depth = nesting.get("depth")
        if not isinstance(depth, int) or isinstance(depth, bool):
            fail("%s: nesting.depth is not an integer" % where)
        if parent is None:
            if depth != 0:
                fail("%s: root route with depth %r" % (where, depth))
        else:
            if not isinstance(parent, str) or parent == key:
                fail("%s: nesting.parent_route_key %r invalid"
                     % (where, parent))
            child_of.setdefault(parent, []).append(key)

        # component symbol module (the 'symbol' half of route/symbol)
        csj = rec.get("component_symbol_join")
        if not isinstance(csj, dict):
            fail("%s: component_symbol_join missing" % where)
        cmod = req_str(csj, "component_module", where)
        check_web_relative(cmod, where + " component_symbol_join")
        check_normalized(cmod, req_str(csj, "normalized_component_module",
                                       where),
                         where + " component_symbol_join")
        component_modules[key] = cmod

    if rebuilt_hood_keys != set(hoods):
        fail("%s: neighborhoods key universe does not rebuild exactly "
             "(drift = stop)" % INPUT_ROUTE)

    for key, rec in hoods.items():
        where = "%s neighborhoods[%s]" % (INPUT_ROUTE, key)
        nesting = rec["nesting"]
        if sorted(nesting.get("child_route_keys") or []) != \
                sorted(child_of.get(key, [])):
            fail("%s: nesting.child_route_keys does not rebuild by parent "
                 "inversion (drift = stop)" % where)
        parent = nesting.get("parent_route_key")
        if parent is not None:
            if parent not in hoods:
                fail("%s: parent route %r not in the neighborhood universe"
                     % (where, parent))
            if nesting["depth"] != hoods[parent]["nesting"]["depth"] + 1:
                fail("%s: nesting.depth disagrees with parent depth + 1"
                     % where)

    rebuilt_table_keys = set()
    for key, rec in tables.items():
        where = "%s route_tables[%s]" % (INPUT_ROUTE, key)
        module = req_str(rec, "module", where)
        line = req_int(rec, "line", where)
        column = req_int(rec, "column", where)
        if key != pos_key(module, line, column):
            fail("%s: key does not rebuild as '<module>:<line>:<column>' "
                 "from its own fields (key drift)" % where)
        rebuilt_table_keys.add(pos_key(module, line, column))
        check_normalized(module, req_str(rec, "normalized_module", where),
                         where)
        if req_str(rec, "table_key", where) != key:
            fail("%s: table_key field disagrees with the dict key" % where)
        if sorted(rec.get("route_keys") or []) != \
                sorted(table_members.get(key, [])):
            fail("%s: route_keys does not rebuild by declaration "
                 "route_table inversion (drift = stop)" % where)

    if rebuilt_table_keys != set(tables):
        fail("%s: route_tables key universe does not rebuild exactly"
             % INPUT_ROUTE)

    for table_key in table_members:
        if table_key not in tables:
            fail("%s: neighborhoods reference table %r outside the table "
                 "universe" % (INPUT_ROUTE, table_key))

    return hoods, tables, component_modules


# ---------------------------------------------------------------------------
# gate 3 — structural integrity + independent key rebuild (navigation side)
# ---------------------------------------------------------------------------

def gate_navigation_side(nav_doc, fault):
    if nav_doc.get("meta", {}).get("task_id") != "ZSB-J04":
        fail("%s: producer task_id is not ZSB-J04" % INPUT_NAV)

    if fault == "normalization-drift":
        key = sorted(nav_doc["sites"])[0]
        nav_doc["sites"][key]["normalized_module"] = \
            "web2/" + nav_doc["sites"][key]["module"]
    if fault == "duplicate-record":
        nav_doc["router_imports"].append(
            json.loads(canonical(nav_doc["router_imports"][0])))
    if fault == "dropped-record":
        nav_doc["dynamic_facts"].pop()

    sites = req_dict(nav_doc, "sites", INPUT_NAV)
    if list(sites) != sorted(sites):
        fail("%s: sites keys are not sorted" % INPUT_NAV)

    dynamic_fact_keys = set()
    for fact in req_list(nav_doc, "dynamic_facts", INPUT_NAV):
        where = "%s dynamic_facts[%s]" % (INPUT_NAV, fact.get("nav_key"))
        module = req_str(fact, "module", where)
        key = req_str(fact, "nav_key", where)
        rec = req_dict(fact, "record", where)
        parts = key.rsplit(":", 2)
        if len(parts) != 3 or parts[0] != module:
            fail("%s: nav_key does not rebuild as '<module>:<line>:"
                 "<column>' of its own module" % where)
        try:
            line = int(parts[1])
            column = int(parts[2])
        except ValueError:
            fail("%s: nav_key line/column parts are not integers" % where)
        if req_int(rec, "line", where) != line:
            fail("%s: embedded producer record line disagrees" % where)
        if key != pos_key(module, line, column):
            fail("%s: nav_key does not rebuild from its own parts" % where)
        check_normalized(module, req_str(fact, "normalized_module", where),
                         where)
        if (req_str(rec, "module", where),
                req_str(rec, "nav_key", where)) != (module, key):
            fail("%s: embedded producer record disagrees" % where)
        if fact.get("site_nav_key") != key:
            fail("%s: site_nav_key disagrees with nav_key" % where)
        api = req_str(rec, "api", where)
        if fact.get("site_i03_jsx_position_key") != "%s:%s" % (key, api):
            fail("%s: site_i03_jsx_position_key does not rebuild" % where)
        dynamic_fact_keys.add(key)

    rebuilt_site_keys = set()
    for key, rec in sites.items():
        where = "%s sites[%s]" % (INPUT_NAV, key)
        module = req_str(rec, "module", where)
        line = req_int(rec, "line", where)
        column = req_int(rec, "column", where)
        if key != pos_key(module, line, column):
            fail("%s: key does not rebuild as '<module>:<line>:<column>' "
                 "from its own fields (key drift)" % where)
        rebuilt_site_keys.add(pos_key(module, line, column))
        check_normalized(module, req_str(rec, "normalized_module", where),
                         where)
        if req_str(rec, "nav_key", where) != key:
            fail("%s: nav_key field disagrees with the dict key" % where)
        inner = req_dict(rec, "record", where)
        if (req_str(inner, "module", where), req_int(inner, "line", where),
                req_int(inner, "column", where),
                req_str(inner, "nav_key", where)) != (module, line, column,
                                                      key):
            fail("%s: embedded producer record disagrees" % where)
        if req_str(inner, "api", where) != req_str(rec, "api", where):
            fail("%s: api disagrees with the embedded record" % where)
        to_facts = req_dict(rec, "to_facts", where)
        if to_facts.get("to_kind") not in TO_KINDS:
            fail("%s: to_facts.to_kind %r outside the frozen classes"
                 % (where, to_facts.get("to_kind")))
        for dfk in rec.get("dynamic_fact_keys") or []:
            if dfk not in dynamic_fact_keys:
                fail("%s: dynamic_fact_keys references %r outside the "
                     "dynamic-fact universe (dropped record)" % (where, dfk))

    if rebuilt_site_keys != set(sites):
        fail("%s: sites key universe does not rebuild exactly" % INPUT_NAV)
    for fact in nav_doc["dynamic_facts"]:
        if fact["site_nav_key"] not in sites:
            fail("%s: dynamic fact %r references a site outside the site "
                 "universe" % (INPUT_NAV, fact["nav_key"]))

    import_bindings = set()
    import_modules_locals = set()
    for rec in req_list(nav_doc, "router_imports", INPUT_NAV):
        where = "%s router_imports[%s:%s:%s]" % (
            INPUT_NAV, rec.get("module"), rec.get("line"), rec.get("local"))
        module = req_str(rec, "module", where)
        line = req_int(rec, "line", where)
        local = req_str(rec, "local", where)
        identity = (module, line, local)
        if identity in import_bindings:
            fail("%s: duplicate router import identity %r (duplicate exact "
                 "key stop condition)" % (where, identity))
        import_bindings.add(identity)
        import_modules_locals.add((module, local))
        check_normalized(module, req_str(rec, "normalized_module", where),
                         where)
        inner = req_dict(rec, "record", where)
        if (req_str(inner, "module", where), req_int(inner, "line", where),
                req_str(inner, "local", where)) != (module, line, local):
            fail("%s: embedded producer record disagrees" % where)
        if req_str(rec, "i03_module_key", where) != rec["normalized_module"]:
            fail("%s: i03_module_key disagrees with normalized_module" % where)

    stmt_identities = set()
    for rec in req_list(nav_doc, "router_import_statements", INPUT_NAV):
        where = "%s router_import_statements[%s:%s]" % (
            INPUT_NAV, rec.get("module"), rec.get("line"))
        module = req_str(rec, "module", where)
        line = req_int(rec, "line", where)
        identity = (module, line)
        if identity in stmt_identities:
            fail("%s: duplicate router import statement identity %r"
                 % (where, identity))
        stmt_identities.add(identity)
        check_normalized(module, req_str(rec, "normalized_module", where),
                         where)
        inner = req_dict(rec, "record", where)
        if (req_str(inner, "module", where),
                req_int(inner, "line", where)) != (module, line):
            fail("%s: embedded producer record disagrees" % where)
        if req_str(rec, "i03_module_key", where) != rec["normalized_module"]:
            fail("%s: i03_module_key disagrees with normalized_module" % where)

    usage_site_keys = {}
    no_i03_site_keys = {}
    group_names = set()
    for group in req_list(nav_doc, "router_symbol_usage", INPUT_NAV):
        name = req_str(group, "name", INPUT_NAV + " router_symbol_usage")
        if name in group_names:
            fail("%s: duplicate router_symbol_usage group name %r"
                 % (INPUT_NAV, name))
        group_names.add(name)
        where_group = "%s router_symbol_usage[%s]" % (INPUT_NAV, name)
        sites_l = req_list(group, "sites", where_group)
        if req_int(group, "site_count", where_group) != len(sites_l):
            fail("%s: site_count disagrees with the site list length "
                 "(dropped record)" % where_group)
        for site in sites_l:
            where = "%s site %s:%s:%s" % (where_group, site.get("module"),
                                          site.get("line"),
                                          site.get("column"))
            module = req_str(site, "module", where)
            line = req_int(site, "line", where)
            column = req_int(site, "column", where)
            check_normalized(module, req_str(site, "normalized_module",
                                             where), where)
            identity = (module, name, line, column)
            if identity in usage_site_keys:
                fail("%s: duplicate router usage site identity %r "
                     "(duplicate exact key stop condition)"
                     % (where, identity))
            usage_site_keys[identity] = site
            if (module, name) not in import_modules_locals:
                fail("%s: usage site has no same-module router import "
                     "binding for %r (dropped record)" % (where, name))
            status = site.get("join_status")
            if status not in ("joined", USAGE_NO_I03_STATUS):
                fail("%s: unexpected J04 usage-site join_status %r"
                     % (where, status))
            if status == USAGE_NO_I03_STATUS:
                no_i03_site_keys[pos_key(module, line, column)] = identity
            pk = site.get("i03_position_key")
            if pk is not None and not pk.startswith(module + ":"):
                fail("%s: i03_position_key %r outside its own module"
                     % (where, pk))

    for section in ("navigate_calls", "navigate_bindings",
                    "other_router_module_imports", "unresolved_facts",
                    "diagnostics"):
        if nav_doc.get(section) != []:
            fail("%s: section %s is not the frozen empty list"
                 % (INPUT_NAV, section))

    return sites, usage_site_keys, no_i03_site_keys


# ---------------------------------------------------------------------------
# gate 3 — structural integrity + independent key rebuild (J04 unmatched)
# ---------------------------------------------------------------------------

def gate_unmatched_side(unmatched_doc, no_i03_site_keys):
    if unmatched_doc.get("meta", {}).get("task_id") != "ZSB-J04":
        fail("%s: producer task_id is not ZSB-J04" % INPUT_UNMATCHED)

    exports = req_list(unmatched_doc,
                       "e15_router_exports_without_web_identity",
                       INPUT_UNMATCHED)
    names = set()
    for entry in exports:
        name = req_str(entry, "name", INPUT_UNMATCHED + " exports")
        if name in names:
            fail("%s: duplicate export name %r" % (INPUT_UNMATCHED, name))
        names.add(name)
        inner = req_dict(entry, "record", INPUT_UNMATCHED + " exports")
        if req_str(inner, "name", INPUT_UNMATCHED) != name:
            fail("%s: export record.name disagrees" % INPUT_UNMATCHED)
        if inner.get("decl_key_resolved") != entry.get("decl_key_resolved"):
            fail("%s: export record.decl_key_resolved disagrees"
                 % INPUT_UNMATCHED)
        if not isinstance(entry.get("reason"), str) or not entry["reason"]:
            fail("%s: export entry has no reason string" % INPUT_UNMATCHED)

    refs = req_list(unmatched_doc,
                    "e15_router_symbol_usage_sites_without_i03_position",
                    INPUT_UNMATCHED)
    ref_keys = set()
    for entry in refs:
        if sorted(entry) != sorted(USAGE_REF_FIELDS):
            fail("%s: reference-only entry is not the frozen closed shape "
                 "%r (re-classification stop)"
                 % (INPUT_UNMATCHED, sorted(USAGE_REF_FIELDS)))
        if entry.get("canonical_artifact") != "navigation_sites.json":
            fail("%s: reference canonical_artifact is not the frozen value"
                 % INPUT_UNMATCHED)
        slot = entry.get("canonical_slot", "")
        if not (slot.startswith("router_symbol_usage[name=")
                and slot.endswith("].sites")):
            fail("%s: reference canonical_slot is not the frozen form: %r"
                 % (INPUT_UNMATCHED, slot))
        key = entry.get("canonical_site_key", "")
        if key in ref_keys:
            fail("%s: duplicate reference key %r" % (INPUT_UNMATCHED, key))
        ref_keys.add(key)
        if entry.get("join_status") != USAGE_NO_I03_STATUS:
            fail("%s: reference join_status is not the frozen value"
                 % INPUT_UNMATCHED)

    if ref_keys != set(no_i03_site_keys):
        fail("%s: the reference-only entries do not resolve 1:1 to exactly "
             "the usage sites carrying the J04 no-I03-position status "
             "(reference set %d, site set %d)"
             % (INPUT_UNMATCHED, len(ref_keys), len(no_i03_site_keys)))
    return exports, refs


# ---------------------------------------------------------------------------
# gate 3 — structural integrity + independent key rebuild (J05 lineage)
# ---------------------------------------------------------------------------

def gate_j05_side(j05_doc, fault):
    if j05_doc.get("meta", {}).get("task_id") != "ZSB-J05":
        fail("%s: producer task_id is not ZSB-J05" % INPUT_J05)
    for name, value in req_dict(j05_doc, "checks", INPUT_J05).items():
        if value != "pass":
            fail("%s: declared check %s is %r (producer gate not passed)"
                 % (INPUT_J05, name, value))

    paths = req_dict(j05_doc, "paths", INPUT_J05)
    if list(paths) != sorted(paths):
        fail("%s: paths keys are not sorted" % INPUT_J05)

    if fault == "near-miss":
        # one byte-level near-miss: 'web/src/App.tsx' -> 'web/src/App.tsz'
        # (same length, last byte changed). The join must refuse it.
        near_miss = {}
        for k, v in paths.items():
            near_miss["web/src/App.tsz" if k == "web/src/App.tsx" else k] = v
        paths = j05_doc["paths"] = near_miss

    counts = req_dict(j05_doc, "counts", INPUT_J05)
    if counts.get("union_paths") != len(paths):
        fail("%s: counts.union_paths %r != rebuilt path key count %d "
             "(dropped/added record)"
             % (INPUT_J05, counts.get("union_paths"), len(paths)))

    presence = {}
    for key, rec in paths.items():
        if key.startswith("/") or "\\" in key or key.startswith("./") \
                or "/./" in key or "/../" in key or "//" in key:
            fail("%s: path key %r is not a plain repository-relative path"
                 % (INPUT_J05, key))
        producers = req_dict(rec, "producers", "%s paths[%s]"
                             % (INPUT_J05, key))
        for producer, block in producers.items():
            if not isinstance(block, dict) or \
                    not isinstance(block.get("present"), bool):
                fail("%s paths[%s]: producer %s block has no boolean "
                     "'present'" % (INPUT_J05, key, producer))
            if block["present"]:
                if sorted(block) == ["present"]:
                    fail("%s paths[%s]: producer %s present without a "
                         "payload" % (INPUT_J05, key, producer))
                presence[producer] = presence.get(producer, 0) + 1
            elif block != {"present": False}:
                fail("%s paths[%s]: producer %s absent block is not the "
                     "frozen minimal shape" % (INPUT_J05, key, producer))

    declared = req_dict(counts, "union_by_producer_view", INPUT_J05)
    if presence != dict(declared):
        fail("%s: per-producer presence recount %r != declared "
             "union_by_producer_view %r" % (INPUT_J05, presence,
                                            dict(declared)))
    return paths


# ---------------------------------------------------------------------------
# gates 4/5 — the exact join, single census, verbatim carry
# ---------------------------------------------------------------------------

def join_block(normalized, paths):
    if normalized in paths:
        return {"join_status": JOINED, "j05_repository_path": normalized,
                "normalized_module": normalized}
    return {
        "join_status": NO_J05_PATH,
        "j05_repository_path": None,
        "normalized_module": normalized,
        "reason": ("normalized module path %r is not a ZSB-J05 "
                   "repository-relative path key; the exact byte-equal join "
                   "is refused and no fuzzy, basename, suffix or near-miss "
                   "fallback is ever applied" % normalized),
    }


def build_route_artifact(hoods, tables, paths):
    joined_paths = {}
    unmatched = []
    attaches = {"total": 0, "joined": 0, "unmatched": 0}
    component = {"total": 0, "joined": 0, "unmatched": 0}
    out_hoods = {}
    out_tables = {}
    carried = []  # (input record, output record) verbatim-check pairs

    for key in sorted(hoods):
        rec = hoods[key]
        own = join_block(rec["normalized_module"], paths)
        comp = join_block(rec["component_symbol_join"]
                          ["normalized_component_module"], paths)
        new = dict(rec)
        new["module_path_history_join"] = own
        new["component_path_history_join"] = comp
        for block in (own, comp):
            attaches["total"] += 1
            if block["join_status"] == JOINED:
                attaches["joined"] += 1
                joined_paths.setdefault(block["j05_repository_path"],
                                        paths[block["j05_repository_path"]])
            else:
                attaches["unmatched"] += 1
        component["total"] += 1
        if comp["join_status"] == JOINED:
            component["joined"] += 1
        else:
            component["unmatched"] += 1
        if own["join_status"] == JOINED and comp["join_status"] == JOINED:
            out_hoods[key] = new
            carried.append((rec, new, ("module_path_history_join",
                                       "component_path_history_join")))
        else:
            unmatched.append({
                "k07_unmatched_reason":
                    "route/symbol record module path%s not joined to a "
                    "ZSB-J05 repository-relative path key (own module: %s; "
                    "component-symbol module: %s)"
                    % ("s" if own["join_status"] != JOINED
                       and comp["join_status"] != JOINED else "",
                       own["join_status"], comp["join_status"]),
                "record": rec,
                "record_key": key,
                "source_artifact": "route_symbol_neighborhoods.json",
                "source_section": "neighborhoods",
            })

    for key in sorted(tables):
        rec = tables[key]
        own = join_block(rec["normalized_module"], paths)
        attaches["total"] += 1
        new = dict(rec)
        new["module_path_history_join"] = own
        if own["join_status"] == JOINED:
            attaches["joined"] += 1
            joined_paths.setdefault(own["j05_repository_path"],
                                    paths[own["j05_repository_path"]])
            out_tables[key] = new
            carried.append((rec, new, ("module_path_history_join",)))
        else:
            attaches["unmatched"] += 1
            unmatched.append({
                "k07_unmatched_reason":
                    "route table module path not joined to a ZSB-J05 "
                    "repository-relative path key (%s)" % own["join_status"],
                "record": rec,
                "record_key": key,
                "source_artifact": "route_symbol_neighborhoods.json",
                "source_section": "route_tables",
            })

    counts = {
        "neighborhoods_total": len(hoods),
        "neighborhoods_joined": len(out_hoods),
        "neighborhoods_unmatched": len(hoods) - len(out_hoods),
        "route_tables_total": len(tables),
        "route_tables_joined": len(out_tables),
        "route_tables_unmatched": len(tables) - len(out_tables),
        "component_module_joins_total": component["total"],
        "component_module_joins_joined": component["joined"],
        "component_module_joins_unmatched": component["unmatched"],
        "module_path_attaches_total": attaches["total"],
        "module_path_attaches_joined": attaches["joined"],
        "module_path_attaches_unmatched": attaches["unmatched"],
        "joined_repository_paths": len(joined_paths),
    }
    return out_hoods, out_tables, joined_paths, unmatched, counts, carried


def build_navigation_artifact(nav_doc, paths):
    joined_paths = {}
    unmatched = []
    attaches = {"total": 0, "joined": 0, "unmatched": 0}
    section_counts = {}
    carried = []

    def join_record(rec, section, record_key=None):
        block = join_block(rec["normalized_module"], paths)
        attaches["total"] += 1
        if block["join_status"] == JOINED:
            attaches["joined"] += 1
            joined_paths.setdefault(block["j05_repository_path"],
                                    paths[block["j05_repository_path"]])
        else:
            attaches["unmatched"] += 1
            artifact, slot = NAV_SECTION_LABELS[section]
            entry = {
                "k07_unmatched_reason":
                    "navigation record module path not joined to a ZSB-J05 "
                    "repository-relative path key (%s)"
                    % block["join_status"],
                "record": rec,
                "source_artifact": artifact,
                "source_section": slot,
            }
            if record_key is not None:
                entry["record_key"] = record_key
            unmatched.append(entry)
        return block

    out = {}
    out["sites"] = {}
    for key in sorted(nav_doc["sites"]):
        rec = nav_doc["sites"][key]
        block = join_record(rec, "sites", key)
        if block["join_status"] == JOINED:
            new = dict(rec)
            new["module_path_history_join"] = block
            out["sites"][key] = new
            carried.append((rec, new, ("module_path_history_join",)))
    section_counts["sites_total"] = len(nav_doc["sites"])
    section_counts["sites_joined"] = len(out["sites"])
    section_counts["sites_unmatched"] = \
        len(nav_doc["sites"]) - len(out["sites"])

    for section in NAV_LIST_SECTIONS:
        dest = []
        for rec in nav_doc[section]:
            block = join_record(rec, section)
            if block["join_status"] == JOINED:
                new = dict(rec)
                new["module_path_history_join"] = block
                dest.append(new)
                carried.append((rec, new, ("module_path_history_join",)))
        out[section] = dest
        section_counts["%s_total" % section] = len(nav_doc[section])
        section_counts["%s_joined" % section] = len(dest)
        section_counts["%s_unmatched" % section] = \
            len(nav_doc[section]) - len(dest)

    out_groups = []
    group_total = groups_all_joined = 0
    sites_total = sites_joined = 0
    for group in nav_doc["router_symbol_usage"]:
        new_sites = []
        all_joined = True
        for site in group["sites"]:
            block = join_record(site, "router_symbol_usage_sites")
            sites_total += 1
            if block["join_status"] == JOINED:
                sites_joined += 1
                new_site = dict(site)
                new_site["module_path_history_join"] = block
                new_sites.append(new_site)
                carried.append((site, new_site,
                                ("module_path_history_join",)))
            else:
                all_joined = False
        new_group = dict(group)
        new_group["sites"] = new_sites
        out_groups.append(new_group)
        group_total += 1
        if all_joined:
            groups_all_joined += 1
    out["router_symbol_usage"] = out_groups
    section_counts["router_symbol_usage_groups_total"] = group_total
    section_counts["router_symbol_usage_groups_all_sites_joined"] = \
        groups_all_joined
    section_counts["router_symbol_usage_sites_total"] = sites_total
    section_counts["router_symbol_usage_sites_joined"] = sites_joined
    section_counts["router_symbol_usage_sites_unmatched"] = \
        sites_total - sites_joined
    section_counts["module_path_attaches_total"] = attaches["total"]
    section_counts["module_path_attaches_joined"] = attaches["joined"]
    section_counts["module_path_attaches_unmatched"] = attaches["unmatched"]
    section_counts["joined_repository_paths"] = len(joined_paths)

    return out, joined_paths, unmatched, section_counts, carried


def census_fact_classes(hood_records, site_records, dynamic_facts,
                        unresolved_facts, diagnostics, usage_groups,
                        exports, refs):
    """Recompute the J04 fact-class census from the records themselves."""
    census = {}
    path_kinds = {}
    for rec in hood_records:
        decl = rec["declaration"]
        path_kinds[decl["path_kind"]] = \
            path_kinds.get(decl["path_kind"], 0) + 1
        census["routes_index"] = census.get("routes_index", 0) + \
            (1 if decl.get("index") else 0)
        census["routes_splat"] = census.get("routes_splat", 0) + \
            (1 if decl.get("path_splat") else 0)
        census["routes_with_params"] = census.get("routes_with_params", 0) \
            + (1 if decl.get("path_params") else 0)
        census["routes_nested"] = census.get("routes_nested", 0) + \
            (1 if rec["nesting"].get("parent_route_key") else 0)
        elem = decl.get("element") or {}
        ek = elem.get("kind")
        key = "route_elements_%s" % (ek if ek is not None else "none")
        census[key] = census.get(key, 0) + 1
    for kind in PATH_KINDS:
        census["routes_path_%s" % kind] = path_kinds.get(kind, 0)
    to_kinds = {}
    for rec in site_records:
        to_kinds[rec["to_facts"]["to_kind"]] = \
            to_kinds.get(rec["to_facts"]["to_kind"], 0) + 1
    for kind in TO_KINDS:
        census["navigation_to_%s" % kind] = to_kinds.get(kind, 0)
    census["dynamic_facts"] = len(dynamic_facts)
    census["unresolved_facts"] = len(unresolved_facts)
    census["diagnostics"] = len(diagnostics)
    status = {}
    for group in usage_groups:
        for site in group["sites"]:
            status[site["join_status"]] = \
                status.get(site["join_status"], 0) + 1
    census["usage_site_join_statuses"] = dict(sorted(status.items()))
    census["reference_only_unmatched_shapes"] = len(refs)
    census["module_external_export_records"] = len(exports)
    return dict(sorted(census.items()))


def inputs_meta():
    return [
        {"path": path, "producer_task": task, "sha256": pin,
         "read_from": "git blob %s:%s" % (MAILBOX_BASE_COMMIT, path),
         "status": "present_hash_verified_strict_parse"}
        for path, pin, task in INPUT_PINS
    ]


META_DETERMINISM = (
    "output depends only on the frozen input bytes; sorted JSON keys, "
    "frozen input list order for list sections, indent 2, trailing newline; "
    "no timestamps, no host paths, no environment data, no runtime "
    "versions; two fresh isolated runs are byte-identical"
)


def base_meta():
    return {
        "determinism": META_DETERMINISM,
        "generator": GENERATOR,
        "input_base_commit": MAILBOX_BASE_COMMIT,
        "inputs": inputs_meta(),
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_role": SOURCE_BASE_ROLE,
        "task_id": TASK_ID,
    }


def emit(out_dir, payloads):
    os.makedirs(out_dir, exist_ok=True)
    for name, payload in payloads:
        path = os.path.join(out_dir, name)
        text = json.dumps(payload, indent=2, sort_keys=True,
                          ensure_ascii=True) + "\n"
        with open(path, "w", encoding="utf-8") as fh:
            fh.write(text)


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE_COMMIT)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--fault", choices=FAULTS)
    args = ap.parse_args(argv)

    try:
        docs = run_provenance_gate(args)
        hoods, tables, component_modules = gate_route_side(
            docs[INPUT_ROUTE], args.fault)
        sites, usage_site_keys, no_i03_site_keys = gate_navigation_side(
            docs[INPUT_NAV], args.fault)
        exports, refs = gate_unmatched_side(docs[INPUT_UNMATCHED],
                                            no_i03_site_keys)
        paths = gate_j05_side(docs[INPUT_J05], args.fault)

        # -- join (gates 4/5) -------------------------------------------------
        route_out_hoods, route_out_tables, path_records_route, \
            route_unmatched, route_counts, carried_route = \
            build_route_artifact(hoods, tables, paths)
        nav_out, path_records_nav, nav_unmatched, nav_counts, carried_nav = \
            build_navigation_artifact(docs[INPUT_NAV], paths)

        # fact-class preservation over the CARRIED UNION (joined + unmatched
        # + verbatim carries): recomputed from the records, compared to the
        # input census recomputed the same way from the input records.
        def union_records(out_dict, unmatched_list, section):
            return list(out_dict.values()) + [
                e["record"] for e in unmatched_list
                if e["source_section"] == section]

        carried_hoods = union_records(route_out_hoods, route_unmatched,
                                      "neighborhoods")

        def union_list(out_list, unmatched_list, slot):
            return list(out_list) + [
                e["record"] for e in unmatched_list
                if e["source_section"] == slot]

        input_census = census_fact_classes(
            list(hoods.values()), list(sites.values()),
            docs[INPUT_NAV]["dynamic_facts"],
            docs[INPUT_NAV]["unresolved_facts"],
            docs[INPUT_NAV]["diagnostics"],
            docs[INPUT_NAV]["router_symbol_usage"], exports, refs)
        # usage sites that did not join are removed from their groups, so
        # the census reassembles the full usage-site view (joined sites in
        # their groups + unmatched site records) — the census is computed
        # over class counts only, so grouping is irrelevant.
        all_usage_sites = []
        for group in nav_out["router_symbol_usage"]:
            all_usage_sites.extend(group["sites"])
        for entry in nav_unmatched:
            if entry["source_section"] == "router_symbol_usage[name=*].sites":
                all_usage_sites.append(entry["record"])
        carried_census = census_fact_classes(
            carried_hoods, union_records(
                nav_out["sites"], nav_unmatched, "sites"),
            union_list(nav_out["dynamic_facts"], nav_unmatched,
                       "dynamic_facts"),
            union_list(nav_out["unresolved_facts"], nav_unmatched,
                       "unresolved_facts"),
            union_list(nav_out["diagnostics"], nav_unmatched, "diagnostics"),
            [{"sites": all_usage_sites}], exports, refs)
        if input_census != carried_census:
            fail("fact-class preservation refused: carried census %r != "
                 "input census %r (collapse or re-classification stop)"
                 % (carried_census, input_census))

        # -- accounting: joined + unmatched == totals per side -----------------
        if route_counts["neighborhoods_joined"] + \
                route_counts["neighborhoods_unmatched"] != len(hoods) or \
                route_counts["route_tables_joined"] + \
                route_counts["route_tables_unmatched"] != len(tables):
            fail("route/symbol accounting is not exact (silent drop)")
        h_unmatched = sum(1 for e in route_unmatched
                          if e["source_section"] == "neighborhoods")
        t_unmatched = sum(1 for e in route_unmatched
                          if e["source_section"] == "route_tables")
        if h_unmatched != route_counts["neighborhoods_unmatched"] or \
                t_unmatched != route_counts["route_tables_unmatched"]:
            fail("route/symbol unmatched accounting is not exact")
        for section in NAV_LIST_SECTIONS + ("sites",):
            total = nav_counts["%s_total" % section]
            joined = nav_counts["%s_joined" % section]
            unmatched = nav_counts["%s_unmatched" % section]
            if joined + unmatched != total:
                fail("navigation accounting for %s is not exact "
                     "(silent drop)" % section)
            listed = sum(1 for e in nav_unmatched
                         if e["source_section"] ==
                         NAV_SECTION_LABELS[section][1])
            if listed != unmatched:
                fail("navigation unmatched accounting for %s is not exact"
                     % section)
        if nav_counts["router_symbol_usage_sites_joined"] + \
                nav_counts["router_symbol_usage_sites_unmatched"] != \
                len(usage_site_keys):
            fail("router usage site accounting is not exact (silent drop)")
        listed_usage = sum(1 for e in nav_unmatched if e["source_section"]
                           == "router_symbol_usage[name=*].sites")
        if listed_usage != nav_counts["router_symbol_usage_sites_unmatched"]:
            fail("router usage site unmatched accounting is not exact")
        if route_counts["module_path_attaches_joined"] + \
                route_counts["module_path_attaches_unmatched"] != \
                route_counts["module_path_attaches_total"]:
            fail("route-side attach accounting is not exact")
        if nav_counts["module_path_attaches_joined"] + \
                nav_counts["module_path_attaches_unmatched"] != \
                nav_counts["module_path_attaches_total"]:
            fail("navigation-side attach accounting is not exact")
        # single census: no record may be both joined and unmatched
        joined_neighborhood_keys = set(route_out_hoods) | set(route_out_tables)
        unmatched_keys = {e["record_key"] for e in route_unmatched
                          if "record_key" in e}
        if joined_neighborhood_keys & unmatched_keys:
            fail("duplicate attach: record joined and unmatched at once")
        joined_site_keys = set(nav_out["sites"])
        unmatched_site_keys = {e["record_key"] for e in nav_unmatched
                               if "record_key" in e}
        if joined_site_keys & unmatched_site_keys:
            fail("duplicate attach: navigation site joined and unmatched "
                 "at once")

        # carried path records must be exactly the joined keys
        for name, records in (("route", path_records_route),
                              ("navigation", path_records_nav)):
            for key in records:
                if key not in paths:
                    fail("%s-side path_history_records carries %r outside "
                         "the J05 key universe" % (name, key))
            if len(records) != len(set(records)):
                fail("%s-side path_history_records carries a duplicate "
                     "path record (duplicate attach)" % name)

        carried_exports = [dict(e, k07_unmatched_reason=(
            "ZSB-J04 unmatched carried verbatim (not resolved, not "
            "collapsed, not re-classified): react-router-dom package "
            "export, module-external by definition — no web/src module "
            "path exists or is expected, so there is no ZSB-J05 "
            "repository-relative path history to join")) for e in exports]
        carried_refs = [dict(e, k07_unmatched_reason=(
            "ZSB-J04 reference-only unmatched carried verbatim (not "
            "resolved, not collapsed, not re-classified): closed-shape "
            "reference to the single canonical navigation_sites.json "
            "record of a router usage site without an I03 position; the "
            "canonical record itself is joined to its repository path "
            "history independently in navigation_path_history.json"))
            for e in refs]

        # -- verbatim carry gate -----------------------------------------------
        for src, dest, added in carried_route + carried_nav:
            if canonical({k: v for k, v in dest.items() if k not in added}) \
                    != canonical(src):
                fail("carried record is not byte-identical to its ZSB-J04 "
                     "input record (verbatim carry stop)")
        for src, dest in zip(exports, carried_exports):
            if {k: v for k, v in dest.items()
                    if k != "k07_unmatched_reason"} != src:
                fail("carried ZSB-J04 unmatched export entry is not "
                     "verbatim")
        for src, dest in zip(refs, carried_refs):
            if {k: v for k, v in dest.items()
                    if k != "k07_unmatched_reason"} != src:
                fail("carried ZSB-J04 reference-only unmatched entry is not "
                     "verbatim (re-classification stop)")
        for key, rec in path_records_route.items():
            if canonical(rec) != canonical(paths[key]):
                fail("carried ZSB-J05 lineage record %r is not verbatim"
                     % key)
        for key, rec in path_records_nav.items():
            if canonical(rec) != canonical(paths[key]):
                fail("carried ZSB-J05 lineage record %r is not verbatim"
                     % key)

        web_src_paths = sorted(k for k in paths
                               if k.startswith(WEB_PREFIX + WEB_REL_PREFIX))
        distinct_joined = sorted(set(path_records_route)
                                 | set(path_records_nav))

        identity_model = {
            "joins": [
                "path normalization: " + NORMALIZATION_RULE,
                "route/symbol join: each ZSB-J04 route neighborhood / route "
                "table record's own module path and each neighborhood's "
                "component-symbol module path join by exact byte-equal "
                "membership in the ZSB-J05 repository-relative path key "
                "universe; a neighborhood is joined only when both its own "
                "module and its component module join",
                "navigation join: each ZSB-J04 navigation record "
                "(Link/NavLink site, dynamic fact, router import binding / "
                "statement, router symbol usage site) joins by exact "
                "byte-equal membership of its own module path; near-miss "
                "keys never join (no fuzzy, basename, suffix or "
                "nearest-key fallback)",
                "unmatched: anything not exactly joined keeps its original "
                "ZSB-J04 shape plus an explicit reason; the two ZSB-J04 "
                "unmatched families (module-external export inventory, "
                "reference-only usage-site entries) are carried verbatim",
            ],
            "non_judgments": (
                "no URL resolution; the router is never executed; no "
                "reachability, validity, UX, authorization or change-risk "
                "judgment; ZSB-J04 literal/dynamic/missing/nested/"
                "unresolved and reference-only shapes are preserved, never "
                "resolved, collapsed or re-classified"),
        }

        route_meta = dict(base_meta())
        route_meta.update({
            "artifact_kind": "web-route-path-history",
            "identity_model": identity_model,
            "scope_note": (
                "static repository-path history navigation only: which "
                "frozen web route/symbol facts live on which repository "
                "paths and what the accepted ZSB-J05 lineage records say "
                "about those paths"),
            "sorting": ("neighborhoods / route_tables / "
                        "path_history_records sorted by key; JSON keys "
                        "sorted; no list sections in this artifact"),
        })
        nav_meta = dict(base_meta())
        nav_meta.update({
            "artifact_kind": "web-navigation-path-history",
            "identity_model": identity_model,
            "scope_note": (
                "static repository-path history navigation only: which "
                "frozen web navigation facts live on which repository "
                "paths and what the accepted ZSB-J05 lineage records say "
                "about those paths; empty producer sections are carried as "
                "empty so nothing is silently dropped"),
            "sorting": ("sites / path_history_records sorted by key; list "
                        "sections carried in the frozen input order; JSON "
                        "keys sorted"),
        })
        unmatched_meta = dict(base_meta())
        unmatched_meta.update({
            "artifact_kind":
                "web-route-navigation-path-history-unmatched",
            "identity_model": identity_model,
            "note": (
                "records keep their original ZSB-J04 shape plus an "
                "explicit k07_unmatched_reason; the two "
                "j04_unmatched_carried families are verbatim carries of "
                "ZSB-J04/unmatched.json and are never resolved, collapsed "
                "or re-classified here"),
            "sorting": ("list sections in the frozen input order; JSON "
                        "keys sorted"),
        })

        route_payload = {
            "meta": route_meta,
            "neighborhoods": route_out_hoods,
            "route_tables": route_out_tables,
            "path_history_records": path_records_route,
        }
        nav_payload = dict(nav_out)
        nav_payload["meta"] = nav_meta
        nav_payload["path_history_records"] = path_records_nav
        unmatched_payload = {
            "meta": unmatched_meta,
            "route_symbol_without_j05_path_history": route_unmatched,
            "navigation_without_j05_path_history": nav_unmatched,
            "j04_unmatched_carried": {
                "e15_router_exports_without_web_identity": carried_exports,
                "e15_router_symbol_usage_sites_without_i03_position":
                    carried_refs,
            },
            "counts": {
                "route_symbol_without_j05_path_history":
                    len(route_unmatched),
                "navigation_without_j05_path_history": len(nav_unmatched),
                "e15_router_exports_without_web_identity": len(exports),
                "e15_router_symbol_usage_sites_without_i03_position":
                    len(refs),
            },
        }
        summary_payload = {
            "bases": {
                "mailbox_base_commit": MAILBOX_BASE_COMMIT,
                "source_base_commit": SOURCE_BASE_COMMIT,
            },
            "generator": GENERATOR,
            "task_id": TASK_ID,
            "inputs": inputs_meta(),
            "input_census": {
                "ZSB-J04:route_neighborhoods": len(hoods),
                "ZSB-J04:route_tables": len(tables),
                "ZSB-J04:component_symbol_joins": len(component_modules),
                "ZSB-J04:navigation_sites": len(sites),
                "ZSB-J04:dynamic_facts":
                    len(docs[INPUT_NAV]["dynamic_facts"]),
                "ZSB-J04:navigate_calls":
                    len(docs[INPUT_NAV]["navigate_calls"]),
                "ZSB-J04:navigate_bindings":
                    len(docs[INPUT_NAV]["navigate_bindings"]),
                "ZSB-J04:other_router_module_imports": len(
                    docs[INPUT_NAV]["other_router_module_imports"]),
                "ZSB-J04:router_import_statements": len(
                    docs[INPUT_NAV]["router_import_statements"]),
                "ZSB-J04:router_imports":
                    len(docs[INPUT_NAV]["router_imports"]),
                "ZSB-J04:router_symbol_usage_groups": len(
                    docs[INPUT_NAV]["router_symbol_usage"]),
                "ZSB-J04:router_symbol_usage_sites": len(usage_site_keys),
                "ZSB-J04:unresolved_facts":
                    len(docs[INPUT_NAV]["unresolved_facts"]),
                "ZSB-J04:diagnostics":
                    len(docs[INPUT_NAV]["diagnostics"]),
                "ZSB-J04:unmatched_router_exports": len(exports),
                "ZSB-J04:unmatched_usage_site_references": len(refs),
                "ZSB-J05:path_keys": len(paths),
            },
            "join_counts": {
                "route_symbol_side": route_counts,
                "navigation_side": nav_counts,
                "j04_unmatched_carried": {
                    "router_exports": len(carried_exports),
                    "usage_site_references": len(carried_refs),
                },
                "j05_path_universe": {
                    "path_keys_total": len(paths),
                    "web_src_path_keys": len(web_src_paths),
                    "distinct_joined_repository_paths": len(distinct_joined),
                    "route_side_joined_paths": len(path_records_route),
                    "navigation_side_joined_paths": len(path_records_nav),
                    "joined_repository_paths": distinct_joined,
                },
            },
            "fact_class_preservation": {
                "input_census": input_census,
                "carried_census": carried_census,
                "agrees": input_census == carried_census,
            },
            "gates": {
                "input_sha256_pins_verified": True,
                "mailbox_commit_pinned": True,
                "duplicate_object_key_none": True,
                "j04_route_side_key_rebuild": True,
                "j04_navigation_side_key_rebuild": True,
                "j04_unmatched_key_rebuild_and_reference_resolution": True,
                "j05_path_universe_rebuilt": True,
                "normalization_rule_agreement": True,
                "exact_byte_equal_path_joins": True,
                "exactly_once_accounting": True,
                "fact_class_preservation": input_census == carried_census,
                "j04_records_carried_verbatim": True,
                "j04_unmatched_carried_verbatim": True,
                "j05_path_records_carried_verbatim": True,
            },
            "scope_note": (
                "navigation only: repository-path history attach for the "
                "frozen web route/navigation facts; no URL resolution, no "
                "router execution, no reachability, UX or change-risk "
                "judgment"),
            "determinism": META_DETERMINISM,
        }

        emit(args.out_dir, [
            ("route_path_history.json", route_payload),
            ("navigation_path_history.json", nav_payload),
            ("unmatched.json", unmatched_payload),
            ("summary.json", summary_payload),
        ])
    except GateError as exc:
        sys.stderr.write("GATE FAIL: %s\n" % exc)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
