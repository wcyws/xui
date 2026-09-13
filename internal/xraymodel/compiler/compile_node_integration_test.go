package compiler_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

const compileNodePinnedXraySHA256 = "64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d"

func TestCompileNodeThroughPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned Xray CompileNode integration test")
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
	if got := hex.EncodeToString(digest[:]); got != compileNodePinnedXraySHA256 {
		t.Fatalf("XRAY_BINARY sha256 = %s, want pinned %s", got, compileNodePinnedXraySHA256)
	}
	t.Logf("pinned Xray: %s", version)

	node, identities := compileNodeFixture(t)
	t.Run("BuildNodeIR and final JSON", func(t *testing.T) {
		compiled, err := compiler.CompileNode(compiler.CompileInput{
			Node:                 node,
			ClientStatIdentities: identities,
			CoreType:             "xray",
			TargetVersion:        "26.7.28",
			APIAddress:           "127.0.0.1:10085",
		})
		if err != nil {
			t.Fatalf("CompileNode() error = %v", err)
		}
		assertCompileNodeAcceptedByXray(t, binary, compiled.JSON)
	})

	t.Run("legal raw patch", func(t *testing.T) {
		base, err := compiler.CompileNode(compiler.CompileInput{
			Node:                 node,
			ClientStatIdentities: identities,
			CoreType:             "xray",
			TargetVersion:        "26.7.28",
			APIAddress:           "127.0.0.1:10085",
		})
		if err != nil {
			t.Fatalf("base CompileNode() error = %v", err)
		}
		inbounds := cloneCompileNodeJSON(t, base.Config["inbounds"]).([]any)
		inbounds[1], inbounds[2] = inbounds[2], inbounds[1]
		compiled, err := compiler.CompileNode(compiler.CompileInput{
			Node:                 node,
			ClientStatIdentities: identities,
			CoreType:             "xray",
			TargetVersion:        "v26.7.28",
			APIAddress:           "127.0.0.1:10085",
			RawPatchPresent:      true,
			RawPatch: map[string]any{
				"log":      map[string]any{"loglevel": "warning"},
				"inbounds": inbounds,
			},
		})
		if err != nil {
			t.Fatalf("CompileNode() legal patch error = %v", err)
		}
		assertCompileNodeAcceptedByXray(t, binary, compiled.JSON)
	})
}

func assertCompileNodeAcceptedByXray(t *testing.T, binary string, configJSON []byte) {
	t.Helper()
	if !json.Valid(configJSON) {
		t.Fatalf("CompileNode() returned invalid JSON: %s", configJSON)
	}
	configPath := filepath.Join(t.TempDir(), "xray.json")
	if err := os.WriteFile(configPath, configJSON, 0o600); err != nil {
		t.Fatalf("write compiled Xray config: %v", err)
	}
	output, err := exec.Command(binary, "run", "-test", "-c", configPath).CombinedOutput()
	if err != nil {
		t.Fatalf("pinned Xray rejected CompileNode output: %v\n%s", err, output)
	}
}
