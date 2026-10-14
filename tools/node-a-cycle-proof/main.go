package main

import (
	"context"
	"encoding/json"
	"fmt"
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
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func must(e error) {
	if e != nil {
		panic(e)
	}
}

type Input struct {
	NodeID  string `json:"node_id"`
	Clients []struct {
		ID      string     `json:"id"`
		UUID    string     `json:"uuid"`
		Enabled bool       `json:"enabled"`
		Expiry  *time.Time `json:"expires_at"`
	} `json:"clients"`
	FirstResetAt    time.Time `json:"first_reset_at"`
	IntervalSeconds int64     `json:"interval_seconds"`
	Quota           int64     `json:"quota_bytes"`
	BQuota          int64     `json:"b_quota_bytes"`
	InboundPort     int       `json:"inbound_port"`
	APIAddress      string    `json:"api_address"`
	SSHPort         int       `json:"ssh_port"`
	RemoteRoot      string    `json:"remote_root"`
	TrafficTarget   string    `json:"traffic_target"`
}

func main() {
	if os.Args[1] == "binding" {
		binding, e := xray.NewRuntimeStatusProvider().GetLoadedCore(context.Background())
		fmt.Printf("binding=%+v error=%v\n", binding, e)
		if e != nil {
			os.Exit(1)
		}
		return
	}
	root := os.Args[2]
	raw, e := os.ReadFile(filepath.Join(root, "input.json"))
	must(e)
	var f Input
	must(json.Unmarshal(raw, &f))
	if os.Args[1] == "probe" {
		port, e := strconv.Atoi(os.Args[4])
		must(e)
		targetPort, e := strconv.Atoi(os.Args[7])
		must(e)
		size, e := strconv.Atoi(os.Args[8])
		must(e)
		n, e := probe(os.Args[3], port, os.Args[5], os.Args[6], targetPort, size)
		fmt.Printf("bytes=%d error=%v\n", n, e)
		if e != nil {
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "init-node" {
		r := install.NewBootstrapper().InitNode(install.InitNodeConfig{NodeID: f.NodeID, Root: f.RemoteRoot + "/init", StateDBPath: f.RemoteRoot + "/var/state.db", AgentBinary: f.RemoteRoot + "/bin/xnode-agent", DryRun: true})
		must(r.Err())
		return
	}
	if os.Args[1] == "traffic-server" {
		serveTraffic(root)
		return
	}
	ctx := context.Background()
	db, e := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: root + "/controller.db", DatabaseBusyTimeout: time.Second})
	must(e)
	defer db.Close()
	_, e = app.RunControllerMigrations(ctx, db)
	must(e)
	tx := core.NewTransactor(db)
	// Prepare identity, binding and B fixtures only. Normal UI produces A/plan.
	var profile struct {
		Host     string `json:"host"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	raw, e = os.ReadFile("/work/xui/.local/user-resources/node-test-vm-20261012.json")
	must(e)
	must(json.Unmarshal(raw, &profile))
	codec, e := app.LoadControllerSecretCodec(app.ControllerConfig{SecretKeyFile: root + "/secret.key"})
	must(e)
	encrypted, e := codec.Encode([]byte(profile.Password)).Into()
	must(e)
	_, e = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: f.NodeID + "-credential", Name: "Isolated cycle proof", Kind: credentials.CredentialKindPassword, Username: profile.Username, EncryptedSecret: encrypted})
	must(e)
	_, e = sn.NewRepository(db, tx).Create(ctx, nodes.Node{ID: f.NodeID, Alias: "Cycle proof Node", Host: profile.Host, SSHPort: f.SSHPort, CredentialID: f.NodeID + "-credential"})
	must(e)
	cr := sc.NewRepository(db, tx)
	pr := st.NewRepository(db)
	for _, c := range f.Clients {
		_, e = cr.Create(ctx, clients.GlobalClient{ID: c.ID, Name: c.ID, Email: c.ID + "@proof.test", VLESSUUID: c.UUID, HY2Auth: c.ID + "-fixture", XrayUserStatIdentity: c.ID + "@stats.test"})
		must(e)
		_, e = cr.UpsertBinding(ctx, clients.NodeClientBinding{ClientID: c.ID, NodeID: f.NodeID, InboundIDs: []string{"proof-inbound"}, Enabled: true})
		must(e)
		_, e = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: c.ID, QuotaBytes: f.BQuota, Enabled: c.Enabled, ExpiresAt: c.Expiry})
		must(e)
	}
	doc := drafts.Document{SchemaVersion: drafts.DocumentSchemaVersion, Core: drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: f.APIAddress}, Inbounds: []drafts.InboundConfig{{ID: "proof-inbound", Tag: "proof-inbound", Protocol: ir.ProtocolVLESS, Listen: "0.0.0.0", Port: f.InboundPort, DefaultOutboundID: "proof-direct", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}}}, Outbounds: []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "proof-direct", Tag: "proof-direct", Protocol: ir.ProtocolFreedom}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"}}}, RawPatch: drafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"warning"}}`)}}
	// Official 26.7.28 defaults to blocking private targets. The fixture's
	// normal Draft raw patch permits only its controlled TCP source address.
	patch, e := json.Marshal(map[string]any{"log": map[string]any{"loglevel": "warning"}, "outbounds": []any{map[string]any{"tag": "proof-direct", "protocol": "freedom", "settings": map[string]any{"domainStrategy": "UseIPv4", "finalRules": []any{map[string]any{"action": "allow", "network": "tcp", "ip": []string{f.TrafficTarget + "/32"}}}}}}})
	must(e)
	doc.RawPatch.Value = patch
	raw, e = json.Marshal(map[string]any{"inbounds": doc.Inbounds, "outbounds": doc.Outbounds, "core": doc.Core, "raw_patch": doc.RawPatch})
	must(e)
	must(os.WriteFile(root+"/draft-request.json", raw, 0600))
}
