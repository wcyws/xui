package deploy

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/state/core"
)

func TestInspectBundleReadsRealWireBundleAndReturnsExactManifest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bundle with spaces.json")
	manifest := bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV2,
		NodeID:        "node-7",
		RevisionID:    "revision-7",
		CoreType:      "xray",
		CoreVersion:   "25.8.3",
	}
	decoded := bundle.NewBundle(manifest)
	if err := decoded.AddComponent(bundle.ComponentDescriptor{
		Name:      "opaque-core",
		Kind:      bundle.KindCoreConfig,
		MediaType: bundle.MediaTypeCoreConfig,
		Digest:    "sha256:descriptive-only",
		JSON:      json.RawMessage(`{"opaque-secret":"preserve","nested":[1,true,null]}`),
	}); err != nil {
		t.Fatalf("AddComponent(xray): %v", err)
	}
	if err := decoded.AddComponent(bundle.ComponentDescriptor{
		Name:      "opaque-policy",
		Kind:      bundle.KindTrafficPolicy,
		MediaType: bundle.MediaTypeTrafficPolicy,
		JSON:      json.RawMessage(`{"policy-secret":"preserve","rules":[{"kind":"opaque"}]}`),
	}); err != nil {
		t.Fatalf("AddComponent(policy): %v", err)
	}
	want := decoded.Manifest()
	wire, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("json.Marshal(bundle): %v", err)
	}
	if err := os.WriteFile(path, wire, 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
	before := append([]byte(nil), wire...)

	got, err := InspectBundle(path)
	if err != nil {
		t.Fatalf("InspectBundle(%q): %v", path, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("InspectBundle() = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(got.Components[0].JSON, json.RawMessage(`{"opaque-secret":"preserve","nested":[1,true,null]}`)) {
		t.Fatalf("opaque xray payload changed: %s", got.Components[0].JSON)
	}
	if !reflect.DeepEqual(got.Components[1].JSON, json.RawMessage(`{"policy-secret":"preserve","rules":[{"kind":"opaque"}]}`)) {
		t.Fatalf("opaque policy payload changed: %s", got.Components[1].JSON)
	}

	replayed, err := InspectBundle(path)
	if err != nil {
		t.Fatalf("second InspectBundle(%q): %v", path, err)
	}
	if !reflect.DeepEqual(replayed, got) {
		t.Fatalf("replayed manifest = %#v, first = %#v", replayed, got)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) after inspect: %v", path, err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("bundle file changed: before=%s after=%s", before, after)
	}

	whitespacePath := filepath.Join(dir, "bundle-trailing-whitespace.json")
	whitespaceWire := append(append([]byte(nil), wire...), []byte(" \n\t")...)
	if err := os.WriteFile(whitespacePath, whitespaceWire, 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", whitespacePath, err)
	}
	whitespaceManifest, err := InspectBundle(whitespacePath)
	if err != nil {
		t.Fatalf("InspectBundle(%q): %v", whitespacePath, err)
	}
	if !reflect.DeepEqual(whitespaceManifest, want) {
		t.Fatalf("trailing-whitespace manifest = %#v, want %#v", whitespaceManifest, want)
	}
}

func TestInspectBundleAcceptsExactPathWithoutTrimming(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, " bundle.json ")
	wire := mustBundleWire(t, bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV2,
		NodeID:        "node-with-spaces-in-parent-path",
		RevisionID:    "revision-8",
		CoreType:      "xray",
		CoreVersion:   "25.8.3",
	})
	if err := os.WriteFile(path, wire, 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
	got, err := InspectBundle(path)
	if err != nil {
		t.Fatalf("InspectBundle(%q): %v", path, err)
	}
	if got.NodeID != "node-with-spaces-in-parent-path" {
		t.Fatalf("NodeID = %q, want exact wire value", got.NodeID)
	}
}

func TestInspectBundleErrorsHaveStableCodePhasePathAndCause(t *testing.T) {
	dir := t.TempDir()
	malformedPath := filepath.Join(dir, "malformed.json")
	truncatedPath := filepath.Join(dir, "truncated.json")
	trailingPath := filepath.Join(dir, "trailing.json")
	wrongTypePath := filepath.Join(dir, "wrong-type.json")
	wrongComponentsPath := filepath.Join(dir, "wrong-components-type.json")
	topLevelArrayPath := filepath.Join(dir, "top-level-array.json")
	emptyPath := filepath.Join(dir, "empty.json")
	for path, contents := range map[string][]byte{
		malformedPath:       []byte(`{"manifest":`),
		truncatedPath:       []byte(`{"manifest":{"schemaVersion":"bundle.xui/v2"`),
		trailingPath:        []byte(`{"manifest":{},"components":[]} {"manifest":{}}`),
		wrongTypePath:       []byte(`{"manifest":[],"components":[]}`),
		wrongComponentsPath: []byte(`{"manifest":{},"components":{}}`),
		topLevelArrayPath:   []byte(`[]`),
		emptyPath:           nil,
	} {
		if err := os.WriteFile(path, contents, 0o600); err != nil {
			t.Fatalf("WriteFile(%q): %v", path, err)
		}
	}

	cases := []struct {
		name        string
		path        string
		wantCode    derrors.Code
		wantPhase   string
		wantCause   bool
		assertCause func(*testing.T, error)
	}{
		{
			name:      "empty path",
			path:      "",
			wantCode:  CodeBundleInspectPathInvalid,
			wantPhase: "path",
		},
		{
			name:      "all whitespace path",
			path:      " \t\n",
			wantCode:  CodeBundleInspectPathInvalid,
			wantPhase: "path",
		},
		{
			name:      "missing path",
			path:      filepath.Join(dir, "missing.json"),
			wantCode:  CodeBundleInspectReadFailed,
			wantPhase: "read",
			wantCause: true,
			assertCause: func(t *testing.T, err error) {
				t.Helper()
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("errors.Is(err, os.ErrNotExist) = false: %v", err)
				}
				var pathErr *os.PathError
				if !errors.As(err, &pathErr) {
					t.Fatalf("errors.As(err, *os.PathError) = false: %v", err)
				}
			},
		},
		{
			name:      "directory path",
			path:      dir,
			wantCode:  CodeBundleInspectReadFailed,
			wantPhase: "read",
			wantCause: true,
			assertCause: func(t *testing.T, err error) {
				t.Helper()
				var pathErr *os.PathError
				if !errors.As(err, &pathErr) {
					t.Fatalf("errors.As(err, *os.PathError) = false: %v", err)
				}
			},
		},
		{
			name:      "empty file",
			path:      emptyPath,
			wantCode:  CodeBundleInspectDecodeFailed,
			wantPhase: "decode",
			wantCause: true,
			assertCause: func(t *testing.T, err error) {
				t.Helper()
				var syntaxErr *json.SyntaxError
				if !errors.As(err, &syntaxErr) {
					t.Fatalf("errors.As(err, *json.SyntaxError) = false: %v", err)
				}
			},
		},
		{
			name:      "malformed JSON",
			path:      malformedPath,
			wantCode:  CodeBundleInspectDecodeFailed,
			wantPhase: "decode",
			wantCause: true,
			assertCause: func(t *testing.T, err error) {
				t.Helper()
				var syntaxErr *json.SyntaxError
				if !errors.As(err, &syntaxErr) {
					t.Fatalf("errors.As(err, *json.SyntaxError) = false: %v", err)
				}
			},
		},
		{
			name:      "truncated JSON",
			path:      truncatedPath,
			wantCode:  CodeBundleInspectDecodeFailed,
			wantPhase: "decode",
			wantCause: true,
			assertCause: func(t *testing.T, err error) {
				t.Helper()
				var syntaxErr *json.SyntaxError
				if !errors.As(err, &syntaxErr) {
					t.Fatalf("errors.As(err, *json.SyntaxError) = false: %v", err)
				}
			},
		},
		{
			name:      "trailing second JSON value",
			path:      trailingPath,
			wantCode:  CodeBundleInspectDecodeFailed,
			wantPhase: "decode",
			wantCause: true,
			assertCause: func(t *testing.T, err error) {
				t.Helper()
				var syntaxErr *json.SyntaxError
				if !errors.As(err, &syntaxErr) {
					t.Fatalf("errors.As(err, *json.SyntaxError) = false: %v", err)
				}
			},
		},
		{
			name:      "wrong wire type",
			path:      wrongTypePath,
			wantCode:  CodeBundleInspectDecodeFailed,
			wantPhase: "decode",
			wantCause: true,
			assertCause: func(t *testing.T, err error) {
				t.Helper()
				var typeErr *json.UnmarshalTypeError
				if !errors.As(err, &typeErr) {
					t.Fatalf("errors.As(err, *json.UnmarshalTypeError) = false: %v", err)
				}
			},
		},
		{
			name:      "wrong components wire type",
			path:      wrongComponentsPath,
			wantCode:  CodeBundleInspectDecodeFailed,
			wantPhase: "decode",
			wantCause: true,
			assertCause: func(t *testing.T, err error) {
				t.Helper()
				var typeErr *json.UnmarshalTypeError
				if !errors.As(err, &typeErr) {
					t.Fatalf("errors.As(err, *json.UnmarshalTypeError) = false: %v", err)
				}
			},
		},
		{
			name:      "wrong top-level wire type",
			path:      topLevelArrayPath,
			wantCode:  CodeBundleInspectDecodeFailed,
			wantPhase: "decode",
			wantCause: true,
			assertCause: func(t *testing.T, err error) {
				t.Helper()
				var typeErr *json.UnmarshalTypeError
				if !errors.As(err, &typeErr) {
					t.Fatalf("errors.As(err, *json.UnmarshalTypeError) = false: %v", err)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := InspectBundle(tc.path)
			if !reflect.DeepEqual(got, bundle.Manifest{}) {
				t.Fatalf("manifest = %#v on error, want zero value", got)
			}
			inspectErr := assertInspectError(t, err, tc.wantCode, tc.wantPhase, tc.path)
			if tc.wantCause != (inspectErr.Err != nil) {
				t.Fatalf("cause presence = %v, want %v: %v", inspectErr.Err != nil, tc.wantCause, err)
			}
			if tc.assertCause != nil {
				tc.assertCause(t, err)
			}
		})
	}
}

func TestInspectBundleDoesNotValidateTargetFields(t *testing.T) {
	cases := []struct {
		name     string
		manifest bundle.Manifest
		wantCode derrors.Code
	}{
		{
			name: "unsupported schema",
			manifest: bundle.Manifest{
				SchemaVersion: "bundle.xui/v99",
				NodeID:        "node-7",
				RevisionID:    "revision-9",
			},
			wantCode: CodeBundleTargetSchemaUnsupported,
		},
		{
			name: "blank node id",
			manifest: bundle.Manifest{
				SchemaVersion: bundle.SchemaVersionV2,
				NodeID:        " \t\n",
				RevisionID:    "revision-9",
			},
			wantCode: CodeBundleTargetNodeIDBlank,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "bundle.json")
			wire := mustBundleWire(t, tc.manifest)
			if err := os.WriteFile(path, wire, 0o600); err != nil {
				t.Fatalf("WriteFile(%q): %v", path, err)
			}
			got, err := InspectBundle(path)
			if err != nil {
				t.Fatalf("InspectBundle(%q): %v", path, err)
			}
			want := tc.manifest
			// The public Bundle wire encoder emits an empty top-level components
			// array, and Manifest() reflects that as a non-nil empty slice.
			want.Components = []bundle.ComponentDescriptor{}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("InspectBundle() = %#v, want %#v", got, want)
			}
			assertBundleTargetError(t, NewBundleTargetValidator(&recordingMetaReader{value: "node-7"}).ValidateBundleTarget(got), tc.wantCode)
		})
	}
}

func TestInspectBundleProductionInitReopenInspectThenValidateIsReadOnly(t *testing.T) {
	root := t.TempDir()
	const nodeID = "production-node-1"
	initResult := install.NewBootstrapper().InitNode(install.InitNodeConfig{
		NodeID:      nodeID,
		AgentBinary: "/bin/true",
		Root:        root,
		DryRun:      true,
	})
	if initResult.IsErr() {
		t.Fatalf("production InitNode(): %v", initResult.Err())
	}
	statePath := filepath.Join(root, "var/lib/xui/state.db")
	if got := initResult.Value().StateDBPath; got != statePath {
		t.Fatalf("InitNode StateDBPath = %q, want %q", got, statePath)
	}

	manifest := bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV2,
		NodeID:        nodeID,
		RevisionID:    "revision-10",
		CoreType:      "xray",
		CoreVersion:   "25.8.3",
	}
	corePayload := json.RawMessage(`{"xray-secret":"opaque"}`)
	policyPayload := json.RawMessage(`{"policy-secret":"opaque","rules":[{"kind":"opaque"}]}`)
	built := bundle.NewBundle(manifest)
	if err := built.AddComponent(bundle.ComponentDescriptor{
		Name: "opaque-core",
		Kind: bundle.KindCoreConfig,
		JSON: corePayload,
	}); err != nil {
		t.Fatalf("AddComponent(): %v", err)
	}
	if err := built.AddComponent(bundle.ComponentDescriptor{
		Name: "opaque-policy",
		Kind: bundle.KindTrafficPolicy,
		JSON: policyPayload,
	}); err != nil {
		t.Fatalf("AddComponent(policy): %v", err)
	}
	wantManifest := built.Manifest()
	wire, err := json.Marshal(built)
	if err != nil {
		t.Fatalf("json.Marshal(bundle): %v", err)
	}
	bundlePath := filepath.Join(root, "var/lib/xui/inbox", "bundle.json")
	if err := os.MkdirAll(filepath.Dir(bundlePath), 0o755); err != nil {
		t.Fatalf("MkdirAll(bundle dir): %v", err)
	}
	if err := os.WriteFile(bundlePath, wire, 0o600); err != nil {
		t.Fatalf("WriteFile(bundle): %v", err)
	}
	bundleBefore := append([]byte(nil), wire...)
	bundleInfoBefore, err := os.Stat(bundlePath)
	if err != nil {
		t.Fatalf("Stat(bundle before): %v", err)
	}

	sequence := []string{"state_reopen"}
	db, err := core.OpenStateDB(statePath)
	if err != nil {
		t.Fatalf("reopen state DB: %v", err)
	}
	defer func() { _ = db.Close() }()
	repo := core.NewMetaRepository(db)
	metaBefore := readNodeMetaSnapshot(t, db)
	if metaBefore.value != nodeID {
		t.Fatalf("node.id before validation = %q, want %q", metaBefore.value, nodeID)
	}

	sequence = append(sequence, "inspect")
	inspected, err := InspectBundle(bundlePath)
	if err != nil {
		t.Fatalf("InspectBundle(%q): %v", bundlePath, err)
	}
	if !reflect.DeepEqual(inspected, wantManifest) {
		t.Fatalf("inspected manifest = %#v, want %#v", inspected, wantManifest)
	}
	sequence = append(sequence, "validate")
	if err := NewBundleTargetValidator(repo).ValidateBundleTarget(inspected); err != nil {
		t.Fatalf("exact BundleTargetValidator validation: %v", err)
	}
	sequence = append(sequence, "extract")
	staging := filepath.Join(root, "var/lib/xui/staging")
	t.Cleanup(func() { _ = os.RemoveAll(staging) })
	extracted, err := ExtractBundle(bundlePath, staging)
	if err != nil {
		t.Fatalf("ExtractBundle(%q, %q): %v", bundlePath, staging, err)
	}
	wantExtract := ExtractReport{
		CoreConfigPath:    filepath.Join(staging, "core", "config.json"),
		TrafficPolicyPath: filepath.Join(staging, "policy", "traffic-policy.json"),
	}
	if !reflect.DeepEqual(extracted, wantExtract) {
		t.Fatalf("ExtractBundle() report = %#v, want %#v", extracted, wantExtract)
	}
	for path, wantBytes := range map[string][]byte{
		wantExtract.CoreConfigPath:    []byte(corePayload),
		wantExtract.TrafficPolicyPath: []byte(policyPayload),
	} {
		gotBytes, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile(%q): %v", path, err)
		}
		if !reflect.DeepEqual(gotBytes, wantBytes) {
			t.Fatalf("extracted %q = %s, want exact opaque bytes %s", path, gotBytes, wantBytes)
		}
	}

	different := inspected
	different.NodeID = "different-node"
	if err := NewBundleTargetValidator(repo).ValidateBundleTarget(different); !errors.Is(err, ErrBundleTargetMismatch) {
		t.Fatalf("different NodeID validation = %v, want %q", err, CodeBundleTargetMismatch)
	}
	if !reflect.DeepEqual(sequence, []string{"state_reopen", "inspect", "validate", "extract"}) {
		t.Fatalf("integration sequence = %#v, want explicit state reopen -> inspect -> validate -> extract", sequence)
	}

	bundleAfter, err := os.ReadFile(bundlePath)
	if err != nil {
		t.Fatalf("ReadFile(bundle after): %v", err)
	}
	if !reflect.DeepEqual(bundleAfter, bundleBefore) {
		t.Fatalf("bundle bytes changed after inspect/validate/extract: before=%s after=%s", bundleBefore, bundleAfter)
	}
	bundleInfoAfter, err := os.Stat(bundlePath)
	if err != nil {
		t.Fatalf("Stat(bundle after): %v", err)
	}
	if bundleInfoAfter.Size() != bundleInfoBefore.Size() || !bundleInfoAfter.ModTime().Equal(bundleInfoBefore.ModTime()) {
		t.Fatalf("bundle metadata changed after inspect/validate/extract: before size/time=%d/%s after=%d/%s", bundleInfoBefore.Size(), bundleInfoBefore.ModTime(), bundleInfoAfter.Size(), bundleInfoAfter.ModTime())
	}
	metaAfter := readNodeMetaSnapshot(t, db)
	if !reflect.DeepEqual(metaAfter, metaBefore) {
		t.Fatalf("metadata changed after inspect/validate/extract: before=%#v after=%#v", metaBefore, metaAfter)
	}
}

func mustBundleWire(t *testing.T, manifest bundle.Manifest) []byte {
	t.Helper()
	built := bundle.NewBundle(manifest)
	wire, err := json.Marshal(built)
	if err != nil {
		t.Fatalf("json.Marshal(bundle): %v", err)
	}
	return wire
}

func assertInspectError(t *testing.T, err error, wantCode derrors.Code, wantPhase, wantPath string) *BundleInspectError {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var inspectErr *BundleInspectError
	if !errors.As(err, &inspectErr) {
		t.Fatalf("error type = %T, want *BundleInspectError: %v", err, err)
	}
	if inspectErr.Code != wantCode {
		t.Fatalf("error code = %q, want %q: %v", inspectErr.Code, wantCode, err)
	}
	if inspectErr.Op != bundleInspectOp {
		t.Fatalf("error op = %q, want %q", inspectErr.Op, bundleInspectOp)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: BundleInspectDiagnostic},
		{Key: "phase", Value: wantPhase},
		{Key: "path", Value: wantPath},
	}
	if !reflect.DeepEqual(inspectErr.Context, wantContext) {
		t.Fatalf("error context = %#v, want %#v", inspectErr.Context, wantContext)
	}
	if strings.Contains(err.Error(), "opaque-secret") || strings.Contains(err.Error(), "policy-secret") {
		t.Fatalf("error leaked component payload: %q", err)
	}
	return inspectErr
}

type nodeMetaSnapshot struct {
	key       string
	value     string
	updatedAt sql.NullString
}

func readNodeMetaSnapshot(t *testing.T, db *sql.DB) nodeMetaSnapshot {
	t.Helper()
	var snapshot nodeMetaSnapshot
	if err := db.QueryRow(`SELECT key, value, updated_at FROM node_meta WHERE key = ?`, core.NodeIDMetaKey).Scan(&snapshot.key, &snapshot.value, &snapshot.updatedAt); err != nil {
		t.Fatalf("read node metadata snapshot: %v", err)
	}
	return snapshot
}
