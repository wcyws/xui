package sshtransport

import (
	"context"
	"errors"
	"net"

	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

// ObserveHostKey makes an uncached handshake and stops at the host-key callback,
// before authentication or commands. It never changes trust or publishes a connection.
func (m *ConnectionManager) ObserveHostKey(ctx context.Context, id string) (nodes.HostKeyRecord, error) {
	node, err := m.nodeRepository.Get(ctx, id)
	if err != nil {
		return nodes.HostKeyRecord{}, err
	}
	auth, err := m.authResolver.ResolveAuth(ctx, credentials.CredentialRef{ID: node.CredentialID})
	if err != nil {
		return nodes.HostKeyRecord{}, err
	}
	stop := errors.New("SSH host key observed")
	var observed nodes.HostKeyRecord
	dialer := NewDialer(func(endpoint string, _ net.Addr, algorithm string, key []byte) error {
		parsed, err := ssh.ParsePublicKey(key)
		if err != nil {
			return err
		}
		observed = nodes.HostKeyRecord{NodeID: id, Endpoint: endpoint, Algorithm: algorithm, MarshaledPublicKey: append([]byte(nil), key...), Fingerprint: ssh.FingerprintSHA256(parsed)}
		return stop
	})
	connection, err := dialer.Dial(ctx, Endpoint{Host: node.Host, Port: node.SSHPort, ConnectTimeout: m.connectTimeout}, auth)
	if connection != nil {
		_ = connection.Close()
	}
	if !errors.Is(err, stop) {
		return nodes.HostKeyRecord{}, err
	}
	return observed, nil
}
