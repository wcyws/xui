package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	domaintraffic "github.com/wcyws/xui/internal/controller/traffic"
)

// Real startup must classify old Tasks before accepting HTTP. Persisted payload
// cannot admit a new destructive operation, including a generic retry.
func TestNodeResetRecoveryNeverReplays(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	target := "old-node"
	receipt := json.RawMessage(`{"node_id":"old-node","reset_committed":true,"reset_epoch":"2026-10-04T00:00:00Z","node_cycle_usage":0,"execution":"unavailable","enforcement":null,"recovery":null,"failure_phase":"source"}`)
	for _, id := range []string{"old-queued", "old-running"} {
		var received json.RawMessage
		if id == "old-running" {
			received = receipt
		}
		raw, err := json.Marshal(struct {
			NodeID   string          `json:"node_id"`
			Outcome  string          `json:"outcome"`
			Received json.RawMessage `json:"received"`
		}{target, "queued", received})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Create(ctx, contracttask.Task{ID: id, Kind: domaintraffic.NodeResetTaskKind, NodeID: &target, Payload: raw, Status: contracttask.StatusQueued}); err != nil {
			t.Fatal(err)
		}
		if id == "old-running" {
			if _, err := repo.UpdateStatus(ctx, id, contracttask.StatusRunning, "resetting", 0); err != nil {
				t.Fatal(err)
			}
		}
	}
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	c.HTTPServer = &resetRecoveryServer{check: func(h http.Handler) {
		for _, id := range []string{"old-queued", "old-running"} {
			row, err := repo.Get(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			var result struct {
				Outcome  string          `json:"outcome"`
				Received json.RawMessage `json:"received"`
			}
			if err := json.Unmarshal(row.Payload, &result); err != nil {
				t.Fatal(err)
			}
			if row.Status != contracttask.StatusFailed || result.Outcome != "unknown" {
				t.Fatalf("not classified: %s", row.Payload)
			}
			if id == "old-running" && string(result.Received) != string(receipt) {
				t.Fatalf("lost known receipt: %s", row.Payload)
			}
			if id == "old-queued" && string(result.Received) != "null" {
				t.Fatal("fabricated commit")
			}
		}
	}}
	if err := StartController(ctx, c); err != nil {
		t.Fatal(err)
	}
	// Exact new routes exist and keep the common failure mapping; no body decode.
	router := httpapi.BuildRouter(c.Services)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		path := "/api/v1/nodes/not-found/traffic"
		if method == http.MethodPost {
			path += "/reset"
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s %s status %d", method, path, w.Code)
		}
	}
}
