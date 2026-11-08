package export

import "fmt"

func exportHysteria2MaskChain(e PreparedEndpoint, localSOCKSPort int, mask map[string]any, udp []any) (ExportResult, error) {
	result := ExportResult{Rows: []Row{e.Row}}
	q, reason, err := hysteria2Query(e)
	if err != nil {
		return ExportResult{}, err
	}
	path := e.Path + ".streamSettings.finalmask"
	if reason == nil && text(e.Final["protocol"]) != "hysteria" {
		reason = unsupported(e.Path + ".protocol")
	}
	if reason == nil {
		_, reason = headerFields(mask, path, "tcp", "udp", "quicParams")
	}
	if reason == nil {
		reason = rejectFields(mask, path, "tcp", "quicParams")
	}
	if reason == nil {
		reason = validateHysteria2MaskChain(udp, path+".udp")
	}
	auth := text(e.Member["auth"])
	if reason == nil && auth == "" {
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
	row.Reasons = append(row.Reasons, Reason{
		Code: "standard_uri_unavailable", Path: path + ".udp",
		Message: "An ordered UDP mask chain requires the Xray client JSON file",
	})
	settings, stream := xrayClientParameters("hysteria", auth, e.Selection.Advertised.Host, e.Selection.Advertised.Port, q)
	stream["finalmask"] = map[string]any{"udp": udp}
	return encodeXrayClient(result, localSOCKSPort, "hysteria", settings, stream)
}

func validateHysteria2MaskChain(udp []any, path string) *Reason {
	for i, value := range udp {
		memberPath := fmt.Sprintf("%s[%d]", path, i)
		member, reason := headerFields(value, memberPath, "type", "settings")
		if reason != nil {
			return reason
		}
		settingsPath := memberPath + ".settings"
		switch text(member["type"]) {
		case "mkcp-legacy":
			reason = validateMkcpLegacySettings(member["settings"], settingsPath)
		case "salamander":
			cfg := object(member["settings"])
			reason = validateSalamanderFields(cfg, settingsPath)
			if packetSize, present := cfg["packetSize"]; reason == nil && present {
				size, numeric := integer(packetSize)
				if !(numeric && size == 0) && !validGeckoPacketSize(packetSize) {
					reason = unsupported(settingsPath + ".packetSize")
				}
			}
		case "sudoku":
			// Xray v26.7.28 wraps from the last member to the first and
			// requires Sudoku next to the original UDP socket.
			if i != len(udp)-1 {
				return unsupported(memberPath + ".type")
			}
			reason = validateSudokuSettings(member["settings"], settingsPath)
		case "header-custom":
			reason = validateUDPHeaderCustom(member["settings"], settingsPath)
		default:
			return unsupported(memberPath + ".type")
		}
		if reason != nil {
			return reason
		}
	}
	return nil
}
