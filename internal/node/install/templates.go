package install

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/wcyws/xui/internal/node/singbox"
)

// This file defines the XUI-owned agent systemd unit template used by
// InstallSystemdUnits. The dedicated Xray service binding template lives in
// xray_unit.go so the existing Agent unit remains unchanged.
//
// The template conventions follow common Linux service files (mirroring
// XTLS/Xray-install): After=network.target, User=, Restart=on-failure,
// RuntimeDirectory=, WantedBy=multi-user.target. XUI does NOT set capability
// bounding (the agent/UDS design is XUI's own and is handled in later PM01
// work), and does NOT install Xray itself.

// UnitTemplate is a rendered-to-be systemd unit: a file name (relative to the
// unit directory, e.g. "xnode-agent.service") and its full text.
type UnitTemplate struct {
	// Name is the unit file name, e.g. "xnode-agent.service".
	Name string
	// Content is the full rendered unit text to write to disk.
	Content string
}

// AgentUnitSpec carries the values substituted into the agent unit template.
type AgentUnitSpec struct {
	// WantsCore orders initial management startup without coupling failures.
	WantsCore bool
	CoreType  string
	// User is the service user. Defaults to "xui" when empty. This slice does
	// not create the system user; that is a later concern.
	User string
	// AgentBinary is the ExecStart binary path (Layout.AgentBinaryPath()).
	AgentBinary string
	// Description overrides the unit Description; defaults when empty.
	Description string
}

// DefaultAgentUDSSocket is the conventional runtime UDS path used by the
// Agent IPC contract. It is not rendered into the systemd unit.
const DefaultAgentUDSSocket = "/run/xui/agent.sock"

// DefaultAgentUser is the conventional XUI service user.
const DefaultAgentUser = "xui"

// RenderAgentUnit renders the minimal xnode-agent.service unit from spec. It
// fills sensible defaults so a zero-valued spec still produces a valid unit.
func RenderAgentUnit(spec AgentUnitSpec) UnitTemplate {
	if spec.User == "" {
		spec.User = DefaultAgentUser
	}
	if spec.AgentBinary == "" {
		spec.AgentBinary = Layout{}.AgentBinaryPath()
	}
	if spec.Description == "" {
		spec.Description = "XUI Node Agent"
	}
	coreOrder := ""
	if spec.WantsCore {
		unit := xrayServiceUnit
		if spec.CoreType == singbox.Type {
			unit = singbox.Unit
		}
		coreOrder = "After=" + unit + "\nWants=" + unit + "\n"
	}
	content := strings.NewReplacer(
		"{{CoreOrder}}", coreOrder,
		"{{Description}}", spec.Description,
		"{{User}}", spec.User,
		"{{AgentBinary}}", spec.AgentBinary,
	).Replace(agentUnitTemplate)
	return UnitTemplate{Name: "xnode-agent.service", Content: content}
}

// agentUnitTemplate is the minimal, XUI-owned xnode-agent.service body. It uses
// RuntimeDirectory (which systemd creates with RuntimeDirectoryMode at start)
// rather than pre-creating /run/xui, and ExecStart points at the installed
// agent binary. Placeholders are substituted by RenderAgentUnit.
const agentUnitTemplate = `[Unit]
Description={{Description}}
After=network.target
{{CoreOrder}}
[Service]
Type=simple
User={{User}}
ExecStart={{AgentBinary}}
Restart=on-failure
RestartPreventExitStatus=23
RuntimeDirectory=xui
RuntimeDirectoryMode=0755

[Install]
WantedBy=multi-user.target
`

// unitFilePath joins a unit directory and a unit file name.
func unitFilePath(unitDir, name string) string { return filepath.Join(unitDir, name) }

// validateUnitName rejects obviously malformed unit file names. A unit name must
// be non-empty, contain no path separators, and end with a recognized suffix.
func validateUnitName(name string) error {
	if name == "" {
		return fmt.Errorf("empty unit name")
	}
	if strings.ContainsAny(name, "/\\") {
		return fmt.Errorf("unit name must not contain a path separator: %q", name)
	}
	for _, suffix := range []string{".service", ".socket", ".timer", ".target", ".path"} {
		if strings.HasSuffix(name, suffix) {
			return nil
		}
	}
	return fmt.Errorf("unit name %q lacks a recognized systemd suffix", name)
}
