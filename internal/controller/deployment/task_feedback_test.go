//go:build linux

package deployment

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/controller/tasks"
	taskmigrations "github.com/wcyws/xui/migrations/controller/tasks"
	_ "modernc.org/sqlite"
)

type feedbackReceiptTransport struct {
	receipt []byte
	apply   int
}

func (r *feedbackReceiptTransport) Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error) {
	return sshtransport.CommandResult{}, nil
}
func (r *feedbackReceiptTransport) Upload(context.Context, string, string, string) (sshtransport.TransferResult, error) {
	return sshtransport.TransferResult{Bytes: 50}, nil
}
func (r *feedbackReceiptTransport) RunStream(context.Context, string, string, sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	r.apply++
	return sshtransport.CommandResult{Stdout: r.receipt}, nil
}

type feedbackAppliedWriter struct{ db *sql.DB }

func (w feedbackAppliedWriter) SetAppliedRevision(ctx context.Context, nodeID, revisionID string) error {
	_, err := w.db.ExecContext(ctx, `UPDATE feedback_applied SET revision_id=? WHERE node_id=?`, revisionID, nodeID)
	return err
}

// Real SQLite feedback failures at both runner/Push entry and after Finalize
// must not skip the original handler, applied write or safe result persistence.
// The matched receipt is a narrow unit fixture; the normal production material
// separately proves real SSH/SFTP/CLI/UDS/Agent/Core success/failure.
func TestFeedbackFailureKeepsFinalizeResultAndTerminalOrder(t *testing.T) {
	for _, failingMessage := range []string{"Task running.", "Push entering apply.", "Push result persisted: applied."} {
		t.Run(failingMessage, func(t *testing.T) {
			ctx := context.Background()
			db, err := sql.Open("sqlite", t.TempDir()+"/controller.db")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := storecore.NewMigrator(db, taskmigrations.Definitions()).Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`CREATE TABLE feedback_applied (node_id TEXT PRIMARY KEY, revision_id TEXT); INSERT INTO feedback_applied VALUES('node-a','old');`); err != nil {
				t.Fatal(err)
			}
			repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
			if _, err := repo.Create(ctx, contracttask.Task{ID: "task-a", Kind: PushTaskKind, NodeID: ptrFeedbackNode("node-a"), Payload: json.RawMessage(`{"revision_id":"revision-a"}`), Status: contracttask.StatusQueued}); err != nil {
				t.Fatal(err)
			}
			trigger := `CREATE TRIGGER feedback_fail AFTER INSERT ON task_logs WHEN NEW.message='` + failingMessage + `' BEGIN SELECT RAISE(ABORT,'actual feedback insert failed'); END;`
			if _, err := db.Exec(trigger); err != nil {
				t.Fatal(err)
			}
			plan := DeploymentPlan{Manifest: bundle.Manifest{NodeID: "node-a", RevisionID: "revision-a", CoreType: "xray", CoreVersion: "26.7.28"}, APIAddress: "127.0.0.1:19085"}
			receipt := feedbackMatchedReceipt(plan)
			if !successfulReceipt(plan, receipt) {
				t.Fatal("invalid unit receipt")
			}
			raw, _ := json.Marshal(map[string]any{"type": "response", "request_id": receipt.RequestID, "ok": true, "data": receipt.Data})
			transport := &feedbackReceiptTransport{receipt: raw}
			service := &Service{transport: transport, applied: feedbackAppliedWriter{db}, store: repo, feedback: tasks.NewFeedback(repo)}
			service.pending.Store("task-a", plan)
			registry := tasks.NewHandlerRegistry()
			if err := registry.RegisterHandler(PushTaskKind, service.HandleTask); err != nil {
				t.Fatal(err)
			}
			_, runErr := tasks.NewTaskRunner(repo, registry).RunTask(ctx, "task-a")
			if runErr == nil || !strings.Contains(runErr.Error(), "actual feedback insert failed") {
				t.Fatalf("feedback cause not observable: %v", runErr)
			}
			var revision string
			if err := db.QueryRow(`SELECT revision_id FROM feedback_applied WHERE node_id='node-a'`).Scan(&revision); err != nil || revision != "revision-a" || transport.apply != 1 {
				t.Fatal("feedback skipped Apply/Finalize", revision, transport.apply, err)
			}
			task, err := repo.Get(ctx, "task-a")
			var result PushResult
			if err != nil || json.Unmarshal(task.Payload, &result) != nil || task.Status != contracttask.StatusFailed || task.Progress != 100 || task.Phase != "applied" || result.Outcome != "applied" {
				t.Fatalf("already applied result lost or pretended rollback: %#v %v", task, err)
			}
			logs, err := repo.ListLogs(ctx, "task-a", 0)
			if err != nil || len(logs) == 0 {
				t.Fatal(err)
			}
			for i, log := range logs {
				if log.Sequence != int64(i+1) || log.Message == failingMessage || log.CreatedAt.After(task.UpdatedAt) || log.Stream != contracttask.StreamSystem {
					t.Fatalf("terminal order/rollback: %#v", log)
				}
			}
			last := logs[len(logs)-1].Message
			if failingMessage == "Task running." && last != "Task handler completed." || failingMessage != "Task running." && last != "Task handler returned an error." {
				t.Fatal("runner completion fact mismatched", last)
			}
		})
	}
}

func ptrFeedbackNode(value string) *string { return &value }

func feedbackMatchedReceipt(plan DeploymentPlan) ApplyReceipt {
	m := plan.Manifest
	details := []map[string]string{
		{}, {"started": "true", "exit_code": "0"}, {"config_replaced": "true", "rebuilt_pid": "1"},
		{"complete": "true", "core_boot_id": "1:2"}, {"applied": "true"}, {"recorded": "true", "running_revision_id": m.RevisionID, "runtime_state": "applied"},
	}
	for _, detail := range details[1:3] {
		detail["core_version"] = m.CoreVersion
		detail["binary_path"] = "/unit/xray"
		detail["binary_sha256"] = "64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d"
	}
	names := []bundle.StageName{bundle.StageValidate, bundle.StageCheckConfig, bundle.StageApplyConfig, bundle.StageReconcileLimits, bundle.StageApplyPolicy, bundle.StageRecord}
	var stages []bundle.StageResult
	for i, name := range names {
		details[i]["revision_id"] = m.RevisionID
		stages = append(stages, bundle.StageResult{Name: name, Status: bundle.StatusSucceeded, Detail: details[i]})
	}
	return ApplyReceipt{RequestID: fmt.Sprint("unit-receipt-", time.Now().UnixNano()), OK: true, Data: NodeApplyResponse{
		Apply:       bundle.ApplyResult{NodeID: m.NodeID, RevisionID: m.RevisionID, RunningRevisionID: m.RevisionID, CoreType: m.CoreType, RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded, Stages: stages},
		Enforcement: EnforcementReport{NodeID: m.NodeID, RevisionID: m.RevisionID, Core: CoreBinding{Binary: "/unit/xray", ConfigPath: "/unit/active.json"}, APIAddress: plan.APIAddress, CoreBootID: "1:2", CoreRebuilt: true, Complete: true},
	}}
}
