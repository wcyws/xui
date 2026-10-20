//go:build linux

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/quota"
)

type certificateCall struct {
	ctx    context.Context
	input  cert.InstallCertificateInput
	result chan certificateCommit
}
type certificateCommit struct {
	value cert.CommitResult
	err   error
}

// InstallCertificateFiles submits only already-generated local candidates. DNS
// and CA waits never occupy this owner's live mutation window.
func (o *trafficRuntime) InstallCertificateFiles(ctx context.Context, input cert.InstallCertificateInput) (cert.CommitResult, error) {
	call := certificateCall{ctx: ctx, input: input, result: make(chan certificateCommit, 1)}
	if err := ctx.Err(); err != nil {
		return cert.CommitResult{}, err
	}
	select {
	case o.certificateCalls <- call:
	case <-ctx.Done():
		return cert.CommitResult{}, ctx.Err()
	case <-o.done:
		return cert.CommitResult{}, context.Canceled
	}
	result := <-call.result
	return result.value, result.err
}

func (o *trafficRuntime) installCertificate(ctx context.Context, input cert.InstallCertificateInput, window **trafficWindow, blocked *bool) (cert.CommitResult, error) {
	var result cert.CommitResult
	fail := func(phase string, err error) (cert.CommitResult, error) {
		result.FailurePhase = phase
		return result, fmt.Errorf("certificate commit phase=%s: %w", phase, err)
	}
	if err := ctx.Err(); err != nil {
		return fail("cancelled", err)
	}
	if *blocked {
		return fail("owner_blocked", errors.New("traffic owner blocked until successful independent Push"))
	}
	status, err := o.runtime.GetRuntimeStatus(ctx)
	if err != nil {
		return fail("runtime", err)
	}
	active := false
	if status.PID > 0 {
		configured, err := o.runtime.GetLoadedCore(ctx)
		if err != nil {
			return fail("binding", err)
		}
		raw, err := os.ReadFile(configured.ConfigPath)
		if err != nil {
			return fail("active_config", err)
		}
		active, err = consumesCertificatePaths(raw, input.TargetCertificatePath, input.TargetPrivateKeyPath)
		if err != nil {
			return fail("active_config", err)
		}
	}
	var source deploy.CurrentBundleConfig
	if active {
		var policy cyclePolicy
		source, policy, err = o.pairedSource(ctx)
		if err != nil {
			return fail("source", err)
		}
		// Evaluate now against exact committed counters before any live side effect.
		counter := o.input.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.Counter
		if _, err := quota.EvaluateAllPolicies(ctx, o.nodeID, policy, counter, time.Now()); err != nil {
			return fail("evaluate", err)
		}
		result.LoadRequested, result.RevisionID = true, source.RevisionID
		*window, o.onlineGeneration = nil, nil
		stopped, err := o.runtime.StopActive(ctx)
		if err != nil || stopped.PID != 0 {
			*blocked = true
			if err == nil {
				err = errors.New("Core did not stop")
			}
			return fail("stop", err)
		}
	}
	input.Recovery = &result.Recovery
	result.InstallAttempted = true
	err = o.certificateInstaller.InstallCertificateFiles(input)
	result.Installed = err == nil
	if err == nil && active {
		// Read restrictions/source again after installation; no DNS-era plan or
		// old boot receipt can authorize the rebuilt Core.
		var policy cyclePolicy
		source, policy, err = o.pairedSource(ctx)
		if err == nil {
			var rebuilt deploy.ConfirmedConfigRecoveryResult
			rebuilt, err = o.rebuild(ctx, source, policy)
			result.Enforcement = &rebuilt.Enforcement
			result.CoreBootID = rebuilt.Enforcement.CoreBootID
			if err == nil {
				*window = recoveryWindow(source, rebuilt) // deliberately not confirmable
				result.Loaded = true
			}
		}
	}
	if err == nil {
		return result, nil
	}
	phase := "install"
	if result.Installed {
		phase = "rebuild"
	}
	original := err
	// Recovery gets one bounded context even when the original operation was
	// cancelled. The owner waits for it before its DB can close.
	recoveryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if active {
		stopped, stopErr := o.runtime.StopActive(recoveryCtx)
		if stopErr != nil || stopped.PID != 0 {
			*blocked = true
			if stopErr == nil {
				stopErr = errors.New("Core did not stop for certificate recovery")
			}
			return fail(phase, errors.Join(original, stopErr))
		}
	}
	restoreErr := cert.RestoreInstallationFiles(result.Recovery)
	restored := restoreErr == nil
	result.FilesRestored = &restored
	if restoreErr == nil && active {
		source, policy, pairErr := o.pairedSource(recoveryCtx)
		if pairErr != nil {
			restoreErr = pairErr
		} else {
			recovered, recoveryErr := o.rebuild(recoveryCtx, source, policy)
			result.RuntimeRecovery = &cert.RuntimeRecovery{Restored: recovered.Restored, RevisionID: recovered.RevisionID,
				CoreBootID: recovered.Enforcement.CoreBootID, Enforcement: recovered.Enforcement, FailurePhase: recovered.FailurePhase}
			restoreErr = recoveryErr
			if recoveryErr == nil {
				*window = recoveryWindow(source, recovered)
			}
		}
	}
	if active && restoreErr != nil {
		*window = nil
		*blocked = true
	}
	return fail(phase, errors.Join(original, restoreErr))
}

// Only actual Xray TLS file fields count. Arbitrary opaque JSON strings are
// not interpreted as path consumers. Either member being consumed requires a
// stopped window because F05 changes the pair in separate renames.
func consumesCertificatePaths(raw []byte, certificatePath, keyPath string) (bool, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return false, err
	}
	if _, ok := value.(map[string]any); !ok {
		return false, errors.New("active Core config is not an object")
	}
	var malformed error
	var visit func(any) bool
	visit = func(value any) bool {
		switch v := value.(type) {
		case map[string]any:
			for k, item := range v {
				if k == "tlsSettings" {
					tls, ok := item.(map[string]any)
					if !ok {
						if item != nil {
							malformed = errors.New("active TLS settings shape is unknown")
						}
						continue
					}
					entries, ok := tls["certificates"].([]any)
					if !ok && tls["certificates"] != nil {
						malformed = errors.New("active TLS certificate list shape is unknown")
					}
					for _, entry := range entries {
						pair, ok := entry.(map[string]any)
						if !ok {
							malformed = errors.New("active TLS certificate shape is unknown")
						}
						for _, field := range []string{"certificateFile", "keyFile"} {
							path, ok := pair[field].(string)
							if !ok && pair[field] != nil {
								malformed = errors.New("active TLS file path shape is unknown")
							}
							if path != "" && (filepath.Clean(path) == filepath.Clean(certificatePath) || filepath.Clean(path) == filepath.Clean(keyPath)) {
								return true
							}
						}
					}
				}
				if visit(item) {
					return true
				}
			}
		case []any:
			for _, item := range v {
				if visit(item) {
					return true
				}
			}
		}
		return false
	}
	active := visit(value)
	return active, malformed
}
