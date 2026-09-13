package compiler_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCompileInboundsStableIdentitiesFromSQLiteThroughPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the SQLite-to-Xray integration test")
	}
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("XRAY_BINARY is not usable: %v", err)
	}

	versionOutput, err := exec.Command(binary, "version").Output()
	if err != nil {
		t.Fatalf("read pinned Xray version: %v", err)
	}
	version := strings.TrimSpace(string(versionOutput))
	if !strings.Contains(version, "26.7.28") || !strings.Contains(version, "5ca6f4b") {
		t.Fatalf("XRAY_BINARY version = %q, want pinned v26.7.28 / 5ca6f4b", version)
	}
	t.Logf("pinned Xray: %s", version)

	ctx := context.Background()
	db := openCompilerIdentityDB(t, ctx)
	defer db.Close()
	nodeID := "node-c17-f02-identity-integration"
	seedCompilerIdentityNode(t, db, nodeID)

	repository := storeclients.NewRepository(db, storecore.NewTransactor(db))
	globalClients := []controllerclients.GlobalClient{
		{
			ID:                   "client-control",
			Name:                 "control-display",
			Email:                "control-label@example.test",
			VLESSUUID:            "22222222-2222-4222-8222-222222222222",
			HY2Auth:              "control-hy2-auth",
			XrayUserStatIdentity: "control@Stable.example.test",
		},
		{
			ID:                   "client-target",
			Name:                 "target-display",
			Email:                "target-label@example.test",
			VLESSUUID:            "11111111-1111-4111-8111-111111111111",
			HY2Auth:              "target-hy2-auth",
			XrayUserStatIdentity: "Stable@Target@example.test",
		},
	}
	for _, global := range globalClients {
		if _, err := repository.Create(ctx, global); err != nil {
			t.Fatalf("ClientRepo.Create(%q) error = %v", global.ID, err)
		}
	}
	bindings := []controllerclients.NodeClientBinding{
		{
			NodeID:     nodeID,
			ClientID:   "client-control",
			InboundIDs: []string{"inbound-a", "inbound-b", "inbound-unselected", "inbound-hy2"},
			Enabled:    true,
		},
		{
			NodeID:     nodeID,
			ClientID:   "client-target",
			InboundIDs: []string{"inbound-a", "inbound-b", "inbound-unselected", "inbound-hy2"},
			Enabled:    true,
		},
	}
	for _, binding := range bindings {
		if _, err := repository.UpsertBinding(ctx, binding); err != nil {
			t.Fatalf("ClientRepo.UpsertBinding(%q) error = %v", binding.ClientID, err)
		}
	}

	views, err := controllerclients.NewNodeClientListReader(repository).ListNodeClients(ctx, nodeID)
	if err != nil {
		t.Fatalf("C09-F08 ListNodeClients() error = %v", err)
	}
	if len(views) != len(globalClients) {
		t.Fatalf("C09-F08 view length = %d, want %d", len(views), len(globalClients))
	}
	identities := make([]compiler.ClientStatIdentity, 0, len(views))
	credentials := make(map[string]controllerclients.GlobalClient, len(views))
	for _, view := range views {
		identities = append(identities, compiler.ClientStatIdentity{
			ClientID:             view.ClientID,
			XrayUserStatIdentity: view.XrayUserStatIdentity,
		})
		global, err := repository.Get(ctx, view.ClientID)
		if err != nil {
			t.Fatalf("ClientRepo.Get(%q) error = %v", view.ClientID, err)
		}
		credentials[view.ClientID] = global
	}

	apiPort := freeTCPPort(t)
	inboundAPort := freeTCPPort(t)
	inboundBPort := freeTCPPort(t)
	unselectedPort := freeTCPPort(t)
	hy2Port := freeUDPPort(t)
	certificateFile, keyFile := writeCompilerIdentityCertificate(t)

	inputs := make([]inbound.InboundIR, 0, 4)
	for _, spec := range []struct {
		id   string
		tag  string
		port int
	}{
		{id: "inbound-a", tag: "compiled-vless-a", port: inboundAPort},
		{id: "inbound-b", tag: "compiled-vless-b", port: inboundBPort},
		{id: "inbound-unselected", tag: "compiled-vless-unselected", port: unselectedPort},
	} {
		input, err := buildCompilerIdentityVLESS(
			spec.id,
			spec.tag,
			spec.port,
			views,
			credentials,
		)
		if err != nil {
			t.Fatalf("BuildVLESSInboundIR(%q) error = %v", spec.id, err)
		}
		inputs = append(inputs, input)
	}
	hy2Input, err := buildCompilerIdentityHysteria2(
		"inbound-hy2",
		"compiled-hysteria-in",
		hy2Port,
		certificateFile,
		keyFile,
		views,
		credentials,
	)
	if err != nil {
		t.Fatalf("BuildHysteria2InboundIR() error = %v", err)
	}
	inputs = append(inputs, hy2Input)

	before, err := json.Marshal(inputs)
	if err != nil {
		t.Fatalf("json.Marshal(inputs) error = %v", err)
	}
	compiled, err := compiler.CompileInbounds(inputs, identities)
	if err != nil {
		t.Fatalf("CompileInbounds() error = %v", err)
	}
	after, err := json.Marshal(inputs)
	if err != nil {
		t.Fatalf("json.Marshal(inputs after) error = %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("CompileInbounds() mutated typed inputs: before=%s after=%s", before, after)
	}
	assertCompilerIdentityMappings(t, compiled)

	configPath := writeCompilerIdentityXrayConfig(t, compiled, apiPort)
	testConfigOutput, err := exec.Command(binary, "run", "-test", "-c", configPath).CombinedOutput()
	if err != nil {
		t.Fatalf("pinned Xray rejected actual compiler output: %v\n%s", err, testConfigOutput)
	}

	apiEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	selectedA := bindingForCompilerInbound(t, compiled, "inbound-a")
	selectedB := bindingForCompilerInbound(t, compiled, "inbound-b")
	unselected := bindingForCompilerInbound(t, compiled, "inbound-unselected")
	targetEmail := coreEmailForCompilerClient(t, compiled, "client-target")
	controlEmail := coreEmailForCompilerClient(t, compiled, "client-control")
	targetUUID := credentials["client-target"].VLESSUUID
	controlUUID := credentials["client-control"].VLESSUUID

	process := exec.Command(binary, "run", "-c", configPath)
	var xrayLogs bytes.Buffer
	process.Stdout = &xrayLogs
	process.Stderr = &xrayLogs
	if err := process.Start(); err != nil {
		t.Fatalf("start pinned Xray with compiler output: %v", err)
	}
	processDone := make(chan struct{})
	go func() {
		_ = process.Wait()
		close(processDone)
	}()
	t.Cleanup(func() {
		_ = process.Process.Kill()
		select {
		case <-processDone:
		case <-time.After(2 * time.Second):
			t.Error("pinned Xray did not exit after cleanup")
		}
		if t.Failed() && xrayLogs.Len() > 0 {
			t.Logf("pinned Xray logs:\n%s", xrayLogs.String())
		}
	})

	waitForCompilerIdentityTCP(t, apiEndpoint, processDone)
	assertCompilerXrayUsers(t, binary, apiEndpoint, selectedA.Tag, targetEmail, controlEmail)
	assertCompilerXrayUsers(t, binary, apiEndpoint, selectedB.Tag, targetEmail, controlEmail)
	assertCompilerXrayUsers(t, binary, apiEndpoint, unselected.Tag, targetEmail, controlEmail)

	echo := startCompilerIdentityEcho(t)
	payload := []byte("c17-f02-stable-identity-roundtrip")
	assertCompilerIdentityRoundTrip(t, selectedA.Tag, inboundAPort, targetUUID, echo, payload)
	assertCompilerIdentityRoundTrip(t, selectedA.Tag, inboundAPort, controlUUID, echo, payload)
	assertCompilerIdentityRoundTrip(t, selectedB.Tag, inboundBPort, targetUUID, echo, payload)
	assertCompilerIdentityRoundTrip(t, selectedB.Tag, inboundBPort, controlUUID, echo, payload)
	assertCompilerIdentityRoundTrip(t, unselected.Tag, unselectedPort, targetUUID, echo, payload)

	provider := xray.NewUserProvider(apiEndpoint)
	removeContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := quota.DisableVLESSClient(removeContext, provider, quota.VLESSClientBinding{
		Email:       targetEmail,
		InboundTags: []string{selectedA.Tag, selectedB.Tag},
	}); err != nil {
		t.Fatalf("DisableVLESSClient() with compiler mappings error = %v", err)
	}

	assertCompilerXrayUsers(t, binary, apiEndpoint, selectedA.Tag, controlEmail)
	assertCompilerXrayUsers(t, binary, apiEndpoint, selectedB.Tag, controlEmail)
	assertCompilerXrayUsers(t, binary, apiEndpoint, unselected.Tag, targetEmail, controlEmail)
	if _, err := compilerIdentityVLESSRoundTrip(
		inboundAPort,
		targetUUID,
		echo.endpoint,
		payload,
	); err == nil {
		t.Fatal("removed target VLESS authentication still succeeded on selected inbound A")
	}
	if _, err := compilerIdentityVLESSRoundTrip(
		inboundBPort,
		targetUUID,
		echo.endpoint,
		payload,
	); err == nil {
		t.Fatal("removed target VLESS authentication still succeeded on selected inbound B")
	}
	assertCompilerIdentityRoundTrip(t, selectedA.Tag, inboundAPort, controlUUID, echo, payload)
	assertCompilerIdentityRoundTrip(t, selectedB.Tag, inboundBPort, controlUUID, echo, payload)
	assertCompilerIdentityRoundTrip(t, unselected.Tag, unselectedPort, targetUUID, echo, payload)
}

func openCompilerIdentityDB(t *testing.T, ctx context.Context) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db
}

func seedCompilerIdentityNode(t *testing.T, db *sql.DB, nodeID string) {
	t.Helper()
	credentialID := nodeID + "-credential"
	const timestamp = "2026-09-13T00:00:00Z"
	if _, err := db.Exec(`
INSERT INTO ssh_credentials (id, name, kind, username, encrypted_secret, created_at, updated_at)
VALUES (?, ?, 'password', ?, ?, ?, ?)`,
		credentialID,
		"c17-f02-integration-credential",
		"c17-f02-user",
		[]byte("opaque-secret"),
		timestamp,
		timestamp,
	); err != nil {
		t.Fatalf("seed credential: %v", err)
	}
	if _, err := db.Exec(`
INSERT INTO nodes (id, alias, host, ssh_port, credential_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		nodeID,
		"c17-f02-integration-node",
		"integration.example.com",
		22,
		credentialID,
		timestamp,
		timestamp,
	); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}

func buildCompilerIdentityVLESS(
	id, tag string,
	port int,
	views []controllerclients.NodeClientView,
	credentials map[string]controllerclients.GlobalClient,
) (inbound.InboundIR, error) {
	refs, clients := compilerIdentityClients(views, credentials, id, ir.ProtocolVLESS)
	resolved := inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: ir.InboundConfig{
				ID:             id,
				Tag:            tag,
				Protocol:       ir.ProtocolVLESS,
				Listen:         "127.0.0.1",
				Port:           port,
				ClientRefs:     refs,
				ProtocolConfig: json.RawMessage(`{"decryption":"none"}`),
			},
		},
		Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		Security:  security.SecurityConfig{Kind: security.KindNone},
	}
	return inbound.BuildVLESSInboundIR(resolved, clients)
}

func buildCompilerIdentityHysteria2(
	id, tag string,
	port int,
	certificateFile, keyFile string,
	views []controllerclients.NodeClientView,
	credentials map[string]controllerclients.GlobalClient,
) (inbound.InboundIR, error) {
	refs, clients := compilerIdentityClients(views, credentials, id, ir.ProtocolHysteria2)
	resolved := inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: ir.InboundConfig{
				ID:             id,
				Tag:            tag,
				Protocol:       ir.ProtocolHysteria2,
				Listen:         "127.0.0.1",
				Port:           port,
				ClientRefs:     refs,
				ProtocolConfig: json.RawMessage(`{"version":2}`),
			},
		},
		Transport: transport.Config{
			Kind:     transport.KindHysteria,
			Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60},
		},
		Security: security.SecurityConfig{
			Kind: security.KindTLS,
			TLS: &security.TLSSettings{
				Certificates: []security.TLSCertificate{{
					CertificateFile: certificateFile,
					KeyFile:         keyFile,
				}},
			},
		},
	}
	return inbound.BuildHysteria2InboundIR(resolved, clients)
}

func compilerIdentityClients(
	views []controllerclients.NodeClientView,
	credentials map[string]controllerclients.GlobalClient,
	inboundID string,
	protocol ir.ProtocolKind,
) ([]ir.ClientRef, []ir.GlobalClient) {
	refs := make([]ir.ClientRef, 0, len(views))
	clients := make([]ir.GlobalClient, 0, len(views))
	for _, view := range views {
		if !containsCompilerIdentity(view.Binding.InboundIDs, inboundID) {
			continue
		}
		global := credentials[view.ClientID]
		refs = append(refs, ir.ClientRef{
			ClientID: view.ClientID,
			Email:    "label-" + view.ClientID + "-" + inboundID,
		})
		clients = append(clients, ir.GlobalClient{
			ID:       global.ID,
			Name:     global.Name,
			Identity: compilerIdentityCredential(global, protocol),
		})
	}
	return refs, clients
}

func compilerIdentityCredential(global controllerclients.GlobalClient, protocol ir.ProtocolKind) json.RawMessage {
	if protocol == ir.ProtocolHysteria2 {
		return json.RawMessage(fmt.Sprintf(`{"hy2_auth":%q}`, global.HY2Auth))
	}
	return json.RawMessage(fmt.Sprintf(`{"uuid":%q}`, global.VLESSUUID))
}

func containsCompilerIdentity(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func assertCompilerIdentityMappings(t *testing.T, compiled compiler.CompiledInbounds) {
	t.Helper()
	if len(compiled.JSON) != 4 || len(compiled.ClientIdentities) != 2 || len(compiled.InboundBindings) != 4 {
		t.Fatalf("compiled sizes = JSON %d/client identities %d/bindings %d, want 4/2/4", len(compiled.JSON), len(compiled.ClientIdentities), len(compiled.InboundBindings))
	}
	if coreEmailForCompilerClient(t, compiled, "client-target") != "Stable@Target@example.test" {
		t.Fatal("target mapping did not preserve the persisted Core email spelling")
	}
	if coreEmailForCompilerClient(t, compiled, "client-control") != "control@Stable.example.test" {
		t.Fatal("control mapping did not preserve the persisted Core email spelling")
	}
	for _, value := range compiled.JSON {
		if strings.Contains(string(mustCompilerJSON(t, value)), "label-") {
			t.Fatalf("compiled Core JSON retained informational client label: %#v", value)
		}
		settings, ok := value["settings"].(map[string]any)
		if !ok {
			t.Fatalf("compiled settings type = %T", value["settings"])
		}
		clients, ok := settings["clients"].([]map[string]any)
		if !ok || len(clients) != 2 {
			t.Fatalf("compiled clients = %#v, want two typed members", settings["clients"])
		}
		if clients[0]["email"] != "control@Stable.example.test" || clients[1]["email"] != "Stable@Target@example.test" {
			t.Fatalf("compiled client emails = %#v, want persisted identities in view order", clients)
		}
	}
	for _, binding := range compiled.InboundBindings {
		if binding.Protocol != "vless" && binding.Protocol != "hysteria" {
			t.Fatalf("binding protocol = %q, want actual Core protocol", binding.Protocol)
		}
		if len(binding.ClientIDs) != 2 || binding.ClientIDs[0] != "client-control" || binding.ClientIDs[1] != "client-target" {
			t.Fatalf("binding members = %#v, want actual view order", binding.ClientIDs)
		}
	}
	if bindingForCompilerInbound(t, compiled, "inbound-hy2").Protocol != "hysteria" {
		t.Fatal("HY2 binding did not report actual Core protocol hysteria")
	}
}

func writeCompilerIdentityXrayConfig(t *testing.T, compiled compiler.CompiledInbounds, apiPort int) string {
	t.Helper()
	inbounds := []any{
		map[string]any{
			"tag":      "api",
			"listen":   "127.0.0.1",
			"port":     apiPort,
			"protocol": "dokodemo-door",
			"settings": map[string]any{"address": "127.0.0.1"},
		},
	}
	for _, value := range compiled.JSON {
		inbounds = append(inbounds, value)
	}
	config := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"api": map[string]any{
			"tag":      "api",
			"services": []string{"HandlerService"},
		},
		"inbounds": inbounds,
		"outbounds": []any{
			map[string]any{
				"tag":      "direct",
				"protocol": "freedom",
				"settings": map[string]any{
					"finalRules": []any{
						map[string]any{
							"action":  "allow",
							"network": "tcp",
							"ip":      []string{"127.0.0.0/8"},
						},
					},
				},
			},
		},
		"routing": map[string]any{
			"rules": []any{
				map[string]any{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"},
			},
		},
	}
	contents, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		t.Fatalf("marshal actual compiler Xray config: %v", err)
	}
	configPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(configPath, contents, 0o600); err != nil {
		t.Fatalf("write actual compiler Xray config: %v", err)
	}
	return configPath
}

func bindingForCompilerInbound(t *testing.T, compiled compiler.CompiledInbounds, inboundID string) compiler.InboundBinding {
	t.Helper()
	for _, binding := range compiled.InboundBindings {
		if binding.InboundID == inboundID {
			return binding
		}
	}
	t.Fatalf("compiled binding for %q not found", inboundID)
	return compiler.InboundBinding{}
}

func coreEmailForCompilerClient(t *testing.T, compiled compiler.CompiledInbounds, clientID string) string {
	t.Helper()
	for _, identity := range compiled.ClientIdentities {
		if identity.ClientID == clientID {
			return identity.CoreEmail
		}
	}
	t.Fatalf("compiled identity for %q not found", clientID)
	return ""
}

func assertCompilerXrayUsers(t *testing.T, binary, endpoint, tag string, expectedEmails ...string) {
	t.Helper()
	output, err := exec.Command(binary, "api", "inbounduser", "--server="+endpoint, "-tag="+tag).CombinedOutput()
	if err != nil {
		t.Fatalf("query actual compiler Xray users for %s: %v", tag, err)
	}
	var response struct {
		Users []struct {
			Email string `json:"email"`
		} `json:"users"`
	}
	if err := json.Unmarshal(output, &response); err != nil {
		t.Fatalf("decode actual compiler Xray users for %s: %v", tag, err)
	}
	got := make(map[string]struct{}, len(response.Users))
	for _, user := range response.Users {
		got[user.Email] = struct{}{}
	}
	if len(got) != len(expectedEmails) {
		t.Fatalf("actual compiler Xray users for %s = %d, want %d", tag, len(got), len(expectedEmails))
	}
	for _, email := range expectedEmails {
		if _, ok := got[email]; !ok {
			t.Fatalf("actual compiler Xray users for %s missing %q", tag, email)
		}
	}
}

func assertCompilerIdentityRoundTrip(t *testing.T, tag string, port int, id string, echo *compilerIdentityEcho, payload []byte) {
	t.Helper()
	got, err := compilerIdentityVLESSRoundTrip(port, id, echo.endpoint, payload)
	if err != nil {
		t.Fatalf("VLESS round-trip for %s on %s: %v", id, tag, err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("VLESS round-trip for %s on %s = %q, want %q", id, tag, got, payload)
	}
	if !echo.waitForConnection(time.Second) {
		t.Fatalf("VLESS round-trip for %s on %s did not reach destination", id, tag)
	}
}

func compilerIdentityVLESSRoundTrip(port int, id, destination string, payload []byte) ([]byte, error) {
	connection, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer connection.Close()
	_ = connection.SetDeadline(time.Now().Add(2 * time.Second))

	decodedID, err := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	if err != nil || len(decodedID) != 16 {
		return nil, fmt.Errorf("decode VLESS UUID: %w", err)
	}
	destinationHost, destinationPort, err := net.SplitHostPort(destination)
	if err != nil {
		return nil, fmt.Errorf("split VLESS destination: %w", err)
	}
	parsedPort, err := strconv.ParseUint(destinationPort, 10, 16)
	if err != nil {
		return nil, fmt.Errorf("parse VLESS destination port: %w", err)
	}
	destinationIP := net.ParseIP(destinationHost).To4()
	if destinationIP == nil {
		return nil, fmt.Errorf("VLESS destination is not IPv4: %s", destinationHost)
	}
	request := make([]byte, 0, 29+len(payload))
	request = append(request, 0)
	request = append(request, decodedID...)
	request = append(request, 0, 1, byte(parsedPort>>8), byte(parsedPort), 1)
	request = append(request, destinationIP...)
	request = append(request, payload...)
	if _, err := connection.Write(request); err != nil {
		return nil, err
	}

	responseHeader := make([]byte, 2)
	if _, err := io.ReadFull(connection, responseHeader); err != nil {
		return nil, err
	}
	if responseHeader[0] != 0 {
		return nil, fmt.Errorf("unexpected VLESS response version %d", responseHeader[0])
	}
	if responseHeader[1] != 0 {
		addons := make([]byte, int(responseHeader[1]))
		if _, err := io.ReadFull(connection, addons); err != nil {
			return nil, err
		}
	}
	response := make([]byte, len(payload))
	if _, err := io.ReadFull(connection, response); err != nil {
		return nil, err
	}
	return response, nil
}

type compilerIdentityEcho struct {
	endpoint    string
	connections chan struct{}
}

func startCompilerIdentityEcho(t *testing.T) *compilerIdentityEcho {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for compiler identity echo: %v", err)
	}
	echo := &compilerIdentityEcho{
		endpoint:    listener.Addr().String(),
		connections: make(chan struct{}, 16),
	}
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			select {
			case echo.connections <- struct{}{}:
			default:
			}
			go func() {
				defer connection.Close()
				buffer := make([]byte, 32*1024)
				for {
					read, err := connection.Read(buffer)
					if read > 0 {
						if _, writeErr := connection.Write(buffer[:read]); writeErr != nil {
							return
						}
					}
					if err != nil {
						return
					}
				}
			}()
		}
	}()
	t.Cleanup(func() { _ = listener.Close() })
	return echo
}

func (e *compilerIdentityEcho) waitForConnection(timeout time.Duration) bool {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-e.connections:
		return true
	case <-timer.C:
		return false
	}
}

func writeCompilerIdentityCertificate(t *testing.T) (string, string) {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate compiler identity TLS key: %v", err)
	}
	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		t.Fatalf("generate compiler identity certificate serial: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject:      pkix.Name{CommonName: "c17-f02-xray"},
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	certificateDER, err := x509.CreateCertificate(rand.Reader, template, template, &privateKey.PublicKey, privateKey)
	if err != nil {
		t.Fatalf("create compiler identity certificate: %v", err)
	}
	directory := t.TempDir()
	certificateFile := filepath.Join(directory, "server.crt")
	keyFile := filepath.Join(directory, "server.key")
	if err := os.WriteFile(certificateFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificateDER}), 0o600); err != nil {
		t.Fatalf("write compiler identity certificate: %v", err)
	}
	privateKeyDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatalf("marshal compiler identity TLS key: %v", err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateKeyDER}), 0o600); err != nil {
		t.Fatalf("write compiler identity TLS key: %v", err)
	}
	return certificateFile, keyFile
}

func mustCompilerJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	return data
}

func freeTCPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve local TCP port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("release local TCP port: %v", err)
	}
	return port
}

func freeUDPPort(t *testing.T) int {
	t.Helper()
	connection, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatalf("reserve local UDP port: %v", err)
	}
	port := connection.LocalAddr().(*net.UDPAddr).Port
	if err := connection.Close(); err != nil {
		t.Fatalf("release local UDP port: %v", err)
	}
	return port
}

func waitForCompilerIdentityTCP(t *testing.T, endpoint string, processDone <-chan struct{}) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", endpoint, 200*time.Millisecond)
		if err == nil {
			_ = connection.Close()
			return
		}
		select {
		case <-processDone:
			t.Fatalf("pinned Xray exited before %s became ready", endpoint)
		default:
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("pinned Xray endpoint %s did not become ready", endpoint)
}
