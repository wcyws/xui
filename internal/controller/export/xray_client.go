package export

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ExportXrayClientJSON consumes F09's validated single selection. The URI is
// generated here by F04, so its source, restrictions and diagnostics stay intact.
func ExportXrayClientJSON(endpoints []PreparedEndpoint, localSOCKSPort int) (ExportResult, error) {
	result, err := ExportRawLinks(endpoints)
	if err != nil || result.Artifact == nil {
		return result, err
	}
	u, err := url.Parse(*result.Rows[0].URI)
	if err != nil {
		return ExportResult{}, fmt.Errorf("parse generated static URI: %w", err)
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return ExportResult{}, fmt.Errorf("parse generated static query: %w", err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		return ExportResult{}, fmt.Errorf("parse generated static port: %w", err)
	}
	settings := map[string]any{"address": u.Hostname(), "port": port}
	stream := map[string]any{}
	protocol := "vless"
	if u.Scheme == "hysteria2" {
		protocol = "hysteria"
		settings["version"] = 2
		stream["network"] = "hysteria"
		stream["security"] = "tls"
		stream["hysteriaSettings"] = map[string]any{"version": 2, "auth": u.User.Username()}
		if q.Get("obfs") == "salamander" {
			stream["finalmask"] = map[string]any{"udp": []any{map[string]any{"type": "salamander", "settings": map[string]any{"password": q.Get("obfs-password")}}}}
		}
	} else {
		settings["id"] = u.User.Username()
		settings["encryption"] = q.Get("encryption")
		if flow := q.Get("flow"); flow != "" {
			settings["flow"] = flow
		}
		network := q.Get("type")
		if network == "tcp" {
			network = "raw"
		}
		stream["network"] = network
		stream["security"] = q.Get("security")
		switch network {
		case "ws", "xhttp":
			transport := map[string]any{}
			for _, field := range []string{"host", "path", "mode"} {
				if value := q.Get(field); value != "" {
					transport[field] = value
				}
			}
			if extra := q.Get("extra"); extra != "" {
				// F04 already projected effective extra. RawMessage retains int64,
				// false, zero and null without a float64 decode or a second merge.
				transport["extra"] = json.RawMessage(extra)
			}
			stream[network+"Settings"] = transport
		case "grpc":
			transport := map[string]any{"multiMode": q.Get("mode") == "multi"}
			for _, field := range []string{"serviceName", "authority"} {
				if value := q.Get(field); value != "" {
					transport[field] = value
				}
			}
			stream["grpcSettings"] = transport
		}
	}
	if stream["security"] == "tls" {
		tls := map[string]any{"serverName": q.Get("sni")}
		if fp := q.Get("fp"); fp != "" {
			tls["fingerprint"] = fp
		}
		if alpn := q.Get("alpn"); alpn != "" {
			tls["alpn"] = strings.Split(alpn, ",")
		}
		pin := q.Get("pcs")
		if protocol == "hysteria" {
			pin = q.Get("pinSHA256")
		}
		if pin != "" {
			tls["pinnedPeerCertSha256"] = pin
		}
		stream["tlsSettings"] = tls
	} else if stream["security"] == "reality" {
		stream["realitySettings"] = map[string]any{"serverName": q.Get("sni"), "fingerprint": q.Get("fp"), "publicKey": q.Get("pbk"), "shortId": q.Get("sid")}
	}
	config := map[string]any{
		"inbounds":  []any{map[string]any{"tag": "socks", "listen": "127.0.0.1", "port": localSOCKSPort, "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": true}}},
		"outbounds": []any{map[string]any{"tag": "proxy", "protocol": protocol, "settings": settings, "streamSettings": stream}},
	}
	var content bytes.Buffer
	encoder := json.NewEncoder(&content)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(config); err != nil {
		return ExportResult{}, fmt.Errorf("encode Xray client JSON: %w", err)
	}
	result.Artifact = &Artifact{"xui-xray-client.json", "application/json", content.String()}
	return result, nil
}
