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
	"time"
)

// NodeUsageMode selects how a Node's inbound and outbound traffic contribute
// to its measured usage.
type NodeUsageMode string

const (
	NodeUsageModeMaxInOut     NodeUsageMode = "max_in_out"
	NodeUsageModeSumInOut     NodeUsageMode = "sum_in_out"
	NodeUsageModeOutboundOnly NodeUsageMode = "outbound_only"
)

// TrafficPolicyDocument carries the four-field collection policy or the
// seven-field matched policy. ValidateFull distinguishes complete restrictions.
type TrafficPolicyDocument struct {
	ServiceIdentities   []ServiceTrafficIdentity `json:"service_identities,omitempty"`
	RelayOutbounds      []RelayOutboundIdentity  `json:"relay_outbounds,omitempty"`
	NodeUsageMode       NodeUsageMode            `json:"node_usage_mode"`
	ClientIdentities    []ClientTrafficIdentity  `json:"client_identities"`
	InboundIdentities   []TaggedTrafficIdentity  `json:"inbound_identities"`
	OutboundIdentities  []TaggedTrafficIdentity  `json:"outbound_identities"`
	NodeQuotaBytes      *int64                   `json:"node_quota_bytes,omitempty"`
	ClientEligibilities []ClientEligibility      `json:"client_eligibilities,omitempty"`
	InboundMemberships  []InboundMembership      `json:"inbound_memberships,omitempty"`

	// Matching scope is carried only in memory from the explicit sing-box
	// Core discriminator. It is not a field of the policy wire or storage.
	singBoxMatched bool
}

// WithSingBoxMatchedScope is for the matched-policy producer with a confirmed
// sing-box compiled Core. Copies retain the scope through pure evaluation.
func (d TrafficPolicyDocument) WithSingBoxMatchedScope() TrafficPolicyDocument {
	d.singBoxMatched = true
	return d
}

// ClientEligibility is one center B decision for a compiled client identity.
type ClientEligibility struct {
	ClientID  string     `json:"client_id"`
	Eligible  bool       `json:"eligible"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// InboundMembership retains the compiled inbound protocol and client order.
type InboundMembership struct {
	ServiceIDs []string `json:"service_ids,omitempty"`
	InboundID  string   `json:"inbound_id"`
	Protocol   string   `json:"protocol"`
	ClientIDs  []string `json:"client_ids"`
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

// Validate accepts a strict collection policy or a complete matched policy.
func (d TrafficPolicyDocument) Validate() error {
	if err := d.validateCollection(); err != nil {
		return err
	}
	if d.NodeQuotaBytes != nil || d.ClientEligibilities != nil || d.InboundMemberships != nil || d.ServiceIdentities != nil || d.RelayOutbounds != nil {
		return d.validateMatched()
	}
	return nil
}

func (d TrafficPolicyDocument) validateCollection() error {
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

// ValidateFull requires the complete matched policy, including an explicit
// zero quota and explicit empty eligibility and membership collections.
func (d TrafficPolicyDocument) ValidateFull() error {
	if err := d.validateCollection(); err != nil {
		return err
	}
	return d.validateMatched()
}

func (d TrafficPolicyDocument) validateMatched() error {
	if d.NodeQuotaBytes == nil || d.ClientEligibilities == nil || d.InboundMemberships == nil {
		return errors.New("node_quota_bytes, client_eligibilities and inbound_memberships are required together")
	}
	if *d.NodeQuotaBytes < 0 {
		return errors.New("node_quota_bytes must not be negative")
	}
	if len(d.ClientEligibilities) != len(d.ClientIdentities) {
		return errors.New("client_eligibilities must match client_identities")
	}
	for i, eligibility := range d.ClientEligibilities {
		if eligibility.ClientID != d.ClientIdentities[i].ClientID {
			return fmt.Errorf("client_eligibilities[%d].client_id does not match client_identities", i)
		}
		if eligibility.Eligible {
			if eligibility.Reason != "" {
				return fmt.Errorf("client_eligibilities[%d].reason must be empty when eligible", i)
			}
		} else if eligibility.Reason != "disabled" && eligibility.Reason != "expired" && eligibility.Reason != "quota_exhausted" {
			return fmt.Errorf("client_eligibilities[%d].reason is invalid", i)
		}
	}
	if len(d.InboundMemberships) != len(d.InboundIdentities) {
		return errors.New("inbound_memberships must match inbound_identities")
	}
	known := make(map[string]bool, len(d.ClientIdentities))
	used := make(map[string]bool, len(d.ClientIdentities))
	for _, identity := range d.ClientIdentities {
		known[identity.ClientID] = true
	}
	for i, membership := range d.InboundMemberships {
		if membership.InboundID != d.InboundIdentities[i].ObjectID {
			return fmt.Errorf("inbound_memberships[%d].inbound_id does not match inbound_identities", i)
		}
		if membership.Protocol != "vless" && membership.Protocol != "hysteria" &&
			!(d.singBoxMatched && membership.Protocol == "hysteria2") {
			return fmt.Errorf("inbound_memberships[%d].protocol is invalid", i)
		}
		if membership.ClientIDs == nil {
			return fmt.Errorf("inbound_memberships[%d].client_ids is required", i)
		}
		seen := make(map[string]bool, len(membership.ClientIDs))
		for _, clientID := range membership.ClientIDs {
			if !known[clientID] || seen[clientID] {
				return fmt.Errorf("inbound_memberships[%d] has unknown or duplicate client_id %q", i, clientID)
			}
			seen[clientID] = true
			used[clientID] = true
		}
	}
	for clientID := range known {
		if !used[clientID] {
			return fmt.Errorf("client_id %q has no inbound membership", clientID)
		}
	}
	return d.validateRelays()
}

func decodeClientEligibilities(data json.RawMessage) ([]ClientEligibility, error) {
	items, err := decodeArrayItems(data, "client_eligibilities")
	if err != nil {
		return nil, err
	}
	result := make([]ClientEligibility, 0, len(items))
	for i, item := range items {
		name := fmt.Sprintf("client_eligibilities[%d]", i)
		fields, err := decodeObjectFields(item, name)
		if err != nil {
			return nil, err
		}
		if err := requireObjectFields(fields, name, "client_id", "eligible", "reason", "expires_at"); err != nil {
			return nil, err
		}
		clientID, err := decodeRequiredString(fields["client_id"], name+".client_id")
		if err != nil {
			return nil, err
		}
		var eligible bool
		if string(fields["eligible"]) == "null" {
			return nil, fmt.Errorf("%s.eligible must be a boolean", name)
		}
		if err := json.Unmarshal(fields["eligible"], &eligible); err != nil {
			return nil, fmt.Errorf("%s.eligible: %w", name, err)
		}
		var reason string
		if string(fields["reason"]) == "null" {
			return nil, fmt.Errorf("%s.reason must be a string", name)
		}
		if err := json.Unmarshal(fields["reason"], &reason); err != nil {
			return nil, fmt.Errorf("%s.reason: %w", name, err)
		}
		var expiresAt *time.Time
		if string(fields["expires_at"]) != "null" {
			var raw string
			if err := json.Unmarshal(fields["expires_at"], &raw); err != nil {
				return nil, fmt.Errorf("%s.expires_at: %w", name, err)
			}
			parsed, err := time.Parse(time.RFC3339Nano, raw)
			if err != nil {
				return nil, fmt.Errorf("%s.expires_at: %w", name, err)
			}
			expiresAt = &parsed
		}
		result = append(result, ClientEligibility{
			ClientID: clientID, Eligible: eligible, Reason: reason, ExpiresAt: expiresAt,
		})
	}
	return result, nil
}

func decodeInboundMemberships(data json.RawMessage, relay bool) ([]InboundMembership, error) {
	items, err := decodeArrayItems(data, "inbound_memberships")
	if err != nil {
		return nil, err
	}
	result := make([]InboundMembership, 0, len(items))
	for i, item := range items {
		name := fmt.Sprintf("inbound_memberships[%d]", i)
		fields, err := decodeObjectFields(item, name)
		if err != nil {
			return nil, err
		}
		required := []string{"inbound_id", "protocol", "client_ids"}
		_, hasServices := fields["service_ids"]
		if relay && hasServices {
			required = append(required, "service_ids")
		}
		if err := requireObjectFields(fields, name, required...); err != nil {
			return nil, err
		}
		inboundID, err := decodeRequiredString(fields["inbound_id"], name+".inbound_id")
		if err != nil {
			return nil, err
		}
		protocol, err := decodeRequiredString(fields["protocol"], name+".protocol")
		if err != nil {
			return nil, err
		}
		members, err := decodeArrayItems(fields["client_ids"], name+".client_ids")
		if err != nil {
			return nil, err
		}
		clientIDs := make([]string, 0, len(members))
		for j, member := range members {
			clientID, err := decodeRequiredString(member, fmt.Sprintf("%s.client_ids[%d]", name, j))
			if err != nil {
				return nil, err
			}
			clientIDs = append(clientIDs, clientID)
		}
		var serviceIDs []string
		if hasServices {
			services, err := decodeArrayItems(fields["service_ids"], name+".service_ids")
			if err != nil {
				return nil, err
			}
			serviceIDs = make([]string, 0, len(services))
			for _, item := range services {
				id, err := decodeRequiredString(item, name+".service_ids")
				if err != nil {
					return nil, err
				}
				serviceIDs = append(serviceIDs, id)
			}
		}
		result = append(result, InboundMembership{InboundID: inboundID, Protocol: protocol, ClientIDs: clientIDs, ServiceIDs: serviceIDs})
	}
	return result, nil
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

// MarshalJSON emits exactly four, seven or nine required fields, including empty
// arrays, and rejects invalid typed documents.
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

	if d.ServiceIdentities != nil || d.RelayOutbounds != nil {
		return json.Marshal(struct {
			NodeUsageMode       NodeUsageMode            `json:"node_usage_mode"`
			ClientIdentities    []ClientTrafficIdentity  `json:"client_identities"`
			InboundIdentities   []TaggedTrafficIdentity  `json:"inbound_identities"`
			OutboundIdentities  []TaggedTrafficIdentity  `json:"outbound_identities"`
			NodeQuotaBytes      int64                    `json:"node_quota_bytes"`
			ClientEligibilities []ClientEligibility      `json:"client_eligibilities"`
			InboundMemberships  []InboundMembership      `json:"inbound_memberships"`
			ServiceIdentities   []ServiceTrafficIdentity `json:"service_identities"`
			RelayOutbounds      []RelayOutboundIdentity  `json:"relay_outbounds"`
		}{d.NodeUsageMode, clients, inbounds, outbounds, *d.NodeQuotaBytes, d.ClientEligibilities, d.InboundMemberships, d.ServiceIdentities, d.RelayOutbounds})
	}
	if d.NodeQuotaBytes != nil {
		return json.Marshal(struct {
			NodeUsageMode       NodeUsageMode           `json:"node_usage_mode"`
			ClientIdentities    []ClientTrafficIdentity `json:"client_identities"`
			InboundIdentities   []TaggedTrafficIdentity `json:"inbound_identities"`
			OutboundIdentities  []TaggedTrafficIdentity `json:"outbound_identities"`
			NodeQuotaBytes      int64                   `json:"node_quota_bytes"`
			ClientEligibilities []ClientEligibility     `json:"client_eligibilities"`
			InboundMemberships  []InboundMembership     `json:"inbound_memberships"`
		}{d.NodeUsageMode, clients, inbounds, outbounds, *d.NodeQuotaBytes, d.ClientEligibilities, d.InboundMemberships})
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

// UnmarshalJSON strictly decodes the original four-, seven- or nine-field wire without
// accepting partial matched policies or trailing JSON values.
func (d *TrafficPolicyDocument) UnmarshalJSON(data []byte) error {
	return d.decodeJSON(data, false)
}

// DecodeSingBoxMatchedPolicy uses the same strict wire decoder after the
// receiving Node has established the sing-box Bundle target. Normal JSON
// decoding remains unscoped, including when reusing a previous value.
func DecodeSingBoxMatchedPolicy(data []byte) (TrafficPolicyDocument, error) {
	var d TrafficPolicyDocument
	err := d.decodeJSON(data, true)
	return d, err
}

func (d *TrafficPolicyDocument) decodeJSON(data []byte, singBoxMatched bool) error {
	if d == nil {
		return errors.New("traffic policy document must not be nil")
	}

	fields, err := decodeObjectFields(data, "traffic policy document")
	if err != nil {
		return err
	}
	full := len(fields) != 4
	_, relay := fields["service_identities"]
	if _, has := fields["relay_outbounds"]; has {
		relay = true
	}
	required := []string{"node_usage_mode", "client_identities", "inbound_identities", "outbound_identities"}
	if full {
		required = append(required, "node_quota_bytes", "client_eligibilities", "inbound_memberships")
	}
	if relay {
		required = append(required, "service_identities", "relay_outbounds")
	}
	if err := requireObjectFields(fields, "traffic policy document", required...); err != nil {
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
		singBoxMatched:     singBoxMatched,
	}
	if full {
		var quota *int64
		if string(fields["node_quota_bytes"]) == "null" {
			return errors.New("node_quota_bytes must be an integer")
		}
		if err := json.Unmarshal(fields["node_quota_bytes"], &quota); err != nil {
			return fmt.Errorf("node_quota_bytes: %w", err)
		}
		if quota == nil {
			return errors.New("node_quota_bytes must be an integer")
		}
		document.NodeQuotaBytes = quota
		if document.ClientEligibilities, err = decodeClientEligibilities(fields["client_eligibilities"]); err != nil {
			return err
		}
		if document.InboundMemberships, err = decodeInboundMemberships(fields["inbound_memberships"], relay); err != nil {
			return err
		}
	}
	if relay {
		if document.ServiceIdentities, err = decodeServiceIdentities(fields["service_identities"]); err != nil {
			return err
		}
		if document.RelayOutbounds, err = decodeRelayOutbounds(fields["relay_outbounds"]); err != nil {
			return err
		}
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

// Relay service maps are distinct from ordinary Client statistics and B.
// Source outbound associations also survive in the immutable Node package.
type ServiceTrafficIdentity struct {
	ServiceID            string `json:"service_id"`
	LinkID               string `json:"link_id"`
	Version              int64  `json:"version"`
	XrayUserStatIdentity string `json:"xray_user_stat_identity"`
}
type RelayOutboundIdentity struct {
	ServiceID  string `json:"service_id"`
	LinkID     string `json:"link_id"`
	Version    int64  `json:"version"`
	OutboundID string `json:"outbound_id"`
}

func (d TrafficPolicyDocument) validateRelays() error {
	extended := d.ServiceIdentities != nil || d.RelayOutbounds != nil
	if extended && (d.ServiceIdentities == nil || d.RelayOutbounds == nil) {
		return errors.New("service_identities and relay_outbounds are required together")
	}
	clients, emails := map[string]bool{}, map[string]bool{}
	for _, c := range d.ClientIdentities {
		clients[c.ClientID] = true
		emails[c.XrayUserStatIdentity] = true
	}
	services, links, used := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, v := range d.ServiceIdentities {
		if v.ServiceID == "" || v.LinkID == "" || v.Version < 1 || v.XrayUserStatIdentity == "" || clients[v.ServiceID] || services[v.ServiceID] || links[v.LinkID] || emails[v.XrayUserStatIdentity] {
			return errors.New("service identity is incomplete, duplicate or conflicts with ordinary identity")
		}
		services[v.ServiceID] = true
		links[v.LinkID] = true
		emails[v.XrayUserStatIdentity] = true
	}
	for _, m := range d.InboundMemberships {
		if !extended && m.ServiceIDs != nil {
			return errors.New("legacy policy cannot contain service membership")
		}
		if len(m.ServiceIDs) > 0 && (m.Protocol != "vless" || len(m.ClientIDs) > 0) {
			return errors.New("relay landing accepts only its VLESS service")
		}
		for _, id := range m.ServiceIDs {
			if !services[id] || used[id] {
				return errors.New("service membership is unknown or duplicated")
			}
			used[id] = true
		}
	}
	if len(services) != len(used) {
		return errors.New("service identity has no matching inbound membership")
	}
	outbounds := map[string]bool{}
	usedOutbounds := map[string]bool{}
	for _, v := range d.OutboundIdentities {
		outbounds[v.ObjectID] = true
	}
	for _, v := range d.RelayOutbounds {
		if v.ServiceID == "" || v.LinkID == "" || v.Version < 1 || clients[v.ServiceID] || services[v.ServiceID] || links[v.LinkID] || !outbounds[v.OutboundID] || usedOutbounds[v.OutboundID] {
			return errors.New("relay outbound association is incomplete, duplicate or unmatched")
		}
		services[v.ServiceID] = true
		links[v.LinkID] = true
		usedOutbounds[v.OutboundID] = true
	}
	return nil
}
func decodeServiceIdentities(raw json.RawMessage) ([]ServiceTrafficIdentity, error) {
	items, err := decodeArrayItems(raw, "service_identities")
	if err != nil {
		return nil, err
	}
	values := make([]ServiceTrafficIdentity, 0, len(items))
	for _, item := range items {
		fields, err := decodeObjectFields(item, "service identity")
		if err != nil {
			return nil, err
		}
		if err := requireObjectFields(fields, "service identity", "service_id", "link_id", "version", "xray_user_stat_identity"); err != nil {
			return nil, err
		}
		v := ServiceTrafficIdentity{}
		if v.ServiceID, err = decodeRequiredString(fields["service_id"], "service_id"); err != nil {
			return nil, err
		}
		if v.LinkID, err = decodeRequiredString(fields["link_id"], "link_id"); err != nil {
			return nil, err
		}
		if v.XrayUserStatIdentity, err = decodeRequiredString(fields["xray_user_stat_identity"], "xray_user_stat_identity"); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(fields["version"], &v.Version); err != nil || v.Version < 1 {
			return nil, errors.New("service version must be a positive integer")
		}
		values = append(values, v)
	}
	return values, nil
}
func decodeRelayOutbounds(raw json.RawMessage) ([]RelayOutboundIdentity, error) {
	items, err := decodeArrayItems(raw, "relay_outbounds")
	if err != nil {
		return nil, err
	}
	values := make([]RelayOutboundIdentity, 0, len(items))
	for _, item := range items {
		fields, err := decodeObjectFields(item, "relay outbound")
		if err != nil {
			return nil, err
		}
		if err := requireObjectFields(fields, "relay outbound", "service_id", "link_id", "version", "outbound_id"); err != nil {
			return nil, err
		}
		v := RelayOutboundIdentity{}
		if v.ServiceID, err = decodeRequiredString(fields["service_id"], "service_id"); err != nil {
			return nil, err
		}
		if v.LinkID, err = decodeRequiredString(fields["link_id"], "link_id"); err != nil {
			return nil, err
		}
		if v.OutboundID, err = decodeRequiredString(fields["outbound_id"], "outbound_id"); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(fields["version"], &v.Version); err != nil || v.Version < 1 {
			return nil, errors.New("relay version must be a positive integer")
		}
		values = append(values, v)
	}
	return values, nil
}
