package export

import (
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"net/url"
	"reflect"
	"testing"
)

func TestHostnameBindingSameFrozenMetadataAndOriginalRenderer(t *testing.T) {
	selection := Selection{NodeID: "node", InboundID: "target", EndpointSource: "hostname_binding", Advertised: Advertised{Port: 34443}}
	frozen := drafts.FrozenCompilation{Draft: drafts.Draft{Document: drafts.Document{Inbounds: []drafts.InboundConfig{{ID: "target", AdvertisedAddress: "old-public.test", Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "old-sni.test"}}}}}}}
	final := map[string]any{"protocol": "vless", "settings": map[string]any{"decryption": "none"}, "streamSettings": map[string]any{"network": "tcp", "security": "tls", "tlsSettings": map[string]any{}}}
	endpoint := PreparedEndpoint{Selection: selection, Row: Row{Protocol: "vless", Label: "literal", Status: "exportable"}, Final: final, Member: map[string]any{"id": "11111111-1111-4111-8111-111111111111"}, Path: "compiled.inbounds[0]"}
	resolveHostnameBinding(&endpoint, frozen)
	result, err := ExportRawLinks([]PreparedEndpoint{endpoint})
	if err != nil || result.Artifact == nil {
		t.Fatal(result, err)
	}
	uri, err := url.Parse(*result.Rows[0].URI)
	if err != nil {
		t.Fatal(err)
	}
	if uri.Host != "old-public.test:34443" || uri.Query().Get("sni") != "old-sni.test" || selection.Advertised.Host != "" || selection.TLS.ServerName != "" {
		t.Fatal("mixed source or mutated request")
	}
	// A valid binding keeps the original advanced unsupported boundary.
	tls := final["streamSettings"].(map[string]any)["tlsSettings"].(map[string]any)
	tls["minVersion"] = "1.2"
	result, err = ExportRawLinks([]PreparedEndpoint{endpoint})
	if err != nil || result.Artifact != nil || result.Rows[0].Status != "unsupported" || tls["minVersion"] != "1.2" {
		t.Fatal("advanced source was sanitized", result, err)
	}
	for _, securityKind := range []security.Kind{security.KindTLS, security.KindNone} {
		missing := frozen
		missing.Draft.Document.Inbounds = []drafts.InboundConfig{{ID: "target", Security: security.SecurityConfig{Kind: securityKind, TLS: &security.TLSSettings{ServerName: "unrelated-sni.test"}}}}
		bad := endpoint
		bad.Selection = selection
		bad.Row.Status = "exportable"
		bad.Row.Reasons = nil
		resolveHostnameBinding(&bad, missing)
		result, err = ExportRawLinks([]PreparedEndpoint{bad})
		if err != nil || result.Artifact != nil || result.Rows[0].Status != "blocked" || bad.Final != nil || bad.Member != nil {
			t.Fatal("missing binding borrowed another value", result, err)
		}
	}
	manual := endpoint
	manual.Selection = selection
	manual.Selection.EndpointSource = "manual"
	manual.Selection.Advertised.Host = "manual.test"
	manual.Selection.TLS.ServerName = "manual-sni.test"
	before := manual.Selection
	resolveHostnameBinding(&manual, frozen)
	if !reflect.DeepEqual(manual.Selection, before) {
		t.Fatal("manual behavior changed")
	}
}
func TestHostnameBindingRequestRemainsExplicit(t *testing.T) {
	request := ExportRequest{ClientID: "client", Source: "saved_draft", Format: "raw", Selection: []Selection{{NodeID: "node", InboundID: "target", EndpointSource: "hostname_binding", Advertised: Advertised{Port: 12345}}}}
	if err := validateRequest(request); err != nil {
		t.Fatal(err)
	}
	for _, patch := range []func(*Selection){func(s *Selection) { s.Advertised.Host = "manual.test" }, func(s *Selection) { s.TLS.ServerName = "manual.test" }, func(s *Selection) { s.Advertised.Port = 0 }, func(s *Selection) { s.EndpointSource = "unknown" }} {
		bad := request
		bad.Selection = append([]Selection(nil), request.Selection...)
		patch(&bad.Selection[0])
		if validateRequest(bad) == nil {
			t.Fatal("ambiguous binding input accepted")
		}
	}
}
