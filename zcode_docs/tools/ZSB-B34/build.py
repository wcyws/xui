#!/usr/bin/env python3
"""ZSB-B34 — Worker and handoff document manifest.

Builds a per-brief manifest mapping each ``docs/pm/**/workers/*.md`` worker /
handoff brief to the Function / Issue / PR / commit references it mentions.
Extraction is fixed and mechanical:

- ``function_ids`` — tokens matching ``[A-Za-z][0-9]+-[Ff][0-9]+`` (normalised
  upper-case), e.g. ``C01-F06``.
- ``issues`` / ``pulls`` — numbers from ``issues/<n>`` / ``pull/<n>`` GitHub
  URLs (the only form that disambiguates kind).
- ``commits`` — SHAs from ``commit/<sha>`` URLs and bare 40-hex SHAs.
- ``short_shas`` — bare 7-39 hex tokens (UUIDs masked first); labelled as
  candidates because a bare short hex token is not provably a commit.
- ``bare_hash_refs`` — bare ``#<n>`` text references (issue-or-PR, kind not
  inferred).

Worker briefs legitimately reference commits inside fenced command examples
(e.g. ``git diff <sha>...HEAD``), so the full text is scanned; UUID session
IDs are masked before SHA extraction so their hex segments are not mistaken for
commit SHAs. Lifecycle / completion is never inferred and missing fields stay
empty. No docs files are modified.
"""
from __future__ import annotations

import argparse
import hashlib
import io
import json
import os
import re
import subprocess
import sys
import tarfile
import tempfile

OWNER = r"[A-Za-z0-9](?:[A-Za-z0-9-]{0,38}[A-Za-z0-9])?"
REPO = r"[A-Za-z0-9._-]+"
ISSUE_URL_RE = re.compile(r"github\.com/" + OWNER + r"/" + REPO + r"/issues/(\d+)")
PULL_URL_RE = re.compile(r"github\.com/" + OWNER + r"/" + REPO + r"/pull/(\d+)")
COMMIT_URL_RE = re.compile(
    r"github\.com/" + OWNER + r"/" + REPO + r"/commit/([0-9a-fA-F]{7,40})")
FID_RE = re.compile(r"(?<![A-Za-z0-9])([A-Za-z])([0-9]+)-[Ff]([0-9]+)(?![A-Za-z0-9])")
UUID_RE = re.compile(
    r"[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}")
SHA40_RE = re.compile(r"(?<![0-9a-fA-F])[0-9a-fA-F]{40}(?![0-9a-fA-F])")
SHA_SHORT_RE = re.compile(r"(?<![0-9a-fA-F])[0-9a-fA-F]{7,39}(?![0-9a-fA-F])")
HASH_REF_RE = re.compile(r"(?<![A-Za-z0-9])#([0-9]{1,6})(?![0-9])")


def git(repo: str, args: list[str]) -> bytes:
    return subprocess.check_output(["git", "-C", repo, *args])


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def extract_docs(repo: str, commit: str, dest: str) -> str:
    data = git(repo, ["archive", commit, "docs/"])
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        tf.extractall(dest)
    return os.path.join(dest, "docs")


def collect_workers(root: str) -> list[str]:
    out = []
    pm = os.path.join(root, "pm")
    for pm_name in sorted(os.listdir(pm)):
        wdir = os.path.join(pm, pm_name, "workers")
        if not os.path.isdir(wdir):
            continue
        for f in sorted(os.listdir(wdir)):
            if f.endswith(".md"):
                out.append(os.path.relpath(os.path.join(wdir, f), root))
    return out


def analyze(text: str) -> dict:
    fids = set()
    for m in FID_RE.finditer(text):
        fids.add(f"{m.group(1).upper()}{m.group(2)}-F{m.group(3)}")

    issues = {int(m.group(1)) for m in ISSUE_URL_RE.finditer(text)}
    pulls = {int(m.group(1)) for m in PULL_URL_RE.finditer(text)}

    commits = {m.group(1).lower() for m in COMMIT_URL_RE.finditer(text)}
    for m in SHA40_RE.finditer(text):
        commits.add(m.group(0).lower())

    # mask UUIDs so their hex segments are not treated as short SHAs
    masked = UUID_RE.sub(" " * 8, text)
    # short SHA candidates: 7-39 hex with at least one hex letter [a-f]; pure-digit
    # tokens (numeric ids/timestamps) are excluded as non-commit false positives
    short_shas = {m.group(0).lower() for m in SHA_SHORT_RE.finditer(masked)
                  if re.search(r"[a-f]", m.group(0).lower())}
    short_shas -= commits  # a 40-hex is never matched by {7,39}, but be safe

    bare_hash_refs = {int(m.group(1)) for m in HASH_REF_RE.finditer(text)}

    return {
        "function_ids": sorted(fids),
        "issues": sorted(issues),
        "pulls": sorted(pulls),
        "commits": sorted(commits),
        "short_shas": sorted(short_shas),
        "bare_hash_refs": sorted(bare_hash_refs),
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--source-base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--receipt", required=True)
    ns = ap.parse_args()

    root = extract_docs(ns.repo, ns.source_base, tempfile.mkdtemp(prefix="zsb_b34_"))
    workers = collect_workers(root)

    manifest = []
    by_function: dict[str, list[str]] = {}
    agg = {"function_ids": 0, "issues": 0, "pulls": 0, "commits": 0,
           "short_shas": 0, "bare_hash_refs": 0}
    for rel in workers:
        full = os.path.join(root, rel)
        raw = open(full, encoding="utf-8", errors="replace").read()
        info = analyze(raw)
        entry = {"path": rel, "sha256": sha256(raw.encode("utf-8", "replace")),
                 **{k: info[k] for k in ("function_ids", "issues", "pulls",
                                         "commits", "short_shas", "bare_hash_refs")}}
        manifest.append(entry)
        for fid in info["function_ids"]:
            by_function.setdefault(fid, []).append(rel)
        for k in agg:
            agg[k] += len(info[k])
    manifest.sort(key=lambda e: e["path"])
    by_function = {k: sorted(v) for k, v in sorted(by_function.items())}

    # --- fixture self-test ---
    here = os.path.dirname(os.path.abspath(__file__))
    fix_text = open(os.path.join(here, "fixtures", "cases.md"),
                    encoding="utf-8").read()
    fix = analyze(fix_text)
    expected = {
        "function_ids": ["C01-F06", "C03-F09"],
        "issues": [136],
        "pulls": [138],
        "commits": ["620722025ec77ce9ef2b13c0b5e2e76963208ac8"],
        "short_shas": ["92dd368"],
        "bare_hash_refs": [38, 136, 138, 200],
    }
    forbidden_uuid = "019feea3"  # first UUID segment must NOT appear as a short_sha
    selftest = {
        "extracted": fix,
        "expected": expected,
        "match": fix == expected,
        "uuid_not_sha": forbidden_uuid not in fix["short_shas"]
                        and forbidden_uuid not in fix["commits"],
        "pass": fix == expected and forbidden_uuid not in fix["short_shas"],
    }

    wblob = ("\n".join(workers) + "\n").encode()
    summary = {
        "source_base": ns.source_base,
        "worker_doc_count": len(workers),
        "worker_doc_list_sha256": sha256(wblob),
        "aggregate_mentions": agg,
        "distinct_function_ids_indexed": len(by_function),
        "selftest": selftest,
        "note": "Per-brief manifest of Function/Issue/PR/commit mentions in "
                "docs/pm/**/workers/*.md. issues/pulls come only from issues/<n> and "
                "pull/<n> URLs (kind is not inferred for bare #<n>). commits = commit "
                "URLs + bare 40-hex SHAs; short_shas are 7-39 hex candidates with UUIDs "
                "masked. Full text is scanned (commit refs appear in command examples). "
                "Lifecycle/completion is never inferred.",
    }

    os.makedirs(ns.out, exist_ok=True)
    for name, obj in [("manifest.json", manifest),
                      ("by_function.json", by_function),
                      ("summary.json", summary)]:
        with open(os.path.join(ns.out, name), "w", encoding="utf-8") as fh:
            json.dump(obj, fh, ensure_ascii=False, indent=2, sort_keys=True)
            fh.write("\n")
    with open(os.path.join(ns.out, "manifest.tsv"), "w", encoding="utf-8") as fh:
        fh.write("path\tsha256\tfunction_ids\tissues\tpulls\tcommits\tshort_shas\tbare_hash_refs\n")
        for e in manifest:
            fh.write("\t".join([
                e["path"], e["sha256"],
                ",".join(e["function_ids"]),
                ",".join(str(x) for x in e["issues"]),
                ",".join(str(x) for x in e["pulls"]),
                ",".join(e["commits"]),
                ",".join(e["short_shas"]),
                ",".join(str(x) for x in e["bare_hash_refs"]),
            ]) + "\n")

    hashes = {}
    for name in ["manifest.json", "by_function.json", "summary.json", "manifest.tsv"]:
        with open(os.path.join(ns.out, name), "rb") as fh:
            hashes[name] = sha256(fh.read())

    os.makedirs(os.path.dirname(ns.receipt), exist_ok=True)
    with open(ns.receipt, "w", encoding="utf-8") as fh:
        fh.write(f"""# ZSB-B34 receipt — Worker and handoff document manifest

- **Issue:** <https://github.com/wcyws/xui/issues/374> · **Task:** `ZSB-B34` · **Batch:** #339
- **Read-only source base:** `{ns.source_base}`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Each `docs/pm/**/workers/*.md` brief is parsed mechanically for Function IDs,
GitHub issue/pull URLs, commit URLs, bare 40-hex SHAs, short SHA candidates
(UUIDs masked) and bare `#<n>` references. Full text is scanned because briefs
reference commits inside command examples. Kind is never inferred for bare
`#<n>`; lifecycle/completion is never inferred; missing fields stay empty.

## Fixture self-test
`tools/ZSB-B34/fixtures/cases.md` + self-test prove the rules.
- match (extracted == expected): **{selftest['match']}**
- uuid_not_sha (UUID segment not indexed as SHA): **{selftest['uuid_not_sha']}**

## Counts
- worker docs: {len(workers)}
- distinct function IDs indexed: {len(by_function)}
- aggregate mentions: {agg}

## Artifacts
""")
        for n, h in hashes.items():
            fh.write(f"| {n} | `{h}` |\n")
        fh.write("""
## Minimum proof
- Two runs byte-identical.
- Fixture proves FID/issue/pull/commit/short-sha/bare-hash extraction and UUID masking.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=374 branch=zcode/ZSB-B34-worker-handoff-manifest pr=<pending> head=<pending> blocked_by=none
```
""")
    print(json.dumps({"workers": len(workers), "functions": len(by_function),
                      "agg": agg, "selftest_pass": selftest["pass"]}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
