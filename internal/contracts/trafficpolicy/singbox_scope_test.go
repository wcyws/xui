package trafficpolicy_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

func TestSingBoxMatchedScopeKeepsNativeProtocolAndLegacyWire(t *testing.T) {
	const four = `{"node_usage_mode":"sum_in_out","client_identities":[],"inbound_identities":[],"outbound_identities":[]}`
	const seven = `{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"one","xray_user_stat_identity":"stable-one"}],"inbound_identities":[{"object_id":"in","xray_tag":"native-in"}],"outbound_identities":[],"node_quota_bytes":0,"client_eligibilities":[{"client_id":"one","eligible":true,"reason":"","expires_at":null}],"inbound_memberships":[{"inbound_id":"in","protocol":"hysteria","client_ids":["one"]}]}`
	const nine = `{"node_usage_mode":"sum_in_out","client_identities":[],"inbound_identities":[{"object_id":"landing","xray_tag":"relay-in"}],"outbound_identities":[],"node_quota_bytes":0,"client_eligibilities":[],"inbound_memberships":[{"service_ids":["service"],"inbound_id":"landing","protocol":"vless","client_ids":[]}],"service_identities":[{"service_id":"service","link_id":"link","version":1,"xray_user_stat_identity":"relay-stat"}],"relay_outbounds":[]}`
	for _, tc := range []struct {
		name, literal string
		full          bool
	}{{"four", four, false}, {"seven Xray hysteria", seven, true}, {"nine Relay VLESS", nine, true}} {
		t.Run(tc.name, func(t *testing.T) {
			var p trafficpolicy.TrafficPolicyDocument
			if err := json.Unmarshal([]byte(tc.literal), &p); err != nil {
				t.Fatal(err)
			}
			if err := p.Validate(); err != nil || (p.ValidateFull() == nil) != tc.full {
				t.Fatal("legacy typed validation changed")
			}
			wire, err := json.Marshal(p)
			if err != nil || string(wire) != tc.literal {
				t.Fatal("legacy strict original field layout changed", err)
			}
			for _, invalid := range []string{
				strings.Replace(tc.literal, "\"node_usage_mode\":\"sum_in_out\"", "\"node_usage_mode\":\"sum_in_out\",\"core_type\":\"sing-box\"", 1),
				strings.Replace(tc.literal, "\"node_usage_mode\":\"sum_in_out\"", "\"node_usage_mode\":\"sum_in_out\",\"node_usage_mode\":\"sum_in_out\"", 1),
				strings.Replace(tc.literal, "\"outbound_identities\":[]", "\"outbound_identities\":null", 1),
				tc.literal + "{}",
			} {
				got := p
				if err := json.Unmarshal([]byte(invalid), &got); err == nil || !reflect.DeepEqual(p, got) {
					t.Fatal("legacy invalid wire accepted or modified destination")
				}
			}
		})
	}

	native := strings.Replace(seven, `"protocol":"hysteria"`, `"protocol":"hysteria2"`, 1)
	var xray trafficpolicy.TrafficPolicyDocument
	if err := json.Unmarshal([]byte(seven), &xray); err != nil {
		t.Fatal(err)
	}
	xray.InboundMemberships[0].Protocol = "hysteria2"
	if xray.Validate() == nil || xray.ValidateFull() == nil {
		t.Fatal("generic typed validation must not gain a protocol alias")
	}
	if _, err := json.Marshal(xray); err == nil {
		t.Fatal("generic typed encoding accepted native HY2")
	}
	if err := json.Unmarshal([]byte(native), &xray); err == nil {
		t.Fatal("generic decoder accepted native HY2")
	}
	// An explicit producer scope keeps the real native string, not an alias.
	scoped := xray.WithSingBoxMatchedScope()
	if err := scoped.ValidateFull(); err != nil {
		t.Fatal(err)
	}
	scopedWire, err := json.Marshal(scoped)
	if err != nil || string(scopedWire) != native {
		t.Fatal("scoped producer did not emit the exact original seven fields", err)
	}
	received, err := trafficpolicy.DecodeSingBoxMatchedPolicy(scopedWire)
	if err != nil || !reflect.DeepEqual(received, scoped) || received.ValidateFull() != nil || received.InboundMemberships[0].Protocol != "hysteria2" {
		t.Fatal("scoped strict decoder or typed revalidation lost native protocol", err)
	}
	// Reusing a scoped value with ordinary JSON must not silently authorize
	// another native document, even though error leaves the old value intact.
	same := received
	if err := json.Unmarshal(scopedWire, &same); err == nil || !reflect.DeepEqual(received, same) {
		t.Fatal("ordinary JSON decoding reused a prior scope")
	}
	for _, invalid := range []string{
		strings.Replace(native, `"protocol":"hysteria2"`, `"protocol":"hy2"`, 1),
		strings.Replace(native, `"client_ids":["one"]`, `"client_ids":["one","one"]`, 1),
		strings.Replace(native, `"client_ids":["one"]`, `"client_ids":null`, 1),
		strings.Replace(native, `"node_quota_bytes":0`, `"node_quota_bytes":null`, 1),
		strings.Replace(native, `"node_quota_bytes":0`, `"node_quota_bytes":0,"node_quota_bytes":1`, 1),
		strings.Replace(native, `"node_quota_bytes":0`, `"node_quota_bytes":0,"core_type":"sing-box"`, 1),
		native + "{}",
	} {
		if _, err := trafficpolicy.DecodeSingBoxMatchedPolicy([]byte(invalid)); err == nil {
			t.Fatal("new scope bypassed strict original fields")
		}
	}
	// The legacy nine-field path still rejects native HY2 rather than
	// treating it as an Xray/Relay protocol.
	if err := json.Unmarshal([]byte(strings.Replace(nine, `"protocol":"vless"`, `"protocol":"hysteria2"`, 1)), &xray); err == nil {
		t.Fatal("legacy Relay path accepted native HY2")
	}
}
