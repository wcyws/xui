#!/usr/bin/env bash
# ZSB-B17 deterministic generator runner.
#
# Builds zcode_docs/tools/ZSB-B17/gen (stdlib-only, standalone) and writes
# index.json + index.md into the artifacts directory. The generator parses
# cmd/xnode read-only (via go/ast) and records command/alias/flag/default/help/
# version literals with repo-relative file:line anchors. Output is
# deterministic: sorted, no timestamps, no absolute paths, no environment data.
# Two runs from any cwd produce byte-identical files.
#
# Provenance binding: the scanned tree and the recorded source commit are never
# independent. Before scanning, the runner verifies REPO_ROOT is a clean git
# checkout whose HEAD exactly equals the frozen source base (f6f51dc) and then
# records that *verified* HEAD as the source commit. The generator additionally
# rejects an empty source commit. Any mismatch, dirty tree or missing provenance
# fails hard (non-zero exit), so the artifact can never claim f6f51dc while a
# different tree was actually scanned.
#
# Usage: ./run.sh <repo-root> [artifacts-dir]
#   repo-root     clean git checkout at the frozen source base f6f51dc (required)
#   artifacts-dir output directory (default: ../artifacts/ZSB-B17)
set -euo pipefail

FROZEN_BASE="f6f51dc66ed19dd08b32d64231741a7752e895d3"

REPO_ROOT="${1:-}"
if [ -z "$REPO_ROOT" ]; then
	echo "run.sh: <repo-root> is required (clean checkout at $FROZEN_BASE)" >&2
	exit 2
fi

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ARTIFACTS="${2:-$(cd "$SCRIPT_DIR/../../artifacts/ZSB-B17" && pwd)}"

# --- Provenance: verify the scanned tree is exactly the frozen source base. ---
if ! git -C "$REPO_ROOT" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
	echo "run.sh: $REPO_ROOT is not a git work tree" >&2
	exit 1
fi
if [ -n "$(git -C "$REPO_ROOT" status --porcelain)" ]; then
	echo "run.sh: $REPO_ROOT has a dirty working tree; require a clean checkout of $FROZEN_BASE" >&2
	exit 1
fi
HEAD_COMMIT="$(git -C "$REPO_ROOT" rev-parse HEAD)"
if [ "$HEAD_COMMIT" != "$FROZEN_BASE" ]; then
	echo "run.sh: HEAD ($HEAD_COMMIT) != frozen source base ($FROZEN_BASE); checkout $FROZEN_BASE first" >&2
	exit 1
fi

BIN="$(mktemp -d)/zsb17-gen"
trap 'rm -rf "$(dirname "$BIN")"' EXIT

# Build the generator from its own (worktree) directory; it imports only stdlib.
( cd "$SCRIPT_DIR/gen" && go build -o "$BIN" . )

"$BIN" \
  -src "$REPO_ROOT/cmd/xnode" \
  -repo-root "$REPO_ROOT" \
  -out "$ARTIFACTS" \
  -source-base "$HEAD_COMMIT"

echo "wrote: $ARTIFACTS/index.json, $ARTIFACTS/index.md (source=$HEAD_COMMIT)"
