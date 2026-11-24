//go:build linux

// Package telemetry contains Node snapshot IPC command handlers.
package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/singbox"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

const (
	// CommandSnapshot is the registered name for the Node snapshot command.
	CommandSnapshot = "snapshot"
	// EventCommandSnapshot identifies the Node snapshot command in diagnostics.
	EventCommandSnapshot = "CMD_SNAPSHOT"
	// CodeSnapshotRequestInvalid identifies a snapshot request that cannot be decoded.
	CodeSnapshotRequestInvalid derrors.Code = "node.ipc_snapshot_request_invalid"
	// SnapshotSchemaVersion identifies the version of the complete snapshot data.
	SnapshotSchemaVersion = "snapshot.xui/v1"

	snapshotHandlerOperation = "ipc.HandleSnapshot"
)

// NodeSnapshotProvider is the read-only N10-F07 service consumed by the
// snapshot command handler.
type NodeSnapshotProvider interface {
	GetNodeSnapshot(context.Context) metrics.NodeSnapshot
}

// snapshotSection is the wire view of one typed Node snapshot section. The
// source value remains typed while the source error becomes readable JSON.
type snapshotSection[T any] struct {
	Value      T       `json:"value"`
	DurationNS int64   `json:"duration_ns"`
	Error      *string `json:"error"`
}

type snapshotResponse struct {
	SingBox             *snapshotSection[singbox.Runtime]                            `json:"sing_box,omitempty"`
	CertificateAutonomy *snapshotSection[cert.AutonomyObservation]                   `json:"certificate_autonomy,omitempty"`
	XrayOnline          *snapshotSection[metrics.XrayOnline]                         `json:"xray_online,omitempty"`
	ManagementHealth    *snapshotSection[metrics.ManagementHealth]                   `json:"management_health,omitempty"`
	NodeACycle          *snapshotSection[trafficpolicy.NodeACycleObservation]        `json:"node_a_cycle,omitempty"`
	RuntimeConfirmation *snapshotSection[metrics.RuntimeConfirmation]                `json:"runtime_confirmation,omitempty"`
	SchemaVersion       string                                                       `json:"schema_version"`
	System              snapshotSection[metrics.SystemMetrics]                       `json:"system"`
	Xray                snapshotSection[metrics.XrayMetrics]                         `json:"xray"`
	RunningConfig       snapshotSection[*stateslots.RunningConfigState]              `json:"running_config"`
	Traffic             snapshotSection[trafficcontract.TrafficContributionSnapshot] `json:"traffic"`
	Certificates        snapshotSection[[]cert.CertificateSnapshot]                  `json:"certificates"`

	SingBoxInstanceTraffic *snapshotSection[*singbox.InstanceTraffic] `json:"sing_box_instance_traffic,omitempty"`
}

// NewSnapshotHandler adapts the caller-owned Node snapshot service to the
// shared unary command handler contract. Request framing and version
// validation remain owned by the common command dispatcher.
func NewSnapshotHandler(provider NodeSnapshotProvider) command.Handler {
	return func(ctx context.Context, payload []byte) ([]byte, error) {
		var request command.CommandRequest
		if err := json.Unmarshal(payload, &request); err != nil {
			return nil, derrors.New(CodeSnapshotRequestInvalid, "snapshot request is invalid").
				WithOp(snapshotHandlerOperation).
				WithContext("event", EventCommandSnapshot).
				WithWrap(err)
		}

		snapshot := provider.GetNodeSnapshot(ctx)
		var confirmation *snapshotSection[metrics.RuntimeConfirmation]
		if snapshot.RuntimeConfirmation != nil {
			section := wireRuntimeConfirmation(*snapshot.RuntimeConfirmation)
			confirmation = &section
		}
		var cycle *snapshotSection[trafficpolicy.NodeACycleObservation]
		if snapshot.NodeACycle != nil {
			section := wireSnapshotSection(*snapshot.NodeACycle)
			if snapshot.NodeACycle.Err != nil {
				code := "node_a_cycle.read_failed"
				section.Error = &code
			}
			cycle = &section
		}
		var management *snapshotSection[metrics.ManagementHealth]
		if snapshot.ManagementHealth != nil {
			section := wireSnapshotSection(*snapshot.ManagementHealth)
			if section.Error != nil {
				code := "management_health.probe_unavailable"
				section.Error = &code
			}
			management = &section
		}
		var online *snapshotSection[metrics.XrayOnline]
		if snapshot.XrayOnline != nil {
			section := wireSnapshotSection(*snapshot.XrayOnline)
			if snapshot.XrayOnline.Err != nil {
				section.Value = metrics.XrayOnline{}
				code := "xray_online." + metrics.XrayOnlineReason(snapshot.XrayOnline.Err)
				section.Error = &code
			}
			online = &section
		}
		var autonomy *snapshotSection[cert.AutonomyObservation]
		if snapshot.CertificateAutonomy != nil {
			section := wireSnapshotSection(*snapshot.CertificateAutonomy)
			if section.Error != nil {
				code := "certificate_autonomy.read_failed"
				section.Error = &code
				section.Value = cert.AutonomyObservation{}
			}
			autonomy = &section
		}
		var singBox *snapshotSection[singbox.Runtime]
		if snapshot.SingBox != nil {
			section := wireSnapshotSection(*snapshot.SingBox)
			if section.Error != nil {
				code := "sing_box.runtime_unavailable"
				section.Error = &code
			}
			singBox = &section
		}
		var instanceTraffic *snapshotSection[*singbox.InstanceTraffic]
		if snapshot.SingBoxInstanceTraffic != nil {
			section := wireSnapshotSection(*snapshot.SingBoxInstanceTraffic)
			if section.Error != nil {
				code := "sing_box_instance_traffic.read_failed"
				section.Error = &code
				section.Value = nil
			}
			instanceTraffic = &section
		}
		response, err := json.Marshal(snapshotResponse{
			SingBox:             singBox,
			CertificateAutonomy: autonomy,
			XrayOnline:          online,
			ManagementHealth:    management,
			NodeACycle:          cycle,
			RuntimeConfirmation: confirmation,
			SchemaVersion:       SnapshotSchemaVersion,
			System:              wireSnapshotSection(snapshot.System),
			Xray:                wireSnapshotSection(snapshot.Xray),
			RunningConfig:       wireSnapshotSection(snapshot.RunningConfig),
			Traffic:             wireSnapshotSection(snapshot.Traffic),
			Certificates:        wireSnapshotSection(snapshot.Certificates),

			SingBoxInstanceTraffic: instanceTraffic,
		})
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// NewRuntimeConfirmationHandler uses the same owner and section as snapshot.
func NewRuntimeConfirmationHandler(collect func(context.Context) (metrics.RuntimeConfirmation, error)) command.Handler {
	return func(ctx context.Context, raw []byte) ([]byte, error) {
		var request command.CommandRequest
		var input map[string]json.RawMessage
		if json.Unmarshal(raw, &request) != nil || json.Unmarshal(request.Payload, &input) != nil || input == nil || len(input) != 0 {
			return nil, derrors.Invalid("runtime confirmation requires an empty object", "ipc.HandleRuntimeConfirmation")
		}
		start := time.Now()
		value, err := collect(ctx)
		section := wireRuntimeConfirmation(metrics.SnapshotSection[metrics.RuntimeConfirmation]{Value: value, Duration: time.Since(start), Err: err})
		return json.Marshal(struct {
			RuntimeConfirmation snapshotSection[metrics.RuntimeConfirmation] `json:"runtime_confirmation"`
		}{RuntimeConfirmation: section})
	}
}

func wireRuntimeConfirmation(section metrics.SnapshotSection[metrics.RuntimeConfirmation]) snapshotSection[metrics.RuntimeConfirmation] {
	out := wireSnapshotSection(section)
	if section.Err != nil {
		code := "runtime_confirmation.runtime_read_failed"
		var safe *metrics.RuntimeConfirmationError
		if errors.As(section.Err, &safe) {
			code = safe.Error()
		}
		out.Error = &code
	}
	return out
}

func wireSnapshotSection[T any](section metrics.SnapshotSection[T]) snapshotSection[T] {
	return snapshotSection[T]{
		Value:      section.Value,
		DurationNS: section.Duration.Nanoseconds(),
		Error:      snapshotErrorText(section.Err),
	}
}

func snapshotErrorText(err error) *string {
	if err == nil {
		return nil
	}
	message := err.Error()
	return &message
}
