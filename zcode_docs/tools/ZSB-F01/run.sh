#!/usr/bin/env bash
# ZSB-F01 — run the accepted artifact registry + freshness ledger build.
#
# Usage: run.sh [out-dir]   (default: zcode_docs/artifacts/ZSB-F01)
#
# Frozen facts (asserted, never discovered at run time):
#   MAILBOX_BASE — worktree HEAD; the accepted artifact/receipt input set
#   MAIN_HEAD    — current main HEAD compared by the freshness ledger,
#                  verified against origin/main (run aborts on drift)
set -euo pipefail

TASK_ID="ZSB-F01"
MAILBOX_BASE="3ec596f13d83687e4157691b767dabb9d5fd3dee"
MAIN_HEAD="64499dfa7abd49c73d9ecd6303c161071d4614cb"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "${SCRIPT_DIR}/../../.." && pwd)"
OUT_DIR="${1:-${REPO}/zcode_docs/artifacts/${TASK_ID}}"

cd "${REPO}"

# the in-tool gate asserts the mailbox base is an ancestor of HEAD and that no
# frozen input (zcode_docs/artifacts/**, zcode_docs/receipts/**) changed
# between the mailbox base and HEAD except this task's own outputs
act_main="$(git rev-parse origin/main)"
if [ "${act_main}" != "${MAIN_HEAD}" ]; then
  echo "run.sh: origin/main ${act_main} != recorded main head ${MAIN_HEAD}" >&2
  echo "        (main moved; the recorded comparison head stays ${MAIN_HEAD})" >&2
  exit 1
fi

python3 "${SCRIPT_DIR}/registry.py" \
  --repo "${REPO}" \
  --mailbox-base "${MAILBOX_BASE}" \
  --main-head "${MAIN_HEAD}" \
  --out "${OUT_DIR}"
