package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/node/install"
	"golang.org/x/crypto/ssh"
)

const ManagementUpdateTaskKind = "node.management.update"

type ConfirmedCommandRunner interface {
	RunConfirmed(context.Context, string, nodes.SSHTrustSnapshot, string, []byte) (sshtransport.CommandResult, error)
}

type managementUpdateDependencies struct {
	trust                    nodes.SSHTrustReader
	resolveManagementRelease func(context.Context, string) (Release, error)
	runner                   ConfirmedCommandRunner
}

type managementUpdatePlan struct {
	NodeID string
	Source Release
	Target Release
	Trust  nodes.SSHTrustSnapshot
	ID     string
}

type managementUpdateResult struct {
	NodeID      string                           `json:"node_id"`
	PlanID      string                           `json:"plan_id"`
	Source      Release                          `json:"source"`
	Target      Release                          `json:"target"`
	Outcome     string                           `json:"outcome"`
	Phase       string                           `json:"phase"`
	ErrorCode   string                           `json:"error_code,omitempty"`
	SSHExitCode *int                             `json:"ssh_exit_code,omitempty"`
	Receipt     *install.ManagementUpdateReceipt `json:"receipt,omitempty"`
}

func (s *Service) ConfigureManagementUpdate(trust nodes.SSHTrustReader, resolveManagementRelease func(context.Context, string) (Release, error), runner ConfirmedCommandRunner) {
	s.managementUpdate = managementUpdateDependencies{trust: trust, resolveManagementRelease: resolveManagementRelease, runner: runner}
}

func ParseManagementUpdate(raw []byte) (string, error) {
	fields, err := optionObject(raw)
	var tag string
	if err != nil || len(fields) != 1 || json.Unmarshal(fields["node_release"], &tag) != nil {
		return "", derrors.New(derrors.CodeInvalid, "select the exact management update release")
	}
	if _, ok := catalog.LookupManagementUpdate(tag); !ok {
		return "", derrors.New(derrors.CodeInvalid, "select the exact management update release")
	}
	return tag, nil
}

func (s *Service) UpdateManagement(ctx context.Context, nodeID, tag string) (contracttask.Task, error) {
	pair, ok := catalog.LookupManagementUpdate(tag)
	if !ok {
		return contracttask.Task{}, derrors.New(derrors.CodeInvalid, "select the exact management update release")
	}
	deps := s.managementUpdate
	if deps.trust == nil || deps.resolveManagementRelease == nil || deps.runner == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "management update is unavailable")
	}
	node, err := s.nodes.Get(ctx, nodeID)
	if err != nil {
		return contracttask.Task{}, err
	}
	trust, err := deps.trust.ReadSSHTrust(ctx, nodeID)
	if err != nil {
		return contracttask.Task{}, err
	}
	if !trust.Confirmed || trust.TrustEndpoint != trust.Endpoint || trust.Endpoint != nodes.NodeEndpoint(node) || trust.CredentialID != node.CredentialID {
		return contracttask.Task{}, derrors.New(derrors.CodeConflict, "confirm and test the saved Node SSH key before updating management")
	}
	resolveSource := s.resolver.Resolve
	if _, ok := catalog.LookupManagementUpdate(pair.SourceNodeRelease); ok {
		resolveSource = deps.resolveManagementRelease
	}
	source, err := resolveSource(ctx, pair.SourceNodeRelease)
	if err != nil || source.Tag != pair.SourceNodeRelease || source.Commit != pair.SourceCommit ||
		pair.SourceReleaseID != 0 && (source.ID != pair.SourceReleaseID || source.MetadataCommit != pair.SourceMetadataCommit) {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "trusted source Node release unavailable").WithWrap(err)
	}
	target, err := deps.resolveManagementRelease(ctx, tag)
	if err != nil || target.Tag != tag {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "trusted management update release unavailable").WithWrap(err)
	}
	plan := managementUpdatePlan{NodeID: nodeID, Source: source, Target: target, Trust: trust}
	raw, err := json.Marshal(plan)
	if err != nil {
		return contracttask.Task{}, err
	}
	plan.ID = digest(raw)
	payload, _ := json.Marshal(plan.result("queued", "queued"))
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		task, err := s.creator.CreateTask(ctx, ManagementUpdateTaskKind, &nodeID, payload)
		if err == nil {
			s.pending.Store(task.ID, plan)
		}
		return task, err
	})
}

func (p managementUpdatePlan) result(phase, outcome string) managementUpdateResult {
	return managementUpdateResult{NodeID: p.NodeID, PlanID: p.ID, Source: p.Source, Target: p.Target, Phase: phase, Outcome: outcome}
}

func (s *Service) HandleManagementUpdate(ctx context.Context, task contracttask.Task) error {
	value, ok := s.pending.LoadAndDelete(task.ID)
	if !ok {
		return errors.New("frozen management update input unavailable")
	}
	plan := value.(managementUpdatePlan)
	result := plan.result("probe", "running")
	if err := ctx.Err(); err != nil {
		result.Outcome, result.Phase, result.ErrorCode = "unknown", "unknown", "management_update.process_interrupted"
		return errors.Join(err, s.persistManagementUpdate(ctx, task.ID, result, 0))
	}
	if err := s.persistManagementUpdate(ctx, task.ID, result, 0); err != nil {
		return err
	}
	identity := install.ManagementUpdateIdentity{NodeID: plan.NodeID, OperationID: task.ID, PlanID: plan.ID, SourceRelease: plan.Source.Tag, NodeRelease: plan.Target.Tag}
	remote, runErr := s.managementUpdate.runner.RunConfirmed(ctx, plan.NodeID, plan.Trust, "/bin/sh -s", []byte(managementUpdateScript(plan, identity)))
	var receipt install.ManagementUpdateReceipt
	decodeErr := json.Unmarshal(remote.Stdout, &receipt)
	identityMatches := decodeErr == nil && receipt.ManagementUpdateIdentity == identity && (receipt.Arch == "" || receipt.Arch == "amd64" || receipt.Arch == "arm64")
	if identityMatches && !receipt.ObservedAt.IsZero() {
		result.Receipt = &receipt
	}
	var exit *ssh.ExitError
	exitKnown := runErr == nil || errors.As(runErr, &exit)
	if exitKnown {
		result.SSHExitCode = &remote.ExitCode
	}
	progress := 0
	var outcomeErr error
	switch {
	case !exitKnown && sshTrustConflict(runErr):
		result.Outcome, result.ErrorCode = "failed", "management_update.ssh_trust_changed"
		outcomeErr = runErr
	case exitKnown && identityMatches && remote.ExitCode != 0 && knownManagementFailure(receipt):
		result.Outcome, result.Phase, result.ErrorCode = receipt.Outcome, receipt.Phase, receipt.ErrorCode
		if receipt.Outcome == "unknown" {
			result.Phase = "unknown"
		}
		outcomeErr = errors.New("management update did not complete")
	case runErr == nil && remote.ExitCode == 0 && identityMatches && verifyManagementUpdate(plan, receipt):
		result.Outcome, result.Phase, progress = "updated", "completed", 100
	default:
		result.Outcome, result.Phase, result.ErrorCode = "unknown", "unknown", "management_update.receipt_unknown"
		outcomeErr = errors.New("management update result is unknown")
	}
	return errors.Join(outcomeErr, s.persistManagementUpdate(ctx, task.ID, result, progress))
}

func knownManagementFailure(r install.ManagementUpdateReceipt) bool {
	if r.ErrorCode == "" || r.Phase == "" || r.CLIReplaced && !r.RestartRequested || r.RestartRequested && !r.AgentReplaced {
		return false
	}
	switch r.Outcome {
	case "failed":
		return !r.AgentReplaced
	case "partial", "unknown":
		return r.AgentReplaced && !r.ObservedAt.IsZero()
	default:
		return false
	}
}

func sshTrustConflict(err error) bool {
	var trust *nodes.SSHTrustRequired
	code, _ := derrors.CodeOf(err)
	return code == derrors.CodeConflict || errors.As(err, &trust)
}

func managementUpdateScript(plan managementUpdatePlan, identity install.ManagementUpdateIdentity) string {
	var b strings.Builder
	base, _ := json.Marshal(identity)
	base = base[:len(base)-1] // Add observed architecture and phase at failure time.
	b.WriteString("set -eu\numask 077\nphase=probe\narch=\n")
	fmt.Fprintf(&b, `fail() { printf '%%s,"arch":"%%s","phase":"%%s","outcome":"failed","error_code":"%%s"}\n' %s "$arch" "$phase" "$1"; exit 1; }`+"\n", shellSingleQuote(string(base)))
	b.WriteString(`[ "$(id -u)" = 0 ] || fail root_required
. /etc/os-release
[ "$ID" = debian ] || fail unsupported_os
case "$VERSION_ID" in 12|13) ;; *) fail unsupported_os;; esac
`)
	b.WriteString(nativeDownloadArchitecture)
	b.WriteString(`[ -d /run/systemd/system ] || fail systemd_unavailable
command -v curl >/dev/null 2>&1 || fail curl_unavailable
`)
	fmt.Fprintf(&b, "stage=%s\nmkdir -m 700 -- \"$stage\" || fail staging_conflict\ntrap 'rm -rf -- \"$stage\"' EXIT\n", shellSingleQuote("/var/tmp/xui-management-update-"+identity.OperationID))
	b.WriteString("phase=download\ncase \"$arch\" in\n")
	for _, arch := range []string{"amd64", "arm64"} {
		fmt.Fprintf(&b, "%s)\n", arch)
		writeAssetDownload(&b, plan.Target.CLI[arch], "xnode")
		writeAssetDownload(&b, plan.Target.Agent[arch], "xnode-agent")
		in := install.ManagementUpdateInput{ManagementUpdateIdentity: identity,
			SourceCLISHA256: plan.Source.CLI[arch].SHA256, SourceAgentSHA256: plan.Source.Agent[arch].SHA256,
			CLISHA256: plan.Target.CLI[arch].SHA256, AgentSHA256: plan.Target.Agent[arch].SHA256}
		raw, _ := json.Marshal(in)
		fmt.Fprintf(&b, "cat > \"$stage/input.json\" <<'XUI_FROZEN_INPUT'\n%s\nXUI_FROZEN_INPUT\n;;\n", raw)
	}
	b.WriteString("esac\nphase=verify-assets\nchmod 0755 \"$stage/xnode\" \"$stage/xnode-agent\" || fail executable_mode_failed\n\"$stage/xnode\" update-managed --json < \"$stage/input.json\"\n")
	return b.String()
}

func verifyManagementUpdate(p managementUpdatePlan, r install.ManagementUpdateReceipt) bool {
	if r.Outcome != "updated" || r.Phase != "completed" || r.ErrorCode != "" || r.ObservedAt.IsZero() || !r.AgentReplaced || !r.RestartRequested || !r.CLIReplaced ||
		(r.Arch != "amd64" && r.Arch != "arm64") {
		return false
	}
	pair, ok := catalog.LookupManagementUpdate(p.Target.Tag)
	if !ok {
		return false
	}
	core, ok := catalog.LookupAsset(catalog.SingBox, pair.CoreVersion, r.Arch)
	if !ok || !verifyManagementState(p.NodeID, p.Source, r.Arch, pair.CoreVersion, core.BinarySHA256, r.Before) ||
		!verifyManagementState(p.NodeID, p.Target, r.Arch, pair.CoreVersion, core.BinarySHA256, r.After) {
		return false
	}
	return *r.Before.Core == *r.After.Core && r.Before.SnapshotID != r.After.SnapshotID && r.Before.AgentConfigSHA256 == r.After.AgentConfigSHA256 &&
		r.Before.Loaded.PID != r.After.Loaded.PID && (r.Before.Loaded.Inode != r.After.Loaded.Inode || r.Before.Loaded.Device != r.After.Loaded.Device)
}

func verifyManagementState(nodeID string, release Release, arch, coreVersion, coreHash string, state *install.ManagementState) bool {
	if state == nil || state.CLI == nil || state.Agent == nil || state.Loaded == nil || state.Core == nil || state.SnapshotID == "" || !install.HealthyManagementNode(state.Health, nodeID) {
		return false
	}
	layout := install.Layout{}
	cli := install.ManagementBinary{Path: layout.XnodeBinaryPath(), Version: release.Tag, SHA256: release.CLI[arch].SHA256}
	agent := install.ManagementBinary{Path: layout.AgentBinaryPath(), Version: release.Tag, SHA256: release.Agent[arch].SHA256}
	return *state.CLI == cli && *state.Agent == agent && state.Loaded.ManagementBinary == agent && state.Loaded.MatchesInstalled && state.Loaded.PID > 0 && state.Loaded.Inode > 0 && digestPattern.MatchString(state.AgentConfigSHA256) &&
		state.Core.PID > 0 && strings.HasPrefix(state.Core.BootID, strconv.Itoa(state.Core.PID)+":") &&
		state.Core.Version == coreVersion && state.Core.BinarySHA256 == coreHash && digestPattern.MatchString(state.Core.ConfigSHA256) && state.Core.APIAddress != ""
}

func (s *Service) persistManagementUpdate(ctx context.Context, id string, r managementUpdateResult, progress int) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return s.persistPayload(ctx, id, raw, r.Phase, progress)
}

func (s *Service) recoverManagementUpdates(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: ManagementUpdateTaskKind})
	if err != nil {
		return err
	}
	for _, task := range previous {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		var result managementUpdateResult
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			return err
		}
		result.Outcome, result.Phase, result.ErrorCode = "unknown", "unknown", "management_update.process_interrupted"
		if err := s.persistManagementUpdate(ctx, task.ID, result, task.Progress); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "unknown", task.Progress); err != nil {
			return err
		}
	}
	return nil
}
