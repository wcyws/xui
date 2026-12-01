package export

import (
	"crypto/ecdh"
	"encoding/base64"
	"encoding/hex"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"net"
	"net/url"
	"strconv"
	"strings"
)

func unsupported(path string) *Reason {
	return &Reason{Code: "unsupported_parameter", Path: path, Message: "This source parameter cannot be represented by the selected static client format"}
}
func nonempty(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	default:
		i, ok := integer(x)
		return !ok || i != 0
	}
}
func rejectFields(m map[string]any, path string, fields ...string) *Reason {
	for _, f := range fields {
		if nonempty(m[f]) {
			return unsupported(path + "." + f)
		}
	}
	return nil
}
func tlsQuery(e PreparedEndpoint, stream map[string]any, q url.Values) (*Reason, error) {
	security := text(stream["security"])
	if security == "" {
		security = "none"
	}
	input := e.Selection.TLS
	if input.PinSHA256 != "" {
		b, err := hex.DecodeString(input.PinSHA256)
		if err != nil || len(b) != 32 {
			return nil, derrors.Invalid("pin_sha256 must be one SHA256 hex value", "ExportStaticSubscription")
		}
	}
	if security != "reality" && input.RealityShortID != nil && *input.RealityShortID != "" || security != "tls" && input.PinSHA256 != "" || security == "none" && input.ServerName != "" {
		return nil, derrors.Invalid("TLS input does not apply to selected source security", "ExportStaticSubscription")
	}
	q.Set("security", security)
	if security == "none" {
		return nil, nil
	}
	if security != "tls" && security != "reality" {
		return unsupported(e.Path + ".streamSettings.security"), nil
	}
	if input.ServerName == "" {
		return &Reason{Code: "server_name_required", Message: "Explicit TLS server name is required"}, nil
	}
	q.Set("sni", input.ServerName)
	q.Set("fp", "chrome")
	if security == "tls" {
		tls := object(stream["tlsSettings"])
		if reason := rejectFields(tls, e.Path+".streamSettings.tlsSettings", "echServerKeys", "echConfigList", "verifyClientCertificate", "rejectUnknownSni", "pinnedPeerCertSha256", "verifyPeerCertByName", "disableSystemRoot", "minVersion", "maxVersion", "cipherSuites", "curvePreferences"); reason != nil {
			return reason, nil
		}
		for _, cert := range array(tls["certificates"]) {
			if usage := text(object(cert)["usage"]); usage != "" && usage != "encipherment" {
				return unsupported(e.Path + ".streamSettings.tlsSettings.certificates"), nil
			}
		}
		tokens := []string{}
		for _, value := range array(tls["alpn"]) {
			token, ok := value.(string)
			if !ok || token == "" || strings.ContainsAny(token, ", \t\r\n") {
				return unsupported(e.Path + ".streamSettings.tlsSettings.alpn"), nil
			}
			tokens = append(tokens, token)
		}
		if len(tokens) > 0 {
			q.Set("alpn", strings.Join(tokens, ","))
		}
		if input.PinSHA256 != "" {
			q.Set("pcs", input.PinSHA256)
		}
		return nil, nil
	}
	reality := object(stream["realitySettings"])
	path := e.Path + ".streamSettings.realitySettings"
	if reason := rejectFields(reality, path, "mldsa65Seed", "mldsa65Verify", "maxTimeDiff"); reason != nil {
		return reason, nil
	}
	names := []string{}
	for _, v := range array(reality["serverNames"]) {
		names = append(names, text(v))
	}
	if !contains(names, input.ServerName) {
		return &Reason{Code: "reality_server_name_not_allowed", Path: path + ".serverNames", Message: "Explicit server name is absent from this source"}, nil
	}
	ids := []string{}
	for _, v := range array(reality["shortIds"]) {
		ids = append(ids, text(v))
	}
	sid := ""
	if input.RealityShortID == nil {
		if len(ids) != 1 {
			return &Reason{Code: "reality_short_id_required", Message: "Select an explicit source short ID"}, nil
		}
		sid = ids[0]
	} else {
		sid = *input.RealityShortID
	}
	if !contains(ids, sid) {
		return &Reason{Code: "reality_short_id_not_allowed", Path: path + ".shortIds", Message: "Selected short ID is absent from this source"}, nil
	}
	for _, bound := range []string{"minClientVer", "maxClientVer"} {
		if value := text(reality[bound]); value != "" {
			parts := strings.Split(value, ".")
			if len(parts) != 3 {
				return unsupported(path + "." + bound), nil
			}
			nums := [3]int{}
			for i, p := range parts {
				n, err := strconv.Atoi(p)
				if err != nil {
					return unsupported(path + "." + bound), nil
				}
				nums[i] = n
			}
			current := [3]int{26, 7, 28}
			cmp := 0
			for i := range nums {
				if current[i] < nums[i] {
					cmp = -1
					break
				}
				if current[i] > nums[i] {
					cmp = 1
					break
				}
			}
			if bound == "minClientVer" && cmp < 0 || bound == "maxClientVer" && cmp > 0 {
				return unsupported(path + "." + bound), nil
			}
		}
	}
	raw, err := base64.RawURLEncoding.DecodeString(text(reality["privateKey"]))
	if err != nil || len(raw) != 32 {
		return unsupported(path + ".privateKey"), nil
	}
	key, err := ecdh.X25519().NewPrivateKey(raw)
	if err != nil {
		return unsupported(path + ".privateKey"), nil
	}
	q.Set("pbk", base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()))
	q.Set("sid", sid)
	return nil, nil
}
func component(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
func uri(scheme, auth string, e PreparedEndpoint, q url.Values) string {
	return scheme + "://" + component(auth) + "@" + net.JoinHostPort(e.Selection.Advertised.Host, strconv.Itoa(e.Selection.Advertised.Port)) + "?" + strings.ReplaceAll(q.Encode(), "+", "%20") + "#" + component(e.Row.Label)
}

// RenderVLESS uses the final selected member and effective transport parameters.
func RenderVLESS(e PreparedEndpoint) (string, *Reason, error) {
	if e.coreType == compiler.SingBoxCoreType {
		query := url.Values{"encryption": {"none"}}
		if reason := singBoxTransportQuery(e, query); reason != nil {
			return "", reason, nil
		}
		var stream map[string]any
		_, hasTLS := e.Final["tls"]
		if hasTLS {
			stream = map[string]any{"security": "tls"}
		}
		reason, err := tlsQuery(e, stream, query)
		if err != nil || reason != nil {
			return "", reason, err
		}
		// The fixed URI consumer trims SNI. Do not export a different name.
		if hasTLS && strings.TrimSpace(e.Selection.TLS.ServerName) != e.Selection.TLS.ServerName {
			return "", unsupported("selection.tls.server_name"), nil
		}
		return uri("vless", text(e.Member["uuid"]), e, query), nil, nil
	}
	encryption, network, reason := vlessProtocolParameters(e)
	if reason != nil {
		return "", reason, nil
	}
	stream := object(e.Final["streamSettings"])
	if reason := rejectFields(stream, e.Path+".streamSettings", "finalmask"); reason != nil {
		return "", reason, nil
	}
	q, reason, err := vlessClientQuery(e, encryption, network)
	if err != nil || reason != nil {
		return "", reason, err
	}
	return uri("vless", text(e.Member["id"]), e, q), nil, nil
}

func vlessProtocolParameters(e PreparedEndpoint) (string, string, *Reason) {
	settings := object(e.Final["settings"])
	stream := object(e.Final["streamSettings"])
	encryption, ok := vlessClientEncryption(text(settings["decryption"]))
	if !ok || encryption != "none" && settings["fallbacks"] != nil {
		return "", "", unsupported(e.Path + ".settings.decryption")
	}
	network, networkField := vlessNetwork(stream)
	if network == "" {
		return "", "", unsupported(e.Path + ".streamSettings." + networkField)
	}
	return encryption, network, nil
}

// Shared public reads retain the original transport, security and flow guards.
// Each caller checks its own format's mask before using these parameters.
func vlessClientQuery(e PreparedEndpoint, encryption, network string) (url.Values, *Reason, error) {
	settings := object(e.Final["settings"])
	stream := object(e.Final["streamSettings"])
	if reason := rejectFields(stream, e.Path+".streamSettings", "testseed", "reverse"); reason != nil {
		return nil, reason, nil
	}
	for _, field := range []string{"rawSettings", "tcpSettings"} {
		if network != "tcp" || field == "tcpSettings" && stream["rawSettings"] != nil {
			continue
		}
		raw := object(stream[field])
		if reason := rejectFields(raw, e.Path+".streamSettings."+field, "acceptProxyProtocol"); reason != nil {
			return nil, reason, nil
		}
		header := object(raw["header"])
		if nonempty(raw["header"]) && (text(header["type"]) != "none" || len(header) != 1) {
			return nil, unsupported(e.Path + ".streamSettings." + field + ".header"), nil
		}
	}
	if reason := rejectFields(settings, e.Path+".settings", "testseed", "reverse"); reason != nil {
		return nil, reason, nil
	}
	auth := text(e.Member["id"])
	if auth == "" {
		return nil, unsupported(e.Path + ".settings.clients.id"), nil
	}
	q := url.Values{"encryption": {encryption}, "type": {network}}
	if network == "ws" && text(stream["security"]) == "reality" {
		return nil, unsupported(e.Path + ".streamSettings.security"), nil
	}
	if reason := vlessTransport(e, stream, network, q); reason != nil {
		return nil, reason, nil
	}
	reason, err := tlsQuery(e, stream, q)
	if err != nil || reason != nil {
		return nil, reason, err
	}
	flow := text(e.Member["flow"])
	if flow == "" {
		flow = text(settings["flow"])
	}
	if flow != "" {
		if flow != "xtls-rprx-vision" || q.Get("security") == "none" || network != "tcp" {
			return nil, unsupported(e.Path + ".settings.flow"), nil
		}
		q.Set("flow", flow)
	}
	return q, nil, nil
}
