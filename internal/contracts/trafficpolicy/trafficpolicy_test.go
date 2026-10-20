package trafficpolicy

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestTrafficPolicyDocumentStrictJSONContract(t *testing.T) {
	valid := `{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"client-a","xray_user_stat_identity":"xui-client:client-a"}],"inbound_identities":[{"object_id":"inbound-a","xray_tag":"inbound-tag-a"}],"outbound_identities":[{"object_id":"outbound-a","xray_tag":"outbound-tag-a"}]}`
	tests := []struct {
		name string
		data string
		want TrafficPolicyDocument
		fail bool
	}{
		{
			name: "empty collections",
			data: `{"node_usage_mode":"max_in_out","client_identities":[],"inbound_identities":[],"outbound_identities":[]}`,
			want: TrafficPolicyDocument{
				NodeUsageMode:      NodeUsageModeMaxInOut,
				ClientIdentities:   []ClientTrafficIdentity{},
				InboundIdentities:  []TaggedTrafficIdentity{},
				OutboundIdentities: []TaggedTrafficIdentity{},
			},
		},
		{
			name: "all collections",
			data: valid,
			want: TrafficPolicyDocument{
				NodeUsageMode: NodeUsageModeSumInOut,
				ClientIdentities: []ClientTrafficIdentity{{
					ClientID: "client-a", XrayUserStatIdentity: "xui-client:client-a",
				}},
				InboundIdentities: []TaggedTrafficIdentity{{
					ObjectID: "inbound-a", XrayTag: "inbound-tag-a",
				}},
				OutboundIdentities: []TaggedTrafficIdentity{{
					ObjectID: "outbound-a", XrayTag: "outbound-tag-a",
				}},
			},
		},
		{
			name: "outbound mode",
			data: `{"node_usage_mode":"outbound_only","client_identities":[],"inbound_identities":[],"outbound_identities":[]}`,
			want: TrafficPolicyDocument{
				NodeUsageMode:      NodeUsageModeOutboundOnly,
				ClientIdentities:   []ClientTrafficIdentity{},
				InboundIdentities:  []TaggedTrafficIdentity{},
				OutboundIdentities: []TaggedTrafficIdentity{},
			},
		},
		{name: "missing mode", data: `{"client_identities":[],"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "missing clients", data: `{"node_usage_mode":"sum_in_out","inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "missing inbounds", data: `{"node_usage_mode":"sum_in_out","client_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "missing outbounds", data: `{"node_usage_mode":"sum_in_out","client_identities":[],"inbound_identities":[]}`, fail: true},
		{name: "unknown mode", data: `{"node_usage_mode":"inbound_only","client_identities":[],"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "unknown field", data: `{"node_usage_mode":"sum_in_out","client_identities":[],"inbound_identities":[],"outbound_identities":[],"extra":true}`, fail: true},
		{name: "wrong field case", data: `{"Node_Usage_Mode":"sum_in_out","client_identities":[],"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "duplicate field", data: `{"node_usage_mode":"sum_in_out","node_usage_mode":"max_in_out","client_identities":[],"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "trailing value", data: valid + `{}`, fail: true},
		{name: "null collection", data: `{"node_usage_mode":"sum_in_out","client_identities":null,"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "client missing field", data: `{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"client-a"}],"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "client empty field", data: `{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"","xray_user_stat_identity":"identity-a"}],"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "client unknown field", data: `{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"client-a","xray_user_stat_identity":"identity-a","name":"display"}],"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "client duplicate nested field", data: `{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"client-a","client_id":"client-b","xray_user_stat_identity":"identity-a"}],"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "duplicate client ID", data: `{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"client-a","xray_user_stat_identity":"identity-a"},{"client_id":"client-a","xray_user_stat_identity":"identity-b"}],"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "duplicate client identity", data: `{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"client-a","xray_user_stat_identity":"identity-a"},{"client_id":"client-b","xray_user_stat_identity":"identity-a"}],"inbound_identities":[],"outbound_identities":[]}`, fail: true},
		{name: "duplicate inbound ID", data: `{"node_usage_mode":"sum_in_out","client_identities":[],"inbound_identities":[{"object_id":"inbound-a","xray_tag":"tag-a"},{"object_id":"inbound-a","xray_tag":"tag-b"}],"outbound_identities":[]}`, fail: true},
		{name: "duplicate inbound tag", data: `{"node_usage_mode":"sum_in_out","client_identities":[],"inbound_identities":[{"object_id":"inbound-a","xray_tag":"tag-a"},{"object_id":"inbound-b","xray_tag":"tag-a"}],"outbound_identities":[]}`, fail: true},
		{name: "duplicate outbound ID", data: `{"node_usage_mode":"sum_in_out","client_identities":[],"inbound_identities":[],"outbound_identities":[{"object_id":"outbound-a","xray_tag":"tag-a"},{"object_id":"outbound-a","xray_tag":"tag-b"}]}`, fail: true},
		{name: "duplicate outbound tag", data: `{"node_usage_mode":"sum_in_out","client_identities":[],"inbound_identities":[],"outbound_identities":[{"object_id":"outbound-a","xray_tag":"tag-a"},{"object_id":"outbound-b","xray_tag":"tag-a"}]}`, fail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got TrafficPolicyDocument
			err := json.Unmarshal([]byte(tt.data), &got)
			if tt.fail {
				if err == nil {
					t.Fatalf("json.Unmarshal(%s) error = nil, want failure", tt.data)
				}
				return
			}
			if err != nil {
				t.Fatalf("json.Unmarshal(%s) error = %v", tt.data, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("decoded policy = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestTrafficPolicyDocumentMarshalUsesRequiredWireFields(t *testing.T) {
	data, err := json.Marshal(TrafficPolicyDocument{NodeUsageMode: NodeUsageModeSumInOut})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	want := `{"node_usage_mode":"sum_in_out","client_identities":[],"inbound_identities":[],"outbound_identities":[]}`
	if got := string(data); got != want {
		t.Fatalf("json.Marshal() = %s, want %s", got, want)
	}
}

func TestTrafficPolicyDocumentValidateRejectsWhitespaceIdentityFields(t *testing.T) {
	policy := TrafficPolicyDocument{
		NodeUsageMode: NodeUsageModeSumInOut,
		ClientIdentities: []ClientTrafficIdentity{{
			ClientID: " ", XrayUserStatIdentity: "identity-a",
		}},
	}
	if err := policy.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want empty canonical ID failure")
	}
}

func TestNodeUsageModeValid(t *testing.T) {
	for _, mode := range []NodeUsageMode{
		NodeUsageModeMaxInOut,
		NodeUsageModeSumInOut,
		NodeUsageModeOutboundOnly,
	} {
		if !mode.Valid() {
			t.Errorf("NodeUsageMode(%q).Valid() = false, want true", mode)
		}
	}
	if NodeUsageMode("invalid").Valid() {
		t.Fatal(`NodeUsageMode("invalid").Valid() = true, want false`)
	}
}

func TestMatchedPolicySevenFieldWireAndStrictFailures(t *testing.T) {
	expiry := time.Date(2026, 9, 27, 10, 11, 0, 123456789, time.UTC)
	quota := int64(0)
	want := TrafficPolicyDocument{
		NodeUsageMode:       NodeUsageModeSumInOut,
		ClientIdentities:    []ClientTrafficIdentity{{"client-a", "core-a"}, {"client-b", "core-b"}},
		InboundIdentities:   []TaggedTrafficIdentity{{"in-a", "tag-a"}, {"in-b", "tag-b"}},
		OutboundIdentities:  []TaggedTrafficIdentity{},
		NodeQuotaBytes:      &quota,
		ClientEligibilities: []ClientEligibility{{"client-a", true, "", &expiry}, {"client-b", false, "quota_exhausted", nil}},
		InboundMemberships:  []InboundMembership{{InboundID: "in-a", Protocol: "vless", ClientIDs: []string{"client-a", "client-b"}}, {InboundID: "in-b", Protocol: "hysteria", ClientIDs: []string{"client-a"}}},
	}
	if err := want.ValidateFull(); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || len(fields) != 7 || string(fields["node_quota_bytes"]) != "0" || !strings.Contains(string(fields["client_eligibilities"]), "123456789Z") {
		t.Fatalf("matched wire = %s, %v", data, err)
	}
	var decoded TrafficPolicyDocument
	if err := json.Unmarshal(data, &decoded); err != nil || !reflect.DeepEqual(decoded, want) {
		t.Fatalf("round trip = %#v, %v", decoded, err)
	}
	old := TrafficPolicyDocument{NodeUsageMode: NodeUsageModeSumInOut}
	if err := old.Validate(); err != nil || old.ValidateFull() == nil {
		t.Fatalf("four-field typed validation = %v, full validation = %v", err, old.ValidateFull())
	}

	base := string(data)
	cases := map[string]string{
		"missing quota":       strings.Replace(base, `,"node_quota_bytes":0`, "", 1),
		"null quota":          strings.Replace(base, `"node_quota_bytes":0`, `"node_quota_bytes":null`, 1),
		"fraction quota":      strings.Replace(base, `"node_quota_bytes":0`, `"node_quota_bytes":1.5`, 1),
		"negative quota":      strings.Replace(base, `"node_quota_bytes":0`, `"node_quota_bytes":-1`, 1),
		"null eligibilities":  strings.Replace(base, string(fields["client_eligibilities"]), "null", 1),
		"missing memberships": strings.Replace(base, `,"inbound_memberships":`+string(fields["inbound_memberships"]), "", 1),
		"null boolean":        strings.Replace(base, `"eligible":true`, `"eligible":null`, 1),
		"invalid reason":      strings.Replace(base, `"reason":"quota_exhausted"`, `"reason":"unknown"`, 1),
		"mismatched client":   strings.Replace(base, `"client_id":"client-b","eligible"`, `"client_id":"client-a","eligible"`, 1),
		"unknown protocol":    strings.Replace(base, `"protocol":"vless"`, `"protocol":"unknown"`, 1),
		"duplicate member":    strings.Replace(base, `"client_ids":["client-a","client-b"]`, `"client_ids":["client-a","client-a"]`, 1),
		"unknown member":      strings.Replace(base, `"client_ids":["client-a","client-b"]`, `"client_ids":["client-a","missing"]`, 1),
		"null members":        strings.Replace(base, `"client_ids":["client-a","client-b"]`, `"client_ids":null`, 1),
		"duplicate root":      strings.Replace(base, `"node_quota_bytes":0`, `"node_quota_bytes":0,"node_quota_bytes":1`, 1),
		"trailing value":      base + `{}`,
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			got := want
			if err := json.Unmarshal([]byte(input), &got); err == nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("decode = %#v, %v; want unchanged on error", got, err)
			}
		})
	}
}
