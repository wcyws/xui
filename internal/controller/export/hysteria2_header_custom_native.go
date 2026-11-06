package export

import "fmt"

func isHysteria2HeaderCustom(e PreparedEndpoint) bool {
	if e.Row.Protocol != "hysteria" {
		return false
	}
	for _, value := range array(object(object(e.Final["streamSettings"])["finalmask"])["udp"]) {
		if text(object(value)["type"]) == "header-custom" {
			return true
		}
	}
	return false
}

func exportHysteria2HeaderCustom(e PreparedEndpoint, localSOCKSPort int) (ExportResult, error) {
	result := ExportResult{Rows: []Row{e.Row}}
	q, reason, err := hysteria2Query(e)
	if err != nil {
		return ExportResult{}, err
	}
	mask := object(object(e.Final["streamSettings"])["finalmask"])
	path := e.Path + ".streamSettings.finalmask"
	if reason == nil {
		_, reason = headerFields(mask, path, "tcp", "udp", "quicParams")
	}
	if reason == nil {
		reason = rejectFields(mask, path, "tcp", "quicParams")
	}
	udp := array(mask["udp"])
	if reason == nil {
		if len(udp) != 1 {
			reason = unsupported(path + ".udp")
		} else {
			var item map[string]any
			item, reason = headerFields(udp[0], path+".udp[0]", "type", "settings")
			if reason == nil {
				reason = validateUDPHeaderCustom(item["settings"], path+".udp[0].settings")
			}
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
	row.Reasons = append(row.Reasons, Reason{Code: "standard_uri_unavailable", Path: path + ".udp[0].type", Message: "Header-custom requires the Xray client JSON file; a standard Hysteria URI cannot represent this UDP mask"})
	settings, stream := xrayClientParameters("hysteria", text(e.Member["auth"]), e.Selection.Advertised.Host, e.Selection.Advertised.Port, q)
	stream["finalmask"] = map[string]any{"udp": udp}
	return encodeXrayClient(result, localSOCKSPort, "hysteria", settings, stream)
}

// UDP ordering and field boundary follow XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c,
// infra/conf/transport_finalmask.go HeaderCustomUDP.Build and header/custom/evaluator.go
// measureUDPItemsWithFallback/collectSavedUDPSizes (MPL-2.0, https://mozilla.org/MPL/2.0/).
// Reuse the existing shared item/type/length/pure uint64 checks, never TCP sequences
// or byte evaluation. Only captured lengths pass from client to server fallback.
func validateUDPHeaderCustom(value any, path string) *Reason {
	m, reason := headerFields(value, path, "mode", "client", "server")
	if reason != nil {
		return reason
	}
	mode, ok := headerString(m["mode"])
	if !ok || mode != "" && mode != "prefix" && mode != "standalone" {
		return unsupported(path + ".mode")
	}
	sizes := map[string]headerValue{}
	for _, direction := range []string{"client", "server"} {
		if m[direction] == nil {
			continue
		}
		items, ok := m[direction].([]any)
		if !ok {
			return unsupported(path + "." + direction)
		}
		for i, item := range items {
			p := fmt.Sprintf("%s.%s[%d]", path, direction, i)
			if _, reason := headerFields(item, p, "rand", "randRange", "capture", "type", "reuse", "transform", "packet"); reason != nil {
				return reason
			}
			// The matcher has vars but no address metadata in both modes.
			// Shared arg parsing rejects only a selected nonempty metadata kind,
			// retaining null/empty fields when another valid kind is selected.
			if reason := validateHeaderItem(item, p, sizes, true); reason != nil {
				return reason
			}
		}
	}
	return nil
}
