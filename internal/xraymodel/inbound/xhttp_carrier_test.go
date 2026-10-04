package inbound

import (
	"encoding/json"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"testing"
)

func TestVLESSXHTTPCarrierDoesNotAliasNewFields(t *testing.T) {
	var s transport.XHTTPSettings
	json.Unmarshal([]byte(`{"Mode":"packet-up","Host":"keep","Headers":{"X-Keep":"original"},"NoSSEHeader":true,"XPaddingBytes":"64-128"}`), &s)
	config := transport.Config{Kind: transport.KindXHTTP, XHTTP: &s}
	input := newVLESSInbound(config, security.SecurityConfig{Kind: security.KindNone}, json.RawMessage(`{"decryption":"none"}`))
	before, _ := json.Marshal(input)
	got, err := BuildVLESSInboundIR(input, nil)
	if err != nil {
		t.Fatal(err)
	}
	*got.Transport.XHTTP.Host = "changed"
	(*got.Transport.XHTTP.Headers)["X-Keep"] = "changed"
	*got.Transport.XHTTP.NoSSEHeader = false
	*got.Transport.XHTTP.XPaddingBytes = transport.XHTTPRangeNumber(1)
	after, _ := json.Marshal(input)
	if string(before) != string(after) {
		t.Fatal("built carrier aliases source")
	}
}
