#!/usr/bin/env bash
set -euo pipefail
# Package the fixed production build for a Docker host without a compiler or registry access.
image=${1:?usage: package.sh IMAGE NEW_OUTPUT.tar.gz}
out=${2:?usage: package.sh IMAGE NEW_OUTPUT.tar.gz}
[[ ! -e "$out" ]] || { echo "Output already exists: $out" >&2; exit 1; }
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
repo_root=$(cd -- "$script_dir/../../.." && pwd)
[[ $(docker image inspect --format '{{.Os}}/{{.Architecture}}' "$image") = linux/amd64 ]]
printf '%s\n' "$image" > "$stage/image.name"
docker image inspect --format '{{.Id}}' "$image" > "$stage/image.id"
docker save -o "$stage/controller.tar" "$image"
install -m 0755 "$script_dir/install.sh" "$stage/install.sh"
install -m 0644 "$repo_root/web/src/LICENSE.3x-ui" "$script_dir/LICENSE.Xray-core" "$script_dir/LICENSE.sing-box" "$script_dir/THIRD_PARTY.md" "$repo_root/internal/contracts/coreversions/versions.json" "$stage/"
tar -C "$stage" -czf "$out" image.name image.id install.sh controller.tar LICENSE.3x-ui LICENSE.Xray-core LICENSE.sing-box THIRD_PARTY.md versions.json
sha256sum "$out"
