// prepare creates a fresh, private fixture through the existing repositories
// and compiler. It never creates a revision or marks a Draft applied.
package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"github.com/pkg/sftp"
	"github.com/wcyws/xui/internal/node/install"
	"golang.org/x/crypto/ssh"
	"io"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	ex "github.com/wcyws/xui/internal/controller/export"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

var (
	proofNode   = "static-proof-node-1978"
	proofClient = "static-proof-client"
	proofUUID   = "11111111-1111-4111-8111-111111111111"
	proofAuth   = "proof:%41:@/?#+ 空格/用户"
	proofPSK    = " psk:%41+ 空格/用户 "
	proofSNI    = "static-links-1978.xui.test"
)

var proofSSHPort, proofHTTPPort, proofAPIPort, proofMarkerPort = 21878, 21978, 23278, 23378
var proofCredential, proofSSHPassword, proofStat = "static-proof-credential-1978", "static-proof-ssh-1978", "static-proof-stat"
var transportFixture, fileFixture, nativeFixture, allClientsFixture bool
var batchFixture struct {
	FixtureID  string `json:"fixture_id"`
	NodeID     string `json:"node_id"`
	ServerName string `json:"server_name"`
	Clients    []struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		VLESSUUID string `json:"vless_uuid"`
		HY2Auth   string `json:"hy2_auth"`
		Stat      string `json:"xray_user_stat_identity"`
	} `json:"clients"`
}

func batchExpected(pin string) map[string]any {
	configs := map[string]any{}
	for i, name := range []string{"vless", "hy2"} {
		c := batchFixture.Clients[i]
		port := 23486 + i*100
		settings := map[string]any{"address": "127.0.0.1", "port": 23086, "id": c.VLESSUUID, "encryption": "none"}
		stream := map[string]any{"network": "raw", "security": "tls", "tlsSettings": map[string]any{"serverName": proofSNI, "fingerprint": "chrome", "alpn": []string{"http/1.1"}}}
		protocol := "vless"
		if name == "hy2" {
			protocol = "hysteria"
			settings = map[string]any{"address": "127.0.0.1", "port": 23186, "version": 2}
			stream = map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": 2, "auth": c.HY2Auth}, "tlsSettings": map[string]any{"serverName": proofSNI, "alpn": []string{"h3"}, "pinnedPeerCertSha256": pin}, "finalmask": map[string]any{"udp": []any{map[string]any{"type": "salamander", "settings": map[string]any{"password": proofPSK}}}}}
		}
		configs[name] = map[string]any{"inbounds": []any{map[string]any{"tag": "socks", "listen": "127.0.0.1", "port": port, "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": true}}}, "outbounds": []any{map[string]any{"tag": "proxy", "protocol": protocol, "settings": settings, "streamSettings": stream}}}
	}
	return map[string]any{"fixture": batchFixture, "node_id": proofNode, "pin_sha256": pin, "salamander_password": proofPSK, "configs": configs}
}

// Literal expectations are independent of the static renderer and are persisted
// before the fixture runs Compile or the export HTTP handler.
func transportExpected(pin string) map[string]any {
	return map[string]any{
		"node_id": "vless-transport-node-1980", "client_id": "vless-transport-client-1980", "vless_uuid": "22222222-2222-4222-8222-222222222222",
		"host": "127.0.0.1", "server_name": "vless-transport-1980.xui.test", "pin_sha256": pin, "source": "applied", "filename": "xui-links.txt", "media_type": "text/plain; charset=utf-8",
		"marker": "xui-vless-transport-proof-1980", "marker_url": "http://127.0.0.1:23480/marker",
		"rows": []any{
			map[string]any{"id": "ws-proof-1980", "port": 23080, "type": "ws", "host": "vless-transport-1980.xui.test", "path": "/ws1980", "alpn": []string{"http/1.1"}},
			map[string]any{"id": "grpc-proof-1980", "port": 23180, "type": "grpc", "serviceName": "grpc1980", "authority": "vless-transport-1980.xui.test", "mode": "multi", "alpn": []string{"h2"}},
			map[string]any{"id": "xhttp-proof-1980", "port": 23280, "type": "xhttp", "host": "vless-transport-1980.xui.test", "path": "/xhttp1980", "mode": "packet-up", "alpn": []string{"h2", "http/1.1"}, "extra": map[string]any{
				"sessionIDPlacement": "header", "sessionIDKey": "X-Session-1980", "seqPlacement": "query", "seqKey": "seq1980", "xPaddingBytes": "100-200", "xPaddingObfsMode": false, "xPaddingKey": "pad1980", "xPaddingHeader": "X-Padding-1980", "xPaddingPlacement": "header", "xPaddingMethod": "repeat-x",
			}},
		},
		"server_grpc_tuning":   map[string]any{"idle_timeout": 9, "health_check_timeout": 4, "permit_without_stream": true, "initial_windows_size": 12345, "user_agent": "server-1980"},
		"client_grpc_defaults": map[string]any{"idle_timeout": 60, "health_check_timeout": 20, "permit_without_stream": false, "initial_windows_size": 0},
		"typed_ws_port":        23079, "socks_ports": []int{23580, 23680, 23780},
	}
}

func fileExpected(pin string) map[string]any {
	return map[string]any{
		"node_id": "subscription-file-node-1982", "client_id": "subscription-file-client-1982", "vless_uuid": "33333333-3333-4333-8333-333333333333",
		"hy2_auth": "file:%41:@/?#+ 空格/用户", "salamander_password": "file-psk:%41+ 空格/用户", "node_alias": "Subscription %41+ 用户",
		"host": "127.0.0.1", "vless_port": 23082, "typed_vless_port": 23081, "hy2_port": 23182, "server_name": "subscription-file-1982.xui.test",
		"vless_flow": "xtls-rprx-vision", "vless_alpn": []string{"http/1.1"}, "hy2_alpn": []string{"h3"}, "pin_sha256": pin,
		"marker": "xui-subscription-file-proof-1982", "marker_url": "http://127.0.0.1:23382/marker", "socks_port": 23482,
		"filename": "xui-subscription-base64.txt", "media_type": "text/plain; charset=utf-8", "source": "applied",
		"inbound_ids": []string{"vless-file-1982", "hy2-file-1982"},
	}
}

// These are literal client expectations, independent of export rendering.
func nativeExpected(pin string) map[string]any {
	socks := func(port int) []any {
		return []any{map[string]any{"tag": "socks", "listen": "127.0.0.1", "port": port, "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": true}}}
	}
	extra := map[string]any{"sessionIDPlacement": "header", "sessionIDKey": "X-Session-1984", "seqPlacement": "query", "seqKey": "seq1984", "xPaddingBytes": "100-200", "xPaddingObfsMode": false, "noGRPCHeader": false, "noSSEHeader": false, "scMaxBufferedPosts": 7, "xmux": map[string]any{"hKeepAlivePeriod": 0}}
	vless := map[string]any{
		"tag": "proxy", "protocol": "vless",
		"settings": map[string]any{"address": "127.0.0.1", "port": 23084, "id": "44444444-4444-4444-8444-444444444444", "encryption": "none"},
		"streamSettings": map[string]any{
			"network": "xhttp", "security": "tls",
			"tlsSettings":   map[string]any{"serverName": "xray-client-1984.xui.test", "fingerprint": "chrome", "alpn": []string{"h2", "http/1.1"}},
			"xhttpSettings": map[string]any{"host": "xray-client-1984.xui.test", "path": "/xhttp1984", "mode": "packet-up", "extra": extra},
		},
	}
	hy2 := map[string]any{
		"tag": "proxy", "protocol": "hysteria",
		"settings": map[string]any{"version": 2, "address": "127.0.0.1", "port": 23184},
		"streamSettings": map[string]any{
			"network": "hysteria", "security": "tls",
			"hysteriaSettings": map[string]any{"version": 2, "auth": "native:%41:@/?#+ 空格/用户"},
			"tlsSettings":      map[string]any{"serverName": "xray-client-1984.xui.test", "alpn": []string{"h3"}, "pinnedPeerCertSha256": pin},
			"finalmask":        map[string]any{"udp": []any{map[string]any{"type": "salamander", "settings": map[string]any{"password": " native-psk:%41+ 空格/用户 "}}}},
		},
	}
	return map[string]any{"node_id": proofNode, "client_id": proofClient, "pin_sha256": pin, "configs": map[string]any{
		"vless": map[string]any{"inbounds": socks(23484), "outbounds": []any{vless}},
		"hy2":   map[string]any{"inbounds": socks(23584), "outbounds": []any{hy2}},
	}}
}

func main() {
	if len(os.Args) == 5 && (strings.HasPrefix(os.Args[1], "ve-") || strings.HasPrefix(os.Args[1], "vg-")) {
		veMain()
		return
	}
	if len(os.Args) == 4 && strings.HasPrefix(os.Args[1], "all-clients-") {
		allClientsFixture = true
		input, err := os.ReadFile(os.Args[3])
		must(err)
		must(json.Unmarshal(input, &batchFixture))
		if len(batchFixture.Clients) != 2 || batchFixture.Clients[0].ID == batchFixture.Clients[1].ID {
			panic("fixture requires two distinct literal Clients")
		}
		proofNode, proofSNI = batchFixture.NodeID, batchFixture.ServerName
		c := batchFixture.Clients[0]
		proofClient, proofUUID, proofAuth, proofStat = c.ID, c.VLESSUUID, c.HY2Auth, c.Stat
		proofPSK = " zip-psk:%41+ 空格/用户 "
		proofSSHPort, proofHTTPPort, proofAPIPort, proofMarkerPort = 21886, 21986, 23286, 23386
		proofCredential, proofSSHPassword = "zip-credential-1986", "zip-ssh-1986"
		os.Args = []string{os.Args[0], strings.TrimPrefix(os.Args[1], "all-clients-"), os.Args[2]}
		if os.Args[1] == "prepare" {
			os.Args = []string{os.Args[0], os.Args[2]}
		}
	}
	if len(os.Args) == 3 && strings.HasPrefix(os.Args[1], "native-") {
		nativeFixture = true
		proofNode, proofClient, proofUUID, proofSNI = "xray-client-node-1984", "xray-client-client-1984", "44444444-4444-4444-8444-444444444444", "xray-client-1984.xui.test"
		proofAuth, proofPSK = "native:%41:@/?#+ 空格/用户", " native-psk:%41+ 空格/用户 "
		proofSSHPort, proofHTTPPort, proofAPIPort, proofMarkerPort = 21884, 21984, 23284, 23384
		proofCredential, proofSSHPassword, proofStat = "native-credential-1984", "native-ssh-1984", "native-stat-1984"
		os.Args[1] = strings.TrimPrefix(os.Args[1], "native-")
		if os.Args[1] == "prepare" {
			os.Args = []string{os.Args[0], os.Args[2]}
		}
	}

	if len(os.Args) == 3 && strings.HasPrefix(os.Args[1], "file-") {
		fileFixture = true
		proofNode, proofClient, proofUUID, proofSNI = "subscription-file-node-1982", "subscription-file-client-1982", "33333333-3333-4333-8333-333333333333", "subscription-file-1982.xui.test"
		proofAuth, proofPSK = "file:%41:@/?#+ 空格/用户", "file-psk:%41+ 空格/用户"
		proofSSHPort, proofHTTPPort, proofAPIPort, proofMarkerPort = 21882, 21982, 23282, 23382
		proofCredential, proofSSHPassword, proofStat = "file-credential-1982", "file-ssh-1982", "subscription-file-stat-1982"
		os.Args[1] = strings.TrimPrefix(os.Args[1], "file-")
		if os.Args[1] == "prepare" {
			os.Args = []string{os.Args[0], os.Args[2]}
		}
	}

	if len(os.Args) == 3 && strings.HasPrefix(os.Args[1], "transport-") {
		transportFixture = true
		proofNode, proofClient, proofUUID, proofSNI = "vless-transport-node-1980", "vless-transport-client-1980", "22222222-2222-4222-8222-222222222222", "vless-transport-1980.xui.test"
		proofSSHPort, proofHTTPPort, proofAPIPort, proofMarkerPort = 21880, 21980, 23380, 23480
		proofCredential, proofSSHPassword, proofStat = "transport-credential-1980", "transport-ssh-1980", "transport-stat-1980"
		os.Args[1] = strings.TrimPrefix(os.Args[1], "transport-")
		if os.Args[1] == "prepare" {
			os.Args = []string{os.Args[0], os.Args[2]}
		}
	}

	if len(os.Args) == 3 && os.Args[1] == "node-init" {
		root, err := filepath.Abs(os.Args[2])
		must(err)
		nodeRoot := filepath.Join(root, "node")
		result := install.NewBootstrapper().InitNode(install.InitNodeConfig{Root: nodeRoot, NodeID: proofNode, StateDBPath: filepath.Join(nodeRoot, "var/lib/xui/state.db"), AgentBinary: filepath.Join(root, "xnode-agent"), DryRun: true})
		must(result.Err())
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "ssh" {
		serveProofSSH(os.Args[2])
		return
	}

	identityFixture := len(os.Args) == 3 && os.Args[1] == "identity"
	if identityFixture {
		os.Args = []string{os.Args[0], os.Args[2]}
	}
	if len(os.Args) != 2 {
		panic("usage: go run ./tools/static-links-proof/prepare.go NEW_PRIVATE_ROOT")
	}
	root, err := filepath.Abs(os.Args[1])
	must(err)
	cwd, err := os.Getwd()
	must(err)
	rel, err := filepath.Rel(cwd, root)
	must(err)
	if rel == "." || rel == ".." || filepath.IsAbs(rel) || len(rel) >= 3 && rel[:3] == "../" {
		panic("fixture root must be inside this assigned tree")
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		panic("fixture root must be new")
	}
	must(os.MkdirAll(filepath.Join(root, "node/var/lib/xui"), 0700))
	ctx := context.Background()
	pin := certificates(root)
	if allClientsFixture {
		writeJSON(filepath.Join(root, "expected.json"), batchExpected(pin))
	}
	if nativeFixture {
		writeJSON(filepath.Join(root, "expected.json"), nativeExpected(pin))
	}
	if transportFixture {
		writeJSON(filepath.Join(root, "expected.json"), transportExpected(pin))
	}
	if fileFixture {
		writeJSON(filepath.Join(root, "expected.json"), fileExpected(pin))
	}
	key := make([]byte, 32)
	_, err = rand.Read(key)
	must(err)
	write(filepath.Join(root, "secret-key"), []byte(base64.StdEncoding.EncodeToString(key)+"\n"))
	codecResult := credentials.NewSecretCodec(key)
	must(codecResult.Err())
	codec := codecResult.Value()
	cfg := app.ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: 5 * time.Second}
	db, err := app.OpenControllerDB(ctx, cfg)
	must(err)
	defer db.Close()
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	tx := storecore.NewTransactor(db)
	secret := codec.Encode([]byte(proofSSHPassword))
	must(secret.Err())
	_, err = storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: proofCredential, Name: "static proof", Kind: credentials.CredentialKindPassword, Username: "static-proof", EncryptedSecret: secret.Value()})
	must(err)
	alias := "Static proof"
	if fileFixture {
		alias = "Subscription %41+ 用户"
	}
	_, err = storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: proofNode, Alias: alias, Host: "127.0.0.1", SSHPort: proofSSHPort, CredentialID: proofCredential})
	must(err)
	cr := storeclients.NewRepository(db, tx)
	proofName, proofEmail := "Static proof user", "proof@xui.test"
	if allClientsFixture {
		proofName, proofEmail = batchFixture.Clients[0].Name, batchFixture.Clients[0].Email
	}
	_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: proofClient, Name: proofName, Email: proofEmail, VLESSUUID: proofUUID, HY2Auth: proofAuth, XrayUserStatIdentity: proofStat})
	must(err)
	inboundIDs := []string{"vless-proof-1978", "hy2-proof-1978"}
	if allClientsFixture {
		inboundIDs = []string{"vless-zip-1986", "hy2-zip-1986"}
	}
	if nativeFixture {
		inboundIDs = []string{"vless-json-1984", "hy2-json-1984"}
	}
	if fileFixture {
		inboundIDs = []string{"vless-file-1982", "hy2-file-1982"}
	}
	if transportFixture {
		inboundIDs = []string{"ws-proof-1980", "grpc-proof-1980", "xhttp-proof-1980"}
	}
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: proofNode, ClientID: proofClient, InboundIDs: inboundIDs, Enabled: true})
	must(err)
	pr := storetraffic.NewRepository(db)
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: proofNode, QuotaBytes: 1073741824, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: proofClient, QuotaBytes: 1073741824, Enabled: true})
	must(err)
	if allClientsFixture {
		c := batchFixture.Clients[1]
		_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: c.ID, Name: c.Name, Email: c.Email, VLESSUUID: c.VLESSUUID, HY2Auth: c.HY2Auth, XrayUserStatIdentity: c.Stat})
		must(err)
		_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: proofNode, ClientID: c.ID, InboundIDs: inboundIDs, Enabled: true})
		must(err)
		_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: c.ID, QuotaBytes: 1073741824, Enabled: true})
		must(err)
	}
	tls := func(alpn []string) security.SecurityConfig {
		return security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ALPN: alpn, Certificates: []security.TLSCertificate{{CertificateFile: filepath.Join(root, "node/var/lib/xui/proof-server.crt"), KeyFile: filepath.Join(root, "node/var/lib/xui/proof-server.key")}}}}
	}
	mask, err := json.Marshal(map[string]any{"password": proofPSK})
	must(err)
	rawMask := json.RawMessage(mask)
	inbounds := []drafts.InboundConfig{
		{ID: "vless-proof-1978", Tag: "a-vless-proof", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 23077, DefaultOutboundID: "direct-proof-1978", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: tls([]string{"http/1.1"})},
		{ID: "hy2-proof-1978", Tag: "b-hy2-proof", Protocol: ir.ProtocolHysteria2, Listen: "127.0.0.1", Port: 23178, DefaultOutboundID: "direct-proof-1978", ProtocolConfig: json.RawMessage(`{"version":2}`), Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60}}, Security: tls([]string{"h3"}), FinalMask: advanced.FinalMaskConfig{UDP: []advanced.UDPMask{{Type: "salamander", Settings: &rawMask}}}},
	}
	if transportFixture {
		inbounds = []drafts.InboundConfig{
			{ID: "ws-proof-1980", Tag: "a-ws-proof", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 23079, DefaultOutboundID: "direct-proof-1978", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindWS, WS: &transport.WSSettings{Host: proofSNI, Path: "/ws1980", HeartbeatPeriod: 7}}, Security: tls([]string{"http/1.1"})},
			{ID: "grpc-proof-1980", Tag: "b-grpc-proof", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 23180, DefaultOutboundID: "direct-proof-1978", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: "grpc1980", Authority: proofSNI, MultiMode: true, IdleTimeout: 9, HealthCheckTimeout: 4, PermitWithoutStream: true, InitialWindowsSize: 12345, UserAgent: "server-1980"}}, Security: tls([]string{"h2"})},
			{ID: "xhttp-proof-1980", Tag: "c-xhttp-proof", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 23280, DefaultOutboundID: "direct-proof-1978", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Host: stringPointer(proofSNI), Path: stringPointer("/xhttp1980"), Mode: "packet-up", SessionIDPlacement: stringPointer("query"), SessionIDKey: stringPointer("outer-session"), SeqPlacement: stringPointer("header"), SeqKey: stringPointer("Outer-Seq")}}, Security: tls([]string{"h2", "http/1.1"})},
		}
	}

	if fileFixture {
		inbounds[0].ID, inbounds[0].Tag, inbounds[0].Port = "vless-file-1982", "a-vless-file", 23081
		inbounds[1].ID, inbounds[1].Tag, inbounds[1].Port = "hy2-file-1982", "b-hy2-file", 23182
	}

	if nativeFixture {
		inbounds[0].ID, inbounds[0].Tag, inbounds[0].Port = "vless-json-1984", "a-vless-json-1984", 23083
		inbounds[0].Transport = transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Host: stringPointer(proofSNI), Path: stringPointer("/xhttp1984"), Mode: "packet-up", SessionIDPlacement: stringPointer("query"), SessionIDKey: stringPointer("outer-ignored")}}
		inbounds[0].Security = tls([]string{"h2", "http/1.1"})
		inbounds[1].ID, inbounds[1].Tag, inbounds[1].Port = "hy2-json-1984", "b-hy2-json-1984", 23184
	}
	if allClientsFixture {
		inbounds[0].ID, inbounds[0].Tag, inbounds[0].Port = "vless-zip-1986", "a-vless-zip-1986", 23086
		inbounds[1].ID, inbounds[1].Tag, inbounds[1].Port = "hy2-zip-1986", "b-hy2-zip-1986", 23186
	}
	outbounds := []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "direct-proof-1978", Tag: "direct-proof", Protocol: ir.ProtocolFreedom}}}
	if transportFixture {
		for i := range inbounds {
			inbounds[i].DefaultOutboundID = "direct-transport-1980"
		}
		outbounds[0].ID = "direct-transport-1980"
		outbounds[0].Tag = "direct-transport-1980"
	}
	if fileFixture {
		for i := range inbounds {
			inbounds[i].DefaultOutboundID = "direct-file-1982"
		}
		outbounds[0].ID, outbounds[0].Tag = "direct-file-1982", "direct-file-1982"
	}

	if nativeFixture {
		for i := range inbounds {
			inbounds[i].DefaultOutboundID = "direct-native-1984"
		}
		outbounds[0].ID, outbounds[0].Tag = "direct-native-1984", "direct-native-1984"
	}
	dr := storedrafts.NewRepository(db, tx)
	patcher := drafts.NewPatchService(dr)
	_, err = patcher.PatchDraft(ctx, proofNode, drafts.Patch{Inbounds: &inbounds, Outbounds: &outbounds, Core: &drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: fmt.Sprintf("127.0.0.1:%d", proofAPIPort)}})
	must(err)
	preview := drafts.NewPreviewService(tx, dr, cr)
	frozen, err := preview.CompileFrozen(ctx, proofNode)
	must(err)
	// RFC7396 replaces arrays. Preserve the original management entries and
	// identities while explicitly changing the chosen port and inherited flow.
	all := frozen.Compiled.Config["inbounds"].([]any)
	for _, value := range all {
		in := value.(map[string]any)
		if nativeFixture && in["tag"] == "a-vless-json-1984" {
			in["port"] = 23084
			in["streamSettings"].(map[string]any)["xhttpSettings"].(map[string]any)["extra"] = map[string]any{"host": "ignored.xui.test", "path": "/ignored", "mode": "stream-one", "sessionIDPlacement": "header", "sessionIDKey": "X-Session-1984", "seqPlacement": "query", "seqKey": "seq1984", "xPaddingBytes": "100-200", "xPaddingObfsMode": false, "noGRPCHeader": false, "noSSEHeader": false, "scMaxBufferedPosts": 7, "xmux": map[string]any{"hKeepAlivePeriod": 0}}
		}
		if transportFixture {
			if in["tag"] == "a-ws-proof" {
				in["port"] = 23080
			}
			if in["tag"] == "c-xhttp-proof" {
				extra := map[string]any{"host": "ignored.xui.test", "path": "/ignored", "mode": "stream-one", "sessionIDPlacement": "header", "sessionIDKey": "X-Session-1980", "seqPlacement": "query", "seqKey": "seq1980", "xPaddingBytes": "100-200", "xPaddingObfsMode": false, "xPaddingKey": "pad1980", "xPaddingHeader": "X-Padding-1980", "xPaddingPlacement": "header", "xPaddingMethod": "repeat-x"}
				in["streamSettings"].(map[string]any)["xhttpSettings"].(map[string]any)["extra"] = extra
			}
		}
		if fileFixture && in["tag"] == "a-vless-file" {
			in["port"] = 23082
			in["settings"].(map[string]any)["flow"] = "xtls-rprx-vision"
		}
		if !allClientsFixture && !transportFixture && in["tag"] == "a-vless-proof" {
			in["port"] = 23078
			in["settings"].(map[string]any)["flow"] = "xtls-rprx-vision"
		}
	}
	// Pinned Xray defaults to blocking private destinations for proxy users.
	// Permit only our literal marker via the existing raw-patch compiler path.
	finalOutbounds := frozen.Compiled.Config["outbounds"].([]any)
	for _, value := range finalOutbounds {
		out := value.(map[string]any)
		if out["tag"] == "direct-proof" || transportFixture && out["tag"] == "direct-transport-1980" || fileFixture && out["tag"] == "direct-file-1982" || nativeFixture && out["tag"] == "direct-native-1984" {
			out["settings"].(map[string]any)["finalRules"] = []any{map[string]any{"action": "allow", "network": "tcp", "port": strconv.Itoa(proofMarkerPort), "ip": []string{"127.0.0.1"}}}
		}
	}
	patchFields := map[string]any{"outbounds": finalOutbounds}
	if !identityFixture {
		patchFields["inbounds"] = all
	}
	patch, err := json.Marshal(patchFields)
	must(err)
	_, err = patcher.PatchDraft(ctx, proofNode, drafts.Patch{RawPatch: &drafts.RawPatch{Present: true, Value: patch}})
	must(err)
	frozen, err = preview.CompileFrozen(ctx, proofNode)
	must(err)
	if frozen.Draft.LastAppliedRevision != "" {
		panic("preparation must not mark applied")
	}
	writeJSON(filepath.Join(root, "controller.json"), map[string]any{"database": map[string]any{"path": cfg.DatabasePath, "busy_timeout": "5s"}, "http": map[string]any{"enabled": true, "bind_address": "127.0.0.1", "port": proofHTTPPort}, "https": map[string]any{"enabled": false}, "secret_codec": map[string]any{"key_file": filepath.Join(root, "secret-key")}})
	if allClientsFixture {
		requests := []any{}
		for i, name := range []string{"vless", "hy2"} {
			selected := selection("vless-zip-1986", 23086, "")
			if name == "vless" {
				delete(selected["tls"].(map[string]any), "pin_sha256")
			} else {
				selected = selection("hy2-zip-1986", 23186, pin)
			}
			request := map[string]any{"client_id": batchFixture.Clients[i].ID, "source": "applied", "format": "xray_json", "local_socks_port": 23486 + i*100, "selection": []any{selected}}
			requests = append(requests, request)
			writeJSON(filepath.Join(root, "request-"+name+".json"), request)
			if i == 0 {
				writeJSON(filepath.Join(root, "request.json"), request)
			}
		}
		writeJSON(filepath.Join(root, "batch-request.json"), map[string]any{"clients": requests})
		writeJSON(filepath.Join(root, "literal-input.json"), map[string]any{"fixture": batchFixture, "typed_inbounds": inbounds, "raw_patch": json.RawMessage(patch), "inbound_ids": inboundIDs})
	} else if nativeFixture {
		v := selection("vless-json-1984", 23084, "")
		delete(v["tls"].(map[string]any), "pin_sha256")
		for name, selection := range map[string]map[string]any{"vless": v, "hy2": selection("hy2-json-1984", 23184, pin)} {
			port := 23484
			if name == "hy2" {
				port = 23584
			}
			request := map[string]any{"client_id": proofClient, "source": "applied", "format": "xray_json", "local_socks_port": port, "selection": []any{selection}}
			writeJSON(filepath.Join(root, "request-"+name+".json"), request)
			if name == "vless" {
				writeJSON(filepath.Join(root, "request.json"), request)
			}
		}
		writeJSON(filepath.Join(root, "literal-input.json"), map[string]any{"typed_inbounds": inbounds, "raw_patch": json.RawMessage(patch), "binding": map[string]any{"node_id": proofNode, "client_id": proofClient, "inbound_ids": inboundIDs, "enabled": true}})
	} else if fileFixture {
		writeJSON(filepath.Join(root, "request.json"), map[string]any{"client_id": proofClient, "format": "base64", "selection": []any{selection("vless-file-1982", 23082, pin), selection("hy2-file-1982", 23182, pin)}})
		writeJSON(filepath.Join(root, "literal-input.json"), map[string]any{"typed_inbounds": inbounds, "raw_patch": json.RawMessage(patch), "binding": map[string]any{"node_id": proofNode, "client_id": proofClient, "inbound_ids": inboundIDs, "enabled": true}})
	} else if !transportFixture {
		writeJSON(filepath.Join(root, "request.json"), map[string]any{"client_id": proofClient, "format": "raw", "selection": []any{selection("vless-proof-1978", 23078, pin), selection("hy2-proof-1978", 23178, pin)}})
		writeJSON(filepath.Join(root, "expected.json"), map[string]any{"node_id": proofNode, "client_id": proofClient, "vless_uuid": proofUUID, "hy2_auth": proofAuth, "salamander_password": proofPSK, "host": "127.0.0.1", "vless_port": 23078, "hy2_port": 23178, "server_name": proofSNI, "vless_flow": "xtls-rprx-vision", "vless_alpn": []string{"http/1.1"}, "hy2_alpn": []string{"h3"}, "pin_sha256": pin, "marker": "xui-static-links-proof-1978", "marker_url": "http://127.0.0.1:23378/marker", "filename": "xui-links.txt", "media_type": "text/plain; charset=utf-8", "source": "applied"})
	} else {
		writeJSON(filepath.Join(root, "request.json"), map[string]any{"client_id": proofClient, "format": "raw", "selection": []any{selection("ws-proof-1980", 23080, pin), selection("grpc-proof-1980", 23180, pin), selection("xhttp-proof-1980", 23280, pin)}})
		writeJSON(filepath.Join(root, "literal-input.json"), map[string]any{"typed_inbounds": inbounds, "raw_patch": json.RawMessage(patch), "binding": map[string]any{"node_id": proofNode, "client_id": proofClient, "inbound_ids": inboundIDs, "enabled": true}})
	}

	write(filepath.Join(root, "prepared-core.json"), frozen.Compiled.JSON)
	fmt.Println("prepared existing-provider fixture; no revision/applied/Push; root=" + root)
}

func stringPointer(s string) *string { return &s }
func selection(id string, port int, pin string) map[string]any {
	return map[string]any{"node_id": proofNode, "inbound_id": id, "advertised": map[string]any{"host": "127.0.0.1", "port": port}, "tls": map[string]any{"server_name": proofSNI, "pin_sha256": pin}}
}
func write(path string, data []byte) { must(os.WriteFile(path, data, 0600)) }
func writeJSON(path string, value any) {
	b, err := json.MarshalIndent(value, "", "  ")
	must(err)
	write(path, append(b, '\n'))
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
func certificates(root string) string {
	now := time.Now().UTC()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(err)
	ca := &x509.Certificate{SerialNumber: big.NewInt(1978), Subject: pkix.Name{CommonName: "XUI static proof private CA"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	must(err)
	serverKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(err)
	server := &x509.Certificate{SerialNumber: big.NewInt(1979), Subject: pkix.Name{CommonName: proofSNI}, DNSNames: []string{proofSNI}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	serverDER, err := x509.CreateCertificate(rand.Reader, server, ca, &serverKey.PublicKey, caKey)
	must(err)
	keyDER, err := x509.MarshalPKCS8PrivateKey(serverKey)
	must(err)
	write(filepath.Join(root, "proof-ca.crt"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}))
	write(filepath.Join(root, "node/var/lib/xui/proof-server.crt"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: serverDER}))
	write(filepath.Join(root, "node/var/lib/xui/proof-server.key"), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
	h := sha256.Sum256(serverDER)
	return hex.EncodeToString(h[:])
}

// This private SSH/SFTP fixture transports the original CLI requests. It does
// not fabricate command responses, observations, applied pointers or Tasks.
type proofSSH struct {
	root string
	mu   sync.Mutex
}

func (s *proofSSH) record(kind, command string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(filepath.Join(s.root, "transport.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	must(err)
	defer f.Close()
	must(json.NewEncoder(f).Encode(map[string]any{"at": time.Now().UTC(), "kind": kind, "command": command}))
}
func serveProofSSH(root string) {
	root, err := filepath.Abs(root)
	must(err)
	_, key, err := ed25519.GenerateKey(rand.Reader)
	must(err)
	signer, err := ssh.NewSignerFromKey(key)
	must(err)
	config := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		if meta.User() != "static-proof" || !bytes.Equal(password, []byte(proofSSHPassword)) {
			return nil, errors.New("authentication rejected")
		}
		return nil, nil
	}}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", proofSSHPort))
	must(err)
	defer listener.Close()
	server := &proofSSH{root: root}
	write(filepath.Join(root, "ssh-ready"), []byte("ready"))
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer conn.Close()
			_, channels, requests, err := ssh.NewServerConn(conn, config)
			if err != nil {
				return
			}
			go ssh.DiscardRequests(requests)
			for next := range channels {
				if next.ChannelType() != "session" {
					next.Reject(ssh.UnknownChannelType, "session required")
					continue
				}
				ch, requests, err := next.Accept()
				if err != nil {
					continue
				}
				go server.session(ch, requests)
			}
		}()
	}
}
func (s *proofSSH) session(channel ssh.Channel, requests <-chan *ssh.Request) {
	defer channel.Close()
	for request := range requests {
		if request.Type == "subsystem" {
			var p struct{ Name string }
			if ssh.Unmarshal(request.Payload, &p) != nil || p.Name != "sftp" {
				request.Reply(false, nil)
				return
			}
			request.Reply(true, nil)
			server := sftp.NewRequestServer(channel, sftp.Handlers{FilePut: s})
			_ = server.Serve()
			_ = server.Close()
			return
		}
		if request.Type != "exec" {
			request.Reply(false, nil)
			continue
		}
		var payload struct{ Command string }
		if ssh.Unmarshal(request.Payload, &payload) != nil {
			return
		}
		request.Reply(true, nil)
		s.record("exec", payload.Command)
		var args []string
		switch {
		case payload.Command == "mkdir -p -- /var/lib/xui/inbox":
			must(os.MkdirAll(filepath.Join(s.root, "node/var/lib/xui/inbox"), 0700))
		case payload.Command == "xnode snapshot --json":
			args = []string{"snapshot", "--json"}
		case payload.Command == "xnode traffic eligibility apply --json":
			args = []string{"traffic", "eligibility", "apply", "--json"}
		case payload.Command == "xnode traffic policy apply --json":
			args = []string{"traffic", "policy", "apply", "--json"}
		case strings.HasPrefix(payload.Command, "xnode deploy apply --json --bundle '"):
			remote := strings.TrimSuffix(strings.TrimPrefix(payload.Command, "xnode deploy apply --json --bundle '"), "'")
			args = []string{"deploy", "apply", "--json", "--bundle", filepath.Join(s.root, "node", strings.TrimPrefix(remote, "/"))}
		default:
			channel.SendRequest("exit-status", false, []byte{0, 0, 0, 127})
			return
		}
		status := uint32(0)
		if len(args) > 0 {
			command := []string{"-b", filepath.Join(s.root, "node/etc/xui/agent") + ":/etc/xui/agent", "-b", filepath.Join(s.root, "node/etc/systemd/system") + ":/etc/systemd/system", filepath.Join(s.root, "xnode")}
			cmd := exec.Command("proot", append(command, args...)...)
			cmd.Env = os.Environ()
			cmd.Stdin = channel
			cmd.Stdout = channel
			cmd.Stderr = channel.Stderr()
			if err := cmd.Run(); err != nil {
				var exit *exec.ExitError
				if errors.As(err, &exit) {
					status = uint32(exit.ExitCode())
				} else {
					status = 127
				}
			}
		}
		var raw [4]byte
		binary.BigEndian.PutUint32(raw[:], status)
		channel.SendRequest("exit-status", false, raw[:])
		return
	}
}
func (s *proofSSH) Filewrite(request *sftp.Request) (io.WriterAt, error) {
	s.record("upload", request.Filepath)
	return os.OpenFile(filepath.Join(s.root, "node", strings.TrimPrefix(request.Filepath, "/")), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
}

// VECase is an external, literal input; expected public/native bytes live in a
// separate oracle and are never computed by this preparation executable.
type VECase struct {
	Binding struct {
		NodeID     string   `json:"node_id"`
		ClientID   string   `json:"client_id"`
		InboundIDs []string `json:"inbound_ids"`
		Enabled    bool     `json:"enabled"`
	} `json:"binding"`
	NodePolicy struct {
		QuotaBytes int64                       `json:"quota_bytes"`
		Mode       trafficpolicy.NodeUsageMode `json:"mode"`
	} `json:"node_policy"`
	ClientPolicy struct {
		QuotaBytes int64 `json:"quota_bytes"`
		Enabled    bool  `json:"enabled"`
	} `json:"client_policy"`
	CaseID      string `json:"case_id"`
	CoreVersion string `json:"core_version"`
	NodeID      string `json:"node_id"`
	NodeAlias   string `json:"node_alias"`
	Client      struct {
		ID                   string `json:"id"`
		Name                 string `json:"name"`
		Email                string `json:"email"`
		VLESSUUID            string `json:"vless_uuid"`
		HY2Auth              string `json:"hy2_auth"`
		XrayUserStatIdentity string `json:"xray_user_stat_identity"`
	} `json:"client"`
	InboundID   string                                               `json:"inbound_id"`
	Ports       struct{ SSH, HTTP, Inbound, API, Marker, Socks int } `json:"ports"`
	DecryptionX string                                               `json:"decryption_x"`
	DecryptionY string                                               `json:"decryption_y"`
	WrongPublic string                                               `json:"wrong_public_encryption"`
	Marker      string                                               `json:"marker"`
	Document    drafts.Document                                      `json:"document"`
	SecretKey   string                                               `json:"secret_key_base64"`
}

func veMain() {
	mode, root, inputPath, caseID := os.Args[1], os.Args[2], os.Args[3], os.Args[4]
	generation := strings.HasPrefix(mode, "vg-")
	taskRoot, schema := ".local/pm15-vless-encryption-2171", "xui-ve-proof/v1"
	if generation {
		mode = "ve-" + strings.TrimPrefix(mode, "vg-")
		taskRoot, schema = ".local/vless-encryption-generation", "xui-vless-generation/v1"
	}
	var input struct {
		Schema string   `json:"schema"`
		Cases  []VECase `json:"cases"`
	}
	data, err := os.ReadFile(inputPath)
	must(err)
	must(json.Unmarshal(data, &input))
	if input.Schema != schema {
		panic("VE fixture schema required")
	}
	var c VECase
	for _, item := range input.Cases {
		if item.CaseID == caseID {
			c = item
		}
	}
	if c.CaseID == "" {
		panic("VE case missing")
	}
	proofNode, proofClient, proofUUID, proofAuth, proofStat = c.NodeID, c.Client.ID, c.Client.VLESSUUID, c.Client.HY2Auth, c.Client.XrayUserStatIdentity
	proofSSHPort, proofHTTPPort, proofAPIPort, proofMarkerPort = c.Ports.SSH, c.Ports.HTTP, c.Ports.API, c.Ports.Marker
	proofCredential, proofSSHPassword = "ve-credential-"+c.CaseID, "ve-local-"+c.CaseID
	root, err = filepath.Abs(root)
	must(err)
	if mode == "ve-ssh" {
		serveProofSSH(root)
		return
	}
	if mode == "ve-node-init" {
		result := install.NewBootstrapper().InitNode(install.InitNodeConfig{Root: filepath.Join(root, "node"), NodeID: c.NodeID, StateDBPath: filepath.Join(root, "node/var/lib/xui/state.db"), AgentBinary: filepath.Join(root, "xnode-agent"), DryRun: true})
		must(result.Err())
		return
	}
	cwd, err := os.Getwd()
	must(err)
	if !strings.HasPrefix(root, filepath.Join(cwd, taskRoot)+string(os.PathSeparator)) {
		panic("VE materials must stay in assigned task root")
	}
	ctx := context.Background()
	if mode == "ve-prepare" {
		if _, err := os.Lstat(root); !os.IsNotExist(err) {
			panic("VE root must be new")
		}
		must(os.MkdirAll(filepath.Join(root, "node/var/lib/xui"), 0700))
	}
	cfg := app.ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: 5 * time.Second}
	db, err := app.OpenControllerDB(ctx, cfg)
	must(err)
	defer db.Close()
	tx := storecore.NewTransactor(db)
	cr := storeclients.NewRepository(db, tx)
	dr := storedrafts.NewRepository(db, tx)
	if mode == "ve-receipt" {
		source, err := drafts.NewAppliedExportSourceReader(tx, dr, dr).ReadAppliedExportSource(ctx, c.NodeID)
		must(err)
		saved, err := drafts.NewPreviewService(tx, dr, cr).CompileFrozen(ctx, c.NodeID)
		must(err)
		writeJSON(filepath.Join(root, "persistent-applied.json"), source)
		writeJSON(filepath.Join(root, "persistent-saved.json"), saved)
		return
	}
	if mode != "ve-prepare" {
		panic("unknown VE prepare mode")
	}
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	key, err := base64.StdEncoding.DecodeString(c.SecretKey)
	must(err)
	codec := credentials.NewSecretCodec(key)
	must(codec.Err())
	write(filepath.Join(root, "secret-key"), []byte(c.SecretKey+"\n"))
	secret := codec.Value().Encode([]byte(proofSSHPassword))
	must(secret.Err())
	_, err = storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: proofCredential, Name: "VE local proof", Kind: credentials.CredentialKindPassword, Username: "static-proof", EncryptedSecret: secret.Value()})
	must(err)
	_, err = storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: c.NodeID, Alias: c.NodeAlias, Host: "127.0.0.1", SSHPort: c.Ports.SSH, CredentialID: proofCredential})
	must(err)
	_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: c.Client.ID, Name: c.Client.Name, Email: c.Client.Email, VLESSUUID: c.Client.VLESSUUID, HY2Auth: c.Client.HY2Auth, XrayUserStatIdentity: c.Client.XrayUserStatIdentity})
	must(err)
	binding := clients.NodeClientBinding{NodeID: c.NodeID, ClientID: c.Client.ID, InboundIDs: []string{c.InboundID}, Enabled: true}
	if generation {
		binding = clients.NodeClientBinding{NodeID: c.Binding.NodeID, ClientID: c.Binding.ClientID, InboundIDs: c.Binding.InboundIDs, Enabled: c.Binding.Enabled}
	}
	_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, binding)
	must(err)
	pr := storetraffic.NewRepository(db)
	nodePolicy := traffic.NodeQuotaPolicy{NodeID: c.NodeID, QuotaBytes: 1073741824, Mode: trafficpolicy.NodeUsageModeSumInOut}
	if generation {
		nodePolicy = traffic.NodeQuotaPolicy{NodeID: c.NodeID, QuotaBytes: c.NodePolicy.QuotaBytes, Mode: c.NodePolicy.Mode}
	}
	_, err = pr.PutNodeQuota(ctx, nodePolicy)
	must(err)
	clientPolicy := traffic.GlobalClientPolicy{ClientID: c.Client.ID, QuotaBytes: 1073741824, Enabled: true}
	if generation {
		clientPolicy = traffic.GlobalClientPolicy{ClientID: c.Client.ID, QuotaBytes: c.ClientPolicy.QuotaBytes, Enabled: c.ClientPolicy.Enabled}
	}
	_, err = pr.PutClientPolicy(ctx, clientPolicy)
	must(err)
	doc := c.Document
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, c.NodeID, drafts.Patch{Inbounds: &doc.Inbounds, Outbounds: &doc.Outbounds, Core: &doc.Core, RawPatch: &doc.RawPatch})
	must(err)
	preview := drafts.NewPreviewService(tx, dr, cr)
	frozen, err := preview.CompileFrozen(ctx, c.NodeID)
	must(err)
	if frozen.Draft.LastAppliedRevision != "" {
		panic("VE prepare must not mark applied")
	}
	writeJSON(filepath.Join(root, "prepared-frozen.json"), frozen)
	write(filepath.Join(root, "prepared-core.json"), frozen.Compiled.JSON)
	selection := ex.Selection{NodeID: c.NodeID, InboundID: c.InboundID, Advertised: ex.Advertised{Host: "127.0.0.1", Port: c.Ports.Inbound}}
	request := ex.ExportRequest{ClientID: c.Client.ID, Source: "saved_draft", Format: "xray_json", LocalSOCKSPort: &c.Ports.Socks, Selection: []ex.Selection{selection}}
	nr := storenodes.NewRepository(db, tx)
	ledger := storetraffic.NewContributionRepository(db)
	exporter := ex.NewService(cr, nr, traffic.NewClientNodeReader(cr, ledger), traffic.NewClientEligibilityService(pr, ledger), traffic.NewPolicyService(pr, nr, cr, nil, nil), nil, preview, nil)
	result, err := exporter.ExportStaticSubscription(ctx, request)
	must(err)
	writeJSON(filepath.Join(root, "seam-result.json"), result)
	if result.Artifact == nil {
		panic("VE seam artifact missing")
	}
	write(filepath.Join(root, "seam-native.json"), []byte(result.Artifact.Content))
	request.Source = "applied"
	writeJSON(filepath.Join(root, "request.json"), request)
	writeJSON(filepath.Join(root, "binding.json"), binding)
	writeJSON(filepath.Join(root, "controller.json"), map[string]any{"database": map[string]any{"path": cfg.DatabasePath, "busy_timeout": "5s"}, "http": map[string]any{"enabled": true, "bind_address": "127.0.0.1", "port": c.Ports.HTTP}, "https": map[string]any{"enabled": false}, "secret_codec": map[string]any{"key_file": filepath.Join(root, "secret-key")}})
	fmt.Println("VE external fixture compiled through original source/renderer/native; no revision/applied/Push")
}
