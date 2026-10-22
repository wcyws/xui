package deployment

import (
	"encoding/json"
	"errors"
	"path/filepath"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
)

// These carriers decode the existing Node public wire, including its exported
// field casing. They contain no configuration, authentication, plan or policy.
type CoreBinding struct{ Binary, ConfigPath string }
type EnforcementAction struct{ Kind, InboundID, ClientID string }
type EnforcementState struct {
	Scope   struct{ Type, ID string }
	Allowed bool
	Reason  string
}
type EnforcementReport struct {
	NodeID, RevisionID          string
	Core                        CoreBinding
	APIAddress, CoreBootID      string
	CoreRebuilt, ConfigReplaced bool
	Actions                     []EnforcementAction
	Recorded                    []EnforcementState
	Complete                    bool
}
type RecoveryReport struct {
	RevisionID, CoreType, CoreVersion string
	Core                              CoreBinding
	Enforcement                       EnforcementReport
	FailurePhase                      string
	Restored                          bool
}
type NodeApplyResponse struct {
	Apply        bundle.ApplyResult `json:"apply"`
	Enforcement  EnforcementReport  `json:"enforcement"`
	Recovery     *RecoveryReport    `json:"recovery,omitempty"`
	FailurePhase string             `json:"failure_phase"`
}
type ApplyReceipt struct {
	RequestID string                `json:"request_id"`
	OK        bool                  `json:"ok"`
	Data      NodeApplyResponse     `json:"data"`
	Error     *command.CommandError `json:"error,omitempty"`
}

var errReceipt = errors.New("deployment receipt is incomplete or does not match this Push")

func parseApplyReceipt(raw []byte, plan DeploymentPlan) (ApplyReceipt, error) {
	var response struct {
		Type      string                `json:"type"`
		RequestID string                `json:"request_id"`
		OK        *bool                 `json:"ok"`
		Data      *NodeApplyResponse    `json:"data"`
		Error     *command.CommandError `json:"error"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return ApplyReceipt{}, errReceipt
	}
	if response.Type != command.ResponseType || response.RequestID == "" || response.OK == nil || response.Data == nil {
		return ApplyReceipt{}, errReceipt
	}
	data := *response.Data
	m := plan.Manifest
	if data.Apply.NodeID != "" && data.Apply.NodeID != m.NodeID || data.Apply.RevisionID != "" && data.Apply.RevisionID != m.RevisionID || data.Apply.CoreType != "" && data.Apply.CoreType != m.CoreType {
		return ApplyReceipt{}, errReceipt
	}
	if data.Enforcement.NodeID != "" && data.Enforcement.NodeID != m.NodeID || data.Enforcement.RevisionID != "" && data.Enforcement.RevisionID != m.RevisionID {
		return ApplyReceipt{}, errReceipt
	}
	receipt := ApplyReceipt{RequestID: response.RequestID, OK: *response.OK, Data: data, Error: response.Error}
	if !receipt.OK {
		if response.Error == nil || response.Error.Code != "node.deploy_apply_failed" || data.Apply.Status != bundle.StatusFailed || data.FailurePhase == "" {
			return ApplyReceipt{}, errReceipt
		}
		if data.FailurePhase != "read" && data.FailurePhase != "binding" && (data.Apply.NodeID != m.NodeID || data.Apply.RevisionID != m.RevisionID) {
			return ApplyReceipt{}, errReceipt
		}
		return receipt, nil
	}
	if response.Error != nil || !successfulReceipt(plan, receipt) {
		return ApplyReceipt{}, errReceipt
	}
	return receipt, nil
}

func successfulReceipt(plan DeploymentPlan, receipt ApplyReceipt) bool {
	d := receipt.Data
	a, e, m := d.Apply, d.Enforcement, plan.Manifest
	if !receipt.OK || a.NodeID != m.NodeID || a.RevisionID != m.RevisionID || a.RunningRevisionID != m.RevisionID || a.CoreType != m.CoreType || a.RuntimeState != bundle.RuntimeStateApplied || a.Status != bundle.StatusSucceeded || d.FailurePhase != "" || d.Recovery != nil {
		return false
	}
	if e.NodeID != m.NodeID || e.RevisionID != m.RevisionID || !e.Complete || !e.CoreRebuilt || e.CoreBootID == "" || !filepath.IsAbs(e.Core.Binary) || !filepath.IsAbs(e.Core.ConfigPath) || e.APIAddress != plan.APIAddress {
		return false
	}
	var binaryHash string
	required := map[bundle.StageName]bool{
		bundle.StageValidate: false, bundle.StageCheckConfig: false, bundle.StageApplyConfig: false,
		bundle.StageReconcileLimits: false, bundle.StageApplyPolicy: false, bundle.StageRecord: false,
	}
	for _, stage := range a.Stages {
		seen, ok := required[stage.Name]
		if !ok || seen || stage.Status != bundle.StatusSucceeded || stage.Detail["revision_id"] != m.RevisionID {
			return false
		}
		switch stage.Name {
		case bundle.StageCheckConfig:
			if stage.Detail["core_version"] != m.CoreVersion || stage.Detail["binary_path"] != e.Core.Binary || !trustedReceiptDigest(m.CoreVersion, stage.Detail["binary_sha256"]) {
				return false
			}
			binaryHash = stage.Detail["binary_sha256"]
			if stage.Detail["started"] != "true" || stage.Detail["exit_code"] != "0" {
				return false
			}
		case bundle.StageApplyConfig:
			if stage.Detail["core_version"] != m.CoreVersion || stage.Detail["binary_path"] != e.Core.Binary || stage.Detail["binary_sha256"] != binaryHash {
				return false
			}
			if stage.Detail["config_replaced"] != "true" || stage.Detail["rebuilt_pid"] == "" {
				return false
			}
		case bundle.StageReconcileLimits:
			if stage.Detail["complete"] != "true" || stage.Detail["core_boot_id"] != e.CoreBootID {
				return false
			}
		case bundle.StageApplyPolicy:
			if stage.Detail["applied"] != "true" {
				return false
			}
		case bundle.StageRecord:
			if stage.Detail["recorded"] != "true" || stage.Detail["running_revision_id"] != m.RevisionID || stage.Detail["runtime_state"] != "applied" {
				return false
			}
		}
		required[stage.Name] = true
	}
	for _, seen := range required {
		if !seen {
			return false
		}
	}
	return true
}

func trustedReceiptDigest(version, hash string) bool {
	switch version {
	case "26.7.28":
		return hash == "64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d" || hash == "4b8af237444801bf17b3dc10a1c5c24581fbe3d433eba3d78c6c3a0da1df56fc"
	case "26.9.9":
		return hash == "c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a" || hash == "c1defe42b6db958a97c5e049a02a00a4baaedaca7b51c1c229f0830e288acef5"
	default:
		return false
	}
}
