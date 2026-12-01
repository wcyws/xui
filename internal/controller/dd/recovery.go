package dd

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/events"
)

// FinalCapture is private Controller material. It records original facts, not
// permission to execute freeze, an installer, bootstrap or restore on restart.
type FinalCapture struct {
	OperationID string                  `json:"operation_id"`
	NodeID      string                  `json:"node_id"`
	EarlyPath   string                  `json:"early_path"`
	Early       ManagementPlan          `json:"early"`
	Attempted   bool                    `json:"freeze_attempted"`
	Receipt     backup.NodeFreezeResult `json:"receipt"`
	PackagePath string                  `json:"package_path,omitempty"`
	Management  *ManagementPlan         `json:"management,omitempty"`
}

func finalCaptureDirectory(directory, id string) (string, error) {
	if _, err := events.RestoreDirectory("unused", id); err != nil {
		return "", err
	}
	return filepath.Join(directory, "node-dd", id), nil
}

// CaptureFinalPackage is the synchronous first execution under a fresh DD
// admission. An exclusive private directory prevents a second freeze using
// the same ID. Ordinary GET and explicit retrieval use different entry points.
func CaptureFinalPackage(ctx context.Context, nodeID, operationID, earlyPath, directory string, options bootstrap.Options, resolver bootstrap.ReleaseResolver, recovery *backup.NodeRecoveryService) (out FinalCapture, err error) {
	dir, err := finalCaptureDirectory(directory, operationID)
	if err != nil {
		return out, err
	}
	early, err := BuildManagementPlan(ctx, nodeID, options, earlyPath, directory, resolver)
	if err != nil {
		return out, err
	}
	if err = os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		return out, err
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		return out, errors.New("original final capture already exists; only read or retrieve it")
	}
	out = FinalCapture{OperationID: operationID, NodeID: nodeID, Early: early, EarlyPath: filepath.Join(dir, "early.tar.gz")}
	if err = events.CopyPrivate(ctx, earlyPath, out.EarlyPath, 0600); err != nil {
		return out, err
	}
	if err = events.WriteJSON(filepath.Join(dir, "capture.json"), out); err != nil {
		return out, err
	}
	_, err = recovery.FreezeNode(ctx, nodeID, operationID, out.EarlyPath, func(receipt backup.NodeFreezeResult) error {
		out.Attempted, out.Receipt = true, receipt
		return events.WriteJSON(filepath.Join(dir, "capture.json"), out)
	})
	if err != nil {
		return out, err
	}
	return retrieveFinalCapture(ctx, out, dir, resolver, recovery)
}

// ReadFinalCapture reads the original private plan. It cannot make any Node
// request or turn a persisted attempt into new execution permission.
func ReadFinalCapture(directory, operationID string) (out FinalCapture, err error) {
	dir, err := finalCaptureDirectory(directory, operationID)
	if err != nil {
		return out, err
	}
	if err = events.ReadJSON(filepath.Join(dir, "capture.json"), &out); err != nil {
		return out, err
	}
	if out.OperationID != operationID {
		return FinalCapture{}, errors.New("original DD capture association differs")
	}
	return out, nil
}

// RetrieveFinalPackage is for an explicit continuation after a lost response or
// transfer. It only reads the exact CLI receipt and downloads that same original
// archive; it never calls capture/prepare/import or advances installation.
func RetrieveFinalPackage(ctx context.Context, directory, operationID string, resolver bootstrap.ReleaseResolver, recovery *backup.NodeRecoveryService) (FinalCapture, error) {
	out, err := ReadFinalCapture(directory, operationID)
	if err != nil {
		return out, err
	}
	if !out.Attempted {
		return out, errors.New("no original freeze attempt to observe")
	}
	dir, err := finalCaptureDirectory(directory, operationID)
	if err != nil {
		return out, err
	}
	return retrieveFinalCapture(ctx, out, dir, resolver, recovery)
}

func retrieveFinalCapture(ctx context.Context, out FinalCapture, dir string, resolver bootstrap.ReleaseResolver, recovery *backup.NodeRecoveryService) (FinalCapture, error) {
	receipt, err := recovery.ReadNodeFreeze(ctx, out.NodeID, out.OperationID, out.Early.PackageSHA256)
	if err != nil {
		return out, err
	}
	out.Receipt = receipt
	if err := events.WriteJSON(filepath.Join(dir, "capture.json"), out); err != nil {
		return out, err
	}
	if err := receipt.ValidateFrozen(); err != nil {
		return out, err
	}
	if out.PackagePath == "" {
		attempt, err := os.MkdirTemp(dir, ".download-")
		if err != nil {
			return out, err
		}
		// Retain partial transfer originals on failure. An explicit continuation
		// can retrieve the same Node archive into a new private transfer attempt.
		path := filepath.Join(attempt, "node-state.tar.gz")
		if err := recovery.DownloadFrozenNode(ctx, receipt, path); err != nil {
			return out, err
		}
		out.PackagePath = path
	}
	final, err := BuildManagementPlan(ctx, out.NodeID, out.Early.Bootstrap.Options, out.PackagePath, dir, resolver)
	if err != nil {
		return out, err
	}
	if final.PackageSHA256 != receipt.PackageSHA256 || final.Bootstrap.ID != out.Early.Bootstrap.ID || receipt.CutAt == nil || receipt.CoreStoppedAt == nil || !final.Manifest.CutAt.Equal(*receipt.CutAt) || !final.Manifest.CoreStoppedAt.Equal(*receipt.CoreStoppedAt) {
		return out, errors.New("final DD package, cut or exact management source differs")
	}
	out.Management = &final
	if err := events.WriteJSON(filepath.Join(dir, "capture.json"), out); err != nil {
		return out, err
	}
	return out, nil
}

type FreezeSummary struct {
	OperationID            string     `json:"operation_id"`
	NodeID                 string     `json:"node_id"`
	SourceSHA256           string     `json:"source_package_sha256"`
	SHA256                 string     `json:"package_sha256"`
	Phase                  string     `json:"phase"`
	Outcome                string     `json:"outcome"`
	CutAt                  *time.Time `json:"cut_at"`
	CoreStoppedAt          *time.Time `json:"core_stopped_at"`
	CertificateJobsDrained bool       `json:"certificate_jobs_drained"`
	AgentPIDBefore         int        `json:"agent_pid_before"`
	AgentStopped           bool       `json:"agent_stopped"`
	HandlersDrained        bool       `json:"handlers_drained"`
	OwnerDrained           bool       `json:"owner_drained"`
	DatabaseClosed         bool       `json:"database_closed"`
}

type RestoreSummary struct {
	NodeID        string                             `json:"node_id"`
	Outcome       string                             `json:"outcome"`
	PackageSHA256 string                             `json:"package_sha256"`
	Preparation   *command.StatePreparation          `json:"preparation,omitempty"`
	Alignment     *contracttraffic.NodeRecoveryBasis `json:"alignment,omitempty"`
	Contributions []traffic.ContributionIngestResult `json:"contributions"`
	Installed     *command.StateRestoreResult        `json:"installed,omitempty"`
}

func publicBootstrap(value *bootstrap.Result) *bootstrap.Result {
	if value == nil {
		return nil
	}
	out := *value
	if value.Receipt != nil {
		receipt := *value.Receipt
		receipt.Snapshot = nil
		out.Receipt = &receipt
	}
	return &out
}

func publicRestore(value *backup.NodeRestoreResult) *RestoreSummary {
	if value == nil {
		return nil
	}
	out := &RestoreSummary{NodeID: value.NodeID, Outcome: value.Outcome, PackageSHA256: value.Source.PackageSHA256, Alignment: value.Alignment, Contributions: value.Contributions}
	if value.Preparation != nil {
		prep := *value.Preparation
		prep.OriginalDirectory = ""
		out.Preparation = &prep
	}
	if value.Installed != nil {
		installed := *value.Installed
		installed.OriginalDirectory = ""
		out.Installed = &installed
	}
	return out
}

func freezeSummary(value backup.NodeFreezeResult) *FreezeSummary {
	return &FreezeSummary{OperationID: value.OperationID, NodeID: value.NodeID, SourceSHA256: value.SourcePackageSHA256, SHA256: value.PackageSHA256, Phase: value.Phase, Outcome: value.Outcome, CutAt: value.CutAt, CoreStoppedAt: value.CoreStoppedAt, CertificateJobsDrained: value.CertificateJobsDrained, AgentPIDBefore: value.AgentPIDBefore, AgentStopped: value.AgentStopped, HandlersDrained: value.HandlersDrained, OwnerDrained: value.OwnerDrained, DatabaseClosed: value.DatabaseClosed}
}

func newInstallationID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

func (s *Service) recordPath(id string) (string, error) {
	if _, err := events.RestoreDirectory("unused", id); err != nil {
		return "", err
	}
	return filepath.Join(s.directory, "node-dd-plans", id, "plan.json"), nil
}

func (s *Service) readRecord(id string) (*record, error) {
	path, err := s.recordPath(id)
	if err != nil {
		return nil, err
	}
	var out record
	if err := events.ReadJSON(path, &out); err != nil {
		return nil, err
	}
	if out.RootTaskID != id || out.Result.RootTaskID != id || out.Result.NodeID != out.Initial.NodeID || out.InstallationID != out.Result.InstallationID || out.LatestTaskID == "" {
		return nil, errors.New("original DD plan association differs")
	}
	return &out, nil
}

func (s *Service) save(ctx context.Context, r *record, progress int) error {
	r.Result.Bootstrap, r.Result.Restore = publicBootstrap(r.Bootstrap), publicRestore(r.Restore)
	if r.BootstrapContinuation != nil {
		continuation := *r.BootstrapContinuation
		continuation.Result = publicBootstrap(continuation.Result)
		r.Result.BootstrapContinuation = &continuation
	}
	if r.ManagementConfirmation != nil {
		confirmation := *r.ManagementConfirmation
		confirmation.Result = publicBootstrap(confirmation.Result)
		r.Result.ManagementConfirmation = &confirmation
	}
	path, err := s.recordPath(r.RootTaskID)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	// One atomic private fact file; the original SQLite Task is its safe
	// consumer projection, not a second source of execution permission.
	if err := os.WriteFile(path+".next", raw, 0600); err != nil {
		return err
	}
	if err := os.Rename(path+".next", path); err != nil {
		return err
	}
	payload, err := json.Marshal(r.Result)
	if err != nil {
		return err
	}
	persist, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.store.UpdatePayload(persist, r.LatestTaskID, payload, r.Result.Phase, progress)
}

// Called only after known preparation and before the original reboot attempt.
// Explicit continuation retrieves this same archive; it never prepares again.
func (s *Service) retrieveInstallerArtifacts(ctx context.Context, r *record) error {
	a := r.Artifacts
	if a == nil || a.Association != artifactAssociationFor(r) {
		return errors.New("original prepared installer has no matching artifact receipt")
	}
	if a.Retrieved {
		return verifyInstallerArtifacts(ctx, a)
	}
	path, err := s.recordPath(r.RootTaskID)
	if err != nil {
		return err
	}
	// Each explicit attempt keeps its partial predecessor file intact.
	dir, err := os.MkdirTemp(filepath.Dir(path), "installer-artifacts-")
	if err != nil {
		return err
	}
	a.LocalPath = filepath.Join(dir, "artifacts.tar")
	file, err := os.OpenFile(a.LocalPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	a.Downloads = append(a.Downloads, a.LocalPath)
	if err := s.save(ctx, r, 30); err != nil {
		return err
	}
	if _, err := s.transport.Download(ctx, r.Result.NodeID, a.RemotePath, a.LocalPath); err != nil {
		return err
	}
	if err := verifyInstallerArtifacts(ctx, a); err != nil {
		return err
	}
	a.Retrieved = true
	if err := s.save(ctx, r, 30); err != nil {
		return err
	}
	return context.Cause(ctx)
}

func verifyInstallerArtifacts(ctx context.Context, a *installerArtifacts) error {
	if cause := context.Cause(ctx); cause != nil {
		return cause
	}
	info, err := os.Stat(a.LocalPath)
	if err != nil {
		return err
	}
	if info.Size() != a.Size {
		return errors.New("original installer archive size differs")
	}
	digest, err := events.FileSHA256(ctx, a.LocalPath)
	if cause := context.Cause(ctx); cause != nil {
		return cause
	}
	if err != nil {
		return err
	}
	if digest != a.SHA256 {
		return errors.New("original installer archive SHA256 differs")
	}
	return nil
}

func (s *Service) enqueue(ctx context.Context, r *record, resume bool) (contracttask.Task, error) {
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		payload, err := json.Marshal(r.Result)
		if err != nil {
			return contracttask.Task{}, err
		}
		task, err := s.creator.CreateTask(ctx, TaskKind, &r.Result.NodeID, payload)
		if err != nil {
			return task, err
		}
		if r.RootTaskID == "" {
			r.RootTaskID, r.Result.RootTaskID = task.ID, task.ID
			path, err := s.recordPath(task.ID)
			if err != nil {
				return task, err
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Dir(path)), 0700); err != nil {
				return task, err
			}
			if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
				return task, err
			}
			r.Result.Attempts.Capture.ID = task.ID
			r.Result.Attempts.Freeze.ID = task.ID
			r.Result.Attempts.Prepare.ID = r.InstallationID
			r.Result.Attempts.Reboot.ID = r.InstallationID
			r.Result.Attempts.Bootstrap.ID = task.ID
			r.Result.Attempts.Restore.ID = task.ID
		}
		r.LatestTaskID = task.ID
		bootstrapContinuation := r.BootstrapContinuation != nil && r.BootstrapContinuation.Attempt.ID == ""
		confirmExisting := r.ManagementConfirmation != nil && r.ManagementConfirmation.Attempt.ID == ""
		if bootstrapContinuation {
			r.BootstrapContinuation.Attempt.ID = task.ID
		}
		if confirmExisting {
			r.ManagementConfirmation.Attempt.ID = task.ID
		}
		if err := s.save(ctx, r, 0); err != nil {
			return task, err
		}
		task, err = s.store.Get(ctx, task.ID)
		if err == nil {
			s.pending.Store(task.ID, admission{plan: r, resume: resume, bootstrapContinuation: bootstrapContinuation, confirmExisting: confirmExisting})
		}
		return task, err
	})
}

func (s *Service) currentNode(ctx context.Context, id string, expected *Target) (nodes.Node, nodes.SSHTrustSnapshot, error) {
	node, err := s.nodes.Get(ctx, id)
	if err != nil {
		return node, nodes.SSHTrustSnapshot{}, err
	}
	trust, err := s.trust.ReadSSHTrust(ctx, id)
	if err != nil {
		return node, trust, err
	}
	if !trust.Confirmed || trust.Endpoint != nodes.NodeEndpoint(node) || trust.TrustEndpoint != trust.Endpoint || trust.CredentialID != node.CredentialID {
		return node, trust, derrors.New(derrors.CodeConflict, "confirm the saved Node SSH key and test SSH before explicitly continuing DD")
	}
	if expected != nil && (node.ID != expected.NodeID || nodes.NodeEndpoint(node) != expected.Endpoint || node.CredentialID != expected.CredentialID) {
		return node, trust, derrors.New(derrors.CodeConflict, "saved DD target or credential changed")
	}
	return node, trust, nil
}

func (s *Service) checkNewStart(ctx context.Context, nodeID string) error {
	list, err := s.store.List(ctx, contracttask.TaskFilter{NodeID: nodeID, Kind: TaskKind})
	if err != nil {
		return err
	}
	for _, task := range list {
		if task.Status == contracttask.StatusQueued || task.Status == contracttask.StatusRunning {
			return derrors.New(derrors.CodeConflict, "read the existing DD Task before continuing")
		}
		if task.Status != contracttask.StatusFailed {
			continue
		}
		var value Result
		if json.Unmarshal(task.Payload, &value) != nil || value.RootTaskID == "" {
			return derrors.New(derrors.CodeConflict, "original DD state is unknown; read the original Task")
		}
		original, err := s.readRecord(value.RootTaskID)
		if err != nil {
			return derrors.New(derrors.CodeConflict, "original DD plan is unavailable")
		}
		if original.LatestTaskID != task.ID {
			continue
		}
		a := original.Result.Attempts
		if value.Outcome == "unknown" || original.Result.Outcome == "unknown" || a.Freeze.Attempted || a.Prepare.Attempted || a.Reboot.Attempted || a.Bootstrap.Attempted || a.Restore.Attempted {
			return derrors.New(derrors.CodeConflict, "explicitly continue the original DD Task; do not start another installation")
		}
	}
	return nil
}

func canForce(r *record) bool {
	a := r.Result.Attempts
	return a.Capture.Outcome == "failed" && !a.Freeze.Attempted && !a.Prepare.Attempted && !a.Reboot.Attempted && !a.Bootstrap.Attempted && !a.Restore.Attempted && r.FinalPath == ""
}

func bootstrapDownloadFailed(r *record) bool {
	return bootstrapAttemptDownloadFailed(r, r.Result.Attempts.Bootstrap, r.Bootstrap)
}

func (s *Service) canConfirmExistingCore(r *record, step Step, old *bootstrap.Result) bool {
	a := r.Result.Attempts
	previous := r.LatestTaskID
	if r.ManagementConfirmation != nil {
		previous = r.ManagementConfirmation.PreviousTaskID
	}
	system := r.Result.FinalSystem
	if !step.Attempted || step.Completed || step.Outcome != "unknown" || step.ID != previous || old == nil || r.Management == nil || r.Result.WithoutBackup || r.FinalPath == "" || system == nil || system.InstallationID != r.InstallationID || system.NodeID != r.Result.NodeID || a.Bootstrap.ID != r.RootTaskID || !a.Capture.Completed || !a.Freeze.Completed || !a.Prepare.Completed || !a.Reboot.Completed || a.Restore.Attempted || r.PreparationAttempted || r.ImportAttempted || r.Restore != nil || !bootstrap.CanConfirmExistingCore(r.Management.Bootstrap, r.RootTaskID, *old) {
		return false
	}
	path, err := s.recordPath(r.RootTaskID)
	if err != nil {
		return false
	}
	directory := filepath.Join(filepath.Dir(path), "bootstrap-"+step.ID)
	stdout, outErr := os.ReadFile(filepath.Join(directory, "stdout"))
	stderr, errErr := os.ReadFile(filepath.Join(directory, "stderr"))
	raw, readErr := os.ReadFile(filepath.Join(directory, "result.json"))
	var metadata struct {
		RootID      string `json:"root_task_id"`
		TaskID      string `json:"task_id"`
		NodeID      string `json:"node_id"`
		PlanID      string `json:"plan_id"`
		ExitCode    *int   `json:"exit_code"`
		StdoutSHA   string `json:"stdout_sha256"`
		StderrSHA   string `json:"stderr_sha256"`
		StdoutBytes int    `json:"stdout_bytes"`
		StderrBytes int    `json:"stderr_bytes"`
	}
	var receipt bootstrap.Receipt
	return outErr == nil && errErr == nil && readErr == nil && json.Unmarshal(raw, &metadata) == nil && json.Unmarshal(stdout, &receipt) == nil && reflect.DeepEqual(&receipt, old.Receipt) && metadata.RootID == r.RootTaskID && metadata.TaskID == step.ID && metadata.NodeID == r.Result.NodeID && metadata.PlanID == r.Management.Bootstrap.ID && metadata.ExitCode != nil && *metadata.ExitCode != 0 && metadata.StdoutSHA == fmt.Sprintf("%x", sha256.Sum256(stdout)) && metadata.StderrSHA == fmt.Sprintf("%x", sha256.Sum256(stderr)) && metadata.StdoutBytes == len(stdout) && metadata.StderrBytes == len(stderr)
}

func bootstrapAttemptDownloadFailed(r *record, step Step, result *bootstrap.Result) bool {
	if !step.Attempted || step.Completed || step.Outcome != "failed" || step.ID == "" || r.Result.Attempts.Bootstrap.ID != r.RootTaskID || r.InstallationID == "" || r.Management == nil || r.FinalPath == "" || r.Result.WithoutBackup || result == nil || result.Receipt == nil {
		return false
	}
	steps, system := r.Result.Attempts, r.Result.FinalSystem
	if !steps.Capture.Completed || !steps.Freeze.Completed || !steps.Prepare.Completed || !steps.Reboot.Completed || system == nil || system.InstallationID != r.InstallationID || system.NodeID != r.Result.NodeID {
		return false
	}
	plan, receipt := r.Management.Bootstrap, result.Receipt
	if plan.NodeID != r.Result.NodeID || plan.ID != r.Initial.ID || result.NodeID != plan.NodeID || result.PlanID != plan.ID || result.NodeRelease != plan.Release.Tag || result.SourceCommit != plan.Release.Commit || result.MetadataCommit != plan.Release.MetadataCommit || result.ReleaseID != plan.Release.ID || (result.RetryRoot != "" && result.RetryRoot != r.RootTaskID) || result.Outcome != "failed" || result.Phase != "download" || result.ErrorCode != "download_failed" {
		return false
	}
	// The original download script emits only these three fields. Empty
	// Node/architecture fields are valid; association comes from the DD and
	// frozen Bootstrap result, not invented historical receipt data.
	return receipt.Outcome == "failed" && receipt.Phase == "download" && receipt.ErrorCode == "download_failed" &&
		(receipt.NodeID == "" || receipt.NodeID == plan.NodeID) &&
		(receipt.Arch == "" || receipt.Arch == r.Management.Manifest.Architecture) &&
		(receipt.NodeRelease == "" || receipt.NodeRelease == plan.Release.Tag) &&
		(receipt.CoreType == "" || receipt.CoreType == plan.Options.Core.Type) &&
		(receipt.CoreVersion == "" || receipt.CoreVersion == plan.Options.Core.Version) &&
		len(receipt.CompletedActions) == 0 && receipt.CoreBootID == "" && receipt.Health == nil &&
		receipt.HealthRequestID == "" && receipt.SnapshotRequestID == "" && len(receipt.Snapshot) == 0
}

// ResumeDDTask creates a new original nine-field Task only after a new explicit
// confirmation and current target/trust/source/member checks. Persisted facts
// can rule out replay, but cannot re-create a pending handler admission.
func (s *Service) ResumeDDTask(ctx context.Context, taskID string, options ResumeOptions) (contracttask.Task, error) {
	if !options.Confirm {
		return contracttask.Task{}, invalidInput()
	}
	task, err := s.store.Get(ctx, taskID)
	if err != nil {
		return task, err
	}
	var previous Result
	if task.Kind != TaskKind || task.NodeID == nil || task.Status != contracttask.StatusFailed || json.Unmarshal(task.Payload, &previous) != nil {
		return contracttask.Task{}, derrors.New(derrors.CodeConflict, "only the original failed DD Task can be explicitly continued")
	}
	r, err := s.readRecord(previous.RootTaskID)
	if err != nil || r.LatestTaskID != taskID || r.Result.NodeID != *task.NodeID || r.InstallationID != previous.InstallationID {
		return contracttask.Task{}, derrors.New(derrors.CodeConflict, "original DD association or private plan is unavailable")
	}
	if r.Result.Attempts.Restore.Completed {
		expected := r.Result
		if previous.ErrorCode == "dd.process_interrupted" {
			// Startup changes only this public classification, never the
			// private execution facts. Match its exact projection before
			// the same full fresh admission below; this grants no replay.
			expected.Outcome, expected.ErrorCode, expected.Continuation = "unknown", "dd.process_interrupted", "explicit_confirmation_required"
		}
		if !reflect.DeepEqual(previous, expected) || !reflect.DeepEqual(previous.Restore, publicRestore(r.Restore)) {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "completed DD restore and latest public result differ")
		}
	}
	if options.ContinueWithoutBackup && !canForce(r) {
		return contracttask.Task{}, derrors.New(derrors.CodeConflict, "only confirmed capture failure before destructive steps permits continuing without backup")
	}
	if canForce(r) && !options.ContinueWithoutBackup {
		return contracttask.Task{}, derrors.New(derrors.CodeConflict, "capture failed; explicitly confirm loss of all Node state to continue without backup")
	}
	if _, busy := s.active.LoadOrStore(r.Result.NodeID, true); busy {
		return contracttask.Task{}, derrors.New(derrors.CodeConflict, "this Node already has an admitted DD task")
	}
	accepted := false
	defer func() {
		if !accepted {
			s.active.Delete(r.Result.NodeID)
		}
	}()
	node, trust, err := s.currentNode(ctx, r.Result.NodeID, &r.Result.Target)
	if err != nil {
		return contracttask.Task{}, err
	}
	fresh, err := bootstrap.BuildReinstallPlan(ctx, node.ID, r.Result.Options.Bootstrap, s.recordedResolver(r))
	if err != nil || fresh.ID != r.Initial.ID || (!r.Result.Attempts.Prepare.Attempted && r.Result.Installer.BundleSHA256 != installerReference().BundleSHA256) {
		return contracttask.Task{}, derrors.New(derrors.CodeConflict, "original DD source or installer binding changed")
	}
	if r.Management != nil {
		path := r.EarlyPath
		if r.FinalPath != "" {
			path = r.FinalPath
		}
		plan, err := BuildManagementPlan(ctx, node.ID, r.Result.Options.Bootstrap, path, s.directory, s.recordedResolver(r))
		if err != nil || plan.PackageSHA256 != r.Management.PackageSHA256 || plan.Bootstrap.ID != r.Management.Bootstrap.ID {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "original DD package or management binding changed")
		}
		if err := s.recovery.ValidatePackageMembers(ctx, node.ID, plan.Manifest); err != nil {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "current DD package members or service bindings differ")
		}
		if r.Result.Attempts.Bootstrap.Attempted && !r.Result.Attempts.Bootstrap.Completed && (!reflect.DeepEqual(fresh, r.Initial) || !reflect.DeepEqual(plan, *r.Management)) {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "original DD Bootstrap source differs from the freshly validated complete plan")
		}
	}
	bootstrapContinuation, confirmExisting := false, false
	if r.ManagementConfirmation != nil {
		current := *r.ManagementConfirmation
		current.Result = publicBootstrap(current.Result)
		if !reflect.DeepEqual(previous.ManagementConfirmation, &current) || !current.Attempt.Completed || current.Result == nil || current.Result.Outcome != "managed" {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "management confirmation or Agent tail is unknown; read its original Task")
		}
	}
	if r.ManagementConfirmation == nil && r.Result.Attempts.Bootstrap.Attempted && !r.Result.Attempts.Bootstrap.Completed {
		if r.BootstrapContinuation != nil {
			current := *r.BootstrapContinuation
			current.Result = publicBootstrap(current.Result)
			if !current.Attempt.Completed || current.Result == nil || current.Result.Outcome != "managed" {
				if current.Attempt.ID != task.ID || current.PreviousTaskID != previous.PreviousTaskID || !reflect.DeepEqual(previous.BootstrapContinuation, &current) {
					return contracttask.Task{}, derrors.New(derrors.CodeConflict, "the latest Bootstrap attempt and private result differ")
				}
				unattempted := !current.Attempt.Attempted && !current.Attempt.Completed && current.Attempt.Outcome == "" && current.Attempt.StartedAt == nil && current.Attempt.CompletedAt == nil && current.Result == nil && bootstrapDownloadFailed(r)
				if unattempted {
					// Saved Run evidence contradicts an unattempted operation.
					path, pathErr := s.recordPath(r.RootTaskID)
					_, runErr := os.Stat(filepath.Join(filepath.Dir(path), "bootstrap-"+current.Attempt.ID))
					unattempted = pathErr == nil && os.IsNotExist(runErr)
				}
				confirmExisting = s.canConfirmExistingCore(r, current.Attempt, r.BootstrapContinuation.Result)
				if !unattempted && !bootstrapAttemptDownloadFailed(r, current.Attempt, r.BootstrapContinuation.Result) && !confirmExisting {
					return contracttask.Task{}, derrors.New(derrors.CodeConflict, "only a matching unattempted Bootstrap or pre-CLI failed download permits a new Bootstrap admission")
				}
				bootstrapContinuation = !confirmExisting
			}
		} else {
			confirmExisting = s.canConfirmExistingCore(r, r.Result.Attempts.Bootstrap, r.Bootstrap)
			if !bootstrapDownloadFailed(r) && !confirmExisting {
				return contracttask.Task{}, derrors.New(derrors.CodeConflict, "only a matching original pre-CLI failed download permits a new Bootstrap admission")
			}
			bootstrapContinuation = !confirmExisting
		}
		if bootstrapContinuation || confirmExisting {
			owner, ownerErr := s.store.Get(ctx, r.Result.Attempts.Bootstrap.ID)
			var original Result
			if !reflect.DeepEqual(previous.Bootstrap, publicBootstrap(r.Bootstrap)) || !reflect.DeepEqual(previous.Attempts.Bootstrap, r.Result.Attempts.Bootstrap) || previous.NodeID != node.ID || previous.Management.PlanID != fresh.ID || ownerErr != nil || owner.Kind != TaskKind || owner.NodeID == nil || *owner.NodeID != node.ID || json.Unmarshal(owner.Payload, &original) != nil || original.RootTaskID != r.RootTaskID || original.NodeID != node.ID || original.InstallationID != r.InstallationID || original.Management.PlanID != fresh.ID {
				return contracttask.Task{}, derrors.New(derrors.CodeConflict, "only a matching original pre-CLI failed download permits a new Bootstrap admission")
			}
		}
	}
	if err := s.transport.CloseConnection(node.ID); err != nil {
		return contracttask.Task{}, err
	}
	// This is a fresh authenticated read, after any independent Nodes CAS/test;
	// it does not confirm a candidate key or invoke an installer.
	if _, err := s.readTarget(ctx, node, r.Result.Target.Disk); err != nil {
		return contracttask.Task{}, err
	}
	r.Trust = trust
	if bootstrapContinuation {
		r.BootstrapContinuation = &BootstrapContinuation{PreviousTaskID: task.ID}
	}
	if confirmExisting {
		r.ManagementConfirmation = &BootstrapContinuation{PreviousTaskID: task.ID}
	}
	r.Result.WithoutBackup = r.Result.WithoutBackup || options.ContinueWithoutBackup
	r.Result.PreviousTaskID, r.Result.Outcome, r.Result.ErrorCode = task.ID, "queued", ""
	next, err := s.enqueue(ctx, r, true)
	accepted = err == nil
	return next, err
}

func (s *Service) interruptedTask(ctx context.Context, task contracttask.Task) error {
	var value Result
	if err := json.Unmarshal(task.Payload, &value); err != nil {
		return err
	}
	value.Outcome, value.ErrorCode, value.Continuation = "unknown", "dd.process_interrupted", "explicit_confirmation_required"
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	persist, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.store.UpdatePayload(persist, task.ID, payload, task.Phase, task.Progress)
}

func (s *Service) RecoverInterrupted(ctx context.Context) error {
	list, err := s.store.List(ctx, contracttask.TaskFilter{Kind: TaskKind})
	if err != nil {
		return err
	}
	for _, task := range list {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		// Classification is local-only; no original request is put back on the
		// Dispatcher and no private fact file is converted into permission.
		if err := s.interruptedTask(ctx, task); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, task.Phase, task.Progress); err != nil {
			return err
		}
	}
	return nil
}
