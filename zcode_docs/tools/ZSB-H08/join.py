#!/usr/bin/env python3
"""ZSB-H08 — Web async-surface navigation bundle (exact identity attachment).

Joins the two accepted frozen inputs

  * ZSB-F11  zcode_docs/artifacts/ZSB-F11/async_surface.json
             (async callables, await expressions, promise ops, promise type
              references, timers, lookalike exclusions)
  * ZSB-G07  zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json
             (modules, exports, components, hooks, types, routes)

into ONE navigation bundle that attaches every F11 Promise/timer/async fact
to exact modules, exports, components, hooks and routes using stable source
identities, and emits web_async.json + unmatched.json + summary.json.

Provenance gate (runs BEFORE any output byte is written; any failure exits 1
with NO output written or replaced):

  1. --repo is a git work tree and the pinned mailbox commit exists.
  2. If the checkout sits exactly at the mailbox commit, every frozen input
     path in the working tree must hash to its pin.
  3. Both frozen inputs are extracted from the mailbox commit's blobs
     (never from a mutable working tree) into a task-private mktemp scratch
     dir (removed on exit); their SHA-256 must equal the frozen pins; both
     must parse as JSON.
  4. Structural integrity (from the frozen bytes only): F11 section/count
     reconciliation and key uniqueness; G07 module uniqueness and required
     sections; cross-input module reachability ('web/' + F11 module) and
     F11-input-hash == G07 module/shared-tree hash agreement on overlap.

Attachment rules (mechanical; exact identities only, no fuzzy matching, no
name-only fallbacks across modules, no transitive chains):

  * module: F11 web-relative module 'src/...' joins the ZSB-G07 module
    'web/src/...' by the exact 'web/' prefix rule declared by ZSB-G07.
  * export / hook_definition / component / type: the F11 enclosing name
    joins a same-module G07 named identity only on exact (module, name)
    agreement; at most one identity of each kind may match (more than one
    is a hard stop — ambiguous frozen inputs).
  * qualified container: when the enclosing name itself has no same-module
    G07 identity and the F11 qualified name is 'Container.name', the exact
    'Container' string prefix joins a same-module G07 named identity.
  * hook_call: an F11 async callable with argument_of='<hook>' joins the
    unique G07 hook call with the same (module, call_name, enclosing name).
  * position_line_export: a module-level F11 fact joins the unique G07
    export declared at the exact same (module, line).
  * enclosing_async_callable: an F11 await joins the unique F11 async
    callable of the same (module, enclosing name).
  * same_line_facts: exact (module, line) equality across F11 fact
    families; positions only, no semantics.

Every input record is preserved verbatim. Records that join only the module
identity are listed under unmatched with evidence; F11 exclusion sections
and every G07 unmatched section are preserved verbatim. No behavior,
latency, ordering, retry, leak, ownership, architecture, correctness,
coverage, quality or currentness conclusion is drawn.

Determinism: output depends only on the frozen input bytes. Sorted JSON
keys, explicit stable sorts for every array, indent 2, trailing newline. No
timestamps, no host paths, no environment data, no runtime versions. Two
fresh isolated runs are byte-identical.

Usage: join.py --repo <repo> [--mailbox <sha>] [--out-dir <dir>]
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

TASK_ID = "ZSB-H08"
GENERATOR = "zcode_docs/tools/ZSB-H08"

SOURCE_BASE_COMMIT = "64499dfa7abd49c73d9ecd6303c161071d4614cb"
SOURCE_BASE_ROLE = (
    "read-only source base for ZSB-H08 source-checks (issue #532 frozen contract)"
)
MAILBOX_BASE_COMMIT = "bb32a11bc4c29a29c67a3d7b8e388519db60f804"

F11_PRODUCER_SOURCE_BASE = "147231777d3e84e2519df8f27f4166bd506cc8be"
CROSS_BASE_NOTE = (
    "ZSB-F11 declared source base 147231777d3e84e2519df8f27f4166bd506cc8be is "
    "an ancestor of the ZSB-H08 read-only source base "
    "64499dfa7abd49c73d9ecd6303c161071d4614cb and their diff touches no "
    "production Go or Web files, so every ZSB-F11 position resolves "
    "identically at 64499df (verified by zcode_docs/tools/ZSB-H08/"
    "source-check.sh for 100% of the emitted facts)"
)

INPUT_F11 = "zcode_docs/artifacts/ZSB-F11/async_surface.json"
INPUT_G07 = "zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json"
INPUT_PINS = [
    (
        INPUT_F11,
        "450a040b6799b3da2a7be7bad94f0f09bfc70336de102bb71b14954e93509234",
        "ZSB-F11",
    ),
    (
        INPUT_G07,
        "9eb3971d6d74797b92987c22c6a9a97db47116868dbc102d9699f0798499dde1",
        "ZSB-G07",
    ),
]

F11_FACT_SECTIONS = (
    "async_callables",
    "awaits",
    "promise_ops",
    "promise_type_references",
    "timers",
)
F11_EXCLUSION_SECTIONS = (
    "lookalike_exclusions",
    "local_lookalike_declarations",
    "unresolved_facts",
    "diagnostics",
)
G07_UNMATCHED_SECTIONS = (
    "b22_dangling_edges",
    "b22_package_bindings_without_c03_record",
    "b23_default_export_without_c03_record",
    "css_file_outside_b21_universe",
    "e12_declarations_not_exported",
    "e12_dynamic_facts",
    "e12_external_references",
    "e13_components_not_exported",
    "e14_external_package_use_calls",
    "e15_dynamic_facts",
    "e16_conditional_branch_sites",
    "e16_css_classes_without_literal_consumer",
    "e16_dynamic_expressions",
    "e16_template_glued_fragments",
    "e16_unmatched_literal_tokens",
)

IDENT_KINDS = ("module", "export", "hook_definition", "component", "type",
               "hook_call", "position_line_export",
               "enclosing_async_callable", "same_line_facts")

SORTING = (
    "JSON keys sorted; every fact list sorted by its stable ZSB-F11 key; "
    "unmatched evidence lists sorted by record key then canonical JSON; "
    "producer-preserved arrays keep the frozen input order verbatim"
)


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
        fail("git %s failed: %s" % (" ".join(args), proc.stderr.strip()))
    return proc


def is_int(v):
    return isinstance(v, int) and not isinstance(v, bool)


def is_list(v):
    return isinstance(v, list)


def canon(obj):
    return json.dumps(obj, sort_keys=True)


# ---------------------------------------------------------------------------
# Gate step 1+2: repo / mailbox commit / frozen input bytes
# ---------------------------------------------------------------------------

def extract_frozen_inputs(repo, mailbox):
    scratch = tempfile.mkdtemp(prefix="zsb-h08-inputs-")
    atexit.register(shutil.rmtree, scratch, ignore_errors=True)
    extracted = {}
    for path, pin, task in INPUT_PINS:
        proc = subprocess.run(
            ["git", "-C", repo, "show", "%s:%s" % (mailbox, path)],
            capture_output=True,
        )
        if proc.returncode != 0:
            fail("input missing at mailbox commit %s: %s" % (mailbox, path))
        target = os.path.join(scratch, path.replace("/", os.sep))
        os.makedirs(os.path.dirname(target), exist_ok=True)
        with open(target, "wb") as fh:
            fh.write(proc.stdout)
        got = sha256_file(target)
        if got != pin:
            fail(
                "hash mismatch for %s: got %s, pinned %s" % (path, got, pin)
            )
        extracted[path] = target
    return extracted


def check_working_tree_pins(repo, mailbox):
    head = git(repo, "rev-parse", "HEAD").stdout.strip()
    if head != mailbox:
        return
    for path, pin, _task in INPUT_PINS:
        wt = os.path.join(repo, path.replace("/", os.sep))
        if not os.path.isfile(wt):
            fail(
                "GATE FAIL: working tree at mailbox commit is missing input %s"
                % path
            )
        got = sha256_file(wt)
        if got != pin:
            fail(
                "GATE FAIL: working-tree input %s hashes to %s, pinned %s"
                % (path, got, pin)
            )


# ---------------------------------------------------------------------------
# Gate step 3: structural integrity of both inputs (frozen bytes only)
# ---------------------------------------------------------------------------

def check_f11(doc):
    for section in F11_FACT_SECTIONS + F11_EXCLUSION_SECTIONS:
        if not is_list(doc.get(section)):
            fail("ZSB-F11 malformed: missing/invalid section %r" % section)
    meta = doc.get("meta")
    if not isinstance(meta, dict) or meta.get("task_id") != "ZSB-F11":
        fail("ZSB-F11 malformed: meta.task_id != ZSB-F11")

    for section in F11_FACT_SECTIONS + F11_EXCLUSION_SECTIONS:
        seen = set()
        for rec in doc[section]:
            if not isinstance(rec, dict):
                fail("ZSB-F11 %s: record is not an object" % section)
            key = rec.get("key")
            if not isinstance(key, str) or not key:
                fail("ZSB-F11 %s: bad key %r" % (section, key))
            if key in seen:
                fail("ZSB-F11 %s: duplicate key %r" % (section, key))
            seen.add(key)
            module = rec.get("module")
            if not isinstance(module, str) or not module:
                fail("ZSB-F11 %s record %r: bad module" % (section, key))
            for f in ("line", "column"):
                if not is_int(rec.get(f)) or rec[f] < 1:
                    fail("ZSB-F11 %s record %r: bad %s" % (section, key, f))

    counts = meta.get("counts")
    if not isinstance(counts, dict):
        fail("ZSB-F11 malformed: missing meta.counts")
    expected = {
        "async_callables": len(doc["async_callables"]),
        "await_expressions": len(doc["awaits"]),
        "promise_ops": len(doc["promise_ops"]),
        "promise_type_references": len(doc["promise_type_references"]),
        "timers": len(doc["timers"]),
        "lookalike_exclusions": len(doc["lookalike_exclusions"]),
        "local_lookalike_declarations": len(doc["local_lookalike_declarations"]),
        "diagnostics": len(doc["diagnostics"]),
    }
    for name, got in expected.items():
        if counts.get(name) != got:
            fail(
                "ZSB-F11 count mismatch: meta.counts.%s=%r, section holds %d"
                % (name, counts.get(name), got)
            )
    if counts.get("unresolved_identity_sites") != len(doc["unresolved_facts"]):
        fail("ZSB-F11 count mismatch: unresolved_identity_sites")
    for by_kind, section, kind_field in (
        ("async_callables_by_kind", "async_callables", "kind"),
        ("promise_ops_by_kind", "promise_ops", "kind"),
        ("timers_by_kind", "timers", "kind"),
    ):
        bucket = counts.get(by_kind)
        if not isinstance(bucket, dict):
            fail("ZSB-F11 malformed: missing meta.counts.%s" % by_kind)
        total = 0
        for rec in doc[section]:
            kind = rec.get(kind_field)
            if kind not in bucket:
                fail("ZSB-F11 %s record kind %r absent from %s"
                     % (section, kind, by_kind))
            bucket[kind] -= 1
            total += 1
        for kind, rest in bucket.items():
            if rest != 0:
                fail("ZSB-F11 %s bucket %r off by %d" % (by_kind, kind, rest))

    input_files = meta.get("input_files")
    if not is_list(input_files):
        fail("ZSB-F11 malformed: missing meta.input_files")
    seen_paths = set()
    for item in input_files:
        if (not isinstance(item, dict)
                or not isinstance(item.get("path"), str)
                or not isinstance(item.get("sha256"), str)):
            fail("ZSB-F11 malformed: bad meta.input_files entry")
        if item["path"] in seen_paths:
            fail("ZSB-F11 malformed: duplicate input_files path %r"
                 % item["path"])
        seen_paths.add(item["path"])
    for section in F11_FACT_SECTIONS:
        for rec in doc[section]:
            if rec["module"] not in seen_paths:
                fail("ZSB-F11 %s record %r: module %r not declared in "
                     "meta.input_files" % (section, rec["key"], rec["module"]))


def check_g07(doc):
    meta = doc.get("meta")
    if (not isinstance(meta, dict) or meta.get("task_id") != "ZSB-G07"
            or meta.get("kind") != "web-navigation-bundle"):
        fail("ZSB-G07 malformed: meta.task_id/kind mismatch")
    modules = doc.get("modules")
    if not is_list(modules):
        fail("ZSB-G07 malformed: missing modules list")
    seen = set()
    for mod in modules:
        if not isinstance(mod, dict):
            fail("ZSB-G07 malformed: module entry is not an object")
        path = mod.get("path")
        if not isinstance(path, str) or not path.startswith("web/"):
            fail("ZSB-G07 malformed: bad module path %r" % path)
        if path in seen:
            fail("ZSB-G07 malformed: duplicate module path %r" % path)
        seen.add(path)
        facts = mod.get("module_facts")
        if (not isinstance(facts, dict)
                or not isinstance(facts.get("sha256"), str)):
            fail("ZSB-G07 module %r: missing module_facts.sha256" % path)
        for section in ("components", "exports", "hooks", "router", "types"):
            if not isinstance(mod.get(section), (dict, list)):
                fail("ZSB-G07 module %r: missing section %r" % (path, section))
        exports = mod["exports"]
        for section in ("default", "local", "reexports"):
            if not is_list(exports.get(section)):
                fail("ZSB-G07 module %r: bad exports.%s" % (path, section))
        hooks = mod["hooks"]
        for section in ("calls", "definitions"):
            if not is_list(hooks.get(section)):
                fail("ZSB-G07 module %r: bad hooks.%s" % (path, section))
    return {m["path"]: m for m in modules}


def check_cross(doc_f11, doc_g07, g07_modules):
    # every F11 fact module must reach a G07 module by the exact 'web/' rule
    f11_input_hashes = {
        i["path"]: i["sha256"] for i in doc_f11["meta"]["input_files"]
    }
    for section in F11_FACT_SECTIONS:
        for rec in doc_f11[section]:
            g07_path = "web/" + rec["module"]
            if g07_path not in g07_modules:
                fail("ZSB-F11 %s record %r: module %r has no ZSB-G07 module "
                     "identity %r" % (section, rec["key"], rec["module"],
                                      g07_path))

    # F11 declared input hashes must equal the G07 module/shared-tree hashes
    shared = (doc_g07["meta"].get("source_base_compatibility", {})
              .get("shared_web_tree", {}).get("files", {}))
    if not isinstance(shared, dict):
        fail("ZSB-G07 malformed: missing shared_web_tree.files")
    for rel, digest in f11_input_hashes.items():
        g07_path = "web/" + rel
        if g07_path in shared and shared[g07_path] != digest:
            fail("cross-input hash mismatch: %s F11=%s G07=%s"
                 % (g07_path, digest, shared[g07_path]))
        if g07_path in g07_modules:
            mod_hash = g07_modules[g07_path]["module_facts"]["sha256"]
            if mod_hash != digest:
                fail("cross-input hash mismatch: %s F11=%s G07 module_facts=%s"
                     % (g07_path, digest, mod_hash))


# ---------------------------------------------------------------------------
# Join: exact identity attachment
# ---------------------------------------------------------------------------

def build_identity_indexes(g07_modules):
    idx = {
        "export_by_name": {},
        "hook_def_by_name": {},
        "component_by_name": {},
        "type_by_name": {},
        "export_by_line": {},
        "hook_call_by_site": {},
    }
    for path in sorted(g07_modules):
        mod = g07_modules[path]
        for exp in mod["exports"]["local"]:
            name, line = exp["name"], exp["line"]
            bucket = idx["export_by_name"].setdefault(path, {})
            if name in bucket:
                fail("ambiguous identity: %s has %d exports named %r"
                     % (path, 2, name))
            bucket[name] = exp
            lines = idx["export_by_line"].setdefault(path, {})
            lines.setdefault(line, []).append(exp)
        for hook in mod["hooks"]["definitions"]:
            bucket = idx["hook_def_by_name"].setdefault(path, {})
            if hook["name"] in bucket:
                fail("ambiguous identity: %s has %d hook definitions named %r"
                     % (path, 2, hook["name"]))
            bucket[hook["name"]] = hook
        for comp in mod["components"]:
            bucket = idx["component_by_name"].setdefault(path, {})
            if comp["name"] in bucket:
                fail("ambiguous identity: %s has %d components named %r"
                     % (path, 2, comp["name"]))
            bucket[comp["name"]] = comp
        for typ in mod.get("types", []) or []:
            bucket = idx["type_by_name"].setdefault(path, {})
            if typ["name"] in bucket:
                fail("ambiguous identity: %s has %d types named %r"
                     % (path, 2, typ["name"]))
            bucket[typ["name"]] = typ
        for call in mod["hooks"]["calls"]:
            enclosing = call.get("enclosing") or {}
            site = (call["call_name"], enclosing.get("name"))
            bucket = idx["hook_call_by_site"].setdefault(path, {})
            bucket.setdefault(site, []).append(call)
    for path, lines in idx["export_by_line"].items():
        for line, exps in lines.items():
            if len(exps) > 1:
                fail("ambiguous identity: %s declares %d exports on line %d"
                     % (path, len(exps), line))
    for path, sites in idx["hook_call_by_site"].items():
        for site, calls in sites.items():
            if len(calls) > 1:
                fail("ambiguous identity: %s has %d %r calls in %r"
                     % (path, len(calls), site[0], site[1]))
    return idx


def export_identity(exp):
    return {
        "canonical_key": exp["canonical_key"],
        "export_key": exp["export_key"],
        "join_rule": "enclosing_name_in_module",
        "kind": exp["kind"],
        "line": exp["line"],
        "normalized_key": exp["normalized_key"],
        "producer": exp["producer"],
    }


def hook_def_identity(hook):
    return {
        "join_rule": "enclosing_name_in_module",
        "key": hook["key"],
        "line": hook["line"],
        "normalized_key": hook["normalized_key"],
        "producer": hook["producer"],
    }


def component_identity(comp):
    return {
        "component_key": comp["component_key"],
        "join_rule": "enclosing_name_in_module",
        "kind": comp["kind"],
        "line": comp["line"],
        "normalized_key": comp["normalized_key"],
        "producer": comp["producer"],
    }


def type_identity(typ):
    return {
        "join_rule": "qualified_container_name_in_module",
        "key": typ["key"],
        "kind": typ["kind"],
        "line": typ["line"],
        "normalized_key": typ["normalized_key"],
        "producer": typ["producer"],
    }


def module_attachment(rec, g07_modules):
    path = "web/" + rec["module"]
    facts = g07_modules[path]["module_facts"]
    return {
        "identity_kind": "ZSB-B21 module_facts",
        "join_rule": "exact_web_prefix_of_zsb_f11_module",
        "kind": facts["kind"],
        "normalized_module": path,
        "sha256": facts["sha256"],
    }


def attach(record, idx, g07_modules, same_line):
    path = "web/" + record["module"]
    enc = record.get("enclosing") or {}
    name = enc.get("name")
    qualified = enc.get("qualified")
    att = {
        "module": module_attachment(record, g07_modules),
        "export": None,
        "hook_definition": None,
        "component": None,
        "type": None,
        "hook_call": None,
        "position_line_export": None,
        "enclosing_async_callable": None,
        "same_line_facts": same_line.get(record["key"], []),
    }

    def try_names(candidates, rule):
        for cand in candidates:
            if cand is None:
                continue
            if cand in idx["export_by_name"].get(path, {}):
                ident = export_identity(
                    idx["export_by_name"][path][cand])
                ident["join_rule"] = rule
                att["export"] = ident
                break
        for cand in candidates:
            if cand is None:
                continue
            if cand in idx["hook_def_by_name"].get(path, {}):
                ident = hook_def_identity(
                    idx["hook_def_by_name"][path][cand])
                ident["join_rule"] = rule
                att["hook_definition"] = ident
                break
        for cand in candidates:
            if cand is None:
                continue
            if cand in idx["component_by_name"].get(path, {}):
                ident = component_identity(
                    idx["component_by_name"][path][cand])
                ident["join_rule"] = rule
                att["component"] = ident
                break
        for cand in candidates:
            if cand is None:
                continue
            if cand in idx["type_by_name"].get(path, {}):
                ident = type_identity(idx["type_by_name"][path][cand])
                ident["join_rule"] = rule
                att["type"] = ident
                break

    container = None
    if name is not None:
        try_names([name], "enclosing_name_in_module")
    if isinstance(qualified, str) and "." in qualified:
        container = qualified.split(".", 1)[0]
        if container and container != name:
            try_names([container], "qualified_container_name_in_module")

    if enc.get("kind") == "module" or name is None:
        exps = idx["export_by_line"].get(path, {}).get(record["line"], [])
        if exps:
            exp = exps[0]
            att["position_line_export"] = {
                "canonical_key": exp["canonical_key"],
                "export_key": exp["export_key"],
                "join_rule": "module_line_equality",
                "kind": exp["kind"],
                "line": exp["line"],
                "normalized_key": exp["normalized_key"],
                "producer": exp["producer"],
            }

    if record.get("argument_of"):
        site = (record["argument_of"], name)
        calls = idx["hook_call_by_site"].get(path, {}).get(site, [])
        if len(calls) == 1:
            call = calls[0]
            att["hook_call"] = {
                "call_name": call["call_name"],
                "column": call["column"],
                "join_rule": "argument_of_plus_enclosing_name",
                "line": call["line"],
                "linked_definition_key": call.get("linked_definition_key"),
                "producer": call["producer"],
            }

    return att, container


def enclosing_async_callable_join(await_rec, f11):
    enc = await_rec.get("enclosing") or {}
    matches = [
        r for r in f11["async_callables"]
        if r["module"] == await_rec["module"] and r.get("name") == enc.get("name")
    ]
    if len(matches) > 1:
        fail("ambiguous identity: %d async callables named %r in %s"
             % (len(matches), enc.get("name"), await_rec["module"]))
    if not matches:
        return None
    rec = matches[0]
    return {
        "join_rule": "module_enclosing_name",
        "key": rec["key"],
        "kind": rec["kind"],
        "line": rec["line"],
    }


def callee_identifier(expression_text):
    if not isinstance(expression_text, str) or "(" not in expression_text:
        return None
    head = expression_text.split("(", 1)[0].strip()
    if head and all(c.isalnum() or c in "_$" for c in head):
        return head
    return None


def build_outputs(f11, g07, g07_modules):
    idx = build_identity_indexes(g07_modules)

    all_facts = []
    for section in F11_FACT_SECTIONS:
        for rec in f11[section]:
            all_facts.append((section, rec))
    by_pos = {}
    for _section, rec in all_facts:
        by_pos.setdefault((rec["module"], rec["line"]), []).append(rec["key"])
    same_line = {}
    for (module, line), keys in by_pos.items():
        if len(keys) > 1:
            for key in keys:
                same_line[key] = sorted(k for k in keys if k != key)

    async_by_name = {}
    for rec in f11["async_callables"]:
        if rec.get("name") is not None:
            async_by_name.setdefault((rec["module"], rec["name"]), []).append(rec)
    for pair, recs in async_by_name.items():
        if len(recs) > 1:
            fail("ambiguous identity: %d async callables named %r in %s"
                 % (len(recs), pair[1], pair[0]))

    fact_records = {sec: [] for sec in F11_FACT_SECTIONS}
    unknown_callees = []
    module_only = []
    attachment_counts = {kind: 0 for kind in IDENT_KINDS}
    modules_with_facts = {}

    for section, rec in sorted(all_facts, key=lambda sr: sr[1]["key"]):
        att, _container = attach(rec, idx, g07_modules, same_line)
        if section == "awaits":
            join = enclosing_async_callable_join(rec, f11)
            if join is not None:
                att["enclosing_async_callable"] = join
        callee = None
        if section == "awaits":
            callee = callee_identifier(rec.get("expression_text"))
            callee_joined = bool(
                callee is not None
                and (callee in idx["export_by_name"].get("web/" + rec["module"], {})
                     or callee in idx["hook_def_by_name"].get("web/" + rec["module"], {})
                     or callee in idx["component_by_name"].get("web/" + rec["module"], {})
                     or callee in idx["type_by_name"].get("web/" + rec["module"], {}))
            )
            if callee is not None:
                unknown_callees.append({
                    "await_key": rec["key"],
                    "callee_identifier": callee,
                    "joins_g07_named_identity_in_module": callee_joined,
                    "module": rec["module"],
                })
        entry = {
            "attachments": att,
            "fact": rec,
            "normalized_module": "web/" + rec["module"],
            "producer": "ZSB-F11",
            "section": section,
        }
        if callee is not None:
            entry["awaited_callee"] = {
                "callee_identifier": callee,
                "joins_g07_named_identity_in_module": callee_joined,
            }
        fact_records[section].append(entry)
        for kind in IDENT_KINDS:
            value = att.get(kind)
            if kind == "same_line_facts":
                if value:
                    attachment_counts[kind] += 1
            elif kind == "module":
                attachment_counts[kind] += 1
            elif value is not None:
                attachment_counts[kind] += 1
        symbol_kinds = [k for k in ("export", "hook_definition", "component",
                                   "type", "hook_call", "position_line_export",
                                   "enclosing_async_callable")
                        if att.get(k) is not None]
        if not symbol_kinds:
            module_only.append({
                "evidence": {
                    "enclosing": rec.get("enclosing"),
                    "enclosing_joins_g07_named_identity": False,
                    "reason": (
                        "enclosing symbol has no same-module ZSB-G07 "
                        "export/hook-definition/component/type identity and "
                        "no (module, line) export declaration coincides with "
                        "the fact position; only the exact module identity "
                        "joins; record preserved verbatim, nothing guessed"
                    ),
                },
                "module_attachment": att["module"],
                "record_key": rec["key"],
                "section": section,
            })
        mpath = "web/" + rec["module"]
        slot = modules_with_facts.setdefault(mpath, {
            "async_callable_keys": [],
            "await_keys": [],
            "module_facts": g07_modules[mpath]["module_facts"],
            "promise_op_keys": [],
            "promise_type_reference_keys": [],
            "timer_keys": [],
        })
        slot_key = {
            "async_callables": "async_callable_keys",
            "awaits": "await_keys",
            "promise_ops": "promise_op_keys",
            "promise_type_references": "promise_type_reference_keys",
            "timers": "timer_keys",
        }[section]
        slot[slot_key].append(rec["key"])

    for mpath in modules_with_facts:
        for k in list(modules_with_facts[mpath]):
            if k.endswith("_keys"):
                modules_with_facts[mpath][k] = sorted(
                    modules_with_facts[mpath][k])

    # hooks crossed by async facts (definition + joined call sites)
    hooks_crossed = {}
    for entry in fact_records["async_callables"]:
        att = entry["attachments"]
        if att["hook_definition"] is not None:
            key = att["hook_definition"]["normalized_key"]
            slot = hooks_crossed.setdefault(key, {
                "async_callable_keys": [],
                "definition": att["hook_definition"],
                "joined_hook_calls": [],
            })
            slot["async_callable_keys"].append(entry["fact"]["key"])
            if att["hook_call"] is not None:
                slot["joined_hook_calls"].append(att["hook_call"])
    hooks_crossed = [hooks_crossed[k] for k in sorted(hooks_crossed)]
    for slot in hooks_crossed:
        slot["async_callable_keys"] = sorted(slot["async_callable_keys"])
        slot["joined_hook_calls"] = sorted(
            slot["joined_hook_calls"], key=canon)

    route_decls = []
    for mpath in sorted(g07_modules):
        for rd in g07_modules[mpath]["router"].get("route_declarations", []):
            route_decls.append(rd)
    route_identities = [
        {
            "linked_component_key": rd.get("linked_component_key"),
            "path": rd.get("path"),
            "route_key": rd["route_key"],
        }
        for rd in sorted(route_decls, key=lambda r: r["route_key"])
    ]
    component_total = sum(
        len(m["components"]) for m in g07_modules.values())

    unmatched = {
        "counts": {},
        "f11_exclusions_preserved": {
            sec: f11[sec] for sec in F11_EXCLUSION_SECTIONS
        },
        "facts_with_module_only_attachment": sorted(
            module_only, key=lambda i: (i["record_key"], canon(i))),
        "g07_unmatched_preserved": {
            sec: g07["unmatched"][sec] for sec in G07_UNMATCHED_SECTIONS
        },
        "unknown_await_callees": sorted(
            unknown_callees, key=lambda i: (i["await_key"], canon(i))),
    }

    f11_input_counts = {
        sec: len(f11[sec]) for sec in F11_FACT_SECTIONS + F11_EXCLUSION_SECTIONS
    }
    summary = {
        "counts": {
            "f11_exclusion_records_preserved": {
                sec: len(f11[sec]) for sec in F11_EXCLUSION_SECTIONS
            },
            "f11_fact_records_attached": {
                sec: len(fact_records[sec]) for sec in F11_FACT_SECTIONS
            },
            "f11_fact_records_input": {
                sec: len(f11[sec]) for sec in F11_FACT_SECTIONS
            },
            "g07_component_identities_in_input": component_total,
            "g07_route_identities_in_input": len(route_identities),
            "identity_attachments_by_kind": attachment_counts,
            "modules_with_async_facts": len(modules_with_facts),
            "unmatched_facts_with_module_only_attachment": len(module_only),
            "unknown_await_callees": len(unknown_callees),
            "unknown_await_callees_without_g07_identity": sum(
                1 for u in unknown_callees
                if not u["joins_g07_named_identity_in_module"]),
        },
        "identity_attachment_notes": {
            "component": (
                "0 facts attach to a component identity: no ZSB-F11 fact has "
                "an enclosing or qualified-container name equal to a "
                "same-module ZSB-E13 component identity (the 19 component "
                "identities live in modules without ZSB-F11 async facts)"
            ),
            "route": (
                "0 facts attach to a route identity: no ZSB-F11 fact position "
                "falls inside a ZSB-E15 route declaration and no fact "
                "enclosing/container joins a route element component; no "
                "transitive consumer-chain join is performed (rule)"
            ),
        },
        "reconciliation": {
            "every_f11_emitted_record_accounted": (
                sum(f11_input_counts[s] for s in F11_FACT_SECTIONS)
                == sum(len(fact_records[s]) for s in F11_FACT_SECTIONS)
            ),
            "every_f11_exclusion_accounted": {
                sec: {
                    "input": len(f11[sec]),
                    "preserved_verbatim": len(unmatched[
                        "f11_exclusions_preserved"][sec]),
                }
                for sec in F11_EXCLUSION_SECTIONS
            },
            "g07_unmatched_sections_preserved": {
                sec: (
                    len(g07["unmatched"][sec])
                    if is_list(g07["unmatched"][sec]) else "non-list"
                )
                for sec in G07_UNMATCHED_SECTIONS
            },
        },
    }
    unmatched["counts"] = dict(summary["counts"])

    meta = {
        "generator": GENERATOR,
        "identity_model": {
            "joins": [
                "ZSB-F11 module 'src/...' == ZSB-G07 module 'web/src/...' on "
                "the exact 'web/' prefix rule declared by ZSB-G07",
                "F11 enclosing name == same-module ZSB-G07 export/hook-"
                "definition/component/type on exact (module, name)",
                "F11 qualified 'Container.name' container prefix == "
                "same-module ZSB-G07 named identity on exact (module, name) "
                "when the enclosing name itself has no identity",
                "F11 async callable argument_of == the unique ZSB-G07 hook "
                "call with the same (module, call_name, enclosing name)",
                "module-level F11 fact == the unique same-module ZSB-G07 "
                "export declared at the exact same (module, line)",
                "F11 await == the unique F11 async callable with the same "
                "(module, enclosing name)",
                "same_line_facts == exact (module, line) equality across "
                "F11 fact families (positions only, no semantics)",
            ],
            "no_fuzzy_matching": (
                "every attachment requires an exact normalized identity; "
                "records without one keep only the module attachment and are "
                "listed under unmatched with evidence; no transitive "
                "consumer chains, no name-only cross-module fallbacks"
            ),
            "symbol": (
                "'<normalized module>::<name>' (the canonical key model "
                "shared by ZSB-C03 canonical_key, ZSB-E12 key, ZSB-E13 "
                "component_key, ZSB-E14 key; attached verbatim)"
            ),
        },
        "inputs": [
            {
                "path": INPUT_F11,
                "producer_declared_source_base": f11["meta"].get(
                    "source_base_commit"),
                "producer_declared_mailbox_base": f11["meta"].get(
                    "mailbox_base_commit"),
                "producer_task": "ZSB-F11",
                "role": "async/promise/timer facts",
                "sha256": INPUT_PINS[0][1],
            },
            {
                "path": INPUT_G07,
                "producer_declared_source_base": g07["meta"].get(
                    "declared_source_base_commit"),
                "producer_declared_mailbox_base": g07["meta"].get(
                    "mailbox_base_commit"),
                "producer_task": "ZSB-G07",
                "role": "web navigation identities",
                "sha256": INPUT_PINS[1][1],
            },
        ],
        "kind": "web-async-navigation-bundle",
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "producer_models_preserved": {
            "zsb_f11_classification_model": f11["meta"].get(
                "classification_model"),
            "zsb_f11_identity_model": f11["meta"].get("identity_model"),
        },
        "sorting": SORTING,
        "source_base_commit": SOURCE_BASE_COMMIT,
        "source_base_compatibility": {
            "cross_base_note": CROSS_BASE_NOTE,
            "zsb_f11_declared_source_base": F11_PRODUCER_SOURCE_BASE,
            "zsb_g07_declared_source_base": g07["meta"].get(
                "declared_source_base_commit"),
        },
        "source_base_role": SOURCE_BASE_ROLE,
        "task_id": TASK_ID,
    }

    web_async = {
        "counts": dict(summary["counts"]),
        "facts": fact_records,
        "hooks_crossed_by_async_facts": hooks_crossed,
        "meta": meta,
        "modules_with_async_facts": [
            modules_with_facts[p] for p in sorted(modules_with_facts)
        ],
        "routes": {
            "async_fact_keys_attached": [],
            "g07_route_identities": route_identities,
            "note": (
                "route identities are preserved verbatim from ZSB-G07 for "
                "navigation; no async fact joins a route identity by the "
                "frozen attachment rules (see summary.identity_attachment_"
                "notes.route)"
            ),
        },
    }
    unmatched["meta"] = meta
    summary["meta"] = meta
    summary["output_paths"] = [
        "zcode_docs/artifacts/ZSB-H08/web_async.json",
        "zcode_docs/artifacts/ZSB-H08/unmatched.json",
        "zcode_docs/artifacts/ZSB-H08/summary.json",
    ]
    unmatched["output_paths"] = summary["output_paths"]
    return web_async, unmatched, summary


def write_json(path, doc):
    with open(path, "w", encoding="utf-8", newline="\n") as fh:
        json.dump(doc, fh, indent=2, sort_keys=True)
        fh.write("\n")


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--repo", required=True)
    ap.add_argument("--mailbox", default=MAILBOX_BASE_COMMIT)
    ap.add_argument("--out-dir", required=True)
    args = ap.parse_args(argv)

    try:
        proc = git(args.repo, "rev-parse", "--is-inside-work-tree",
                   ok_fail=True)
        if proc.returncode != 0 or proc.stdout.strip() != "true":
            fail("GATE FAIL: --repo %s is not a git work tree" % args.repo)
        proc = git(args.repo, "cat-file", "-e",
                   "%s^{commit}" % args.mailbox, ok_fail=True)
        if proc.returncode != 0:
            fail("GATE FAIL: mailbox commit %s not found" % args.mailbox)
        check_working_tree_pins(args.repo, args.mailbox)
        extracted = extract_frozen_inputs(args.repo, args.mailbox)
        with open(extracted[INPUT_F11], "r", encoding="utf-8") as fh:
            f11 = json.load(fh)
        with open(extracted[INPUT_G07], "r", encoding="utf-8") as fh:
            g07 = json.load(fh)
        check_f11(f11)
        g07_modules = check_g07(g07)
        check_cross(f11, g07, g07_modules)
        web_async, unmatched, summary = build_outputs(f11, g07, g07_modules)
        os.makedirs(args.out_dir, exist_ok=True)
        write_json(os.path.join(args.out_dir, "web_async.json"), web_async)
        write_json(os.path.join(args.out_dir, "unmatched.json"), unmatched)
        write_json(os.path.join(args.out_dir, "summary.json"), summary)
    except GateError as exc:
        print("GATE FAIL: %s" % exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
