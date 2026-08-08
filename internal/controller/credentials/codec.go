// Package credentials contains the PM02 credential/auth boundary.
package credentials

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
)

const (
	codecVersion    byte = 1
	codecHeaderSize      = 1
	codecKeySize         = 32

	// CodeSecretCodecInvalidKey identifies an unusable codec key or zero-value
	// SecretCodec. Its messages never contain key material.
	CodeSecretCodecInvalidKey derrors.Code = "credentials.secret_codec_invalid_key"
	// CodeSecretEncode identifies a failed Encode operation.
	CodeSecretEncode derrors.Code = "credentials.secret_encode"
	// CodeSecretDecode identifies a failed Decode operation, including an
	// authentication failure caused by a wrong key or tampered stored value.
	CodeSecretDecode derrors.Code = "credentials.secret_decode"
)

// SecretCodec encrypts credential secrets with AES-256-GCM. The zero value is
// safe to call but unusable; construct a codec with NewSecretCodec.
type SecretCodec struct {
	aead cipher.AEAD
}

// NewSecretCodec constructs an authenticated secret codec from a 32-byte
// AES-256 key. The key is copied into the crypto implementation and is never
// included in a returned error.
func NewSecretCodec(key []byte) result.Result[SecretCodec] {
	if len(key) != codecKeySize {
		return result.Err[SecretCodec](secretCodecError(
			CodeSecretCodecInvalidKey,
			"NewSecretCodec",
			"secret codec key must be 32 bytes",
		))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return result.Err[SecretCodec](secretCodecError(
			CodeSecretCodecInvalidKey,
			"NewSecretCodec",
			"secret codec key is invalid",
		))
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return result.Err[SecretCodec](secretCodecError(
			CodeSecretCodecInvalidKey,
			"NewSecretCodec",
			"secret codec could not be initialized",
		))
	}
	return result.Ok(SecretCodec{aead: aead})
}

// Encode encrypts a non-empty plaintext secret. The result is a version byte,
// a fresh random GCM nonce, and the authenticated ciphertext/tag. Plaintext
// input is not mutated.
func (c SecretCodec) Encode(plain []byte) result.Result[[]byte] {
	if c.aead == nil {
		return result.Err[[]byte](secretCodecError(
			CodeSecretCodecInvalidKey,
			"SecretCodec.Encode",
			"secret codec is not initialized",
		))
	}
	if len(plain) == 0 {
		return result.Err[[]byte](secretCodecError(
			CodeSecretEncode,
			"SecretCodec.Encode",
			"secret plaintext must not be empty",
		))
	}

	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return result.Err[[]byte](secretCodecError(
			CodeSecretEncode,
			"SecretCodec.Encode",
			"secret encryption failed",
		))
	}

	stored := make([]byte, codecHeaderSize+len(nonce))
	stored[0] = codecVersion
	copy(stored[codecHeaderSize:], nonce)
	stored = c.aead.Seal(stored, nonce, plain, nil)
	return result.Ok(stored)
}

// Decode authenticates and decrypts a stored secret. Any malformed, truncated,
// wrong-key, or tampered value returns the same stable domain error and does
// not expose secret bytes.
func (c SecretCodec) Decode(stored []byte) result.Result[[]byte] {
	if c.aead == nil {
		return result.Err[[]byte](secretCodecError(
			CodeSecretCodecInvalidKey,
			"SecretCodec.Decode",
			"secret codec is not initialized",
		))
	}
	if len(stored) < codecHeaderSize+c.aead.NonceSize()+c.aead.Overhead() {
		return result.Err[[]byte](secretDecodeError())
	}
	if stored[0] != codecVersion {
		return result.Err[[]byte](secretDecodeError())
	}

	nonceStart := codecHeaderSize
	nonceEnd := nonceStart + c.aead.NonceSize()
	plain, err := c.aead.Open(nil, stored[nonceStart:nonceEnd], stored[nonceEnd:], nil)
	if err != nil {
		return result.Err[[]byte](secretDecodeError())
	}
	return result.Ok(plain)
}

func secretCodecError(code derrors.Code, op, message string) *derrors.DomainError {
	return derrors.New(code, message).WithOp(op)
}

func secretDecodeError() *derrors.DomainError {
	return secretCodecError(CodeSecretDecode, "SecretCodec.Decode", "secret decode failed")
}
