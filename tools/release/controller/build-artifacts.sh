#!/usr/bin/env bash
set -euo pipefail
# Fetch the official programs selected for each Controller use at build time.
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)
out_dir=${1:?usage: build-artifacts.sh OUTPUT_DIRECTORY [--client-only]}
mkdir -p "$out_dir"
out_dir=$(cd "$out_dir" && pwd)
stage=$(mktemp -d "$out_dir/.core-download.XXXXXX")
trap 'rm -rf -- "$stage"' EXIT
catalog="$repo_root/internal/contracts/coreversions/versions.json"

controller_assets() {
 jq -er --arg core "$1" --arg purpose "$2" '
   .[$core] as $record
   | $record.controller[$purpose] as $selection
   | ($selection.version, $selection.additional_versions[]?) as $version
   | (first($record.releases[] | select(.version == $version)) // error("missing release \($version)"))
   | (.assets["amd64" + ($selection.asset_suffix // "")] // error("missing Controller asset for \($version)")) as $asset
   | [$version, $asset.url, $asset.archive_sha256, $asset.binary_sha256]
   | @tsv
 ' "$catalog"
}

verify_digest() {
 printf '%s  %s\n' "$1" "$2" | sha256sum --check -
}

xray_asset=$(controller_assets xray proxy_client)
sing_box_assets=$(controller_assets sing-box config_checker)
IFS=$'\t' read -r xray_version xray_url xray_archive_sha xray_binary_sha <<< "$xray_asset"

curl --disable --fail --location --proto '=https' --proto-redir '=https' --retry 0 --output "$stage/xray.zip" "$xray_url"
verify_digest "$xray_archive_sha" "$stage/xray.zip"
unzip -p "$stage/xray.zip" xray > "$stage/xray"
verify_digest "$xray_binary_sha" "$stage/xray"

core_files=(usr/local/lib/xui/xray)
checker_versions=()
while IFS=$'\t' read -r version url archive_sha binary_sha; do
 checker=sing-box
 if (( ${#checker_versions[@]} > 0 )); then
  checker="sing-box-$version"
 fi
 curl --disable --fail --location --proto '=https' --proto-redir '=https' --retry 0 --output "$stage/sing-box.tar.gz" "$url"
 verify_digest "$archive_sha" "$stage/sing-box.tar.gz"
 member=${url##*/}
 tar -xOzf "$stage/sing-box.tar.gz" "${member%.tar.gz}/sing-box" > "$stage/$checker"
 verify_digest "$binary_sha" "$stage/$checker"
 chmod 0755 "$stage/$checker"
 version_output=$("$stage/$checker" version)
 [[ "${version_output%%$'\n'*}" == "sing-box version $version" ]]
 core_files+=("usr/local/lib/xui/$checker")
 checker_versions+=("$version")
done <<< "$sing_box_assets"

mkdir -p "$out_dir/usr/local/lib/xui"
for binary in "${core_files[@]}"; do
 install -m 0755 "$stage/${binary##*/}" "$out_dir/$binary"
done
if [[ ${2:-} != --client-only ]]; then
 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 bash "$repo_root/web/build-production.sh"
 mkdir -p "$out_dir/usr/local/bin" "$out_dir/usr/share/doc/xui-controller"
 install -m 0755 "$repo_root/web/xpanel-controller" "$out_dir/usr/local/bin/xpanel-controller"
 install -m 0644 "$repo_root/web/src/LICENSE.3x-ui" "$repo_root/tools/release/controller/"{LICENSE.Xray-core,LICENSE.sing-box,THIRD_PARTY.md} "$catalog" "$out_dir/usr/share/doc/xui-controller/"
 cat > "$out_dir/INSTALL.txt" <<INSTALL
Linux amd64: install usr/local/bin/xpanel-controller to /usr/local/bin/xpanel-controller.
Install the packaged usr/local/lib/xui/ programs to /usr/local/lib/xui/ (mode 0755).
See usr/share/doc/xui-controller/ for source and license notices.
Install the distribution CA certificate bundle for normal HTTPS verification.
Provide the persistent Controller DB directory and original secret key via the
normal Controller configuration. SPA is embedded. Xray v${xray_version} is
packaged for proxy checks. The packaged sing-box Draft checkers are ${checker_versions[*]}.
HTTPS target: https://www.google.com/generate_204.
INSTALL
 (cd "$out_dir" && sha256sum usr/local/bin/xpanel-controller "${core_files[@]}" > SHA256SUMS)
fi
