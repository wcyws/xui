package outbound

import (
	"strings"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

// XHTTPDownloadSettings is one independent download connection, without a
// protocol account or another download connection.
type XHTTPDownloadSettings struct {
	Address   string                    `json:"address"`
	Port      int                       `json:"port"`
	Transport transport.Config          `json:"transport"`
	Security  security.SecurityConfig   `json:"security"`
	Sockopt   *advanced.SockoptConfig   `json:"sockopt,omitempty"`
	FinalMask *advanced.FinalMaskConfig `json:"final_mask,omitempty"`
	XMUX      *advanced.XMUXConfig      `json:"xmux,omitempty"`
}

// ValidateXHTTPDownload validates only the aggregate and reuses the existing
// leaf contracts. A lower stream-one mode is legal: Core still uses a GET.
func ValidateXHTTPDownload(parent VLESSConfig) ir.ValidationReport {
	d := parent.DownloadSettings
	if d == nil {
		return ir.ValidationReport{Valid: true}
	}
	const root = "vless.download_settings"
	fail := func(path, code, message string) ir.ValidationReport {
		return ir.ValidationReport{Findings: []ir.Validation{{Severity: ir.SeverityError, Path: path, Code: code, Message: message}}}
	}
	if parent.ID == nil || parent.ServiceUUID != "" {
		return fail(root, "outbound.download_source_invalid", "download_settings requires an ordinary VLESS upstream")
	}
	if parent.Transport.Kind != transport.KindXHTTP || parent.Transport.XHTTP == nil {
		return fail(root, "outbound.download_parent_transport_invalid", "download_settings requires parent XHTTP")
	}
	if parent.Transport.XHTTP.Mode == "stream-one" {
		return fail(root, "outbound.download_parent_mode_invalid", "download_settings cannot be used with parent stream-one")
	}
	if d.Address == "" || strings.TrimSpace(d.Address) != d.Address {
		return fail(root+".address", "outbound.download_address_invalid", "download address must be explicit without surrounding whitespace")
	}
	if d.Port < 1 || d.Port > 65535 {
		return fail(root+".port", "outbound.download_port_invalid", "download port must be 1..65535")
	}
	if d.Transport.Kind != transport.KindXHTTP {
		return fail(root+".transport.kind", "outbound.download_transport_invalid", "download transport must be XHTTP")
	}
	tr := transport.ValidateTransport(d.Transport.Kind, d.Transport)
	if !tr.Valid {
		f := tr.Findings[0]
		path := strings.TrimPrefix(f.Path, "config.")
		if path == "config" {
			path = ""
		}
		return fail(strings.TrimSuffix(root+".transport."+path, "."), f.Code, "download transport is invalid")
	}
	type leafReport struct {
		path   string
		report ir.ValidationReport
	}
	reports := []leafReport{
		{"security", security.ValidateSecurity(d.Security, ir.ProtocolVLESS, d.Transport, transport.SideOutbound)},
	}
	if d.Sockopt != nil {
		reports = append(reports, leafReport{"sockopt", advanced.ValidateSockopt(*d.Sockopt)})
	}
	if d.FinalMask != nil {
		reports = append(reports, leafReport{"final_mask", advanced.ValidateFinalMask(*d.FinalMask, d.Transport)})
	}
	if d.XMUX != nil {
		reports = append(reports, leafReport{"xmux", advanced.ValidateXMUX(*d.XMUX)})
	}
	for _, entry := range reports {
		if !entry.report.Valid {
			f := entry.report.Findings[0]
			path := strings.TrimPrefix(f.Path, "config.")
			if path == entry.path || path == "config" {
				path = ""
			}
			return fail(strings.TrimSuffix(root+"."+entry.path+"."+path, "."), f.Code, f.Message)
		}
	}
	if d.Security.Kind == security.KindTLS && d.Security.TLS != nil && len(d.Security.TLS.ALPN) == 1 && d.Security.TLS.ALPN[0] == "h3" && d.FinalMask != nil && d.FinalMask.QuicParams != nil && strings.ToLower(d.FinalMask.QuicParams.Congestion) == "brutal" {
		return fail(root+".final_mask.quicParams.congestion", "outbound.download_h3_brutal_unsupported", "fixed Core XHTTP H3 download does not support brutal congestion")
	}
	return ir.ValidationReport{Valid: true}
}

func cloneXHTTPDownload(d *XHTTPDownloadSettings) *XHTTPDownloadSettings {
	if d == nil {
		return nil
	}
	c := *d
	c.Transport = cloneCopyTransport(d.Transport)
	c.Security = cloneCopySecurity(d.Security)
	if d.Sockopt != nil {
		s := cloneOutboundSockopt(*d.Sockopt)
		s.TCPFastOpen = cloneCopyJSONValue(d.Sockopt.TCPFastOpen)
		c.Sockopt = &s
	}
	if d.FinalMask != nil {
		m := cloneVLESSFinalMask(*d.FinalMask)
		c.FinalMask = &m
	}
	if d.XMUX != nil {
		x := *d.XMUX
		c.XMUX = &x
	}
	return &c
}
