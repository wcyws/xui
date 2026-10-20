package quota

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/wcyws/xui/internal/node/xray"
)

type applyInbound struct {
	plan InboundPlan
}

type applyVLESSTarget struct {
	inboundID string
	tag       string
	email     string
	user      xray.VLESSUser
}

type applyClient struct {
	id       string
	decision Decision
	hysteria bool
	vless    []applyVLESSTarget
}

type applyTargets struct {
	inbounds    []applyInbound
	clients     []applyClient
	hasHysteria bool
}

// matchApplyTargets pairs every P0 user in the original complete configuration
// with the same snapshot's stable plan identity before any Core or DB action.
func matchApplyTargets(plan EnforcementPlan, config []byte) (applyTargets, error) {
	var root struct {
		Inbounds []json.RawMessage `json:"inbounds"`
	}
	if err := json.Unmarshal(config, &root); err != nil || root.Inbounds == nil {
		return applyTargets{}, fmt.Errorf("complete config needs an inbounds array: %w", jsonError(err))
	}
	if len(plan.Inbounds) == 0 {
		if _, err := managementOnlyConfig(config); err != nil {
			return applyTargets{}, err
		}
		return applyTargets{}, nil
	}
	type sourceInbound struct {
		Tag      string `json:"tag"`
		Protocol string `json:"protocol"`
		Settings struct {
			Clients []json.RawMessage `json:"clients"`
		} `json:"settings"`
	}
	byTag := make(map[string]sourceInbound, len(root.Inbounds))
	for index, raw := range root.Inbounds {
		if trimmed := bytes.TrimSpace(raw); len(trimmed) == 0 || trimmed[0] != '{' {
			return applyTargets{}, fmt.Errorf("config inbounds[%d] must be an object", index)
		}
		var source sourceInbound
		if err := json.Unmarshal(raw, &source); err != nil {
			return applyTargets{}, fmt.Errorf("config inbounds[%d]: %w", index, err)
		}
		if source.Tag != "" {
			if _, duplicate := byTag[source.Tag]; duplicate {
				return applyTargets{}, fmt.Errorf("duplicate config inbound tag %q", source.Tag)
			}
			byTag[source.Tag] = source
		}
		if (source.Protocol == "vless" || source.Protocol == "hysteria") &&
			(source.Tag == "" || source.Settings.Clients == nil) {
			return applyTargets{}, fmt.Errorf("business inbound %d needs tag and settings.clients", index)
		}
	}

	matched := make(map[string]bool, len(plan.Inbounds))
	seenIDs := make(map[string]bool, len(plan.Inbounds))
	clientIndex := make(map[string]int)
	targets := applyTargets{inbounds: make([]applyInbound, 0, len(plan.Inbounds))}
	for _, inbound := range plan.Inbounds {
		if inbound.InboundID == "" || inbound.XrayTag == "" || seenIDs[inbound.InboundID] || matched[inbound.XrayTag] {
			return applyTargets{}, fmt.Errorf("invalid or duplicate plan inbound ID/tag %q/%q", inbound.InboundID, inbound.XrayTag)
		}
		seenIDs[inbound.InboundID] = true
		matched[inbound.XrayTag] = true
		source, ok := byTag[inbound.XrayTag]
		if !ok || source.Protocol != inbound.Protocol || (source.Protocol != "vless" && source.Protocol != "hysteria") {
			return applyTargets{}, fmt.Errorf("plan inbound %q tag %q has no matching business config", inbound.InboundID, inbound.XrayTag)
		}
		if len(inbound.Members) != len(source.Settings.Clients) {
			return applyTargets{}, fmt.Errorf("inbound %q member count differs from config", inbound.InboundID)
		}
		wantInbound := Decision{Allowed: true}
		if !plan.Node.Allowed {
			wantInbound = Decision{Reason: "parent_disabled"}
		} else if len(inbound.Members) == 0 {
			wantInbound = Decision{Reason: "no_members"}
		}
		if inbound.Decision != wantInbound {
			return applyTargets{}, fmt.Errorf("inbound %q decision contradicts node or members", inbound.InboundID)
		}
		targets.inbounds = append(targets.inbounds, applyInbound{plan: inbound})
		if inbound.Protocol == "hysteria" {
			targets.hasHysteria = true
		}
		byEmail := make(map[string]xray.VLESSUser, len(source.Settings.Clients))
		for index, raw := range source.Settings.Clients {
			var user struct {
				Email string `json:"email"`
				ID    string `json:"id"`
				Flow  string `json:"flow"`
			}
			if err := json.Unmarshal(raw, &user); err != nil || user.Email == "" {
				return applyTargets{}, fmt.Errorf("inbound %q config client %d needs an email: %w", inbound.InboundID, index, jsonError(err))
			}
			if _, duplicate := byEmail[user.Email]; duplicate {
				return applyTargets{}, fmt.Errorf("inbound %q duplicate config email %q", inbound.InboundID, user.Email)
			}
			if inbound.Protocol == "vless" && user.ID == "" {
				return applyTargets{}, fmt.Errorf("inbound %q VLESS client %d has no UUID", inbound.InboundID, index)
			}
			byEmail[user.Email] = xray.VLESSUser{UUID: user.ID, CoreEmail: user.Email, Flow: user.Flow}
		}
		seenEmails := make(map[string]bool, len(inbound.Members))
		for _, member := range inbound.Members {
			user, exists := byEmail[member.XrayUserStatIdentity]
			if member.IdentityID() == "" || member.XrayUserStatIdentity == "" || !exists || seenEmails[member.XrayUserStatIdentity] {
				return applyTargets{}, fmt.Errorf("inbound %q has unmatched or duplicate plan client %q", inbound.InboundID, member.ClientID)
			}
			seenEmails[member.XrayUserStatIdentity] = true
			if member.Decision.Allowed && member.Decision.Reason != "" || !member.Decision.Allowed && member.Decision.Reason == "" {
				return applyTargets{}, fmt.Errorf("client %q has contradictory decision", member.ClientID)
			}
			if !plan.Node.Allowed && member.Decision != (Decision{Reason: "parent_disabled"}) {
				return applyTargets{}, fmt.Errorf("client %q contradicts denied node", member.ClientID)
			}
			if member.ServiceID != "" {
				if member.ClientID != "" || inbound.Protocol != "vless" || member.Decision != inbound.Decision {
					return applyTargets{}, fmt.Errorf("service member contradicts its parent or identity")
				}
				// Services inherit A/parent; they have no ordinary Client/B
				// enforcement row and no per-user counter or ledger.
				continue
			}
			position, found := clientIndex[member.ClientID]
			if !found {
				position = len(targets.clients)
				clientIndex[member.ClientID] = position
				targets.clients = append(targets.clients, applyClient{id: member.ClientID, decision: member.Decision})
			} else if targets.clients[position].decision != member.Decision {
				return applyTargets{}, fmt.Errorf("client %q has conflicting decisions across inbounds", member.ClientID)
			}
			if inbound.Protocol == "hysteria" {
				targets.clients[position].hysteria = true
			} else {
				targets.clients[position].vless = append(targets.clients[position].vless,
					applyVLESSTarget{inboundID: inbound.InboundID, tag: inbound.XrayTag, email: user.CoreEmail, user: user})
			}
		}
	}
	for tag, source := range byTag {
		if (source.Protocol == "vless" || source.Protocol == "hysteria") && !matched[tag] {
			return applyTargets{}, fmt.Errorf("config business inbound tag %q has no plan", tag)
		}
	}
	return targets, nil
}

func jsonError(err error) error {
	if err != nil {
		return err
	}
	return fmt.Errorf("missing or invalid value")
}

// matchEffectiveConfig checks that the caller's prepared candidate contains
// exactly the users allowed by the plan, with authentication from the original.
func matchEffectiveConfig(plan EnforcementPlan, original, effective []byte) error {
	if len(plan.Inbounds) == 0 {
		source, err := managementOnlyConfig(original)
		if err != nil {
			return err
		}
		candidate, err := managementOnlyConfig(effective)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(source, candidate) {
			return fmt.Errorf("management-only effective config differs from complete source")
		}
		return nil
	}
	type inboundConfig struct {
		Tag      string `json:"tag"`
		Protocol string `json:"protocol"`
		Settings struct {
			Clients []json.RawMessage `json:"clients"`
		} `json:"settings"`
	}
	var source, candidate struct {
		Inbounds []inboundConfig `json:"inbounds"`
	}
	if err := json.Unmarshal(original, &source); err != nil {
		return fmt.Errorf("decode original: %w", err)
	}
	if err := json.Unmarshal(effective, &candidate); err != nil || candidate.Inbounds == nil {
		return fmt.Errorf("effective config needs an inbounds array: %w", jsonError(err))
	}
	byTag := make(map[string]inboundConfig, len(source.Inbounds))
	for _, inbound := range source.Inbounds {
		if inbound.Protocol == "vless" || inbound.Protocol == "hysteria" {
			byTag[inbound.Tag] = inbound
		}
	}
	plans := make(map[string]InboundPlan, len(plan.Inbounds))
	for _, inbound := range plan.Inbounds {
		plans[inbound.XrayTag] = inbound
	}
	seen := make(map[string]bool, len(plan.Inbounds))
	for _, inbound := range candidate.Inbounds {
		if inbound.Protocol != "vless" && inbound.Protocol != "hysteria" {
			continue
		}
		planned, exists := plans[inbound.Tag]
		if !exists || seen[inbound.Tag] || planned.Protocol != inbound.Protocol || inbound.Settings.Clients == nil {
			return fmt.Errorf("effective inbound %q has unmatched tag, protocol or clients", inbound.Tag)
		}
		seen[inbound.Tag] = true
		originalInbound := byTag[inbound.Tag]
		originalClients := make(map[string]any, len(originalInbound.Settings.Clients))
		for _, raw := range originalInbound.Settings.Clients {
			var object map[string]any
			if err := json.Unmarshal(raw, &object); err != nil {
				return fmt.Errorf("original inbound %q client: %w", inbound.Tag, err)
			}
			originalClients[object["email"].(string)] = object
		}
		allowed := make(map[string]bool, len(planned.Members))
		if plan.Node.Allowed && planned.Decision.Allowed {
			for _, member := range planned.Members {
				if member.Decision.Allowed {
					allowed[member.XrayUserStatIdentity] = true
				}
			}
		}
		if len(inbound.Settings.Clients) != len(allowed) {
			return fmt.Errorf("effective inbound %q client count differs from allowed plan", inbound.Tag)
		}
		for _, raw := range inbound.Settings.Clients {
			var object map[string]any
			if err := json.Unmarshal(raw, &object); err != nil {
				return fmt.Errorf("effective inbound %q client: %w", inbound.Tag, err)
			}
			email, ok := object["email"].(string)
			if !ok || !allowed[email] || !reflect.DeepEqual(object, originalClients[email]) {
				return fmt.Errorf("effective inbound %q has extra, duplicate or changed authentication client", inbound.Tag)
			}
			delete(allowed, email)
		}
	}
	if len(seen) != len(plans) {
		return fmt.Errorf("effective config is missing a planned business inbound")
	}
	return nil
}

// MatchRuntimeSource owns the complete management API contract. At this seam,
// an empty business plan must still name exactly its reserved management
// inbound. With no business users to filter, the effective candidate must
// preserve the whole source, including its API and routing configuration.
func managementOnlyConfig(config []byte) (map[string]any, error) {
	var root map[string]any
	if err := json.Unmarshal(config, &root); err != nil {
		return nil, fmt.Errorf("empty business plan requires only the reserved management inbound")
	}
	inbounds, ok := root["inbounds"].([]any)
	if !ok || len(inbounds) != 1 {
		return nil, fmt.Errorf("empty business plan requires only the reserved management inbound")
	}
	inbound, ok := inbounds[0].(map[string]any)
	if !ok || inbound["tag"] != "xui-api" || inbound["protocol"] != "dokodemo-door" {
		return nil, fmt.Errorf("empty business plan requires only the reserved management inbound")
	}
	return root, nil
}
