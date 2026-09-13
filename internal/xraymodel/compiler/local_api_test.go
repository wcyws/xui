package compiler_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

func TestCompileLocalAPIProducesRoutedFragments(t *testing.T) {
	tests := []struct {
		name    string
		address string
		listen  string
		port    int
	}{
		{name: "ipv4", address: "127.0.0.2:1", listen: "127.0.0.2", port: 1},
		{name: "ipv6", address: "[::1]:65535", listen: "::1", port: 65535},
		{name: "localhost case insensitive", address: "LOCALHOST:10085", listen: "localhost", port: 10085},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := compiler.CompileLocalAPI(test.address)
			if err != nil {
				t.Fatalf("CompileLocalAPI() error = %v", err)
			}

			want := compiler.CompiledLocalAPI{
				API: map[string]any{
					"tag":      "xui-api",
					"services": []string{"StatsService", "HandlerService"},
				},
				Inbound: map[string]any{
					"tag":      "xui-api",
					"listen":   test.listen,
					"port":     test.port,
					"protocol": "dokodemo-door",
					"settings": map[string]any{
						"address": test.listen,
						"network": "tcp",
					},
				},
				Rule: map[string]any{
					"type":        "field",
					"inboundTag":  []string{"xui-api"},
					"outboundTag": "xui-api",
				},
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("CompileLocalAPI() = %#v, want %#v", got, want)
			}
		})
	}
}

func TestCompileLocalAPIRejectsInvalidAddressWithZeroResult(t *testing.T) {
	tests := []struct {
		name    string
		address string
	}{
		{name: "empty", address: ""},
		{name: "leading whitespace", address: " 127.0.0.1:10085"},
		{name: "trailing whitespace", address: "127.0.0.1:10085 "},
		{name: "missing port", address: "127.0.0.1"},
		{name: "missing host", address: ":10085"},
		{name: "non numeric port", address: "127.0.0.1:port"},
		{name: "zero port", address: "127.0.0.1:0"},
		{name: "port too large", address: "127.0.0.1:65536"},
		{name: "negative port", address: "127.0.0.1:-1"},
		{name: "port whitespace", address: "127.0.0.1: 1"},
		{name: "non loopback IP", address: "192.0.2.1:10085"},
		{name: "wildcard IPv4", address: "0.0.0.0:10085"},
		{name: "wildcard IPv6", address: "[::]:10085"},
		{name: "domain", address: "api.example.test:10085"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := compiler.CompileLocalAPI(test.address)
			if err == nil {
				t.Fatal("CompileLocalAPI() error = nil, want descriptive error")
			}
			if !strings.Contains(err.Error(), "local API") {
				t.Fatalf("CompileLocalAPI() error = %q, want local API context", err)
			}
			if !reflect.DeepEqual(got, compiler.CompiledLocalAPI{}) {
				t.Fatalf("CompileLocalAPI() result = %#v, want zero result", got)
			}
		})
	}
}
