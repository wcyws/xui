package security

import (
	"bytes"
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestGenerateRealityKeyPair(t *testing.T) {
	reader := bytes.NewReader(bytes.Repeat([]byte{255}, 33))
	pair, err := generateRealityKeyPair(reader)
	if err != nil || reader.Len() != 1 {
		t.Fatal("must consume exactly 32 random bytes", err)
	}
	private, err := base64.RawURLEncoding.DecodeString(pair.PrivateKey)
	if err != nil || len(private) != 32 || private[0] != 248 || private[31] != 127 {
		t.Fatal("private key encoding or clamp mismatch")
	}
	public, err := base64.RawURLEncoding.DecodeString(pair.PublicKey)
	key, keyErr := ecdh.X25519().NewPrivateKey(private)
	if err != nil || keyErr != nil || !bytes.Equal(public, key.PublicKey().Bytes()) {
		t.Fatal("public key does not match")
	}
	for _, value := range []string{pair.PrivateKey, pair.PublicKey} {
		if len(value) != 43 || strings.ContainsAny(value, "+/=") {
			t.Fatal("keys must use unpadded Raw URL Base64")
		}
	}
	if live, err := GenerateRealityKeyPair(); err != nil || live == (KeyPair{}) {
		t.Fatal("real generator failed", err)
	}
}

func TestGenerateRealityKeyPairRandomFailure(t *testing.T) {
	pair, err := generateRealityKeyPair(bytes.NewReader([]byte{1}))
	if pair != (KeyPair{}) || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal("random failure must return zero pair and original cause")
	}
}
