package deploy

import (
	"encoding/json"
	"errors"
	"net"
	"strconv"
	"strings"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
)

// prepareSingBoxEffectiveConfig applies a matched plan to the complete ordinary VLESS
// configuration. User credentials come only from the original Core bytes.
func prepareSingBoxEffectiveConfig(original []byte, apiAddress string, policy trafficpolicy.TrafficPolicyDocument, plan quota.EnforcementPlan) ([]byte, error) {
	var root map[string]json.RawMessage
	var source struct {
		Inbounds  []map[string]json.RawMessage `json:"inbounds"`
		Outbounds []struct {
			Type string `json:"type"`
			Tag  string `json:"tag"`
		} `json:"outbounds"`
		Route struct {
			Final string            `json:"final"`
			Rules []json.RawMessage `json:"rules"`
		} `json:"route"`
		Experimental struct {
			Clash struct {
				Address string `json:"external_controller"`
			} `json:"clash_api"`
		} `json:"experimental"`
	}
	if err := json.Unmarshal(original, &root); err != nil || root == nil {
		return nil, errors.New("sing-box config must be a JSON object")
	}
	for key := range root {
		switch key {
		case "inbounds", "outbounds", "route", "experimental":
		default:
			return nil, errors.New("sing-box config contains an unsupported section")
		}
	}
	if err := json.Unmarshal(original, &source); err != nil || len(source.Inbounds) != 1 || len(source.Outbounds) != 1 || len(plan.Inbounds) != 1 {
		return nil, errors.New("sing-box config and policy must describe one VLESS inbound and one direct outbound")
	}
	outbound := source.Outbounds[0]
	if len(policy.OutboundIdentities) != 1 || outbound.Type != "direct" || outbound.Tag == "" ||
		outbound.Tag != policy.OutboundIdentities[0].XrayTag || source.Route.Final != outbound.Tag || len(source.Route.Rules) != 0 ||
		!sameManagementAddress(apiAddress, source.Experimental.Clash.Address) {
		return nil, errors.New("sing-box route, outbound or management binding does not match the deployment")
	}
	if len(policy.ServiceIdentities) != 0 || len(policy.RelayOutbounds) != 0 {
		return nil, errors.New("sing-box VLESS does not accept Relay identities")
	}
	inbound := source.Inbounds[0]
	planned := plan.Inbounds[0]
	for key := range inbound {
		switch key {
		case "type", "tag", "listen", "listen_port", "users":
		default:
			return nil, errors.New("sing-box config contains an unsupported VLESS setting")
		}
	}
	var kind, tag string
	if json.Unmarshal(inbound["type"], &kind) != nil || json.Unmarshal(inbound["tag"], &tag) != nil ||
		kind != "vless" || planned.Protocol != kind || tag == "" || tag != planned.XrayTag || (!plan.Node.Allowed && planned.Decision.Allowed) {
		return nil, errors.New("sing-box VLESS inbound does not match the evaluated policy")
	}
	var members []json.RawMessage
	if json.Unmarshal(inbound["users"], &members) != nil || len(members) == 0 || len(members) != len(planned.Members) {
		return nil, errors.New("sing-box VLESS users do not match the evaluated policy")
	}
	byName := make(map[string]quota.MemberPlan, len(planned.Members))
	for _, member := range planned.Members {
		if member.ClientID == "" || member.ServiceID != "" || member.XrayUserStatIdentity == "" ||
			byName[member.XrayUserStatIdentity].ClientID != "" || (member.Decision.Allowed && !planned.Decision.Allowed) {
			return nil, errors.New("sing-box VLESS policy has an invalid member")
		}
		byName[member.XrayUserStatIdentity] = member
	}
	allowed := make([]json.RawMessage, 0, len(members))
	uuids := make(map[string]bool, len(members))
	for _, raw := range members {
		var user struct {
			Name string `json:"name"`
			UUID string `json:"uuid"`
		}
		if json.Unmarshal(raw, &user) != nil || user.UUID == "" || uuids[strings.ToLower(user.UUID)] {
			return nil, errors.New("sing-box VLESS has an invalid or duplicate user credential")
		}
		member, exists := byName[user.Name]
		if !exists {
			return nil, errors.New("sing-box VLESS user is not paired with a policy member")
		}
		delete(byName, user.Name)
		uuids[strings.ToLower(user.UUID)] = true
		if member.Decision.Allowed {
			allowed = append(allowed, raw)
		}
	}
	if !plan.Node.Allowed {
		delete(root, "inbounds")
	} else {
		var err error
		inbound["users"], err = json.Marshal(allowed)
		if err != nil {
			return nil, err
		}
		root["inbounds"], err = json.Marshal(source.Inbounds)
		if err != nil {
			return nil, err
		}
	}
	return json.Marshal(root)
}

func sameManagementAddress(canonical, candidate string) bool {
	host, port, err := net.SplitHostPort(canonical)
	if err != nil {
		return false
	}
	otherHost, otherPort, err := net.SplitHostPort(candidate)
	if err != nil {
		return false
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return false
	}
	otherPortNumber, err := strconv.Atoi(otherPort)
	if err != nil || portNumber != otherPortNumber {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return strings.EqualFold(otherHost, "localhost")
	}
	ip := net.ParseIP(host)
	return ip.IsLoopback() && ip.Equal(net.ParseIP(otherHost))
}
