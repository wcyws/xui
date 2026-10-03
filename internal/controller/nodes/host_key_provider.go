package nodes

import (
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"golang.org/x/crypto/ssh"
)

const (
	// EventNodeHostKeyTrust identifies a committed first-seen or replacement
	// host-key trust decision. The event contains only opaque node metadata and
	// fingerprints.
	EventNodeHostKeyTrust = "NODE_HOST_KEY_TRUSTED"
	// CodeHostKeyProviderFailed identifies provider failures after input
	// validation, including persistence failures returned by the repository.
	CodeHostKeyProviderFailed derrors.Code = "nodes.host_key_provider_failed"
	operationHostKeyVerify                 = "nodes.HostKeyProvider.VerifyHostKey"
)

// HostKeyChange describes the result of comparing one Node's persisted host
// key with the key supplied by the SSH callback.
type HostKeyChange string

const (
	HostKeyFirstSeen HostKeyChange = "first_seen"
	HostKeyUnchanged HostKeyChange = "unchanged"
	HostKeyReplaced  HostKeyChange = "replaced"
)

// HostKeyRecord is the complete host-key material passed from the provider to
// the Node repository. Repository-owned timestamps in this value are ignored.
type HostKeyRecord struct {
	NodeID             string
	Endpoint           string
	Algorithm          string
	MarshaledPublicKey []byte
	Fingerprint        string
}

// HostKeyObservation is the committed result returned by the repository.
// PreviousFingerprint is populated only for a replacement.
type HostKeyObservation struct {
	Change              HostKeyChange
	PreviousFingerprint string
}

// HostKeyRepository is the narrow persistence seam consumed by the provider.
// A successful call means the repository transaction has committed.
type HostKeyRepository interface {
	SaveHostKey(context.Context, HostKeyRecord) (HostKeyObservation, error)
}

// HostKeyProvider persists and verifies SSH host keys for one Node. It owns
// fingerprint calculation and post-commit diagnostics, but no database or
// transaction lifecycle.
type HostKeyProvider struct {
	repository HostKeyRepository
}

// NewHostKeyProvider binds the caller-owned Node host-key repository.
func NewHostKeyProvider(repository HostKeyRepository) *HostKeyProvider {
	return &HostKeyProvider{repository: repository}
}

// VerifyHostKey accepts a valid key after it is durably stored as the Node's
// first key. Changed or legacy trust requires explicit confirmation. An unchanged key is a
// read-only success. Diagnostic events are emitted only after the repository
// reports a committed write.
func (p *HostKeyProvider) VerifyHostKey(ctx context.Context, nodeID, endpoint, algorithm string, marshaledPublicKey []byte) error {
	if ctx == nil {
		return hostKeyProviderError(derrors.CodeInvalid, "host-key provider input is invalid", "context", nodeID, nil)
	}
	if err := ctx.Err(); err != nil {
		return hostKeyProviderError(CodeHostKeyProviderFailed, "host-key provider verification failed", "context", nodeID, err)
	}
	if !validHostKeyText(nodeID) || !validHostKeyText(endpoint) || !validHostKeyText(algorithm) {
		return hostKeyProviderError(derrors.CodeInvalid, "host-key provider input is invalid", "input", nodeID, nil)
	}
	publicKey, err := ssh.ParsePublicKey(marshaledPublicKey)
	if err != nil {
		return hostKeyProviderError(derrors.CodeInvalid, "host-key material is invalid", "key", nodeID, err)
	}
	if algorithm != publicKey.Type() {
		return hostKeyProviderError(derrors.CodeInvalid, "host-key algorithm does not match key material", "algorithm", nodeID, nil)
	}
	if p == nil || isNilHostKeyRepository(p.repository) {
		return hostKeyProviderError(derrors.CodeUnavailable, "host-key provider is unavailable", "dependencies", nodeID, nil)
	}

	record := HostKeyRecord{
		NodeID:             nodeID,
		Endpoint:           endpoint,
		Algorithm:          algorithm,
		MarshaledPublicKey: append([]byte(nil), marshaledPublicKey...),
		Fingerprint:        ssh.FingerprintSHA256(publicKey),
	}
	observation, err := p.repository.SaveHostKey(ctx, record)
	if err != nil {
		return err
	}

	switch observation.Change {
	case HostKeyFirstSeen, HostKeyReplaced:
		attrs := []any{
			"op", operationHostKeyVerify,
			"phase", "committed",
			"change", string(observation.Change),
			"node_id", nodeID,
			"endpoint", endpoint,
			"old_fingerprint", observation.PreviousFingerprint,
			"new_fingerprint", record.Fingerprint,
		}
		slog.DebugContext(ctx, EventNodeHostKeyTrust, attrs...)
	case HostKeyUnchanged:
		return nil
	default:
		return hostKeyProviderError(
			CodeHostKeyProviderFailed,
			"host-key repository returned an unknown change",
			"result",
			nodeID,
			errors.New("unknown host-key change"),
		)
	}
	return nil
}

func validHostKeyText(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}

func isNilHostKeyRepository(repository HostKeyRepository) bool {
	if repository == nil {
		return true
	}
	value := reflect.ValueOf(repository)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func hostKeyProviderError(code derrors.Code, message, phase, nodeID string, cause error) error {
	domainErr := derrors.New(code, message).
		WithOp(operationHostKeyVerify).
		WithContext(
			"event", EventNodeHostKeyTrust,
			"phase", phase,
			"node_id", nodeID,
		)
	if cause != nil {
		domainErr = domainErr.WithWrap(cause)
	}
	return domainErr
}
