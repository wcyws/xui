//go:build linux

package telemetry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	nodehttp "github.com/wcyws/xui/internal/controller/httpapi/nodes"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	core "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/controller/store/snapshots"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/ipc/common"
	ipc "github.com/wcyws/xui/internal/node/ipc/telemetry"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/singbox"
	"github.com/wcyws/xui/internal/node/state/slots"
)

func TestSingBoxInstanceTrafficSavedDetail(t *testing.T) {
	const nodeID = "instance-2279"
	const key = "sing_box_instance_traffic"
	ctx := context.Background()
	db := openSnapshotControllerDB(t)
	seedSnapshotNode(t, db, nodeID)
	tx := core.NewTransactor(db)
	repo := snapshots.NewRepository(db, tx)
	ingester := &pollSnapshotIngester{}
	runner := &pollSnapshotRunner{}
	store := telemetry.NewNodeSnapshotStore(ingester)
	poller := telemetry.NewCompleteNodeSnapshotPoller(runner, store, repo)
	routes := http.NewServeMux()
	detail := nodes.NewNodeDetailReader(storenodes.NewRepository(db, tx), telemetry.NewSavedObservationViewReader(repo))
	routes.Handle("GET /api/v1/nodes/{id}", nodehttp.NewGetHandler(detail))

	build := func(singBox bool, value *singbox.InstanceTraffic, sampleErr error) []byte {
		t.Helper()
		collectors := metrics.NodeSnapshotCollectors{
			System:        func() metrics.SystemMetrics { return metrics.SystemMetrics{} },
			Xray:          func(context.Context) metrics.XrayMetrics { return metrics.XrayMetrics{} },
			RunningConfig: func() (*slots.RunningConfigState, error) { return nil, nil },
			Traffic: func() (trafficcontract.TrafficContributionSnapshot, error) {
				return trafficcontract.TrafficContributionSnapshot{}, errors.New("sing_box.traffic_unavailable")
			},
			Certificates: func() ([]cert.CertificateSnapshot, error) { return nil, nil },
		}
		runtimeCalls, sampleCalls := 0, 0
		if singBox {
			collectors.SingBox = func(context.Context) (singbox.Runtime, error) {
				runtimeCalls++
				return singbox.Runtime{Version: "1.14.4", BootID: "synthetic-boot-2279"}, nil
			}
		}
		if value != nil || sampleErr != nil {
			collectors.SingBoxInstanceTraffic = func(_ context.Context, runtime singbox.Runtime) (*singbox.InstanceTraffic, error) {
				sampleCalls++
				if runtime.BootID != "synthetic-boot-2279" {
					t.Error("sample did not receive this snapshot's verified runtime")
				}
				return value, sampleErr
			}
		}
		registry := common.NewCommandRegistry()
		if err := registry.RegisterCommand(ipc.CommandSnapshot, ipc.NewSnapshotHandler(metrics.NewNodeSnapshotService(collectors))); err != nil {
			t.Fatal(err)
		}
		raw := runParserSnapshotCommand(t, registry, "instance-fixture")
		if singBox && runtimeCalls != 1 || (value != nil || sampleErr != nil) && sampleCalls != 1 {
			t.Fatalf("unexpected calls: runtime=%d sample=%d", runtimeCalls, sampleCalls)
		}
		return raw
	}
	request := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/nodes/"+nodeID, nil))
		return rec
	}
	read := func(received time.Time) map[string]json.RawMessage {
		t.Helper()
		rec := request()
		var result struct {
			Data struct {
				Observation map[string]json.RawMessage
			}
		}
		body := rec.Body.Bytes()
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" ||
			json.Unmarshal(body, &result) != nil || bytes.Contains(body, []byte("boot_id")) ||
			bytes.Contains(body, []byte("synthetic-boot-2279")) || bytes.Contains(body, []byte("synthetic-private-cause")) {
			t.Fatalf("GET did not return a safe saved observation: %d %s", rec.Code, body)
		}
		obs := result.Data.Observation
		if string(obs["received_at"]) != strconv.Quote(received.Format(time.RFC3339Nano)) || !bytes.Contains(obs["traffic"], []byte("section_failed")) {
			t.Fatalf("lost independent receive time or traffic error: %s", body)
		}
		return obs
	}

	firstAt := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	received := firstAt.Add(3 * time.Second)
	sample := &singbox.InstanceTraffic{
		NodeID: nodeID, Source: singbox.InstanceTrafficSource, CoreVersion: "1.14.4", BootID: "synthetic-boot-2279",
		ObservedAt: firstAt, UploadBytes: 244, DownloadBytes: 11387,
	}
	raw := build(true, sample, nil)
	runner.result = sshtransport.CommandResult{Stdout: raw}
	_, err := poller.PollNode(ctx, nodeID)
	if err == nil || !strings.Contains(err.Error(), "sing_box.traffic_unavailable") ||
		runner.nodeID != nodeID || runner.command != "xnode snapshot --json" || runner.stdin != nil || ingester.calls != 0 {
		t.Fatalf("poll must independently retain the snapshot and the traffic failure: %v", err)
	}
	saved, err := repo.GetObservation(ctx, nodeID)
	if err != nil || saved == nil || !bytes.Equal(saved.Raw, raw) {
		t.Fatalf("poll did not save the original bytes: %v, %v", saved, err)
	}
	if !bytes.Contains(read(saved.ReceivedAt)[key], []byte("\"upload_bytes\":\"244\"")) {
		t.Fatal("the original poll observation did not reach the detail GET")
	}
	// Set the independent receive times through the same repository, after
	// proving the production poll stores the original command bytes.
	save := func(record []byte, at time.Time) {
		t.Helper()
		if err := repo.UpsertObservation(ctx, telemetry.SavedNodeObservation{NodeID: nodeID, ReceivedAt: at, Raw: record}); err != nil {
			t.Fatal(err)
		}
	}
	assertSample := func(at time.Time, upload, download string) {
		t.Helper()
		receive := at.Add(3 * time.Second)
		obs := read(receive)
		var section nodes.ObservationSection[*nodes.ObservedSingBoxInstanceTraffic]
		if err := json.Unmarshal(obs[key], &section); err != nil || section.Value == nil || section.Error != nil {
			t.Fatalf("sample section: %s, %v", obs[key], err)
		}
		want := nodes.ObservedSingBoxInstanceTraffic{NodeID: nodeID, Source: "sing-box.clash.connections",
			CoreVersion: "1.14.4", ObservedAt: at, UploadBytes: upload, DownloadBytes: download}
		if *section.Value != want {
			t.Fatalf("GET sample = %+v, want %+v", section.Value, want)
		}
		t.Logf("GET upload=%s download=%s sampled=%s received=%s", upload, download, at.Format(time.RFC3339Nano), receive.Format(time.RFC3339Nano))
	}
	save(raw, received)
	assertSample(firstAt, "244", "11387")
	sample.ObservedAt, sample.UploadBytes, sample.DownloadBytes = firstAt.Add(30*time.Second), 57472, 150943
	save(build(true, sample, nil), received.Add(30*time.Second))
	assertSample(sample.ObservedAt, "57472", "150943")

	runner.err = errors.New("no new snapshot")
	if _, err := poller.PollNode(ctx, nodeID); err == nil {
		t.Fatal("poll unexpectedly received a snapshot")
	}
	assertSample(sample.ObservedAt, "57472", "150943")
	runner.err = nil
	sample.NodeID = "other-node"
	wrong := build(true, sample, nil)
	runner.result = sshtransport.CommandResult{Stdout: wrong}
	if _, err := poller.PollNode(ctx, nodeID); err == nil || !strings.Contains(err.Error(), "sing-box instance traffic target mismatch") {
		t.Fatalf("wrong-target poll accepted: %v", err)
	}
	assertSample(sample.ObservedAt, "57472", "150943")
	sample.NodeID = nodeID

	sample.ObservedAt, sample.UploadBytes, sample.DownloadBytes = firstAt.Add(time.Minute), 0, 0
	save(build(true, sample, nil), sample.ObservedAt.Add(3*time.Second))
	assertSample(sample.ObservedAt, "0", "0")
	sample.ObservedAt = sample.ObservedAt.Add(30*time.Second + 123456789*time.Nanosecond)
	sample.UploadBytes, sample.DownloadBytes = 9007199254740993, 9223372036854775807
	save(build(true, sample, nil), sample.ObservedAt.Add(3*time.Second))
	assertSample(sample.ObservedAt, "9007199254740993", "9223372036854775807")

	received = firstAt.Add(2 * time.Minute)
	installOnlySample := *sample
	installOnlySample.CoreVersion = "1.14.3"
	for _, test := range []struct {
		raw     []byte
		present bool
		state   string
	}{
		{build(false, nil, nil), false, ""},
		{build(true, nil, nil), true, "null"},
		{build(true, sample, errors.New("synthetic-private-cause")), true, "section_failed"},
		{build(true, &installOnlySample, nil), true, "section_failed"},
		{bytes.Replace(build(true, sample, nil), []byte(",\"download_bytes\":9223372036854775807"), nil, 1), true, "section_failed"},
		{bytes.Replace(build(true, sample, nil), []byte("2030-01-02T03:05:35.123456789Z"), []byte("2030-02-30T03:05:35Z"), 1), true, "section_failed"},
	} {
		received = received.Add(time.Second)
		save(test.raw, received)
		section, present := read(received)[key]
		if present != test.present || !bytes.Contains(section, []byte(test.state)) {
			t.Fatalf("optional section = %s, present=%t, want %q, present=%t", section, present, test.state, test.present)
		}
		if test.state == "section_failed" && !bytes.Contains(section, []byte("\"value\":null")) {
			t.Fatalf("failed section displayed values: %s", section)
		}
	}
	save(wrong, received.Add(time.Second))
	if rec := request(); rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "other-node") {
		t.Fatalf("wrong-target GET accepted or exposed its source: %d %s", rec.Code, rec.Body.String())
	}
}
