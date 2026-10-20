package drafts

import (
	"context"
	"errors"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

const validationOperation = "drafts.ValidationService.ValidateDraft"

// ValidationService reads one persisted Draft and its PM04 identity inputs,
// then validates the projected node IR without compiling or saving anything.
type ValidationService struct {
	tx      TxRunner
	drafts  DraftReader
	clients ClientReader
	relays  RelayReader
}

// NewValidationService binds the caller-owned transaction and read providers.
func NewValidationService(tx TxRunner, drafts DraftReader, clients ClientReader, relays ...RelayReader) *ValidationService {
	s := &ValidationService{tx: tx, drafts: drafts, clients: clients}
	if len(relays) != 0 {
		s.relays = relays[0]
	}
	return s
}

// ValidateDraft freezes the persisted Draft and PM04 inputs in one transaction,
// projects the protocol identities, and runs the real BuildNodeIR operation.
// It never compiles, saves, or advances the Draft.
func (s *ValidationService) ValidateDraft(ctx context.Context, nodeID string) (ir.ValidationReport, error) {
	if ctx == nil {
		return ir.ValidationReport{}, validationError("context", nodeID, nil)
	}
	if err := ctx.Err(); err != nil {
		return ir.ValidationReport{}, validationError("context", nodeID, err)
	}
	if nodeID == "" || strings.TrimSpace(nodeID) != nodeID {
		return ir.ValidationReport{}, validationError("entity", nodeID, nil)
	}
	if s == nil || s.tx == nil || s.drafts == nil || s.clients == nil {
		return ir.ValidationReport{}, validationUnavailableError(nodeID)
	}

	snapshot, err := readPreviewSnapshot(ctx, nodeID, s.tx, s.drafts, s.clients, s.relays)
	if err != nil {
		return ir.ValidationReport{}, err
	}

	input, _, err := snapshot.buildInput(nodeID)
	if err != nil {
		return validationFailureReport(err), err
	}
	node, err := xraymodel.BuildNodeIR(input)
	if err != nil {
		return validationFailureReport(err), err
	}
	return node.Validation, nil
}

func validationFailureReport(err error) ir.ValidationReport {
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr == nil {
		return ir.ValidationReport{}
	}

	context := make(map[string]string, len(domainErr.Context))
	for _, pair := range domainErr.Context {
		if _, exists := context[pair.Key]; !exists {
			context[pair.Key] = pair.Value
		}
	}

	objectID := context["object_id"]
	objectType := context["object_type"]
	if objectID == "" {
		switch {
		case context["inbound_id"] != "":
			objectID = context["inbound_id"]
			objectType = "inbound"
		case context["outbound_id"] != "":
			objectID = context["outbound_id"]
			objectType = "outbound"
		}
	}
	code := context["validation_code"]
	if code == "" {
		code = string(domainErr.Code)
	}

	return ir.ValidationReport{
		Valid: false,
		Findings: []ir.Validation{{
			Severity:   ir.SeverityError,
			Code:       code,
			Message:    domainErr.Message,
			ObjectID:   objectID,
			ObjectType: objectType,
			Path:       context["path"],
		}},
	}
}

func validationError(phase, nodeID string, cause error) error {
	return derrors.New(derrors.CodeInvalid, "draft validation input is invalid").
		WithOp(validationOperation).
		WithContext("phase", phase, "node_id", nodeID).
		WithWrap(cause)
}

func validationUnavailableError(nodeID string) error {
	return derrors.New(derrors.CodeUnavailable, "draft validation service is unavailable").
		WithOp(validationOperation).
		WithContext("phase", "dependencies", "node_id", nodeID)
}
