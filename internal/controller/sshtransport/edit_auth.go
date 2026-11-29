package sshtransport

import (
	"context"
	"errors"
	"net"
	"slices"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

type EditAuthTester struct {
	Manager     *ConnectionManager
	Credentials credentials.CredentialGetter
	OnReview    func(nodeID string, trust nodes.SSHTrustSnapshot, updatedAt time.Time, checks []nodes.EditAuthCheck)
}

func (t EditAuthTester) TestEditAuth(ctx context.Context, id string, input nodes.EditAuthInput) ([]nodes.EditAuthCheck, error) {
	m := t.Manager
	node, err := m.nodeRepository.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	changed := derrors.New(derrors.CodeConflict, "节点、凭据或主机信任已变化，请重读后复核")
	if input.Host != node.Host || input.Port != node.SSHPort || input.CredentialID != node.CredentialID {
		return nil, changed
	}

	trust, err := m.hostKeyProvider.ReadSSHTrust(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.TrustVersion != "" && t.OnReview != nil {
		t.OnReview(id, trust, input.CredentialUpdatedAt, nil)
	}
	if input.TrustVersion != "" && trust.Version != input.TrustVersion {
		return nil, changed
	}
	if trust.Endpoint != nodes.NodeEndpoint(node) || trust.CredentialID != node.CredentialID {
		return nil, changed
	}
	if trust.Version == "" {
		return nil, derrors.New(derrors.CodeConflict, "节点尚无主机信任记录，请先使用原 SSH 连接测试")
	}

	checkIdentity := func() error {
		current, err := m.hostKeyProvider.ReadSSHTrust(ctx, id)
		if err != nil {
			return err
		}
		if current != trust {
			return changed
		}
		credential, err := t.Credentials.Get(ctx, node.CredentialID)
		if err != nil {
			return err
		}
		if !credential.UpdatedAt.Equal(input.CredentialUpdatedAt) {
			return changed
		}
		return nil
	}
	if err := checkIdentity(); err != nil {
		return nil, err
	}
	auth, err := m.authResolver.ResolveAuth(ctx, credentials.CredentialRef{ID: node.CredentialID})
	if err != nil {
		return nil, err
	}
	defer clear(auth.PrivateKey)
	defer clear(auth.Password)

	verify := func(endpoint string, _ net.Addr, algorithm string, key []byte) error {
		if err := checkIdentity(); err != nil {
			return err
		}
		if err := m.hostKeyProvider.VerifyHostKey(ctx, id, endpoint, algorithm, key); err != nil {
			return err
		}
		if !trust.Confirmed || trust.TrustEndpoint != endpoint || trust.Key != string(key) {
			return changed
		}
		return nil
	}
	endpoint := Endpoint{Host: node.Host, Port: node.SSHPort, ConnectTimeout: m.connectTimeout}
	var checks []nodes.EditAuthCheck
	check := func(source string, material credentials.AuthMaterial) error {
		method := "password"
		if len(material.PrivateKey) > 0 {
			method = "publickey"
		}
		status, err := checkEditMethod(ctx, id, endpoint, material, method, verify, checkIdentity)
		if err == nil {
			checks = append(checks, nodes.EditAuthCheck{Source: source, Method: method, Status: status})
		}
		return err
	}
	if err := check("saved", auth); err != nil {
		return checks, err
	}
	if input.Password != "" {
		password := []byte(input.Password)
		defer clear(password)
		if err := check("provided", credentials.AuthMaterial{Username: auth.Username, Password: password}); err != nil {
			return checks, err
		}
	}
	if err := checkIdentity(); err != nil {
		return checks, err
	}
	if input.TrustVersion != "" && t.OnReview != nil {
		t.OnReview(id, trust, input.CredentialUpdatedAt, checks)
	}
	return checks, nil
}

func checkEditMethod(ctx context.Context, id string, endpoint Endpoint, auth credentials.AuthMaterial, method string, verify HostKeyVerifier, checkIdentity func() error) (string, error) {
	var identityErr error
	dialer := NewDialer(func(endpoint string, addr net.Addr, algorithm string, key []byte) error {
		identityErr = verify(endpoint, addr, algorithm, key)
		return identityErr
	})
	var observedMethods, offered, tried, partial bool
	dialer.authCallback = func(info *ssh.ClientAuthContext) (ssh.AuthMethod, error) {
		identityErr = checkIdentity()
		if identityErr != nil {
			return nil, identityErr
		}
		observedMethods = true
		offered = slices.Contains(info.AllowedMethods, method)
		tried = slices.Contains(info.TriedMethods, method)
		partial = slices.Contains(info.PartialSuccessMethods, method)
		if partial {
			return nil, errors.New("additional authentication required")
		}
		return nil, nil
	}
	dialCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	conn, err := dialer.Dial(dialCtx, endpoint, auth)
	if identityErr != nil {
		return "", identityErr
	}
	if err != nil {
		code, _ := derrors.CodeOf(err)
		cause := errors.Unwrap(err)
		switch {
		case code == CodeSSHConnect || code == CodeSSHDNS:
			return "unreachable", nil
		case partial:
			return "additional_auth_required", nil
		// x/crypto emits this terminal error only after exhausting methods.
		// Other handshake/transport failures do not establish rejection.
		case observedMethods && cause != nil && strings.HasPrefix(cause.Error(), "ssh: handshake failed: ssh: unable to authenticate, attempted methods "):
			if tried {
				return "rejected", nil
			}
			if !offered {
				return "not_offered", nil
			}
		}
		return "handshake_failed", nil
	}
	defer conn.Close()
	if !offered {
		return "not_required", nil
	}
	if err := checkIdentity(); err != nil {
		return "", err
	}
	result, err := runCommand(ctx, conn, id, "true", nil)
	if err != nil || result.ExitCode != 0 {
		return "command_failed", nil
	}
	return "verified", nil
}
