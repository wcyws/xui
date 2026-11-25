package coreversions

import (
	"context"
	"encoding/json"
	"errors"
	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const TaskKind = "node.core.install"

type NodeReader interface {
	Get(context.Context, string) (nodes.Node, error)
}
type Runner interface {
	Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
}
type AuthResolver interface {
	ResolveAuth(context.Context, credentials.CredentialRef) (credentials.AuthMaterial, error)
}
type Store interface {
	tasks.FeedbackRepository
	List(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error)
	UpdatePayload(context.Context, string, json.RawMessage, string, int) error
	UpdateStatus(context.Context, string, contracttask.Status, string, int) (contracttask.Task, error)
}
type Service struct {
	nodes      NodeReader
	runner     Runner
	creator    *tasks.TaskCreator
	store      Store
	dispatcher *tasks.Dispatcher
	admission  sync.Map
	client     *http.Client
	auth       AuthResolver
}

func NewService(nodes NodeReader, runner Runner, creator *tasks.TaskCreator, store Store, dispatcher *tasks.Dispatcher, auth AuthResolver) *Service {
	return &Service{nodes: nodes, runner: runner, creator: creator, store: store, dispatcher: dispatcher, auth: auth, client: &http.Client{Timeout: 10 * time.Second}}
}
func (s *Service) Versions(_ context.Context, coreType string) (Versions, error) {
	if catalog.Repository(coreType) == "" {
		return Versions{}, derrors.New(derrors.CodeInvalid, "unsupported Core type")
	}
	return listVersions(coreType), nil
}
func (s *Service) VersionsForBootstrap(ctx context.Context, coreType string) (Versions, error) {
	versions, err := s.Versions(ctx, coreType)
	if err != nil {
		return versions, err
	}
	resolver := bootstrap.NewGitHubResolver()
	versions.Bootstrap = make(map[string]BootstrapVersion)
	for _, version := range versions.Versions {
		tag, supported := catalog.BootstrapNodeRelease(coreType, version.Version)
		if !supported {
			continue
		}
		available := true
		if tag != "" {
			_, err := resolver.Resolve(ctx, tag)
			available = err == nil
		}
		versions.Bootstrap[version.Version] = BootstrapVersion{NodeRelease: tag, Available: available}
	}
	return versions, nil
}

func (s *Service) Official(ctx context.Context, coreType string) (OfficialVersions, error) {
	if catalog.Repository(coreType) == "" {
		return OfficialVersions{}, derrors.New(derrors.CodeInvalid, "unsupported Core type")
	}
	return readOfficialVersions(ctx, s.client, coreType)
}
func (s *Service) Install(ctx context.Context, node, coreType, version string) (contracttask.Task, error) {
	p, err := BuildPlan(node, coreType, version)
	if err != nil {
		return contracttask.Task{}, err
	}
	if s == nil || s.nodes == nil || s.runner == nil || s.creator == nil || s.store == nil || s.dispatcher == nil || s.auth == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "Core installer unavailable")
	}
	n, err := s.nodes.Get(ctx, node)
	if err != nil {
		return contracttask.Task{}, err
	}
	// Decode only to prove the existing private source is available before
	// acceptance. The SSH manager still resolves current auth/trust at execution.
	if _, err := s.auth.ResolveAuth(ctx, credentials.CredentialRef{ID: n.CredentialID}); err != nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "Core installer authentication unavailable").WithWrap(err)
	}
	raw, err := json.Marshal(resultFor(p))
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		t, err := s.creator.CreateTask(ctx, TaskKind, &node, raw)
		if err == nil {
			s.admission.Store(t.ID, p)
		}
		return t, err
	})
}
func (s *Service) HandleTask(ctx context.Context, t contracttask.Task) error {
	input, ok := s.admission.LoadAndDelete(t.ID)
	if !ok {
		return errors.New("Core install was not accepted by this process")
	}
	p := input.(Plan)
	r := resultFor(p)
	r.Outcome = "failed"
	feedback := tasks.NewFeedback(s.store)
	code := func(v string) { r.ErrorCode = &v }
	if err := feedback.SetPhase(ctx, t.ID, "probe", 0); err != nil {
		code("core_feedback_failed")
		return errors.Join(err, s.persist(ctx, t.ID, r))
	}
	stdin, err := json.Marshal(p)
	if err != nil {
		return err
	}
	remote, runErr := s.runner.Run(ctx, p.NodeID, "/usr/local/bin/xnode core install --json", stdin)
	var exit *ssh.ExitError
	known := runErr == nil || errors.As(runErr, &exit)
	if known {
		r.SSHExitCode = &remote.ExitCode
	}
	var observed Result
	decodeErr := json.Unmarshal(remote.Stdout, &observed)
	valid := decodeErr == nil && validReceipt(p, observed)
	if valid {
		r = observed
		if known {
			r.SSHExitCode = &remote.ExitCode
		}
	}
	if !known {
		r.Outcome = "unknown"
		r.SSHExitCode = nil
		r.Installed = nil
		code("core_receipt_invalid")
	} else if !valid {
		r.Outcome = "failed"
		code("core_receipt_invalid")
		// Exact old CLI diagnostic, only after a known command exit; no success guessing.
		if strings.TrimSpace(string(remote.Stderr)) == `xnode: unknown command "core" (see `+"`xnode help`"+`)` {
			r.Phase = "probe"
			code("core_command_unsupported")
		}
	} else if remote.ExitCode != 0 && (r.Outcome == "installed" || r.Outcome == "reused") {
		// The receipt is an observed installation fact, but the command did
		// not complete successfully. Preserve that fact without a full result.
		r.Outcome = "partial"
		code("core_install_failed")
	}
	success := known && remote.ExitCode == 0 && runErr == nil && valid && (r.Outcome == "installed" || r.Outcome == "reused")
	// stdout is this safe receipt; stderr may contain private OS/HTTP errors. Keep
	// safe receipt/stage messages on their original streams, never private stdin.
	var feedbackErr error
	if valid {
		safe, _ := json.Marshal(observed)
		_, feedbackErr = feedback.AppendLog(ctx, t.ID, contracttask.StreamStdout, contracttask.SourceCoreInstall, string(safe))
	}
	if known && remote.ExitCode != 0 {
		_, e := feedback.AppendLog(ctx, t.ID, contracttask.StreamStderr, contracttask.SourceCoreInstall, "Core installer returned a known failure.")
		feedbackErr = errors.Join(feedbackErr, e)
	}
	if feedbackErr == nil {
		_, feedbackErr = feedback.AppendLog(ctx, t.ID, contracttask.StreamSystem, contracttask.SourceCoreInstall, "Core install phase="+r.Phase+" target="+p.Version+" outcome="+r.Outcome)
	}
	if feedbackErr != nil {
		if success {
			r.Outcome = "partial"
		}
		code("core_feedback_failed")
	}
	persistErr := s.persist(ctx, t.ID, r)
	if persistErr != nil {
		if success {
			r.Outcome = "partial"
		}
		code("core_result_record_failed")
		persistErr = errors.Join(persistErr, s.persist(ctx, t.ID, r))
	}
	if !success {
		return errors.Join(errors.New("Core installation did not complete"), runErr, decodeErr, feedbackErr, persistErr)
	}
	return errors.Join(feedbackErr, persistErr)
}
func validReceipt(p Plan, r Result) bool {
	if r.NodeID != p.NodeID || r.CoreType != p.TargetCore() || r.Version != p.Version || r.ReleaseID != p.ReleaseID || r.SourceCommit != p.SourceCommit || r.PlanID != p.PlanID {
		return false
	}
	switch r.Phase {
	case "probe", "download", "verify_archive", "install", "complete":
	default:
		return false
	}
	if r.Architecture != nil {
		if _, ok := p.Assets[*r.Architecture]; !ok {
			return false
		}
	}
	switch r.Outcome {
	case "failed", "unknown":
		if r.ErrorCode == nil || r.Installed != nil {
			return false
		}
		switch *r.ErrorCode {
		case "core_root_required", "core_os_unsupported", "core_arch_unsupported", "core_command_unsupported", "core_download_failed", "core_archive_digest_mismatch", "core_archive_invalid", "core_version_mismatch", "core_existing_binary_conflict", "core_install_failed", "core_receipt_invalid":
			return true
		default:
			return false
		}
	case "installed", "reused":
		if r.Phase != "complete" || r.Architecture == nil || r.ArchiveSHA256 == nil || r.BinarySHA256 == nil || r.BinaryPath == nil || r.ActualVersion == nil || r.Installed == nil || r.ErrorCode != nil {
			return false
		}
		a := p.Assets[*r.Architecture]
		return *r.ArchiveSHA256 == a.ArchiveSHA256 && *r.BinarySHA256 == a.BinarySHA256 && *r.ActualVersion == p.Version && *r.BinaryPath == filepath.Join("/opt/xui/cores", p.TargetCore(), p.Version, p.TargetCore()) && (*r.Installed == (r.Outcome == "installed"))
	default:
		return false
	}
}
func (s *Service) persist(ctx context.Context, id string, r Result) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	bounded, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.store.UpdatePayload(bounded, id, raw, r.Phase, 0)
}
func (s *Service) RecoverInterrupted(ctx context.Context) error {
	list, err := s.store.List(ctx, contracttask.TaskFilter{Kind: TaskKind})
	if err != nil {
		return err
	}
	for _, t := range list {
		if t.Status != contracttask.StatusQueued && t.Status != contracttask.StatusRunning {
			continue
		}
		var r Result
		if err := json.Unmarshal(t.Payload, &r); err != nil {
			return err
		}
		r.Outcome = "unknown"
		r.SSHExitCode = nil
		r.Installed = nil
		v := "core_receipt_invalid"
		r.ErrorCode = &v
		if err := s.persist(ctx, t.ID, r); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, t.ID, contracttask.StatusFailed, r.Phase, t.Progress); err != nil {
			return err
		}
	}
	return nil
}
