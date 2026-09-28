package quota

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/wcyws/xui/internal/node/xray"
)

// HysteriaClientChanges keeps the original authentication source separate
// from the optional whole effective candidate supplied by F05.
type HysteriaClientChanges struct {
	Plan            EnforcementPlan
	Core            xray.ConfiguredCore
	CompleteConfig  []byte
	EffectiveConfig []byte
}

// HysteriaUserReplacer is the narrow N04-F09 seam consumed by this function.
type HysteriaUserReplacer interface {
	ReplaceHysteriaUsers(context.Context, xray.ConfiguredCore, []byte) (xray.ReplaceHysteriaUsersResult, error)
}

// ApplyHysteriaClientChanges filters every Hysteria inbound to the users
// allowed by the plan, retaining each allowed user's original config object.
// The provider is called once only after the complete config validates.
func ApplyHysteriaClientChanges(ctx context.Context, provider HysteriaUserReplacer, changes HysteriaClientChanges) (xray.ReplaceHysteriaUsersResult, error) {
	if ctx == nil {
		return xray.ReplaceHysteriaUsersResult{}, fmt.Errorf("quota: ApplyHysteriaClientChanges: nil context")
	}
	if provider == nil {
		return xray.ReplaceHysteriaUsersResult{}, fmt.Errorf("quota: ApplyHysteriaClientChanges: nil provider")
	}

	config := changes.CompleteConfig
	if changes.EffectiveConfig != nil {
		config = changes.EffectiveConfig
	}
	filtered, err := filterHysteriaConfig(changes.Plan, config)
	if err != nil {
		return xray.ReplaceHysteriaUsersResult{}, fmt.Errorf("quota: ApplyHysteriaClientChanges: %w", err)
	}
	return provider.ReplaceHysteriaUsers(ctx, changes.Core, filtered)
}

func filterHysteriaConfig(plan EnforcementPlan, config []byte) ([]byte, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(config, &root); err != nil {
		return nil, fmt.Errorf("complete config: invalid JSON: %w", err)
	}
	if root == nil {
		return nil, fmt.Errorf("complete config: root must be a JSON object")
	}

	rawInbounds, ok := root["inbounds"]
	if !ok {
		return nil, fmt.Errorf("complete config: inbounds is missing")
	}
	var inbounds []json.RawMessage
	if err := json.Unmarshal(rawInbounds, &inbounds); err != nil || inbounds == nil {
		if err != nil {
			return nil, fmt.Errorf("complete config: inbounds must be an array: %w", err)
		}
		return nil, fmt.Errorf("complete config: inbounds must be an array")
	}

	plans := make(map[string]InboundPlan)
	for _, inbound := range plan.Inbounds {
		if inbound.Protocol != "hysteria" {
			continue
		}
		if _, exists := plans[inbound.XrayTag]; exists {
			return nil, fmt.Errorf("plan: duplicate hysteria inbound tag %q", inbound.XrayTag)
		}
		plans[inbound.XrayTag] = inbound
	}

	changed := false
	for index, rawInbound := range inbounds {
		var inbound map[string]json.RawMessage
		if err := json.Unmarshal(rawInbound, &inbound); err != nil || inbound == nil {
			if err != nil {
				return nil, fmt.Errorf("inbounds[%d]: must be an object: %w", index, err)
			}
			return nil, fmt.Errorf("inbounds[%d]: must be an object", index)
		}

		var protocol string
		if rawProtocol, exists := inbound["protocol"]; exists {
			if err := json.Unmarshal(rawProtocol, &protocol); err != nil {
				return nil, fmt.Errorf("inbounds[%d].protocol: must be a string: %w", index, err)
			}
		} else {
			continue
		}
		if protocol != "hysteria" {
			continue
		}

		rawTag, exists := inbound["tag"]
		if !exists {
			return nil, fmt.Errorf("inbounds[%d].tag: missing for hysteria inbound", index)
		}
		var tag string
		if err := json.Unmarshal(rawTag, &tag); err != nil {
			return nil, fmt.Errorf("inbounds[%d].tag: must be a string: %w", index, err)
		}
		inboundPlan, exists := plans[tag]
		if !exists {
			return nil, fmt.Errorf("inbounds[%d] tag %q: no unique hysteria plan", index, tag)
		}

		rawSettings, exists := inbound["settings"]
		if !exists {
			return nil, fmt.Errorf("inbounds[%d] tag %q: settings is missing", index, tag)
		}
		var settings map[string]json.RawMessage
		if err := json.Unmarshal(rawSettings, &settings); err != nil || settings == nil {
			if err != nil {
				return nil, fmt.Errorf("inbounds[%d] tag %q: settings must be an object: %w", index, tag, err)
			}
			return nil, fmt.Errorf("inbounds[%d] tag %q: settings must be an object", index, tag)
		}
		rawClients, exists := settings["clients"]
		if !exists {
			return nil, fmt.Errorf("inbounds[%d] tag %q: settings.clients is missing", index, tag)
		}
		var clients []json.RawMessage
		if err := json.Unmarshal(rawClients, &clients); err != nil || clients == nil {
			if err != nil {
				return nil, fmt.Errorf("inbounds[%d] tag %q: settings.clients must be an array: %w", index, tag, err)
			}
			return nil, fmt.Errorf("inbounds[%d] tag %q: settings.clients must be an array", index, tag)
		}

		byEmail := make(map[string]json.RawMessage, len(clients))
		orderedEmails := make([]string, 0, len(clients))
		for clientIndex, rawClient := range clients {
			var client map[string]json.RawMessage
			if err := json.Unmarshal(rawClient, &client); err != nil || client == nil {
				if err != nil {
					return nil, fmt.Errorf("inbounds[%d] tag %q clients[%d]: must be an object: %w", index, tag, clientIndex, err)
				}
				return nil, fmt.Errorf("inbounds[%d] tag %q clients[%d]: must be an object", index, tag, clientIndex)
			}
			rawEmail, exists := client["email"]
			if !exists {
				return nil, fmt.Errorf("inbounds[%d] tag %q clients[%d].email: missing", index, tag, clientIndex)
			}
			var email string
			if err := json.Unmarshal(rawEmail, &email); err != nil || email == "" {
				if err != nil {
					return nil, fmt.Errorf("inbounds[%d] tag %q clients[%d].email: must be a non-empty string: %w", index, tag, clientIndex, err)
				}
				return nil, fmt.Errorf("inbounds[%d] tag %q clients[%d].email: must be a non-empty string", index, tag, clientIndex)
			}
			if _, duplicate := byEmail[email]; duplicate {
				return nil, fmt.Errorf("inbounds[%d] tag %q: duplicate client email %q", index, tag, email)
			}
			byEmail[email] = rawClient
			orderedEmails = append(orderedEmails, email)
		}

		allowed := make(map[string]struct{}, len(inboundPlan.Members))
		for memberIndex, member := range inboundPlan.Members {
			if !member.Decision.Allowed {
				continue
			}
			if member.XrayUserStatIdentity == "" {
				return nil, fmt.Errorf("plan: inbound tag %q members[%d]: allowed identity is empty", tag, memberIndex)
			}
			allowed[member.XrayUserStatIdentity] = struct{}{}
		}
		for identity := range allowed {
			if _, exists := byEmail[identity]; !exists {
				return nil, fmt.Errorf("plan: inbound tag %q allowed identity %q must be present in settings.clients", tag, identity)
			}
		}

		filteredClients := make([]json.RawMessage, 0, len(allowed))
		for _, email := range orderedEmails {
			if _, keep := allowed[email]; keep {
				filteredClients = append(filteredClients, byEmail[email])
			}
		}
		encodedClients, err := json.Marshal(filteredClients)
		if err != nil {
			return nil, fmt.Errorf("inbounds[%d] tag %q: encode filtered clients: %w", index, tag, err)
		}
		settings["clients"] = encodedClients
		encodedSettings, err := json.Marshal(settings)
		if err != nil {
			return nil, fmt.Errorf("inbounds[%d] tag %q: encode settings: %w", index, tag, err)
		}
		inbound["settings"] = encodedSettings
		encodedInbound, err := json.Marshal(inbound)
		if err != nil {
			return nil, fmt.Errorf("inbounds[%d] tag %q: encode inbound: %w", index, tag, err)
		}
		inbounds[index] = encodedInbound
		changed = true
	}

	if !changed {
		return nil, fmt.Errorf("complete config: no hysteria inbound")
	}
	encodedInbounds, err := json.Marshal(inbounds)
	if err != nil {
		return nil, fmt.Errorf("complete config: encode inbounds: %w", err)
	}
	root["inbounds"] = encodedInbounds
	filtered, err := json.Marshal(root)
	if err != nil {
		return nil, fmt.Errorf("complete config: encode root: %w", err)
	}
	return filtered, nil
}
