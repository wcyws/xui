package drafts

import (
	"context"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

// FrozenCompilation carries the persisted source values and the compiled
// artifact produced from the same preview read. It is a per-call carrier, not
// a second editable identity store or a deep immutable object.
type FrozenCompilation struct {
	Relays   []xraymodel.RelayProjection
	Draft    Draft
	Bindings []controllerclients.NodeClientBinding
	Clients  []controllerclients.GlobalClient
	Compiled compiler.CompiledNode
}

// CompileFrozen reads the Draft and PM04 identity inputs once, then returns
// those values together with the artifact compiled from them. It performs no
// persistence or revision/apply work.
func (s *PreviewService) CompileFrozen(ctx context.Context, nodeID string) (FrozenCompilation, error) {
	if ctx == nil {
		return FrozenCompilation{}, previewError(derrors.CodeInvalid, "preview input is invalid", "context", nodeID, "context", nil)
	}
	if err := ctx.Err(); err != nil {
		return FrozenCompilation{}, previewError(CodePreviewInvalid, "preview input is invalid", "context", nodeID, "context", err)
	}
	if nodeID == "" || strings.TrimSpace(nodeID) != nodeID {
		return FrozenCompilation{}, previewError(derrors.CodeInvalid, "preview input is invalid", "entity", nodeID, "node_id", nil)
	}
	if s == nil || s.tx == nil || s.drafts == nil || s.clients == nil {
		return FrozenCompilation{}, previewError(derrors.CodeUnavailable, "preview service is unavailable", "dependencies", nodeID, "service", nil)
	}

	snapshot, err := readPreviewSnapshot(ctx, nodeID, s.tx, s.drafts, s.clients, s.relays)
	if err != nil {
		return FrozenCompilation{}, err
	}
	var compiled compiler.CompiledNode
	switch snapshot.draft.Document.Core.CoreType {
	case compiler.SingBoxCoreType:
		compiled, err = snapshot.compileSingBox(nodeID)
	case "", "xray":
		compiled, err = snapshot.compileXray(nodeID)
	default:
		return FrozenCompilation{}, unsupportedDraftCore()
	}
	if err != nil {
		return FrozenCompilation{}, err
	}

	return FrozenCompilation{
		Relays:   snapshot.relays,
		Draft:    snapshot.draft,
		Bindings: snapshot.bindings,
		Clients:  snapshot.clients,
		Compiled: compiled,
	}, nil
}

func (snapshot previewSnapshot) compileXray(nodeID string) (compiler.CompiledNode, error) {
	input, identities, err := snapshot.buildInput(nodeID)
	if err != nil {
		return compiler.CompiledNode{}, err
	}
	rawPatch, err := decodeRawPatch(snapshot.draft.Document.RawPatch)
	if err != nil {
		return compiler.CompiledNode{}, previewError(CodePreviewInvalid, "raw patch is invalid", "projection", nodeID, "document.raw_patch.value", err)
	}

	node, err := xraymodel.BuildNodeIR(input)
	if err != nil {
		return compiler.CompiledNode{}, err
	}
	return compiler.CompileNode(compiler.CompileInput{
		Node:                 node,
		ClientStatIdentities: identities,
		CoreType:             snapshot.draft.Document.Core.CoreType,
		TargetVersion:        snapshot.draft.Document.Core.TargetVersion,
		APIAddress:           snapshot.draft.Document.Core.APIAddress,
		RawPatchPresent:      snapshot.draft.Document.RawPatch.Present,
		RawPatch:             rawPatch,
	})
}
