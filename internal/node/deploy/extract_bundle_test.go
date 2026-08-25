package deploy

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func TestExtractBundleWritesKnownComponentsToFixedPaths(t *testing.T) {
	root := t.TempDir()
	bundlePath := filepath.Join(root, "bundle.json")
	staging := filepath.Join(root, "staging")
	wire := []byte(`{"manifest":{},"components":[{"name":"../../hostile-core","kind":"core-config","json":{"z": [1, 2], "a": true}},{"name":"policy/../../hostile-policy","kind":"traffic-policy","json":{"rules": ["opaque", null]}}]}`)
	if err := os.WriteFile(bundlePath, wire, 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", bundlePath, err)
	}

	got, err := ExtractBundle(bundlePath, staging)
	if err != nil {
		t.Fatalf("ExtractBundle(%q, %q): %v", bundlePath, staging, err)
	}

	want := ExtractReport{
		CoreConfigPath:    filepath.Join(staging, "core", "config.json"),
		TrafficPolicyPath: filepath.Join(staging, "policy", "traffic-policy.json"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ExtractBundle() report = %#v, want %#v", got, want)
	}

	for path, wantBytes := range map[string][]byte{
		want.CoreConfigPath:    []byte(`{"z": [1, 2], "a": true}`),
		want.TrafficPolicyPath: []byte(`{"rules": ["opaque", null]}`),
	} {
		gotBytes, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile(%q): %v", path, err)
		}
		if !reflect.DeepEqual(gotBytes, wantBytes) {
			t.Fatalf("extracted %q = %s, want exact opaque bytes %s", path, gotBytes, wantBytes)
		}
	}
}

func TestExtractBundleOmitsMissingKnownAndUnknownKinds(t *testing.T) {
	root := t.TempDir()
	bundlePath := filepath.Join(root, "bundle.json")
	staging := filepath.Join(root, "staging")
	wire := []byte(`{"manifest":{},"components":[{"name":"future-component","kind":"future-kind","json":{"opaque":true}}]}`)
	if err := os.WriteFile(bundlePath, wire, 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", bundlePath, err)
	}

	got, err := ExtractBundle(bundlePath, staging)
	if err != nil {
		t.Fatalf("ExtractBundle(%q, %q): %v", bundlePath, staging, err)
	}
	if got != (ExtractReport{}) {
		t.Fatalf("ExtractBundle() report = %#v, want zero report", got)
	}

	entries, err := os.ReadDir(staging)
	if err != nil {
		t.Fatalf("ReadDir(%q): %v", staging, err)
	}
	if len(entries) != 0 {
		t.Fatalf("staging entries = %#v, want no materialized unknown or missing components", entries)
	}
}

func TestExtractBundleRejectsExistingStagingWithoutMutation(t *testing.T) {
	root := t.TempDir()
	bundlePath := filepath.Join(root, "bundle.json")
	wire := []byte(`{"manifest":{},"components":[{"name":"core","kind":"core-config","json":{"value":1}}]}`)
	if err := os.WriteFile(bundlePath, wire, 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", bundlePath, err)
	}

	cases := []struct {
		name  string
		setup func(*testing.T, string) func(*testing.T)
	}{
		{
			name: "file",
			setup: func(t *testing.T, staging string) func(*testing.T) {
				t.Helper()
				want := []byte("keep-file")
				if err := os.WriteFile(staging, want, 0o640); err != nil {
					t.Fatalf("WriteFile(%q): %v", staging, err)
				}
				return func(t *testing.T) {
					t.Helper()
					got, err := os.ReadFile(staging)
					if err != nil {
						t.Fatalf("ReadFile(%q): %v", staging, err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("existing file bytes = %q, want %q", got, want)
					}
				}
			},
		},
		{
			name: "empty directory",
			setup: func(t *testing.T, staging string) func(*testing.T) {
				t.Helper()
				if err := os.Mkdir(staging, 0o750); err != nil {
					t.Fatalf("Mkdir(%q): %v", staging, err)
				}
				return func(t *testing.T) {
					t.Helper()
					entries, err := os.ReadDir(staging)
					if err != nil {
						t.Fatalf("ReadDir(%q): %v", staging, err)
					}
					if len(entries) != 0 {
						t.Fatalf("existing empty directory entries = %#v, want empty", entries)
					}
				}
			},
		},
		{
			name: "non-empty directory",
			setup: func(t *testing.T, staging string) func(*testing.T) {
				t.Helper()
				if err := os.Mkdir(staging, 0o750); err != nil {
					t.Fatalf("Mkdir(%q): %v", staging, err)
				}
				child := filepath.Join(staging, "keep.txt")
				want := []byte("keep-child")
				if err := os.WriteFile(child, want, 0o640); err != nil {
					t.Fatalf("WriteFile(%q): %v", child, err)
				}
				return func(t *testing.T) {
					t.Helper()
					got, err := os.ReadFile(child)
					if err != nil {
						t.Fatalf("ReadFile(%q): %v", child, err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("existing child bytes = %q, want %q", got, want)
					}
				}
			},
		},
		{
			name: "symlink",
			setup: func(t *testing.T, staging string) func(*testing.T) {
				t.Helper()
				target := filepath.Join(filepath.Dir(staging), "symlink-target")
				want := []byte("keep-target")
				if err := os.WriteFile(target, want, 0o640); err != nil {
					t.Fatalf("WriteFile(%q): %v", target, err)
				}
				if err := os.Symlink(target, staging); err != nil {
					t.Fatalf("Symlink(%q, %q): %v", target, staging, err)
				}
				return func(t *testing.T) {
					t.Helper()
					gotTarget, err := os.Readlink(staging)
					if err != nil {
						t.Fatalf("Readlink(%q): %v", staging, err)
					}
					if gotTarget != target {
						t.Fatalf("symlink target = %q, want %q", gotTarget, target)
					}
					got, err := os.ReadFile(target)
					if err != nil {
						t.Fatalf("ReadFile(%q): %v", target, err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("symlink target bytes = %q, want %q", got, want)
					}
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			staging := filepath.Join(root, "staging-"+tc.name)
			checkUnchanged := tc.setup(t, staging)
			got, err := ExtractBundle(bundlePath, staging)
			if got != (ExtractReport{}) {
				t.Fatalf("ExtractBundle() report = %#v on conflict, want zero report", got)
			}
			assertExtractError(t, err, CodeBundleExtractStagingConflict, "staging_conflict", bundlePath, staging)
			if !errors.Is(err, ErrBundleExtractStagingConflict) {
				t.Fatalf("errors.Is(err, ErrBundleExtractStagingConflict) = false: %v", err)
			}
			checkUnchanged(t)
		})
	}
}

func TestExtractBundleDecodesBeforeCreatingStaging(t *testing.T) {
	root := t.TempDir()
	staging := filepath.Join(root, "staging")
	cases := []struct {
		name string
		wire []byte
	}{
		{
			name: "malformed",
			wire: []byte(`{"manifest":`),
		},
		{
			name: "trailing second value",
			wire: []byte(`{"manifest":{},"components":[]} {}`),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bundlePath := filepath.Join(root, tc.name+".json")
			if err := os.WriteFile(bundlePath, tc.wire, 0o600); err != nil {
				t.Fatalf("WriteFile(%q): %v", bundlePath, err)
			}

			got, err := ExtractBundle(bundlePath, staging)
			if got != (ExtractReport{}) {
				t.Fatalf("ExtractBundle() report = %#v on decode failure, want zero report", got)
			}
			assertExtractError(t, err, CodeBundleExtractDecodeFailed, "decode", bundlePath, staging)
			var syntaxErr *json.SyntaxError
			if !errors.As(err, &syntaxErr) {
				t.Fatalf("errors.As(err, *json.SyntaxError) = false: %v", err)
			}
			if _, statErr := os.Lstat(staging); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("staging exists after decode failure: %v", statErr)
			}
		})
	}
}

func TestExtractBundleReportsStableInputAndReadErrors(t *testing.T) {
	root := t.TempDir()
	validBundlePath := filepath.Join(root, "bundle.json")
	staging := filepath.Join(root, "staging")
	if err := os.WriteFile(validBundlePath, []byte(`{"manifest":{},"components":[]}`), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", validBundlePath, err)
	}

	t.Run("blank bundle path", func(t *testing.T) {
		got, err := ExtractBundle(" \t\n", staging)
		if got != (ExtractReport{}) {
			t.Fatalf("ExtractBundle() report = %#v on invalid path, want zero report", got)
		}
		assertExtractError(t, err, CodeBundleExtractPathInvalid, "path", " \t\n", staging)
		if !errors.Is(err, ErrBundleExtractPathInvalid) {
			t.Fatalf("errors.Is(err, ErrBundleExtractPathInvalid) = false: %v", err)
		}
		if _, statErr := os.Lstat(staging); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("staging exists after invalid path: %v", statErr)
		}
	})

	t.Run("blank staging path", func(t *testing.T) {
		got, err := ExtractBundle(validBundlePath, " \t\n")
		if got != (ExtractReport{}) {
			t.Fatalf("ExtractBundle() report = %#v on invalid staging, want zero report", got)
		}
		assertExtractError(t, err, CodeBundleExtractStagingInvalid, "staging", validBundlePath, " \t\n")
		if !errors.Is(err, ErrBundleExtractStagingInvalid) {
			t.Fatalf("errors.Is(err, ErrBundleExtractStagingInvalid) = false: %v", err)
		}
	})

	t.Run("bundle read failure", func(t *testing.T) {
		missingPath := filepath.Join(root, "missing.json")
		got, err := ExtractBundle(missingPath, staging)
		if got != (ExtractReport{}) {
			t.Fatalf("ExtractBundle() report = %#v on read failure, want zero report", got)
		}
		assertExtractError(t, err, CodeBundleExtractReadFailed, "read", missingPath, staging)
		if !errors.Is(err, ErrBundleExtractReadFailed) || !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("read failure did not retain category and OS cause: %v", err)
		}
	})
}

func TestExtractBundleCleansStagingAfterMaterializationFailure(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses Linux PATH_MAX to cause a real post-create write failure")
	}

	root := t.TempDir()
	bundlePath := filepath.Join(root, "bundle.json")
	if err := os.WriteFile(bundlePath, []byte(`{"manifest":{},"components":[{"name":"core","kind":"core-config","json":{"value":1}}]}`), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", bundlePath, err)
	}
	staging := makeLongStagingPath(t, root)

	got, err := ExtractBundle(bundlePath, staging)
	if got != (ExtractReport{}) {
		t.Fatalf("ExtractBundle() report = %#v on materialization failure, want zero report", got)
	}
	assertExtractError(t, err, CodeBundleExtractMaterializeFailed, "materialize", bundlePath, staging)
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("errors.As(err, *os.PathError) = false: %v", err)
	}
	if _, statErr := os.Lstat(staging); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("staging remains after materialization failure cleanup: %v", statErr)
	}
}

func TestExtractBundleTransfersStagingOwnershipToCaller(t *testing.T) {
	root := t.TempDir()
	bundlePath := filepath.Join(root, "bundle.json")
	staging := filepath.Join(root, "staging")
	if err := os.WriteFile(bundlePath, []byte(`{"manifest":{},"components":[{"name":"core","kind":"core-config","json":{"value":1}}]}`), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", bundlePath, err)
	}

	got, err := callExtractBundleAsN02F09(bundlePath, staging)
	if err != nil {
		t.Fatalf("N02-F09-shaped caller: %v", err)
	}
	want := ExtractReport{CoreConfigPath: filepath.Join(staging, "core", "config.json")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("caller report = %#v, want %#v", got, want)
	}
	if _, statErr := os.Lstat(staging); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("caller cleanup left staging: %v", statErr)
	}
}

func TestExtractBundleReportsStagingCreateFailure(t *testing.T) {
	root := t.TempDir()
	bundlePath := filepath.Join(root, "bundle.json")
	staging := filepath.Join(root, "missing-parent", "staging")
	if err := os.WriteFile(bundlePath, []byte(`{"manifest":{},"components":[]}`), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", bundlePath, err)
	}

	got, err := ExtractBundle(bundlePath, staging)
	if got != (ExtractReport{}) {
		t.Fatalf("ExtractBundle() report = %#v on create failure, want zero report", got)
	}
	assertExtractError(t, err, CodeBundleExtractStagingCreateFailed, "create", bundlePath, staging)
	if !errors.Is(err, ErrBundleExtractStagingCreateFailed) || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("staging create failure did not retain category and OS cause: %v", err)
	}
	if _, statErr := os.Lstat(staging); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("staging unexpectedly exists after create failure: %v", statErr)
	}
}

func callExtractBundleAsN02F09(path, staging string) (ExtractReport, error) {
	report, err := ExtractBundle(path, staging)
	if err != nil {
		return ExtractReport{}, err
	}
	if _, err := os.Stat(staging); err != nil {
		return ExtractReport{}, fmt.Errorf("caller received no staging directory: %w", err)
	}
	if err := os.RemoveAll(staging); err != nil {
		return ExtractReport{}, fmt.Errorf("caller cleanup: %w", err)
	}
	return report, nil
}

func makeLongStagingPath(t *testing.T, root string) string {
	t.Helper()
	const targetLength = 4080
	parent := root
	for targetLength-len(parent)-1 > 255 {
		parent = filepath.Join(parent, strings.Repeat("p", 100))
		if err := os.Mkdir(parent, 0o755); err != nil {
			t.Fatalf("Mkdir(%q): %v", parent, err)
		}
	}
	nameLength := targetLength - len(parent) - 1
	if nameLength <= 0 || nameLength > 255 {
		t.Fatalf("computed staging name length = %d, want 1..255", nameLength)
	}
	return filepath.Join(parent, strings.Repeat("s", nameLength))
}

func assertExtractError(t *testing.T, err error, wantCode derrors.Code, wantPhase, wantPath, wantStaging string) *BundleExtractError {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var extractErr *BundleExtractError
	if !errors.As(err, &extractErr) {
		t.Fatalf("error type = %T, want *BundleExtractError: %v", err, err)
	}
	if extractErr.Code != wantCode {
		t.Fatalf("error code = %q, want %q: %v", extractErr.Code, wantCode, err)
	}
	if extractErr.Op != bundleExtractOp {
		t.Fatalf("error op = %q, want %q: %v", extractErr.Op, bundleExtractOp, err)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: BundleExtractDiagnostic},
		{Key: "phase", Value: wantPhase},
		{Key: "path", Value: wantPath},
		{Key: "staging", Value: wantStaging},
	}
	if !reflect.DeepEqual(extractErr.Context, wantContext) {
		t.Fatalf("error context = %#v, want %#v", extractErr.Context, wantContext)
	}
	return extractErr
}
