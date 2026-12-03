package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
)

const TaskKind = "node.bootstrap"

type NodeReader interface {
	Get(context.Context, string) (nodes.Node, error)
}
type TaskStore interface {
	Get(context.Context, string) (contracttask.Task, error)
	List(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error)
	UpdatePayload(context.Context, string, json.RawMessage, string, int) error
	UpdateStatus(context.Context, string, contracttask.Status, string, int) (contracttask.Task, error)
}
type Result struct {
	NodeID         string            `json:"node_id"`
	NodeRelease    string            `json:"node_release"`
	SourceCommit   string            `json:"source_commit"`
	MetadataCommit string            `json:"metadata_commit"`
	ReleaseID      int64             `json:"release_id"`
	PlanID         string            `json:"plan_id"`
	RetryRoot      string            `json:"retry_root,omitempty"`
	Outcome        string            `json:"outcome"`
	Phase          string            `json:"failure_phase,omitempty"`
	ErrorCode      string            `json:"error_code,omitempty"`
	Receipt        *Receipt          `json:"receipt,omitempty"`
	Assets         map[string]Asset  `json:"assets,omitempty"`
	Confirmation   *CoreConfirmation `json:"confirmation,omitempty"`
}
type Service struct {
	nodes                 NodeReader
	resolver              ReleaseResolver
	transport             CommandRunner
	creator               *tasks.TaskCreator
	store                 TaskStore
	dispatcher            *tasks.Dispatcher
	pending               sync.Map
	managementUpdate      managementUpdateDependencies
	onboardingAuth        *credentials.AuthResolver
	onboardingCredentials *credentials.CredentialReader
	onboardingAdmission   OnboardingAdmission
	onboardingSSH         *sshtransport.ConnectionManager
	ddRecovery            func(context.Context, string) (*DDRecoverySource, error)
}

func NewService(nodes NodeReader, resolver ReleaseResolver, transport CommandRunner, creator *tasks.TaskCreator, store TaskStore, dispatcher *tasks.Dispatcher) *Service {
	return &Service{nodes: nodes, resolver: resolver, transport: transport, creator: creator, store: store, dispatcher: dispatcher}
}
func (s *Service) BootstrapNode(ctx context.Context, nodeID string, options Options) (contracttask.Task, error) {
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return contracttask.Task{}, err
	}
	resolver := s.resolver
	var previous contracttask.Task
	var old Result
	if options.RetryOf != "" {
		var err error
		previous, err = s.store.Get(ctx, options.RetryOf)
		if err != nil {
			return contracttask.Task{}, err
		}
		if err := json.Unmarshal(previous.Payload, &old); err != nil {
			return contracttask.Task{}, err
		}
		if previous.Kind != TaskKind || previous.NodeID == nil || *previous.NodeID != nodeID || previous.Status != contracttask.StatusFailed || old.Outcome != "failed" {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "Bootstrap retry has incompatible or unknown previous input")
		}
		resolver = ResolverForRecordedRelease(resolver, old.NodeRelease, old.ReleaseID)
	}
	plan, err := BuildBootstrapPlan(ctx, nodeID, options, resolver)
	if err != nil {
		return contracttask.Task{}, err
	}
	if options.RetryOf != "" {
		if old.PlanID != plan.ID {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "Bootstrap retry has incompatible or unknown previous input")
		}
		plan.RetryRoot = old.RetryRoot
		if plan.RetryRoot == "" {
			plan.RetryRoot = previous.ID
		}
	}
	payload, _ := json.Marshal(resultForPlan(plan, "queued"))
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		task, err := s.creator.CreateTask(ctx, TaskKind, &nodeID, payload)
		if err == nil {
			s.pending.Store(task.ID, plan)
		}
		return task, err
	})
}
func resultForPlan(plan Plan, outcome string) Result {
	return Result{NodeID: plan.NodeID, NodeRelease: plan.Release.Tag, SourceCommit: plan.Release.Commit, MetadataCommit: plan.Release.MetadataCommit, ReleaseID: plan.Release.ID, PlanID: plan.ID, RetryRoot: plan.RetryRoot, Outcome: outcome}
}
func (s *Service) HandleTask(ctx context.Context, task contracttask.Task) error {
	value, ok := s.pending.LoadAndDelete(task.ID)
	if !ok {
		return errors.New("frozen Bootstrap input unavailable")
	}
	_, err := s.ExecutePlan(ctx, task.ID, value.(Plan), func(result Result, progress int) error {
		return s.persist(ctx, task.ID, result, progress)
	})
	return err
}

// ExecutePlan runs a newly admitted frozen plan inline. DD calls it from its
// own handler, using its original Task for persistence; no child Task can wait
// on the single Dispatcher. Persisted payloads never call this method.
func (s *Service) ExecutePlan(ctx context.Context, operationID string, plan Plan, save func(Result, int) error) (Result, error) {
	result := resultForPlan(plan, "running")
	result.Phase = "probe"
	if err := save(result, 0); err != nil {
		return result, err
	}
	script, err := downloadScript(plan, operationID)
	if err != nil {
		return result, err
	}
	remote, runErr := s.transport.Run(ctx, plan.NodeID, "/bin/sh -s", []byte(script))
	var receipt Receipt
	decodeErr := json.Unmarshal(remote.Stdout, &receipt)
	var exit *ssh.ExitError
	transportKnown := runErr == nil || errors.As(runErr, &exit)
	if !transportKnown || decodeErr != nil || receipt.Outcome == "" {
		result.Outcome, result.Phase, result.ErrorCode = "unknown", "unknown", "bootstrap.receipt_unknown"
		return result, errors.Join(errors.New("Bootstrap result is unknown"), runErr, decodeErr, save(result, 0))
	}
	result.Receipt = &receipt
	if receipt.Arch == "amd64" || receipt.Arch == "arm64" {
		result.Assets = map[string]Asset{"xnode": plan.Release.CLI[receipt.Arch], "xnode-agent": plan.Release.Agent[receipt.Arch], "core": plan.CoreAssets[receipt.Arch]}
	}
	if receipt.Outcome != "managed" || remote.ExitCode != 0 || runErr != nil {
		result.Outcome, result.Phase, result.ErrorCode = "failed", receipt.Phase, receipt.ErrorCode
		if receipt.Outcome == "unknown" {
			result.Outcome, result.Phase = "unknown", "unknown"
		}
		return result, errors.Join(errors.New("Bootstrap did not complete"), runErr, save(result, len(receipt.CompletedActions)))
	}
	if err := VerifyBootstrap(plan, receipt); err != nil {
		result.Outcome, result.Phase, result.ErrorCode = "unknown", "unknown", "bootstrap.receipt_mismatch"
		return result, errors.Join(err, save(result, len(receipt.CompletedActions)))
	}
	result.Outcome, result.Phase = "managed", "completed"
	return result, save(result, len(receipt.CompletedActions))
}

func (s *Service) persist(ctx context.Context, id string, result Result, progress int) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return s.persistPayload(ctx, id, raw, result.Phase, progress)
}

func (s *Service) persistPayload(ctx context.Context, id string, raw json.RawMessage, phase string, progress int) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.store.UpdatePayload(ctx, id, raw, phase, progress)
}

// RecoverInterrupted classifies both management Task kinds before the shared
// Dispatcher starts. Only an admission in this process can execute a Task.
func (s *Service) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: TaskKind})
	if err != nil {
		return err
	}
	for _, task := range previous {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		var result Result
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			return err
		}
		result.Outcome, result.Phase, result.ErrorCode = "unknown", "unknown", "bootstrap.process_interrupted"
		if err := s.persist(ctx, task.ID, result, task.Progress); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "unknown", task.Progress); err != nil {
			return err
		}
	}
	if err := s.recoverManagementUpdates(ctx); err != nil {
		return err
	}
	if err := s.recoverOnboarding(ctx, OnboardingKind); err != nil {
		return err
	}
	if err := s.recoverOnboarding(ctx, PasswordPolicyKind); err != nil {
		return err
	}
	return s.recoverOnboarding(ctx, DownloadRecoveryKind)
}
