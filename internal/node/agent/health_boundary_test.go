package agent_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/agent"
	statecore "github.com/wcyws/xui/internal/node/state/core"
)

func TestAgentHealthBoundaryUsesOpenStateDBAndSharedDTO(t *testing.T) {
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
	health, err := service.AgentHealth(context.Background())
	if err != nil {
		t.Fatalf("AgentHealth() error = %v", err)
	}
	if health.CoreType != agent.CoreTypeXray || !health.DBHealthy || !health.CoreHealthy {
		t.Fatalf("health = %+v, want xray Core and both flags true", health)
	}

	payload, err := json.Marshal(health)
	if err != nil {
		t.Fatalf("json.Marshal(AgentHealth) error = %v", err)
	}
	var decoded command.AgentHealth
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("json.Unmarshal(AgentHealth) error = %v", err)
	}
	if decoded != health {
		t.Fatalf("decoded health = %+v, want %+v", decoded, health)
	}
	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("caller-owned DB ping after boundary call: %v", err)
	}
}
