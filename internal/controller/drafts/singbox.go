package drafts

import (
	"bytes"
	"net"
	"net/netip"
	"net/url"
	"path"
	"reflect"
	"strings"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func unsupportedDraftCore() error {
	return derrors.Invalid("core type is unsupported (core.core_type)", previewOperation, "path", "core.core_type")
}

func (s previewSnapshot) compileSingBox(nodeID string) (compiler.CompiledNode, error) {
	version, ok := catalog.SingBoxDraftVersion(s.draft.Document.Core.TargetVersion)
	if !ok {
		return compiler.CompiledNode{}, singBoxDraftField("core.target_version", "target version is unsupported for sing-box drafts", "", "")
	}
	if err := s.checkSingBoxDraft(); err != nil {
		return compiler.CompiledNode{}, err
	}
	input, identities, err := s.buildInput(nodeID)
	if err != nil {
		return compiler.CompiledNode{}, err
	}
	node, err := xraymodel.BuildNodeIR(input)
	if err != nil {
		return compiler.CompiledNode{}, err
	}
	return compiler.CompileSingBox(node, identities, version, s.draft.Document.Core.APIAddress)
}

func (s previewSnapshot) checkSingBoxDraft() error {
	doc := s.draft.Document
	if len(s.relays) != 0 {
		return singBoxDraftField("relays", "Relay is unsupported for sing-box", "node", s.draft.NodeID)
	}
	if doc.RawPatch.Present && !emptyJSONObject(doc.RawPatch.Value) {
		return singBoxDraftField("raw_patch.value", "raw patch is unsupported for sing-box", "", "")
	}
	if len(doc.Inbounds) != 1 {
		return singBoxDraftField("inbounds", "sing-box requires one ordinary VLESS or Hysteria2 inbound", "", "")
	}
	if len(doc.Outbounds) != 1 {
		return singBoxDraftField("outbounds", "sing-box requires one Freedom outbound", "", "")
	}
	if err := checkSingBoxInbound(doc.Inbounds[0], doc.Outbounds[0].ID); err != nil {
		return err
	}
	return checkSingBoxOutbound(doc.Outbounds[0])
}

func checkSingBoxInbound(in InboundConfig, outboundID string) error {
	unsupported := func(field string) error {
		return singBoxDraftField("inbounds[0]."+field, "inbound field is unsupported for sing-box", "inbound", in.ID)
	}
	tr := in.Transport
	hy2 := in.Protocol == ir.ProtocolHysteria2
	switch {
	case in.Protocol != ir.ProtocolVLESS && !hy2:
		return unsupported("protocol")
	case strings.TrimSpace(in.Tag) == "":
		return singBoxDraftField("inbounds[0].tag", "inbound tag is required", "inbound", in.ID)
	case net.ParseIP(in.Listen) == nil:
		return singBoxDraftField("inbounds[0].listen", "explicit listen IP is required", "inbound", in.ID)
	case in.Port < 1 || in.Port > 65535:
		return singBoxDraftField("inbounds[0].port", "listen port must be between 1 and 65535", "inbound", in.ID)
	case in.DefaultOutboundID == "" || in.DefaultOutboundID != outboundID:
		return singBoxDraftField("inbounds[0].default_outbound_id", "inbound must reference the Freedom outbound", "inbound", in.ID)
	case len(in.ProfileRefs) != 0:
		return unsupported("profile_refs")
	case in.TrafficPolicyRef != "":
		return unsupported("traffic_policy_ref")
	case hy2 && tr.Kind != transport.KindHysteria:
		return unsupported("transport.Kind")
	case !hy2 && tr.Kind != transport.KindRaw && tr.Kind != transport.KindWS && tr.Kind != transport.KindGRPC:
		return unsupported("transport.Kind")
	case tr.Kind == transport.KindRaw && tr.Raw == nil:
		return singBoxDraftField("inbounds[0].transport.Raw", "empty RAW settings are required", "inbound", in.ID)
	case tr.Kind != transport.KindRaw && tr.Raw != nil:
		return unsupported("transport.Raw")
	case tr.Raw != nil && tr.Raw.AcceptProxyProtocol != nil:
		return unsupported("transport.Raw.AcceptProxyProtocol")
	case tr.Raw != nil && tr.Raw.Header != nil:
		return unsupported("transport.Raw.Header")
	case tr.XHTTP != nil:
		return unsupported("transport.XHTTP")
	case tr.Kind != transport.KindWS && tr.WS != nil:
		return unsupported("transport.WS")
	case tr.Kind == transport.KindWS && tr.WS == nil:
		return singBoxDraftField("inbounds[0].transport.WS", "WebSocket path settings are required", "inbound", in.ID)
	case tr.WS != nil && !ordinarySingBoxWSPath(tr.WS.Path):
		return singBoxDraftField("inbounds[0].transport.WS.Path", "an explicit literal slash path is required, without query, fragment or encoding", "inbound", in.ID)
	case tr.WS != nil && tr.WS.Host != "":
		return unsupported("transport.WS.Host")
	case tr.WS != nil && len(tr.WS.Headers) != 0:
		return unsupported("transport.WS.Headers")
	case tr.WS != nil && tr.WS.AcceptProxyProtocol:
		return unsupported("transport.WS.AcceptProxyProtocol")
	case tr.WS != nil && tr.WS.HeartbeatPeriod != 0:
		return unsupported("transport.WS.HeartbeatPeriod")
	case tr.Kind != transport.KindGRPC && tr.GRPC != nil:
		return unsupported("transport.GRPC")
	case tr.Kind == transport.KindGRPC && tr.GRPC == nil:
		return singBoxDraftField("inbounds[0].transport.GRPC", "gRPC service name settings are required", "inbound", in.ID)
	case tr.GRPC != nil && tr.GRPC.Authority != "":
		return unsupported("transport.GRPC.Authority")
	case tr.GRPC != nil && tr.GRPC.MultiMode:
		return unsupported("transport.GRPC.MultiMode")
	case tr.GRPC != nil && tr.GRPC.IdleTimeout != 0:
		return unsupported("transport.GRPC.IdleTimeout")
	case tr.GRPC != nil && tr.GRPC.HealthCheckTimeout != 0:
		return unsupported("transport.GRPC.HealthCheckTimeout")
	case tr.GRPC != nil && tr.GRPC.PermitWithoutStream:
		return unsupported("transport.GRPC.PermitWithoutStream")
	case tr.GRPC != nil && tr.GRPC.InitialWindowsSize != 0:
		return unsupported("transport.GRPC.InitialWindowsSize")
	case tr.GRPC != nil && tr.GRPC.UserAgent != "":
		return unsupported("transport.GRPC.UserAgent")
	case !hy2 && tr.Hysteria != nil:
		return unsupported("transport.Hysteria")
	case hy2 && tr.Hysteria == nil:
		return unsupported("transport.Hysteria")
	case hy2 && tr.Hysteria.Version != 2:
		return unsupported("transport.Hysteria.Version")
	case hy2 && tr.Hysteria.Auth != "":
		return unsupported("transport.Hysteria.Auth")
	case hy2 && tr.Hysteria.UDPIdleTimeout != 0 && tr.Hysteria.UDPIdleTimeout != 60:
		return unsupported("transport.Hysteria.UDPIdleTimeout")
	case hy2 && tr.Hysteria.Masquerade != nil:
		return unsupported("transport.Hysteria.Masquerade")
	case hy2 && in.Security.Kind != security.KindTLS:
		return unsupported("security.Kind")
	case in.Security.Kind != security.KindNone && in.Security.Kind != security.KindTLS:
		return unsupported("security.Kind")
	case in.Security.Kind == security.KindTLS && in.Security.TLS == nil:
		return unsupported("security.TLS")
	case in.Security.Kind != security.KindTLS && in.Security.TLS != nil:
		return unsupported("security.TLS")
	case in.Security.Reality != nil:
		return unsupported("security.Reality")
	case !emptySingBoxSockopt(in.Sockopt):
		return unsupported("sockopt")
	case len(in.FinalMask.TCP) != 0 || len(in.FinalMask.UDP) != 0 || in.FinalMask.QuicParams != nil:
		return unsupported("final_mask")
	case in.XMUX != (advanced.XMUXConfig{}):
		return unsupported("xmux")
	}
	if in.Security.Kind == security.KindTLS {
		if field := unsupportedSingBoxTLSField(in.Security.TLS); field != "" {
			return unsupported("security.TLS." + field)
		}
	}
	return nil
}

// ServerName is persisted client metadata (including hostname binding), not
// a server-side sing-box TLS option. All other advanced settings must be neutral.
// Check path references only; certificate files belong to the target Node.
func unsupportedSingBoxTLSField(tls *security.TLSSettings) string {
	switch {
	case len(tls.ALPN) != 0:
		return "ALPN"
	case tls.MinVersion != "":
		return "MinVersion"
	case tls.MaxVersion != "":
		return "MaxVersion"
	case tls.CipherSuites != "":
		return "CipherSuites"
	case tls.AllowInsecure:
		return "AllowInsecure"
	case tls.Fingerprint != "":
		return "Fingerprint"
	case tls.RejectUnknownSNI:
		return "RejectUnknownSNI"
	case tls.DisableSystemRoot:
		return "DisableSystemRoot"
	case tls.EnableSessionResumption:
		return "EnableSessionResumption"
	case len(tls.CurvePreferences) != 0:
		return "CurvePreferences"
	case tls.PinnedPeerCertSHA256 != "":
		return "PinnedPeerCertSHA256"
	case tls.VerifyPeerCertByName != "":
		return "VerifyPeerCertByName"
	case tls.ECHServerKeys != "":
		return "ECHServerKeys"
	case tls.ECHConfigList != "":
		return "ECHConfigList"
	case len(tls.Certificates) != 1:
		return "Certificates"
	}
	cert := tls.Certificates[0]
	switch {
	case !path.IsAbs(cert.CertificateFile):
		return "Certificates[0].certificateFile"
	case !path.IsAbs(cert.KeyFile):
		return "Certificates[0].keyFile"
	case cert.Usage != "" && cert.Usage != "encipherment":
		return "Certificates[0].usage"
	case cert.OCSPStapling != 0:
		return "Certificates[0].ocspStapling"
	case cert.OneTimeLoading:
		return "Certificates[0].oneTimeLoading"
	case cert.BuildChain:
		return "Certificates[0].buildChain"
	}
	return ""
}

// The pinned server compares URL.Path and the literal HTTP request target.
// A plain path must therefore survive URL parsing without a second interpretation.
func ordinarySingBoxWSPath(path string) bool {
	parsed, err := url.ParseRequestURI(path)
	return err == nil && strings.HasPrefix(path, "/") && parsed.Path == path && parsed.RequestURI() == path
}

func checkSingBoxOutbound(out OutboundConfig) error {
	unsupported := func(field string) error {
		return singBoxDraftField("outbounds[0]."+field, "outbound field is unsupported for sing-box", "outbound", out.ID)
	}
	freedom := out.Freedom
	raw := bytes.TrimSpace(out.ProtocolConfig)
	switch {
	case out.Protocol != ir.ProtocolFreedom:
		return unsupported("protocol")
	case strings.TrimSpace(out.Tag) == "":
		return singBoxDraftField("outbounds[0].tag", "outbound tag is required", "outbound", out.ID)
	case !ordinarySingBoxSourceIP(out.SendThrough):
		return unsupported("send_through")
	case out.DependencyOutboundID != "":
		return unsupported("dependency_outbound_id")
	case len(raw) != 0 && !bytes.Equal(raw, []byte("null")) && !emptyJSONObject(raw):
		return unsupported("protocol_config")
	case !emptySingBoxSockopt(out.Sockopt):
		return unsupported("sockopt")
	case out.XMUX != (advanced.XMUXConfig{}):
		return unsupported("xmux")
	case out.Mux != (advanced.MuxConfig{}):
		return unsupported("mux")
	case !ordinarySingBoxDomainStrategy(freedom.DomainStrategy):
		return unsupported("freedom.domain_strategy")
	case freedom.Redirect != "":
		return unsupported("freedom.redirect")
	case freedom.UserLevel != 0:
		return unsupported("freedom.user_level")
	case freedom.Fragment != nil:
		return unsupported("freedom.fragment")
	case len(freedom.Noises) != 0:
		return unsupported("freedom.noises")
	case freedom.ProxyProtocol != 0:
		return unsupported("freedom.proxy_protocol")
	case len(freedom.FinalRules) != 0:
		return unsupported("freedom.final_rules")
	case !reflect.ValueOf(out.VLESS).IsZero():
		return unsupported("vless")
	case !reflect.ValueOf(out.Hysteria2).IsZero():
		return unsupported("hysteria2")
	case !reflect.ValueOf(out.WireGuard).IsZero():
		return unsupported("wireguard")
	case out.Socks != (outbound.SocksConfig{}):
		return unsupported("socks")
	case out.HTTP != (outbound.HTTPConfig{}):
		return unsupported("http")
	case out.Blackhole != (outbound.BlackholeConfig{}):
		return unsupported("blackhole")
	}
	return nil
}

// Only a concrete address can be losslessly mapped to one of the native
// family-specific bind fields. The saved typed string itself is unchanged.
func ordinarySingBoxSourceIP(source string) bool {
	if source == "" {
		return true
	}
	addr, err := netip.ParseAddr(source)
	return err == nil && addr.Zone() == "" && !addr.IsUnspecified() && !addr.Is4In6()
}

// The shared typed string is interpreted by the selected Core. Xray's
// DomainStrategy spellings are not aliases for the pinned sing-box options.
func ordinarySingBoxDomainStrategy(strategy string) bool {
	switch strategy {
	case "", "ipv4_only", "ipv6_only", "prefer_ipv4", "prefer_ipv6":
		return true
	default:
		return false
	}
}

func emptySingBoxSockopt(settings advanced.SockoptConfig) bool {
	if len(settings.CustomSockopt) == 0 {
		settings.CustomSockopt = nil
	}
	if len(settings.TrustedXForwardedFor) == 0 {
		settings.TrustedXForwardedFor = nil
	}
	return reflect.ValueOf(settings).IsZero()
}

func emptyJSONObject(raw []byte) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) >= 2 && trimmed[0] == '{' && trimmed[len(trimmed)-1] == '}' && len(bytes.TrimSpace(trimmed[1:len(trimmed)-1])) == 0
}

func singBoxDraftField(path, message, objectType, objectID string) error {
	return derrors.Invalid(message+" ("+path+")", previewOperation,
		"path", path, "object_type", objectType, "object_id", objectID)
}
