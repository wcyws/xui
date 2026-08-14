#!/usr/bin/env python3
"""ZSB-B05 fixture / golden / testdata manifest generator.

Reads a frozen read-only Git source base via git plumbing only and emits a
deterministic manifest of reusable test material:

  1. fixture_data rows: every tracked file that is reusable test DATA
     (lives under a testdata/fixture(s) component, or has a *.golden /
     *_golden / golden_ / *fixture* basename), EXCLUDING test SOURCE files
     (*_test.go / *_test.ts / *_test.tsx / *_test.js / test_*.py / *_test.py).
     Recorded as: path  git_blob  size  sha256  category

  2. reference_map: for each fixture basename, every tracked file whose
     content contains that basename as a literal substring (mechanical,
     uninterpreted). Format: fixture=<bn>\treference=<path>

  3. testdata_token_references: every tracked file whose content contains the
     literal token "testdata" (directory-join references).

Fixed rules only; zero references are recorded as an uninterpreted fact, not a
judgment. Deterministic: output depends only on the frozen source base SHA; no
timestamps / absolute paths / env data; every line rstripped; ends with one
newline.
"""

from __future__ import annotations

import argparse
import hashlib
import os
import re
import subprocess
import sys

SOURCE_BASE = "f6f51dc66ed19dd08b32d64231741a7752e895d3"

# Default repo / output are derived from this script's own location (never a
# host-specific absolute path): generate.py lives at
# <repo>/zcode_docs/tools/ZSB-B05/generate.py, so the repo root is three levels up.
_SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
_DEFAULT_REPO = os.path.dirname(os.path.dirname(os.path.dirname(_SCRIPT_DIR)))

TEST_SOURCE_RE = re.compile(
    r"(_test\.go|_test\.ts|_test\.tsx|_test\.js|_test\.py|test_.*\.py)$"
)


def git(args: list[str], repo: str) -> bytes:
    return subprocess.run(
        ["git", "-C", repo] + args, check=True, capture_output=True
    ).stdout


def ls_tree(repo: str) -> list[tuple[str, str, int]]:
    out = git(["ls-tree", "-rl", SOURCE_BASE], repo).decode("utf-8", "surrogateescape")
    rows: list[tuple[str, str, int]] = []
    for line in out.splitlines():
        meta, _, path = line.partition("\t")
        if not path:
            continue
        parts = meta.split()
        if len(parts) < 3 or parts[1] != "blob":
            continue
        blob = parts[2]
        size = int(parts[-1]) if parts[-1].lstrip("-").isdigit() else 0
        rows.append((path, blob, size))
    rows.sort(key=lambda r: r[0])
    return rows


def blob_bytes(blob_sha: str, repo: str) -> bytes:
    return git(["cat-file", "-p", blob_sha], repo)


def is_test_source(path: str) -> bool:
    return bool(TEST_SOURCE_RE.search(path))


def fixture_category(path: str) -> str:
    components = path.split("/")
    base = components[-1]
    low = base.lower()
    cats: list[str] = []
    if "golden" in low:
        cats.append("golden")
    if any(c.lower() in {"testdata", "fixtures", "fixture"} for c in components):
        cats.append("testdata" if "testdata" in [c.lower() for c in components] else "fixture")
    if "testdata" in low:
        cats.append("testdata")
    if "fixture" in low:
        cats.append("fixture")
    # de-dup preserve order
    seen: set[str] = set()
    uniq: list[str] = []
    for c in cats:
        if c not in seen:
            seen.add(c)
            uniq.append(c)
    return ",".join(uniq) if uniq else "-"


def is_fixture_data(path: str) -> bool:
    components = path.split("/")
    base = components[-1]
    low = base.lower()
    under = any(c.lower() in {"testdata", "fixtures", "fixture"} for c in components)
    name_hit = (
        low.endswith(".golden")
        or "_golden" in low
        or "golden_" in low
        or "fixture" in low
        or "testdata" in low
    )
    return bool((under or name_hit))


def parse_args() -> argparse.Namespace:
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument(
        "--repo",
        default=_DEFAULT_REPO,
        help="Git repository path for read-only plumbing "
        "(default: derived from this script's location).",
    )
    p.add_argument(
        "--out",
        default=None,
        help="Output manifest path "
        "(default: <repo>/zcode_docs/artifacts/ZSB-B05/fixture_golden_testdata_manifest.tsv).",
    )
    return p.parse_args()


def main() -> int:
    args = parse_args()
    repo = args.repo
    out_path = args.out or os.path.join(
        repo, "zcode_docs", "artifacts", "ZSB-B05", "fixture_golden_testdata_manifest.tsv"
    )
    rows = ls_tree(repo)
    # cache decoded content for reference scanning
    content: dict[str, bytes] = {}
    for path, blob, _ in rows:
        content[path] = blob_bytes(blob, repo)

    fixture_paths = [p for (p, _, _) in rows if is_fixture_data(p) and not is_test_source(p)]
    fixture_paths.sort()

    lines: list[str] = []
    lines.append("# ZSB-B05 fixture/golden/testdata manifest")
    lines.append(f"# source_base={SOURCE_BASE}")
    lines.append("# generator=zcode_docs/tools/ZSB-B05/generate.py")
    lines.append("# rules=fixture data = under testdata/fixtures/ component OR *.golden/*_golden/golden_/*fixture*/*testdata* basename, excluding *_test.* / test_*.py source; references are literal-substring matches (uninterpreted)")
    lines.append("# fixture_data columns=path\tgit_blob\tsize\tsha256\tcategory")
    lines.append("# fixture_data")

    for p in fixture_paths:
        blob = next(b for (pp, b, _) in rows if pp == p)
        size = next(s for (pp, _, s) in rows if pp == p)
        data = content[p]
        sha256 = hashlib.sha256(data).hexdigest()
        cat = fixture_category(p)
        lines.append("\t".join([p, blob, str(size), sha256, cat]))

    # reference_map: per fixture basename, files whose content contains basename
    lines.append("# reference_map")
    zero_ref: list[str] = []
    for fp in fixture_paths:
        bn = fp.split("/")[-1]
        refs = [
            other
            for other in content
            if other != fp and bn.encode("utf-8", "surrogateescape") in content[other]
        ]
        refs.sort()
        if not refs:
            zero_ref.append(bn)
            lines.append(f"fixture={bn}\treference=(none)")
        else:
            for r in refs:
                lines.append(f"fixture={bn}\treference={r}")

    # testdata token references
    lines.append("# testdata_token_references")
    tok_refs = sorted(o for o in content if b"testdata" in content[o])
    for r in tok_refs:
        lines.append(f"testdata_token_reference={r}")
    if not tok_refs:
        lines.append("testdata_token_reference=(none)")

    # summary
    lines.append("# summary")
    lines.append(f"# fixture_data_count={len(fixture_paths)}")
    lines.append(f"# reference_files_total={len(set(r for fp in fixture_paths for r in ([o for o in content if o != fp and fp.split('/')[-1].encode() in content[o]])))}")
    lines.append(f"# zero_reference_fixtures={len(zero_ref)}")
    for z in zero_ref:
        lines.append(f"# zero_reference_fixture={z}")
    lines.append(f"# testdata_token_reference_count={len(tok_refs)}")

    body = "".join(line.rstrip() + "\n" for line in lines)
    with open(out_path, "w", encoding="utf-8", newline="\n") as f:
        f.write(body)
    print(f"fixture_data_count={len(fixture_paths)} zero_reference_fixtures={len(zero_ref)} testdata_token_refs={len(tok_refs)}")
    print("artifact_sha256=" + hashlib.sha256(body.encode("utf-8")).hexdigest())
    return 0


if __name__ == "__main__":
    sys.exit(main())
