package app

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/httpapi"
	sc "github.com/wcyws/xui/internal/controller/store/clients"
	"github.com/wcyws/xui/internal/controller/store/core"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	d "github.com/wcyws/xui/internal/controller/traffic"
)

func TestClientSyncProductionComposition(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer c.connectionManager.Close()
	cr := sc.NewRepository(db, core.NewTransactor(db))
	if _, err = cr.Create(ctx, clients.GlobalClient{ID: "exact", Name: "exact", Email: "e", VLESSUUID: "v", HY2Auth: "h", XrayUserStatIdentity: "s"}); err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(c.Services)
	get := func(status int) string {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/clients/exact/traffic/sync?ignored=1", strings.NewReader("ignored invalid body")))
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	if body := get(200); !strings.Contains(body, `"last_attempt":null`) {
		t.Fatal(body)
	}
	// The normal setter synchronizes through its original F12 and records the
	// real empty target set in the same caller DB, without starting polling.
	yes := true
	quota := int64(37)
	saved, err := c.Services.TrafficPolicy.SetClientPolicy(ctx, "exact", d.ClientPolicyPatch{Enabled: &yes, QuotaBytes: &quota})
	if err != nil || !saved.Saved {
		t.Fatal(saved, err)
	}
	r := st.NewRepository(db)
	attempt, err := r.GetClientSyncAttempt(ctx, "exact")
	if err != nil || attempt == nil || attempt.Sync == nil || attempt.TargetNodeIDs == nil {
		t.Fatal(attempt, err)
	}
	var envelope struct {
		Data d.ClientSyncView `json:"data"`
	}
	json.Unmarshal([]byte(get(200)), &envelope)
	if envelope.Data.LastAttempt.AttemptID != attempt.AttemptID || envelope.Data.EligibilityComparison != "same" {
		t.Fatal(envelope)
	}
	before := attempt.AttemptedAt
	if _, err = db.Exec("PRAGMA query_only=ON"); err != nil {
		t.Fatal(err)
	}
	get(200)
	again, err := r.GetClientSyncAttempt(ctx, "exact")
	if err != nil || !again.AttemptedAt.Equal(before) {
		t.Fatal(again, err)
	}
	db.Exec("PRAGMA query_only=OFF")
	db.Exec(`UPDATE client_sync_state SET attempt='!'`)
	body := get(500)
	if strings.Contains(body, `"data"`) {
		t.Fatal(body)
	}
	raw, _ := json.Marshal(attempt)
	db.Exec(`UPDATE client_sync_state SET attempt=?`, string(raw))
	get(200)
	// Each generation's composition receives its caller DB. Constructors do
	// not replay the stored attempt or refresh its historical timestamps.
	newer, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer newer.connectionManager.Close()
	v, err := newer.Services.ClientSyncReader.GetClientSync(ctx, "exact")
	if err != nil || !v.LastAttempt.AttemptedAt.Equal(before) || v.ReadAt.Before(time.Now().Add(-time.Minute)) {
		t.Fatal(v, err)
	}
}

func TestClientSyncRecordingFailureKeepsSavedAndRecoveryUsesCurrentDB(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer c.connectionManager.Close()
	cr := sc.NewRepository(db, core.NewTransactor(db))
	if _, err = cr.Create(ctx, clients.GlobalClient{ID: "exact", Name: "exact", Email: "e", VLESSUUID: "v", HY2Auth: "h", XrayUserStatIdentity: "s"}); err != nil {
		t.Fatal(err)
	}
	yes := true
	quota := int64(17)
	for _, trigger := range []string{`CREATE TRIGGER record_fault BEFORE INSERT ON client_sync_state BEGIN SELECT RAISE(ABORT,'registration SQL cause');END`, `CREATE TRIGGER record_fault BEFORE UPDATE ON client_sync_state WHEN NEW.attempt_id=OLD.attempt_id BEGIN SELECT RAISE(ABORT,'finish SQL cause');END`} {
		if _, err = db.Exec(trigger); err != nil {
			t.Fatal(err)
		}
		saved, err := c.Services.TrafficPolicy.SetClientPolicy(ctx, "exact", d.ClientPolicyPatch{Enabled: &yes, QuotaBytes: &quota})
		if err != nil || !saved.Saved || saved.SyncError != nil || saved.Policy.QuotaBytes != quota {
			t.Fatal("recorder changed original Saved semantics", saved, err)
		}
		db.Exec(`DROP TRIGGER record_fault`)
		quota++
	}
	r := st.NewRepository(db)
	before, err := r.GetClientSyncAttempt(ctx, "exact")
	if err != nil || before == nil || before.Sync != nil {
		t.Fatal(before, err)
	}
	// Recovery constructs its own recorded F12 from the supplied generation DB,
	// after the complete pure-contribution round and original cycle check.
	result, err := c.ReconcileControllerRecovery(ctx, db)
	if err != nil || len(result.Clients) != 1 || result.ContributionRoundFinishedAt == nil {
		t.Fatal(result, err)
	}
	after, err := r.GetClientSyncAttempt(ctx, "exact")
	if err != nil || after.AttemptID == before.AttemptID || after.Sync == nil {
		t.Fatal(after, err)
	}
	// The fallback's construction itself performs no reads or writes.
	c.probePoller = nil
	var initial, final int
	db.QueryRow(`SELECT total_changes()`).Scan(&initial)
	if NewProductionNodePollingScheduler(c, db) == nil {
		t.Fatal("missing fallback")
	}
	db.QueryRow(`SELECT total_changes()`).Scan(&final)
	if initial != final {
		t.Fatal("fallback constructor executed business", initial, final)
	}
}
