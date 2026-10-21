package deploy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/xray"
)

type EligibilityResolver interface {
	ResolveEligibility(context.Context, trafficpolicy.TrafficPolicyDocument) (trafficpolicy.TrafficPolicyDocument, error)
}

type MatchedBundleInstallInput struct {
	Received     *bundle.Bundle
	CoreSHA256   string
	Eligibility  EligibilityResolver
	ReceivedPath string
	Target       *BundleTargetValidator
	Counter      quota.NodeCounterReader
	Runtime      EffectiveInstallRuntime
	Core         xray.ConfiguredCore
	Now          time.Time
}

type MatchedBundleInstallResult struct {
	CoreSHA256          string
	ReceivedPath        string
	Manifest            bundle.Manifest
	CompleteConfig      json.RawMessage
	TrafficPolicyJSON   json.RawMessage
	TrafficPolicy       trafficpolicy.TrafficPolicyDocument
	EffectivePolicyJSON json.RawMessage
	EffectivePolicy     trafficpolicy.TrafficPolicyDocument
	Plan                quota.EnforcementPlan
	Install             EffectiveInstallResult
	FailurePhase        string
}

// InstallMatchedBundleConfig evaluates the received Bundle's policy without
// persisting it, then installs the effective configuration for that same Bundle.
// The caller owns the application window, Core binding, and failure recovery.
func InstallMatchedBundleConfig(ctx context.Context, input MatchedBundleInstallInput) (MatchedBundleInstallResult, error) {
	fail := func(phase string, cause error) (MatchedBundleInstallResult, error) {
		return MatchedBundleInstallResult{FailurePhase: phase}, matchedBundleInstallError(phase, cause)
	}
	if strings.TrimSpace(input.ReceivedPath) == "" {
		return fail("read", errors.New("received Bundle path is required"))
	}
	var received bundle.Bundle
	if input.Received != nil {
		received = *input.Received
	} else {
		wire, err := os.ReadFile(input.ReceivedPath)
		if err != nil {
			return fail("read", err)
		}
		if err := json.Unmarshal(wire, &received); err != nil {
			return fail("read", err)
		}
		if err := input.Target.ValidateBundleTarget(received.Manifest()); err != nil {
			return fail("target", err)
		}
	}
	manifest := received.Manifest()
	if manifest.CoreType != "xray" {
		return fail("input", ErrBundleCoreUnsupported)
	}
	if strings.TrimSpace(manifest.RevisionID) == "" || strings.TrimSpace(manifest.CoreVersion) == "" {
		return fail("input", errors.New("Bundle revision ID and Core version are required"))
	}
	if strings.TrimSpace(input.Core.Binary) == "" || strings.TrimSpace(input.Core.ConfigPath) == "" || input.Counter == nil || input.Runtime == nil || input.Now.IsZero() {
		return fail("input", errors.New("configured Core, counter reader, runtime, and evaluation time are required"))
	}
	complete := received.CoreConfig()
	var coreObject map[string]json.RawMessage
	if err := json.Unmarshal(complete, &coreObject); err != nil {
		return fail("input", fmt.Errorf("Core config JSON object: %w", err))
	}
	if coreObject == nil {
		return fail("input", errors.New("Core config must be a JSON object"))
	}
	policyJSON := received.TrafficPolicy()
	var policy trafficpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(policyJSON, &policy); err != nil {
		return fail("policy", err)
	}
	if err := policy.ValidateFull(); err != nil {
		return fail("policy", err)
	}
	if input.Eligibility == nil {
		return fail("input", errors.New("independent eligibility resolver is required"))
	}
	effectivePolicy, err := input.Eligibility.ResolveEligibility(ctx, policy)
	if err != nil {
		return fail("policy", err)
	}
	effectiveJSON, err := json.Marshal(effectivePolicy)
	if err != nil {
		return fail("policy", err)
	}
	plan, err := quota.EvaluateAllPolicies(ctx, manifest.NodeID, matchedBundlePolicyReader{effectivePolicy}, input.Counter, input.Now)
	if err != nil {
		return fail("evaluate", err)
	}
	result := MatchedBundleInstallResult{
		CoreSHA256: input.CoreSHA256, ReceivedPath: input.ReceivedPath, Manifest: manifest, CompleteConfig: complete,
		TrafficPolicyJSON: policyJSON, TrafficPolicy: policy, EffectivePolicyJSON: effectiveJSON, EffectivePolicy: effectivePolicy, Plan: plan,
	}
	result.Install, err = InstallEffectiveConfig(ctx, input.Runtime, EffectiveInstallInput{
		RevisionID: manifest.RevisionID, Core: input.Core, CompleteConfig: complete, Plan: plan,
	})
	if err != nil {
		result.FailurePhase = "install"
		return result, matchedBundleInstallError("install", err)
	}
	return result, nil
}

type matchedBundlePolicyReader struct {
	policy trafficpolicy.TrafficPolicyDocument
}

func (r matchedBundlePolicyReader) CurrentTrafficPolicy(context.Context) (trafficpolicy.TrafficPolicyDocument, error) {
	return r.policy, nil
}

func matchedBundleInstallError(phase string, cause error) error {
	return fmt.Errorf("deploy.InstallMatchedBundleConfig phase=%s: %w", phase, cause)
}
