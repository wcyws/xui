package traffic

import (
	"context"
	"database/sql"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/clients"
	"testing"
	"time"
)

// The only injected-clock case is rollback after a previously committed boundary.
// Transaction, F11 and restart tests use the real SQLite repository separately.
type rollbackClockTx struct{}

func (rollbackClockTx) WithTx(_ context.Context, f func(*sql.Tx) error) error { return f(nil) }

type rollbackClockClients struct{ ClientCycleIdentityReader }

func (rollbackClockClients) GetTx(context.Context, *sql.Tx, string) (clients.GlobalClient, error) {
	return clients.GlobalClient{ID: "clock-client"}, nil
}

type rollbackClockRepo struct {
	ClientCycleRepository
	policy  GlobalClientPolicy
	last    time.Time
	commits int
}

func (r *rollbackClockRepo) ListClientCycleCandidates(context.Context) ([]string, error) {
	return []string{"clock-client"}, nil
}
func (r *rollbackClockRepo) LockClientPolicyTx(context.Context, *sql.Tx, string) error { return nil }
func (r *rollbackClockRepo) GetClientPolicyTx(context.Context, *sql.Tx, string) (GlobalClientPolicy, error) {
	return r.policy, nil
}
func (r *rollbackClockRepo) GetClientCycleProgressTx(context.Context, *sql.Tx, string) (ClientCycleProgress, error) {
	return ClientCycleProgress{PlanID: r.policy.ResetPolicy.ID(), LastResetAt: &r.last}, nil
}
func (r *rollbackClockRepo) CommitClientCycleTx(context.Context, *sql.Tx, *ClientCycle, time.Time) error {
	r.commits++
	return nil
}
func TestClientCycleClockRollbackDoesNotReclear(t *testing.T) {
	anchor := time.Date(2030, 1, 2, 3, 4, 5, 123456789, time.UTC)
	p := &policy.FixedResetPolicy{Kind: "fixed", FirstResetAt: anchor, IntervalSeconds: 71}
	r := &rollbackClockRepo{policy: GlobalClientPolicy{ClientID: "clock-client", ResetPolicy: p}, last: anchor.Add(3 * 71 * time.Second)}
	s := NewClientCycleService(rollbackClockTx{}, rollbackClockClients{}, r, nil)
	for _, now := range []time.Time{anchor.Add(2 * 71 * time.Second), anchor.Add(-time.Second), r.last, r.last.Add(70 * time.Second)} {
		s.now = func() time.Time { return now }
		if err := s.CheckClientCycles(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if r.commits != 0 {
		t.Fatal("clock rollback cleared newer current-cycle usage")
	}
}
