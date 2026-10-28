package export

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func isHysteria2Sudoku(e PreparedEndpoint) bool {
	if e.Row.Protocol != "hysteria" {
		return false
	}
	for _, value := range array(object(object(e.Final["streamSettings"])["finalmask"])["udp"]) {
		if text(object(value)["type"]) == "sudoku" {
			return true
		}
	}
	return false
}

func exportHysteria2Sudoku(e PreparedEndpoint, localSOCKSPort int) (ExportResult, error) {
	result := ExportResult{Rows: []Row{e.Row}}
	q, reason, err := hysteria2Query(e)
	if err != nil {
		return ExportResult{}, err
	}
	mask := object(object(e.Final["streamSettings"])["finalmask"])
	path := e.Path + ".streamSettings.finalmask"
	if reason == nil {
		reason = rejectFields(mask, path, "tcp", "quicParams")
	}
	udp := array(mask["udp"])
	if reason == nil {
		if len(udp) != 1 {
			reason = unsupported(path + ".udp")
		} else {
			reason = validateSudokuSettings(object(udp[0])["settings"], path+".udp[0].settings")
		}
	}
	if reason == nil && text(e.Member["auth"]) == "" {
		reason = unsupported(e.Path + ".settings.clients.auth")
	}
	row := &result.Rows[0]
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
	row.Reasons = append(row.Reasons, Reason{Code: "standard_uri_unavailable", Path: path + ".udp[0].type", Message: "Sudoku requires the Xray client JSON file; a standard Hysteria URI cannot represent this UDP mask"})
	tls := map[string]any{"serverName": q.Get("sni"), "alpn": []string{"h3"}}
	if pin := q.Get("pinSHA256"); pin != "" {
		tls["pinnedPeerCertSha256"] = pin
	}
	return encodeXrayClient(result, localSOCKSPort, "hysteria",
		map[string]any{"version": 2, "address": e.Selection.Advertised.Host, "port": e.Selection.Advertised.Port},
		map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": 2, "auth": text(e.Member["auth"])}, "tlsSettings": tls,
			"finalmask": map[string]any{"udp": udp}})
}

// Match v26.7.28 infra/conf.Sudoku JSON types and Build precedence, then
// sudoku/table.go's consumed mode/pattern checks. Only inspect normalized
// copies: the native artifact retains every authored field, alias and value.
func validateSudokuSettings(value any, path string) *Reason {
	if value == nil { // Mask.Build uses {} for absent/null settings.
		return nil
	}
	cfg, ok := value.(map[string]any)
	if !ok {
		return unsupported(path)
	}
	keys := make([]string, 0, len(cfg))
	for key := range cfg {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	stringsByField := map[string]string{}
	lists := map[string][]string{}
	for _, key := range keys {
		encoded, err := json.Marshal(cfg[key])
		if err != nil {
			return unsupported(path + "." + key)
		}
		switch key {
		case "password", "ascii", "customTable", "custom_table":
			var v string
			if json.Unmarshal(encoded, &v) != nil {
				return unsupported(path + "." + key)
			}
			stringsByField[key] = v
		case "paddingMin", "paddingMax", "padding_min", "padding_max":
			var v uint32
			if json.Unmarshal(encoded, &v) != nil {
				return unsupported(path + "." + key)
			}
		case "customTables", "custom_tables":
			if cfg[key] != nil {
				items, ok := cfg[key].([]any)
				if !ok {
					return unsupported(path + "." + key)
				}
				for i, item := range items {
					b, err := json.Marshal(item)
					var v string
					if err != nil || json.Unmarshal(b, &v) != nil {
						return unsupported(fmt.Sprintf("%s.%s[%d]", path, key, i))
					}
					lists[key] = append(lists[key], v)
				}
			}
		default:
			return unsupported(path + "." + key)
		}
	}
	mode := strings.ToLower(strings.TrimSpace(stringsByField["ascii"]))
	switch mode {
	case "ascii", "prefer_ascii":
		return nil // Core does not consume custom patterns in this mode.
	case "", "entropy", "prefer_entropy":
	default:
		return unsupported(path + ".ascii")
	}
	field := "customTables"
	patterns := lists[field]
	if len(patterns) == 0 {
		field = "custom_tables"
		patterns = lists[field]
	}
	if len(patterns) > 0 {
		for i, pattern := range patterns {
			if !validSudokuPattern(pattern) {
				return unsupported(fmt.Sprintf("%s.%s[%d]", path, field, i))
			}
		}
	} else {
		field = "customTable"
		if stringsByField[field] == "" {
			field = "custom_table"
		}
		if !validSudokuPattern(stringsByField[field]) {
			return unsupported(path + "." + field)
		}
	}
	return nil
}

func validSudokuPattern(pattern string) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return true
	}
	pattern = strings.ReplaceAll(strings.ToLower(pattern), " ", "")
	return len(pattern) == 8 && strings.Count(pattern, "x") == 2 && strings.Count(pattern, "p") == 2 && strings.Count(pattern, "v") == 4
}
