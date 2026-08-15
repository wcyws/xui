#!/usr/bin/env bash
# ZSB-G06 — run the accepted artifact lineage delta build.
#
# Usage: run.sh [out-dir]   (default: zcode_docs/artifacts/ZSB-G06)
#
# Frozen facts (asserted, never discovered at run time):
#   MAILBOX_COMMIT — the exact accepted mailbox tree this task reconciles
#                   (must be an ancestor of HEAD with no accepted-input
#                   drift; the in-tool gate enforces both)
#   SOURCE_BASE    — frozen read-only source base (must exist in the object
#                   store and equal F01's recorded main_head_compared)
#
# Works from a plain clone or a worktree; every git operation is read-only
# plumbing. Two fresh runs are byte-identical (see receipts/ZSB-G06.md).
set -euo pipefail

TASK_ID="ZSB-G06"
MAILBOX_COMMIT="ca797b86661a501ec52a2206d69280186d3ec42c"
SOURCE_BASE="64499dfa7abd49c73d9ecd6303c161071d4614cb"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "${SCRIPT_DIR}/../../.." && pwd)"
OUT_DIR="${1:-${REPO}/zcode_docs/artifacts/${TASK_ID}}"

cd "${REPO}"

python3 "${SCRIPT_DIR}/lineage.py" \
  --repo "${REPO}" \
  --mailbox-commit "${MAILBOX_COMMIT}" \
  --out "${OUT_DIR}"

sha256sum "${OUT_DIR}/accepted_delta.json" \
          "${OUT_DIR}/lineage.json" \
          "${OUT_DIR}/reverse_consumers.json" \
          "${OUT_DIR}/summary.json"
