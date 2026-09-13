package deploy

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/node/xray"
)

func TestCheckBundleConfigPassesXraySuccessThrough(t *testing.T) {
	const (
		revisionID = "revision-bundle-7"
		stdout     = "bundle stdout\n"
		stderr     = "bundle stderr\n"
	)

	argsFile := filepath.Join(t.TempDir(), "argv")
	binary := writeCheckCandidateFakeXray(t, checkCandidateFakeXrayOptions{
		ArgsFile: argsFile,
		Stdout:   stdout,
		Stderr:   stderr,
		Exit:     0,
	})
	dir := t.TempDir()
	configPath := filepath.Join(dir, "candidate config.json")
	sentinels := map[string][]byte{
		configPath: []byte(`{"candidate":"temporary"}
`),
		filepath.Join(dir, "effective-config.json"): []byte(`{"effective":"keep"}
`),
		filepath.Join(dir, "traffic-policy.json"): []byte(`{"policy":"keep"}
`),
	}
	writeCheckCandidateSentinels(t, sentinels)

	got, err := CheckBundleConfig(bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV2,
		NodeID:        "node-7",
		RevisionID:    revisionID,
		CoreType:      "xray",
		CoreVersion:   "1.8.4",
	}, binary, configPath)
	if err != nil {
		t.Fatalf("CheckBundleConfig() error = %v, want nil", err)
	}

	want := ConfigCheckResult{
		RevisionID: revisionID,
		TestResult: xray.TestResult{
			Started:  true,
			ExitCode: 0,
			Stdout:   stdout,
			Stderr:   stderr,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CheckBundleConfig() = %#v, want %#v", got, want)
	}
	assertCheckCandidateSentinelsUnchanged(t, sentinels)

	wantArgs := []string{"run", "-test", "-c", configPath}
	if gotArgs := readCheckCandidateArgs(t, argsFile); !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("fake executable argv = %#v, want %#v", gotArgs, wantArgs)
	}
}

func TestCheckBundleConfigPreservesXrayRejection(t *testing.T) {
	const (
		revisionID = "revision-bundle-rejected-8"
		stdout     = "rejected stdout\n"
		stderr     = "rejected stderr\n"
	)

	binary := writeCheckCandidateFakeXray(t, checkCandidateFakeXrayOptions{
		Stdout: stdout,
		Stderr: stderr,
		Exit:   23,
	})
	dir := t.TempDir()
	configPath := filepath.Join(dir, "candidate config.json")
	sentinels := map[string][]byte{
		configPath: []byte(`{"candidate":"rejected"}
`),
		filepath.Join(dir, "effective-config.json"): []byte(`{"effective":"keep"}
`),
		filepath.Join(dir, "traffic-policy.json"): []byte(`{"policy":"keep"}
`),
	}
	writeCheckCandidateSentinels(t, sentinels)

	got, err := CheckBundleConfig(bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV2,
		NodeID:        "node-8",
		RevisionID:    revisionID,
		CoreType:      "xray",
		CoreVersion:   "1.8.4",
	}, binary, configPath)
	if err == nil {
		t.Fatal("CheckBundleConfig() error = nil, want provider failure")
	}
	assertCheckCandidateSentinelsUnchanged(t, sentinels)
	if !errors.Is(err, xray.ErrConfigInvalid) || !errors.Is(err, xray.ErrConfigTestFailed) {
		t.Fatalf("provider error categories were not preserved: %v", err)
	}

	var testErr *xray.TestConfigError
	if !errors.As(err, &testErr) {
		t.Fatalf("CheckBundleConfig() error type = %T, want *xray.TestConfigError", err)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("provider exit cause was not preserved: %v", err)
	}

	wantResult := xray.TestResult{
		Started:  true,
		ExitCode: 23,
		Stdout:   stdout,
		Stderr:   stderr,
	}
	if got != (ConfigCheckResult{RevisionID: revisionID, TestResult: wantResult}) {
		t.Fatalf("CheckBundleConfig() = %#v, want revision and rejected result", got)
	}
	if testErr.Result != wantResult || testErr.Binary != binary || testErr.ConfigPath != configPath {
		t.Fatalf("provider error details = %#v, want exact provider details", testErr)
	}
}

func TestCheckBundleConfigPreservesMissingBinaryFailure(t *testing.T) {
	const revisionID = "revision-bundle-missing-binary-9"

	binary := filepath.Join(t.TempDir(), "missing xray")
	configPath := filepath.Join(t.TempDir(), "candidate.json")
	got, err := CheckBundleConfig(bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV2,
		NodeID:        "node-9",
		RevisionID:    revisionID,
		CoreType:      "xray",
		CoreVersion:   "1.8.4",
	}, binary, configPath)
	if err == nil {
		t.Fatal("CheckBundleConfig() error = nil, want missing-binary failure")
	}
	if !errors.Is(err, xray.ErrBinaryNotFound) || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("provider missing-binary cause was not preserved: %v", err)
	}
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("provider path cause was not preserved: %v", err)
	}

	if got != (ConfigCheckResult{RevisionID: revisionID}) {
		t.Fatalf("CheckBundleConfig() = %#v, want revision and zero result", got)
	}
}

func TestCheckBundleConfigRejectsUnsupportedCoreWithoutExecution(t *testing.T) {
	for _, coreType := range []string{"", "sing-box"} {
		t.Run(coreType, func(t *testing.T) {
			const revisionID = "revision-bundle-unsupported-10"
			argsFile := filepath.Join(t.TempDir(), "argv")
			binary := writeCheckCandidateFakeXray(t, checkCandidateFakeXrayOptions{
				ArgsFile: argsFile,
			})

			got, err := CheckBundleConfig(bundle.Manifest{
				SchemaVersion: bundle.SchemaVersionV2,
				NodeID:        "node-10",
				RevisionID:    revisionID,
				CoreType:      coreType,
				CoreVersion:   "1.8.4",
			}, binary, filepath.Join(t.TempDir(), "candidate.json"))
			if err != ErrBundleCoreUnsupported {
				t.Fatalf("CheckBundleConfig() error = %v, want ErrBundleCoreUnsupported", err)
			}
			if got != (ConfigCheckResult{RevisionID: revisionID}) {
				t.Fatalf("CheckBundleConfig() = %#v, want revision and zero result", got)
			}
			if _, err := os.Stat(argsFile); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("unsupported Core executed binary or changed marker: stat error = %v", err)
			}
		})
	}
}
