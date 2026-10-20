//go:build linux

package agent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/events"
	"github.com/wcyws/xui/internal/node/state/core"
)

type stateCall struct {
	ctx     context.Context
	prepare bool
	capture func(context.Context, deploy.CurrentBundleConfig, time.Time, time.Time, []string, map[string]string) (*events.RuntimePackage, error)
	result  chan stateCallResult
}
type stateCallResult struct {
	pack *events.RuntimePackage
	err  error
}
type runtimeStateService struct {
	mu           sync.Mutex
	owner        *trafficRuntime
	certificates *cert.Service
}

func (o *trafficRuntime) captureState(ctx context.Context, prepare bool, capture func(context.Context, deploy.CurrentBundleConfig, time.Time, time.Time, []string, map[string]string) (*events.RuntimePackage, error)) (*events.RuntimePackage, error) {
	call := stateCall{ctx: ctx, prepare: prepare, capture: capture, result: make(chan stateCallResult, 1)}
	select {
	case o.stateCalls <- call:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-o.done:
		return nil, context.Canceled
	}
	result := <-call.result
	return result.pack, result.err
}
func (o *trafficRuntime) receiveState(ctx context.Context, call stateCall, window **trafficWindow, blocked *bool) (*events.RuntimePackage, error) {
	if *blocked {
		return nil, errors.New("traffic owner blocked")
	}
	source, _, err := o.pairedSource(ctx)
	if err != nil {
		return nil, err
	}
	// Use the original same-generation non-reset collection/reconciliation.
	cycle := o.reconcile(ctx, window, blocked, true)
	if cycle.err != nil {
		return nil, cycle.err
	}
	running, err := o.runtime.GetRuntimeStatus(ctx)
	if err != nil {
		return nil, err
	}
	dependencies, err := events.RuntimeDependencies(source.CompleteConfig, source.Core.Binary, running.PID)
	if err != nil {
		return nil, err
	}
	certificateFiles, err := events.RuntimeCertificates(source.CompleteConfig, source.Core.Binary, running.PID)
	if err != nil {
		return nil, err
	}
	cut := time.Now().UTC()
	status, err := o.runtime.StopActive(ctx)
	if err != nil || status.PID != 0 {
		return nil, errors.Join(err, errors.New("Core stop not confirmed"))
	}
	stopped := time.Now().UTC()
	*window = nil
	pack, captureErr := call.capture(ctx, source, cut, stopped, dependencies, certificateFiles)
	if call.prepare && captureErr == nil {
		o.stateFrozen = true
		return pack, nil
	}
	source, policy, pairErr := o.pairedSource(ctx)
	if pairErr != nil {
		return pack, errors.Join(captureErr, pairErr)
	}
	recovered, recoveryErr := o.rebuild(ctx, source, policy)
	if recoveryErr != nil {
		*blocked = true
	} else {
		*window = recoveryWindow(source, recovered)
	}
	return pack, errors.Join(captureErr, recoveryErr)
}

func (s *runtimeStateService) capture(ctx context.Context, prepare bool) (*events.RuntimePackage, error) {
	if !s.mu.TryLock() {
		return nil, errors.New("Node state operation already active")
	}
	defer s.mu.Unlock()
	s.certificates.PauseForRecovery()
	// Prepare holds admission closed until this actual Agent is stopped. A
	// failed prepare and every backup release it after the short copy window.
	resume := true
	defer func() {
		if resume {
			s.certificates.ResumeAfterRecovery()
		}
	}()
	paths, err := s.certificates.RecoveryPaths()
	if err != nil {
		return nil, err
	}
	pack, err := s.owner.captureState(ctx, prepare, func(ctx context.Context, source deploy.CurrentBundleConfig, cut, stopped time.Time, dependencies []string, certificateFiles map[string]string) (*events.RuntimePackage, error) {
		agentBinary, err := os.Executable()
		if err != nil {
			return nil, err
		}
		cli, err := exec.LookPath("xnode")
		if err != nil {
			return nil, err
		}
		cli, err = filepath.Abs(cli)
		if err != nil {
			return nil, err
		}
		files, err := events.LoadServiceFiles(ctx)
		if err != nil {
			return nil, err
		}
		layout := events.RuntimeLayout{StateDBPath: s.owner.cfg.StateDBPath, AgentConfigPath: AgentConfigPath, APIAddress: s.owner.cfg.Core.APIAddress, Core: source.Core, AgentBinary: agentBinary, CLIBinary: cli, ServiceFiles: files, Dependencies: dependencies, CertificateFiles: certificateFiles}
		p, err := events.CaptureRuntimeState(ctx, s.owner.db, layout, source, paths, cut, stopped)
		if err != nil {
			return nil, err
		}
		version, err := exec.CommandContext(ctx, agentBinary, "--version").Output()
		if err != nil {
			return p, err
		}
		p.Manifest.AgentVersion = strings.TrimSpace(string(version))
		version, err = exec.CommandContext(ctx, cli, "version").Output()
		if err != nil {
			return p, err
		}
		p.Manifest.CLIVersion = strings.TrimSpace(string(version))
		return p, nil
	})
	if prepare && err == nil {
		resume = false
	}
	return pack, err
}
func (s *runtimeStateService) ExportState(ctx context.Context) (command.StateExportResult, error) {
	p, err := s.capture(ctx, false)
	if err != nil {
		if p != nil {
			err = errors.Join(err, p.Cleanup())
		}
		return command.StateExportResult{}, err
	}
	artifact, err := events.WriteRuntimePackage(ctx, p)
	if err != nil {
		return artifact, errors.Join(err, p.Cleanup())
	}
	// The completed archive retains every original byte. Release only these
	// redundant private capture copies, after compression has closed its files;
	// the live original tree and existing archives remain untouched.
	err = errors.Join(os.RemoveAll(filepath.Join(p.Directory, "files")), os.Remove(p.Database))
	if err != nil {
		return command.StateExportResult{}, errors.Join(err, p.Cleanup())
	}
	return artifact, nil
}
func (s *runtimeStateService) PrepareStateImport(ctx context.Context, r command.StateRequest) (command.StateExportResult, error) {
	if r.RestoreID == "" {
		return command.StateExportResult{}, errors.New("restore_id required")
	}
	// The external CLI has already staged and fully checked the selected file.
	// The handler only hands back current state; it never stops its own Agent.
	p, err := s.capture(ctx, true)
	if err != nil {
		return command.StateExportResult{}, err
	}
	if err := events.WriteJSON(filepath.Join(p.Directory, "manifest.json"), p.Manifest); err != nil {
		return command.StateExportResult{}, err
	}
	return command.StateExportResult{Path: p.Directory, CreatedAt: p.Manifest.CreatedAt, CutAt: p.Manifest.CutAt, CoreStoppedAt: p.Manifest.CoreStoppedAt, CertificateJobsDrained: true}, nil
}

// A new RunAgent generation records only its first actual recovery outcome.
// Later ticks/restarts cannot turn a failed request into an earlier success.
func (o *trafficRuntime) recordStateRestoreStartup(result trafficCycleResult) {
	meta := core.NewMetaRepository(o.db)
	id, err := meta.GetMeta(events.RestoreIDMetaKey)
	if err != nil || id == "" {
		return
	}
	path, err := events.RestoreDirectory(o.cfg.StateDBPath, id)
	if err != nil {
		return
	}
	var receipt command.StateRestoreResult
	if err := events.ReadJSON(filepath.Join(path, "result.json"), &receipt); err != nil || receipt.Outcome != "starting" {
		return
	}
	receipt.AgentPIDAfter = os.Getpid()
	receipt.Outcome = "partial"
	receipt.Phase = result.Phase
	if result.Recovery != nil {
		receipt.RevisionID = result.Recovery.RevisionID
		receipt.CoreBootID = result.Recovery.Enforcement.CoreBootID
		receipt.EnforcementComplete = result.Recovery.Restored && result.Recovery.Enforcement.Complete
	}
	if result.err == nil && receipt.EnforcementComplete {
		receipt.Outcome = "complete"
		receipt.Phase = "complete"
	} else {
		receipt.ErrorCode = "node.restore_runtime_failed"
	}
	if err := events.WriteJSON(filepath.Join(path, "result.json"), receipt); err != nil {
		fmt.Fprintln(os.Stderr, "Node restore outcome could not be persisted")
	}
}
