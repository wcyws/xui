package xrayconfig

import (
	"encoding/json"
	"fmt"
	"net"
	"reflect"
	"strconv"
	"strings"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

// MatchRuntimeSource checks the source identities and the compiler-protected
// management/statistics fragments. Current quota and eligibility remain the
// authority; their values are deliberately not compared with the old Bundle.
func MatchRuntimeSource(complete []byte, original, current trafficpolicy.TrafficPolicyDocument, apiAddress string) error {
	if err := original.ValidateFull(); err != nil {
		return fmt.Errorf("original full policy: %w", err)
	}
	if err := current.ValidateFull(); err != nil {
		return fmt.Errorf("current full policy: %w", err)
	}
	if !reflect.DeepEqual(original.ClientIdentities, current.ClientIdentities) ||
		!reflect.DeepEqual(original.InboundIdentities, current.InboundIdentities) ||
		!reflect.DeepEqual(original.OutboundIdentities, current.OutboundIdentities) ||
		!reflect.DeepEqual(original.InboundMemberships, current.InboundMemberships) ||
		!reflect.DeepEqual(original.ServiceIdentities, current.ServiceIdentities) ||
		!reflect.DeepEqual(original.RelayOutbounds, current.RelayOutbounds) {
		return fmt.Errorf("current identity maps or memberships differ from original Bundle")
	}
	host, portText, err := net.SplitHostPort(apiAddress)
	if err != nil {
		return fmt.Errorf("explicit API endpoint: %w", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("explicit API endpoint has invalid port")
	}
	if strings.EqualFold(host, "localhost") {
		host = "localhost"
	} else if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("explicit API endpoint must be loopback")
	}
	var root struct {
		API struct {
			Tag      string
			Listen   json.RawMessage
			Services []string
		}
		Stats    map[string]json.RawMessage
		Inbounds []struct {
			Tag      string
			Listen   string
			Port     int
			Protocol string
			Settings json.RawMessage
		}
		Outbounds []struct{ Tag string }
		Routing   struct{ Rules []json.RawMessage }
		Policy    struct {
			System map[string]bool
			Levels map[string]map[string]json.RawMessage
		}
	}
	if err := json.Unmarshal(complete, &root); err != nil {
		return fmt.Errorf("original config: %w", err)
	}
	services := map[string]int{}
	for _, service := range root.API.Services {
		services[strings.ToLower(service)]++
	}
	if root.API.Tag != "xui-api" || root.API.Listen != nil || services["statsservice"] != 1 || services["handlerservice"] != 1 || root.Stats == nil {
		return fmt.Errorf("original config lacks protected routed Stats/Handler API")
	}
	reserved := 0
	levels := map[uint32]bool{0: true}
	var fragments struct{ Inbounds []map[string]json.RawMessage }
	if err := json.Unmarshal(complete, &fragments); err != nil {
		return err
	}
	for index, inbound := range root.Inbounds {
		if inbound.Tag == "xui-api" {
			reserved++
			var settings struct {
				Address string
				Network string
			}
			if err := json.Unmarshal(inbound.Settings, &settings); err != nil {
				return err
			}
			if inbound.Listen != host || inbound.Port != port || inbound.Protocol != "dokodemo-door" || settings.Address != host || settings.Network != "tcp" {
				return fmt.Errorf("original management inbound differs from explicit API endpoint")
			}
			var settingsFields map[string]json.RawMessage
			if err := json.Unmarshal(inbound.Settings, &settingsFields); err != nil {
				return err
			}
			if len(fragments.Inbounds[index]) != 5 || len(settingsFields) != 2 {
				return fmt.Errorf("original management inbound has extra fields")
			}
		}
		if inbound.Protocol == "vless" || inbound.Protocol == "hysteria" {
			var settings struct{ Clients []struct{ Level uint32 } }
			if err := json.Unmarshal(inbound.Settings, &settings); err != nil {
				return err
			}
			for _, client := range settings.Clients {
				levels[client.Level] = true
			}
		}
	}
	if reserved != 1 || len(root.Routing.Rules) == 0 {
		return fmt.Errorf("original management inbound or first routing rule is missing")
	}
	var rule struct {
		Type        string
		InboundTag  []string
		OutboundTag string
	}
	if err := json.Unmarshal(root.Routing.Rules[0], &rule); err != nil {
		return err
	}
	if rule.Type != "field" || !reflect.DeepEqual(rule.InboundTag, []string{"xui-api"}) || rule.OutboundTag != "xui-api" {
		return fmt.Errorf("original first routing rule does not preserve management API")
	}
	// Extra matching fields on the reserved rule or inbound can redirect the
	// endpoint despite the required fields. The compiler forbids these too.
	var ruleFields map[string]json.RawMessage
	if err := json.Unmarshal(root.Routing.Rules[0], &ruleFields); err != nil {
		return err
	}
	if len(ruleFields) != 3 {
		return fmt.Errorf("original management rule has extra fields")
	}
	for _, outbound := range root.Outbounds {
		if outbound.Tag == "xui-api" {
			return fmt.Errorf("business outbound uses management tag")
		}
	}
	for _, flag := range []string{"statsInboundUplink", "statsInboundDownlink", "statsOutboundUplink", "statsOutboundDownlink"} {
		if !root.Policy.System[flag] {
			return fmt.Errorf("original system statistics flag %s is disabled", flag)
		}
	}
	for level := range levels {
		for _, flag := range []string{"statsUserUplink", "statsUserDownlink"} {
			if string(root.Policy.Levels[strconv.FormatUint(uint64(level), 10)][flag]) != "true" {
				return fmt.Errorf("original user statistics are disabled at level %d", level)
			}
		}
	}
	tags := map[string]bool{}
	for _, outbound := range root.Outbounds {
		tags[outbound.Tag] = true
	}
	for _, identity := range current.OutboundIdentities {
		if !tags[identity.XrayTag] {
			return fmt.Errorf("mapped outbound tag is missing from original config")
		}
	}
	return nil
}
