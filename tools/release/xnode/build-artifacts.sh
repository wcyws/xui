#!/usr/bin/env bash

set -euo pipefail

if [[ $# -ne 2 || -z $1 ]]; then
	printf 'usage: %s <version> <outDir>\n' "${0##*/}" >&2
	exit 2
fi

version=$1
out_dir=$2
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/../../.." && pwd)
stage_dir=$(mktemp -d)
trap 'rm -rf -- "$stage_dir"' EXIT

amd64_name="xnode-${version}-linux-amd64"
arm64_name="xnode-${version}-linux-arm64"

for arch in amd64 arm64; do
	output_name="xnode-${version}-linux-${arch}"
	(
		cd "$repo_root"
		CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build \
			-trimpath \
			-ldflags "-X main.xnodeVersion=${version}" \
			-o "$stage_dir/$output_name" \
			./cmd/xnode
	)
done

(
	cd "$stage_dir"
	sha256sum "$amd64_name" "$arm64_name" > SHA256SUMS
)

mkdir -p -- "$out_dir"
find "$out_dir" -mindepth 1 -maxdepth 1 -exec rm -rf -- {} +
mv -- "$stage_dir/$amd64_name" "$stage_dir/$arm64_name" "$stage_dir/SHA256SUMS" "$out_dir/"
