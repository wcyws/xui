package app

import (
	"context"
	"database/sql"
	"errors"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/clients"
	sc "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	d "github.com/wcyws/xui/internal/controller/traffic"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

type cycleCancelSync struct{ entered, release, ended chan struct{} }

func (s *cycleCancelSync) SyncClientEligibility(ctx context.Context, id string) (d.ClientEligibilitySyncResult, error) {
	close(s.entered)
	<-ctx.Done()
	<-s.release
	close(s.ended)
	return d.ClientEligibilitySyncResult{ClientID: id, FailurePhase: "eligibility", Nodes: []d.PerNodeEnforcementResult{}}, ctx.Err()
}
func TestStartControllerClientCycleIndependentAndWaitsForReceipt(t *testing.T) {
	ctx := context.Background()
	db, err := OpenControllerDB(ctx, ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx := core.NewTransactor(db)
	cr := sc.NewRepository(db, tx)
	pr := st.NewRepository(db)
	if _, err := cr.Create(ctx, clients.GlobalClient{ID: "production-cycle", Name: "production", Email: "production@example.test", VLESSUUID: "118050b0-d129-414f-a45e-249369295fd0", HY2Auth: "test", XrayUserStatIdentity: "production@stats.test"}); err != nil {
		t.Fatal(err)
	}
	anchor := time.Now().UTC().Add(100 * time.Millisecond)
	p := d.GlobalClientPolicy{ClientID: "production-cycle", QuotaBytes: 1, Enabled: true, ResetPolicy: &policy.FixedResetPolicy{Kind: "fixed", FirstResetAt: anchor, IntervalSeconds: 67}}
	p.RecentResetPolicy = p.ResetPolicy
	if err := tx.WithTx(ctx, func(tx *sql.Tx) error { _, err := pr.PutClientPolicyTx(ctx, tx, p); return err }); err != nil {
		t.Fatal(err)
	}
	sync := &cycleCancelSync{make(chan struct{}), make(chan struct{}), make(chan struct{})}
	server := &startControllerHTTPServer{called: make(chan struct{}), run: func(ctx context.Context, _ http.Handler) error { <-ctx.Done(); return nil }}
	controller := startControllerTestController(server, nil)
	controller.clientCycles = d.NewClientCycleService(tx, cr, pr, sync)
	parent, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- StartController(parent, controller) }()
	select {
	case <-server.called:
	case <-time.After(time.Second):
		t.Fatal("HTTP blocked by first cycle")
	}
	select {
	case <-sync.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("cycle did not run without Node polling")
	}
	cancel()
	select {
	case err := <-done:
		t.Fatal("shutdown failed to wait for original F12", err)
	case <-time.After(30 * time.Millisecond):
	}
	close(sync.release)
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cycle did not drain")
	}
	v, err := pr.GetClientCycle(ctx, p.ClientID)
	if err != nil || v.LastCycle == nil || v.LastCycle.SyncRecordedAt == nil || v.LastFailure == nil || !*v.LastFailure.ResetCommitted {
		t.Fatal("accepted result did not finish before DB close", v, err)
	}
}
