//go:build linux

package metrics_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/metrics"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func TestBuildNodeSnapshotUsesFiveRealSources(t *testing.T) {
	fixture := newNodeSnapshotFixture(t)

	empty := metrics.BuildNodeSnapshot(context.Background(), fixture.collectors)
	if empty.System.Err != nil || empty.Xray.Err != nil {
		t.Fatalf("F01/F02 outer errors = %v/%v, want nil", empty.System.Err, empty.Xray.Err)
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
	_, notAfter := installNodeSnapshotCertificate(t, fixture.meta, dnsNames)
	persistedInstallations := readNodeSnapshotInstallations(t, fixture.meta)
	metaBefore := readNodeSnapshotMeta(t, fixture.meta)
	countersBefore, err := fixture.counterRepo.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("CounterRepo.List(before) error = %v", err)
	}
	if _, err := fixture.db.Exec("PRAGMA query_only = ON"); err != nil {
		t.Fatalf("enable query_only error = %v", err)
	}

	got := metrics.BuildNodeSnapshot(context.Background(), fixture.collectors)
	if got.System.Err != nil || got.Xray.Err != nil {
		t.Fatalf("F01/F02 outer errors = %v/%v, want nil", got.System.Err, got.Xray.Err)
	}
	if got.System.Value.Kernel == nil && got.System.Value.Unavailable["kernel"] == "" {
		t.Fatalf("system kernel section = %#v, want observation or real unavailable cause", got.System.Value)
	}
	if got.Xray.Value.Runtime == nil && got.Xray.Value.Unavailable["runtime"] == "" {
		t.Fatalf("Xray runtime section = %#v, want observation or real unavailable cause", got.Xray.Value)
	}
	if got.RunningConfig.Err != nil || got.RunningConfig.Value == nil || !reflect.DeepEqual(*got.RunningConfig.Value, wantRunning) {
		t.Fatalf("running config section = %#v, want persisted state", got.RunningConfig)
	}
	if got.Traffic.Err != nil || got.Traffic.Value.Node == nil {
		t.Fatalf("traffic section = %#v, want persisted node contribution", got.Traffic)
	}
	if got.Traffic.Value.Node.InboundTotal != 300 || got.Traffic.Value.Node.OutboundTotal != 180 || got.Traffic.Value.Node.CycleUsage != 40 {
		t.Fatalf("node traffic = %#v, want old cumulative values", got.Traffic.Value.Node)
	}
	if len(got.Traffic.Value.Clients) != 1 || got.Traffic.Value.Clients[0].ScopeID != "client-old" || got.Traffic.Value.Clients[0].UpdatedAt != rows[0].updatedAt {
		t.Fatalf("client traffic = %#v, want old unbound row and timestamp", got.Traffic.Value.Clients)
	}
	if len(got.Traffic.Value.Inbounds) != 1 || len(got.Traffic.Value.Outbounds) != 1 || got.Traffic.Value.Inbounds[0].UpdatedAt != rows[1].updatedAt || got.Traffic.Value.Outbounds[0].UpdatedAt != rows[2].updatedAt {
		t.Fatalf("scoped traffic = %#v, want distinct persisted timestamps", got.Traffic.Value)
	}
	if got.Certificates.Err != nil || len(got.Certificates.Value) != 1 {
		t.Fatalf("certificates section = %#v, want one installed certificate", got.Certificates)
	}
	certificate := got.Certificates.Value[0]
	if certificate.ProfileID != "node-profile" || !reflect.DeepEqual(certificate.DNSNames, dnsNames) || !certificate.NotAfter.Equal(notAfter) || !reflect.DeepEqual(certificate.LastResult, persistedInstallations["node-profile"].LastResult) {
		t.Fatalf("certificate snapshot = %#v, want current PEM facts and persisted result", certificate)
	}

	metaAfter := readNodeSnapshotMeta(t, fixture.meta)
	countersAfter, err := fixture.counterRepo.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("CounterRepo.List(after) error = %v", err)
	}
	if metaAfter != metaBefore || !reflect.DeepEqual(countersAfter, countersBefore) {
		t.Fatalf("BuildNodeSnapshot changed read sources: meta %q/%q counters %#v/%#v", metaBefore, metaAfter, countersBefore, countersAfter)
	}
	assertPositiveSnapshotDurations(t, got)
}

func TestBuildNodeSnapshotPreservesIndependentRealFileAndSQLiteErrors(t *testing.T) {
	fixture := newNodeSnapshotFixture(t)
	if err := fixture.runningRepo.Upsert(stateslots.RunningConfigState{
		RequestedRevisionID: "revision-1",
		RunningRevisionID:   "revision-1",
		CoreType:            "xray",
		CoreVersion:         "26.7.28",
		BinaryPath:          "/usr/bin/xray",
		ConfigPath:          "/etc/xui/config.json",
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}); err != nil {
		t.Fatalf("RunningConfigRepo.Upsert() error = %v", err)
	}
	if _, err := fixture.counterRepo.AddDelta(counters.TrafficScope{Type: "node", ID: fixture.nodeID}, counters.TrafficDelta{Uplink: 1, Downlink: 2}, 3, 4, 5, "boot"); err != nil {
		t.Fatalf("CounterRepo.AddDelta() error = %v", err)
	}
	targetCertificatePath, _ := installNodeSnapshotCertificate(t, fixture.meta, []string{"node.example.test"})
	if err := os.Remove(targetCertificatePath); err != nil {
		t.Fatalf("Remove(installed certificate) error = %v", err)
	}

	fileFailure := metrics.BuildNodeSnapshot(context.Background(), fixture.collectors)
	if fileFailure.System.Err != nil || fileFailure.Xray.Err != nil {
		t.Fatalf("F01/F02 outer errors = %v/%v, want nil", fileFailure.System.Err, fileFailure.Xray.Err)
	}
	if fileFailure.RunningConfig.Err != nil || fileFailure.RunningConfig.Value == nil {
		t.Fatalf("running config success section = %#v, want retained", fileFailure.RunningConfig)
	}
	if fileFailure.Traffic.Err != nil || fileFailure.Traffic.Value.Node == nil {
		t.Fatalf("traffic success section = %#v, want retained", fileFailure.Traffic)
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
	databaseFailure := metrics.BuildNodeSnapshot(context.Background(), fixture.collectors)
	if databaseFailure.System.Err != nil || databaseFailure.Xray.Err != nil {
		t.Fatalf("F01/F02 outer errors = %v/%v, want nil", databaseFailure.System.Err, databaseFailure.Xray.Err)
	}
	if databaseFailure.RunningConfig.Err != nil || databaseFailure.RunningConfig.Value == nil {
		t.Fatalf("node_meta drop running config = %#v, want independent success", databaseFailure.RunningConfig)
	}
	if databaseFailure.Traffic.Err != nil || databaseFailure.Traffic.Value.Node == nil {
		t.Fatalf("node_meta drop traffic = %#v, want independent success", databaseFailure.Traffic)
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

func TestBuildNodeSnapshotCallsCollectorsOnceInOrderWithIndependentDurations(t *testing.T) {
	ctx := context.WithValue(context.Background(), snapshotContextKey{}, "exact")
	var order []string
	var seenContext context.Context
	wantSystemUnavailable := map[string]string{"marker": "system"}
	wantXrayUnavailable := map[string]string{"marker": "xray"}
	wantSystem := metrics.SystemMetrics{Unavailable: wantSystemUnavailable}
	wantXray := metrics.XrayMetrics{Unavailable: wantXrayUnavailable}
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
			order = append(order, "system")
			time.Sleep(10 * time.Millisecond)
			return wantSystem
		},
		Xray: func(got context.Context) metrics.XrayMetrics {
			seenContext = got
			order = append(order, "xray")
			time.Sleep(100 * time.Millisecond)
			return wantXray
		},
		RunningConfig: func() (*stateslots.RunningConfigState, error) {
			order = append(order, "running")
			time.Sleep(10 * time.Millisecond)
			return wantRunning, wantRunningErr
		},
		Traffic: func() (trafficcontract.TrafficContributionSnapshot, error) {
			order = append(order, "traffic")
			time.Sleep(10 * time.Millisecond)
			return wantTraffic, wantTrafficErr
		},
		Certificates: func() ([]cert.CertificateSnapshot, error) {
			order = append(order, "certificates")
			time.Sleep(10 * time.Millisecond)
			return wantCertificates, wantCertificateErr
		},
	}

	got := metrics.BuildNodeSnapshot(ctx, collectors)
	if !reflect.DeepEqual(order, []string{"system", "xray", "running", "traffic", "certificates"}) {
		t.Fatalf("collector order = %#v, want F01 through F05", order)
	}
	if seenContext != ctx {
		t.Fatalf("Xray context = %p, want exact %p", seenContext, ctx)
	}
	if got.System.Err != nil || got.Xray.Err != nil {
		t.Fatalf("F01/F02 outer errors = %v/%v, want nil", got.System.Err, got.Xray.Err)
	}
	if got.RunningConfig.Value != wantRunning || got.RunningConfig.Err != wantRunningErr {
		t.Fatalf("running section = %#v, want value/error identity", got.RunningConfig)
	}
	if got.Traffic.Value.Node != wantTrafficNode || &got.Traffic.Value.Clients[0] != &wantTrafficClients[0] || got.Traffic.Err != wantTrafficErr {
		t.Fatalf("traffic section = %#v, want DTO/error identity", got.Traffic)
	}
	if &got.Certificates.Value[0] != &wantCertificates[0] || &got.Certificates.Value[0].DNSNames[0] != &wantCertificates[0].DNSNames[0] || got.Certificates.Err != wantCertificateErr {
		t.Fatalf("certificate section = %#v, want slice/error identity", got.Certificates)
	}
	wantSystemUnavailable["after"] = "retained"
	wantXrayUnavailable["after"] = "retained"
	if got.System.Value.Unavailable["after"] != "retained" || got.Xray.Value.Unavailable["after"] != "retained" {
		t.Fatal("system/xray map values were copied instead of retained")
	}
	if got.RunningConfig.Duration >= got.Xray.Duration/2 || got.Traffic.Duration >= got.Xray.Duration/2 || got.Certificates.Duration >= got.Xray.Duration/2 {
		t.Fatalf("section durations = system=%s xray=%s running=%s traffic=%s certs=%s, want per-call durations rather than whole-build elapsed time", got.System.Duration, got.Xray.Duration, got.RunningConfig.Duration, got.Traffic.Duration, got.Certificates.Duration)
	}
	if got.Xray.Duration < 50*time.Millisecond {
		t.Fatalf("Xray duration = %s, want deliberate long independent call duration", got.Xray.Duration)
	}
}

type nodeSnapshotFixture struct {
	db          *sql.DB
	nodeID      string
	meta        *statecore.MetaRepository
	runningRepo *stateslots.RunningConfigRepo
	counterRepo *counters.CounterRepo
	collectors  metrics.NodeSnapshotCollectors
}

func newNodeSnapshotFixture(t *testing.T) nodeSnapshotFixture {
	t.Helper()
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB() error = %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}

	const configuredNodeID = "node-snapshot"
	meta := statecore.NewMetaRepository(db)
	if err := meta.SetMeta(statecore.NodeIDMetaKey, configuredNodeID); err != nil {
		t.Fatalf("SetMeta(node.id) error = %v", err)
	}
	stableNodeID, err := meta.GetMeta(statecore.NodeIDMetaKey)
	if err != nil {
		t.Fatalf("GetMeta(node.id) error = %v", err)
	}
	if stableNodeID != configuredNodeID {
		t.Fatalf("GetMeta(node.id) = %q, want %q", stableNodeID, configuredNodeID)
	}
	runningRepo := stateslots.NewRunningConfigRepo(db)
	runningService := nodeslots.NewRunningConfigService(runningRepo)
	counterRepo := counters.NewCounterRepo(db)
	trafficCollector := metrics.NewTrafficSnapshotCollector(nodetraffic.NewTrafficSnapshotter(stableNodeID, counterRepo))
	certificateCollector := metrics.NewCertificateSnapshotCollector(cert.NewCertificateSnapshotReader(meta))

	return nodeSnapshotFixture{
		db:          db,
		nodeID:      stableNodeID,
		meta:        meta,
		runningRepo: runningRepo,
		counterRepo: counterRepo,
		collectors: metrics.NodeSnapshotCollectors{
			System:        metrics.CollectSystemMetrics,
			Xray:          metrics.NewXrayMetricsCollector().CollectXrayMetrics,
			RunningConfig: metrics.NewRunningConfigSnapshotCollector(runningService).CollectRunningConfigSnapshot,
			Traffic:       trafficCollector.CollectTrafficSnapshot,
			Certificates:  certificateCollector.CollectCertificateSnapshot,
		},
	}
}

func installNodeSnapshotCertificate(t *testing.T, meta *statecore.MetaRepository, dnsNames []string) (string, time.Time) {
	t.Helper()
	certificatePEM, privateKeyPEM, notAfter := certificateSnapshotMaterial(t, dnsNames)
	root := t.TempDir()
	candidateCertificatePath := filepath.Join(root, "candidate.pem")
	candidatePrivateKeyPath := filepath.Join(root, "candidate.key")
	targetCertificatePath := filepath.Join(root, "installed.pem")
	targetPrivateKeyPath := filepath.Join(root, "installed.key")
	writeCertificateSnapshotFile(t, candidateCertificatePath, certificatePEM, 0o600)
	writeCertificateSnapshotFile(t, candidatePrivateKeyPath, privateKeyPEM, 0o600)
	if err := cert.NewCertificateInstaller(meta).InstallCertificateFiles(cert.InstallCertificateInput{
		ProfileID:             "node-profile",
		ExpectedDomains:       dnsNames,
		CertificatePath:       candidateCertificatePath,
		PrivateKeyPath:        candidatePrivateKeyPath,
		TargetCertificatePath: targetCertificatePath,
		TargetPrivateKeyPath:  targetPrivateKeyPath,
		Recovery:              &cert.InstallationRecovery{},
	}); err != nil {
		t.Fatalf("InstallCertificateFiles() error = %v", err)
	}
	return targetCertificatePath, notAfter
}

func readNodeSnapshotMeta(t *testing.T, meta *statecore.MetaRepository) string {
	t.Helper()
	raw, err := meta.GetMeta(cert.CertificateInstallationsMetaKey)
	if err != nil {
		t.Fatalf("GetMeta(cert.installations) error = %v", err)
	}
	return raw
}

func readNodeSnapshotInstallations(t *testing.T, meta *statecore.MetaRepository) cert.CertificateInstallations {
	t.Helper()
	var installations cert.CertificateInstallations
	if err := json.Unmarshal([]byte(readNodeSnapshotMeta(t, meta)), &installations); err != nil {
		t.Fatalf("decode cert.installations error = %v", err)
	}
	return installations
}

func assertPositiveSnapshotDurations(t *testing.T, snapshot metrics.NodeSnapshot) {
	t.Helper()
	if snapshot.System.Duration <= 0 || snapshot.Xray.Duration <= 0 || snapshot.RunningConfig.Duration <= 0 || snapshot.Traffic.Duration <= 0 || snapshot.Certificates.Duration <= 0 {
		t.Fatalf("snapshot durations = system=%s xray=%s running=%s traffic=%s certs=%s, want all positive", snapshot.System.Duration, snapshot.Xray.Duration, snapshot.RunningConfig.Duration, snapshot.Traffic.Duration, snapshot.Certificates.Duration)
	}
}

type snapshotContextKey struct{}
