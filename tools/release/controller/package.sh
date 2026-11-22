#!/usr/bin/env bash
set -euo pipefail
# Package the fixed production build for a Docker host without a compiler or registry access.
image=${1:?usage: package.sh IMAGE NEW_OUTPUT.tar.gz}
out=${2:?usage: package.sh IMAGE NEW_OUTPUT.tar.gz}
[[ ! -e "$out" ]] || { echo "Output already exists: $out" >&2; exit 1; }
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
[[ $(docker image inspect --format '{{.Os}}/{{.Architecture}}' "$image") = linux/amd64 ]]
printf '%s\n' "$image" > "$stage/image.name"
docker image inspect --format '{{.Id}}' "$image" > "$stage/image.id"
docker save -o "$stage/controller.tar" "$image"
install -m 0755 "$(dirname "$0")/install.sh" "$stage/install.sh"
tar -C "$stage" -czf "$out" image.name image.id install.sh controller.tar
sha256sum "$out"
