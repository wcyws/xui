package quota

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	"github.com/wcyws/xui/internal/node/xray"
)

// EnforcementRuntime is the production PM08 runtime used by F05.
type EnforcementRuntime interface {
	GetXrayBootID(context.Context) (string, error)
	RestartActive(context.Context) (xray.RuntimeStatus, error)
	ReplaceHysteriaUsers(context.Context, xray.ConfiguredCore, []byte) (xray.ReplaceHysteriaUsersResult, error)
}

type ApplyEnforcementRequest struct {
	Plan            EnforcementPlan
	RevisionID      string
	CoreType        string
	Core            xray.ConfiguredCore
	CompleteConfig  []byte
	EffectiveConfig []byte
	APIAddress      string
	Previous        *ApplyReport
	RebuiltStatus   *xray.RuntimeStatus
}

type ApplyAction struct {
	Kind      string
	InboundID string
	ClientID  string
}

// ApplyReport is a receipt for this F05 invocation and Core lifetime only.
// Complete does not assert that the enclosing Apply or Agent is ready.
type ApplyReport struct {
	NodeID         string
	RevisionID     string
	Core           xray.ConfiguredCore
	APIAddress     string
	CoreBootID     string
	CoreRebuilt    bool
	ConfigReplaced bool
	Actions        []ApplyAction
	Recorded       []enforcement.EnforcementState
	Complete       bool
}

// ApplyEnforcementPlan applies one matched plan in the caller's exclusive
// application window. A failed or partial receipt must be followed by a
// controlled Core rebuild before another invocation.
func ApplyEnforcementPlan(ctx context.Context, runtime EnforcementRuntime, reports *enforcement.EnforcementRepo, request ApplyEnforcementRequest) (ApplyReport, error) {
	result := ApplyReport{NodeID: request.Plan.NodeID, RevisionID: request.RevisionID, Core: request.Core, APIAddress: request.APIAddress}
	if ctx == nil {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: nil context")
	}
	if err := ctx.Err(); err != nil {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: context: %w", err)
	}
	if runtime == nil || reports == nil || request.CoreType != "xray" || request.Plan.NodeID == "" || request.RevisionID == "" ||
		request.Core.Binary == "" || request.Core.ConfigPath == "" || request.APIAddress == "" {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: missing runtime, repository, Xray type or actual plan/Core binding")
	}
	if request.Plan.Node.Allowed && request.Plan.Node.Reason != "" || !request.Plan.Node.Allowed && request.Plan.Node.Reason != "node_quota" {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: contradictory node decision")
	}
	targets, err := matchApplyTargets(request.Plan, request.CompleteConfig)
	if err != nil {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: match plan and complete config: %w", err)
	}
	if err := matchEffectiveConfig(request.Plan, request.CompleteConfig, request.EffectiveConfig); err != nil {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: match effective config: %w", err)
	}
	boot, err := runtime.GetXrayBootID(ctx)
	if err != nil {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: current Core boot: %w", err)
	}
	pid, err := applyBootPID(boot)
	if err != nil {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: current Core boot: %w", err)
	}
	result.CoreBootID = boot
	previous := request.Previous
	if previous != nil && (!previous.Complete || previous.NodeID != result.NodeID || previous.RevisionID != result.RevisionID ||
		previous.Core != result.Core || previous.APIAddress != result.APIAddress || previous.CoreBootID == "") {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: previous receipt does not match this binding; controlled rebuild required")
	}
	if request.RebuiltStatus != nil {
		if request.RebuiltStatus.PID <= 0 || request.RebuiltStatus.PID != pid || previous != nil && previous.CoreBootID == boot {
			return result, fmt.Errorf("quota: ApplyEnforcementPlan: rebuild status does not identify a new current Core boot")
		}
		result.CoreRebuilt = true
	} else if previous == nil || previous.CoreBootID != boot {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: controlled rebuild required for current Core boot")
	}

	if len(targets.inbounds) == 0 {
		// Explicit deletion may leave only the original management inbound.
		// There are no business handlers to disable or restore for either A
		// decision; still verify the actual file and record the current Node.
		if err := checkEffectiveFile(request.Core.ConfigPath, request.EffectiveConfig); err != nil {
			return result, err
		}
		return recordFullAllowed(ctx, runtime, reports, request, targets, result)
	}

	users := xray.NewUserProvider(request.APIAddress)
	if result.CoreRebuilt {
		if err := checkEffectiveFile(request.Core.ConfigPath, request.EffectiveConfig); err != nil {
			return result, err
		}
		if err := checkRunningUsers(ctx, runtime, users, request.Plan, result.CoreBootID); err != nil {
			return result, err
		}
	}
	// A caller-observed rebuild always enters the full branch. Persisted rows
	// are considered only with a complete same-boot receipt.
	if !result.CoreRebuilt {
		old, err := reportedDecisions(reports, request.Plan.NodeID, targets)
		if err != nil {
			return result, fmt.Errorf("quota: ApplyEnforcementPlan: daily reports: %w", err)
		}
		if old.node != request.Plan.Node.Allowed {
			if !request.Plan.Node.Allowed {
				return applyDisabledNode(ctx, runtime, users, reports, request, targets, result)
			}
			// RemoveInbound deletes whole handlers. Rebuild from the caller's
			// same-revision active file, then apply every current restriction.
			if !targets.hasHysteria {
				if err := checkEffectiveFile(request.Core.ConfigPath, request.EffectiveConfig); err != nil {
					return result, err
				}
				status, err := runtime.RestartActive(ctx)
				if err != nil {
					return result, fmt.Errorf("quota: ApplyEnforcementPlan: restore handlers: %w", err)
				}
				if status.PID <= 0 {
					return result, fmt.Errorf("quota: ApplyEnforcementPlan: restore handlers returned non-positive PID")
				}
				if err := adoptRebuiltBoot(ctx, runtime, &result, boot, status.PID); err != nil {
					return result, err
				}
				result.Actions = append(result.Actions, ApplyAction{Kind: "restart_active"})
				result.CoreRebuilt = true
				if err := checkRunningUsers(ctx, runtime, users, request.Plan, result.CoreBootID); err != nil {
					return result, err
				}
				return recordFullAllowed(ctx, runtime, reports, request, targets, result)
			}
			return applyFullAllowed(ctx, runtime, users, reports, request, targets, result)
		}
		if !request.Plan.Node.Allowed {
			if err := checkApplyBoot(ctx, runtime, result.CoreBootID); err != nil {
				return result, err
			}
			result.Complete = true
			return result, nil
		}
		for _, client := range targets.clients {
			if client.hysteria && old.clients[client.id] != client.decision.Allowed {
				return applyFullAllowed(ctx, runtime, users, reports, request, targets, result)
			}
		}
		for _, client := range targets.clients {
			if old.clients[client.id] == client.decision.Allowed {
				continue
			}
			for _, target := range client.vless {
				if client.decision.Allowed {
					err = EnableVLESSClient(ctx, users, []VLESSClientEnableTarget{{InboundTag: target.tag, User: target.user}})
				} else {
					err = DisableVLESSClient(ctx, users, VLESSClientBinding{Email: target.email, InboundTags: []string{target.tag}})
				}
				if err != nil {
					return result, fmt.Errorf("quota: ApplyEnforcementPlan client_id=%q inbound_id=%q: %w", client.id, target.inboundID, err)
				}
				kind := "remove_vless_user"
				if client.decision.Allowed {
					kind = "add_vless_user"
				}
				result.Actions = append(result.Actions, ApplyAction{Kind: kind, InboundID: target.inboundID, ClientID: client.id})
			}
			if err := checkApplyBoot(ctx, runtime, result.CoreBootID); err != nil {
				return result, err
			}
			if err := recordApply(reports, &result, "client", client.id, client.decision); err != nil {
				return result, err
			}
		}
		if err := checkApplyBoot(ctx, runtime, result.CoreBootID); err != nil {
			return result, err
		}
		result.Complete = true
		return result, nil
	}
	if !request.Plan.Node.Allowed {
		return applyDisabledNode(ctx, runtime, users, reports, request, targets, result)
	}
	return recordFullAllowed(ctx, runtime, reports, request, targets, result)
}

type applyOldDecisions struct {
	node    bool
	clients map[string]bool
}

func reportedDecisions(reports *enforcement.EnforcementRepo, nodeID string, targets applyTargets) (applyOldDecisions, error) {
	rows, err := reports.List()
	if err != nil {
		return applyOldDecisions{}, err
	}
	old := applyOldDecisions{clients: make(map[string]bool, len(targets.clients))}
	foundNode := false
	needed := make(map[string]bool, len(targets.clients))
	for _, client := range targets.clients {
		needed[client.id] = true
	}
	for _, row := range rows {
		if row.Scope.Type == "node" && row.Scope.ID == nodeID {
			old.node, foundNode = row.Allowed, true
		}
		if row.Scope.Type == "client" && needed[row.Scope.ID] {
			old.clients[row.Scope.ID] = row.Allowed
		}
	}
	if !foundNode || len(old.clients) != len(needed) {
		return applyOldDecisions{}, fmt.Errorf("same-boot report lacks node or client row; controlled rebuild required")
	}
	return old, nil
}

func applyDisabledNode(ctx context.Context, runtime EnforcementRuntime, users *xray.UserProvider, reports *enforcement.EnforcementRepo, request ApplyEnforcementRequest, targets applyTargets, result ApplyReport) (ApplyReport, error) {
	removed, coreErr := DisableNodeTraffic(ctx, users, NodeTrafficDisableRequest{Plan: request.Plan, CompleteConfig: request.CompleteConfig})
	for _, id := range removed {
		result.Actions = append(result.Actions, ApplyAction{Kind: "remove_inbound", InboundID: id})
	}
	if err := checkApplyBoot(ctx, runtime, result.CoreBootID); err != nil {
		return result, errors.Join(coreErr, err)
	}
	inboundDecisions := make(map[string]Decision, len(targets.inbounds))
	for _, inbound := range targets.inbounds {
		inboundDecisions[inbound.plan.InboundID] = inbound.plan.Decision
	}
	for _, id := range removed {
		if err := recordApply(reports, &result, "inbound", id, inboundDecisions[id]); err != nil {
			return result, errors.Join(coreErr, err)
		}
	}
	if coreErr != nil {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: disable node: %w", coreErr)
	}
	for _, client := range targets.clients {
		if err := recordApply(reports, &result, "client", client.id, Decision{Reason: "parent_disabled"}); err != nil {
			return result, err
		}
	}
	if err := recordApply(reports, &result, "node", request.Plan.NodeID, request.Plan.Node); err != nil {
		return result, err
	}
	if err := checkApplyBoot(ctx, runtime, result.CoreBootID); err != nil {
		return result, err
	}
	result.Complete = true
	return result, nil
}

func applyFullAllowed(ctx context.Context, runtime EnforcementRuntime, users *xray.UserProvider, reports *enforcement.EnforcementRepo, request ApplyEnforcementRequest, targets applyTargets, result ApplyReport) (ApplyReport, error) {
	oldBoot := result.CoreBootID
	replaced, err := ApplyHysteriaClientChanges(ctx, runtime, HysteriaClientChanges{Plan: request.Plan, Core: request.Core, CompleteConfig: request.CompleteConfig, EffectiveConfig: request.EffectiveConfig})
	result.ConfigReplaced = replaced.ConfigReplaced
	if replaced.ConfigReplaced {
		result.Actions = append(result.Actions, ApplyAction{Kind: "replace_hysteria_users"})
	}
	if err != nil {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: replace Hysteria users: %w", err)
	}
	if replaced.RuntimeStatus.PID <= 0 {
		return result, fmt.Errorf("quota: ApplyEnforcementPlan: Hysteria restart returned non-positive PID")
	}
	if err := adoptRebuiltBoot(ctx, runtime, &result, oldBoot, replaced.RuntimeStatus.PID); err != nil {
		return result, err
	}
	result.Actions = append(result.Actions, ApplyAction{Kind: "restart_active"})
	result.CoreRebuilt = true
	if err := checkRunningUsers(ctx, runtime, users, request.Plan, result.CoreBootID); err != nil {
		return result, err
	}
	return recordFullAllowed(ctx, runtime, reports, request, targets, result)
}

func recordFullAllowed(ctx context.Context, runtime EnforcementRuntime, reports *enforcement.EnforcementRepo, request ApplyEnforcementRequest, targets applyTargets, result ApplyReport) (ApplyReport, error) {
	if err := checkApplyBoot(ctx, runtime, result.CoreBootID); err != nil {
		return result, err
	}
	for _, client := range targets.clients {
		if err := recordApply(reports, &result, "client", client.id, client.decision); err != nil {
			return result, err
		}
	}
	for _, inbound := range targets.inbounds {
		if err := recordApply(reports, &result, "inbound", inbound.plan.InboundID, Decision{Allowed: true}); err != nil {
			return result, err
		}
	}
	if err := recordApply(reports, &result, "node", request.Plan.NodeID, request.Plan.Node); err != nil {
		return result, err
	}
	if err := checkApplyBoot(ctx, runtime, result.CoreBootID); err != nil {
		return result, err
	}
	result.Complete = true
	return result, nil
}

func checkEffectiveFile(path string, effective []byte) error {
	active, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("quota: ApplyEnforcementPlan: read current effective file: %w", err)
	}
	if !bytes.Equal(active, effective) {
		return fmt.Errorf("quota: ApplyEnforcementPlan: current effective file differs from plan candidate")
	}
	return nil
}

func checkRunningUsers(ctx context.Context, runtime EnforcementRuntime, users *xray.UserProvider, plan EnforcementPlan, boot string) error {
	if err := checkApplyBoot(ctx, runtime, boot); err != nil {
		return err
	}
	for _, inbound := range plan.Inbounds {
		actual, err := users.GetInboundUserEmails(ctx, inbound.XrayTag)
		if err != nil {
			return fmt.Errorf("quota: ApplyEnforcementPlan: read running inbound %q users: %w", inbound.XrayTag, err)
		}
		allowed := make(map[string]bool, len(inbound.Members))
		if plan.Node.Allowed && inbound.Decision.Allowed {
			for _, member := range inbound.Members {
				if member.Decision.Allowed {
					allowed[member.XrayUserStatIdentity] = true
				}
			}
		}
		if len(actual) != len(allowed) {
			return fmt.Errorf("quota: ApplyEnforcementPlan: running inbound %q user set differs from plan", inbound.XrayTag)
		}
		for _, email := range actual {
			if !allowed[email] {
				return fmt.Errorf("quota: ApplyEnforcementPlan: running inbound %q user set differs from plan", inbound.XrayTag)
			}
			delete(allowed, email)
		}
	}
	return checkApplyBoot(ctx, runtime, boot)
}

func recordApply(reports *enforcement.EnforcementRepo, result *ApplyReport, kind, id string, decision Decision) error {
	row := enforcement.EnforcementState{Scope: counters.TrafficScope{Type: kind, ID: id}, Allowed: decision.Allowed, Reason: decision.Reason}
	if err := reports.Upsert(row); err != nil {
		return fmt.Errorf("quota: ApplyEnforcementPlan: record %s %q: %w", kind, id, err)
	}
	result.Recorded = append(result.Recorded, row)
	return nil
}

func applyBootPID(boot string) (int, error) {
	pidText, startText, ok := strings.Cut(boot, ":")
	pid, pidErr := strconv.Atoi(pidText)
	start, startErr := strconv.ParseUint(startText, 10, 64)
	if !ok || pidErr != nil || startErr != nil || pid <= 0 || start == 0 {
		return 0, fmt.Errorf("invalid positive PID/starttime boot identity")
	}
	return pid, nil
}

func adoptRebuiltBoot(ctx context.Context, runtime EnforcementRuntime, result *ApplyReport, oldBoot string, pid int) error {
	boot, err := runtime.GetXrayBootID(ctx)
	if err != nil {
		return fmt.Errorf("quota: ApplyEnforcementPlan: rebuilt Core boot: %w", err)
	}
	actualPID, err := applyBootPID(boot)
	if err != nil || actualPID != pid || boot == oldBoot {
		return fmt.Errorf("quota: ApplyEnforcementPlan: rebuilt Core boot does not match new positive runtime PID")
	}
	result.CoreBootID = boot
	return nil
}

func checkApplyBoot(ctx context.Context, runtime EnforcementRuntime, expected string) error {
	boot, err := runtime.GetXrayBootID(ctx)
	if err != nil {
		return fmt.Errorf("quota: ApplyEnforcementPlan: final Core boot: %w", err)
	}
	if boot != expected {
		return fmt.Errorf("quota: ApplyEnforcementPlan: Core boot changed during enforcement")
	}
	return nil
}
