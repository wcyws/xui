//go:build linux

package telemetry_test

import (
	"bytes"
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
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	controllertelemetry "github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/ipc/common"
	ipctelemetry "github.com/wcyws/xui/internal/node/ipc/telemetry"
	"github.com/wcyws/xui/internal/node/metrics"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
)

func TestParseNodeSnapshotUsesRealRegistryResponseAndPreservesSources(t *testing.T) {
	fixture := newParserSnapshotFixture(t)
	registry := common.NewCommandRegistry()
	service := metrics.NewNodeSnapshotService(fixture.collectors)
	if err := registry.RegisterCommand(ipctelemetry.CommandSnapshot, ipctelemetry.NewSnapshotHandler(service)); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	emptyRaw := runParserSnapshotCommand(t, registry, "snapshot-empty")
	empty, err := controllertelemetry.ParseNodeSnapshot(emptyRaw)
	if err != nil {
		t.Fatalf("ParseNodeSnapshot(empty) error = %v", err)
	}
	assertParserEnvelope(t, empty, emptyRaw, "snapshot-empty")
	if empty.RunningConfig.Value != nil || empty.RunningConfig.Error != nil {
		t.Fatalf("empty running section = %#v, want null value and null error", empty.RunningConfig)
	}
	if empty.Traffic.Value.Node != nil || empty.Traffic.Value.Clients == nil || empty.Traffic.Value.Inbounds == nil || empty.Traffic.Value.Outbounds == nil {
		t.Fatalf("empty traffic section = %#v, want nil node and nonnil empty lists", empty.Traffic.Value)
	}
	if empty.Certificates.Value == nil || len(empty.Certificates.Value) != 0 || empty.Certificates.Error != nil {
		t.Fatalf("empty certificate section = %#v/%v, want nonnil empty slice and null error", empty.Certificates.Value, empty.Certificates.Error)
	}
	assertRealSystemAndXray(t, empty)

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

	const largeCounter = int64(9007199254740993)
	rows := []struct {
		scope     counters.TrafficScope
		delta     counters.TrafficDelta
		cycle     int64
		rawUp     int64
		rawDown   int64
		bootID    string
		updatedAt time.Time
	}{
		{
			scope: counters.TrafficScope{Type: "client", ID: "client-old"},
			delta: counters.TrafficDelta{Uplink: 100, Downlink: 60}, cycle: 20, rawUp: 101, rawDown: 61,
			bootID: "boot-client", updatedAt: time.Date(2020, 1, 1, 12, 0, 1, 1, time.UTC),
		},
		{
			scope: counters.TrafficScope{Type: "inbound", ID: "inbound-a"},
			delta: counters.TrafficDelta{Uplink: 30, Downlink: 40}, cycle: 5, rawUp: 31, rawDown: 41,
			bootID: "boot-inbound", updatedAt: time.Date(2020, 1, 1, 12, 0, 2, 2, time.UTC),
		},
		{
			scope: counters.TrafficScope{Type: "outbound", ID: "outbound-a"},
			delta: counters.TrafficDelta{Uplink: 50, Downlink: 70}, cycle: 6, rawUp: 51, rawDown: 71,
			bootID: "boot-outbound", updatedAt: time.Date(2020, 1, 1, 12, 0, 3, 3, time.UTC),
		},
		{
			scope: counters.TrafficScope{Type: "node", ID: fixture.nodeID},
			delta: counters.TrafficDelta{Uplink: largeCounter, Downlink: largeCounter + 1}, cycle: largeCounter,
			rawUp: largeCounter + 2, rawDown: largeCounter + 3, bootID: "boot-node",
			updatedAt: time.Date(2020, 1, 1, 12, 0, 4, 4, time.UTC),
		},
	}
	for _, row := range rows {
		if _, err := fixture.counterRepo.AddDelta(row.scope, row.delta, row.cycle, row.rawUp, row.rawDown, row.bootID); err != nil {
			t.Fatalf("CounterRepo.AddDelta(%s/%s) error = %v", row.scope.Type, row.scope.ID, err)
		}
		setParserCounterUpdatedAt(t, fixture.db, row.scope.Type, row.scope.ID, row.updatedAt)
	}

	dnsNames := []string{"node.example.test", "alias.node.example.test"}
	targetCertificatePath, notAfter := installParserCertificate(t, fixture.meta, dnsNames)
	persistedInstallations := readParserInstallations(t, fixture.meta)

	populatedRaw := runParserSnapshotCommand(t, registry, "snapshot-populated")
	populated, err := controllertelemetry.ParseNodeSnapshot(populatedRaw)
	if err != nil {
		t.Fatalf("ParseNodeSnapshot(populated) error = %v", err)
	}
	assertParserEnvelope(t, populated, populatedRaw, "snapshot-populated")
	assertRealSystemAndXray(t, populated)
	if populated.RunningConfig.Error != nil || !reflect.DeepEqual(populated.RunningConfig.Value, &wantRunning) {
		t.Fatalf("running section = %#v/%v, want persisted state and null error", populated.RunningConfig.Value, populated.RunningConfig.Error)
	}
	if populated.Traffic.Error != nil || populated.Traffic.Value.Node == nil {
		t.Fatalf("traffic section = %#v/%v, want persisted node contribution", populated.Traffic.Value, populated.Traffic.Error)
	}
	wantTraffic := trafficcontract.TrafficContributionSnapshot{
		NodeID: fixture.nodeID,
		Source: "persisted_node_counters",
		Node: &trafficcontract.NodeTrafficObservation{
			InboundTotal: largeCounter, OutboundTotal: largeCounter + 1, CycleUsage: largeCounter,
			UpdatedAt: rows[3].updatedAt,
		},
		Clients: []trafficcontract.DirectionalTrafficObservation{{
			ScopeID: "client-old", UplinkTotal: 100, DownlinkTotal: 60, CycleUsage: 20, UpdatedAt: rows[0].updatedAt,
		}},
		Inbounds: []trafficcontract.DirectionalTrafficObservation{{
			ScopeID: "inbound-a", UplinkTotal: 30, DownlinkTotal: 40, CycleUsage: 5, UpdatedAt: rows[1].updatedAt,
		}},
		Outbounds: []trafficcontract.DirectionalTrafficObservation{{
			ScopeID: "outbound-a", UplinkTotal: 50, DownlinkTotal: 70, CycleUsage: 6, UpdatedAt: rows[2].updatedAt,
		}},
	}
	if !reflect.DeepEqual(populated.Traffic.Value, wantTraffic) {
		t.Fatalf("traffic value = %#v, want every persisted scope total/cycle/time %#v", populated.Traffic.Value, wantTraffic)
	}
	if populated.Certificates.Error != nil || len(populated.Certificates.Value) != 1 {
		t.Fatalf("certificate section = %#v/%v, want one installed certificate", populated.Certificates.Value, populated.Certificates.Error)
	}
	gotCertificate := populated.Certificates.Value[0]
	if gotCertificate.ProfileID != "node-profile" || gotCertificate.CertificatePath != targetCertificatePath || !reflect.DeepEqual(gotCertificate.DNSNames, dnsNames) || !gotCertificate.NotAfter.Equal(notAfter) {
		t.Fatalf("certificate value = %#v, want current PEM facts", gotCertificate)
	}
	if !reflect.DeepEqual(gotCertificate.LastResult, persistedInstallations["node-profile"].LastResult) {
		t.Fatalf("certificate LastResult = %#v, want persisted result including Time %#v", gotCertificate.LastResult, persistedInstallations["node-profile"].LastResult)
	}

	if err := os.Remove(targetCertificatePath); err != nil {
		t.Fatalf("Remove(installed certificate) error = %v", err)
	}
	fileFailureRaw := runParserSnapshotCommand(t, registry, "snapshot-missing-pem")
	fileFailure, err := controllertelemetry.ParseNodeSnapshot(fileFailureRaw)
	if err != nil {
		t.Fatalf("ParseNodeSnapshot(missing PEM) error = %v", err)
	}
	if fileFailure.RunningConfig.Error != nil || fileFailure.Traffic.Error != nil || fileFailure.Certificates.Error == nil || fileFailure.Certificates.Value != nil {
		t.Fatalf("missing PEM sections = running=%v traffic=%v cert=%#v/%v, want independent successes and certificate failure", fileFailure.RunningConfig.Error, fileFailure.Traffic.Error, fileFailure.Certificates.Value, fileFailure.Certificates.Error)
	}
	if !reflect.DeepEqual(fileFailure.RunningConfig.Value, populated.RunningConfig.Value) || !reflect.DeepEqual(fileFailure.Traffic.Value, populated.Traffic.Value) {
		t.Fatalf("missing PEM changed successful sections: running=%#v/%#v traffic=%#v/%#v", fileFailure.RunningConfig.Value, populated.RunningConfig.Value, fileFailure.Traffic.Value, populated.Traffic.Value)
	}
	if !strings.Contains(*fileFailure.Certificates.Error, targetCertificatePath) || !strings.Contains(*fileFailure.Certificates.Error, "no such file or directory") {
		t.Fatalf("missing PEM error = %q, want real path and read cause", *fileFailure.Certificates.Error)
	}

	if _, err := fixture.db.Exec("DROP TABLE node_meta"); err != nil {
		t.Fatalf("DROP TABLE node_meta error = %v", err)
	}
	databaseFailureRaw := runParserSnapshotCommand(t, registry, "snapshot-sqlite-error")
	databaseFailure, err := controllertelemetry.ParseNodeSnapshot(databaseFailureRaw)
	if err != nil {
		t.Fatalf("ParseNodeSnapshot(SQLite error) error = %v", err)
	}
	if databaseFailure.RunningConfig.Error != nil || databaseFailure.Traffic.Error != nil || databaseFailure.Certificates.Error == nil || !strings.Contains(*databaseFailure.Certificates.Error, "node_meta") {
		t.Fatalf("SQLite failure sections = running=%v traffic=%v cert=%v, want exact readable database cause and independent successes", databaseFailure.RunningConfig.Error, databaseFailure.Traffic.Error, databaseFailure.Certificates.Error)
	}
	if !reflect.DeepEqual(databaseFailure.RunningConfig.Value, populated.RunningConfig.Value) || !reflect.DeepEqual(databaseFailure.Traffic.Value, populated.Traffic.Value) {
		t.Fatalf("SQLite failure changed successful sections: running=%#v/%#v traffic=%#v/%#v", databaseFailure.RunningConfig.Value, populated.RunningConfig.Value, databaseFailure.Traffic.Value, populated.Traffic.Value)
	}
}

func TestParseNodeSnapshotPreservesTypedWireAndCommandError(t *testing.T) {
	const largeDuration = int64(9007199254740993)
	raw := parserResponse(`{
        "schema_version":"snapshot.xui/v1",
        "system":{"value":{"unavailable":{"kernel":"not available"}},"duration_ns":9007199254740993,"error":null},
        "xray":{"value":{"unavailable":{"runtime":"not available"}},"duration_ns":2,"error":null},
        "running_config":{"value":null,"duration_ns":3,"error":""},
        "traffic":{"value":{"node":null,"clients":[],"inbounds":[],"outbounds":[]},"duration_ns":4,"error":null},
        "certificates":{"value":[],"duration_ns":5,"error":null}
    }`)

	got, err := controllertelemetry.ParseNodeSnapshot(raw)
	if err != nil {
		t.Fatalf("ParseNodeSnapshot() error = %v", err)
	}
	if got.SchemaVersion != controllertelemetry.SnapshotSchemaVersion || got.RequestID != "typed" || !bytes.Equal(got.Raw, raw) {
		t.Fatalf("observation envelope = %#v, want version/request/raw", got)
	}
	if got.System.DurationNS != largeDuration || got.System.Value.Unavailable["kernel"] != "not available" {
		t.Fatalf("system observation = %#v/%d, want exact large duration and Unavailable", got.System.Value, got.System.DurationNS)
	}
	if got.RunningConfig.Error == nil || *got.RunningConfig.Error != "" {
		t.Fatalf("empty error text = %v, want nonnil empty string", got.RunningConfig.Error)
	}
	if got.Traffic.Error != nil || got.Traffic.Value.Clients == nil || got.Certificates.Value == nil {
		t.Fatalf("nullable/empty observations = %#v/%#v, want null error and nonnil empty lists", got.Traffic, got.Certificates)
	}

	failureRaw := parserFailureResponse()
	failed, err := controllertelemetry.ParseNodeSnapshot(failureRaw)
	if !reflect.DeepEqual(failed, controllertelemetry.NodeObservation{}) {
		t.Fatalf("failed observation = %#v, want zero observation", failed)
	}
	var commandErr *controllertelemetry.NodeSnapshotCommandError
	if !errors.As(err, &commandErr) {
		t.Fatalf("failure error = %T/%v, want NodeSnapshotCommandError", err, err)
	}
	if !bytes.Equal(commandErr.Raw, failureRaw) || commandErr.RequestID != "failed" || commandErr.CommandError.Code != "node.snapshot_failed" || commandErr.CommandError.Message != "snapshot unavailable" {
		t.Fatalf("preserved command error = %#v, want raw/request/code/message", commandErr)
	}
	if len(commandErr.CommandError.Context) != 1 || commandErr.CommandError.Context[0].Key != "phase" || commandErr.CommandError.Context[0].Value != "read" {
		t.Fatalf("preserved command context = %#v, want phase=read", commandErr.CommandError.Context)
	}
}

func TestParseNodeSnapshotRejectsMissingOrUnsupportedContractParts(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte
	}{
		{name: "missing response type", raw: parserLine(`{"request_id":"typed","ok":true,"data":{}}`)},
		{name: "wrong response type", raw: parserLine(`{"type":"log","request_id":"typed","ok":true,"data":{}}`)},
		{name: "missing request id", raw: parserLine(`{"type":"response","ok":true,"data":{}}`)},
		{name: "missing ok", raw: parserLine(`{"type":"response","request_id":"typed","data":{}}`)},
		{name: "missing data version", raw: parserResponse(strings.Replace(validParserData(), `"schema_version":"snapshot.xui/v1",`, "", 1))},
		{name: "unknown data version", raw: parserResponse(strings.Replace(validParserData(), "snapshot.xui/v1", "snapshot.xui/v2", 1))},
		{name: "missing section", raw: parserResponse(strings.Replace(validParserData(), `,"certificates":{"value":[],"duration_ns":5,"error":null}`, "", 1))},
		{name: "missing section field", raw: parserResponse(strings.Replace(validParserData(), `"duration_ns":5,`, "", 1))},
		{name: "null duration", raw: parserResponse(strings.Replace(validParserData(), `"duration_ns":5`, `"duration_ns":null`, 1))},
		{name: "null struct value", raw: parserResponse(strings.Replace(validParserData(), `"value":{}`, `"value":null`, 1))},
		{name: "missing failed command error", raw: parserFailureWithoutError()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := controllertelemetry.ParseNodeSnapshot(tc.raw); err == nil {
				t.Fatal("ParseNodeSnapshot() error = nil, want contract error")
			}
		})
	}
}

func parserResponse(data string) []byte {
	return []byte(`{"type":"response","request_id":"typed","ok":true,"data":` + data + "}\n")
}

func parserLine(value string) []byte {
	return []byte(value + "\n")
}

func validParserData() string {
	return `{"schema_version":"snapshot.xui/v1","system":{"value":{},"duration_ns":1,"error":null},"xray":{"value":{},"duration_ns":2,"error":null},"running_config":{"value":null,"duration_ns":3,"error":null},"traffic":{"value":{"node":null,"clients":[],"inbounds":[],"outbounds":[]},"duration_ns":4,"error":null},"certificates":{"value":[],"duration_ns":5,"error":null}}`
}

func parserFailureResponse() []byte {
	return parserLine(`{"type":"response","request_id":"failed","ok":false,"error":{"code":"node.snapshot_failed","message":"snapshot unavailable","context":[{"key":"phase","value":"read"}]}}`)
}

func parserFailureWithoutError() []byte {
	return parserLine(`{"type":"response","request_id":"failed","ok":false}`)
}

func assertParserEnvelope(t *testing.T, observation controllertelemetry.NodeObservation, raw []byte, requestID string) {
	t.Helper()
	if observation.SchemaVersion != controllertelemetry.SnapshotSchemaVersion || observation.RequestID != requestID || !bytes.Equal(observation.Raw, raw) {
		t.Fatalf("observation envelope = %#v, want schema/request/raw", observation)
	}
}

func assertRealSystemAndXray(t *testing.T, observation controllertelemetry.NodeObservation) {
	t.Helper()
	if observation.System.Value.Kernel == nil && observation.System.Value.Unavailable["kernel"] == "" {
		t.Fatalf("system value = %#v, want real observation or Unavailable", observation.System.Value)
	}
	if observation.Xray.Value.Runtime == nil && observation.Xray.Value.Unavailable["runtime"] == "" {
		t.Fatalf("xray value = %#v, want real observation or Unavailable", observation.Xray.Value)
	}
}

type parserSnapshotFixture struct {
	db          *sql.DB
	nodeID      string
	meta        *statecore.MetaRepository
	runningRepo *stateslots.RunningConfigRepo
	counterRepo *counters.CounterRepo
	collectors  metrics.NodeSnapshotCollectors
}

func newParserSnapshotFixture(t *testing.T) parserSnapshotFixture {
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
	const configuredNodeID = "node-snapshot-parser"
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
	runningService := nodeslots.NewRunningConfigService(runningRepo)
	trafficCollector := metrics.NewTrafficSnapshotCollector(nodetraffic.NewTrafficSnapshotter(stableNodeID, counterRepo))
	certificateCollector := metrics.NewCertificateSnapshotCollector(cert.NewCertificateSnapshotReader(meta))
	return parserSnapshotFixture{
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

func installParserCertificate(t *testing.T, meta *statecore.MetaRepository, dnsNames []string) (string, time.Time) {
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

func readParserInstallations(t *testing.T, meta *statecore.MetaRepository) cert.CertificateInstallations {
	t.Helper()
	raw, err := meta.GetMeta(cert.CertificateInstallationsMetaKey)
	if err != nil {
		t.Fatalf("GetMeta(cert.installations) error = %v", err)
	}
	var installations cert.CertificateInstallations
	if err := json.Unmarshal([]byte(raw), &installations); err != nil {
		t.Fatalf("decode cert.installations error = %v", err)
	}
	return installations
}

func setParserCounterUpdatedAt(t *testing.T, db *sql.DB, scopeType, scopeID string, updatedAt time.Time) {
	t.Helper()
	if _, err := db.Exec(`UPDATE traffic_counters SET updated_at = ? WHERE scope_type = ? AND scope_id = ?`, updatedAt.Format(time.RFC3339Nano), scopeType, scopeID); err != nil {
		t.Fatalf("set updated_at for %s/%s: %v", scopeType, scopeID, err)
	}
}

func runParserSnapshotCommand(t *testing.T, registry *common.CommandRegistry, requestID string) []byte {
	t.Helper()
	request, err := json.Marshal(command.CommandRequest{
		SchemaVersion: command.SchemaVersionV1,
		RequestID:     requestID,
		Command:       ipctelemetry.CommandSnapshot,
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
	return raw
}

func TestRuntimeConfirmationExtensionIsIndependent(t *testing.T) {
	fixture := newParserSnapshotFixture(t)
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(ipctelemetry.CommandSnapshot, ipctelemetry.NewSnapshotHandler(metrics.NewNodeSnapshotService(fixture.collectors))); err != nil {
		t.Fatal(err)
	}
	old := runParserSnapshotCommand(t, registry, "extension-request")
	baseline, err := controllertelemetry.ParseNodeSnapshot(old)
	if err != nil || baseline.RuntimeConfirmation != nil {
		t.Fatal("old five-section response must be unavailable", err)
	}
	var envelope map[string]json.RawMessage
	_ = json.Unmarshal(old, &envelope)
	var data map[string]json.RawMessage
	_ = json.Unmarshal(envelope["data"], &data)
	confirmation := metrics.RuntimeConfirmation{NodeID: "node", RevisionID: "revision", CoreType: "xray", CoreVersion: "26.7.28", CoreBootID: "1:2", ObservedAt: time.Now().UTC(), Confirmed: true,
		Limits: &metrics.RuntimeLimits{NodeUsageMode: "sum_in_out", NodeQuotaBytes: 100, NodeCycleUsage: 8, ClientEligibilities: []metrics.RuntimeEligibility{}, Decisions: []metrics.RuntimeDecision{{Scope: metrics.RuntimeScope{Type: "node", ID: "node"}, Allowed: true}}}}
	section := map[string]any{"value": confirmation, "duration_ns": int64(123), "error": nil}
	data["runtime_confirmation"], _ = json.Marshal(section)
	encode := func() []byte { envelope["data"], _ = json.Marshal(data); raw, _ := json.Marshal(envelope); return raw }
	parsed, err := controllertelemetry.ParseNodeSnapshot(encode())
	if err != nil || parsed.RuntimeConfirmation == nil || parsed.RuntimeConfirmation.Error != nil || !parsed.RuntimeConfirmation.Value.Confirmed {
		t.Fatal("valid typed confirmation", err)
	}
	if parsed.RequestID != baseline.RequestID || !reflect.DeepEqual(parsed.Traffic, baseline.Traffic) {
		t.Fatal("extension changed original facts")
	}
	// Missing false/zero-capable fields cannot silently become successful values.
	var fields map[string]json.RawMessage
	raw, _ := json.Marshal(confirmation)
	_ = json.Unmarshal(raw, &fields)
	delete(fields, "confirmed")
	section["value"] = fields
	data["runtime_confirmation"], _ = json.Marshal(section)
	malformed, err := controllertelemetry.ParseNodeSnapshot(encode())
	if err != nil || malformed.RuntimeConfirmation == nil || malformed.RuntimeConfirmation.Error == nil || malformed.RuntimeConfirmation.Value.Confirmed || !reflect.DeepEqual(malformed.Traffic, baseline.Traffic) {
		t.Fatal("malformed extension poisoned five sections or became confirmed", err)
	}
	// Provider error retains its safe code without making the command fail.
	section["value"] = confirmation
	section["error"] = "runtime_confirmation.runtime_read_failed"
	data["runtime_confirmation"], _ = json.Marshal(section)
	failed, err := controllertelemetry.ParseNodeSnapshot(encode())
	if err != nil || failed.RuntimeConfirmation.Error == nil || *failed.RuntimeConfirmation.Error != "runtime_confirmation.runtime_read_failed" || !reflect.DeepEqual(failed.RunningConfig, baseline.RunningConfig) {
		t.Fatal("provider section error lost", err)
	}
}

func TestCertificateAutonomyExtensionFailureDoesNotPoisonOriginalSnapshot(t *testing.T) {
	for _, extension := range []string{
		`{"value":{"node_id":"node","observed_at":"2026-10-19T13:00:00Z","profiles":[]},"duration_ns":1,"error":null}`,
		`{"value":{"node_id":"node","observed_at":"2026-10-19T13:00:00Z","profiles":[{"node_id":"another","profile_id":"p","received_at":"2026-10-19T13:00:00Z"}]},"duration_ns":1,"error":null}`,
		`{"value":null,"duration_ns":1,"error":"private raw failure"}`,
	} {
		data := strings.TrimSuffix(validParserData(), "}") + `,"certificate_autonomy":` + extension + `}`
		observation, err := controllertelemetry.ParseNodeSnapshot([]byte(parserResponse(data)))
		if err != nil || observation.Certificates.Error != nil || observation.Traffic.Error != nil || observation.CertificateAutonomy == nil {
			t.Fatalf("extension poisoned original snapshot: %v", err)
		}
		if strings.Contains(extension, `"profiles":[]`) {
			if observation.CertificateAutonomy.Error != nil {
				t.Fatal("valid empty observation unavailable")
			}
		} else if observation.CertificateAutonomy.Error == nil || *observation.CertificateAutonomy.Error != "certificate_autonomy.unavailable" {
			t.Fatal("invalid or unsafe extension was exposed")
		}
	}
}
