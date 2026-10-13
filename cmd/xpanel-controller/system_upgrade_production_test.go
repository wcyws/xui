package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/controller/systemops"
)

// Real normal startup classifies old upgrade Tasks before accepting work.
// Deliberately nonexistent Node endpoints cannot provide execution authority.
func TestRunControllerSystemUpgradeRecoveryKeepsRecordedEvidence(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: dbPath, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	zero, nonzero := 0, 100
	expected := map[string]systemops.SystemUpgradeResult{}
	for i, exit := range []*int{nil, &zero, &nonzero} {
		for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning} {
			id := string(rune('a'+i)) + string(status)
			node := "old exact / Node"
			p := systemops.SystemUpgradeResult{NodeID: node, Mode: "dist-upgrade", Outcome: "running", ExitCode: exit, Before: &systemops.SystemPackageSnapshot{Packages: []systemops.SystemPackage{{Name: "preserved", Version: "1", Architecture: "amd64", Status: "unpacked"}}}, After: &systemops.SystemPackageSnapshot{Packages: []systemops.SystemPackage{{Name: "preserved", Version: "2", Architecture: "amd64", Status: "installed"}}}, Changes: []systemops.SystemPackageChange{}, RebootObservation: &systemops.SystemRebootObservation{Source: "needrestart.kernel", KernelStatus: 1}}
			raw, _ := json.Marshal(p)
			if _, err := repo.Create(ctx, contracttask.Task{ID: id, Kind: systemops.SystemUpgradeTaskKind, NodeID: &node, Status: contracttask.StatusQueued, Payload: raw}); err != nil {
				t.Fatal(err)
			}
			if status == contracttask.StatusRunning {
				if _, err := repo.UpdateStatus(ctx, id, status, "upgrade_running", 0); err != nil {
					t.Fatal(err)
				}
			}
			p.Outcome, p.ErrorCode = "unknown", "upgrade.process_interrupted"
			expected[id] = p
		}
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().String()
	_, port, _ := net.SplitHostPort(address)
	_ = l.Close()
	runCtx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- runController(runCtx, nil, []string{"XUI_CONTROLLER_DB_PATH=" + dbPath, "XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1", "XUI_CONTROLLER_HTTP_PORT=" + port, "XUI_CONTROLLER_HTTPS_ENABLED=false", "XUI_CONTROLLER_SECRET_KEY=" + base64.StdEncoding.EncodeToString(make([]byte, 32))})
	}()
	defer func() {
		stop()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("normal Controller did not collect shutdown")
		}
	}()
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		r, e := client.Get("http://" + address + "/api/v1/tasks?limit=20")
		if e == nil {
			_ = r.Body.Close()
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	for id, p := range expected {
		r, e := client.Get("http://" + address + "/api/v1/tasks/" + id)
		if e != nil {
			t.Fatal(e)
		}
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		var env struct {
			Data struct {
				Status  string                        `json:"status"`
				Phase   string                        `json:"phase"`
				Payload systemops.SystemUpgradeResult `json:"payload"`
			} `json:"data"`
		}
		if json.Unmarshal(raw, &env) != nil || env.Data.Status != "failed" || env.Data.Phase != "unknown" || !reflect.DeepEqual(env.Data.Payload, p) {
			t.Fatalf("recovery altered evidence: %s", raw)
		}
		if logs, e := repo.ListLogs(ctx, id, 0); e != nil || len(logs) != 0 {
			t.Fatal("old Task was executed", logs, e)
		}
	}
}
