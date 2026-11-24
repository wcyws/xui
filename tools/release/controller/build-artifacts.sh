#!/usr/bin/env bash
set -euo pipefail
# Fetch the fixed official Xray client and sing-box checker at build time.
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)
out_dir=${1:?usage: build-artifacts.sh OUTPUT_DIRECTORY [--client-only]}
mkdir -p "$out_dir"
out_dir=$(cd "$out_dir" && pwd)
stage=$(mktemp -d "$out_dir/.core-download.XXXXXX")
trap 'rm -rf -- "$stage"' EXIT
curl --fail --location --retry 0 --output "$stage/xray.zip" https://github.com/XTLS/Xray-core/releases/download/v26.7.28/Xray-linux-64.zip
printf '%s  %s\n' 8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40 "$stage/xray.zip" | sha256sum --check -
curl --fail --location --retry 0 --output "$stage/sing-box.tar.gz" https://github.com/SagerNet/sing-box/releases/download/v1.14.4/sing-box-1.14.4-linux-amd64.tar.gz
printf '%s  %s\n' 699a1b510aa4396b2176d32d1181920399ebf1e267835da6f3b598d0f7c24968 "$stage/sing-box.tar.gz" | sha256sum --check -
tar -xOzf "$stage/sing-box.tar.gz" sing-box-1.14.4-linux-amd64/sing-box > "$stage/sing-box"
printf '%s  %s\n' 1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a "$stage/sing-box" | sha256sum --check -
mkdir -p "$out_dir/usr/local/lib/xui"
unzip -p "$stage/xray.zip" xray > "$out_dir/usr/local/lib/xui/xray"
chmod 755 "$out_dir/usr/local/lib/xui/xray"
install -m 0755 "$stage/sing-box" "$out_dir/usr/local/lib/xui/sing-box"
if [[ ${2:-} != --client-only ]]; then
 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 bash "$repo_root/web/build-production.sh"
 mkdir -p "$out_dir/usr/local/bin" "$out_dir/usr/share/doc/xui-controller"
 install -m 0755 "$repo_root/web/xpanel-controller" "$out_dir/usr/local/bin/xpanel-controller"
 install -m 0644 "$repo_root/web/src/LICENSE.3x-ui" "$repo_root/tools/release/controller/"{LICENSE.Xray-core,LICENSE.sing-box,THIRD_PARTY.md} "$out_dir/usr/share/doc/xui-controller/"
 cat > "$out_dir/INSTALL.txt" <<'INSTALL'
Linux amd64: install usr/local/bin/xpanel-controller to /usr/local/bin/xpanel-controller.
Install usr/local/lib/xui/{xray,sing-box} to /usr/local/lib/xui/ (all binaries mode 0755).
See usr/share/doc/xui-controller/ for source and license notices.
Install the distribution CA certificate bundle for normal HTTPS verification.
Provide the persistent Controller DB directory and original secret key via the
normal Controller configuration. SPA is embedded. Xray v26.7.28 is required for
proxy checks. sing-box v1.14.4 is required for sing-box Draft validation.
HTTPS target: https://www.google.com/generate_204.
INSTALL
 (cd "$out_dir" && sha256sum usr/local/bin/xpanel-controller usr/local/lib/xui/xray usr/local/lib/xui/sing-box > SHA256SUMS)
fi
