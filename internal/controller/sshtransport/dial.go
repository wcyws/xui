package sshtransport

import (
	"context"
	stderrors "errors"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	domainerrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/credentials"
	"golang.org/x/crypto/ssh"
)

const (
	operation = "sshtransport.Dial"

	phaseInput        = "input"
	phaseDependencies = "dependencies"

	// CodeSSHDNS identifies a resolver failure that occurred while the caller
	// context was still active.
	CodeSSHDNS domainerrors.Code = "SSH_DNS"
	// CodeSSHConnect identifies a TCP/connect failure or cancellation.
	CodeSSHConnect domainerrors.Code = "SSH_CONNECT"
	// CodeSSHAuth identifies SSH negotiation, host-key, authentication, signer,
	// or handshake cancellation failures.
	CodeSSHAuth domainerrors.Code = "SSH_AUTH"
)

// Endpoint is the exact network destination and TCP connect timeout for one
// SSH dial. Higher-level node, credential, pool, and command state do not
// cross this boundary.
type Endpoint struct {
	Host           string
	Port           int
	ConnectTimeout time.Duration
}

// HostKeyVerifier is the mandatory trust decision for the server host key.
type HostKeyVerifier func(
	hostPort string,
	remote net.Addr,
	algorithm string,
	marshaledKey []byte,
) error

type dialContextFunc func(context.Context, string, string) (net.Conn, error)

// Dialer owns the injected host-key trust decision. dialContext is intentionally
// unexported so production callers use net.Dialer.DialContext while focused
// package tests can deterministically inject DNS, connect, and handshake seams.
type Dialer struct {
	authCallback ssh.ClientAuthCallback
	verifier     HostKeyVerifier
	dialContext  dialContextFunc
}

// NewDialer constructs a Dialer with the mandatory host-key verifier.
func NewDialer(verify HostKeyVerifier) *Dialer {
	return &Dialer{verifier: verify}
}

// SSHConnection is the caller-owned authenticated SSH connection.
type SSHConnection struct {
	client    *ssh.Client
	closeOnce sync.Once
	closeErr  error
}

// Close releases the underlying SSH client at most once and returns the first
// close result to every caller. A nil connection is safe to close.
func (c *SSHConnection) Close() error {
	if c == nil {
		return nil
	}
	c.closeOnce.Do(func() {
		if c.client != nil {
			c.closeErr = c.client.Close()
		}
	})
	return c.closeErr
}

// Dial resolves, connects, authenticates, and returns one caller-owned SSH
// connection. The caller context covers DNS, TCP, and the SSH handshake.
func (d *Dialer) Dial(
	ctx context.Context,
	endpoint Endpoint,
	auth credentials.AuthMaterial,
) (*SSHConnection, error) {
	if err := validateInput(ctx, endpoint, auth); err != nil {
		return nil, err
	}
	if d == nil || d.verifier == nil {
		return nil, newDialError(
			domainerrors.CodeUnavailable,
			"SSH dial dependencies unavailable",
			stderrors.New("host-key verifier is required"),
			phaseDependencies,
			endpoint,
		)
	}

	authMethod, err := authenticationMethod(auth)
	if err != nil {
		return nil, newDialError(CodeSSHAuth, "SSH authentication failed", err, string(CodeSSHAuth), endpoint)
	}

	address := net.JoinHostPort(endpoint.Host, strconv.Itoa(endpoint.Port))
	raw, err := d.dialRaw(ctx, endpoint, address)
	if err != nil {
		if raw != nil {
			_ = raw.Close()
		}
		return nil, classifyDialError(ctx, endpoint, err)
	}
	if raw == nil {
		return nil, classifyDialError(ctx, endpoint, stderrors.New("dial returned nil connection"))
	}

	ownedRaw := true
	defer func() {
		if ownedRaw {
			_ = raw.Close()
		}
	}()

	var verifierErr error
	config := &ssh.ClientConfig{
		AuthCallback: d.authCallback,
		User:         auth.Username,
		Auth:         []ssh.AuthMethod{authMethod},
		HostKeyCallback: func(hostPort string, remote net.Addr, key ssh.PublicKey) error {
			if key == nil {
				verifierErr = stderrors.New("server host key is missing")
				return verifierErr
			}
			verifierErr = d.verifier(hostPort, remote, key.Type(), key.Marshal())
			return verifierErr
		},
	}

	stopWatcher := make(chan struct{})
	watcherStopped := make(chan struct{})
	go watchHandshakeContext(ctx, raw, stopWatcher, watcherStopped)

	sshConn, chans, requests, err := ssh.NewClientConn(raw, address, config)
	close(stopWatcher)
	<-watcherStopped

	if err != nil {
		cause := err
		if verifierErr != nil {
			cause = verifierErr
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			cause = ctxErr
		}
		return nil, newDialError(CodeSSHAuth, "SSH authentication failed", cause, string(CodeSSHAuth), endpoint)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		_ = sshConn.Close()
		return nil, newDialError(CodeSSHAuth, "SSH authentication failed", ctxErr, string(CodeSSHAuth), endpoint)
	}

	client := ssh.NewClient(sshConn, chans, requests)
	ownedRaw = false
	if ctxErr := ctx.Err(); ctxErr != nil {
		_ = client.Close()
		return nil, newDialError(CodeSSHAuth, "SSH authentication failed", ctxErr, string(CodeSSHAuth), endpoint)
	}
	return &SSHConnection{client: client}, nil
}

func validateInput(
	ctx context.Context,
	endpoint Endpoint,
	auth credentials.AuthMaterial,
) error {
	if ctx == nil {
		return newDialError(
			domainerrors.CodeInvalid,
			"invalid SSH dial input",
			stderrors.New("context is required"),
			phaseInput,
			endpoint,
		)
	}
	if endpoint.Host == "" || strings.TrimSpace(endpoint.Host) != endpoint.Host {
		return newDialError(
			domainerrors.CodeInvalid,
			"invalid SSH dial input",
			stderrors.New("host is invalid"),
			phaseInput,
			endpoint,
		)
	}
	if endpoint.Port < 1 || endpoint.Port > 65535 {
		return newDialError(
			domainerrors.CodeInvalid,
			"invalid SSH dial input",
			stderrors.New("port is invalid"),
			phaseInput,
			endpoint,
		)
	}
	if endpoint.ConnectTimeout <= 0 {
		return newDialError(
			domainerrors.CodeInvalid,
			"invalid SSH dial input",
			stderrors.New("connect timeout is invalid"),
			phaseInput,
			endpoint,
		)
	}
	if auth.Username == "" || strings.TrimSpace(auth.Username) != auth.Username {
		return newDialError(
			domainerrors.CodeInvalid,
			"invalid SSH dial input",
			stderrors.New("username is invalid"),
			phaseInput,
			endpoint,
		)
	}
	passwordSet := len(auth.Password) > 0
	privateKeySet := len(auth.PrivateKey) > 0
	if passwordSet == privateKeySet {
		return newDialError(
			domainerrors.CodeInvalid,
			"invalid SSH dial input",
			stderrors.New("exactly one authentication material is required"),
			phaseInput,
			endpoint,
		)
	}
	return nil
}

func authenticationMethod(auth credentials.AuthMaterial) (ssh.AuthMethod, error) {
	if len(auth.Password) > 0 {
		return ssh.Password(string(auth.Password)), nil
	}
	signer, err := ssh.ParsePrivateKey(auth.PrivateKey)
	if err != nil {
		return nil, err
	}
	return ssh.PublicKeys(signer), nil
}

func (d *Dialer) dialRaw(ctx context.Context, endpoint Endpoint, address string) (net.Conn, error) {
	if d.dialContext != nil {
		return d.dialContext(ctx, "tcp", address)
	}
	netDialer := net.Dialer{Timeout: endpoint.ConnectTimeout}
	return netDialer.DialContext(ctx, "tcp", address)
}

func classifyDialError(ctx context.Context, endpoint Endpoint, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return newDialError(CodeSSHConnect, "SSH connection failed", ctxErr, string(CodeSSHConnect), endpoint)
	}
	var dnsErr *net.DNSError
	if stderrors.As(err, &dnsErr) {
		return newDialError(CodeSSHDNS, "SSH DNS resolution failed", err, string(CodeSSHDNS), endpoint)
	}
	return newDialError(CodeSSHConnect, "SSH connection failed", err, string(CodeSSHConnect), endpoint)
}

func newDialError(
	code domainerrors.Code,
	message string,
	cause error,
	phase string,
	endpoint Endpoint,
) *domainerrors.DomainError {
	return &domainerrors.DomainError{
		Code:    code,
		Message: message,
		Op:      operation,
		Context: []domainerrors.KeyValue{
			{Key: "event", Value: "SSH_DIAL"},
			{Key: "phase", Value: phase},
			{Key: "host", Value: endpoint.Host},
			{Key: "port", Value: strconv.Itoa(endpoint.Port)},
		},
		Err: cause,
	}
}

func watchHandshakeContext(ctx context.Context, raw net.Conn, stop <-chan struct{}, stopped chan<- struct{}) {
	defer close(stopped)
	select {
	case <-ctx.Done():
		_ = raw.Close()
	case <-stop:
	}
}
