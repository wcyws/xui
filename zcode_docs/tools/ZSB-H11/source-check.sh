#!/usr/bin/env bash
# ZSB-H11 source-check: verify the joined executable-provenance records in
# the committed (or given) commands_provenance.json against the frozen
# read-only source base 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# Coverage (files are fetched once each from the source-base git blobs via
# `git show <commit>:<path>`; nothing is read from the working tree, so the
# check works from any plain clone containing the commit):
#
#   * every joined path dossier: the path exists at the source base AND its
#     git blob sha1 equals the blob identity joined from the frozen inputs;
#   * every xnode CLI command (all 6): each dispatch case literal appears
#     quoted on the recorded dispatch file:line, and the recorded flagset /
#     flag declarations appear on their recorded lines;
#   * every file script (both): line 1 equals the declared shebang and
#     contains the declared interpreter program;
#   * npm records (representative + exhaustive absence proof): every
#     package-bin node_modules package path referenced by the joined npm
#     records is absent from the source base tracked tree, matching the
#     recorded no_g09_file_record join result.
#
# A representative table (one xnode CLI command, one npm script, one package
# bin, one file script) is printed for the issue's minimum source-check
# requirement. No command, script, bin or interpreter is executed.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<commands_provenance.json>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
DOC="${3:-$REPO/zcode_docs/artifacts/ZSB-H11/commands_provenance.json}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$DOC" << 'PY'
import json
import subprocess
import sys

repo, source, doc_path = sys.argv[1], sys.argv[2], sys.argv[3]

with open(doc_path, "r", encoding="utf-8") as fh:
    doc = json.load(fh)

failures = []

def git_show(path):
    proc = subprocess.run(
        ["git", "-C", repo, "show", "%s:%s" % (source, path)],
        capture_output=True,
    )
    if proc.returncode != 0:
        failures.append("%s missing at %s" % (path, source))
        return None
    return proc.stdout.decode("latin-1")

def git_ls_paths():
    proc = subprocess.run(
        ["git", "-C", repo, "ls-tree", "-r", "--name-only", source],
        capture_output=True, text=True,
    )
    if proc.returncode != 0:
        failures.append("cannot list tracked tree at %s" % source)
        return set()
    return set(l for l in proc.stdout.splitlines() if l)

# --- joined path dossiers: existence + blob sha1 identity -----------------
blobs = {}
for path, rec in sorted(doc["files"].items()):
    raw = git_show(path)
    if raw is None:
        continue
    import hashlib
    sha1 = hashlib.sha1(
        b"blob %d\0" % len(raw.encode("latin-1"))
        + raw.encode("latin-1")
    ).hexdigest()
    declared = rec["g09_b01_tree"]["object_sha"]
    blobs[path] = raw.split("\n")
    if sha1 != declared:
        failures.append(
            "%s blob sha1 at %s is %s, joined identity %s"
            % (path, source, sha1, declared))

# --- xnode CLI commands: dispatch/flagset/flag positions ------------------
cli_checks = 0
for cmd in doc["cli"]["commands"]:
    disp = cmd["dispatch"]
    lines = blobs.get(disp["file"])
    if lines is None:
        continue
    text = lines[disp["line"] - 1] if 0 < disp["line"] <= len(lines) else ""
    for lit in disp["case_literals"]:
        cli_checks += 1
        if '"%s"' % lit not in text:
            failures.append(
                "dispatch literal %r not on %s:%d (line: %r)"
                % (lit, disp["file"], disp["line"], text.strip()))
    fs = cmd["flagset"]
    if fs is not None:
        cli_checks += 1
        ftext = blobs[fs["file"]][fs["line"] - 1]
        needle = fs["name"] if fs["name"] else "command"
        if needle not in ftext:
            failures.append(
                "flagset declaration %r not on %s:%d (line: %r)"
                % (needle, fs["file"], fs["line"], ftext.strip()))
    for fl in cmd["flags"]:
        cli_checks += 1
        ftext = blobs[fl["file"]][fl["line"] - 1]
        if '"%s"' % fl["name"] not in ftext:
            failures.append(
                "flag %r not on %s:%d (line: %r)"
                % (fl["name"], fl["file"], fl["line"], ftext.strip()))

# --- file scripts: shebang + interpreter -----------------------------------
script_checks = 0
for rec in doc["file_scripts"]["files"]:
    lines = blobs.get(rec["path"])
    if lines is None:
        continue
    script_checks += 1
    if lines[0] != rec["shebang"]:
        failures.append(
            "%s line 1 is %r, declared shebang %r"
            % (rec["path"], lines[0], rec["shebang"]))
    if rec["interpreter"]["program"] not in lines[0]:
        failures.append(
            "%s line 1 lacks interpreter %r"
            % (rec["path"], rec["interpreter"]["program"]))

# --- npm records: node_modules package paths absent from the source tree --
tracked = git_ls_paths()
bin_checks = 0
for rec in doc["npm_scripts"]["bins"]:
    bin_checks += 1
    pkg = rec["package"]
    if pkg in tracked:
        failures.append(
            "bin %r package path %s IS tracked at %s; recorded join %r"
            % (rec["binary"], pkg, source,
               rec["package_path_provenance"]["join"]))
    if rec["package_path_provenance"]["join"] != "no_g09_file_record":
        failures.append("bin %r join result not reproduced" % rec["binary"])
for rec in doc["npm_scripts"]["scripts"]:
    if rec["repo_path_provenance"]["join"] != "no_declared_repo_path":
        failures.append("npm script %r provenance join unexpected" % rec["name"])

print("source base: %s" % source)
print("joined path dossiers verified (exists + blob sha1): %d"
      % len(doc["files"]))
print("cli position checks: %d" % cli_checks)
print("file script shebang checks: %d" % script_checks)
print("npm bin package-path checks: %d" % bin_checks)
print("tracked paths at source base: %d" % len(tracked))
print("failures: %d" % len(failures))
for why in failures[:20]:
    print("  FAIL %s" % why)
if failures:
    sys.exit(1)

print()
print("representative records (xnode CLI / npm script / package bin / file script):")
cmd = doc["cli"]["commands"][0]
d = cmd["dispatch"]
nav = cmd["path_provenance"][cmd["paths"][0]]
print("  cli command   %s -> %s:%d -> %s"
      % (cmd["name"], d["file"], d["line"],
         blobs[d["file"]][d["line"] - 1].strip()))
print("                path provenance %s: blob %s last-touch %s commit_join=%s pr=%s(%s)"
      % (nav["path"], nav["blob_sha1"][:12], nav["last_touch_commit_sha"][:12],
         nav["commit_join"], nav["pr"], nav["pr_resolution"]))
scr = doc["npm_scripts"]["scripts"][0]
print("  npm script    %s = %r -> repo_path_provenance=%s"
      % (scr["name"], scr["command"], scr["repo_path_provenance"]["join"]))
binr = next(b for b in doc["npm_scripts"]["bins"] if b["usage_count"] > 0)
print("  package bin   %s -> %s -> package_path_provenance=%s (used_by=%s)"
      % (binr["binary"], binr["package"],
         binr["package_path_provenance"]["join"],
         ",".join(binr["used_by_scripts"])))
fsr = doc["file_scripts"]["files"][0]
fnav = fsr["path_provenance"]
print("  file script   %s -> line1 %r -> %s blob %s last-touch %s commit_join=%s"
      % (fsr["path"], fsr["shebang"], fnav["file_join"],
         fnav["blob_sha1"][:12], fnav["last_touch_commit_sha"][:12],
         fnav["commit_join"]))
print("SOURCE-CHECK PASS")
PY
