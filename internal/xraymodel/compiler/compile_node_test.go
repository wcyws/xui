package compiler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	compileNodeClientID = "compile-client"
	compileNodeUUID     = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	compileNodeHY2Auth  = "compile-hy2-auth"
	compileNodeEmail    = "compile-client@example.test"
)

func TestCompileNodeBuildsRealBuildNodeIRIntoFinalJSON(t *testing.T) {
	node, identities := compileNodeFixture(t)
	before := mustMarshalCompileNodeJSON(t, node)

	got, err := compiler.CompileNode(compiler.CompileInput{
		Node:                 node,
		ClientStatIdentities: identities,
		CoreType:             "xray",
		TargetVersion:        "26.7.28",
		APIAddress:           "127.0.0.1:10085",
	})
	if err != nil {
		t.Fatalf("CompileNode() error = %v", err)
	}

	if got.NodeID != "compile-node" || got.CoreType != "xray" || got.TargetVersion != "26.7.28" || got.APIAddress != "127.0.0.1:10085" {
		t.Fatalf("compiled metadata = %#v", got)
	}
	if len(got.JSON) == 0 || !json.Valid(got.JSON) {
		t.Fatalf("final JSON is not valid: %s", got.JSON)
	}
	if got.Config["api"].(map[string]any)["tag"] != "xui-api" {
		t.Fatalf("API fragment = %#v", got.Config["api"])
	}

	routing := got.Config["routing"].(map[string]any)
	rules := routing["rules"].([]any)
	if len(rules) != 3 {
		t.Fatalf("len(routing.rules) = %d, want API rule plus two business rules", len(rules))
	}
	firstRule := rules[0].(map[string]any)
	if firstRule["inboundTag"].([]any)[0] != "xui-api" || firstRule["outboundTag"] != "xui-api" {
		t.Fatalf("first routing rule = %#v", firstRule)
	}

	wantClientIdentities := []compiler.ClientIdentity{{ClientID: compileNodeClientID, CoreEmail: compileNodeEmail}}
	if !reflect.DeepEqual(got.ClientIdentities, wantClientIdentities) {
		t.Fatalf("ClientIdentities = %#v, want %#v", got.ClientIdentities, wantClientIdentities)
	}
	if len(got.InboundBindings) != 2 {
		t.Fatalf("InboundBindings = %#v, want two bindings", got.InboundBindings)
	}
	for _, binding := range got.InboundBindings {
		if len(binding.ClientIDs) != 1 || binding.ClientIDs[0] != compileNodeClientID {
			t.Fatalf("binding = %#v", binding)
		}
	}
	if !reflect.DeepEqual(got.OutboundIdentities, []compiler.OutboundIdentity{{
		OutboundID: "compile-direct",
		Tag:        "compile-direct",
		Protocol:   "freedom",
	}}) {
		t.Fatalf("OutboundIdentities = %#v", got.OutboundIdentities)
	}
	if got.Trace["node"]["compile-node"][0] != "" || len(got.Trace["inbound"]) != 2 || len(got.Trace["outbound"]) != 1 || len(got.Trace["client"][compileNodeClientID]) != 2 {
		t.Fatalf("Trace = %#v", got.Trace)
	}
	assertCompileNodeTraceFinal(t, got)
	if !reflect.DeepEqual(got.Warnings, node.Warnings) || !reflect.DeepEqual(got.Validation, node.Validation) {
		t.Fatalf("aggregation diagnostics changed: warnings=%#v validation=%#v", got.Warnings, got.Validation)
	}

	after := mustMarshalCompileNodeJSON(t, node)
	if !bytes.Equal(before, after) {
		t.Fatalf("CompileNode() mutated BuildNodeIR output: before=%s after=%s", before, after)
	}
}

func TestCompileNodeAcceptsOfficialVersionTagAndDoesNotConsumeAbsentPatch(t *testing.T) {
	node, identities := compileNodeFixture(t)
	got, err := compiler.CompileNode(compiler.CompileInput{
		Node:                 node,
		ClientStatIdentities: identities,
		CoreType:             "xray",
		TargetVersion:        "v26.7.28",
		APIAddress:           "127.0.0.1:10085",
		RawPatch:             func() {},
	})
	if err != nil {
		t.Fatalf("CompileNode() with absent patch error = %v", err)
	}
	if got.TargetVersion != "26.7.28" {
		t.Fatalf("TargetVersion = %q, want normalized current implementation version", got.TargetVersion)
	}
}

func TestCompileNodePreservesLegalPatchAndFinalArrayReordering(t *testing.T) {
	node, identities := compileNodeFixture(t)
	base, err := compiler.CompileNode(compiler.CompileInput{
		Node:                 node,
		ClientStatIdentities: identities,
		CoreType:             "xray",
		TargetVersion:        "26.7.28",
		APIAddress:           "127.0.0.1:10085",
	})
	if err != nil {
		t.Fatalf("base CompileNode() error = %v", err)
	}

	inbounds := cloneCompileNodeJSON(t, base.Config["inbounds"])
	inboundValues := inbounds.([]any)
	// Keep the reserved API inbound first and reorder the two business entries.
	inboundValues[1], inboundValues[2] = inboundValues[2], inboundValues[1]
	patch := map[string]any{
		"log":      map[string]any{"loglevel": "warning"},
		"inbounds": inboundValues,
	}
	got, err := compiler.CompileNode(compiler.CompileInput{
		Node:                 node,
		ClientStatIdentities: identities,
		CoreType:             "xray",
		TargetVersion:        "26.7.28",
		APIAddress:           "127.0.0.1:10085",
		RawPatchPresent:      true,
		RawPatch:             patch,
	})
	if err != nil {
		t.Fatalf("CompileNode() legal patch error = %v", err)
	}
	if got.Config["log"].(map[string]any)["loglevel"] != "warning" {
		t.Fatalf("advanced patch was not preserved: %#v", got.Config["log"])
	}
	if !reflect.DeepEqual(got.ClientIdentities, base.ClientIdentities) || !reflect.DeepEqual(got.InboundBindings, base.InboundBindings) {
		t.Fatalf("final F02 mappings changed across legal array reorder: got=%#v/%#v base=%#v/%#v", got.ClientIdentities, got.InboundBindings, base.ClientIdentities, base.InboundBindings)
	}
	if got.Trace["inbound"]["compile-vless"][0] != "/inbounds/1" || got.Trace["inbound"]["compile-hy2"][0] != "/inbounds/2" {
		t.Fatalf("Trace did not follow final inbound positions: %#v", got.Trace["inbound"])
	}
	assertCompileNodeTraceFinal(t, got)
}

func TestCompileNodeRejectsPatchConflictAndNullWithZeroArtifact(t *testing.T) {
	node, identities := compileNodeFixture(t)
	base, err := compiler.CompileNode(compiler.CompileInput{
		Node:                 node,
		ClientStatIdentities: identities,
		CoreType:             "xray",
		TargetVersion:        "26.7.28",
		APIAddress:           "127.0.0.1:10085",
	})
	if err != nil {
		t.Fatalf("base CompileNode() error = %v", err)
	}
	inbounds := cloneCompileNodeJSON(t, base.Config["inbounds"]).([]any)
	clientSettings := inbounds[1].(map[string]any)["settings"].(map[string]any)
	clients := clientSettings["clients"].([]any)
	clients[0].(map[string]any)["email"] = "changed@example.test"

	tests := []struct {
		name  string
		patch any
	}{
		{name: "managed identity conflict", patch: map[string]any{"inbounds": inbounds}},
		{name: "explicit null", patch: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := compiler.CompileNode(compiler.CompileInput{
				Node:                 node,
				ClientStatIdentities: identities,
				CoreType:             "xray",
				TargetVersion:        "26.7.28",
				APIAddress:           "127.0.0.1:10085",
				RawPatchPresent:      true,
				RawPatch:             test.patch,
			})
			if err == nil {
				t.Fatal("CompileNode() error = nil, want failure")
			}
			if !reflect.DeepEqual(got, compiler.CompiledNode{}) {
				t.Fatalf("CompileNode() artifact = %#v, want zero artifact", got)
			}
		})
	}
}

func TestCompileNodeRejectsUnsupportedExplicitTargetAndCore(t *testing.T) {
	node, identities := compileNodeFixture(t)
	tests := []struct {
		name          string
		coreType      string
		targetVersion string
		apiAddress    string
	}{
		{name: "unsupported core", coreType: "sing-box", targetVersion: "26.7.28", apiAddress: "127.0.0.1:10085"},
		{name: "unsupported version", coreType: "xray", targetVersion: "26.8.0", apiAddress: "127.0.0.1:10085"},
		{name: "invalid explicit API address", coreType: "xray", targetVersion: "26.7.28", apiAddress: "0.0.0.0:10085"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := compiler.CompileNode(compiler.CompileInput{
				Node:                 node,
				ClientStatIdentities: identities,
				CoreType:             test.coreType,
				TargetVersion:        test.targetVersion,
				APIAddress:           test.apiAddress,
			})
			if err == nil {
				t.Fatal("CompileNode() error = nil, want failure")
			}
			if !reflect.DeepEqual(got, compiler.CompiledNode{}) {
				t.Fatalf("CompileNode() artifact = %#v, want zero artifact", got)
			}
		})
	}
}

func TestCompileNodePropagatesProtectedMappingAndRendererErrors(t *testing.T) {
	node, identities := compileNodeFixture(t)
	tests := []struct {
		name      string
		input     compiler.CompileInput
		want      error
		wantCode  derr.Code
		wantParts []string
	}{
		{
			name: "API conflict",
			input: compiler.CompileInput{
				Node:                 node,
				ClientStatIdentities: identities,
				CoreType:             "xray",
				TargetVersion:        "26.7.28",
				APIAddress:           "127.0.0.1:10085",
				RawPatchPresent:      true,
				RawPatch:             map[string]any{"api": map[string]any{"tag": "changed-api"}},
			},
			want:      compiler.ErrApplyRawPatch,
			wantCode:  compiler.CodeApplyRawPatch,
			wantParts: []string{"/api/tag"},
		},
		{
			name: "model outbound deleted by patch",
			input: compiler.CompileInput{
				Node:                 node,
				ClientStatIdentities: identities,
				CoreType:             "xray",
				TargetVersion:        "26.7.28",
				APIAddress:           "127.0.0.1:10085",
				RawPatchPresent:      true,
				RawPatch:             map[string]any{"outbounds": []any{}},
			},
			want:      compiler.ErrBuildCompileTrace,
			wantCode:  compiler.CodeBuildCompileTrace,
			wantParts: []string{"/outbounds"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := compiler.CompileNode(test.input)
			assertCompileNodeFailure(t, got, err, test.want, test.wantCode, test.wantParts...)
		})
	}

	t.Run("artificially inconsistent neutral input F10 error", func(t *testing.T) {
		// Deliberately corrupt only the neutral half to verify CompileNode
		// propagates the existing F10 error; this is not a BuildNodeIR snapshot.
		f10Node := node
		f10Node.Resolved.Outbounds = append([]ir.ResolvedOutbound(nil), node.Resolved.Outbounds...)
		f10Node.Resolved.Outbounds = append(f10Node.Resolved.Outbounds, node.Resolved.Outbounds[0])
		got, err := compiler.CompileNode(compiler.CompileInput{
			Node:                 f10Node,
			ClientStatIdentities: identities,
			CoreType:             "xray",
			TargetVersion:        "26.7.28",
			APIAddress:           "127.0.0.1:10085",
		})
		assertCompileNodeFailure(t, got, err, compiler.ErrBuildCompileTrace, compiler.CodeBuildCompileTrace, "object_id=compile-direct", "ambiguous")
	})

	t.Run("BuildNodeIR-valid TLS renderer rejection", func(t *testing.T) {
		tlsNode, tlsIdentities := compileNodeRendererFailureFixture(t)
		got, err := compiler.CompileNode(compiler.CompileInput{
			Node:                 tlsNode,
			ClientStatIdentities: tlsIdentities,
			CoreType:             "xray",
			TargetVersion:        "26.7.28",
			APIAddress:           "127.0.0.1:10085",
		})
		assertCompileNodeFailure(t, got, err, compiler.ErrCompileInbounds, compiler.CodeCompileInbounds,
			"path=config.tls.allowInsecure", "validation_code=security.tls_allow_insecure_unsupported")
		if !errors.Is(err, security.ErrRenderTLSSettings) {
			t.Fatalf("CompileNode() error = %v, want original TLS renderer cause", err)
		}
		if gotCode, ok := derr.CodeOf(security.ErrRenderTLSSettings); !ok || gotCode != security.CodeRenderTLSSettings {
			t.Fatalf("TLS renderer cause code = %q (ok=%t), want %q", gotCode, ok, security.CodeRenderTLSSettings)
		}
	})
}

func assertCompileNodeFailure(t *testing.T, got compiler.CompiledNode, err error, want error, wantCode derr.Code, wantParts ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("CompileNode() error = nil, want failure")
	}
	if !reflect.DeepEqual(got, compiler.CompiledNode{}) {
		t.Fatalf("CompileNode() artifact = %#v, want zero artifact", got)
	}
	if !errors.Is(err, want) {
		t.Fatalf("CompileNode() error = %v, want errors.Is(..., %v)", err, want)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != wantCode {
		t.Fatalf("CompileNode() error code = %q (ok=%t), want %q", gotCode, ok, wantCode)
	}
	for _, part := range wantParts {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("CompileNode() error = %q, want substring %q", err, part)
		}
	}
}

func assertCompileNodeTraceFinal(t *testing.T, compiled compiler.CompiledNode) {
	t.Helper()
	root := compiled.Config
	for _, objects := range compiled.Trace {
		for _, paths := range objects {
			for _, path := range paths {
				if resolveJSONPointer(t, root, path) == nil {
					t.Fatalf("trace pointer %q resolved to nil", path)
				}
			}
		}
	}

	inboundChecks := map[string]struct {
		tag      string
		protocol string
		port     json.Number
	}{
		"compile-vless": {tag: "compile-vless", protocol: "vless", port: json.Number("11001")},
		"compile-hy2":   {tag: "compile-hy2", protocol: "hysteria", port: json.Number("11002")},
	}
	for inboundID, want := range inboundChecks {
		paths := compiled.Trace["inbound"][inboundID]
		if len(paths) != 1 {
			t.Fatalf("inbound trace %q = %#v, want one pointer", inboundID, paths)
		}
		assertTraceFields(t, root, paths[0], map[string]any{
			"tag":      want.tag,
			"protocol": want.protocol,
			"port":     want.port,
		})
		inboundObject := resolveJSONPointer(t, root, paths[0]).(map[string]any)
		settings := inboundObject["settings"].(map[string]any)
		clients := settings["clients"].([]any)
		if len(clients) != 1 {
			t.Fatalf("inbound %q clients = %#v, want one final client", inboundID, clients)
		}
		client := clients[0].(map[string]any)
		if client["email"] != compileNodeEmail {
			t.Fatalf("inbound %q client email = %#v, want %q", inboundID, client["email"], compileNodeEmail)
		}
		streamSettings := inboundObject["streamSettings"].(map[string]any)
		switch inboundID {
		case "compile-vless":
			if settings["decryption"] != "none" || client["id"] != compileNodeUUID {
				t.Fatalf("VLESS final typed fields = %#v, want decryption none and UUID", settings)
			}
			if streamSettings["network"] != "tcp" || streamSettings["security"] != "none" {
				t.Fatalf("VLESS final stream settings = %#v", streamSettings)
			}
		case "compile-hy2":
			if settings["version"] != json.Number("2") || client["auth"] != compileNodeHY2Auth {
				t.Fatalf("Hysteria final typed fields = %#v, want version 2 and auth", settings)
			}
			if streamSettings["network"] != "hysteria" || streamSettings["security"] != "tls" {
				t.Fatalf("Hysteria final stream settings = %#v", streamSettings)
			}
			hysteriaSettings := streamSettings["hysteriaSettings"].(map[string]any)
			if hysteriaSettings["version"] != json.Number("2") || hysteriaSettings["udpIdleTimeout"] != json.Number("60") {
				t.Fatalf("Hysteria final transport fields = %#v, want version 2/udpIdleTimeout 60", hysteriaSettings)
			}
		}
	}

	clientPaths := compiled.Trace["client"][compileNodeClientID]
	if len(clientPaths) != 2 {
		t.Fatalf("client trace = %#v, want two final pointers", compiled.Trace["client"])
	}
	seenCredentials := map[string]bool{}
	for _, path := range clientPaths {
		client := resolveJSONPointer(t, root, path).(map[string]any)
		if client["email"] != compileNodeEmail {
			t.Fatalf("client pointer %q email = %#v, want %q", path, client["email"], compileNodeEmail)
		}
		switch {
		case client["id"] == compileNodeUUID:
			seenCredentials["uuid"] = true
		case client["auth"] == compileNodeHY2Auth:
			seenCredentials["auth"] = true
		default:
			t.Fatalf("client pointer %q has unexpected final credential: %#v", path, client)
		}
	}
	if !seenCredentials["uuid"] || !seenCredentials["auth"] {
		t.Fatalf("client trace credentials = %#v, want both VLESS UUID and Hysteria auth", seenCredentials)
	}

	outboundPaths := compiled.Trace["outbound"]["compile-direct"]
	if len(outboundPaths) != 1 {
		t.Fatalf("outbound trace = %#v, want one pointer", compiled.Trace["outbound"])
	}
	assertTraceFields(t, root, outboundPaths[0], map[string]any{
		"tag":      "compile-direct",
		"protocol": "freedom",
	})
	outboundObject := resolveJSONPointer(t, root, outboundPaths[0]).(map[string]any)
	outboundSettings := outboundObject["settings"].(map[string]any)
	if outboundSettings["domainStrategy"] != "UseIPv4" {
		t.Fatalf("outbound final typed fields = %#v, want domainStrategy UseIPv4", outboundSettings)
	}
}

func compileNodeFixture(t *testing.T) (xraymodel.NodeIR, []compiler.ClientStatIdentity) {
	t.Helper()
	return compileNodeFixtureWithTLS(t, false)
}

func compileNodeRendererFailureFixture(t *testing.T) (xraymodel.NodeIR, []compiler.ClientStatIdentity) {
	t.Helper()
	return compileNodeFixtureWithTLS(t, true)
}

func compileNodeFixtureWithTLS(t *testing.T, allowInsecure bool) (xraymodel.NodeIR, []compiler.ClientStatIdentity) {
	t.Helper()
	const (
		vlessInboundID = "compile-vless"
		hy2InboundID   = "compile-hy2"
		directOutbound = "compile-direct"
	)
	draft := ir.NodeDraft{
		NodeID:        "compile-node",
		SchemaVersion: ir.SchemaVersionV1,
		Inbounds: []ir.InboundConfig{
			{
				ID:                vlessInboundID,
				Tag:               "compile-vless",
				Protocol:          ir.ProtocolVLESS,
				Listen:            "127.0.0.1",
				Port:              11001,
				ClientRefs:        []ir.ClientRef{{ClientID: compileNodeClientID, Email: "display-vless"}},
				DefaultOutboundID: directOutbound,
				ProtocolConfig:    json.RawMessage(`{"decryption":"none"}`),
			},
			{
				ID:                hy2InboundID,
				Tag:               "compile-hy2",
				Protocol:          ir.ProtocolHysteria2,
				Listen:            "127.0.0.1",
				Port:              11002,
				ClientRefs:        []ir.ClientRef{{ClientID: compileNodeClientID, Email: "display-hy2"}},
				DefaultOutboundID: directOutbound,
				ProtocolConfig:    json.RawMessage(`{"version":2}`),
			},
		},
		Outbounds: []ir.OutboundConfig{{
			ID:       directOutbound,
			Tag:      directOutbound,
			Protocol: ir.ProtocolFreedom,
		}},
	}

	vlessCarrier := inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: draft.Inbounds[0],
			Clients: []ir.GlobalClient{{
				ID:       compileNodeClientID,
				Name:     "vless client",
				Identity: json.RawMessage(`{"uuid":"` + compileNodeUUID + `"}`),
			}},
		},
		Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		Security:  security.SecurityConfig{Kind: security.KindNone},
	}
	hy2Carrier := inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: draft.Inbounds[1],
			Clients: []ir.GlobalClient{{
				ID:       compileNodeClientID,
				Name:     "hysteria client",
				Identity: json.RawMessage(`{"hy2_auth":"` + compileNodeHY2Auth + `"}`),
			}},
		},
		Transport: transport.Config{
			Kind:     transport.KindHysteria,
			Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60},
		},
		Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
	}
	if allowInsecure {
		hy2Carrier.Security.TLS.AllowInsecure = true
	}
	directCarrier := outbound.ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: draft.Outbounds[0],
		},
		Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"},
	}
	node, err := xraymodel.BuildNodeIR(xraymodel.NodeBuildInput{
		Draft:     draft,
		Inbounds:  []inbound.ResolvedInbound{vlessCarrier, hy2Carrier},
		Outbounds: []outbound.ResolvedOutbound{directCarrier},
	})
	if err != nil {
		t.Fatalf("BuildNodeIR() error = %v", err)
	}
	if !node.Validation.Valid {
		t.Fatalf("BuildNodeIR() validation = %#v", node.Validation)
	}
	return node, []compiler.ClientStatIdentity{{
		ClientID:             compileNodeClientID,
		XrayUserStatIdentity: compileNodeEmail,
	}}
}

func mustMarshalCompileNodeJSON(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	return raw
}

func cloneCompileNodeJSON(t *testing.T, value any) any {
	t.Helper()
	raw := mustMarshalCompileNodeJSON(t, value)
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var clone any
	if err := decoder.Decode(&clone); err != nil {
		t.Fatalf("decode cloned JSON error = %v", err)
	}
	return clone
}
