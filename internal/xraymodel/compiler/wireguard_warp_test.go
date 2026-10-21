package compiler_test

import (
	"encoding/json"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

func TestWireGuardRuntimeFieldsThroughBuilderAndRenderer(t *testing.T) {
	for _, set := range []bool{false, true} {
		config := outbound.WireGuardConfig{PrivateKey: "key", Addresses: []string{"172.16.0.8/32"}, Peers: []outbound.WireGuardPeerConfig{{PublicKey: "peer", Endpoint: "example.test:2408"}}, Interface: "keep-interface", Workers: 7}
		if set {
			config.NoKernelTun = true
			config.DomainStrategy = "ForceIPv4v6"
		}
		raw, err := json.Marshal(config)
		if err != nil {
			t.Fatal(err)
		}
		var restored outbound.WireGuardConfig
		if err := json.Unmarshal(raw, &restored); err != nil {
			t.Fatal(err)
		}
		built, err := outbound.BuildWireGuardOutboundIR(outbound.ResolvedOutbound{ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: ir.OutboundConfig{ID: "wg", Tag: "wg", Protocol: ir.ProtocolWireGuard}}, WireGuard: restored})
		if err != nil {
			t.Fatal(err)
		}
		compiled, err := compiler.CompileOutbounds([]outbound.OutboundIR{built})
		if err != nil {
			t.Fatal(err)
		}
		wire, err := json.Marshal(compiled)
		if err != nil {
			t.Fatal(err)
		}
		var rows []map[string]any
		if err := json.Unmarshal(wire, &rows); err != nil {
			t.Fatal(err)
		}
		settings := rows[0]["settings"].(map[string]any)
		_, kernel := settings["noKernelTun"]
		_, strategy := settings["domainStrategy"]
		if kernel != set || strategy != set {
			t.Fatal("zero values must remain omitted")
		}
		if set && (settings["noKernelTun"] != true || settings["domainStrategy"] != "ForceIPv4v6") {
			t.Fatal("runtime values lost")
		}
		if _, ok := settings["interface"]; ok {
			t.Fatal("neutral interface leaked to runtime")
		}
		if _, ok := settings["workers"]; ok {
			t.Fatal("neutral workers leaked to runtime")
		}
		if built.WireGuard.Interface != "keep-interface" || built.WireGuard.Workers != 7 {
			t.Fatal("neutral hints changed")
		}
	}
}
