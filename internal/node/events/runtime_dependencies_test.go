//go:build linux

package events_test

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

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
	process := environmentProcess(t, "xray.location.asset="+root)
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

func TestRelativeCertificateInputsUseActualCoreCertificateDirectory(t *testing.T) {
	root := t.TempDir()
	process := environmentProcess(t, "xray.location.cert="+root)
	files, err := events.RuntimeCertificates([]byte(`{"streamSettings":{"tlsSettings":{"certificates":[{"certificateFile":"wren.pem","keyFile":"wren.key"}]}}}`), "/unused/xray", process.Process.Pid)
	want := map[string]string{"wren.pem": filepath.Join(root, "wren.pem"), "wren.key": filepath.Join(root, "wren.key")}
	if err != nil || !reflect.DeepEqual(files, want) {
		t.Fatalf("relative certificate origins = %v,%v; want %v", files, err, want)
	}
}

func TestRecoveryEnvironmentProcess(t *testing.T) {
	if os.Getenv("XUI_RECOVERY_ENV_PROCESS") != "1" {
		return
	}
	fmt.Println("ready")
	time.Sleep(time.Minute)
	os.Exit(0)
}
func environmentProcess(t *testing.T, entry string) *exec.Cmd {
	t.Helper()
	process := exec.Command(os.Args[0], "-test.run=^TestRecoveryEnvironmentProcess$")
	process.Env = append(os.Environ(), "XUI_RECOVERY_ENV_PROCESS=1", entry)
	output, err := process.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = process.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = process.Process.Kill(); _ = process.Wait() })
	// Observe actual user-space readiness before reading /proc's environment.
	if ready, err := bufio.NewReader(output).ReadString('\n'); err != nil || ready != "ready\n" {
		t.Fatalf("process readiness = %q,%v", ready, err)
	}
	return process
}
