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

func TestMetaRepository_SetMetaInsertsAndUpdatesExactValues(t *testing.T) {
	db := openMigratedMetaTestDB(t)
	repo := NewMetaRepository(db)
	key := " exact.meta "
	initialValue := string([]byte{0x00, 0x01, 0x7f, 0x80, 0xfe, 0xff, 'i', 'n', 'i', 't'})
	updatedValue := string([]byte{0xff, 0x00, 'u', 'p', 'd', 'a', 't', 'e'})

	if err := repo.SetMeta(key, initialValue); err != nil {
		t.Fatalf("SetMeta(%q, initial value) error = %v", key, err)
	}
	got, err := repo.GetMeta(key)
	if err != nil {
		t.Fatalf("GetMeta(%q) after insert error = %v", key, err)
	}
	if !bytes.Equal([]byte(got), []byte(initialValue)) {
		t.Fatalf("GetMeta(%q) after insert bytes = %v, want %v", key, []byte(got), []byte(initialValue))
	}
	inserted := readMetaRow(t, db, key)
	if inserted.key != key {
		t.Fatalf("stored key = %q, want exact key %q", inserted.key, key)
	}
	if inserted.updatedAt == "" {
		t.Fatal("inserted updated_at is empty")
	}

	const oldUpdatedAt = "2000-01-02 03:04:05"
	if _, err := db.Exec(`UPDATE node_meta SET updated_at = ? WHERE key = ?`, oldUpdatedAt, key); err != nil {
		t.Fatalf("set update timestamp baseline: %v", err)
	}
	if err := repo.SetMeta(key, updatedValue); err != nil {
		t.Fatalf("SetMeta(%q, updated value) error = %v", key, err)
	}
	got, err = repo.GetMeta(key)
	if err != nil {
		t.Fatalf("GetMeta(%q) after update error = %v", key, err)
	}
	if !bytes.Equal([]byte(got), []byte(updatedValue)) {
		t.Fatalf("GetMeta(%q) after update bytes = %v, want %v", key, []byte(got), []byte(updatedValue))
	}
	updated := readMetaRow(t, db, key)
	if updated.key != key {
		t.Fatalf("updated stored key = %q, want exact key %q", updated.key, key)
	}
	if updated.updatedAt == oldUpdatedAt {
		t.Fatalf("updated_at = %q, want UPSERT timestamp different from %q", updated.updatedAt, oldUpdatedAt)
	}
}

func TestMetaRepository_SetMetaAllowsEmptyValueAndIdempotentReplay(t *testing.T) {
	db := openMigratedMetaTestDB(t)
	repo := NewMetaRepository(db)
	key := "empty.meta"

	if err := repo.SetMeta(key, ""); err != nil {
		t.Fatalf("SetMeta(%q, empty value) error = %v", key, err)
	}
	first := readMetaRow(t, db, key)
	if first.value != "" {
		t.Fatalf("stored empty value = %q, want empty", first.value)
	}
	if first.updatedAt == "" {
		t.Fatal("empty-value updated_at is empty")
	}
	if err := repo.SetMeta(key, ""); err != nil {
		t.Fatalf("replayed SetMeta(%q, empty value) error = %v", key, err)
	}
	second := readMetaRow(t, db, key)
	if second.value != "" {
		t.Fatalf("replayed stored value = %q, want empty", second.value)
	}
	if count := countMetaRows(t, db, key); count != 1 {
		t.Fatalf("metadata row count for %q = %d, want 1", key, count)
	}
	got, err := repo.GetMeta(key)
	if err != nil {
		t.Fatalf("GetMeta(%q) after replay error = %v", key, err)
	}
	if got != "" {
		t.Fatalf("GetMeta(%q) after replay = %q, want empty", key, got)
	}
}

func TestMetaRepository_SetMetaPersistsAcrossOpenClose(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	first := openMigratedMetaTestDBAt(t, dbPath)
	repo := NewMetaRepository(first)
	key := "persistent.meta"
	wantValue := string([]byte{'p', 0x00, 0xff, 'e', 'r', 's', 'i', 's', 't'})

	if err := repo.SetMeta(key, wantValue); err != nil {
		t.Fatalf("SetMeta(%q) error = %v", key, err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened := openMigratedMetaTestDBAt(t, dbPath)
	got, err := NewMetaRepository(reopened).GetMeta(key)
	if err != nil {
		t.Fatalf("reopened GetMeta(%q) error = %v", key, err)
	}
	if !bytes.Equal([]byte(got), []byte(wantValue)) {
		t.Fatalf("reopened GetMeta(%q) bytes = %v, want %v", key, []byte(got), []byte(wantValue))
	}
}

func TestMetaRepository_SetMetaRejectsInvalidInputsWithStructuredErrors(t *testing.T) {
	db := openFreshMetaTestDB(t)
	secretValue := "set-meta-secret-that-must-not-appear-in-errors"
	tests := []struct {
		name string
		key  string
		call func() error
		code derrors.Code
	}{
		{
			name: "nil receiver",
			key:  "safe.key",
			code: metaInvalidCode,
			call: func() error {
				var repo *MetaRepository
				return repo.SetMeta("safe.key", secretValue)
			},
		},
		{
			name: "nil database",
			key:  "safe.key",
			code: metaUnavailableCode,
			call: func() error {
				return NewMetaRepository(nil).SetMeta("safe.key", secretValue)
			},
		},
		{
			name: "empty key",
			key:  "",
			code: metaInvalidCode,
			call: func() error {
				return NewMetaRepository(db).SetMeta("", secretValue)
			},
		},
		{
			name: "whitespace key",
			key:  " \t\n ",
			code: metaInvalidCode,
			call: func() error {
				return NewMetaRepository(db).SetMeta(" \t\n ", secretValue)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.call()
			if err == nil {
				t.Fatal("SetMeta() error = nil, want structured error")
			}
			assertMetaSetDiagnosticError(t, err, test.key, test.code)
			if strings.Contains(err.Error(), secretValue) {
				t.Fatalf("SetMeta() error leaked value: %q", err)
			}
		})
	}
}

func TestMetaRepository_SetMetaClosedDatabaseRetainsCauseWithoutLeakingValue(t *testing.T) {
	db := openMigratedMetaTestDB(t)
	key := "private.meta"
	secretValue := "set-meta-closed-secret-that-must-not-appear-in-errors"
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	err := NewMetaRepository(db).SetMeta(key, secretValue)
	if err == nil {
		t.Fatal("SetMeta() error = nil on closed database")
	}
	domainErr := assertMetaSetDiagnosticError(t, err, key, metaSetFailedCode)
	if strings.Contains(err.Error(), secretValue) {
		t.Fatalf("closed-database error leaked value: %q", err)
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

func TestMetaRepository_SetMetaDoesNotCreateSchemaOnFreshDatabase(t *testing.T) {
	db := openFreshMetaTestDB(t)
	key := "unmigrated.meta"
	secretValue := "set-meta-unmigrated-secret-that-must-not-appear-in-errors"
	if tablesBefore := metaTableNames(t, db); len(tablesBefore) != 0 {
		t.Fatalf("fresh database tables = %v, want none", tablesBefore)
	}

	err := NewMetaRepository(db).SetMeta(key, secretValue)
	if err == nil {
		t.Fatal("SetMeta() error = nil on database without node_meta table")
	}
	assertMetaSetDiagnosticError(t, err, key, metaSetFailedCode)
	if strings.Contains(err.Error(), secretValue) {
		t.Fatalf("unmigrated-database error leaked value: %q", err)
	}
	if tablesAfter := metaTableNames(t, db); len(tablesAfter) != 0 {
		t.Fatalf("fresh database tables after SetMeta = %v, want none", tablesAfter)
	}
}

func TestMetaRepository_SetMetaFailureDoesNotPartiallyChangeExistingRow(t *testing.T) {
	db := openMigratedMetaTestDB(t)
	key := "atomic.meta"
	oldValue := "old-value"
	const oldUpdatedAt = "2000-01-02 03:04:05"
	seedMetaRow(t, db, key, oldValue, oldUpdatedAt)
	if _, err := db.Exec(`
		CREATE TRIGGER reject_meta_update
		AFTER UPDATE OF value, updated_at ON node_meta
		WHEN NEW.key = 'atomic.meta'
		BEGIN
			SELECT RAISE(ABORT, 'reject metadata update');
		END
	`); err != nil {
		t.Fatalf("create rejecting trigger: %v", err)
	}

	secretValue := "replacement-value-that-must-not-appear-in-errors"
	err := NewMetaRepository(db).SetMeta(key, secretValue)
	if err == nil {
		t.Fatal("SetMeta() error = nil when update trigger rejects write")
	}
	assertMetaSetDiagnosticError(t, err, key, metaSetFailedCode)
	if strings.Contains(err.Error(), secretValue) {
		t.Fatalf("trigger failure error leaked value: %q", err)
	}
	rowAfter := readMetaRow(t, db, key)
	if rowAfter.value != oldValue || rowAfter.updatedAt != oldUpdatedAt {
		t.Fatalf("row after rejected update = %#v, want value %q and updated_at %q", rowAfter, oldValue, oldUpdatedAt)
	}
}

func TestMetaRepository_SetMetaRejectedInsertLeavesNoRowAndRetainsCause(t *testing.T) {
	db := openMigratedMetaTestDB(t)
	key := "atomic-new.meta"
	if _, err := db.Exec(`
		CREATE TRIGGER reject_meta_insert
		BEFORE INSERT ON node_meta
		WHEN NEW.key = 'atomic-new.meta'
		BEGIN
			SELECT RAISE(ABORT, 'reject metadata insert');
		END
	`); err != nil {
		t.Fatalf("create rejecting insert trigger: %v", err)
	}

	secretValue := "new-row-value-that-must-not-appear-in-errors"
	err := NewMetaRepository(db).SetMeta(key, secretValue)
	if err == nil {
		t.Fatal("SetMeta() error = nil when insert trigger rejects write")
	}
	domainErr := assertMetaSetDiagnosticError(t, err, key, metaSetFailedCode)
	if strings.Contains(err.Error(), secretValue) {
		t.Fatalf("trigger failure error leaked value: %q", err)
	}
	if domainErr.Err == nil {
		t.Fatalf("rejected-insert error did not retain SQL cause: %v", err)
	}
	if !errors.Is(err, domainErr.Err) {
		t.Fatalf("errors.Is(err, retained cause) = false: %v", err)
	}
	if !strings.Contains(strings.ToLower(domainErr.Err.Error()), "reject metadata insert") {
		t.Fatalf("retained cause = %q, want rejecting-insert detail", domainErr.Err)
	}
	if count := countMetaRows(t, db, key); count != 0 {
		t.Fatalf("metadata row count for rejected key %q = %d, want 0", key, count)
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

func countMetaRows(t *testing.T, db *sql.DB, key string) int {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_meta WHERE key = ?`, key).Scan(&count); err != nil {
		t.Fatalf("count node_meta rows for %q: %v", key, err)
	}
	return count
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

func assertMetaSetDiagnosticError(t *testing.T, err error, key string, wantCode derrors.Code) *derrors.DomainError {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("error code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != metaSetOp {
		t.Fatalf("error op = %q, want %q", domainErr.Op, metaSetOp)
	}
	var foundEvent, foundKey bool
	for _, pair := range domainErr.Context {
		switch pair.Key {
		case "event":
			foundEvent = true
			if pair.Value != metaSetEvent {
				t.Fatalf("error event context = %q, want %q", pair.Value, metaSetEvent)
			}
		case "key":
			foundKey = true
			if pair.Value != key {
				t.Fatalf("error key context = %q, want %q", pair.Value, key)
			}
		case "value", "secret":
			t.Fatalf("error context contains forbidden field %q", pair.Key)
		}
	}
	if !foundEvent {
		t.Fatalf("error context = %#v, want NODE_META_SET event", domainErr.Context)
	}
	if !foundKey {
		t.Fatalf("error context = %#v, want key %q", domainErr.Context, key)
	}
	return domainErr
}
