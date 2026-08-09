package credentials_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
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

func TestCredentialRepositoryUpdateUsesRealCreateReopenAndGet(t *testing.T) {
	db, path := openComposedCredentialDB(t)
	repo := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	original := credentials.SSHCredential{
		ID:              "credential-update-real",
		Name:            "old-name",
		Kind:            credentials.CredentialKindPassword,
		Username:        "old-user",
		EncryptedSecret: []byte("old-ciphertext"),
		CreatedAt:       time.Unix(11, 12),
		UpdatedAt:       time.Unix(13, 14),
	}
	created, err := repo.Create(context.Background(), original)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	candidate := credentials.SSHCredential{
		ID:              original.ID,
		Name:            "new-name",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "new-user",
		EncryptedSecret: []byte("new-ciphertext"),
		CreatedAt:       time.Date(2001, 2, 3, 4, 5, 6, 7, time.FixedZone("caller", 3600)),
		UpdatedAt:       time.Date(2002, 3, 4, 5, 6, 7, 8, time.FixedZone("caller", -3600)),
	}
	candidateBefore := cloneCredential(candidate)
	updateRunner := &recordingRunner{db: db}
	updated, err := storecredentials.NewRepository(db, updateRunner).Update(context.Background(), candidate)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updateRunner.calls != 1 {
		t.Fatalf("successful Update() WithTx calls = %d, want 1", updateRunner.calls)
	}
	if !reflect.DeepEqual(candidate, candidateBefore) {
		t.Fatalf("Update() mutated input: got %#v want %#v", candidate, candidateBefore)
	}
	if updated.ID != original.ID || updated.Name != "new-name" || updated.Kind != credentials.CredentialKindPrivateKey || updated.Username != "new-user" {
		t.Fatalf("Update() entity fields = %#v, want updated fields with immutable ID", updated)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) || !updated.CreatedAt.Equal(created.CreatedAt.UTC()) {
		t.Fatalf("Update() CreatedAt = %s, want original %s in UTC", updated.CreatedAt, created.CreatedAt)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) || updated.UpdatedAt.Location() != time.UTC {
		t.Fatalf("Update() UpdatedAt = %s, want newer UTC time than %s", updated.UpdatedAt, created.UpdatedAt)
	}
	if updated.UpdatedAt.Equal(candidate.UpdatedAt) || updated.CreatedAt.Equal(candidate.CreatedAt) {
		t.Fatalf("Update() trusted caller timestamps: got (%s, %s)", updated.CreatedAt, updated.UpdatedAt)
	}
	if !bytes.Equal(updated.EncryptedSecret, []byte("new-ciphertext")) {
		t.Fatalf("Update() ciphertext = %q, want new ciphertext", updated.EncryptedSecret)
	}
	if &updated.EncryptedSecret[0] == &candidate.EncryptedSecret[0] {
		t.Fatal("Update() returned ciphertext shares caller backing array")
	}
	candidate.EncryptedSecret[0] = 'X'
	if !bytes.Equal(updated.EncryptedSecret, []byte("new-ciphertext")) {
		t.Fatalf("Update() returned ciphertext changed with caller mutation: %q", updated.EncryptedSecret)
	}
	updated.EncryptedSecret[0] = 'Y'

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	persisted, err := storecredentials.NewRepository(reopened, nil).Get(context.Background(), original.ID)
	if err != nil {
		t.Fatalf("Get() after reopen error = %v", err)
	}
	if persisted.ID != updated.ID || persisted.Name != updated.Name || persisted.Kind != updated.Kind || persisted.Username != updated.Username {
		t.Fatalf("persisted fields = %#v, want %#v", persisted, updated)
	}
	if !persisted.CreatedAt.Equal(updated.CreatedAt) || !persisted.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Fatalf("persisted timestamps = (%s, %s), want (%s, %s)", persisted.CreatedAt, persisted.UpdatedAt, updated.CreatedAt, updated.UpdatedAt)
	}
	if !bytes.Equal(persisted.EncryptedSecret, []byte("new-ciphertext")) {
		t.Fatalf("persisted ciphertext = %q, want original updated ciphertext", persisted.EncryptedSecret)
	}
}

func TestCredentialRepositoryUpdateNotFoundDoesNotCreate(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	input := credentials.SSHCredential{
		ID:              "credential-update-missing",
		Name:            "missing-name",
		Kind:            credentials.CredentialKindPassword,
		Username:        "missing-user",
		EncryptedSecret: []byte("missing-ciphertext"),
	}
	got, err := storecredentials.NewRepository(db, runner).Update(context.Background(), input)
	assertUpdateError(t, err, derrors.CodeNotFound, "lookup", input, sql.ErrNoRows)
	if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
		t.Fatalf("not-found entity = %#v, want zero", got)
	}
	if runner.calls != 1 {
		t.Fatalf("not-found WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ssh_credentials WHERE id = ?`, input.ID).Scan(&count); err != nil {
		t.Fatalf("observe not-found row: %v", err)
	}
	if count != 0 {
		t.Fatalf("not-found row count = %d, want 0", count)
	}
}

func TestCredentialRepositoryUpdateTransactionFailuresPreserveCauseAndOriginalRow(t *testing.T) {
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
			db, _ := openCredentialDB(t)
			defer db.Close()
			original := credentials.SSHCredential{
				ID:              "credential-update-failure-" + tc.mode,
				Name:            "original-name",
				Kind:            credentials.CredentialKindPassword,
				Username:        "original-user",
				EncryptedSecret: []byte("original-ciphertext"),
			}
			creator := storecredentials.NewRepository(db, storecore.NewTransactor(db))
			created, err := creator.Create(context.Background(), original)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			input := credentials.SSHCredential{
				ID:              original.ID,
				Name:            "replacement-name",
				Kind:            credentials.CredentialKindPrivateKey,
				Username:        "replacement-user",
				EncryptedSecret: []byte("replacement-ciphertext"),
			}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			got, err := storecredentials.NewRepository(db, runner).Update(context.Background(), input)
			wantCause := tc.wantCause
			if wantCause == nil {
				wantCause = tc.cause
			}
			assertUpdateError(t, err, storecredentials.CodeCredentialRepoUpdateFailed, tc.wantPhase, input, wantCause)
			if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
				t.Fatalf("%s failure entity = %#v, want zero", tc.mode, got)
			}
			if runner.calls != 1 {
				t.Fatalf("%s WithTx calls = %d, want 1", tc.mode, runner.calls)
			}
			preserved, err := storecredentials.NewRepository(db, nil).Get(context.Background(), original.ID)
			if err != nil {
				t.Fatalf("Get() after %s failure error = %v", tc.mode, err)
			}
			if preserved.ID != created.ID || preserved.Name != created.Name || preserved.Kind != created.Kind || preserved.Username != created.Username || !bytes.Equal(preserved.EncryptedSecret, created.EncryptedSecret) || !preserved.CreatedAt.Equal(created.CreatedAt) || !preserved.UpdatedAt.Equal(created.UpdatedAt) {
				t.Fatalf("%s failure changed original row = %#v, want %#v", tc.mode, preserved, created)
			}
		})
	}
}

func TestCredentialRepositoryUpdateDiagnosticsAndLoggingAreSecretFree(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	input := credentials.SSHCredential{
		ID:              "credential-update-diagnostics",
		Name:            "diagnostic-name",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "diagnostic-user",
		EncryptedSecret: []byte("diagnostic-ciphertext"),
		CreatedAt:       time.Date(2010, 1, 2, 3, 4, 5, 6, time.UTC),
		UpdatedAt:       time.Date(2011, 2, 3, 4, 5, 6, 7, time.UTC),
	}
	cause := errors.New("forced safe begin failure")
	_, err := storecredentials.NewRepository(db, &recordingRunner{db: db, mode: "begin", cause: cause}).Update(context.Background(), input)
	assertUpdateError(t, err, storecredentials.CodeCredentialRepoUpdateFailed, "begin", input, cause)
	for _, secret := range []string{
		input.Name,
		input.Username,
		string(input.EncryptedSecret),
		"plain-password",
		"-----BEGIN PRIVATE KEY-----",
		input.CreatedAt.Format(time.RFC3339Nano),
		input.UpdatedAt.Format(time.RFC3339Nano),
	} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("Update() error leaks credential material %q: %q", secret, err)
		}
	}

	created, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	var logs bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(previousLogger)
	updated := input
	updated.Name = "logged-update-name"
	updated.Username = "logged-update-user"
	updated.EncryptedSecret = []byte("logged-update-ciphertext")
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Update(context.Background(), updated); err != nil {
		t.Fatalf("Update() logging path error = %v", err)
	}
	if !strings.Contains(logs.String(), storecredentials.EventCredentialRepoUpdate) || !strings.Contains(logs.String(), "phase=commit") || !strings.Contains(logs.String(), "credential_id=credential-update-diagnostics") || !strings.Contains(logs.String(), "kind=private_key") {
		t.Fatalf("Update() log = %q, want safe event/phase/id/kind metadata", logs.String())
	}
	for _, secret := range []string{
		created.Name,
		created.Username,
		string(created.EncryptedSecret),
		updated.Name,
		updated.Username,
		string(updated.EncryptedSecret),
		"plain-password",
		"-----BEGIN PRIVATE KEY-----",
		input.CreatedAt.Format(time.RFC3339Nano),
		input.UpdatedAt.Format(time.RFC3339Nano),
	} {
		if strings.Contains(logs.String(), secret) {
			t.Fatalf("Update() log leaks credential material %q: %q", secret, logs.String())
		}
	}
	if _, err := db.Exec(`SELECT COUNT(*) FROM ssh_credentials WHERE id = ?`, input.ID); err != nil {
		t.Fatalf("caller-owned DB unusable after Update(): %v", err)
	}
}

func assertUpdateError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, input credentials.SSHCredential, cause error) {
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
	if domainErr.Op != "storecredentials.Repository.Update" {
		t.Fatalf("domain op = %q, want storecredentials.Repository.Update", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storecredentials.EventCredentialRepoUpdate},
		{Key: "phase", Value: wantPhase},
		{Key: "credential_id", Value: input.ID},
		{Key: "kind", Value: string(input.Kind)},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}
