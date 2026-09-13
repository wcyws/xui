package compiler_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func TestBuildCompileTraceUsesFinalObjectPositionsAndResolvedIdentities(t *testing.T) {
	const vlessUUID = "11111111-1111-4111-8111-111111111111"
	const sharedUUID = "22222222-2222-4222-8222-222222222222"

	node := ir.NodeIR{
		NodeID: "node-1",
		Inbounds: []ir.ResolvedInbound{
			{
				InboundConfig: ir.InboundConfig{ID: "in-vless", Tag: "vless-tag", Protocol: ir.ProtocolVLESS},
				Clients: []ir.GlobalClient{
					{ID: "client-vless", Name: "display-vless", Identity: json.RawMessage(`{"uuid":"` + vlessUUID + `"}`)},
					{ID: "client-shared", Name: "display-shared", Identity: json.RawMessage(`{"uuid":"` + sharedUUID + `"}`)},
				},
			},
			{
				InboundConfig: ir.InboundConfig{ID: "in-hy2", Tag: "hy2-tag", Protocol: ir.ProtocolHysteria2},
				Clients: []ir.GlobalClient{
					{ID: "client-shared", Name: "display-shared", Identity: json.RawMessage(`{"hy2_auth":"shared-auth"}`)},
				},
			},
		},
		Outbounds: []ir.ResolvedOutbound{
			{OutboundConfig: ir.OutboundConfig{ID: "out-direct", Tag: "direct-tag", Protocol: ir.ProtocolFreedom}},
			{OutboundConfig: ir.OutboundConfig{ID: "out-hy2", Tag: "hy2-out", Protocol: ir.ProtocolHysteria2}},
		},
	}

	config := map[string]any{
		"inbounds": []any{
			map[string]any{"tag": "xui-api", "protocol": "dokodemo-door", "settings": map[string]any{}},
			map[string]any{"tag": "hy2-tag", "protocol": "hysteria", "settings": map[string]any{
				"users":   []any{map[string]any{"auth": "wrong-users-auth"}},
				"clients": []any{map[string]any{"email": "display-shared", "auth": "shared-auth"}},
			}},
			map[string]any{"tag": "vless-tag", "protocol": "vless", "settings": map[string]any{
				"users": []any{map[string]any{"id": "wrong-users-id"}},
				"clients": []any{
					map[string]any{"email": "not-the-stable-id", "id": sharedUUID},
					map[string]any{"email": "another-label", "id": vlessUUID},
				},
			}},
		},
		"outbounds": []any{
			map[string]any{"tag": "extra", "protocol": "freedom"},
			map[string]any{"tag": "hy2-out", "protocol": "hysteria", "settings": map[string]any{}},
			map[string]any{"tag": "direct-tag", "protocol": "freedom", "settings": map[string]any{}},
		},
	}

	got, err := compiler.BuildCompileTrace(node, config)
	if err != nil {
		t.Fatalf("BuildCompileTrace() error = %v", err)
	}
	want := compiler.TraceMap{
		"node": {
			"node-1": {""},
		},
		"inbound": {
			"in-vless": {"/inbounds/2"},
			"in-hy2":   {"/inbounds/1"},
		},
		"outbound": {
			"out-direct": {"/outbounds/2"},
			"out-hy2":    {"/outbounds/1"},
		},
		"client": {
			"client-vless": {"/inbounds/2/settings/clients/1"},
			"client-shared": {
				"/inbounds/2/settings/clients/0",
				"/inbounds/1/settings/clients/0",
			},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("trace = %#v, want %#v", got, want)
	}
}

func TestBuildCompileTraceUsesUsersWhenClientsIsNull(t *testing.T) {
	const uuid = "11111111-1111-4111-8111-111111111111"
	node := ir.NodeIR{Inbounds: []ir.ResolvedInbound{{
		InboundConfig: ir.InboundConfig{ID: "in-vless", Tag: "vless-tag", Protocol: ir.ProtocolVLESS},
		Clients:       []ir.GlobalClient{{ID: "client-1", Identity: json.RawMessage(`{"uuid":"` + uuid + `"}`)}},
	}}}
	config := map[string]any{
		"inbounds": []any{map[string]any{
			"tag": "vless-tag", "protocol": "vless",
			"settings": map[string]any{
				"clients": nil,
				"users":   []any{map[string]any{"id": strings.ToUpper(uuid)}},
			},
		}},
	}

	got, err := compiler.BuildCompileTrace(node, config)
	if err != nil {
		t.Fatalf("BuildCompileTrace() error = %v", err)
	}
	if got["client"]["client-1"][0] != "/inbounds/0/settings/users/0" {
		t.Fatalf("client trace = %#v, want users path", got["client"])
	}
}

func TestBuildCompileTraceRejectsMissingAndAmbiguousObjects(t *testing.T) {
	const uuid = "11111111-1111-4111-8111-111111111111"
	baseNode := ir.NodeIR{Inbounds: []ir.ResolvedInbound{{
		InboundConfig: ir.InboundConfig{ID: "in-vless", Tag: "vless-tag", Protocol: ir.ProtocolVLESS},
		Clients:       []ir.GlobalClient{{ID: "client-1", Identity: json.RawMessage(`{"uuid":"` + uuid + `"}`)}},
	}}}

	tests := []struct {
		name   string
		config map[string]any
		path   string
	}{
		{
			name:   "missing inbound",
			config: map[string]any{"inbounds": []any{}},
			path:   "/inbounds",
		},
		{
			name: "ambiguous client",
			config: map[string]any{"inbounds": []any{map[string]any{
				"tag": "vless-tag", "protocol": "vless",
				"settings": map[string]any{"clients": []any{
					map[string]any{"id": uuid},
					map[string]any{"id": strings.ToUpper(uuid)},
				}},
			}}},
			path: "/inbounds/0/settings/clients/1",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := compiler.BuildCompileTrace(baseNode, test.config)
			if err == nil {
				t.Fatal("BuildCompileTrace() error = nil, want error")
			}
			if got != nil {
				t.Fatalf("BuildCompileTrace() trace = %#v, want nil", got)
			}
			if !errors.Is(err, compiler.ErrBuildCompileTrace) {
				t.Fatalf("errors.Is(err, ErrBuildCompileTrace) = false: %v", err)
			}
			var domainErr *derr.DomainError
			if !errors.As(err, &domainErr) {
				t.Fatalf("errors.As(err, *DomainError) = false: %v", err)
			}
			context := make(map[string]string, len(domainErr.Context))
			for _, value := range domainErr.Context {
				context[value.Key] = value.Value
			}
			for _, key := range []string{"object_type", "object_id", "path"} {
				if context[key] == "" && key != "object_id" {
					t.Fatalf("error context missing %q: %#v", key, domainErr.Context)
				}
			}
			if context["path"] != test.path {
				t.Fatalf("error path = %q, want %q", context["path"], test.path)
			}
			if strings.Contains(err.Error(), uuid) {
				t.Fatalf("error leaked credential: %v", err)
			}
		})
	}
}

func TestBuildCompileTraceThroughCompilerAndApplyRawPatch(t *testing.T) {
	config := applyRawPatchTestConfig(t)
	final, err := compiler.ApplyRawPatch(config, map[string]any{"log": map[string]any{"loglevel": "debug"}})
	if err != nil {
		t.Fatalf("ApplyRawPatch() error = %v", err)
	}

	node := ir.NodeIR{
		NodeID: "trace-node",
		Inbounds: []ir.ResolvedInbound{{
			InboundConfig: ir.InboundConfig{
				ID:       "apply-raw-patch-inbound",
				Tag:      "apply-raw-patch-vless",
				Protocol: ir.ProtocolVLESS,
			},
			Clients: []ir.GlobalClient{{
				ID:       "apply-raw-patch-client",
				Identity: json.RawMessage(`{"uuid":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"}`),
			}},
		}},
		Outbounds: []ir.ResolvedOutbound{{OutboundConfig: ir.OutboundConfig{
			ID: "apply-raw-patch-outbound", Tag: "apply-raw-patch-direct", Protocol: ir.ProtocolFreedom,
		}}},
	}
	nodeBefore, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("json.Marshal(node) error = %v", err)
	}
	finalBefore, err := json.Marshal(final)
	if err != nil {
		t.Fatalf("json.Marshal(final) error = %v", err)
	}

	got, err := compiler.BuildCompileTrace(node, final)
	if err != nil {
		t.Fatalf("BuildCompileTrace() error = %v", err)
	}
	if !reflect.DeepEqual(got["inbound"]["apply-raw-patch-inbound"], []string{"/inbounds/1"}) {
		t.Fatalf("inbound trace = %#v, want API-shifted path", got["inbound"])
	}
	if !reflect.DeepEqual(got["client"]["apply-raw-patch-client"], []string{"/inbounds/1/settings/clients/0"}) {
		t.Fatalf("client trace = %#v, want final clients path", got["client"])
	}
	if !reflect.DeepEqual(got["outbound"]["apply-raw-patch-outbound"], []string{"/outbounds/0"}) {
		t.Fatalf("outbound trace = %#v, want final outbound path", got["outbound"])
	}
	nodeAfter, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("json.Marshal(node after) error = %v", err)
	}
	finalAfter, err := json.Marshal(final)
	if err != nil {
		t.Fatalf("json.Marshal(final after) error = %v", err)
	}
	if !reflect.DeepEqual(nodeBefore, nodeAfter) || !reflect.DeepEqual(finalBefore, finalAfter) {
		t.Fatal("BuildCompileTrace() mutated an input")
	}
}
