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
	"github.com/wcyws/xui/internal/node/state/core"
)

func TestBundleTargetValidator_ValidateBundleTargetValidatesFieldsInOrder(t *testing.T) {
	base := testManifest("node-7", bundle.SlotA)
	cases := []struct {
		name     string
		manifest bundle.Manifest
		localID  string
		wantCode derrors.Code
		wantErr  bool
	}{
		{
			name:     "v1 slot A",
			manifest: base,
			localID:  "node-7",
		},
		{
			name: "v1 slot B",
			manifest: func() bundle.Manifest {
				manifest := base
				manifest.Slot = bundle.SlotB
				return manifest
			}(),
			localID: "node-7",
		},
		{
			name: "unsupported schema",
			manifest: func() bundle.Manifest {
				manifest := base
				manifest.SchemaVersion = "bundle.xui/v2"
				return manifest
			}(),
			localID:  "node-7",
			wantCode: CodeBundleTargetSchemaUnsupported,
			wantErr:  true,
		},
		{
			name: "blank schema",
			manifest: func() bundle.Manifest {
				manifest := base
				manifest.SchemaVersion = " \t\n"
				return manifest
			}(),
			localID:  "node-7",
			wantCode: CodeBundleTargetSchemaUnsupported,
			wantErr:  true,
		},
		{
			name: "blank node id",
			manifest: func() bundle.Manifest {
				manifest := base
				manifest.NodeID = " \t\n"
				return manifest
			}(),
			localID:  "node-7",
			wantCode: CodeBundleTargetNodeIDBlank,
			wantErr:  true,
		},
		{
			name: "invalid slot",
			manifest: func() bundle.Manifest {
				manifest := base
				manifest.Slot = bundle.Slot("C")
				return manifest
			}(),
			localID:  "node-7",
			wantCode: CodeBundleTargetSlotInvalid,
			wantErr:  true,
		},
		{
			name:     "exact node id mismatch",
			manifest: base,
			localID:  "node-8",
			wantCode: CodeBundleTargetMismatch,
			wantErr:  true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reader := &recordingMetaReader{value: tc.localID}
			validator := NewBundleTargetValidator(reader)
			before := cloneManifest(tc.manifest)

			err := validator.ValidateBundleTarget(tc.manifest)
			if tc.wantErr {
				assertBundleTargetError(t, err, tc.wantCode)
			} else if err != nil {
				t.Fatalf("ValidateBundleTarget() error = %v, want nil", err)
			}

			if !reflect.DeepEqual(tc.manifest, before) {
				t.Fatalf("manifest changed: before=%#v after=%#v", before, tc.manifest)
			}

			if tc.wantCode == CodeBundleTargetMismatch {
				if reader.calls != 1 {
					t.Fatalf("GetMeta call count = %d, want 1", reader.calls)
				}
				if !reflect.DeepEqual(reader.keys, []string{NodeIDMetaKey}) {
					t.Fatalf("GetMeta keys = %#v, want [%q]", reader.keys, NodeIDMetaKey)
				}
			} else if tc.wantErr {
				if reader.calls != 0 {
					t.Fatalf("GetMeta call count = %d after field validation failure, want 0", reader.calls)
				}
			} else {
				if reader.calls != 1 {
					t.Fatalf("GetMeta call count = %d, want 1", reader.calls)
				}
				if !reflect.DeepEqual(reader.keys, []string{NodeIDMetaKey}) {
					t.Fatalf("GetMeta keys = %#v, want [%q]", reader.keys, NodeIDMetaKey)
				}
			}
		})
	}
}

func TestBundleTargetValidator_ValidateBundleTargetStopsAtFirstInvalidField(t *testing.T) {
	cases := []struct {
		name     string
		manifest bundle.Manifest
		wantCode derrors.Code
	}{
		{
			name: "schema before node and slot",
			manifest: bundle.Manifest{
				SchemaVersion: "bundle.xui/v2",
				NodeID:        " \t",
				Slot:          bundle.Slot("C"),
			},
			wantCode: CodeBundleTargetSchemaUnsupported,
		},
		{
			name: "node before slot",
			manifest: bundle.Manifest{
				SchemaVersion: bundle.SchemaVersionV1,
				NodeID:        " \t",
				Slot:          bundle.Slot("C"),
			},
			wantCode: CodeBundleTargetNodeIDBlank,
		},
		{
			name: "slot before reader",
			manifest: bundle.Manifest{
				SchemaVersion: bundle.SchemaVersionV1,
				NodeID:        "node-7",
				Slot:          bundle.Slot("C"),
			},
			wantCode: CodeBundleTargetSlotInvalid,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reader := &recordingMetaReader{value: "node-7"}
			err := NewBundleTargetValidator(reader).ValidateBundleTarget(tc.manifest)
			assertBundleTargetError(t, err, tc.wantCode)
			if reader.calls != 0 {
				t.Fatalf("GetMeta call count = %d, want 0", reader.calls)
			}
		})
	}
}

func TestBundleTargetValidator_ValidateBundleTargetNilReceiverFailsSafely(t *testing.T) {
	var validator *BundleTargetValidator
	err := validator.ValidateBundleTarget(testManifest("node-7", bundle.SlotA))
	assertBundleTargetError(t, err, CodeBundleTargetValidatorUnavailable)
}

func TestBundleTargetValidator_ValidateBundleTargetNilReaderFailsSafely(t *testing.T) {
	err := NewBundleTargetValidator(nil).ValidateBundleTarget(testManifest("node-7", bundle.SlotA))
	assertBundleTargetError(t, err, CodeBundleTargetMetaReaderUnavailable)
}

func TestBundleTargetValidator_ValidateBundleTargetTypedNilReaderFailsSafely(t *testing.T) {
	var reader *typedNilPanickingMetaReader

	err := NewBundleTargetValidator(reader).ValidateBundleTarget(testManifest("node-7", bundle.SlotA))
	assertBundleTargetError(t, err, CodeBundleTargetMetaReaderUnavailable)

	invalid := testManifest("node-7", bundle.SlotA)
	invalid.NodeID = " \t\n"
	err = NewBundleTargetValidator(reader).ValidateBundleTarget(invalid)
	assertBundleTargetError(t, err, CodeBundleTargetNodeIDBlank)
}

func TestBundleTargetValidator_ReaderErrorsRetainCauseAndNeverBecomeMismatch(t *testing.T) {
	cause := &sqlLookupError{message: "database is locked", cause: sql.ErrConnDone}
	reader := &recordingMetaReader{err: cause}
	manifest := testManifest("node-7", bundle.SlotA)
	manifest.Components = []bundle.ComponentDescriptor{
		{
			Name: "core-config",
			Kind: bundle.KindCoreConfig,
			JSON: json.RawMessage(`{"xray-secret":"do-not-leak"}`),
		},
		{
			Name: "traffic-policy",
			Kind: bundle.KindTrafficPolicy,
			JSON: json.RawMessage(`{"traffic-secret":"do-not-leak"}`),
		},
	}

	err := NewBundleTargetValidator(reader).ValidateBundleTarget(manifest)
	assertBundleTargetError(t, err, CodeBundleTargetMetaReadFailed)
	if errors.Is(err, cause) == false {
		t.Fatalf("errors.Is(err, cause) = false: %v", err)
	}
	if !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("errors.Is(err, sql.ErrConnDone) = false: %v", err)
	}
	var gotCause *sqlLookupError
	if !errors.As(err, &gotCause) || gotCause != cause {
		t.Fatalf("errors.As(err, *sqlLookupError) = %v, cause = %#v", gotCause != nil, gotCause)
	}
	if errors.Is(err, ErrBundleTargetMismatch) {
		t.Fatalf("reader error classified as target mismatch: %v", err)
	}
	if strings.Contains(err.Error(), "xray-secret") || strings.Contains(err.Error(), "traffic-secret") {
		t.Fatalf("validation error leaked component payload: %q", err)
	}
	if reader.calls != 1 || !reflect.DeepEqual(reader.keys, []string{NodeIDMetaKey}) {
		t.Fatalf("reader calls = %d keys = %#v, want one %q call", reader.calls, reader.keys, NodeIDMetaKey)
	}
}

func TestBundleTargetValidator_NotFoundCauseIsNotMismatch(t *testing.T) {
	reader := &recordingMetaReader{err: derrors.ErrNotFound}
	err := NewBundleTargetValidator(reader).ValidateBundleTarget(testManifest("node-7", bundle.SlotA))
	assertBundleTargetError(t, err, CodeBundleTargetMetaReadFailed)
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("errors.Is(err, ErrNotFound) = false: %v", err)
	}
	if errors.Is(err, ErrBundleTargetMismatch) {
		t.Fatalf("not-found error classified as target mismatch: %v", err)
	}
}

func TestBundleTargetValidator_MetaRepositoryIntegrationIsReadOnly(t *testing.T) {
	cases := []struct {
		name       string
		seed       bool
		manifestID string
		closeDB    bool
		wantCode   derrors.Code
	}{
		{
			name:       "matching node id",
			seed:       true,
			manifestID: "node-7",
		},
		{
			name:       "mismatching node id",
			seed:       true,
			manifestID: "node-8",
			wantCode:   CodeBundleTargetMismatch,
		},
		{
			name:       "not found",
			manifestID: "node-7",
			wantCode:   CodeBundleTargetMetaReadFailed,
		},
		{
			name:       "closed database",
			seed:       true,
			manifestID: "node-7",
			closeDB:    true,
			wantCode:   CodeBundleTargetMetaReadFailed,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dbPath := filepath.Join(t.TempDir(), "state.db")
			db, err := core.OpenStateDB(dbPath)
			if err != nil {
				t.Fatalf("OpenStateDB(%q): %v", dbPath, err)
			}
			t.Cleanup(func() { _ = db.Close() })
			if _, err := core.MigrateStateDB(db); err != nil {
				t.Fatalf("MigrateStateDB(): %v", err)
			}
			if tc.seed {
				if _, err := db.Exec(`INSERT INTO node_meta (key, value) VALUES (?, ?)`, NodeIDMetaKey, "node-7"); err != nil {
					t.Fatalf("seed node.id: %v", err)
				}
			}

			before := databaseSnapshot(t, db)
			fileBefore, err := os.Stat(dbPath)
			if err != nil {
				t.Fatalf("stat database before validation: %v", err)
			}
			manifest := testManifest(tc.manifestID, bundle.SlotB)
			manifestBefore := cloneManifest(manifest)

			if tc.closeDB {
				if err := db.Close(); err != nil {
					t.Fatalf("close database before validation: %v", err)
				}
			}

			err = NewBundleTargetValidator(core.NewMetaRepository(db)).ValidateBundleTarget(manifest)
			if tc.wantCode == "" {
				if err != nil {
					t.Fatalf("ValidateBundleTarget() error = %v, want nil", err)
				}
			} else {
				assertBundleTargetError(t, err, tc.wantCode)
			}
			if !reflect.DeepEqual(manifest, manifestBefore) {
				t.Fatalf("manifest changed: before=%#v after=%#v", manifestBefore, manifest)
			}

			if tc.closeDB {
				if err := db.Ping(); err == nil {
					t.Fatal("database Ping() succeeded after validator used closed database")
				}
				validationErr := assertBundleTargetError(t, err, CodeBundleTargetMetaReadFailed)
				var metaError *derrors.DomainError
				if !errors.As(validationErr.Err, &metaError) {
					t.Fatalf("validator cause = %T, want MetaRepository DomainError: %v", validationErr.Err, validationErr.Err)
				}
				if metaError.Op != "core.MetaRepository.GetMeta" {
					t.Fatalf("retained metadata cause op = %q, want core.MetaRepository.GetMeta", metaError.Op)
				}
				if metaError.Err == nil {
					t.Fatalf("MetaRepository cause did not retain closed-DB SQL error: %v", metaError)
				}
				if !errors.Is(validationErr, metaError.Err) {
					t.Fatalf("errors.Is(validator error, retained SQL cause) = false: %v", validationErr)
				}
				return
			}
			if after := databaseSnapshot(t, db); !reflect.DeepEqual(after, before) {
				t.Fatalf("database snapshot changed: before=%#v after=%#v", before, after)
			}
			fileAfter, err := os.Stat(dbPath)
			if err != nil {
				t.Fatalf("stat database after validation: %v", err)
			}
			if fileAfter.Size() != fileBefore.Size() || !fileAfter.ModTime().Equal(fileBefore.ModTime()) {
				t.Fatalf("database file changed: before size/time=%d/%s after=%d/%s", fileBefore.Size(), fileBefore.ModTime(), fileAfter.Size(), fileAfter.ModTime())
			}
		})
	}
}

type recordingMetaReader struct {
	value string
	err   error
	calls int
	keys  []string
}

type typedNilPanickingMetaReader struct {
	value string
}

func (r *typedNilPanickingMetaReader) GetMeta(string) (string, error) {
	return r.value, nil
}

func (r *recordingMetaReader) GetMeta(key string) (string, error) {
	r.calls++
	r.keys = append(r.keys, key)
	return r.value, r.err
}

type sqlLookupError struct {
	message string
	cause   error
}

func (e *sqlLookupError) Error() string { return e.message }

func (e *sqlLookupError) Unwrap() error { return e.cause }

func testManifest(nodeID string, slot bundle.Slot) bundle.Manifest {
	return bundle.Manifest{
		SchemaVersion:    bundle.SchemaVersionV1,
		NodeID:           nodeID,
		Slot:             slot,
		SwitchAfterApply: true,
		CoreType:         "xray",
		CoreVersion:      "25.8.3",
		Components: []bundle.ComponentDescriptor{
			{
				Name: "opaque-core",
				Kind: bundle.KindCoreConfig,
				JSON: json.RawMessage(`{"inbounds":[{"port":443}]}`),
			},
		},
	}
}

func cloneManifest(manifest bundle.Manifest) bundle.Manifest {
	clone := manifest
	clone.Components = append([]bundle.ComponentDescriptor(nil), manifest.Components...)
	for i := range clone.Components {
		clone.Components[i].JSON = append(json.RawMessage(nil), manifest.Components[i].JSON...)
	}
	return clone
}

type databaseStateSnapshot struct {
	tables []string
	key    string
	value  string
}

func databaseSnapshot(t *testing.T, db *sql.DB) databaseStateSnapshot {
	t.Helper()
	rows, err := db.Query(`
		SELECT name
		FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%'
		ORDER BY name
	`)
	if err != nil {
		t.Fatalf("list database tables: %v", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan database table: %v", err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read database tables: %v", err)
	}

	var key, value string
	err = db.QueryRow(`SELECT key, value FROM node_meta WHERE key = ?`, NodeIDMetaKey).Scan(&key, &value)
	if errors.Is(err, sql.ErrNoRows) {
		return databaseStateSnapshot{tables: tables}
	}
	if err != nil {
		t.Fatalf("read node.id snapshot: %v", err)
	}
	return databaseStateSnapshot{tables: tables, key: key, value: value}
}

func assertBundleTargetError(t *testing.T, err error, wantCode derrors.Code) *BundleTargetValidationError {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var validationErr *BundleTargetValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("error type = %T, want *BundleTargetValidationError: %v", err, err)
	}
	if validationErr.Code != wantCode {
		t.Fatalf("error code = %q, want %q: %v", validationErr.Code, wantCode, err)
	}
	if validationErr.Op != bundleTargetValidationOp {
		t.Fatalf("error op = %q, want %q", validationErr.Op, bundleTargetValidationOp)
	}
	var foundEvent bool
	for _, pair := range validationErr.Context {
		if pair.Key == "event" {
			foundEvent = true
			if pair.Value != BundleTargetValidationDiagnostic {
				t.Fatalf("diagnostic identity = %q, want %q", pair.Value, BundleTargetValidationDiagnostic)
			}
		}
		if pair.Key == "components" || pair.Key == "traffic_policy" || pair.Key == "xray_json" {
			t.Fatalf("validation context contains forbidden payload field %q", pair.Key)
		}
	}
	if !foundEvent {
		t.Fatalf("validation context = %#v, want event=%s", validationErr.Context, BundleTargetValidationDiagnostic)
	}
	return validationErr
}
