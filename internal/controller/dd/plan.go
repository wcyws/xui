// Package dd coordinates reinstall through the existing management and recovery
// providers. A persistent plan records facts, never a destructive admission.
package dd

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"reflect"

	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/node/events"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/xray"
)

// ManagementPlan binds the unchanged original package to the exact public
// management foundation. It is private Controller material, not an HTTP DTO.
type ManagementPlan struct {
	PackageSHA256 string                 `json:"package_sha256"`
	Bootstrap     bootstrap.Plan         `json:"bootstrap"`
	Manifest      events.RuntimeManifest `json:"manifest"`
}

// BuildManagementPlan is read-only toward the Node. It validates the complete
// package, then rejects any difference before preparing a destructive boot.
// The later target still runs the original Node preview and ValidateTarget.
func BuildManagementPlan(ctx context.Context, nodeID string, options bootstrap.Options, packagePath, directory string, resolver bootstrap.ReleaseResolver) (out ManagementPlan, err error) {
	input, err := os.Open(packagePath)
	if err != nil {
		return out, err
	}
	pack, stageErr := events.StageRuntimePackage(ctx, input, directory)
	err = errors.Join(stageErr, input.Close())
	if pack != nil {
		defer func() { err = errors.Join(err, pack.Cleanup()) }()
	}
	if err != nil {
		return out, err
	}
	if err = events.ValidateContents(ctx, pack); err != nil {
		return out, err
	}
	manifest := pack.Manifest
	if manifest.NodeID != nodeID || (manifest.Architecture != "amd64" && manifest.Architecture != "arm64") || manifest.CoreVersion != options.Core.Version || manifest.CLIVersion != "xnode "+options.NodeRelease || manifest.AgentVersion != "xnode-agent "+options.NodeRelease {
		return out, errors.New("DD package identity, platform or exact release differs")
	}
	plan, err := bootstrap.BuildReinstallPlan(ctx, nodeID, options, resolver)
	if err != nil {
		return out, err
	}
	layout := manifest.Layout
	core := xray.ConfiguredCore{Binary: "/opt/xui/cores/xray/" + options.Core.Version + "/xray", ConfigPath: "/etc/xui/core/config.json"}
	units := []string{"/etc/systemd/system/xray.service", "/etc/systemd/system/xnode-agent.service"}
	if layout.StateDBPath != "/var/lib/xui/state.db" || layout.AgentConfigPath != "/etc/xui/agent/config.json" || layout.APIAddress != options.Core.APIAddress || layout.Core != core || layout.CLIBinary != "/usr/local/bin/xnode" || layout.AgentBinary != "/usr/local/bin/xnode-agent" || !reflect.DeepEqual(layout.ServiceFiles, units) {
		return out, errors.New("DD package canonical management binding differs")
	}
	agentConfig, err := os.ReadFile(pack.PathFor(layout.AgentConfigPath))
	if err != nil {
		return out, err
	}
	if !bytes.Equal(agentConfig, plan.AgentConfig) {
		return out, errors.New("DD package exact Agent configuration differs")
	}
	unit, err := install.RenderXrayUnit(core.Binary, core.ConfigPath)
	if err != nil {
		return out, err
	}
	agentUnit := install.RenderAgentUnit(install.AgentUnitSpec{User: "root", WantsCore: true})
	coreDigest, ok := xray.TrustedCoreDigest(options.Core.Version, manifest.Architecture)
	if !ok {
		return out, errors.New("DD package Core is unsupported")
	}
	type dependency struct {
		digest string
		mode   uint32
	}
	hash := func(raw []byte) string { sum := sha256.Sum256(raw); return hex.EncodeToString(sum[:]) }
	expected := map[string]dependency{
		layout.CLIBinary:   {plan.Release.CLI[manifest.Architecture].SHA256, 0755},
		layout.AgentBinary: {plan.Release.Agent[manifest.Architecture].SHA256, 0755},
		core.Binary:        {coreDigest, 0755},
		units[0]:           {hash([]byte(unit.Content)), 0644},
		units[1]:           {hash([]byte(agentUnit.Content)), 0644},
	}
	for _, entry := range manifest.Entries {
		if entry.Purpose != "dependency" {
			continue
		}
		want, found := expected[entry.Path]
		if !found || entry.SHA256 != want.digest || entry.Mode != want.mode {
			return out, fmt.Errorf("DD package exact management dependency differs: %s", entry.Path)
		}
		delete(expected, entry.Path)
	}
	// Bootstrap installs only its declared fixed assets. Extra runtime assets
	// are not silently omitted or converted into a different package.
	if len(expected) != 0 || len(layout.Dependencies) != 0 {
		return out, errors.New("DD package dependencies do not match the management foundation")
	}
	digest, err := events.FileSHA256(ctx, packagePath)
	if err != nil {
		return out, err
	}
	return ManagementPlan{PackageSHA256: digest, Bootstrap: plan, Manifest: manifest}, nil
}
