package advanced

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

func TestRenderSockoptZeroValue(t *testing.T) {
	got, err := RenderSockopt(SockoptConfig{})
	if err != nil {
		t.Fatalf("RenderSockopt() error = %v", err)
	}
	if !reflect.DeepEqual(got, SockoptJSON{}) {
		t.Fatalf("RenderSockopt() = %#v, want zero output", got)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	want := `{"mark":0,"tcpFastOpen":null,"tproxy":"","acceptProxyProtocol":false,"domainStrategy":"","dialerProxy":"","tcpKeepAliveInterval":0,"tcpKeepAliveIdle":0,"tcpCongestion":"","tcpWindowClamp":0,"tcpMaxSeg":0,"penetrate":false,"tcpUserTimeout":0,"v6only":false,"interface":"","tcpMptcp":false,"customSockopt":null,"addressPortStrategy":"","happyEyeballs":null,"trustedXForwardedFor":null}`
	if string(encoded) != want {
		t.Fatalf("JSON = %s, want %s", encoded, want)
	}
}

func TestRenderSockoptRendersAllFieldsAndJSON(t *testing.T) {
	config := SockoptConfig{
		Mark:                 -17,
		TCPFastOpen:          float64(256),
		TProxy:               "tproxy",
		AcceptProxyProtocol:  true,
		DomainStrategy:       "UseIP",
		DialerProxy:          "proxy",
		TCPKeepAliveInterval: 11,
		TCPKeepAliveIdle:     12,
		TCPCongestion:        "bbr",
		TCPWindowClamp:       13,
		TCPMaxSeg:            14,
		Penetrate:            true,
		TCPUserTimeout:       15,
		V6Only:               true,
		Interface:            "eth0",
		TCPMPTCP:             true,
		CustomSockopt: []CustomSockoptConfig{{
			System:  "linux",
			Network: "tcp",
			Level:   "1",
			Opt:     "2",
			Value:   "3",
			Type:    "int",
		}},
		AddressPortStrategy: "srvPortOnly",
		HappyEyeballs: &HappyEyeballsConfig{
			PrioritizeIPv6:   true,
			TryDelayMs:       250,
			Interleave:       3,
			MaxConcurrentTry: 8,
		},
		TrustedXForwardedFor: []string{"10.0.0.1", "2001:db8::/32"},
	}

	got, err := RenderSockopt(config)
	if err != nil {
		t.Fatalf("RenderSockopt() error = %v", err)
	}
	want := SockoptJSON{
		Mark:                 -17,
		TCPFastOpen:          float64(256),
		TProxy:               "tproxy",
		AcceptProxyProtocol:  true,
		DomainStrategy:       "UseIP",
		DialerProxy:          "proxy",
		TCPKeepAliveInterval: 11,
		TCPKeepAliveIdle:     12,
		TCPCongestion:        "bbr",
		TCPWindowClamp:       13,
		TCPMaxSeg:            14,
		Penetrate:            true,
		TCPUserTimeout:       15,
		V6Only:               true,
		Interface:            "eth0",
		TCPMPTCP:             true,
		CustomSockopt: []CustomSockoptConfig{{
			System:  "linux",
			Network: "tcp",
			Level:   "1",
			Opt:     "2",
			Value:   "3",
			Type:    "int",
		}},
		AddressPortStrategy: "srvPortOnly",
		HappyEyeballs: &HappyEyeballsConfig{
			PrioritizeIPv6:   true,
			TryDelayMs:       250,
			Interleave:       3,
			MaxConcurrentTry: 8,
		},
		TrustedXForwardedFor: []string{"10.0.0.1", "2001:db8::/32"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RenderSockopt() = %#v, want %#v", got, want)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	wantJSON := `{"mark":-17,"tcpFastOpen":256,"tproxy":"tproxy","acceptProxyProtocol":true,"domainStrategy":"UseIP","dialerProxy":"proxy","tcpKeepAliveInterval":11,"tcpKeepAliveIdle":12,"tcpCongestion":"bbr","tcpWindowClamp":13,"tcpMaxSeg":14,"penetrate":true,"tcpUserTimeout":15,"v6only":true,"interface":"eth0","tcpMptcp":true,"customSockopt":[{"system":"linux","network":"tcp","level":"1","opt":"2","value":"3","type":"int"}],"addressPortStrategy":"srvPortOnly","happyEyeballs":{"prioritizeIPv6":true,"tryDelayMs":250,"interleave":3,"maxConcurrentTry":8},"trustedXForwardedFor":["10.0.0.1","2001:db8::/32"]}`
	if string(encoded) != wantJSON {
		t.Fatalf("JSON = %s, want %s", encoded, wantJSON)
	}
}

func TestRenderSockoptPresentHappyEyeballsDefaultsAreWarningOnly(t *testing.T) {
	config := SockoptConfig{HappyEyeballs: &HappyEyeballsConfig{}}

	got, err := RenderSockopt(config)
	if err != nil {
		t.Fatalf("RenderSockopt() error = %v, want warning-only success", err)
	}
	wantHappyEyeballs := &HappyEyeballsConfig{
		PrioritizeIPv6:   false,
		TryDelayMs:       0,
		Interleave:       1,
		MaxConcurrentTry: 4,
	}
	if !reflect.DeepEqual(got.HappyEyeballs, wantHappyEyeballs) {
		t.Fatalf("HappyEyeballs = %#v, want %#v", got.HappyEyeballs, wantHappyEyeballs)
	}
	if !reflect.DeepEqual(config, SockoptConfig{HappyEyeballs: &HappyEyeballsConfig{}}) {
		t.Fatalf("RenderSockopt() mutated input: %#v", config)
	}
}

func TestRenderSockoptPreservesUnknownTProxyForPinnedDefault(t *testing.T) {
	config := SockoptConfig{TProxy: "unknown"}

	got, err := RenderSockopt(config)
	if err != nil {
		t.Fatalf("RenderSockopt() error = %v, want pinned default-to-Off behavior", err)
	}
	if got.TProxy != config.TProxy {
		t.Fatalf("TProxy = %q, want preserved input %q", got.TProxy, config.TProxy)
	}
}

func TestRenderSockoptIsDeterministicAndIsolatesMutableFields(t *testing.T) {
	config := SockoptConfig{
		TCPFastOpen:    true,
		DomainStrategy: "UseIP",
		CustomSockopt: []CustomSockoptConfig{{
			System: "linux",
			Opt:    "reuseport",
		}},
		HappyEyeballs: &HappyEyeballsConfig{
			PrioritizeIPv6: true,
			TryDelayMs:     500,
		},
		TrustedXForwardedFor: []string{"192.0.2.1"},
	}
	wantInput := SockoptConfig{
		TCPFastOpen:    true,
		DomainStrategy: "UseIP",
		CustomSockopt: []CustomSockoptConfig{{
			System: "linux",
			Opt:    "reuseport",
		}},
		HappyEyeballs: &HappyEyeballsConfig{
			PrioritizeIPv6: true,
			TryDelayMs:     500,
		},
		TrustedXForwardedFor: []string{"192.0.2.1"},
	}

	first, firstErr := RenderSockopt(config)
	second, secondErr := RenderSockopt(config)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderSockopt() errors = %v, %v", firstErr, secondErr)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(config, wantInput) {
		t.Fatalf("RenderSockopt() mutated input: got=%#v want=%#v", config, wantInput)
	}

	first.CustomSockopt[0].Value = "changed"
	first.HappyEyeballs.Interleave = 9
	first.TrustedXForwardedFor[0] = "changed"
	if !reflect.DeepEqual(config, wantInput) {
		t.Fatalf("RenderSockopt() returned shared mutable data: got=%#v want=%#v", config, wantInput)
	}
	if second.CustomSockopt[0].Value != "" || second.HappyEyeballs.Interleave != 1 || second.TrustedXForwardedFor[0] != "192.0.2.1" {
		t.Fatalf("RenderSockopt() results share mutable data: second=%#v", second)
	}
}

func TestRenderSockoptInvalidInputReturnsZeroTypedError(t *testing.T) {
	got, err := RenderSockopt(SockoptConfig{TCPFastOpen: "invalid"})
	if !reflect.DeepEqual(got, SockoptJSON{}) {
		t.Fatalf("RenderSockopt() output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("RenderSockopt() error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderSockopt) {
		t.Fatalf("errors.Is(err, ErrRenderSockopt) = false; err=%v", err)
	}

	var domainErr *derr.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("errors.As(err, *DomainError) = false; err=%v", err)
	}
	if domainErr.Code != CodeRenderSockopt {
		t.Fatalf("DomainError.Code = %q, want %q", domainErr.Code, CodeRenderSockopt)
	}
	if domainErr.Op != "advanced.RenderSockopt" {
		t.Fatalf("DomainError.Op = %q, want %q", domainErr.Op, "advanced.RenderSockopt")
	}
	wantContext := []derr.KeyValue{
		{Key: "path", Value: "config.tcpFastOpen"},
		{Key: "validation_code", Value: CodeInvalidTCPFastOpenType},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("DomainError.Context = %#v, want %#v", domainErr.Context, wantContext)
	}
}
