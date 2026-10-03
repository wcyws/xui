package nodes_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"golang.org/x/crypto/ssh"
)

func TestRepositorySaveHostKeyPersistsComparesAcrossReopenAndReplacesAtomically(t *testing.T) {
	db, path := openNodeDB(t)
	credential := seedNodeListCredential(t, db, "credential-host-key")
	nodeRepository := storenodes.NewRepository(db, storecore.NewTransactor(db))
	if _, err := nodeRepository.Create(context.Background(), controllernodes.Node{
		ID:           "node-host-key",
		Alias:        "host-key",
		Host:         "node.example",
		SSHPort:      22,
		CredentialID: credential.ID,
	}); err != nil {
		t.Fatalf("seed node: %v", err)
	}

	keyOne, publicOne := generateStoredHostKey(t)
	keyTwo, publicTwo := generateStoredHostKey(t)
	provider := controllernodes.NewHostKeyProvider(nodeRepository)
	logOutput := captureStoredHostKeyLogs(t)
	if err := provider.VerifyHostKey(context.Background(), "node-host-key", "node.example:22", publicOne.Type(), keyOne); err != nil {
		t.Fatalf("first VerifyHostKey() error = %v", err)
	}

	first := readStoredHostKey(t, db, "node-host-key")
	if !bytes.Equal(first.publicKey, keyOne) || first.algorithm != publicOne.Type() || first.fingerprint != ssh.FingerprintSHA256(publicOne) {
		t.Fatalf("first persisted host key = %#v, want complete key one", first)
	}
	if first.firstSeenAt == "" || first.updatedAt == "" || first.firstSeenAt != first.updatedAt {
		t.Fatalf("first persisted timestamps = (%q, %q), want one timestamp", first.firstSeenAt, first.updatedAt)
	}
	firstSnapshot := first

	if err := provider.VerifyHostKey(context.Background(), "node-host-key", "node.example:22", publicOne.Type(), keyOne); err != nil {
		t.Fatalf("same-key VerifyHostKey() error = %v", err)
	}
	same := readStoredHostKey(t, db, "node-host-key")
	if !reflectStoredHostKeyEqual(same, firstSnapshot) {
		t.Fatalf("same-key persisted row = %#v, want unchanged %#v", same, firstSnapshot)
	}
	if got := strings.Count(logOutput.String(), storenodes.EventNodeHostKeyRepo); got != 0 {
		t.Fatalf("repository diagnostics = %d, want none", got)
	}
	if got := strings.Count(logOutput.String(), controllernodes.EventNodeHostKeyTrust); got != 1 {
		t.Fatalf("provider diagnostics after same key = %d, want one first-seen event", got)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := openReopenedNodeDB(path)
	if err != nil {
		t.Fatalf("reopen DB: %v", err)
	}
	defer reopened.Close()
	reopenedProvider := controllernodes.NewHostKeyProvider(storenodes.NewRepository(reopened, storecore.NewTransactor(reopened)))
	if err := reopenedProvider.VerifyHostKey(context.Background(), "node-host-key", "node.example:22", publicOne.Type(), keyOne); err != nil {
		t.Fatalf("reopened same-key VerifyHostKey() error = %v", err)
	}
	reopenedSnapshot := readStoredHostKey(t, reopened, "node-host-key")
	if !reflectStoredHostKeyEqual(reopenedSnapshot, firstSnapshot) {
		t.Fatalf("reopened same-key row = %#v, want %#v", reopenedSnapshot, firstSnapshot)
	}

	var challenge *controllernodes.SSHTrustRequired
	if err := reopenedProvider.VerifyHostKey(context.Background(), "node-host-key", "node.example:22", publicTwo.Type(), keyTwo); !errors.As(err, &challenge) {
		t.Fatalf("changed key must require confirmation: %v", err)
	}
	confirmedRepo := storenodes.NewRepository(reopened, storecore.NewTransactor(reopened))
	if _, err := confirmedRepo.ConfirmHostKey(context.Background(), controllernodes.HostKeyRecord{NodeID: "node-host-key", Endpoint: "node.example:22", Algorithm: publicTwo.Type(), MarshaledPublicKey: keyTwo, Fingerprint: ssh.FingerprintSHA256(publicTwo)}, challenge.Trusted.Version); err != nil {
		t.Fatal(err)
	}

	replaced := readStoredHostKey(t, reopened, "node-host-key")
	if !bytes.Equal(replaced.publicKey, keyTwo) || replaced.algorithm != publicTwo.Type() || replaced.fingerprint != ssh.FingerprintSHA256(publicTwo) {
		t.Fatalf("replacement persisted host key = %#v, want complete key two", replaced)
	}
	if replaced.firstSeenAt != firstSnapshot.firstSeenAt || replaced.updatedAt == firstSnapshot.updatedAt {
		t.Fatalf("replacement timestamps = (%q, %q), want first-seen preserved and update changed from (%q, %q)", replaced.firstSeenAt, replaced.updatedAt, firstSnapshot.firstSeenAt, firstSnapshot.updatedAt)
	}
	if got := strings.Count(logOutput.String(), controllernodes.EventNodeHostKeyTrust); got != 1 {
		t.Fatalf("ordinary provider diagnostics = %d, want only first-seen", got)
	}
}

func TestRepositorySaveHostKeyReturnsNodeNotFoundAndPreservesCommitFailure(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	credential := seedNodeListCredential(t, db, "credential-host-key-failure")
	if _, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), controllernodes.Node{
		ID:           "node-host-key-failure",
		Alias:        "host-key-failure",
		Host:         "failure.example",
		SSHPort:      22,
		CredentialID: credential.ID,
	}); err != nil {
		t.Fatalf("seed node: %v", err)
	}
	keyOne, publicOne := generateStoredHostKey(t)
	keyTwo, publicTwo := generateStoredHostKey(t)
	logOutput := captureStoredHostKeyLogs(t)
	provider := controllernodes.NewHostKeyProvider(storenodes.NewRepository(db, storecore.NewTransactor(db)))
	if err := provider.VerifyHostKey(context.Background(), "node-host-key-failure", "failure.example:22", publicOne.Type(), keyOne); err != nil {
		t.Fatalf("first VerifyHostKey() error = %v", err)
	}
	original := readStoredHostKey(t, db, "node-host-key-failure")

	missingProvider := controllernodes.NewHostKeyProvider(storenodes.NewRepository(db, storecore.NewTransactor(db)))
	_, missingPublic := generateStoredHostKey(t)
	err := missingProvider.VerifyHostKey(context.Background(), "node-host-key-missing", "missing.example:22", missingPublic.Type(), missingPublic.Marshal())
	if !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing-node VerifyHostKey() error = %v, want not-found with sql.ErrNoRows", err)
	}
	assertStoredHostKeyPhase(t, err, "node_lookup")

	cause := errors.New("forced host-key replacement commit failure")
	failingRepository := storenodes.NewRepository(db, &hostKeyCommitFailureRunner{db: db, cause: cause})
	_, err = failingRepository.ConfirmHostKey(context.Background(), controllernodes.HostKeyRecord{NodeID: "node-host-key-failure", Endpoint: "failure.example:22", Algorithm: publicTwo.Type(), MarshaledPublicKey: keyTwo, Fingerprint: ssh.FingerprintSHA256(publicTwo)}, "1")
	if err == nil || !errors.Is(err, cause) {
		t.Fatalf("replacement commit failure = %v, want preserved cause %v", err, cause)
	}
	preserved := readStoredHostKey(t, db, "node-host-key-failure")
	if !reflectStoredHostKeyEqual(preserved, original) {
		t.Fatalf("row after failed replacement = %#v, want old row %#v", preserved, original)
	}
	if got := strings.Count(logOutput.String(), controllernodes.EventNodeHostKeyTrust); got != 1 {
		t.Fatalf("events after failed replacement = %d, want only first-seen event", got)
	}
}

func TestRepositorySaveHostKeyPreservesReadAndWriteCauses(t *testing.T) {
	t.Run("read", func(t *testing.T) {
		db, _ := openNodeDB(t)
		defer db.Close()
		credential := seedNodeListCredential(t, db, "credential-host-key-read")
		if _, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), controllernodes.Node{
			ID:           "node-host-key-read",
			Alias:        "host-key-read",
			Host:         "read.example",
			SSHPort:      22,
			CredentialID: credential.ID,
		}); err != nil {
			t.Fatalf("seed node: %v", err)
		}
		if _, err := db.Exec(`DROP TABLE node_ssh_host_keys`); err != nil {
			t.Fatalf("drop host-key table: %v", err)
		}
		key, publicKey := generateStoredHostKey(t)
		err := controllernodes.NewHostKeyProvider(storenodes.NewRepository(db, storecore.NewTransactor(db))).VerifyHostKey(context.Background(), "node-host-key-read", "read.example:22", publicKey.Type(), key)
		if err == nil {
			t.Fatal("read failure error = nil, want rejection")
		}
		assertStoredHostKeyPhase(t, err, "read")
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) || domainErr.Err == nil || !strings.Contains(domainErr.Err.Error(), "no such table") {
			t.Fatalf("read failure = %v, want concrete sqlite cause", err)
		}
	})

	t.Run("write", func(t *testing.T) {
		db, _ := openNodeDB(t)
		defer db.Close()
		credential := seedNodeListCredential(t, db, "credential-host-key-write")
		if _, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), controllernodes.Node{
			ID:           "node-host-key-write",
			Alias:        "host-key-write",
			Host:         "write.example",
			SSHPort:      22,
			CredentialID: credential.ID,
		}); err != nil {
			t.Fatalf("seed node: %v", err)
		}
		if _, err := db.Exec(`
CREATE TRIGGER fail_node_host_key_insert
BEFORE INSERT ON node_ssh_host_keys
BEGIN
    SELECT RAISE(ABORT, 'forced host-key insert failure');
END`); err != nil {
			t.Fatalf("create write-failure trigger: %v", err)
		}
		key, publicKey := generateStoredHostKey(t)
		err := controllernodes.NewHostKeyProvider(storenodes.NewRepository(db, storecore.NewTransactor(db))).VerifyHostKey(context.Background(), "node-host-key-write", "write.example:22", publicKey.Type(), key)
		if err == nil {
			t.Fatal("write failure error = nil, want rejection")
		}
		assertStoredHostKeyPhase(t, err, "insert")
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) || domainErr.Err == nil || !strings.Contains(domainErr.Err.Error(), "forced host-key insert failure") {
			t.Fatalf("write failure = %v, want trigger cause", err)
		}
	})
}

func TestRepositorySaveHostKeyRejectsInvalidContextAndUnavailableDependencies(t *testing.T) {
	key, publicKey := generateStoredHostKey(t)
	input := controllernodes.HostKeyRecord{
		NodeID:             "node-host-key-invalid",
		Algorithm:          publicKey.Type(),
		MarshaledPublicKey: key,
		Fingerprint:        ssh.FingerprintSHA256(publicKey),
	}
	db, _ := openNodeDB(t)
	defer db.Close()
	repository := storenodes.NewRepository(db, storecore.NewTransactor(db))

	_, err := repository.SaveHostKey(nil, input)
	if !errors.Is(err, derrors.ErrInvalid) {
		t.Fatalf("nil-context SaveHostKey() error = %v, want invalid", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = repository.SaveHostKey(ctx, input)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled SaveHostKey() error = %v, want context.Canceled", err)
	}
	_, err = repository.SaveHostKey(context.Background(), controllernodes.HostKeyRecord{NodeID: input.NodeID})
	if !errors.Is(err, derrors.ErrInvalid) {
		t.Fatalf("invalid SaveHostKey() error = %v, want invalid", err)
	}

	var nilDB *sql.DB
	_, err = storenodes.NewRepository(nilDB, nil).SaveHostKey(context.Background(), input)
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil-DB SaveHostKey() error = %v, want unavailable", err)
	}
}

type storedHostKey struct {
	algorithm   string
	publicKey   []byte
	fingerprint string
	firstSeenAt string
	updatedAt   string
}

func readStoredHostKey(t *testing.T, db *sql.DB, nodeID string) storedHostKey {
	t.Helper()
	var got storedHostKey
	if err := db.QueryRow(`
SELECT algorithm, public_key, fingerprint, first_seen_at, updated_at
FROM node_ssh_host_keys
WHERE node_id = ?`, nodeID).Scan(&got.algorithm, &got.publicKey, &got.fingerprint, &got.firstSeenAt, &got.updatedAt); err != nil {
		t.Fatalf("read persisted host key: %v", err)
	}
	return got
}

func reflectStoredHostKeyEqual(left, right storedHostKey) bool {
	return left.algorithm == right.algorithm &&
		bytes.Equal(left.publicKey, right.publicKey) &&
		left.fingerprint == right.fingerprint &&
		left.firstSeenAt == right.firstSeenAt &&
		left.updatedAt == right.updatedAt
}

func generateStoredHostKey(t *testing.T) ([]byte, ssh.PublicKey) {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("ed25519.GenerateKey() error = %v", err)
	}
	publicKey, err := ssh.NewPublicKey(privateKey.Public())
	if err != nil {
		t.Fatalf("ssh.NewPublicKey() error = %v", err)
	}
	return publicKey.Marshal(), publicKey
}

func assertStoredHostKeyPhase(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want phase %q", want)
	}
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
	t.Fatalf("error context = %#v, missing phase %q", domainErr.Context, want)
}

type hostKeyCommitFailureRunner struct {
	db    *sql.DB
	cause error
}

func (r *hostKeyCommitFailureRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	_ = tx.Rollback()
	return r.cause
}

func captureStoredHostKeyLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	previous := slog.Default()
	output := new(bytes.Buffer)
	slog.SetDefault(slog.New(slog.NewTextHandler(output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return output
}
