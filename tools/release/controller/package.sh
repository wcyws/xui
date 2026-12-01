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
printf '%s\n' "$image" > "$stage/image.name"
archive="$stage/controller.tar"
docker image save --platform linux/amd64 -o "$archive" "$image"

# The same archive is identified by its config in classic Docker and by its manifest in containerd.
manifest_id=$(tar -xOf "$archive" index.json | jq -er '
    .manifests | select(length == 1) | .[0]
    | select(.mediaType == "application/vnd.oci.image.manifest.v1+json"
          or .mediaType == "application/vnd.docker.distribution.manifest.v2+json")
    | .digest | select(test("^sha256:[a-f0-9]{64}$"))')
tar -xOf "$archive" "blobs/sha256/${manifest_id#sha256:}" > "$stage/manifest.json"
printf '%s  %s\n' "${manifest_id#sha256:}" "$stage/manifest.json" | sha256sum -c --status
config_id=$(jq -er '.config.digest | select(test("^sha256:[a-f0-9]{64}$"))' "$stage/manifest.json")
tar -xOf "$archive" "blobs/sha256/${config_id#sha256:}" > "$stage/config.json"
printf '%s  %s\n' "${config_id#sha256:}" "$stage/config.json" | sha256sum -c --status
jq -e '.os == "linux" and .architecture == "amd64"' "$stage/config.json" >/dev/null
printf '%s\n' "$config_id" > "$stage/image.id"
printf '%s\n' "$manifest_id" > "$stage/image.manifest-id"

install -m 0755 "$script_dir/install.sh" "$stage/install.sh"
install -m 0644 "$repo_root/web/src/LICENSE.3x-ui" "$script_dir/LICENSE.Xray-core" "$script_dir/LICENSE.sing-box" "$script_dir/THIRD_PARTY.md" "$repo_root/internal/contracts/coreversions/versions.json" "$stage/"
tar -C "$stage" -czf "$out" image.name image.id image.manifest-id install.sh controller.tar LICENSE.3x-ui LICENSE.Xray-core LICENSE.sing-box THIRD_PARTY.md versions.json
sha256sum "$out"
