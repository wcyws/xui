package sshtransport

import (
	"context"
	"errors"
	"net"
	"slices"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

// NodeSession owns a fresh, non-pooled connection to the admitted identity.
// Keeping the password session alive permits recovery while another, key-only
// connection independently observes the post-reload authentication policy.
type NodeSession struct {
	*SSHConnection
	nodeID             string
	hostKeys           *nodes.HostKeyProvider
	checkCredential    func(context.Context) error
	Trust              nodes.SSHTrustSnapshot
	PasswordOffered    bool
	HostFingerprint    string
	UserKeyFingerprint string
}

func (s *NodeSession) Run(ctx context.Context, nodeID, command string, stdin []byte) (CommandResult, error) {
	if nodeID != s.nodeID {
		return CommandResult{}, errors.New("SSH session target differs")
	}
	current, err := s.hostKeys.ReadSSHTrust(ctx, nodeID)
	if err != nil {
		return CommandResult{}, err
	}
	if current != s.Trust {
		return CommandResult{}, derrors.New(derrors.CodeConflict, "saved node identity changed during onboarding")
	}
	if s.checkCredential != nil {
		if err := s.checkCredential(ctx); err != nil {
			return CommandResult{}, err
		}
	}
	return runCommand(ctx, s.SSHConnection, nodeID, command, stdin)
}

// OpenOnboardingSession authenticates only to the frozen Node endpoint. The
// first connection uses the supplied initial password. Subsequent connections
// read the per-Node private key from its original Credential and pin the
// trust version observed in the password connection before authenticating.
func (m *ConnectionManager) OpenOnboardingSession(ctx context.Context, node nodes.Node, password []byte, expected *nodes.SSHTrustSnapshot) (*NodeSession, error) {
	return m.openOnboarding(ctx, node, password, expected, nil, "")
}

// OpenBoundOnboardingSession uses the trust reviewed for this operation even
// for the first password connection. Each auth exchange and subsequent command
// checks the credential version that was admitted.
func (m *ConnectionManager) OpenBoundOnboardingSession(ctx context.Context, node nodes.Node, password []byte, expected nodes.SSHTrustSnapshot, checkCredential func(context.Context) error, fingerprint string) (*NodeSession, error) {
	return m.openOnboarding(ctx, node, password, &expected, checkCredential, fingerprint)
}

func (m *ConnectionManager) openOnboarding(ctx context.Context, node nodes.Node, password []byte, expected *nodes.SSHTrustSnapshot, checkCredential func(context.Context) error, fingerprint string) (*NodeSession, error) {
	var auth credentials.AuthMaterial
	var err error
	method := "password"
	var userFingerprint string
	if expected == nil || (checkCredential != nil && password != nil) {
		auth = credentials.AuthMaterial{Username: "root", Password: password}
	} else {
		method = "publickey"
		auth, err = m.authResolver.ResolveAuth(ctx, credentials.CredentialRef{ID: node.CredentialID})
		if err != nil {
			return nil, err
		}
		defer clear(auth.PrivateKey)
		defer clear(auth.Password)
		if auth.Username != "root" || len(auth.PrivateKey) == 0 {
			return nil, errors.New("onboarding private key changed")
		}
		signer, err := ssh.ParsePrivateKey(auth.PrivateKey)
		if err != nil {
			return nil, err
		}
		userFingerprint = ssh.FingerprintSHA256(signer.PublicKey())
		if fingerprint != "" && fingerprint != userFingerprint {
			return nil, derrors.New(derrors.CodeConflict, "接入专用钥已变化。")
		}
	}
	var verified nodes.SSHTrustSnapshot
	var hostFingerprint string
	dialer := NewDialer(func(endpoint string, _ net.Addr, algorithm string, key []byte) error {
		if err := m.hostKeyProvider.VerifyHostKey(ctx, node.ID, endpoint, algorithm, key); err != nil {
			return err
		}
		var err error
		verified, err = m.hostKeyProvider.ReadSSHTrust(ctx, node.ID)
		if err != nil {
			return err
		}
		parsed, err := ssh.ParsePublicKey(key)
		if err != nil {
			return err
		}
		hostFingerprint = ssh.FingerprintSHA256(parsed)
		if !verified.Confirmed || verified.Endpoint != nodes.NodeEndpoint(node) || verified.TrustEndpoint != verified.Endpoint ||
			verified.Key != string(key) || verified.CredentialID != node.CredentialID || (expected != nil && verified != *expected) {
			return derrors.New(derrors.CodeConflict, "onboarding target or trust changed")
		}
		return nil
	})
	var offered []string
	var canAuthenticate bool
	dialer.authCallback = func(info *ssh.ClientAuthContext) (ssh.AuthMethod, error) {
		if checkCredential != nil {
			if err := checkCredential(ctx); err != nil {
				return nil, err
			}
			current, err := m.hostKeyProvider.ReadSSHTrust(ctx, node.ID)
			if err != nil {
				return nil, err
			}
			if current != verified {
				return nil, derrors.New(derrors.CodeConflict, "接入目标身份已变化。")
			}
		}
		offered = info.AllowedMethods
		canAuthenticate = slices.Contains(offered, method) && !slices.Contains(info.TriedMethods, method)
		return nil, nil // the sole auth method configured by Dial
	}
	connection, err := dialer.Dial(ctx, Endpoint{Host: node.Host, Port: node.SSHPort, ConnectTimeout: m.connectTimeout}, auth)
	if err != nil {
		return nil, err
	}
	if !canAuthenticate {
		_ = connection.Close()
		return nil, errors.New("peer did not require the selected authentication method")
	}
	return &NodeSession{SSHConnection: connection, checkCredential: checkCredential, HostFingerprint: hostFingerprint, UserKeyFingerprint: userFingerprint, nodeID: node.ID, hostKeys: m.hostKeyProvider, Trust: verified,
		PasswordOffered: slices.Contains(offered, "password") || slices.Contains(offered, "keyboard-interactive")}, nil
}
