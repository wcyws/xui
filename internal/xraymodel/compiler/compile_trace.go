package compiler

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

const (
	// CodeBuildCompileTrace identifies a final JSON object that cannot be
	// located from the supplied resolved IR.
	CodeBuildCompileTrace derr.Code = "xray.compiler.compile_trace_invalid"

	buildCompileTraceOperation = "compiler.BuildCompileTrace"
)

// ErrBuildCompileTrace matches errors returned by BuildCompileTrace.
var ErrBuildCompileTrace = derr.New(CodeBuildCompileTrace, "compile trace construction failed")

// TraceMap maps an IR object kind and stable ID to its final JSON pointers.
// A client may have one pointer for each inbound to which it is bound.
type TraceMap map[string]map[string][]string

type traceJSONObject struct {
	value map[string]any
	path  string
}

// BuildCompileTrace locates resolved IR objects in the final Xray JSON. It
// never recompiles or mutates either input: tags and Core protocols locate
// inbounds/outbounds, while protocol credentials locate clients inside the
// matched inbound's effective clients/users array.
func BuildCompileTrace(node ir.NodeIR, config map[string]any) (TraceMap, error) {
	if config == nil {
		return nil, compileTraceError("node", node.NodeID, "/", "final configuration is missing")
	}

	trace := TraceMap{
		"node":     make(map[string][]string),
		"inbound":  make(map[string][]string),
		"outbound": make(map[string][]string),
		"client":   make(map[string][]string),
	}
	if node.NodeID != "" {
		trace["node"][node.NodeID] = []string{""}
	}

	var inbounds []traceJSONObject
	var outbounds []traceJSONObject
	var err error
	if len(node.Inbounds) > 0 {
		inbounds, err = traceJSONObjects(config, "inbounds", "inbound", node.Inbounds[0].ID)
		if err != nil {
			return nil, err
		}
	}
	if len(node.Outbounds) > 0 {
		outbounds, err = traceJSONObjects(config, "outbounds", "outbound", node.Outbounds[0].ID)
		if err != nil {
			return nil, err
		}
	}

	seenInboundIDs := make(map[string]struct{}, len(node.Inbounds))
	for index := range node.Inbounds {
		input := node.Inbounds[index]
		if input.ID == "" {
			return nil, compileTraceError("inbound", input.ID, "/inbounds", "inbound ID is missing")
		}
		if _, exists := seenInboundIDs[input.ID]; exists {
			return nil, compileTraceError("inbound", input.ID, "/inbounds", "inbound ID is ambiguous")
		}
		seenInboundIDs[input.ID] = struct{}{}

		protocol, ok := traceInboundProtocol(input.Protocol)
		if !ok {
			return nil, compileTraceError("inbound", input.ID, "/inbounds", "inbound protocol is unsupported")
		}
		if input.Tag == "" {
			return nil, compileTraceError("inbound", input.ID, "/inbounds", "inbound tag is missing")
		}
		object, err := findTraceObject(inbounds, input.Tag, protocol, "inbound", input.ID, "/inbounds")
		if err != nil {
			return nil, err
		}
		trace["inbound"][input.ID] = []string{object.path}

		if len(input.Clients) == 0 {
			continue
		}
		settings, err := traceSettings(object, input.ID)
		if err != nil {
			return nil, err
		}
		clients, clientField, err := traceEffectiveClients(settings, object.path, input.ID)
		if err != nil {
			return nil, err
		}
		for clientIndex := range input.Clients {
			client := input.Clients[clientIndex]
			if client.ID == "" {
				return nil, compileTraceError("client", client.ID, object.path+"/settings/"+clientField, "client ID is missing")
			}
			credential, err := traceClientCredential(input.Protocol, client)
			if err != nil {
				return nil, compileTraceError("client", client.ID, object.path+"/settings/"+clientField, "client identity is missing")
			}
			matches := findTraceClients(clients, input.Protocol, credential)
			if len(matches) == 0 {
				return nil, compileTraceError("client", client.ID, object.path+"/settings/"+clientField, "client is missing from final configuration")
			}
			if len(matches) > 1 {
				return nil, compileTraceError("client", client.ID, matches[1].path, "client identity is ambiguous in final configuration")
			}
			trace["client"][client.ID] = appendTracePath(trace["client"][client.ID], matches[0].path)
		}
	}

	seenOutboundIDs := make(map[string]struct{}, len(node.Outbounds))
	for index := range node.Outbounds {
		input := node.Outbounds[index]
		if input.ID == "" {
			return nil, compileTraceError("outbound", input.ID, "/outbounds", "outbound ID is missing")
		}
		if _, exists := seenOutboundIDs[input.ID]; exists {
			return nil, compileTraceError("outbound", input.ID, "/outbounds", "outbound ID is ambiguous")
		}
		seenOutboundIDs[input.ID] = struct{}{}
		if input.Tag == "" {
			return nil, compileTraceError("outbound", input.ID, "/outbounds", "outbound tag is missing")
		}
		protocol, ok := traceCoreProtocol(input.Protocol)
		if !ok {
			return nil, compileTraceError("outbound", input.ID, "/outbounds", "outbound protocol is missing")
		}
		object, err := findTraceObject(outbounds, input.Tag, protocol, "outbound", input.ID, "/outbounds")
		if err != nil {
			return nil, err
		}
		trace["outbound"][input.ID] = []string{object.path}
	}

	return trace, nil
}

func traceJSONObjects(config map[string]any, field, objectType, objectID string) ([]traceJSONObject, error) {
	value, exists := config[field]
	if !exists || value == nil {
		return nil, compileTraceError(objectType, objectID, "/"+field, "final object array is missing")
	}

	objects := make([]traceJSONObject, 0)
	switch values := value.(type) {
	case []any:
		objects = make([]traceJSONObject, 0, len(values))
		for index := range values {
			object, ok := values[index].(map[string]any)
			if !ok {
				return nil, compileTraceError(objectType, objectID, traceArrayPath(field, index), "final object is invalid")
			}
			objects = append(objects, traceJSONObject{value: object, path: traceArrayPath(field, index)})
		}
	case []map[string]any:
		objects = make([]traceJSONObject, 0, len(values))
		for index := range values {
			objects = append(objects, traceJSONObject{value: values[index], path: traceArrayPath(field, index)})
		}
	default:
		return nil, compileTraceError(objectType, objectID, "/"+field, "final object array is invalid")
	}
	return objects, nil
}

func findTraceObject(objects []traceJSONObject, tag, protocol, objectType, objectID, missingPath string) (traceJSONObject, error) {
	matches := make([]traceJSONObject, 0, 1)
	for _, object := range objects {
		objectTag, tagOK := object.value["tag"].(string)
		objectProtocol, protocolOK := object.value["protocol"].(string)
		if tagOK && protocolOK && objectTag == tag && objectProtocol == protocol {
			matches = append(matches, object)
		}
	}
	if len(matches) == 0 {
		return traceJSONObject{}, compileTraceError(objectType, objectID, missingPath, "final object is missing")
	}
	if len(matches) > 1 {
		return traceJSONObject{}, compileTraceError(objectType, objectID, matches[1].path, "final object is ambiguous")
	}
	return matches[0], nil
}

func traceSettings(object traceJSONObject, inboundID string) (map[string]any, error) {
	value, exists := object.value["settings"]
	if !exists || value == nil {
		return nil, compileTraceError("inbound", inboundID, object.path+"/settings", "final inbound settings are missing")
	}
	settings, ok := value.(map[string]any)
	if !ok {
		return nil, compileTraceError("inbound", inboundID, object.path+"/settings", "final inbound settings are invalid")
	}
	return settings, nil
}

func traceEffectiveClients(settings map[string]any, inboundPath, inboundID string) ([]traceJSONObject, string, error) {
	if value, exists := settings["clients"]; exists && value != nil {
		objects, err := traceNestedJSONObjects(value, inboundPath+"/settings/clients", inboundID)
		return objects, "clients", err
	}
	if value, exists := settings["users"]; exists && value != nil {
		objects, err := traceNestedJSONObjects(value, inboundPath+"/settings/users", inboundID)
		return objects, "users", err
	}
	return nil, "clients", nil
}

func traceNestedJSONObjects(value any, path, inboundID string) ([]traceJSONObject, error) {
	objects := make([]traceJSONObject, 0)
	switch values := value.(type) {
	case []any:
		objects = make([]traceJSONObject, 0, len(values))
		for index := range values {
			object, ok := values[index].(map[string]any)
			if !ok {
				return nil, compileTraceError("client", inboundID, traceIndexPath(path, index), "final client is invalid")
			}
			objects = append(objects, traceJSONObject{value: object, path: traceIndexPath(path, index)})
		}
	case []map[string]any:
		objects = make([]traceJSONObject, 0, len(values))
		for index := range values {
			objects = append(objects, traceJSONObject{value: values[index], path: traceIndexPath(path, index)})
		}
	default:
		return nil, compileTraceError("client", inboundID, path, "final client array is invalid")
	}
	return objects, nil
}

func findTraceClients(objects []traceJSONObject, protocol ir.ProtocolKind, credential string) []traceJSONObject {
	field := "id"
	caseInsensitive := true
	if protocol == ir.ProtocolHysteria2 {
		field = "auth"
		caseInsensitive = false
	}

	matches := make([]traceJSONObject, 0, 1)
	for _, object := range objects {
		value, ok := object.value[field].(string)
		if !ok {
			continue
		}
		if caseInsensitive && strings.EqualFold(value, credential) || !caseInsensitive && value == credential {
			matches = append(matches, object)
		}
	}
	return matches
}

func traceClientCredential(protocol ir.ProtocolKind, client ir.GlobalClient) (string, error) {
	fields := map[string]json.RawMessage{}
	if len(client.Identity) == 0 || json.Unmarshal(client.Identity, &fields) != nil || fields == nil {
		return "", fmt.Errorf("identity is invalid")
	}
	field := "uuid"
	if protocol == ir.ProtocolHysteria2 {
		field = "hy2_auth"
	}
	value, exists := fields[field]
	if !exists {
		return "", fmt.Errorf("identity field is missing")
	}
	var credential string
	if json.Unmarshal(value, &credential) != nil || credential == "" {
		return "", fmt.Errorf("identity field is invalid")
	}
	return credential, nil
}

func traceInboundProtocol(protocol ir.ProtocolKind) (string, bool) {
	switch protocol {
	case ir.ProtocolVLESS:
		return "vless", true
	case ir.ProtocolHysteria2:
		return "hysteria", true
	default:
		return "", false
	}
}

func traceCoreProtocol(protocol ir.ProtocolKind) (string, bool) {
	if protocol == "" {
		return "", false
	}
	if protocol == ir.ProtocolHysteria2 {
		return "hysteria", true
	}
	return string(protocol), true
}

func appendTracePath(paths []string, path string) []string {
	for _, existing := range paths {
		if existing == path {
			return paths
		}
	}
	return append(paths, path)
}

func compileTraceError(objectType, objectID, path, message string) *derr.DomainError {
	return derr.New(CodeBuildCompileTrace, message).
		WithOp(buildCompileTraceOperation).
		WithContext("object_type", objectType, "object_id", objectID, "path", path)
}

func traceArrayPath(field string, index int) string {
	return "/" + tracePointerToken(field) + "/" + strconv.Itoa(index)
}

func traceIndexPath(path string, index int) string {
	return path + "/" + strconv.Itoa(index)
}

func tracePointerToken(value string) string {
	value = strings.ReplaceAll(value, "~", "~0")
	return strings.ReplaceAll(value, "/", "~1")
}
