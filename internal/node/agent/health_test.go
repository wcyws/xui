package agent

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	statecore "github.com/wcyws/xui/internal/node/state/core"
)

type recordingCoreProbe struct {
	calls int
	err   error
}

func (p *recordingCoreProbe) Probe(context.Context) error {
	p.calls++
	return p.err
}

func openHealthDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestHealthServiceAgentHealthReturnsStableHealthyOutput(t *testing.T) {
	db := openHealthDB(t)
	probe := &recordingCoreProbe{}
	service := NewHealthService(db, time.Now().Add(-2*time.Second), CoreTypeXray, probe)

	got, err := service.AgentHealth(context.Background())
	if err != nil {
		t.Fatalf("AgentHealth() error = %v", err)
	}
	if got.UptimeSeconds < 2 {
		t.Errorf("UptimeSeconds = %d, want at least 2", got.UptimeSeconds)
	}
	if got.GoroutineCount <= 0 {
		t.Errorf("GoroutineCount = %d, want a positive current count", got.GoroutineCount)
	}
	if got.CoreType != CoreTypeXray || !got.DBHealthy || !got.CoreHealthy {
		t.Errorf("health = %+v, want xray Core and both probes healthy", got)
	}
	if probe.calls != 1 {
		t.Errorf("Core probe calls = %d, want 1", probe.calls)
	}
}

func TestHealthServiceAgentHealthDoesNotWriteOrCloseCallerDB(t *testing.T) {
	db := openHealthDB(t)
	if _, err := db.Exec(`CREATE TABLE health_probe_state (value TEXT NOT NULL)`); err != nil {
		t.Fatalf("seed schema: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO health_probe_state (value) VALUES ('kept')`); err != nil {
		t.Fatalf("seed state: %v", err)
	}

	service := NewHealthService(db, time.Now(), CoreTypeXray, CoreHealthProbeFunc(func(context.Context) error { return nil }))
	if _, err := service.AgentHealth(context.Background()); err != nil {
		t.Fatalf("AgentHealth() error = %v", err)
	}

	var tableCount, rowCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'health_probe_state'`).Scan(&tableCount); err != nil {
		t.Fatalf("query schema after health: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM health_probe_state`).Scan(&rowCount); err != nil {
		t.Fatalf("query state after health: %v", err)
	}
	if tableCount != 1 || rowCount != 1 {
		t.Fatalf("database state after health = tables %d, rows %d; want 1, 1", tableCount, rowCount)
	}
	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("caller-owned DB ping after health: %v", err)
	}
}

func TestHealthServiceAgentHealthReturnsDBFailureAndStopsBeforeXray(t *testing.T) {
	db := openHealthDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("close test database: %v", err)
	}
	cause := db.PingContext(context.Background())
	if cause == nil {
		t.Fatal("closed database PingContext() error = nil")
	}
	probe := &recordingCoreProbe{}
	service := NewHealthService(db, time.Now(), CoreTypeXray, probe)

	got, err := service.AgentHealth(context.Background())
	assertUnhealthyError(t, err, "db")
	if !errors.Is(err, cause) {
		t.Errorf("error = %v, want preserved DB cause %v", err, cause)
	}
	if got.DBHealthy || got.CoreHealthy {
		t.Errorf("health = %+v, want both flags false", got)
	}
	if probe.calls != 0 {
		t.Errorf("Core probe calls = %d, want 0 after DB failure", probe.calls)
	}
}

func TestHealthServiceAgentHealthReturnsCoreFailureWithDBHealthy(t *testing.T) {
	db := openHealthDB(t)
	cause := errors.New("Core is not healthy")
	service := NewHealthService(db, time.Now(), CoreTypeXray, CoreHealthProbeFunc(func(context.Context) error { return cause }))

	got, err := service.AgentHealth(context.Background())
	assertUnhealthyError(t, err, "core")
	if !got.DBHealthy || got.CoreHealthy {
		t.Errorf("health = %+v, want DB healthy and Core unhealthy", got)
	}
	if !errors.Is(err, cause) {
		t.Errorf("error = %v, want preserved cause %v", err, cause)
	}
}

func TestHealthServiceAgentHealthClampsFutureStartTime(t *testing.T) {
	db := openHealthDB(t)
	service := NewHealthService(db, time.Now().Add(time.Hour), CoreTypeXray, CoreHealthProbeFunc(func(context.Context) error { return nil }))

	got, err := service.AgentHealth(context.Background())
	if err != nil {
		t.Fatalf("AgentHealth() error = %v", err)
	}
	if got.UptimeSeconds != 0 {
		t.Errorf("UptimeSeconds = %d, want 0 for future start time", got.UptimeSeconds)
	}
}

func assertUnhealthyError(t *testing.T, err error, component string) {
	t.Helper()
	if err == nil {
		t.Fatal("AgentHealth() error = nil, want unhealthy error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *errors.DomainError", err)
	}
	if domainErr.Code != CodeAgentHealthUnhealthy {
		t.Errorf("error code = %q, want %q", domainErr.Code, CodeAgentHealthUnhealthy)
	}
	if domainErr.Op != AgentHealthOperation {
		t.Errorf("error op = %q, want %q", domainErr.Op, AgentHealthOperation)
	}
	if len(domainErr.Context) != 1 || domainErr.Context[0].Key != "component" || domainErr.Context[0].Value != component {
		t.Errorf("error context = %+v, want component=%s", domainErr.Context, component)
	}
	if domainErr.Err == nil {
		t.Error("error cause = nil, want original cause")
	}
}

type recordingSystemdRunner struct {
	name string
	args []string
	err  error
}

func (r *recordingSystemdRunner) Run(_ context.Context, name string, args ...string) error {
	r.name = name
	r.args = append([]string(nil), args...)
	return r.err
}

func TestSystemdXrayProbeUsesSystemctlIsActiveBoundary(t *testing.T) {
	runner := &recordingSystemdRunner{}
	probe := NewSystemdXrayProbe()
	probe.runner = runner

	if err := probe.Probe(context.Background()); err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	if runner.name != "systemctl" {
		t.Errorf("command = %q, want systemctl", runner.name)
	}
	wantArgs := []string{"is-active", "--quiet", "xray.service"}
	if len(runner.args) != len(wantArgs) {
		t.Fatalf("args = %#v, want %#v", runner.args, wantArgs)
	}
	for i := range wantArgs {
		if runner.args[i] != wantArgs[i] {
			t.Errorf("args[%d] = %q, want %q", i, runner.args[i], wantArgs[i])
		}
	}
}

func TestSystemdXrayProbePreservesCommandFailure(t *testing.T) {
	cause := errors.New("systemctl unavailable")
	probe := NewSystemdXrayProbe()
	probe.runner = &recordingSystemdRunner{err: cause}

	if err := probe.Probe(context.Background()); !errors.Is(err, cause) {
		t.Fatalf("Probe() error = %v, want preserved cause %v", err, cause)
	}
}
