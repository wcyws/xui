package install

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/wcyws/xui/internal/node/singbox"
)

const xrayServiceUnit = "xray.service"

// RenderXrayUnit exposes the same pure unit source used by BindXrayService.
// DD can compare its package before reinstalling without writing a unit or
// invoking systemd. Rendering and path validation remain in one place.
func RenderXrayUnit(binary, configPath string) (UnitTemplate, error) {
	return renderXrayUnit(binary, configPath)
}

// renderXrayUnit renders the fixed xray.service binding. The binary and config
// paths are command arguments, not shell text, so they use systemd's command
// line escaping and are not passed through a shell.
func renderXrayUnit(binary, configPath string) (UnitTemplate, error) {
	escapedBinary, err := escapeSystemdExecPath(binary)
	if err != nil {
		return UnitTemplate{}, fmt.Errorf("binary path: %w", err)
	}
	escapedConfig, err := escapeSystemdExecPath(configPath)
	if err != nil {
		return UnitTemplate{}, fmt.Errorf("config path: %w", err)
	}

	content := strings.NewReplacer(
		"{{Binary}}", escapedBinary,
		"{{Config}}", escapedConfig,
	).Replace(xrayUnitTemplate)
	return UnitTemplate{Name: xrayServiceUnit, Content: content}, nil
}

// escapeSystemdExecPath applies only the escaping needed for a systemd
// ExecStart argument. Each path is quoted as one argument; control characters
// cannot be represented by this unit contract and are rejected.
func escapeSystemdExecPath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path is empty")
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("path must be absolute: %q", path)
	}

	var escaped strings.Builder
	escaped.Grow(len(path) + 2)
	escaped.WriteByte('"')
	for _, r := range path {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("path contains control character")
		}
		switch r {
		case '\\':
			escaped.WriteString(`\\`)
		case '"':
			escaped.WriteByte('\\')
			escaped.WriteRune(r)
		case '$':
			escaped.WriteString(`$$`)
		case '%':
			escaped.WriteString(`%%`)
		default:
			escaped.WriteRune(r)
		}
	}
	escaped.WriteByte('"')
	return escaped.String(), nil
}

const xrayUnitTemplate = `[Unit]
Description=Xray Service
After=network.target nss-lookup.target

[Service]
Type=simple
ExecStart=/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- {{Binary}} run -config {{Config}}
Restart=on-failure
RestartPreventExitStatus=23

[Install]
WantedBy=multi-user.target
`

// BindXrayService installs and reloads the fixed xray.service, then verifies
// that systemd loaded this unit file without any drop-in override. It does not
// start, enable, stop, or otherwise inspect the service state.
func (u UnitInstaller) BindXrayService(binary, configPath string) error {
	const op = "BindXrayService"
	if u.DryRun {
		return fmt.Errorf("%s does not support DryRun", op)
	}

	template, err := renderXrayUnit(binary, configPath)
	if err != nil {
		return errUnitRenderFailed(op, xrayServiceUnit, err)
	}
	return u.bindCoreUnit(op, template)
}

func (u UnitInstaller) BindSingBoxService(binary, configPath string) error {
	const op = "BindSingBoxService"
	if u.DryRun {
		return fmt.Errorf("%s does not support DryRun", op)
	}
	escapedBinary, err := escapeSystemdExecPath(binary)
	if err != nil {
		return errUnitRenderFailed(op, singbox.Unit, err)
	}
	escapedConfig, err := escapeSystemdExecPath(configPath)
	if err != nil {
		return errUnitRenderFailed(op, singbox.Unit, err)
	}
	content := strings.NewReplacer("{{Binary}}", escapedBinary, "{{Config}}", escapedConfig).Replace(singBoxUnitTemplate)
	return u.bindCoreUnit(op, UnitTemplate{Name: singbox.Unit, Content: content})
}

// The XUI service consumes a single managed file through the official run
// command. The cold management configuration requires no extra capabilities.
const singBoxUnitTemplate = `[Unit]
Description=sing-box service
Documentation=https://sing-box.sagernet.org
After=network.target nss-lookup.target

[Service]
Type=simple
ExecStart={{Binary}} run -c {{Config}}
Restart=on-failure

[Install]
WantedBy=multi-user.target
`

func (u UnitInstaller) bindCoreUnit(op string, template UnitTemplate) error {
	if err := u.Install([]UnitTemplate{template}); err != nil {
		return err
	}

	runner := u.runner
	if runner == nil {
		runner = ExecRunner{}
	}
	showArgs := []string{
		"show",
		template.Name,
		"--property=FragmentPath",
		"--property=DropInPaths",
	}
	output, err := runner.Output("systemctl", showArgs...)
	if err != nil {
		return fmt.Errorf("%s: systemctl show failed: %w", op, err)
	}

	unitDir := u.UnitDir
	if unitDir == "" {
		unitDir = u.Layout.Path("units")
	}
	return verifyXrayUnitProperties(op, string(output), unitFilePath(unitDir, template.Name))
}

func verifyXrayUnitProperties(op, output, expectedFragment string) error {
	var fragmentPath string
	var dropInPaths string
	var haveFragmentPath, haveDropInPaths bool
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch key {
		case "FragmentPath":
			fragmentPath = value
			haveFragmentPath = true
		case "DropInPaths":
			dropInPaths = value
			haveDropInPaths = true
		}
	}

	if !haveFragmentPath || !haveDropInPaths {
		return fmt.Errorf("%s: systemctl show omitted FragmentPath or DropInPaths", op)
	}
	if fragmentPath != expectedFragment {
		return fmt.Errorf("%s: loaded FragmentPath %q, want %q", op, fragmentPath, expectedFragment)
	}
	if strings.TrimSpace(dropInPaths) != "" {
		return fmt.Errorf("%s: %s has drop-in paths %q", op, filepath.Base(expectedFragment), dropInPaths)
	}
	return nil
}
