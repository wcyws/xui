#!/usr/bin/env python3
"""ZSB-I06 generator: deterministic serverless offline browser over frozen ZSB-G08 inputs.

Pipeline (issue #557 frozen contract):
  1. Verify the three frozen inputs by SHA-256 CONTENT digest (any mismatch -> exit 1, no output).
  2. Parse and reconcile the inputs against each other (any inconsistency -> exit 1, no output).
  3. Emit a static file:// site (index.html + style.css + app.js copied verbatim from site/,
     plus data.js built deterministically from the verified inputs) into the output directory.

Determinism: output depends only on the frozen input bytes and the committed site/ sources.
No timestamps, no environment values, no randomness. JSON is emitted with sorted keys,
compact separators, ASCII-only, with '/' and '<' escaped inside strings so that no literal
"http://" / "https://" / "</script" byte sequence ever appears in the output. The escaping
is a lossless JSON encoding: parsing data.js yields values byte-identical to the frozen
inputs (static_checks.py re-proves this against the input files).

Usage: python3 generate.py [--repo-root ROOT] [--out DIR]
"""

import argparse
import hashlib
import json
import sys
from pathlib import Path

TASK_ID = "ZSB-I06"
UPSTREAM_TASK = "ZSB-G08"

FROZEN_INPUTS = [
    (
        "zcode_docs/artifacts/ZSB-G08/docs_navigation.json",
        "f154bf0dfe872c2a35f95383398bdca7ff131f2df65dea1e4761e99141987635",
        "navigation index: paths with per-path records, Function-ID entries, reference tokens, repo assets",
    ),
    (
        "zcode_docs/artifacts/ZSB-G08/unresolved.json",
        "b003e8b88737c603d23c32f2ae693491df89adf7d6fb4972722f8d4975330204",
        "unresolved preserved facts: f02 unresolved records, missing links, functions without doc mentions",
    ),
    (
        "zcode_docs/artifacts/ZSB-G08/summary.json",
        "83614b54f62b871d76d999ac3bd217068b32c2d180a5f5cd34fa5a81801a73e3",
        "accepted summary: index counts, input verification, reconciliation results, unresolved counts",
    ),
]

GENERATED_NAMES = ("index.html", "style.css", "app.js", "data.js")

PATH_COUNT_KEYS = (
    "fenced_code_blocks",
    "function_mentions",
    "headings",
    "inline_code_spans",
    "links_out",
    "references",
    "tables",
)


class Fail(Exception):
    pass


def sha256_bytes(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def check(label: str, ok: bool, detail: str = "") -> None:
    if not ok:
        raise Fail("reconciliation failed: {} {}".format(label, detail))
    print("[verify] ok: {}{}".format(label, (" (" + detail + ")") if detail else ""))


def verify_and_load(repo_root: Path):
    """Step 1+2: digest verification, parse, reconciliation. Returns the three parsed objects."""
    raw = {}
    parsed = {}
    for rel, digest, _role in FROZEN_INPUTS:
        p = repo_root / rel
        if not p.is_file():
            raise Fail("missing frozen input: {}".format(p))
        b = p.read_bytes()
        actual = sha256_bytes(b)
        if actual != digest:
            raise Fail(
                "input drift for {}: expected sha256 {} got {}".format(rel, digest, actual)
            )
        print("[verify] ok: sha256 {} {}".format(actual, rel))
        try:
            parsed[rel] = json.loads(b.decode("utf-8"))
        except Exception as e:  # malformed input is a stop condition
            raise Fail("unparseable input {}: {}".format(rel, e))
        raw[rel] = b

    nav = parsed[FROZEN_INPUTS[0][0]]
    unres = parsed[FROZEN_INPUTS[1][0]]
    summ = parsed[FROZEN_INPUTS[2][0]]

    nav_rel, unres_rel, summ_rel = (x[0] for x in FROZEN_INPUTS)

    # --- cross-file count reconciliation ---
    paths = nav["paths"]
    functions = nav["functions"]
    tokens = nav["reference_tokens"]

    check("paths length == nav.counts.paths_indexed", len(paths) == int(nav["counts"]["paths_indexed"]),
          "{} vs {}".format(len(paths), nav["counts"]["paths_indexed"]))
    check("paths length == summary.index_counts.paths_indexed",
          len(paths) == int(summ["index_counts"]["paths_indexed"]))
    check("functions length == nav.counts.function_entries",
          len(functions) == int(nav["counts"]["function_entries"]),
          "{} vs {}".format(len(functions), nav["counts"]["function_entries"]))
    check("functions length == summary.index_counts.function_entries",
          len(functions) == int(summ["index_counts"]["function_entries"]))
    check("reference_tokens length == nav.counts.reference_tokens",
          len(tokens) == int(nav["counts"]["reference_tokens"]))
    check("reference_tokens length == summary.index_counts.reference_tokens",
          len(tokens) == int(summ["index_counts"]["reference_tokens"]))

    docs_paths = [p for p in paths if p.startswith("docs/")]
    non_docs = [p for p in paths if not p.startswith("docs/")]
    check("docs/ path count == summary.index_counts.docs_paths_indexed",
          len(docs_paths) == int(summ["index_counts"]["docs_paths_indexed"]))
    check("non-docs path count == summary.index_counts.source_comment_paths_indexed",
          len(non_docs) == int(summ["index_counts"]["source_comment_paths_indexed"]))

    with_pm = [f for f in functions.values() if f.get("pm_worker_docs")]
    check("functions with pm_worker_docs == summary.index_counts.functions_with_pm_worker_docs",
          len(with_pm) == int(summ["index_counts"]["functions_with_pm_worker_docs"]))
    distinct_pm_docs = sorted({d for f in functions.values() for d in f.get("pm_worker_docs", [])})
    check("distinct PM worker docs == summary.index_counts.pm_worker_docs_indexed",
          len(distinct_pm_docs) == int(summ["index_counts"]["pm_worker_docs_indexed"]))

    # --- record totals: nav.counts vs summary vs recomputed sums ---
    totals_nav = nav["counts"]["record_totals"]
    totals_summ = summ["index_counts"]["record_totals"]
    check("record_totals identical in {} and {}".format(nav_rel, summ_rel), totals_nav == totals_summ)
    for key in PATH_COUNT_KEYS:
        s = sum(len(paths[p][key]) for p in paths)
        check("recomputed {} total == {}".format(key, totals_nav[key]), s == int(totals_nav[key]),
              "{} vs {}".format(s, totals_nav[key]))

    # --- link statuses: recomputed vs summary ---
    statuses = {}
    for p in paths:
        for link in paths[p]["links_out"]:
            st = link.get("status")
            statuses[st] = statuses.get(st, 0) + 1
    link_status_summ = summ["index_counts"]["link_statuses"]
    for st, n in sorted(statuses.items()):
        check("links_out status {!r} recomputed == summary".format(st),
              n == int(link_status_summ[st]), "{} vs {}".format(n, link_status_summ[st]))
    check("links_out status set matches summary keys", set(statuses) == set(link_status_summ))

    # --- unresolved reconciliation ---
    f02 = unres["f02_unresolved_records"]
    missing = unres["missing_links"]
    fwdm = unres["functions_without_doc_mentions"]
    for key in ("f02_unresolved_records", "missing_links"):
        check("unresolved.{} length == counts".format(key), len(unres[key]) == int(unres["counts"][key]))
        check("unresolved.{} length == summary.unresolved_counts".format(key),
              len(unres[key]) == int(summ["unresolved_counts"][key]))
    for key in ("ambiguous_links", "b32_table_parse_failures",
                "b35_doc_image_references", "b35_missing_doc_assets"):
        check("unresolved.{} empty and counted 0".format(key),
              len(unres[key]) == 0 and int(unres["counts"][key]) == 0
              and int(summ["unresolved_counts"][key]) == 0)
    check("functions_without_doc_mentions count == len(items)",
          int(fwdm["count"]) == len(fwdm["items"]))
    check("functions_without_doc_mentions count == summary.unresolved_counts",
          int(fwdm["count"]) == int(summ["unresolved_counts"]["functions_without_doc_mentions"]))

    # --- referential integrity (exact joins only, no fuzzy joins) ---
    for fid, f in sorted(functions.items()):
        for mpath in f["mention_lines"]:
            if mpath not in paths:
                raise Fail("function {} mention path not in path index: {}".format(fid, mpath))
        for dpath in f["pm_worker_docs"]:
            if dpath not in paths:
                raise Fail("function {} pm worker doc not in path index: {}".format(fid, dpath))
    check("all function mention_lines and pm_worker_docs paths exist in the path index", True,
          "{} functions checked".format(len(functions)))
    for tok, t in sorted(tokens.items()):
        for mpath in t["mention_lines"]:
            if mpath not in paths:
                raise Fail("reference token {} mention path not in path index: {}".format(tok, mpath))
    check("all reference-token mention_lines paths exist in the path index", True,
          "{} tokens checked".format(len(tokens)))

    # --- upstream reconciliation block must be all-equal ---
    recon = summ["reconciliation"]
    bad = [r.get("check") for r in recon if not r.get("equal")]
    check("summary.reconciliation entries all equal", not bad,
          "{} checks{}".format(len(recon), "; failing: {}".format(bad) if bad else ""))
    check("summary.inputs_verified all verified",
          all(i.get("verified") is True for i in summ["inputs_verified"]),
          "{} inputs".format(len(summ["inputs_verified"])))

    # --- shared meta consistency between nav and unresolved ---
    for key in ("source_base_commit", "mailbox_base_commit", "generator", "task_id", "determinism"):
        check("meta.{} identical in {} and {}".format(key, nav_rel, unres_rel),
              nav["meta"].get(key) == unres["meta"].get(key))

    return nav, unres, summ


def build_data(nav, unres, summ) -> dict:
    """Build the embedded data document. Records are embedded verbatim."""
    paths = []
    for p in sorted(nav["paths"]):
        entry = nav["paths"][p]
        paths.append({
            "path": p,
            "counts": {k: len(entry[k]) for k in PATH_COUNT_KEYS},
            "record": entry,
        })

    functions = []
    for fid in sorted(nav["functions"]):
        f = nav["functions"][fid]
        functions.append({
            "function_id": fid,
            "doc_mention_count": f["doc_mention_count"],
            "source_comment_mention_count": f["source_comment_mention_count"],
            "pm_worker_docs": f["pm_worker_docs"],
            "record": f,
        })

    headings = []
    for p in sorted(nav["paths"]):
        for h in nav["paths"][p]["headings"]:
            headings.append({
                "path": p,
                "line": h["line"],
                "level": h["level"],
                "text": h["text"],
                "anchor": h["anchor"],
                "dup_index": h["dup_index"],
            })
    headings.sort(key=lambda h: (h["path"], h["line"], h["anchor"], h["dup_index"]))
    check("flattened headings total == record_totals.headings",
          len(headings) == int(nav["counts"]["record_totals"]["headings"]))

    tokens = []
    for tok in sorted(nav["reference_tokens"]):
        t = nav["reference_tokens"][tok]
        tokens.append({
            "token": tok,
            "kind": t["kind"],
            "id": t["id"],
            "repository": t["repository"],
            "mention_count": t["mention_count"],
            "record": t,
        })

    unresolved = []
    for i, r in enumerate(unres["f02_unresolved_records"]):
        unresolved.append({
            "source": "f02_unresolved_records",
            "index": i,
            "reason": r.get("reason"),
            "artifact": r.get("artifact"),
            "task": r.get("task"),
            "key": r.get("key"),
            "record": r,
        })
    for i, r in enumerate(unres["missing_links"]):
        unresolved.append({
            "source": "missing_links",
            "index": i,
            "reason": r.get("reason"),
            "artifact": r.get("artifact"),
            "task": r.get("task"),
            "key": r.get("key"),
            "record": r,
        })
    unresolved.sort(key=lambda u: (u["source"], u["index"]))

    data = {
        "provenance": {
            "task_id": TASK_ID,
            "inputs": [
                {"path": rel, "role": role, "sha256": digest}
                for rel, digest, role in FROZEN_INPUTS
            ],
            "generator_upstream": nav["meta"]["generator"],
            "source_base_commit": nav["meta"]["source_base_commit"],
            "mailbox_base_commit": nav["meta"]["mailbox_base_commit"],
            "join_rules": nav["meta"]["join_rules"],
            "determinism_note": nav["meta"]["determinism"],
            "index_counts": summ["index_counts"],
            "unresolved_counts": summ["unresolved_counts"],
        },
        "paths": paths,
        "functions": functions,
        "headings": headings,
        "reference_tokens": tokens,
        "repo_assets": sorted(nav["repo_assets"], key=lambda a: a["path"]),
        "unresolved": unresolved,
        "functions_without_doc_mentions": unres["functions_without_doc_mentions"],
    }
    return data


def serialize_data_js(data: dict) -> bytes:
    payload = json.dumps(data, sort_keys=True, ensure_ascii=True, separators=(",", ":"))
    # Lossless JSON encodings chosen so no literal "http://", "https://" or "</script"
    # byte sequence appears in the emitted file. Parsing restores the exact values.
    payload = payload.replace("/", "\\/").replace("<", "\\u003c")
    text = (
        "/* zcode_docs/tools/ZSB-I06/generate.py output; deterministic; do not edit by hand. */\n"
        "/* JSON is ASCII with '/' escaped as '\\/' and '<' as '\\u003c' inside strings; */\n"
        "/* parsing restores values byte-identical to the frozen inputs. */\n"
        "window.ZSB_DATA = " + payload + ";\n"
    )
    return text.encode("ascii")


def prepare_outdir(out: Path) -> None:
    if out.exists():
        if not out.is_dir():
            raise Fail("output path is not a directory: {}".format(out))
        stray = [e.name for e in out.iterdir() if e.name not in GENERATED_NAMES]
        if stray:
            raise Fail("output directory not clean (contains non-generated entries): {}".format(stray))
    else:
        out.mkdir(parents=True)
    for name in GENERATED_NAMES:
        (out / name).unlink(missing_ok=True)


def main() -> int:
    here = Path(__file__).resolve()
    default_root = here.parents[3]
    default_out = default_root / "zcode_docs" / "artifacts" / TASK_ID

    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--repo-root", type=Path, default=default_root)
    ap.add_argument("--out", type=Path, default=default_out)
    args = ap.parse_args()

    repo_root = args.repo_root.resolve()
    out = args.out.resolve()

    try:
        nav, unres, summ = verify_and_load(repo_root)
        data = build_data(nav, unres, summ)
        prepare_outdir(out)

        site = here.parent / "site"
        for name in ("index.html", "style.css", "app.js"):
            src = site / name
            if not src.is_file():
                raise Fail("missing site source: {}".format(src))
            (out / name).write_bytes(src.read_bytes())

        (out / "data.js").write_bytes(serialize_data_js(data))
    except Fail as e:
        print("[verify] FAIL: {}".format(e), file=sys.stderr)
        return 1

    print("[generate] wrote {} files to {}:".format(len(GENERATED_NAMES), out))
    for name in GENERATED_NAMES:
        b = (out / name).read_bytes()
        print("[generate]   {} {} bytes sha256 {}".format(name, len(b), sha256_bytes(b)))
    return 0


if __name__ == "__main__":
    sys.exit(main())
