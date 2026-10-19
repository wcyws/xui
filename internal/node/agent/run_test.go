//go:build linux

package agent

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"github.com/wcyws/xui/internal/node/metrics"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

func TestRunAgentServesPersistentSnapshotAndStops(t *testing.T) {
	root, err := os.MkdirTemp(os.TempDir(), "a-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(root, "state.db")
	socketPath := filepath.Join(root, "agent.sock")
	db, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	meta := core.NewMetaRepository(db)
	const nodeID = "node-agent-test"
	if err := meta.SetMeta(core.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}
	if err := stateslots.NewRunningConfigRepo(db).Upsert(stateslots.RunningConfigState{
		RequestedRevisionID: "revision-agent",
		RunningRevisionID:   "revision-agent",
		CoreType:            "xray",
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}); err != nil {
		t.Fatal(err)
	}
	counterRepo := counters.NewCounterRepo(db)
	for _, row := range []struct {
		scopeType string
		scopeID   string
		uplink    int64
		downlink  int64
	}{
		{"node", nodeID, 101, 202},
		{"client", "unbound-old-client", 303, 404},
		{"inbound", "inbound-a", 505, 606},
		{"outbound", "outbound-a", 707, 808},
	} {
		if _, err := counterRepo.AddDelta(counters.TrafficScope{Type: row.scopeType, ID: row.scopeID},
			counters.TrafficDelta{Uplink: row.uplink, Downlink: row.downlink}, 7, row.uplink, row.downlink, "old-boot"); err != nil {
			t.Fatal(err)
		}
	}
	const oldUpdatedAt = "2020-01-02T03:04:05Z"
	if _, err := db.Exec(`UPDATE traffic_counters SET updated_at = ? WHERE scope_type = 'client'`, oldUpdatedAt); err != nil {
		t.Fatal(err)
	}
	certificatePath := installAgentTestCertificate(t, root, meta)
	for _, path := range []string{root, dbPath, filepath.Join(root, "candidate.pem"), filepath.Join(root, "candidate.key"), certificatePath, filepath.Join(root, "installed.key")} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("fixture %s mode=%#o uid=%d gid=%d", filepath.Base(path), info.Mode().Perm(), info.Sys().(*syscall.Stat_t).Uid, info.Sys().(*syscall.Stat_t).Gid)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- RunAgent(ctx, AgentConfig{StateDBPath: dbPath, IPCSocketPath: socketPath}) }()
	stopped := false
	t.Cleanup(func() {
		if stopped {
			return
		}
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("RunAgent cleanup: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("RunAgent did not stop")
		}
	})
	waitForAgentSocket(t, socketPath)
	for _, path := range []string{socketPath, socketPath + ".lock"} {
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("fixture %s mode=%#o uid=%d gid=%d", filepath.Base(path), info.Mode().Perm(), info.Sys().(*syscall.Stat_t).Uid, info.Sys().(*syscall.Stat_t).Gid)
	}

	response := readAgentSnapshot(t, socketPath, "request-agent-1")
	if response.Type != command.ResponseType || response.RequestID != "request-agent-1" || !response.OK {
		t.Fatalf("response envelope: %+v", response)
	}
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(response.Data, &sections); err != nil {
		t.Fatal(err)
	}
	if string(sections["schema_version"]) != `"snapshot.xui/v1"` || len(sections) != 11 {
		t.Fatalf("snapshot keys/version (want eleven keys): %s", response.Data)
	}
	for _, name := range []string{"system", "xray", "running_config", "traffic", "certificates", "runtime_confirmation", "management_health", "xray_online", "certificate_autonomy"} {
		var section map[string]json.RawMessage
		if err := json.Unmarshal(sections[name], &section); err != nil || len(section) != 3 || section["value"] == nil || section["duration_ns"] == nil || section["error"] == nil {
			t.Fatalf("invalid %s section: %s; %v", name, sections[name], err)
		}
	}
	var management struct {
		Value metrics.ManagementHealth `json:"value"`
		Error *string                  `json:"error"`
	}
	if err := json.Unmarshal(sections["management_health"], &management); err != nil || management.Value.NodeID != "node-agent-test" || management.Value.ObservedAt.IsZero() {
		t.Fatal("missing management provenance", err)
	}
	var confirmation struct {
		Value struct {
			Confirmed bool   `json:"confirmed"`
			Reason    string `json:"reason"`
		} `json:"value"`
		Error *string `json:"error"`
	}
	if err := json.Unmarshal(sections["runtime_confirmation"], &confirmation); err != nil || confirmation.Error != nil || confirmation.Value.Confirmed || confirmation.Value.Reason != "no_live_window" {
		t.Fatal("persisted state became a runtime confirmation", err)
	}
	var running struct {
		Value struct {
			RunningRevisionID string `json:"runningRevisionId"`
		} `json:"value"`
		Error *string `json:"error"`
	}
	if err := json.Unmarshal(sections["running_config"], &running); err != nil || running.Error != nil || running.Value.RunningRevisionID != "revision-agent" {
		t.Fatalf("running section: %+v; %v", running, err)
	}
	var traffic struct {
		Value struct {
			NodeID string `json:"node_id"`
			Source string `json:"source"`
			Node   *struct {
				InboundTotal  int64 `json:"inbound_total"`
				OutboundTotal int64 `json:"outbound_total"`
			} `json:"node"`
			Clients []struct {
				ScopeID     string    `json:"scope_id"`
				UplinkTotal int64     `json:"uplink_total"`
				UpdatedAt   time.Time `json:"updated_at"`
			} `json:"clients"`
			Inbounds []struct {
				ScopeID     string `json:"scope_id"`
				UplinkTotal int64  `json:"uplink_total"`
			} `json:"inbounds"`
			Outbounds []struct {
				ScopeID     string `json:"scope_id"`
				UplinkTotal int64  `json:"uplink_total"`
			} `json:"outbounds"`
		} `json:"value"`
		Error *string `json:"error"`
	}
	if err := json.Unmarshal(sections["traffic"], &traffic); err != nil || traffic.Error != nil || traffic.Value.NodeID != nodeID || traffic.Value.Source != "persisted_node_counters" || traffic.Value.Node == nil || traffic.Value.Node.InboundTotal != 101 || traffic.Value.Node.OutboundTotal != 202 || len(traffic.Value.Clients) != 1 || traffic.Value.Clients[0].ScopeID != "unbound-old-client" || traffic.Value.Clients[0].UplinkTotal != 303 || traffic.Value.Clients[0].UpdatedAt.Format(time.RFC3339Nano) != oldUpdatedAt || len(traffic.Value.Inbounds) != 1 || traffic.Value.Inbounds[0].UplinkTotal != 505 || len(traffic.Value.Outbounds) != 1 || traffic.Value.Outbounds[0].UplinkTotal != 707 {
		t.Fatalf("traffic section: %+v; %v", traffic, err)
	}
	var certificates struct {
		Value []cert.CertificateSnapshot `json:"value"`
		Error *string                    `json:"error"`
	}
	if err := json.Unmarshal(sections["certificates"], &certificates); err != nil || certificates.Error != nil || len(certificates.Value) != 1 || certificates.Value[0].CertificatePath != certificatePath || len(certificates.Value[0].DNSNames) != 1 || certificates.Value[0].DNSNames[0] != "node.example.test" || !certificates.Value[0].NotAfter.Equal(time.Date(2035, 1, 1, 0, 0, 0, 0, time.UTC)) || certificates.Value[0].LastResult.Outcome != "success" || certificates.Value[0].LastResult.Time.IsZero() {
		t.Fatalf("certificate section: %+v; %v", certificates, err)
	}
	var system struct {
		Value struct {
			Kernel *struct {
				Release string `json:"release"`
			} `json:"kernel"`
			Unavailable map[string]string `json:"unavailable"`
		} `json:"value"`
	}
	if err := json.Unmarshal(sections["system"], &system); err != nil || (system.Value.Kernel == nil && system.Value.Unavailable["kernel"] == "") {
		t.Fatalf("system source/unavailable: %+v; %v", system, err)
	}
	var xray struct {
		Value struct {
			Runtime *struct {
				PID int `json:"pid"`
			} `json:"runtime"`
			Unavailable map[string]string `json:"unavailable"`
		} `json:"value"`
	}
	if err := json.Unmarshal(sections["xray"], &xray); err != nil || (xray.Value.Runtime == nil && xray.Value.Unavailable["runtime"] == "") {
		t.Fatalf("Xray source/unavailable: %+v; %v", xray, err)
	}

	if err := os.Remove(certificatePath); err != nil {
		t.Fatal(err)
	}
	response = readAgentSnapshot(t, socketPath, "request-agent-2")
	if !response.OK || response.RequestID != "request-agent-2" {
		t.Fatalf("partial response envelope: %+v", response)
	}
	sections = nil
	if err := json.Unmarshal(response.Data, &sections); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(sections["running_config"], &running); err != nil || running.Error != nil || running.Value.RunningRevisionID != "revision-agent" {
		t.Fatalf("running state lost after certificate failure: %+v; %v", running, err)
	}
	if err := json.Unmarshal(sections["traffic"], &traffic); err != nil || traffic.Error != nil || len(traffic.Value.Clients) != 1 || traffic.Value.Clients[0].UplinkTotal != 303 {
		t.Fatalf("traffic lost after certificate failure: %+v; %v", traffic, err)
	}
	if err := json.Unmarshal(sections["certificates"], &certificates); err != nil || certificates.Value != nil || certificates.Error == nil || !strings.Contains(*certificates.Error, certificatePath) {
		t.Fatalf("certificate failure: %+v; %v", certificates, err)
	}

	cancel()
	select {
	case err := <-done:
		stopped = true
		if err != nil {
			t.Fatalf("RunAgent canceled: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("RunAgent did not stop on cancellation")
	}
	if _, err := os.Lstat(socketPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("owned socket remains after cancellation: %v", err)
	}
	for _, path := range openFDTargets(t) {
		if strings.HasPrefix(path, dbPath) {
			t.Fatalf("Node DB file descriptor remains open: %s", path)
		}
	}
}

func TestRunAgentRejectsMissingIdentityAndOccupiedSocket(t *testing.T) {
	root, err := os.MkdirTemp(os.TempDir(), "a-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(root, "state.db")
	socketPath := filepath.Join(root, "agent.sock")
	cfg := AgentConfig{StateDBPath: dbPath, IPCSocketPath: socketPath}
	if err := RunAgent(context.Background(), cfg); !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("missing node.id error = %v, want not found cause", err)
	}
	db, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	meta := core.NewMetaRepository(db)
	if err := meta.SetMeta(core.NodeIDMetaKey, "  "); err != nil {
		t.Fatal(err)
	}
	if err := RunAgent(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "identity metadata is blank") {
		t.Fatalf("blank node.id error = %v", err)
	}
	if err := meta.SetMeta(core.NodeIDMetaKey, "node-agent-test"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if err := RunAgent(context.Background(), cfg); !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("occupied socket error = %v, want EADDRINUSE", err)
	}
}

func waitForAgentSocket(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("unix", path, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("Agent socket %s did not become ready", path)
}

func readAgentSnapshot(t *testing.T, path, requestID string) command.CommandResponse {
	t.Helper()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	request, err := json.Marshal(command.CommandRequest{SchemaVersion: command.SchemaVersionV1, RequestID: requestID, Command: "snapshot", Payload: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(append(request, '\n')); err != nil {
		t.Fatal(err)
	}
	raw, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var response command.CommandResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatal(err)
	}
	return response
}

func installAgentTestCertificate(t *testing.T, root string, meta *core.MetaRepository) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "node.example.test"},
		DNSNames:     []string{"node.example.test"},
		NotBefore:    time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:     time.Date(2035, 1, 1, 0, 0, 0, 0, time.UTC),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	candidateCert := filepath.Join(root, "candidate.pem")
	candidateKey := filepath.Join(root, "candidate.key")
	installedCert := filepath.Join(root, "installed.pem")
	installedKey := filepath.Join(root, "installed.key")
	if err := os.WriteFile(candidateCert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(candidateKey, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cert.NewCertificateInstaller(meta).InstallCertificateFiles(cert.InstallCertificateInput{
		ProfileID: "node-profile", ExpectedDomains: []string{"node.example.test"},
		CertificatePath: candidateCert, PrivateKeyPath: candidateKey,
		TargetCertificatePath: installedCert, TargetPrivateKeyPath: installedKey,
		Recovery: &cert.InstallationRecovery{},
	}); err != nil {
		t.Fatal(err)
	}
	return installedCert
}

func openFDTargets(t *testing.T) []string {
	t.Helper()
	names, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	targets := make([]string, 0, len(names))
	for _, name := range names {
		target, err := os.Readlink(filepath.Join("/proc/self/fd", name.Name()))
		if err == nil {
			targets = append(targets, target)
		}
	}
	return targets
}
