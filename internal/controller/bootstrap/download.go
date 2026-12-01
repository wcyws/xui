package bootstrap

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/singbox"
)

const nativeDownloadArchitecture = `case "$(uname -m)" in x86_64|amd64) arch=amd64;; aarch64|arm64) arch=arm64;; *) fail unsupported_arch;; esac` + "\n"

// downloadScript is frozen before execution. Only the Node chooses its native
// architecture; every URL and digest comes from the trusted release plan.
func downloadScript(plan Plan, taskID string) (string, error) {
	stage := "/var/tmp/xui-bootstrap-" + taskID
	var b strings.Builder
	b.WriteString("set -eu\numask 077\nphase=probe\n")
	b.WriteString(`fail() { printf '{"phase":"%s","outcome":"failed","error_code":"%s"}\n' "$phase" "$1"; exit 1; }
[ "$(id -u)" = 0 ] || fail root_required
. /etc/os-release
[ "$ID" = debian ] || fail unsupported_os
case "$VERSION_ID" in 12|13) ;; *) fail unsupported_os;; esac
` + nativeDownloadArchitecture + `[ -d /run/systemd/system ] || fail systemd_unavailable
`)
	units := "xray.service xnode-agent.service"
	if plan.Options.Core.Type == singbox.Type {
		units += " " + singbox.Unit
	}
	fmt.Fprintf(&b, "for unit in %s; do\n", units)
	b.WriteString(`
 status=$(systemctl is-active "$unit" 2>/dev/null) || code=$?
 case "$status:${code:-0}" in inactive:3|inactive:4|failed:3) ;; *) fail existing_installation_conflict;; esac
 unset code
done
`)
	if plan.RetryRoot == "" {
		paths := append(install.BootstrapPaths(), install.BootstrapCorePaths(plan.Options.Core.Type, plan.Options.Core.Version)...)
		for _, path := range append(paths, "/var/lib/xui/bootstrap-input.json") {
			fmt.Fprintf(&b, "[ ! -e %s ] && [ ! -L %s ] || fail existing_installation_conflict\n", shellSingleQuote(path), shellSingleQuote(path))
		}
	}
	fmt.Fprintf(&b, "stage=%s\nmkdir -m 700 -- \"$stage\" || fail staging_conflict\ntrap 'rm -rf -- \"$stage\"' EXIT\n", shellSingleQuote(stage))
	b.WriteString(`phase=download
if ! command -v curl >/dev/null 2>&1 || [ ! -s /etc/ssl/certs/ca-certificates.crt ]; then
 apt-get update >&2 || fail download_dependency_failed
 DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends curl ca-certificates >&2 || fail download_dependency_failed
fi
case "$arch" in
`)
	for _, arch := range []string{"amd64", "arm64"} {
		cli, agent, core := plan.Release.CLI[arch], plan.Release.Agent[arch], plan.CoreAssets[arch]
		archive := "core.zip"
		if plan.Options.Core.Type == singbox.Type {
			archive = core.Name
		}
		fmt.Fprintf(&b, "%s)\n", arch)
		for _, item := range []struct {
			asset Asset
			file  string
		}{{cli, "xnode"}, {agent, "xnode-agent"}, {core, archive}} {
			writeAssetDownload(&b, item.asset, item.file)
		}
		input := map[string]any{"node_id": plan.NodeID, "node_release": plan.Options.NodeRelease, "core": plan.Options.Core, "agent_binary": stage + "/xnode-agent", "agent_sha256": agent.SHA256, "cli_sha256": cli.SHA256, "core_archive": stage + "/" + archive, "core_archive_sha256": core.SHA256, "core_config": plan.CoreConfig, "task_id": taskID, "retry_of": plan.RetryRoot, "plan_id": plan.ID}
		data, err := json.Marshal(input)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "cat > \"$stage/input.json\" <<'XUI_FROZEN_INPUT'\n%s\nXUI_FROZEN_INPUT\n;;\n", data)
	}
	b.WriteString("esac\nphase=install\nchmod 0755 \"$stage/xnode\" \"$stage/xnode-agent\" || fail executable_mode_failed\n\"$stage/xnode\" bootstrap-managed --json < \"$stage/input.json\"\n")
	return b.String(), nil
}

func writeAssetDownload(b *strings.Builder, asset Asset, file string) {
	fmt.Fprintf(b, "curl --http1.1 --fail --silent --show-error --location --proto '=https' --proto-redir '=https' %s -o \"$stage/%s\" || fail download_failed\n", shellSingleQuote(asset.URL), file)
	fmt.Fprintf(b, "phase=verify-assets\nprintf '%%s  %%s\\n' %s \"$stage/%s\" | sha256sum -c - >/dev/null || fail asset_digest_mismatch\nphase=download\n", shellSingleQuote(asset.SHA256), file)
}
