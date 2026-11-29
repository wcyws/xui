//go:build linux

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/singbox"
)

func cmdManagementUpdate(args []string) error {
	if len(args) != 1 || args[0] != "--json" {
		return errors.New("update-managed requires --json and frozen JSON stdin")
	}
	var in install.ManagementUpdateInput
	dec := json.NewDecoder(os.Stdin)
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		return errors.New("one frozen management update input required")
	}
	result, err := runManagementUpdate(context.Background(), in)
	return errors.Join(err, json.NewEncoder(stdout).Encode(result))
}

func runManagementUpdate(ctx context.Context, in install.ManagementUpdateInput) (out install.ManagementUpdateReceipt, err error) {
	out = install.ManagementUpdateReceipt{ManagementUpdateIdentity: in.ManagementUpdateIdentity, Arch: runtime.GOARCH, Phase: "verify-assets", Outcome: "failed"}
	defer func() {
		out.ObservedAt = time.Now().UTC()
		if err != nil {
			out.ErrorCode = "management_update." + out.Phase + "_failed"
		}
	}()
	pair, ok := catalog.LookupManagementUpdate(xnodeVersion)
	if os.Geteuid() != 0 || !ok || in.NodeRelease != xnodeVersion || in.SourceRelease != pair.SourceNodeRelease ||
		in.NodeID == "" || in.OperationID == "" || in.PlanID == "" {
		return out, errors.New("invalid management update input or execution identity")
	}
	layout := install.Layout{}
	oldCLI := install.ManagementBinary{Path: layout.XnodeBinaryPath(), SHA256: in.SourceCLISHA256, Version: pair.SourceNodeRelease}
	oldAgent := install.ManagementBinary{Path: layout.AgentBinaryPath(), SHA256: in.SourceAgentSHA256, Version: pair.SourceNodeRelease}
	newCLI := install.ManagementBinary{Path: oldCLI.Path, SHA256: in.CLISHA256, Version: xnodeVersion}
	newAgent := install.ManagementBinary{Path: oldAgent.Path, SHA256: in.AgentSHA256, Version: xnodeVersion}
	self, err := os.Executable()
	if err != nil {
		return out, err
	}
	if self != filepath.Join("/var/tmp", "xui-management-update-"+in.OperationID, "xnode") {
		return out, errors.New("management update requires the staged candidate CLI")
	}
	candidateAgent := filepath.Join(filepath.Dir(self), "xnode-agent")
	for _, file := range []struct{ path, digest string }{{self, newCLI.SHA256}, {candidateAgent, newAgent.SHA256}} {
		if err := verifyManagementFile(file.path, file.digest); err != nil {
			return out, err
		}
	}
	versionCtx, cancelVersion := context.WithTimeout(ctx, 5*time.Second)
	versionErr := verifyManagementVersion(versionCtx, candidateAgent, "xnode-agent "+xnodeVersion)
	cancelVersion()
	if versionErr != nil {
		return out, versionErr
	}
	out.Phase = "management-preflight"
	preflightCtx, cancelPreflight := context.WithTimeout(ctx, 10*time.Second)
	defer cancelPreflight()
	lock, err := install.LockNodeInstallation("")
	if err != nil {
		return out, err
	}
	defer lock.Close()
	before := &install.ManagementState{}
	out.Before = before
	if err := readManagementFiles(preflightCtx, before, oldCLI, oldAgent); err != nil {
		return out, err
	}
	cfgHash, err := install.FileSHA256(agent.AgentConfigPath)
	if err != nil {
		return out, err
	}
	cfg, err := agent.LoadAgentConfig()
	if err != nil || cfg.Core.Type != singbox.Type {
		return out, errors.Join(errors.New("managed sing-box Agent configuration required"), err)
	}
	if err := readLoadedManagement(preflightCtx, before, cfg, in.NodeID, cfgHash, pair.CoreVersion, oldAgent, newAgent); err != nil {
		return out, err
	}
	if before.Loaded.ManagementBinary != oldAgent || !before.Loaded.MatchesInstalled {
		return out, errors.New("loaded Agent does not match the verified source executable")
	}
	stageCLI, err := install.StageManagementBinary(self, newCLI.Path, newCLI.SHA256)
	if err != nil {
		return out, err
	}
	defer os.Remove(stageCLI)
	stageAgent, err := install.StageManagementBinary(candidateAgent, newAgent.Path, newAgent.SHA256)
	if err != nil {
		return out, err
	}
	defer os.Remove(stageAgent)
	if err := preflightCtx.Err(); err != nil {
		return out, err
	}
	cancelPreflight()
	out.Phase = "management-agent-publish"
	if err := os.Rename(stageAgent, newAgent.Path); err != nil {
		return out, err
	}
	out.AgentReplaced = true
	out.Outcome = "partial"
	after := &install.ManagementState{CLI: before.CLI, Agent: &newAgent}
	out.After = after
	out.Phase = "management-agent-restart"
	out.RestartRequested = true
	restartCtx, cancelRestart := context.WithTimeout(ctx, 90*time.Second)
	// Keep systemd's After ordering while scheduling a job only for Agent.
	restartErr := exec.CommandContext(restartCtx, "systemctl", "--job-mode=ignore-requirements", "try-restart", "xnode-agent.service").Run()
	cancelRestart()
	if restartErr != nil {
		out.Outcome = "unknown"
		readCtx, cancelRead := context.WithTimeout(ctx, 5*time.Second)
		defer cancelRead()
		return out, errors.Join(restartErr, readLoadedManagement(readCtx, after, cfg, in.NodeID, cfgHash, pair.CoreVersion, oldAgent, newAgent))
	}
	out.Phase = "management-agent-health"
	readyCtx, cancelReady := context.WithTimeout(ctx, 5*time.Second)
	if err := waitForManagementAgent(readyCtx, after, cfg, in.NodeID, cfgHash, pair.CoreVersion, oldAgent, newAgent); err != nil {
		cancelReady()
		out.Outcome = "unknown"
		return out, err
	}
	cancelReady()
	if after.Loaded.PID == before.Loaded.PID || *after.Core != *before.Core {
		out.Outcome = "unknown"
		return out, errors.New("new Agent or unchanged Core process could not be confirmed")
	}
	out.Phase = "management-cli-publish"
	if err := os.Rename(stageCLI, newCLI.Path); err != nil {
		return out, err
	}
	out.CLIReplaced = true
	out.Phase, out.Outcome = "management-readback", "unknown"
	verifyCtx, cancelVerify := context.WithTimeout(ctx, 8*time.Second)
	defer cancelVerify()
	observed := &install.ManagementState{}
	if err := readManagementFiles(verifyCtx, observed, newCLI, newAgent); err != nil {
		out.After = observed
		return out, err
	}
	out.After = observed
	if err := readLoadedManagement(verifyCtx, observed, cfg, in.NodeID, cfgHash, pair.CoreVersion, oldAgent, newAgent); err != nil {
		return out, err
	}
	if observed.Loaded.ManagementBinary != newAgent || !observed.Loaded.MatchesInstalled || observed.Loaded.PID == before.Loaded.PID || *observed.Core != *before.Core {
		return out, errors.New("management readback did not confirm the new Agent and unchanged Core")
	}
	out.Phase, out.Outcome = "completed", "updated"
	return out, nil
}

func verifyManagementFile(path, expected string) error {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.Join(errors.New("management executable path is not a regular file"), err)
	}
	actual, err := install.FileSHA256(path)
	if err != nil || actual != expected {
		return errors.Join(errors.New("management executable digest mismatch"), err)
	}
	return nil
}

func verifyManagementVersion(ctx context.Context, path, expected string) error {
	out, err := exec.CommandContext(ctx, path, "--version").Output()
	if err != nil || strings.TrimSpace(string(out)) != expected {
		return errors.Join(errors.New("management executable version mismatch"), err)
	}
	return nil
}

func readManagementFiles(ctx context.Context, state *install.ManagementState, cli, agent install.ManagementBinary) error {
	for _, file := range []struct {
		binary install.ManagementBinary
		name   string
		out    **install.ManagementBinary
	}{{cli, "xnode", &state.CLI}, {agent, "xnode-agent", &state.Agent}} {
		if err := verifyManagementFile(file.binary.Path, file.binary.SHA256); err != nil {
			return err
		}
		if err := verifyManagementVersion(ctx, file.binary.Path, file.name+" "+file.binary.Version); err != nil {
			return err
		}
		*file.out = &file.binary
	}
	return nil
}

func waitForManagementAgent(ctx context.Context, state *install.ManagementState, cfg agent.AgentConfig, nodeID, cfgHash, coreVersion string, oldAgent, newAgent install.ManagementBinary) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		attempt := install.ManagementState{CLI: state.CLI, Agent: state.Agent}
		err := readLoadedManagement(ctx, &attempt, cfg, nodeID, cfgHash, coreVersion, oldAgent, newAgent)
		if attempt.Loaded != nil {
			*state = attempt
		}
		if err == nil && state.Loaded.ManagementBinary == newAgent && state.Loaded.MatchesInstalled {
			return nil
		}
		select {
		case <-ctx.Done():
			return errors.Join(errors.New("verified Agent did not become ready"), err, ctx.Err())
		case <-ticker.C:
		}
	}
}

func readLoadedManagement(ctx context.Context, state *install.ManagementState, cfg agent.AgentConfig, nodeID, cfgHash, coreVersion string, oldAgent, newAgent install.ManagementBinary) error {
	pid, info, err := readAgentExecutable(ctx)
	if err != nil {
		return err
	}
	loadedPath := fmt.Sprintf("/proc/%d/exe", pid)
	loadedDigest, err := install.FileSHA256(loadedPath)
	if err != nil {
		return err
	}
	actual := install.ManagementBinary{Path: newAgent.Path, SHA256: loadedDigest}
	switch loadedDigest {
	case oldAgent.SHA256:
		actual.Version = oldAgent.Version
	case newAgent.SHA256:
		actual.Version = newAgent.Version
	}
	onDisk, err := os.Lstat(actual.Path)
	if err != nil {
		return err
	}
	stat := info.Sys().(*syscall.Stat_t)
	state.Loaded = &install.ManagementAgentProcess{ManagementBinary: actual, PID: pid, Inode: stat.Ino, Device: uint64(stat.Dev), MatchesInstalled: os.SameFile(info, onDisk)}
	observed, err := singbox.Observe(ctx, cfg.Core.APIAddress)
	if err != nil {
		return err
	}
	state.Core = &observed
	if observed.Version != coreVersion {
		return errors.New("required management Core version is not running")
	}
	hash, err := install.FileSHA256(agent.AgentConfigPath)
	if err != nil || cfgHash != hash {
		return errors.Join(errors.New("Agent configuration changed during management update"), err)
	}
	state.AgentConfigSHA256 = hash
	health, snapshotID, err := readManagementSnapshot(ctx, cfg.IPCSocketPath, pid, nodeID, observed)
	if err != nil {
		return err
	}
	state.Health, state.SnapshotID = &health, snapshotID
	currentPID, currentExecutable, err := readAgentExecutable(ctx)
	if err != nil || currentPID != pid || !os.SameFile(info, currentExecutable) {
		return errors.Join(errors.New("loaded Agent changed during observation"), err)
	}
	return nil
}

func readManagementSnapshot(ctx context.Context, socket string, pid int, nodeID string, core singbox.Runtime) (install.ManagementUpdateHealth, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", socket)
	if err != nil {
		return install.ManagementUpdateHealth{}, "", err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return install.ManagementUpdateHealth{}, "", err
	}
	if err := verifyAgentPeer(conn.(*net.UnixConn), pid); err != nil {
		return install.ManagementUpdateHealth{}, "", err
	}
	raw, envelope, err := exchangeAgentCommand(conn, "snapshot", json.RawMessage(`{}`))
	if err != nil || !*envelope.OK {
		return install.ManagementUpdateHealth{}, "", errors.Join(errors.New("management snapshot unavailable"), err)
	}
	var snapshot struct {
		Data struct {
			Schema string `json:"schema_version"`
			Core   struct {
				Value singbox.Runtime `json:"value"`
				Error *string         `json:"error"`
			} `json:"sing_box"`
			Management struct {
				Value install.ManagementUpdateHealth `json:"value"`
				Error *string                        `json:"error"`
			} `json:"management_health"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return install.ManagementUpdateHealth{}, "", err
	}
	data := snapshot.Data
	if data.Schema != "snapshot.xui/v1" || data.Core.Error != nil || data.Core.Value != core || data.Management.Error != nil || !install.HealthyManagementNode(&data.Management.Value, nodeID) {
		return install.ManagementUpdateHealth{}, "", errors.New("snapshot did not confirm the same healthy Node and Core process")
	}
	return data.Management.Value, envelope.RequestID, nil
}

func verifyAgentPeer(conn *net.UnixConn, pid int) error {
	raw, err := conn.SyscallConn()
	if err != nil {
		return err
	}
	var creds *syscall.Ucred
	var sockErr error
	if err := raw.Control(func(fd uintptr) {
		creds, sockErr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return err
	}
	if sockErr != nil {
		return sockErr
	}
	if int(creds.Pid) != pid {
		return errors.New("management snapshot socket peer is not the loaded Agent")
	}
	return nil
}
