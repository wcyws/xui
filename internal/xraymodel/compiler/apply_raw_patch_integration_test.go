package compiler_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

func TestApplyRawPatchThroughPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned Xray ApplyRawPatch integration test")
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

	apiEndpoint := "127.0.0.1:" + strconv.Itoa(freeTCPPort(t))
	businessPort := freeTCPPort(t)
	config := applyRawPatchTestConfigAt(t, apiEndpoint, businessPort)
	final, err := compiler.ApplyRawPatch(config, map[string]any{
		"log":     map[string]any{"loglevel": "warning"},
		"routing": map[string]any{"domainStrategy": "AsIs"},
		"policy": map[string]any{"levels": map[string]any{
			"0": map[string]any{"connIdle": 60},
		}},
	})
	if err != nil {
		t.Fatalf("ApplyRawPatch() error = %v", err)
	}
	configBytes, err := compiler.RenderCanonicalJSON(final)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON(ApplyRawPatch()) error = %v", err)
	}
	configPath := filepath.Join(t.TempDir(), "xray.json")
	if err := os.WriteFile(configPath, configBytes, 0o600); err != nil {
		t.Fatalf("write pinned Xray config: %v", err)
	}
	checkOutput, err := exec.Command(binary, "run", "-test", "-c", configPath).CombinedOutput()
	if err != nil {
		t.Fatalf("pinned Xray rejected ApplyRawPatch output: %v\n%s", err, checkOutput)
	}

	process := exec.Command(binary, "run", "-c", configPath)
	var xrayLogs strings.Builder
	process.Stdout = &xrayLogs
	process.Stderr = &xrayLogs
	if err := process.Start(); err != nil {
		t.Fatalf("start pinned Xray with ApplyRawPatch output: %v", err)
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
	statsProvider := xray.NewStatsProvider(apiEndpoint)
	statsContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stats, err := statsProvider.QueryStats(statsContext, "inbound>>>xui-api>>>traffic", false)
	if err != nil {
		t.Fatalf("StatsService QueryStats() against ApplyRawPatch output: %v", err)
	}
	if len(stats) == 0 {
		t.Fatal("StatsService QueryStats() returned no xui-api counter")
	}
	assertCompilerXrayUsers(t, binary, apiEndpoint, "apply-raw-patch-vless", "stable-client@example.test")
}
