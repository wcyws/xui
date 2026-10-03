package nodes

import (
	"context"
	"log/slog"
	"net"
	"strconv"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// HostKeyCandidate is safe to show in the confirmation UI; key bytes remain internal.
type HostKeyCandidate struct {
	Endpoint    string `json:"endpoint"`
	Algorithm   string `json:"algorithm"`
	Fingerprint string `json:"fingerprint"`
}
type SSHTrust struct {
	Endpoint    *string `json:"endpoint"`
	Algorithm   string  `json:"algorithm"`
	Fingerprint string  `json:"fingerprint"`
	Version     string  `json:"version"`
	Confirmed   bool    `json:"confirmed"`
}
type SSHTrustRequired struct {
	NodeID   string           `json:"node_id"`
	Trusted  SSHTrust         `json:"trusted"`
	Observed HostKeyCandidate `json:"observed"`
}

func (*SSHTrustRequired) Error() string { return "SSH host key requires explicit confirmation" }

// SSHTrustSnapshot is one coherent Node/trust read, also used to authorize pool reuse.
// Key is the internal marshaled public key; this type is never a wire DTO.
type SSHTrustSnapshot struct {
	Endpoint      string
	CredentialID  string
	TrustEndpoint string
	Algorithm     string
	Key           string
	Version       string
	Confirmed     bool
}

func NodeEndpoint(n Node) string { return net.JoinHostPort(n.Host, strconv.Itoa(n.SSHPort)) }

type SSHTrustReader interface {
	ReadSSHTrust(context.Context, string) (SSHTrustSnapshot, error)
}

func (p *HostKeyProvider) ReadSSHTrust(ctx context.Context, id string) (SSHTrustSnapshot, error) {
	reader, ok := p.repository.(SSHTrustReader)
	if !ok {
		return SSHTrustSnapshot{}, derrors.New(derrors.CodeUnavailable, "SSH trust reader is unavailable")
	}
	return reader.ReadSSHTrust(ctx, id)
}

type ConfirmHostKeyInput struct {
	ExpectedVersion string `json:"expected_version"`
	Endpoint        string `json:"endpoint"`
	Algorithm       string `json:"algorithm"`
	Fingerprint     string `json:"fingerprint"`
}
type HostKeyConfirmation struct {
	NodeID  string   `json:"node_id"`
	Trusted SSHTrust `json:"trusted"`
}
type HostKeyConfirmerRepository interface {
	ConfirmHostKey(context.Context, HostKeyRecord, string) (SSHTrust, error)
}
type HostKeyObserver interface {
	ObserveHostKey(context.Context, string) (HostKeyRecord, error)
}
type HostKeyConfirmer struct {
	repository HostKeyConfirmerRepository
	observer   HostKeyObserver
	closer     NodeConnectionCloser
}

func NewHostKeyConfirmer(repo HostKeyConfirmerRepository, observer HostKeyObserver, closer NodeConnectionCloser) *HostKeyConfirmer {
	return &HostKeyConfirmer{repo, observer, closer}
}
func (s *HostKeyConfirmer) ConfirmHostKey(ctx context.Context, id string, input ConfirmHostKeyInput) (HostKeyConfirmation, error) {
	observed, err := s.observer.ObserveHostKey(ctx, id)
	if err != nil {
		return HostKeyConfirmation{}, err
	}
	if observed.Endpoint != input.Endpoint || observed.Algorithm != input.Algorithm || observed.Fingerprint != input.Fingerprint {
		return HostKeyConfirmation{}, derrors.New(derrors.CodeConflict, "SSH host key candidate changed; test SSH again")
	}
	trusted, err := s.repository.ConfirmHostKey(ctx, observed, input.ExpectedVersion)
	if err != nil {
		return HostKeyConfirmation{}, err
	}
	if err := s.closer.CloseConnection(id); err != nil {
		slog.WarnContext(ctx, "SSH trust saved; old connection close failed", "node_id", id)
	}
	slog.DebugContext(ctx, EventNodeHostKeyTrust, "node_id", id, "phase", "confirmed", "new_fingerprint", trusted.Fingerprint)
	return HostKeyConfirmation{NodeID: id, Trusted: trusted}, nil
}
