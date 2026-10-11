package templates

import (
	"bytes"
	"context"
	"database/sql"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
)

func unconfiguredNode(d drafts.Draft) bool {
	raw := bytes.TrimSpace(d.Document.RawPatch.Value)
	return len(d.Document.Inbounds) == 0 && len(d.Document.Outbounds) == 0 && d.Document.Core == (drafts.CoreMetadata{}) && !d.Document.RawPatch.Present && (len(raw) == 0 || bytes.Equal(raw, []byte("null"))) && d.LastAppliedRevision == ""
}
func (s *Service) instantiateNode(ctx context.Context, tx *sql.Tx, current Template, input InstantiateInput) (InstantiateResult, error) {
	snapshot, err := readNodeSnapshot(current)
	if err != nil {
		return InstantiateResult{}, err
	}
	target, err := s.drafts.GetTx(ctx, tx, input.TargetNodeID)
	if err != nil {
		return InstantiateResult{}, err
	}
	if s.bindings == nil {
		return InstantiateResult{}, derrors.New(derrors.CodeUnavailable, "template binding reader is unavailable")
	}
	bindings, err := s.bindings.ListBindingsByNodeTx(ctx, tx, input.TargetNodeID)
	if err != nil {
		return InstantiateResult{}, err
	}
	if input.ReplaceDocument {
		if len(bindings) != 0 {
			return InstantiateResult{}, derrors.New(derrors.CodeConflict, "node template replacement requires a target without bindings")
		}
	} else if !unconfiguredNode(target) || len(bindings) != 0 {
		return InstantiateResult{}, derrors.New(derrors.CodeConflict, "node template requires an unconfigured target without applied revision or bindings")
	}
	d := snapshot.Document
	d.Core.APIAddress = input.APIAddress
	saved, err := drafts.NewPatchService(copyDraftTx{s.drafts, tx}).PatchDraft(ctx, input.TargetNodeID, drafts.Patch{Inbounds: &d.Inbounds, Outbounds: &d.Outbounds, Core: &d.Core, RawPatch: &d.RawPatch})
	if err != nil {
		return InstantiateResult{}, err
	}
	return InstantiateResult{Type: "node", TemplateID: current.ID, TemplateVersion: snapshot.Version, Draft: saved}, nil
}
