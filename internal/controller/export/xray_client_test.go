package export_test

import (
	"bytes"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	ex "github.com/wcyws/xui/internal/controller/export"
)

func TestXrayClientNativeFieldsAndPinnedCore(t *testing.T) {
	const uuid = "44444444-4444-4444-8444-444444444444"
	const auth = "native:%41:@/?#+ 空格/用户"
	const psk = " native-psk:%41+ 空格/用户 "
	const pin = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	private := bytes.Repeat([]byte{7}, 32)
	key, err := ecdh.X25519().NewPrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	pub := base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	for _, tc := range []struct{ name, network, security string }{
		{"raw-none", "raw", "none"}, {"raw-tls-vision", "raw", "tls"}, {"raw-reality-vision", "raw", "reality"},
		{"ws-none", "ws", "none"}, {"ws-tls", "ws", "tls"}, {"grpc-tls", "grpc", "tls"}, {"grpc-reality", "grpc", "reality"},
		{"xhttp-tls", "xhttp", "tls"}, {"xhttp-reality", "xhttp", "reality"}, {"hy2-pin", "hysteria", "tls"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stream := map[string]any{"network": tc.network, "security": tc.security}
			settings := map[string]any{"decryption": "none"}
			member := map[string]any{"id": uuid}
			tls := ex.TLSInput{}
			if tc.security != "none" {
				tls.ServerName = "native.xui.test"
			}
			if tc.security == "tls" {
				stream["tlsSettings"] = map[string]any{"alpn": []any{"h2", "http/1.1"}}
				tls.PinSHA256 = pin
			}
			if tc.security == "reality" {
				stream["realitySettings"] = map[string]any{"privateKey": base64.RawURLEncoding.EncodeToString(private), "serverNames": []any{"native.xui.test"}, "shortIds": []any{"", "abcd"}}
				sid := ""
				tls.RealityShortID = &sid
			}
			if tc.network == "raw" && tc.security != "none" {
				member["flow"] = "xtls-rprx-vision"
			}
			switch tc.network {
			case "ws":
				stream["wsSettings"] = map[string]any{"headers": map[string]any{"Host": "ws.xui.test"}, "path": "/path%41+用户"}
			case "grpc":
				stream["grpcSettings"] = map[string]any{"serviceName": "svc%41+用户", "authority": "grpc.xui.test", "multiMode": true, "idle_timeout": 9, "user_agent": "server-only"}
			case "xhttp":
				stream["xhttpSettings"] = map[string]any{"host": "xhttp.xui.test", "path": "/native", "mode": "packet-up", "sessionIDKey": "ignored-outer", "extra": map[string]any{"host": "ignored", "sessionIDPlacement": "header", "sessionIDKey": "X-Session", "scMaxBufferedPosts": json.Number("9007199254740993"), "noGRPCHeader": false, "noSSEHeader": false, "xmux": map[string]any{"hKeepAlivePeriod": 0}, "xPaddingKey": nil}}
			case "hysteria":
				settings = map[string]any{"version": 2}
				member = map[string]any{"auth": auth}
				stream["hysteriaSettings"] = map[string]any{"version": 2, "auth": "ignored-server", "masquerade": map[string]any{"type": "string"}}
				stream["tlsSettings"] = map[string]any{"alpn": []any{"h3"}}
				stream["finalmask"] = map[string]any{"udp": []any{map[string]any{"type": "salamander", "settings": map[string]any{"password": psk}}}}
			}
			protocol := "vless"
			if tc.network == "hysteria" {
				protocol = "hysteria"
			}
			e := ex.PreparedEndpoint{Row: ex.Row{Protocol: protocol, Status: "exportable", Reasons: []ex.Reason{}}, Selection: ex.Selection{Advertised: ex.Advertised{Host: "::1", Port: 443}, TLS: tls}, Final: map[string]any{"settings": settings, "streamSettings": stream}, Member: member, Path: "compiled.inbounds[1]"}
			raw, err := ex.ExportRawLinks([]ex.PreparedEndpoint{e})
			if err != nil {
				t.Fatal(err)
			}
			got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 23484)
			if err != nil || got.Artifact == nil {
				t.Fatal(got, err)
			}
			if !reflect.DeepEqual(got.Rows, raw.Rows) || got.Artifact.Filename != "xui-xray-client.json" || got.Artifact.MediaType != "application/json" || !strings.HasSuffix(got.Artifact.Content, "\n") || strings.HasSuffix(got.Artifact.Content, "\n\n") {
				t.Fatal(got)
			}
			var config map[string]any
			d := json.NewDecoder(strings.NewReader(got.Artifact.Content))
			d.UseNumber()
			if err = d.Decode(&config); err != nil {
				t.Fatal(err)
			}
			if len(config) != 2 {
				t.Fatal(config)
			}
			ins := config["inbounds"].([]any)
			outs := config["outbounds"].([]any)
			if len(ins) != 1 || len(outs) != 1 {
				t.Fatal(config)
			}
			in := ins[0].(map[string]any)
			out := outs[0].(map[string]any)
			s := out["settings"].(map[string]any)
			tr := out["streamSettings"].(map[string]any)
			if in["listen"] != "127.0.0.1" || in["port"] != json.Number("23484") || in["protocol"] != "socks" || !reflect.DeepEqual(in["settings"], map[string]any{"auth": "noauth", "udp": true}) || s["address"] != "::1" || s["port"] != json.Number("443") || out["tag"] != "proxy" || tr["network"] != tc.network {
				t.Fatal(config)
			}
			if protocol == "vless" {
				if s["id"] != uuid || s["encryption"] != "none" {
					t.Fatal(s)
				}
				if tc.network == "raw" && tc.security != "none" && s["flow"] != "xtls-rprx-vision" {
					t.Fatal(s)
				}
			}
			if tc.security == "reality" {
				r := tr["realitySettings"].(map[string]any)
				if r["publicKey"] != pub || r["shortId"] != "" || len(r) != 4 {
					t.Fatal(r)
				}
			}
			if tc.security == "tls" {
				r := tr["tlsSettings"].(map[string]any)
				if r["pinnedPeerCertSha256"] != pin || r["serverName"] != "native.xui.test" {
					t.Fatal(r)
				}
			}
			if tc.network == "grpc" {
				r := tr["grpcSettings"].(map[string]any)
				if len(r) != 3 || r["multiMode"] != true || r["serviceName"] != "svc%41+用户" || r["authority"] != "grpc.xui.test" {
					t.Fatal(r)
				}
			}
			if tc.network == "ws" {
				r := tr["wsSettings"].(map[string]any)
				if r["host"] != "ws.xui.test" || r["path"] != "/path%41+用户" || len(r) != 2 {
					t.Fatal(r)
				}
			}
			if tc.network == "xhttp" {
				r := tr["xhttpSettings"].(map[string]any)
				extra := r["extra"].(map[string]any)
				if r["host"] != "xhttp.xui.test" || r["mode"] != "packet-up" || extra["scMaxBufferedPosts"] != json.Number("9007199254740993") || extra["noGRPCHeader"] != false || extra["xPaddingKey"] != nil || extra["sessionIDKey"] != "X-Session" || extra["xmux"].(map[string]any)["hKeepAlivePeriod"] != json.Number("0") {
					t.Fatal(r)
				}
			}
			if protocol == "hysteria" {
				if len(s) != 3 || s["version"] != json.Number("2") || !reflect.DeepEqual(tr["hysteriaSettings"], map[string]any{"version": json.Number("2"), "auth": auth}) {
					t.Fatal(out)
				}
				mask := tr["finalmask"].(map[string]any)["udp"].([]any)[0].(map[string]any)
				if mask["settings"].(map[string]any)["password"] != psk {
					t.Fatal(mask)
				}
			}
			for _, secret := range []string{"privateKey", "certificates", "allowInsecure", "masquerade", "ignored-outer", "ignored-server"} {
				if strings.Contains(got.Artifact.Content, secret) {
					t.Fatal(secret)
				}
			}
			if binary := os.Getenv("XUI_NATIVE_CORE"); binary != "" {
				path := filepath.Join(t.TempDir(), "client.json")
				if err = os.WriteFile(path, []byte(got.Artifact.Content), 0600); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command(binary, "run", "-test", "-config", path)
				output, err := cmd.CombinedOutput()
				t.Log(string(output))
				if err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestXrayClientKeepsF04FailureBoundary(t *testing.T) {
	for _, status := range []string{"blocked", "exportable"} {
		e := ex.PreparedEndpoint{Row: ex.Row{Protocol: "vless", Status: status, Reasons: []ex.Reason{}}, Selection: ex.Selection{Advertised: ex.Advertised{Host: "localhost", Port: 443}}, Path: "compiled.inbounds[0]", Final: map[string]any{"settings": map[string]any{"decryption": "mlkem"}}, Member: map[string]any{"id": "44444444-4444-4444-8444-444444444444"}}
		raw, err := ex.ExportRawLinks([]ex.PreparedEndpoint{e})
		if err != nil {
			t.Fatal(err)
		}
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 23484)
		if err != nil || got.Artifact != nil || !reflect.DeepEqual(got.Rows, raw.Rows) {
			t.Fatal(got, err)
		}
	}
	e := ex.PreparedEndpoint{Row: ex.Row{Protocol: "vless", Status: "exportable"}, Final: map[string]any{"settings": map[string]any{"decryption": "none"}, "streamSettings": map[string]any{"security": "tls"}}, Member: map[string]any{"id": "44444444-4444-4444-8444-444444444444"}, Selection: ex.Selection{Advertised: ex.Advertised{Host: "localhost", Port: 443}, TLS: ex.TLSInput{ServerName: "native.xui.test", PinSHA256: "bad"}}}
	got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 23484)
	if err == nil || got.Artifact != nil || got.Rows != nil {
		t.Fatal(got, err)
	}
}
