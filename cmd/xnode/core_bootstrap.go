package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/singbox"
	"github.com/wcyws/xui/internal/node/slots"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/xray"
)

type bootstrapCore struct {
	Type       string `json:"type"`
	Version    string `json:"version"`
	APIAddress string `json:"api_address"`
}
type managedInput struct {
	NodeID            string          `json:"node_id"`
	NodeRelease       string          `json:"node_release"`
	Core              bootstrapCore   `json:"core"`
	AgentBinary       string          `json:"agent_binary"`
	AgentSHA256       string          `json:"agent_sha256"`
	CLISHA256         string          `json:"cli_sha256"`
	CoreArchive       string          `json:"core_archive"`
	CoreArchiveSHA256 string          `json:"core_archive_sha256"`
	CoreConfig        json.RawMessage `json:"core_config"`
	TaskID            string          `json:"task_id"`
	RetryOf           string          `json:"retry_of,omitempty"`
	PlanID            string          `json:"plan_id"`
}
type managedReceipt struct {
	NodeID            string               `json:"node_id"`
	Arch              string               `json:"arch"`
	NodeRelease       string               `json:"node_release"`
	CoreType          string               `json:"core_type"`
	CoreVersion       string               `json:"core_version"`
	Phase             string               `json:"phase"`
	Outcome           string               `json:"outcome"`
	CompletedActions  []string             `json:"completed_actions"`
	AgentConfigSHA256 string               `json:"agent_config_sha256,omitempty"`
	CoreConfigSHA256  string               `json:"core_config_sha256,omitempty"`
	CoreBootID        string               `json:"core_boot_id,omitempty"`
	Health            *command.AgentHealth `json:"health,omitempty"`
	HealthRequestID   string               `json:"health_request_id,omitempty"`
	SnapshotRequestID string               `json:"snapshot_request_id,omitempty"`
	Snapshot          json.RawMessage      `json:"snapshot,omitempty"`
	ObservedAt        time.Time            `json:"observed_at"`
	ErrorCode         string               `json:"error_code,omitempty"`
}

func cmdManagedBootstrap(args []string) error {
	if len(args) != 1 || args[0] != "--json" {
		return errors.New("bootstrap-managed requires --json and frozen JSON stdin")
	}
	var input managedInput
	decoder := json.NewDecoder(os.Stdin)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return errors.New("invalid frozen bootstrap input")
	}
	var tail any
	if err := decoder.Decode(&tail); err != io.EOF {
		return errors.New("invalid frozen bootstrap input tail")
	}
	receipt, err := runManagedBootstrap(context.Background(), input)
	if writeErr := json.NewEncoder(stdout).Encode(receipt); writeErr != nil {
		return writeErr
	}
	return err
}

func runManagedBootstrap(ctx context.Context, in managedInput) (out managedReceipt, err error) {
	out = managedReceipt{NodeID: in.NodeID, Arch: runtime.GOARCH, NodeRelease: in.NodeRelease, CoreType: in.Core.Type, CoreVersion: in.Core.Version, Phase: "verify-assets", Outcome: "failed"}
	defer func() {
		out.ObservedAt = time.Now().UTC()
		if err != nil {
			out.ErrorCode = "bootstrap." + out.Phase + "_failed"
			if strings.Contains(err.Error(), "existing_installation_conflict") {
				out.ErrorCode = "existing_installation_conflict"
			}
			if strings.Contains(err.Error(), "bootstrap_outcome_unknown") {
				out.Outcome = "unknown"
			}
		}
	}()
	if _, ok := catalog.LookupManagementUpdate(xnodeVersion); ok {
		return out, errors.New("this CLI release is reserved for managed Node updates")
	}
	if os.Geteuid() != 0 {
		return out, errors.New("bootstrap requires root")
	}
	isSingBox := in.Core.Type == singbox.Type
	tag, _ := catalog.BootstrapNodeRelease(in.Core.Type, in.Core.Version)
	eligible := catalog.AllowsBootstrapNodeRelease(in.Core.Type, in.Core.Version, in.NodeRelease, in.RetryOf != "")
	legacyReinstall := in.Core.Type == catalog.Xray && in.Core.Version == "26.9.9"
	if legacyReinstall {
		eligible = catalog.AllowsUnpairedBootstrapNodeRelease(in.NodeRelease)
	}
	if !eligible || in.NodeID == "" || in.NodeRelease == "" || !json.Valid(in.CoreConfig) {
		return out, errors.New("invalid explicit bootstrap input")
	}
	if isSingBox {
		expected, configErr := singbox.ManagementConfig(in.Core.APIAddress)
		if configErr != nil || !bytes.Equal(expected, in.CoreConfig) {
			return out, errors.New("invalid sing-box cold management configuration")
		}
	}
	coreInstall := slots.CoreInstallInput{Type: in.Core.Type, Version: in.Core.Version, Archive: in.CoreArchive, ArchiveSHA256: in.CoreArchiveSHA256}
	// Releases tied to an exact Node tag also pin both native Core digests.
	if tag != "" {
		asset, ok := catalog.LookupAsset(in.Core.Type, in.Core.Version, runtime.GOARCH)
		if !ok || in.CoreArchiveSHA256 != asset.ArchiveSHA256 {
			return out, errors.New("asset_digest_mismatch")
		}
		coreInstall.BinarySHA256 = asset.BinarySHA256
	}
	agentConfig, err := install.MarshalAgentConfig(install.AgentConfigInput{CoreType: in.Core.Type, APIAddress: in.Core.APIAddress})
	if err != nil {
		return out, err
	}
	executable, err := os.Executable()
	if err != nil {
		return out, err
	}
	for _, asset := range []struct{ path, hash string }{{executable, in.CLISHA256}, {in.AgentBinary, in.AgentSHA256}, {in.CoreArchive, in.CoreArchiveSHA256}} {
		hash, err := install.FileSHA256(asset.path)
		if err != nil {
			return out, err
		}
		if hash != asset.hash {
			return out, errors.New("asset_digest_mismatch")
		}
	}
	// Only verified executables are queried for version.
	if "xnode "+in.NodeRelease != "xnode "+xnodeVersion {
		return out, errors.New("CLI version mismatch")
	}
	version, err := exec.CommandContext(ctx, in.AgentBinary, "--version").Output()
	if err != nil {
		return out, err
	}
	if strings.TrimSpace(string(version)) != "xnode-agent "+in.NodeRelease {
		return out, errors.New("Agent version mismatch")
	}
	out.CompletedActions = append(out.CompletedActions, "verified-assets")
	out.Phase = "probe"
	coreUnit := "xray.service"
	if isSingBox {
		coreUnit = singbox.Unit
	}
	extraPaths := install.BootstrapCorePaths(in.Core.Type, in.Core.Version)
	owner, err := install.BeginBootstrap("", in.TaskID, in.RetryOf, in.NodeID, in.PlanID, extraPaths...)
	if err != nil {
		return out, err
	}
	defer owner.Close()
	// The original ownership provider protects the old fixed Core path. The
	// second supported version must satisfy the same ownership check before
	// any installation; an identical unowned binary is still a conflict.
	if in.Core.Version == "26.9.9" {
		path := filepath.Join("/opt/xui/cores/xray", in.Core.Version, "xray")
		if info, statErr := os.Lstat(path); statErr == nil {
			if !info.Mode().IsRegular() || owner.Files[path] == "" {
				return out, errors.New("existing_installation_conflict: selected Core")
			}
			hash, hashErr := install.FileSHA256(path)
			if hashErr != nil {
				return out, hashErr
			}
			if hash != owner.Files[path] {
				return out, errors.New("existing_installation_conflict: selected Core")
			}
		} else if !os.IsNotExist(statErr) {
			return out, statErr
		}
		if !slices.Contains(owner.Paths, path) {
			owner.Paths = append(owner.Paths, path)
		}
	}
	defer func() {
		if err != nil && owner.Started {
			out.Outcome = "unknown"
		}
	}()
	if err := checkStoppedServices(ctx, owner, isSingBox); err != nil {
		return out, err
	}
	if owner.StateInitialized {
		if err := verifyInitialState(in.NodeID); err != nil {
			return out, err
		}
	}
	// Save explicit safe input, not JSON config/credentials or successful state.
	owner.Input, _ = json.Marshal(map[string]any{"node_release": in.NodeRelease, "core": in.Core, "cli_sha256": in.CLISHA256, "agent_sha256": in.AgentSHA256, "core_archive_sha256": in.CoreArchiveSHA256, "core_config_sha256": shaText(in.CoreConfig), "agent_config_sha256": shaText(agentConfig)})
	if err := owner.Save(); err != nil {
		return out, err
	}
	out.Phase = "install"
	if err := installVerifiedCLI(executable, in.CLISHA256); err != nil {
		return out, err
	}
	if err := owner.RecordFile("/usr/local/bin/xnode"); err != nil {
		return out, err
	}
	out.CompletedActions = append(out.CompletedActions, "installed-cli")
	installed, err := slots.InstallCore(ctx, coreInstall)
	if err != nil {
		return out, err
	}
	if err := owner.RecordFile(installed.Binary); err != nil {
		return out, err
	}
	out.CompletedActions = append(out.CompletedActions, "installed-core")
	out.Phase = "init"
	initialized, initErr := install.NewBootstrapper().InitNodeDetailed(install.InitNodeConfig{NodeID: in.NodeID, AgentBinary: in.AgentBinary, ServiceUser: "root", CoreType: in.Core.Type, APIAddress: in.Core.APIAddress})
	for _, step := range initialized.Steps {
		out.CompletedActions = append(out.CompletedActions, "init-"+step)
		var path string
		switch step {
		case "state":
			owner.StateInitialized = true
		case "agent-config":
			path = "/etc/xui/agent/config.json"
		case "agent":
			path = "/usr/local/bin/xnode-agent"
		case "units":
			path = "/etc/systemd/system/xnode-agent.service"
		}
		if path != "" {
			if step == "units" {
				if err := os.Chmod(path, 0644); err != nil {
					return out, errors.Join(initErr, err)
				}
			}
			if err := owner.RecordFile(path); err != nil {
				return out, errors.Join(initErr, err)
			}
		}
	}
	if err := owner.Save(); err != nil {
		return out, errors.Join(initErr, err)
	}
	if initErr != nil {
		out.Phase = "init-" + initialized.FailurePhase
		return out, initErr
	}
	if err := verifyInitialState(in.NodeID); err != nil {
		return out, err
	}
	out.AgentConfigSHA256, err = install.FileSHA256("/etc/xui/agent/config.json")
	if err != nil {
		return out, err
	}
	if out.AgentConfigSHA256 != shaText(agentConfig) {
		return out, errors.New("Agent config changed")
	}
	out.Phase = "core"
	provider := xray.NewRuntimeStatusProvider()
	startCore := provider.StartConfiguredCore
	readBoot := provider.GetXrayBootID
	var singBoxStartup singbox.Runtime
	if isSingBox {
		observeManagement := func(ctx context.Context) (singbox.Runtime, error) {
			// Full observation reads the installed executable and verifies the live API.
			verifyCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			observed, err := singbox.Observe(verifyCtx, in.Core.APIAddress)
			if err == nil && observed.Version != in.Core.Version {
				return singbox.Runtime{}, errors.New("sing-box runtime does not match the bootstrap Core version")
			}
			return observed, err
		}
		startCore = func(ctx context.Context, c xray.ConfiguredCore) (xray.RuntimeStatus, error) {
			installer := install.NewUnitInstaller()
			if err := installer.BindSingBoxService(c.Binary, c.ConfigPath); err != nil {
				return xray.RuntimeStatus{}, err
			}
			if err := exec.CommandContext(ctx, "systemctl", "start", singbox.Unit).Run(); err != nil {
				return xray.RuntimeStatus{}, err
			}
			// Type=simple does not wait for the management API to become ready.
			probeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			for {
				err := singbox.Probe(probeCtx, in.Core.APIAddress)
				if err == nil {
					break
				}
				if probeCtx.Err() != nil {
					return xray.RuntimeStatus{}, err
				}
				time.Sleep(50 * time.Millisecond)
			}
			observed, err := observeManagement(ctx)
			if err != nil {
				return xray.RuntimeStatus{}, err
			}
			singBoxStartup = observed
			return xray.RuntimeStatus{PID: observed.PID}, nil
		}
		readBoot = func(ctx context.Context) (string, error) {
			observed, err := observeManagement(ctx)
			return observed.BootID, err
		}
	}
	// The wrapper marks the irreversible boundary before calling the actual
	// binder/start provider. Configuration failures remain safely retryable.
	runtime := initialStart{start: startCore, unit: coreUnit, owner: owner}
	started, startErr := slots.InstallInitialCore(ctx, runtime, slots.InitialCoreInput{CoreType: in.Core.Type, Core: xray.ConfiguredCore{Binary: installed.Binary, ConfigPath: "/etc/xui/core/config.json"}, Config: in.CoreConfig})
	if started.Check.Started && started.Check.ExitCode == 0 {
		out.CompletedActions = append(out.CompletedActions, "core-checked")
	}
	if startErr == nil {
		out.CompletedActions = append(out.CompletedActions, "core-started")
	}
	if started.ConfigPublished {
		if e := owner.RecordFile("/etc/xui/core/config.json"); e != nil {
			return out, errors.Join(startErr, e)
		}
	}
	if startErr != nil {
		out.Phase = started.FailurePhase
		if owner.Started {
			out.Outcome = "unknown"
		}
		return out, startErr
	}
	out.Outcome = "unknown" // Every subsequent failed/missing receipt may be running.
	if isSingBox {
		out.CoreBootID = singBoxStartup.BootID
		out.CoreConfigSHA256 = singBoxStartup.ConfigSHA256
	} else {
		out.CoreBootID, err = readBoot(ctx)
		if err != nil {
			return out, err
		}
		out.CoreConfigSHA256, err = install.FileSHA256("/etc/xui/core/config.json")
		if err != nil {
			return out, err
		}
	}
	if out.CoreConfigSHA256 != shaText(in.CoreConfig) {
		return out, errors.New("Core config changed")
	}
	out.Phase = "start"
	if err := exec.CommandContext(ctx, "systemctl", "enable", coreUnit, "xnode-agent.service").Run(); err != nil {
		return out, err
	}
	out.CompletedActions = append(out.CompletedActions, "services-enabled")
	if err := exec.CommandContext(ctx, "systemctl", "start", "xnode-agent.service").Run(); err != nil {
		return out, err
	}
	out.CompletedActions = append(out.CompletedActions, "agent-started")
	// Type=simple reports before the UDS has been created. Bound this startup
	// readiness wait; it does not restart or replay any operation.
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(install.DefaultAgentUDSSocket); err == nil {
			break
		}
		if time.Now().After(deadline) {
			return out, errors.New("Agent socket unavailable")
		}
		time.Sleep(25 * time.Millisecond)
	}
	out.Phase = "health"
	raw, envelope, err := forwardCommand(install.DefaultAgentUDSSocket, "agent.health", json.RawMessage(`{}`))
	if err != nil {
		return out, err
	}
	var response struct {
		Data command.AgentHealth `json:"data"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return out, err
	}
	out.Health = &response.Data
	out.HealthRequestID = envelope.RequestID
	if !*envelope.OK || !response.Data.DBHealthy || !response.Data.CoreHealthy || response.Data.CoreType != in.Core.Type {
		return out, errors.New("management health is not healthy")
	}
	out.CompletedActions = append(out.CompletedActions, "fresh-health")
	raw, envelope, err = forwardCommand(install.DefaultAgentUDSSocket, "snapshot", json.RawMessage(`{}`))
	if err != nil {
		return out, err
	}
	var snapshot struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return out, err
	}
	if !*envelope.OK {
		return out, errors.New("snapshot query failed")
	}
	out.CompletedActions = append(out.CompletedActions, "fresh-snapshot")
	out.Snapshot = snapshot.Data
	out.SnapshotRequestID = envelope.RequestID
	boot, err := readBoot(ctx)
	if err != nil {
		return out, err
	}
	if boot != out.CoreBootID {
		return out, errors.New("Core boot changed")
	}
	for _, pair := range []struct{ path, hash string }{{"/etc/xui/core/config.json", out.CoreConfigSHA256}, {"/etc/xui/agent/config.json", out.AgentConfigSHA256}} {
		h, e := install.FileSHA256(pair.path)
		if e != nil || h != pair.hash {
			return out, errors.New("configuration changed during bootstrap")
		}
	}
	if err := verifyAgentExecutable(ctx); err != nil {
		return out, err
	}
	out.Phase = "completed"
	out.Outcome = "managed"
	return out, nil
}

type initialStart struct {
	start func(context.Context, xray.ConfiguredCore) (xray.RuntimeStatus, error)
	unit  string
	owner *install.BootstrapOwnership
}

func (s initialStart) StartConfiguredCore(ctx context.Context, c xray.ConfiguredCore) (xray.RuntimeStatus, error) {
	s.owner.Started = true
	if err := s.owner.Save(); err != nil {
		return xray.RuntimeStatus{}, err
	}
	status, startErr := s.start(ctx, c)
	// The original provider created this unit in our owned installation
	// window. Keep a failed start's real result and record any generated unit;
	// a missing unit after an earlier failure is not synthesized.
	unit := filepath.Join("/etc/systemd/system", s.unit)
	if _, err := os.Lstat(unit); err == nil {
		if err := os.Chmod(unit, 0644); err != nil {
			return status, errors.Join(startErr, err)
		}
		if err := s.owner.RecordFile(unit); err != nil {
			return status, errors.Join(startErr, err)
		}
	} else if !os.IsNotExist(err) {
		return status, errors.Join(startErr, err)
	}
	return status, startErr
}
func shaText(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }
func installVerifiedCLI(source, hash string) error {
	const target = "/usr/local/bin/xnode"
	if current, err := install.FileSHA256(target); err == nil {
		if current != hash {
			return errors.New("existing_installation_conflict: xnode")
		}
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll("/usr/local/bin", 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Chmod(0755)
	}
	return errors.Join(err, f.Close())
}
func checkStoppedServices(ctx context.Context, owner *install.BootstrapOwnership, isSingBox bool) error {
	units := []string{"xray.service", "xnode-agent.service"}
	if isSingBox {
		units = append(units, singbox.Unit)
	}
	for _, unit := range units {
		raw, err := exec.CommandContext(ctx, "systemctl", "is-active", unit).Output()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || (exit.ExitCode() != 3 && exit.ExitCode() != 4) || (strings.TrimSpace(string(raw)) != "inactive" && strings.TrimSpace(string(raw)) != "failed") {
			return fmt.Errorf("existing_installation_conflict: active or unknown %s", unit)
		}
		raw, err = exec.CommandContext(ctx, "systemctl", "show", unit, "--property=FragmentPath", "--property=DropInPaths").Output()
		if err != nil {
			return err
		}
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			key, value, _ := strings.Cut(line, "=")
			if key == "DropInPaths" && value != "" {
				return errors.New("existing_installation_conflict: drop-in")
			}
			if key == "FragmentPath" && value != "" && owner.Files[value] == "" {
				return errors.New("existing_installation_conflict: loaded unit")
			}
		}
	}
	return nil
}
func verifyInitialState(nodeID string) error {
	db, err := core.OpenStateDB("/var/lib/xui/state.db")
	if err != nil {
		return err
	}
	defer db.Close()
	id, err := core.NewMetaRepository(db).GetMeta(core.NodeIDMetaKey)
	if err != nil {
		return err
	}
	if id != nodeID {
		return errors.New("existing_installation_conflict: Node identity")
	}
	c, err := counters.NewCounterRepo(db).Get(counters.TrafficScope{Type: "node", ID: nodeID})
	if err != nil {
		return err
	}
	if c.CycleUsage != 0 || c.UplinkTotal != 0 || c.DownlinkTotal != 0 || c.LastRawUplink != 0 || c.LastRawDownlink != 0 || c.XrayBootID != "" {
		return errors.New("existing_installation_conflict: existing usage")
	}
	for _, table := range []string{"running_config", "current_traffic_policy"} {
		var n int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
			return err
		}
		if n != 0 {
			return errors.New("existing_installation_conflict: business state")
		}
	}
	return nil
}
func verifyAgentExecutable(ctx context.Context) error {
	_, actual, err := readAgentExecutable(ctx)
	if err != nil {
		return err
	}
	installed, err := os.Stat(install.Layout{}.AgentBinaryPath())
	if err != nil {
		return err
	}
	if !os.SameFile(actual, installed) {
		return errors.New("Agent executable mismatch")
	}
	return nil
}

func readAgentExecutable(ctx context.Context) (int, os.FileInfo, error) {
	raw, err := exec.CommandContext(ctx, "systemctl", "show", "xnode-agent.service", "--property=MainPID", "--value").Output()
	if err != nil {
		return 0, nil, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pid <= 0 {
		return 0, nil, errors.New("Agent not running")
	}
	process := fmt.Sprintf("/proc/%d/", pid)
	actual, err := os.Stat(process + "exe")
	if err != nil {
		return 0, nil, err
	}
	argv, err := os.ReadFile(process + "cmdline")
	if err != nil {
		return 0, nil, err
	}
	if !bytes.Equal(argv, []byte((install.Layout{}).AgentBinaryPath()+"\x00")) {
		return 0, nil, errors.New("Agent arguments mismatch")
	}
	return pid, actual, nil
}
