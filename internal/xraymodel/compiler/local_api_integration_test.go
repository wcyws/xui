package compiler_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const localAPIPinnedXraySHA256 = "64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d"

func TestCompileLocalAPIThroughPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned Xray local API integration test")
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
	contents, err := os.ReadFile(binary)
	if err != nil {
		t.Fatalf("read pinned Xray binary: %v", err)
	}
	digest := sha256.Sum256(contents)
	if got := hex.EncodeToString(digest[:]); got != localAPIPinnedXraySHA256 {
		t.Fatalf("XRAY_BINARY sha256 = %s, want pinned %s", got, localAPIPinnedXraySHA256)
	}
	t.Logf("pinned Xray: %s", version)

	apiEndpoint := reserveLocalAPIEndpoint(t)
	businessPort := freeTCPPort(t)
	const (
		inboundID   = "local-api-business"
		inboundTag  = "local-api-vless"
		outboundID  = "local-api-direct"
		outboundTag = "local-api-direct"
		clientID    = "local-api-client"
		clientEmail = "local-api-client@example.test"
	)

	resolvedInbound := inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: ir.InboundConfig{
				ID:                inboundID,
				Tag:               inboundTag,
				Protocol:          ir.ProtocolVLESS,
				Listen:            "127.0.0.1",
				Port:              businessPort,
				ClientRefs:        []ir.ClientRef{{ClientID: clientID, Email: "display-only-label"}},
				DefaultOutboundID: outboundID,
				ProtocolConfig:    json.RawMessage(`{"decryption":"none"}`),
			},
			ResolvedOutboundID: outboundID,
		},
		Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		Security:  security.SecurityConfig{Kind: security.KindNone},
	}
	businessInbound, err := inbound.BuildVLESSInboundIR(resolvedInbound, []ir.GlobalClient{{
		ID:       clientID,
		Identity: json.RawMessage(`{"uuid":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"}`),
	}})
	if err != nil {
		t.Fatalf("BuildVLESSInboundIR() error = %v", err)
	}
	compiledInbounds, err := compiler.CompileInbounds(
		[]inbound.InboundIR{businessInbound},
		[]compiler.ClientStatIdentity{{ClientID: clientID, XrayUserStatIdentity: clientEmail}},
	)
	if err != nil {
		t.Fatalf("CompileInbounds() error = %v", err)
	}

	resolvedOutbound := outbound.ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       outboundID,
				Tag:      outboundTag,
				Protocol: ir.ProtocolFreedom,
			},
		},
	}
	businessOutbound, err := outbound.BuildFreedomOutboundIR(resolvedOutbound)
	if err != nil {
		t.Fatalf("BuildFreedomOutboundIR() error = %v", err)
	}
	compiledOutbounds, err := compiler.CompileOutbounds([]outbound.OutboundIR{businessOutbound})
	if err != nil {
		t.Fatalf("CompileOutbounds() error = %v", err)
	}

	node := ir.NodeIR{
		Inbounds:  []ir.ResolvedInbound{resolvedInbound.ResolvedInbound},
		Outbounds: []ir.ResolvedOutbound{resolvedOutbound.ResolvedOutbound},
	}
	businessRouting, err := compiler.CompileMinimalRouting(node)
	if err != nil {
		t.Fatalf("CompileMinimalRouting() error = %v", err)
	}
	policyStats := compiler.CompilePolicyStats(node)
	localAPI, err := compiler.CompileLocalAPI(apiEndpoint)
	if err != nil {
		t.Fatalf("CompileLocalAPI() error = %v", err)
	}

	config := assembleLocalAPITestConfig(t, localAPI, compiledInbounds, compiledOutbounds, businessRouting, policyStats)
	configBytes, err := compiler.RenderCanonicalJSON(config)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON() error = %v", err)
	}
	configPath := filepath.Join(t.TempDir(), "xray.json")
	if err := os.WriteFile(configPath, configBytes, 0o600); err != nil {
		t.Fatalf("write pinned Xray config: %v", err)
	}

	testConfigOutput, err := exec.Command(binary, "run", "-test", "-c", configPath).CombinedOutput()
	if err != nil {
		t.Fatalf("pinned Xray rejected CompileLocalAPI output: %v\n%s", err, testConfigOutput)
	}

	process := exec.Command(binary, "run", "-c", configPath)
	var xrayLogs strings.Builder
	process.Stdout = &xrayLogs
	process.Stderr = &xrayLogs
	if err := process.Start(); err != nil {
		t.Fatalf("start pinned Xray with CompileLocalAPI output: %v", err)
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
	assertCompilerXrayUsers(t, binary, apiEndpoint, inboundTag, clientEmail)

	statsProvider := xray.NewStatsProvider(apiEndpoint)
	statsContext, cancelStats := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelStats()
	stats, err := statsProvider.QueryStats(statsContext, "inbound>>>xui-api>>>traffic", false)
	if err != nil {
		t.Fatalf("QueryStats() against pinned Xray: %v", err)
	}
	if len(stats) == 0 {
		t.Fatal("QueryStats() returned no xui-api traffic counters")
	}

	userProvider := xray.NewUserProvider(apiEndpoint)
	if err := userProvider.RemoveVLESSUser(statsContext, inboundTag, clientEmail); err != nil {
		t.Fatalf("RemoveVLESSUser() against pinned Xray: %v", err)
	}
	assertCompilerXrayUsers(t, binary, apiEndpoint, inboundTag)
}

func assembleLocalAPITestConfig(
	t *testing.T,
	localAPI compiler.CompiledLocalAPI,
	compiledInbounds compiler.CompiledInbounds,
	compiledOutbounds []map[string]any,
	businessRouting map[string]any,
	policyStats map[string]any,
) map[string]any {
	t.Helper()

	inbounds := make([]any, 0, 1+len(compiledInbounds.JSON))
	inbounds = append(inbounds, localAPI.Inbound)
	for _, value := range compiledInbounds.JSON {
		inbounds = append(inbounds, value)
	}

	businessRules, ok := businessRouting["rules"].([]any)
	if !ok {
		t.Fatalf("CompileMinimalRouting() rules type = %T, want []any", businessRouting["rules"])
	}
	rules := make([]any, 0, 1+len(businessRules))
	rules = append(rules, localAPI.Rule)
	rules = append(rules, businessRules...)

	config := map[string]any{
		"api":       localAPI.API,
		"inbounds":  inbounds,
		"outbounds": compiledOutbounds,
		"routing":   map[string]any{"rules": rules},
	}
	for key, value := range policyStats {
		config[key] = value
	}
	return config
}

func reserveLocalAPIEndpoint(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Fatalf("reserve local API endpoint: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("release local API endpoint: %v", err)
	}
	return net.JoinHostPort("127.0.0.2", strconv.Itoa(port))
}
