package nodes

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"reflect"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventNodeCreate identifies the successful Node create service operation.
	// Its log context contains only opaque identifiers.
	EventNodeCreate = "NODE_CREATED"
	operationCreate = "nodes.NodeCreator.CreateNode"
)

// CreateNodeInput is the complete logical input for creating one Node.
// Persistence identity and timestamps are owned by the service and repository.
type CreateNodeInput struct {
	Alias      string
	Host       string
	Port       int
	Credential string
}

// NodeCreatorRepository is the narrow persistence seam consumed by the Node
// create service.
type NodeCreatorRepository interface {
	Create(context.Context, Node) (Node, error)
}

type nodeIDGenerator func() (string, error)

// NodeCreator composes opaque ID generation with the caller-owned Node
// repository. It owns no database, transaction, migration, or connection
// lifecycle.
type NodeCreator struct {
	repository NodeCreatorRepository
	generateID nodeIDGenerator
}

// NewNodeCreator binds the caller-owned Node repository.
func NewNodeCreator(repository NodeCreatorRepository) *NodeCreator {
	return newNodeCreator(repository, generateNodeID)
}

func newNodeCreator(repository NodeCreatorRepository, generateID nodeIDGenerator) *NodeCreator {
	return &NodeCreator{repository: repository, generateID: generateID}
}

// CreateNode validates the logical request, generates one opaque Node ID,
// persists one minimal Node entity, and returns the exact entity returned by
// the repository.
func (c *NodeCreator) CreateNode(ctx context.Context, input CreateNodeInput) (Node, error) {
	if phase := createInputInvalidPhase(ctx, input); phase != "" {
		return Node{}, nodeCreateError(derrors.CodeInvalid, "node create input is invalid", phase)
	}
	if c == nil || isNilLike(c.repository) || c.generateID == nil {
		return Node{}, nodeCreateError(derrors.CodeUnavailable, "node creator is unavailable", "dependencies")
	}

	id, err := c.generateID()
	if err != nil {
		return Node{}, preserveNodeCreateCause(err, input.Alias, input.Host)
	}
	if !validNodeCreateText(id) {
		return Node{}, nodeCreateError(derrors.CodeInternal, "node ID generation failed", "id_generation")
	}

	created, err := c.repository.Create(ctx, Node{
		ID:           id,
		Alias:        input.Alias,
		Host:         input.Host,
		SSHPort:      input.Port,
		CredentialID: input.Credential,
	})
	if err != nil {
		return Node{}, preserveNodeCreateCause(err, input.Alias, input.Host)
	}

	slog.DebugContext(
		ctx,
		EventNodeCreate,
		"op", operationCreate,
		"phase", "persisted",
		"node_id", created.ID,
		"credential_id", created.CredentialID,
	)
	return created, nil
}

func createInputInvalidPhase(ctx context.Context, input CreateNodeInput) string {
	switch {
	case ctx == nil:
		return "context"
	case !validNodeCreateText(input.Alias):
		return "alias"
	case !validNodeCreateText(input.Host):
		return "host"
	case input.Port < 1 || input.Port > 65535:
		return "port"
	case !validNodeCreateText(input.Credential):
		return "credential"
	default:
		return ""
	}
}

func validNodeCreateText(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}

func generateNodeID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

func isNilLike(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

func nodeCreateError(code derrors.Code, message, phase string) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventNodeCreate,
			"phase", phase,
		)
}

// nodeCreateCause preserves errors.Is/errors.As while preventing a dependency
// diagnostic from rendering request fields that are not safe service context.
type nodeCreateCause struct {
	cause error
}

func (e *nodeCreateCause) Error() string {
	return "node create dependency failed"
}

func (e *nodeCreateCause) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func preserveNodeCreateCause(cause error, hidden ...string) error {
	if cause == nil || isNilLike(cause) {
		return nodeCreateError(derrors.CodeInternal, "node create dependency failed", "dependency")
	}
	message := cause.Error()
	for _, value := range hidden {
		if value != "" && strings.Contains(message, value) {
			return &nodeCreateCause{cause: cause}
		}
	}
	return cause
}
