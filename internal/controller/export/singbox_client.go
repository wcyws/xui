package export

import (
	"net"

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
		if len(inbounds) != 1 || text(inbound["type"]) != "vless" || e.Row.Protocol != "vless" {
			markUnsupported(e, unsupported(e.Path+".type"))
			return
		}
		if len(inbound) != 5 {
			markUnsupported(e, unsupported(e.Path))
			return
		}
		for field := range inbound {
			switch field {
			case "type", "tag", "listen", "listen_port", "users":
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
		var selected map[string]any
		for _, value := range array(inbound["users"]) {
			member := object(value)
			if text(member["name"]) != name {
				continue
			}
			if _, err := uuid.Parse(text(member["uuid"])); selected != nil || err != nil || len(member) != 2 {
				markUnsupported(e, unsupported(e.Path+".users"))
				return
			}
			selected = member
		}
		if selected != nil {
			e.Final, e.Member = inbound, selected
			observeIdentityChange(e, text(selected["uuid"]) != current.VLESSUUID || name != current.XrayUserStatIdentity)
			return
		}
	}
	markSourceMemberMissing(e)
}

func markUnsupported(e *PreparedEndpoint, reason *Reason) {
	e.Row.Reasons = append(e.Row.Reasons, *reason)
	if e.Row.Status == "exportable" {
		e.Row.Status = "unsupported"
	}
}
