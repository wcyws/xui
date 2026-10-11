package main

import (
	"context"
	"encoding/json"
	"fmt"
	ct "github.com/wcyws/xui/internal/contracts/traffic"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	sc "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	cred "github.com/wcyws/xui/internal/controller/store/credentials"
	sn "github.com/wcyws/xui/internal/controller/store/nodes"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/install"
	nc "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

type Input struct {
	Client      string `json:"client_id"`
	Other       string `json:"other_client_id"`
	Node        string `json:"node_id"`
	Missing     string `json:"unobserved_node_id"`
	Empty       string `json:"empty_client_id"`
	Expiry      string `json:"expires_at"`
	Quota       int64  `json:"quota_bytes"`
	UUID        string `json:"vless_uuid"`
	History     string `json:"historical_node_id"`
	HistoryUp   int64  `json:"historical_uplink"`
	HistoryDown int64  `json:"historical_downlink"`
}

func readInput(root string) Input {
	var f Input
	b, e := os.ReadFile(filepath.Join(root, "input.json"))
	must(e)
	must(json.Unmarshal(b, &f))
	return f
}
func main() {
	root := os.Args[2]
	f := readInput(root)
	if os.Args[1] == "node" {
		serveNode(root, f, os.Args[3])
		return
	}
	ctx := context.Background()
	db, e := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: root + "/controller.db", DatabaseBusyTimeout: time.Second})
	must(e)
	defer db.Close()
	tx := core.NewTransactor(db)
	switch os.Args[1] {
	case "seed":
		_, e = app.RunControllerMigrations(ctx, db)
		must(e)
		codec, e := app.LoadControllerSecretCodec(app.ControllerConfig{SecretKeyFile: root + "/secret.key"})
		must(e)
		encrypted, e := codec.Encode([]byte(pushSSHPassword)).Into()
		must(e)
		_, e = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: "observation-proof-credential", Name: "Local proof only", Kind: credentials.CredentialKindPassword, Username: "root", EncryptedSecret: encrypted})
		must(e)
		var endpoint struct {
			Host string `json:"host"`
			Port int    `json:"port"`
		}
		b, e := os.ReadFile(root + "/node-endpoint.json")
		must(e)
		must(json.Unmarshal(b, &endpoint))
		nr := sn.NewRepository(db, tx)
		for _, n := range []nodes.Node{{ID: f.Node, Alias: "Observed Node", Host: endpoint.Host, SSHPort: endpoint.Port, CredentialID: "observation-proof-credential"}, {ID: f.Missing, Alias: "Unobserved Node", Host: "127.0.0.1", SSHPort: 1, CredentialID: "observation-proof-credential"}} {
			_, e = nr.Create(ctx, n)
			must(e)
		}
		cr := sc.NewRepository(db, tx)
		for _, c := range []clients.GlobalClient{{ID: f.Client, Name: "Observation Client", Email: f.Client + "@proof.test", VLESSUUID: f.UUID, HY2Auth: "proof-only", XrayUserStatIdentity: f.Client + "@stats.test"}, {ID: f.Other, Name: "Other Client", Email: f.Other + "@proof.test", VLESSUUID: "22222222-2222-4222-8222-222222222222", HY2Auth: "other", XrayUserStatIdentity: f.Other + "@stats.test"}, {ID: f.Empty, Name: "No Binding", Email: f.Empty + "@proof.test", VLESSUUID: "33333333-3333-4333-8333-333333333333", HY2Auth: "empty", XrayUserStatIdentity: f.Empty + "@stats.test"}} {
			_, e = cr.Create(ctx, c)
			must(e)
		}
		for _, id := range []string{f.Client, f.Other} {
			_, e = cr.UpsertBinding(ctx, clients.NodeClientBinding{ClientID: id, NodeID: f.Node, InboundIDs: []string{"proof-inbound"}, Enabled: true})
			must(e)
		}
		_, e = cr.UpsertBinding(ctx, clients.NodeClientBinding{ClientID: f.Client, NodeID: f.Missing, InboundIDs: []string{}, Enabled: false})
		must(e)
		_, e = nr.Create(ctx, nodes.Node{ID: f.History, Alias: "Historical unbound", Host: "127.0.0.1", SSHPort: 1, CredentialID: "observation-proof-credential"})
		must(e)
		_, e = st.NewContributionRepository(db).IngestClientContributions(ctx, ct.TrafficContributionSnapshot{NodeID: f.History, Source: "explicit-history-fixture", Clients: []ct.DirectionalTrafficObservation{{ScopeID: f.Client, UplinkTotal: f.HistoryUp, DownlinkTotal: f.HistoryDown, UpdatedAt: time.Date(2026, 10, 9, 1, 2, 3, 7, time.UTC)}}})
		must(e)
		expiry, e := time.Parse(time.RFC3339Nano, f.Expiry)
		must(e)
		p := st.NewRepository(db)
		_, e = p.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: f.Client, QuotaBytes: f.Quota, Enabled: true, ExpiresAt: &expiry})
		must(e)
		_, e = p.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: f.Other, QuotaBytes: 0, Enabled: true})
		must(e)
		_, e = p.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: f.Node, QuotaBytes: f.Quota, Mode: trafficpolicy.NodeUsageModeSumInOut})
		must(e)
		var endpointAPI struct {
			API  string `json:"api"`
			Port int    `json:"inbound_port"`
		}
		b, e = os.ReadFile(root + "/node-api.json")
		must(e)
		must(json.Unmarshal(b, &endpointAPI))
		document := drafts.Document{SchemaVersion: drafts.DocumentSchemaVersion, Core: drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: endpointAPI.API},
			Inbounds:  []drafts.InboundConfig{{ID: "proof-inbound", Tag: "proof-inbound", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: endpointAPI.Port, DefaultOutboundID: "proof-direct", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}}},
			Outbounds: []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "proof-direct", Tag: "proof-direct", Protocol: ir.ProtocolFreedom}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"}}}, RawPatch: drafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"warning"}}`)}}
		b, e = json.Marshal(map[string]any{"inbounds": document.Inbounds, "outbounds": document.Outbounds, "core": document.Core, "raw_patch": document.RawPatch})
		must(e)
		must(os.WriteFile(root+"/draft-request.json", b, 0600))
	case "read-cause":
		codec, e := app.LoadControllerSecretCodec(app.ControllerConfig{SecretKeyFile: root + "/secret.key"})
		must(e)
		c, e := app.BuildController(app.Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: app.NewNetHTTPServer("127.0.0.1:0")})
		must(e)
		_, e = c.Services.ClientObservationReader.GetClientObservation(ctx, f.Client)
		if e == nil {
			panic("expected actual storage failure")
		}
		fmt.Println(e)
	case "center-disabled", "center-enabled":
		p := st.NewRepository(db)
		v, e := p.GetClientPolicy(ctx, f.Client)
		must(e)
		v.Enabled = os.Args[1] == "center-enabled"
		_, e = p.PutClientPolicy(ctx, v)
		must(e)
	case "binding-disabled":
		cr := sc.NewRepository(db, tx)
		bindings, e := cr.ListBindingsByClient(ctx, f.Client)
		must(e)
		for _, v := range bindings {
			if v.NodeID == f.Node {
				v.Enabled = false
				_, e = cr.UpsertBinding(ctx, v)
				must(e)
			}
		}
	default:
		panic("unknown mode")
	}
	must(os.Chmod(root+"/controller.db", 0600))
}
func serveNode(root string, f Input, binary string) {
	if os.Geteuid() != 0 {
		panic("node CLI chroot requires sudo")
	}
	t := &proofT{}
	defer t.close()
	// The accepted production writer uses one initially absent host unit; the
	// isolated manager never calls the host daemon. Preserve existing units.
	lock, e := os.OpenFile("/tmp/xui-1779-production.lock", os.O_CREATE|os.O_RDWR, 0600)
	must(e)
	defer lock.Close()
	must(syscall.Flock(int(lock.Fd()), syscall.LOCK_EX))
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	unit := "/etc/systemd/system/xray.service"
	if _, e = os.Lstat(unit); !os.IsNotExist(e) {
		panic("existing host xray.service preserved; proof cannot use it")
	}
	defer os.Remove(unit)
	n := root + "/n"
	for _, d := range []string{"etc/xui/agent", "run/xui", "var/lib/xui", "usr/local/bin"} {
		must(os.MkdirAll(n+"/"+d, 0700))
	}
	api := fmt.Sprintf("127.0.0.1:%d", pushPort(t))
	active := n + "/var/lib/xui/active.json"
	must(os.WriteFile(active, []byte(`{"outbounds":[{"tag":"prepared-direct","protocol":"freedom"}]}`), 0600))
	pushServiceTools(t, root, binary, active, api)
	cli := n + "/usr/local/bin/xnode"
	build := exec.Command("/usr/local/go/bin/go", "build", "-o", cli, "./cmd/xnode")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, e := build.CombinedOutput(); e != nil {
		panic(fmt.Sprintf("CLI build: %v %s", e, out))
	}
	must(os.WriteFile(n+"/etc/xui/agent/config.json", []byte(fmt.Sprintf(`{"state_db_path":"/var/lib/xui/state.db","ipc_socket_path":"/s","core":{"type":"xray","api_address":%q}}`, api)), 0600))
	state := n + "/var/lib/xui/state.db"
	r := install.NewBootstrapper().InitNode(install.InitNodeConfig{NodeID: f.Node, Root: n, StateDBPath: state, AgentBinary: cli, DryRun: true})
	must(r.Err())
	db, e := nc.OpenStateDB(state)
	must(e)
	defer db.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- agent.RunAgent(ctx, agent.AgentConfig{StateDBPath: state, IPCSocketPath: n + "/s", Core: agent.AgentCoreConfig{Type: "xray", APIAddress: api}})
	}()
	pushWait(t, func() bool { _, e := os.Stat(n + "/s"); return e == nil })
	remote := pushStartSSH(t, n)
	defer remote.close()
	host, portText, _ := net.SplitHostPort(remote.listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	b, e := json.Marshal(map[string]any{"host": host, "port": port})
	must(e)
	must(os.WriteFile(root+"/node-endpoint.json", b, 0600))
	b, e = json.Marshal(map[string]any{"api": api, "inbound_port": pushPort(t)})
	must(e)
	must(os.WriteFile(root+"/node-api.json", b, 0600))
	must(os.WriteFile(root+"/node-ready", []byte("ready"), 0600))
	<-ctx.Done()
	must(<-done)
}
