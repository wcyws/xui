package export

func isVLESSSudoku(e PreparedEndpoint) bool {
	if e.Row.Protocol != "vless" {
		return false
	}
	for _, value := range array(object(object(e.Final["streamSettings"])["finalmask"])["tcp"]) {
		if text(object(value)["type"]) == "sudoku" {
			return true
		}
	}
	return false
}

func exportVLESSSudoku(e PreparedEndpoint, localSOCKSPort int) (ExportResult, error) {
	result := ExportResult{Rows: []Row{e.Row}}
	encryption, network, reason := vlessProtocolParameters(e)
	stream := object(e.Final["streamSettings"])
	mask := object(stream["finalmask"])
	path := e.Path + ".streamSettings.finalmask"
	if reason == nil {
		reason = rejectFields(mask, path, "udp", "quicParams")
	}
	tcp := array(mask["tcp"])
	if reason == nil {
		if len(tcp) != 1 {
			reason = unsupported(path + ".tcp")
		} else {
			reason = validateSudokuSettings(object(tcp[0])["settings"], path+".tcp[0].settings")
		}
	}
	if reason == nil && network == "xhttp" && text(stream["security"]) == "tls" {
		alpn := array(object(stream["tlsSettings"])["alpn"])
		// Fixed Core decides HTTP/3 only for this exact ALPN list. Its server
		// listens on UDP and skips TCP masks; it cannot consume this artifact.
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
	row.Reasons = append(row.Reasons, Reason{Code: "standard_uri_unavailable", Path: path + ".tcp[0].type", Message: "Sudoku requires the Xray client JSON file; a standard VLESS URI cannot represent this TCP mask"})
	settings, projected := xrayClientParameters("vless", text(e.Member["id"]), e.Selection.Advertised.Host, e.Selection.Advertised.Port, q)
	projected["finalmask"] = map[string]any{"tcp": tcp}
	return encodeXrayClient(result, localSOCKSPort, "vless", settings, projected)
}
