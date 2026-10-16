//go:build linux

package telemetry_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/ipc/common"
	"github.com/wcyws/xui/internal/node/ipc/telemetry"
	"github.com/wcyws/xui/internal/node/metrics"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func TestSnapshotHandlerPreservesTypedValuesErrorsAndDurations(t *testing.T) {
	type contextKey string
	ctx := context.WithValue(context.Background(), contextKey("request"), "exact")
	wantSystem := metrics.SystemMetrics{Unavailable: map[string]string{"kernel": "not available"}}
	wantXray := metrics.XrayMetrics{Unavailable: map[string]string{"runtime": "not available"}}
	wantRunning := &stateslots.RunningConfigState{RunningRevisionID: "running-1"}
	wantTraffic := trafficcontract.TrafficContributionSnapshot{
		Node:    &trafficcontract.NodeTrafficObservation{InboundTotal: 11},
		Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: "client-1"}},
	}
	wantCertificates := []cert.CertificateSnapshot{{ProfileID: "profile-1", DNSNames: []string{"node.example.test"}}}
	wantRunningErr := errors.New("running source failed")
	wantTrafficErr := errors.New("")
	wantCertificateErr := errors.New("certificate source failed")
	wantSnapshot := metrics.NodeSnapshot{
		System: metrics.SnapshotSection[metrics.SystemMetrics]{
			Value:    wantSystem,
			Duration: 17 * time.Nanosecond,
		},
		Xray: metrics.SnapshotSection[metrics.XrayMetrics]{
			Value:    wantXray,
			Duration: 2*time.Second + 9*time.Nanosecond,
		},
		RunningConfig: metrics.SnapshotSection[*stateslots.RunningConfigState]{
			Value:    wantRunning,
			Duration: 31 * time.Nanosecond,
			Err:      wantRunningErr,
		},
		Traffic: metrics.SnapshotSection[trafficcontract.TrafficContributionSnapshot]{
			Value:    wantTraffic,
			Duration: 43 * time.Nanosecond,
			Err:      wantTrafficErr,
		},
		Certificates: metrics.SnapshotSection[[]cert.CertificateSnapshot]{
			Value:    wantCertificates,
			Duration: 59 * time.Nanosecond,
			Err:      wantCertificateErr,
		},
	}
	var calls int
	provider := snapshotProviderFunc(func(got context.Context) metrics.NodeSnapshot {
		calls++
		if got != ctx {
			t.Fatalf("provider context = %p, want exact %p", got, ctx)
		}
		return wantSnapshot
	})

	handler := telemetry.NewSnapshotHandler(provider)
	response, err := handler(ctx, validSnapshotRequest())
	if err != nil {
		t.Fatalf("handler error = %v, want nil", err)
	}
	if calls != 1 {
		t.Fatalf("provider calls = %d, want 1", calls)
	}
	sections := decodeSnapshotSections(t, response)
	assertJSONValue(t, sections["system"].Value, wantSystem)
	assertJSONValue(t, sections["xray"].Value, wantXray)
	assertJSONValue(t, sections["running_config"].Value, wantRunning)
	assertJSONValue(t, sections["traffic"].Value, wantTraffic)
	assertJSONValue(t, sections["certificates"].Value, wantCertificates)
	if sections["system"].DurationNS != 17 || sections["xray"].DurationNS != int64(2*time.Second+9*time.Nanosecond) || sections["running_config"].DurationNS != 31 || sections["traffic"].DurationNS != 43 || sections["certificates"].DurationNS != 59 {
		t.Fatalf("duration_ns values = %#v, want exact nanoseconds", sections)
	}
	if sections["system"].Error != nil || sections["xray"].Error != nil {
		t.Fatalf("internal Unavailable errors = %v/%v, want JSON null", sections["system"].Error, sections["xray"].Error)
	}
	if sections["running_config"].Error == nil || *sections["running_config"].Error != wantRunningErr.Error() {
		t.Fatalf("running error = %v, want %q", sections["running_config"].Error, wantRunningErr.Error())
	}
	if sections["traffic"].Error == nil || *sections["traffic"].Error != "" {
		t.Fatalf("traffic error = %v, want nonnil empty string", sections["traffic"].Error)
	}
	if sections["certificates"].Error == nil || *sections["certificates"].Error != wantCertificateErr.Error() {
		t.Fatalf("certificate error = %v, want %q", sections["certificates"].Error, wantCertificateErr.Error())
	}
}

func TestSnapshotHandlerRejectsMalformedRequestWithoutCallingProvider(t *testing.T) {
	var calls int
	handler := telemetry.NewSnapshotHandler(snapshotProviderFunc(func(context.Context) metrics.NodeSnapshot {
		calls++
		return metrics.NodeSnapshot{}
	}))

	response, err := handler(context.Background(), []byte(`{"schema_version":"command.xui/v1"`))
	if response != nil {
		t.Fatalf("malformed response = %q, want nil", response)
	}
	if err == nil {
		t.Fatal("malformed request error = nil, want structured error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("malformed error type = %T, want *errors.DomainError", err)
	}
	if domainErr.Code != telemetry.CodeSnapshotRequestInvalid || domainErr.Op != "ipc.HandleSnapshot" {
		t.Fatalf("malformed domain error = %#v, want snapshot invalid/op", domainErr)
	}
	if got := domainContextValue(domainErr.Context, "event"); got != telemetry.EventCommandSnapshot {
		t.Fatalf("malformed event = %q, want %q", got, telemetry.EventCommandSnapshot)
	}
	if calls != 0 {
		t.Fatalf("provider calls = %d, want 0", calls)
	}
}

func TestSnapshotHandlerReturnsMarshalFailureAsHandlerError(t *testing.T) {
	handler := telemetry.NewSnapshotHandler(snapshotProviderFunc(func(context.Context) metrics.NodeSnapshot {
		return metrics.NodeSnapshot{Certificates: metrics.SnapshotSection[[]cert.CertificateSnapshot]{
			Value: []cert.CertificateSnapshot{{NotAfter: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}},
		}}
	}))

	response, err := handler(context.Background(), validSnapshotRequest())
	if response != nil {
		t.Fatalf("marshal-failure response = %q, want nil", response)
	}
	if err == nil {
		t.Fatal("marshal-failure error = nil, want json.Marshal error")
	}
}

func TestSnapshotHandlerThroughRegistryPreservesRealIndependentSections(t *testing.T) {
	fixture := newSnapshotFixture(t)
	service := metrics.NewNodeSnapshotService(fixture.collectors)
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(telemetry.CommandSnapshot, telemetry.NewSnapshotHandler(service)); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	empty := runSnapshotCommand(t, registry, "snapshot-empty")
	emptySections := assertSuccessfulSnapshotResponse(t, empty)
	assertEmptySnapshotValues(t, emptySections)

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
	targetCertificatePath, notAfter := installSnapshotCertificate(t, fixture.meta, dnsNames)
	persistedInstallations := readSnapshotInstallations(t, fixture.meta)
	metaBefore := readSnapshotMeta(t, fixture.meta)
	countersBefore, err := fixture.counterRepo.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("CounterRepo.List(before) error = %v", err)
	}
	if _, err := fixture.db.Exec("PRAGMA query_only = ON"); err != nil {
		t.Fatalf("enable query_only error = %v", err)
	}

	populated := assertSuccessfulSnapshotResponse(t, runSnapshotCommand(t, registry, "snapshot-populated"))
	assertObservedSystemAndXray(t, populated)
	var gotRunning stateslots.RunningConfigState
	assertJSONUnmarshal(t, populated["running_config"].Value, &gotRunning)
	if !reflect.DeepEqual(gotRunning, wantRunning) || populated["running_config"].Error != nil {
		t.Fatalf("running wire section = %#v/%v, want persisted state and null error", gotRunning, populated["running_config"].Error)
	}
	var gotTraffic trafficcontract.TrafficContributionSnapshot
	assertJSONUnmarshal(t, populated["traffic"].Value, &gotTraffic)
	if populated["traffic"].Error != nil || gotTraffic.Node == nil || gotTraffic.Node.InboundTotal != 300 || gotTraffic.Node.OutboundTotal != 180 || gotTraffic.Node.CycleUsage != 40 {
		t.Fatalf("traffic wire section = %#v/%v, want persisted node contribution", gotTraffic, populated["traffic"].Error)
	}
	if len(gotTraffic.Clients) != 1 || gotTraffic.Clients[0].ScopeID != "client-old" || !gotTraffic.Clients[0].UpdatedAt.Equal(rows[0].updatedAt) || len(gotTraffic.Inbounds) != 1 || len(gotTraffic.Outbounds) != 1 || !gotTraffic.Inbounds[0].UpdatedAt.Equal(rows[1].updatedAt) || !gotTraffic.Outbounds[0].UpdatedAt.Equal(rows[2].updatedAt) {
		t.Fatalf("traffic rows = %#v, want old/unbound four-scope values and distinct UpdatedAt", gotTraffic)
	}
	var gotCertificates []cert.CertificateSnapshot
	assertJSONUnmarshal(t, populated["certificates"].Value, &gotCertificates)
	if populated["certificates"].Error != nil || len(gotCertificates) != 1 {
		t.Fatalf("certificate wire section = %#v/%v, want one installed certificate", gotCertificates, populated["certificates"].Error)
	}
	gotCertificate := gotCertificates[0]
	if gotCertificate.ProfileID != "node-profile" || gotCertificate.CertificatePath != targetCertificatePath || !reflect.DeepEqual(gotCertificate.DNSNames, dnsNames) || !gotCertificate.NotAfter.Equal(notAfter) || !reflect.DeepEqual(gotCertificate.LastResult, persistedInstallations["node-profile"].LastResult) {
		t.Fatalf("certificate wire value = %#v, want current PEM facts and persisted result", gotCertificate)
	}
	metaAfter := readSnapshotMeta(t, fixture.meta)
	countersAfter, err := fixture.counterRepo.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("CounterRepo.List(after) error = %v", err)
	}
	if metaAfter != metaBefore || !reflect.DeepEqual(countersAfter, countersBefore) {
		t.Fatalf("snapshot command changed read sources: meta %q/%q counters %#v/%#v", metaBefore, metaAfter, countersBefore, countersAfter)
	}
	if _, err := fixture.db.Exec("PRAGMA query_only = OFF"); err != nil {
		t.Fatalf("disable query_only error = %v", err)
	}

	if err := os.Remove(targetCertificatePath); err != nil {
		t.Fatalf("Remove(installed certificate) error = %v", err)
	}
	fileFailure := service.GetNodeSnapshot(context.Background())
	var fileSnapshotErr *cert.CertificateSnapshotError
	if !errors.As(fileFailure.Certificates.Err, &fileSnapshotErr) || fileSnapshotErr.Step != "read" || !errors.Is(fileFailure.Certificates.Err, os.ErrNotExist) {
		t.Fatalf("missing PEM provider error = %v, want typed read/os.ErrNotExist", fileFailure.Certificates.Err)
	}
	fileSections := assertSuccessfulSnapshotResponse(t, runSnapshotCommand(t, registry, "snapshot-missing-pem"))
	assertRunningAndTrafficSuccess(t, fileSections)
	if string(fileSections["certificates"].Value) != "null" || fileSections["certificates"].Error == nil || *fileSections["certificates"].Error != fileFailure.Certificates.Err.Error() {
		t.Fatalf("missing PEM wire section = value %s error %v, want null and exact provider cause", fileSections["certificates"].Value, fileSections["certificates"].Error)
	}

	if _, err := fixture.db.Exec("DROP TABLE node_meta"); err != nil {
		t.Fatalf("DROP TABLE node_meta error = %v", err)
	}
	databaseFailure := service.GetNodeSnapshot(context.Background())
	var databaseSnapshotErr *cert.CertificateSnapshotError
	var sqliteErr *sqlite.Error
	if !errors.As(databaseFailure.Certificates.Err, &databaseSnapshotErr) || databaseSnapshotErr.Step != "meta" || !errors.As(databaseFailure.Certificates.Err, &sqliteErr) || sqliteErr == nil || sqliteErr.Code() != sqlite3.SQLITE_ERROR {
		t.Fatalf("SQLite provider error = %v, want typed meta/SQLITE_ERROR cause", databaseFailure.Certificates.Err)
	}
	databaseSections := assertSuccessfulSnapshotResponse(t, runSnapshotCommand(t, registry, "snapshot-sqlite-error"))
	assertRunningAndTrafficSuccess(t, databaseSections)
	if string(databaseSections["certificates"].Value) != "null" || databaseSections["certificates"].Error == nil || *databaseSections["certificates"].Error != databaseFailure.Certificates.Err.Error() || !strings.Contains(*databaseSections["certificates"].Error, "node_meta") {
		t.Fatalf("SQLite wire section = value %s error %v, want readable exact cause", databaseSections["certificates"].Value, databaseSections["certificates"].Error)
	}
}

type snapshotProviderFunc func(context.Context) metrics.NodeSnapshot

func (f snapshotProviderFunc) GetNodeSnapshot(ctx context.Context) metrics.NodeSnapshot {
	return f(ctx)
}

type wireSnapshotSection struct {
	Value      json.RawMessage `json:"value"`
	DurationNS int64           `json:"duration_ns"`
	Error      *string         `json:"error"`
}

func validSnapshotRequest() []byte {
	return []byte(`{"schema_version":"command.xui/v1","request_id":"snapshot-test","command":"snapshot","payload":{}}`)
}

func decodeSnapshotSections(t *testing.T, raw []byte) map[string]wireSnapshotSection {
	t.Helper()
	var data map[string]json.RawMessage
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("decode snapshot data: %v; raw = %q", err, raw)
	}
	var schemaVersion string
	if err := json.Unmarshal(data["schema_version"], &schemaVersion); err != nil {
		t.Fatalf("decode snapshot schema_version: %v; raw = %q", err, raw)
	}
	if schemaVersion != telemetry.SnapshotSchemaVersion {
		t.Fatalf("snapshot schema_version = %q, want %q", schemaVersion, telemetry.SnapshotSchemaVersion)
	}
	delete(data, "schema_version")

	sections := make(map[string]wireSnapshotSection, len(data))
	for key, sectionRaw := range data {
		var section wireSnapshotSection
		if err := json.Unmarshal(sectionRaw, &section); err != nil {
			t.Fatalf("decode snapshot section %q: %v; raw = %q", key, err, raw)
		}
		sections[key] = section
	}
	wantKeys := []string{"system", "xray", "running_config", "traffic", "certificates"}
	if len(sections) != len(wantKeys) {
		t.Fatalf("snapshot section keys = %#v, want exactly %#v", sections, wantKeys)
	}
	for _, key := range wantKeys {
		if _, ok := sections[key]; !ok {
			t.Fatalf("snapshot sections missing %q: %#v", key, sections)
		}
	}
	return sections
}

func assertJSONValue(t *testing.T, raw json.RawMessage, want any) {
	t.Helper()
	expected, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("json.Marshal(want) error = %v", err)
	}
	if !bytes.Equal(raw, expected) {
		t.Fatalf("JSON value = %s, want %s", raw, expected)
	}
}

func assertJSONUnmarshal(t *testing.T, raw json.RawMessage, target any) {
	t.Helper()
	if err := json.Unmarshal(raw, target); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", raw, err)
	}
}

type snapshotFixture struct {
	db          *sql.DB
	nodeID      string
	meta        *statecore.MetaRepository
	runningRepo *stateslots.RunningConfigRepo
	counterRepo *counters.CounterRepo
	collectors  metrics.NodeSnapshotCollectors
}

func newSnapshotFixture(t *testing.T) snapshotFixture {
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

	meta := statecore.NewMetaRepository(db)
	const configuredNodeID = "node-snapshot"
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
	counterRepo := counters.NewCounterRepo(db)
	return snapshotFixture{
		db:          db,
		nodeID:      stableNodeID,
		meta:        meta,
		runningRepo: runningRepo,
		counterRepo: counterRepo,
		collectors:  newSnapshotCollectors(runningRepo, meta, stableNodeID, counterRepo),
	}
}

func newSnapshotCollectors(runningRepo *stateslots.RunningConfigRepo, meta *statecore.MetaRepository, nodeID string, counterRepo *counters.CounterRepo) metrics.NodeSnapshotCollectors {
	runningService := nodeslots.NewRunningConfigService(runningRepo)
	trafficCollector := metrics.NewTrafficSnapshotCollector(nodetraffic.NewTrafficSnapshotter(nodeID, counterRepo))
	certificateCollector := metrics.NewCertificateSnapshotCollector(cert.NewCertificateSnapshotReader(meta))
	return metrics.NodeSnapshotCollectors{
		System:        metrics.CollectSystemMetrics,
		Xray:          metrics.NewXrayMetricsCollector().CollectXrayMetrics,
		RunningConfig: metrics.NewRunningConfigSnapshotCollector(runningService).CollectRunningConfigSnapshot,
		Traffic:       trafficCollector.CollectTrafficSnapshot,
		Certificates:  certificateCollector.CollectCertificateSnapshot,
	}
}

func installSnapshotCertificate(t *testing.T, meta *statecore.MetaRepository, dnsNames []string) (string, time.Time) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey() error = %v", err)
	}
	notAfter := time.Date(2035, 6, 1, 12, 0, 0, 0, time.UTC)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: dnsNames[0]},
		DNSNames:     dnsNames,
		NotBefore:    time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("CreateCertificate() error = %v", err)
	}
	certificatePEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	privateKeyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("MarshalPKCS8PrivateKey() error = %v", err)
	}
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateKeyDER})
	root := t.TempDir()
	candidateCertificatePath := filepath.Join(root, "candidate.pem")
	candidatePrivateKeyPath := filepath.Join(root, "candidate.key")
	targetCertificatePath := filepath.Join(root, "installed.pem")
	targetPrivateKeyPath := filepath.Join(root, "installed.key")
	if err := os.WriteFile(candidateCertificatePath, certificatePEM, 0o600); err != nil {
		t.Fatalf("WriteFile(candidate certificate) error = %v", err)
	}
	if err := os.WriteFile(candidatePrivateKeyPath, privateKeyPEM, 0o600); err != nil {
		t.Fatalf("WriteFile(candidate private key) error = %v", err)
	}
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

func readSnapshotMeta(t *testing.T, meta *statecore.MetaRepository) string {
	t.Helper()
	raw, err := meta.GetMeta(cert.CertificateInstallationsMetaKey)
	if err != nil {
		t.Fatalf("GetMeta(cert.installations) error = %v", err)
	}
	return raw
}

func readSnapshotInstallations(t *testing.T, meta *statecore.MetaRepository) cert.CertificateInstallations {
	t.Helper()
	var installations cert.CertificateInstallations
	if err := json.Unmarshal([]byte(readSnapshotMeta(t, meta)), &installations); err != nil {
		t.Fatalf("decode cert.installations error = %v", err)
	}
	return installations
}

func setCounterUpdatedAt(t *testing.T, db *sql.DB, scopeType, scopeID string, updatedAt time.Time) {
	t.Helper()
	if _, err := db.Exec(`UPDATE traffic_counters SET updated_at = ? WHERE scope_type = ? AND scope_id = ?`, updatedAt.Format(time.RFC3339Nano), scopeType, scopeID); err != nil {
		t.Fatalf("set updated_at for %s/%s: %v", scopeType, scopeID, err)
	}
}

func runSnapshotCommand(t *testing.T, registry *common.CommandRegistry, requestID string) command.CommandResponse {
	t.Helper()
	request, err := json.Marshal(command.CommandRequest{
		SchemaVersion: command.SchemaVersionV1,
		RequestID:     requestID,
		Command:       telemetry.CommandSnapshot,
		Payload:       json.RawMessage(`{}`),
	})
	if err != nil {
		t.Fatalf("json.Marshal(request) error = %v", err)
	}
	server, client := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- registry.HandleCommand(server) }()
	if _, err := client.Write(append(request, '\n')); err != nil {
		t.Fatalf("client.Write() error = %v", err)
	}
	raw, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("io.ReadAll() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("client.Close() error = %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("HandleCommand() error = %v", err)
	}
	var response command.CommandResponse
	if err := json.Unmarshal(bytes.TrimSuffix(raw, []byte{'\n'}), &response); err != nil {
		t.Fatalf("decode command response error = %v; raw = %q", err, raw)
	}
	return response
}

func assertSuccessfulSnapshotResponse(t *testing.T, response command.CommandResponse) map[string]wireSnapshotSection {
	t.Helper()
	if !response.OK || response.Error != nil {
		t.Fatalf("command response = %+v, want ok with no top-level error", response)
	}
	return decodeSnapshotSections(t, response.Data)
}

func assertEmptySnapshotValues(t *testing.T, sections map[string]wireSnapshotSection) {
	t.Helper()
	var running *stateslots.RunningConfigState
	assertJSONUnmarshal(t, sections["running_config"].Value, &running)
	if running != nil || sections["running_config"].Error != nil {
		t.Fatalf("empty running section = %s/%v, want null/null", sections["running_config"].Value, sections["running_config"].Error)
	}
	var traffic trafficcontract.TrafficContributionSnapshot
	assertJSONUnmarshal(t, sections["traffic"].Value, &traffic)
	if traffic.Node != nil || traffic.Clients == nil || traffic.Inbounds == nil || traffic.Outbounds == nil || sections["traffic"].Error != nil {
		t.Fatalf("empty traffic section = %#v/%v, want nil node/non-nil empty slices/null", traffic, sections["traffic"].Error)
	}
	var certificates []cert.CertificateSnapshot
	assertJSONUnmarshal(t, sections["certificates"].Value, &certificates)
	if certificates == nil || len(certificates) != 0 || sections["certificates"].Error != nil {
		t.Fatalf("empty certificate section = %#v/%v, want nonnil empty slice/null", certificates, sections["certificates"].Error)
	}
}

func assertObservedSystemAndXray(t *testing.T, sections map[string]wireSnapshotSection) {
	t.Helper()
	var system metrics.SystemMetrics
	assertJSONUnmarshal(t, sections["system"].Value, &system)
	if system.Kernel == nil && system.Unavailable["kernel"] == "" {
		t.Fatalf("system value = %#v, want observation or real unavailable cause", system)
	}
	var xray metrics.XrayMetrics
	assertJSONUnmarshal(t, sections["xray"].Value, &xray)
	if xray.Runtime == nil && xray.Unavailable["runtime"] == "" {
		t.Fatalf("xray value = %#v, want observation or real unavailable cause", xray)
	}
}

func assertRunningAndTrafficSuccess(t *testing.T, sections map[string]wireSnapshotSection) {
	t.Helper()
	var running stateslots.RunningConfigState
	if string(sections["running_config"].Value) == "null" || sections["running_config"].Error != nil {
		t.Fatalf("running failure section = %s/%v, want retained success", sections["running_config"].Value, sections["running_config"].Error)
	}
	assertJSONUnmarshal(t, sections["running_config"].Value, &running)
	var traffic trafficcontract.TrafficContributionSnapshot
	if sections["traffic"].Error != nil {
		t.Fatalf("traffic failure section = %v, want retained success", sections["traffic"].Error)
	}
	assertJSONUnmarshal(t, sections["traffic"].Value, &traffic)
	if traffic.Node == nil {
		t.Fatalf("traffic value = %#v, want retained node success", traffic)
	}
}

func domainContextValue(context []derrors.KeyValue, key string) string {
	for _, pair := range context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}

func TestSnapshotHandlerRuntimeConfirmationKeepsCausePrivate(t *testing.T) {
	cause := errors.New("private provider path and stderr")
	safe := &metrics.RuntimeConfirmationError{Phase: "runtime_read_failed", Cause: cause}
	provider := snapshotProviderFunc(func(context.Context) metrics.NodeSnapshot {
		return metrics.NodeSnapshot{RuntimeConfirmation: &metrics.SnapshotSection[metrics.RuntimeConfirmation]{
			Value: metrics.RuntimeConfirmation{NodeID: "node", ObservedAt: time.Now().UTC(), Reason: "window_invalid"}, Err: safe,
		}}
	})
	raw, err := telemetry.NewSnapshotHandler(provider)(context.Background(), validSnapshotRequest())
	if err != nil || bytes.Contains(raw, []byte(cause.Error())) || !bytes.Contains(raw, []byte(`"error":"runtime_confirmation.runtime_read_failed"`)) {
		t.Fatal("confirmation did not expose only safe phase", err)
	}
	if !errors.Is(safe, cause) {
		t.Fatal("internal provider cause was lost")
	}
}

func TestSnapshotHandlerOnlineKeepsCauseAndKeysPrivate(t *testing.T) {
	cause := errors.New("private boot/file endpoint credential user>>>private>>>online")
	safe := &metrics.XrayOnlineError{Reason: "identity_unknown", Cause: cause}
	provider := snapshotProviderFunc(func(context.Context) metrics.NodeSnapshot {
		return metrics.NodeSnapshot{XrayOnline: &metrics.SnapshotSection[metrics.XrayOnline]{Value: metrics.XrayOnline{NodeID: "private-value", ClientIDs: []string{"partial"}}, Err: safe}}
	})
	raw, err := telemetry.NewSnapshotHandler(provider)(context.Background(), validSnapshotRequest())
	if err != nil || bytes.Contains(raw, []byte("private")) || bytes.Contains(raw, []byte("partial")) || !bytes.Contains(raw, []byte(`"error":"xray_online.identity_unknown"`)) || !errors.Is(safe, cause) {
		t.Fatalf("%s %v", raw, err)
	}
}
