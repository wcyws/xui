package deployment

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"golang.org/x/crypto/ssh"
)

const PushTaskKind = "node.push"
const RelayPushTaskKind = "relay.deploy"

// ErrSingBoxPushPrerequisites identifies rejection before creating a revision or task.
var ErrSingBoxPushPrerequisites = errors.New("sing-box deployment prerequisites are unavailable")

type FrozenCompiler interface {
	CompileFrozen(context.Context, string) (drafts.FrozenCompilation, error)
}
type RevisionCreator interface {
	CreateRevision(context.Context, drafts.FrozenCompilation) (drafts.NodeRevision, error)
}
type QuotaReader interface {
	GetNodeQuota(context.Context, string) (traffic.NodeQuotaPolicy, error)
}
type AppliedWriter interface {
	SetAppliedRevision(context.Context, string, string) error
}
type Transport interface {
	Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
	RunStream(context.Context, string, string, sshtransport.StreamSink) (sshtransport.CommandResult, error)
	Upload(context.Context, string, string, string) (sshtransport.TransferResult, error)
}
type TaskStore interface {
	tasks.FeedbackRepository
	List(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error)
	UpdatePayload(context.Context, string, json.RawMessage, string, int) error
	UpdateStatus(context.Context, string, contracttask.Status, string, int) (contracttask.Task, error)
}

// DeploymentPlan is private execution input. Only its opaque revision identity
// is placed in a public Task. The matched Bundle is frozen before enqueue.
type RelayTaskRelation struct {
	LinkID       string `json:"link_id"`
	Version      int64  `json:"version"`
	Role         string `json:"role"`
	SourceTaskID string `json:"source_task_id,omitempty"`
}

type DeploymentPlan struct {
	Relay      *RelayTaskRelation
	Manifest   bundle.Manifest
	APIAddress string
	wire       []byte
}

type SnapshotObservation struct {
	RuntimeConfirmation *metrics.RuntimeConfirmation `json:"runtime_confirmation,omitempty"`
	RequestID           string                       `json:"request_id,omitempty"`
	ObservedAt          time.Time                    `json:"observed_at"`
	RequestedRevisionID string                       `json:"requested_revision_id,omitempty"`
	RunningRevisionID   string                       `json:"running_revision_id,omitempty"`
	CoreType            string                       `json:"core_type,omitempty"`
	RuntimeState        string                       `json:"runtime_state,omitempty"`
	Status              string                       `json:"status,omitempty"`
	SectionAvailable    map[string]bool              `json:"section_available,omitempty"`
	SectionErrors       map[string]string            `json:"section_errors,omitempty"`
	ErrorCode           string                       `json:"error_code,omitempty"`
}
type PushResult struct {
	Relay            *RelayTaskRelation   `json:"relay,omitempty"`
	RevisionID       string               `json:"revision_id"`
	Outcome          string               `json:"outcome"`
	Phase            string               `json:"phase"`
	TransferredBytes int64                `json:"transferred_bytes"`
	SSHExitCode      *int                 `json:"ssh_exit_code,omitempty"`
	Receipt          *ApplyReceipt        `json:"receipt,omitempty"`
	Observation      *SnapshotObservation `json:"observation,omitempty"`
	ErrorCode        string               `json:"error_code,omitempty"`
}

// Service composes the existing same-DB compiler/revision/traffic services and
// SSH manager. The process dispatcher owns execution order and cancellation.
type Service struct {
	compiler    FrozenCompiler
	revisions   RevisionCreator
	quotas      QuotaReader
	eligibility traffic.ClientEligibilityReader
	applied     AppliedWriter
	transport   Transport
	creator     *tasks.TaskCreator
	store       TaskStore
	feedback    *tasks.Feedback
	dispatcher  *tasks.Dispatcher
	pending     sync.Map
}

func NewService(compiler FrozenCompiler, revisions RevisionCreator, quotas QuotaReader, eligibility traffic.ClientEligibilityReader, applied AppliedWriter, transport Transport, creator *tasks.TaskCreator, store TaskStore, dispatcher *tasks.Dispatcher) *Service {
	return &Service{compiler: compiler, revisions: revisions, quotas: quotas, eligibility: eligibility, applied: applied, transport: transport, creator: creator, store: store, feedback: tasks.NewFeedback(store), dispatcher: dispatcher}
}

// Start retains the standalone Push lifecycle for existing callers.
func (s *Service) Start(ctx context.Context) error {
	if err := s.RecoverInterrupted(ctx); err != nil {
		return err
	}
	s.dispatcher.Start(ctx)
	return nil
}

// RecoverInterrupted classifies only Push tasks, without starting shared work.
func (s *Service) RecoverInterrupted(ctx context.Context) error {
	// Previous-process tasks have no trusted receipt or process-local input.
	// Persist their uncertainty once; never dispatch or recompile them.
	previous := []contracttask.Task{}
	for _, kind := range []string{PushTaskKind, RelayPushTaskKind} {
		values, err := s.store.List(ctx, contracttask.TaskFilter{Kind: kind})
		if err != nil {
			return err
		}
		previous = append(previous, values...)
	}
	for _, task := range previous {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		var result PushResult
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			return err
		}
		result.Outcome, result.Phase, result.ErrorCode = "unknown", "process_interrupted", "deployment.process_interrupted"
		feedbackErr := s.recordPhase(ctx, task.ID, "process_interrupted", "Push classified as interrupted in this process.")
		resultErr := s.persistResult(ctx, task.ID, result)
		_, statusErr := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "unknown", task.Progress)
		if err := errors.Join(feedbackErr, resultErr, statusErr); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Shutdown() { s.dispatcher.Shutdown() }

func (s *Service) PrepareDeployment(ctx context.Context, nodeID string) (DeploymentPlan, error) {
	frozen, err := s.compiler.CompileFrozen(ctx, nodeID)
	if err != nil {
		return DeploymentPlan{}, err
	}
	return s.PrepareFrozenDeployment(ctx, frozen)
}

// PrepareFrozenDeployment consumes already frozen production inputs. It uses
// the same revision, A/B and Bundle providers as ordinary single-Node Push.
func (s *Service) PrepareFrozenDeployment(ctx context.Context, frozen drafts.FrozenCompilation) (DeploymentPlan, error) {
	nodeID := frozen.Draft.NodeID
	if frozen.Compiled.CoreType == compiler.SingBoxCoreType && !s.singBoxDeploymentReady(ctx, nodeID, frozen.Compiled.TargetVersion) {
		return DeploymentPlan{}, derrors.Unavailable("sing-box 业务下发暂不可用：仍需可恢复的节点与用户计量、节点实际施限和运行确认。", "deployment.Service.PrepareFrozenDeployment", "node_id", nodeID).WithWrap(ErrSingBoxPushPrerequisites)
	}
	revision, err := s.revisions.CreateRevision(ctx, frozen)
	if err != nil {
		return DeploymentPlan{}, err
	}
	quota, err := s.quotas.GetNodeQuota(ctx, nodeID)
	if err != nil {
		return DeploymentPlan{}, err
	}
	built, err := BuildMatchedPolicyBundle(ctx, revision, quota, s.eligibility, time.Now())
	if err != nil {
		return DeploymentPlan{}, err
	}
	wire, err := json.Marshal(built)
	if err != nil {
		return DeploymentPlan{}, err
	}
	return DeploymentPlan{Manifest: built.Manifest(), APIAddress: frozen.Compiled.APIAddress, wire: wire}, nil
}

// Check the actual configured Node before creating a revision or a Task;
// supporting Draft validation alone does not qualify a deployment.
func (s *Service) singBoxDeploymentReady(ctx context.Context, nodeID, version string) bool {
	if !coreversions.IsSingBoxDeploymentCandidateVersion(version) || s.transport == nil {
		return false
	}
	result, err := s.transport.Run(ctx, nodeID, "xnode agent health --json", nil)
	if err != nil || result.ExitCode != 0 {
		return false
	}
	var response struct {
		Type string              `json:"type"`
		OK   bool                `json:"ok"`
		Data command.AgentHealth `json:"data"`
	}
	return json.Unmarshal(result.Stdout, &response) == nil && response.Type == command.ResponseType && response.OK &&
		response.Data.CoreType == compiler.SingBoxCoreType && response.Data.DBHealthy && response.Data.CoreHealthy && response.Data.PersistentTraffic
}

func (s *Service) PushNodeConfig(ctx context.Context, nodeID string) (contracttask.Task, error) {
	plan, err := s.PrepareDeployment(ctx, nodeID)
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.enqueuePrepared(ctx, plan)
}

func (s *Service) enqueuePrepared(ctx context.Context, plan DeploymentPlan) (contracttask.Task, error) {
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) { return s.CreatePreparedTask(ctx, plan) })
}

// HandleTask consumes the exact input prepared for this accepted task. It does
// not consult a new Draft, identity set, eligibility or policy at execution.
func (s *Service) HandleTask(ctx context.Context, task contracttask.Task) error {
	value, ok := s.pending.LoadAndDelete(task.ID)
	if !ok {
		return errors.New("prepared Push input is unavailable")
	}
	return s.ExecutePrepared(ctx, task, value.(DeploymentPlan))
}

// CreatePreparedTask persists a queued ordinary Push without enqueueing it.
// The caller either submits it through Dispatcher or runs it synchronously
// through the original TaskRunner after its actual dependency completes.
func (s *Service) CreatePreparedTask(ctx context.Context, plan DeploymentPlan) (contracttask.Task, error) {
	nodeID := plan.Manifest.NodeID
	payload, err := json.Marshal(PushResult{RevisionID: plan.Manifest.RevisionID, Outcome: "queued", Phase: "prepared", Relay: plan.Relay})
	if err != nil {
		return contracttask.Task{}, err
	}
	task, err := s.creator.CreateTask(ctx, PushTaskKind, &nodeID, payload)
	if err == nil {
		s.pending.Store(task.ID, plan)
	}
	return task, err
}

// CancelUnstartedPrepared only classifies a plan that has not been consumed.
// It cannot overwrite an actual source execution or a partial/unknown result.
func (s *Service) CancelUnstartedPrepared(ctx context.Context, taskID string, plan DeploymentPlan, code string) error {
	if _, ok := s.pending.LoadAndDelete(taskID); !ok {
		return nil
	}
	err := s.persistResult(ctx, taskID, PushResult{RevisionID: plan.Manifest.RevisionID, Outcome: "not_executed", Phase: "blocked", ErrorCode: code, Relay: plan.Relay})
	persist, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_, statusErr := s.store.UpdateStatus(persist, taskID, contracttask.StatusFailed, "blocked", 0)
	return errors.Join(err, statusErr)
}

// ExecutePrepared is the original Upload/Apply/Finalize handler body. It
// returns nil only after the actual applied result was persisted successfully.
func (s *Service) ExecutePrepared(ctx context.Context, task contracttask.Task, plan DeploymentPlan) error {
	result := PushResult{RevisionID: plan.Manifest.RevisionID, Outcome: "failed", Phase: "upload", Relay: plan.Relay}
	feedbackErr := s.recordPhase(ctx, task.ID, "upload", "Push entering upload.")
	remote, transfer, err := s.UploadDeployment(ctx, plan)
	result.TransferredBytes = transfer.Bytes
	if err != nil {
		result.ErrorCode = "deployment.upload_failed"
		return errors.Join(err, feedbackErr, s.persistResult(ctx, task.ID, result))
	}
	result.Phase = "apply"
	feedbackErr = errors.Join(feedbackErr, s.recordPhase(ctx, task.ID, "apply", "Push entering apply."))
	receipt, exit, err := s.ApplyDeployment(ctx, plan, remote)
	result.SSHExitCode = &exit
	if err != nil {
		result.Outcome, result.Phase, result.ErrorCode = "unknown", "unknown", "deployment.receipt_unknown"
		feedbackErr = errors.Join(feedbackErr, s.recordPhase(ctx, task.ID, "observation", "Push observing runtime after an unknown receipt."))
		result.Observation = s.observeUnknown(ctx, plan)
		if successfulRuntimeConfirmation(plan, result.Observation) {
			result.Phase = "finalize"
			feedbackErr = errors.Join(feedbackErr, s.recordPhase(ctx, task.ID, "finalize", "Push entering finalize after runtime confirmation."))
			if finalizeErr := s.finalizeRuntimeConfirmation(ctx, plan, result.Observation); finalizeErr != nil {
				result.ErrorCode = "deployment.finalize_failed"
				return errors.Join(err, finalizeErr, feedbackErr, s.persistResult(ctx, task.ID, result))
			}
			result.Outcome, result.Phase = "applied", "applied"
			// Keep the lost-receipt diagnostic, but let the runner record success.
			// A payload failure still retains both its cause and the original loss.
			if persistErr := errors.Join(feedbackErr, s.persistResult(ctx, task.ID, result)); persistErr != nil {
				return errors.Join(err, persistErr)
			}
			return nil
		}
		return errors.Join(err, feedbackErr, s.persistResult(ctx, task.ID, result))
	}
	result.Receipt = &receipt
	if !receipt.OK {
		result.Phase = receipt.Data.FailurePhase
		result.ErrorCode = "node.deploy_apply_failed"
		return errors.Join(errors.New("Node application failed"), feedbackErr, s.persistResult(ctx, task.ID, result))
	}
	result.Phase = "finalize"
	feedbackErr = errors.Join(feedbackErr, s.recordPhase(ctx, task.ID, "finalize", "Push entering finalize."))
	if err := s.FinalizeDeployment(ctx, plan, receipt); err != nil {
		result.ErrorCode = "deployment.finalize_failed"
		return errors.Join(err, feedbackErr, s.persistResult(ctx, task.ID, result))
	}
	result.Outcome, result.Phase = "applied", "applied"
	return errors.Join(feedbackErr, s.persistResult(ctx, task.ID, result))
}

func (s *Service) UploadDeployment(ctx context.Context, plan DeploymentPlan) (string, sshtransport.TransferResult, error) {
	file, err := os.CreateTemp("", "xui-push-*.json")
	if err != nil {
		return "", sshtransport.TransferResult{}, err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(plan.wire); err != nil {
		_ = file.Close()
		return "", sshtransport.TransferResult{}, err
	}
	if err := file.Close(); err != nil {
		return "", sshtransport.TransferResult{}, err
	}
	prepared, err := s.transport.Run(ctx, plan.Manifest.NodeID, "mkdir -p -- /var/lib/xui/inbox", nil)
	if err != nil || prepared.ExitCode != 0 {
		return "", sshtransport.TransferResult{}, errors.Join(err, errors.New("remote inbox preparation failed"))
	}
	remote := "/var/lib/xui/inbox/" + plan.Manifest.RevisionID + ".json"
	transfer, err := s.transport.Upload(ctx, plan.Manifest.NodeID, file.Name(), remote)
	return remote, transfer, err
}

func (s *Service) ApplyDeployment(ctx context.Context, plan DeploymentPlan, remote string) (ApplyReceipt, int, error) {
	result, transportErr := s.transport.RunStream(ctx, plan.Manifest.NodeID, "xnode deploy apply --json --bundle "+shellQuote(remote), func(sshtransport.Stream, []byte) error { return nil })
	receipt, parseErr := parseApplyReceipt(result.Stdout, plan)
	if parseErr != nil {
		return ApplyReceipt{}, result.ExitCode, errors.Join(transportErr, parseErr)
	}
	// A nonzero remote exit can carry the complete actual failed Node result.
	var exitErr *ssh.ExitError
	if transportErr != nil && (receipt.OK || !errors.As(transportErr, &exitErr)) {
		return ApplyReceipt{}, result.ExitCode, transportErr
	}
	if receipt.OK && result.ExitCode != 0 {
		return ApplyReceipt{}, result.ExitCode, errReceipt
	}
	return receipt, result.ExitCode, nil
}

func (s *Service) FinalizeDeployment(ctx context.Context, plan DeploymentPlan, receipt ApplyReceipt) error {
	if !successfulReceipt(plan, receipt) {
		return errReceipt
	}
	return s.applied.SetAppliedRevision(ctx, plan.Manifest.NodeID, plan.Manifest.RevisionID)
}

func (s *Service) persistResult(ctx context.Context, taskID string, result PushResult) error {
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	encoded, err := json.Marshal(result)
	if err != nil {
		return err
	}
	progress := 0
	if result.Outcome == "applied" {
		progress = 100
	}
	// The original result must be attempted even when feedback has failed.
	resultErr := s.store.UpdatePayload(persistCtx, taskID, encoded, result.Phase, progress)
	message := "Push result: failed."
	switch result.Outcome {
	case "applied":
		if resultErr == nil {
			message = "Push result persisted: applied."
		} else {
			message = "Push applied; result persistence failed."
		}
	case "unknown":
		message = "Push result: unknown."
	}
	_, logErr := s.feedback.AppendLog(persistCtx, taskID, contracttask.StreamSystem, contracttask.SourceNodePush, message)
	return errors.Join(resultErr, logErr)
}

func (s *Service) recordPhase(ctx context.Context, taskID, phase, message string) error {
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	phaseErr := s.feedback.SetPhase(persistCtx, taskID, phase, 0)
	_, logErr := s.feedback.AppendLog(persistCtx, taskID, contracttask.StreamSystem, contracttask.SourceNodePush, message)
	return errors.Join(phaseErr, logErr)
}

func (s *Service) observeUnknown(ctx context.Context, plan DeploymentPlan) *SnapshotObservation {
	observation := &SnapshotObservation{ObservedAt: time.Now().UTC()}
	result, err := s.transport.Run(ctx, plan.Manifest.NodeID, "xnode snapshot --json", nil)
	if err != nil || result.ExitCode != 0 {
		observation.ErrorCode = "deployment.snapshot_transport_failed"
		return observation
	}
	parsed, err := telemetry.ParseNodeSnapshot(result.Stdout)
	if err != nil {
		observation.ErrorCode = "deployment.snapshot_parse_failed"
		return observation
	}
	observation.RequestID = parsed.RequestID
	observation.SectionAvailable = map[string]bool{}
	observation.SectionErrors = map[string]string{}
	for section, cause := range map[string]*string{"system": parsed.System.Error, "xray": parsed.Xray.Error, "running_config": parsed.RunningConfig.Error, "traffic": parsed.Traffic.Error, "certificates": parsed.Certificates.Error} {
		observation.SectionAvailable[section] = cause == nil
		if cause != nil {
			observation.SectionErrors[section] = *cause
		}
	}
	observation.SectionAvailable["runtime_confirmation"] = false
	if section := parsed.RuntimeConfirmation; section != nil {
		observation.SectionAvailable["runtime_confirmation"] = section.Error == nil
		if section.Error != nil {
			observation.SectionErrors["runtime_confirmation"] = *section.Error
		} else {
			value := section.Value
			observation.RuntimeConfirmation = &value
		}
	}
	if running := parsed.RunningConfig.Value; running != nil {
		observation.RequestedRevisionID = running.RequestedRevisionID
		observation.RunningRevisionID = running.RunningRevisionID
		observation.CoreType = running.CoreType
		observation.RuntimeState = string(running.RuntimeState)
		observation.Status = string(running.Status)
	} else {
		observation.SectionAvailable["running_config"] = false
	}
	return observation
}

func shellQuote(value string) string { return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'" }

// This path consumes a fresh observation, not a manufactured ApplyReceipt.
func (s *Service) finalizeRuntimeConfirmation(ctx context.Context, plan DeploymentPlan, observation *SnapshotObservation) error {
	if !successfulRuntimeConfirmation(plan, observation) {
		return errReceipt
	}
	return s.applied.SetAppliedRevision(ctx, plan.Manifest.NodeID, plan.Manifest.RevisionID)
}
func successfulRuntimeConfirmation(plan DeploymentPlan, observation *SnapshotObservation) bool {
	if observation == nil || observation.ErrorCode != "" || observation.RequestID == "" || !observation.SectionAvailable["runtime_confirmation"] || observation.SectionErrors["runtime_confirmation"] != "" || observation.RuntimeConfirmation == nil {
		return false
	}
	c := observation.RuntimeConfirmation
	return c.Confirmed && c.NodeID == plan.Manifest.NodeID && c.RevisionID == plan.Manifest.RevisionID && c.CoreType == plan.Manifest.CoreType && c.CoreVersion == plan.Manifest.CoreVersion && c.CoreBootID != "" && !c.ObservedAt.IsZero() && c.Reason == "" && c.Limits != nil
}
