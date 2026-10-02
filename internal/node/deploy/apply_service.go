package deploy

import (
	"context"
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
	mu      sync.Mutex
	input   MatchedBundleFailureOutcomeInput
	runtime *xray.RuntimeStatusProvider
}

func NewApplyService(input MatchedBundleFailureOutcomeInput, runtime *xray.RuntimeStatusProvider) *ApplyService {
	return &ApplyService{input: input, runtime: runtime}
}

func (s *ApplyService) Apply(ctx context.Context, bundlePath string) (MatchedBundleApplyResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fail := func(phase string, cause error) (MatchedBundleApplyResult, error) {
		return MatchedBundleApplyResult{
			Apply: bundle.ApplyResult{Status: bundle.StatusFailed, RuntimeState: bundle.RuntimeStateUnknown},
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
	configured, err := s.runtime.GetLoadedCore(ctx)
	if err != nil {
		return fail("binding", err)
	}
	input := s.input
	input.Previous = nil
	install := &input.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install
	install.ReceivedPath, install.Core, install.Now = received, configured, time.Now()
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
