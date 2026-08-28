// Package trafficpolicy defines the shared Node traffic usage policy wire
// contract owned by PM10.
package trafficpolicy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// NodeUsageMode selects how a Node's inbound and outbound traffic contribute
// to its measured usage.
type NodeUsageMode string

const (
	NodeUsageModeMaxInOut     NodeUsageMode = "max_in_out"
	NodeUsageModeSumInOut     NodeUsageMode = "sum_in_out"
	NodeUsageModeOutboundOnly NodeUsageMode = "outbound_only"
)

// TrafficPolicyDocument is the complete current Node traffic policy wire
// document.
type TrafficPolicyDocument struct {
	NodeUsageMode      NodeUsageMode           `json:"node_usage_mode"`
	ClientIdentities   []ClientTrafficIdentity `json:"client_identities"`
	InboundIdentities  []TaggedTrafficIdentity `json:"inbound_identities"`
	OutboundIdentities []TaggedTrafficIdentity `json:"outbound_identities"`
}

// TrafficCollectionPolicy is the typed collection-policy name used by the
// Node-local read seam. It is the same wire contract as TrafficPolicyDocument.
type TrafficCollectionPolicy = TrafficPolicyDocument

// ClientTrafficIdentity maps a stable XUI client ID to its Xray user stat
// identity.
type ClientTrafficIdentity struct {
	ClientID             string `json:"client_id"`
	XrayUserStatIdentity string `json:"xray_user_stat_identity"`
}

// TaggedTrafficIdentity maps a stable XUI object ID to an Xray traffic tag.
type TaggedTrafficIdentity struct {
	ObjectID string `json:"object_id"`
	XrayTag  string `json:"xray_tag"`
}

// Validate accepts only the three PM10-owned Node usage modes and validates
// every identity mapping in the complete collection policy.
func (d TrafficPolicyDocument) Validate() error {
	if d.NodeUsageMode == "" {
		return errors.New("node_usage_mode is required")
	}
	if !d.NodeUsageMode.Valid() {
		return fmt.Errorf("node_usage_mode %q is unknown", d.NodeUsageMode)
	}
	if err := validateClientIdentities(d.ClientIdentities); err != nil {
		return err
	}
	if err := validateTaggedIdentities("inbound_identities", d.InboundIdentities); err != nil {
		return err
	}
	if err := validateTaggedIdentities("outbound_identities", d.OutboundIdentities); err != nil {
		return err
	}
	return nil
}

// Valid reports whether the mode is one of the PM10-owned values.
func (m NodeUsageMode) Valid() bool {
	switch m {
	case NodeUsageModeMaxInOut, NodeUsageModeSumInOut, NodeUsageModeOutboundOnly:
		return true
	default:
		return false
	}
}

// MarshalJSON emits all four required fields, including empty arrays, and
// rejects an invalid typed document before it can be put on the wire.
func (d TrafficPolicyDocument) MarshalJSON() ([]byte, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}

	clients := d.ClientIdentities
	if clients == nil {
		clients = []ClientTrafficIdentity{}
	}
	inbounds := d.InboundIdentities
	if inbounds == nil {
		inbounds = []TaggedTrafficIdentity{}
	}
	outbounds := d.OutboundIdentities
	if outbounds == nil {
		outbounds = []TaggedTrafficIdentity{}
	}

	return json.Marshal(struct {
		NodeUsageMode      NodeUsageMode           `json:"node_usage_mode"`
		ClientIdentities   []ClientTrafficIdentity `json:"client_identities"`
		InboundIdentities  []TaggedTrafficIdentity `json:"inbound_identities"`
		OutboundIdentities []TaggedTrafficIdentity `json:"outbound_identities"`
	}{
		NodeUsageMode:      d.NodeUsageMode,
		ClientIdentities:   clients,
		InboundIdentities:  inbounds,
		OutboundIdentities: outbounds,
	})
}

// UnmarshalJSON strictly decodes the complete policy document. It rejects
// missing or unknown fields, duplicate fields, null/non-array identity
// collections, duplicate identity mappings, and trailing JSON values.
func (d *TrafficPolicyDocument) UnmarshalJSON(data []byte) error {
	if d == nil {
		return errors.New("traffic policy document must not be nil")
	}

	fields, err := decodeObjectFields(data, "traffic policy document")
	if err != nil {
		return err
	}
	if err := requireObjectFields(fields, "traffic policy document",
		"node_usage_mode", "client_identities", "inbound_identities", "outbound_identities",
	); err != nil {
		return err
	}

	var mode NodeUsageMode
	if err := json.Unmarshal(fields["node_usage_mode"], &mode); err != nil {
		return fmt.Errorf("node_usage_mode: %w", err)
	}
	clients, err := decodeClientIdentities(fields["client_identities"])
	if err != nil {
		return err
	}
	inbounds, err := decodeTaggedIdentities("inbound_identities", fields["inbound_identities"])
	if err != nil {
		return err
	}
	outbounds, err := decodeTaggedIdentities("outbound_identities", fields["outbound_identities"])
	if err != nil {
		return err
	}

	document := TrafficPolicyDocument{
		NodeUsageMode:      mode,
		ClientIdentities:   clients,
		InboundIdentities:  inbounds,
		OutboundIdentities: outbounds,
	}
	if err := document.Validate(); err != nil {
		return err
	}
	*d = document
	return nil
}

type identityPair struct {
	canonical string
	identity  string
}

func validateClientIdentities(identities []ClientTrafficIdentity) error {
	pairs := make([]identityPair, len(identities))
	for i, identity := range identities {
		pairs[i] = identityPair{
			canonical: identity.ClientID,
			identity:  identity.XrayUserStatIdentity,
		}
	}
	return validateIdentityPairs("client_identities", pairs)
}

func validateTaggedIdentities(name string, identities []TaggedTrafficIdentity) error {
	pairs := make([]identityPair, len(identities))
	for i, identity := range identities {
		pairs[i] = identityPair{
			canonical: identity.ObjectID,
			identity:  identity.XrayTag,
		}
	}
	return validateIdentityPairs(name, pairs)
}

func validateIdentityPairs(name string, pairs []identityPair) error {
	byCanonical := make(map[string]string, len(pairs))
	byIdentity := make(map[string]string, len(pairs))
	for i, pair := range pairs {
		if strings.TrimSpace(pair.canonical) == "" {
			return fmt.Errorf("%s[%d] canonical ID is required", name, i)
		}
		if strings.TrimSpace(pair.identity) == "" {
			return fmt.Errorf("%s[%d] Xray identity is required", name, i)
		}
		if _, exists := byCanonical[pair.canonical]; exists {
			return fmt.Errorf("%s[%d] canonical ID %q is duplicated or conflicting", name, i, pair.canonical)
		}
		if _, exists := byIdentity[pair.identity]; exists {
			return fmt.Errorf("%s[%d] Xray identity %q is duplicated or conflicting", name, i, pair.identity)
		}
		byCanonical[pair.canonical] = pair.identity
		byIdentity[pair.identity] = pair.canonical
	}
	return nil
}

func decodeClientIdentities(data json.RawMessage) ([]ClientTrafficIdentity, error) {
	items, err := decodeArrayItems(data, "client_identities")
	if err != nil {
		return nil, err
	}
	identities := make([]ClientTrafficIdentity, 0, len(items))
	for i, item := range items {
		name := fmt.Sprintf("client_identities[%d]", i)
		fields, err := decodeObjectFields(item, name)
		if err != nil {
			return nil, err
		}
		if err := requireObjectFields(fields, name, "client_id", "xray_user_stat_identity"); err != nil {
			return nil, err
		}
		clientID, err := decodeRequiredString(fields["client_id"], name+".client_id")
		if err != nil {
			return nil, err
		}
		statIdentity, err := decodeRequiredString(fields["xray_user_stat_identity"], name+".xray_user_stat_identity")
		if err != nil {
			return nil, err
		}
		identities = append(identities, ClientTrafficIdentity{
			ClientID:             clientID,
			XrayUserStatIdentity: statIdentity,
		})
	}
	return identities, nil
}

func decodeTaggedIdentities(name string, data json.RawMessage) ([]TaggedTrafficIdentity, error) {
	items, err := decodeArrayItems(data, name)
	if err != nil {
		return nil, err
	}
	identities := make([]TaggedTrafficIdentity, 0, len(items))
	for i, item := range items {
		itemName := fmt.Sprintf("%s[%d]", name, i)
		fields, err := decodeObjectFields(item, itemName)
		if err != nil {
			return nil, err
		}
		if err := requireObjectFields(fields, itemName, "object_id", "xray_tag"); err != nil {
			return nil, err
		}
		objectID, err := decodeRequiredString(fields["object_id"], itemName+".object_id")
		if err != nil {
			return nil, err
		}
		tag, err := decodeRequiredString(fields["xray_tag"], itemName+".xray_tag")
		if err != nil {
			return nil, err
		}
		identities = append(identities, TaggedTrafficIdentity{ObjectID: objectID, XrayTag: tag})
	}
	return identities, nil
}

func decodeRequiredString(data json.RawMessage, name string) (string, error) {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return "", fmt.Errorf("%s must be a string: %w", name, err)
	}
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return value, nil
}

func decodeObjectFields(data []byte, name string) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	opening, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	if opening != json.Delim('{') {
		return nil, fmt.Errorf("%s must be a JSON object", name)
	}

	fields := make(map[string]json.RawMessage)
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key, ok := keyToken.(string)
		if !ok {
			return nil, fmt.Errorf("%s field name must be a string", name)
		}
		if _, exists := fields[key]; exists {
			return nil, fmt.Errorf("duplicate %s field %q", name, key)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		fields[key] = value
	}
	closing, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	if closing != json.Delim('}') {
		return nil, fmt.Errorf("%s must be a JSON object", name)
	}
	if err := requireEndOfJSON(decoder, name); err != nil {
		return nil, err
	}
	return fields, nil
}

func decodeArrayItems(data json.RawMessage, name string) ([]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	opening, err := decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if opening != json.Delim('[') {
		return nil, fmt.Errorf("%s must be a JSON array", name)
	}

	items := make([]json.RawMessage, 0)
	for decoder.More() {
		var item json.RawMessage
		if err := decoder.Decode(&item); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		items = append(items, item)
	}
	closing, err := decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if closing != json.Delim(']') {
		return nil, fmt.Errorf("%s must be a JSON array", name)
	}
	if err := requireEndOfJSON(decoder, name); err != nil {
		return nil, err
	}
	return items, nil
}

func requireObjectFields(fields map[string]json.RawMessage, name string, required ...string) error {
	allowed := make(map[string]struct{}, len(required))
	for _, field := range required {
		allowed[field] = struct{}{}
	}
	for field := range fields {
		if _, ok := allowed[field]; !ok {
			return fmt.Errorf("unknown %s field %q", name, field)
		}
	}
	for _, field := range required {
		if _, ok := fields[field]; !ok {
			return fmt.Errorf("%s.%s is required", name, field)
		}
	}
	return nil
}

func requireEndOfJSON(decoder *json.Decoder, name string) error {
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("%s must contain one JSON value", name)
		}
		return err
	}
	return nil
}
