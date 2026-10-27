package certificates

import (
	"context"
	"encoding/json"

	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

// BuildCFXHTTPPreset reads saved sources once and returns an independent value.
// Membership, identity, persistence and deployment remain with their callers.
func (s *Service) BuildCFXHTTPPreset(ctx context.Context, nodeID string, in CFXHTTPPresetInput) (CFXHTTPPreset, error) {
	if !present(nodeID) || !present(in.HostnameID) || !present(in.ProfileID) || !present(in.InboundID) || !present(in.Tag) || !present(in.Path) || !present(in.Decryption) || in.Decryption == "none" {
		return CFXHTTPPreset{}, invalid("explicit Node, hostname, Profile, inbound ID, tag, Path and enabled VLESS Encryption are required")
	}
	switch in.Mode {
	case "auto", "packet-up", "stream-up", "stream-one":
	default:
		return CFXHTTPPreset{}, invalid("an explicit XHTTP mode is required")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return CFXHTTPPreset{}, err
	}
	h, err := s.cloudflare.GetHostname(ctx, in.HostnameID)
	if err != nil {
		return CFXHTTPPreset{}, err
	}
	p, err := s.profiles.GetProfile(ctx, in.ProfileID)
	if err != nil {
		return CFXHTTPPreset{}, err
	}
	if h.NodeID != nodeID || p.NodeID != nodeID || p.HostnameID != h.ID {
		return CFXHTTPPreset{}, invalid("hostname and Profile must belong to the selected Node and each other")
	}
	protocol := map[string]string{"decryption": in.Decryption}
	if in.Flow != "" {
		protocol["flow"] = in.Flow
	}
	protocolJSON, err := json.Marshal(protocol)
	if err != nil {
		return CFXHTTPPreset{}, err
	}
	source := inbound.InboundConfig{
		Protocol: ir.ProtocolVLESS, Listen: in.Listen, ProtocolConfig: protocolJSON,
		Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{
			Host: &h.FQDN, Path: &in.Path, Mode: in.Mode,
		}},
		Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{
			ALPN: in.ALPN, MinVersion: in.MinVersion, MaxVersion: in.MaxVersion,
			Certificates: []security.TLSCertificate{{CertificateFile: p.CertificatePath, KeyFile: p.PrivateKeyPath, Usage: "encipherment"}},
		}},
	}
	value, err := inbound.CreateInbound(nodeID, inbound.CreateInput{
		Source: source, ID: in.InboundID, Tag: in.Tag, Port: in.Port, DefaultOutboundID: in.DefaultOutboundID,
	})
	if err != nil {
		return CFXHTTPPreset{}, err
	}
	return CFXHTTPPreset{NodeID: nodeID, HostnameID: h.ID, ProfileID: p.ID, FQDN: h.FQDN, Inbound: drafts.InboundConfig(value)}, nil
}
