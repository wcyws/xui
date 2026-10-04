package inbound

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildHysteria2InboundIRDetachesMasquerade(t *testing.T) {
	var settings transport.HysteriaSettings
	if err := json.Unmarshal([]byte(`{"Version":2,"UDPIdleTimeout":0,"Masquerade":{"Type":"StRiNg","Dir":"dir","URL":"url","RewriteHost":false,"Insecure":false,"Content":"body","Headers":{"X-Keep":"original"},"StatusCode":200}}`), &settings); err != nil {
		t.Fatal(err)
	}
	input := newHysteria2Inbound(transport.Config{Kind: transport.KindHysteria, Hysteria: &settings}, security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}}, json.RawMessage(`{"version":2}`))
	before, _ := json.Marshal(input)
	first, err := BuildHysteria2InboundIR(input, nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildHysteria2InboundIR(input, nil)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatal("builder changed output", err)
	}
	m := first.Transport.Hysteria.Masquerade
	*m.Type, *m.Dir, *m.URL, *m.Content = "404", "changed", "changed", "changed"
	*m.RewriteHost, *m.Insecure, *m.StatusCode = true, true, 999
	(*m.Headers)["X-Keep"] = "changed"
	first.Transport.Hysteria.UDPIdleTimeout = 600
	after, _ := json.Marshal(input)
	if string(before) != string(after) || !reflect.DeepEqual(second.Transport, input.Transport) {
		t.Fatal("builder aliases source or another output")
	}
	if first.Transport.Hysteria == input.Transport.Hysteria || m == input.Transport.Hysteria.Masquerade {
		t.Fatal("builder aliases arm or masquerade")
	}
}
