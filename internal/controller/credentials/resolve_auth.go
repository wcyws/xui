package credentials

import (
	"context"
	"reflect"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventCredentialAuthResolve identifies the read-only credential-to-auth
	// material operation. It is safe to include in diagnostics without secret
	// material.
	EventCredentialAuthResolve = "CREDENTIAL_AUTH_RESOLVE"
	// CodeAuthMaterialInvalid identifies a persisted credential that cannot be
	// represented by AuthMaterial.
	CodeAuthMaterialInvalid derrors.Code = "credentials.auth_material_invalid"

	operationAuthResolve = "credentials.AuthResolver.ResolveAuth"
)

// CredentialGetter is the narrow repository seam consumed by AuthResolver.
// It deliberately exposes only the existing read operation and does not
// carry repository lifecycle or mutation responsibilities.
type CredentialGetter interface {
	Get(context.Context, string) (SSHCredential, error)
}

// AuthResolver reads an opaque persisted credential and turns its decoded
// secret into caller-owned in-memory authentication material. The resolver
// owns no database, transaction, cache, plaintext copy, or transport state.
type AuthResolver struct {
	getter CredentialGetter
	codec  SecretCodec
}

// NewAuthResolver composes the credential getter and secret codec used by
// ResolveAuth. The getter is checked at call time so typed-nil interface
// values remain safe and produce a structured unavailable error.
func NewAuthResolver(getter CredentialGetter, codec SecretCodec) *AuthResolver {
	return &AuthResolver{getter: getter, codec: codec}
}

// ResolveAuth loads ref exactly as supplied, validates the persisted
// username/kind, and decodes the opaque secret into exactly one AuthMaterial
// byte slice. Getter and codec errors are returned unchanged. Every resolver
// failure returns the zero AuthMaterial and emits no secret-bearing
// diagnostic.
func (r *AuthResolver) ResolveAuth(ctx context.Context, ref CredentialRef) (AuthMaterial, error) {
	if ctx == nil {
		return AuthMaterial{}, authResolveError(derrors.CodeInvalid, "credential auth input is invalid", "context", ref.ID)
	}
	if !validCredentialRef(ref) {
		return AuthMaterial{}, authResolveError(derrors.CodeInvalid, "credential reference is invalid", "credential_ref", ref.ID)
	}
	if r == nil || isNilCredentialGetter(r.getter) {
		return AuthMaterial{}, authResolveError(derrors.CodeUnavailable, "credential auth resolver is unavailable", "dependencies", ref.ID)
	}

	entity, err := r.getter.Get(ctx, ref.ID)
	if err != nil {
		return AuthMaterial{}, err
	}
	if !validAuthUsername(entity.Username) {
		return AuthMaterial{}, authResolveError(CodeAuthMaterialInvalid, "credential auth material is invalid", "username", ref.ID)
	}

	decoded := []byte(nil)
	switch entity.Kind {
	case CredentialKindPassword, CredentialKindPrivateKey:
		result := r.codec.Decode(entity.EncryptedSecret)
		if result.IsErr() {
			return AuthMaterial{}, result.Err()
		}
		decoded = result.Value()
	default:
		return AuthMaterial{}, authResolveError(CodeAuthMaterialInvalid, "credential auth material is invalid", "credential_kind", ref.ID)
	}

	material := AuthMaterial{Username: entity.Username}
	if entity.Kind == CredentialKindPassword {
		material.Password = decoded
	} else {
		material.PrivateKey = decoded
	}
	return material, nil
}

func validCredentialRef(ref CredentialRef) bool {
	return ref.ID != "" && strings.TrimSpace(ref.ID) == ref.ID
}

func validAuthUsername(username string) bool {
	return username != "" && strings.TrimSpace(username) == username
}

func isNilCredentialGetter(getter CredentialGetter) bool {
	if getter == nil {
		return true
	}
	value := reflect.ValueOf(getter)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func authResolveError(code derrors.Code, message, phase, credentialID string) error {
	return derrors.New(code, message).
		WithOp(operationAuthResolve).
		WithContext(
			"event", EventCredentialAuthResolve,
			"phase", phase,
			"credential_id", credentialID,
		)
}
