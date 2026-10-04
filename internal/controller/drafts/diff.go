package drafts

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// FrozenCompiler supplies the source and final JSON from one current read.
type FrozenCompiler interface {
	CompileFrozen(context.Context, string) (FrozenCompilation, error)
}

// RevisionReader reads the original immutable source and compiled artifact.
type RevisionReader interface {
	GetRevision(context.Context, string) (NodeRevision, error)
}

type DiffCurrent struct {
	NodeID       string    `json:"node_id"`
	DraftVersion int64     `json:"draft_version"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type DiffApplied struct {
	NodeID       string    `json:"node_id"`
	RevisionID   string    `json:"revision_id"`
	DraftVersion int64     `json:"draft_version"`
	CreatedAt    time.Time `json:"created_at"`
}

// Change is a displayed difference, not an executable patch. Nil RawMessages
// omit the absent side; a present JSON null is the bytes "null".
type Change struct {
	Operation string          `json:"operation"`
	Path      string          `json:"path"`
	Before    json.RawMessage `json:"before,omitempty"`
	After     json.RawMessage `json:"after,omitempty"`
}

type BusinessChange struct {
	Section  string `json:"section"`
	ObjectID string `json:"object_id,omitempty"`
	Change
}

type DraftDiff struct {
	NodeID          string           `json:"node_id"`
	Status          string           `json:"status"`
	Current         DiffCurrent      `json:"current"`
	Applied         *DiffApplied     `json:"applied"`
	Changed         *bool            `json:"changed"`
	BusinessChanges []BusinessChange `json:"business_changes"`
	JSONChanges     []Change         `json:"json_changes"`
}

type DiffService struct {
	compiler  FrozenCompiler
	revisions RevisionReader
}

func NewDiffService(compiler FrozenCompiler, revisions RevisionReader) *DiffService {
	return &DiffService{compiler: compiler, revisions: revisions}
}

// DiffAgainstApplied compares historical applied -> currently saved input.
// The applied ID comes from the same current compilation, never another read.
func (s *DiffService) DiffAgainstApplied(ctx context.Context, nodeID string) (DraftDiff, error) {
	if ctx == nil || nodeID == "" || strings.TrimSpace(nodeID) != nodeID {
		return DraftDiff{}, diffError(derrors.CodeInvalid, "diff input is invalid", "input", nodeID, "", nil)
	}
	if err := ctx.Err(); err != nil {
		return DraftDiff{}, diffError(derrors.CodeInvalid, "diff input is invalid", "context", nodeID, "", err)
	}
	if s == nil || s.compiler == nil || s.revisions == nil {
		return DraftDiff{}, diffError(derrors.CodeUnavailable, "diff service is unavailable", "dependencies", nodeID, "", nil)
	}
	current, err := s.compiler.CompileFrozen(ctx, nodeID)
	if err != nil {
		return DraftDiff{}, err
	}
	out := DraftDiff{
		NodeID: nodeID, Status: "no_applied_revision",
		Current:         DiffCurrent{NodeID: current.Draft.NodeID, DraftVersion: current.Draft.Version, UpdatedAt: current.Draft.UpdatedAt},
		BusinessChanges: make([]BusinessChange, 0), JSONChanges: make([]Change, 0),
	}
	revisionID := current.Draft.LastAppliedRevision
	if revisionID == "" {
		return out, nil
	}
	applied, err := s.revisions.GetRevision(ctx, revisionID)
	if err != nil {
		return DraftDiff{}, err
	}
	if applied.Frozen.Draft.NodeID != nodeID || applied.Frozen.Compiled.NodeID != nodeID {
		return DraftDiff{}, diffError(derrors.CodeConflict, "applied revision belongs to a different node", "applied_node", nodeID, revisionID, nil)
	}
	out.JSONChanges, err = compareJSON(applied.Frozen.Compiled.JSON, current.Compiled.JSON)
	if err != nil {
		return DraftDiff{}, diffError(codeDiffFailed, "compiled JSON comparison failed", "json", nodeID, revisionID, err)
	}
	out.BusinessChanges, err = compareBusiness(applied.Frozen, current)
	if err != nil {
		return DraftDiff{}, diffError(codeDiffFailed, "business comparison failed", "business", nodeID, revisionID, err)
	}
	out.Status = "compared"
	out.Applied = &DiffApplied{NodeID: applied.Frozen.Draft.NodeID, RevisionID: applied.RevisionID, DraftVersion: applied.Frozen.Draft.Version, CreatedAt: applied.CreatedAt}
	changed := len(out.JSONChanges) > 0 || len(out.BusinessChanges) > 0
	out.Changed = &changed
	return out, nil
}

const codeDiffFailed derrors.Code = "drafts.diff_failed"

func diffError(code derrors.Code, message, phase, nodeID, revisionID string, cause error) error {
	return derrors.New(code, message).WithOp("drafts.DiffService.DiffAgainstApplied").
		WithContext("phase", phase, "node_id", nodeID, "revision_id", revisionID).WithWrap(cause)
}
