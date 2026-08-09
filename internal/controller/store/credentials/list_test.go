package credentials_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/credentials"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

func TestCredentialRepositoryListReadsCredentialsInIDOrderAfterReopen(t *testing.T) {
	db, path := openComposedCredentialDB(t)
	creator := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	inputs := []credentials.SSHCredential{
		{
			ID:              "credential-list-zulu",
			Name:            "zulu",
			Kind:            credentials.CredentialKindPrivateKey,
			Username:        "root-zulu",
			EncryptedSecret: []byte("opaque-zulu"),
		},
		{
			ID:              "credential-list-alpha",
			Name:            "alpha",
			Kind:            credentials.CredentialKindPassword,
			Username:        "root-alpha",
			EncryptedSecret: []byte("opaque-alpha"),
		},
	}
	for _, input := range inputs {
		if _, err := creator.Create(context.Background(), input); err != nil {
			t.Fatalf("Create(%q) error = %v", input.ID, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()

	got, err := storecredentials.NewRepository(reopened, nil).List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	want := []credentials.SSHCredential{
		{
			ID:              inputs[1].ID,
			Name:            inputs[1].Name,
			Kind:            inputs[1].Kind,
			Username:        inputs[1].Username,
			EncryptedSecret: inputs[1].EncryptedSecret,
		},
		{
			ID:              inputs[0].ID,
			Name:            inputs[0].Name,
			Kind:            inputs[0].Kind,
			Username:        inputs[0].Username,
			EncryptedSecret: inputs[0].EncryptedSecret,
		},
	}
	if len(got) != len(want) {
		t.Fatalf("List() length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].ID != want[i].ID || got[i].Name != want[i].Name || got[i].Kind != want[i].Kind || got[i].Username != want[i].Username {
			t.Fatalf("List()[%d] fields = %#v, want ID/name/kind/username from %#v", i, got[i], want[i])
		}
		if !bytesEqual(got[i].EncryptedSecret, want[i].EncryptedSecret) {
			t.Fatalf("List()[%d] ciphertext = %q, want %q", i, got[i].EncryptedSecret, want[i].EncryptedSecret)
		}
		if got[i].CreatedAt.Location() != time.UTC || got[i].UpdatedAt.Location() != time.UTC {
			t.Fatalf("List()[%d] timestamp locations = (%v, %v), want UTC", i, got[i].CreatedAt.Location(), got[i].UpdatedAt.Location())
		}
	}
	if got == nil {
		t.Fatal("List() returned nil slice for non-empty table")
	}
	if reflect.DeepEqual(got[0], credentials.SSHCredential{}) || reflect.DeepEqual(got[1], credentials.SSHCredential{}) {
		t.Fatalf("List() returned zero credential: %#v", got)
	}
}

func TestCredentialRepositoryListReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()

	got, err := storecredentials.NewRepository(db, nil).List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got == nil {
		t.Fatal("List() returned nil slice for empty table")
	}
	if len(got) != 0 {
		t.Fatalf("List() length = %d, want 0", len(got))
	}
}

func TestCredentialRepositoryListRepeatedReadsOwnRowsAndCiphertext(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	creator := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	sharedCiphertext := []byte("opaque-list-shared-ciphertext")
	inputs := []credentials.SSHCredential{
		{
			ID:              "credential-list-isolation-a",
			Name:            "isolation-a",
			Kind:            credentials.CredentialKindPassword,
			Username:        "root-a",
			EncryptedSecret: sharedCiphertext,
		},
		{
			ID:              "credential-list-isolation-b",
			Name:            "isolation-b",
			Kind:            credentials.CredentialKindPrivateKey,
			Username:        "root-b",
			EncryptedSecret: sharedCiphertext,
		},
	}
	for _, input := range inputs {
		if _, err := creator.Create(context.Background(), input); err != nil {
			t.Fatalf("Create(%q) error = %v", input.ID, err)
		}
	}
	before := snapshotCredentialDB(t, db)

	first, err := storecredentials.NewRepository(db, nil).List(context.Background())
	if err != nil {
		t.Fatalf("first List() error = %v", err)
	}
	if len(first) != 2 {
		t.Fatalf("first List() length = %d, want 2", len(first))
	}
	first[0].Name = "mutated-name"
	first[0].EncryptedSecret[0] ^= 0xff
	if bytesEqual(first[0].EncryptedSecret, first[1].EncryptedSecret) {
		t.Fatal("different List() rows share ciphertext backing array")
	}

	second, err := storecredentials.NewRepository(db, nil).List(context.Background())
	if err != nil {
		t.Fatalf("second List() error = %v", err)
	}
	if len(second) != 2 {
		t.Fatalf("second List() length = %d, want 2", len(second))
	}
	for i, input := range inputs {
		if second[i].Name != input.Name || second[i].ID != input.ID || second[i].Username != input.Username {
			t.Fatalf("second List()[%d] = %#v, want original fields from %#v", i, second[i], input)
		}
		if !bytesEqual(second[i].EncryptedSecret, input.EncryptedSecret) {
			t.Fatalf("second List()[%d] ciphertext = %q, want original %q", i, second[i].EncryptedSecret, input.EncryptedSecret)
		}
	}
	if &second[0].EncryptedSecret[0] == &second[1].EncryptedSecret[0] {
		t.Fatal("second List() rows share ciphertext backing array")
	}
	after := snapshotCredentialDB(t, db)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("List() changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
	}
}

func TestCredentialRepositoryListDoesNotUseTxRunnerOrDatabaseLifecycle(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	input := credentials.SSHCredential{
		ID:              "credential-list-no-tx",
		Name:            "no-tx",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-no-tx"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	repo := storecredentials.NewRepository(db, &panicListTxRunner{})
	got, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != input.ID {
		t.Fatalf("List() = %#v, want one %q", got, input.ID)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM ssh_credentials").Scan(&count); err != nil {
		t.Fatalf("query DB after List(): %v", err)
	}
	if count != 1 {
		t.Fatalf("credential rows after List() = %d, want 1", count)
	}
}

func TestCredentialRepositoryListRejectsNilAndCanceledContext(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	repo := storecredentials.NewRepository(db, nil)

	got, err := repo.List(nil)
	assertListError(t, err, derrors.CodeInvalid, "context", nil)
	if got != nil {
		t.Fatalf("nil-context List() slice = %#v, want nil", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err = repo.List(ctx)
	assertListError(t, err, storecredentials.CodeCredentialRepoListFailed, "context", context.Canceled)
	if got != nil {
		t.Fatalf("canceled List() slice = %#v, want nil", got)
	}
}

func TestCredentialRepositoryListMapsUnavailableAndClosedDependencies(t *testing.T) {
	var nilRepo *storecredentials.Repository
	got, err := nilRepo.List(context.Background())
	assertListError(t, err, derrors.CodeUnavailable, "dependencies", nil)
	if got != nil {
		t.Fatalf("nil receiver List() slice = %#v, want nil", got)
	}

	var nilDB *sql.DB
	got, err = storecredentials.NewRepository(nilDB, nil).List(context.Background())
	assertListError(t, err, derrors.CodeUnavailable, "dependencies", nil)
	if got != nil {
		t.Fatalf("nil DB List() slice = %#v, want nil", got)
	}

	db, _ := openCredentialDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	got, err = storecredentials.NewRepository(db, nil).List(context.Background())
	assertListError(t, err, storecredentials.CodeCredentialRepoListFailed, "query", nil)
	if got != nil {
		t.Fatalf("closed DB List() slice = %#v, want nil", got)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("closed DB error = %v, want concrete wrapped cause", err)
	}
	if domainErr.Err.Error() != "sql: database is closed" {
		t.Fatalf("closed DB cause = %q, want %q", domainErr.Err, "sql: database is closed")
	}
}

func TestCredentialRepositoryListDiagnosticsDoNotContainCredentialMaterial(t *testing.T) {
	db, _ := openCredentialDB(t)
	input := credentials.SSHCredential{
		ID:              "credential-list-diagnostics",
		Name:            "list-diagnostic-name",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "list-diagnostic-user",
		EncryptedSecret: []byte("list-diagnostic-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	_, err := storecredentials.NewRepository(db, nil).List(context.Background())
	if err == nil {
		t.Fatal("closed DB List() error = nil, want failure")
	}
	for _, material := range []string{input.ID, input.Name, input.Username, string(input.EncryptedSecret)} {
		if strings.Contains(err.Error(), material) {
			t.Fatalf("List() error leaks credential material %q: %q", material, err)
		}
	}
}

func TestCredentialRepositoryListScanFailureReturnsNoPartialRows(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	creator := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	inputs := []credentials.SSHCredential{
		{
			ID:              "credential-list-scan-a",
			Name:            "scan-a",
			Kind:            credentials.CredentialKindPassword,
			Username:        "root-a",
			EncryptedSecret: []byte("opaque-scan-a"),
		},
		{
			ID:              "credential-list-scan-z",
			Name:            "scan-z",
			Kind:            credentials.CredentialKindPrivateKey,
			Username:        "root-z",
			EncryptedSecret: []byte("opaque-scan-z"),
		},
	}
	for _, input := range inputs {
		if _, err := creator.Create(context.Background(), input); err != nil {
			t.Fatalf("Create(%q) error = %v", input.ID, err)
		}
	}
	if _, err := db.Exec("ALTER TABLE ssh_credentials RENAME TO ssh_credentials_rows"); err != nil {
		t.Fatalf("scan failure fixture rename: %v", err)
	}
	if _, err := db.Exec("CREATE VIEW ssh_credentials AS SELECT id, CASE WHEN id = 'credential-list-scan-z' THEN NULL ELSE name END AS name, kind, username, encrypted_secret, created_at, updated_at FROM ssh_credentials_rows"); err != nil {
		t.Fatalf("scan failure fixture view: %v", err)
	}
	before := snapshotCredentialDB(t, db)

	got, err := storecredentials.NewRepository(db, nil).List(context.Background())
	assertListError(t, err, storecredentials.CodeCredentialRepoListFailed, "scan", nil)
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("scan error = %v, want concrete wrapped cause", err)
	}
	if !strings.Contains(domainErr.Err.Error(), "converting NULL to string is unsupported") {
		t.Fatalf("scan cause = %q, want conversion diagnostic", domainErr.Err)
	}
	if got != nil {
		t.Fatalf("scan failure List() slice = %#v, want nil/no partial rows", got)
	}
	after := snapshotCredentialDB(t, db)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("List() scan failure changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
	}
}

func TestCredentialRepositoryListTimestampFailuresPreserveParseCauseAndNoPartialRows(t *testing.T) {
	for _, tc := range []struct {
		name   string
		column string
		phase  string
	}{
		{name: "created", column: "created_at", phase: "parse_created_at"},
		{name: "updated", column: "updated_at", phase: "parse_updated_at"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openCredentialDB(t)
			defer db.Close()
			creator := storecredentials.NewRepository(db, storecore.NewTransactor(db))
			inputs := []credentials.SSHCredential{
				{
					ID:              "credential-list-parse-a",
					Name:            "parse-a",
					Kind:            credentials.CredentialKindPassword,
					Username:        "root-a",
					EncryptedSecret: []byte("opaque-parse-a"),
				},
				{
					ID:              "credential-list-parse-z",
					Name:            "parse-z",
					Kind:            credentials.CredentialKindPrivateKey,
					Username:        "root-z",
					EncryptedSecret: []byte("opaque-parse-z"),
				},
			}
			for _, input := range inputs {
				if _, err := creator.Create(context.Background(), input); err != nil {
					t.Fatalf("Create(%q) error = %v", input.ID, err)
				}
			}
			if _, err := db.Exec("UPDATE ssh_credentials SET "+tc.column+" = ? WHERE id = ?", "not-a-rfc3339-timestamp", inputs[1].ID); err != nil {
				t.Fatalf("malformed timestamp fixture: %v", err)
			}
			before := snapshotCredentialDB(t, db)

			got, err := storecredentials.NewRepository(db, nil).List(context.Background())
			assertListError(t, err, storecredentials.CodeCredentialRepoListFailed, tc.phase, nil)
			var parseErr *time.ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("timestamp error = %v, want *time.ParseError cause", err)
			}
			if got != nil {
				t.Fatalf("timestamp failure List() slice = %#v, want nil/no partial rows", got)
			}
			after := snapshotCredentialDB(t, db)
			if !reflect.DeepEqual(after, before) {
				t.Fatalf("List() timestamp failure changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
			}
		})
	}
}

func TestCredentialRepositoryListNormalizesRFC3339NanoTimestampsToUTC(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	input := credentials.SSHCredential{
		ID:              "credential-list-offset",
		Name:            "offset",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-offset"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	const (
		createdRaw = "2026-08-09T10:11:12.123456789+08:00"
		updatedRaw = "2026-08-09T10:11:13.987654321+08:00"
	)
	if _, err := db.Exec("UPDATE ssh_credentials SET created_at = ?, updated_at = ? WHERE id = ?", createdRaw, updatedRaw, input.ID); err != nil {
		t.Fatalf("timestamp fixture update: %v", err)
	}

	got, err := storecredentials.NewRepository(db, nil).List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("List() length = %d, want 1", len(got))
	}
	wantCreated, err := time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		t.Fatalf("parse expected created timestamp: %v", err)
	}
	wantUpdated, err := time.Parse(time.RFC3339Nano, updatedRaw)
	if err != nil {
		t.Fatalf("parse expected updated timestamp: %v", err)
	}
	if got[0].CreatedAt.Location() != time.UTC || got[0].UpdatedAt.Location() != time.UTC {
		t.Fatalf("timestamp locations = (%v, %v), want UTC", got[0].CreatedAt.Location(), got[0].UpdatedAt.Location())
	}
	if !got[0].CreatedAt.Equal(wantCreated) || !got[0].UpdatedAt.Equal(wantUpdated) {
		t.Fatalf("timestamps = (%s, %s), want (%s, %s)", got[0].CreatedAt, got[0].UpdatedAt, wantCreated.UTC(), wantUpdated.UTC())
	}
}

func assertListError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, cause error) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != "storecredentials.Repository.List" {
		t.Fatalf("domain op = %q, want storecredentials.Repository.List", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storecredentials.EventCredentialRepoList},
		{Key: "phase", Value: wantPhase},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}

type panicListTxRunner struct{}

func (*panicListTxRunner) WithTx(context.Context, func(*sql.Tx) error) error {
	panic("List must not call TxRunner")
}

var _ storecredentials.TxRunner = (*panicListTxRunner)(nil)
