#!/usr/bin/env bash
# ZSB-I04 source-check at the frozen read-only source base 64499dfa.
#
# Representative docs/source/CLI/script checks: every expectation is pulled
# from the three frozen input blobs at the mailbox commit (never hardcoded,
# never from a mutable working tree) and compared against the git blobs of
# the read-only source base 64499dfa7abd49c73d9ecd6303c161071d4614cb.
# Nothing is checked out and nothing is executed from the repo; the source
# base is only read via `git show` / `git cat-file` / `git ls-tree`.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<mailbox-commit>]
set -uo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
MAILBOX="${2:-4c1132bbde7e53c1d1a878986e899f23442e7c33}"
BASE="64499dfa7abd49c73d9ecd6303c161071d4614cb"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

REPO="$REPO" MAILBOX="$MAILBOX" BASE="$BASE" python3 - <<'PY'
import os, subprocess, sys

repo = os.environ["REPO"]; mailbox = os.environ["MAILBOX"]; base = os.environ["BASE"]
results = []

def git(*args, data=None):
    p = subprocess.run(["git", "-C", repo, *args], capture_output=True, input=data)
    return p.returncode, p.stdout, p.stderr

def blob(commit, path):
    rc, out, _ = git("show", "%s:%s" % (commit, path))
    if rc != 0:
        return None
    return out

def record(name, ok, detail=""):
    results.append((name, 0 if ok else 1, detail))

# ---- frozen inputs straight from the mailbox commit ----
inputs = {}
for task, path in [
    ("ZSB-G08", "zcode_docs/artifacts/ZSB-G08/docs_navigation.json"),
    ("ZSB-H10", "zcode_docs/artifacts/ZSB-H10/declarations_provenance.json"),
    ("ZSB-H11", "zcode_docs/artifacts/ZSB-H11/commands_provenance.json"),
]:
    raw = blob(mailbox, path)
    if raw is None:
        print("FAIL input %s missing from mailbox %s" % (path, mailbox))
        sys.exit(1)
    inputs[task] = __import__("json").loads(raw)
g, h10, h11 = inputs["ZSB-G08"], inputs["ZSB-H10"], inputs["ZSB-H11"]

# ---- 1. existence of every G08/H10-anchored path at the source base ----
paths = sorted(set(g["paths"])
               | {a["path"] for a in g["repo_assets"]}
               | {v["canonical"]["position"]["file"] for v in h10["declarations"].values()})
inp = ("\n".join(base + ":" + p for p in paths)).encode()
rc, out, _ = git("cat-file", "--batch-check=%(objectname) %(objecttype)", data=inp)
lines = out.decode().strip().split("\n")
missing = [p for p, r in zip(paths, lines) if "missing" in r]
record("existence: %d G08/H10-anchored paths at %s" % (len(paths), base[:8]),
       not missing, "missing: %s" % missing[:5])

# ---- 2. H11 blob identity + mode for all four joined paths ----
for p, rec in sorted(h11["files"].items()):
    rc, out, _ = git("ls-tree", base, "--", p)
    parts = out.decode().split()
    ok = (rc == 0 and len(parts) >= 3
          and parts[0] == rec["g09_b01_tree"]["mode"]
          and parts[2] == rec["g10_declared_blob_sha1"])
    record("blob+mode: %s == %s %s" % (p, rec["g09_b01_tree"]["mode"],
                                       rec["g10_declared_blob_sha1"][:12]), ok)

# ---- 3. H10 declaration positions (source spot checks) ----
for key in ["github.com/wcyws/xui/cmd/xnode||cmdBootstrap|func|cmd/xnode/bootstrap.go:32:6",
            "github.com/wcyws/xui/cmd/xnode||main|func|cmd/xnode/version.go:40:6"]:
    d = h10["declarations"][key]
    pos = d["canonical"]["position"]
    content = blob(base, pos["file"])
    ok = False
    if content is not None:
        text_lines = content.decode("utf-8", "replace").split("\n")
        if pos["line"] <= len(text_lines):
            line = text_lines[pos["line"] - 1]
            ok = line[pos["column"] - 1:].startswith(d["canonical"]["name"])
    record("declaration: %s at %s:%d:%d" % (d["canonical"]["name"], pos["file"],
                                             pos["line"], pos["column"]), ok)

# ---- 4. CLI dispatch case literal (H11) ----
cmd = next(c for c in h11["cli"]["commands"] if c["name"] == "bootstrap")
disp = cmd["dispatch"]
content = blob(base, disp["file"])
ok = False
if content is not None:
    text_lines = content.decode("utf-8", "replace").split("\n")
    literal = '"%s"' % disp["canonical"]
    ok = (disp["line"] <= len(text_lines)
          and literal in text_lines[disp["line"] - 1])
record("cli dispatch: %s %s at %s:%d" % (h11["cli"]["binary"], disp["canonical"],
                                         disp["file"], disp["line"]), ok)

# ---- 5. file-script shebangs (H11) ----
for fs in sorted(h11["file_scripts"]["files"], key=lambda x: x["path"]):
    content = blob(base, fs["path"])
    ok = content is not None and content.decode("utf-8", "replace").split("\n")[0] == fs["shebang"]
    record("shebang: %s line 1 == %s" % (fs["path"], fs["shebang"]), ok)

# ---- 6. docs heading (G08) ----
headings = sorted(g["paths"]["docs/README.md"]["headings"], key=lambda h: h["line"])
h0 = headings[0]
content = blob(base, "docs/README.md")
ok = content is not None and \
    content.decode("utf-8", "replace").split("\n")[h0["line"] - 1] == h0["raw"]
record("docs heading: docs/README.md line %d == %r" % (h0["line"], h0["raw"]), ok)

# ---- 7. repo asset identity (G08) ----
asset = g["repo_assets"][0]
import hashlib
content = blob(base, asset["path"])
ok = content is not None and len(content) == asset["bytes"] and \
    hashlib.sha256(content).hexdigest() == asset["sha256"]
record("repo asset: %s == %d bytes sha256 %s" % (asset["path"], asset["bytes"],
                                                 asset["sha256"][:12]), ok)

for name, rc, detail in results:
    print(("PASS " if rc == 0 else "FAIL ") + name + ((" " + detail) if rc and detail else ""))
sys.exit(0 if all(rc == 0 for _, rc, _ in results) else 1)
PY
rc=$?
# the python block already printed per-check lines; summarize here
if [ $rc -eq 0 ]; then
  echo "source-check: ALL CHECKS PASSED at ${BASE:0:8}"
else
  echo "source-check: FAILURES at ${BASE:0:8}"
fi
exit $rc
