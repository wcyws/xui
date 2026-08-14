#!/usr/bin/env python3
"""ZSB-R01 — Offline catalog browser generator.

Reads the accepted ZSB-A01..ZSB-A04 mailbox artifacts and emits a
deterministic, serverless static site (index.html + local CSS/JS + locally
embedded data) into ``--out``. The page opens directly over ``file://`` with
no HTTP server, no network calls and no external assets.

Input modes (mutually exclusive):

* ``--repo`` + ``--mailbox-base``: artifact blobs are read straight from the
  frozen mailbox commit via git plumbing (``git show <commit>:<path>``); no
  checkout is trusted or stamped. The commit must exist as a commit object.
* ``--artifacts-dir``: read from a plain directory (e.g. a reduced fixture).
  This mode NEVER stamps the frozen mailbox SHA into the output; provenance
  records the input as an unverified directory.

Missing or unparsable datasets are reported as unavailable in the generated
page; ZSB-A01 browsing/search keeps working when only A01 is present.

Usage:
  python3 build.py --repo <git-repo> --mailbox-base <commit> --out <site-dir>
  python3 build.py --artifacts-dir <artifacts-root> --out <site-dir>
"""
from __future__ import annotations

import argparse
import hashlib
import json
import subprocess
import sys
from pathlib import Path

ARTIFACT_ROOT = "zcode_docs/artifacts"
GENERATOR = "zcode_docs/tools/ZSB-R01/build.py"

# Main data files that decide per-dataset availability.
REQUIRED: dict[str, list[str]] = {
    "a01": ["ZSB-A01/function_inventory.json"],
    "a02": ["ZSB-A02/caller_to_callee.json", "ZSB-A02/cross_pm_edges.json"],
    "a03": [
        "ZSB-A03/pm_to_modules.json",
        "ZSB-A03/module_to_pm.json",
        "ZSB-A03/path_to_pm.json",
        "ZSB-A03/pm_to_owned_paths.json",
        "ZSB-A03/path_overlaps.json",
    ],
    "a04": [
        "ZSB-A04/edge_delta.json",
        "ZSB-A04/function_delta.json",
        "ZSB-A04/module_delta.json",
    ],
}
# Provenance-only files; absence does not make a dataset unavailable.
SUMMARY: dict[str, str] = {
    "a01": "ZSB-A01/summary.json",
    "a02": "ZSB-A02/summary.json",
    "a03": "ZSB-A03/summary.json",
    "a04": "ZSB-A04/summary.json",
}
TEMPLATE_FILES = ["index.html", "style.css", "app.js"]


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


class Input:
    """Byte reader over either a frozen git commit or a plain directory."""

    def __init__(self, repo: str | None, mailbox_base: str | None, artifacts_dir: str | None):
        self.repo = repo
        self.mailbox_base = mailbox_base
        self.artifacts_dir = artifacts_dir
        self.mode = "git" if repo else "directory"

    def provenance(self) -> dict:
        if self.mode == "git":
            return {
                "generated_by": GENERATOR,
                "input_mode": "git",
                "mailbox_base": self.mailbox_base,
                "artifact_root": ARTIFACT_ROOT,
                "note": "Artifact blobs read via git show from the frozen mailbox commit; no checkout stamped.",
            }
        return {
            "generated_by": GENERATOR,
            "input_mode": "directory",
            "mailbox_base": None,
            "artifact_root": Path(self.artifacts_dir).name,
            "note": "Directory input; not verified against any frozen mailbox commit, so no frozen SHA is stamped.",
        }

    def read(self, rel: str) -> bytes | None:
        if self.mode == "git":
            try:
                return git(self.repo, ["show", f"{self.mailbox_base}:{ARTIFACT_ROOT}/{rel}"])
            except subprocess.CalledProcessError:
                return None
        path = Path(self.artifacts_dir) / rel
        if not path.is_file():
            return None
        return path.read_bytes()


def load_json(inp: Input, rel: str, errors: list[str]) -> object | None:
    raw = inp.read(rel)
    if raw is None:
        errors.append(f"missing file {rel}")
        return None
    try:
        return json.loads(raw.decode("utf-8"))
    except (UnicodeDecodeError, json.JSONDecodeError) as exc:
        errors.append(f"unparsable file {rel}: {exc}")
        return None


def sorted_pair_rows(rows: list[dict]) -> list[dict]:
    out = []
    for row in rows:
        out.append({"function": str(row.get("function", "")), "related": sorted(str(x) for x in row.get("related", []))})
    return sorted(out, key=lambda r: r["function"])


def sorted_edge_rows(rows: list[dict]) -> list[dict]:
    return sorted(
        ({k: str(v) for k, v in row.items()} for row in rows),
        key=lambda r: (r.get("caller_function", ""), r.get("callee_function", "")),
    )


def sorted_str_map(mapping: dict) -> dict:
    return {str(k): str(v) for k, v in sorted(mapping.items(), key=lambda kv: str(kv[0]))}


def sorted_list_map(mapping: dict) -> dict:
    return {str(k): sorted(str(x) for x in v) for k, v in sorted(mapping.items(), key=lambda kv: str(kv[0]))}


def sorted_delta(doc: dict, list_keys: list[str], pair_keys: list[str]) -> dict:
    out: dict = {}
    for key, value in doc.items():
        if key in pair_keys:
            out[key] = sorted([tuple(str(x) for x in pair) for pair in value])
        elif key in list_keys:
            out[key] = sorted(str(x) for x in value)
        else:
            out[key] = value
    return out


def sorted_function_delta(doc: dict) -> dict:
    out = {"key": doc.get("key"), "compared_columns": doc.get("compared_columns")}
    for name in ("added_in_active", "removed_from_active", "common"):
        out[name] = sorted(str(x) for x in doc.get(name, []))
    diffs = []
    for entry in doc.get("field_differences", []):
        diffs.append(
            {
                "function_id": str(entry.get("function_id", "")),
                "differences": sorted(
                    (
                        {"column": str(d.get("column", "")), "immutable": d.get("immutable"), "active": d.get("active")}
                        for d in entry.get("differences", [])
                    ),
                    key=lambda d: d["column"],
                ),
            }
        )
    out["field_differences"] = sorted(diffs, key=lambda d: d["function_id"])
    return out


def collect(inp: Input) -> tuple[dict, dict]:
    """Return (payload, unavailable-reasons) with deterministic ordering."""
    datasets: dict[str, bool] = {}
    unavailable: dict[str, list[str]] = {}
    payload: dict = {"provenance": inp.provenance(), "datasets": {}, "unavailable": {}}

    for ds in ("a01", "a02", "a03", "a04"):
        errors: list[str] = []
        files_sha: dict[str, str] = {}
        docs: dict[str, object] = {}
        ok = True
        for rel in REQUIRED[ds]:
            doc = load_json(inp, rel, errors)
            if doc is None:
                ok = False
                continue
            docs[rel] = doc
            raw = inp.read(rel)
            files_sha[rel.split("/", 1)[1]] = sha256(raw) if raw else ""
        summary = load_json(inp, SUMMARY[ds], errors)
        datasets[ds] = ok
        if not ok:
            unavailable[ds] = errors
            continue
        entry: dict = {"available": True, "files_sha256": dict(sorted(files_sha.items()))}
        if summary is not None:
            entry["summary"] = summary
        payload["datasets"][ds] = entry

        if ds == "a01":
            rows = docs[REQUIRED[ds][0]]
            payload["a01"] = {"rows": sorted((dict(r) for r in rows), key=lambda r: str(r.get("function_id", "")))}
        elif ds == "a02":
            payload["a02"] = {
                "caller_to_callee": sorted_pair_rows(docs[REQUIRED[ds][0]]),
                "cross_pm_edges": sorted_edge_rows(docs[REQUIRED[ds][1]]),
            }
        elif ds == "a03":
            payload["a03"] = {
                "pm_to_modules": sorted_list_map(docs[REQUIRED[ds][0]]),
                "module_to_pm": sorted_str_map(docs[REQUIRED[ds][1]]),
                "path_to_pm": sorted_list_map(docs[REQUIRED[ds][2]]),
                "pm_to_owned_paths": sorted_list_map(docs[REQUIRED[ds][3]]),
                "path_overlaps": sorted(docs[REQUIRED[ds][4]], key=lambda x: str(x)),
            }
        else:
            payload["a04"] = {
                "edge_delta": sorted_delta(docs[REQUIRED[ds][0]], list_keys=(), pair_keys=("added_in_active", "removed_from_active", "common")),
                "function_delta": sorted_function_delta(docs[REQUIRED[ds][1]]),
                "module_delta": sorted_delta(
                    docs[REQUIRED[ds][2]], list_keys=("added_in_active", "removed_from_active", "common"), pair_keys=()
                ),
            }

    payload["unavailable"] = unavailable
    return payload, unavailable


def write_site(payload: dict, out_dir: Path, tool_dir: Path) -> list[str]:
    out_dir.mkdir(parents=True, exist_ok=True)
    written: list[str] = []
    for name in TEMPLATE_FILES:
        src = tool_dir / name
        (out_dir / name).write_bytes(src.read_bytes())
        written.append(name)
    body = json.dumps(payload, sort_keys=True, ensure_ascii=False, separators=(",", ":"))
    head = (
        "/* ZSB-R01 generated data. DO NOT EDIT.\n"
        " * Generated by " + GENERATOR + "\n"
        " * Frozen mailbox base: " + str(payload["provenance"]["mailbox_base"] or "none (directory input)") + "\n"
        " * Deterministic re-runs produce byte-identical output.\n"
        " */\n"
    )
    (out_dir / "data.js").write_text(head + "window.ZSB_R01_DATA = " + body + ";\n", encoding="utf-8")
    written.append("data.js")
    return written


def main() -> int:
    ap = argparse.ArgumentParser(description="ZSB-R01 offline catalog browser generator")
    src = ap.add_mutually_exclusive_group(required=True)
    src.add_argument("--repo", help="git repository holding the frozen mailbox commit")
    src.add_argument("--artifacts-dir", help="plain artifacts root (e.g. a reduced fixture); never stamps a frozen SHA")
    ap.add_argument("--mailbox-base", help="frozen mailbox commit to read artifacts from (required with --repo)")
    ap.add_argument("--out", required=True, help="output site directory")
    ns = ap.parse_args()

    if ns.repo and not ns.mailbox_base:
        ap.error("--mailbox-base is required with --repo")

    if ns.repo:
        kind = subprocess.run(
            ["git", "-C", ns.repo, "cat-file", "-t", ns.mailbox_base],
            capture_output=True, text=True,
        )
        if kind.returncode != 0 or kind.stdout.strip() != "commit":
            print(f"error: {ns.mailbox_base} is not a commit object in {ns.repo}", file=sys.stderr)
            return 2

    inp = Input(ns.repo, ns.mailbox_base, ns.artifacts_dir)
    payload, unavailable = collect(inp)
    out_dir = Path(ns.out)
    written = write_site(payload, out_dir, Path(__file__).resolve().parent)

    for name in written:
        print(f"wrote {out_dir / name}")
    for ds in ("a01", "a02", "a03", "a04"):
        state = "available" if payload["datasets"].get(ds) else "unavailable: " + "; ".join(unavailable.get(ds, []))
        print(f"dataset {ds}: {state}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
