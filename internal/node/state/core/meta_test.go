package core

import (
	"bytes"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func TestMetaRepository_GetMetaReturnsExactBytesWithoutChangingState(t *testing.T) {
	db := openMigratedMetaTestDB(t)
	key := "opaque.meta"
	wantValue := string([]byte{0x00, 0x01, 0x7f, 0x80, 0xfe, 0xff, 'x'})
	wantUpdatedAt := "2026-08-08T00:00:00Z"
	seedMetaRow(t, db, key, wantValue, wantUpdatedAt)

	tablesBefore := metaTableNames(t, db)
	rowBefore := readMetaRow(t, db, key)

	repo := NewMetaRepository(db)
	got, err := repo.GetMeta(key)
	if err != nil {
		t.Fatalf("GetMeta(%q) error = %v", key, err)
	}
	if !bytes.Equal([]byte(got), []byte(wantValue)) {
		t.Fatalf("GetMeta(%q) bytes = %v, want %v", key, []byte(got), []byte(wantValue))
	}

	rowAfter := readMetaRow(t, db, key)
	if rowAfter.key != rowBefore.key {
		t.Errorf("key changed from %q to %q", rowBefore.key, rowAfter.key)
	}
	if !bytes.Equal([]byte(rowAfter.value), []byte(rowBefore.value)) {
		t.Errorf("value bytes changed from %v to %v", []byte(rowBefore.value), []byte(rowAfter.value))
	}
	if rowAfter.updatedAt != rowBefore.updatedAt {
		t.Errorf("updated_at changed from %q to %q", rowBefore.updatedAt, rowAfter.updatedAt)
	}
	if tablesAfter := metaTableNames(t, db); strings.Join(tablesAfter, "\x00") != strings.Join(tablesBefore, "\x00") {
		t.Fatalf("tables changed from %v to %v", tablesBefore, tablesAfter)
	}
}

func TestMetaRepository_GetMetaMissingReturnsNotFoundDomainError(t *testing.T) {
	db := openMigratedMetaTestDB(t)
	key := "missing.meta"

	_, err := NewMetaRepository(db).GetMeta(key)
	if err == nil {
		t.Fatal("GetMeta() error = nil, want missing-key error")
	}
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("errors.Is(err, ErrNotFound) = false: %v", err)
	}
	assertMetaDiagnosticError(t, err, key)
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("errors.As(err, *DomainError) = false: %v", err)
	}
	if domainErr.Err != nil {
		t.Fatalf("missing-key DomainError retained unexpected cause: %v", domainErr.Err)
	}
}

func TestMetaRepository_GetMetaRejectsInvalidInputsWithStructuredErrors(t *testing.T) {
	db := openFreshMetaTestDB(t)
	tests := []struct {
		name string
		call func() (string, error)
		key  string
	}{
		{
			name: "nil receiver",
			key:  "safe.key",
			call: func() (string, error) {
				var repo *MetaRepository
				return repo.GetMeta("safe.key")
			},
		},
		{
			name: "nil database",
			key:  "safe.key",
			call: func() (string, error) {
				return NewMetaRepository(nil).GetMeta("safe.key")
			},
		},
		{
			name: "empty key",
			key:  "",
			call: func() (string, error) {
				return NewMetaRepository(db).GetMeta("")
			},
		},
		{
			name: "whitespace key",
			key:  " \t\n ",
			call: func() (string, error) {
				return NewMetaRepository(db).GetMeta(" \t\n ")
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got, err := test.call(); got != "" {
				t.Errorf("GetMeta() value = %q, want empty on error", got)
			} else if err == nil {
				t.Fatal("GetMeta() error = nil, want structured error")
			} else {
				assertMetaDiagnosticError(t, err, test.key)
			}
		})
	}
}

func TestMetaRepository_GetMetaClosedDatabaseRetainsCauseWithoutLeakingValue(t *testing.T) {
	db := openMigratedMetaTestDB(t)
	key := "private.meta"
	secretValue := "super-secret-value-that-must-not-appear-in-errors"
	seedMetaRow(t, db, key, secretValue, "2026-08-08T00:00:00Z")
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	_, err := NewMetaRepository(db).GetMeta(key)
	if err == nil {
		t.Fatal("GetMeta() error = nil on closed database")
	}
	assertMetaDiagnosticError(t, err, key)
	if strings.Contains(err.Error(), secretValue) {
		t.Fatalf("closed-database error leaked stored value: %q", err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("errors.As(err, *DomainError) = false: %v", err)
	}
	if domainErr.Err == nil {
		t.Fatalf("closed-database error did not retain SQL cause: %v", err)
	}
	if !errors.Is(err, domainErr.Err) {
		t.Fatalf("errors.Is(err, retained cause) = false: %v", err)
	}
	if !strings.Contains(strings.ToLower(domainErr.Err.Error()), "closed") {
		t.Fatalf("retained cause = %q, want closed-database detail", domainErr.Err)
	}
}

func TestMetaRepository_GetMetaDoesNotCreateSchemaOnFreshDatabase(t *testing.T) {
	db := openFreshMetaTestDB(t)
	tablesBefore := metaTableNames(t, db)
	if len(tablesBefore) != 0 {
		t.Fatalf("fresh database tables = %v, want none", tablesBefore)
	}

	_, err := NewMetaRepository(db).GetMeta("unmigrated.meta")
	if err == nil {
		t.Fatal("GetMeta() error = nil on database without node_meta table")
	}
	assertMetaDiagnosticError(t, err, "unmigrated.meta")
	if errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("missing-table error classified as not found: %v", err)
	}
	if tablesAfter := metaTableNames(t, db); len(tablesAfter) != 0 {
		t.Fatalf("fresh database tables after GetMeta = %v, want none", tablesAfter)
	}
}

func TestMetaRepository_GetMetaPersistsAcrossOpenClose(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	first := openMigratedMetaTestDBAt(t, dbPath)
	key := "persistent.meta"
	wantValue := string([]byte{'p', 0x00, 0xff, 'e', 'r', 's', 'i', 's', 't'})
	seedMetaRow(t, first, key, wantValue, "2026-08-08T00:00:00Z")

	got, err := NewMetaRepository(first).GetMeta(key)
	if err != nil {
		t.Fatalf("first GetMeta(%q) error = %v", key, err)
	}
	if !bytes.Equal([]byte(got), []byte(wantValue)) {
		t.Fatalf("first GetMeta(%q) bytes = %v, want %v", key, []byte(got), []byte(wantValue))
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened := openMigratedMetaTestDBAt(t, dbPath)
	got, err = NewMetaRepository(reopened).GetMeta(key)
	if err != nil {
		t.Fatalf("reopened GetMeta(%q) error = %v", key, err)
	}
	if !bytes.Equal([]byte(got), []byte(wantValue)) {
		t.Fatalf("reopened GetMeta(%q) bytes = %v, want %v", key, []byte(got), []byte(wantValue))
	}
}

type metaTestRow struct {
	key       string
	value     string
	updatedAt string
}

func openFreshMetaTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func openMigratedMetaTestDB(t *testing.T) *sql.DB {
	t.Helper()
	return openMigratedMetaTestDBAt(t, filepath.Join(t.TempDir(), "state.db"))
}

func openMigratedMetaTestDBAt(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(%q): %v", path, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB(%q): %v", path, err)
	}
	return db
}

func seedMetaRow(t *testing.T, db *sql.DB, key, value, updatedAt string) {
	t.Helper()
	if _, err := db.Exec(
		`INSERT INTO node_meta (key, value, updated_at) VALUES (?, ?, ?)`,
		key,
		value,
		updatedAt,
	); err != nil {
		t.Fatalf("seed node_meta row %q: %v", key, err)
	}
}

func readMetaRow(t *testing.T, db *sql.DB, key string) metaTestRow {
	t.Helper()
	var row metaTestRow
	if err := db.QueryRow(
		`SELECT key, value, updated_at FROM node_meta WHERE key = ?`,
		key,
	).Scan(&row.key, &row.value, &row.updatedAt); err != nil {
		t.Fatalf("read node_meta row %q: %v", key, err)
	}
	return row
}

func metaTableNames(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`
		SELECT name
		FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%'
		ORDER BY name
	`)
	if err != nil {
		t.Fatalf("list metadata tables: %v", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan metadata table: %v", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read metadata tables: %v", err)
	}
	return names
}

func assertMetaDiagnosticError(t *testing.T, err error, key string) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Op != "core.MetaRepository.GetMeta" {
		t.Fatalf("error op = %q, want core.MetaRepository.GetMeta", domainErr.Op)
	}
	if !strings.Contains(err.Error(), "NODE_META_GET") {
		t.Fatalf("error = %q, want NODE_META_GET diagnostic identity", err)
	}
	var foundKey bool
	for _, pair := range domainErr.Context {
		if pair.Key == "key" {
			foundKey = true
			if pair.Value != key {
				t.Fatalf("error key context = %q, want %q", pair.Value, key)
			}
		}
		if pair.Key == "value" || pair.Key == "secret" {
			t.Fatalf("error context contains forbidden field %q", pair.Key)
		}
	}
	if !foundKey && key != "" {
		t.Fatalf("error context = %#v, want key context", domainErr.Context)
	}
}
