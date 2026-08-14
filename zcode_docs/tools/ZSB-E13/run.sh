#!/usr/bin/env bash
# ZSB-E13 orchestrator.
#
# Nothing is written into the repository checkout that hosts this script
# except the final committed artifact. node_modules, clones and caches live
# outside the repo (in $ZSB_E13_DEPS_DIR and /tmp).
#
# All repo-relative locations (tool dir, default artifact path) are derived
# from this script's own location (BASH_SOURCE), so the script runs from ANY
# checkout of this repository at ANY HEAD. There is no hard-coded worker
# path and no assertion on the hosting checkout's HEAD; frozen-source
# provenance is enforced by analyze.js's gate on the analyzed clone only.
#
# Usage:
#   ./run.sh <source-checkout> <source-commit> <out-dir>
#       Single-run mode: run the provenance-gated analyzer once on the given
#       checkout/commit and write <out-dir>/jsx-consumer-graph.json.
#
#   ./run.sh proof <source> <commit> [<artifact-out>]
#       Proof mode: ensure external deps (npm ci from the FROZEN lockfile),
#       analyze two independent fresh clones of <source> at <commit>, prove
#       the two outputs byte-identical, then copy one run to <artifact-out>
#       (default: zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json
#       relative to this script's repository root). <source> is any git
#       remote/checkout (local path or URL) that contains <commit>; the
#       frozen source base commit is 772d0bb93401e62d52b9eaa272c89b810f413de6.
set -euo pipefail

TOOL_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
REPO_ROOT=$(cd -- "$TOOL_DIR/../../.." && pwd -P)
FROZEN_COMMIT=772d0bb93401e62d52b9eaa272c89b810f413de6
DEPS_DIR=${ZSB_E13_DEPS_DIR:-/tmp/e13-deps}
NODE_MODULES="$DEPS_DIR/node_modules"
PINNED_TS=5.6.3
TOOL="$TOOL_DIR/analyze.js"
DEFAULT_ARTIFACT="$REPO_ROOT/zcode_docs/artifacts/ZSB-E13/jsx-consumer-graph.json"

usage() {
  echo "usage: $0 <source-checkout> <source-commit> <out-dir>" >&2
  echo "       $0 proof <source> <commit> [<artifact-out>]" >&2
}

command -v node >/dev/null || { echo "node not found" >&2; exit 1; }
command -v npm  >/dev/null || { echo "npm not found"  >&2; exit 1; }

install_deps() { # install_deps <source-repo-containing-FROZEN_COMMIT>
  local from="$1"
  echo ">> installing frozen lockfile deps into $DEPS_DIR (external; source objects: $from)"
  rm -rf "$DEPS_DIR"; mkdir -p "$DEPS_DIR"
  git -C "$from" show "$FROZEN_COMMIT:web/package.json"      > "$DEPS_DIR/package.json"
  git -C "$from" show "$FROZEN_COMMIT:web/package-lock.json" > "$DEPS_DIR/package-lock.json"
  ( cd "$DEPS_DIR" && npm ci --no-audit --no-fund )
  local v
  v=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")
  [[ "$v" == "$PINNED_TS" ]] || { echo "typescript $v != pinned $PINNED_TS" >&2; exit 1; }
  echo "typescript $v (pinned by frozen web/package-lock.json)"
}

ensure_deps() { # ensure_deps <source-repo-containing-FROZEN_COMMIT>
  if [[ ! -d "$NODE_MODULES/typescript" ]]; then
    install_deps "$1"
  else
    local v
    v=$(node -e "console.log(require('$NODE_MODULES/typescript/package.json').version)")
    [[ "$v" == "$PINNED_TS" ]] || { echo "typescript $v != pinned $PINNED_TS" >&2; exit 1; }
  fi
}

fresh_clone() { # fresh_clone <source> <dir> <commit>
  local src="$1" dir="$2" commit="$3"
  rm -rf "$dir"
  git clone -q "$src" "$dir"
  git -C "$dir" checkout -q --detach "$commit"
  git -C "$dir" rev-parse HEAD >/dev/null
}

run_once() { # run_once <clone-dir> <commit> <out-dir>
  node "$TOOL" \
    -source "$1" \
    -source-commit "$2" \
    -node-modules "$NODE_MODULES" \
    -out "$3/jsx-consumer-graph.json" >/dev/null
  sha256sum "$3/jsx-consumer-graph.json"
}

# ---------------------------------------------------------------- proof mode
if [[ "${1:-}" == "proof" ]]; then
  [[ $# -ge 3 && $# -le 4 ]] || { usage; exit 1; }
  SRC_REPO="$2"; PROOF_COMMIT="$3"; ARTIFACT="${4:-$DEFAULT_ARTIFACT}"

  ensure_deps "$SRC_REPO"

  out_a=$(mktemp -d) ; out_b=$(mktemp -d)
  trap 'rm -rf "$out_a" "$out_b" /tmp/e13-runA /tmp/e13-runB' EXIT

  echo ">> fresh clone A of $SRC_REPO at $PROOF_COMMIT"
  fresh_clone "$SRC_REPO" /tmp/e13-runA "$PROOF_COMMIT"
  echo ">> fresh clone B of $SRC_REPO at $PROOF_COMMIT"
  fresh_clone "$SRC_REPO" /tmp/e13-runB "$PROOF_COMMIT"

  echo ">> run A"
  sha_a=$(run_once /tmp/e13-runA "$PROOF_COMMIT" "$out_a" | awk '{print $1}')
  echo ">> run B"
  sha_b=$(run_once /tmp/e13-runB "$PROOF_COMMIT" "$out_b" | awk '{print $1}')

  echo "================ ZSB-E13 two-run proof ================"
  echo "run1 sha256: $sha_a"
  echo "run2 sha256: $sha_b"
  if cmp -s "$out_a/jsx-consumer-graph.json" "$out_b/jsx-consumer-graph.json"; then
    echo "MATCH: byte-identical (cmp)"
    mkdir -p "$(dirname "$ARTIFACT")"
    cp "$out_a/jsx-consumer-graph.json" "$ARTIFACT"
    echo "artifact written: $ARTIFACT ($sha_a)"
  else
    echo "MISMATCH: NOT byte-identical" >&2
    cmp "$out_a/jsx-consumer-graph.json" "$out_b/jsx-consumer-graph.json" | head -5 || true
    exit 1
  fi
  echo "======================================================="
  exit 0
fi

# ---------------------------------------------------------------- single run
if [[ $# -eq 3 ]]; then
  SRC="$1"; COMMIT="$2"; OUTDIR="$3"
  ensure_deps "$SRC"
  mkdir -p "$OUTDIR"
  run_once "$SRC" "$COMMIT" "$OUTDIR"
  exit 0
fi

usage
exit 1
