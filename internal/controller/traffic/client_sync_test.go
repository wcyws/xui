package traffic_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	sc "github.com/wcyws/xui/internal/controller/store/clients"
	"github.com/wcyws/xui/internal/controller/store/core"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	d "github.com/wcyws/xui/internal/controller/traffic"
)

type syncRunnerFunc func(context.Context, string, string, []byte) (sshtransport.CommandResult, error)

func (f syncRunnerFunc) Run(c context.Context, n, s string, b []byte) (sshtransport.CommandResult, error) {
	return f(c, n, s, b)
}
func prepareRecordedSync(t *testing.T) (*sql.DB, *st.Repository, *d.ClientEligibilityService, *d.ClientNodeReader) {
	t.Helper()
	ctx := context.Background()
	db := openClientEligibilityDB(t)
	seedClientNodeTestClient(t, db, "client-main")
	seedClientNodeTestNode(t, db, "node-a")
	cr := sc.NewRepository(db, core.NewTransactor(db))
	if _, err := cr.UpsertBinding(ctx, clients.NodeClientBinding{ClientID: "client-main", NodeID: "node-a", Enabled: false, InboundIDs: []string{}}); err != nil {
		t.Fatal(err)
	}
	r := st.NewRepository(db)
	if _, err := r.PutClientPolicy(ctx, d.GlobalClientPolicy{ClientID: "client-main", QuotaBytes: 17, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	ledger := st.NewContributionRepository(db)
	return db, r, d.NewClientEligibilityService(r, ledger), d.NewClientNodeReader(cr, ledger)
}

// Two independent synchronizers and SQLite connections; the remote boundary is
// held only to control completion order. This does not prove Node execution.
func TestRecordedClientSyncIndependentInstancesOrder(t *testing.T) {
	for _, unknown := range []bool{false, true} {
		t.Run(map[bool]string{false: "B-complete", true: "B-unknown"}[unknown], func(t *testing.T) {
			db, r, e, n := prepareRecordedSync(t)
			ctx := context.Background()
			var seq int
			var label, path string
			if err := db.QueryRow("PRAGMA database_list").Scan(&seq, &label, &path); err != nil {
				t.Fatal(err)
			}
			db2, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
			if err != nil {
				t.Fatal(err)
			}
			defer db2.Close()
			r2 := st.NewRepository(db2)
			ledger2 := st.NewContributionRepository(db2)
			e2 := d.NewClientEligibilityService(r2, ledger2)
			n2 := d.NewClientNodeReader(sc.NewRepository(db2, core.NewTransactor(db2)), ledger2)
			entered, release := make(chan struct{}), make(chan struct{})
			done := make(chan d.ClientEligibilitySyncResult, 1)
			a := d.NewRecordedEligibilitySynchronizer(e, n, syncRunnerFunc(func(c context.Context, id, cmd string, in []byte) (sshtransport.CommandResult, error) {
				close(entered)
				<-release
				return (&eligibilityRemote{}).Run(c, id, cmd, in)
			}), r)
			go func() {
				out, err := a.SyncClientEligibility(ctx, "client-main")
				if err != nil {
					t.Error(err)
				}
				done <- out
			}()
			<-entered
			first, err := r2.GetClientSyncAttempt(ctx, "client-main")
			if err != nil || first == nil || first.Sync != nil {
				t.Fatal(first, err)
			}
			if _, err := r2.PutClientPolicy(ctx, d.GlobalClientPolicy{ClientID: "client-main", QuotaBytes: 17, Enabled: false}); err != nil {
				t.Fatal(err)
			}
			if unknown {
				if _, err = db2.Exec(`CREATE TRIGGER reject_sync_finish BEFORE UPDATE OF attempt ON client_sync_state WHEN NEW.attempt_id=OLD.attempt_id BEGIN SELECT RAISE(ABORT,'finish-original-cause');END`); err != nil {
					t.Fatal(err)
				}
			}
			b := d.NewRecordedEligibilitySynchronizer(e2, n2, &eligibilityRemote{}, r2)
			bOut, err := b.SyncClientEligibility(ctx, "client-main")
			if err != nil {
				t.Fatal(err)
			}
			before, err := r2.GetClientSyncAttempt(ctx, "client-main")
			if err != nil || before.AttemptID == first.AttemptID || before.Eligibility.Eligible || !reflect.DeepEqual(before.TargetNodeIDs, []string{"node-a"}) {
				t.Fatal(before, err)
			}
			if unknown != (before.Sync == nil) {
				t.Fatal("B unknown/complete", before)
			}
			close(release)
			old := <-done
			if old.PolicyID == bOut.PolicyID {
				t.Fatal("old caller lost original input")
			}
			after, err := r2.GetClientSyncAttempt(ctx, "client-main")
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatal("late A replaced B", after, err)
			}
		})
	}
}
func TestRecordedClientSyncStorageFailureKeepsOriginalCause(t *testing.T) {
	db, r, e, n := prepareRecordedSync(t)
	ctx := context.Background()
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(old)
	original := errors.New("original transport cause")
	runner := syncRunnerFunc(func(context.Context, string, string, []byte) (sshtransport.CommandResult, error) {
		return sshtransport.CommandResult{ExitCode: 1}, original
	})
	s := d.NewRecordedEligibilitySynchronizer(e, n, runner, r)
	if _, err := s.SyncClientEligibility(ctx, "client-main"); !errors.Is(err, original) {
		t.Fatal(err)
	}
	before, err := r.GetClientSyncAttempt(ctx, "client-main")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`CREATE TRIGGER reject_sync_begin BEFORE INSERT ON client_sync_state BEGIN SELECT RAISE(ABORT,'begin-original-cause');END`); err != nil {
		t.Fatal(err)
	}
	out, err := s.SyncClientEligibility(ctx, "client-main")
	if !errors.Is(err, original) || out.FailurePhase != "synchronize" || len(out.Nodes) != 1 {
		t.Fatal(out, err)
	}
	after, err := r.GetClientSyncAttempt(ctx, "client-main")
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal(after, err)
	}
	if !strings.Contains(logs.String(), "begin-original-cause") || !strings.Contains(logs.String(), "traffic.client_sync_begin_failed") {
		t.Fatal(logs.String())
	}
	db.Exec(`DROP TRIGGER reject_sync_begin`)
	// Real final SQL failure leaves the new registration unknown; business error
	// remains the original transport cause rather than the recording failure.
	db.Exec(`CREATE TRIGGER reject_sync_finish BEFORE UPDATE OF attempt ON client_sync_state WHEN NEW.attempt_id=OLD.attempt_id BEGIN SELECT RAISE(ABORT,'finish-original-cause');END`)
	out, err = s.SyncClientEligibility(ctx, "client-main")
	if !errors.Is(err, original) || out.FailurePhase != "synchronize" {
		t.Fatal(out, err)
	}
	after, err = r.GetClientSyncAttempt(ctx, "client-main")
	if err != nil || after.AttemptID == before.AttemptID || after.Sync != nil || after.SyncRecordedAt != nil || after.SyncError != nil {
		t.Fatal(after, err)
	}
	if !strings.Contains(logs.String(), "finish-original-cause") || !strings.Contains(logs.String(), "traffic.client_sync_finish_failed") {
		t.Fatal(logs.String())
	}
}
func TestRecordedClientSyncPreReadUnknownEmptyAndPureComparison(t *testing.T) {
	db, r, e, n := prepareRecordedSync(t)
	ctx := context.Background()
	s := d.NewRecordedEligibilitySynchronizer(e, n, &eligibilityRemote{}, r)
	reader := d.NewClientSyncReader(n, e, r)
	no, err := reader.GetClientSync(ctx, "client-main")
	if err != nil || no.LastAttempt != nil {
		t.Fatal(no, err)
	}
	expiry := time.Date(2028, 4, 11, 19, 23, 47, 123456781, time.UTC)
	r.PutClientPolicy(ctx, d.GlobalClientPolicy{ClientID: "client-main", QuotaBytes: 17, Enabled: true, ExpiresAt: &expiry})
	if _, err := s.SyncClientEligibility(ctx, "client-main"); err != nil {
		t.Fatal(err)
	}
	view, err := reader.GetClientSync(ctx, "client-main")
	if err != nil || view.EligibilityComparison != "same" || view.TargetsComparison != "same" {
		t.Fatal(view, err)
	}
	expiry = expiry.Add(time.Nanosecond)
	r.PutClientPolicy(ctx, d.GlobalClientPolicy{ClientID: "client-main", QuotaBytes: 18, Enabled: true, ExpiresAt: &expiry})
	db.Exec(`DELETE FROM node_client_bindings WHERE client_id='client-main'`)
	changes := clientEligibilityTotalChanges(t, db)
	view, err = reader.GetClientSync(ctx, "client-main")
	if err != nil || view.EligibilityComparison != "different" || view.TargetsComparison != "different" || len(view.LastAttempt.Sync.Nodes) != 1 || changes != clientEligibilityTotalChanges(t, db) {
		t.Fatal(view, err)
	}
	if _, err = s.SyncClientEligibility(ctx, "client-main"); err != nil {
		t.Fatal(err)
	}
	a, _ := r.GetClientSyncAttempt(ctx, "client-main")
	if a.TargetNodeIDs == nil || len(a.TargetNodeIDs) != 0 || a.Sync.Nodes == nil {
		t.Fatal(a)
	}
	// Binding pre-read fails after the original eligibility has been obtained.
	db.Exec(`ALTER TABLE node_client_bindings RENAME TO proof_bindings`)
	if _, err = s.SyncClientEligibility(ctx, "client-main"); err == nil {
		t.Fatal("expected binding SQL error")
	}
	a, err = r.GetClientSyncAttempt(ctx, "client-main")
	if err != nil || a.Eligibility == nil || a.TargetNodeIDs != nil || a.Sync.FailurePhase != "bindings" {
		t.Fatal(a, err)
	}
	db.Exec(`ALTER TABLE proof_bindings RENAME TO node_client_bindings`)
	db.Exec(`DELETE FROM client_quota_policies WHERE client_id='client-main'`)
	if _, err = s.SyncClientEligibility(ctx, "client-main"); err == nil {
		t.Fatal("expected missing policy")
	}
	a, err = r.GetClientSyncAttempt(ctx, "client-main")
	if err != nil || a.Eligibility != nil || a.TargetNodeIDs != nil || a.Sync.FailurePhase != "eligibility" {
		t.Fatal(a, err)
	}
	raw, _ := json.Marshal(a)
	var fields map[string]any
	json.Unmarshal(raw, &fields)
	if len(fields) != 7 {
		t.Fatal(fields)
	}

}
