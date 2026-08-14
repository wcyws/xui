#!/usr/bin/env bash
# Reproducer for the ZSB-C02 Go interface satisfaction matrix.
#
# It builds the generator, materializes a CLEAN DETACHED checkout of the frozen
# source base (the generator's provenance gate requires HEAD == -source-commit
# and a clean tree, else it exits 1 writing NO artifact), and writes
# interface_satisfaction.json into <out>. Temp caches are kept OUTSIDE the
# repository. Run twice on independent checkouts to prove byte-identical output
# (see zcode_docs/receipts/ZSB-C02.md for the two-run proof).
#
# Usage:
#   ./run.sh <xui-repo> <frozen-source-commit> <out-dir>
#
# Example:
#   ./run.sh /work/zw/C02 7eb22808a8b23309b3a0672a36fb3e179f7bdccf /tmp/c02-out
set -euo pipefail

if [[ $# -ne 3 ]]; then
	echo "usage: $0 <xui-repo> <frozen-source-commit> <out-dir>" >&2
	exit 2
fi

REPO="$1"
COMMIT="$2"
OUT="$3"
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Caches live outside the repository so no build artifacts pollute the tree.
export GOCACHE="${GOCACHE:-/tmp/zsb-c02-gocache}"
export GOMODCACHE="${GOMODCACHE:-/tmp/zsb-c02-gomodcache}"
export GOPROXY="${GOPROXY:-https://proxy.golang.org,direct}"
export GOFLAGS="-mod=readonly"
mkdir -p "$GOCACHE" "$GOMODCACHE"

echo "==> building generator"
( cd "$HERE" && go build -o /tmp/zsb-c02-bin . )

echo "==> materializing clean detached checkout at $COMMIT"
WT="$(mktemp -d /tmp/zsb-c02-frozen.XXXXXX)"
git -C "$REPO" worktree add --detach "$WT" "$COMMIT" >/dev/null
trap 'git -C "$REPO" worktree remove --force "$WT" 2>/dev/null || rm -rf "$WT"' EXIT

echo "==> running generator (provenance-gated)"
/tmp/zsb-c02-bin -source "$WT" -source-commit "$COMMIT" -out "$OUT"

echo "==> artifact:"
sha256sum "$OUT/interface_satisfaction.json"
