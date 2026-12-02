package sshtransport

import (
	"bytes"
	"context"
	"encoding/pem"
	"errors"
	"sync/atomic"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

func TestOnboardingIndependentAuthenticationAndChangedHost(t *testing.T) {
	ctx := context.Background()
	private := fixturePrivateKey(0x72)
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	var passwords, keys atomic.Int32
	server := startManagerSSHServer(t, nil, func(c *ssh.ServerConfig) {
		c.PasswordCallback = func(meta ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
			passwords.Add(1)
			if meta.User() != "root" || string(p) != "initial" {
				return nil, errors.New("password rejected")
			}
			return nil, nil
		}
		c.PublicKeyCallback = func(meta ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
			keys.Add(1)
			if meta.User() != "root" || !bytes.Equal(k.Marshal(), signer.PublicKey().Marshal()) {
				return nil, errors.New("key rejected")
			}
			return nil, nil
		}
	})
	db, node, manager := newRealManager(t, server, "first-node")
	defer manager.Close()
	codec := credentials.NewSecretCodec(bytes.Repeat([]byte{0x42}, 32)).Value()
	block, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		t.Fatal(err)
	}
	secret := codec.Encode(pem.EncodeToMemory(block)).Value()
	if _, err = db.Exec("UPDATE ssh_credentials SET username='root',kind='private_key',encrypted_secret=? WHERE id=?", secret, node.CredentialID); err != nil {
		t.Fatal(err)
	}
	first, err := manager.OpenOnboardingSession(ctx, node, []byte("initial"), nil, "")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	for range 2 {
		session, err := manager.OpenOnboardingSession(ctx, node, nil, &first.Trust, "")
		if err != nil {
			t.Fatal(err)
		}
		if !session.PasswordOffered {
			t.Fatal("independent handshake missed server password method")
		}
		_ = session.Close()
	}
	if passwords.Load() != 1 || keys.Load() != 2 {
		t.Fatalf("authentication counts = %d password, %d key", passwords.Load(), keys.Load())
	}
	// Stand in for the saved trust of a different original peer. A password
	// supplied to this changed endpoint must never reach its auth callback.
	if _, err = db.Exec("UPDATE node_ssh_host_keys SET public_key=?, fingerprint=? WHERE node_id=?", signer.PublicKey().Marshal(), ssh.FingerprintSHA256(signer.PublicKey()), node.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Run(ctx, node.ID, "true", nil); err == nil {
		t.Fatal("original session ran a command after saved trust changed")
	} else if code, _ := derrors.CodeOf(err); code != derrors.CodeConflict {
		t.Fatalf("expected identity conflict before remote command, got %v", err)
	}
	_, err = manager.OpenOnboardingSession(ctx, node, []byte("initial"), nil, "")
	var challenge *nodes.SSHTrustRequired
	if !errors.As(err, &challenge) || passwords.Load() != 1 || challenge.Trusted.Version != "1" || challenge.Observed.Endpoint != nodes.NodeEndpoint(node) {
		t.Fatalf("changed peer must stop before password at original CAS, error=%v calls=%d", err, passwords.Load())
	}
}
