package xraymodel_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	testClientID  = "client-1"
	testVLESSUUID = "11111111-1111-4111-8111-111111111111"
)

func TestBuildNodeIRExternalConsumer(t *testing.T) {
	input := buildNodeInput()
	wantInput := buildNodeInput()

	got, err := xraymodel.BuildNodeIR(input)
	if err != nil {
		t.Fatalf("BuildNodeIR() error = %v", err)
	}
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("BuildNodeIR() changed input: got %#v, want %#v", input, wantInput)
	}
	if !got.Validation.Valid {
		t.Fatalf("Validation.Valid = false, findings = %#v", got.Validation.Findings)
	}
	if !hasWarning(got.Warnings, "normalize.empty_tag") {
		t.Fatalf("Warnings = %#v, want normalize.empty_tag", got.Warnings)
	}
	if !hasFinding(got.Validation.Findings, "validation.unreachable_outbound") {
		t.Fatalf("Validation findings = %#v, want unreachable outbound warning", got.Validation.Findings)
	}
	if got.NeutralFingerprint == "" {
		t.Fatal("NeutralFingerprint is empty")
	}

	if got.Resolved.SchemaVersion != ir.SchemaVersionV1 {
		t.Fatalf("resolved schema version = %q, want %q", got.Resolved.SchemaVersion, ir.SchemaVersionV1)
	}
	if len(got.Resolved.Inbounds) != 2 || len(got.Resolved.Outbounds) != 7 {
		t.Fatalf("resolved counts = %d inbounds, %d outbounds; want 2, 7", len(got.Resolved.Inbounds), len(got.Resolved.Outbounds))
	}
	if got.Resolved.Inbounds[0].ID != "ib-hy2" || got.Resolved.Inbounds[1].ID != "ib-vless" {
		t.Fatalf("resolved inbound order = %#v, want stable tag order", []string{got.Resolved.Inbounds[0].ID, got.Resolved.Inbounds[1].ID})
	}

	vless := inboundByID(t, got.Inbounds, "ib-vless")
	if vless.Tag != "z-vless" || vless.Listen != "127.0.0.1" || vless.Port != 10443 {
		t.Fatalf("vless neutral identity = %#v, want Draft values", vless)
	}
	if vless.DefaultOutboundID != "ob-vless" || vless.ResolvedOutboundID != "ob-vless" {
		t.Fatalf("vless default outbound = %#v", vless)
	}
	if vless.Decryption != "none" || len(vless.Clients) != 1 {
		t.Fatalf("vless protocol/client projection = %#v", vless)
	}
	if vless.Clients[0].ID != testClientID || vless.Clients[0].UUID != testVLESSUUID || vless.Clients[0].Email != "vless-label" || vless.Clients[0].Flow != "xtls-rprx-vision" {
		t.Fatalf("vless selected client = %#v", vless.Clients[0])
	}
	if vless.Transport.Kind != transport.KindXHTTP || vless.Transport.XHTTP == nil || vless.Transport.XHTTP.Mode != "stream-up" {
		t.Fatalf("vless transport = %#v, want carrier XHTTP", vless.Transport)
	}
	if vless.Security.Kind != security.KindReality || vless.Security.Reality == nil || vless.Security.Reality.Target != "example.test:443" {
		t.Fatalf("vless security = %#v, want carrier REALITY", vless.Security)
	}
	if vless.Sockopt.Mark != 17 || vless.XMUX.MaxConnections != "3-5" {
		t.Fatalf("vless advanced settings = sockopt %#v, xmux %#v", vless.Sockopt, vless.XMUX)
	}

	hy2 := inboundByID(t, got.Inbounds, "ib-hy2")
	if hy2.Tag != "a-hy2" || hy2.Listen != "0.0.0.0" || hy2.Port != 11443 || hy2.DefaultOutboundID != "ob-freedom" || hy2.ResolvedOutboundID != "ob-freedom" {
		t.Fatalf("hy2 neutral identity = %#v, want normalized Draft values", hy2)
	}
	if len(hy2.Clients) != 1 || hy2.Clients[0].ID != testClientID || hy2.Clients[0].Hysteria2Auth != "hy2-secret" || hy2.Clients[0].Email != "hy2-label" || hy2.Clients[0].UUID != "" {
		t.Fatalf("hy2 selected client = %#v", hy2.Clients)
	}
	if hy2.Transport.Kind != transport.KindHysteria || hy2.Transport.Hysteria == nil || hy2.Transport.Hysteria.Version != 2 || hy2.Security.Kind != security.KindTLS {
		t.Fatalf("hy2 stream/security = %#v / %#v", hy2.Transport, hy2.Security)
	}

	if len(got.Resolved.Inbounds[1].Clients) != 1 || got.Resolved.Inbounds[1].Clients[0].ID != testClientID {
		t.Fatalf("resolved vless clients = %#v, want only selected client", got.Resolved.Inbounds[1].Clients)
	}
	if len(got.Resolved.Inbounds[1].ResolvedProfiles) != 1 || got.Resolved.Inbounds[1].ResolvedProfiles[0].ID != "profile-1" {
		t.Fatalf("resolved profiles = %#v, want opaque profile-1", got.Resolved.Inbounds[1].ResolvedProfiles)
	}

	compiledInbounds, err := compiler.CompileInbounds(got.Inbounds, []compiler.ClientStatIdentity{{
		ClientID:             testClientID,
		XrayUserStatIdentity: "stable@example.test",
	}})
	if err != nil {
		t.Fatalf("CompileInbounds() error = %v", err)
	}
	if len(compiledInbounds.JSON) != 2 || len(compiledInbounds.InboundBindings) != 2 || len(compiledInbounds.ClientIdentities) != 1 {
		t.Fatalf("compiled inbound result = %#v, want two JSON/bindings and one identity", compiledInbounds)
	}
	if compiledInbounds.ClientIdentities[0] != (compiler.ClientIdentity{ClientID: testClientID, CoreEmail: "stable@example.test"}) {
		t.Fatalf("compiled client identity = %#v", compiledInbounds.ClientIdentities)
	}
	compiledVLESS := compiledInboundByTag(t, compiledInbounds.JSON, "z-vless")
	vlessSettings := compiledVLESS["settings"].(map[string]any)
	vlessClients := vlessSettings["clients"].([]map[string]any)
	if vlessClients[0]["id"] != testVLESSUUID || vlessClients[0]["email"] != "stable@example.test" {
		t.Fatalf("compiled vless client = %#v", vlessClients[0])
	}
	vlessStream := compiledVLESS["streamSettings"].(map[string]any)
	if vlessStream["network"] != "splithttp" || vlessStream["security"] != "reality" {
		t.Fatalf("compiled vless stream identity = %#v", vlessStream)
	}
	xhttpSettings := vlessStream["xhttpSettings"].(map[string]any)
	if xhttpSettings["mode"] != "stream-up" {
		t.Fatalf("compiled xhttp mode = %#v", xhttpSettings["mode"])
	}
	xmux, ok := xhttpSettings["xmux"].(advanced.XMUXJSON)
	if !ok || xmux.MaxConnections != "3-5" {
		t.Fatalf("compiled xhttp xmux = %#v", xhttpSettings["xmux"])
	}

	compiledHY2 := compiledInboundByTag(t, compiledInbounds.JSON, "a-hy2")
	hy2Settings := compiledHY2["settings"].(map[string]any)
	hy2Clients := hy2Settings["clients"].([]map[string]any)
	if hy2Clients[0]["auth"] != "hy2-secret" || hy2Clients[0]["email"] != "stable@example.test" {
		t.Fatalf("compiled hy2 client = %#v", hy2Clients[0])
	}
	hy2Stream := compiledHY2["streamSettings"].(map[string]any)
	if hy2Stream["network"] != "hysteria" || hy2Stream["security"] != "tls" {
		t.Fatalf("compiled hy2 stream identity = %#v", hy2Stream)
	}

	compiledOutbounds, err := compiler.CompileOutbounds(got.Outbounds)
	if err != nil {
		t.Fatalf("CompileOutbounds() error = %v", err)
	}
	if len(compiledOutbounds) != 7 {
		t.Fatalf("compiled outbound count = %d, want 7", len(compiledOutbounds))
	}
	for i, value := range compiledOutbounds {
		wantProtocol := string(got.Outbounds[i].Protocol)
		if got.Outbounds[i].Protocol == ir.ProtocolHysteria2 {
			wantProtocol = "hysteria"
		}
		if value["protocol"] != wantProtocol {
			t.Errorf("compiled outbound %d protocol = %v, want %q", i, value["protocol"], wantProtocol)
		}
		mux, ok := value["mux"].(advanced.MuxJSON)
		if !ok || !mux.Enabled || mux.Concurrency != 2 || mux.XudpConcurrency != 3 || mux.XudpProxyUDP443 != "allow" {
			t.Errorf("compiled outbound %d mux = %#v, want carrier mux", i, value["mux"])
		}
	}
}

func TestBuildNodeIRStableIDsAndNeutralFingerprint(t *testing.T) {
	first, err := xraymodel.BuildNodeIR(buildNodeInput())
	if err != nil {
		t.Fatalf("BuildNodeIR(first) error = %v", err)
	}

	reorderedInput := buildNodeInput()
	reverseInbounds(reorderedInput.Draft.Inbounds)
	reverseOutbounds(reorderedInput.Draft.Outbounds)
	reverseInboundCarriers(reorderedInput.Inbounds)
	reverseOutboundCarriers(reorderedInput.Outbounds)
	for i := range reorderedInput.Inbounds {
		reverseClients(reorderedInput.Inbounds[i].Clients)
	}
	second, err := xraymodel.BuildNodeIR(reorderedInput)
	if err != nil {
		t.Fatalf("BuildNodeIR(reordered) error = %v", err)
	}
	if !reflect.DeepEqual(first.Resolved, second.Resolved) || !reflect.DeepEqual(first.Inbounds, second.Inbounds) || !reflect.DeepEqual(first.Outbounds, second.Outbounds) {
		t.Fatalf("stable-ID reorder changed output:\nfirst=%#v\nsecond=%#v", first, second)
	}
	if first.NeutralFingerprint != second.NeutralFingerprint {
		t.Fatalf("reordered fingerprint = %q, want %q", second.NeutralFingerprint, first.NeutralFingerprint)
	}

	typedOnly := buildNodeInput()
	for i := range typedOnly.Inbounds {
		if typedOnly.Inbounds[i].ID == "ib-vless" {
			typedOnly.Inbounds[i].Transport.XHTTP.Mode = "packet-up"
		}
	}
	third, err := xraymodel.BuildNodeIR(typedOnly)
	if err != nil {
		t.Fatalf("BuildNodeIR(typed-only) error = %v", err)
	}
	if first.NeutralFingerprint != third.NeutralFingerprint {
		t.Fatalf("typed-only fingerprint = %q, want neutral fingerprint %q", third.NeutralFingerprint, first.NeutralFingerprint)
	}
	thirdVLESS := inboundByID(t, third.Inbounds, "ib-vless")
	if thirdVLESS.Transport.XHTTP == nil || thirdVLESS.Transport.XHTTP.Mode != "packet-up" {
		t.Fatalf("typed-only stream mode = %#v, want packet-up", thirdVLESS.Transport.XHTTP)
	}
}

func TestBuildNodeIRRejectsInvalidInputs(t *testing.T) {
	tests := []struct {
		name          string
		mutate        func(*xraymodel.NodeBuildInput)
		want          error
		wantCode      derr.Code
		contextValues map[string]string
	}{
		{
			name: "empty node id",
			mutate: func(input *xraymodel.NodeBuildInput) {
				input.Draft.NodeID = ""
			},
			want:          xraymodel.ErrNodeInputInvalid,
			wantCode:      xraymodel.CodeNodeInputInvalid,
			contextValues: map[string]string{"object_type": "node", "path": "node_id"},
		},
		{
			name: "missing inbound carrier",
			mutate: func(input *xraymodel.NodeBuildInput) {
				input.Inbounds = input.Inbounds[:1]
			},
			want:          xraymodel.ErrNodeInputInvalid,
			wantCode:      xraymodel.CodeNodeInputInvalid,
			contextValues: map[string]string{"object_id": "ib-vless", "path": "inbounds[id=ib-vless].carrier"},
		},
		{
			name: "extra inbound carrier",
			mutate: func(input *xraymodel.NodeBuildInput) {
				extra := input.Inbounds[0]
				extra.ResolvedInbound.InboundConfig.ID = "ib-extra"
				input.Inbounds = append(input.Inbounds, extra)
			},
			want:          xraymodel.ErrNodeInputInvalid,
			wantCode:      xraymodel.CodeNodeInputInvalid,
			contextValues: map[string]string{"object_id": "ib-extra", "path": "inbound_carriers[id=ib-extra].id"},
		},
		{
			name: "duplicate inbound carrier",
			mutate: func(input *xraymodel.NodeBuildInput) {
				input.Inbounds = append(input.Inbounds, input.Inbounds[0])
			},
			want:          xraymodel.ErrNodeInputInvalid,
			wantCode:      xraymodel.CodeNodeInputInvalid,
			contextValues: map[string]string{"object_id": "ib-hy2", "path": "inbound_carriers[id=ib-hy2].id"},
		},
		{
			name: "duplicate projected client",
			mutate: func(input *xraymodel.NodeBuildInput) {
				for i := range input.Inbounds {
					if input.Inbounds[i].ID == "ib-hy2" {
						input.Inbounds[i].Clients = append(input.Inbounds[i].Clients, input.Inbounds[i].Clients[0])
					}
				}
			},
			want:          xraymodel.ErrNodeInputInvalid,
			wantCode:      xraymodel.CodeNodeInputInvalid,
			contextValues: map[string]string{"object_id": testClientID, "path": "inbounds[id=ib-hy2].clients[2].id"},
		},
		{
			name: "missing outbound carrier",
			mutate: func(input *xraymodel.NodeBuildInput) {
				input.Outbounds = input.Outbounds[:1]
			},
			want:          xraymodel.ErrNodeInputInvalid,
			wantCode:      xraymodel.CodeNodeInputInvalid,
			contextValues: map[string]string{"object_id": "ob-blackhole", "path": "outbounds[id=ob-blackhole].carrier"},
		},
		{
			name: "missing client reference",
			mutate: func(input *xraymodel.NodeBuildInput) {
				for i := range input.Draft.Inbounds {
					if input.Draft.Inbounds[i].ID == "ib-vless" {
						input.Draft.Inbounds[i].ClientRefs[0].ClientID = "missing-client"
					}
				}
			},
			want:     ir.ErrValidationRefMissing,
			wantCode: ir.CodeValidationRefMissing,
		},
		{
			name: "graph port conflict",
			mutate: func(input *xraymodel.NodeBuildInput) {
				for i := range input.Draft.Inbounds {
					if input.Draft.Inbounds[i].ID == "ib-hy2" {
						input.Draft.Inbounds[i].Port = 10443
					}
				}
			},
			want:          ir.ErrValidationGraph,
			wantCode:      ir.CodeValidationGraph,
			contextValues: map[string]string{"object_id": "ib-vless", "validation_code": "validation.port_conflict"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := buildNodeInput()
			wantInput := buildNodeInput()
			test.mutate(&input)
			test.mutate(&wantInput)

			got, err := xraymodel.BuildNodeIR(input)
			if err == nil {
				t.Fatal("BuildNodeIR() error = nil, want failure")
			}
			if !reflect.DeepEqual(got, xraymodel.NodeIR{}) {
				t.Fatalf("BuildNodeIR() result = %#v, want zero NodeIR", got)
			}
			if !errors.Is(err, test.want) {
				t.Fatalf("BuildNodeIR() error = %v, want errors.Is(..., %v)", err, test.want)
			}
			if code, ok := derr.CodeOf(err); !ok || code != test.wantCode {
				t.Fatalf("error code = %q (ok=%t), want %q", code, ok, test.wantCode)
			}
			for key, want := range test.contextValues {
				if got := errorContext(err, key); got != want {
					t.Errorf("error context %s = %q, want %q; error = %v", key, got, want, err)
				}
			}
			if !reflect.DeepEqual(input, wantInput) {
				t.Fatalf("BuildNodeIR() changed input: got %#v, want %#v", input, wantInput)
			}
		})
	}
}

func TestBuildNodeIRReturnsBuilderFailureAfterEarlierBuild(t *testing.T) {
	input := buildBuilderFailureInput()
	wantInput := buildBuilderFailureInput()

	got, err := xraymodel.BuildNodeIR(input)
	if err == nil {
		t.Fatal("BuildNodeIR() error = nil, want later builder failure")
	}
	if !reflect.DeepEqual(got, xraymodel.NodeIR{}) {
		t.Fatalf("BuildNodeIR() result = %#v, want zero NodeIR", got)
	}
	if !errors.Is(err, inbound.ErrBuildVLESSInboundIR) {
		t.Fatalf("BuildNodeIR() error = %v, want VLESS builder error", err)
	}
	if code, ok := derr.CodeOf(err); !ok || code != inbound.CodeBuildVLESSInbound {
		t.Fatalf("builder error code = %q (ok=%t), want %q", code, ok, inbound.CodeBuildVLESSInbound)
	}
	if errorContext(err, "inbound_id") != "ib-invalid" || errorContext(err, "path") != "clients[0].identity.uuid" {
		t.Fatalf("builder error context = %v, want invalid inbound/path", err)
	}
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("BuildNodeIR() changed input: got %#v, want %#v", input, wantInput)
	}
}

func buildNodeInput() xraymodel.NodeBuildInput {
	return xraymodel.NodeBuildInput{
		Draft: ir.NodeDraft{
			NodeID: "node-1",
			Inbounds: []ir.InboundConfig{
				{
					ID:                "ib-vless",
					Tag:               "z-vless",
					Protocol:          ir.ProtocolVLESS,
					Listen:            "127.0.0.1",
					Port:              10443,
					ClientRefs:        []ir.ClientRef{{ClientID: testClientID, Email: "vless-label"}},
					ProfileRefs:       []ir.ProfileRef{{ProfileID: "profile-1"}},
					DefaultOutboundID: "ob-vless",
					TrafficPolicyRef:  "policy-1",
					ProtocolConfig:    json.RawMessage(`{"decryption":"none","flow":"xtls-rprx-vision"}`),
					UIOnlyFields:      map[string]string{"ignored": "yes"},
				},
				{
					ID:                "ib-hy2",
					Tag:               "a-hy2",
					Protocol:          ir.ProtocolHysteria2,
					Port:              11443,
					ClientRefs:        []ir.ClientRef{{ClientID: testClientID, Email: "hy2-label"}},
					DefaultOutboundID: "ob-freedom",
					ProtocolConfig:    json.RawMessage(`{"version":2}`),
				},
			},
			Outbounds: []ir.OutboundConfig{
				{ID: "ob-wireguard", Tag: "wireguard", Protocol: ir.ProtocolWireGuard},
				{ID: "ob-http", Tag: "http", Protocol: ir.ProtocolHTTP},
				{ID: "ob-socks", Tag: "socks", Protocol: ir.ProtocolSocks},
				{ID: "ob-hy2", Tag: "hy2-relay", Protocol: ir.ProtocolHysteria2, DependencyOutboundID: "ob-freedom"},
				{ID: "ob-vless", Tag: "relay", Protocol: ir.ProtocolVLESS, DependencyOutboundID: "ob-freedom"},
				{ID: "ob-blackhole", Protocol: ir.ProtocolBlackhole},
				{ID: "ob-freedom", Tag: "direct", Protocol: ir.ProtocolFreedom},
			},
		},
		Profiles: []ir.Profile{{ID: "profile-1", Name: "opaque", Config: json.RawMessage(`{"transport":"opaque"}`)}},
		Inbounds: []inbound.ResolvedInbound{
			{
				ResolvedInbound: ir.ResolvedInbound{
					InboundConfig: ir.InboundConfig{ID: "ib-hy2", Tag: "carrier-hy2", Protocol: ir.ProtocolVLESS, Listen: "carrier-listen", Port: 1},
					Clients: []ir.GlobalClient{
						{ID: testClientID, Name: "hy2", Identity: json.RawMessage(`{"hy2_auth":"hy2-secret"}`)},
						{ID: "unused-hy2", Identity: json.RawMessage(`{"hy2_auth":"unused"}`)},
					},
				},
				Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60}},
				Security:  security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
			},
			{
				ResolvedInbound: ir.ResolvedInbound{
					InboundConfig: ir.InboundConfig{ID: "ib-vless", Tag: "carrier-vless", Protocol: ir.ProtocolHysteria2, Listen: "carrier-listen", Port: 2},
					Clients: []ir.GlobalClient{
						{ID: "unused-vless", Identity: json.RawMessage(`{"uuid":"22222222-2222-4222-8222-222222222222"}`)},
						{ID: testClientID, Name: "vless", Identity: json.RawMessage(`{"uuid":"11111111-1111-4111-8111-111111111111"}`)},
					},
				},
				Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "stream-up"}},
				Security: security.SecurityConfig{Kind: security.KindReality, Reality: &security.RealitySettings{
					Target: "example.test:443", ServerNames: []string{"example.test"}, PrivateKey: "private-key", ShortIDs: []string{"0123456789abcdef"},
				}},
				Sockopt: advanced.SockoptConfig{Mark: 17},
				XMUX:    advanced.XMUXConfig{MaxConnections: "3-5"},
			},
		},
		Outbounds: buildOutboundCarriers(),
	}
}

func buildOutboundCarriers() []outbound.ResolvedOutbound {
	return []outbound.ResolvedOutbound{
		{
			ResolvedOutbound: carrierNeutral("ob-wireguard"),
			Mux:              testMux(),
			WireGuard: outbound.WireGuardConfig{
				PrivateKey: "private-key",
				Addresses:  []string{"10.0.0.2/32"},
				Peers:      []outbound.WireGuardPeerConfig{{Endpoint: "wg.example:51820", PublicKey: "public-key", PreSharedKey: "pre-shared-key"}},
				Reserved:   []byte{1, 2, 3},
				MTU:        1420,
			},
		},
		{
			ResolvedOutbound: carrierNeutral("ob-http"),
			Mux:              testMux(),
			HTTP:             outbound.HTTPConfig{Address: "http.example", Port: 8080, Username: "user", Password: "pass", UserLevel: 2},
		},
		{
			ResolvedOutbound: carrierNeutral("ob-socks"),
			Mux:              testMux(),
			Socks:            outbound.SocksConfig{Address: "socks.example", Port: 1080, Username: "user", Password: "pass", UserLevel: 1},
		},
		{
			ResolvedOutbound: carrierNeutral("ob-hy2"),
			Mux:              testMux(),
			Hysteria2: outbound.Hysteria2Config{
				Version: 2, Address: "hy2.example", Port: 443,
				Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60}},
				Security:  security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
			},
		},
		{
			ResolvedOutbound: carrierNeutral("ob-vless"),
			Mux:              testMux(),
			VLESS: outbound.VLESSConfig{
				Address: "relay.example", Port: 443, ServiceUUID: "00000000-0000-4000-8000-000000000001", Encryption: "none", Flow: "xtls-rprx-vision",
				Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
				Security:  security.SecurityConfig{Kind: security.KindReality, Reality: &security.RealitySettings{ServerName: "relay.example", PublicKey: "public-key"}},
			},
			Sockopt: advanced.SockoptConfig{Mark: 17},
		},
		{
			ResolvedOutbound: carrierNeutral("ob-blackhole"),
			Mux:              testMux(),
			Blackhole:        outbound.BlackholeConfig{Response: outbound.BlackholeResponse{Type: outbound.BlackholeResponseNone}},
		},
		{
			ResolvedOutbound: carrierNeutral("ob-freedom"),
			Mux:              testMux(),
			Freedom:          outbound.FreedomConfig{DomainStrategy: "UseIPv4"},
		},
	}
}

func buildBuilderFailureInput() xraymodel.NodeBuildInput {
	return xraymodel.NodeBuildInput{
		Draft: ir.NodeDraft{
			NodeID: "builder-error-node",
			Inbounds: []ir.InboundConfig{
				{ID: "ib-valid", Tag: "a-valid", Protocol: ir.ProtocolVLESS, Port: 2001, ClientRefs: []ir.ClientRef{{ClientID: "valid-client"}}, DefaultOutboundID: "ob-freedom", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`)},
				{ID: "ib-invalid", Tag: "b-invalid", Protocol: ir.ProtocolVLESS, Port: 2002, ClientRefs: []ir.ClientRef{{ClientID: "invalid-client"}}, DefaultOutboundID: "ob-freedom", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`)},
			},
			Outbounds: []ir.OutboundConfig{{ID: "ob-freedom", Tag: "direct", Protocol: ir.ProtocolFreedom}},
		},
		Inbounds: []inbound.ResolvedInbound{
			vlessCarrier("ib-invalid", []ir.GlobalClient{{ID: "invalid-client", Identity: json.RawMessage(`{"uuid":"not-a-uuid"}`)}}),
			vlessCarrier("ib-valid", []ir.GlobalClient{{ID: "valid-client", Identity: json.RawMessage(`{"uuid":"33333333-3333-4333-8333-333333333333"}`)}}),
		},
		Outbounds: []outbound.ResolvedOutbound{{ResolvedOutbound: carrierNeutral("ob-freedom"), Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"}}},
	}
}

func vlessCarrier(id string, clients []ir.GlobalClient) inbound.ResolvedInbound {
	return inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: ir.InboundConfig{ID: id, Tag: "carrier-" + id, Protocol: ir.ProtocolHysteria2},
			Clients:       clients,
		},
		Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		Security:  security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
	}
}

func carrierNeutral(id string) ir.ResolvedOutbound {
	return ir.ResolvedOutbound{OutboundConfig: ir.OutboundConfig{ID: id, Tag: "carrier-" + id, Protocol: ir.ProtocolBlackhole, SendThrough: "carrier-source"}}
}

func testMux() advanced.MuxConfig {
	return advanced.MuxConfig{Enabled: true, Concurrency: 2, XudpConcurrency: 3, XudpProxyUDP443: "allow"}
}

func inboundByID(t *testing.T, values []inbound.InboundIR, id string) inbound.InboundIR {
	t.Helper()
	for _, value := range values {
		if value.ID == id {
			return value
		}
	}
	t.Fatalf("inbound %q not found in %#v", id, values)
	return inbound.InboundIR{}
}

func compiledInboundByTag(t *testing.T, values []map[string]any, tag string) map[string]any {
	t.Helper()
	for _, value := range values {
		if value["tag"] == tag {
			return value
		}
	}
	t.Fatalf("compiled inbound tag %q not found in %#v", tag, values)
	return nil
}

func hasWarning(values []ir.Warning, code string) bool {
	for _, value := range values {
		if value.Code == code {
			return true
		}
	}
	return false
}

func hasFinding(values []ir.Validation, code string) bool {
	for _, value := range values {
		if value.Code == code {
			return true
		}
	}
	return false
}

func errorContext(err error, key string) string {
	var domainError *derr.DomainError
	if !errors.As(err, &domainError) {
		return ""
	}
	for _, value := range domainError.Context {
		if value.Key == key {
			return value.Value
		}
	}
	return ""
}

func reverseInbounds(values []ir.InboundConfig) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func reverseOutbounds(values []ir.OutboundConfig) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func reverseInboundCarriers(values []inbound.ResolvedInbound) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func reverseOutboundCarriers(values []outbound.ResolvedOutbound) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func reverseClients(values []ir.GlobalClient) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}
