#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
staging_dir="$repo_root/internal/controller/app/spa/dist"
binary_dir=$(mktemp -d)
trap 'rm -rf -- "$binary_dir"' EXIT

cd -- "$repo_root"

npm --prefix web ci
npm --prefix web run build

mkdir -p "$staging_dir"
find "$staging_dir" -mindepth 1 \
  ! -name .gitignore \
  ! -name .gitkeep \
  -exec rm -rf -- {} +
cp -a web/dist/. "$staging_dir/"

if [[ ! -f "$staging_dir/index.html" ]]; then
  echo "production SPA staging is missing index.html" >&2
  exit 1
fi

go build -o "$binary_dir/xpanel-controller" ./cmd/xpanel-controller
