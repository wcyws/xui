package deploy

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"strconv"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
)

// singBoxAccountingMember connects an authenticated native name to the same
// stable member and scopes used by the committed policy and Node ledger.
type singBoxAccountingMember struct {
	password string
	clientID string
}

type singBoxAccountingConfig struct {
	file       []byte
	members    map[string]singBoxAccountingMember
	inboundID  string
	outboundID string
	bindIPv4   string
	bindIPv6   string
}

func prepareSingBoxAccountingConfig(effective []byte, loopback string, key []byte, policy trafficpolicy.TrafficPolicyDocument, plan quota.EnforcementPlan) (singBoxAccountingConfig, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(effective, &root); err != nil {
		return singBoxAccountingConfig{}, err
	}
	var direct []struct {
		Tag            string          `json:"tag"`
		Inet4Bind      string          `json:"inet4_bind_address"`
		Inet6Bind      string          `json:"inet6_bind_address"`
		DomainResolver json.RawMessage `json:"domain_resolver"`
	}
	if err := json.Unmarshal(root["outbounds"], &direct); err != nil || len(direct) != 1 || len(policy.OutboundIdentities) != 1 || len(plan.Inbounds) != 1 {
		return singBoxAccountingConfig{}, errors.New("sing-box accounting requires the matched ordinary direct path")
	}
	server, portText, err := net.SplitHostPort(loopback)
	if err != nil {
		return singBoxAccountingConfig{}, err
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return singBoxAccountingConfig{}, err
	}
	in := plan.Inbounds[0]
	config := singBoxAccountingConfig{
		members: make(map[string]singBoxAccountingMember), inboundID: in.InboundID, outboundID: policy.OutboundIdentities[0].ObjectID,
		bindIPv4: direct[0].Inet4Bind, bindIPv6: direct[0].Inet6Bind,
	}
	// Limit all paths from the sole ordinary inbound to authenticated members.
	// A final direct route would provide an unmetered path if identity disagrees.
	rules := []map[string]any{}
	if len(direct[0].DomainResolver) != 0 {
		var resolver struct {
			Server   string `json:"server"`
			Strategy string `json:"strategy"`
		}
		if err := json.Unmarshal(direct[0].DomainResolver, &resolver); err != nil {
			return singBoxAccountingConfig{}, err
		}
		rules = append(rules, map[string]any{"inbound": []string{in.XrayTag}, "action": "resolve", "server": resolver.Server, "strategy": resolver.Strategy})
	}
	var outbounds []map[string]any
	outbounds = append(outbounds, map[string]any{"type": "direct", "tag": direct[0].Tag})
	for _, member := range in.Members {
		// Stable internal names have fixed, short RFC 1929 lengths; the
		// authentication secret is private to this Node and distinct per user.
		name := sha256.Sum256([]byte(member.ClientID))
		username := hex.EncodeToString(name[:])
		mac := hmac.New(sha256.New, key)
		_, _ = mac.Write([]byte(member.ClientID))
		password := hex.EncodeToString(mac.Sum(nil))
		config.members[username] = singBoxAccountingMember{password: password, clientID: member.ClientID}
		tag := "xui-accounting-" + username
		if tag == direct[0].Tag {
			tag += "-relay"
		}
		outbounds = append(outbounds, map[string]any{
			"type": "socks", "tag": tag, "server": server, "server_port": port, "version": "5", "username": username, "password": password,
		})
		rules = append(rules, map[string]any{"inbound": []string{in.XrayTag}, "auth_user": []string{member.XrayUserStatIdentity}, "action": "route", "outbound": tag})
	}
	rules = append(rules, map[string]any{"inbound": []string{in.XrayTag}, "action": "reject"})
	root["outbounds"], err = json.Marshal(outbounds)
	if err != nil {
		return singBoxAccountingConfig{}, err
	}
	root["route"], err = json.Marshal(map[string]any{"rules": rules, "final": direct[0].Tag})
	if err != nil {
		return singBoxAccountingConfig{}, err
	}
	config.file, err = json.Marshal(root)
	return config, err
}
