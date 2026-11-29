package drafts

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
)

const validationOperation = "drafts.ValidationService.ValidateDraft"

// ValidationService reads one persisted Draft and its PM04 identity inputs,
// then validates the projected node IR or checks the rendered sing-box config.
type ValidationService struct {
	tx          TxRunner
	drafts      DraftReader
	clients     ClientReader
	relays      RelayReader
	nodeChecker singBoxNodeRunner
}

// NewValidationService binds the caller-owned transaction and read providers.
func NewValidationService(tx TxRunner, drafts DraftReader, clients ClientReader, relays ...RelayReader) *ValidationService {
	s := &ValidationService{tx: tx, drafts: drafts, clients: clients}
	if len(relays) != 0 {
		s.relays = relays[0]
	}
	return s
}

// ConfigureSingBoxNodeCheck binds the shared authenticated SSH runner for
// validation of saved TLS references. Existing model/local-check callers do
// not need a node runner.
func (s *ValidationService) ConfigureSingBoxNodeCheck(runner singBoxNodeRunner) {
	s.nodeChecker = runner
}

// ValidateDraft freezes the persisted Draft and PM04 inputs in one transaction,
// checks the selected Core, and leaves the stored Draft and applied state alone.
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
	switch snapshot.draft.Document.Core.CoreType {
	case compiler.SingBoxCoreType:
		return snapshot.validateSingBox(ctx, nodeID, s.nodeChecker)
	case "", "xray":
		// The existing Xray and unconfigured Drafts use the model-only check.
	default:
		err := unsupportedDraftCore()
		return validationFailureReport(err), err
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

func (s previewSnapshot) validateSingBox(ctx context.Context, nodeID string, runner singBoxNodeRunner) (ir.ValidationReport, error) {
	compiled, err := s.compileSingBox(nodeID)
	if err != nil {
		return validationFailureReport(err), err
	}
	if s.draft.Document.Inbounds[0].Security.Kind == security.KindTLS {
		err = checkSingBoxNode(ctx, runner, nodeID, compiled.TargetVersion, compiled.JSON)
	} else {
		err = checkSingBox(ctx, compiled.TargetVersion, compiled.JSON)
		if err != nil {
			slog.DebugContext(ctx, "DRAFT_SINGBOX_CHECK", "node_id", nodeID, "cause", err)
		}
	}
	if err != nil {
		if errors.Is(err, derrors.ErrUnavailable) {
			return ir.ValidationReport{}, err
		}
		return validationFailureReport(err), err
	}
	return compiled.Validation, nil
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
