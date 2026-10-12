//go:build linux

package deployment

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/node/metrics"
)

type confirmationTransport struct {
	snapshot []byte
	loss     error
	reads    int
}

func (r *confirmationTransport) Run(_ context.Context, _ string, cmd string, _ []byte) (sshtransport.CommandResult, error) {
	if cmd == "xnode snapshot --json" {
		r.reads++
		return sshtransport.CommandResult{Stdout: r.snapshot}, nil
	}
	return sshtransport.CommandResult{}, nil
}
func (r *confirmationTransport) RunStream(context.Context, string, string, sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	return sshtransport.CommandResult{}, r.loss
}
func (r *confirmationTransport) Upload(context.Context, string, string, string) (sshtransport.TransferResult, error) {
	return sshtransport.TransferResult{}, nil
}

type confirmationWriter struct {
	err     error
	applied bool
}

func (w *confirmationWriter) SetAppliedRevision(context.Context, string, string) error {
	if w.err != nil {
		return w.err
	}
	w.applied = true
	return nil
}

type confirmationStore struct {
	err    error
	result PushResult
}

func (s *confirmationStore) SetPhase(context.Context, string, string, int) error { return nil }

func (s *confirmationStore) AppendLog(context.Context, contracttask.TaskLog) (int64, error) {
	return 1, nil
}

func (s *confirmationStore) List(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error) {
	return nil, nil
}
func (s *confirmationStore) UpdateStatus(context.Context, string, contracttask.Status, string, int) (contracttask.Task, error) {
	return contracttask.Task{}, nil
}
func (s *confirmationStore) UpdatePayload(_ context.Context, _ string, raw json.RawMessage, _ string, _ int) error {
	_ = json.Unmarshal(raw, &s.result)
	return s.err
}

func TestRuntimeConfirmationKeepsFinalizeAndPayloadCauses(t *testing.T) {
	loss := errors.New("lost original channel")
	dbErr := errors.New("SQLite write failed")
	plan := DeploymentPlan{Manifest: bundle.Manifest{NodeID: "node", RevisionID: "revision", CoreType: "xray", CoreVersion: "26.7.28"}}
	confirmation := metrics.RuntimeConfirmation{NodeID: "node", RevisionID: "revision", CoreType: "xray", CoreVersion: "26.7.28", CoreBootID: "1:2", ObservedAt: time.Now().UTC(), Confirmed: true,
		Limits: &metrics.RuntimeLimits{NodeUsageMode: "sum_in_out", NodeQuotaBytes: 100, NodeCycleUsage: 8, ClientEligibilities: []metrics.RuntimeEligibility{}, Decisions: []metrics.RuntimeDecision{{Scope: metrics.RuntimeScope{Type: "node", ID: "node"}, Allowed: true}}}}
	section := func(value any, cause any) any {
		return map[string]any{"value": value, "duration_ns": 1, "error": cause}
	}
	data := map[string]any{"schema_version": "snapshot.xui/v1", "system": section(map[string]any{}, "old system unavailable"), "xray": section(map[string]any{}, nil), "running_config": section(nil, "old running unavailable"), "traffic": section(map[string]any{}, nil), "certificates": section(nil, nil), "runtime_confirmation": section(confirmation, nil)}
	raw, _ := json.Marshal(map[string]any{"type": "response", "request_id": "actual-cli-request", "ok": true, "data": data})
	for _, tc := range []string{"success", "finalize", "payload"} {
		t.Run(tc, func(t *testing.T) {
			transport := &confirmationTransport{snapshot: raw, loss: loss}
			writer := &confirmationWriter{}
			store := &confirmationStore{}
			if tc == "finalize" {
				writer.err = dbErr
			}
			if tc == "payload" {
				store.err = dbErr
			}
			service := &Service{transport: transport, applied: writer, store: store, feedback: tasks.NewFeedback(store)}
			service.pending.Store("task", plan)
			err := service.HandleTask(context.Background(), contracttask.Task{ID: "task"})
			if transport.reads != 1 {
				t.Fatal("not exactly one observation")
			}
			if tc == "success" {
				if err != nil || !writer.applied || store.result.Outcome != "applied" || store.result.Receipt != nil || store.result.ErrorCode != "deployment.receipt_unknown" {
					t.Fatal("success did not return nil with independent evidence", err)
				}
			} else {
				if !errors.Is(err, loss) || !errors.Is(err, dbErr) {
					t.Fatal("original cause lost", err)
				}
				if tc == "finalize" && (writer.applied || store.result.ErrorCode != "deployment.finalize_failed") {
					t.Fatal("finalize failure pretended applied")
				}
				if tc == "payload" && !writer.applied {
					t.Fatal("payload failure pretended rollback")
				}
			}
		})
	}
	// A different current revision must not certify this private Task plan.
	confirmation.RevisionID = "another"
	data["runtime_confirmation"] = section(confirmation, nil)
	raw, _ = json.Marshal(map[string]any{"type": "response", "request_id": "actual-cli-request", "ok": true, "data": data})
	transport := &confirmationTransport{snapshot: raw, loss: loss}
	writer := &confirmationWriter{}
	store := &confirmationStore{}
	service := &Service{transport: transport, applied: writer, store: store, feedback: tasks.NewFeedback(store)}
	service.pending.Store("task", plan)
	if err := service.HandleTask(context.Background(), contracttask.Task{ID: "task"}); !errors.Is(err, loss) || writer.applied || store.result.Outcome != "unknown" {
		t.Fatal("mismatched observation confirmed", err)
	}
}
