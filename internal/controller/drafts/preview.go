package drafts

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

const (
	// CodePreviewInvalid identifies a local projection error before the real
	// PM05/PM06 pipeline can consume the frozen inputs.
	CodePreviewInvalid derrors.Code = "drafts.preview_invalid"
	previewOperation                = "drafts.PreviewService.CompilePreview"
)

// TxRunner is the caller-owned transaction seam used to freeze all preview
// inputs before compilation.
type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}

// DraftReader is the transaction-bound persisted Draft provider.
type DraftReader interface {
	GetTx(context.Context, *sql.Tx, string) (Draft, error)
}

// ClientReader is the transaction-bound PM04 provider. It returns the full
// client record because protocol credentials and the statistics identity are
// separate persisted facts.
type ClientReader interface {
	GetTx(context.Context, *sql.Tx, string) (controllerclients.GlobalClient, error)
	ListBindingsByNodeTx(context.Context, *sql.Tx, string) ([]controllerclients.NodeClientBinding, error)
}

// PreviewService freezes the persisted Draft and PM04 inputs, then delegates
// the actual configuration build and compile to PM05 and PM06.
type PreviewService struct {
	tx      TxRunner
	drafts  DraftReader
	clients ClientReader
}

// NewPreviewService binds the caller-owned transaction and read providers.
func NewPreviewService(tx TxRunner, drafts DraftReader, clients ClientReader) *PreviewService {
	return &PreviewService{tx: tx, drafts: drafts, clients: clients}
}

// CompilePreview reads the Draft, bindings, and complete GlobalClient records
// in one short transaction. Only after that transaction returns successfully
// does it project protocol identities and run BuildNodeIR followed by exactly
// one CompileNode.
func (s *PreviewService) CompilePreview(ctx context.Context, nodeID string) (compiler.CompiledNode, error) {
	if ctx == nil {
		return compiler.CompiledNode{}, previewError(derrors.CodeInvalid, "preview input is invalid", "context", nodeID, "context", nil)
	}
	if err := ctx.Err(); err != nil {
		return compiler.CompiledNode{}, previewError(CodePreviewInvalid, "preview input is invalid", "context", nodeID, "context", err)
	}
	if nodeID == "" || strings.TrimSpace(nodeID) != nodeID {
		return compiler.CompiledNode{}, previewError(derrors.CodeInvalid, "preview input is invalid", "entity", nodeID, "node_id", nil)
	}
	if s == nil || s.tx == nil || s.drafts == nil || s.clients == nil {
		return compiler.CompiledNode{}, previewError(derrors.CodeUnavailable, "preview service is unavailable", "dependencies", nodeID, "service", nil)
	}

	snapshot, err := readPreviewSnapshot(ctx, nodeID, s.tx, s.drafts, s.clients)
	if err != nil {
		return compiler.CompiledNode{}, err
	}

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
	compiled, err := compiler.CompileNode(compiler.CompileInput{
		Node:                 node,
		ClientStatIdentities: identities,
		CoreType:             snapshot.draft.Document.Core.CoreType,
		TargetVersion:        snapshot.draft.Document.Core.TargetVersion,
		APIAddress:           snapshot.draft.Document.Core.APIAddress,
		RawPatchPresent:      snapshot.draft.Document.RawPatch.Present,
		RawPatch:             rawPatch,
	})
	if err != nil {
		return compiler.CompiledNode{}, err
	}
	return compiled, nil
}

func readPreviewSnapshot(
	ctx context.Context,
	nodeID string,
	txRunner TxRunner,
	draftReader DraftReader,
	clientReader ClientReader,
) (previewSnapshot, error) {
	var snapshot previewSnapshot
	if err := txRunner.WithTx(ctx, func(tx *sql.Tx) error {
		persisted, err := draftReader.GetTx(ctx, tx, nodeID)
		if err != nil {
			return err
		}
		bindings, err := clientReader.ListBindingsByNodeTx(ctx, tx, nodeID)
		if err != nil {
			return err
		}

		globals := make(map[string]controllerclients.GlobalClient, len(bindings))
		for _, binding := range bindings {
			global, err := clientReader.GetTx(ctx, tx, binding.ClientID)
			if err != nil {
				return err
			}
			globals[binding.ClientID] = global
		}
		snapshot = previewSnapshot{
			draft:    persisted,
			bindings: bindings,
			globals:  globals,
		}
		return nil
	}); err != nil {
		return previewSnapshot{}, err
	}
	return snapshot, nil
}

type previewSnapshot struct {
	draft    Draft
	bindings []controllerclients.NodeClientBinding
	globals  map[string]controllerclients.GlobalClient
}

func (s previewSnapshot) buildInput(nodeID string) (xraymodel.NodeBuildInput, []compiler.ClientStatIdentity, error) {
	knownInbounds := make(map[string]struct{}, len(s.draft.Document.Inbounds))
	for _, persisted := range s.draft.Document.Inbounds {
		knownInbounds[persisted.ID] = struct{}{}
	}
	for _, binding := range s.bindings {
		if !binding.Enabled {
			continue
		}
		for _, inboundID := range binding.InboundIDs {
			if _, ok := knownInbounds[inboundID]; !ok {
				return xraymodel.NodeBuildInput{}, nil, previewError(
					CodePreviewInvalid,
					"enabled binding references an unknown inbound",
					"projection",
					nodeID,
					fmt.Sprintf("bindings[client_id=%s].inbound_ids[%s]", binding.ClientID, inboundID),
					nil,
				)
			}
		}
	}

	neutral := ir.NodeDraft{
		NodeID:        s.draft.NodeID,
		SchemaVersion: ir.SchemaVersionV1,
		Inbounds:      make([]ir.InboundConfig, 0, len(s.draft.Document.Inbounds)),
		Outbounds:     make([]ir.OutboundConfig, 0, len(s.draft.Document.Outbounds)),
	}
	carriers := make([]inbound.ResolvedInbound, 0, len(s.draft.Document.Inbounds))
	selected := make(map[string]struct{})
	for _, persisted := range s.draft.Document.Inbounds {
		projected, carrierClients, err := s.projectInbound(persisted, nodeID, selected)
		if err != nil {
			return xraymodel.NodeBuildInput{}, nil, err
		}
		neutral.Inbounds = append(neutral.Inbounds, projected)
		carriers = append(carriers, inbound.ResolvedInbound{
			ResolvedInbound: ir.ResolvedInbound{
				InboundConfig: projected,
				Clients:       carrierClients,
			},
			Transport: persisted.Transport,
			Security:  persisted.Security,
			Sockopt:   persisted.Sockopt,
			FinalMask: persisted.FinalMask,
			XMUX:      persisted.XMUX,
		})
	}

	outboundCarriers := make([]outbound.ResolvedOutbound, 0, len(s.draft.Document.Outbounds))
	for _, persisted := range s.draft.Document.Outbounds {
		neutralOutbound := persisted.OutboundConfig
		neutral.Outbounds = append(neutral.Outbounds, neutralOutbound)
		outboundCarriers = append(outboundCarriers, outbound.ResolvedOutbound{
			ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: neutralOutbound},
			Sockopt:          persisted.Sockopt,
			XMUX:             persisted.XMUX,
			Mux:              persisted.Mux,
			Freedom:          persisted.Freedom,
			VLESS:            persisted.VLESS,
			Hysteria2:        persisted.Hysteria2,
			WireGuard:        persisted.WireGuard,
			Socks:            persisted.Socks,
			HTTP:             persisted.HTTP,
			Blackhole:        persisted.Blackhole,
		})
	}

	identities := make([]compiler.ClientStatIdentity, 0, len(selected))
	for _, binding := range s.bindings {
		if _, ok := selected[binding.ClientID]; !ok {
			continue
		}
		global := s.globals[binding.ClientID]
		identities = append(identities, compiler.ClientStatIdentity{
			ClientID:             binding.ClientID,
			XrayUserStatIdentity: global.XrayUserStatIdentity,
		})
	}

	return xraymodel.NodeBuildInput{
		Draft:     neutral,
		Inbounds:  carriers,
		Outbounds: outboundCarriers,
	}, identities, nil
}

func (s previewSnapshot) projectInbound(
	persisted InboundConfig,
	nodeID string,
	selected map[string]struct{},
) (ir.InboundConfig, []ir.GlobalClient, error) {
	refs := make([]ir.ClientRef, 0)
	clients := make([]ir.GlobalClient, 0, len(s.bindings))
	for _, binding := range s.bindings {
		if !binding.Enabled || !contains(binding.InboundIDs, persisted.ID) {
			continue
		}
		global := s.globals[binding.ClientID]
		identity, err := projectClientIdentity(global, persisted.Protocol)
		if err != nil {
			return ir.InboundConfig{}, nil, previewError(
				CodePreviewInvalid,
				"inbound protocol identity projection failed",
				"projection",
				nodeID,
				fmt.Sprintf("inbounds[id=%s].protocol", persisted.ID),
				err,
			)
		}
		clients = append(clients, ir.GlobalClient{
			ID:       global.ID,
			Name:     global.Name,
			Identity: identity,
		})
		refs = append(refs, ir.ClientRef{ClientID: binding.ClientID, Email: global.Email})
		selected[binding.ClientID] = struct{}{}
	}

	return ir.InboundConfig{
		ID:                persisted.ID,
		Tag:               persisted.Tag,
		Protocol:          persisted.Protocol,
		Listen:            persisted.Listen,
		Port:              persisted.Port,
		ClientRefs:        refs,
		ProfileRefs:       persisted.ProfileRefs,
		DefaultOutboundID: persisted.DefaultOutboundID,
		TrafficPolicyRef:  persisted.TrafficPolicyRef,
		ProtocolConfig:    persisted.ProtocolConfig,
		UIOnlyFields:      persisted.UIOnlyFields,
	}, clients, nil
}

func projectClientIdentity(global controllerclients.GlobalClient, protocol ir.ProtocolKind) (json.RawMessage, error) {
	switch protocol {
	case ir.ProtocolVLESS:
		return json.Marshal(struct {
			UUID string `json:"uuid"`
		}{UUID: global.VLESSUUID})
	case ir.ProtocolHysteria2:
		return json.Marshal(struct {
			Auth string `json:"hy2_auth"`
		}{Auth: global.HY2Auth})
	default:
		return nil, fmt.Errorf("inbound protocol %q has no P0 identity projection", protocol)
	}
}

func decodeRawPatch(patch RawPatch) (any, error) {
	if !patch.Present {
		return nil, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(patch.Value))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func previewError(code derrors.Code, message, phase, nodeID, path string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(previewOperation).
		WithContext("phase", phase, "node_id", nodeID, "path", path).
		WithWrap(cause)
}
