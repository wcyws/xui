package deploy

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/singbox"
)

// checkSingBoxCandidate prepares the effective file in the existing exclusive
// Apply operation. Once a persistent collection provider exists, the checked
// file can feed the normal stop, install and reconcile stages of this operation.
func (s *ApplyService) checkSingBoxCandidate(ctx context.Context, received bundle.Bundle, input MatchedBundleInstallInput) ([]bundle.StageResult, string, error) {
	manifest := received.Manifest()
	targetVersion, ok := coreversions.SingBoxDraftVersion(manifest.CoreVersion)
	// Draft validation and runtime observation have their own version qualifications.
	if manifest.CoreType != singbox.Type || !ok || targetVersion != manifest.CoreVersion ||
		!coreversions.IsSingBoxDeploymentCandidateVersion(targetVersion) || strings.TrimSpace(manifest.RevisionID) == "" {
		return nil, "input", ErrBundleCoreUnsupported
	}
	policy, err := trafficpolicy.DecodeSingBoxMatchedPolicy(received.TrafficPolicy())
	if err != nil {
		return nil, "policy", err
	}
	policy, err = input.Eligibility.ResolveEligibility(ctx, policy)
	if err != nil {
		return nil, "policy", err
	}
	plan, err := quota.EvaluateAllPolicies(ctx, manifest.NodeID, matchedBundlePolicyReader{policy: policy}, input.Counter, input.Now)
	if err != nil {
		return nil, "evaluate", err
	}
	effective, err := prepareSingBoxEffectiveConfig(received.CoreConfig(), s.singBoxAddress, policy, plan)
	if err != nil {
		return nil, "prepare", err
	}
	validate := bundle.StageResult{Name: bundle.StageValidate, Status: bundle.StatusSucceeded,
		Detail: map[string]string{"revision_id": manifest.RevisionID}}
	stages := []bundle.StageResult{validate}

	before, err := singbox.Observe(ctx, s.singBoxAddress)
	if err != nil {
		return stages, "binding", err
	}
	check := bundle.StageResult{Name: bundle.StageCheckConfig, Status: bundle.StatusSkipped, Detail: map[string]string{
		"revision_id": manifest.RevisionID, "started": "false",
		"candidate_config_sha256": fmt.Sprintf("%x", sha256.Sum256(effective)),
	}}
	binary, digest, err := singbox.ReadInstalledCore(ctx, targetVersion)
	if binary != "" {
		check.Detail["binary_path"] = binary
	}
	if err != nil {
		check.Detail["requested_core_version"] = targetVersion
		switch {
		case errors.Is(err, singbox.ErrInstalledCoreMissing):
			check.Detail["reason"] = "sing_box.target_core_missing"
		case errors.Is(err, singbox.ErrInstalledCoreDigestMismatch):
			check.Detail["reason"] = "sing_box.target_core_digest_mismatch"
		default:
			check.Detail["reason"] = "sing_box.target_core_unverified"
		}
		return append(stages, check), "core", err
	}

	candidate, err := os.CreateTemp(filepath.Dir(singbox.ConfigPath), ".xui-effective-*.json")
	if err != nil {
		return stages, "write", err
	}
	defer os.Remove(candidate.Name())
	_, writeErr := candidate.Write(effective)
	if err := errors.Join(writeErr, candidate.Close()); err != nil {
		return stages, "write", err
	}
	started, exitCode, err := singbox.CheckConfigProcess(ctx, binary, candidate.Name())
	check.Status = bundle.StatusSucceeded
	check.Detail["started"] = strconv.FormatBool(started)
	check.Detail["core_version"] = targetVersion
	check.Detail["binary_sha256"] = digest
	if started {
		check.Detail["exit_code"] = strconv.Itoa(exitCode)
	}
	if err != nil {
		check.Status = bundle.StatusFailed
		check.Error = "sing-box candidate check failed"
		return append(stages, check), "check", err
	}
	stages = append(stages, check)
	after, err := singbox.Observe(ctx, s.singBoxAddress)
	if err != nil {
		return stages, "binding", err
	}
	if after != before {
		return stages, "binding", errors.New("sing-box active binding changed during candidate check")
	}
	stages = append(stages, bundle.StageResult{Name: bundle.StageApplyConfig, Status: bundle.StatusSkipped,
		Detail: map[string]string{"revision_id": manifest.RevisionID, "config_replaced": "false",
			"active_core_version": after.Version, "active_core_boot_id": after.BootID, "active_config_sha256": after.ConfigSHA256,
			"reason": "sing_box.persistent_traffic_unavailable"}})
	return stages, "accounting", derrors.Unavailable("sing-box persistent traffic provider is unavailable", "deploy.ApplyService.Apply")
}
