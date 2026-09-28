package quota

import (
	"context"
	"encoding/json"
	"fmt"
)

// InboundRemover removes one handler from the running Core by its actual tag.
type InboundRemover interface {
	RemoveInbound(context.Context, string) error
}

// InboundDisableRequest contains the plan and complete configuration captured
// by the same caller snapshot as the requested stable inbound ID.
type InboundDisableRequest struct {
	Plan           EnforcementPlan
	InboundID      string
	CompleteConfig []byte
}

// DisableInbound resolves one stable inbound ID to the unique actual business
// tag in the same complete Xray configuration, then removes that handler once.
func DisableInbound(ctx context.Context, provider InboundRemover, request InboundDisableRequest) error {
	if provider == nil {
		return fmt.Errorf("quota: DisableInbound inbound_id=%q: nil provider", request.InboundID)
	}

	inbound, actualTag, err := resolveInbound(request)
	if err != nil {
		return fmt.Errorf("quota: DisableInbound inbound_id=%q: %w", request.InboundID, err)
	}
	if ctx == nil {
		return fmt.Errorf("quota: DisableInbound inbound_id=%q tag=%q: nil context", request.InboundID, actualTag)
	}
	if err := provider.RemoveInbound(ctx, actualTag); err != nil {
		return fmt.Errorf("quota: DisableInbound inbound_id=%q tag=%q protocol=%q: %w", request.InboundID, actualTag, inbound.Protocol, err)
	}
	return nil
}

func resolveInbound(request InboundDisableRequest) (InboundPlan, string, error) {
	if request.InboundID == "" {
		return InboundPlan{}, "", fmt.Errorf("stable inbound ID is empty")
	}

	var selected InboundPlan
	found := false
	planTags := make(map[string]string, len(request.Plan.Inbounds))
	for index, inbound := range request.Plan.Inbounds {
		if inbound.InboundID == request.InboundID {
			if found {
				return InboundPlan{}, "", fmt.Errorf("plan has duplicate inbound ID at index %d", index)
			}
			selected = inbound
			found = true
		}
		if inbound.XrayTag == "" {
			continue
		}
		if priorID, exists := planTags[inbound.XrayTag]; exists && priorID != inbound.InboundID {
			return InboundPlan{}, "", fmt.Errorf("plan has conflicting inbound tag %q for IDs %q and %q", inbound.XrayTag, priorID, inbound.InboundID)
		}
		planTags[inbound.XrayTag] = inbound.InboundID
	}
	if !found {
		return InboundPlan{}, "", fmt.Errorf("plan has no inbound ID")
	}
	if selected.XrayTag == "" {
		return InboundPlan{}, "", fmt.Errorf("plan inbound has empty Xray tag")
	}
	if selected.Protocol != "vless" && selected.Protocol != "hysteria" {
		return InboundPlan{}, "", fmt.Errorf("plan inbound tag %q has unsupported protocol %q", selected.XrayTag, selected.Protocol)
	}

	tagCount := 0
	var configProtocol string
	var root map[string]json.RawMessage
	if err := json.Unmarshal(request.CompleteConfig, &root); err != nil {
		return InboundPlan{}, "", fmt.Errorf("complete config: invalid JSON: %w", err)
	}
	if root == nil {
		return InboundPlan{}, "", fmt.Errorf("complete config: root must be a JSON object")
	}
	rawInbounds, ok := root["inbounds"]
	if !ok {
		return InboundPlan{}, "", fmt.Errorf("complete config: inbounds is missing")
	}
	var inbounds []json.RawMessage
	if err := json.Unmarshal(rawInbounds, &inbounds); err != nil || inbounds == nil {
		if err != nil {
			return InboundPlan{}, "", fmt.Errorf("complete config: inbounds must be an array: %w", err)
		}
		return InboundPlan{}, "", fmt.Errorf("complete config: inbounds must be an array")
	}
	for index, rawInbound := range inbounds {
		var configInbound map[string]json.RawMessage
		if err := json.Unmarshal(rawInbound, &configInbound); err != nil || configInbound == nil {
			if err != nil {
				return InboundPlan{}, "", fmt.Errorf("complete config inbounds[%d]: must be an object: %w", index, err)
			}
			return InboundPlan{}, "", fmt.Errorf("complete config inbounds[%d]: must be an object", index)
		}
		var tag string
		rawTag, hasTag := configInbound["tag"]
		if !hasTag {
			continue
		}
		if err := json.Unmarshal(rawTag, &tag); err != nil {
			return InboundPlan{}, "", fmt.Errorf("complete config inbounds[%d].tag: must be a string: %w", index, err)
		}
		if tag != selected.XrayTag {
			continue
		}
		tagCount++
		rawProtocol, hasProtocol := configInbound["protocol"]
		if !hasProtocol {
			return InboundPlan{}, "", fmt.Errorf("complete config inbound tag %q: protocol is missing", tag)
		}
		if err := json.Unmarshal(rawProtocol, &configProtocol); err != nil {
			return InboundPlan{}, "", fmt.Errorf("complete config inbound tag %q: protocol must be a string: %w", tag, err)
		}
	}
	if tagCount == 0 {
		return InboundPlan{}, "", fmt.Errorf("complete config has no inbound tag %q", selected.XrayTag)
	}
	if tagCount != 1 {
		return InboundPlan{}, "", fmt.Errorf("complete config has duplicate inbound tag %q", selected.XrayTag)
	}
	if configProtocol != selected.Protocol {
		return InboundPlan{}, "", fmt.Errorf("complete config inbound tag %q protocol %q conflicts with plan protocol %q", selected.XrayTag, configProtocol, selected.Protocol)
	}
	return selected, selected.XrayTag, nil
}
