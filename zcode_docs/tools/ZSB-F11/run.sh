#!/usr/bin/env bash
# ZSB-F11 orchestrator.
#
# Installs the frozen web lockfile deps in an EXTERNAL temp dir, creates two
# independent fresh checkouts of the frozen source commit (shared-alternate
# clones in /tmp - NOTHING is registered in or written to any repo), runs on
# each:
#   1. scan-syntax.mjs  - INDEPENDENT syntax scan (no Program/TypeChecker),
#   2. analyze.mjs      - compiler-aware analyzer (provenance-gated),
# reconciles the compiler-aware counts against the independent syntax-scan
# counts (exit 1 on any difference), proves the two runs byte-identical, and
# copies the analyzer outputs to <out-dir>/async_surface.json + summary.json.
#
# Usage:
#   ./run.sh [<repo> [<source-commit> [<out-dir>]]]
#     <repo>            git repo/worktree whose object store contains the
#                       frozen source commit (default: this tool's repo,
#                       used read-only via git show/ls-tree/clone)
#     <source-commit>   frozen source base commit (default 1472317...)
#     <out-dir>         artifact destination (default
#                       <repo>/zcode_docs/artifacts/ZSB-F11)
#
#   ZSB_F11_DEPS_DIR=/tmp/f11-deps (default) external deps location.
#
# Nothing is written into the repo except the final committed artifacts.
# node_modules, clones and caches live in /tmp.
set -euo pipefail

TOOL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_REPO="$(git -C "$TOOL_DIR" rev-parse --show-toplevel)"
REPO=${1:-$DEFAULT_REPO}
FROZEN_COMMIT=${2:-147231777d3e84e2519df8f27f4166bd506cc8be}
OUT_DIR=${3:-$REPO/zcode_docs/artifacts/ZSB-F11}

ANALYZE="$TOOL_DIR/analyze.mjs"
SCAN="$TOOL_DIR/scan-syntax.mjs"
MAILBOX_BASE=3ec596f13d83687e4157691b767dabb9d5fd3dee

DEPS_DIR=${ZSB_F11_DEPS_DIR:-/tmp/f11-deps}
NODE_MODULES="$DEPS_DIR/node_modules"

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v npm  >/dev/null || { echo "npm not found"  >&2; exit 1; }
[[ -f "$ANALYZE" ]] || { echo "analyzer missing: $ANALYZE" >&2; exit 1; }
[[ -f "$SCAN" ]]    || { echo "scanner missing: $SCAN"    >&2; exit 1; }

# pin check: the tool package.json pin, the frozen web/package-lock.json pin
# and the installed compiler must all be the exact same typescript version.
PINNED_TS=$(node -e "console.log(require('$TOOL_DIR/package.json').dependencies.typescript)")

install_deps() {
  echo ">> installing frozen lockfile deps into $DEPS_DIR (external)"
  rm -rf "$DEPS_DIR"; mkdir -p "$DEPS_DIR"
  git -C "$REPO" show "$FROZEN_COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$REPO" show "$FROZEN_COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund )
}

LOCK_TS=$(git -C "$REPO" show "$FROZEN_COMMIT:web/package-lock.json" \
  | node -e "let s='';process.stdin.on('data',d=>s+=d).on('end',()=>{console.log(JSON.parse(s).packages['node_modules/typescript'].version)})")

if [[ ! -d "$NODE_MODULES/typescript" ]] || \
   [[ "$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")" != "$LOCK_TS" ]]; then
  install_deps
fi
INSTALLED_TS=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")

if [[ "$PINNED_TS" != "$LOCK_TS" || "$INSTALLED_TS" != "$LOCK_TS" ]]; then
  echo "typescript version mismatch: pin=$PINNED_TS lock=$LOCK_TS installed=$INSTALLED_TS" >&2
  exit 1
fi
echo ">> frozen typescript: $INSTALLED_TS (pin == lock == installed)"

# the frozen commit must resolve in the repo object store
declared_full=$(git -C "$REPO" rev-parse "$FROZEN_COMMIT^{commit}")

# fresh shared-alternate clone at the frozen commit (nothing registered in any
# existing repo's git dir; objects shared read-only with the source repo)
make_checkout() {
  local dir="$1"
  rm -rf "$dir"
  git clone --quiet --shared --no-checkout "$REPO" "$dir" 2>/dev/null
  git -C "$dir" checkout --quiet --detach "$declared_full"
}

# reconcile: every count path of the independent syntax scan must exist in the
# compiler-aware analyzer counts with the exact same value.
reconcile() {
  local analyzer_json="$1" scan_json="$2"
  node -e '
    const fs = require("fs");
    const a = JSON.parse(fs.readFileSync(process.argv[1], "utf8")).meta.counts;
    const s = JSON.parse(fs.readFileSync(process.argv[2], "utf8")).counts;
    const errs = [];
    (function walk(x, y, p) {
      for (const k of Object.keys(y)) {
        const path = (p ? p + "." : "") + k;
        if (!(k in x)) { errs.push("missing in analyzer counts: " + path); continue; }
        const xv = x[k], yv = y[k];
        if (yv !== null && typeof yv === "object") walk(xv, yv, path);
        else if (xv !== yv) errs.push(path + ": analyzer=" + JSON.stringify(xv) + " syntax-scan=" + JSON.stringify(yv));
      }
    })(a, s, "");
    if (errs.length) {
      console.error("RECONCILE MISMATCH (compiler vs syntax scan):\n" + errs.join("\n"));
      process.exit(1);
    }
    console.log("reconcile OK: compiler-aware counts == independent syntax-scan counts");
  ' "$analyzer_json" "$scan_json"
}

run_once() {
  local tag="$1" out_surface="$2" out_summary="$3" out_scan="$4"
  local checkout="/tmp/f11-$tag"
  make_checkout "$checkout"
  echo ">> [$tag] fresh checkout $checkout at $(git -C "$checkout" rev-parse HEAD)"
  # independent syntax scan first (no node_modules symlink involved)
  node "$SCAN" \
    -source "$checkout" \
    -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" \
    -out "$out_scan"
  # compiler-aware analyzer (provenance gate -> symlink -> analyze -> unlink)
  node "$ANALYZE" \
    -source "$checkout" \
    -source-commit "$declared_full" \
    -node-modules "$NODE_MODULES" \
    -mailbox-base "$MAILBOX_BASE" \
    -out "$out_surface" \
    -summary-out "$out_summary"
  reconcile "$out_surface" "$out_scan"
  rm -rf "$checkout"
  sha256sum "$out_surface" "$out_summary" "$out_scan"
}

tmp_a_surface=$(mktemp)
tmp_a_summary=$(mktemp)
tmp_a_scan=$(mktemp)
tmp_b_surface=$(mktemp)
tmp_b_summary=$(mktemp)
tmp_b_scan=$(mktemp)
trap 'rm -f "$tmp_a_surface" "$tmp_a_summary" "$tmp_a_scan" "$tmp_b_surface" "$tmp_b_summary" "$tmp_b_scan"; rm -rf /tmp/f11-runA /tmp/f11-runB' EXIT

echo "================ ZSB-F11 run A ================"
run_once runA "$tmp_a_surface" "$tmp_a_summary" "$tmp_a_scan" > /tmp/f11-runA.info || { cat /tmp/f11-runA.info; exit 1; }
cat /tmp/f11-runA.info

echo "================ ZSB-F11 run B ================"
run_once runB "$tmp_b_surface" "$tmp_b_summary" "$tmp_b_scan" > /tmp/f11-runB.info || { cat /tmp/f11-runB.info; exit 1; }
cat /tmp/f11-runB.info

echo "================ ZSB-F11 two-run proof ================"
ok=1
cmp -s "$tmp_a_surface" "$tmp_b_surface" && echo "async_surface.json: byte-identical ($(sha256sum "$tmp_a_surface" | awk '{print $1}'))" || { echo "MISMATCH: async_surface.json NOT byte-identical" >&2; ok=0; }
cmp -s "$tmp_a_summary" "$tmp_b_summary" && echo "summary.json: byte-identical ($(sha256sum "$tmp_a_summary" | awk '{print $1}'))" || { echo "MISMATCH: summary.json NOT byte-identical" >&2; ok=0; }
cmp -s "$tmp_a_scan" "$tmp_b_scan" && echo "syntax scan: byte-identical ($(sha256sum "$tmp_a_scan" | awk '{print $1}'))" || { echo "MISMATCH: syntax scan NOT byte-identical" >&2; ok=0; }

if [[ "$ok" != "1" ]]; then
  echo "FAILED: outputs not byte-identical" >&2
  exit 1
fi

mkdir -p "$OUT_DIR"
cp "$tmp_a_surface" "$OUT_DIR/async_surface.json"
cp "$tmp_a_summary" "$OUT_DIR/summary.json"
echo "artifacts written:"
echo "  $OUT_DIR/async_surface.json ($(sha256sum "$OUT_DIR/async_surface.json" | awk '{print $1}'))"
echo "  $OUT_DIR/summary.json ($(sha256sum "$OUT_DIR/summary.json" | awk '{print $1}'))"
echo "======================================================="
