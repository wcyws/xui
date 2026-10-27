#!/usr/bin/env bash
set -euo pipefail
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)
export PATH="/usr/local/go/bin:$PATH"
bash "$repo_root/web/build-production.sh"
