package cloudflare_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	certificate "github.com/wcyws/xui/internal/controller/certificates"
	storecloudflare "github.com/wcyws/xui/internal/controller/store/cloudflare"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	certmigrations "github.com/wcyws/xui/migrations/controller/certificates"
)

func TestCloudflareRepositoryCreatesOpaquePayloadAndPersistsAfterReopen(t *testing.T) {
	db, path := openCloudflareDB(t)
	payload := []byte(`{"token":"super-secret-token","zone":"zone-id"}`)
	input := certificate.CloudflareProvider{
		ID:        "provider-1",
		Name:      "primary",
		Payload:   append([]byte(nil), payload...),
		CreatedAt: time.Unix(7, 8),
		UpdatedAt: time.Unix(9, 10),
	}
	inputBefore := cloneProvider(input)
	repo := storecloudflare.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.CreateProvider(context.Background(), input)
	if err != nil {
		t.Fatalf("CreateProvider() error = %v", err)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("CreateProvider() mutated input: got %#v want %#v", input, inputBefore)
	}
	if !bytesEqual(created.Payload, payload) {
		t.Fatalf("returned payload = %s, want %s", created.Payload, payload)
	}
	if &created.Payload[0] == &input.Payload[0] {
		t.Fatal("returned payload shares input backing array")
	}
	if !created.CreatedAt.Equal(created.UpdatedAt) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("returned timestamps = (%s, %s), want same UTC instant", created.CreatedAt, created.UpdatedAt)
	}
	if !created.CreatedAt.After(time.Unix(9, 10)) {
		t.Fatalf("returned CreatedAt = %s, want generated timestamp", created.CreatedAt)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	var got certificate.CloudflareProvider
	var createdAt, updatedAt string
	if err := reopened.QueryRow(`SELECT id, name, payload, created_at, updated_at FROM dns_providers WHERE id = ?`, input.ID).Scan(
		&got.ID, &got.Name, &got.Payload, &createdAt, &updatedAt,
	); err != nil {
		t.Fatalf("observe persisted provider: %v", err)
	}
	if got.ID != input.ID || got.Name != input.Name || !bytesEqual(got.Payload, payload) {
		t.Fatalf("persisted provider = %#v, want input fields/payload", got)
	}
	parsedCreated, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		t.Fatalf("parse created_at %q: %v", createdAt, err)
	}
	parsedUpdated, err := time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		t.Fatalf("parse updated_at %q: %v", updatedAt, err)
	}
	if parsedCreated.Location() != time.UTC || !parsedCreated.Equal(parsedUpdated) || createdAt != updatedAt {
		t.Fatalf("persisted timestamps = (%q, %q), want exact UTC equality", createdAt, updatedAt)
	}
}

func TestCloudflareRepositoryRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storecloudflare.NewRepository(db, runner)
	base := certificate.CloudflareProvider{ID: "id", Name: "name", Payload: []byte(`{"token":"t"}`)}
	cases := []struct {
		name   string
		mutate func(*certificate.CloudflareProvider)
	}{
		{"empty_id", func(p *certificate.CloudflareProvider) { p.ID = "" }},
		{"blank_id", func(p *certificate.CloudflareProvider) { p.ID = " \t" }},
		{"trimmed_id", func(p *certificate.CloudflareProvider) { p.ID = " id" }},
		{"empty_name", func(p *certificate.CloudflareProvider) { p.Name = "" }},
		{"blank_name", func(p *certificate.CloudflareProvider) { p.Name = "\n" }},
		{"trimmed_name", func(p *certificate.CloudflareProvider) { p.Name = "name " }},
		{"empty_payload", func(p *certificate.CloudflareProvider) { p.Payload = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := cloneProvider(base)
			tc.mutate(&candidate)
			_, err := repo.CreateProvider(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestCloudflareRepositoryDuplicateDoesNotOverwriteAndUsesOneTransaction(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()
	first := certificate.CloudflareProvider{ID: "duplicate-id", Name: "old", Payload: []byte(`{"token":"old"}`)}
	firstRunner := &recordingRunner{db: db}
	firstRepo := storecloudflare.NewRepository(db, firstRunner)
	if _, err := firstRepo.CreateProvider(context.Background(), first); err != nil {
		t.Fatalf("first CreateProvider() error = %v", err)
	}
	if firstRunner.calls != 1 {
		t.Fatalf("successful WithTx calls = %d, want 1", firstRunner.calls)
	}
	second := first
	second.Name = "new"
	second.Payload = []byte(`{"token":"new"}`)
	secondRunner := &recordingRunner{db: db}
	secondRepo := storecloudflare.NewRepository(db, secondRunner)
	created, err := secondRepo.CreateProvider(context.Background(), second)
	if secondRunner.calls != 1 {
		t.Fatalf("duplicate WithTx calls = %d, want 1", secondRunner.calls)
	}
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate CreateProvider() error = %v, want conflict", err)
	}
	if !reflect.DeepEqual(created, certificate.CloudflareProvider{}) {
		t.Fatalf("duplicate result = %#v, want zero entity", created)
	}
	var name string
	var stored []byte
	if err := db.QueryRow(`SELECT name, payload FROM dns_providers WHERE id = ?`, first.ID).Scan(&name, &stored); err != nil {
		t.Fatalf("observe duplicate row: %v", err)
	}
	if name != first.Name || !bytesEqual(stored, first.Payload) {
		t.Fatalf("duplicate row = (%q, %s), want original", name, stored)
	}
}

func TestCloudflareRepositoryRejectsNilAndTypedNilDependencies(t *testing.T) {
	valid := certificate.CloudflareProvider{ID: "id", Name: "name", Payload: []byte(`{"token":"t"}`)}
	var db *sql.DB
	if _, err := storecloudflare.NewRepository(db, nil).CreateProvider(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openCloudflareDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storecloudflare.TxRunner = typedNil
	if _, err := storecloudflare.NewRepository(opened, runner).CreateProvider(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storecloudflare.NewRepository(opened, nil).CreateProvider(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestCloudflareRepositoryMapsTransactionFailuresAndPreservesCause(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()
	cases := []struct {
		mode      string
		cause     error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "callback", wantPhase: "insert"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			valid := certificate.CloudflareProvider{ID: "failure-" + tc.mode, Name: "name", Payload: []byte(`{"token":"secret"}`)}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storecloudflare.NewRepository(db, runner)
			_, err := repo.CreateProvider(context.Background(), valid)
			assertCode(t, err, storecloudflare.CodeCloudflareRepoCreateProviderFailed)
			if tc.mode == "callback" {
				if !errors.Is(err, sql.ErrTxDone) {
					t.Fatalf("callback CreateProvider() error = %v, want sql.ErrTxDone cause", err)
				}
			} else if !errors.Is(err, tc.cause) {
				t.Fatalf("%s CreateProvider() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			assertPhase(t, err, tc.wantPhase)
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM dns_providers WHERE id = ?`, valid.ID).Scan(&count); err != nil {
				t.Fatalf("observe %s row: %v", tc.mode, err)
			}
			if count != 0 {
				t.Fatalf("%s failure left %d rows, want 0", tc.mode, count)
			}
		})
	}
}

func TestCloudflareRepositoryCancellationClosedDBAndDiagnosticsDoNotLeakToken(t *testing.T) {
	db, _ := openCloudflareDB(t)
	runner := &recordingRunner{db: db}
	repo := storecloudflare.NewRepository(db, runner)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	provider := certificate.CloudflareProvider{ID: "cancel-id", Name: "name", Payload: []byte(`{"token":"ciphertext-secret"}`)}
	_, err := repo.CreateProvider(ctx, provider)
	assertCode(t, err, storecloudflare.CodeCloudflareRepoCreateProviderFailed)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled CreateProvider() error = %v, want context.Canceled cause", err)
	}
	if strings.Contains(err.Error(), "ciphertext-secret") {
		t.Fatalf("canceled error leaks payload: %q", err)
	}
	if runner.calls != 0 {
		t.Fatalf("canceled WithTx calls = %d, want 0", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM dns_providers WHERE id = ?`, provider.ID).Scan(&count); err != nil {
		t.Fatalf("observe canceled row: %v", err)
	}
	if count != 0 {
		t.Fatalf("canceled CreateProvider() left %d rows, want 0", count)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	closedRepo := storecloudflare.NewRepository(db, storecore.NewTransactor(db))
	_, err = closedRepo.CreateProvider(context.Background(), provider)
	assertCode(t, err, storecloudflare.CodeCloudflareRepoCreateProviderFailed)
	if strings.Contains(err.Error(), "ciphertext-secret") {
		t.Fatalf("closed DB error leaks payload: %q", err)
	}
}

type recordingRunner struct {
	db    *sql.DB
	calls int
	mode  string
	cause error
}

func (r *recordingRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	if r.mode == "begin" {
		return r.cause
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if r.mode == "callback" {
		if err := tx.Rollback(); err != nil {
			return err
		}
		return fn(tx)
	}
	callbackErr := fn(tx)
	if callbackErr != nil {
		_ = tx.Rollback()
		return callbackErr
	}
	if r.mode == "commit" {
		_ = tx.Rollback()
		return r.cause
	}
	return tx.Commit()
}

func openCloudflareDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := storecore.NewMigrator(db, certmigrations.Definitions()).Migrate(context.Background()); err != nil {
		db.Close()
		t.Fatalf("Migrate() error = %v", err)
	}
	return db, path
}

func assertCode(t *testing.T, err error, want derrors.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", want)
	}
	got, ok := derrors.CodeOf(err)
	if !ok || got != want {
		t.Fatalf("error code = %q (ok=%v), want %q; err=%v", got, ok, want, err)
	}
}

func assertPhase(t *testing.T, err error, want string) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want domain error with phase %q", err, want)
	}
	for _, pair := range domainErr.Context {
		if pair.Key == "phase" {
			if pair.Value != want {
				t.Fatalf("error phase = %q, want %q", pair.Value, want)
			}
			return
		}
	}
	t.Fatalf("error context has no phase, want %q", want)
}

func cloneProvider(input certificate.CloudflareProvider) certificate.CloudflareProvider {
	input.Payload = append([]byte(nil), input.Payload...)
	return input
}

func bytesEqual(left, right []byte) bool {
	return reflect.DeepEqual(left, right)
}

func TestCloudflareRepositoryListProvidersReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()

	got, err := storecloudflare.NewRepository(db, nil).ListProviders(context.Background())
	if err != nil {
		t.Fatalf("ListProviders() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListProviders() returned nil slice for empty table")
	}
	if len(got) != 0 {
		t.Fatalf("ListProviders() length = %d, want 0", len(got))
	}
}

func TestCloudflareRepositoryListProvidersReadsAllInIDOrderAfterReopen(t *testing.T) {
	db, path := openCloudflareDB(t)
	payloadZulu := []byte(`{"token":"zulu-secret","zone":"zone-zulu"}`)
	payloadAlpha := []byte(`{"token":"alpha-secret","zone":"zone-alpha"}`)
	inputs := []certificate.CloudflareProvider{
		{ID: "provider-zulu", Name: "zulu", Payload: append([]byte(nil), payloadZulu...)},
		{ID: "provider-alpha", Name: "alpha", Payload: append([]byte(nil), payloadAlpha...)},
	}
	creator := storecloudflare.NewRepository(db, storecore.NewTransactor(db))
	created := make([]certificate.CloudflareProvider, 0, len(inputs))
	for _, input := range inputs {
		got, err := creator.CreateProvider(context.Background(), input)
		if err != nil {
			t.Fatalf("CreateProvider(%q) error = %v", input.ID, err)
		}
		created = append(created, got)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()

	got, err := storecloudflare.NewRepository(reopened, nil).ListProviders(context.Background())
	if err != nil {
		t.Fatalf("ListProviders() error = %v", err)
	}
	want := []certificate.CloudflareProvider{created[1], created[0]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListProviders() = %#v, want %#v (id ascending, fields/payload/timestamps preserved)", got, want)
	}
	if got == nil {
		t.Fatal("ListProviders() returned nil slice for non-empty table")
	}
}

func TestCloudflareRepositoryListProvidersRejectsNilContextAndDependencies(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()

	got, err := storecloudflare.NewRepository(db, nil).ListProviders(nil)
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if got != nil {
		t.Fatalf("nil-context ListProviders() slice = %#v, want nil", got)
	}

	var nilRepo *storecloudflare.Repository
	got, err = nilRepo.ListProviders(context.Background())
	assertCode(t, err, derrors.CodeUnavailable)
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-receiver ListProviders() slice = %#v, want nil", got)
	}

	var nilDB *sql.DB
	got, err = storecloudflare.NewRepository(nilDB, nil).ListProviders(context.Background())
	assertCode(t, err, derrors.CodeUnavailable)
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-DB ListProviders() slice = %#v, want nil", got)
	}
}

func TestCloudflareRepositoryListProvidersDoesNotUseTransaction(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()
	input := certificate.CloudflareProvider{ID: "provider-read-only", Name: "ro", Payload: []byte(`{"token":"ro-secret"}`)}
	if _, err := storecloudflare.NewRepository(db, storecore.NewTransactor(db)).CreateProvider(context.Background(), input); err != nil {
		t.Fatalf("seed provider: %v", err)
	}

	repo := storecloudflare.NewRepository(db, &panicCloudflareListTxRunner{})
	got, err := repo.ListProviders(context.Background())
	if err != nil {
		t.Fatalf("ListProviders() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != input.ID {
		t.Fatalf("ListProviders() = %#v, want one read-only provider", got)
	}
}

type panicCloudflareListTxRunner struct{}

func (*panicCloudflareListTxRunner) WithTx(context.Context, func(*sql.Tx) error) error {
	panic("ListProviders must not call TxRunner")
}

var _ storecloudflare.TxRunner = (*recordingRunner)(nil)
var _ storecloudflare.TxRunner = (*panicCloudflareListTxRunner)(nil)

func cloneHostname(input certificate.Hostname) certificate.Hostname {
	input.Payload = append([]byte(nil), input.Payload...)
	return input
}

func TestCloudflareRepositoryCreateHostnamePersistsOpaquePayloadAfterReopen(t *testing.T) {
	db, path := openCloudflareDB(t)
	payload := []byte(`{"hostname":"app.example.com","ssl":"off"}`)
	input := certificate.Hostname{
		ID:         "hostname-1",
		ProviderID: "provider-1",
		Payload:    append([]byte(nil), payload...),
		CreatedAt:  time.Unix(7, 8),
		UpdatedAt:  time.Unix(9, 10),
	}
	inputBefore := cloneHostname(input)
	repo := storecloudflare.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.CreateHostname(context.Background(), input)
	if err != nil {
		t.Fatalf("CreateHostname() error = %v", err)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("CreateHostname() mutated input: got %#v want %#v", input, inputBefore)
	}
	if !bytesEqual(created.Payload, payload) {
		t.Fatalf("returned payload = %s, want %s", created.Payload, payload)
	}
	if &created.Payload[0] == &input.Payload[0] {
		t.Fatal("returned payload shares input backing array")
	}
	if !created.CreatedAt.Equal(created.UpdatedAt) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("returned timestamps = (%s, %s), want same UTC instant", created.CreatedAt, created.UpdatedAt)
	}
	if !created.CreatedAt.After(time.Unix(9, 10)) {
		t.Fatalf("returned CreatedAt = %s, want generated timestamp", created.CreatedAt)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	var got certificate.Hostname
	var createdAt, updatedAt string
	if err := reopened.QueryRow(`SELECT id, provider_id, payload, created_at, updated_at FROM hostnames WHERE id = ?`, input.ID).Scan(
		&got.ID, &got.ProviderID, &got.Payload, &createdAt, &updatedAt,
	); err != nil {
		t.Fatalf("observe persisted hostname: %v", err)
	}
	if got.ID != input.ID || got.ProviderID != input.ProviderID || !bytesEqual(got.Payload, payload) {
		t.Fatalf("persisted hostname = %#v, want input fields/payload", got)
	}
	parsedCreated, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		t.Fatalf("parse created_at %q: %v", createdAt, err)
	}
	parsedUpdated, err := time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		t.Fatalf("parse updated_at %q: %v", updatedAt, err)
	}
	if parsedCreated.Location() != time.UTC || !parsedCreated.Equal(parsedUpdated) || createdAt != updatedAt {
		t.Fatalf("persisted timestamps = (%q, %q), want exact UTC equality", createdAt, updatedAt)
	}
}

func TestCloudflareRepositoryCreateHostnameDuplicateDoesNotOverwrite(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()
	first := certificate.Hostname{ID: "duplicate-host", ProviderID: "provider-1", Payload: []byte(`{"hostname":"old.example.com"}`)}
	firstRunner := &recordingRunner{db: db}
	firstRepo := storecloudflare.NewRepository(db, firstRunner)
	if _, err := firstRepo.CreateHostname(context.Background(), first); err != nil {
		t.Fatalf("first CreateHostname() error = %v", err)
	}
	if firstRunner.calls != 1 {
		t.Fatalf("successful WithTx calls = %d, want 1", firstRunner.calls)
	}
	second := first
	second.ProviderID = "provider-2"
	second.Payload = []byte(`{"hostname":"new.example.com"}`)
	secondRunner := &recordingRunner{db: db}
	secondRepo := storecloudflare.NewRepository(db, secondRunner)
	created, err := secondRepo.CreateHostname(context.Background(), second)
	if secondRunner.calls != 1 {
		t.Fatalf("duplicate WithTx calls = %d, want 1", secondRunner.calls)
	}
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate CreateHostname() error = %v, want conflict", err)
	}
	if !reflect.DeepEqual(created, certificate.Hostname{}) {
		t.Fatalf("duplicate result = %#v, want zero entity", created)
	}
	var providerID string
	var stored []byte
	if err := db.QueryRow(`SELECT provider_id, payload FROM hostnames WHERE id = ?`, first.ID).Scan(&providerID, &stored); err != nil {
		t.Fatalf("observe duplicate row: %v", err)
	}
	if providerID != first.ProviderID || !bytesEqual(stored, first.Payload) {
		t.Fatalf("duplicate row = (%q, %s), want original", providerID, stored)
	}
}

func TestCloudflareRepositoryCreateHostnameRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storecloudflare.NewRepository(db, runner)
	base := certificate.Hostname{ID: "id", ProviderID: "provider-1", Payload: []byte(`{"hostname":"h"}`)}
	cases := []struct {
		name   string
		mutate func(*certificate.Hostname)
	}{
		{"empty_id", func(h *certificate.Hostname) { h.ID = "" }},
		{"blank_id", func(h *certificate.Hostname) { h.ID = " \t" }},
		{"trimmed_id", func(h *certificate.Hostname) { h.ID = " id" }},
		{"empty_provider_id", func(h *certificate.Hostname) { h.ProviderID = "" }},
		{"blank_provider_id", func(h *certificate.Hostname) { h.ProviderID = "\n" }},
		{"trimmed_provider_id", func(h *certificate.Hostname) { h.ProviderID = "provider-1 " }},
		{"empty_payload", func(h *certificate.Hostname) { h.Payload = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := cloneHostname(base)
			tc.mutate(&candidate)
			_, err := repo.CreateHostname(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestCloudflareRepositoryCreateHostnameRejectsNilContextAndDependencies(t *testing.T) {
	valid := certificate.Hostname{ID: "id", ProviderID: "provider-1", Payload: []byte(`{"hostname":"h"}`)}

	// nil context fails validation before dependencies are touched.
	var nilRepo *storecloudflare.Repository
	if _, err := nilRepo.CreateHostname(nil, valid); !errors.Is(err, derrors.ErrInvalid) {
		t.Fatalf("nil ctx error = %v, want invalid", err)
	}

	opened, _ := openCloudflareDB(t)
	defer opened.Close()

	// nil receiver, nil DB, and typed-nil/nil runner each map to unavailable.
	if _, err := nilRepo.CreateHostname(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil-receiver error = %v, want unavailable", err)
	}
	var nilDB *sql.DB
	if _, err := storecloudflare.NewRepository(nilDB, nil).CreateHostname(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	var typedNil *recordingRunner
	var runner storecloudflare.TxRunner = typedNil
	if _, err := storecloudflare.NewRepository(opened, runner).CreateHostname(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storecloudflare.NewRepository(opened, nil).CreateHostname(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestCloudflareRepositoryCreateHostnameMapsTransactionFailuresAndPreservesCause(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()
	cases := []struct {
		mode      string
		cause     error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "callback", wantPhase: "insert"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			valid := certificate.Hostname{ID: "failure-" + tc.mode, ProviderID: "provider-1", Payload: []byte(`{"hostname":"secret.example.com"}`)}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storecloudflare.NewRepository(db, runner)
			_, err := repo.CreateHostname(context.Background(), valid)
			assertCode(t, err, storecloudflare.CodeCloudflareRepoCreateHostnameFailed)
			if tc.mode == "callback" {
				if !errors.Is(err, sql.ErrTxDone) {
					t.Fatalf("callback CreateHostname() error = %v, want sql.ErrTxDone cause", err)
				}
			} else if !errors.Is(err, tc.cause) {
				t.Fatalf("%s CreateHostname() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			assertPhase(t, err, tc.wantPhase)
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM hostnames WHERE id = ?`, valid.ID).Scan(&count); err != nil {
				t.Fatalf("observe %s row: %v", tc.mode, err)
			}
			if count != 0 {
				t.Fatalf("%s failure left %d rows, want 0", tc.mode, count)
			}
		})
	}
}

func TestCloudflareRepositoryUpdateHostnameReplacesMutableFieldsAfterReopen(t *testing.T) {
	db, path := openCloudflareDB(t)
	creator := storecloudflare.NewRepository(db, storecore.NewTransactor(db))
	original := certificate.Hostname{
		ID:         "hostname-update-real",
		ProviderID: "provider-original",
		Payload:    []byte(`{"hostname":"old.example.com","ssl":"off"}`),
		CreatedAt:  time.Unix(11, 12),
		UpdatedAt:  time.Unix(13, 14),
	}
	created, err := creator.CreateHostname(context.Background(), original)
	if err != nil {
		t.Fatalf("CreateHostname() error = %v", err)
	}

	candidate := certificate.Hostname{
		ID:         original.ID,
		ProviderID: "provider-replacement",
		Payload:    []byte(`{"hostname":"new.example.com","ssl":"on"}`),
		CreatedAt:  time.Date(2001, 2, 3, 4, 5, 6, 7, time.FixedZone("caller", 3600)),
		UpdatedAt:  time.Date(2002, 3, 4, 5, 6, 7, 8, time.FixedZone("caller", -3600)),
	}
	candidateBefore := cloneHostname(candidate)
	updateRunner := &recordingRunner{db: db}
	updated, err := storecloudflare.NewRepository(db, updateRunner).UpdateHostname(context.Background(), candidate)
	if err != nil {
		t.Fatalf("UpdateHostname() error = %v", err)
	}
	if updateRunner.calls != 1 {
		t.Fatalf("successful UpdateHostname() WithTx calls = %d, want 1", updateRunner.calls)
	}
	if !reflect.DeepEqual(candidate, candidateBefore) {
		t.Fatalf("UpdateHostname() mutated input: got %#v want %#v", candidate, candidateBefore)
	}
	if updated.ID != original.ID || updated.ProviderID != "provider-replacement" {
		t.Fatalf("UpdateHostname() entity fields = %#v, want updated provider_id with immutable ID", updated)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) || !updated.CreatedAt.Equal(created.CreatedAt.UTC()) {
		t.Fatalf("UpdateHostname() CreatedAt = %s, want original %s in UTC", updated.CreatedAt, created.CreatedAt)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) || updated.UpdatedAt.Location() != time.UTC {
		t.Fatalf("UpdateHostname() UpdatedAt = %s, want newer UTC time than %s", updated.UpdatedAt, created.UpdatedAt)
	}
	if updated.UpdatedAt.Equal(candidate.UpdatedAt) || updated.CreatedAt.Equal(candidate.CreatedAt) {
		t.Fatalf("UpdateHostname() trusted caller timestamps: got (%s, %s)", updated.CreatedAt, updated.UpdatedAt)
	}
	if !bytesEqual(updated.Payload, []byte(`{"hostname":"new.example.com","ssl":"on"}`)) {
		t.Fatalf("UpdateHostname() payload = %s, want new payload", updated.Payload)
	}
	if &updated.Payload[0] == &candidate.Payload[0] {
		t.Fatal("UpdateHostname() returned payload shares caller backing array")
	}
	candidate.Payload[0] = 'X'
	if !bytesEqual(updated.Payload, []byte(`{"hostname":"new.example.com","ssl":"on"}`)) {
		t.Fatalf("UpdateHostname() returned payload changed with caller mutation: %s", updated.Payload)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	var got certificate.Hostname
	var persistedCreated, persistedUpdated string
	if err := reopened.QueryRow(`SELECT id, provider_id, payload, created_at, updated_at FROM hostnames WHERE id = ?`, original.ID).Scan(
		&got.ID, &got.ProviderID, &got.Payload, &persistedCreated, &persistedUpdated,
	); err != nil {
		t.Fatalf("observe persisted hostname: %v", err)
	}
	if got.ID != updated.ID || got.ProviderID != updated.ProviderID || !bytesEqual(got.Payload, updated.Payload) {
		t.Fatalf("persisted hostname = %#v, want %#v", got, updated)
	}
	parsedCreated, err := time.Parse(time.RFC3339Nano, persistedCreated)
	if err != nil {
		t.Fatalf("parse persisted created_at %q: %v", persistedCreated, err)
	}
	parsedUpdated, err := time.Parse(time.RFC3339Nano, persistedUpdated)
	if err != nil {
		t.Fatalf("parse persisted updated_at %q: %v", persistedUpdated, err)
	}
	if !parsedCreated.Equal(updated.CreatedAt) {
		t.Fatalf("persisted created_at = %s, want %s (unchanged)", parsedCreated, updated.CreatedAt)
	}
	if !parsedUpdated.Equal(updated.UpdatedAt) {
		t.Fatalf("persisted updated_at = %s, want %s", parsedUpdated, updated.UpdatedAt)
	}
}

func TestCloudflareRepositoryUpdateHostnameNotFoundDoesNotMutate(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	input := certificate.Hostname{
		ID:         "hostname-update-missing",
		ProviderID: "provider-1",
		Payload:    []byte(`{"hostname":"missing.example.com"}`),
	}
	got, err := storecloudflare.NewRepository(db, runner).UpdateHostname(context.Background(), input)
	assertCode(t, err, derrors.CodeNotFound)
	assertPhase(t, err, "lookup")
	if !reflect.DeepEqual(got, certificate.Hostname{}) {
		t.Fatalf("not-found entity = %#v, want zero", got)
	}
	if runner.calls != 1 {
		t.Fatalf("not-found WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM hostnames WHERE id = ?`, input.ID).Scan(&count); err != nil {
		t.Fatalf("observe not-found row: %v", err)
	}
	if count != 0 {
		t.Fatalf("not-found row count = %d, want 0", count)
	}
}

func TestCloudflareRepositoryUpdateHostnameRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storecloudflare.NewRepository(db, runner)
	base := certificate.Hostname{ID: "id", ProviderID: "provider-1", Payload: []byte(`{"hostname":"h"}`)}
	cases := []struct {
		name   string
		mutate func(*certificate.Hostname)
	}{
		{"empty_id", func(h *certificate.Hostname) { h.ID = "" }},
		{"blank_id", func(h *certificate.Hostname) { h.ID = " \t" }},
		{"trimmed_id", func(h *certificate.Hostname) { h.ID = " id" }},
		{"empty_provider_id", func(h *certificate.Hostname) { h.ProviderID = "" }},
		{"blank_provider_id", func(h *certificate.Hostname) { h.ProviderID = "\n" }},
		{"trimmed_provider_id", func(h *certificate.Hostname) { h.ProviderID = "provider-1 " }},
		{"empty_payload", func(h *certificate.Hostname) { h.Payload = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := cloneHostname(base)
			tc.mutate(&candidate)
			_, err := repo.UpdateHostname(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestCloudflareRepositoryUpdateHostnameRejectsNilContextAndDependencies(t *testing.T) {
	valid := certificate.Hostname{ID: "id", ProviderID: "provider-1", Payload: []byte(`{"hostname":"h"}`)}

	// nil context fails validation before dependencies are touched.
	var nilRepo *storecloudflare.Repository
	if _, err := nilRepo.UpdateHostname(nil, valid); !errors.Is(err, derrors.ErrInvalid) {
		t.Fatalf("nil ctx error = %v, want invalid", err)
	}

	opened, _ := openCloudflareDB(t)
	defer opened.Close()

	// nil receiver, nil DB, and typed-nil/nil runner each map to unavailable.
	if _, err := nilRepo.UpdateHostname(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil-receiver error = %v, want unavailable", err)
	}
	var nilDB *sql.DB
	if _, err := storecloudflare.NewRepository(nilDB, nil).UpdateHostname(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	var typedNil *recordingRunner
	var runner storecloudflare.TxRunner = typedNil
	if _, err := storecloudflare.NewRepository(opened, runner).UpdateHostname(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storecloudflare.NewRepository(opened, nil).UpdateHostname(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestCloudflareRepositoryUpdateHostnameTransactionFailuresPreserveOriginalRow(t *testing.T) {
	for _, tc := range []struct {
		mode      string
		cause     error
		wantCause error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "callback", wantCause: sql.ErrTxDone, wantPhase: "update"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			db, _ := openCloudflareDB(t)
			defer db.Close()
			original := certificate.Hostname{
				ID:         "hostname-update-failure-" + tc.mode,
				ProviderID: "provider-original",
				Payload:    []byte(`{"hostname":"original.example.com"}`),
			}
			creator := storecloudflare.NewRepository(db, storecore.NewTransactor(db))
			created, err := creator.CreateHostname(context.Background(), original)
			if err != nil {
				t.Fatalf("CreateHostname() error = %v", err)
			}
			input := certificate.Hostname{
				ID:         original.ID,
				ProviderID: "provider-replacement",
				Payload:    []byte(`{"hostname":"replacement.example.com"}`),
			}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			got, err := storecloudflare.NewRepository(db, runner).UpdateHostname(context.Background(), input)
			wantCause := tc.wantCause
			if wantCause == nil {
				wantCause = tc.cause
			}
			assertCode(t, err, storecloudflare.CodeCloudflareRepoUpdateHostnameFailed)
			assertPhase(t, err, tc.wantPhase)
			if wantCause != nil && !errors.Is(err, wantCause) {
				t.Fatalf("%s UpdateHostname() error = %v, want cause %v", tc.mode, err, wantCause)
			}
			if !reflect.DeepEqual(got, certificate.Hostname{}) {
				t.Fatalf("%s failure entity = %#v, want zero", tc.mode, got)
			}
			if runner.calls != 1 {
				t.Fatalf("%s WithTx calls = %d, want 1", tc.mode, runner.calls)
			}
			var providerID string
			var stored []byte
			var rowCreated, rowUpdated string
			if err := db.QueryRow(`SELECT provider_id, payload, created_at, updated_at FROM hostnames WHERE id = ?`, original.ID).Scan(&providerID, &stored, &rowCreated, &rowUpdated); err != nil {
				t.Fatalf("observe %s row: %v", tc.mode, err)
			}
			if providerID != created.ProviderID || !bytesEqual(stored, created.Payload) {
				t.Fatalf("%s failure changed original row = (%q, %s), want (%q, %s)", tc.mode, providerID, stored, created.ProviderID, created.Payload)
			}
			persistedCreated, err := time.Parse(time.RFC3339Nano, rowCreated)
			if err != nil {
				t.Fatalf("parse %s created_at %q: %v", tc.mode, rowCreated, err)
			}
			persistedUpdated, err := time.Parse(time.RFC3339Nano, rowUpdated)
			if err != nil {
				t.Fatalf("parse %s updated_at %q: %v", tc.mode, rowUpdated, err)
			}
			if !persistedCreated.Equal(created.CreatedAt) || !persistedUpdated.Equal(created.UpdatedAt) {
				t.Fatalf("%s failure changed original timestamps = (%s, %s), want (%s, %s)", tc.mode, persistedCreated, persistedUpdated, created.CreatedAt, created.UpdatedAt)
			}
		})
	}
}

func TestCloudflareRepositoryListHostnamesReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()

	got, err := storecloudflare.NewRepository(db, nil).ListHostnames(context.Background(), certificate.HostnameFilter{})
	if err != nil {
		t.Fatalf("ListHostnames() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListHostnames() returned nil slice for empty table")
	}
	if len(got) != 0 {
		t.Fatalf("ListHostnames() length = %d, want 0", len(got))
	}
}

func TestCloudflareRepositoryListHostnamesReadsAllInIDOrderAfterReopen(t *testing.T) {
	db, path := openCloudflareDB(t)
	payloadZulu := []byte(`{"hostname":"zulu.example.com","ssl":"off"}`)
	payloadAlpha := []byte(`{"hostname":"alpha.example.com","ssl":"on"}`)
	inputs := []certificate.Hostname{
		{ID: "hostname-zulu", ProviderID: "provider-zulu", Payload: append([]byte(nil), payloadZulu...)},
		{ID: "hostname-alpha", ProviderID: "provider-alpha", Payload: append([]byte(nil), payloadAlpha...)},
	}
	creator := storecloudflare.NewRepository(db, storecore.NewTransactor(db))
	created := make([]certificate.Hostname, 0, len(inputs))
	for _, input := range inputs {
		got, err := creator.CreateHostname(context.Background(), input)
		if err != nil {
			t.Fatalf("CreateHostname(%q) error = %v", input.ID, err)
		}
		created = append(created, got)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()

	got, err := storecloudflare.NewRepository(reopened, nil).ListHostnames(context.Background(), certificate.HostnameFilter{})
	if err != nil {
		t.Fatalf("ListHostnames() error = %v", err)
	}
	want := []certificate.Hostname{created[1], created[0]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListHostnames() = %#v, want %#v (id ascending, fields/provider_id/payload/timestamps preserved)", got, want)
	}
	if got == nil {
		t.Fatal("ListHostnames() returned nil slice for non-empty table")
	}
}

func TestCloudflareRepositoryListHostnamesRejectsNilContextAndDependencies(t *testing.T) {
	db, _ := openCloudflareDB(t)
	defer db.Close()

	got, err := storecloudflare.NewRepository(db, nil).ListHostnames(nil, certificate.HostnameFilter{})
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if got != nil {
		t.Fatalf("nil-context ListHostnames() slice = %#v, want nil", got)
	}

	var nilRepo *storecloudflare.Repository
	got, err = nilRepo.ListHostnames(context.Background(), certificate.HostnameFilter{})
	assertCode(t, err, derrors.CodeUnavailable)
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-receiver ListHostnames() slice = %#v, want nil", got)
	}

	var nilDB *sql.DB
	got, err = storecloudflare.NewRepository(nilDB, nil).ListHostnames(context.Background(), certificate.HostnameFilter{})
	assertCode(t, err, derrors.CodeUnavailable)
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-DB ListHostnames() slice = %#v, want nil", got)
	}
}
