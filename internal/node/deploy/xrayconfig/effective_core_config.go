// Package xrayconfig prepares the Xray-specific content of a Node deployment.
package xrayconfig

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/wcyws/xui/internal/node/quota"
)

// PrepareEffectiveConfig filters the original complete Core config with a
// matched, already evaluated plan. It does not change original or any runtime
// state. The caller owns revision and policy source pairing.
func PrepareEffectiveConfig(original []byte, plan quota.EnforcementPlan) ([]byte, error) {
	if !json.Valid(original) || !isObject(original) {
		return nil, fmt.Errorf("effective Xray config: root must be a JSON object")
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(original, &root); err != nil {
		return nil, fmt.Errorf("effective Xray config: decode root: %w", err)
	}
	var inbounds []json.RawMessage
	if err := json.Unmarshal(root["inbounds"], &inbounds); err != nil || inbounds == nil {
		return nil, fmt.Errorf("effective Xray config: inbounds must be an array")
	}

	byTag := make(map[string]quota.InboundPlan, len(plan.Inbounds))
	seenIDs := make(map[string]bool, len(plan.Inbounds))
	for _, inbound := range plan.Inbounds {
		if inbound.InboundID == "" || inbound.XrayTag == "" || seenIDs[inbound.InboundID] {
			return nil, fmt.Errorf("effective Xray config: missing or duplicate plan inbound ID %q", inbound.InboundID)
		}
		if _, exists := byTag[inbound.XrayTag]; exists {
			return nil, fmt.Errorf("effective Xray config: duplicate plan tag %q", inbound.XrayTag)
		}
		if !plan.Node.Allowed && inbound.Decision.Allowed {
			return nil, fmt.Errorf("effective Xray config: inbound %q contradicts denied node", inbound.InboundID)
		}
		seenIDs[inbound.InboundID] = true
		byTag[inbound.XrayTag] = inbound
	}

	seenTags := make(map[string]bool, len(inbounds))
	matched := make(map[string]bool, len(plan.Inbounds))
	for index, raw := range inbounds {
		if !isObject(raw) {
			return nil, fmt.Errorf("effective Xray config: inbounds[%d] must be an object", index)
		}
		var source struct {
			Tag      string          `json:"tag"`
			Protocol string          `json:"protocol"`
			Settings json.RawMessage `json:"settings"`
		}
		if err := json.Unmarshal(raw, &source); err != nil {
			return nil, fmt.Errorf("effective Xray config: inbounds[%d]: %w", index, err)
		}
		if source.Tag != "" {
			if seenTags[source.Tag] {
				return nil, fmt.Errorf("effective Xray config: duplicate inbound tag %q", source.Tag)
			}
			seenTags[source.Tag] = true
		}
		if source.Protocol != "vless" && source.Protocol != "hysteria" {
			continue
		}
		if source.Tag == "" {
			return nil, fmt.Errorf("effective Xray config: business inbound %d needs a tag", index)
		}
		planned, ok := byTag[source.Tag]
		if !ok || planned.Protocol != source.Protocol {
			return nil, fmt.Errorf("effective Xray config: inbound %q has no matching plan protocol", source.Tag)
		}
		matched[source.Tag] = true
		if !isObject(source.Settings) {
			return nil, fmt.Errorf("effective Xray config: inbound %q settings must be an object", source.Tag)
		}
		var settings map[string]json.RawMessage
		if err := json.Unmarshal(source.Settings, &settings); err != nil {
			return nil, fmt.Errorf("effective Xray config: inbound %q settings: %w", source.Tag, err)
		}
		var clients []json.RawMessage
		if err := json.Unmarshal(settings["clients"], &clients); err != nil || clients == nil {
			return nil, fmt.Errorf("effective Xray config: inbound %q settings.clients must be an array", source.Tag)
		}
		if len(clients) != len(planned.Members) {
			return nil, fmt.Errorf("effective Xray config: inbound %q client count differs from plan", source.Tag)
		}
		members := make(map[string]quota.MemberPlan, len(planned.Members))
		seenClients := make(map[string]bool, len(planned.Members))
		for _, member := range planned.Members {
			if member.IdentityID() == "" || member.XrayUserStatIdentity == "" || seenClients[member.IdentityID()] {
				return nil, fmt.Errorf("effective Xray config: inbound %q has missing or duplicate plan client ID %q", source.Tag, member.ClientID)
			}
			if _, exists := members[member.XrayUserStatIdentity]; exists {
				return nil, fmt.Errorf("effective Xray config: inbound %q has duplicate plan email %q", source.Tag, member.XrayUserStatIdentity)
			}
			if member.Decision.Allowed && (!plan.Node.Allowed || !planned.Decision.Allowed) {
				return nil, fmt.Errorf("effective Xray config: inbound %q client %q contradicts denied parent", source.Tag, member.ClientID)
			}
			seenClients[member.IdentityID()] = true
			members[member.XrayUserStatIdentity] = member
		}
		allowed := make([]json.RawMessage, 0, len(clients))
		seenEmails := make(map[string]bool, len(clients))
		for clientIndex, client := range clients {
			if !isObject(client) {
				return nil, fmt.Errorf("effective Xray config: inbound %q client %d must be an object", source.Tag, clientIndex)
			}
			var identity struct {
				Email string `json:"email"`
			}
			if err := json.Unmarshal(client, &identity); err != nil || identity.Email == "" {
				return nil, fmt.Errorf("effective Xray config: inbound %q client %d needs an email", source.Tag, clientIndex)
			}
			if seenEmails[identity.Email] {
				return nil, fmt.Errorf("effective Xray config: inbound %q has duplicate config email %q", source.Tag, identity.Email)
			}
			seenEmails[identity.Email] = true
			member, ok := members[identity.Email]
			if !ok {
				return nil, fmt.Errorf("effective Xray config: inbound %q email %q has no plan member", source.Tag, identity.Email)
			}
			if plan.Node.Allowed && planned.Decision.Allowed && member.Decision.Allowed {
				allowed = append(allowed, client)
			}
		}
		encodedClients, err := json.Marshal(allowed)
		if err != nil {
			return nil, fmt.Errorf("effective Xray config: inbound %q clients: %w", source.Tag, err)
		}
		settings["clients"] = encodedClients
		encodedSettings, err := json.Marshal(settings)
		if err != nil {
			return nil, fmt.Errorf("effective Xray config: inbound %q settings: %w", source.Tag, err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return nil, fmt.Errorf("effective Xray config: inbound %q: %w", source.Tag, err)
		}
		fields["settings"] = encodedSettings
		inbounds[index], err = json.Marshal(fields)
		if err != nil {
			return nil, fmt.Errorf("effective Xray config: inbound %q: %w", source.Tag, err)
		}
	}
	for tag := range byTag {
		if !matched[tag] {
			return nil, fmt.Errorf("effective Xray config: plan tag %q has no business inbound", tag)
		}
	}
	encodedInbounds, err := json.Marshal(inbounds)
	if err != nil {
		return nil, fmt.Errorf("effective Xray config: encode inbounds: %w", err)
	}
	root["inbounds"] = encodedInbounds
	result, err := json.Marshal(root)
	if err != nil {
		return nil, fmt.Errorf("effective Xray config: encode root: %w", err)
	}
	return result, nil
}

func isObject(raw []byte) bool {
	return bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{"))
}
