#!/usr/bin/env bash
set -euo pipefail
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)
run_dir=${1:?usage: start.sh RUN_DIRECTORY [PORT]}
port=${2:-47812}
# Supply the existing key; never generate/replace a key during restart.
export XUI_CONTROLLER_DB_PATH="$run_dir/controller.db"
export XUI_CONTROLLER_SECRET_KEY_FILE="$run_dir/controller-key"
export XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1
export XUI_CONTROLLER_HTTP_PORT="$port"
export XUI_CONTROLLER_HTTPS_ENABLED=false
exec "$repo_root/web/xpanel-controller"
