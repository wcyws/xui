package credentials_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/credentials"
)

func TestSecretCodecRoundTrip(t *testing.T) {
	codec := requireResultOK(t, credentials.NewSecretCodec([]byte("0123456789abcdef0123456789abcdef")))
	plain := []byte("root-password")

	stored := requireResultOK(t, codec.Encode(plain))
	if bytes.Equal(stored, plain) {
		t.Fatal("encoded secret equals plaintext")
	}

	decoded := requireResultOK(t, codec.Decode(stored))
	if !bytes.Equal(decoded, plain) {
		t.Fatalf("decoded secret = %q, want %q", decoded, plain)
	}

	secondStored := requireResultOK(t, codec.Encode(plain))
	if bytes.Equal(stored, secondStored) {
		t.Fatal("repeated encoding reused the same stored value")
	}
}

func TestSecretCodecRejectsWrongKeyAndTamperingWithStableSafeError(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	plain := []byte("do-not-leak-this-plaintext")
	codec := requireResultOK(t, credentials.NewSecretCodec(key))
	wrongKeyCodec := requireResultOK(t, credentials.NewSecretCodec([]byte("abcdef0123456789abcdef0123456789")))
	stored := requireResultOK(t, codec.Encode(plain))

	tampered := append([]byte(nil), stored...)
	tampered[len(tampered)-1] ^= 1

	wrongKeyErr := requireResultErr(t, wrongKeyCodec.Decode(stored))
	tamperedErr := requireResultErr(t, codec.Decode(tampered))

	var wrongKeyDomainErr *derrors.DomainError
	if !errors.As(wrongKeyErr, &wrongKeyDomainErr) {
		t.Fatalf("wrong-key error type = %T, want *DomainError", wrongKeyErr)
	}
	var tamperedDomainErr *derrors.DomainError
	if !errors.As(tamperedErr, &tamperedDomainErr) {
		t.Fatalf("tampered error type = %T, want *DomainError", tamperedErr)
	}
	if wrongKeyDomainErr.Code != credentials.CodeSecretDecode || tamperedDomainErr.Code != credentials.CodeSecretDecode {
		t.Fatalf("decode error codes = %q and %q, want %q", wrongKeyDomainErr.Code, tamperedDomainErr.Code, credentials.CodeSecretDecode)
	}
	if wrongKeyDomainErr.Op != "SecretCodec.Decode" || tamperedDomainErr.Op != "SecretCodec.Decode" {
		t.Fatalf("decode error ops = %q and %q, want SecretCodec.Decode", wrongKeyDomainErr.Op, tamperedDomainErr.Op)
	}
	if wrongKeyErr.Error() != tamperedErr.Error() {
		t.Fatalf("wrong-key and tamper errors differ:\n%q\n%q", wrongKeyErr, tamperedErr)
	}
	for _, err := range []error{wrongKeyErr, tamperedErr} {
		assertDomainErrorDoesNotContain(t, err, plain, key)
	}
}

func TestSecretCodecRejectsNilAndEmptyInputs(t *testing.T) {
	codec := requireResultOK(t, credentials.NewSecretCodec([]byte("0123456789abcdef0123456789abcdef")))

	for _, plain := range [][]byte{nil, {}} {
		err := requireResultErr(t, codec.Encode(plain))
		assertDomainCode(t, err, credentials.CodeSecretEncode)
	}
	for _, stored := range [][]byte{nil, {}} {
		err := requireResultErr(t, codec.Decode(stored))
		assertDomainCode(t, err, credentials.CodeSecretDecode)
	}
}

func TestSecretCodecRejectsInvalidKeysWithoutLeakingKey(t *testing.T) {
	key := []byte("short-key")
	err := requireResultErr(t, credentials.NewSecretCodec(key))
	assertDomainCode(t, err, credentials.CodeSecretCodecInvalidKey)
	assertDomainErrorDoesNotContain(t, err, key)

	var zero credentials.SecretCodec
	zeroErr := requireResultErr(t, zero.Encode([]byte("secret")))
	assertDomainCode(t, zeroErr, credentials.CodeSecretCodecInvalidKey)
}

func requireResultOK[T any](t *testing.T, r result.Result[T]) T {
	t.Helper()
	if r.IsErr() {
		t.Fatalf("unexpected result error: %v", r.Err())
	}
	return r.Value()
}

func requireResultErr[T any](t *testing.T, r result.Result[T]) error {
	t.Helper()
	if r.IsOk() {
		t.Fatal("unexpected successful result")
	}
	return r.Err()
}

func assertDomainCode(t *testing.T, err error, want derrors.Code) {
	t.Helper()
	got, ok := derrors.CodeOf(err)
	if !ok || got != want {
		t.Fatalf("error code = (%q, %v), want (%q, true); error = %v", got, ok, want, err)
	}
}

func assertDomainErrorDoesNotContain(t *testing.T, err error, secrets ...[]byte) {
	t.Helper()

	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *DomainError", err)
	}

	values := []string{err.Error(), domainErr.Message, domainErr.Op}
	for _, item := range domainErr.Context {
		values = append(values, item.Key, item.Value)
	}
	for _, secret := range secrets {
		for _, value := range values {
			if strings.Contains(value, string(secret)) {
				t.Fatalf("domain error leaks secret material: %q", value)
			}
		}
	}
}
