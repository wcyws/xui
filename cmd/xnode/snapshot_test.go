package main

import (
	"bufio"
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
	"fmt"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/ipc/common"
	"github.com/wcyws/xui/internal/node/ipc/telemetry"
	"github.com/wcyws/xui/internal/node/metrics"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
)

func TestForwardSnapshotPreservesExactResponseAndRequest(t *testing.T) {
	data := []byte(`{"large":9007199254740993,"nested":{"value":12345678901234567890}}`)
	var requestRaw []byte
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(telemetry.CommandSnapshot, func(_ context.Context, request []byte) ([]byte, error) {
		requestRaw = append([]byte(nil), request...)
		return data, nil
	}); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	path := startSnapshotServer(t, registry)
	raw, envelope, err := forwardSnapshot(path)
	if err != nil {
		t.Fatalf("forwardSnapshot() error = %v", err)
	}
	if envelope.OK == nil || !*envelope.OK {
		t.Fatalf("snapshot envelope = %#v, want ok=true", envelope)
	}
	want := []byte(fmt.Sprintf(`{"type":"response","request_id":%q,"ok":true,"data":%s}
`, envelope.RequestID, data))
	if !bytes.Equal(raw, want) {
		t.Fatalf("response bytes = %q, want exact %q", raw, want)
	}

	var request command.CommandRequest
	if err := json.Unmarshal(requestRaw, &request); err != nil {
		t.Fatalf("decode request = %v; raw=%q", err, requestRaw)
	}
	if request.SchemaVersion != command.SchemaVersionV1 || request.RequestID != envelope.RequestID || request.Command != telemetry.CommandSnapshot || string(request.Payload) != `{}` {
		t.Fatalf("request = %+v, want v1/nonempty snapshot/empty payload", request)
	}
	if bytes.Contains(requestRaw, []byte{'\n'}) {
		t.Fatalf("dispatcher request unexpectedly retained framing newline: %q", requestRaw)
	}

	var output bytes.Buffer
	oldStdout := stdout
	stdout = &output
	t.Cleanup(func() { stdout = oldStdout })
	if err := writeSnapshotResponse(raw); err != nil {
		t.Fatalf("writeSnapshotResponse() error = %v", err)
	}
	if !bytes.Equal(output.Bytes(), raw) {
		t.Fatalf("stdout = %q, want original response bytes %q", output.Bytes(), raw)
	}
}

func TestForwardSnapshotUsesRealSnapshotServiceOverUnixSocket(t *testing.T) {
	fixture := newCLISnapshotFixture(t)
	if err := fixture.runningRepo.Upsert(stateslots.RunningConfigState{
		RequestedRevisionID: "revision-cli",
		RunningRevisionID:   "revision-cli",
		CoreType:            "xray",
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}); err != nil {
		t.Fatalf("RunningConfigRepo.Upsert() error = %v", err)
	}
	if _, err := fixture.counterRepo.AddDelta(
		counters.TrafficScope{Type: "node", ID: fixture.nodeID},
		counters.TrafficDelta{Uplink: 111, Downlink: 222},
		3, 111, 222, "boot-cli",
	); err != nil {
		t.Fatalf("CounterRepo.AddDelta() error = %v", err)
	}
	certificatePath := installCLISnapshotCertificate(t, fixture.meta)

	service := metrics.NewNodeSnapshotService(fixture.collectors)
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(telemetry.CommandSnapshot, telemetry.NewSnapshotHandler(service)); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}
	path := startSnapshotServer(t, registry)

	raw, envelope, err := forwardSnapshot(path)
	if err != nil {
		t.Fatalf("forwardSnapshot(populated) error = %v", err)
	}
	if envelope.OK == nil || !*envelope.OK {
		t.Fatalf("populated envelope = %#v, want ok=true", envelope)
	}
	sections := decodeSnapshotSections(t, raw)
	if string(sections["running_config"].Value) == "null" || sections["running_config"].Error != nil {
		t.Fatalf("running section = %s/%v, want persisted success", sections["running_config"].Value, sections["running_config"].Error)
	}
	var traffic struct {
		Node *struct {
			InboundTotal  int64 `json:"inbound_total"`
			OutboundTotal int64 `json:"outbound_total"`
		} `json:"node"`
	}
	if err := json.Unmarshal(sections["traffic"].Value, &traffic); err != nil {
		t.Fatalf("decode traffic section = %v", err)
	}
	if traffic.Node == nil || traffic.Node.InboundTotal != 111 || traffic.Node.OutboundTotal != 222 || sections["traffic"].Error != nil {
		t.Fatalf("traffic section = %#v/%v, want real persisted node values", traffic, sections["traffic"].Error)
	}
	var certificates []cert.CertificateSnapshot
	if err := json.Unmarshal(sections["certificates"].Value, &certificates); err != nil {
		t.Fatalf("decode certificate section = %v", err)
	}
	if len(certificates) != 1 || sections["certificates"].Error != nil {
		t.Fatalf("certificate section = %#v/%v, want installed certificate", certificates, sections["certificates"].Error)
	}

	if err := os.Remove(certificatePath); err != nil {
		t.Fatalf("remove installed certificate = %v", err)
	}
	raw, envelope, err = forwardSnapshot(path)
	if err != nil {
		t.Fatalf("forwardSnapshot(partial certificate failure) error = %v", err)
	}
	if envelope.OK == nil || !*envelope.OK {
		t.Fatalf("partial envelope = %#v, want ok=true", envelope)
	}
	sections = decodeSnapshotSections(t, raw)
	if string(sections["running_config"].Value) == "null" || sections["running_config"].Error != nil || sections["traffic"].Error != nil {
		t.Fatalf("partial independent sections = running=%s/%v traffic=%s/%v, want retained successes", sections["running_config"].Value, sections["running_config"].Error, sections["traffic"].Value, sections["traffic"].Error)
	}
	if string(sections["certificates"].Value) != "null" || sections["certificates"].Error == nil {
		t.Fatalf("partial certificate section = %s/%v, want null value and source error", sections["certificates"].Value, sections["certificates"].Error)
	}
}

func TestForwardSnapshotConnectionFailureCannotSucceed(t *testing.T) {
	_, _, err := forwardSnapshot(filepath.Join(t.TempDir(), "missing.sock"))
	if err == nil {
		t.Fatal("forwardSnapshot() error = nil, want connection failure")
	}
	if !strings.Contains(err.Error(), "connect to Agent IPC socket") {
		t.Fatalf("forwardSnapshot() error = %v, want explicit connection diagnostic", err)
	}
}

func TestRealCLIUsesCanonicalConfigInIsolatedProcess(t *testing.T) {
	data := []byte(`{"value":"isolated-config"}`)
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(telemetry.CommandSnapshot, func(context.Context, []byte) ([]byte, error) {
		return data, nil
	}); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}
	output, diagnostics, err := runIsolatedCLI(t, canonicalAgentConfig(), func(socketPath string) {
		startSnapshotServerAt(t, registry, socketPath)
	}, "snapshot", "--json")
	if err != nil {
		t.Fatalf("real xnode snapshot with isolated canonical config: %v\nstdout=%q\nstderr=%s", err, output, diagnostics)
	}
	var response command.CommandResponse
	if err := json.Unmarshal(bytes.TrimSuffix(output, []byte{'\n'}), &response); err != nil {
		t.Fatalf("decode real CLI response: %v; stdout=%q", err, output)
	}
	if response.Type != command.ResponseType || !response.OK || string(response.Data) != string(data) {
		t.Fatalf("real CLI response = %+v, want original successful data", response)
	}
}

func TestRealCLIRejectsMissingAndInvalidCanonicalConfig(t *testing.T) {
	cases := []struct {
		name   string
		config []byte
	}{
		{name: "missing"},
		{name: "invalid", config: []byte(`{"core":{"type":"xray"}}`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, diagnostics, err := runIsolatedCLI(t, tc.config, nil, "snapshot", "--json")
			if err == nil {
				t.Fatalf("snapshot with %s config succeeded", tc.name)
			}
			if len(output) != 0 {
				t.Fatalf("snapshot with %s config wrote stdout: %q", tc.name, output)
			}
			if !bytes.Contains(diagnostics, []byte("node.agent_config_load_failed")) {
				t.Fatalf("snapshot with %s config stderr = %q, want config failure", tc.name, diagnostics)
			}
		})
	}
}

func TestRealCLIReportsDaemonAndProtocolFailures(t *testing.T) {
	t.Run("daemon ok=false", func(t *testing.T) {
		registry := common.NewCommandRegistry()
		if err := registry.RegisterCommand(telemetry.CommandSnapshot, func(context.Context, []byte) ([]byte, error) {
			return nil, errors.New("snapshot provider failed")
		}); err != nil {
			t.Fatalf("RegisterCommand() error = %v", err)
		}
		output, diagnostics, err := runIsolatedCLI(t, canonicalAgentConfig(), func(socketPath string) {
			startSnapshotServerAt(t, registry, socketPath)
		}, "snapshot", "--json")
		if err == nil {
			t.Fatal("daemon ok=false response returned success")
		}
		var response command.CommandResponse
		if decodeErr := json.Unmarshal(bytes.TrimSuffix(output, []byte{'\n'}), &response); decodeErr != nil {
			t.Fatalf("decode daemon failure stdout: %v; stdout=%q", decodeErr, output)
		}
		if response.OK || response.Error == nil || !bytes.Contains(diagnostics, []byte("snapshot command failed")) {
			t.Fatalf("daemon failure response=%+v stderr=%q, want ok=false and diagnostic", response, diagnostics)
		}
	})

	t.Run("malformed protocol", func(t *testing.T) {
		output, diagnostics, err := runIsolatedCLI(t, canonicalAgentConfig(), func(socketPath string) {
			startMalformedSnapshotServer(t, socketPath)
		}, "snapshot", "--json")
		if err == nil {
			t.Fatal("malformed protocol returned success")
		}
		if len(output) != 0 || !bytes.Contains(diagnostics, []byte("decode snapshot response")) {
			t.Fatalf("malformed protocol stdout=%q stderr=%q, want empty stdout and decode diagnostic", output, diagnostics)
		}
	})
}

func canonicalAgentConfig() []byte {
	return []byte(`{"ipc_socket_path":"/run/xui/agent.sock","core":{"type":"xray","api_address":"127.0.0.1:10085"}}`)
}

func runIsolatedCLI(t *testing.T, config []byte, serve func(string), args ...string) ([]byte, []byte, error) {
	t.Helper()
	if err := exec.Command("sudo", "-n", "id").Run(); err != nil {
		t.Skipf("non-interactive sudo unavailable: %v", err)
	}
	chrootRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(chrootRoot, "etc", "xui", "agent"), 0o700); err != nil {
		t.Fatalf("create isolated Agent config directory: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(chrootRoot, "run", "xui"), 0o700); err != nil {
		t.Fatalf("create isolated Agent socket directory: %v", err)
	}
	if serve != nil {
		serve(filepath.Join(chrootRoot, "run", "xui", "agent.sock"))
	}
	if config != nil {
		if err := os.WriteFile(filepath.Join(chrootRoot, "etc", "xui", "agent", "config.json"), config, 0o600); err != nil {
			t.Fatalf("write isolated Agent config: %v", err)
		}
	}

	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller() failed")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "../.."))
	xnodePath := filepath.Join(chrootRoot, "xnode")
	build := exec.Command("/usr/local/go/bin/go", "build", "-o", xnodePath, "./cmd/xnode")
	build.Dir = repoRoot
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build real xnode: %v\n%s", err, output)
	}

	processArgs := append([]string{"sudo", "-n", "chroot", chrootRoot, "/xnode"}, args...)
	process := exec.Command(processArgs[0], processArgs[1:]...)
	var output, diagnostics bytes.Buffer
	process.Stdout = &output
	process.Stderr = &diagnostics
	err := process.Run()
	return output.Bytes(), diagnostics.Bytes(), err
}

func startMalformedSnapshotServer(t *testing.T, path string) {
	t.Helper()
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatalf("net.Listen(unix) error = %v", err)
	}
	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		_, readErr := bufio.NewReader(conn).ReadBytes('\n')
		if readErr == nil {
			_, readErr = conn.Write([]byte("not-json\n"))
		}
		done <- readErr
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, net.ErrClosed) {
				t.Errorf("malformed server error = %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("malformed server did not stop during cleanup")
		}
	})
}

func TestCmdSnapshotRequiresJSONAndRejectsBusinessArguments(t *testing.T) {
	oldStdout, oldStderr := stdout, stderr
	var output, diagnostics bytes.Buffer
	stdout, stderr = &output, &diagnostics
	t.Cleanup(func() { stdout, stderr = oldStdout, oldStderr })

	if err := cmdSnapshot(nil); err == nil || !strings.Contains(err.Error(), "requires --json") {
		t.Fatalf("cmdSnapshot() error = %v, want --json requirement", err)
	}
	if err := cmdSnapshot([]string{"--json", "node-id"}); err == nil || !strings.Contains(err.Error(), "unexpected non-flag") {
		t.Fatalf("cmdSnapshot(positional) error = %v, want rejected business argument", err)
	}
	if output.Len() != 0 {
		t.Fatalf("invalid snapshot invocation wrote stdout: %q", output.String())
	}
}

type cliSnapshotFixture struct {
	db          *sql.DB
	meta        *statecore.MetaRepository
	nodeID      string
	runningRepo *stateslots.RunningConfigRepo
	counterRepo *counters.CounterRepo
	collectors  metrics.NodeSnapshotCollectors
}

func newCLISnapshotFixture(t *testing.T) cliSnapshotFixture {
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
	const configuredNodeID = "node-cli-snapshot"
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
	return cliSnapshotFixture{
		db:          db,
		meta:        meta,
		nodeID:      stableNodeID,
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

func installCLISnapshotCertificate(t *testing.T, meta *statecore.MetaRepository) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey() error = %v", err)
	}
	notAfter := time.Date(2035, 6, 1, 12, 0, 0, 0, time.UTC)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "node.example.test"},
		DNSNames:     []string{"node.example.test"},
		NotBefore:    time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("CreateCertificate() error = %v", err)
	}
	certificatePEM := pemEncodeCertificate(der)
	privateKeyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("MarshalPKCS8PrivateKey() error = %v", err)
	}
	privateKeyPEM := pemEncodePrivateKey(privateKeyDER)
	root := t.TempDir()
	candidateCertificatePath := filepath.Join(root, "candidate.pem")
	candidatePrivateKeyPath := filepath.Join(root, "candidate.key")
	targetCertificatePath := filepath.Join(root, "installed.pem")
	targetPrivateKeyPath := filepath.Join(root, "installed.key")
	if err := os.WriteFile(candidateCertificatePath, certificatePEM, 0o600); err != nil {
		t.Fatalf("write candidate certificate = %v", err)
	}
	if err := os.WriteFile(candidatePrivateKeyPath, privateKeyPEM, 0o600); err != nil {
		t.Fatalf("write candidate private key = %v", err)
	}
	if err := cert.NewCertificateInstaller(meta).InstallCertificateFiles(cert.InstallCertificateInput{
		ProfileID:             "node-profile",
		ExpectedDomains:       []string{"node.example.test"},
		CertificatePath:       candidateCertificatePath,
		PrivateKeyPath:        candidatePrivateKeyPath,
		TargetCertificatePath: targetCertificatePath,
		TargetPrivateKeyPath:  targetPrivateKeyPath,
		Recovery:              &cert.InstallationRecovery{},
	}); err != nil {
		t.Fatalf("InstallCertificateFiles() error = %v", err)
	}
	return targetCertificatePath
}

func pemEncodeCertificate(der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func pemEncodePrivateKey(der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

type cliSnapshotSection struct {
	Value      json.RawMessage `json:"value"`
	DurationNS int64           `json:"duration_ns"`
	Error      *string         `json:"error"`
}

func decodeSnapshotSections(t *testing.T, raw []byte) map[string]cliSnapshotSection {
	t.Helper()
	var response command.CommandResponse
	if err := json.Unmarshal(bytes.TrimSuffix(raw, []byte{'\n'}), &response); err != nil {
		t.Fatalf("decode command response = %v; raw=%q", err, raw)
	}
	if response.Type != command.ResponseType || !response.OK || response.Error != nil {
		t.Fatalf("response envelope = %+v, want successful response", response)
	}
	var rawSections map[string]json.RawMessage
	if err := json.Unmarshal(response.Data, &rawSections); err != nil {
		t.Fatalf("decode snapshot data = %v", err)
	}
	sections := make(map[string]cliSnapshotSection, 5)
	for _, key := range []string{"system", "xray", "running_config", "traffic", "certificates"} {
		rawSection, ok := rawSections[key]
		if !ok {
			t.Fatalf("snapshot data missing %q: %#v", key, rawSections)
		}
		var section cliSnapshotSection
		if err := json.Unmarshal(rawSection, &section); err != nil {
			t.Fatalf("decode snapshot section %q = %v", key, err)
		}
		sections[key] = section
	}
	return sections
}

func startSnapshotServer(t *testing.T, registry *common.CommandRegistry) string {
	t.Helper()
	parent := t.TempDir()
	if err := os.Chmod(parent, 0o700); err != nil {
		t.Fatalf("chmod socket parent = %v", err)
	}
	return startSnapshotServerAt(t, registry, filepath.Join(parent, "agent.sock"))
}

func startSnapshotServerAt(t *testing.T, registry *common.CommandRegistry, path string) string {
	t.Helper()
	listener, err := common.ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket() error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- common.ServeCommands(ctx, listener, registry) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("ServeCommands() cleanup error = %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("ServeCommands() did not stop during cleanup")
		}
	})
	return path
}
