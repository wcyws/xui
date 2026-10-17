package advanced

import (
	"encoding/json"
	"strconv"
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeRenderFinalMask identifies invalid input to RenderFinalMask.
	CodeRenderFinalMask derr.Code = "xray.advanced.final_mask_invalid"

	renderFinalMaskOperation = "advanced.RenderFinalMask"
)

// ErrRenderFinalMask matches errors returned by RenderFinalMask.
var ErrRenderFinalMask = derr.New(CodeRenderFinalMask, "final mask is invalid")

// FinalMaskJSON is the typed final-mask JSON surface.
type FinalMaskJSON struct {
	TCP        []TCPMask       `json:"tcp,omitempty"`
	UDP        []UDPMask       `json:"udp,omitempty"`
	QuicParams *QuicParamsJSON `json:"quicParams,omitempty"`
}

// QuicParamsJSON keeps the typed fields isolated from their persisted source,
// and encodes UDP-hop endpoints in the pinned Core's scalar wire format.
type QuicParamsJSON QuicParamsConfig

// MarshalJSON renders UDP-hop scalars without changing the typed endpoints.
func (value QuicParamsJSON) MarshalJSON() ([]byte, error) {
	type fields QuicParamsJSON
	ports := make([]string, len(value.UdpHop.PortList.Range))
	for i, port := range value.UdpHop.PortList.Range {
		ports[i] = strconv.FormatUint(uint64(port.From), 10)
		if port.From != port.To {
			ports[i] += "-" + strconv.FormatUint(uint64(port.To), 10)
		}
	}
	interval := strconv.FormatInt(int64(value.UdpHop.Interval.From), 10)
	if value.UdpHop.Interval.From != value.UdpHop.Interval.To {
		interval += "-" + strconv.FormatInt(int64(value.UdpHop.Interval.To), 10)
	}
	return json.Marshal(struct {
		fields
		UdpHop struct {
			Ports    string `json:"ports"`
			Interval string `json:"interval"`
		} `json:"udpHop"`
	}{fields: fields(value), UdpHop: struct {
		Ports    string `json:"ports"`
		Interval string `json:"interval"`
	}{Ports: strings.Join(ports, ","), Interval: interval}})
}

// RenderFinalMask validates and renders the typed final-mask configuration.
// The renderer copies every mutable input field so callers can safely modify
// the result without changing the source configuration.
func RenderFinalMask(config FinalMaskConfig) (FinalMaskJSON, error) {
	report := ValidateFinalMask(config, transport.Config{})
	if !report.Valid {
		finding := report.Findings[0]
		return FinalMaskJSON{}, renderFinalMaskError(finding.Path, finding.Code)
	}

	return FinalMaskJSON{
		TCP:        cloneTCPMasks(config.TCP),
		UDP:        cloneUDPMasks(config.UDP),
		QuicParams: cloneQuicParams(config.QuicParams),
	}, nil
}

func cloneTCPMasks(values []TCPMask) []TCPMask {
	if values == nil {
		return nil
	}
	clone := make([]TCPMask, len(values))
	for i, value := range values {
		clone[i] = TCPMask{
			Type:     value.Type,
			Settings: cloneRawMessage(value.Settings),
		}
	}
	return clone
}

func cloneUDPMasks(values []UDPMask) []UDPMask {
	if values == nil {
		return nil
	}
	clone := make([]UDPMask, len(values))
	for i, value := range values {
		clone[i] = UDPMask{
			Type:     value.Type,
			Settings: cloneRawMessage(value.Settings),
		}
	}
	return clone
}

func cloneRawMessage(value *json.RawMessage) *json.RawMessage {
	if value == nil {
		return nil
	}
	clone := make(json.RawMessage, len(*value))
	copy(clone, *value)
	return &clone
}

func cloneQuicParams(value *QuicParamsConfig) *QuicParamsJSON {
	if value == nil {
		return nil
	}
	clone := QuicParamsJSON(*value)
	clone.UdpHop.PortList.Range = append([]PortRange(nil), value.UdpHop.PortList.Range...)
	return &clone
}

func renderFinalMaskError(path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderFinalMask, "final mask validation failed").
		WithOp(renderFinalMaskOperation).
		WithContext(
			"path", path,
			"validation_code", validationCode,
		)
}
