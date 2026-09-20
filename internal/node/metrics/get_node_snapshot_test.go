//go:build linux

package metrics_test

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func TestGetNodeSnapshotUsesFiveRealSourcesAcrossObservations(t *testing.T) {
	fixture := newNodeSnapshotFixture(t)
	service := metrics.NewNodeSnapshotService(fixture.collectors)

	empty := service.GetNodeSnapshot(context.Background())
	if empty.System.Err != nil || empty.Xray.Err != nil {
		t.Fatalf("empty F01/F02 outer errors = %v/%v, want nil", empty.System.Err, empty.Xray.Err)
	}
	if empty.RunningConfig.Value != nil || empty.RunningConfig.Err != nil {
		t.Fatalf("empty running config = %#v, want nil,nil", empty.RunningConfig)
	}
	if empty.Traffic.Err != nil || empty.Traffic.Value.Node != nil || empty.Traffic.Value.Clients == nil || empty.Traffic.Value.Inbounds == nil || empty.Traffic.Value.Outbounds == nil {
		t.Fatalf("empty traffic = %#v, want nil node and nonnil empty slices", empty.Traffic)
	}
	if empty.Certificates.Err != nil || empty.Certificates.Value == nil || len(empty.Certificates.Value) != 0 {
		t.Fatalf("empty certificates = %#v, want nonnil empty slice,nil", empty.Certificates)
	}

	wantRunning := stateslots.RunningConfigState{
		RequestedRevisionID: "revision-1",
		RunningRevisionID:   "revision-1",
		CoreType:            "xray",
		CoreVersion:         "26.7.28",
		BinaryPath:          "/usr/bin/xray",
		ConfigPath:          "/etc/xui/config.json",
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}
	if err := fixture.runningRepo.Upsert(wantRunning); err != nil {
		t.Fatalf("RunningConfigRepo.Upsert() error = %v", err)
	}

	rows := []struct {
		scope     counters.TrafficScope
		delta     counters.TrafficDelta
		cycle     int64
		rawUp     int64
		rawDown   int64
		bootID    string
		updatedAt time.Time
	}{
		{scope: counters.TrafficScope{Type: "client", ID: "client-old"}, delta: counters.TrafficDelta{Uplink: 100, Downlink: 60}, cycle: 20, rawUp: 101, rawDown: 61, bootID: "boot-client", updatedAt: time.Date(2020, 1, 1, 12, 0, 1, 1, time.UTC)},
		{scope: counters.TrafficScope{Type: "inbound", ID: "inbound-a"}, delta: counters.TrafficDelta{Uplink: 30, Downlink: 40}, cycle: 5, rawUp: 31, rawDown: 41, bootID: "boot-inbound", updatedAt: time.Date(2020, 1, 1, 12, 0, 2, 2, time.UTC)},
		{scope: counters.TrafficScope{Type: "outbound", ID: "outbound-a"}, delta: counters.TrafficDelta{Uplink: 50, Downlink: 70}, cycle: 6, rawUp: 51, rawDown: 71, bootID: "boot-outbound", updatedAt: time.Date(2020, 1, 1, 12, 0, 3, 3, time.UTC)},
		{scope: counters.TrafficScope{Type: "node", ID: fixture.nodeID}, delta: counters.TrafficDelta{Uplink: 300, Downlink: 180}, cycle: 40, rawUp: 301, rawDown: 181, bootID: "boot-node", updatedAt: time.Date(2020, 1, 1, 12, 0, 4, 4, time.UTC)},
	}
	for _, row := range rows {
		if _, err := fixture.counterRepo.AddDelta(row.scope, row.delta, row.cycle, row.rawUp, row.rawDown, row.bootID); err != nil {
			t.Fatalf("CounterRepo.AddDelta(%s/%s) error = %v", row.scope.Type, row.scope.ID, err)
		}
		setCounterUpdatedAt(t, fixture.db, row.scope.Type, row.scope.ID, row.updatedAt)
	}

	dnsNames := []string{"node.example.test", "alias.node.example.test"}
	targetCertificatePath, notAfter := installNodeSnapshotCertificate(t, fixture.meta, dnsNames)
	persistedInstallations := readNodeSnapshotInstallations(t, fixture.meta)
	metaBefore := readNodeSnapshotMeta(t, fixture.meta)
	countersBefore, err := fixture.counterRepo.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("CounterRepo.List(before) error = %v", err)
	}
	if _, err := fixture.db.Exec("PRAGMA query_only = ON"); err != nil {
		t.Fatalf("enable query_only error = %v", err)
	}

	populated := service.GetNodeSnapshot(context.Background())
	if populated.System.Err != nil || populated.Xray.Err != nil {
		t.Fatalf("populated F01/F02 outer errors = %v/%v, want nil", populated.System.Err, populated.Xray.Err)
	}
	if populated.System.Value.Kernel == nil && populated.System.Value.Unavailable["kernel"] == "" {
		t.Fatalf("system kernel section = %#v, want observation or real unavailable cause", populated.System.Value)
	}
	if populated.Xray.Value.Runtime == nil && populated.Xray.Value.Unavailable["runtime"] == "" {
		t.Fatalf("Xray runtime section = %#v, want observation or real unavailable cause", populated.Xray.Value)
	}
	if populated.RunningConfig.Err != nil || populated.RunningConfig.Value == nil || !reflect.DeepEqual(*populated.RunningConfig.Value, wantRunning) {
		t.Fatalf("populated running config = %#v, want persisted state", populated.RunningConfig)
	}
	if populated.Traffic.Err != nil || populated.Traffic.Value.Node == nil {
		t.Fatalf("populated traffic = %#v, want persisted node contribution", populated.Traffic)
	}
	if populated.Traffic.Value.Node.InboundTotal != 300 || populated.Traffic.Value.Node.OutboundTotal != 180 || populated.Traffic.Value.Node.CycleUsage != 40 {
		t.Fatalf("populated node traffic = %#v, want old cumulative values", populated.Traffic.Value.Node)
	}
	if len(populated.Traffic.Value.Clients) != 1 || populated.Traffic.Value.Clients[0].ScopeID != "client-old" || populated.Traffic.Value.Clients[0].UpdatedAt != rows[0].updatedAt {
		t.Fatalf("populated client traffic = %#v, want old unbound row and timestamp", populated.Traffic.Value.Clients)
	}
	if len(populated.Traffic.Value.Inbounds) != 1 || len(populated.Traffic.Value.Outbounds) != 1 || populated.Traffic.Value.Inbounds[0].UpdatedAt != rows[1].updatedAt || populated.Traffic.Value.Outbounds[0].UpdatedAt != rows[2].updatedAt {
		t.Fatalf("populated scoped traffic = %#v, want distinct persisted timestamps", populated.Traffic.Value)
	}
	if populated.Certificates.Err != nil || len(populated.Certificates.Value) != 1 {
		t.Fatalf("populated certificates = %#v, want one installed certificate", populated.Certificates)
	}
	certificate := populated.Certificates.Value[0]
	if certificate.ProfileID != "node-profile" || certificate.CertificatePath != targetCertificatePath || !reflect.DeepEqual(certificate.DNSNames, dnsNames) || !certificate.NotAfter.Equal(notAfter) || !reflect.DeepEqual(certificate.LastResult, persistedInstallations["node-profile"].LastResult) {
		t.Fatalf("populated certificate = %#v, want current PEM facts and persisted result", certificate)
	}
	metaAfter := readNodeSnapshotMeta(t, fixture.meta)
	countersAfter, err := fixture.counterRepo.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("CounterRepo.List(after) error = %v", err)
	}
	if metaAfter != metaBefore || !reflect.DeepEqual(countersAfter, countersBefore) {
		t.Fatalf("service changed read sources: meta %q/%q counters %#v/%#v", metaBefore, metaAfter, countersBefore, countersAfter)
	}
	assertPositiveSnapshotDurations(t, populated)

	if _, err := fixture.db.Exec("PRAGMA query_only = OFF"); err != nil {
		t.Fatalf("disable query_only error = %v", err)
	}
	if err := os.Remove(targetCertificatePath); err != nil {
		t.Fatalf("Remove(installed certificate) error = %v", err)
	}
	fileFailure := service.GetNodeSnapshot(context.Background())
	if fileFailure.RunningConfig.Err != nil || fileFailure.RunningConfig.Value == nil || fileFailure.Traffic.Err != nil || fileFailure.Traffic.Value.Node == nil {
		t.Fatalf("file failure independent sections = running=%#v traffic=%#v, want retained successes", fileFailure.RunningConfig, fileFailure.Traffic)
	}
	if fileFailure.Certificates.Value != nil {
		t.Fatalf("missing PEM value = %#v, want nil", fileFailure.Certificates.Value)
	}
	var fileSnapshotErr *cert.CertificateSnapshotError
	if !errors.As(fileFailure.Certificates.Err, &fileSnapshotErr) || fileSnapshotErr.Step != "read" || !errors.Is(fileFailure.Certificates.Err, os.ErrNotExist) {
		t.Fatalf("missing PEM error = %v, want typed read/os.ErrNotExist", fileFailure.Certificates.Err)
	}

	if _, err := fixture.db.Exec("DROP TABLE node_meta"); err != nil {
		t.Fatalf("DROP TABLE node_meta error = %v", err)
	}
	databaseFailure := service.GetNodeSnapshot(context.Background())
	if databaseFailure.RunningConfig.Err != nil || databaseFailure.RunningConfig.Value == nil || databaseFailure.Traffic.Err != nil || databaseFailure.Traffic.Value.Node == nil {
		t.Fatalf("database failure independent sections = running=%#v traffic=%#v, want retained successes", databaseFailure.RunningConfig, databaseFailure.Traffic)
	}
	if databaseFailure.Certificates.Value != nil {
		t.Fatalf("node_meta drop certificate value = %#v, want nil", databaseFailure.Certificates.Value)
	}
	var databaseSnapshotErr *cert.CertificateSnapshotError
	var sqliteErr *sqlite.Error
	if !errors.As(databaseFailure.Certificates.Err, &databaseSnapshotErr) || databaseSnapshotErr.Step != "meta" || !errors.As(databaseFailure.Certificates.Err, &sqliteErr) || sqliteErr == nil || sqliteErr.Code() != sqlite3.SQLITE_ERROR {
		t.Fatalf("node_meta drop certificate error = %v, want typed meta error with SQLITE_ERROR cause", databaseFailure.Certificates.Err)
	}
}

func TestGetNodeSnapshotBindsWithoutSamplingAndPreservesDelegatedIdentity(t *testing.T) {
	ctxOne := context.WithValue(context.Background(), snapshotContextKey{}, "one")
	ctxTwo := context.WithValue(context.Background(), snapshotContextKey{}, "two")
	var order []string
	var contexts []context.Context
	var systemCalls, xrayCalls, runningCalls, trafficCalls, certificateCalls int
	wantSystem := metrics.SystemMetrics{Unavailable: map[string]string{"system": "unavailable"}}
	wantXray := metrics.XrayMetrics{Unavailable: map[string]string{"xray": "unavailable"}}
	wantRunning := &stateslots.RunningConfigState{RunningRevisionID: "revision-1"}
	wantTrafficNode := &trafficcontract.NodeTrafficObservation{InboundTotal: 1}
	wantTrafficClients := []trafficcontract.DirectionalTrafficObservation{{ScopeID: "client-a"}}
	wantTraffic := trafficcontract.TrafficContributionSnapshot{Node: wantTrafficNode, Clients: wantTrafficClients}
	wantCertificates := []cert.CertificateSnapshot{{ProfileID: "profile-a", DNSNames: []string{"example.test"}}}
	wantRunningErr := errors.New("running config failed")
	wantTrafficErr := errors.New("traffic failed")
	wantCertificateErr := errors.New("certificate failed")

	collectors := metrics.NodeSnapshotCollectors{
		System: func() metrics.SystemMetrics {
			systemCalls++
			order = append(order, "system")
			return wantSystem
		},
		Xray: func(ctx context.Context) metrics.XrayMetrics {
			xrayCalls++
			contexts = append(contexts, ctx)
			order = append(order, "xray")
			return wantXray
		},
		RunningConfig: func() (*stateslots.RunningConfigState, error) {
			runningCalls++
			order = append(order, "running")
			return wantRunning, wantRunningErr
		},
		Traffic: func() (trafficcontract.TrafficContributionSnapshot, error) {
			trafficCalls++
			order = append(order, "traffic")
			return wantTraffic, wantTrafficErr
		},
		Certificates: func() ([]cert.CertificateSnapshot, error) {
			certificateCalls++
			order = append(order, "certificates")
			return wantCertificates, wantCertificateErr
		},
	}

	service := metrics.NewNodeSnapshotService(collectors)
	if systemCalls != 0 || xrayCalls != 0 || runningCalls != 0 || trafficCalls != 0 || certificateCalls != 0 {
		t.Fatalf("constructor sampled collectors: system=%d xray=%d running=%d traffic=%d certificates=%d", systemCalls, xrayCalls, runningCalls, trafficCalls, certificateCalls)
	}

	first := service.GetNodeSnapshot(ctxOne)
	second := service.GetNodeSnapshot(ctxTwo)
	if !reflect.DeepEqual(order, []string{"system", "xray", "running", "traffic", "certificates", "system", "xray", "running", "traffic", "certificates"}) {
		t.Fatalf("collector order = %#v, want two F01 through F05 observations", order)
	}
	if systemCalls != 2 || xrayCalls != 2 || runningCalls != 2 || trafficCalls != 2 || certificateCalls != 2 {
		t.Fatalf("collector calls = system=%d xray=%d running=%d traffic=%d certificates=%d, want two each", systemCalls, xrayCalls, runningCalls, trafficCalls, certificateCalls)
	}
	if len(contexts) != 2 || contexts[0] != ctxOne || contexts[1] != ctxTwo {
		t.Fatalf("Xray contexts = %#v, want exact changing caller contexts", contexts)
	}

	for name, snapshot := range map[string]metrics.NodeSnapshot{"first": first, "second": second} {
		if snapshot.System.Value.Unavailable["system"] != "unavailable" || snapshot.Xray.Value.Unavailable["xray"] != "unavailable" {
			t.Fatalf("%s system/Xray values = %#v/%#v, want original maps", name, snapshot.System.Value, snapshot.Xray.Value)
		}
		if snapshot.RunningConfig.Value != wantRunning || snapshot.RunningConfig.Err != wantRunningErr {
			t.Fatalf("%s running section = %#v, want original value/error identity", name, snapshot.RunningConfig)
		}
		if snapshot.Traffic.Value.Node != wantTrafficNode || &snapshot.Traffic.Value.Clients[0] != &wantTrafficClients[0] || snapshot.Traffic.Err != wantTrafficErr {
			t.Fatalf("%s traffic section = %#v, want original DTO/value/error identity", name, snapshot.Traffic)
		}
		if &snapshot.Certificates.Value[0] != &wantCertificates[0] || &snapshot.Certificates.Value[0].DNSNames[0] != &wantCertificates[0].DNSNames[0] || snapshot.Certificates.Err != wantCertificateErr {
			t.Fatalf("%s certificate section = %#v, want original DTO/value/error identity", name, snapshot.Certificates)
		}
	}
	wantSystem.Unavailable["after"] = "retained"
	wantXray.Unavailable["after"] = "retained"
	if first.System.Value.Unavailable["after"] != "retained" || second.System.Value.Unavailable["after"] != "retained" || first.Xray.Value.Unavailable["after"] != "retained" || second.Xray.Value.Unavailable["after"] != "retained" {
		t.Fatal("system/Xray maps were copied instead of retained")
	}
}
