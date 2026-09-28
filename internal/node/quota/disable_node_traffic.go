package quota

import (
	"context"
	"encoding/json"
	"fmt"
)

// NodeTrafficDisableRequest carries one complete plan and its matching Xray JSON.
type NodeTrafficDisableRequest struct {
	Plan           EnforcementPlan
	CompleteConfig []byte
}

// DisableNodeTraffic removes every business inbound from the running Core when
// the node quota is exhausted. The caller owns reapplication after a rebuild.
func DisableNodeTraffic(ctx context.Context, provider InboundRemover, request NodeTrafficDisableRequest) ([]string, error) {
	if ctx == nil {
		return nil, fmt.Errorf("quota: DisableNodeTraffic: nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("quota: DisableNodeTraffic: context: %w", err)
	}
	if provider == nil {
		return nil, fmt.Errorf("quota: DisableNodeTraffic: nil provider")
	}
	if request.Plan.Node.Allowed || request.Plan.Node.Reason != "node_quota" {
		return nil, fmt.Errorf("quota: DisableNodeTraffic: node decision is not exhausted node quota")
	}
	if len(request.Plan.Inbounds) == 0 {
		return nil, fmt.Errorf("quota: DisableNodeTraffic: no business inbounds in plan")
	}

	businessTags, err := nodeBusinessInboundTags(request.CompleteConfig)
	if err != nil {
		return nil, fmt.Errorf("quota: DisableNodeTraffic: %w", err)
	}
	if len(businessTags) == 0 {
		return nil, fmt.Errorf("quota: DisableNodeTraffic: no business inbounds in complete config")
	}
	seenIDs := make(map[string]bool, len(request.Plan.Inbounds))
	seenTags := make(map[string]bool, len(request.Plan.Inbounds))
	for _, inbound := range request.Plan.Inbounds {
		if seenIDs[inbound.InboundID] {
			return nil, fmt.Errorf("quota: DisableNodeTraffic: duplicate plan inbound ID %q", inbound.InboundID)
		}
		seenIDs[inbound.InboundID] = true
		if seenTags[inbound.XrayTag] {
			return nil, fmt.Errorf("quota: DisableNodeTraffic: duplicate plan inbound tag %q", inbound.XrayTag)
		}
		seenTags[inbound.XrayTag] = true
		if _, _, err := resolveInbound(InboundDisableRequest{
			Plan: request.Plan, InboundID: inbound.InboundID, CompleteConfig: request.CompleteConfig,
		}); err != nil {
			return nil, fmt.Errorf("quota: DisableNodeTraffic inbound_id=%q tag=%q: %w", inbound.InboundID, inbound.XrayTag, err)
		}
		if businessTags[inbound.XrayTag] != inbound.Protocol {
			return nil, fmt.Errorf("quota: DisableNodeTraffic inbound_id=%q tag=%q: no matching business inbound in complete config", inbound.InboundID, inbound.XrayTag)
		}
	}
	if len(seenTags) != len(businessTags) {
		return nil, fmt.Errorf("quota: DisableNodeTraffic: plan has %d business inbounds, complete config has %d", len(seenTags), len(businessTags))
	}

	var removed []string
	for _, inbound := range request.Plan.Inbounds {
		if err := DisableInbound(ctx, provider, InboundDisableRequest{
			Plan: request.Plan, InboundID: inbound.InboundID, CompleteConfig: request.CompleteConfig,
		}); err != nil {
			return removed, fmt.Errorf("quota: DisableNodeTraffic inbound_id=%q tag=%q: %w", inbound.InboundID, inbound.XrayTag, err)
		}
		removed = append(removed, inbound.InboundID)
	}
	return removed, nil
}

func nodeBusinessInboundTags(config []byte) (map[string]string, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(config, &root); err != nil {
		return nil, fmt.Errorf("complete config: invalid JSON: %w", err)
	}
	if root == nil {
		return nil, fmt.Errorf("complete config: root must be a JSON object")
	}
	var inbounds []json.RawMessage
	if err := json.Unmarshal(root["inbounds"], &inbounds); err != nil {
		return nil, fmt.Errorf("complete config: inbounds must be an array: %w", err)
	}
	if inbounds == nil {
		return nil, fmt.Errorf("complete config: inbounds must be an array")
	}
	business := make(map[string]string)
	for index, raw := range inbounds {
		var inbound map[string]json.RawMessage
		if err := json.Unmarshal(raw, &inbound); err != nil {
			return nil, fmt.Errorf("complete config inbounds[%d]: must be an object: %w", index, err)
		}
		if inbound == nil {
			return nil, fmt.Errorf("complete config inbounds[%d]: must be an object", index)
		}
		var protocol string
		if err := json.Unmarshal(inbound["protocol"], &protocol); err != nil {
			return nil, fmt.Errorf("complete config inbounds[%d].protocol: must be a string: %w", index, err)
		}
		if protocol == "" {
			return nil, fmt.Errorf("complete config inbounds[%d].protocol: must be a nonempty string", index)
		}
		if protocol != "vless" && protocol != "hysteria" {
			continue
		}
		var tag string
		if err := json.Unmarshal(inbound["tag"], &tag); err != nil {
			return nil, fmt.Errorf("complete config inbounds[%d].tag: business inbound needs a string: %w", index, err)
		}
		if tag == "" {
			return nil, fmt.Errorf("complete config inbounds[%d].tag: business inbound needs a nonempty string", index)
		}
		if _, exists := business[tag]; exists {
			return nil, fmt.Errorf("complete config: duplicate business inbound tag %q", tag)
		}
		business[tag] = protocol
	}
	return business, nil
}
