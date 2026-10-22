package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

const (
	// CodeCompileNode identifies an invalid explicit compiler input or a final
	// mapping that cannot be located in the produced JSON.
	CodeCompileNode derr.Code = "xray.compiler.node_invalid"

	compileNodeOperation        = "compiler.CompileNode"
	currentXrayTargetVersion    = "26.7.28"
	currentXrayTargetVersionTag = "v26.7.28"
)

// ErrCompileNode matches errors raised by the total-node compiler itself.
var ErrCompileNode = derr.New(CodeCompileNode, "node compilation failed")

// CompileInput is the explicit same-snapshot input for CompileNode. Node must
// be the result of one real xraymodel.BuildNodeIR call; the remaining values
// are supplied by the caller from that same frozen snapshot.
type CompileInput struct {
	Node                 xraymodel.NodeIR
	ClientStatIdentities []ClientStatIdentity
	CoreType             string
	TargetVersion        string
	APIAddress           string
	RawPatchPresent      bool
	RawPatch             any
}

// OutboundIdentity records a model outbound's actual tag and Core protocol in
// the final JSON. Raw-only patch outbounds intentionally have no model ID and
// are not added to this mapping.
type OutboundIdentity struct {
	OutboundID string
	Tag        string
	Protocol   string
}

// CompiledNode is the atomic final artifact returned by CompileNode. Config,
// JSON, identity maps, and Trace all describe the same final configuration.
type CompiledNode struct {
	ServiceIdentities  []ServiceIdentity
	RelayOutbounds     []RelayOutboundIdentity
	NodeID             string
	CoreType           string
	TargetVersion      string
	APIAddress         string
	Config             map[string]any
	JSON               []byte
	ClientIdentities   []ClientIdentity
	InboundBindings    []InboundBinding
	OutboundIdentities []OutboundIdentity
	Warnings           []ir.Warning
	Validation         ir.ValidationReport
	Trace              TraceMap
}

// CompileNode assembles the current Xray compiler path from one real PM05
// BuildNodeIR result and explicit same-snapshot metadata. The current
// implementation supports and verifies Xray 26.7.28 (and its official v-tag
// spelling); other targets are explicitly unsupported until a renderer is
// delivered for them.
func CompileNode(input CompileInput) (CompiledNode, error) {
	targetVersion, err := normalizeTargetVersion(input.TargetVersion)
	if err != nil {
		return CompiledNode{}, err
	}
	if input.CoreType != "xray" {
		return CompiledNode{}, compileNodeInputError(
			"core_type",
			"core type is unsupported",
			fmt.Errorf("got %q", input.CoreType),
		)
	}

	localAPI, err := CompileLocalAPI(input.APIAddress)
	if err != nil {
		return CompiledNode{}, compileNodeInputError("api_address", "API address is invalid", err)
	}

	compiledInbounds, err := CompileInbounds(input.Node.Inbounds, input.ClientStatIdentities)
	if err != nil {
		return CompiledNode{}, err
	}
	compiledOutbounds, err := CompileOutbounds(input.Node.Outbounds)
	if err != nil {
		return CompiledNode{}, err
	}
	businessRouting, err := CompileMinimalRouting(input.Node.Resolved)
	if err != nil {
		return CompiledNode{}, compileNodeInputError("routing", "routing compilation failed", err)
	}

	config, err := assembleNodeConfig(
		localAPI,
		compiledInbounds,
		compiledOutbounds,
		businessRouting,
		CompilePolicyStats(input.Node.Resolved),
	)
	if err != nil {
		return CompiledNode{}, err
	}

	rawPatchConfig := RawPatchConfig{
		JSON:       config,
		APIAddress: input.APIAddress,
		Inbounds:   compiledInbounds,
		Relays:     input.Node.Relays,
	}
	final := config
	if input.RawPatchPresent {
		final, err = ApplyRawPatch(rawPatchConfig, input.RawPatch)
		if err != nil {
			return CompiledNode{}, err
		}
	} else {
		final, err = canonicalJSONTree(config)
		if err != nil {
			return CompiledNode{}, compileNodeInputError("final_json", "final JSON tree is invalid", err)
		}
		if err := validateRawPatchFinal(final, rawPatchConfig); err != nil {
			return CompiledNode{}, err
		}
	}

	if err := mapTargetVersion(final, targetVersion); err != nil {
		return CompiledNode{}, err
	}
	finalMaps, err := buildFinalMaps(final, compiledInbounds, input.Node.Outbounds)
	if err != nil {
		return CompiledNode{}, err
	}
	trace, err := BuildCompileTrace(input.Node.Resolved, final)
	if err != nil {
		return CompiledNode{}, err
	}
	serviceIdentities := compiledInbounds.ServiceIdentities
	var relayOutbounds []RelayOutboundIdentity
	if len(input.Node.Relays) != 0 {
		serviceIdentities = append([]ServiceIdentity{}, serviceIdentities...)
		relayOutbounds = []RelayOutboundIdentity{}
		trace["service"] = map[string][]string{}
		for _, r := range input.Node.Relays {
			if r.Role == "source" {
				relayOutbounds = append(relayOutbounds, RelayOutboundIdentity{ServiceID: r.ServiceID, LinkID: r.LinkID, Version: r.Version, OutboundID: r.OutboundID})
				trace["service"][r.ServiceID] = append([]string{}, trace["outbound"][r.OutboundID]...)
			} else {
				trace["service"][r.ServiceID] = append([]string{}, trace["inbound"][r.InboundID]...)
			}
		}
	}
	jsonBytes, err := RenderCanonicalJSON(final)
	if err != nil {
		return CompiledNode{}, compileNodeInputError("final_json", "final JSON rendering failed", err)
	}

	return CompiledNode{
		ServiceIdentities:  serviceIdentities,
		RelayOutbounds:     relayOutbounds,
		NodeID:             input.Node.Resolved.NodeID,
		CoreType:           input.CoreType,
		TargetVersion:      targetVersion,
		APIAddress:         input.APIAddress,
		Config:             final,
		JSON:               jsonBytes,
		ClientIdentities:   finalMaps.clientIdentities,
		InboundBindings:    finalMaps.inboundBindings,
		OutboundIdentities: finalMaps.outboundIdentities,
		Warnings:           cloneWarnings(input.Node.Warnings),
		Validation:         cloneValidationReport(input.Node.Validation),
		Trace:              trace,
	}, nil
}

func normalizeTargetVersion(value string) (string, error) {
	switch value {
	case "26.9.9", "v26.9.9":
		return "26.9.9", nil
	case currentXrayTargetVersion, currentXrayTargetVersionTag:
		return currentXrayTargetVersion, nil
	default:
		return "", compileNodeInputError(
			"target_version",
			"target version is unsupported by the current implementation",
			fmt.Errorf("got %q", value),
		)
	}
}

func assembleNodeConfig(
	localAPI CompiledLocalAPI,
	compiledInbounds CompiledInbounds,
	compiledOutbounds []map[string]any,
	businessRouting map[string]any,
	policyStats map[string]any,
) (map[string]any, error) {
	businessRules, ok := businessRouting["rules"].([]any)
	if !ok {
		return nil, compileNodeInputError("routing.rules", "routing rules are invalid", nil)
	}

	inbounds := make([]any, 0, len(compiledInbounds.JSON)+1)
	inbounds = append(inbounds, localAPI.Inbound)
	for _, value := range compiledInbounds.JSON {
		inbounds = append(inbounds, value)
	}

	rules := make([]any, 0, len(businessRules)+1)
	// The local API rule is deliberately the first rule in the final tree.
	rules = append(rules, localAPI.Rule)
	rules = append(rules, businessRules...)

	outbounds := make([]any, 0, len(compiledOutbounds))
	for _, value := range compiledOutbounds {
		outbounds = append(outbounds, value)
	}

	config := map[string]any{
		"api":       localAPI.API,
		"inbounds":  inbounds,
		"outbounds": outbounds,
		"routing":   map[string]any{"rules": rules},
	}
	for key, value := range policyStats {
		config[key] = value
	}
	return config, nil
}

type finalNodeMaps struct {
	clientIdentities   []ClientIdentity
	inboundBindings    []InboundBinding
	outboundIdentities []OutboundIdentity
}

func buildFinalMaps(
	final map[string]any,
	compiledInbounds CompiledInbounds,
	modelOutbounds []outbound.OutboundIR,
) (finalNodeMaps, error) {
	outbounds, err := traceJSONObjects(final, "outbounds", "outbound", "")
	if err != nil {
		return finalNodeMaps{}, err
	}
	outboundIdentities := make([]OutboundIdentity, 0, len(modelOutbounds))
	for _, model := range modelOutbounds {
		if model.ID == "" || model.Tag == "" {
			return finalNodeMaps{}, compileNodeMappingError("outbound", model.ID, "/outbounds", "model outbound needs a stable ID and tag")
		}
		protocol, ok := traceCoreProtocol(model.Protocol)
		if !ok {
			return finalNodeMaps{}, compileNodeMappingError("outbound", model.ID, "/outbounds", "model outbound protocol is unsupported")
		}
		if _, err := findTraceObject(outbounds, model.Tag, protocol, "outbound", model.ID, "/outbounds"); err != nil {
			return finalNodeMaps{}, err
		}
		outboundIdentities = append(outboundIdentities, OutboundIdentity{
			OutboundID: model.ID,
			Tag:        model.Tag,
			Protocol:   protocol,
		})
	}

	return finalNodeMaps{
		// ApplyRawPatch or validateRawPatchFinal has already checked these
		// exact F02 mappings against the final JSON. Keep their stable model
		// order; final JSON array order is not an identity.
		clientIdentities:   compiledInbounds.ClientIdentities,
		inboundBindings:    compiledInbounds.InboundBindings,
		outboundIdentities: outboundIdentities,
	}, nil
}

func canonicalJSONTree(config map[string]any) (map[string]any, error) {
	raw, err := RenderCanonicalJSON(config)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var final map[string]any
	if err := decoder.Decode(&final); err != nil {
		return nil, err
	}
	return final, nil
}

func compileNodeMappingError(objectType, objectID, path, message string) *derr.DomainError {
	return derr.New(CodeCompileNode, message).
		WithOp(compileNodeOperation).
		WithContext("object_type", objectType, "object_id", objectID, "path", path)
}

func cloneValidationReport(report ir.ValidationReport) ir.ValidationReport {
	if report.Findings != nil {
		report.Findings = append([]ir.Validation{}, report.Findings...)
	}
	return report
}

func cloneWarnings(warnings []ir.Warning) []ir.Warning {
	if warnings == nil {
		return nil
	}
	return append([]ir.Warning{}, warnings...)
}

func compileNodeInputError(path, message string, cause error) *derr.DomainError {
	err := derr.New(CodeCompileNode, message).
		WithOp(compileNodeOperation).
		WithContext("path", path)
	if cause != nil {
		err = err.WithWrap(cause)
	}
	return err
}
