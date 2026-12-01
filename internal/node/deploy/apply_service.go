package deploy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/node/xray"
)

// ApplyService owns one Agent's receive, binding, application and recovery
// window. Its repositories are assembled by RunAgent from the same Node DB.
type ApplyService struct {
	mu             sync.Mutex
	input          MatchedBundleFailureOutcomeInput
	runtime        *xray.RuntimeStatusProvider
	singBoxAddress string
	singBoxRuntime *singBoxDeployment
}

func NewApplyService(input MatchedBundleFailureOutcomeInput, runtime *xray.RuntimeStatusProvider) *ApplyService {
	return &ApplyService{input: input, runtime: runtime}
}

// NewSingBoxApplyService uses the same receive and exclusive Apply window as
// Xray. The sing-box path can check the effective candidate against the live
// binding before the persistent accounting provider is available.
func NewSingBoxApplyService(input MatchedBundleFailureOutcomeInput, apiAddress string, policyStore singBoxPolicyStore) *SingBoxApplyService {
	return &SingBoxApplyService{
		ApplyService: &ApplyService{input: input, singBoxAddress: apiAddress},
		policyStore:  policyStore,
	}
}

func (s *ApplyService) Apply(ctx context.Context, bundlePath string) (MatchedBundleApplyResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var manifest bundle.Manifest
	var stages []bundle.StageResult
	fail := func(phase string, cause error) (MatchedBundleApplyResult, error) {
		return MatchedBundleApplyResult{
			Apply: bundle.ApplyResult{NodeID: manifest.NodeID, RevisionID: manifest.RevisionID, CoreType: manifest.CoreType, Status: bundle.StatusFailed, RuntimeState: bundle.RuntimeStateUnknown, Stages: stages},
			Outcome: MatchedBundleFailureOutcomeResult{
				RuntimeState:  bundle.RuntimeStateUnknown,
				RunningRecord: MatchedBundleRunningRecordResult{FailurePhase: phase},
			},
		}, fmt.Errorf("deploy.ApplyService phase=%s: %w", phase, cause)
	}
	if err := ctx.Err(); err != nil {
		return fail("read", err)
	}
	received, err := receiveBundle(bundlePath, filepath.Dir(s.input.RunningRecord.SourceRetention.StateDBPath))
	if err != nil {
		return fail("read", err)
	}
	defer os.Remove(received)
	var configured xray.ConfiguredCore
	if s.singBoxAddress == "" {
		configured, err = s.runtime.GetLoadedCore(ctx)
		if err != nil {
			return fail("binding", err)
		}
	}
	input := s.input
	input.Previous = nil
	install := &input.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install
	wire, err := os.ReadFile(received)
	if err != nil {
		return fail("read", err)
	}
	var decoded bundle.Bundle
	if err := json.Unmarshal(wire, &decoded); err != nil {
		return fail("read", err)
	}
	manifest = decoded.Manifest()
	if err := install.Target.ValidateBundleTarget(manifest); err != nil {
		return fail("target", err)
	}
	if s.singBoxAddress != "" {
		if s.singBoxRuntime != nil {
			return s.singBoxRuntime.apply(ctx, decoded, received)
		}
		var phase string
		install.Now = time.Now()
		stages, phase, err = s.checkSingBoxCandidate(ctx, decoded, *install)
		return fail(phase, err)
	}
	if manifest.CoreType != "xray" {
		return fail("input", ErrBundleCoreUnsupported)
	}
	// Keep a trusted already-loaded target at its real path. In particular,
	// the first old-target Push establishes source without a path migration.
	target, err := xray.VerifyInstalledCore(ctx, configured, manifest.CoreVersion)
	if err != nil {
		target, err = xray.ReadInstalledCore(ctx, manifest.CoreVersion, configured.ConfigPath)
	}
	if err != nil {
		return fail("core", err)
	}
	if target.Core.Binary != configured.Binary {
		source, err := ReadCurrentBundle(input.RunningRecord.SourceRetention.StateDBPath, input.RunningRecord.Running, configured)
		if err != nil {
			return fail("source", fmt.Errorf("Push the old saved target first to establish its complete confirmed source: %w", err))
		}
		if source.NodeID != manifest.NodeID {
			return fail("source", ErrCurrentBundleSourceMismatch)
		}
		if _, err := xray.VerifyInstalledCore(ctx, configured, source.CoreVersion); err != nil {
			return fail("source", err)
		}
		status, err := s.runtime.GetRuntimeStatus(ctx)
		if err != nil {
			return fail("source", err)
		}
		if status.PID <= 0 {
			return fail("source", errors.New("old confirmed Core is not running"))
		}
	}
	input.RecoveryCore = &configured
	input.RecoveryNow = time.Now
	install.ReceivedPath, install.Received, install.Core, install.CoreSHA256, install.Now = received, &decoded, target.Core, target.SHA256, time.Now()
	return ApplyMatchedBundle(ctx, input)
}

// receiveBundle keeps the exact complete bytes private for every consumer of
// this attempt, including source retention. It never removes the upload.
func receiveBundle(sourcePath, directory string) (string, error) {
	source, err := os.Open(sourcePath)
	if err != nil {
		return "", err
	}
	defer source.Close()
	received, err := os.CreateTemp(directory, ".xui-received-*.json")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(received, source); err != nil {
		_ = received.Close()
		_ = os.Remove(received.Name())
		return "", err
	}
	if err := received.Chmod(0o400); err != nil {
		_ = received.Close()
		_ = os.Remove(received.Name())
		return "", err
	}
	if err := received.Close(); err != nil {
		_ = os.Remove(received.Name())
		return "", err
	}
	return received.Name(), nil
}
