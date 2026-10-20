package compiler

import (
	"encoding/json"
	"fmt"
	"github.com/wcyws/xui/internal/xraymodel"
	"reflect"
	"sort"
	"strconv"
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

const (
	// CodeApplyRawPatch identifies a raw patch that cannot produce a safe final
	// Xray configuration.
	CodeApplyRawPatch derr.Code = "xray.compiler.raw_patch_invalid"

	applyRawPatchOperation = "compiler.ApplyRawPatch"
)

// ErrApplyRawPatch matches errors returned by ApplyRawPatch.
var ErrApplyRawPatch = derr.New(CodeApplyRawPatch, "raw patch is invalid")

// RawPatchConfig contains the same assembled JSON and compiled inbound
// snapshot that the caller passes to the final raw-patch seam.
type RawPatchConfig struct {
	Relays     []xraymodel.RelayProjection
	JSON       any
	APIAddress string
	Inbounds   CompiledInbounds
}

// ApplyRawPatch applies the one approved RFC 7396 patch and validates the
// resulting JSON against the compiler-owned management, statistics, and
// managed-identity invariants.
func ApplyRawPatch(config RawPatchConfig, patch any) (map[string]any, error) {
	merged, err := ir.MergeRawPatch(config.JSON, patch)
	if err != nil {
		return nil, rawPatchError("/", "raw patch merge failed", err)
	}

	final, ok := merged.(map[string]any)
	if !ok {
		return nil, rawPatchError("/", "final configuration must be a JSON object", nil)
	}
	if err := validateRawPatchFinal(final, config); err != nil {
		return nil, err
	}
	return final, nil
}

type rawPatchManagedInbound struct {
	tag      string
	protocol string
	clients  []rawPatchManagedClient
}

type rawPatchManagedClient struct {
	email      string
	credential string
}

func validateRawPatchFinal(final map[string]any, config RawPatchConfig) error {
	if err := validateRelayPatch(final, config); err != nil {
		return err
	}
	host, port, err := parseLocalAPIAddress(config.APIAddress)
	if err != nil {
		return rawPatchError("/api", "API address is invalid", err)
	}

	expected, err := rawPatchManagedExpectations(config.Inbounds)
	if err != nil {
		return err
	}
	if err := validateRawPatchAPI(final, host, port); err != nil {
		return err
	}
	if err := validateRawPatchRouting(final); err != nil {
		return err
	}
	if err := validateRawPatchOutbounds(final); err != nil {
		return err
	}
	levels, err := validateRawPatchInbounds(final, expected)
	if err != nil {
		return err
	}
	return validateRawPatchPolicyStats(final, levels)
}

func rawPatchManagedExpectations(compiled CompiledInbounds) ([]rawPatchManagedInbound, error) {
	clientEmails := make(map[string]string, len(compiled.ClientIdentities))
	emailOwners := make(map[string]string, len(compiled.ClientIdentities))
	for _, identity := range compiled.ClientIdentities {
		if identity.ClientID == "" || identity.CoreEmail == "" {
			return nil, rawPatchError("/inbounds", "compiled client identity is incomplete", nil)
		}
		if existing, ok := clientEmails[identity.ClientID]; ok {
			if existing != identity.CoreEmail {
				return nil, rawPatchError("/inbounds", "compiled client identity is contradictory", nil)
			}
			continue
		}
		if existing, ok := emailOwners[identity.CoreEmail]; ok && existing != identity.ClientID {
			return nil, rawPatchError("/inbounds", "compiled client identity is duplicated", nil)
		}
		clientEmails[identity.ClientID] = identity.CoreEmail
		emailOwners[identity.CoreEmail] = identity.ClientID
	}

	for _, service := range compiled.ServiceIdentities {
		if service.ServiceID == "" || service.LinkID == "" || service.Version < 1 || service.CoreEmail == "" || clientEmails[service.ServiceID] != "" || emailOwners[service.CoreEmail] != "" {
			return nil, rawPatchError("/inbounds", "compiled service identity is ambiguous", nil)
		}
		clientEmails[service.ServiceID] = service.CoreEmail
		emailOwners[service.CoreEmail] = service.ServiceID
	}
	bindingByTag := make(map[string]InboundBinding, len(compiled.InboundBindings))
	for _, binding := range compiled.InboundBindings {
		// A local validation view covers both categories. The returned ordinary
		// maps and B membership remain separate from service membership.
		binding.ClientIDs = append(append([]string{}, binding.ClientIDs...), binding.ServiceIDs...)
		if binding.Tag == "" || binding.Tag == localAPITag || !rawPatchSupportedProtocol(binding.Protocol) {
			return nil, rawPatchError("/inbounds", "compiled inbound binding is invalid", nil)
		}
		if _, exists := bindingByTag[binding.Tag]; exists {
			return nil, rawPatchError("/inbounds", "compiled inbound tag is duplicated", nil)
		}
		seenClients := make(map[string]struct{}, len(binding.ClientIDs))
		for _, clientID := range binding.ClientIDs {
			if clientID == "" {
				return nil, rawPatchError("/inbounds", "compiled inbound client identity is empty", nil)
			}
			if _, exists := seenClients[clientID]; exists {
				return nil, rawPatchError("/inbounds", "compiled inbound client is duplicated", nil)
			}
			seenClients[clientID] = struct{}{}
		}
		bindingByTag[binding.Tag] = binding
	}

	expected := make([]rawPatchManagedInbound, 0, len(compiled.JSON))
	seenBindings := make(map[string]struct{}, len(compiled.JSON))
	for index, value := range compiled.JSON {
		path := rawPatchIndexPath("/inbounds", index)
		inbound, ok := rawPatchObject(value)
		if !ok {
			return nil, rawPatchError(path, "compiled inbound is not an object", nil)
		}
		tag, err := rawPatchRequiredString(inbound, "tag", path)
		if err != nil {
			return nil, err
		}
		protocol, err := rawPatchRequiredString(inbound, "protocol", path)
		if err != nil {
			return nil, err
		}
		binding, ok := bindingByTag[tag]
		if !ok || binding.Protocol != protocol {
			return nil, rawPatchError(path+"/protocol", "compiled inbound binding does not match JSON", nil)
		}
		if _, exists := seenBindings[tag]; exists {
			return nil, rawPatchError(path+"/tag", "compiled inbound tag is duplicated", nil)
		}
		seenBindings[tag] = struct{}{}

		settings, err := rawPatchRequiredObject(inbound, "settings", path)
		if err != nil {
			return nil, err
		}
		if protocol == "hysteria" {
			version, err := rawPatchRequiredUint(settings, "version", path+"/settings")
			if err != nil {
				return nil, err
			}
			if version != 2 {
				return nil, rawPatchError(path+"/settings/version", "hysteria version must be 2", nil)
			}
		}
		users, usersField, err := rawPatchEffectiveUsers(settings, path+"/settings")
		if err != nil {
			return nil, err
		}
		if len(users) != len(binding.ClientIDs) {
			return nil, rawPatchError(path+"/settings", "compiled inbound membership does not match binding", nil)
		}

		managed := rawPatchManagedInbound{tag: tag, protocol: protocol, clients: make([]rawPatchManagedClient, 0, len(users))}
		seenCredentials := make(map[string]struct{}, len(users))
		for userIndex, value := range users {
			userPath := rawPatchIndexPath(path+"/settings/"+usersField, userIndex)
			user, ok := rawPatchObject(value)
			if !ok {
				return nil, rawPatchError(userPath, "compiled client is not an object", nil)
			}
			credential, err := rawPatchCredential(user, protocol, userPath)
			if err != nil {
				return nil, err
			}
			if _, exists := seenCredentials[credential]; exists {
				return nil, rawPatchError(userPath, "compiled client credential is duplicated", nil)
			}
			seenCredentials[credential] = struct{}{}
			clientID := binding.ClientIDs[userIndex]
			email, ok := clientEmails[clientID]
			if !ok {
				return nil, rawPatchError(userPath+"/email", "compiled client identity is missing", nil)
			}
			actualEmail, err := rawPatchRequiredString(user, "email", userPath)
			if err != nil {
				return nil, err
			}
			if actualEmail != email {
				return nil, rawPatchError(userPath+"/email", "compiled client identity does not match JSON", nil)
			}
			managed.clients = append(managed.clients, rawPatchManagedClient{
				email:      email,
				credential: credential,
			})
		}
		expected = append(expected, managed)
	}
	if len(seenBindings) != len(bindingByTag) {
		return nil, rawPatchError("/inbounds", "compiled inbound JSON and bindings differ", nil)
	}
	return expected, nil
}

func validateRawPatchAPI(final map[string]any, host string, port int) error {
	api, err := rawPatchRequiredObject(final, "api", "")
	if err != nil {
		return err
	}
	tag, err := rawPatchRequiredString(api, "tag", "/api")
	if err != nil {
		return err
	}
	if tag != localAPITag {
		return rawPatchError("/api/tag", "reserved API tag changed", nil)
	}
	_, exists, err := rawPatchCheckedField(api, "listen", "/api")
	if err != nil {
		return err
	}
	if exists {
		return rawPatchError("/api/listen", "API listen mode is not allowed", nil)
	}
	services, err := rawPatchRequiredArray(api, "services", "/api")
	if err != nil {
		return err
	}
	requiredServices := map[string]int{"statsservice": 0, "handlerservice": 0}
	for index, value := range services {
		service, ok := value.(string)
		if !ok {
			return rawPatchError(rawPatchIndexPath("/api/services", index), "API service is not a string", nil)
		}
		key := strings.ToLower(service)
		if count, required := requiredServices[key]; required {
			if count > 0 {
				return rawPatchError(rawPatchIndexPath("/api/services", index), "required API service is duplicated", nil)
			}
			requiredServices[key] = count + 1
		}
	}
	if requiredServices["statsservice"] == 0 || requiredServices["handlerservice"] == 0 {
		return rawPatchError("/api/services", "required API service is missing", nil)
	}

	inbounds, err := rawPatchRequiredArray(final, "inbounds", "")
	if err != nil {
		return err
	}
	reserved := 0
	seenTags := make(map[string]struct{}, len(inbounds))
	for index, value := range inbounds {
		path := rawPatchIndexPath("/inbounds", index)
		inbound, ok := rawPatchObject(value)
		if !ok {
			return rawPatchError(path, "inbound is not an object", nil)
		}
		tag, err := rawPatchRequiredString(inbound, "tag", path)
		if err != nil {
			return err
		}
		if _, exists := seenTags[tag]; exists {
			return rawPatchError(path+"/tag", "inbound tag is duplicated", nil)
		}
		seenTags[tag] = struct{}{}
		if tag == localAPITag {
			reserved++
			if err := validateRawPatchAPIInbound(inbound, path, host, port); err != nil {
				return err
			}
		}
	}
	if reserved != 1 {
		return rawPatchError("/inbounds", "reserved API inbound must be unique", nil)
	}
	return nil
}

func validateRawPatchAPIInbound(inbound map[string]any, path, host string, port int) error {
	if err := rawPatchExactKeys(inbound, path, "tag", "listen", "port", "protocol", "settings"); err != nil {
		return err
	}
	listen, err := rawPatchRequiredString(inbound, "listen", path)
	if err != nil {
		return err
	}
	if listen != host {
		return rawPatchError(path+"/listen", "reserved API endpoint changed", nil)
	}
	actualPort, err := rawPatchRequiredUint(inbound, "port", path)
	if err != nil {
		return err
	}
	if actualPort != uint64(port) {
		return rawPatchError(path+"/port", "reserved API endpoint changed", nil)
	}
	protocol, err := rawPatchRequiredString(inbound, "protocol", path)
	if err != nil {
		return err
	}
	if protocol != "dokodemo-door" {
		return rawPatchError(path+"/protocol", "reserved API inbound protocol changed", nil)
	}
	settings, err := rawPatchRequiredObject(inbound, "settings", path)
	if err != nil {
		return err
	}
	if err := rawPatchExactKeys(settings, path+"/settings", "address", "network"); err != nil {
		return err
	}
	address, err := rawPatchRequiredString(settings, "address", path+"/settings")
	if err != nil {
		return err
	}
	if address != host {
		return rawPatchError(path+"/settings/address", "reserved API endpoint changed", nil)
	}
	network, err := rawPatchRequiredString(settings, "network", path+"/settings")
	if err != nil {
		return err
	}
	if network != "tcp" {
		return rawPatchError(path+"/settings/network", "reserved API network changed", nil)
	}
	return nil
}

func validateRawPatchRouting(final map[string]any) error {
	routing, err := rawPatchRequiredObject(final, "routing", "")
	if err != nil {
		return err
	}
	rules, err := rawPatchRequiredArray(routing, "rules", "/routing")
	if err != nil {
		return err
	}
	if len(rules) == 0 {
		return rawPatchError("/routing/rules", "reserved API rule is missing", nil)
	}
	first, ok := rawPatchObject(rules[0])
	if !ok {
		return rawPatchError("/routing/rules/0", "API rule is not an object", nil)
	}
	if err := rawPatchExactKeys(first, "/routing/rules/0", "type", "inboundTag", "outboundTag"); err != nil {
		return err
	}
	typ, err := rawPatchRequiredString(first, "type", "/routing/rules/0")
	if err != nil {
		return err
	}
	if typ != "field" {
		return rawPatchError("/routing/rules/0/type", "API rule type changed", nil)
	}
	inboundTags, err := rawPatchRequiredArray(first, "inboundTag", "/routing/rules/0")
	if err != nil {
		return err
	}
	if len(inboundTags) != 1 || inboundTags[0] != localAPITag {
		return rawPatchError("/routing/rules/0/inboundTag", "API rule must match only xui-api", nil)
	}
	outboundTag, err := rawPatchRequiredString(first, "outboundTag", "/routing/rules/0")
	if err != nil {
		return err
	}
	if outboundTag != localAPITag {
		return rawPatchError("/routing/rules/0/outboundTag", "API rule target changed", nil)
	}

	return nil
}

func validateRawPatchOutbounds(final map[string]any) error {
	outbounds, err := rawPatchRequiredArray(final, "outbounds", "")
	if err != nil {
		return err
	}
	for index, value := range outbounds {
		outbound, ok := rawPatchObject(value)
		if !ok {
			return rawPatchError(rawPatchIndexPath("/outbounds", index), "outbound is not an object", nil)
		}
		tag, exists, err := rawPatchCheckedField(outbound, "tag", rawPatchIndexPath("/outbounds", index))
		if err != nil {
			return err
		}
		if exists && tag == localAPITag {
			return rawPatchError(rawPatchIndexPath("/outbounds", index)+"/tag", "business outbound uses reserved xui-api", nil)
		}
	}
	return nil
}

func validateRawPatchInbounds(final map[string]any, expected []rawPatchManagedInbound) (map[uint32]struct{}, error) {
	inbounds, err := rawPatchRequiredArray(final, "inbounds", "")
	if err != nil {
		return nil, err
	}
	expectedByTag := make(map[string]rawPatchManagedInbound, len(expected))
	for _, inbound := range expected {
		expectedByTag[inbound.tag] = inbound
	}
	actual := 0
	levels := make(map[uint32]struct{})
	seenTags := make(map[string]struct{}, len(inbounds))
	for index, value := range inbounds {
		path := rawPatchIndexPath("/inbounds", index)
		inbound, ok := rawPatchObject(value)
		if !ok {
			return nil, rawPatchError(path, "inbound is not an object", nil)
		}
		tag, err := rawPatchRequiredString(inbound, "tag", path)
		if err != nil {
			return nil, err
		}
		if _, exists := seenTags[tag]; exists {
			return nil, rawPatchError(path+"/tag", "inbound tag is duplicated", nil)
		}
		seenTags[tag] = struct{}{}
		if tag == localAPITag {
			continue
		}
		actual++
		expectedInbound, ok := expectedByTag[tag]
		if !ok {
			return nil, rawPatchError(path+"/tag", "unmanaged inbound is not allowed", nil)
		}
		protocol, err := rawPatchRequiredString(inbound, "protocol", path)
		if err != nil {
			return nil, err
		}
		if protocol != expectedInbound.protocol {
			return nil, rawPatchError(path+"/protocol", "managed inbound protocol changed", nil)
		}
		settings, err := rawPatchRequiredObject(inbound, "settings", path)
		if err != nil {
			return nil, err
		}
		if protocol == "hysteria" {
			version, err := rawPatchRequiredUint(settings, "version", path+"/settings")
			if err != nil {
				return nil, err
			}
			if version != 2 {
				return nil, rawPatchError(path+"/settings/version", "hysteria version must be 2", nil)
			}
		}
		users, usersField, err := rawPatchEffectiveUsers(settings, path+"/settings")
		if err != nil {
			return nil, err
		}
		if len(users) != len(expectedInbound.clients) {
			return nil, rawPatchError(path+"/settings", "managed inbound membership changed", nil)
		}
		expectedByCredential := make(map[string]rawPatchManagedClient, len(expectedInbound.clients))
		for _, client := range expectedInbound.clients {
			if _, exists := expectedByCredential[client.credential]; exists {
				return nil, rawPatchError(path+"/settings", "managed client credential is ambiguous", nil)
			}
			expectedByCredential[client.credential] = client
		}
		seenCredentials := make(map[string]struct{}, len(users))
		for userIndex, value := range users {
			userPath := rawPatchIndexPath(path+"/settings/"+usersField, userIndex)
			user, ok := rawPatchObject(value)
			if !ok {
				return nil, rawPatchError(userPath, "managed client is not an object", nil)
			}
			credential, err := rawPatchCredential(user, protocol, userPath)
			if err != nil {
				return nil, err
			}
			if _, exists := seenCredentials[credential]; exists {
				return nil, rawPatchError(userPath+"/"+rawPatchCredentialField(protocol), "managed client credential is duplicated", nil)
			}
			seenCredentials[credential] = struct{}{}
			expectedClient, ok := expectedByCredential[credential]
			if !ok {
				return nil, rawPatchError(userPath+"/"+rawPatchCredentialField(protocol), "managed client credential changed", nil)
			}
			email, err := rawPatchRequiredString(user, "email", userPath)
			if err != nil {
				return nil, err
			}
			if email != expectedClient.email {
				return nil, rawPatchError(userPath+"/email", "managed client identity changed", nil)
			}
			level, err := rawPatchUserLevel(user, userPath)
			if err != nil {
				return nil, err
			}
			levels[level] = struct{}{}
		}
	}
	if actual != len(expected) {
		return nil, rawPatchError("/inbounds", "managed inbound membership changed", nil)
	}
	return levels, nil
}

func validateRawPatchPolicyStats(final map[string]any, userLevels map[uint32]struct{}) error {
	if _, err := rawPatchRequiredObject(final, "stats", ""); err != nil {
		return err
	}
	policy, err := rawPatchRequiredObject(final, "policy", "")
	if err != nil {
		return err
	}
	system, err := rawPatchRequiredObject(policy, "system", "/policy")
	if err != nil {
		return err
	}
	for _, field := range []string{"statsInboundUplink", "statsInboundDownlink", "statsOutboundUplink", "statsOutboundDownlink"} {
		if err := rawPatchRequiredTrue(system, field, "/policy/system"); err != nil {
			return err
		}
	}
	levels, err := rawPatchRequiredObject(policy, "levels", "/policy")
	if err != nil {
		return err
	}
	requiredLevels := make(map[uint32]struct{}, len(userLevels)+1)
	requiredLevels[0] = struct{}{}
	for level := range userLevels {
		requiredLevels[level] = struct{}{}
	}
	parsedLevels := make(map[uint32]map[string]any, len(levels))
	for key, value := range levels {
		level, parseErr := strconv.ParseUint(key, 10, 32)
		if parseErr != nil {
			return rawPatchError("/policy/levels/"+key, "policy level is invalid", parseErr)
		}
		levelObject, ok := rawPatchObject(value)
		if !ok {
			return rawPatchError("/policy/levels/"+key, "policy level is not an object", nil)
		}
		if _, exists := parsedLevels[uint32(level)]; exists {
			return rawPatchError("/policy/levels/"+key, "policy level is duplicated", nil)
		}
		parsedLevels[uint32(level)] = levelObject
	}
	for level := range requiredLevels {
		levelObject, ok := parsedLevels[level]
		if !ok {
			return rawPatchError("/policy/levels/"+strconv.FormatUint(uint64(level), 10), "required user statistics level is missing", nil)
		}
		for _, field := range []string{"statsUserUplink", "statsUserDownlink", "statsUserOnline"} {
			if err := rawPatchRequiredTrue(levelObject, field, "/policy/levels/"+strconv.FormatUint(uint64(level), 10)); err != nil {
				return err
			}
		}
	}
	return nil
}

func rawPatchEffectiveUsers(settings map[string]any, path string) ([]any, string, error) {
	clients, exists, err := rawPatchCheckedField(settings, "clients", path)
	if err != nil {
		return nil, "", err
	}
	if exists && clients != nil {
		users, err := rawPatchArrayValue(clients, path+"/clients")
		return users, "clients", err
	}
	users, exists, err := rawPatchCheckedField(settings, "users", path)
	if err != nil {
		return nil, "", err
	}
	if !exists || users == nil {
		return []any{}, "clients", nil
	}
	values, err := rawPatchArrayValue(users, path+"/users")
	return values, "users", err
}

func rawPatchSupportedProtocol(protocol string) bool {
	return protocol == "vless" || protocol == "hysteria"
}

func rawPatchCredential(user map[string]any, protocol, path string) (string, error) {
	return rawPatchRequiredString(user, rawPatchCredentialField(protocol), path)
}

func rawPatchCredentialField(protocol string) string {
	if protocol == "hysteria" {
		return "auth"
	}
	return "id"
}

func rawPatchUserLevel(user map[string]any, path string) (uint32, error) {
	value, exists, err := rawPatchCheckedField(user, "level", path)
	if err != nil {
		return 0, err
	}
	if !exists || value == nil {
		return 0, nil
	}
	level, ok := rawPatchUintValue(value)
	if !ok {
		return 0, rawPatchError(path+"/level", "user level is not a uint32", nil)
	}
	return uint32(level), nil
}

func rawPatchRequiredTrue(object map[string]any, field, path string) error {
	value, exists, err := rawPatchCheckedField(object, field, path)
	if err != nil {
		return err
	}
	if !exists {
		return rawPatchError(path+"/"+field, "required statistics flag is missing", nil)
	}
	if enabled, ok := value.(bool); !ok || !enabled {
		return rawPatchError(path+"/"+field, "required statistics flag is disabled", nil)
	}
	return nil
}

func rawPatchRequiredString(object map[string]any, field, path string) (string, error) {
	value, exists, err := rawPatchCheckedField(object, field, path)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", rawPatchError(rawPatchFieldPath(path, field), "required string field is missing", nil)
	}
	result, ok := value.(string)
	if !ok {
		return "", rawPatchError(rawPatchFieldPath(path, field), "required string field is invalid", nil)
	}
	return result, nil
}

func rawPatchRequiredObject(object map[string]any, field, path string) (map[string]any, error) {
	value, exists, err := rawPatchCheckedField(object, field, path)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, rawPatchError(rawPatchFieldPath(path, field), "required object is missing", nil)
	}
	result, ok := rawPatchObject(value)
	if !ok {
		return nil, rawPatchError(rawPatchFieldPath(path, field), "required object is invalid", nil)
	}
	return result, nil
}

func rawPatchRequiredArray(object map[string]any, field, path string) ([]any, error) {
	value, exists, err := rawPatchCheckedField(object, field, path)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, rawPatchError(rawPatchFieldPath(path, field), "required array is missing", nil)
	}
	return rawPatchArrayValue(value, rawPatchFieldPath(path, field))
}

func rawPatchArrayValue(value any, path string) ([]any, error) {
	switch values := value.(type) {
	case []any:
		return values, nil
	case []map[string]any:
		result := make([]any, len(values))
		for index := range values {
			result[index] = values[index]
		}
		return result, nil
	default:
		return nil, rawPatchError(path, "required array is invalid", nil)
	}
}

func rawPatchRequiredUint(object map[string]any, field, path string) (uint64, error) {
	value, exists, err := rawPatchCheckedField(object, field, path)
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, rawPatchError(rawPatchFieldPath(path, field), "required integer field is missing", nil)
	}
	result, ok := rawPatchUintValue(value)
	if !ok {
		return 0, rawPatchError(rawPatchFieldPath(path, field), "required integer field is invalid", nil)
	}
	return result, nil
}

func rawPatchUintValue(value any) (uint64, bool) {
	var text string
	switch value := value.(type) {
	case json.Number:
		text = value.String()
	case int:
		if value < 0 {
			return 0, false
		}
		return uint64(value), true
	default:
		return 0, false
	}
	if text == "" || strings.ContainsAny(text, ".eE") {
		return 0, false
	}
	result, err := strconv.ParseUint(text, 10, 32)
	return result, err == nil
}

func rawPatchObject(value any) (map[string]any, bool) {
	object, ok := value.(map[string]any)
	return object, ok
}

func rawPatchCheckedField(object map[string]any, field, path string) (any, bool, error) {
	keys := make([]string, 0, 1)
	for key := range object {
		if strings.EqualFold(key, field) {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return nil, false, nil
	}
	sort.Strings(keys)
	if len(keys) > 1 {
		return nil, false, rawPatchError(rawPatchFieldPath(path, keys[1]), "duplicate case-insensitive field", nil)
	}
	return object[keys[0]], true, nil
}

func rawPatchExactKeys(object map[string]any, path string, allowed ...string) error {
	allowedFields := make(map[string]struct{}, len(allowed))
	for _, field := range allowed {
		allowedFields[strings.ToLower(field)] = struct{}{}
	}
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	seen := make(map[string]string, len(keys))
	for _, key := range keys {
		folded := strings.ToLower(key)
		if _, ok := allowedFields[folded]; !ok {
			return rawPatchError(rawPatchFieldPath(path, key), "reserved fragment field is not allowed", nil)
		}
		if _, exists := seen[folded]; exists {
			return rawPatchError(rawPatchFieldPath(path, key), "duplicate case-insensitive field", nil)
		}
		seen[folded] = key
	}
	return nil
}

func rawPatchError(path, message string, cause error) *derr.DomainError {
	err := derr.New(CodeApplyRawPatch, message).
		WithOp(applyRawPatchOperation).
		WithContext("path", path)
	if cause != nil {
		err = err.WithWrap(cause)
	}
	return err
}

func rawPatchIndexPath(path string, index int) string {
	return fmt.Sprintf("%s/%d", path, index)
}

func rawPatchFieldPath(path, field string) string {
	return path + "/" + field
}

// Relay-owned objects are immutable to raw patches. Other business objects keep
// the original advanced-patch contract. Rules are checked in actual Core order.
func validateRelayPatch(final map[string]any, config RawPatchConfig) error {
	if len(config.Relays) == 0 {
		return nil
	}
	base, err := canonicalJSONTree(config.JSON.(map[string]any))
	if err != nil {
		return rawPatchError("/", "relay source is invalid", err)
	}
	find := func(root map[string]any, field, tag string) (map[string]any, string, error) {
		values, err := rawPatchRequiredArray(root, field, "")
		if err != nil {
			return nil, "", err
		}
		var found map[string]any
		path := "/" + field
		for i, value := range values {
			object, ok := rawPatchObject(value)
			if !ok {
				return nil, path, rawPatchError(rawPatchIndexPath(path, i), "relay object is invalid", nil)
			}
			value, exists, err := rawPatchCheckedField(object, "tag", rawPatchIndexPath(path, i))
			if err != nil {
				return nil, path, err
			}
			if exists && value == tag {
				if found != nil {
					return nil, path, rawPatchError(path, "relay object tag is duplicated", nil)
				}
				found, path = object, rawPatchIndexPath("/"+field, i)
			}
		}
		if found == nil {
			return nil, path, rawPatchError(path, "relay owned object is missing", nil)
		}
		return found, path, nil
	}
	tags := map[string]string{}
	for _, binding := range config.Inbounds.InboundBindings {
		tags[binding.InboundID] = binding.Tag
	}
	outboundTags := map[string]string{}
	for _, relay := range config.Relays {
		// Stable IDs are resolved through the compiler's model. Owned tags are
		// recorded by the trusted reader, never inferred from naming prefixes.
		outboundTags[relay.OutboundID] = relay.OutboundTag
		if relay.Role == "landing" {
			tags[relay.InboundID] = relay.InboundTag
		}
	}
	for _, relay := range config.Relays {
		for _, object := range []struct{ field, tag string }{{"outbounds", outboundTags[relay.OutboundID]}} {
			expected, _, err := find(base, object.field, object.tag)
			if err != nil {
				return err
			}
			actual, path, err := find(final, object.field, object.tag)
			if err != nil {
				return err
			}
			if !reflect.DeepEqual(expected, actual) {
				return rawPatchError(path, "relay owned outbound changed", nil)
			}
		}
		ids := relay.SourceInboundIDs
		if relay.Role == "landing" {
			ids = []string{relay.InboundID}
			expected, _, err := find(base, "inbounds", relay.InboundTag)
			if err != nil {
				return err
			}
			actual, path, err := find(final, "inbounds", relay.InboundTag)
			if err != nil {
				return err
			}
			if !reflect.DeepEqual(expected, actual) {
				return rawPatchError(path, "relay owned inbound changed", nil)
			}
		}
		routing, err := rawPatchRequiredObject(final, "routing", "")
		if err != nil {
			return err
		}
		rules, err := rawPatchRequiredArray(routing, "rules", "/routing")
		if err != nil {
			return err
		}
		for _, id := range ids {
			tag := tags[id]
			matched := false
			for i, value := range rules {
				path := rawPatchIndexPath("/routing/rules", i)
				rule, ok := rawPatchObject(value)
				if !ok {
					return rawPatchError(path, "relay routing rule is invalid", nil)
				}
				scoped, exists, err := rawPatchCheckedField(rule, "inboundTag", path)
				if err != nil {
					return err
				}
				mayMatch := !exists || scoped == nil
				selectsInbound := false
				if exists && scoped != nil {
					values, err := rawPatchArrayValue(scoped, path+"/inboundTag")
					if err != nil {
						return err
					}
					mayMatch = len(values) == 0
					for _, v := range values {
						if v == tag {
							mayMatch = true
							selectsInbound = true
						}
					}
				}
				if !mayMatch {
					continue
				}
				// Three fields alone do not prove full entry coverage: the
				// third field could be a domain/port/IP condition. Require
				// the selected inbound, type and owned outbound exactly.
				if !selectsInbound || len(rule) != 3 || rule["type"] != "field" || rule["outboundTag"] != outboundTags[relay.OutboundID] {
					return rawPatchError(path, "rule precedes or changes the managed relay route", nil)
				}
				matched = true
				break
			}
			if !matched {
				return rawPatchError("/routing/rules", "managed relay route is missing", nil)
			}
		}
	}
	return nil
}
