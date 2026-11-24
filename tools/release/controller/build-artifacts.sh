#!/usr/bin/env bash
set -euo pipefail
# Fetch the official clients selected for each Controller use at build time.
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)
out_dir=${1:?usage: build-artifacts.sh OUTPUT_DIRECTORY [--client-only]}
mkdir -p "$out_dir"
out_dir=$(cd "$out_dir" && pwd)
stage=$(mktemp -d "$out_dir/.core-download.XXXXXX")
trap 'rm -rf -- "$stage"' EXIT
catalog="$repo_root/internal/contracts/coreversions/versions.json"

controller_asset() {
 jq -er --arg core "$1" --arg purpose "$2" '
   .[$core] as $record
   | $record.controller[$purpose] as $selection
   | $record.releases[] | select(.version == $selection.version)
   | .assets["amd64" + ($selection.asset_suffix // "")] as $asset
   | [.version, $asset.url, $asset.archive_sha256, $asset.binary_sha256]
   | @tsv
 ' "$catalog"
}

verify_digest() {
 printf '%s  %s\n' "$1" "$2" | sha256sum --check -
}

xray_asset=$(controller_asset xray proxy_client)
sing_box_asset=$(controller_asset sing-box config_checker)
IFS=$'\t' read -r xray_version xray_url xray_archive_sha xray_binary_sha <<< "$xray_asset"
IFS=$'\t' read -r sing_box_version sing_box_url sing_box_archive_sha sing_box_binary_sha <<< "$sing_box_asset"

curl --fail --location --retry 0 --output "$stage/xray.zip" "$xray_url"
verify_digest "$xray_archive_sha" "$stage/xray.zip"
unzip -p "$stage/xray.zip" xray > "$stage/xray"
verify_digest "$xray_binary_sha" "$stage/xray"

curl --fail --location --retry 0 --output "$stage/sing-box.tar.gz" "$sing_box_url"
verify_digest "$sing_box_archive_sha" "$stage/sing-box.tar.gz"
sing_box_member=${sing_box_url##*/}
tar -xOzf "$stage/sing-box.tar.gz" "${sing_box_member%.tar.gz}/sing-box" > "$stage/sing-box"
verify_digest "$sing_box_binary_sha" "$stage/sing-box"

mkdir -p "$out_dir/usr/local/lib/xui"
install -m 0755 "$stage/xray" "$stage/sing-box" "$out_dir/usr/local/lib/xui/"
if [[ ${2:-} != --client-only ]]; then
 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 bash "$repo_root/web/build-production.sh"
 mkdir -p "$out_dir/usr/local/bin" "$out_dir/usr/share/doc/xui-controller"
 install -m 0755 "$repo_root/web/xpanel-controller" "$out_dir/usr/local/bin/xpanel-controller"
 install -m 0644 "$repo_root/web/src/LICENSE.3x-ui" "$repo_root/tools/release/controller/"{LICENSE.Xray-core,LICENSE.sing-box,THIRD_PARTY.md} "$catalog" "$out_dir/usr/share/doc/xui-controller/"
 cat > "$out_dir/INSTALL.txt" <<INSTALL
Linux amd64: install usr/local/bin/xpanel-controller to /usr/local/bin/xpanel-controller.
Install usr/local/lib/xui/{xray,sing-box} to /usr/local/lib/xui/ (all binaries mode 0755).
See usr/share/doc/xui-controller/ for source and license notices.
Install the distribution CA certificate bundle for normal HTTPS verification.
Provide the persistent Controller DB directory and original secret key via the
normal Controller configuration. SPA is embedded. Xray v${xray_version} is
packaged for proxy checks. sing-box v${sing_box_version} is packaged for Draft
validation in builds with sing-box Draft support.
HTTPS target: https://www.google.com/generate_204.
INSTALL
 (cd "$out_dir" && sha256sum usr/local/bin/xpanel-controller usr/local/lib/xui/xray usr/local/lib/xui/sing-box > SHA256SUMS)
fi
