package compiler_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func TestBuildCompileTraceUsesFinalObjectPositionsAndResolvedIdentities(t *testing.T) {
	const vlessUUID = "abcdefab-cdef-4abc-8def-abcdefabcdef"
	const sharedUUID = "fedcba98-7654-4fed-8cba-fedcba987654"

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
	for _, objects := range got {
		for _, paths := range objects {
			for _, path := range paths {
				resolved := resolveJSONPointer(t, config, path)
				if path == "" {
					if !reflect.DeepEqual(resolved, config) {
						t.Fatal("root pointer did not resolve to final config")
					}
					continue
				}
				if resolved == nil {
					t.Fatalf("pointer %q did not resolve", path)
				}
			}
		}
	}
	assertTraceFields(t, config, got["inbound"]["in-vless"][0], map[string]any{"tag": "vless-tag", "protocol": "vless"})
	assertTraceFields(t, config, got["inbound"]["in-hy2"][0], map[string]any{"tag": "hy2-tag", "protocol": "hysteria"})
	assertTraceFields(t, config, got["outbound"]["out-direct"][0], map[string]any{"tag": "direct-tag", "protocol": "freedom"})
	assertTraceFields(t, config, got["outbound"]["out-hy2"][0], map[string]any{"tag": "hy2-out", "protocol": "hysteria"})
	assertTraceFields(t, config, got["client"]["client-vless"][0], map[string]any{"id": vlessUUID})
	assertTraceFields(t, config, got["client"]["client-shared"][0], map[string]any{"id": sharedUUID})
	assertTraceFields(t, config, got["client"]["client-shared"][1], map[string]any{"auth": "shared-auth"})
}

func TestBuildCompileTraceUsesUsersWhenClientsIsNull(t *testing.T) {
	const uuid = "abcdefab-cdef-4abc-8def-abcdefabcdef"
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
	const uuid = "abcdefab-cdef-4abc-8def-abcdefabcdef"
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
		{
			name: "ambiguous tag before protocol check",
			config: map[string]any{"inbounds": []any{
				map[string]any{
					"tag": "vless-tag", "protocol": "vless",
					"settings": map[string]any{"clients": []any{}},
				},
				map[string]any{
					"tag": "vless-tag", "protocol": "hysteria",
					"settings": map[string]any{"clients": []any{}},
				},
			}},
			path: "/inbounds/1",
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

func assertTraceFields(t *testing.T, root any, pointer string, want map[string]any) {
	t.Helper()
	object, ok := resolveJSONPointer(t, root, pointer).(map[string]any)
	if !ok {
		t.Fatalf("pointer %q resolved to %T, want object", pointer, resolveJSONPointer(t, root, pointer))
	}
	for key, value := range want {
		if object[key] != value {
			t.Fatalf("pointer %q field %q = %#v, want %#v", pointer, key, object[key], value)
		}
	}
}

func resolveJSONPointer(t *testing.T, root any, pointer string) any {
	t.Helper()
	if pointer == "" {
		return root
	}
	if !strings.HasPrefix(pointer, "/") {
		t.Fatalf("invalid RFC6901 pointer %q", pointer)
	}
	value := root
	for _, token := range strings.Split(pointer[1:], "/") {
		token = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
		switch object := value.(type) {
		case map[string]any:
			var ok bool
			value, ok = object[token]
			if !ok {
				t.Fatalf("pointer %q missing object key %q", pointer, token)
			}
		case []any:
			index, err := strconv.Atoi(token)
			if err != nil || index < 0 || index >= len(object) {
				t.Fatalf("pointer %q has invalid array index %q", pointer, token)
			}
			value = object[index]
		default:
			t.Fatalf("pointer %q stopped at %T", pointer, value)
		}
	}
	return value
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
	assertTraceFields(t, final, got["inbound"]["apply-raw-patch-inbound"][0], map[string]any{
		"tag": "apply-raw-patch-vless", "protocol": "vless",
	})
	assertTraceFields(t, final, got["client"]["apply-raw-patch-client"][0], map[string]any{
		"id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
	})
	assertTraceFields(t, final, got["outbound"]["apply-raw-patch-outbound"][0], map[string]any{
		"tag": "apply-raw-patch-direct", "protocol": "freedom",
	})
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
