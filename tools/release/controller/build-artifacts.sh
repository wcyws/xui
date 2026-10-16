#!/usr/bin/env bash
set -euo pipefail
# Build-time only: fixed official client, never a runtime download.
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)
out_dir=${1:?usage: build-artifacts.sh OUTPUT_DIRECTORY [--client-only]}
mkdir -p "$out_dir"
out_dir=$(cd "$out_dir" && pwd)
stage=$(mktemp -d "$out_dir/.xray-download.XXXXXX")
trap 'rm -rf -- "$stage"' EXIT
curl --fail --location --retry 0 --output "$stage/xray.zip" https://github.com/XTLS/Xray-core/releases/download/v26.7.28/Xray-linux-64.zip
printf '%s  %s\n' 8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40 "$stage/xray.zip" | sha256sum --check -
mkdir -p "$out_dir/usr/local/lib/xui"
unzip -p "$stage/xray.zip" xray > "$out_dir/usr/local/lib/xui/xray"
chmod 755 "$out_dir/usr/local/lib/xui/xray"
if [[ ${2:-} != --client-only ]]; then
 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 bash "$repo_root/web/build-production.sh"
 mkdir -p "$out_dir/usr/local/bin"
 cp "$repo_root/web/xpanel-controller" "$out_dir/usr/local/bin/xpanel-controller"
 cat > "$out_dir/INSTALL.txt" <<'INSTALL'
Linux amd64: install usr/local/bin/xpanel-controller to /usr/local/bin/xpanel-controller
and usr/local/lib/xui/xray to /usr/local/lib/xui/xray (both mode 0755).
Install the distribution CA certificate bundle for normal HTTPS verification.
Provide the persistent Controller DB directory and original secret key via the
normal Controller configuration. SPA is embedded. Xray v26.7.28 is required for
proxy checks; it is not downloaded at runtime. HTTPS target: https://www.google.com/generate_204.
INSTALL
 (cd "$out_dir" && sha256sum usr/local/bin/xpanel-controller usr/local/lib/xui/xray > SHA256SUMS)
fi
