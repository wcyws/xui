#!/usr/bin/env bash

set -euo pipefail

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
builder="$script_dir/build-artifacts.sh"
test_root=$(mktemp -d)
trap 'rm -rf -- "$test_root"' EXIT

missing_root="$test_root/missing"
mkdir -p -- "$missing_root"
if "$builder" >"$test_root/missing.stdout" 2>"$test_root/missing.stderr"; then
	printf 'missing version unexpectedly succeeded\n' >&2
	exit 1
fi
[[ -z $(find "$missing_root" -mindepth 1 -print -quit) ]]

empty_out="$test_root/empty"
mkdir -p -- "$empty_out"
if "$builder" "" "$empty_out" >"$test_root/empty.stdout" 2>"$test_root/empty.stderr"; then
	printf 'empty version unexpectedly succeeded\n' >&2
	exit 1
fi
[[ -z $(find "$empty_out" -mindepth 1 -print -quit) ]]

version=1.2.3-test
out_dir="$test_root/artifacts"
mkdir -p -- "$out_dir/stale-dir"
touch "$out_dir/stale-asset" "$out_dir/stale-dir/nested"
"$builder" "$version" "$out_dir"

amd64_name="xnode-${version}-linux-amd64"
arm64_name="xnode-${version}-linux-arm64"
expected_names=$(printf '%s\n' SHA256SUMS "$amd64_name" "$arm64_name" | sort)
actual_names=$(find "$out_dir" -mindepth 1 -maxdepth 1 -printf '%f\n' | sort)
[[ $actual_names == "$expected_names" ]]

[[ $("$out_dir/$amd64_name" version) == "xnode $version" ]]

amd64_metadata=$(go version -m "$out_dir/$amd64_name")
arm64_metadata=$(go version -m "$out_dir/$arm64_name")
grep -F $'\tGOARCH=amd64' <<<"$amd64_metadata" >/dev/null
grep -F $'\tGOARCH=arm64' <<<"$arm64_metadata" >/dev/null
grep -F $'\tGOOS=linux' <<<"$amd64_metadata" >/dev/null
grep -F $'\tGOOS=linux' <<<"$arm64_metadata" >/dev/null
grep -F $'\tCGO_ENABLED=0' <<<"$amd64_metadata" >/dev/null
grep -F $'\tCGO_ENABLED=0' <<<"$arm64_metadata" >/dev/null
strings "$out_dir/$arm64_name" | grep -Fx -- "$version" >/dev/null

manifest_names=$(awk '{print $2}' "$out_dir/SHA256SUMS")
[[ $manifest_names == "$amd64_name"$'\n'"$arm64_name" ]]
(
	cd "$out_dir"
	sha256sum -c SHA256SUMS
)

printf 'build-artifacts focused test: PASS\n'
