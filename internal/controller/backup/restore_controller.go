package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/credentials"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	domaintasks "github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/controller/traffic"
)

const RestoreTaskKind = "controller.restore"

type RecoveryNodeResult struct {
	NodeID       string                            `json:"node_id"`
	Outcome      string                            `json:"outcome"`
	Contribution *traffic.ContributionIngestResult `json:"contribution"`
	ErrorCode    string                            `json:"error_code,omitempty"`
}

type Reconciliation struct {
	Nodes                       []RecoveryNodeResult                  `json:"nodes"`
	ContributionRoundFinishedAt *time.Time                            `json:"contribution_round_finished_at"`
	CycleCheckError             string                                `json:"cycle_check_error,omitempty"`
	Cycles                      []traffic.ClientCycleView             `json:"cycles"`
	Clients                     []traffic.ClientEligibilitySyncResult `json:"clients"`
}

// RestoreResult describes this request's facts. The Task remains the existing
// nine-field record; pending/running payloads never authorize another restore.
type RestoreResult struct {
	Outcome           string          `json:"outcome"`
	Source            RestorePreview  `json:"source"`
	DatabaseInstalled *bool           `json:"database_installed"`
	OriginalRestored  *bool           `json:"original_restored"`
	RetainedCopy      string          `json:"retained_copy,omitempty"`
	Reconciliation    *Reconciliation `json:"reconciliation"`
	ErrorCode         string          `json:"error_code,omitempty"`
}

// RestoreRequest exists only for a newly accepted request in this process.
// The root receives it after the accepting HTTP response has settled.
type RestoreRequest struct {
	TaskID        string
	CandidatePath string
	Preview       RestorePreview
	stage         *stagedPackage
}

func (r *RestoreRequest) Cleanup() error { return r.stage.cleanup() }

type RecoveryService struct {
	packages *PackageService
	codec    credentials.SecretCodec
	schema   storecore.ControllerSchema
	store    *storetasks.Repository
	creator  *domaintasks.TaskCreator
	requests chan *RestoreRequest
	mu       sync.Mutex
	pending  *RestoreRequest
}

func NewRecoveryService(packages *PackageService, codec credentials.SecretCodec, schema storecore.ControllerSchema) *RecoveryService {
	store := storetasks.NewRepository(packages.db, storecore.NewTransactor(packages.db))
	return &RecoveryService{packages: packages, codec: codec, schema: schema, store: store, creator: domaintasks.NewTaskCreator(store), requests: make(chan *RestoreRequest, 1)}
}

func (s *RecoveryService) Requests() <-chan *RestoreRequest { return s.requests }

func (s *RecoveryService) BackupController(ctx context.Context) (Artifact, error) {
	return s.packages.BackupController(ctx)
}

func (s *RecoveryService) PreviewRestore(ctx context.Context, input io.Reader) (RestorePreview, error) {
	stage, err := s.stage(ctx, input)
	if err != nil {
		return RestorePreview{}, err
	}
	return stage.preview, stage.cleanup()
}

func (s *RecoveryService) stage(ctx context.Context, input io.Reader) (*stagedPackage, error) {
	stage, err := stageControllerPackage(ctx, input, s.packages.directory, s.packages.config, s.schema, s.codec)
	if err != nil {
		return nil, derrors.New(derrors.CodeInvalid, "Controller package preflight failed; supported schema and the original key are required").WithWrap(err)
	}
	return stage, nil
}

// RestoreController rechecks the original uploaded bytes and creates exactly
// one queued Task. It does not run inside Dispatcher: the DB-owning root must
// collect that Dispatcher before replacing the DB. Release is called by the
// HTTP adapter after its 202 write, including a disconnected response.
func (s *RecoveryService) RestoreController(ctx context.Context, input io.Reader) (contracttask.Task, func(), error) {
	stage, err := s.stage(ctx, input)
	if err != nil {
		return contracttask.Task{}, nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending != nil {
		return contracttask.Task{}, nil, errors.Join(derrors.New(derrors.CodeConflict, "Controller restore is already accepted"), stage.cleanup())
	}
	payload, err := json.Marshal(RestoreResult{Outcome: "queued", Source: stage.preview})
	if err != nil {
		return contracttask.Task{}, nil, errors.Join(err, stage.cleanup())
	}
	task, err := s.creator.CreateTask(ctx, RestoreTaskKind, nil, payload)
	if err != nil {
		return contracttask.Task{}, nil, errors.Join(err, stage.cleanup())
	}
	request := &RestoreRequest{TaskID: task.ID, CandidatePath: stage.database, Preview: stage.preview, stage: stage}
	s.pending = request
	var once sync.Once
	return task, func() { once.Do(func() { s.requests <- request }) }, nil
}

// DiscardPending is used only after this generation's HTTP handlers ended
// without root takeover (for example SIGTERM during acceptance).
func (s *RecoveryService) DiscardPending() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending == nil {
		return nil
	}
	return s.pending.Cleanup()
}

// PrepareSwitch runs after the old generation has ended, while its caller DB
// is still open. It keeps the original online backup and carries just the
// current Task receipt into staging before the root closes the old pool.
func (s *RecoveryService) PrepareSwitch(ctx context.Context, request *RestoreRequest) (snapshot Artifact, retainedDir string, err error) {
	if _, err = s.store.UpdateStatus(ctx, request.TaskID, contracttask.StatusRunning, "restoring", 0); err != nil {
		return
	}
	retainedDir, err = os.MkdirTemp(s.packages.directory, "controller-recovery-"+request.TaskID+"-")
	if err != nil {
		return
	}
	snapshot, err = NewController(s.packages.db, retainedDir, storecore.BackupControllerDB).BackupController(ctx)
	if err != nil {
		return
	}
	receipt, readErr := s.store.Get(ctx, request.TaskID)
	if readErr != nil {
		err = readErr
		return
	}
	stagedDB, openErr := sql.Open("sqlite", request.CandidatePath)
	if openErr != nil {
		err = openErr
		return
	}
	stagedStore := storetasks.NewRepository(stagedDB, storecore.NewTransactor(stagedDB))
	err = errors.Join(stagedStore.CarryControllerRestore(ctx, receipt), stagedDB.Close())
	return
}

func RecordRestoreResult(ctx context.Context, db *sql.DB, id string, outcome RestoreResult, terminal bool) error {
	store := storetasks.NewRepository(db, storecore.NewTransactor(db))
	payload, err := json.Marshal(outcome)
	if err != nil {
		return err
	}
	if err := store.UpdatePayload(ctx, id, payload, outcome.Outcome, 0); err != nil {
		return err
	}
	status := contracttask.StatusRunning
	if terminal {
		status = contracttask.StatusFailed
		if outcome.Outcome == "complete" {
			status = contracttask.StatusSuccess
		}
	}
	_, err = store.UpdateStatus(ctx, id, status, outcome.Outcome, 0)
	return err
}

// RecoverInterrupted only classifies old receipts. It never opens an old
// candidate or rebuilds admission from a persisted payload.
func (s *RecoveryService) RecoverInterrupted(ctx context.Context) error {
	for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning} {
		list, err := s.store.List(ctx, contracttask.TaskFilter{Kind: RestoreTaskKind, Status: status})
		if err != nil {
			return err
		}
		for _, task := range list {
			var value RestoreResult
			if err := json.Unmarshal(task.Payload, &value); err != nil {
				return err
			}
			value.Outcome = "unknown"
			value.ErrorCode = "controller.restore_process_interrupted"
			if err := RecordRestoreResult(ctx, s.packages.db, task.ID, value, true); err != nil {
				return err
			}
		}
	}
	return nil
}

// RetainedCopy is relative to the target DB directory, so the UI can locate
// recovery material without importing any source machine's paths.
func RetainedCopy(databasePath, snapshotPath string) string {
	path, err := filepath.Rel(filepath.Dir(databasePath), snapshotPath)
	if err != nil {
		return snapshotPath
	}
	return path
}
