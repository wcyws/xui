#!/usr/bin/env bash
# ZSB-H08 source-check: verify every async/promise/timer fact position and
# every attached ZSB-G07 identity position in the committed (or given)
# web_async.json against the frozen read-only source base
# 64499dfa7abd49c73d9ecd6303c161071d4614cb.
#
# Checks (all read from the source-base git blobs via `git show`; nothing
# is read from the working tree, so the check works from any plain clone
# containing the commit):
#
#   1. fact positions: for every ZSB-F11 fact the expected source token sits
#      at the recorded module:line:column — 'await' for awaits, the callee
#      name for timers, 'new Promise' for promise ops, the verbatim type
#      text for promise type references, and for async callables the 'async'
#      modifier within the declaration header that carries the recorded
#      name (or at the column for anonymous arrows).
#   2. identity positions: every attached export / hook definition / hook
#      call / position-line export / type identity declares its name at the
#      recorded module:line (identifier boundaries on both sides).
#   3. module bytes: every fact-bearing module's blob sha256 at the source
#      base equals the hash recorded in the module attachment (the ZSB-F11
#      input hash), so every position resolves at exactly the frozen bytes.
#   4. local lookalikes: no declaration named Promise/setTimeout/setInterval/
#      clearTimeout/clearInterval exists anywhere under web/src at the
#      source base (reconciles the empty ZSB-F11 local_lookalike_declarations
#      and lookalike_exclusions sections).
#   5. token census (printed evidence): code-token counts of 'async',
#      'await', 'new Promise' and timer calls in the fact-bearing modules
#      (comment-prefixed lines excluded) equal the ZSB-F11 family counts.
#
# Usage:
#   ./source-check.sh [<repo-root>] [<source-commit>] [<web_async.json>]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${1:-$(cd "$TOOL_DIR/../../.." && pwd)}"
SOURCE="${2:-64499dfa7abd49c73d9ecd6303c161071d4614cb}"
DOC="${3:-$REPO/zcode_docs/artifacts/ZSB-H08/web_async.json}"

command -v python3 >/dev/null || { echo "python3 not found" >&2; exit 1; }

python3 - "$REPO" "$SOURCE" "$DOC" << 'PY'
import hashlib
import json
import re
import subprocess
import sys

repo, source, doc_path = sys.argv[1], sys.argv[2], sys.argv[3]

with open(doc_path, "r", encoding="utf-8") as fh:
    doc = json.load(fh)

IDENT_TAIL = set(
    "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_$"
)
TIMER_NAMES = ("setTimeout", "setInterval", "clearTimeout", "clearInterval")
WORD = {w: re.compile(r"\b%s\b" % re.escape(w)) for w in (
    "async", "await", "new", "Promise") + TIMER_NAMES}

blobs = {}


def fetch(path):
    if path not in blobs:
        proc = subprocess.run(
            ["git", "-C", repo, "show", "%s:%s" % (source, path)],
            capture_output=True,
        )
        if proc.returncode != 0:
            print("SOURCE-CHECK FAIL: %s missing at %s" % (path, source))
            sys.exit(1)
        blobs[path] = {
            "sha256": hashlib.sha256(proc.stdout).hexdigest(),
            "lines": proc.stdout.decode("latin-1").split("\n"),
        }
    return blobs[path]


def ident_at(path, line, column, name):
    """Exact identifier `name` at 1-based line/column with boundaries."""
    lines = fetch(path)["lines"]
    if line < 1 or line > len(lines):
        return "line %d out of range" % line
    text = lines[line - 1]
    start, end = column - 1, column - 1 + len(name)
    if text[start:end] != name:
        return "expected %r at %s:%d:%d, found %r" % (
            name, path, line, column, text[start:end])
    if start > 0 and text[start - 1] in IDENT_TAIL:
        return "identifier boundary before name at %s:%d:%d" % (
            path, line, column)
    if end < len(text) and text[end] in IDENT_TAIL:
        return "identifier boundary after name at %s:%d:%d" % (
            path, line, column)
    return None


def name_on_line(path, line, name):
    """Whole-word `name` occurs on the 1-based line (boundaries checked)."""
    lines = fetch(path)["lines"]
    if line < 1 or line > len(lines):
        return "line %d out of range" % line
    text = lines[line - 1]
    for m in re.finditer(r"\b%s\b" % re.escape(name), text):
        if (m.start() == 0 or text[m.start() - 1] not in IDENT_TAIL) and \
                (m.end() >= len(text) or text[m.end()] not in IDENT_TAIL):
            return None
    return "name %r not found on %s:%d" % (name, path, line)


failures = []
fact_positions = 0
identity_positions = 0
module_hash_checks = 0
families = {sec: 0 for sec in doc["facts"]}

IDENTITY_KINDS = ("export", "position_line_export", "hook_definition", "type")

for section in doc["facts"]:
    for entry in doc["facts"][section]:
        fact = entry["fact"]
        families[section] += 1
        att = entry["attachments"]
        g07_path = "web/" + fact["module"]

        # 3. module bytes equal the producer-declared input hash
        module_hash_checks += 1
        got_hash = fetch(g07_path)["sha256"]
        if got_hash != att["module"]["sha256"]:
            failures.append((
                fact["key"],
                "module blob sha256 %s != attachment %s"
                % (got_hash, att["module"]["sha256"]),
            ))
            continue

        # 1. fact position
        lines = fetch(g07_path)["lines"]
        text = lines[fact["line"] - 1] if fact["line"] <= len(lines) else ""
        fact_positions += 1
        why = None
        if section == "awaits":
            why = ident_at(g07_path, fact["line"], fact["column"], "await")
        elif section == "timers":
            why = ident_at(g07_path, fact["line"], fact["column"],
                           fact["kind"])
        elif section == "promise_ops":
            why = ident_at(g07_path, fact["line"], fact["column"], "new")
            if why is None:
                rest = text[fact["column"] + 2:].lstrip()
                if not rest.startswith(fact["name"]):
                    why = "expected %r after 'new' at %s:%d:%d" % (
                        fact["name"], g07_path, fact["line"], fact["column"])
        elif section == "promise_type_references":
            seg = text[fact["column"] - 1:
                       fact["column"] - 1 + len(fact["verbatim"])]
            if seg != fact["verbatim"]:
                why = "expected verbatim %r at %s:%d:%d, found %r" % (
                    fact["verbatim"], g07_path, fact["line"], fact["column"],
                    seg)
        elif section == "async_callables":
            start = fact["column"] - 1
            if fact.get("name") is None:
                if not text[start:].startswith("async"):
                    why = "expected 'async' arrow at %s:%d:%d" % (
                        g07_path, fact["line"], fact["column"])
            else:
                m = WORD["async"].search(text, start)
                name_m = re.search(
                    r"\b%s\b" % re.escape(fact["name"]), text)
                if m is None or name_m is None or name_m.start() < m.start():
                    why = "expected 'async %s' header at %s:%d:%d" % (
                        fact["name"], g07_path, fact["line"], fact["column"])
        if why:
            failures.append((fact["key"], why))

        # 2. attached identity positions
        for kind in IDENTITY_KINDS:
            ident = att.get(kind)
            if ident is None:
                continue
            key_field = "canonical_key" if kind.startswith(
                "position") or kind == "export" else "key"
            name = ident[key_field].split("::")[-1]
            identity_positions += 1
            why = name_on_line(g07_path, ident["line"], name)
            if why:
                failures.append((fact["key"], "%s identity: %s" % (kind, why)))
        call = att.get("hook_call")
        if call is not None:
            identity_positions += 1
            why = name_on_line(g07_path, call["line"], call["call_name"])
            if why:
                failures.append((fact["key"], "hook_call identity: %s" % why))
        eac = att.get("enclosing_async_callable")
        if eac is not None:
            identity_positions += 1  # position verified in its own family

print("source base: %s" % source)
print("files fetched: %d" % len(blobs))
print("fact positions checked: %d" % fact_positions)
print("identity positions checked: %d" % identity_positions)
print("module blob hash checks: %d" % module_hash_checks)
print("failures: %d" % len(failures))
for key, why in failures[:20]:
    print("  FAIL %s: %s" % (key, why))
if failures:
    sys.exit(1)

# 4. local lookalike scan across ALL web/src files at the source base
proc = subprocess.run(
    ["git", "-C", repo, "ls-tree", "-r", "--name-only", source, "web/src"],
    capture_output=True, text=True,
)
lookalikes = []
for path in sorted(proc.stdout.split("\n")):
    if not path:
        continue
    for i, line in enumerate(fetch(path)["lines"], 1):
        m = re.match(
            r"\s*(?:export\s+)?(?:const|let|var|function|class|type|"
            r"interface|enum)\s+"
            r"(Promise|setTimeout|setInterval|clearTimeout|clearInterval)\b",
            line,
        )
        if m:
            lookalikes.append((path, i, m.group(1)))
print("local lookalike declarations under web/src at %s: %d"
      % (source, len(lookalikes)))
for item in lookalikes:
    print("  LOOKALIKE %s" % (item,))
if lookalikes:
    sys.exit(1)

# 5. token census in the fact-bearing modules (comment-prefixed lines out)
census = {"async": 0, "await": 0, "new Promise": 0, "timer_calls": 0}
for path in sorted(blobs):
    for line in blobs[path]["lines"]:
        stripped = line.strip()
        if stripped.startswith("//") or stripped.startswith("/*") \
                or stripped.startswith("*"):
            continue
        census["async"] += len(WORD["async"].findall(line))
        census["await"] += len(WORD["await"].findall(line))
        census["new Promise"] += len(re.findall(r"\bnew\s+Promise\b", line))
        for name in TIMER_NAMES:
            census["timer_calls"] += len(re.findall(r"\b%s\s*\(" % name, line))
expected = {
    "async": families["async_callables"],
    "await": families["awaits"],
    "new Promise": families["promise_ops"],
    "timer_calls": families["timers"],
}
print("token census (fact-bearing modules, comment lines excluded):")
ok = True
for kind in sorted(census):
    match = census[kind] == expected[kind]
    ok = ok and match
    print("  %-12s source=%d zsb_f11_records=%d %s"
          % (kind, census[kind], expected[kind],
             "MATCH" if match else "MISMATCH"))
if not ok:
    sys.exit(1)

print()
print("representative entries (first per family, sorted fact key):")
for section in sorted(doc["facts"]):
    entry = doc["facts"][section][0]
    fact = entry["fact"]
    g07_path = "web/" + fact["module"]
    line_text = fetch(g07_path)["lines"][fact["line"] - 1].strip()
    joined = ",".join(
        sorted(k for k in ("export", "hook_definition", "component", "type",
                           "hook_call", "position_line_export",
                           "enclosing_async_callable")
               if entry["attachments"].get(k) is not None)) or "module-only"
    print("  %-24s %s" % (section, fact["key"]))
    print("     joined identities: %s" % joined)
    print("     %s:%d:%d -> %s" % (g07_path, fact["line"], fact["column"],
                                   line_text[:76]))
print("SOURCE-CHECK PASS")
PY
