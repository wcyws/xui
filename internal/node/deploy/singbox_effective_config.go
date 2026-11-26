package deploy

import (
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
)

// prepareSingBoxEffectiveConfig applies a matched plan to the ordinary VLESS
// or Hysteria2 configuration. User credentials come only from the original Core bytes.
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
		return nil, errors.New("sing-box config and policy must describe one ordinary inbound and one direct outbound")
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
	var kind, tag string
	if json.Unmarshal(inbound["type"], &kind) != nil || json.Unmarshal(inbound["tag"], &tag) != nil ||
		(kind != "vless" && kind != "hysteria2") || planned.Protocol != kind || tag == "" || tag != planned.XrayTag || (!plan.Node.Allowed && planned.Decision.Allowed) {
		return nil, errors.New("sing-box inbound does not match the evaluated policy")
	}
	hy2 := kind == "hysteria2"
	protocol := "VLESS"
	if hy2 {
		protocol = "Hysteria2"
	}
	for key, value := range inbound {
		switch key {
		case "type", "tag", "listen", "listen_port", "users":
			continue
		case "udp_timeout":
			if hy2 {
				continue
			}
		case "tls":
			if hy2 || ordinarySingBoxTLSPair(value) {
				continue
			}
		case "transport":
			if !hy2 && ordinarySingBoxVLESSTransport(value) {
				continue
			}
		}
		return nil, errors.New("sing-box config contains an unsupported " + protocol + " setting")
	}
	if hy2 {
		// Match the ordinary compiler's TLS pair and explicit 60s timeout.
		// Keep the original file references for the target's official check.
		var timeout string
		if len(inbound) != 7 || json.Unmarshal(inbound["udp_timeout"], &timeout) != nil || timeout != "60s" ||
			!ordinarySingBoxTLSPair(inbound["tls"]) {
			return nil, errors.New("sing-box Hysteria2 requires the ordinary TLS pair and UDP timeout")
		}
	}
	var members []json.RawMessage
	if json.Unmarshal(inbound["users"], &members) != nil || len(members) == 0 || len(members) != len(planned.Members) {
		return nil, errors.New("sing-box " + protocol + " users do not match the evaluated policy")
	}
	byName := make(map[string]quota.MemberPlan, len(planned.Members))
	for _, member := range planned.Members {
		if member.ClientID == "" || member.ServiceID != "" || member.XrayUserStatIdentity == "" ||
			byName[member.XrayUserStatIdentity].ClientID != "" || (member.Decision.Allowed && !planned.Decision.Allowed) {
			return nil, errors.New("sing-box " + protocol + " policy has an invalid member")
		}
		byName[member.XrayUserStatIdentity] = member
	}
	allowed := make([]json.RawMessage, 0, len(members))
	credentials := make(map[string]bool, len(members))
	for _, raw := range members {
		var name, credential string
		if hy2 {
			var user map[string]json.RawMessage
			if json.Unmarshal(raw, &user) != nil || len(user) != 2 ||
				json.Unmarshal(user["name"], &name) != nil || json.Unmarshal(user["password"], &credential) != nil {
				return nil, errors.New("sing-box Hysteria2 requires a native name and password")
			}
		} else {
			var user struct {
				Name string `json:"name"`
				UUID string `json:"uuid"`
			}
			if json.Unmarshal(raw, &user) != nil {
				return nil, errors.New("sing-box VLESS has an invalid or duplicate user credential")
			}
			name, credential = user.Name, strings.ToLower(user.UUID)
		}
		if credential == "" || credentials[credential] {
			return nil, errors.New("sing-box " + protocol + " has an invalid or duplicate user credential")
		}
		member, exists := byName[name]
		if !exists {
			return nil, errors.New("sing-box " + protocol + " user is not paired with a policy member")
		}
		delete(byName, name)
		credentials[credential] = true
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

// Retain the compiler's two-key native transport without interpreting it as a
// client export or rewriting its path or service name.
func ordinarySingBoxVLESSTransport(raw json.RawMessage) bool {
	var transport map[string]json.RawMessage
	var kind string
	if json.Unmarshal(raw, &transport) != nil || len(transport) != 2 || json.Unmarshal(transport["type"], &kind) != nil {
		return false
	}
	switch kind {
	case "ws":
		var literal string
		if json.Unmarshal(transport["path"], &literal) != nil {
			return false
		}
		// Same literal path guard as the ordinary Draft; no query, encoding
		// or second interpretation by the server.
		parsed, err := url.ParseRequestURI(literal)
		return err == nil && strings.HasPrefix(literal, "/") && parsed.Path == literal && parsed.RequestURI() == literal
	case "grpc":
		var serviceName *string
		return json.Unmarshal(transport["service_name"], &serviceName) == nil && serviceName != nil
	default:
		return false
	}
}

func ordinarySingBoxTLSPair(raw json.RawMessage) bool {
	var tls map[string]json.RawMessage
	var enabled bool
	var certificatePath, keyPath string
	return json.Unmarshal(raw, &tls) == nil && len(tls) == 3 &&
		json.Unmarshal(tls["enabled"], &enabled) == nil && enabled &&
		json.Unmarshal(tls["certificate_path"], &certificatePath) == nil && path.IsAbs(certificatePath) &&
		json.Unmarshal(tls["key_path"], &keyPath) == nil && path.IsAbs(keyPath)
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
