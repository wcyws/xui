#!/usr/bin/env bash
set -euo pipefail

# Run from the release host with the verified Docker save archive.
archive=$(realpath "${1:?usage: package-compose-runtime.sh IMAGE_SAVE NEW_CONTEXT.tar.gz}")
output=$(realpath -m "${2:?usage: package-compose-runtime.sh IMAGE_SAVE NEW_CONTEXT.tar.gz}")
# Keep the original UID/GID when flattening the Alpine and XUI layers.
[[ $(id -u) == 0 ]] || { echo 'Root is required to preserve file ownership.' >&2; exit 1; }
[[ ! -e "$output" ]] || { echo "Output already exists: $output" >&2; exit 1; }
stage=$(mktemp -d "$(dirname "$output")/xui-runtime.XXXXXX")
trap 'rm -rf -- "$stage"' EXIT
mkdir "$stage/rootfs"

manifest=$(tar -xOf "$archive" manifest.json)
config_path=$(jq -er 'select(length == 1) | .[0].Config' <<<"$manifest")
config=$(tar -xOf "$archive" "$config_path")
jq -e '.os == "linux" and .architecture == "amd64"' <<<"$config" >/dev/null
layers=$(jq -er '.[0].Layers[]' <<<"$manifest")
while IFS= read -r layer; do
    tar -xOf "$archive" "$layer" > "$stage/layer.tar"
    members=$(tar -tf "$stage/layer.tar")
    if grep -qE '(^|/)\.wh\.' <<<"$members"; then
        echo "Layer uses OCI whiteouts: $layer" >&2
        exit 1
    fi
    tar -xpf "$stage/layer.tar" --numeric-owner -C "$stage/rootfs"
done <<<"$layers"

revision=$(jq -er '.config.Labels["org.opencontainers.image.revision"]' <<<"$config")
version=$(jq -er '.config.Labels["org.opencontainers.image.version"]' <<<"$config")
cat > "$stage/Dockerfile" <<EOF
FROM scratch
ADD rootfs.tar /
LABEL org.opencontainers.image.source="https://github.com/wcyws/xui" \\
      org.opencontainers.image.revision="$revision" \\
      org.opencontainers.image.version="$version"
ENV PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
WORKDIR /var/lib/xui
EXPOSE 80 443
ENTRYPOINT ["/usr/local/bin/xpanel-controller"]
EOF

tar --sort=name --numeric-owner -C "$stage/rootfs" -cf "$stage/rootfs.tar" .
tar --sort=name --numeric-owner -C "$stage" -czf "$stage/context.tar.gz" Dockerfile rootfs.tar
ln -- "$stage/context.tar.gz" "$output"
