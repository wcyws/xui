// Package trafficpolicy defines the shared Node traffic usage policy wire
// contract owned by PM10.
package trafficpolicy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
// document. Its only field is required in every JSON document.
type TrafficPolicyDocument struct {
	NodeUsageMode NodeUsageMode `json:"node_usage_mode"`
}

// Validate accepts only the three PM10-owned Node usage modes.
func (d TrafficPolicyDocument) Validate() error {
	if d.NodeUsageMode == "" {
		return errors.New("node_usage_mode is required")
	}
	if !d.NodeUsageMode.Valid() {
		return fmt.Errorf("node_usage_mode %q is unknown", d.NodeUsageMode)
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

// UnmarshalJSON strictly decodes the one-field policy document, rejecting
// missing, unknown, or invalid node_usage_mode values.
func (d *TrafficPolicyDocument) UnmarshalJSON(data []byte) error {
	if d == nil {
		return errors.New("traffic policy document must not be nil")
	}

	decoder := json.NewDecoder(bytes.NewReader(data))

	opening, err := decoder.Token()
	if err != nil {
		return err
	}
	if opening != json.Delim('{') {
		return errors.New("traffic policy document must be a JSON object")
	}

	fields := make(map[string]json.RawMessage, 1)
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return err
		}
		key, ok := keyToken.(string)
		if !ok {
			return errors.New("traffic policy document field name must be a string")
		}
		if _, exists := fields[key]; exists {
			return fmt.Errorf("duplicate traffic policy field %q", key)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return err
		}
		fields[key] = value
	}
	closing, err := decoder.Token()
	if err != nil {
		return err
	}
	if closing != json.Delim('}') {
		return errors.New("traffic policy document must be a JSON object")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("traffic policy document must contain one JSON value")
		}
		return err
	}
	if len(fields) == 0 {
		return errors.New("node_usage_mode is required")
	}
	for field := range fields {
		if field != "node_usage_mode" {
			return fmt.Errorf("unknown traffic policy field %q", field)
		}
	}

	var mode NodeUsageMode
	if err := json.Unmarshal(fields["node_usage_mode"], &mode); err != nil {
		return err
	}

	document := TrafficPolicyDocument{NodeUsageMode: mode}
	if err := document.Validate(); err != nil {
		return err
	}
	*d = document
	return nil
}
