package security

import (
	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeRenderVLESSEncryption identifies an invalid side supplied to
	// RenderVLESSEncryption.
	CodeRenderVLESSEncryption derr.Code = "xray.security.vless_encryption_invalid"

	renderVLESSEncryptionOperation = "security.RenderVLESSEncryption"
)

// ErrRenderVLESSEncryption matches errors returned by
// RenderVLESSEncryption.
var ErrRenderVLESSEncryption = derr.New(CodeRenderVLESSEncryption, "vless encryption fields are invalid")

// VLESSProtocolConfig is the minimal typed VLESS protocol configuration used
// by RenderVLESSEncryption.
type VLESSProtocolConfig struct {
	Decryption string `json:"decryption,omitempty"`
	Encryption string `json:"encryption,omitempty"`
	Flow       string `json:"flow,omitempty"`
}

// VLESSEncryptionJSON is the typed VLESS protocol JSON surface.
type VLESSEncryptionJSON struct {
	Decryption string `json:"decryption,omitempty"`
	Encryption string `json:"encryption,omitempty"`
	Flow       string `json:"flow,omitempty"`
}

// RenderVLESSEncryption renders only the VLESS protocol fields owned by the
// selected configuration side. It does not validate or normalize field
// values.
func RenderVLESSEncryption(protocolConfig VLESSProtocolConfig, side transport.Side) (VLESSEncryptionJSON, error) {
	switch side {
	case transport.SideInbound:
		return VLESSEncryptionJSON{
			Decryption: protocolConfig.Decryption,
			Flow:       protocolConfig.Flow,
		}, nil
	case transport.SideOutbound:
		return VLESSEncryptionJSON{
			Encryption: protocolConfig.Encryption,
			Flow:       protocolConfig.Flow,
		}, nil
	default:
		return VLESSEncryptionJSON{}, renderVLESSEncryptionError(side)
	}
}

func renderVLESSEncryptionError(side transport.Side) *derr.DomainError {
	return derr.New(CodeRenderVLESSEncryption, "vless encryption side is invalid").
		WithOp(renderVLESSEncryptionOperation).
		WithContext(
			"side", string(side),
			"path", "side",
			"validation_code", CodeUnsupportedSide,
		)
}
