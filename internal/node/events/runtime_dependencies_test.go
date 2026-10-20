//go:build linux

package events_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/node/events"
)

func TestRuntimeDependenciesRetainActualCoreAssetOrigins(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"geoip.dat", "geosite.dat", "wren.dat"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	// An actual child environment selects the assets. This tests origin
	// resolution only; the integration proof uses the official Core itself.
	process := exec.Command("/bin/sleep", "30")
	process.Env = append(os.Environ(), "xray.location.asset="+root)
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = process.Process.Kill(); _ = process.Wait() })
	config := []byte(`{"routing":{"rules":[{"ip":["!geoip:private","ext-ip:wren.dat:own"],"domain":["geosite:cn"]}]}}`)
	got, err := events.RuntimeDependencies(config, "/unused/xray", process.Process.Pid)
	want := []string{filepath.Join(root, "geoip.dat"), filepath.Join(root, "geosite.dat"), filepath.Join(root, "wren.dat")}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("exact asset origins = %v, %v; want %v", got, err, want)
	}
	if _, err := events.RuntimeDependencies([]byte(`{"routing":{"rules":[{"domain":["ext:missing-wren.dat:own"]}]}}`), "/unused/xray", process.Process.Pid); err == nil {
		t.Fatal("missing runtime asset was not rejected")
	}
}
