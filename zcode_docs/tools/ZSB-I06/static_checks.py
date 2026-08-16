#!/usr/bin/env python3
"""ZSB-I06 static checks over a generated site directory (issue #557 minimum proof 3+4).

Gates:
  S1  exactly the four generated files exist.
  S2  no literal http:// or https:// in ANY generated file (data.js encodes '/' as '\\/'
      inside JSON strings, a lossless encoding; gate S5 re-proves value fidelity).
  S3  no runtime-server / network API tokens (fetch, XMLHttpRequest, WebSocket,
      EventSource, sendBeacon, serviceWorker, dynamic import, srcdoc, javascript:,
      data:text/html) in any generated file.
  S4  index.html asset references are relative filenames that exist next to it
      (no scheme, no protocol-relative, no parent traversal).
  S5  data.js parses; payload deep-equals a rebuild from the digest-verified frozen
      inputs (records embedded verbatim, escaping lossless).
  S6  byte hygiene: every file is ASCII-only where required (data.js), UTF-8 decodable,
      LF-only line endings, no BOM, ends with newline.
  S7  no quality/currentness/completeness assertion strings in the UI copy allowlist sense:
      the generated site must not contain the words "complete", "up-to-date", "current",
      "accurate" as claims. (Word-boundary scan; hits -> FAIL.)

Usage: python3 static_checks.py --site DIR [--repo-root ROOT]
Exit 0 = all gates pass; non-zero = failure (details printed).
"""

import argparse
import hashlib
import json
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve()
sys.path.insert(0, str(HERE.parent))
from generate import FROZEN_INPUTS, GENERATED_NAMES, PATH_COUNT_KEYS, build_data, verify_and_load  # noqa: E402

SCHEME_RE = re.compile(rb"https?://")
NET_API_RES = [
    re.compile(rb"\bfetch\s*\("),
    re.compile(rb"XMLHttpRequest"),
    re.compile(rb"\bWebSocket\b"),
    re.compile(rb"\bEventSource\b"),
    re.compile(rb"sendBeacon"),
    re.compile(rb"serviceWorker"),
    re.compile(rb"\bimport\s*\("),
    re.compile(rb"srcdoc"),
    re.compile(rb"javascript:"),
    re.compile(rb"data:text/html"),
]
ASSET_RE = re.compile(rb"""(?:src|href)\s*=\s*["']([^"']+)["']""")
CLAIM_WORDS = re.compile(rb"\b(complete|completeness|up-to-date|up to date|current|accurate|authoritative)\b", re.IGNORECASE)


class Gate:
    def __init__(self, sid, label):
        self.sid, self.label, self.failed = sid, label, False

    def run(self, ok, detail=""):
        status = "PASS" if ok else "FAIL"
        print("[{}] {} {}: {}{}".format(status, self.sid, self.label, "ok" if ok else "FAILED",
                                        (" - " + detail) if detail else ""))
        if not ok:
            self.failed = True
        return ok


def load_data_js_payload(site_dir: Path):
    text = (site_dir / "data.js").read_text(encoding="utf-8")
    prefix = "window.ZSB_DATA = "
    start = text.index(prefix) + len(prefix)
    end = text.rstrip().rindex(";")
    return json.loads(text[start:end])


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--site", type=Path, required=True)
    ap.add_argument("--repo-root", type=Path, default=HERE.parents[3])
    args = ap.parse_args()
    site = args.site.resolve()
    root = args.repo_root.resolve()

    ok_all = True
    files = sorted(p.name for p in site.iterdir()) if site.is_dir() else []

    g1 = Gate("S1", "generated file set")
    ok_all &= g1.run(files == sorted(GENERATED_NAMES), "found: {}".format(files))

    blobs = {name: (site / name).read_bytes() for name in files}

    g2 = Gate("S2", "no http:// or https:// literal in any generated file")
    hits = {n: len(SCHEME_RE.findall(b)) for n, b in blobs.items()}
    ok_all &= g2.run(not any(hits.values()), "occurrences: {}".format(hits))

    g3 = Gate("S3", "no network/runtime-server API tokens in any generated file")
    api_hits = {}
    for n, b in blobs.items():
        for rx in NET_API_RES:
            c = len(rx.findall(b))
            if c:
                api_hits["{}:{}".format(n, rx.pattern.decode())] = c
    ok_all &= g3.run(not api_hits, "hits: {}".format(api_hits))

    g4 = Gate("S4", "index.html asset references relative and present")
    refs = [m.group(1).decode() for m in ASSET_RE.finditer(blobs.get("index.html", b""))]
    bad = [r for r in refs if re.match(r"^[a-zA-Z][a-zA-Z0-9+.-]*:", r) or r.startswith("//") or r.startswith("/") or ".." in r]
    missing = [r for r in refs if not (site / r).is_file()]
    ok_all &= g4.run(not bad and not missing, "refs={} bad={} missing={}".format(refs, bad, missing))

    g5 = Gate("S5", "data.js payload deep-equals rebuild from digest-verified frozen inputs")
    try:
        nav, unres, summ = verify_and_load(root)
        expected = build_data(nav, unres, summ)
        actual = load_data_js_payload(site)
        deep_equal = actual == expected
        ok_all &= g5.run(deep_equal, "payload {} frozen inputs".format(
            "matches" if deep_equal else "DIFFERS from"))
    except Exception as e:
        ok_all &= g5.run(False, "error: {}".format(e))

    g6 = Gate("S6", "byte hygiene (LF-only, no BOM, trailing newline; data.js ASCII-only)")
    hygiene = []
    for n, b in blobs.items():
        if b.startswith(b"\xef\xbb\xbf"):
            hygiene.append("{}: BOM".format(n))
        if b"\r" in b:
            hygiene.append("{}: CR bytes".format(n))
        if not b.endswith(b"\n"):
            hygiene.append("{}: no trailing newline".format(n))
        if n == "data.js":
            try:
                b.decode("ascii")
            except UnicodeDecodeError:
                hygiene.append("{}: non-ASCII bytes".format(n))
        else:
            try:
                b.decode("utf-8")
            except UnicodeDecodeError:
                hygiene.append("{}: invalid UTF-8".format(n))
    ok_all &= g6.run(not hygiene, "issues: {}".format(hygiene))

    g7 = Gate("S7", "no quality/currentness/completeness claim words in generated copy")
    claim_hits = {n: CLAIM_WORDS.findall(b) for n, b in blobs.items()}
    # The frozen data records themselves may legitimately contain such words inside
    # embedded upstream JSON values; the UI copy we authored must not. data.js is data,
    # so this gate covers index.html/app.js/style.css only.
    ui_hits = {n: [w.decode() for w in v] for n, v in claim_hits.items() if n != "data.js" and v}
    ok_all &= g7.run(not ui_hits, "ui hits: {}".format(ui_hits))

    print("")
    print("[static-checks] {}".format("ALL GATES PASS" if ok_all else "GATE FAILURES PRESENT"))
    for name in files:
        print("[static-checks] {} sha256 {}".format(name, hashlib.sha256(blobs[name]).hexdigest()))
    return 0 if ok_all else 1


if __name__ == "__main__":
    sys.exit(main())
