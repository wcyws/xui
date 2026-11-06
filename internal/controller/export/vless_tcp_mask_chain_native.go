package export

import (
	"fmt"
	"net/url"
)

func exportVLESSTCPMaskChain(e PreparedEndpoint, localSOCKSPort int, mask map[string]any, tcp []any) (ExportResult, error) {
	result := ExportResult{Rows: []Row{e.Row}}
	encryption, network, reason := vlessProtocolParameters(e)
	path := e.Path + ".streamSettings.finalmask"
	if reason == nil {
		_, reason = headerFields(mask, path, "tcp", "udp", "quicParams")
	}
	if reason == nil {
		reason = rejectFields(mask, path, "udp", "quicParams")
	}
	if reason == nil {
		reason = validateVLESSTCPMaskChain(tcp, path+".tcp")
	}
	if reason == nil && network == "xhttp" {
		stream := object(e.Final["streamSettings"])
		alpn := array(object(stream["tlsSettings"])["alpn"])
		if text(stream["security"]) == "tls" && len(alpn) == 1 && text(alpn[0]) == "h3" {
			reason = unsupported(e.Path + ".streamSettings.tlsSettings.alpn")
		}
	}
	var q url.Values
	if reason == nil {
		var err error
		q, reason, err = vlessClientQuery(e, encryption, network)
		if err != nil {
			return ExportResult{}, err
		}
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
		Code: "standard_uri_unavailable", Path: path + ".tcp",
		Message: "An ordered TCP mask chain requires the Xray client JSON file",
	})
	settings, stream := xrayClientParameters("vless", text(e.Member["id"]), e.Selection.Advertised.Host, e.Selection.Advertised.Port, q)
	stream["finalmask"] = map[string]any{"tcp": tcp}
	return encodeXrayClient(result, localSOCKSPort, "vless", settings, stream)
}

func validateVLESSTCPMaskChain(tcp []any, path string) *Reason {
	for i, value := range tcp {
		memberPath := fmt.Sprintf("%s[%d]", path, i)
		member, reason := headerFields(value, memberPath, "type", "settings")
		if reason != nil {
			return reason
		}
		switch text(member["type"]) {
		case "sudoku":
			reason = validateSudokuSettings(member["settings"], memberPath+".settings")
		case "header-custom":
			reason = validateHeaderCustom(member["settings"], memberPath+".settings")
		default:
			return unsupported(memberPath + ".type")
		}
		if reason != nil {
			return reason
		}
	}
	return nil
}
