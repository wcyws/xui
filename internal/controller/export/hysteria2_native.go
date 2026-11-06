package export

import (
	"strconv"
	"strings"
)

func isHysteria2Gecko(e PreparedEndpoint) bool {
	if e.Row.Protocol != "hysteria" {
		return false
	}
	for _, value := range array(object(object(e.Final["streamSettings"])["finalmask"])["udp"]) {
		cfg := object(object(value)["settings"])
		if value, present := cfg["packetSize"]; present {
			if size, ok := integer(value); !ok || size != 0 {
				return true
			}
		}
	}
	return false
}

func exportHysteria2Gecko(e PreparedEndpoint, localSOCKSPort int) (ExportResult, error) {
	result := ExportResult{Rows: []Row{e.Row}}
	q, reason, err := hysteria2Query(e)
	if err != nil {
		return ExportResult{}, err
	}
	stream := object(e.Final["streamSettings"])
	mask := object(stream["finalmask"])
	path := e.Path + ".streamSettings.finalmask"
	if reason == nil {
		reason = rejectFields(mask, path, "tcp", "quicParams")
	}
	udp := array(mask["udp"])
	var cfg map[string]any
	if reason == nil {
		if len(udp) != 1 {
			reason = unsupported(path + ".udp")
		} else if text(object(udp[0])["type"]) != "salamander" {
			reason = unsupported(path + ".udp[0].type")
		} else {
			cfg = object(object(udp[0])["settings"])
			reason = validateSalamanderFields(cfg, path+".udp[0].settings")
			if reason == nil && !validGeckoPacketSize(cfg["packetSize"]) {
				reason = unsupported(path + ".udp[0].settings.packetSize")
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
	row.Reasons = append(row.Reasons, Reason{Code: "standard_uri_unavailable", Path: path + ".udp[0].settings.packetSize", Message: "GECKO requires the Xray client JSON file; a standard Hysteria URI cannot represent packetSize"})
	tls := map[string]any{"serverName": q.Get("sni"), "alpn": []string{"h3"}}
	if pin := q.Get("pinSHA256"); pin != "" {
		tls["pinnedPeerCertSha256"] = pin
	}
	return encodeXrayClient(result, localSOCKSPort, "hysteria",
		map[string]any{"version": 2, "address": e.Selection.Advertised.Host, "port": e.Selection.Advertised.Port},
		map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": 2, "auth": text(e.Member["auth"])}, "tlsSettings": tls,
			"finalmask": map[string]any{"udp": []any{map[string]any{"type": "salamander", "settings": map[string]any{"password": cfg["password"], "packetSize": cfg["packetSize"]}}}}})
}

func validateSalamanderFields(cfg map[string]any, path string) *Reason {
	for k := range cfg {
		if k != "password" && k != "packetSize" {
			return unsupported(path + "." + k)
		}
	}
	if len(text(cfg["password"])) < 4 {
		return unsupported(path + ".password")
	}
	return nil
}

// Xray Int32Range accepts an integer or numeric/range string, ordering only
// its internal min/max. The native JSON retains the original authored value.
func validGeckoPacketSize(value any) bool {
	if size, ok := integer(value); ok {
		return size > 0 && size <= 2048
	}
	s, ok := value.(string)
	if !ok {
		return false
	}
	pair := strings.SplitN(s, "-", 2)
	for _, part := range pair {
		n, err := strconv.Atoi(part)
		if err != nil || n <= 0 || n > 2048 {
			return false
		}
	}
	return true
}
