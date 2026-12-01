package export

import (
	"net/url"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

// RenderHysteria2 supports the official URI consumer's h3/TLS and standard
// Salamander subset, preserving the entire auth and PSK including whitespace.
func RenderHysteria2(e PreparedEndpoint) (string, *Reason, error) {
	q, reason, err := hysteria2Query(e)
	if err != nil || reason != nil {
		return "", reason, err
	}
	if e.coreType == compiler.SingBoxCoreType {
		// The native member resolver checks the full ordinary source shape
		// and selects by the same stable identity. HY2 uses password, not UUID.
		return uri("hysteria2", text(e.Member["password"]), e, q), nil, nil
	}
	stream := object(e.Final["streamSettings"])
	mask := object(stream["finalmask"])
	path := e.Path + ".streamSettings.finalmask"
	if reason := rejectFields(mask, path, "tcp", "quicParams"); reason != nil {
		return "", reason, nil
	}
	udp := array(mask["udp"])
	if len(udp) > 1 {
		return "", unsupported(path + ".udp"), nil
	}
	if len(udp) == 1 {
		m := object(udp[0])
		if text(m["type"]) != "salamander" {
			return "", unsupported(path + ".udp[0].type"), nil
		}
		cfg := object(m["settings"])
		for k, v := range cfg {
			if k == "password" {
				continue
			}
			if k == "packetSize" {
				if size, ok := integer(v); ok && size == 0 {
					continue
				}
			}
			return "", unsupported(path + ".udp[0].settings." + k), nil
		}
		password := text(cfg["password"])
		if len([]byte(password)) < 4 {
			return "", unsupported(path + ".udp[0].settings.password"), nil
		}
		q.Set("obfs", "salamander")
		q.Set("obfs-password", password)
	}
	auth := text(e.Member["auth"])
	if auth == "" {
		return "", unsupported(e.Path + ".settings.clients.auth"), nil
	}
	return uri("hysteria2", auth, e, q), nil, nil
}

// Both formats consume the same selected final/member and TLS restrictions.
func hysteria2Query(e PreparedEndpoint) (url.Values, *Reason, error) {
	stream := object(e.Final["streamSettings"])
	if e.coreType == compiler.SingBoxCoreType {
		stream = map[string]any{"security": "tls"}
	} else {
		settings := object(e.Final["settings"])
		version, ok := integer(settings["version"])
		if !ok || version != 2 {
			return nil, unsupported(e.Path + ".settings.version"), nil
		}
		if text(stream["network"]) != "hysteria" {
			return nil, unsupported(e.Path + ".streamSettings.network"), nil
		}
		hv, ok := integer(object(stream["hysteriaSettings"])["version"])
		if !ok || hv != 2 {
			return nil, unsupported(e.Path + ".streamSettings.hysteriaSettings.version"), nil
		}
		if text(stream["security"]) != "tls" {
			return nil, unsupported(e.Path + ".streamSettings.security"), nil
		}
	}
	q := url.Values{}
	reason, err := tlsQuery(e, stream, q)
	if err != nil || reason != nil {
		return nil, reason, err
	}
	if alpn := q.Get("alpn"); alpn != "" && alpn != "h3" {
		return nil, unsupported(e.Path + ".streamSettings.tlsSettings.alpn"), nil
	}
	q.Del("security")
	q.Del("fp")
	q.Del("pcs")
	q.Set("alpn", "h3")
	q.Set("insecure", "0")
	if e.Selection.TLS.PinSHA256 != "" {
		q.Set("pinSHA256", e.Selection.TLS.PinSHA256)
	}
	return q, nil, nil
}
