package security

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

// KeyPair contains matching Raw URL Base64 X25519 keys for REALITY.
type KeyPair struct {
	PrivateKey string
	PublicKey  string
}

// GenerateRealityKeyPair creates a pair in memory without saving or applying it.
func GenerateRealityKeyPair() (KeyPair, error) {
	return generateRealityKeyPair(rand.Reader)
}

func generateRealityKeyPair(reader io.Reader) (KeyPair, error) {
	private := make([]byte, 32)
	if _, err := io.ReadFull(reader, private); err != nil {
		return KeyPair{}, fmt.Errorf("generate REALITY key pair: %w", err)
	}
	private[0] &= 248
	private[31] &= 127
	private[31] |= 64
	key, err := ecdh.X25519().NewPrivateKey(private)
	if err != nil {
		return KeyPair{}, fmt.Errorf("derive REALITY public key: %w", err)
	}
	return KeyPair{
		PrivateKey: base64.RawURLEncoding.EncodeToString(private),
		PublicKey:  base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
	}, nil
}
