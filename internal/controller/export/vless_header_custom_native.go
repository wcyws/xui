package export

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func isVLESSHeaderCustom(e PreparedEndpoint) bool {
	if e.Row.Protocol != "vless" {
		return false
	}
	for _, value := range array(object(object(e.Final["streamSettings"])["finalmask"])["tcp"]) {
		if text(object(value)["type"]) == "header-custom" {
			return true
		}
	}
	return false
}

func exportVLESSHeaderCustom(e PreparedEndpoint, localSOCKSPort int) (ExportResult, error) {
	result := ExportResult{Rows: []Row{e.Row}}
	encryption, network, reason := vlessProtocolParameters(e)
	stream := object(e.Final["streamSettings"])
	mask := object(stream["finalmask"])
	path := e.Path + ".streamSettings.finalmask"
	if reason == nil {
		_, reason = headerFields(mask, path, "tcp", "udp", "quicParams")
	}
	if reason == nil {
		reason = rejectFields(mask, path, "udp", "quicParams")
	}
	tcp := array(mask["tcp"])
	if reason == nil {
		if len(tcp) != 1 {
			reason = unsupported(path + ".tcp")
		} else {
			var item map[string]any
			item, reason = headerFields(tcp[0], path+".tcp[0]", "type", "settings")
			if reason == nil {
				reason = validateHeaderCustom(item["settings"], path+".tcp[0].settings")
			}
		}
	}
	if reason == nil && network == "xhttp" && text(stream["security"]) == "tls" {
		alpn := array(object(stream["tlsSettings"])["alpn"])
		if len(alpn) == 1 && text(alpn[0]) == "h3" {
			reason = unsupported(e.Path + ".streamSettings.tlsSettings.alpn")
		}
	}
	row := &result.Rows[0]
	if reason != nil {
		row.Reasons = append(row.Reasons, *reason)
		if row.Status == "exportable" {
			row.Status = "unsupported"
		}
		return result, nil
	}
	q, reason, err := vlessClientQuery(e, encryption, network)
	if err != nil {
		return ExportResult{}, err
	}
	if reason != nil {
		row.Reasons = append(row.Reasons, *reason)
		if row.Status == "exportable" {
			row.Status = "unsupported"
			if reason.Code != "unsupported_parameter" {
				row.Status = "blocked"
			}
		}
		return result, nil
	}
	if row.Status != "exportable" {
		return result, nil
	}
	row.Reasons = append(row.Reasons, Reason{Code: "standard_uri_unavailable", Path: path + ".tcp[0].type", Message: "Header-custom requires the Xray client JSON file; a standard VLESS URI cannot represent this TCP mask"})
	settings, projected := xrayClientParameters("vless", text(e.Member["id"]), e.Selection.Advertised.Host, e.Selection.Advertised.Port, q)
	projected["finalmask"] = map[string]any{"tcp": tcp}
	return encodeXrayClient(result, localSOCKSPort, "vless", settings, projected)
}

// Parsing, operation types/bounds and byte widths below are adapted from
// XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c:
// infra/conf/transport_finalmask.go (PraseByteSlice, HeaderCustomTCP.Build,
// validateCustomItemSpec, buildCustomTransform/Arg), infra/conf/common.go
// (Int32Range), transport/internet/finalmask/header/custom/evaluator.go
// (evaluateExpr, measureExpr and their helpers), tcp.go (sequence order).
// Upstream is MPL-2.0: https://mozilla.org/MPL/2.0/ .
// This adapter retains only type/length and pure uint64 constant facts. It
// never produces transform/random/capture byte contents or rewrites settings.
type headerValue struct {
	bytes       bool
	size        uint64
	known       bool // scalar value or byte length, never an invented zero
	u64         uint64
	literal     bool
	measurable  bool
	measurePath string
}

var headerName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func headerFields(value any, path string, allowed ...string) (map[string]any, *Reason) {
	if value == nil {
		return map[string]any{}, nil
	}
	m, ok := value.(map[string]any)
	if !ok {
		return nil, unsupported(path)
	}
	keys := make([]string, 0, len(m))
	for key := range m {
		if !contains(allowed, key) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	if len(keys) != 0 {
		return nil, unsupported(path + "." + keys[0])
	}
	return m, nil
}

func headerString(v any) (string, bool) {
	if v == nil {
		return "", true
	}
	s, ok := v.(string)
	return s, ok
}

func headerUint(v any) (uint64, bool) {
	// The production final tree uses json.Number. Floats have already lost
	// provenance/precision and must not be narrowed back into a uint64.
	switch v.(type) {
	case float64, float32, nil:
		return 0, false
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return 0, false
	}
	n, err := strconv.ParseUint(string(raw), 10, 64)
	return n, err == nil
}

func headerPacket(value any, present bool, typ, path string) (uint64, *Reason) {
	var raw []byte
	if present {
		raw, _ = json.Marshal(value)
	}
	var b []byte
	var err error
	switch strings.ToLower(typ) {
	case "", "array":
		if len(raw) != 0 {
			err = json.Unmarshal(raw, &b)
		}
	case "str", "hex", "base64":
		var s string
		err = json.Unmarshal(raw, &s)
		if err == nil {
			switch strings.ToLower(typ) {
			case "str":
				return uint64(len(s)), nil
			case "hex":
				b, err = hex.DecodeString(s)
			case "base64":
				b, err = base64.StdEncoding.DecodeString(s)
			}
		}
	default:
		return 0, unsupported(path[:strings.LastIndex(path, ".")] + ".type")
	}
	if err != nil {
		return 0, unsupported(path)
	}
	return uint64(len(b)), nil
}

func headerRange(value any) (int32, int32, bool) {
	// Match Int32Range's actual string parser and int32 endpoints, including
	// empty/null -> zero and descending ranges. These are not uint64 operands.
	var left, right int32
	if s, ok := value.(string); ok || value == nil {
		parse := func(s string) (int, error) {
			if s == "" {
				return 0, nil
			}
			return strconv.Atoi(s)
		}
		a, err := parse(s)
		b := a
		if err != nil {
			var pair []string
			if strings.HasPrefix(s, "-") {
				parts := strings.SplitN(s, "-", 3)
				if len(parts) == 3 {
					pair = []string{parts[0] + "-" + parts[1], parts[2]}
				}
			} else {
				pair = strings.SplitN(s, "-", 2)
			}
			if len(pair) != 2 {
				return 0, 0, false
			}
			a, err = strconv.Atoi(pair[0])
			var err2 error
			b, err2 = strconv.Atoi(pair[1])
			if err != nil || err2 != nil {
				return 0, 0, false
			}
		}
		left, right = int32(a), int32(b)
	} else {
		raw, err := json.Marshal(value)
		if err != nil || json.Unmarshal(raw, &left) != nil {
			return 0, 0, false
		}
		right = left
	}
	if left > right {
		left, right = right, left
	}
	return left, right, true
}

func validateHeaderCustom(value any, path string) *Reason {
	m, reason := headerFields(value, path, "clients", "servers", "errors")
	if reason != nil {
		return reason
	}
	sequences := map[string][]any{}
	for _, name := range []string{"clients", "servers", "errors"} {
		if m[name] != nil {
			list, ok := m[name].([]any)
			if !ok {
				return unsupported(path + "." + name)
			}
			sequences[name] = list
		}
	}
	// Only captured lengths flow through the real clients[i]/servers[i] order.
	// This is a finite source walk, not a byte evaluator or connection model.
	sizes := map[string]headerValue{}
	sequence := func(name string, index int, handshake bool) *Reason {
		v := sequences[name][index]
		p := fmt.Sprintf("%s.%s[%d]", path, name, index)
		if v == nil {
			return nil
		}
		items, ok := v.([]any)
		if !ok {
			return unsupported(p)
		}
		for i, item := range items {
			if reason := validateHeaderItem(item, fmt.Sprintf("%s[%d]", p, i), sizes, handshake); reason != nil {
				return reason
			}
		}
		return nil
	}
	for i := 0; i < len(sequences["clients"]) || i < len(sequences["servers"]); i++ {
		if i < len(sequences["clients"]) {
			if reason := sequence("clients", i, true); reason != nil {
				return reason
			}
		}
		if i < len(sequences["servers"]) {
			if reason := sequence("servers", i, true); reason != nil {
				return reason
			}
		}
	}
	// Errors are server-only conditional writes, never client read sequences.
	// Their captures are local to that response; no successful handshake is
	// claimed for a runtime error branch or an unknown endpoint metadata value.
	for i := range sequences["errors"] {
		sizes = map[string]headerValue{}
		if reason := sequence("errors", i, false); reason != nil {
			return reason
		}
	}
	return nil
}

func validateHeaderItem(value any, path string, sizes map[string]headerValue, handshake bool) *Reason {
	m, reason := headerFields(value, path, "delay", "rand", "randRange", "type", "packet", "capture", "reuse", "transform")
	if reason != nil {
		return reason
	}
	if _, _, ok := headerRange(m["delay"]); !ok {
		return unsupported(path + ".delay")
	}
	var rand int32
	raw, _ := json.Marshal(m["rand"])
	if json.Unmarshal(raw, &rand) != nil {
		return unsupported(path + ".rand")
	}
	if m["randRange"] != nil {
		min, max, ok := headerRange(m["randRange"])
		if !ok || min < 0 || max > 255 {
			return unsupported(path + ".randRange")
		}
	}
	for _, field := range []string{"type", "capture", "reuse"} {
		s, ok := headerString(m[field])
		if !ok || field != "type" && s != "" && !headerName.MatchString(s) {
			return unsupported(path + "." + field)
		}
	}
	_, packet := m["packet"]
	size, reason := headerPacket(m["packet"], packet, text(m["type"]), path+".packet")
	if reason != nil {
		return reason
	}
	kinds := 0
	for _, set := range []bool{packet, rand > 0, text(m["reuse"]) != "", m["transform"] != nil} {
		if set {
			kinds++
		}
	}
	if kinds > 1 || kinds == 0 && text(m["capture"]) != "" {
		return unsupported(path)
	}
	v := headerValue{bytes: true, size: size, known: true, measurable: true}
	if rand > 0 {
		v.size = uint64(rand)
	} else if name := text(m["reuse"]); name != "" {
		var ok bool
		v, ok = sizes[name]
		if !ok {
			if handshake {
				return unsupported(path + ".reuse")
			}
			v = headerValue{bytes: true}
		}
	} else if m["transform"] != nil {
		v, reason = headerExpr(m["transform"], path+".transform", sizes, handshake)
		if reason != nil {
			return reason
		}
		if handshake && !v.measurable && v.measurePath != "" {
			return unsupported(v.measurePath)
		}
		if !v.bytes || handshake && (!v.known || !v.measurable || v.size > uint64(^uint(0)>>1)) {
			return unsupported(path + ".transform")
		}
	}
	if name := text(m["capture"]); name != "" {
		sizes[name] = v
	}
	return nil
}

func headerArg(value any, path string, sizes map[string]headerValue, handshake bool) (headerValue, *Reason) {
	m, reason := headerFields(value, path, "type", "bytes", "u64", "reuse", "metadata", "transform")
	if reason != nil {
		return headerValue{}, reason
	}
	for _, field := range []string{"type", "reuse", "metadata"} {
		if _, ok := headerString(m[field]); !ok {
			return headerValue{}, unsupported(path + "." + field)
		}
	}
	_, bytes := m["bytes"]
	kinds := 0
	for _, set := range []bool{bytes, m["u64"] != nil, text(m["reuse"]) != "", text(m["metadata"]) != "", m["transform"] != nil} {
		if set {
			kinds++
		}
	}
	if kinds != 1 {
		return headerValue{}, unsupported(path)
	}
	if bytes {
		size, reason := headerPacket(m["bytes"], true, text(m["type"]), path+".bytes")
		return headerValue{bytes: true, size: size, known: true, measurable: true}, reason
	}
	if m["u64"] != nil {
		n, ok := headerUint(m["u64"])
		if !ok {
			return headerValue{}, unsupported(path + ".u64")
		}
		return headerValue{u64: n, known: true, literal: true}, nil
	}
	if name := text(m["reuse"]); name != "" {
		if !headerName.MatchString(name) {
			return headerValue{}, unsupported(path + ".reuse")
		}
		v, ok := sizes[name]
		if !ok {
			if handshake {
				return headerValue{}, unsupported(path + ".reuse")
			}
			return headerValue{bytes: true}, nil
		}
		return v, nil
	}
	if name := text(m["metadata"]); name != "" {
		if !contains([]string{"local_port", "remote_port", "src_port_u16", "dst_port_u16", "local_ip4_u32", "remote_ip4_u32", "src_ip4_u32", "dst_ip4_u32"}, name) {
			return headerValue{}, unsupported(path + ".metadata")
		}
		if handshake {
			return headerValue{}, &Reason{Code: "unsupported_parameter", Path: path + ".metadata", Message: "This original-value export does not support connection endpoint metadata in the handshake"}
		}
		return headerValue{}, nil // known scalar type, unknown runtime value
	}
	return headerExpr(m["transform"], path+".transform", sizes, handshake)
}

func headerExpr(value any, path string, sizes map[string]headerValue, handshake bool) (headerValue, *Reason) {
	m, reason := headerFields(value, path, "op", "args")
	if reason != nil {
		return headerValue{}, reason
	}
	op, ok := m["op"].(string)
	if !ok || op == "" {
		return headerValue{}, unsupported(path + ".op")
	}
	args, ok := m["args"].([]any)
	if !ok || len(args) == 0 {
		return headerValue{}, unsupported(path + ".args")
	}
	arity := map[string]int{"concat": -1, "slice": 3, "xor16": 2, "xor32": 2, "be16": 1, "be32": 1, "le16": 1, "le32": 1, "le64": 1, "pad": 3, "truncate": 2, "add": 2, "sub": 2, "and": 2, "or": 2, "shl": 2, "shr": 2}
	n, ok := arity[op]
	if !ok {
		return headerValue{}, unsupported(path + ".op")
	}
	if n >= 0 && len(args) != n {
		return headerValue{}, unsupported(path + ".args")
	}
	vs := make([]headerValue, len(args))
	for i, arg := range args {
		vs[i], reason = headerArg(arg, fmt.Sprintf("%s.args[%d]", path, i), sizes, handshake)
		if reason != nil {
			return headerValue{}, reason
		}
	}
	fail := func(i int) (headerValue, *Reason) {
		return headerValue{}, unsupported(fmt.Sprintf("%s.args[%d]", path, i))
	}
	max := ^uint64(0)
	switch op {
	case "concat":
		v := headerValue{bytes: true, known: true, measurable: true}
		for i, a := range vs {
			if !a.bytes || a.known && v.size > max-a.size {
				return fail(i)
			}
			v.size += a.size
			v.known = v.known && a.known
			v.measurable = v.measurable && a.measurable
			if v.measurePath == "" {
				v.measurePath = a.measurePath
			}
		}
		return v, nil
	case "slice", "pad", "truncate":
		if !vs[0].bytes {
			return fail(0)
		}
		length := 1
		if op == "slice" {
			length = 2
		}
		if vs[1].bytes {
			return fail(1)
		}
		if vs[length].bytes {
			return fail(length)
		}
		if op == "slice" && vs[1].known && vs[2].known && (vs[1].u64 > max-vs[2].u64 || vs[0].known && vs[1].u64+vs[2].u64 > vs[0].size) {
			return fail(1)
		}
		if op == "truncate" && vs[0].known && vs[1].known && vs[1].u64 > vs[0].size {
			return fail(1)
		}
		if op == "pad" {
			if !vs[2].bytes || vs[2].known && vs[2].size == 0 {
				return fail(2)
			}
			if vs[0].known && vs[1].known && vs[1].u64 < vs[0].size {
				return fail(1)
			}
		}
		if vs[length].known && vs[length].u64 > uint64(^uint(0)>>1) {
			return fail(length)
		}
		v := headerValue{bytes: true, size: vs[length].u64, known: vs[length].known, measurable: vs[length].literal}
		if !v.measurable {
			v.measurePath = fmt.Sprintf("%s.args[%d]", path, length)
		}
		return v, nil
	case "be16", "le16", "be32", "le32", "le64":
		if vs[0].bytes {
			return fail(0)
		}
		width := uint64(8)
		if strings.HasSuffix(op, "16") {
			width = 2
		} else if strings.HasSuffix(op, "32") {
			width = 4
		}
		if width < 8 && vs[0].known && vs[0].u64 > (uint64(1)<<(width*8))-1 {
			return fail(0)
		}
		return headerValue{bytes: true, size: width, known: true, measurable: true}, nil
	default: // The eight scalar operations return uint64, never bytes.
		for i, v := range vs {
			if v.bytes {
				return fail(i)
			}
			if (op == "xor16" || op == "xor32") && v.known {
				width := uint(16)
				if op == "xor32" {
					width = 32
				}
				if v.u64 > (uint64(1)<<width)-1 {
					return fail(i)
				}
			}
		}
		if (op == "shl" || op == "shr") && vs[1].known && vs[1].u64 >= 64 {
			return fail(1)
		}
		if !vs[0].known || !vs[1].known {
			return headerValue{}, nil // server-only runtime scalar, not a constant
		}
		left, right := vs[0].u64, vs[1].u64
		var result uint64
		switch op {
		case "add":
			if left > max-right {
				return headerValue{}, unsupported(path)
			}
			result = left + right
		case "sub":
			if left < right {
				return headerValue{}, unsupported(path)
			}
			result = left - right
		case "and":
			result = left & right
		case "or":
			result = left | right
		case "xor16", "xor32":
			result = left ^ right
		case "shl":
			if left > max>>right {
				return headerValue{}, unsupported(path)
			}
			result = left << right
		case "shr":
			result = left >> right
		}
		return headerValue{u64: result, known: true}, nil
	}
}
