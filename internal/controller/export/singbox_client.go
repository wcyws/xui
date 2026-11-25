package export

import (
	"net"
	"net/url"
	"path"
	"strings"

	"github.com/google/uuid"
	"github.com/wcyws/xui/internal/controller/clients"
)

func resolveSingBoxMember(e *PreparedEndpoint, config map[string]any, tag, name string, current clients.GlobalClient) {
	inbounds := array(config["inbounds"])
	for _, value := range inbounds {
		inbound := object(value)
		if tag == "" || name == "" || text(inbound["tag"]) != tag {
			continue
		}
		e.Path = "compiled.inbounds[0]"
		nativeType := text(inbound["type"])
		hy2 := nativeType == "hysteria2"
		if len(inbounds) != 1 || nativeType != e.Row.Protocol || (nativeType != "vless" && !hy2) {
			markUnsupported(e, unsupported(e.Path+".type"))
			return
		}
		fieldCount := 5
		if hy2 {
			// Only the ordinary native HY2 shape from the same Compiler
			// result can be represented by the existing client formats.
			fieldCount += 2 // required UDP timeout and TLS
			if _, hasTransport := inbound["transport"]; hasTransport {
				markUnsupported(e, unsupported(e.Path+".transport"))
				return
			}
			if text(inbound["udp_timeout"]) != "60s" {
				markUnsupported(e, unsupported(e.Path+".udp_timeout"))
				return
			}
			if reason := singBoxTLSReason(inbound, e.Path); reason != nil {
				markUnsupported(e, reason)
				return
			}
		} else {
			if _, hasTransport := inbound["transport"]; hasTransport {
				fieldCount++
			}
			if _, hasTLS := inbound["tls"]; hasTLS {
				fieldCount++
				if reason := singBoxTLSReason(inbound, e.Path); reason != nil {
					markUnsupported(e, reason)
					return
				}
			}
		}
		if len(inbound) != fieldCount {
			markUnsupported(e, unsupported(e.Path))
			return
		}
		for field := range inbound {
			if hy2 && field == "udp_timeout" {
				continue
			}
			switch field {
			case "type", "tag", "listen", "listen_port", "users", "transport", "tls":
			default:
				markUnsupported(e, unsupported(e.Path))
				return
			}
		}
		port, ok := integer(inbound["listen_port"])
		if !ok || port < 1 || port > 65535 {
			markUnsupported(e, unsupported(e.Path+".listen_port"))
			return
		}
		e.Row.Endpoint.ListenPort = &port
		if listen, ok := inbound["listen"].(string); ok {
			if net.ParseIP(listen) == nil {
				markUnsupported(e, unsupported(e.Path+".listen"))
				return
			}
			e.Row.Endpoint.Listen = &listen
		} else {
			markUnsupported(e, unsupported(e.Path+".listen"))
			return
		}
		authField, currentAuth := "uuid", current.VLESSUUID
		if hy2 {
			authField, currentAuth = "password", current.HY2Auth
		}
		var selected map[string]any
		for _, value := range array(inbound["users"]) {
			member := object(value)
			if hy2 && (len(member) != 2 || text(member["name"]) == "" || text(member["password"]) == "") {
				markUnsupported(e, unsupported(e.Path+".users"))
				return
			}
			if text(member["name"]) != name {
				continue
			}
			auth := text(member[authField])
			validAuth := auth != ""
			if !hy2 {
				_, err := uuid.Parse(auth)
				validAuth = err == nil
			}
			if selected != nil || !validAuth || len(member) != 2 {
				markUnsupported(e, unsupported(e.Path+".users"))
				return
			}
			selected = member
		}
		if selected != nil {
			e.Final, e.Member = inbound, selected
			observeIdentityChange(e, text(selected[authField]) != currentAuth || name != current.XrayUserStatIdentity)
			return
		}
	}
	markSourceMemberMissing(e)
}

// Only the ordinary RAW, WebSocket, gRPC or Hysteria2 TLS pair emitted by CompileSingBox
// can be exported; singBoxTransportQuery still checks the transport's arm and value.
// The certificate and key are Node file references, not client trust inputs.
func singBoxTLSReason(inbound map[string]any, base string) *Reason {
	tls := object(inbound["tls"])
	tr, hasTransport := inbound["transport"]
	kind := text(object(tr)["type"])
	if (hasTransport && kind != "ws" && kind != "grpc") || len(tls) != 3 {
		return unsupported(base + ".tls")
	}
	if enabled, ok := tls["enabled"].(bool); !ok || !enabled {
		return unsupported(base + ".tls.enabled")
	}
	for _, field := range []string{"certificate_path", "key_path"} {
		if !path.IsAbs(text(tls[field])) {
			return unsupported(base + ".tls." + field)
		}
	}
	return nil
}

// Read the native transport of the same selected Frozen member. An absent
// transport is the original RAW case; other native shapes must not fall back.
func singBoxTransportQuery(e PreparedEndpoint, query url.Values) *Reason {
	value, present := e.Final["transport"]
	if !present {
		query.Set("type", "tcp")
		return nil
	}
	field := e.Path + ".transport"
	tr := object(value)
	if tr == nil {
		return unsupported(field)
	}
	if text(tr["type"]) == "grpc" {
		for key := range tr {
			if key != "type" && key != "service_name" {
				return unsupported(field + "." + key)
			}
		}
		serviceName, ok := tr["service_name"].(string)
		// Xray treats a leading slash as a custom service/stream path,
		// unlike sing-box's literal service name followed by /Tun.
		if !ok || strings.HasPrefix(serviceName, "/") {
			return unsupported(field + ".service_name")
		}
		if reason := transportString(query, "serviceName", serviceName, field+".service_name"); reason != nil {
			return reason
		}
		query.Set("type", "grpc")
		query.Set("mode", "gun")
		return nil
	}
	if text(tr["type"]) != "ws" {
		return unsupported(field + ".type")
	}
	for key := range tr {
		if key != "type" && key != "path" {
			return unsupported(field + "." + key)
		}
	}
	path, ok := tr["path"].(string)
	parsed, err := url.ParseRequestURI(path)
	if !ok || err != nil || !strings.HasPrefix(path, "/") || parsed.Path != path || parsed.RequestURI() != path {
		return unsupported(field + ".path")
	}
	query.Set("type", "ws")
	query.Set("path", path)
	return nil
}

func markUnsupported(e *PreparedEndpoint, reason *Reason) {
	e.Row.Reasons = append(e.Row.Reasons, *reason)
	if e.Row.Status == "exportable" {
		e.Row.Status = "unsupported"
	}
}
