package advanced

import (
	"encoding/json"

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
	TCP        []TCPMask         `json:"tcp,omitempty"`
	UDP        []UDPMask         `json:"udp,omitempty"`
	QuicParams *QuicParamsConfig `json:"quicParams,omitempty"`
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

func cloneQuicParams(value *QuicParamsConfig) *QuicParamsConfig {
	if value == nil {
		return nil
	}
	clone := *value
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
