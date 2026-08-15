#!/usr/bin/env python3
"""ZSB-F04 build_data.py — provenance-gated, deterministic data generator
for the offline code-symbol explorer.

Reads the three accepted input artifacts (read-only):

  - ZSB-C01  zcode_docs/artifacts/ZSB-C01/references.json (+ references.tsv
             used as an independent row-count cross-check)
  - ZSB-C02  zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json
  - ZSB-C03  zcode_docs/artifacts/ZSB-C03/consumers.json

and emits, into an output directory given with ``-out``:

  - data.js       generated explorer dataset (window.ZSB_F04_DATA / globalThis)
  - summary.json  counts manifest mirroring data.js meta

Determinism: explicit sort keys for every emitted list, fixed JSON
serialisation (compact, ensure_ascii), no timestamps, no host paths, no
environment-dependent ordering, exactly one trailing newline.

Provenance gate (before any output is written):
  1. ``-repo`` is inside a git work tree;
  2. the declared ``-source-commit`` exists as a commit;
  3. every input path below exists **in HEAD** (the accepted, reviewed
     artifact) and its blob sha256 equals the frozen expectation;
  4. the working-tree copy of every input has the same sha256 (no tampering);
  5. the product tree at the source base is byte-identical — outside
     ``zcode_docs/`` and ``docs/`` — to the upstream source base that every
     input artifact declares in its own ``meta.source_base_commit``
     (7eb22808...), binding the frozen source base to the artifacts'
     derivation chain;
  6. every JSON input parses and carries the expected ``meta.task_id``;
  7. cross-checks: C01 ``sum(reference_count)`` == ``sum(len(reference_sites))``
     == TSV data-row count.

(The three input artifacts entered git history via their own acceptance
merges — ancestors of HEAD but later than the source base — which is why
step 3 pins them at HEAD by content hash rather than at the source base.)

Any failure exits 1 with NO output files.
"""

import argparse
import hashlib
import json
import os
import subprocess
import sys

TASK_ID = "ZSB-F04"
SOURCE_BASE_COMMIT = "147231777d3e84e2519df8f27f4166bd506cc8be"
MAILBOX_BASE_COMMIT = "3ec596f13d83687e4157691b767dabb9d5fd3dee"

# Frozen inputs: (artifact task, repo-relative stable path, sha256).
INPUTS = [
    (
        "ZSB-C01",
        "zcode_docs/artifacts/ZSB-C01/references.json",
        "58d3b3f554c32440e2a9de8857d08ff2c05e26450a2e43c9be0f076f616b7162",
    ),
    (
        "ZSB-C01",
        "zcode_docs/artifacts/ZSB-C01/references.tsv",
        "863e0600da9828e7db1bd2c70c7120a882639fe36837eacd2989e425d9adf154",
    ),
    (
        "ZSB-C02",
        "zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json",
        "d2173f5dc1db147347cf9c9264bbc3487de7d3a5e12e9cc613b7d0874bf20337",
    ),
    (
        "ZSB-C03",
        "zcode_docs/artifacts/ZSB-C03/consumers.json",
        "5ed52a7d5024695534df1952e9ff1634f0d141c92ef1c59d644f8146a8d675cc",
    ),
]

EXPECTED_META_TASK_IDS = {
    "zcode_docs/artifacts/ZSB-C01/references.json": "ZSB-C01",
    "zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json": "ZSB-C02",
    "zcode_docs/artifacts/ZSB-C03/consumers.json": "ZSB-C03",
}

# Product tree identity between the batch source base and the upstream base
# every input artifact declares in its meta (checked with pathspec excludes).
PRODUCT_TREE_EXCLUDES = [":(exclude)zcode_docs", ":(exclude)docs"]


def fail(message):
    sys.stderr.write("build_data.py: FAIL: %s\n" % message)
    sys.exit(1)


def sha256_bytes(data):
    return hashlib.sha256(data).hexdigest()


def git(repo, *args):
    proc = subprocess.run(
        ["git", "-C", repo] + list(args),
        capture_output=True,
    )
    if proc.returncode != 0:
        return None, proc.stderr.decode("utf-8", "replace").strip()
    return proc.stdout, None


def gate(repo, source_commit):
    """Provenance gate. Returns the repo toplevel on success."""
    top_out, err = git(repo, "rev-parse", "--show-toplevel")
    if top_out is None:
        fail("not inside a git work tree: %s" % err)
    top = os.path.realpath(top_out.decode("utf-8").strip())

    head_out, err = git(repo, "rev-parse", "--verify", "%s^{commit}" % source_commit)
    if head_out is None:
        fail("source commit %s not found: %s" % (source_commit, err))

    for _artifact, path, expected in INPUTS:
        blob, err = git(repo, "show", "HEAD:%s" % path)
        if blob is None:
            fail("input %s missing at HEAD: %s" % (path, err))
        got = sha256_bytes(blob)
        if got != expected:
            fail(
                "input %s at HEAD sha256 %s != frozen %s" % (path, got, expected)
            )
        work_file = os.path.join(top, path)
        if not os.path.isfile(work_file):
            fail("working-tree input %s not found" % path)
        with open(work_file, "rb") as handle:
            work_sha = sha256_bytes(handle.read())
        if work_sha != expected:
            fail(
                "working-tree input %s sha256 %s != frozen %s"
                % (path, work_sha, expected)
            )

    # Bind the source base to the artifacts' declared derivation base: the
    # product tree must be identical (only zcode_docs/ and docs/ may differ).
    upstream = set()
    for path, task_id in EXPECTED_META_TASK_IDS.items():
        doc = load_json(top, path, task_id)
        upstream.add(doc["meta"].get("source_base_commit"))
    if len(upstream) != 1 or None in upstream:
        fail("input artifacts disagree on meta.source_base_commit: %r" % sorted(upstream))
    upstream_commit = upstream.pop()
    up_out, err = git(repo, "rev-parse", "--verify", "%s^{commit}" % upstream_commit)
    if up_out is None:
        fail("upstream source base %s not found: %s" % (upstream_commit, err))
    diff_args = [
        "diff",
        "--name-only",
        upstream_commit,
        source_commit,
        "--",
        ".",
    ] + PRODUCT_TREE_EXCLUDES
    diff_out, err = git(repo, *diff_args)
    if diff_out is None:
        fail("product tree diff %s..%s failed: %s" % (upstream_commit, source_commit, err))
    changed = [line for line in diff_out.decode("utf-8").splitlines() if line.strip()]
    if changed:
        fail(
            "product tree differs between upstream %s and source base %s: %r"
            % (upstream_commit, source_commit, changed[:5])
        )
    return top


def load_json(top, path, expected_task_id):
    with open(os.path.join(top, path), "r", encoding="utf-8") as handle:
        doc = json.load(handle)
    if not isinstance(doc, dict) or not isinstance(doc.get("meta"), dict):
        fail("%s: expected object with .meta" % path)
    if doc["meta"].get("task_id") != expected_task_id:
        fail(
            "%s: meta.task_id %r != %r"
            % (path, doc["meta"].get("task_id"), expected_task_id)
        )
    return doc


def tsv_data_rows(top, path):
    with open(os.path.join(top, path), "r", encoding="utf-8") as handle:
        lines = handle.read().split("\n")
    while lines and lines[-1] == "":
        lines.pop()
    if not lines:
        fail("%s: empty" % path)
    header = lines[0].split("\t")
    expected_header = [
        "package_path",
        "receiver",
        "name",
        "kind",
        "declaration_file",
        "declaration_line",
        "reference_file",
        "reference_line",
        "reference_column",
        "how",
    ]
    if header != expected_header:
        fail("%s: unexpected header %r" % (path, header))
    return len(lines) - 1


def sort_key_default(record):
    return json.dumps(record, sort_keys=True, ensure_ascii=True)


def build_go_symbols(c1_doc):
    declarations = c1_doc.get("declarations")
    if not isinstance(declarations, list):
        fail("references.json: declarations must be a list")
    symbols = []
    for decl in declarations:
        sites = decl.get("reference_sites")
        if not isinstance(sites, list):
            fail("references.json: reference_sites must be a list")
        if decl.get("reference_count") != len(sites):
            fail(
                "references.json: reference_count %r != len(reference_sites) %d for %s/%s"
                % (
                    decl.get("reference_count"),
                    len(sites),
                    decl.get("package_path"),
                    decl.get("name"),
                )
            )
        ordered_sites = sorted(
            sites,
            key=lambda s: (s["file"], s["line"], s["column"], s["how"]),
        )
        symbols.append(
            {
                "package_path": decl["package_path"],
                "receiver": decl["receiver"],
                "name": decl["name"],
                "kind": decl["kind"],
                "declaration_file": decl["declaration_file"],
                "declaration_line": decl["declaration_line"],
                "declaration_column": decl["declaration_column"],
                "reference_count": decl["reference_count"],
                "reference_sites": ordered_sites,
            }
        )
    symbols.sort(
        key=lambda s: (
            s["package_path"],
            s["receiver"],
            s["name"],
            s["kind"],
            s["declaration_file"],
            s["declaration_line"],
            s["declaration_column"],
        )
    )
    return symbols


def build_ts_exports(c3_doc):
    exports = c3_doc.get("exports")
    if not isinstance(exports, list):
        fail("consumers.json: exports must be a list")
    records = []
    for exp in exports:
        consumers = exp.get("consumers")
        if not isinstance(consumers, list):
            fail("consumers.json: consumers must be a list")
        ordered = sorted(
            consumers,
            key=lambda c: (c["module"], c["name"], c["usage"], c["line"], c["column"], c["type_only"]),
        )
        records.append(
            {
                "export_key": exp["export_key"],
                "module": exp["module"],
                "name": exp["name"],
                "kind": exp["kind"],
                "declaration": exp["declaration"],
                "type_only": exp["type_only"],
                "canonical_key": exp["canonical_key"],
                "canonical_module": exp["canonical_module"],
                "canonical_name": exp["canonical_name"],
                "line": exp["line"],
                "consumers": ordered,
            }
        )
    records.sort(
        key=lambda e: (e["module"], e["name"], e["kind"], e["export_key"])
    )
    return records


def build_interface_satisfaction(c2_doc):
    records_in = c2_doc.get("records")
    if not isinstance(records_in, list):
        fail("interface_satisfaction.json: records must be a list")
    records = []
    for rec in records_in:
        iface = rec["interface"]
        typ = rec["type"]
        records.append(
            {
                "interface": {
                    "name": iface["name"],
                    "package": iface["package"],
                    "file": iface["file"],
                    "line": iface["line"],
                    "test_only": iface["test_only"],
                },
                "type": {
                    "name": typ["name"],
                    "package": typ["package"],
                    "file": typ["file"],
                    "line": typ["line"],
                    "kind": typ["kind"],
                    "test_only": typ["test_only"],
                },
                "form": rec["form"],
                "test_only": rec["test_only"],
                "required": sorted(
                    rec["required"], key=lambda m: (m["name"], m["signature"])
                ),
                "provided": sorted(
                    rec["provided"], key=lambda m: (m["name"], m["signature"])
                ),
            }
        )
    records.sort(
        key=lambda r: (
            r["interface"]["package"],
            r["interface"]["name"],
            r["type"]["package"],
            r["type"]["name"],
            r["type"]["kind"],
            r["form"],
            r["interface"]["file"],
            r["type"]["file"],
        )
    )
    return records


def counter(items):
    counts = {}
    for item in items:
        counts[item] = counts.get(item, 0) + 1
    return dict(sorted(counts.items()))


def build(top):
    c1_doc = load_json(
        top,
        "zcode_docs/artifacts/ZSB-C01/references.json",
        "ZSB-C01",
    )
    c2_doc = load_json(
        top,
        "zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json",
        "ZSB-C02",
    )
    c3_doc = load_json(
        top,
        "zcode_docs/artifacts/ZSB-C03/consumers.json",
        "ZSB-C03",
    )

    tsv_rows = tsv_data_rows(
        top, "zcode_docs/artifacts/ZSB-C01/references.tsv"
    )

    go_symbols = build_go_symbols(c1_doc)
    ts_exports = build_ts_exports(c3_doc)
    iface_records = build_interface_satisfaction(c2_doc)

    go_sites = sum(s["reference_count"] for s in go_symbols)
    if go_sites != tsv_rows:
        fail(
            "references.json reference sites %d != references.tsv data rows %d"
            % (go_sites, tsv_rows)
        )

    meta = {
        "task_id": TASK_ID,
        "explorer_version": 1,
        "source_base_commit": SOURCE_BASE_COMMIT,
        "mailbox_base_commit": MAILBOX_BASE_COMMIT,
        "upstream_source_base_commits": {
            "ZSB-C01": c1_doc["meta"]["source_base_commit"],
            "ZSB-C02": c2_doc["meta"]["source_base_commit"],
            "ZSB-C03": c3_doc["meta"]["source_base_commit"],
        },
        "inputs": [
            {"artifact": artifact, "path": path, "sha256": sha}
            for artifact, path, sha in INPUTS
        ],
        "counts": {
            "go_declarations": len(go_symbols),
            "go_reference_sites": go_sites,
            "go_declarations_by_kind": counter(s["kind"] for s in go_symbols),
            "go_reference_how": counter(
                s["how"] for s in go_symbols for s in s["reference_sites"]
            ),
            "ts_exports": len(ts_exports),
            "ts_consumer_sites": sum(
                len(e["consumers"]) for e in ts_exports
            ),
            "ts_exports_by_kind": counter(e["kind"] for e in ts_exports),
            "ts_consumer_usage": counter(
                c["usage"] for e in ts_exports for c in e["consumers"]
            ),
            "interface_satisfaction_records": len(iface_records),
            "interface_satisfaction_forms": counter(
                r["form"] for r in iface_records
            ),
            "interface_satisfaction_type_kinds": counter(
                r["type"]["kind"] for r in iface_records
            ),
            "distinct_interfaces": len(
                set(
                    (r["interface"]["package"], r["interface"]["name"])
                    for r in iface_records
                )
            ),
        },
        "notes": [
            "Factual lookup only: every record is a verbatim pass-through of "
            "one declaration/export/satisfaction record from the listed "
            "input artifacts; nothing is inferred.",
            "Repo-relative paths are stable repo paths; no timestamps, host "
            "paths or environment-dependent ordering are present.",
        ],
    }

    payload = {
        "meta": meta,
        "goSymbols": go_symbols,
        "tsExports": ts_exports,
        "interfaceSatisfaction": iface_records,
    }
    return payload, meta


def write_outputs(payload, meta, out_dir):
    body = json.dumps(payload, ensure_ascii=True, separators=(",", ":"))
    data_js = (
        "// Generated by zcode_docs/tools/ZSB-F04/build_data.py - DO NOT EDIT.\n"
        "// Task ZSB-F04; source base %s; mailbox base %s.\n"
        "(function (global) {\n"
        '"use strict";\n'
        "global.ZSB_F04_DATA = %s;\n"
        "})(typeof window !== \"undefined\" ? window : globalThis);\n"
    ) % (SOURCE_BASE_COMMIT, MAILBOX_BASE_COMMIT, body)

    summary = {
        "task_id": meta["task_id"],
        "explorer_version": meta["explorer_version"],
        "source_base_commit": meta["source_base_commit"],
        "mailbox_base_commit": meta["mailbox_base_commit"],
        "upstream_source_base_commits": meta["upstream_source_base_commits"],
        "inputs": meta["inputs"],
        "counts": meta["counts"],
        "notes": meta["notes"],
        "outputs": ["data.js", "explorer.js", "explorer.css", "index.html"],
    }
    summary_json = json.dumps(summary, ensure_ascii=True, indent=2) + "\n"

    # Encode everything up front (ascii) and stage via temp files so a
    # failure can never leave a partial artifact behind.
    data_bytes = data_js.encode("ascii")
    summary_bytes = summary_json.encode("ascii")
    os.makedirs(out_dir, exist_ok=True)
    data_tmp = os.path.join(out_dir, "data.js.tmp")
    summary_tmp = os.path.join(out_dir, "summary.json.tmp")
    try:
        with open(data_tmp, "wb") as handle:
            handle.write(data_bytes)
        with open(summary_tmp, "wb") as handle:
            handle.write(summary_bytes)
        os.replace(data_tmp, os.path.join(out_dir, "data.js"))
        os.replace(summary_tmp, os.path.join(out_dir, "summary.json"))
    finally:
        for leftover in (data_tmp, summary_tmp):
            if os.path.exists(leftover):
                os.unlink(leftover)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("-repo", default=None, help="repo directory (default: cwd)")
    parser.add_argument(
        "-source-commit",
        default=SOURCE_BASE_COMMIT,
        help="frozen commit that must contain the input artifacts",
    )
    parser.add_argument(
        "-out",
        required=True,
        help="output directory receiving data.js and summary.json",
    )
    args = parser.parse_args()

    repo = args.repo if args.repo else os.getcwd()
    top = gate(repo, args.source_commit)
    payload, meta = build(top)
    write_outputs(payload, meta, args.out)
    print(
        "build_data.py: OK inputs gated at %s; go=%d ts=%d iface=%d -> %s"
        % (
            args.source_commit,
            meta["counts"]["go_declarations"],
            meta["counts"]["ts_exports"],
            meta["counts"]["interface_satisfaction_records"],
            args.out,
        )
    )


if __name__ == "__main__":
    main()
