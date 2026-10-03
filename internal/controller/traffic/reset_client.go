package traffic

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/tasks"
)

const ClientResetTaskKind = "client.traffic.reset"

type ClientCycleResetter interface {
	ResetClientCycle(context.Context, string) (bool, error)
}
type ClientResetTaskStore interface {
	List(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error)
	UpdatePayload(context.Context, string, json.RawMessage, string, int) error
	UpdateStatus(context.Context, string, contracttask.Status, string, int) (contracttask.Task, error)
}

// ClientResetResult describes this operation, never a current Node status.
type ClientResetResult struct {
	ClientID       string                       `json:"client_id"`
	Outcome        string                       `json:"outcome"`
	ResetCommitted *bool                        `json:"reset_committed"`
	UsagePresent   *bool                        `json:"usage_present"`
	Sync           *ClientEligibilitySyncResult `json:"sync"`
	ErrorCode      string                       `json:"error_code,omitempty"`
}

type ClientResetService struct {
	clients      PolicyClientReader
	cycles       ClientCycleResetter
	synchronizer PolicyClientSynchronizer
	creator      *tasks.TaskCreator
	store        ClientResetTaskStore
	dispatcher   *tasks.Dispatcher
	admission    sync.Map
}

func NewClientResetService(clients PolicyClientReader, cycles ClientCycleResetter, synchronizer PolicyClientSynchronizer, creator *tasks.TaskCreator, store ClientResetTaskStore, dispatcher *tasks.Dispatcher) *ClientResetService {
	return &ClientResetService{clients: clients, cycles: cycles, synchronizer: synchronizer, creator: creator, store: store, dispatcher: dispatcher}
}

func (s *ClientResetService) ResetClientTraffic(ctx context.Context, clientID string) (contracttask.Task, error) {
	if s == nil || s.clients == nil || s.cycles == nil || s.synchronizer == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "client reset runtime is unavailable")
	}
	if _, err := s.clients.Get(ctx, clientID); err != nil {
		return contracttask.Task{}, err
	}
	payload, err := json.Marshal(ClientResetResult{ClientID: clientID, Outcome: "queued"})
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		accepted, err := s.creator.CreateTask(ctx, ClientResetTaskKind, nil, payload)
		if err == nil {
			s.admission.Store(accepted.ID, clientID)
		}
		return accepted, err
	})
}

func (s *ClientResetService) HandleTask(ctx context.Context, task contracttask.Task) error {
	value, ok := s.admission.LoadAndDelete(task.ID)
	if !ok {
		var result ClientResetResult
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			return err
		}
		if result.ResetCommitted != nil && !*result.ResetCommitted {
			result.ResetCommitted = nil
		}
		result.Outcome, result.ErrorCode = "unknown", "traffic.reset_input_unavailable"
		return errors.Join(errors.New("client reset input unavailable"), s.persist(ctx, task.ID, result))
	}
	result := ClientResetResult{ClientID: value.(string), Outcome: "resetting"}
	fail := func(outcome, code string, cause error) error {
		result.Outcome, result.ErrorCode = outcome, code
		return errors.Join(cause, s.persist(ctx, task.ID, result))
	}
	notCommitted := false
	if err := ctx.Err(); err != nil {
		result.ResetCommitted = &notCommitted
		return fail("cancelled", "traffic.reset_cancelled", err)
	}
	if _, err := s.clients.Get(ctx, result.ClientID); err != nil {
		result.ResetCommitted = &notCommitted
		if ctx.Err() != nil {
			return fail("cancelled", "traffic.reset_cancelled", err)
		}
		return fail("reset_failed", "traffic.reset_client_unavailable", err)
	}
	if err := s.persist(ctx, task.ID, result); err != nil {
		return err
	}
	// Persistence deliberately survives cancellation; mutation deliberately does not.
	if err := ctx.Err(); err != nil {
		result.ResetCommitted = &notCommitted
		return fail("cancelled", "traffic.reset_cancelled", err)
	}
	present, err := s.cycles.ResetClientCycle(ctx, result.ClientID)
	if err != nil {
		return fail("reset_failed", "traffic.client_cycle_reset_failed", err)
	}
	committed := true
	result.ResetCommitted, result.UsagePresent = &committed, &present
	result.Outcome = "synchronizing"
	if err := s.persist(ctx, task.ID, result); err != nil {
		return err
	}
	synced, err := s.synchronizer.SyncClientEligibility(ctx, result.ClientID)
	result.Sync = &synced
	if err != nil {
		return fail("sync_failed", "traffic.reset_sync_failed", err)
	}
	result.Outcome = "completed"
	return s.persist(ctx, task.ID, result)
}

func (s *ClientResetService) persist(ctx context.Context, id string, result ClientResetResult) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.store.UpdatePayload(persistCtx, id, raw, result.Outcome, 0)
}

// RecoverInterrupted classifies previous tasks without admitting their payload
// as destructive input. Confirmed results survive; unconfirmed commits stay unknown.
func (s *ClientResetService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: ClientResetTaskKind})
	if err != nil {
		return err
	}
	for _, task := range previous {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		var result ClientResetResult
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			return err
		}
		if result.ResetCommitted == nil || !*result.ResetCommitted {
			result.ResetCommitted = nil
		}
		result.Outcome, result.ErrorCode = "unknown", "traffic.reset_process_interrupted"
		if err := s.persist(ctx, task.ID, result); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}
