//go:build linux

package telemetry

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/wcyws/xui/internal/contracts/command"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/singbox"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

// SnapshotSchemaVersion identifies the version of the complete Node snapshot
// data carried inside a command response. It is separate from the command
// request schema version.
const SnapshotSchemaVersion = "snapshot.xui/v1"

// NodeObservationSection is one typed observation from the Node snapshot
// response. Error is the nullable wire text; it is not reconstructed as a Go
// error because the response only carries that text.
type NodeObservationSection[T any] struct {
	Value      T
	DurationNS int64
	Error      *string
}

// NodeObservation is the typed Controller-side view of one complete Node
// snapshot response. RequestID is association data from the response; Raw
// does not claim that the response matched the request that produced it.
type NodeObservation struct {
	CertificateAutonomy *NodeObservationSection[cert.AutonomyObservation]
	XrayOnline          *NodeObservationSection[metrics.XrayOnline]
	ManagementHealth    *NodeObservationSection[metrics.ManagementHealth]
	SchemaVersion       string
	RequestID           string
	Raw                 json.RawMessage

	System              NodeObservationSection[metrics.SystemMetrics]
	Xray                NodeObservationSection[metrics.XrayMetrics]
	RunningConfig       NodeObservationSection[*stateslots.RunningConfigState]
	Traffic             NodeObservationSection[trafficcontract.TrafficContributionSnapshot]
	Certificates        NodeObservationSection[[]cert.CertificateSnapshot]
	NodeACycle          *NodeObservationSection[trafficpolicy.NodeACycleObservation]
	RuntimeConfirmation *NodeObservationSection[metrics.RuntimeConfirmation]

	SingBoxInstanceTraffic *NodeObservationSection[*singbox.InstanceTraffic]
	SingBoxRuntime         *NodeObservationSection[*singbox.Runtime]
}

// NodeSnapshotCommandError preserves the safe CommandError returned by a
// failed command response. It intentionally does not manufacture a Go cause.
type NodeSnapshotCommandError struct {
	Raw          json.RawMessage
	RequestID    string
	CommandError command.CommandError
}

// Error reports the command failure while keeping its code, message, and
// context available on the typed error.
func (e *NodeSnapshotCommandError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("snapshot command %q failed: %s: %s", e.RequestID, e.CommandError.Code, e.CommandError.Message)
}

type commandResponseEnvelope struct {
	Type      *string               `json:"type"`
	RequestID *string               `json:"request_id"`
	OK        *bool                 `json:"ok"`
	Data      json.RawMessage       `json:"data"`
	Error     *command.CommandError `json:"error"`
}

// ParseNodeSnapshot parses one complete CommandResponse NDJSON value into a
// typed observation. Only the version in data is accepted; the request schema
// version is not available here and cannot stand in for it.
func ParseNodeSnapshot(raw []byte) (NodeObservation, error) {
	response, err := parseSnapshotEnvelope(raw)
	if err != nil {
		return NodeObservation{}, err
	}
	data, schemaVersion, err := parseSnapshotData(response.Data)
	if err != nil {
		return NodeObservation{}, err
	}
	data.SchemaVersion = schemaVersion
	data.RequestID = *response.RequestID
	data.Raw = append(json.RawMessage(nil), raw...)
	return data, nil
}

func parseSnapshotEnvelope(raw []byte) (commandResponseEnvelope, error) {
	var response commandResponseEnvelope
	if err := json.Unmarshal(raw, &response); err != nil {
		return commandResponseEnvelope{}, fmt.Errorf("parse node snapshot response: %w", err)
	}
	if response.Type == nil || *response.Type != command.ResponseType {
		return commandResponseEnvelope{}, fmt.Errorf("parse node snapshot response: type must be %q", command.ResponseType)
	}
	if response.RequestID == nil || *response.RequestID == "" {
		return commandResponseEnvelope{}, errors.New("parse node snapshot response: request_id is required")
	}
	if response.OK == nil {
		return commandResponseEnvelope{}, errors.New("parse node snapshot response: ok is required")
	}

	if !*response.OK {
		if response.Error == nil {
			return commandResponseEnvelope{}, errors.New("parse node snapshot response: failed response error is required")
		}
		return commandResponseEnvelope{}, &NodeSnapshotCommandError{
			Raw:          append(json.RawMessage(nil), raw...),
			RequestID:    *response.RequestID,
			CommandError: *response.Error,
		}
	}

	return response, nil
}

const runtimeConfirmationSection = "runtime_confirmation"

func isRuntimeConfirmationFrame(raw []byte) bool {
	return bytes.HasSuffix(raw, []byte{'\n'}) && bytes.Count(raw, []byte{'\n'}) == 1
}

func parseRuntimeConfirmationResponse(raw []byte) (NodeObservationSection[metrics.RuntimeConfirmation], error) {
	if !isRuntimeConfirmationFrame(raw) {
		return NodeObservationSection[metrics.RuntimeConfirmation]{}, errors.New("invalid runtime confirmation frame")
	}
	response, err := parseSnapshotEnvelope(raw)
	if err != nil {
		return NodeObservationSection[metrics.RuntimeConfirmation]{}, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(response.Data, &fields); err != nil || len(fields) != 1 {
		return NodeObservationSection[metrics.RuntimeConfirmation]{}, errors.New("invalid runtime confirmation response")
	}
	section, err := parseRuntimeConfirmationSection(fields)
	if err == nil && (section.DurationNS < 0 || response.Error != nil) {
		err = errors.New("invalid runtime confirmation response")
	}
	return section, err
}

func parseRuntimeConfirmationSection(fields map[string]json.RawMessage) (NodeObservationSection[metrics.RuntimeConfirmation], error) {
	section, err := decodeObservationSection[metrics.RuntimeConfirmation](fields, runtimeConfirmationSection)
	if err != nil {
		return section, err
	}
	var wire struct {
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(fields[runtimeConfirmationSection], &wire); err != nil {
		return section, err
	}
	section.Value, err = metrics.ParseRuntimeConfirmation(wire.Value)
	return section, err
}

func parseSnapshotData(raw json.RawMessage) (NodeObservation, string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return NodeObservation{}, "", fmt.Errorf("parse node snapshot data: %w", err)
	}

	schemaRaw, ok := fields["schema_version"]
	if !ok {
		return NodeObservation{}, "", errors.New("parse node snapshot data: schema_version is required")
	}
	var schemaVersion string
	if err := json.Unmarshal(schemaRaw, &schemaVersion); err != nil {
		return NodeObservation{}, "", fmt.Errorf("parse node snapshot data schema_version: %w", err)
	}
	if schemaVersion != SnapshotSchemaVersion {
		return NodeObservation{}, "", fmt.Errorf("parse node snapshot data: unsupported schema_version %q", schemaVersion)
	}

	var observation NodeObservation
	var err error
	if observation.System, err = decodeObservationSection[metrics.SystemMetrics](fields, "system"); err != nil {
		return NodeObservation{}, "", err
	}
	if observation.Xray, err = decodeObservationSection[metrics.XrayMetrics](fields, "xray"); err != nil {
		return NodeObservation{}, "", err
	}
	if observation.RunningConfig, err = decodeObservationSection[*stateslots.RunningConfigState](fields, "running_config"); err != nil {
		return NodeObservation{}, "", err
	}
	if observation.Traffic, err = decodeObservationSection[trafficcontract.TrafficContributionSnapshot](fields, "traffic"); err != nil {
		return NodeObservation{}, "", err
	}
	if observation.Certificates, err = decodeObservationSection[[]cert.CertificateSnapshot](fields, "certificates"); err != nil {
		return NodeObservation{}, "", err
	}
	if _, present := fields[runtimeConfirmationSection]; present {
		section, sectionErr := parseRuntimeConfirmationSection(fields)
		if sectionErr != nil {
			code := "runtime_confirmation.invalid"
			section = NodeObservationSection[metrics.RuntimeConfirmation]{Error: &code}
		}
		observation.RuntimeConfirmation = &section
	}
	if _, present := fields["node_a_cycle"]; present {
		section, sectionErr := decodeObservationSection[trafficpolicy.NodeACycleObservation](fields, "node_a_cycle")
		if sectionErr == nil && section.Error == nil {
			var extension map[string]json.RawMessage
			_ = json.Unmarshal(fields["node_a_cycle"], &extension)
			section.Value, sectionErr = trafficpolicy.ParseNodeACycleObservation(extension["value"])
		}
		if sectionErr != nil {
			code := "node_a_cycle.invalid"
			section = NodeObservationSection[trafficpolicy.NodeACycleObservation]{Error: &code}
		}
		observation.NodeACycle = &section
	}
	if _, present := fields["management_health"]; present {
		section, sectionErr := decodeObservationSection[metrics.ManagementHealth](fields, "management_health")
		if sectionErr == nil {
			sectionErr = validateManagementWire(fields["management_health"])
		}
		if sectionErr != nil {
			code := "management_health.invalid"
			section = NodeObservationSection[metrics.ManagementHealth]{Error: &code}
		}
		observation.ManagementHealth = &section
	}
	if _, present := fields["xray_online"]; present {
		section, sectionErr := decodeObservationSection[metrics.XrayOnline](fields, "xray_online")
		if sectionErr == nil && section.Error == nil {
			var extension map[string]json.RawMessage
			_ = json.Unmarshal(fields["xray_online"], &extension)
			section.Value, sectionErr = metrics.ParseXrayOnline(extension["value"])
		}
		if sectionErr != nil {
			code := "xray_online.invalid"
			section = NodeObservationSection[metrics.XrayOnline]{Error: &code}
		}
		observation.XrayOnline = &section
	}
	if _, present := fields[singBoxRuntimeSection]; present {
		observation.SingBoxRuntime = parseSingBoxRuntime(fields)
	}
	if _, present := fields[singBoxInstanceTrafficSection]; present {
		observation.SingBoxInstanceTraffic = parseSingBoxInstanceTraffic(fields)
	}
	if _, present := fields["certificate_autonomy"]; present {
		section, sectionErr := decodeObservationSection[cert.AutonomyObservation](fields, "certificate_autonomy")
		if sectionErr == nil && section.Error == nil {
			if section.Value.NodeID == "" || section.Value.ObservedAt.IsZero() || section.Value.Profiles == nil {
				sectionErr = errors.New("certificate autonomy missing identity or observation")
			}
			for _, p := range section.Value.Profiles {
				if p.NodeID != section.Value.NodeID || p.ProfileID == "" || p.ReceivedAt.IsZero() {
					sectionErr = errors.New("certificate autonomy profile mismatch")
				}
			}
			if observation.Traffic.Error == nil && observation.Traffic.Value.NodeID != "" && section.Value.NodeID != observation.Traffic.Value.NodeID {
				sectionErr = errors.New("certificate autonomy target mismatch")
			}
		}
		if sectionErr != nil || section.Error != nil {
			code := "certificate_autonomy.unavailable"
			section = NodeObservationSection[cert.AutonomyObservation]{Error: &code}
		}
		observation.CertificateAutonomy = &section
	}
	return observation, schemaVersion, nil
}

func decodeObservationSection[T any](fields map[string]json.RawMessage, name string) (NodeObservationSection[T], error) {
	raw, ok := fields[name]
	if !ok {
		return NodeObservationSection[T]{}, fmt.Errorf("parse node snapshot data: %s is required", name)
	}

	var sectionFields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &sectionFields); err != nil {
		return NodeObservationSection[T]{}, fmt.Errorf("parse node snapshot section %s: %w", name, err)
	}

	valueRaw, ok := sectionFields["value"]
	if !ok {
		return NodeObservationSection[T]{}, fmt.Errorf("parse node snapshot section %s: value is required", name)
	}
	durationRaw, ok := sectionFields["duration_ns"]
	if !ok {
		return NodeObservationSection[T]{}, fmt.Errorf("parse node snapshot section %s: duration_ns is required", name)
	}
	errorRaw, ok := sectionFields["error"]
	if !ok {
		return NodeObservationSection[T]{}, fmt.Errorf("parse node snapshot section %s: error is required", name)
	}

	var section NodeObservationSection[T]
	if !bytes.Equal(bytes.TrimSpace(valueRaw), []byte("null")) || name == "running_config" || name == "certificates" || name == singBoxInstanceTrafficSection || name == singBoxRuntimeSection {
		if err := json.Unmarshal(valueRaw, &section.Value); err != nil {
			return NodeObservationSection[T]{}, fmt.Errorf("parse node snapshot section %s value: %w", name, err)
		}
	} else {
		return NodeObservationSection[T]{}, fmt.Errorf("parse node snapshot section %s value: null is invalid", name)
	}
	var durationNS *int64
	if err := json.Unmarshal(durationRaw, &durationNS); err != nil {
		return NodeObservationSection[T]{}, fmt.Errorf("parse node snapshot section %s duration_ns: %w", name, err)
	}
	if durationNS == nil {
		return NodeObservationSection[T]{}, fmt.Errorf("parse node snapshot section %s duration_ns: null is invalid", name)
	}
	section.DurationNS = *durationNS
	if !bytes.Equal(bytes.TrimSpace(errorRaw), []byte("null")) {
		var errorText string
		if err := json.Unmarshal(errorRaw, &errorText); err != nil {
			return NodeObservationSection[T]{}, fmt.Errorf("parse node snapshot section %s error: %w", name, err)
		}
		section.Error = &errorText
	}
	return section, nil
}
