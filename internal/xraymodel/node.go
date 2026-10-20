// Package xraymodel owns the thin node-level aggregation seam between the
// neutral IR and the typed inbound/outbound builders.
package xraymodel

import (
	"fmt"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

const (
	// CodeNodeInputInvalid identifies a stable-ID or typed-carrier mismatch in
	// a BuildNodeIR input.
	CodeNodeInputInvalid derr.Code = "xray.node.input_invalid"

	buildNodeIROperation = "xraymodel.BuildNodeIR"
)

// ErrNodeInputInvalid matches errors caused by an invalid BuildNodeIR input
// shape rather than by a resolver, graph validator, or protocol builder.
var ErrNodeInputInvalid = derr.New(CodeNodeInputInvalid, "node build input is invalid")

// NodeBuildInput is the explicit neutral draft plus the typed carriers needed
// to build one node. Draft is the only source of neutral identity, ordering,
// references, protocol payloads, and graph relationships. Carrier values only
// provide typed settings and the per-inbound projected client catalog; their
// embedded neutral fields are aligned by stable ID and replaced by the
// normalized/resolved Draft values during the build.
type NodeBuildInput struct {
	Relays    []RelayProjection
	Draft     ir.NodeDraft
	Profiles  []ir.Profile
	Inbounds  []inbound.ResolvedInbound
	Outbounds []outbound.ResolvedOutbound
}

// NodeIR is the resolved neutral node and the typed values produced from that
// same resolution. NeutralFingerprint covers only Resolved's neutral model;
// typed stream/security/API/raw-patch data is intentionally outside its scope.
type NodeIR struct {
	Relays             []RelayProjection
	Resolved           ir.NodeIR
	Inbounds           []inbound.InboundIR
	Outbounds          []outbound.OutboundIR
	Warnings           []ir.Warning
	Validation         ir.ValidationReport
	NeutralFingerprint string
}

// RelayProjection is the same-transaction provenance for exactly owned
// objects and routing. ServiceUUID and UI fields cannot produce this value.
type RelayProjection struct {
	LinkID           string
	ServiceID        string
	Version          int64
	SourceNodeID     string
	LandingNodeID    string
	Role             string
	InboundID        string
	OutboundID       string
	InboundTag       string
	OutboundTag      string
	SourceInboundIDs []string
	Member           inbound.ServiceMember
}

// BuildNodeIR normalizes and resolves the complete Draft, validates its graph,
// then dispatches the existing protocol builders over stable-ID-aligned typed
// carriers. Each inbound is resolved against its own explicit projected
// carrier.Clients catalog so one global ClientID can carry a VLESS UUID in one
// inbound and Hysteria2 auth in another. Only Draft.ClientRefs select members;
// unselected catalog entries never enter Resolved or a builder.
//
// The function does not mutate input and returns the zero NodeIR on every
// failure. It does not import compiler/controller packages or perform any
// rendering, persistence, network, or side effects.
func BuildNodeIR(input NodeBuildInput) (NodeIR, error) {
	if input.Draft.NodeID == "" {
		return NodeIR{}, nodeInputError(
			"node id is required",
			input.Draft.NodeID,
			"node",
			"node_id",
		)
	}

	normalized, err := ir.NormalizeDraft(input.Draft).Into()
	if err != nil {
		return NodeIR{}, err
	}

	inboundCarriers, err := indexInboundCarriers(input.Inbounds)
	if err != nil {
		return NodeIR{}, err
	}
	outboundCarriers, err := indexOutboundCarriers(input.Outbounds)
	if err != nil {
		return NodeIR{}, err
	}
	if err := validateInboundAlignment(normalized, input.Inbounds, inboundCarriers); err != nil {
		return NodeIR{}, err
	}
	if err := validateOutboundAlignment(normalized, input.Outbounds, outboundCarriers); err != nil {
		return NodeIR{}, err
	}

	resolved, err := resolveNode(normalized, inboundCarriers, input.Profiles)
	if err != nil {
		return NodeIR{}, err
	}

	resolvedNode := ir.NodeIR{
		SchemaVersion: resolved.SchemaVersion,
		NodeID:        resolved.NodeID,
		Inbounds:      resolved.Inbounds,
		Outbounds:     resolved.Outbounds,
	}
	validation := ir.ValidateGraph(resolved)
	if !validation.Valid {
		return NodeIR{}, graphValidationError(validation)
	}

	typedInbounds := make([]inbound.InboundIR, 0, len(resolved.Inbounds))
	for i := range resolved.Inbounds {
		neutral := resolved.Inbounds[i]
		carrier := inboundCarriers[neutral.ID]
		carrier.ResolvedInbound = neutral
		built, err := buildInboundIR(carrier)
		if err != nil {
			return NodeIR{}, err
		}
		typedInbounds = append(typedInbounds, built)
	}

	typedOutbounds := make([]outbound.OutboundIR, 0, len(resolved.Outbounds))
	for i := range resolved.Outbounds {
		neutral := resolved.Outbounds[i]
		carrier := outboundCarriers[neutral.ID]
		carrier.ResolvedOutbound = neutral
		built, err := buildOutboundIR(carrier)
		if err != nil {
			return NodeIR{}, err
		}
		typedOutbounds = append(typedOutbounds, built)
	}

	return NodeIR{
		Relays:             input.Relays,
		Resolved:           resolvedNode,
		Inbounds:           typedInbounds,
		Outbounds:          typedOutbounds,
		Warnings:           normalized.Warnings,
		Validation:         validation,
		NeutralFingerprint: ir.ComputeIRFingerprint(resolvedNode),
	}, nil
}

func resolveNode(
	draft ir.NormalizedDraft,
	inboundCarriers map[string]inbound.ResolvedInbound,
	profiles []ir.Profile,
) (ir.ResolvedIR, error) {
	if len(draft.Inbounds) == 0 {
		return ir.ResolveReferences(draft, nil, profiles).Into()
	}

	resolved := ir.ResolvedIR{
		SchemaVersion: draft.SchemaVersion,
		NodeID:        draft.NodeID,
		Inbounds:      make([]ir.ResolvedInbound, 0, len(draft.Inbounds)),
	}
	for i := range draft.Inbounds {
		inboundDraft := draft
		inboundDraft.Inbounds = []ir.InboundConfig{draft.Inbounds[i]}
		part, err := ir.ResolveReferences(
			inboundDraft,
			inboundCarriers[draft.Inbounds[i].ID].Clients,
			profiles,
		).Into()
		if err != nil {
			return ir.ResolvedIR{}, err
		}
		if i == 0 {
			resolved.Outbounds = part.Outbounds
		}
		resolved.Inbounds = append(resolved.Inbounds, part.Inbounds...)
	}
	return resolved, nil
}

func buildInboundIR(value inbound.ResolvedInbound) (inbound.InboundIR, error) {
	switch value.Protocol {
	case ir.ProtocolVLESS:
		return inbound.BuildVLESSInboundIR(value, value.Clients)
	case ir.ProtocolHysteria2:
		return inbound.BuildHysteria2InboundIR(value, value.Clients)
	default:
		return inbound.InboundIR{}, nodeInputError(
			"inbound protocol has no builder",
			value.ID,
			"inbound",
			objectPath("inbounds", value.ID, "protocol"),
		)
	}
}

func buildOutboundIR(value outbound.ResolvedOutbound) (outbound.OutboundIR, error) {
	switch value.Protocol {
	case ir.ProtocolFreedom:
		return outbound.BuildFreedomOutboundIR(value)
	case ir.ProtocolVLESS:
		return outbound.BuildVLESSOutboundIR(value)
	case ir.ProtocolHysteria2:
		return outbound.BuildHysteria2OutboundIR(value)
	case ir.ProtocolWireGuard:
		return outbound.BuildWireGuardOutboundIR(value)
	case ir.ProtocolSocks:
		return outbound.BuildSocksOutboundIR(value)
	case ir.ProtocolHTTP:
		return outbound.BuildHTTPOutboundIR(value)
	case ir.ProtocolBlackhole:
		return outbound.BuildBlackholeOutboundIR(value)
	default:
		return outbound.OutboundIR{}, nodeInputError(
			"outbound protocol has no builder",
			value.ID,
			"outbound",
			objectPath("outbounds", value.ID, "protocol"),
		)
	}
}

func indexInboundCarriers(carriers []inbound.ResolvedInbound) (map[string]inbound.ResolvedInbound, error) {
	byID := make(map[string]inbound.ResolvedInbound, len(carriers))
	for i := range carriers {
		carrier := carriers[i]
		if carrier.ID == "" {
			return nil, nodeInputError(
				"inbound carrier id is required",
				carrier.ID,
				"inbound",
				fmt.Sprintf("inbound_carriers[%d].id", i),
			)
		}
		if _, exists := byID[carrier.ID]; exists {
			return nil, nodeInputError(
				"inbound carrier id is duplicated",
				carrier.ID,
				"inbound",
				objectPath("inbound_carriers", carrier.ID, "id"),
			)
		}
		if err := validateClientDirectory(carrier.ID, carrier.Clients); err != nil {
			return nil, err
		}
		byID[carrier.ID] = carrier
	}
	return byID, nil
}

func indexOutboundCarriers(carriers []outbound.ResolvedOutbound) (map[string]outbound.ResolvedOutbound, error) {
	byID := make(map[string]outbound.ResolvedOutbound, len(carriers))
	for i := range carriers {
		carrier := carriers[i]
		if carrier.ID == "" {
			return nil, nodeInputError(
				"outbound carrier id is required",
				carrier.ID,
				"outbound",
				fmt.Sprintf("outbound_carriers[%d].id", i),
			)
		}
		if _, exists := byID[carrier.ID]; exists {
			return nil, nodeInputError(
				"outbound carrier id is duplicated",
				carrier.ID,
				"outbound",
				objectPath("outbound_carriers", carrier.ID, "id"),
			)
		}
		byID[carrier.ID] = carrier
	}
	return byID, nil
}

func validateClientDirectory(inboundID string, clients []ir.GlobalClient) error {
	seen := make(map[string]struct{}, len(clients))
	for i := range clients {
		clientID := clients[i].ID
		if clientID == "" {
			continue
		}
		if _, exists := seen[clientID]; exists {
			return nodeInputError(
				"inbound carrier client id is duplicated",
				clientID,
				"client",
				fmt.Sprintf("inbounds[id=%s].clients[%d].id", inboundID, i),
			)
		}
		seen[clientID] = struct{}{}
	}
	return nil
}

func validateInboundAlignment(
	draft ir.NormalizedDraft,
	carriers []inbound.ResolvedInbound,
	byID map[string]inbound.ResolvedInbound,
) error {
	expected := make(map[string]struct{}, len(draft.Inbounds))
	for i := range draft.Inbounds {
		id := draft.Inbounds[i].ID
		if id == "" {
			return nodeInputError("inbound id is required", id, "inbound", "inbounds[].id")
		}
		if _, exists := expected[id]; exists {
			return nodeInputError("inbound id is duplicated", id, "inbound", objectPath("inbounds", id, "id"))
		}
		expected[id] = struct{}{}
		if _, exists := byID[id]; !exists {
			return nodeInputError("inbound carrier is missing", id, "inbound", objectPath("inbounds", id, "carrier"))
		}
	}
	for i := range carriers {
		id := carriers[i].ID
		if _, exists := expected[id]; !exists {
			return nodeInputError("inbound carrier is extra", id, "inbound", objectPath("inbound_carriers", id, "id"))
		}
	}
	return nil
}

func validateOutboundAlignment(
	draft ir.NormalizedDraft,
	carriers []outbound.ResolvedOutbound,
	byID map[string]outbound.ResolvedOutbound,
) error {
	expected := make(map[string]struct{}, len(draft.Outbounds))
	for i := range draft.Outbounds {
		id := draft.Outbounds[i].ID
		if id == "" {
			return nodeInputError("outbound id is required", id, "outbound", "outbounds[].id")
		}
		if _, exists := expected[id]; exists {
			return nodeInputError("outbound id is duplicated", id, "outbound", objectPath("outbounds", id, "id"))
		}
		expected[id] = struct{}{}
		if _, exists := byID[id]; !exists {
			return nodeInputError("outbound carrier is missing", id, "outbound", objectPath("outbounds", id, "carrier"))
		}
	}
	for i := range carriers {
		id := carriers[i].ID
		if _, exists := expected[id]; !exists {
			return nodeInputError("outbound carrier is extra", id, "outbound", objectPath("outbound_carriers", id, "id"))
		}
	}
	return nil
}

func graphValidationError(report ir.ValidationReport) error {
	err := ir.ErrValidationGraph.WithOp(buildNodeIROperation)
	for i := range report.Findings {
		finding := report.Findings[i]
		if finding.Severity != ir.SeverityError {
			continue
		}
		return err.WithContext(
			"object_id", finding.ObjectID,
			"object_type", finding.ObjectType,
			"path", finding.Path,
			"validation_code", finding.Code,
		)
	}
	return err
}

func nodeInputError(message, objectID, objectType, path string) error {
	err := derr.New(CodeNodeInputInvalid, message)
	return err.WithOp(buildNodeIROperation).WithContext(
		"object_id", objectID,
		"object_type", objectType,
		"path", path,
	)
}

func objectPath(collection, objectID, field string) string {
	if objectID == "" {
		return collection + "[]." + field
	}
	return fmt.Sprintf("%s[id=%s].%s", collection, objectID, field)
}
