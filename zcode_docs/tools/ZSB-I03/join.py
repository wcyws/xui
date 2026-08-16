#!/usr/bin/env python3
"""ZSB-I03 — Web symbol evidence dossier (exact identity navigation join).

Builds ONE disposable offline navigation dossier over the three accepted Web
evidence bundles

  * ZSB-H07  zcode_docs/artifacts/ZSB-H07/web_calls.json
             (Web static-call navigation bundle: declarations, local direct /
             intrinsic / external / dynamic call sites, indirect references,
             JSX references, route elements, modules)
  * ZSB-H08  zcode_docs/artifacts/ZSB-H08/web_async.json
             (Web async/timer navigation bundle: async callables, awaits,
             promise ops, promise type references, timers, hooks crossed)
  * ZSB-H09  zcode_docs/artifacts/ZSB-H09/web_props.json
             (Web props-flow navigation bundle: components, assignment /
             external / intrinsic JSX attribute sites)

anchored to the accepted Web navigation bundle

  * ZSB-G07  zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json
             (module / export / type / component / hook / route identities)

Outputs (written only after every gate passes):

  * web_symbol_dossier.json — the dossier: per-module chapters plus two
    exact-identity indexes (symbols, positions). Every H07/H08/H09 input
    record appears VERBATIM in exactly one canonical slot keyed by the
    producer's own exact identity; cross-bundle navigation is by record-id
    reference only, so nothing is duplicated or dropped.
  * unmatched.json          — unmatched / ambiguous facts preserved
                              explicitly (verbatim records + reasons).
  * summary.json            — input pins, record census, exactly-once proof,
                              anchor statistics, gate results.

Identity model (exact only; NO fuzzy symbol, basename or nearest-node
matching anywhere):

  * module identity   = repo-relative path under web/ (normalized form
                        'web/<web-relative module>'; H07/H08/H09 records are
                        web-relative, G07 module paths already carry the
                        exact 'web/' prefix). Every record carrying both a
                        module and a normalized_module field must satisfy
                        normalized_module == 'web/' + module (hard gate).
  * symbol identity   = the producer's exact key string
                        '<web-relative module>::<name>' (H07 declarations
                        key / caller+callee f10_key / JSX local target_key /
                        joined_component.symbol_key; H08 attachment keys
                        export.canonical_key, hook_definition/component/type
                        .key, hooks_crossed definition.key; H09 component
                        keys and joins.component/consumer.component_key).
                        Normalized variant 'web/<key>' where a producer
                        records one (hard-gated to equality).
  * position identity = the producer's exact position key string
                        '<module>:<line>:<column>' plus the producer-declared
                        suffixed forms ('...:<kind>' / '...:<name>' in H08
                        fact keys). H07 site families and H09 site buckets
                        declare the key in site_key / fact fields; the H07
                        families that carry only (file, line, column) use
                        the identical 'file:line:column' form. Distinct
                        anchor conventions (F10 JSX '<' anchor vs E13
                        tag-identifier anchor vs F12 attribute anchor vs
                        F11 node-start / 'await' keyword anchors) yield
                        DISTINCT keys and are never merged or collapsed.
  * Every join in this dossier is exact-string/exact-position equality.
    Records with no counterpart keep all producer facts and are listed in
    unmatched.json; nothing is guessed, dropped or collapsed.

Hard gates (any failure exits 1 with NO output written or replaced):

  1. provenance: --repo is a git work tree, the pinned mailbox commit
     exists and resolves to the pinned sha; if the checkout sits exactly at
     the mailbox commit the frozen inputs on disk must hash to their pins;
     inputs are then extracted from the pinned mailbox blobs (never from a
     mutable working tree) and must hash to the frozen pins.
  2. structural integrity of each input: declared task/source-base ids,
     required sections, producer-internal count reconciliation, uniqueness
     of the exact key within each record family (duplicate exact key ->
     stop), site-key self-consistency, the H07-declared JSX column relation
     g07_site_record.column == column + 1 on every joined JSX site.
  3. cross-producer identity agreement: for every symbol key shared by two
     producers, declaration-line agreement (H07 vs H09 vs H08 attachments
     vs the G07 DECLARING sections — exports_local / type / component /
     hook_definition; G07 re-export records restate the identity at the
     re-export site and are anchored without a line comparison);
     H08 module-attachment sha256 == G07 module_facts sha256 on the same
     normalized path; H08's echoed G07 route identities and H07's route
     element declarations must equal the G07 route declarations exactly.
  4. exactly-once census: the dossier's canonical slots are re-counted and
     compared against a fresh census of the frozen inputs (silent drop or
     duplicate representation -> stop).

Fault injection (gate proof only; always fails closed):
  --fault duplicate-key           (duplicate one exact key inside one family)
  --fault identity-disagreement   (mutate one cross-producer declaration line)

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, explicit stable sorts for every array, indent 2, trailing newline.
No timestamps, no host paths, no environment data, no runtime versions.
Two fresh runs are byte-identical.

Usage: join.py --repo <repo> [--mailbox <sha>] [--out-dir <dir>]
               [--fault duplicate-key|identity-disagreement]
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

TASK_ID = "ZSB-I03"
GENERATOR = "zcode_docs/tools/ZSB-I03"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-I03 source-checks (issue #554 frozen "
    "contract); equals the source base declared by all four frozen inputs"
)
MAILBOX_BASE_COMMIT = "4c1132bbde7e53c1d1a878986e899f23442e7c33"

INPUT_H07 = "zcode_docs/artifacts/ZSB-H07/web_calls.json"
INPUT_H08 = "zcode_docs/artifacts/ZSB-H08/web_async.json"
INPUT_H09 = "zcode_docs/artifacts/ZSB-H09/web_props.json"
INPUT_G07 = "zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json"
INPUT_PINS = [
    (INPUT_H07, "45130008b3cd1b0c727b5b918a307d002a6b01e0c9601d4fab5d90c8d75717c9", "ZSB-H07"),
    (INPUT_H08, "35f2a6b3e5721d0293c40ac8a9163799df7d082970a9e375d923e9f9ced6c31e", "ZSB-H08"),
    (INPUT_H09, "2ae56e7de52b0e30c730b63bda42226ba24202355e1b90991abd3ba449bb3535", "ZSB-H09"),
    (INPUT_G07, "9eb3971d6d74797b92987c22c6a9a97db47116868dbc102d9699f0798499dde1", "ZSB-G07"),
]

WEB_PREFIX = "web/"

H07_SITE_FAMILIES = [
    "local_direct_calls",
    "intrinsic_calls",
    "external_calls",
    "dynamic_calls",
    "indirect_references",
    "jsx_references",
]
H08_FACT_FAMILIES = [
    "async_callables",
    "awaits",
    "promise_ops",
    "promise_type_references",
    "timers",
]
H09_SITE_SECTIONS = [
    "assignment_sites",
    "external_sites",
    "intrinsic_sites",
]
# G07 sections that DECLARE a symbol (carry its declaration line).
G07_DECLARING_SECTIONS = ("exports_local", "type", "component", "hook_definition")
# attachment kind -> key field inside ZSB-H08 attachments
H08_ATTACHMENT_KEY_FIELD = {
    "export": "canonical_key",
    "hook_definition": "key",
    "component": "key",
    "type": "key",
}
# anchor conventions, recorded per position family (documentation strings
# copied from the producers' own declared models)
ANCHOR_CONVENTIONS = {
    "ZSB-H07:declarations": "F10 declaration node start (1-based line/column)",
    "ZSB-H07:local_direct_calls": "F10 callee expression start (property calls anchor the receiver start)",
    "ZSB-H07:intrinsic_calls": "F10 callee expression start (property calls anchor the receiver start)",
    "ZSB-H07:external_calls": "F10 callee expression start (property calls anchor the receiver start)",
    "ZSB-H07:dynamic_calls": "F10 callee expression start",
    "ZSB-H07:indirect_references": "F10 reference node start",
    "ZSB-H07:jsx_references": "F10 JSX opening '<' anchor (G07/E13 tag identifier sits exactly one column later)",
    "ZSB-H07:route_elements": "ZSB-E15 route declaration object start (producer route_key)",
    "ZSB-H07:modules": "module-scope record (no position)",
    "ZSB-H08:facts": "F11 fact node start (declaration node for callables, 'await' keyword for awaits, callee identifier for timers, 'new' keyword for promise new-ops, type node for promise type references)",
    "ZSB-H08:hooks_crossed_by_async_facts": "hook definition symbol (no position)",
    "ZSB-H08:modules_with_async_facts": "module-scope record (no position)",
    "ZSB-H08:routes.g07_route_identities": "ZSB-E15 route declaration object start (echoed G07 identity)",
    "ZSB-H09:components": "component declaration (canonical position from F12/G07 join)",
    "ZSB-H09:assignment_sites": "F12 JSX attribute site start (attribute name)",
    "ZSB-H09:external_sites": "F12 JSX attribute site start (attribute name)",
    "ZSB-H09:intrinsic_sites": "F12 JSX attribute site start (attribute name)",
}

# position key forms (recorded per producer section)
KEY_FORMS = {
    ("ZSB-H07", "local_direct_calls"): "module:line:column:name",
    ("ZSB-H07", "intrinsic_calls"): "module:line:column:name",
    ("ZSB-H07", "external_calls"): "module:line:column:name",
    ("ZSB-H07", "dynamic_calls"): "module:line:column:name",
    ("ZSB-H07", "indirect_references"): "module:line:column:name",
    ("ZSB-H07", "jsx_references"): "module:line:column:name",
    ("ZSB-H07", "route_elements"): "module:line:column",
    ("ZSB-H08", "facts"): "module:line:column[:kind] (producer fact key)",
    ("ZSB-H08", "routes.g07_route_identities"): "module:line:column",
    ("ZSB-H09", "assignment_sites"): "module:line:column",
    ("ZSB-H09", "external_sites"): "module:line:column",
    ("ZSB-H09", "intrinsic_sites"): "module:line:column",
}


def h07_site_name(family, r):
    """The producer's call-site identity name component per family."""
    if family == "jsx_references":
        return req_str(r, "tag", "jsx_reference")
    if family == "dynamic_calls":
        return req_str(r, "callee_text", "dynamic_call")
    if family == "local_direct_calls":
        callee = req_dict(r, "callee", "local_direct_call")
        return req_str(callee, "f10_key", "local_direct_call.callee").split("::")[-1]
    return req_str(r, "name", family)


def h07_site_key(family, r):
    """H07 declared call-site identity: (module, name, line, column)."""
    return "%s:%s" % (pos_key(r["file"], r["line"], r["column"]), h07_site_name(family, r))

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


def git(repo, *args, ok_fail=False):
    proc = subprocess.run(
        ["git", "-C", repo, *args], capture_output=True, text=True
    )
    if proc.returncode != 0 and not ok_fail:
        fail("git %s failed in %s: %s" % (" ".join(args[:1]), repo, proc.stderr.strip()))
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


def check_normalized(module, normalized, where):
    if normalized != WEB_PREFIX + module:
        fail("%s: normalized %r != 'web/' + %r (producer identity disagreement)" % (where, normalized, module))


def add_unique(mapping, key, value, where):
    if key in mapping:
        fail("%s: duplicate exact key %r (duplicate exact key stop condition)" % (where, key))
    mapping[key] = value


def pos_key(module, line, column):
    return "%s:%d:%d" % (module, line, column)


# ---------------------------------------------------------------------------
# provenance gate
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    """Extract the four pinned inputs from the mailbox commit's blobs."""
    scratch = tempfile.mkdtemp(prefix="zsb-i03-inputs-")
    atexit.register(shutil.rmtree, scratch, True)
    for path, pin, _task in INPUT_PINS:
        blob = "%s:%s" % (mailbox, path)
        proc = subprocess.run(
            ["git", "-C", repo, "cat-file", "blob", blob],
            capture_output=True,
        )
        if proc.returncode != 0:
            fail("cannot read frozen blob %s: %s" % (blob, proc.stderr.decode().strip()))
        out = os.path.join(scratch, path.replace("/", "_"))
        with open(out, "wb") as fh:
            fh.write(proc.stdout)
        got = sha256_file(out)
        if got != pin:
            fail("frozen input %s at mailbox %s hashes to %s, pinned %s (input drift)" % (path, mailbox, got, pin))
    return scratch


def run_provenance_gate(args):
    git(args.repo, "rev-parse", "--is-inside-work-tree")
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
                fail("working-tree input %s hashes to %s, pinned %s" % (path, got, pin))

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
# structural integrity checks (per input)
# ---------------------------------------------------------------------------

def check_h07(doc):
    where = INPUT_H07
    meta = req_dict(doc, "meta", where)
    if meta.get("task_id") != "ZSB-H07":
        fail("%s: meta.task_id is %r" % (where, meta.get("task_id")))
    if meta.get("source_base_commit") != SOURCE_BASE_COMMIT:
        fail("%s: meta.source_base_commit %r != frozen %r (producer identity disagreement)"
             % (where, meta.get("source_base_commit"), SOURCE_BASE_COMMIT))

    declarations = req_list(doc, "declarations", where)
    modules = req_list(doc, "modules", where)
    decl_by_key = {}
    for d in declarations:
        w = "%s declarations[%r]" % (where, d.get("key"))
        key = req_str(d, "key", w)
        add_unique(decl_by_key, key, d, where + ": declarations")
        module = req_str(d, "file", w)
        req_int(d, "line", w)
        req_int(d, "column", w)
        req_str(d, "name", w)
        if not module.startswith("src/"):
            fail("%s: declaration module %r outside the web-relative src/ convention" % (w, module))
        # F10 anonymous-symbol convention: name 'anonymous' carries a '#N'
        # position disambiguator inside the key (producer-exact, never fuzzy)
        if key != "%s::%s" % (module, d["name"]):
            suffix = key[len("%s::%s" % (module, d["name"])):]
            if d["name"] != "anonymous" or not (
                suffix.startswith("#") and suffix[1:].isdigit()
            ):
                fail("%s: key %r != '<module>::<name>' of its own fields (producer identity disagreement)" % (w, key))
        g07 = d.get("g07")
        if not isinstance(g07, dict) or g07.get("join_status") not in (
            "g07_symbol_identity", "g07_module_identity", "g07_module_only_no_symbol_record"
        ):
            fail("%s: unexpected g07.join_status %r" % (w, (g07 or {}).get("join_status")))

    site_index = {}  # family -> set(keys)
    for family in H07_SITE_FAMILIES:
        records = req_list(doc, family, where)
        seen = set()
        for r in records:
            w = "%s %s[%s]" % (where, family, r.get("name") or r.get("tag") or "?")
            module = req_str(r, "file", w)
            line = req_int(r, "line", w)
            column = req_int(r, "column", w)
            k = h07_site_key(family, r)
            if k in seen:
                fail("%s: duplicate exact call-site key %r (duplicate exact key stop condition)" % (w, k))
            seen.add(k)
            if not module.startswith("src/"):
                fail("%s: module %r outside the web-relative src/ convention" % (w, module))
            if "normalized_module" in r:
                check_normalized(module, r["normalized_module"], w)
            if family == "jsx_references":
                gsr = r.get("g07_site_record")
                if isinstance(gsr, dict):
                    if gsr.get("line") != line or gsr.get("column") != column + 1:
                        fail("%s: joined JSX site violates the declared column relation "
                             "(G07 col must equal F10 col + 1)" % w)
                    if gsr.get("file") != module or gsr.get("tag") != r.get("tag"):
                        fail("%s: joined JSX site disagrees on file/tag" % w)
        site_index[family] = seen

    routes = req_list(doc, "route_elements", where)
    seen_routes = set()
    for r in routes:
        rd = req_dict(r, "route_declaration", where + " route_elements")
        rk = req_str(rd, "route_key", where + " route_elements.route_declaration")
        if rk in seen_routes:
            fail("%s: duplicate exact route key %r" % (where, rk))
        seen_routes.add(rk)
        if rk != pos_key(req_str(rd, "module", where + " route_declaration"), req_int(rd, "line", where + " route_declaration"), req_int(rd, "column", where + " route_declaration")):
            fail("%s: route key %r != '<module>:<line>:<column>' of its own fields" % (where, rk))
        jc = req_dict(r, "joined_component", where + " route_elements")
        sk = req_str(jc, "symbol_key", where + " route_elements.joined_component")
        if sk not in decl_by_key:
            fail("%s: joined component %r has no F10 declaration record" % (where, sk))
        if req_str(jc, "zsb_e15_linked_component_key", where + " joined_component") != WEB_PREFIX + sk:
            fail("%s: linked component key is not 'web/' + symbol key for %r" % (where, sk))

    mod_by_norm = {}
    for m in modules:
        w = "%s modules[%r]" % (where, m.get("module"))
        module = req_str(m, "module", w)
        norm = req_str(m, "normalized_module", w)
        check_normalized(module, norm, w)
        dk = req_str(m, "f10_module_declaration_key", w)
        if dk != "%s::<module>" % module:
            fail("%s: f10_module_declaration_key %r != '<module>::<module>'" % (w, dk))
        add_unique(mod_by_norm, norm, m, where + ": modules")
    return decl_by_key, site_index, mod_by_norm, seen_routes


def check_h08(doc):
    where = INPUT_H08
    meta = req_dict(doc, "meta", where)
    if meta.get("task_id") != "ZSB-H08":
        fail("%s: meta.task_id is %r" % (where, meta.get("task_id")))
    if meta.get("source_base_commit") != SOURCE_BASE_COMMIT:
        fail("%s: meta.source_base_commit %r != frozen %r (producer identity disagreement)"
             % (where, meta.get("source_base_commit"), SOURCE_BASE_COMMIT))

    facts = req_dict(doc, "facts", where)
    all_keys = set()
    family_keys = {}
    for family in H08_FACT_FAMILIES:
        records = req_list(facts, family, where + " facts")
        seen = set()
        for r in records:
            fact = req_dict(r, "fact", "%s facts.%s" % (where, family))
            w = "%s facts.%s[%r]" % (where, family, fact.get("key"))
            key = req_str(fact, "key", w)
            if key in seen or key in all_keys:
                fail("%s: duplicate exact fact key %r (duplicate exact key stop condition)" % (w, key))
            seen.add(key)
            module = req_str(fact, "module", w)
            if not module.startswith("src/"):
                fail("%s: module %r outside the web-relative src/ convention" % (w, module))
            line = req_int(fact, "line", w)
            column = req_int(fact, "column", w)
            if not (key == pos_key(module, line, column)
                    or key.startswith(pos_key(module, line, column) + ":")):
                fail("%s: fact key %r does not embed its own (module, line, column)" % (w, key))
            norm = req_str(r, "normalized_module", w)
            check_normalized(module, norm, w)
            att = req_dict(r, "attachments", w)
            ma = req_dict(att, "module", w + " attachments.module")
            if req_str(ma, "normalized_module", w) != norm:
                fail("%s: module attachment normalized_module disagrees with the fact" % w)
            for sl in att.get("same_line_facts") or []:
                if not isinstance(sl, str):
                    fail("%s: non-string same_line_facts entry" % w)
        family_keys[family] = seen
        all_keys |= seen

    counts = req_dict(doc, "counts", where)
    cin = req_dict(counts, "f11_fact_records_input", where)
    cat = req_dict(counts, "f11_fact_records_attached", where)
    for family in H08_FACT_FAMILIES:
        n = len(facts[family])
        if cin.get(family) != n or cat.get(family) != n:
            fail("%s: counts disagree for family %r: input=%r attached=%r actual=%d"
                 % (where, family, cin.get(family), cat.get(family), n))

    for family in H08_FACT_FAMILIES:
        for r in facts[family]:
            for sl in r["attachments"].get("same_line_facts") or []:
                if sl not in all_keys:
                    fail("%s: same_line_facts entry %r resolves to no fact key" % (where, sl))

    hooks_crossed = req_list(doc, "hooks_crossed_by_async_facts", where)
    seen_hc = set()
    for hc in hooks_crossed:
        definition = req_dict(hc, "definition", where + " hooks_crossed")
        dk = req_str(definition, "key", where + " hooks_crossed.definition")
        if dk in seen_hc:
            fail("%s: duplicate hook-definition key %r in hooks_crossed_by_async_facts" % (where, dk))
        seen_hc.add(dk)
        for ak in req_list(hc, "async_callable_keys", where + " hooks_crossed"):
            if ak not in all_keys:
                fail("%s: hooks_crossed async_callable_key %r resolves to no fact key" % (where, ak))

    maf = req_list(doc, "modules_with_async_facts", where)
    seen_paths = set()
    for mm in maf:
        mf = req_dict(mm, "module_facts", where + " modules_with_async_facts")
        path = req_str(mf, "path", where + " modules_with_async_facts.module_facts")
        if not path.startswith(WEB_PREFIX):
            fail("%s: module_facts path %r is not repo-relative under web/" % (where, path))
        if path in seen_paths:
            fail("%s: duplicate module path %r in modules_with_async_facts" % (where, path))
        seen_paths.add(path)

    routes = req_dict(doc, "routes", where)
    attached = req_list(routes, "async_fact_keys_attached", where + " routes")
    for ak in attached:
        if ak not in all_keys:
            fail("%s: routes.async_fact_keys_attached entry %r resolves to no fact key" % (where, ak))
    return family_keys, seen_hc, seen_paths


def check_h09(doc):
    where = INPUT_H09
    if doc.get("task_id") != "ZSB-H09":
        fail("%s: task_id is %r" % (where, doc.get("task_id")))
    if doc.get("source_base_commit") != SOURCE_BASE_COMMIT:
        fail("%s: source_base_commit %r != frozen %r (producer identity disagreement)"
             % (where, doc.get("source_base_commit"), SOURCE_BASE_COMMIT))

    components = req_dict(doc, "components", where)
    for key, c in components.items():
        w = "%s components[%r]" % (where, key)
        canonical = req_dict(c, "canonical", w)
        module = req_str(canonical, "module", w + " canonical")
        name = req_str(canonical, "name", w + " canonical")
        if key != "%s::%s" % (module, name):
            fail("%s: component key %r != '<module>::<name>' of its own canonical fields" % (w, key))
        pos = req_dict(canonical, "position", w + " canonical.position")
        req_int(pos, "line", w + " canonical.position")
        req_int(pos, "column", w + " canonical.position")
        check_normalized(module, req_str(canonical, "normalized_module", w), w)
        if req_str(canonical, "normalized_key", w) != WEB_PREFIX + key:
            fail("%s: canonical.normalized_key is not 'web/' + component key" % w)

    bucket_counts = {"local": 0, "external": 0, "intrinsic": 0}
    join_component_keys = set()
    for section in H09_SITE_SECTIONS:
        sites = req_dict(doc, section, where)
        for key, site in sites.items():
            w = "%s %s[%r]" % (where, section, key)
            f12 = req_dict(site, "f12_site", w)
            module = req_str(f12, "file", w + " f12_site")
            line = req_int(f12, "line", w + " f12_site")
            column = req_int(f12, "column", w + " f12_site")
            if key != pos_key(module, line, column):
                fail("%s: site key %r != '<file>:<line>:<column>' of its own f12_site" % (w, key))
            if "site_key" in site and site["site_key"] != key:
                fail("%s: site_key field %r != dict key %r" % (w, site["site_key"], key))
            bucket = req_str(site, "bucket", w)
            if bucket not in bucket_counts:
                fail("%s: unknown bucket %r" % (w, bucket))
            bucket_counts[bucket] += 1
            joins = req_dict(site, "joins", w)
            element = req_dict(joins, "element", w + " joins.element")
            ek = req_str(element, "element_key", w + " joins.element")
            el = req_int(f12, "element_line", w + " f12_site.element_line")
            ec = req_int(f12, "element_column", w + " f12_site.element_column")
            if ek != pos_key(module, el, ec):
                fail("%s: element_key %r != '<file>:<element_line>:<element_column>'" % (w, ek))
            for jk in ("component", "consumer"):
                j = joins.get(jk)
                if isinstance(j, dict) and "component_key" in j:
                    join_component_keys.add(j["component_key"])

    counts = req_dict(doc, "counts", where)
    byb = req_dict(counts, "assignment_sites_by_bucket", where)
    joined_total = 0
    for section in H09_SITE_SECTIONS:
        joined_total += len(doc[section])
    for bucket, n in bucket_counts.items():
        # assignment_sites are the local bucket; external/intrinsic buckets map
        # to their own sections
        section_for = {"local": "assignment_sites", "external": "external_sites", "intrinsic": "intrinsic_sites"}[bucket]
        actual = len(doc[section_for])
        if byb.get(bucket) != actual:
            fail("%s: counts.assignment_sites_by_bucket[%r]=%r != actual %d" % (where, bucket, byb.get(bucket), actual))
        if n != actual:
            fail("%s: recomputed bucket count mismatch for %r" % (where, bucket))
    if counts.get("assignment_sites_joined") != joined_total:
        fail("%s: counts.assignment_sites_joined != total site records" % where)
    if counts.get("components_joined") != len(components):
        fail("%s: counts.components_joined != component records" % where)
    ia = req_dict(counts, "identity_agreements", where)
    idg = req_dict(counts, "identity_disagreements", where)
    for k, v in ia.items():
        if not is_int(v) or v < 0:
            fail("%s: producer-declared identity_agreement %r is %r" % (where, k, v))
    for k, v in idg.items():
        if v != 0:
            fail("%s: producer-declared identity_disagreement %r is %r" % (where, k, v))
    for jk in sorted(join_component_keys):
        if jk not in components:
            fail("%s: join component_key %r has no component record" % (where, jk))
    return set(components)


def check_g07(doc):
    where = INPUT_G07
    meta = req_dict(doc, "meta", where)
    if meta.get("declared_source_base_commit") != SOURCE_BASE_COMMIT:
        fail("%s: meta.declared_source_base_commit %r != frozen %r (producer identity disagreement)"
             % (where, meta.get("declared_source_base_commit"), SOURCE_BASE_COMMIT))
    modules = req_list(doc, "modules", where)

    gsym = {}          # exact symbol key -> {section: record}
    module_by_norm = {}
    route_by_key = {}
    for m in modules:
        path = req_str(m, "path", where + " modules")
        if not path.startswith(WEB_PREFIX):
            fail("%s: module path %r is not repo-relative under web/" % (where, path))
        add_unique(module_by_norm, path, m, where + ": modules")
        sections = {
            "exports_local": (req_dict(m, "exports", where)["local"], "canonical_key"),
            "exports_reexport": (req_dict(m, "exports", where)["reexports"], "canonical_key"),
            "type": (req_list(m, "types", where), "key"),
            "component": (req_list(m, "components", where), "component_key"),
            "hook_definition": (req_dict(m, "hooks", where)["definitions"], "key"),
        }
        for section, (records, keyfield) in sections.items():
            for r in records:
                key = req_str(r, keyfield, "%s modules[%r] %s" % (where, path, section))
                entry = gsym.setdefault(key, {})
                if section in entry:
                    fail("%s: duplicate exact symbol key %r in section %s of %s"
                         % (where, key, section, path))
                entry[section] = r
        for rd in req_list(req_dict(m, "router", where), "route_declarations", where + " router"):
            rk = req_str(rd, "route_key", where + " router.route_declarations")
            module = req_str(rd, "module", where + " router.route_declarations")
            if rk != pos_key(module, req_int(rd, "line", where + " router"), req_int(rd, "column", where + " router")):
                fail("%s: route key %r != '<module>:<line>:<column>' of its own fields" % (where, rk))
            add_unique(route_by_key, rk, rd, where + ": router.route_declarations")
            lck = req_str(rd, "linked_component_key", where + " router.route_declarations")
            if not lck.startswith(WEB_PREFIX):
                fail("%s: linked_component_key %r lacks the 'web/' prefix" % (where, lck))
    return gsym, module_by_norm, route_by_key


# ---------------------------------------------------------------------------
# dossier build
# ---------------------------------------------------------------------------

def record_id(producer, section, key):
    return "%s:%s:%s" % (producer, section, key)


class Dossier:
    def __init__(self):
        self.modules = {}    # normalized path -> chapter
        self.symbols = {}    # exact symbol key -> chapter
        self.positions = {}  # exact position key -> chapter
        self.census = {}     # "producer:section" -> count
        self.record_ids = set()

    def count(self, producer, section):
        self.census["%s:%s" % (producer, section)] = self.census.get("%s:%s" % (producer, section), 0) + 1

    def module_chapter(self, normalized, web_relative):
        if normalized not in self.modules:
            self.modules[normalized] = {
                "normalized_module": normalized,
                "web_relative_module": web_relative,
                "g07_anchor": None,
                "records": [],
                "symbol_keys": [],
                "position_keys": [],
            }
        return self.modules[normalized]

    def symbol_chapter(self, key):
        if key not in self.symbols:
            module, _, name = key.rpartition("::")
            if not module or "::" not in key:
                fail("symbol key %r is not '<module>::<name>'" % key)
            self.symbols[key] = {
                "symbol_key": key,
                "module": module,
                "name": name,
                "normalized_key": WEB_PREFIX + key,
                "g07_anchor": None,
                "records": [],
                "site_record_refs": [],
            }
        return self.symbols[key]

    def position_chapter(self, key, module, producer, section):
        if key not in self.positions:
            self.positions[key] = {
                "position_key": key,
                "module": module,
                "key_form": KEY_FORMS.get((producer, section), "module:line:column"),
                "anchor_convention": ANCHOR_CONVENTIONS.get("%s:%s" % (producer, section)),
                "records": [],
            }
        return self.positions[key]

    def place_module_record(self, normalized, web_relative, producer, section, record):
        rid = record_id(producer, section, normalized)
        if rid in self.record_ids:
            fail("duplicate record id %r (duplicate exact key stop condition)" % rid)
        self.record_ids.add(rid)
        ch = self.module_chapter(normalized, web_relative)
        ch["records"].append({"record_id": rid, "producer": producer, "section": section, "record": record})
        self.count(producer, section)

    def place_symbol_record(self, key, producer, section, record):
        rid = record_id(producer, section, key)
        if rid in self.record_ids:
            fail("duplicate record id %r (duplicate exact key stop condition)" % rid)
        self.record_ids.add(rid)
        ch = self.symbol_chapter(key)
        ch["records"].append({"record_id": rid, "producer": producer, "section": section, "record": record})
        mch = self.module_chapter(WEB_PREFIX + ch["module"], ch["module"])
        if key not in mch["symbol_keys"]:
            mch["symbol_keys"].append(key)
        self.count(producer, section)

    def place_position_record(self, key, module, producer, section, record):
        rid = record_id(producer, section, key)
        if rid in self.record_ids:
            fail("duplicate record id %r (duplicate exact key stop condition)" % rid)
        self.record_ids.add(rid)
        ch = self.position_chapter(key, module, producer, section)
        ch["records"].append({"record_id": rid, "producer": producer, "section": section, "record": record})
        mch = self.module_chapter(WEB_PREFIX + module, module)
        if key not in mch["position_keys"]:
            mch["position_keys"].append(key)
        self.count(producer, section)


def symbol_line_of_h09(component):
    return component["canonical"]["position"]["line"]


def build(h07, h08, h09, g07, gsym, g07_modules, g07_routes):
    d = Dossier()

    # ---- G07 anchors (module chapters + symbol chapters) -------------------
    for path, m in sorted(g07_modules.items()):
        ch = d.module_chapter(path, path[len(WEB_PREFIX):])
        ch["g07_anchor"] = {
            "module_facts": m.get("module_facts"),
            "section_counts": {
                "exports_local": len(m["exports"]["local"]),
                "exports_reexport": len(m["exports"]["reexports"]),
                "exports_default": len(m["exports"]["default"]),
                "types": len(m["types"]),
                "components": len(m["components"]),
                "hook_definitions": len(m["hooks"]["definitions"]),
                "hook_calls": len(m["hooks"]["calls"]),
                "jsx_sites_local": len(m["jsx_sites"]["local"]),
                "jsx_sites_external": len(m["jsx_sites"]["external"]),
                "jsx_sites_intrinsic": len(m["jsx_sites"]["intrinsic"]),
                "route_declarations": len(m["router"]["route_declarations"]),
                "route_tables": len(m["router"]["route_tables"]),
            },
        }
    for key, sections in sorted(gsym.items()):
        ch = d.symbol_chapter(key)
        ch["g07_anchor"] = {
            "sections": {s: r for s, r in sorted(sections.items())},
            "declaring_sections": sorted(s for s in sections if s in G07_DECLARING_SECTIONS),
            "linked_route_keys": sorted(
                rk for rk, rd in g07_routes.items()
                if rd.get("linked_component_key") == WEB_PREFIX + key
            ),
        }

    # ---- H07 ---------------------------------------------------------------
    for mrec in h07["modules"]:
        d.place_module_record(mrec["normalized_module"], mrec["module"], "ZSB-H07", "modules", mrec)
    for dec in h07["declarations"]:
        d.place_symbol_record(dec["key"], "ZSB-H07", "declarations", dec)
    h07_site_refs = {
        "local_direct_calls": lambda r: (
            [r["caller"].get("f10_key"), r["callee"].get("f10_key")]
        ),
        "jsx_references": lambda r: ([r.get("target_key")] if r.get("target_kind") == "local" else []),
        "indirect_references": lambda r: ([r.get("key")]),
        "route_elements": lambda r: ([r["joined_component"].get("symbol_key")]),
        "intrinsic_calls": lambda r: ([]),
        "external_calls": lambda r: ([]),
        "dynamic_calls": lambda r: ([]),
    }
    for family in H07_SITE_FAMILIES:
        for r in h07[family]:
            key = h07_site_key(family, r)
            d.place_position_record(key, r["file"], "ZSB-H07", family, r)
            for sk in h07_site_refs[family](r):
                if isinstance(sk, str) and sk in d.symbols:
                    ch = d.symbols[sk]
                    rid = record_id("ZSB-H07", family, key)
                    if rid not in ch["site_record_refs"]:
                        ch["site_record_refs"].append(rid)
    for r in h07["route_elements"]:
        rk = r["route_declaration"]["route_key"]
        d.place_position_record(rk, r["route_declaration"]["module"], "ZSB-H07", "route_elements", r)
        sk = r["joined_component"]["symbol_key"]
        rid = record_id("ZSB-H07", "route_elements", rk)
        if sk in d.symbols and rid not in d.symbols[sk]["site_record_refs"]:
            d.symbols[sk]["site_record_refs"].append(rid)

    # ---- H08 ---------------------------------------------------------------
    for fam in H08_FACT_FAMILIES:
        for r in h08["facts"][fam]:
            fact = r["fact"]
            d.place_position_record(fact["key"], fact["module"], "ZSB-H08", "facts", r)
            att = r["attachments"]
            rid = record_id("ZSB-H08", "facts", fact["key"])
            for kind, field in H08_ATTACHMENT_KEY_FIELD.items():
                a = att.get(kind)
                if isinstance(a, dict) and isinstance(a.get(field), str):
                    ch = d.symbol_chapter(a[field])
                    if rid not in ch["site_record_refs"]:
                        ch["site_record_refs"].append(rid)
    for hc in h08["hooks_crossed_by_async_facts"]:
        d.place_symbol_record(hc["definition"]["key"], "ZSB-H08", "hooks_crossed_by_async_facts", hc)
    for mm in h08["modules_with_async_facts"]:
        path = mm["module_facts"]["path"]
        d.place_module_record(path, path[len(WEB_PREFIX):], "ZSB-H08", "modules_with_async_facts", mm)
    for r in h08["routes"]["g07_route_identities"]:
        module = r["route_key"].rsplit(":", 2)[0]
        d.place_position_record(r["route_key"], module, "ZSB-H08", "routes.g07_route_identities", r)
    for _ak in h08["routes"]["async_fact_keys_attached"]:
        # counted for census parity (empty in the frozen input)
        d.count("ZSB-H08", "routes.async_fact_keys_attached")

    # ---- H09 ---------------------------------------------------------------
    for key, c in h09["components"].items():
        d.place_symbol_record(key, "ZSB-H09", "components", c)
    for section in H09_SITE_SECTIONS:
        for key, site in h09[section].items():
            f12 = site["f12_site"]
            d.place_position_record(key, f12["file"], "ZSB-H09", section, site)
            rid = record_id("ZSB-H09", section, key)
            joins = site["joins"]
            for jk in ("component", "consumer"):
                j = joins.get(jk)
                if isinstance(j, dict) and isinstance(j.get("component_key"), str):
                    ch = d.symbol_chapter(j["component_key"])
                    if rid not in ch["site_record_refs"]:
                        ch["site_record_refs"].append(rid)
    for section in ("dynamic_tag_sites", "unresolved_tag_sites"):
        for _r in h09[section]:
            d.count("ZSB-H09", section)

    return d


# ---------------------------------------------------------------------------
# cross-producer identity agreement + census gates
# ---------------------------------------------------------------------------

def run_identity_agreement_gates(h07, h08, h09, gsym, g07_modules, g07_routes):
    decl_line = {d["key"]: d["line"] for d in h07["declarations"]}
    comp_line = {k: symbol_line_of_h09(c) for k, c in h09["components"].items()}

    # symbol declaration-line agreement across producers and against the G07
    # DECLARING sections (re-export records restate the identity at the
    # re-export site in the index module and are not line-compared)
    def declaring_line(key):
        lines = set()
        for section, r in gsym.get(key, {}).items():
            if section in G07_DECLARING_SECTIONS and isinstance(r.get("line"), int):
                lines.add(r["line"])
        return lines

    for key in sorted(set(decl_line) | set(comp_line)):
        refs = []
        if key in decl_line:
            refs.append(("ZSB-H07", decl_line[key]))
        if key in comp_line:
            refs.append(("ZSB-H09", comp_line[key]))
        for producer, line in refs:
            gl = declaring_line(key)
            if len(gl) > 1:
                fail("G07 declaring sections disagree on the line of %r: %s (producer identity disagreement)" % (key, sorted(gl)))
            if gl and next(iter(gl)) != line:
                fail("%s declaration line %d != G07 declaring line %d for %r (producer identity disagreement)"
                     % (producer, line, next(iter(gl)), key))
        if len(refs) == 2 and refs[0][1] != refs[1][1]:
            fail("ZSB-H07 and ZSB-H09 disagree on the declaration line of %r (producer identity disagreement)" % key)

    for fam in H08_FACT_FAMILIES:
        for r in h08["facts"][fam]:
            for kind, field in H08_ATTACHMENT_KEY_FIELD.items():
                a = r["attachments"].get(kind)
                if not isinstance(a, dict):
                    continue
                key = a.get(field)
                line = a.get("line")
                if not isinstance(key, str) or key not in gsym:
                    fail("ZSB-H08 %s attachment key %r has no G07 identity (producer identity disagreement)" % (kind, key))
                gl = declaring_line(key)
                if isinstance(line, int):
                    if gl and next(iter(gl)) != line:
                        fail("ZSB-H08 %s attachment line %d != G07 declaring line %d for %r (producer identity disagreement)"
                             % (kind, line, next(iter(gl)), key))
                    if key in decl_line and decl_line[key] != line:
                        fail("ZSB-H08 %s attachment line %d != ZSB-H07 declaration line %d for %r (producer identity disagreement)"
                             % (kind, line, decl_line[key], key))
    for hc in h08["hooks_crossed_by_async_facts"]:
        key = hc["definition"]["key"]
        if key not in gsym:
            fail("ZSB-H08 hooks_crossed definition %r has no G07 identity" % key)

    # module identities must exist in G07 with the same content hash
    g07_sha = {p: m["module_facts"]["sha256"] for p, m in g07_modules.items()}
    for fam in H08_FACT_FAMILIES:
        for r in h08["facts"][fam]:
            ma = r["attachments"]["module"]
            path = ma["normalized_module"]
            if path not in g07_sha or g07_sha[path] != ma["sha256"]:
                fail("ZSB-H08 module attachment %r sha disagrees with the G07 module_facts (producer identity disagreement)" % path)
    for mm in h08["modules_with_async_facts"]:
        path = mm["module_facts"]["path"]
        if path not in g07_sha or g07_sha[path] != mm["module_facts"]["sha256"]:
            fail("ZSB-H08 module record %r sha disagrees with the G07 module_facts" % path)
    for m in h07["modules"]:
        if m["normalized_module"] not in g07_modules:
            fail("ZSB-H07 module %r has no G07 module identity" % m["normalized_module"])

    # route identities: H08's echo and H07's route elements must equal G07
    for r in h08["routes"]["g07_route_identities"]:
        rd = g07_routes.get(r["route_key"])
        if rd is None:
            fail("ZSB-H08 echoed route %r has no G07 route declaration" % r["route_key"])
        if rd.get("path") != r["path"] or rd.get("linked_component_key") != r["linked_component_key"]:
            fail("ZSB-H08 echoed route %r disagrees with the G07 route declaration (producer identity disagreement)" % r["route_key"])
    for r in h07["route_elements"]:
        rd = r["route_declaration"]
        grd = g07_routes.get(rd["route_key"])
        if grd is None:
            fail("ZSB-H07 route element %r has no G07 route declaration" % rd["route_key"])
        if grd.get("path") != rd.get("path"):
            fail("ZSB-H07 route %r path disagrees with G07" % rd["route_key"])
        if grd.get("linked_component_key") != rd.get("linked_component_key"):
            fail("ZSB-H07 route %r linked component disagrees with G07 (producer identity disagreement)" % rd["route_key"])


def run_census_gate(d, h07, h08, h09):
    expected = {}
    for section in ["declarations", "modules"] + H07_SITE_FAMILIES + ["route_elements"]:
        expected["ZSB-H07:%s" % section] = len(h07[section])
    for fam in H08_FACT_FAMILIES:
        expected["ZSB-H08:facts"] = expected.get("ZSB-H08:facts", 0) + len(h08["facts"][fam])
    expected["ZSB-H08:hooks_crossed_by_async_facts"] = len(h08["hooks_crossed_by_async_facts"])
    expected["ZSB-H08:modules_with_async_facts"] = len(h08["modules_with_async_facts"])
    expected["ZSB-H08:routes.g07_route_identities"] = len(h08["routes"]["g07_route_identities"])
    expected["ZSB-H08:routes.async_fact_keys_attached"] = len(h08["routes"]["async_fact_keys_attached"])
    expected["ZSB-H09:components"] = len(h09["components"])
    for section in H09_SITE_SECTIONS:
        expected["ZSB-H09:%s" % section] = len(h09[section])
    expected["ZSB-H09:dynamic_tag_sites"] = len(h09["dynamic_tag_sites"])
    expected["ZSB-H09:unresolved_tag_sites"] = len(h09["unresolved_tag_sites"])

    for k in sorted(set(expected) | set(d.census)):
        exp, got = expected.get(k, 0), d.census.get(k, 0)
        if exp != got:
            fail("census mismatch for %r: input records %d, dossier slots %d (silent drop / duplicate stop condition)" % (k, exp, got))
    total = sum(expected.values())
    if len(d.record_ids) != total:
        fail("record id count %d != total input records %d" % (len(d.record_ids), total))
    return expected, total


# ---------------------------------------------------------------------------
# fault injection (gate proof only; always fails closed before any output)
# ---------------------------------------------------------------------------

def inject_fault(docs, fault):
    if fault == "duplicate-key":
        h07 = docs[INPUT_H07]
        victim = h07["declarations"][0]
        h07["declarations"].append(dict(victim))
    elif fault == "identity-disagreement":
        h09 = docs[INPUT_H09]
        key = sorted(h09["components"])[0]
        # pick a component that also has an H07 declaration so the
        # cross-producer line-agreement gate is guaranteed to fire
        for k in sorted(h09["components"]):
            if any(d["key"] == k for d in docs[INPUT_H07]["declarations"]):
                key = k
                break
        h09["components"][key]["canonical"]["position"]["line"] += 1
    else:
        fail("unknown fault %r" % fault)


# ---------------------------------------------------------------------------
# unmatched / ambiguous facts
# ---------------------------------------------------------------------------

def build_unmatched(h07, h08, h09, dossier):
    out = {
        "meta": {
            "task_id": TASK_ID,
            "generator": GENERATOR,
            "note": (
                "unmatched / ambiguous navigation facts preserved verbatim; "
                "every listed record is also canonically slotted in "
                "web_symbol_dossier.json under its exact producer identity; "
                "no requiredness, correctness or quality is inferred"
            ),
        },
        "h07_declarations_without_g07_symbol_identity": [],
        "h07_external_calls_without_site_join": [],
        "h07_local_direct_calls_without_hook_call_join": [],
        "h08_facts_with_module_only_attachment": [],
        "h08_awaited_callees_without_g07_identity": [],
        "h09_components_without_c03_local_export": [],
        "symbols_without_g07_anchor": [],
        "g07_modules_without_h07_h08_h09_records": [],
    }
    for d in h07["declarations"]:
        if d["g07"]["join_status"] != "g07_symbol_identity":
            out["h07_declarations_without_g07_symbol_identity"].append({
                "symbol_key": d["key"],
                "join_status": d["g07"]["join_status"],
                "record_id": record_id("ZSB-H07", "declarations", d["key"]),
                "record": d,
            })
    for r in h07["external_calls"]:
        joins = r.get("g07_joins") or {}
        if not joins.get("e14_hook_call") and not joins.get("e15_route_table"):
            key = h07_site_key("external_calls", r)
            out["h07_external_calls_without_site_join"].append({
                "position_key": key,
                "record_id": record_id("ZSB-H07", "external_calls", key),
                "record": r,
            })
    for r in h07["local_direct_calls"]:
        if r.get("e14_hook_call_site_join") is None:
            key = h07_site_key("local_direct_calls", r)
            out["h07_local_direct_calls_without_hook_call_join"].append({
                "position_key": key,
                "record_id": record_id("ZSB-H07", "local_direct_calls", key),
                "record": r,
            })
    for fam in H08_FACT_FAMILIES:
        for r in h08["facts"][fam]:
            att = r["attachments"]
            if all(att.get(k) is None for k in list(H08_ATTACHMENT_KEY_FIELD) + ["enclosing_async_callable", "position_line_export"]):
                out["h08_facts_with_module_only_attachment"].append({
                    "fact_key": r["fact"]["key"],
                    "family": fam,
                    "record_id": record_id("ZSB-H08", "facts", r["fact"]["key"]),
                    "record": r,
                })
            if fam == "awaits":
                ac = r.get("awaited_callee") or {}
                if ac.get("joins_g07_named_identity_in_module") is False:
                    out["h08_awaited_callees_without_g07_identity"].append({
                        "fact_key": r["fact"]["key"],
                        "callee_identifier": ac.get("callee_identifier"),
                        "record_id": record_id("ZSB-H08", "facts", r["fact"]["key"]),
                    })
    for key, c in sorted(h09["components"].items()):
        ei = c.get("export_identity") or {}
        if ei.get("status") != "joined_c03_local_export":
            out["h09_components_without_c03_local_export"].append({
                "symbol_key": key,
                "export_identity_status": ei.get("status"),
                "record_id": record_id("ZSB-H09", "components", key),
            })
    for key in sorted(dossier.symbols):
        if dossier.symbols[key]["g07_anchor"] is None:
            out["symbols_without_g07_anchor"].append(key)
    for path in sorted(dossier.modules):
        ch = dossier.modules[path]
        if ch["g07_anchor"] is not None and not ch["records"]:
            out["g07_modules_without_h07_h08_h09_records"].append(path)
    # cross-check the recomputed module-only attachment count against the
    # producer-declared one (producer identity agreement)
    declared = h08["counts"].get("unmatched_facts_with_module_only_attachment")
    if declared is not None and declared != len(out["h08_facts_with_module_only_attachment"]):
        fail("recomputed module-only-attachment facts %d != producer-declared %r"
             % (len(out["h08_facts_with_module_only_attachment"]), declared))
    for k in out:
        if isinstance(out[k], list):
            out[k].sort(key=lambda x: json.dumps(x, sort_keys=True) if not isinstance(x, str) else x)
    return out


# ---------------------------------------------------------------------------
# emit
# ---------------------------------------------------------------------------

def finalize(dossier):
    for ch in dossier.modules.values():
        ch["records"].sort(key=lambda r: r["record_id"])
        ch["symbol_keys"].sort()
        ch["position_keys"].sort()
    for ch in dossier.symbols.values():
        ch["records"].sort(key=lambda r: r["record_id"])
        ch["site_record_refs"].sort()
        if ch["g07_anchor"] is not None:
            ch["g07_anchor"]["linked_route_keys"].sort()
            ch["g07_anchor"]["declaring_sections"].sort()
    for ch in dossier.positions.values():
        ch["records"].sort(key=lambda r: r["record_id"])


def emit(out_dir, dossier, unmatched, summary):
    os.makedirs(out_dir, exist_ok=True)
    payloads = {
        "web_symbol_dossier.json": dossier,
        "unmatched.json": unmatched,
        "summary.json": summary,
    }
    for name, payload in payloads.items():
        path = os.path.join(out_dir, name)
        if os.path.exists(path):
            os.remove(path)
        with open(path, "w", encoding="utf-8") as fh:
            json.dump(payload, fh, indent=2, sort_keys=True)
            fh.write("\n")


def main(argv=None):
    ap = argparse.ArgumentParser(description="ZSB-I03 web symbol evidence dossier")
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE_COMMIT)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--fault", choices=["duplicate-key", "identity-disagreement"],
                    default=None,
                    help="fault injection for the negative gate proof; always exits 1 with no output")
    args = ap.parse_args(argv)

    docs = run_provenance_gate(args)
    if args.fault:
        inject_fault(docs, args.fault)

    h07, h08, h09, g07 = docs[INPUT_H07], docs[INPUT_H08], docs[INPUT_H09], docs[INPUT_G07]
    check_h07(h07)
    check_h08(h08)
    check_h09(h09)
    gsym, g07_modules, g07_routes = check_g07(g07)
    run_identity_agreement_gates(h07, h08, h09, gsym, g07_modules, g07_routes)

    dossier = build(h07, h08, h09, g07, gsym, g07_modules, g07_routes)
    expected, total = run_census_gate(dossier, h07, h08, h09)
    finalize(dossier)

    dossier_doc = {
        "meta": {
            "artifact_kind": "web-symbol-evidence-dossier",
            "determinism": (
                "output depends only on the frozen input bytes; no timestamps, "
                "no host paths, no environment data, no runtime versions; two "
                "fresh isolated runs are byte-identical"
            ),
            "generator": GENERATOR,
            "identity_model": {
                "joins": [
                    "symbol identity: producer-exact '<web-relative module>::<name>' key strings (H07 declarations key / caller+callee f10_key / JSX local target_key / joined_component.symbol_key; H08 attachment keys; H09 component keys and join component_key fields) joined by exact string equality only",
                    "position identity: producer-exact '<module>:<line>:<column>' keys plus the producer-declared suffixed H08 fact-key forms; distinct anchor conventions (F10 JSX '<' anchor vs E13 tag-identifier anchor vs F12 attribute anchor vs F11 node-start/await anchors) are distinct keys and are never merged",
                    "module identity: repo-relative 'web/<web-relative module>'; every normalized_module/normalized_key field is hard-gated to the exact 'web/' prefix rule",
                    "G07 anchor: symbol chapters carry the verbatim G07 section records with the identical exact key; declaration-line agreement is enforced against the G07 declaring sections (exports_local/type/component/hook_definition); re-export records restate the identity at the re-export site and are anchored without a line comparison",
                    "ZSB-H08 module attachments and module records must hash-identify with the G07 module_facts sha256 on the same normalized path",
                    "ZSB-H07 route elements and the ZSB-H08 echoed route identities must equal the G07 route declarations exactly",
                ],
                "no_fuzzy_matching": (
                    "no fuzzy symbol, basename or nearest-node matching; every "
                    "join is exact-string/exact-position equality; records "
                    "without a counterpart keep every producer fact and are "
                    "listed in unmatched.json"
                ),
                "no_quality_judgment": (
                    "static navigation evidence only; no component quality, "
                    "behavior, runtime reachability, coverage or currentness "
                    "conclusion is drawn"
                ),
            },
            "inputs": [
                {"path": p, "producer_task": t, "sha256": pin,
                 "producer_declared_source_base": (
                     docs[p].get("source_base_commit", docs[p].get("meta", {}).get("source_base_commit"))
                     if p != INPUT_G07 else docs[p]["meta"].get("declared_source_base_commit")
                 )}
                for p, pin, t in INPUT_PINS
            ],
            "mailbox_base_commit": MAILBOX_BASE_COMMIT,
            "record_census": dict(sorted(expected.items())),
            "record_census_total": total,
            "scope_note": (
                "navigation lookup only; the dossier adds no requiredness, "
                "correctness, completeness or quality statement"
            ),
            "sorting": (
                "JSON keys sorted; every array stably sorted by record id / "
                "key string"
            ),
            "source_base_commit": SOURCE_BASE_COMMIT,
            "source_base_role": SOURCE_BASE_ROLE,
            "task_id": TASK_ID,
        },
        "modules": dossier.modules,
        "symbols": dossier.symbols,
        "positions": dossier.positions,
    }

    unmatched = build_unmatched(h07, h08, h09, dossier)

    symbols_anchored = sum(1 for ch in dossier.symbols.values() if ch["g07_anchor"] is not None)
    summary = {
        "task_id": TASK_ID,
        "generator": GENERATOR,
        "gates": {
            "input_sha256_pins_verified": True,
            "mailbox_commit_pinned": True,
            "structural_integrity_h07": True,
            "structural_integrity_h08": True,
            "structural_integrity_h09": True,
            "structural_integrity_g07": True,
            "duplicate_exact_key_none": True,
            "producer_identity_agreement": True,
            "record_census_exactly_once": True,
        },
        "identity_index": {
            "modules": len(dossier.modules),
            "symbols": len(dossier.symbols),
            "positions": len(dossier.positions),
            "symbols_with_g07_anchor": symbols_anchored,
            "symbols_without_g07_anchor": len(dossier.symbols) - symbols_anchored,
            "g07_modules_without_producer_records": len(unmatched["g07_modules_without_h07_h08_h09_records"]),
        },
        "record_census": dict(sorted(dossier.census.items())),
        "record_census_total": total,
        "record_census_distinct_record_ids": len(dossier.record_ids),
        "unmatched_summary": {
            "h07_declarations_without_g07_symbol_identity": len(unmatched["h07_declarations_without_g07_symbol_identity"]),
            "h07_external_calls_without_site_join": len(unmatched["h07_external_calls_without_site_join"]),
            "h07_local_direct_calls_without_hook_call_join": len(unmatched["h07_local_direct_calls_without_hook_call_join"]),
            "h08_facts_with_module_only_attachment": len(unmatched["h08_facts_with_module_only_attachment"]),
            "h08_awaited_callees_without_g07_identity": len(unmatched["h08_awaited_callees_without_g07_identity"]),
            "h09_components_without_c03_local_export": len(unmatched["h09_components_without_c03_local_export"]),
            "symbols_without_g07_anchor": len(unmatched["symbols_without_g07_anchor"]),
        },
    }

    emit(args.out_dir, dossier_doc, unmatched, summary)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except GateError as exc:
        print("zsb-i03: GATE FAIL: %s" % exc, file=sys.stderr)
        sys.exit(DIE_EXIT_TAMPER)
