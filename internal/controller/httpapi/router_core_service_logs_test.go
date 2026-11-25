package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/systemops"
)

type coreJournalFixture struct{}

func (coreJournalFixture) Run(_ context.Context, nodeID, command string, _ []byte) (sshtransport.CommandResult, error) {
	switch {
	case nodeID == "sing-node" && command == "journalctl -u sing-box.service -n 50 --no-pager --utc -o short-iso-precise":
		return sshtransport.CommandResult{Stdout: []byte("2026-11-24T19:38:37.093748+0000 node sing-box[669]: service started\n")}, nil
	case nodeID == "xray-node" && command == "journalctl -u xray.service -n 50 --no-pager --utc -o short-iso-precise":
		return sshtransport.CommandResult{Stdout: []byte("2026-11-24T19:40:01.000001+0000 node xray[123]: started\n")}, nil
	case nodeID == "unavailable-node" && command == "journalctl -u sing-box.service -n 50 --no-pager --utc -o short-iso-precise":
		return sshtransport.CommandResult{ExitCode: 1, Stdout: []byte("partial-output"), Stderr: []byte("private-diagnostic")}, nil
	default:
		return sshtransport.CommandResult{}, fmt.Errorf("unexpected journal query: %s %s", nodeID, command)
	}
}

func TestBuildRouterCoreServiceLogsReadsSelectedNodeAndUnit(t *testing.T) {
	router := BuildRouter(Services{
		CoreServiceLogReader: systemops.NewCoreServiceLogReader(coreJournalFixture{}),
		SPA:                  http.NotFoundHandler(),
	})
	for _, tc := range []struct {
		node, core, unit, content string
	}{
		{"sing-node", "sing-box", "sing-box.service", "2026-11-24T19:38:37.093748+0000 node sing-box[669]: service started\n"},
		{"xray-node", "xray", "xray.service", "2026-11-24T19:40:01.000001+0000 node xray[123]: started\n"},
	} {
		t.Run(tc.core, func(t *testing.T) {
			before := time.Now()
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/nodes/"+tc.node+"/system/core-logs?core="+tc.core, nil))
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d; body = %s", w.Code, w.Body.String())
			}
			var got struct {
				OK   bool `json:"ok"`
				Data struct {
					NodeID  string    `json:"node_id"`
					Core    string    `json:"core"`
					Unit    string    `json:"unit"`
					ReadAt  time.Time `json:"read_at"`
					Content string    `json:"content"`
				} `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !got.OK || got.Data.NodeID != tc.node || got.Data.Core != tc.core || got.Data.Unit != tc.unit || got.Data.Content != tc.content || got.Data.ReadAt.Before(before) || got.Data.ReadAt.After(time.Now()) {
				t.Fatalf("unexpected log response: %+v", got)
			}
		})
	}
	for _, tc := range []struct {
		path string
		code int
	}{
		{"/api/v1/nodes/sing-node/system/core-logs?core=other", http.StatusBadRequest},
		{"/api/v1/nodes/unavailable-node/system/core-logs?core=sing-box", http.StatusServiceUnavailable},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.code {
			t.Fatalf("%s status = %d, want %d; body = %s", tc.path, w.Code, tc.code, w.Body.String())
		}
		var got struct {
			OK   bool            `json:"ok"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.OK || (len(got.Data) != 0 && string(got.Data) != "null") {
			t.Fatalf("failed read returned data: %s", w.Body.String())
		}
	}
}
