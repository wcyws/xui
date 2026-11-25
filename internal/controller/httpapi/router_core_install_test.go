package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/coreversions"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/controller/tasks"
	migrations "github.com/wcyws/xui/migrations/controller/tasks"
	_ "modernc.org/sqlite"
)

type singBoxInstallNode struct{}

func (singBoxInstallNode) Get(_ context.Context, id string) (nodes.Node, error) {
	if id != "existing-node" {
		return nodes.Node{}, fmt.Errorf("unexpected node %q", id)
	}
	return nodes.Node{}, nil
}

type singBoxInstallAuth struct{}

func (singBoxInstallAuth) ResolveAuth(context.Context, credentials.CredentialRef) (credentials.AuthMaterial, error) {
	return credentials.AuthMaterial{}, nil
}

// The SSH boundary supplies independently fixed official metadata. The real
// HTTP router, Task dispatcher, SQLite reader and receipt validation run here.
type singBoxInstallRemote struct{ outcome string }

func (s singBoxInstallRemote) Run(_ context.Context, node, command string, stdin []byte) (sshtransport.CommandResult, error) {
	const archive = "699a1b510aa4396b2176d32d1181920399ebf1e267835da6f3b598d0f7c24968"
	const binary = "1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a"
	const commit = "c005f35300ce76427dc285481ec5695f5b179cd2"
	var wire struct {
		NodeID       string                        `json:"node_id"`
		CoreType     string                        `json:"core_type"`
		Version      string                        `json:"version"`
		SourceCommit string                        `json:"source_commit"`
		ReleaseID    int64                         `json:"release_id"`
		PlanID       string                        `json:"plan_id"`
		Assets       map[string]coreversions.Asset `json:"assets"`
	}
	if err := json.Unmarshal(stdin, &wire); err != nil {
		return sshtransport.CommandResult{}, err
	}
	if node != "existing-node" || command != "/usr/local/bin/xnode core install --json" ||
		wire.NodeID != node || wire.CoreType != "sing-box" || wire.Version != "1.14.4" ||
		wire.SourceCommit != commit || len(wire.PlanID) != 64 || wire.ReleaseID != 421998786 ||
		len(wire.Assets) != 2 || wire.Assets["amd64"] != (coreversions.Asset{
		URL:           "https://github.com/SagerNet/sing-box/releases/download/v1.14.4/sing-box-1.14.4-linux-amd64.tar.gz",
		ArchiveSHA256: archive, BinarySHA256: binary,
	}) || wire.Assets["arm64"].ArchiveSHA256 != "436441f76ee2f7fe21b5b2d426d3cb261a480455a704865789ad533e4273ec26" {
		return sshtransport.CommandResult{}, fmt.Errorf("unexpected frozen sing-box plan")
	}
	outcome, core := s.outcome, "sing-box"
	if outcome == "wrong-core" {
		core, outcome = "xray", "installed"
	}
	receipt, err := json.Marshal(map[string]any{
		"node_id": node, "core_type": core, "version": "1.14.4", "source_commit": commit,
		"release_id": 421998786, "plan_id": wire.PlanID, "phase": "complete", "outcome": outcome,
		"architecture": "amd64", "archive_sha256": archive,
		"binary_path": "/opt/xui/cores/sing-box/1.14.4/sing-box", "binary_sha256": binary,
		"actual_version": "1.14.4", "installed": outcome == "installed",
		"ssh_exit_code": nil, "error_code": nil,
	})
	return sshtransport.CommandResult{Stdout: receipt}, err
}

func TestSelectedSingBoxCoreInstallRecordsInstallAndReuseReceipts(t *testing.T) {
	for _, outcome := range []string{"installed", "reused", "wrong-core"} {
		t.Run(outcome, func(t *testing.T) {
			ctx := context.Background()
			db, err := sql.Open("sqlite", t.TempDir()+"/tasks.db")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			if _, err := storecore.NewMigrator(db, migrations.Definitions()).Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
			registry := tasks.NewHandlerRegistry()
			dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(repo, registry))
			svc := coreversions.NewService(singBoxInstallNode{}, singBoxInstallRemote{outcome}, tasks.NewTaskCreator(repo), repo, dispatcher, singBoxInstallAuth{})
			if err := registry.RegisterHandler(coreversions.TaskKind, svc.HandleTask); err != nil {
				t.Fatal(err)
			}
			dispatcher.Start(ctx)
			defer dispatcher.Shutdown()
			router := BuildRouter(Services{CoreVersions: svc, TaskReader: tasks.NewTaskReader(repo), TaskListReader: dashboard.NewRecentTaskReader(tasks.NewTaskLister(repo)), SPA: http.NotFoundHandler()})
			request := func(method, url, body string, status int) json.RawMessage {
				t.Helper()
				w := httptest.NewRecorder()
				router.ServeHTTP(w, httptest.NewRequest(method, url, strings.NewReader(body)))
				if w.Code != status {
					t.Fatalf("%s %s: status %d, want %d: %s", method, url, w.Code, status, w.Body.String())
				}
				var result struct {
					OK   bool            `json:"ok"`
					Data json.RawMessage `json:"data"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				if result.OK != (status < 400) {
					t.Fatalf("unexpected envelope: %s", w.Body.String())
				}
				return result.Data
			}
			url := "/api/v1/nodes/existing-node/core/install"
			// The previous default Xray selector and strict one-field body remain.
			request("POST", url, `{"version":"1.14.4"}`, 400)
			request("POST", url+"?core=sing-box", `{"version":"1.15.0-alpha.13"}`, 400)
			request("POST", url+"?core=sing-box", `{"version":"1.14.4","arch":"amd64"}`, 400)
			request("POST", url+"?core=sing-box&core=xray", `{"version":"1.14.4"}`, 400)
			var accepted struct{ ID, Kind, Status string }
			if err := json.Unmarshal(request("POST", url+"?core=sing-box", `{"version":"v1.14.4"}`, 202), &accepted); err != nil || accepted.ID == "" || accepted.Kind != "node.core.install" || accepted.Status != "queued" {
				t.Fatalf("unexpected acceptance: %+v %v", accepted, err)
			}
			var done struct {
				ID, Status string
				Payload    coreversions.Result
			}
			for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
				if err := json.Unmarshal(request("GET", "/api/v1/tasks/"+accepted.ID, "", 200), &done); err != nil {
					t.Fatal(err)
				}
				if done.Status != "queued" && done.Status != "running" {
					break
				}
				time.Sleep(time.Millisecond)
			}
			p := done.Payload
			if done.ID != accepted.ID || p.NodeID != "existing-node" || p.CoreType != "sing-box" || p.Version != "1.14.4" {
				t.Fatalf("wrong task: %+v", done)
			}
			if outcome == "wrong-core" {
				if done.Status != "failed" || p.Installed != nil || p.ErrorCode == nil || *p.ErrorCode != "core_receipt_invalid" {
					t.Fatalf("wrong receipt accepted: %+v", done)
				}
			} else if done.Status != "succeeded" || p.Outcome != outcome || p.Installed == nil || *p.Installed != (outcome == "installed") ||
				p.ActualVersion == nil || *p.ActualVersion != "1.14.4" || p.BinaryPath == nil || *p.BinaryPath != "/opt/xui/cores/sing-box/1.14.4/sing-box" {
				t.Fatalf("unexpected completed task: %+v", done)
			}
			var history []struct{ ID string }
			if err := json.Unmarshal(request("GET", "/api/v1/tasks?limit=20", "", 200), &history); err != nil || len(history) != 1 || history[0].ID != accepted.ID {
				t.Fatalf("unexpected history: %+v %v", history, err)
			}
		})
	}
}
