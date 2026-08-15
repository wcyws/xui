#!/usr/bin/env bash
# ZSB-F11 local-lookalike exclusion probe.
#
# The real frozen web/src contains NO local declarations named
# setTimeout/setInterval/clearTimeout/clearInterval/Promise, so
# lookalike_exclusions is legitimately 0. To prove the exclusion machinery
# actually classifies (rather than being silently broken), this probe builds a
# THROWAWAY mutated tree in a task-private mktemp scratch clone from the
# frozen commit:
#
#   - web/src/lookalike-probe.ts declares a LOCAL `function setTimeout(...)`
#     and calls it inside the same file -> must be EXCLUDED by identity
#     (TypeChecker) AND by lexical shadowing (syntax scan), i.e. NOT a timer
#     site;
#   - web/src/timer-global-probe.ts calls the GLOBAL setTimeout with a literal
#     250ms delay -> must be counted as a timer site with literal delay.
#
# Expected mutated counts (frozen baseline + probes):
#   timers_by_kind.setTimeout = 2 (frozen dynamic one + literal 250 one)
#   timer_delay_classification = {literal: 1, dynamic: 1, missing: 0}
#   lookalike_exclusions = 1 (the local-shadowed call)
#   local_lookalike_declarations = 1 (the local setTimeout declaration)
# The analyzer and the syntax scan must agree on all of these (reconcile).
#
# Everything happens under ONE task-private mktemp scratch root (scratch
# clones, outputs, logs), removed on exit; concurrent invocations never
# collide and no fixed/global path is created or recursively deleted. The
# repo is never touched.
#
# Usage:
#   ./lookalike-probe.sh [<repo> [<source-commit>]]
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_REPO="$(git -C "$TOOL_DIR" rev-parse --show-toplevel)"
REPO=${1:-$DEFAULT_REPO}
FROZEN_COMMIT=${2:-147231777d3e84e2519df8f27f4166bd506cc8be}
ANALYZE="$TOOL_DIR/analyze.mjs"
SCAN="$TOOL_DIR/scan-syntax.mjs"
MAILBOX_BASE=3ec596f13d83687e4157691b767dabb9d5fd3dee

# Task-private scratch root (unique per invocation; trap removes exactly this
# dir on exit).
WORK_DIR=$(mktemp -d "${TMPDIR:-/tmp}/zsb-f11-probe.XXXXXX")
trap 'rm -rf "$WORK_DIR"' EXIT

DEPS_DIR=${ZSB_F11_DEPS_DIR:-$WORK_DIR/deps}
NODE_MODULES="$DEPS_DIR/node_modules"

if [[ ! -d "$NODE_MODULES/typescript" ]]; then
  echo ">> installing frozen lockfile deps into $DEPS_DIR (external, task-private)"
  mkdir -p "$DEPS_DIR"
  git -C "$REPO" show "$FROZEN_COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$REPO" show "$FROZEN_COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund )
fi
[[ -d "$NODE_MODULES/typescript" ]] || { echo "deps unavailable" >&2; exit 1; }

declared_full=$(git -C "$REPO" rev-parse "$FROZEN_COMMIT^{commit}")

CK="$WORK_DIR/probe-tree"
git clone --quiet --shared --no-checkout "$REPO" "$CK" 2>/dev/null
git -C "$CK" checkout --quiet --detach "$declared_full"

cat > "$CK/web/src/lookalike-probe.ts" <<'EOF'
// ZSB-F11 probe: a LOCAL lookalike declaration of a browser timer name.
// Calls to `setTimeout` in THIS file must resolve to this local function and
// therefore be EXCLUDED from the global browser timer surface.
export function setTimeout(callback: () => void, ms?: number): number {
  void callback;
  return 0;
}

export function probeLocalLookalike(): void {
  setTimeout(() => undefined, 10);
}
EOF

cat > "$CK/web/src/timer-global-probe.ts" <<'EOF'
// ZSB-F11 probe: a genuine GLOBAL browser timer call with a literal delay.
export function probeGlobalTimer(): void {
  setTimeout(() => undefined, 250);
}
EOF

# commit the mutation so the provenance gate (HEAD == declared, clean) passes
git -C "$CK" add web/src/lookalike-probe.ts web/src/timer-global-probe.ts
git -C "$CK" -c user.name=probe -c user.email=probe@example.invalid \
  commit --quiet -m "ZSB-F11 lookalike probe fixtures (scratch only)"
probe_head=$(git -C "$CK" rev-parse HEAD)
echo ">> probe tree committed at $probe_head (scratch clone only)"

OUT_A="$WORK_DIR/probe-surface.json"
OUT_S="$WORK_DIR/probe-scan.json"

node "$ANALYZE" -source "$CK" -source-commit "$probe_head" \
  -node-modules "$NODE_MODULES" -mailbox-base "$MAILBOX_BASE" -out "$OUT_A" > "$WORK_DIR/probe-a.log"
node "$SCAN" -source "$CK" -source-commit "$probe_head" \
  -node-modules "$NODE_MODULES" -out "$OUT_S" > "$WORK_DIR/probe-s.log"

node -e '
const fs = require("fs");
const a = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
const s = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
const errs = [];
const deepEq = (x, y) => {
  if (Array.isArray(x) && Array.isArray(y)) {
    return x.length === y.length && x.every((v, i) => deepEq(v, y[i]));
  }
  if (x && y && typeof x === "object" && typeof y === "object") {
    const kx = Object.keys(x), ky = Object.keys(y);
    return kx.length === ky.length && kx.every((k) => deepEq(x[k], y[k]));
  }
  return x === y;
};
const exp = (label, actual, want) => {
  if (!deepEq(actual, want)) {
    errs.push(label + ": got " + JSON.stringify(actual) + " want " + JSON.stringify(want));
  }
};
const at = a.meta.counts;
const st = s.counts;
// analyzer expectations
exp("analyzer timers_by_kind", at.timers_by_kind, { setTimeout: 2, setInterval: 0, clearTimeout: 0, clearInterval: 0 });
exp("analyzer delay classification", at.timer_delay_classification, { literal: 1, dynamic: 1, missing: 0 });
exp("analyzer lookalike_exclusions", at.lookalike_exclusions, 1);
exp("analyzer local_lookalike_declarations", at.local_lookalike_declarations, 1);
// syntax-scan expectations (identical method-independent answer)
exp("scan timers_by_kind", st.timers_by_kind, { setTimeout: 2, setInterval: 0, clearTimeout: 0, clearInterval: 0 });
exp("scan delay classification", st.timer_delay_classification, { literal: 1, dynamic: 1, missing: 0 });
exp("scan lookalike_exclusions", st.lookalike_exclusions, 1);
exp("scan local_lookalike_declarations", st.local_lookalike_declarations, 1);
// the excluded site and the counted sites are the expected ones
const excl = a.lookalike_exclusions;
if (excl.length !== 1 || excl[0].module !== "src/lookalike-probe.ts" ||
    excl[0].resolved_kind !== "local" || !excl[0].resolved_to.includes("lookalike-probe.ts::setTimeout")) {
  errs.push("analyzer exclusion row unexpected: " + JSON.stringify(excl));
}
const timers = a.timers;
const lit = timers.filter((t) => t.delay && t.delay.classification === "literal");
const dyn = timers.filter((t) => t.delay && t.delay.classification === "dynamic");
if (lit.length !== 1 || lit[0].module !== "src/timer-global-probe.ts" || lit[0].delay.value !== 250 ||
    !lit[0].resolved_to.startsWith("lib.dom.d.ts::setTimeout")) {
  errs.push("literal timer row unexpected: " + JSON.stringify(lit));
}
if (dyn.length !== 1 || dyn[0].module !== "src/api/mockApiClient.ts" || dyn[0].delay.expression_text !== "ms") {
  errs.push("dynamic timer row unexpected: " + JSON.stringify(dyn));
}
if (errs.length) {
  console.error("LOOKALIKE PROBE FAILED:\n" + errs.join("\n"));
  process.exit(1);
}
console.log("lookalike probe OK: local setTimeout call excluded by identity (analyzer) AND lexical shadow (syntax scan);");
console.log("  global setTimeout(…, 250) counted literal; frozen dynamic one unchanged; both methods agree.");
' "$OUT_A" "$OUT_S"

status=$?
rm -rf "$CK" "$OUT_A" "$OUT_S"
exit $status
