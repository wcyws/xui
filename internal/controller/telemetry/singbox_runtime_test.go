//go:build linux

package telemetry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	core "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/controller/store/snapshots"
	ledger "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/ipc/common"
	ipc "github.com/wcyws/xui/internal/node/ipc/telemetry"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/singbox"
	"github.com/wcyws/xui/internal/node/state/slots"
)

// The collectors are independent, synthetic inputs, not a claim about a live
// Node. The original service, command registry, poller and HTTP readback are
// used without substituting the parser or the saved observation repository.
type singBoxRuntimeFixture struct {
	runtime     *singbox.Runtime
	runtimeErr  error
	instance    *singbox.InstanceTraffic
	instanceErr error
	health      *metrics.ManagementHealth
	healthErr   error
}

func (f singBoxRuntimeFixture) frame(t *testing.T, requestID string) []byte {
	t.Helper()
	collectors := metrics.NodeSnapshotCollectors{
		System: func() metrics.SystemMetrics { return metrics.SystemMetrics{} },
		Xray: func(context.Context) metrics.XrayMetrics {
			return metrics.XrayMetrics{Unavailable: map[string]string{"runtime": "xray is not the configured Core"}}
		},
		RunningConfig: func() (*slots.RunningConfigState, error) { return nil, nil },
		Traffic: func() (trafficcontract.TrafficContributionSnapshot, error) {
			return trafficcontract.TrafficContributionSnapshot{}, errors.New("sing_box.traffic_unavailable")
		},
		Certificates: func() ([]cert.CertificateSnapshot, error) { return nil, nil },
	}
	if f.runtime != nil {
		collectors.SingBox = func(context.Context) (singbox.Runtime, error) { return *f.runtime, f.runtimeErr }
	}
	if f.instance != nil || f.instanceErr != nil {
		collectors.SingBoxInstanceTraffic = func(context.Context, singbox.Runtime) (*singbox.InstanceTraffic, error) {
			return f.instance, f.instanceErr
		}
	}
	if f.health != nil {
		collectors.ManagementHealth = func(context.Context) (metrics.ManagementHealth, error) { return *f.health, f.healthErr }
	}
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(ipc.CommandSnapshot, ipc.NewSnapshotHandler(metrics.NewNodeSnapshotService(collectors))); err != nil {
		t.Fatal(err)
	}
	return runParserSnapshotCommand(t, registry, requestID)
}

func TestSingBoxRuntimeSavedDetail(t *testing.T) {
	const nodeID = "runtime-fir-2292"
	const nativeAMD64 = "1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a"
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	config := app.ControllerConfig{DatabasePath: dbPath, DatabaseBusyTimeout: time.Second}
	db, err := app.OpenControllerDB(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	seedSnapshotNode(t, db, nodeID)
	runner := &pollSnapshotRunner{}
	tx := core.NewTransactor(db)
	repo := snapshots.NewRepository(db, tx)
	poller := telemetry.NewCompleteNodeSnapshotPoller(runner,
		telemetry.NewNodeSnapshotStore(traffic.NewContributionCoordinator(ledger.NewContributionRepository(db), nil)), repo).
		WithManagementHealth(repo).WithTrafficHistory(repo)
	router := httpapi.BuildRouter(httpapi.Services{SPA: http.NotFoundHandler(), NodeDetailReader: nodes.NewNodeDetailReader(storenodes.NewRepository(db, tx), telemetry.NewSavedObservationViewReader(repo))})
	runtime := singbox.Runtime{PID: 7311, Version: "1.14.4", BootID: "7311:864220", BinarySHA256: nativeAMD64,
		ConfigSHA256: "c490e3a72f25375748e5a93e5c572f68bb4f03f7e2ba89a69d12a469d46cce24", APIAddress: "127.0.0.1:35219"}
	health := metrics.ManagementHealth{NodeID: nodeID, ObservedAt: time.Now().UTC().Add(time.Hour),
		Health: command.AgentHealth{CoreType: "sing-box", DBHealthy: true, CoreHealthy: false}}
	fixture := singBoxRuntimeFixture{runtime: &runtime, instanceErr: errors.New("synthetic-private-instance-error"), health: &health}
	raw := fixture.frame(t, "fir-instance-failed")
	runner.result = sshtransport.CommandResult{Stdout: raw}
	_, err = poller.PollNode(ctx, nodeID)
	if err == nil || !strings.Contains(err.Error(), "sing_box.traffic_unavailable") || runner.nodeID != nodeID || runner.command != "xnode snapshot --json" || runner.stdin != nil {
		t.Fatalf("poll lost its actual target or independent traffic error: %v", err)
	}
	saved, err := repo.GetObservation(ctx, nodeID)
	if err != nil || saved == nil || !bytes.Equal(saved.Raw, raw) {
		t.Fatalf("original snapshot not persisted: %v", err)
	}
	read := func(name string) map[string]json.RawMessage {
		t.Helper()
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/nodes/"+nodeID, nil))
		body := rec.Body.Bytes()
		var result struct {
			Data struct {
				Observation map[string]json.RawMessage `json:"observation"`
				ReadAt      time.Time                  `json:"read_at"`
			}
		}
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(body, &result) != nil {
			t.Fatalf("GET did not return saved observation: %d %s", rec.Code, body)
		}
		for _, private := range []string{"boot_id", "binary_sha256", "config_sha256", "api_address", "synthetic-private-instance-error"} {
			if bytes.Contains(body, []byte(private)) {
				t.Fatalf("GET exposed internal runtime evidence: %s", private)
			}
		}
		obs := result.Data.Observation
		if string(obs["received_at"]) != strconv.Quote(saved.ReceivedAt.Format(time.RFC3339Nano)) || result.Data.ReadAt.Before(saved.ReceivedAt) || !bytes.Contains(obs["traffic"], []byte("section_failed")) {
			t.Fatalf("lost original receive/traffic facts: %s", body)
		}
		if dir := os.Getenv("XUI_RUNTIME_VERSION_EVIDENCE"); dir != "" {
			for suffix, content := range map[string][]byte{".raw.json": raw, ".get.json": body} {
				if err := os.WriteFile(filepath.Join(dir, name+suffix), content, 0600); err != nil {
					t.Fatal(err)
				}
			}
		}
		return obs
	}
	check := func(name string) {
		t.Helper()
		obs := read(name)
		var value struct {
			Value      map[string]string `json:"value"`
			DurationNS string            `json:"duration_ns"`
			Error      *string           `json:"error"`
		}
		if err := json.Unmarshal(obs["sing_box_runtime"], &value); err != nil || value.Error != nil || len(value.Value) != 3 ||
			value.Value["node_id"] != nodeID || value.Value["source"] != "sing_box" || value.Value["core_version"] != "1.14.4" {
			t.Fatalf("independent runtime was not safely read back: %s (error: %v)", obs["sing_box_runtime"], err)
		}
		if !bytes.Contains(obs["sing_box_instance_traffic"], []byte(`"value":null`)) || !bytes.Contains(obs["sing_box_instance_traffic"], []byte(`"error":"section_failed"`)) {
			t.Fatalf("instance failure changed: %s", obs["sing_box_instance_traffic"])
		}
	}
	check("fir-instance-failed")
	if _, err := repo.GetLatest(ctx, nodeID); err == nil {
		t.Fatal("future management health unexpectedly became readiness")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = app.OpenControllerDB(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	tx = core.NewTransactor(db)
	repo = snapshots.NewRepository(db, tx)
	router = httpapi.BuildRouter(httpapi.Services{SPA: http.NotFoundHandler(), NodeDetailReader: nodes.NewNodeDetailReader(storenodes.NewRepository(db, tx), telemetry.NewSavedObservationViewReader(repo))})
	check("fir-instance-failed-reopened")
	reopened, err := repo.GetObservation(ctx, nodeID)
	if err != nil || reopened == nil || !bytes.Equal(raw, reopened.Raw) || !reopened.ReceivedAt.Equal(saved.ReceivedAt) {
		t.Fatal("read/reopen changed persisted observation", err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if dir := os.Getenv("XUI_RUNTIME_VERSION_EVIDENCE"); dir != "" {
		storedDB, err := os.ReadFile(dbPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "fir-reopened.sqlite"), storedDB, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Log("synthetic registry -> production PollNode (traffic failure), SQLite raw, no-store GET and reopened GET")
}

// Derived legacy/malformed frames are explicitly edited after the real
// registry produces them. Positive collectors use the actual typed shape.
func editRuntimeFrame(t *testing.T, raw []byte, edit func(map[string]any)) []byte {
	t.Helper()
	var frame struct {
		Type      string         `json:"type"`
		RequestID string         `json:"request_id"`
		OK        bool           `json:"ok"`
		Data      map[string]any `json:"data"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&frame); err != nil {
		t.Fatal(err)
	}
	edit(frame.Data)
	encoded, err := json.Marshal(frame)
	if err != nil {
		t.Fatal(err)
	}
	return append(encoded, '\n')
}

func TestSingBoxRuntimeSavedBoundaries(t *testing.T) {
	const nodeID = "runtime-fir-2292"
	ctx := context.Background()
	db := openSnapshotControllerDB(t)
	seedSnapshotNode(t, db, nodeID)
	tx := core.NewTransactor(db)
	repo := snapshots.NewRepository(db, tx)
	runner := &pollSnapshotRunner{}
	poller := telemetry.NewCompleteNodeSnapshotPoller(runner,
		telemetry.NewNodeSnapshotStore(traffic.NewContributionCoordinator(ledger.NewContributionRepository(db), nil)), repo).
		WithManagementHealth(repo).WithTrafficHistory(repo)
	router := httpapi.BuildRouter(httpapi.Services{SPA: http.NotFoundHandler(), NodeDetailReader: nodes.NewNodeDetailReader(storenodes.NewRepository(db, tx), telemetry.NewSavedObservationViewReader(repo))})
	sampledAt := time.Date(2026, 11, 23, 8, 15, 29, 123456789, time.UTC)
	tests := []struct {
		name, runtimeState, instanceState string
		configure                         func(*singBoxRuntimeFixture)
		edit                              func(map[string]any)
		// Missing, malformed and probe-failed management observations still
		// follow the original independent readiness rules.
		healthUnavailable bool
		healthReady       bool
	}{
		{name: "fir-instance-missing", runtimeState: "success", instanceState: "missing"},
		{name: "fir-arm64-probe-unavailable", runtimeState: "success", instanceState: "failed", healthUnavailable: true, configure: func(f *singBoxRuntimeFixture) {
			f.runtime.BinarySHA256 = "d953af885f11d6b547c21a3c0ffe70796963afc802fab959d548311002b4908a"
			f.runtime.APIAddress = "[::1]:35219"
			f.health.Health.DBHealthy = false
			f.healthErr = errors.New("synthetic-independent-probe-error")
		}},
		{name: "fir-matching-zero", runtimeState: "success", instanceState: "success", healthReady: true, configure: func(f *singBoxRuntimeFixture) { f.health.Health.CoreHealthy = true }},
		{name: "managed-1145-matching", runtimeState: "success", instanceState: "success", configure: func(f *singBoxRuntimeFixture) {
			f.runtime.Version = "1.14.5"
			f.runtime.BinarySHA256 = "c90cb751197910feabc43026491e451b8ed1800ef7d493d1e31cd32a0b6a4383"
			f.instance.CoreVersion = "1.14.5"
		}},
		{name: "managed-1146-matching", runtimeState: "success", instanceState: "success", configure: func(f *singBoxRuntimeFixture) {
			f.runtime.Version = "1.14.6"
			f.runtime.BinarySHA256 = "b25ff28e2c9e90e1d2f201736d156200f2d5cd22ce98578e40bdbb6c2cfc31d2"
			f.instance.CoreVersion = "1.14.6"
		}},
		{name: "managed-1145-instance-failed", runtimeState: "success", instanceState: "failed", configure: func(f *singBoxRuntimeFixture) {
			f.runtime.Version = "1.14.5"
			f.runtime.BinarySHA256 = "488fd6d94750ee902cb654cf6dd49b10b5d51f9e39c16dc4882bc55ea371fe20"
		}},
		{name: "managed-1145-version-conflict", runtimeState: "generation_mismatch", instanceState: "success", configure: func(f *singBoxRuntimeFixture) {
			f.runtime.Version = "1.14.5"
			f.runtime.BinarySHA256 = "c90cb751197910feabc43026491e451b8ed1800ef7d493d1e31cd32a0b6a4383"
		}},
		{name: "managed-1145-wrong-native-digest", runtimeState: "section_failed", instanceState: "success", configure: func(f *singBoxRuntimeFixture) {
			f.runtime.Version = "1.14.5"
		}},
		{name: "fir-legacy-instance-only", runtimeState: "omitted", instanceState: "success", edit: func(data map[string]any) { delete(data, "sing_box") }},
		{name: "fir-legacy-runtime-invalid", runtimeState: "section_failed", instanceState: "success", configure: func(f *singBoxRuntimeFixture) { f.runtime.BootID = "legacy-opaque-boot" }},
		{name: "fir-identity-missing", runtimeState: "identity_unavailable", instanceState: "success", healthUnavailable: true, configure: func(f *singBoxRuntimeFixture) { f.health = nil }},
		{name: "fir-identity-wrong-target", runtimeState: "identity_unavailable", instanceState: "failed", healthUnavailable: true, configure: func(f *singBoxRuntimeFixture) { f.health.NodeID = "not-the-saved-target" }},
		{name: "fir-identity-wrong-core", runtimeState: "identity_unavailable", instanceState: "failed", configure: func(f *singBoxRuntimeFixture) { f.health.Health.CoreType = "xray" }},
		{name: "fir-identity-malformed", runtimeState: "identity_unavailable", instanceState: "failed", healthUnavailable: true, edit: func(data map[string]any) {
			delete(data["management_health"].(map[string]any)["value"].(map[string]any)["health"].(map[string]any), "core_healthy")
		}},
		{name: "fir-identity-unknown-error", runtimeState: "identity_unavailable", instanceState: "failed", healthUnavailable: true, edit: func(data map[string]any) {
			data["management_health"].(map[string]any)["error"] = "unrecognized-source-error"
		}},
		{name: "fir-generation-conflict", runtimeState: "generation_mismatch", instanceState: "success", configure: func(f *singBoxRuntimeFixture) { f.instance.BootID = "8142:964221" }},
		{name: "fir-runtime-failure", runtimeState: "section_failed", instanceState: "failed", configure: func(f *singBoxRuntimeFixture) { f.runtimeErr = errors.New("synthetic-private-runtime-error") }},
		{name: "fir-runtime-malformed", runtimeState: "section_failed", instanceState: "failed", edit: func(data map[string]any) {
			data["sing_box"].(map[string]any)["value"] = nil
		}},
		{name: "fir-runtime-pid", runtimeState: "section_failed", instanceState: "failed", configure: func(f *singBoxRuntimeFixture) { f.runtime.PID = 0 }},
		{name: "fir-runtime-boot", runtimeState: "section_failed", instanceState: "failed", configure: func(f *singBoxRuntimeFixture) { f.runtime.BootID = "8142:864220" }},
		{name: "fir-runtime-version", runtimeState: "section_failed", instanceState: "failed", configure: func(f *singBoxRuntimeFixture) { f.runtime.Version = "99.1.5" }},
		{name: "fir-install-only-1143-runtime", runtimeState: "section_failed", instanceState: "success", configure: func(f *singBoxRuntimeFixture) {
			f.runtime.Version = "1.14.3"
			f.runtime.BinarySHA256 = "768d31fa7f68debc067bb4626539498a1e8751d36a7b99e1a54bee6a23815f93"
		}},
		{name: "fir-runtime-digest", runtimeState: "section_failed", instanceState: "failed", configure: func(f *singBoxRuntimeFixture) {
			f.runtime.BinarySHA256 = "fe23d7000aaaa91f40b63641a65a1a84d96b5f179c65b63f34893e238884cd5c" // Controller musl, not a native Node asset.
		}},
		{name: "fir-runtime-config", runtimeState: "section_failed", instanceState: "failed", configure: func(f *singBoxRuntimeFixture) { f.runtime.ConfigSHA256 = "not-a-sha256" }},
		{name: "fir-runtime-endpoint", runtimeState: "section_failed", instanceState: "failed", configure: func(f *singBoxRuntimeFixture) { f.runtime.APIAddress = "192.0.2.37:35219" }},
		{name: "fir-runtime-duration", runtimeState: "section_failed", instanceState: "failed", edit: func(data map[string]any) { data["sing_box"].(map[string]any)["duration_ns"] = -1 }},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fixture := singBoxRuntimeFixture{
				runtime: &singbox.Runtime{PID: 7311, Version: "1.14.4", BootID: "7311:864220",
					BinarySHA256: "1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a",
					ConfigSHA256: "c490e3a72f25375748e5a93e5c572f68bb4f03f7e2ba89a69d12a469d46cce24", APIAddress: "127.0.0.1:35219"},
				health: &metrics.ManagementHealth{NodeID: nodeID, ObservedAt: sampledAt.Add(time.Duration(i) * time.Second),
					Health: command.AgentHealth{CoreType: "sing-box", DBHealthy: true, CoreHealthy: false}},
			}
			if tc.instanceState == "success" {
				fixture.instance = &singbox.InstanceTraffic{NodeID: nodeID, Source: singbox.InstanceTrafficSource, CoreVersion: "1.14.4",
					BootID: "7311:864220", ObservedAt: sampledAt}
				if tc.name != "fir-matching-zero" {
					fixture.instance.UploadBytes, fixture.instance.DownloadBytes = 9007199254741033, 61923
				}
			} else if tc.instanceState == "failed" {
				fixture.instanceErr = errors.New("synthetic-private-instance-error")
			}
			if tc.configure != nil {
				tc.configure(&fixture)
			}
			raw := fixture.frame(t, tc.name)
			if tc.edit != nil {
				raw = editRuntimeFrame(t, raw, tc.edit)
			}
			runner.result = sshtransport.CommandResult{Stdout: raw}
			if _, err := poller.PollNode(ctx, nodeID); err == nil || !strings.Contains(err.Error(), "sing_box.traffic_unavailable") {
				t.Fatalf("original traffic failure was lost: %v", err)
			}
			saved, err := repo.GetObservation(ctx, nodeID)
			if err != nil || saved == nil || !bytes.Equal(saved.Raw, raw) {
				t.Fatalf("original raw was not retained: %v", err)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/nodes/"+nodeID, nil))
			var result struct {
				Data struct {
					Observation map[string]json.RawMessage `json:"observation"`
					ReadAt      time.Time                  `json:"read_at"`
				}
			}
			if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(rec.Body.Bytes(), &result) != nil {
				t.Fatalf("saved detail request failed: %d %s", rec.Code, rec.Body.String())
			}
			obs := result.Data.Observation
			if _, present := obs["sing_box"]; present || bytes.Contains(rec.Body.Bytes(), []byte("boot_id")) ||
				bytes.Contains(rec.Body.Bytes(), []byte("binary_sha256")) || bytes.Contains(rec.Body.Bytes(), []byte("config_sha256")) || bytes.Contains(rec.Body.Bytes(), []byte("api_address")) ||
				bytes.Contains(rec.Body.Bytes(), []byte("synthetic-private")) || string(obs["received_at"]) != strconv.Quote(saved.ReceivedAt.Format(time.RFC3339Nano)) || result.Data.ReadAt.Before(saved.ReceivedAt) {
				t.Fatalf("unsafe or changed source/time: %s", rec.Body.String())
			}
			if dir := os.Getenv("XUI_RUNTIME_VERSION_EVIDENCE"); dir != "" {
				for suffix, content := range map[string][]byte{".raw.json": raw, ".get.json": rec.Body.Bytes()} {
					if err := os.WriteFile(filepath.Join(dir, tc.name+suffix), content, 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			if tc.runtimeState == "omitted" {
				if _, present := obs["sing_box_runtime"]; present {
					t.Fatal("invented runtime from legacy instance")
				}
			} else {
				var projected struct {
					Value      map[string]string `json:"value"`
					DurationNS string            `json:"duration_ns"`
					Error      *string           `json:"error"`
				}
				if err := json.Unmarshal(obs["sing_box_runtime"], &projected); err != nil {
					t.Fatalf("runtime not read back: %s: %v", obs["sing_box_runtime"], err)
				}
				var source struct {
					Data struct {
						Runtime struct {
							Duration int64 `json:"duration_ns"`
						} `json:"sing_box"`
					} `json:"data"`
				}
				if err := json.Unmarshal(raw, &source); err != nil {
					t.Fatal(err)
				}
				if projected.DurationNS != strconv.FormatInt(max(source.Data.Runtime.Duration, 0), 10) {
					t.Fatalf("duration changed: %s", projected.DurationNS)
				}
				if tc.runtimeState == "success" {
					if projected.Error != nil || len(projected.Value) != 3 || projected.Value["node_id"] != nodeID || projected.Value["source"] != "sing_box" || projected.Value["core_version"] != fixture.runtime.Version {
						t.Fatalf("incorrect runtime value: %s", obs["sing_box_runtime"])
					}
				} else if projected.Value != nil || projected.Error == nil || *projected.Error != tc.runtimeState {
					t.Fatalf("want %s, got %s", tc.runtimeState, obs["sing_box_runtime"])
				}
			}
			var instance *nodes.ObservationSection[*nodes.ObservedSingBoxInstanceTraffic]
			if err := json.Unmarshal(obs["sing_box_instance_traffic"], &instance); err != nil {
				t.Fatal(err)
			}
			switch tc.instanceState {
			case "missing":
				if string(obs["sing_box_instance_traffic"]) != "null" {
					t.Fatal("old missing instance marker changed")
				}
			case "failed":
				if instance == nil || instance.Value != nil || instance.Error == nil || *instance.Error != "section_failed" {
					t.Fatal("original instance failure changed")
				}
			case "success":
				want := nodes.ObservedSingBoxInstanceTraffic{NodeID: nodeID, Source: singbox.InstanceTrafficSource, CoreVersion: fixture.instance.CoreVersion, ObservedAt: sampledAt,
					UploadBytes: strconv.FormatInt(fixture.instance.UploadBytes, 10), DownloadBytes: strconv.FormatInt(fixture.instance.DownloadBytes, 10)}
				if instance == nil || instance.Error != nil || instance.Value == nil || *instance.Value != want {
					t.Fatalf("independent instance value changed: %s", obs["sing_box_instance_traffic"])
				}
			}
			wantHealth := telemetry.NodeSnapshotStateNotReady
			if tc.healthReady {
				wantHealth = telemetry.NodeSnapshotStateReady
			}
			if latest, err := repo.GetLatest(ctx, nodeID); tc.healthUnavailable {
				if err == nil {
					t.Fatalf("unavailable health became ready/not_ready: %+v", latest)
				}
			} else if err != nil || latest.State != wantHealth || !latest.ObservedAt.Equal(fixture.health.ObservedAt) {
				t.Fatalf("independent health changed: %+v %v", latest, err)
			}
			var businessRows int
			if err := db.QueryRow(`SELECT (SELECT count(*) FROM tasks)+(SELECT count(*) FROM node_drafts)+(SELECT count(*) FROM node_revisions)+(SELECT count(*) FROM client_traffic_usage)+(SELECT count(*) FROM client_contribution_watermarks)+(SELECT count(*) FROM node_quota_policies)+(SELECT count(*) FROM client_quota_policies)`).Scan(&businessRows); err != nil || businessRows != 0 {
				t.Fatalf("unrelated business writes: %d %v", businessRows, err)
			}
			if after, err := repo.GetObservation(ctx, nodeID); err != nil || after == nil || !bytes.Equal(after.Raw, saved.Raw) || !after.ReceivedAt.Equal(saved.ReceivedAt) {
				t.Fatalf("GET changed the saved observation: %v", err)
			}
			t.Logf("runtime=%s instance=%s received=%s (no business writes)", tc.runtimeState, tc.instanceState, saved.ReceivedAt.Format(time.RFC3339Nano))
		})
	}
}
