package common_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/ipc/common"
	statecore "github.com/wcyws/xui/internal/node/state/core"
)

func TestNewAgentHealthHandlerReturnsDeterministicJSONAndCallsProviderOnce(t *testing.T) {
	type contextKey string
	const key contextKey = "request"
	ctx := context.WithValue(context.Background(), key, "value")
	var calls int

	handler := common.NewAgentHealthHandler(func(gotCtx context.Context) (command.AgentHealth, error) {
		calls++
		if gotCtx != ctx {
			t.Fatalf("provider context = %p, want %p", gotCtx, ctx)
		}
		return command.AgentHealth{
			UptimeSeconds:  12,
			GoroutineCount: 34,
			DBHealthy:      true,
			CoreType:       "xray",
			CoreHealthy:    false,
		}, nil
	})

	response, err := handler(ctx, []byte(`{"schema_version":"command.xui/v0","ignored":true}`))
	if err != nil {
		t.Fatalf("handler error = %v, want nil", err)
	}
	if got, want := string(response), `{"uptime_seconds":12,"goroutine_count":34,"db_healthy":true,"core_type":"xray","core_healthy":false}`; got != want {
		t.Fatalf("handler response = %q, want deterministic JSON %q", got, want)
	}
	if calls != 1 {
		t.Fatalf("provider calls = %d, want 1", calls)
	}
}

func TestNewAgentHealthHandlerReturnsPartialHealthAndPreservesProviderError(t *testing.T) {
	wantCause := errors.New("Core probe failed")
	wantErr := derrors.New(agent.CodeAgentHealthUnhealthy, "agent health check failed").
		WithOp(agent.AgentHealthOperation).
		WithContext("component", "core").
		WithWrap(wantCause)
	wantHealth := command.AgentHealth{
		UptimeSeconds:  7,
		GoroutineCount: 9,
		DBHealthy:      true,
		CoreType:       "xray",
		CoreHealthy:    false,
	}
	var calls int

	handler := common.NewAgentHealthHandler(func(context.Context) (command.AgentHealth, error) {
		calls++
		return wantHealth, wantErr
	})

	response, err := handler(context.Background(), []byte(`{"schema_version":"command.xui/v1"}`))
	if err != wantErr {
		t.Fatalf("handler error = %v, want identical provider error %v", err, wantErr)
	}
	wantResponse, marshalErr := json.Marshal(wantHealth)
	if marshalErr != nil {
		t.Fatalf("json.Marshal(wantHealth) error = %v", marshalErr)
	}
	if string(response) != string(wantResponse) {
		t.Fatalf("handler partial response = %q, want %q", response, wantResponse)
	}
	if calls != 1 {
		t.Fatalf("provider calls = %d, want 1", calls)
	}
}

func TestNewAgentHealthHandlerRejectsMalformedJSONWithoutCallingProvider(t *testing.T) {
	const payload = `{"schema_version":"opaque-secret"`
	var calls int
	handler := common.NewAgentHealthHandler(func(context.Context) (command.AgentHealth, error) {
		calls++
		return command.AgentHealth{}, nil
	})

	response, err := handler(context.Background(), []byte(payload))
	if response != nil {
		t.Fatalf("malformed request response = %q, want nil", response)
	}
	if err == nil {
		t.Fatal("malformed request error = nil, want structured invalid-request error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("malformed request error type = %T, want *errors.DomainError", err)
	}
	if domainErr.Code != common.CodeAgentHealthRequestInvalid {
		t.Fatalf("malformed request code = %q, want %q", domainErr.Code, common.CodeAgentHealthRequestInvalid)
	}
	if domainErr.Op != "ipc.HandleAgentHealth" {
		t.Fatalf("malformed request op = %q, want ipc.HandleAgentHealth", domainErr.Op)
	}
	if got := contextValue(domainErr, "event"); got != common.EventCommandAgentHealth {
		t.Fatalf("malformed request event = %q, want %q", got, common.EventCommandAgentHealth)
	}
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("malformed request cause = %T, want *json.SyntaxError", domainErr.Err)
	}
	if strings.Contains(err.Error(), payload) {
		t.Fatalf("malformed request error leaks payload: %q", err)
	}
	if calls != 0 {
		t.Fatalf("provider calls = %d, want 0", calls)
	}
}

func TestNewAgentHealthHandlerUsesN01F04ProviderAndSharedDTO(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	service := agent.NewHealthService(
		db,
		time.Now().Add(-time.Second),
		agent.CoreTypeXray,
		agent.CoreHealthProbeFunc(func(context.Context) error { return nil }),
	)
	handler := common.NewAgentHealthHandler(service.AgentHealth)

	response, err := handler(context.Background(), []byte(`{"schema_version":"command.xui/v1"}`))
	if err != nil {
		t.Fatalf("provider-to-handler error = %v, want nil", err)
	}
	var health command.AgentHealth
	if err := json.Unmarshal(response, &health); err != nil {
		t.Fatalf("decode handler response: %v", err)
	}
	if health.CoreType != agent.CoreTypeXray || !health.DBHealthy || !health.CoreHealthy {
		t.Fatalf("handler health = %+v, want xray Core and DB/Core healthy", health)
	}
	if health.GoroutineCount <= 0 {
		t.Fatalf("handler goroutine count = %d, want positive runtime count", health.GoroutineCount)
	}
	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("caller-owned DB ping after provider-to-handler call: %v", err)
	}
}
