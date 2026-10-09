package export

import (
	"encoding/json"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// StreamConfig gives method priority over network and defaults an absent
// network to RAW. Canonical URI names avoid the client's unknown-network fallback.
func vlessNetwork(stream map[string]any) (string, string) {
	field := "network"
	value := stream[field]
	if stream["method"] != nil {
		field, value = "method", stream["method"]
	}
	if value == nil {
		return "tcp", field
	}
	switch strings.ToLower(text(value)) {
	case "raw", "tcp":
		return "tcp", field
	case "ws", "websocket":
		return "ws", field
	case "grpc":
		return "grpc", field
	case "xhttp", "splithttp":
		return "xhttp", field
	}
	return "", field
}

func transportString(q url.Values, name string, value any, path string) *Reason {
	if value == nil {
		return nil
	}
	s, ok := value.(string)
	if !ok || strings.TrimSpace(s) != s {
		return unsupported(path)
	}
	if s != "" {
		q.Set(name, s)
	}
	return nil
}

func unknownTransportFields(m map[string]any, path string, allowed ...string) *Reason {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !contains(allowed, k) && nonempty(m[k]) {
			return unsupported(path + "." + k)
		}
	}
	return nil
}

func vlessTransport(e PreparedEndpoint, stream map[string]any, network string, q url.Values) *Reason {
	path := e.Path + ".streamSettings"
	switch network {
	case "ws":
		path += ".wsSettings"
		ws := object(stream["wsSettings"])
		if stream["wsSettings"] != nil && ws == nil {
			return unsupported(path)
		}
		if reason := rejectFields(ws, path, "acceptProxyProtocol"); reason != nil {
			return reason
		}
		if reason := unknownTransportFields(ws, path, "host", "path", "headers", "acceptProxyProtocol", "heartbeatPeriod"); reason != nil {
			return reason
		}
		host, hostPath := ws["host"], path+".host"
		headers := object(ws["headers"])
		if ws["headers"] != nil && headers == nil {
			return unsupported(path + ".headers")
		}
		keys := make([]string, 0, len(headers))
		for k := range headers {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if strings.EqualFold(k, "Host") {
				if host == nil || host == "" {
					host, hostPath = headers[k], path+".headers."+k
				}
			} else if nonempty(headers[k]) {
				return unsupported(path + ".headers." + k)
			}
		}
		if reason := transportString(q, "host", host, hostPath); reason != nil {
			return reason
		}
		return transportString(q, "path", ws["path"], path+".path")
	case "grpc":
		path += ".grpcSettings"
		grpc := object(stream["grpcSettings"])
		if stream["grpcSettings"] != nil && grpc == nil {
			return unsupported(path)
		}
		if reason := unknownTransportFields(grpc, path, "serviceName", "authority", "multiMode", "idle_timeout", "health_check_timeout", "permit_without_stream", "initial_windows_size", "user_agent"); reason != nil {
			return reason
		}
		for _, field := range []struct{ source, query string }{{"serviceName", "serviceName"}, {"authority", "authority"}} {
			if reason := transportString(q, field.query, grpc[field.source], path+"."+field.source); reason != nil {
				return reason
			}
		}
		multi, ok := grpc["multiMode"].(bool)
		if grpc["multiMode"] != nil && !ok {
			return unsupported(path + ".multiMode")
		}
		q.Set("mode", "gun")
		if multi {
			q.Set("mode", "multi")
		}
	case "xhttp":
		field := "xhttpSettings"
		if stream[field] == nil {
			field = "splithttpSettings"
		}
		path += "." + field
		xhttp := object(stream[field])
		if stream[field] != nil && xhttp == nil {
			return unsupported(path)
		}
		for _, k := range []string{"host", "path", "mode"} {
			if reason := transportString(q, k, xhttp[k], path+"."+k); reason != nil {
				return reason
			}
		}
		mode := q.Get("mode")
		if mode == "" {
			mode = "auto"
		}
		if !contains([]string{"auto", "packet-up", "stream-up", "stream-one"}, mode) {
			return unsupported(path + ".mode")
		}
		q.Set("mode", mode)
		effective := xhttp
		if extra, present := xhttp["extra"]; present {
			path += ".extra"
			effective = object(extra)
			if extra != nil && effective == nil {
				return unsupported(path)
			}
		}
		return xhttpExtra(effective, path, mode, q)
	}
	return nil
}

var xhttpStrings = []string{"xPaddingKey", "xPaddingHeader", "xPaddingPlacement", "xPaddingMethod", "uplinkHTTPMethod", "sessionIDPlacement", "sessionIDKey", "sessionIDTable", "seqPlacement", "seqKey", "uplinkDataPlacement", "uplinkDataKey"}
var xhttpRanges = []string{"xPaddingBytes", "sessionIDLength", "uplinkChunkSize", "scMaxEachPostBytes", "scMinPostsIntervalMs", "scStreamUpServerSecs"}
var xmuxRanges = []string{"maxConcurrency", "maxConnections", "cMaxReuseTimes", "hMaxRequestTimes", "hMaxReusableSecs"}

// Keep JSON numbers lossless. Range strings are passed to the same Core parser
// on both sides; no float64 conversion or normalization changes authored values.
func rangeValue(v any) bool {
	if s, ok := v.(string); ok {
		if s == "" {
			return true
		}
		if _, err := strconv.ParseInt(s, 10, 32); err == nil {
			return true
		}
		pos := strings.Index(s[1:], "-") + 1
		if pos > 0 {
			_, a := strconv.ParseInt(s[:pos], 10, 32)
			_, b := strconv.ParseInt(s[pos+1:], 10, 32)
			return a == nil && b == nil
		}
		return false
	}
	return intValue(v, 32)
}

func intValue(v any, bits int) bool {
	b, err := json.Marshal(v)
	if err != nil {
		return false
	}
	_, err = strconv.ParseInt(string(b), 10, bits)
	return err == nil
}

func xhttpExtra(m map[string]any, path, mode string, q url.Values) *Reason {
	// Core builds every non-nil download stream, including an empty object.
	if m["downloadSettings"] != nil {
		return unsupported(path + ".downloadSettings")
	}
	allowed := append([]string{"host", "path", "mode", "xmux", "xPaddingObfsMode", "noGRPCHeader", "noSSEHeader", "scMaxBufferedPosts", "serverMaxHeaderBytes"}, xhttpStrings...)
	allowed = append(allowed, xhttpRanges...)
	if reason := unknownTransportFields(m, path, allowed...); reason != nil {
		return reason
	}
	for _, rule := range []struct {
		field  string
		values []string
	}{
		{"xPaddingPlacement", []string{"", "cookie", "header", "query", "queryInHeader"}},
		{"xPaddingMethod", []string{"", "repeat-x", "tokenish"}},
		{"sessionIDPlacement", []string{"", "path", "cookie", "header", "query"}},
		{"seqPlacement", []string{"", "path", "cookie", "header", "query"}},
		{"uplinkDataPlacement", []string{"", "auto", "body", "cookie", "header"}},
	} {
		if v := m[rule.field]; v != nil && !contains(rule.values, text(v)) {
			return unsupported(path + "." + rule.field)
		}
	}
	if mode != "packet-up" {
		if v := text(m["uplinkDataPlacement"]); v == "cookie" || v == "header" {
			return unsupported(path + ".uplinkDataPlacement")
		}
		if strings.ToUpper(text(m["uplinkHTTPMethod"])) == "GET" {
			return unsupported(path + ".uplinkHTTPMethod")
		}
	}
	extra := map[string]any{}
	for _, k := range allowed {
		v, present := m[k]
		if !present || k == "host" || k == "path" || k == "mode" {
			continue
		}
		valid := v == nil
		switch {
		case contains(xhttpStrings, k):
			_, ok := v.(string)
			valid = valid || ok
		case contains(xhttpRanges, k):
			valid = valid || rangeValue(v)
		case k == "xPaddingObfsMode" || k == "noGRPCHeader" || k == "noSSEHeader":
			_, ok := v.(bool)
			valid = valid || ok
		case k == "scMaxBufferedPosts":
			valid = valid || intValue(v, 64)
		case k == "serverMaxHeaderBytes":
			valid = valid || intValue(v, 32)
		case k == "xmux":
			xmux := object(v)
			valid = valid || xmux != nil
			if reason := unknownTransportFields(xmux, path+".xmux", append(xmuxRanges, "hKeepAlivePeriod")...); reason != nil {
				return reason
			}
			projected := map[string]any{}
			for name, value := range xmux {
				if value != nil && (contains(xmuxRanges, name) && !rangeValue(value) || name == "hKeepAlivePeriod" && !intValue(value, 64)) {
					return unsupported(path + ".xmux." + name)
				}
				if contains(xmuxRanges, name) || name == "hKeepAlivePeriod" {
					projected[name] = value
				}
			}
			if xmux != nil {
				v = projected
			}
		}
		if !valid {
			return unsupported(path + "." + k)
		}
		extra[k] = v
	}
	if len(extra) > 0 {
		b, err := json.Marshal(extra)
		if err != nil {
			return unsupported(path)
		}
		q.Set("extra", string(b))
	}
	return nil
}
