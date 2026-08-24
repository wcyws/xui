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

	type wireDocument struct {
		NodeUsageMode *NodeUsageMode `json:"node_usage_mode"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var wire wireDocument
	if err := decoder.Decode(&wire); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("traffic policy document must contain one JSON value")
		}
		return err
	}
	if wire.NodeUsageMode == nil {
		return errors.New("node_usage_mode is required")
	}

	document := TrafficPolicyDocument{NodeUsageMode: *wire.NodeUsageMode}
	if err := document.Validate(); err != nil {
		return err
	}
	*d = document
	return nil
}
