package nodes_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"log/slog"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

func TestHostKeyProviderFingerprintsAndEmitsOnlyCommittedChanges(t *testing.T) {
	keyOne, publicOne := generateHostKey(t)
	keyTwo, publicTwo := generateHostKey(t)
	logOutput := captureHostKeyLogs(t)
	repository := &hostKeyProviderRepository{
		observations: []nodes.HostKeyObservation{
			{Change: nodes.HostKeyFirstSeen},
			{Change: nodes.HostKeyUnchanged},
			{Change: nodes.HostKeyReplaced, PreviousFingerprint: ssh.FingerprintSHA256(publicOne)},
		},
	}
	provider := nodes.NewHostKeyProvider(repository)

	if err := provider.VerifyHostKey(context.Background(), "node-host-key", "node.example:22", publicOne.Type(), keyOne); err != nil {
		t.Fatalf("first VerifyHostKey() error = %v", err)
	}
	if err := provider.VerifyHostKey(context.Background(), "node-host-key", "node.example:22", publicOne.Type(), keyOne); err != nil {
		t.Fatalf("unchanged VerifyHostKey() error = %v", err)
	}
	if err := provider.VerifyHostKey(context.Background(), "node-host-key", "node.example:2222", publicTwo.Type(), keyTwo); err != nil {
		t.Fatalf("replacement VerifyHostKey() error = %v", err)
	}

	if len(repository.records) != 3 {
		t.Fatalf("repository calls = %d, want 3", len(repository.records))
	}
	if !bytes.Equal(repository.records[0].MarshaledPublicKey, keyOne) || repository.records[0].Fingerprint != ssh.FingerprintSHA256(publicOne) {
		t.Fatalf("first record = %#v, want complete key one and fingerprint", repository.records[0])
	}
	if !bytes.Equal(repository.records[1].MarshaledPublicKey, keyOne) || repository.records[1].Fingerprint != repository.records[0].Fingerprint {
		t.Fatalf("unchanged record = %#v, want same complete key and fingerprint", repository.records[1])
	}
	if !bytes.Equal(repository.records[2].MarshaledPublicKey, keyTwo) || repository.records[2].Fingerprint != ssh.FingerprintSHA256(publicTwo) {
		t.Fatalf("replacement record = %#v, want complete key two and fingerprint", repository.records[2])
	}

	if got := strings.Count(logOutput.String(), nodes.EventNodeHostKeyTrust); got != 2 {
		t.Fatalf("diagnostic event count = %d, want first and replacement only", got)
	}
	if !strings.Contains(logOutput.String(), "change=first_seen") || !strings.Contains(logOutput.String(), "change=replaced") {
		t.Fatalf("diagnostics = %q, want first_seen and replaced changes", logOutput.String())
	}
	if !strings.Contains(logOutput.String(), "endpoint=node.example:2222") || !strings.Contains(logOutput.String(), "old_fingerprint="+ssh.FingerprintSHA256(publicOne)) || !strings.Contains(logOutput.String(), "new_fingerprint="+ssh.FingerprintSHA256(publicTwo)) {
		t.Fatalf("replacement diagnostic = %q, want endpoint and old/new fingerprints", logOutput.String())
	}
	if !strings.Contains(logOutput.String(), "change=first_seen") || !strings.Contains(logOutput.String(), "old_fingerprint=\"\"") {
		t.Fatalf("first-seen diagnostic = %q, want stable empty old_fingerprint", logOutput.String())
	}
	for _, forbidden := range []string{"public_key", "marshaled", "credential", "private", "secret"} {
		if strings.Contains(strings.ToLower(logOutput.String()), forbidden) {
			t.Fatalf("diagnostic = %q, contains forbidden material label %q", logOutput.String(), forbidden)
		}
	}
}

func TestHostKeyProviderRejectsAlgorithmMismatchBeforeRepositoryAndEvent(t *testing.T) {
	key, publicKey := generateHostKey(t)
	repository := &hostKeyProviderRepository{}
	logOutput := captureHostKeyLogs(t)
	err := nodes.NewHostKeyProvider(repository).VerifyHostKey(context.Background(), "node-host-key", "node.example:22", "ssh-rsa", key)
	if err == nil {
		t.Fatal("algorithm mismatch error = nil, want invalid rejection")
	}
	if code, ok := derrors.CodeOf(err); !ok || code != derrors.CodeInvalid {
		t.Fatalf("algorithm mismatch code = %q (ok=%v), want %q; err=%v", code, ok, derrors.CodeInvalid, err)
	}
	if !errors.Is(err, derrors.ErrInvalid) {
		t.Fatalf("algorithm mismatch error = %v, want invalid cause", err)
	}
	if repository.calls != 0 {
		t.Fatalf("algorithm mismatch repository calls = %d, want 0", repository.calls)
	}
	if strings.Contains(logOutput.String(), nodes.EventNodeHostKeyTrust) {
		t.Fatalf("algorithm mismatch diagnostics = %q, want no event", logOutput.String())
	}
	if publicKey.Type() == "ssh-rsa" {
		t.Fatal("test key unexpectedly uses ssh-rsa")
	}
}

func TestHostKeyProviderRejectsInvalidContextMaterialAndRepositoryFailures(t *testing.T) {
	_, publicKey := generateHostKey(t)
	cause := errors.New("host-key repository failure")

	tests := []struct {
		name      string
		ctx       context.Context
		provider  *nodes.HostKeyProvider
		key       []byte
		wantCause error
		wantCode  derrors.Code
		wantCalls int
	}{
		{
			name:      "nil_context",
			ctx:       nil,
			provider:  nodes.NewHostKeyProvider(&hostKeyProviderRepository{}),
			key:       publicKey.Marshal(),
			wantCode:  derrors.CodeInvalid,
			wantCalls: 0,
		},
		{
			name:      "canceled_context",
			ctx:       canceledHostKeyContext(),
			provider:  nodes.NewHostKeyProvider(&hostKeyProviderRepository{}),
			key:       publicKey.Marshal(),
			wantCause: context.Canceled,
			wantCode:  nodes.CodeHostKeyProviderFailed,
			wantCalls: 0,
		},
		{
			name:      "invalid_key",
			ctx:       context.Background(),
			provider:  nodes.NewHostKeyProvider(&hostKeyProviderRepository{}),
			key:       []byte("not-an-ssh-public-key"),
			wantCode:  derrors.CodeInvalid,
			wantCalls: 0,
		},
		{
			name:      "repository_failure",
			ctx:       context.Background(),
			provider:  nodes.NewHostKeyProvider(&hostKeyProviderRepository{err: cause}),
			key:       publicKey.Marshal(),
			wantCause: cause,
			wantCalls: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repository := &hostKeyProviderRepository{}
			provider := tc.provider
			if tc.name == "repository_failure" {
				repository = &hostKeyProviderRepository{err: cause}
				provider = nodes.NewHostKeyProvider(repository)
			} else if tc.name == "nil_context" || tc.name == "canceled_context" || tc.name == "invalid_key" {
				repository = &hostKeyProviderRepository{}
				provider = nodes.NewHostKeyProvider(repository)
			}

			err := provider.VerifyHostKey(tc.ctx, "node-host-key", "node.example:22", publicKey.Type(), tc.key)
			if err == nil {
				t.Fatal("VerifyHostKey() error = nil, want rejection")
			}
			if tc.wantCode != "" {
				if code, ok := derrors.CodeOf(err); !ok || code != tc.wantCode {
					t.Fatalf("VerifyHostKey() code = %q (ok=%v), want %q; err=%v", code, ok, tc.wantCode, err)
				}
			}
			if tc.wantCause != nil && !errors.Is(err, tc.wantCause) {
				t.Fatalf("VerifyHostKey() error = %v, want cause %v", err, tc.wantCause)
			}
			if repository.calls != tc.wantCalls {
				t.Fatalf("repository calls = %d, want %d", repository.calls, tc.wantCalls)
			}
		})
	}

	var nilProvider *nodes.HostKeyProvider
	if err := nilProvider.VerifyHostKey(context.Background(), "node-host-key", "node.example:22", publicKey.Type(), publicKey.Marshal()); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil provider error = %v, want unavailable", err)
	}
}

type hostKeyProviderRepository struct {
	observations []nodes.HostKeyObservation
	records      []nodes.HostKeyRecord
	err          error
	calls        int
}

func (r *hostKeyProviderRepository) SaveHostKey(_ context.Context, record nodes.HostKeyRecord) (nodes.HostKeyObservation, error) {
	r.calls++
	r.records = append(r.records, nodes.HostKeyRecord{
		NodeID:             record.NodeID,
		Algorithm:          record.Algorithm,
		MarshaledPublicKey: append([]byte(nil), record.MarshaledPublicKey...),
		Fingerprint:        record.Fingerprint,
	})
	if r.err != nil {
		return nodes.HostKeyObservation{}, r.err
	}
	if len(r.observations) == 0 {
		return nodes.HostKeyObservation{Change: nodes.HostKeyUnchanged}, nil
	}
	observation := r.observations[0]
	r.observations = r.observations[1:]
	return observation, nil
}

func generateHostKey(t *testing.T) ([]byte, ssh.PublicKey) {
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

func canceledHostKeyContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func captureHostKeyLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	previous := slog.Default()
	output := new(bytes.Buffer)
	slog.SetDefault(slog.New(slog.NewTextHandler(output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return output
}
