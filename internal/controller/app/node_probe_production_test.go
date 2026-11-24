package app

import (
	"context"
	"encoding/json"
	"errors"
	domainexport "github.com/wcyws/xui/internal/controller/export"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNodeProbeProductionGetOnlyAndExplicitSelection(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	_, err := db.Exec(`INSERT INTO ssh_credentials(id,name,kind,username,encrypted_secret,created_at,updated_at) VALUES('probe-cred','probe','password','root',X'01','2026-10-16T00:00:00Z','2026-10-16T00:00:00Z'); INSERT INTO nodes(id,alias,host,ssh_port,credential_id,created_at,updated_at) VALUES('probe-node','Probe','127.0.0.1',1,'probe-cred','2026-10-16T00:00:00Z','2026-10-16T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer closeControllerConnectionManager(controller)
	router := httpapi.BuildRouter(controller.Services)
	for _, path := range []string{"/api/v1/dashboard/nodes", "/api/v1/nodes/probe-node/probe-selections"} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		if response.Code != 200 {
			t.Fatal(path, response.Code, response.Body.String())
		}
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM node_drafts`).Scan(&count); err != nil || count != 0 {
		t.Fatal("GET initialized Draft", count, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM tasks`).Scan(&count); err != nil || count != 0 {
		t.Fatal("GET created Task", count, err)
	}
	for _, body := range []string{`{}`, `{"selections":null}`, `{"selections":[{"node_id":"wrong","inbound_id":"one","client_id":"client","advertised":{"host":"example.com","port":443}}]}`} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest("PUT", "/api/v1/nodes/probe-node/probe-selections", strings.NewReader(body)))
		if response.Code != 400 {
			t.Fatal(response.Code, response.Body.String())
		}
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest("PUT", "/api/v1/nodes/probe-node/probe-selections", strings.NewReader(`{"selections":[]}`)))
	if response.Code != 200 {
		t.Fatal(response.Code, response.Body.String())
	}
	ctx, cancel := context.WithCancel(context.Background())
	controller.dispatcher.Start(ctx)
	defer func() { cancel(); controller.dispatcher.Shutdown() }()
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest("POST", "/api/v1/nodes/probe-node/probe", nil))
	if response.Code != 202 {
		t.Fatal(response.Code, response.Body.String())
	}
	var accepted struct {
		Data struct {
			Kind   string `json:"kind"`
			NodeID string `json:"node_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &accepted); err != nil || accepted.Data.Kind != "node.probe" || accepted.Data.NodeID != "probe-node" {
		t.Fatal(accepted, err)
	}
}

func TestProbeInputUsesCurrentAppliedConfirmation(t *testing.T) {
	revision := "confirmed-applied-revision"
	for _, test := range []struct {
		name, runtime, rowStatus, reason, wantState, wantReason string
		artifact, config                                        bool
		err                                                     error
	}{
		{"allowed", "observed_allow", "exportable", "", "unavailable", "source_unavailable", true, true, nil},
		{"unknown", "unknown", "exportable", "", "unavailable", "runtime_unknown", true, false, nil},
		{"limited", "observed_block", "blocked", "runtime_client_blocked", "blocked", "runtime_client_blocked", false, false, nil},
		{"stale revision", "source_mismatch", "blocked", "runtime_source_mismatch", "blocked", "runtime_source_mismatch", false, false, nil},
		{"cancelled after source read", "unknown", "exportable", "", "unavailable", "source_unavailable", false, false, context.Canceled},
	} {
		t.Run(test.name, func(t *testing.T) {
			row := domainexport.Row{Source: &domainexport.Source{RevisionID: &revision}, Runtime: domainexport.Runtime{State: test.runtime}, Status: test.rowStatus}
			if test.reason != "" {
				row.Reasons = []domainexport.Reason{{Code: test.reason}}
			}
			result := domainexport.ExportResult{Rows: []domainexport.Row{row}}
			if test.artifact {
				result.Artifact = &domainexport.Artifact{Content: "private renderer fixture"}
			}
			got, err := probeInputFromExport(result, test.err)
			if !errors.Is(err, test.err) || got.RevisionID != revision || got.State != test.wantState ||
				got.Reason != test.wantReason || (len(got.Config) != 0) != test.config {
				t.Fatalf("revision=%s state=%s reason=%s config bytes=%d error=%v", got.RevisionID, got.State, got.Reason, len(got.Config), err)
			}
		})
	}
}
