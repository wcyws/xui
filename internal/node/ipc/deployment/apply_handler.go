package deployment

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/xray"
)

const (
	CommandDeployApply                 = "deploy.apply"
	EventDeployApply                   = "CMD_DEPLOY_APPLY"
	CodeDeployApplyFailed derrors.Code = "node.deploy_apply_failed"
)

type ApplyProvider interface {
	Apply(context.Context, string) (deploy.MatchedBundleApplyResult, error)
}

// ApplyResponse exposes only the public summary and actual execution receipts.
// Complete configs, policy documents and internal plans remain in Go results.
type ApplyResponse struct {
	Apply        bundle.ApplyResult `json:"apply"`
	Enforcement  quota.ApplyReport  `json:"enforcement"`
	Recovery     *ApplyRecovery     `json:"recovery,omitempty"`
	FailurePhase string             `json:"failure_phase"`
}

type ApplyRecovery struct {
	RevisionID   string
	CoreType     string
	CoreVersion  string
	Core         xray.ConfiguredCore
	Enforcement  quota.ApplyReport
	FailurePhase string
	Restored     bool
}

func NewApplyHandler(provider ApplyProvider) command.Handler {
	return func(ctx context.Context, raw []byte) ([]byte, error) {
		var request command.CommandRequest
		var payload struct {
			BundlePath string `json:"bundle_path"`
		}
		if err := json.Unmarshal(raw, &request); err != nil {
			return nil, applyCommandError(err)
		}
		if err := json.Unmarshal(request.Payload, &payload); err != nil {
			return nil, applyCommandError(err)
		}
		if !filepath.IsAbs(payload.BundlePath) {
			return nil, applyCommandError(errors.New("absolute bundle_path is required"))
		}
		result, applyErr := provider.Apply(ctx, payload.BundlePath)
		data := ApplyResponse{
			Apply:        result.Apply,
			Enforcement:  result.Outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement,
			FailurePhase: result.Outcome.RunningRecord.FailurePhase,
		}
		if recovery := result.Outcome.Recovery; recovery != nil {
			data.Recovery = &ApplyRecovery{
				RevisionID: recovery.RevisionID, CoreType: recovery.CoreType, CoreVersion: recovery.CoreVersion,
				Core: recovery.Core, Enforcement: recovery.Enforcement, FailurePhase: recovery.FailurePhase, Restored: recovery.Restored,
			}
		}
		response, err := json.Marshal(data)
		if err != nil {
			return nil, applyCommandError(err)
		}
		if applyErr != nil {
			return response, applyCommandError(applyErr)
		}
		return response, nil
	}
}

func applyCommandError(cause error) error {
	return derrors.New(CodeDeployApplyFailed, "Bundle apply failed").
		WithOp("ipc.HandleDeployApply").WithContext("event", EventDeployApply).WithWrap(cause)
}
