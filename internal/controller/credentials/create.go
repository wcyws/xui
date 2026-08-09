package credentials

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
)

const (
	// EventCredentialCreate identifies the create service operation. Its
	// diagnostics intentionally contain no credential material or generated ID.
	EventCredentialCreate     = "CREDENTIAL_CREATE"
	operationCredentialCreate = "credentials.CredentialCreator.CreateCredential"
)

// CreateCredentialInput is the complete logical input for creating one
// credential. Persistence identity and timestamps are owned by the service
// and repository, not by this request.
type CreateCredentialInput struct {
	Name     string
	Type     CredentialKind
	Username string
	Secret   []byte
}

// CredentialCreatorRepository is the narrow persistence seam consumed by the
// create service. The repository owns timestamps and returns the stored entity
// used for the final non-secret projection.
type CredentialCreatorRepository interface {
	Create(context.Context, SSHCredential) (SSHCredential, error)
}

type secretEncoder interface {
	Encode([]byte) result.Result[[]byte]
}

type credentialIDGenerator func() (string, error)

// CredentialCreator composes ID generation, secret encoding, persistence, and
// the existing non-secret credential projection. It owns no database or
// repository lifecycle.
type CredentialCreator struct {
	repository CredentialCreatorRepository
	codec      secretEncoder
	generateID credentialIDGenerator
}

// NewCredentialCreator binds the caller-owned repository and existing secret
// codec used by CreateCredential. Dependency validation occurs at call time so
// nil and typed-nil repository values remain safe.
func NewCredentialCreator(repository CredentialCreatorRepository, codec SecretCodec) *CredentialCreator {
	return newCredentialCreator(repository, codec, generateCredentialID)
}

func newCredentialCreator(repository CredentialCreatorRepository, codec secretEncoder, generateID credentialIDGenerator) *CredentialCreator {
	return &CredentialCreator{repository: repository, codec: codec, generateID: generateID}
}

// CreateCredential validates the exact logical request, generates one opaque
// ID, encodes the secret, persists the resulting entity, and returns the
// existing non-secret view of the entity returned by the repository.
func (c *CredentialCreator) CreateCredential(ctx context.Context, input CreateCredentialInput) (CredentialView, error) {
	if phase := createInputInvalidPhase(ctx, input); phase != "" {
		return CredentialView{}, credentialCreateError(derrors.CodeInvalid, "credential create input is invalid", phase)
	}
	if c == nil || isNilLike(c.repository) || isNilLike(c.codec) || c.generateID == nil {
		return CredentialView{}, credentialCreateError(derrors.CodeUnavailable, "credential creator is unavailable", "dependencies")
	}

	id, err := c.generateID()
	if err != nil {
		return CredentialView{}, preserveCredentialCreateCause(err, input.Username, string(input.Secret))
	}
	if !validCreateText(id) {
		return CredentialView{}, credentialCreateError(derrors.CodeInternal, "credential ID generation failed", "id_generation")
	}

	encoded := c.codec.Encode(input.Secret)
	if encoded.IsErr() {
		return CredentialView{}, preserveCredentialCreateCause(encoded.Err(), id, input.Username, string(input.Secret))
	}

	created, err := c.repository.Create(ctx, SSHCredential{
		ID:              id,
		Name:            input.Name,
		Kind:            input.Type,
		Username:        input.Username,
		EncryptedSecret: encoded.Value(),
	})
	if err != nil {
		return CredentialView{}, preserveCredentialCreateCause(err, id, input.Username, string(input.Secret), string(encoded.Value()))
	}
	return MaskCredential(created), nil
}

func createInputInvalidPhase(ctx context.Context, input CreateCredentialInput) string {
	switch {
	case ctx == nil:
		return "context"
	case !validCreateText(input.Name):
		return "name"
	case input.Type != CredentialKindPassword && input.Type != CredentialKindPrivateKey:
		return "type"
	case !validCreateText(input.Username):
		return "username"
	case len(input.Secret) == 0:
		return "secret"
	default:
		return ""
	}
}

func validCreateText(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}

func generateCredentialID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

func credentialCreateError(code derrors.Code, message, phase string) error {
	return derrors.New(code, message).
		WithOp(operationCredentialCreate).
		WithContext(
			"event", EventCredentialCreate,
			"phase", phase,
		)
}

// credentialCreateCause hides a dependency diagnostic only when its rendered
// text contains request or persistence material. Unwrap still preserves the
// original cause for errors.Is/errors.As without placing that text in the
// service diagnostic.
type credentialCreateCause struct {
	cause error
}

func (e *credentialCreateCause) Error() string {
	return "credential create dependency failed"
}

func (e *credentialCreateCause) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func preserveCredentialCreateCause(cause error, hidden ...string) error {
	if cause == nil || isNilLike(cause) {
		return credentialCreateError(derrors.CodeInternal, "credential create dependency failed", "dependency")
	}
	message := cause.Error()
	for _, value := range hidden {
		if value != "" && strings.Contains(message, value) {
			return &credentialCreateCause{cause: cause}
		}
	}
	return cause
}
