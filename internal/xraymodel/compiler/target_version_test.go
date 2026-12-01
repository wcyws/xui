package compiler_test

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"golang.org/x/net/proxy"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNewTargetMapsFinalMaskAtEveryCallerAtomically(t *testing.T) {
	for _, side := range []string{"inbound", "outbound", "download"} {
		t.Run(side, func(t *testing.T) {
			input := wireBuildInput()
			input.Inbounds[0].FinalMask.QuicParams.UdpHop = advanced.UdpHop{}
			input.Outbounds[0].VLESS.FinalMask.QuicParams.UdpHop = advanced.UdpHop{}
			input.Outbounds[0].VLESS.DownloadSettings.FinalMask.QuicParams.UdpHop = advanced.UdpHop{}
			q := input.Inbounds[0].FinalMask.QuicParams
			path := "inbounds[1].streamSettings.finalmask.quicParams.udpHop"
			if side == "outbound" {
				q = input.Outbounds[0].VLESS.FinalMask.QuicParams
				path = "outbounds[0].streamSettings.finalmask.quicParams.udpHop"
			}
			if side == "download" {
				q = input.Outbounds[0].VLESS.DownloadSettings.FinalMask.QuicParams
				path = "outbounds[0].streamSettings.xhttpSettings.downloadSettings.finalmask.quicParams.udpHop"
			}
			q.UdpHop.Interval = advanced.Int32Range{From: 7, To: 9}
			node, err := xraymodel.BuildNodeIR(input)
			if err != nil {
				t.Fatal(err)
			}
			before, _ := json.Marshal(node)
			in := compiler.CompileInput{Node: node, ClientStatIdentities: []compiler.ClientStatIdentity{{ClientID: compileNodeClientID, XrayUserStatIdentity: compileNodeEmail}}, CoreType: "xray", TargetVersion: "26.9.9", APIAddress: "127.0.0.1:11012"}
			got, err := compiler.CompileNode(in)
			if err == nil || !reflect.DeepEqual(got, compiler.CompiledNode{}) || !strings.Contains(err.Error(), string(compiler.CodeTargetVersionUnsupported)) || !strings.Contains(err.Error(), path) {
				t.Fatalf("%#v %v expected %s", got, err, path)
			}
			after, _ := json.Marshal(node)
			if string(before) != string(after) {
				t.Fatal("mutated input")
			}
			in.TargetVersion = "26.7.28"
			old, err := compiler.CompileNode(in)
			if err != nil || !strings.Contains(string(old.JSON), "7-9") {
				t.Fatal("old wire changed", err)
			}
		})
	}
}

func newTargetBinary(t *testing.T, variable, version, digest string) string {
	t.Helper()
	p := os.Getenv(variable)
	raw, err := os.ReadFile(p)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
		t.Fatalf("%s requires the independently verified official %s: %v", variable, version, err)
	}
	v, err := exec.Command(p, "version").Output()
	if err != nil || !strings.HasPrefix(string(v), "Xray "+version+" ") {
		t.Fatalf("official version: %s %v", v, err)
	}
	return p
}

func newTargetCheck(t *testing.T, config []byte, name string) {
	t.Helper()
	p := newTargetBinary(t, "XRAY_NEW_BINARY", "26.9.9", "c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a")
	dir := t.TempDir()
	if root := os.Getenv("XUI_CORE_UPDATE_CONFIG_OUT"); root != "" {
		dir = filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, config, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, p, "run", "-test", "-config", path).CombinedOutput()
	if err != nil {
		t.Fatalf("official 9.9 %s check: %s %v", name, out, err)
	}
	t.Logf("verified 26.9.9 config check %s", name)
}

func TestNewTargetTLSRealityPreservesExplicitWire(t *testing.T) {
	input := wireBuildInput()
	input.Inbounds[0].FinalMask = advanced.FinalMaskConfig{}
	input.Outbounds[0].VLESS.FinalMask = advanced.FinalMaskConfig{}
	input.Outbounds[0].VLESS.DownloadSettings = nil
	input.Outbounds[0].VLESS.Transport = transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}
	tls := &security.TLSSettings{AllowInsecure: false, ServerName: "worker-fir.proof.test", PinnedPeerCertSHA256: strings.Repeat("a1", 32), VerifyPeerCertByName: "worker-fir.proof.test"}
	input.Outbounds[0].VLESS.Security = security.SecurityConfig{Kind: security.KindTLS, TLS: tls}
	node, err := xraymodel.BuildNodeIR(input)
	if err != nil {
		t.Fatal(err)
	}
	in := compiler.CompileInput{Node: node, ClientStatIdentities: []compiler.ClientStatIdentity{{ClientID: compileNodeClientID, XrayUserStatIdentity: compileNodeEmail}}, CoreType: "xray", TargetVersion: "26.9.9", APIAddress: "127.0.0.1:11012"}
	got, err := compiler.CompileNode(in)
	if err != nil {
		t.Fatal(err)
	}
	stream := got.Config["outbounds"].([]any)[0].(map[string]any)["streamSettings"].(map[string]any)
	wire := stream["tlsSettings"].(map[string]any)
	if wire["pinnedPeerCertSha256"] != tls.PinnedPeerCertSHA256 || wire["verifyPeerCertByName"] != tls.VerifyPeerCertByName || wire["serverName"] != tls.ServerName {
		t.Fatal(wire)
	}
	if _, ok := wire["allowInsecure"]; ok {
		t.Fatal("renderer emitted removed false field")
	}
	newTargetCheck(t, got.JSON, "tls-false-pin-name")
	input.Outbounds[0].VLESS.Security.TLS.AllowInsecure = true
	node, err = xraymodel.BuildNodeIR(input)
	if err != nil {
		t.Fatal(err)
	}
	in.Node = node
	failed, err := compiler.CompileNode(in)
	if err == nil || !reflect.DeepEqual(failed, compiler.CompiledNode{}) || !strings.Contains(err.Error(), security.CodeUnsupportedTLSAllowInsecure) {
		t.Fatal(failed, err)
	}
	private, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	input.Outbounds[0].VLESS.Security = security.SecurityConfig{Kind: security.KindNone}
	input.Inbounds[0].Security = security.SecurityConfig{Kind: security.KindReality, Reality: &security.RealitySettings{Target: "127.0.0.1:443", ServerNames: []string{"worker-fir.proof.test"}, PrivateKey: base64.RawURLEncoding.EncodeToString(private.Bytes()), ShortIDs: []string{"a1b2c3d4"}}}
	node, err = xraymodel.BuildNodeIR(input)
	if err != nil {
		t.Fatal(err)
	}
	in.Node = node
	got, err = compiler.CompileNode(in)
	if err != nil {
		t.Fatal(err)
	}
	rows := got.Config["inbounds"].([]any)
	reality := rows[1].(map[string]any)["streamSettings"].(map[string]any)["realitySettings"].(map[string]any)
	if _, ok := reality["minClientVer"]; ok {
		t.Fatal("invented implicit minimum")
	}
	newTargetCheck(t, got.JSON, "reality-no-minimum")
	rows = cloneCompileNodeJSON(t, rows).([]any)
	rows[1].(map[string]any)["streamSettings"].(map[string]any)["realitySettings"].(map[string]any)["minClientVer"] = "26.7.28"
	in.RawPatchPresent = true
	in.RawPatch = map[string]any{"inbounds": rows}
	explicit, err := compiler.CompileNode(in)
	if err != nil || !strings.Contains(string(explicit.JSON), `"minClientVer":"26.7.28"`) {
		t.Fatal(err)
	}
	newTargetCheck(t, explicit.JSON, "reality-explicit-minimum")
}

func TestNewTargetWireGuardCompleteArtifactAndLocalConnection(t *testing.T) {
	old := newTargetBinary(t, "XRAY_BINARY", "26.7.28", "64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d")
	newCore := newTargetBinary(t, "XRAY_NEW_BINARY", "26.9.9", "c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a")
	port := func() int {
		l, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		defer l.Close()
		return l.Addr().(*net.TCPAddr).Port
	}
	udp, e := net.ListenPacket("udp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	wgPort := udp.LocalAddr().(*net.UDPAddr).Port
	udp.Close()
	serverKey, e := ecdh.X25519().GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	clientKey, e := ecdh.X25519().GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	psk := make([]byte, 32)
	rand.Read(psk)
	b64 := base64.StdEncoding.EncodeToString
	marker, e := net.Listen("tcp", "0.0.0.0:0")
	if e != nil {
		t.Fatal(e)
	}
	served := make(chan struct{}, 1)
	httpServer := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case served <- struct{}{}:
		default:
		}
		io.WriteString(w, "worker-fir-WG-9.9")
	})}
	go httpServer.Serve(marker)
	defer httpServer.Close()
	addresses, e := net.InterfaceAddrs()
	if e != nil {
		t.Fatal(e)
	}
	var markerIP string
	for _, address := range addresses {
		if network, ok := address.(*net.IPNet); ok && network.IP.To4() != nil && !network.IP.IsLoopback() {
			markerIP = network.IP.String()
			break
		}
	}
	if markerIP == "" {
		t.Fatal("local WG marker requires one local nonloopback IPv4 address")
	}
	server := map[string]any{"log": map[string]any{"loglevel": "debug"}, "inbounds": []any{map[string]any{"listen": "127.0.0.1", "port": wgPort, "protocol": "wireguard", "settings": map[string]any{"secretKey": b64(serverKey.Bytes()), "address": []string{"10.216.5.1/32"}, "mtu": 1280, "noKernelTun": true, "peers": []any{map[string]any{"publicKey": b64(clientKey.PublicKey().Bytes()), "preSharedKey": b64(psk), "allowedIPs": []string{"10.216.5.2/32"}}}}}}, "outbounds": []any{map[string]any{"protocol": "freedom", "settings": map[string]any{"finalRules": []any{map[string]any{"action": "allow", "network": "tcp", "ip": []string{markerIP + "/32"}, "port": fmt.Sprint(marker.Addr().(*net.TCPAddr).Port)}}}}}}
	input := wireBuildInput()
	input.Inbounds[0].FinalMask = advanced.FinalMaskConfig{}
	input.Inbounds[0].Port = port()
	input.Draft.Inbounds[0].Port = input.Inbounds[0].Port
	input.Draft.Outbounds[0].Protocol = ir.ProtocolWireGuard
	wg := outbound.WireGuardConfig{PrivateKey: b64(clientKey.Bytes()), Addresses: []string{"10.216.5.2/32"}, Peers: []outbound.WireGuardPeerConfig{{Endpoint: fmt.Sprintf("127.0.0.1:%d", wgPort), PublicKey: b64(serverKey.PublicKey().Bytes()), PreSharedKey: b64(psk)}}, Reserved: []byte{0, 0, 0}, MTU: 1280, Interface: "worker-fir-neutral", Workers: 3, NoKernelTun: true, DomainStrategy: "ForceIPv4"}
	input.Outbounds[0] = outbound.ResolvedOutbound{ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: input.Draft.Outbounds[0]}, WireGuard: wg}
	node, e := xraymodel.BuildNodeIR(input)
	if e != nil {
		t.Fatal(e)
	}
	compiled, e := compiler.CompileNode(compiler.CompileInput{Node: node, ClientStatIdentities: []compiler.ClientStatIdentity{{ClientID: compileNodeClientID, XrayUserStatIdentity: compileNodeEmail}}, CoreType: "xray", TargetVersion: "26.9.9", APIAddress: fmt.Sprintf("127.0.0.1:%d", port())})
	if e != nil {
		t.Fatal(e)
	}
	settings := compiled.Config["outbounds"].([]any)[0].(map[string]any)["settings"].(map[string]any)
	if settings["secretKey"] != wg.PrivateKey || settings["noKernelTun"] != true || settings["domainStrategy"] != wg.DomainStrategy || fmt.Sprint(settings["mtu"]) != fmt.Sprint(wg.MTU) {
		t.Fatal("WG target runtime fields differ from original typed values")
	}
	if _, ok := settings["interface"]; ok {
		t.Fatal("neutral interface emitted")
	}
	if _, ok := settings["workers"]; ok {
		t.Fatal("neutral workers emitted")
	}
	if node.Outbounds[0].WireGuard.Interface != wg.Interface || node.Outbounds[0].WireGuard.Workers != wg.Workers {
		t.Fatal("neutral fields lost")
	}
	artifact, e := json.Marshal(compiled)
	if e != nil {
		t.Fatal(e)
	}
	var all map[string]any
	json.Unmarshal(artifact, &all)
	if len(all) != 14 {
		t.Fatalf("full CompiledNode fields %d", len(all))
	}
	newTargetCheck(t, compiled.JSON, "WG-complete")
	if root := os.Getenv("XUI_CORE_UPDATE_CONFIG_OUT"); root != "" {
		if e := os.WriteFile(filepath.Join(root, "WG-complete", "compiled-14.json"), artifact, 0600); e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	if root := os.Getenv("XUI_CORE_UPDATE_CONFIG_OUT"); root != "" {
		dir = filepath.Join(root, "WG-network")
		if e := os.MkdirAll(dir, 0700); e != nil {
			t.Fatal(e)
		}
	}
	serverJSON, _ := json.Marshal(server)
	os.WriteFile(filepath.Join(dir, "server.json"), serverJSON, 0600)
	// A tiny SOCKS client uses the existing VLESS authenticated inbound; the
	// tested 9.9 outbound traverses the fresh local userspace WG peer.
	socksPort := port()
	client := map[string]any{"inbounds": []any{map[string]any{"listen": "127.0.0.1", "port": socksPort, "protocol": "socks", "settings": map[string]any{"auth": "noauth"}}}, "outbounds": []any{map[string]any{"protocol": "vless", "settings": map[string]any{"vnext": []any{map[string]any{"address": "127.0.0.1", "port": input.Inbounds[0].Port, "users": []any{map[string]any{"id": compileNodeUUID, "encryption": "none"}}}}}}}}
	clientJSON, _ := json.Marshal(client)
	os.WriteFile(filepath.Join(dir, "client.json"), clientJSON, 0600)
	os.WriteFile(filepath.Join(dir, "tested.json"), compiled.JSON, 0600)
	start := func(binary, path string) *exec.Cmd {
		log, err := os.Create(filepath.Join(dir, path+".log"))
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(binary, "run", "-config", filepath.Join(dir, path))
		cmd.Stdout = log
		cmd.Stderr = log
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait(); log.Close() })
		return cmd
	}
	start(old, "server.json")
	start(newCore, "tested.json")
	start(old, "client.json")
	dial, e := proxy.SOCKS5("tcp", fmt.Sprintf("127.0.0.1:%d", socksPort), nil, &net.Dialer{Timeout: 3 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	clientHTTP := &http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		return dial.(proxy.ContextDialer).DialContext(ctx, network, address)
	}}}
	var response *http.Response
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		response, e = clientHTTP.Get(fmt.Sprintf("http://%s:%d/worker-fir", markerIP, marker.Addr().(*net.TCPAddr).Port))
		if e == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if e != nil {
		t.Fatal("fresh WG tunnel", e)
	}
	body, e := io.ReadAll(response.Body)
	response.Body.Close()
	if e != nil || string(body) != "worker-fir-WG-9.9" {
		t.Fatal(string(body), e)
	}
	select {
	case <-served:
	default:
		t.Fatal("marker was not served through WG")
	}
	t.Log("actual 9.9 userspace WG peer authenticated TCP marker; no WARP provisioning or remote resource")
}

func TestNewTargetFinalRawAndZeroHop(t *testing.T) {
	node, ids := compileNodeFixture(t)
	in := compiler.CompileInput{Node: node, ClientStatIdentities: ids, CoreType: "xray", TargetVersion: "26.9.9", APIAddress: "127.0.0.1:11012"}
	base, err := compiler.CompileNode(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"proxy", "freedom", "raw-hop"} {
		t.Run(kind, func(t *testing.T) {
			outs := cloneCompileNodeJSON(t, base.Config["outbounds"]).([]any)
			out := outs[0].(map[string]any)
			path := "outbounds[0].proxySettings"
			if kind == "proxy" {
				out["proxySettings"] = map[string]any{"tag": "kept"}
			}
			if kind == "freedom" {
				out["streamSettings"] = map[string]any{"sockopt": map[string]any{"addressPortStrategy": "SrvPort"}}
				path = "outbounds[0].streamSettings.sockopt.addressPortStrategy"
			}
			if kind == "raw-hop" {
				out["streamSettings"] = map[string]any{"finalmask": map[string]any{"quicParams": map[string]any{"udpHop": map[string]any{"ports": "12345", "interval": "9"}}}}
				path = "outbounds[0].streamSettings.finalmask.quicParams.udpHop"
			}
			copy := in
			copy.RawPatchPresent = true
			copy.RawPatch = map[string]any{"outbounds": outs}
			got, err := compiler.CompileNode(copy)
			if err == nil || !reflect.DeepEqual(got, compiler.CompiledNode{}) || !strings.Contains(err.Error(), path) {
				t.Fatal(got, err, path)
			}
			copy.TargetVersion = "26.7.28"
			old, err := compiler.CompileNode(copy)
			if err != nil || len(old.JSON) == 0 {
				t.Fatal(err)
			}
		})
	}
	input := wireBuildInput()
	input.Inbounds[0].FinalMask.QuicParams.UdpHop = advanced.UdpHop{}
	input.Outbounds[0].VLESS.FinalMask.QuicParams.UdpHop = advanced.UdpHop{}
	input.Outbounds[0].VLESS.DownloadSettings.FinalMask.QuicParams.UdpHop = advanced.UdpHop{}
	zero, err := xraymodel.BuildNodeIR(input)
	if err != nil {
		t.Fatal(err)
	}
	in.Node = zero
	got, err := compiler.CompileNode(in)
	if err != nil || strings.Contains(string(got.JSON), "udpHop") || !strings.Contains(string(got.JSON), "ReNo") {
		t.Fatal(string(got.JSON), err)
	}
	in.TargetVersion = "26.7.28"
	old, err := compiler.CompileNode(in)
	if err != nil || !strings.Contains(string(old.JSON), "udpHop") {
		t.Fatal(err)
	}
}

func Test26119UsesCurrentXrayMapping(t *testing.T) {
	node, ids := compileNodeFixture(t)
	input := compiler.CompileInput{
		Node: node, ClientStatIdentities: ids, CoreType: "xray",
		TargetVersion: "v26.11.9", APIAddress: "127.0.0.1:11012",
	}
	compiled, err := compiler.CompileNode(input)
	if err != nil || compiled.TargetVersion != "26.11.9" {
		t.Fatal(compiled.TargetVersion, err)
	}

	outs := cloneCompileNodeJSON(t, compiled.Config["outbounds"]).([]any)
	outs[0].(map[string]any)["proxySettings"] = map[string]any{"tag": "legacy"}
	input.RawPatchPresent = true
	input.RawPatch = map[string]any{"outbounds": outs}
	got, err := compiler.CompileNode(input)
	if err == nil || !reflect.DeepEqual(got, compiler.CompiledNode{}) ||
		!strings.Contains(err.Error(), "outbounds[0].proxySettings") {
		t.Fatal(got, err)
	}
}
