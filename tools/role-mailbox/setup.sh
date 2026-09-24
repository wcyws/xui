#!/bin/sh
set -eu
tool_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
common_dir=$(git -C "$tool_dir" rev-parse --path-format=absolute --git-common-dir)
project_root=$(dirname -- "$common_dir")
runtime="$project_root/.local/role-mailbox"
python3 -m venv "$runtime/venv"
"$runtime/venv/bin/python" -m pip install -r "$tool_dir/requirements.txt"
if [ ! -f "$runtime/state.sqlite3" ]; then
    "$tool_dir/role-mailbox" init
fi
