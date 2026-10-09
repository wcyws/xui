package export_test

import (
	"encoding/json"
	ex "github.com/wcyws/xui/internal/controller/export"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func transportEndpoint(t *testing.T, network, settings string) ex.PreparedEndpoint {
	t.Helper()
	var stream map[string]any
	decoder := json.NewDecoder(strings.NewReader(`{"network":"` + network + `","security":"none",` + settings + `}`))
	decoder.UseNumber()
	if err := decoder.Decode(&stream); err != nil {
		t.Fatal(err)
	}
	return ex.PreparedEndpoint{Row: ex.Row{Protocol: "vless", Status: "exportable", Label: "用户 +%41"}, Selection: ex.Selection{Advertised: ex.Advertised{Host: "127.0.0.1", Port: 443}}, Path: "compiled.inbounds[3]", Member: map[string]any{"id": "22222222-2222-4222-8222-222222222222"}, Final: map[string]any{"settings": map[string]any{"decryption": "none"}, "streamSettings": stream}}
}
func renderedTransport(t *testing.T, e ex.PreparedEndpoint) url.Values {
	t.Helper()
	link, r, err := ex.RenderVLESS(e)
	if err != nil || r != nil {
		t.Fatal(link, r, err)
	}
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	if u.User.Username() != "22222222-2222-4222-8222-222222222222" || u.Fragment != "用户 +%41" {
		t.Fatal(u)
	}
	return u.Query()
}
func TestVLESSTransportLiteralValuesAndAliases(t *testing.T) {
	for _, network := range []string{"ws", "websocket", "WebSocket"} {
		e := transportEndpoint(t, network, `"wsSettings":{"path":"/字面 %41+/?a=%41","host":"host +%41","heartbeatPeriod":7,"headers":{"Host":"shadowed","Empty":""}}`)
		q := renderedTransport(t, e)
		if q.Get("type") != "ws" || q.Get("path") != "/字面 %41+/?a=%41" || q.Get("host") != "host +%41" {
			t.Fatal(q)
		}
	}
	e := transportEndpoint(t, "raw", `"method":"gRPC","grpcSettings":{"serviceName":"服务 %41+","authority":"authority +%41","multiMode":true,"idle_timeout":9,"health_check_timeout":4,"permit_without_stream":true,"initial_windows_size":12345,"user_agent":"server local"}`)
	q := renderedTransport(t, e)
	if q.Get("type") != "grpc" || q.Get("mode") != "multi" || q.Get("serviceName") != "服务 %41+" || q.Get("authority") != "authority +%41" || len(q) != 6 {
		t.Fatal(q)
	}
	e = transportEndpoint(t, "grpc", `"grpcSettings":{}`)
	if renderedTransport(t, e).Get("mode") != "gun" {
		t.Fatal("gun default")
	}
	e = transportEndpoint(t, "ws", `"wsSettings":{"headers":{"hOsT":"from-header"}}`)
	if renderedTransport(t, e).Get("host") != "from-header" {
		t.Fatal("Core header host")
	}
	e = transportEndpoint(t, "tcp", `"rawSettings":{},"tcpSettings":{"header":{"type":"http"}}`)
	if renderedTransport(t, e).Get("type") != "tcp" {
		t.Fatal("RAW priority")
	}
}
func TestVLESSXHTTPEffectiveExtraLossless(t *testing.T) {
	for _, network := range []string{"xhttp", "splithttp"} {
		e := transportEndpoint(t, network, `"xhttpSettings":{"host":"outer %41+","path":"/outer %41+","mode":"packet-up","headers":{"ignored":"outer"},"sessionIDKey":"shadowed","downloadSettings":{"ignored":"outer"},"extra":{"host":" ignored ","path":" ignored ","mode":"bad","sessionIDPlacement":"header","sessionIDKey":"X-Session-1980","seqPlacement":"query","seqKey":"seq1980","xPaddingBytes":"100-200","xPaddingObfsMode":false,"noGRPCHeader":false,"scMinPostsIntervalMs":0,"scMaxBufferedPosts":9007199254740993,"xmux":{"maxConnections":"1-2","hKeepAlivePeriod":0}}},"splithttpSettings":{"mode":"bad"}`)
		q := renderedTransport(t, e)
		if q.Get("type") != "xhttp" || q.Get("host") != "outer %41+" || q.Get("path") != "/outer %41+" || q.Get("mode") != "packet-up" {
			t.Fatal(q)
		}
		var got map[string]any
		d := json.NewDecoder(strings.NewReader(q.Get("extra")))
		d.UseNumber()
		if err := d.Decode(&got); err != nil {
			t.Fatal(err)
		}
		var want map[string]any
		d = json.NewDecoder(strings.NewReader(`{"sessionIDPlacement":"header","sessionIDKey":"X-Session-1980","seqPlacement":"query","seqKey":"seq1980","xPaddingBytes":"100-200","xPaddingObfsMode":false,"noGRPCHeader":false,"scMinPostsIntervalMs":0,"scMaxBufferedPosts":9007199254740993,"xmux":{"maxConnections":"1-2","hKeepAlivePeriod":0}}`))
		d.UseNumber()
		_ = d.Decode(&want)
		if !reflect.DeepEqual(got, want) {
			t.Fatal(got, want)
		}
	}
	for _, extra := range []string{"{}", "null"} {
		e := transportEndpoint(t, "xhttp", `"xhttpSettings":{"host":"outer","path":"/outer","mode":"","headers":{"hidden":"value"},"sessionIDKey":"hidden","extra":`+extra+`}`)
		q := renderedTransport(t, e)
		if q.Get("extra") != "" || q.Get("mode") != "auto" || q.Get("host") != "outer" {
			t.Fatal(q)
		}
	}
	e := transportEndpoint(t, "splithttp", `"splithttpSettings":{"sessionIDPlacement":"header","seqKey":"字面 %41+","xPaddingBytes":100}`)
	if !strings.Contains(renderedTransport(t, e).Get("extra"), "字面 %41+") {
		t.Fatal("direct advanced values")
	}
	e = transportEndpoint(t, "xhttp", `"xhttpSettings":{"downloadSettings":{},"extra":{"downloadSettings":null}}`)
	if renderedTransport(t, e).Get("extra") != "" {
		t.Fatal("null download settings follow Core defaults; outer stream is shadowed")
	}
}
func TestVLESSTransportPreciseUnsupportedNoPartial(t *testing.T) {
	cases := []struct{ network, settings, path string }{
		{"ws", `"wsSettings":{"host":" value"}`, "wsSettings.host"},
		{"ws", `"wsSettings":{"path":"/value\t"}`, "wsSettings.path"},
		{"ws", `"wsSettings":{"headers":{"Host":"value "}}`, "wsSettings.headers.Host"},
		{"ws", `"wsSettings":{"headers":{"X-Required":"yes"}}`, "wsSettings.headers.X-Required"},
		{"ws", `"wsSettings":{"acceptProxyProtocol":true}`, "wsSettings.acceptProxyProtocol"},
		{"grpc", `"grpcSettings":{"serviceName":" value"}`, "grpcSettings.serviceName"},
		{"grpc", `"grpcSettings":{"authority":"value "}`, "grpcSettings.authority"},
		{"grpc", `"grpcSettings":{"unknown":true}`, "grpcSettings.unknown"},
		{"xhttp", `"xhttpSettings":{"mode":"auto "}`, "xhttpSettings.mode"},
		{"xhttp", `"xhttpSettings":{"mode":"unknown"}`, "xhttpSettings.mode"},
		{"xhttp", `"xhttpSettings":{"extra":{"headers":{"X-Required":"yes"}}}`, "xhttpSettings.extra.headers"},
		{"xhttp", `"xhttpSettings":{"extra":{"downloadSettings":{"network":"raw"}}}`, "xhttpSettings.extra.downloadSettings"},
		{"xhttp", `"xhttpSettings":{"extra":{"downloadSettings":{}}}`, "xhttpSettings.extra.downloadSettings"},
		{"xhttp", `"xhttpSettings":{"extra":{"extra":{"sessionIDKey":"recursive"}}}`, "xhttpSettings.extra.extra"},
		{"xhttp", `"xhttpSettings":{"extra":{"xPaddingBytes":true}}`, "xhttpSettings.extra.xPaddingBytes"},
		{"xhttp", `"xhttpSettings":{"extra":{"xmux":{"unknown":1}}}`, "xhttpSettings.extra.xmux.unknown"},
		{"unknown", `"wsSettings":{}`, "network"},
	}
	good := transportEndpoint(t, "ws", `"wsSettings":{"path":"/ok"}`)
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			e := transportEndpoint(t, c.network, c.settings)
			r, err := ex.ExportRawLinks([]ex.PreparedEndpoint{good, e})
			if err != nil || r.Artifact != nil || r.Rows[1].Status != "unsupported" || r.Rows[1].Reasons[0].Path != "compiled.inbounds[3].streamSettings."+c.path {
				t.Fatal(r, err)
			}
		})
	}
	for _, network := range []string{"ws", "grpc", "xhttp"} {
		e := transportEndpoint(t, network, `"wsSettings":{},"grpcSettings":{},"xhttpSettings":{}`)
		e.Member["flow"] = "xtls-rprx-vision"
		_, r, _ := ex.RenderVLESS(e)
		if r == nil || r.Path != "compiled.inbounds[3].settings.flow" {
			t.Fatal(r)
		}
	}
	e := transportEndpoint(t, "ws", `"wsSettings":{}`)
	e.Final["streamSettings"].(map[string]any)["security"] = "reality"
	_, r, _ := ex.RenderVLESS(e)
	if r == nil || r.Path != "compiled.inbounds[3].streamSettings.security" {
		t.Fatal(r)
	}
}
