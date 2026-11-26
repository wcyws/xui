package deploy

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
)

// These are direct pure candidate contract cases; the same-revision producer
// and live Node CLI/Agent/check proof exercise the complete public path.
func TestSingBoxOrdinaryEffectiveCandidate(t *testing.T) {
	const api = "127.0.0.1:43177"
	const rootSuffix = `,"outbounds":[{"type":"direct","tag":"out"}],"route":{"final":"out"},"experimental":{"clash_api":{"external_controller":"127.0.0.1:43177"}}}`
	const hy2 = `{"inbounds":[{"type":"hysteria2","tag":"in","listen":"127.0.0.1","listen_port":43178,"udp_timeout":"60s","tls":{"enabled":true,"certificate_path":"/srv/synthetic/leaf.crt","key_path":"/srv/synthetic/leaf.key"},"users":[{"name":"stable-one","password":"Case-Sensitive"},{"name":"stable-two","password":"case-sensitive"}]}]` + rootSuffix
	const vless = `{"inbounds":[{"type":"vless","tag":"in","listen":"127.0.0.1","listen_port":43178,"users":[{"name":"stable-one","uuid":"AA111111-1111-4111-8111-111111111111","flow":""},{"name":"stable-two","uuid":"BB222222-2222-4222-8222-222222222222"}]}]` + rootSuffix
	const vlessDenied = `,{"name":"stable-two","uuid":"BB222222-2222-4222-8222-222222222222"}`
	const tls = `"tls":{"enabled":true,"certificate_path":"/srv/synthetic/leaf.crt","key_path":"/srv/synthetic/leaf.key"},`
	const ws = `"transport":{"type":"ws","path":"/ordinary/ws"},`
	const grpc = `"transport":{"type":"grpc","service_name":"Ordinary.Service"},`
	withVLESSFields := func(fields string) string {
		return strings.Replace(vless, `"users":`, fields+`"users":`, 1)
	}
	policy := trafficpolicy.TrafficPolicyDocument{
		OutboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "out-id", XrayTag: "out"}},
	}
	planFor := func(protocol string, allowed bool) quota.EnforcementPlan {
		return quota.EnforcementPlan{
			NodeID: "node", Node: quota.Decision{Allowed: allowed},
			Inbounds: []quota.InboundPlan{{
				InboundID: "in-id", XrayTag: "in", Protocol: protocol, Decision: quota.Decision{Allowed: allowed},
				Members: []quota.MemberPlan{
					{ClientID: "one", XrayUserStatIdentity: "stable-one", Decision: quota.Decision{Allowed: allowed}},
					{ClientID: "two", XrayUserStatIdentity: "stable-two", Decision: quota.Decision{Allowed: false}},
				},
			}},
		}
	}
	for _, c := range []struct {
		name, protocol, source, denied string
	}{
		{"hysteria2", "hysteria2", hy2, `,{"name":"stable-two","password":"case-sensitive"}`},
		{"vless raw", "vless", vless, vlessDenied},
		{"vless raw tls", "vless", withVLESSFields(tls), vlessDenied},
		{"vless ws", "vless", withVLESSFields(ws), vlessDenied},
		{"vless ws tls", "vless", withVLESSFields(ws + tls), vlessDenied},
		{"vless grpc", "vless", withVLESSFields(grpc), vlessDenied},
		{"vless grpc tls", "vless", withVLESSFields(grpc + tls), vlessDenied},
		{"vless empty grpc tls", "vless", withVLESSFields(`"transport":{"type":"grpc","service_name":""},` + tls), vlessDenied},
		// The server keeps the literal compiler value, even where a separate
		// client format cannot export it losslessly.
		{"vless literal grpc", "vless", withVLESSFields(`"transport":{"type":"grpc","service_name":" /literal "},`), vlessDenied},
	} {
		t.Run(c.name, func(t *testing.T) {
			raw, err := prepareSingBoxEffectiveConfig([]byte(c.source), api, policy, planFor(c.protocol, true))
			if err != nil {
				t.Fatal(err)
			}
			var actual, expected any
			if err := json.Unmarshal(raw, &actual); err != nil {
				t.Fatal(err)
			}
			// Independently retain the original native user object and all
			// other configuration content; there is no reconstruction of secrets.
			if err := json.Unmarshal([]byte(strings.Replace(c.source, c.denied, "", 1)), &expected); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(actual, expected) {
				t.Fatal("candidate changed an original allowed credential or other native fields")
			}
			parent, err := prepareSingBoxEffectiveConfig([]byte(c.source), api, policy, planFor(c.protocol, false))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(parent, &actual); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte("{"+strings.TrimPrefix(rootSuffix, ",")), &expected); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(actual, expected) {
				t.Fatal("parent refusal must remove only the business inbound")
			}
		})
	}
	for _, c := range []struct{ name, protocol, source string }{
		{"HY2 duplicate original password", "hysteria2", strings.Replace(hy2, `"password":"case-sensitive"`, `"password":"Case-Sensitive"`, 1)},
		{"HY2 empty password", "hysteria2", strings.Replace(hy2, `"password":"Case-Sensitive"`, `"password":""`, 1)},
		{"HY2 wrong stable name", "hysteria2", strings.Replace(hy2, `"name":"stable-one"`, `"name":"unmatched"`, 1)},
		{"HY2 not a protocol alias", "hysteria2", strings.Replace(hy2, `"type":"hysteria2"`, `"type":"hysteria"`, 1)},
		{"HY2 UUID is not a password", "hysteria2", strings.Replace(hy2, `"password":"Case-Sensitive"`, `"uuid":"Case-Sensitive"`, 1)},
		{"HY2 unsupported TLS arm", "hysteria2", strings.Replace(hy2, `"enabled":true`, `"enabled":true,"server_name":"example.test"`, 1)},
		{"HY2 relative private-key path", "hysteria2", strings.Replace(hy2, `"/srv/synthetic/leaf.key"`, `"leaf.key"`, 1)},
		{"HY2 wrong timeout", "hysteria2", strings.Replace(hy2, `"60s"`, `"61s"`, 1)},
		{"HY2 still rejects VLESS transport", "hysteria2", strings.Replace(hy2, `"users":`, ws+`"users":`, 1)},
		{"old VLESS mixed-case duplicate UUID", "vless", strings.Replace(vless, "BB222222-2222-4222-8222-222222222222", "aa111111-1111-4111-8111-111111111111", 1)},
		{"old VLESS wrong name", "vless", strings.Replace(vless, `"name":"stable-one"`, `"name":"unmatched"`, 1)},
		{"incomplete VLESS TLS remains unsupported", "vless", withVLESSFields(`"tls":{"enabled":true},`)},
		{"VLESS TLS disabled", "vless", withVLESSFields(strings.Replace(tls, `"enabled":true`, `"enabled":false`, 1))},
		{"VLESS TLS extra field", "vless", withVLESSFields(strings.Replace(tls, `"enabled":true`, `"enabled":true,"server_name":"example.test"`, 1))},
		{"VLESS TLS relative path", "vless", withVLESSFields(strings.Replace(tls, `"/srv/synthetic/leaf.key"`, `"leaf.key"`, 1))},
		{"VLESS WS not literal", "vless", withVLESSFields(`"transport":{"type":"ws","path":"/ordinary?ed=1"},`)},
		{"VLESS WS extra field", "vless", withVLESSFields(`"transport":{"type":"ws","path":"/ordinary","headers":{}},`)},
		{"VLESS wrong transport arm", "vless", withVLESSFields(`"transport":{"type":"ws","service_name":"/ordinary"},`)},
		{"VLESS gRPC missing service", "vless", withVLESSFields(`"transport":{"type":"grpc"},`)},
		{"VLESS gRPC null service", "vless", withVLESSFields(`"transport":{"type":"grpc","service_name":null},`)},
		{"VLESS gRPC non-string service", "vless", withVLESSFields(`"transport":{"type":"grpc","service_name":42},`)},
		{"VLESS gRPC advanced field", "vless", withVLESSFields(`"transport":{"type":"grpc","service_name":"Ordinary.Service","authority":"example.test"},`)},
		{"VLESS unknown transport", "vless", withVLESSFields(`"transport":{"type":"httpupgrade","path":"/ordinary"},`)},
		{"VLESS UDP timeout still unsupported", "vless", withVLESSFields(`"udp_timeout":"60s",`)},
		{"old VLESS DNS remains unsupported", "vless", strings.Replace(vless, `{"inbounds":`, `{"dns":{},"inbounds":`, 1)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if raw, err := prepareSingBoxEffectiveConfig([]byte(c.source), api, policy, planFor(c.protocol, true)); err == nil || raw != nil {
				t.Fatal("candidate accepted an unsupported or mismatched source")
			}
		})
	}
}
