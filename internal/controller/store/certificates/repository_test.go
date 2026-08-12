package certificates_test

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
	certmodel "github.com/wcyws/xui/internal/controller/certificates"
	storecertificates "github.com/wcyws/xui/internal/controller/store/certificates"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	certmigrations "github.com/wcyws/xui/migrations/controller/certificates"
)

func TestCertificateRepositoryCreateProfilePersistsOpaquePayloadAfterReopen(t *testing.T) {
	db, path := openCertificateDB(t)
	payload := []byte(`{"hostname":"app.example.com","ca":"letsencrypt","mode":"dns","path":"/etc/xui"}`)
	input := certmodel.CertificateProfile{
		ID:        "profile-1",
		Name:      "primary",
		Payload:   append([]byte(nil), payload...),
		CreatedAt: time.Unix(7, 8),
		UpdatedAt: time.Unix(9, 10),
	}
	inputBefore := cloneProfile(input)
	repo := storecertificates.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.CreateProfile(context.Background(), input)
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("CreateProfile() mutated input: got %#v want %#v", input, inputBefore)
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
	var got certmodel.CertificateProfile
	var createdAt, updatedAt string
	if err := reopened.QueryRow(`SELECT id, name, payload, created_at, updated_at FROM certificate_profiles WHERE id = ?`, input.ID).Scan(
		&got.ID, &got.Name, &got.Payload, &createdAt, &updatedAt,
	); err != nil {
		t.Fatalf("observe persisted profile: %v", err)
	}
	if got.ID != input.ID || got.Name != input.Name || !bytesEqual(got.Payload, payload) {
		t.Fatalf("persisted profile = %#v, want input fields/payload", got)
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

func TestCertificateRepositoryCreateProfileDuplicateDoesNotOverwrite(t *testing.T) {
	db, _ := openCertificateDB(t)
	defer db.Close()
	first := certmodel.CertificateProfile{ID: "duplicate-id", Name: "old", Payload: []byte(`{"hostname":"old.example.com"}`)}
	firstRunner := &recordingRunner{db: db}
	firstRepo := storecertificates.NewRepository(db, firstRunner)
	if _, err := firstRepo.CreateProfile(context.Background(), first); err != nil {
		t.Fatalf("first CreateProfile() error = %v", err)
	}
	if firstRunner.calls != 1 {
		t.Fatalf("successful WithTx calls = %d, want 1", firstRunner.calls)
	}
	second := first
	second.Name = "new"
	second.Payload = []byte(`{"hostname":"new.example.com"}`)
	secondRunner := &recordingRunner{db: db}
	secondRepo := storecertificates.NewRepository(db, secondRunner)
	created, err := secondRepo.CreateProfile(context.Background(), second)
	if secondRunner.calls != 1 {
		t.Fatalf("duplicate WithTx calls = %d, want 1", secondRunner.calls)
	}
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate CreateProfile() error = %v, want conflict", err)
	}
	if !reflect.DeepEqual(created, certmodel.CertificateProfile{}) {
		t.Fatalf("duplicate result = %#v, want zero entity", created)
	}
	var name string
	var stored []byte
	if err := db.QueryRow(`SELECT name, payload FROM certificate_profiles WHERE id = ?`, first.ID).Scan(&name, &stored); err != nil {
		t.Fatalf("observe duplicate row: %v", err)
	}
	if name != first.Name || !bytesEqual(stored, first.Payload) {
		t.Fatalf("duplicate row = (%q, %s), want original", name, stored)
	}
}

func TestCertificateRepositoryCreateProfileRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openCertificateDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storecertificates.NewRepository(db, runner)
	base := certmodel.CertificateProfile{ID: "id", Name: "name", Payload: []byte(`{"hostname":"h"}`)}
	cases := []struct {
		name   string
		mutate func(*certmodel.CertificateProfile)
	}{
		{"empty_id", func(p *certmodel.CertificateProfile) { p.ID = "" }},
		{"blank_id", func(p *certmodel.CertificateProfile) { p.ID = " \t" }},
		{"trimmed_id", func(p *certmodel.CertificateProfile) { p.ID = " id" }},
		{"empty_name", func(p *certmodel.CertificateProfile) { p.Name = "" }},
		{"blank_name", func(p *certmodel.CertificateProfile) { p.Name = "\n" }},
		{"trimmed_name", func(p *certmodel.CertificateProfile) { p.Name = "name " }},
		{"empty_payload", func(p *certmodel.CertificateProfile) { p.Payload = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := cloneProfile(base)
			tc.mutate(&candidate)
			_, err := repo.CreateProfile(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestCertificateRepositoryCreateProfileRejectsNilContextAndDependencies(t *testing.T) {
	valid := certmodel.CertificateProfile{ID: "id", Name: "name", Payload: []byte(`{"hostname":"h"}`)}

	// nil context fails validation before dependencies are touched.
	var nilRepo *storecertificates.Repository
	if _, err := nilRepo.CreateProfile(nil, valid); !errors.Is(err, derrors.ErrInvalid) {
		t.Fatalf("nil ctx error = %v, want invalid", err)
	}

	opened, _ := openCertificateDB(t)
	defer opened.Close()

	// nil receiver, nil DB, and typed-nil/nil runner each map to unavailable.
	if _, err := nilRepo.CreateProfile(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil-receiver error = %v, want unavailable", err)
	}
	var nilDB *sql.DB
	if _, err := storecertificates.NewRepository(nilDB, nil).CreateProfile(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	var typedNil *recordingRunner
	var runner storecertificates.TxRunner = typedNil
	if _, err := storecertificates.NewRepository(opened, runner).CreateProfile(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storecertificates.NewRepository(opened, nil).CreateProfile(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestCertificateRepositoryCreateProfileMapsTransactionFailuresAndPreservesCause(t *testing.T) {
	db, _ := openCertificateDB(t)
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
			valid := certmodel.CertificateProfile{ID: "failure-" + tc.mode, Name: "name", Payload: []byte(`{"hostname":"secret.example.com"}`)}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storecertificates.NewRepository(db, runner)
			_, err := repo.CreateProfile(context.Background(), valid)
			assertCode(t, err, storecertificates.CodeCertificateRepoCreateProfileFailed)
			if tc.mode == "callback" {
				if !errors.Is(err, sql.ErrTxDone) {
					t.Fatalf("callback CreateProfile() error = %v, want sql.ErrTxDone cause", err)
				}
			} else if !errors.Is(err, tc.cause) {
				t.Fatalf("%s CreateProfile() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			assertPhase(t, err, tc.wantPhase)
			if strings.Contains(err.Error(), "secret.example.com") {
				t.Fatalf("%s error leaks payload: %q", tc.mode, err)
			}
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM certificate_profiles WHERE id = ?`, valid.ID).Scan(&count); err != nil {
				t.Fatalf("observe %s row: %v", tc.mode, err)
			}
			if count != 0 {
				t.Fatalf("%s failure left %d rows, want 0", tc.mode, count)
			}
		})
	}
}

func TestCertificateRepositoryListProfilesReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openCertificateDB(t)
	defer db.Close()

	got, err := storecertificates.NewRepository(db, nil).ListProfiles(context.Background(), certmodel.CertificateProfileFilter{})
	if err != nil {
		t.Fatalf("ListProfiles() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListProfiles() returned nil slice for empty table")
	}
	if len(got) != 0 {
		t.Fatalf("ListProfiles() length = %d, want 0", len(got))
	}
}

func TestCertificateRepositoryListProfilesReadsAllInIDOrderAfterReopen(t *testing.T) {
	db, path := openCertificateDB(t)
	payloadZulu := []byte(`{"hostname":"zulu.example.com","ca":"letsencrypt"}`)
	payloadAlpha := []byte(`{"hostname":"alpha.example.com","ca":"zero"}`)
	inputs := []certmodel.CertificateProfile{
		{ID: "profile-zulu", Name: "zulu", Payload: append([]byte(nil), payloadZulu...)},
		{ID: "profile-alpha", Name: "alpha", Payload: append([]byte(nil), payloadAlpha...)},
	}
	creator := storecertificates.NewRepository(db, storecore.NewTransactor(db))
	created := make([]certmodel.CertificateProfile, 0, len(inputs))
	for _, input := range inputs {
		got, err := creator.CreateProfile(context.Background(), input)
		if err != nil {
			t.Fatalf("CreateProfile(%q) error = %v", input.ID, err)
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

	got, err := storecertificates.NewRepository(reopened, nil).ListProfiles(context.Background(), certmodel.CertificateProfileFilter{})
	if err != nil {
		t.Fatalf("ListProfiles() error = %v", err)
	}
	want := []certmodel.CertificateProfile{created[1], created[0]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListProfiles() = %#v, want %#v (id ascending, fields/payload/timestamps preserved)", got, want)
	}
	if got == nil {
		t.Fatal("ListProfiles() returned nil slice for non-empty table")
	}
}

func TestCertificateRepositoryListProfilesRejectsNilContextAndDependencies(t *testing.T) {
	db, _ := openCertificateDB(t)
	defer db.Close()

	got, err := storecertificates.NewRepository(db, nil).ListProfiles(nil, certmodel.CertificateProfileFilter{})
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if got != nil {
		t.Fatalf("nil-context ListProfiles() slice = %#v, want nil", got)
	}

	var nilRepo *storecertificates.Repository
	got, err = nilRepo.ListProfiles(context.Background(), certmodel.CertificateProfileFilter{})
	assertCode(t, err, derrors.CodeUnavailable)
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-receiver ListProfiles() slice = %#v, want nil", got)
	}

	var nilDB *sql.DB
	got, err = storecertificates.NewRepository(nilDB, nil).ListProfiles(context.Background(), certmodel.CertificateProfileFilter{})
	assertCode(t, err, derrors.CodeUnavailable)
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-DB ListProfiles() slice = %#v, want nil", got)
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

func openCertificateDB(t *testing.T) (*sql.DB, string) {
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

func cloneProfile(input certmodel.CertificateProfile) certmodel.CertificateProfile {
	input.Payload = append([]byte(nil), input.Payload...)
	return input
}

func bytesEqual(left, right []byte) bool {
	return reflect.DeepEqual(left, right)
}

var _ storecertificates.TxRunner = (*recordingRunner)(nil)
