package outbound

import (
	"fmt"
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeBuildWireGuardOutbound identifies invalid input to
	// BuildWireGuardOutboundIR.
	CodeBuildWireGuardOutbound derr.Code = "xray.outbound.wireguard_invalid"

	buildWireGuardOperation = "outbound.BuildWireGuardOutboundIR"

	codeWireGuardPrivateKeyInvalid   = "outbound.wireguard_private_key_invalid"
	codeWireGuardAddressesInvalid    = "outbound.wireguard_addresses_invalid"
	codeWireGuardPeersInvalid        = "outbound.wireguard_peers_invalid"
	codeWireGuardEndpointInvalid     = "outbound.wireguard_endpoint_invalid"
	codeWireGuardPublicKeyInvalid    = "outbound.wireguard_public_key_invalid"
	codeWireGuardPreSharedKeyInvalid = "outbound.wireguard_pre_shared_key_invalid"
	codeWireGuardReservedInvalid     = "outbound.wireguard_reserved_invalid"
	codeWireGuardMTUInvalid          = "outbound.wireguard_mtu_invalid"
	codeWireGuardWorkersInvalid      = "outbound.wireguard_workers_invalid"
)

// ErrBuildWireGuardOutboundIR matches errors returned by
// BuildWireGuardOutboundIR.
var ErrBuildWireGuardOutboundIR = derr.New(CodeBuildWireGuardOutbound, "wireguard outbound input is invalid")

// WireGuardPeerConfig is the minimal typed neutral peer surface for a
// WireGuard/WARP outbound. Key decoding and endpoint normalization belong to
// a future renderer and are intentionally not performed here.
type WireGuardPeerConfig struct {
	Endpoint     string `json:"endpoint"`
	PublicKey    string `json:"public_key"`
	PreSharedKey string `json:"pre_shared_key,omitempty"`
}

// WireGuardConfig is the PM05-owned typed neutral surface for a WireGuard/
// WARP outbound. Interface is an opaque selector or hint, and Workers is a
// historical tuning hint; neither claims support from the pinned renderer.
type WireGuardConfig struct {
	PrivateKey     string                `json:"private_key"`
	Addresses      []string              `json:"addresses"`
	Peers          []WireGuardPeerConfig `json:"peers"`
	Reserved       []byte                `json:"reserved,omitempty"`
	Interface      string                `json:"interface,omitempty"`
	MTU            int32                 `json:"mtu,omitempty"`
	Workers        int32                 `json:"workers,omitempty"`
	NoKernelTun    bool                  `json:"no_kernel_tun,omitempty"`
	DomainStrategy string                `json:"domain_strategy,omitempty"`
}

// BuildWireGuardOutboundIR validates the standalone outbound combination
// first, then maps the neutral identity and typed WireGuard arm without
// mutating or aliasing the input slices.
func BuildWireGuardOutboundIR(outbound ResolvedOutbound) (OutboundIR, error) {
	report := ValidateOutboundCombination(Config{
		Protocol:  outbound.Protocol,
		Transport: transport.Config{},
		Security:  security.SecurityConfig{Kind: security.KindNone},
		FinalMask: advanced.FinalMaskConfig{},
	})
	if !report.Valid {
		path := "protocol"
		code := ""
		if len(report.Findings) > 0 {
			path = report.Findings[0].Path
			code = report.Findings[0].Code
		}
		return OutboundIR{}, buildWireGuardError(outbound.ID, "outbound combination is invalid", path, code)
	}
	if outbound.Protocol != ir.ProtocolWireGuard {
		return OutboundIR{}, buildWireGuardError(outbound.ID, "outbound protocol is not wireguard", "protocol", "outbound.protocol_mismatch")
	}

	if strings.TrimSpace(outbound.WireGuard.PrivateKey) == "" {
		return OutboundIR{}, buildWireGuardError(
			outbound.ID,
			"wireguard private key is invalid",
			"wireguard.private_key",
			codeWireGuardPrivateKeyInvalid,
		)
	}
	if len(outbound.WireGuard.Addresses) == 0 {
		return OutboundIR{}, buildWireGuardError(
			outbound.ID,
			"wireguard addresses are invalid",
			"wireguard.addresses",
			codeWireGuardAddressesInvalid,
		)
	}
	for i, address := range outbound.WireGuard.Addresses {
		if !isWireGuardRequiredText(address) {
			return OutboundIR{}, buildWireGuardError(
				outbound.ID,
				"wireguard address is invalid",
				fmt.Sprintf("wireguard.addresses[%d]", i),
				codeWireGuardAddressesInvalid,
			)
		}
	}
	if len(outbound.WireGuard.Peers) == 0 {
		return OutboundIR{}, buildWireGuardError(
			outbound.ID,
			"wireguard peers are invalid",
			"wireguard.peers",
			codeWireGuardPeersInvalid,
		)
	}
	for i, peer := range outbound.WireGuard.Peers {
		if !isWireGuardRequiredText(peer.Endpoint) {
			return OutboundIR{}, buildWireGuardError(
				outbound.ID,
				"wireguard peer endpoint is invalid",
				fmt.Sprintf("wireguard.peers[%d].endpoint", i),
				codeWireGuardEndpointInvalid,
			)
		}
		if !isWireGuardRequiredText(peer.PublicKey) {
			return OutboundIR{}, buildWireGuardError(
				outbound.ID,
				"wireguard peer public key is invalid",
				fmt.Sprintf("wireguard.peers[%d].public_key", i),
				codeWireGuardPublicKeyInvalid,
			)
		}
		if peer.PreSharedKey != "" && strings.TrimSpace(peer.PreSharedKey) == "" {
			return OutboundIR{}, buildWireGuardError(
				outbound.ID,
				"wireguard peer pre-shared key is invalid",
				fmt.Sprintf("wireguard.peers[%d].pre_shared_key", i),
				codeWireGuardPreSharedKeyInvalid,
			)
		}
	}
	if len(outbound.WireGuard.Reserved) != 0 && len(outbound.WireGuard.Reserved) != 3 {
		return OutboundIR{}, buildWireGuardError(
			outbound.ID,
			"wireguard reserved bytes are invalid",
			"wireguard.reserved",
			codeWireGuardReservedInvalid,
		)
	}
	if outbound.WireGuard.MTU < 0 {
		return OutboundIR{}, buildWireGuardError(
			outbound.ID,
			"wireguard mtu is invalid",
			"wireguard.mtu",
			codeWireGuardMTUInvalid,
		)
	}
	if outbound.WireGuard.Workers < 0 {
		return OutboundIR{}, buildWireGuardError(
			outbound.ID,
			"wireguard workers is invalid",
			"wireguard.workers",
			codeWireGuardWorkersInvalid,
		)
	}

	wireGuard := cloneWireGuardConfig(outbound.WireGuard)
	return OutboundIR{
		ID:                   outbound.ID,
		Tag:                  outbound.Tag,
		Protocol:             outbound.Protocol,
		SendThrough:          outbound.SendThrough,
		DependencyOutboundID: outbound.DependencyOutboundID,
		Sockopt:              cloneOutboundSockopt(outbound.Sockopt),
		XMUX:                 outbound.XMUX,
		Mux:                  outbound.Mux,
		WireGuard:            &wireGuard,
	}, nil
}

func isWireGuardRequiredText(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}

func cloneWireGuardConfig(config WireGuardConfig) WireGuardConfig {
	clone := config
	clone.Addresses = cloneStringSlice(config.Addresses)
	clone.Peers = clonePeerSlice(config.Peers)
	clone.Reserved = cloneByteSlice(config.Reserved)
	return clone
}

func cloneStringSlice(values []string) []string {
	if values == nil {
		return nil
	}
	clone := make([]string, len(values))
	copy(clone, values)
	return clone
}

func clonePeerSlice(values []WireGuardPeerConfig) []WireGuardPeerConfig {
	if values == nil {
		return nil
	}
	clone := make([]WireGuardPeerConfig, len(values))
	copy(clone, values)
	return clone
}

func cloneByteSlice(values []byte) []byte {
	if values == nil {
		return nil
	}
	clone := make([]byte, len(values))
	copy(clone, values)
	return clone
}

func buildWireGuardError(outboundID, message, path, validationCode string) *derr.DomainError {
	pairs := []string{"outbound_id", outboundID, "path", path}
	if validationCode != "" {
		pairs = append(pairs, "validation_code", validationCode)
	}
	return derr.New(CodeBuildWireGuardOutbound, message).WithOp(buildWireGuardOperation).WithContext(pairs...)
}
