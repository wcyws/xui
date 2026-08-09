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
