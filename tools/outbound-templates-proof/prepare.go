// prepare provisions only original domain fixtures. Templates and instances are
// created exclusively by the normal browser/API in run.mjs.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	clientmigrations "github.com/wcyws/xui/migrations/controller/clients"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	draftmigrations "github.com/wcyws/xui/migrations/controller/drafts"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	snapshotmigrations "github.com/wcyws/xui/migrations/controller/snapshots"
	taskmigrations "github.com/wcyws/xui/migrations/controller/tasks"
	trafficmigrations "github.com/wcyws/xui/migrations/controller/traffic"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Input struct {
	SourceID     string `json:"source_id"`
	TargetID     string `json:"target_id"`
	ClientID     string `json:"client_id"`
	TemplateName string `json:"template_name"`
	TagV1        string `json:"tag_v1"`
	TagV2        string `json:"tag_v2"`
	Address      string `json:"address"`
	PortV1       int    `json:"port_v1"`
	PortV2       int    `json:"port_v2"`
	LocalPort    int    `json:"local_port"`
	UnsavedPort  int    `json:"unsaved_port"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	VLESSUUID    string `json:"vless_uuid"`
	HY2Auth      string `json:"hy2_auth"`
	WGKey        string `json:"wg_key"`
	Sentinel     string `json:"sentinel"`
	InboundPort  int    `json:"inbound_port"`
	APIPort      int    `json:"api_port"`
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func write(path string, v any) {
	b, e := json.MarshalIndent(v, "", "  ")
	must(e)
	must(os.WriteFile(path, b, 0600))
}
func main() {
	mode := flag.String("mode", "prepare", "prepare, snapshot, fail-on or fail-off")
	inputPath := flag.String("input", "", "caller private input")
	dbPath := flag.String("db", "", "caller DB")
	keyPath := flag.String("key", "", "caller key")
	output := flag.String("output", "", "private output JSON")
	flag.Parse()
	var input Input
	b, e := os.ReadFile(*inputPath)
	must(e)
	must(json.Unmarshal(b, &input))
	ctx := context.Background()
	if *mode == "prepare" {
		if _, e = os.Stat(*dbPath); !os.IsNotExist(e) {
			panic("fresh DB required")
		}
		if _, e = os.Stat(*keyPath); !os.IsNotExist(e) {
			panic("fresh key required")
		}
		must(os.MkdirAll(filepath.Dir(*dbPath), 0700))
	}
	db, e := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: *dbPath, DatabaseBusyTimeout: 5 * time.Second})
	must(e)
	defer db.Close()
	switch *mode {
	case "snapshot":
		snapshot(db, *output)
		return
	case "fail-on":
		_, e = db.Exec(`CREATE TRIGGER fail_template_proof BEFORE UPDATE ON node_drafts WHEN NEW.node_id=` + sqlLiteral(input.TargetID) + ` BEGIN SELECT RAISE(ABORT,'template_proof_save_failure'); END`)
		must(e)
		return
	case "fail-off":
		_, e = db.Exec(`DROP TRIGGER fail_template_proof`)
		must(e)
		return
	case "prepare":
	default:
		panic("unknown mode")
	}
	defs := []core.Migration{}
	for _, d := range [][]core.Migration{credentialmigrations.Definitions(), nodemigrations.Definitions(), clientmigrations.Definitions(), taskmigrations.Definitions(), snapshotmigrations.Definitions(), draftmigrations.Definitions(), trafficmigrations.Definitions()} {
		defs = append(defs, d...)
	}
	old, e := core.NewMigrator(db, defs).Migrate(ctx)
	must(e)
	if len(old.Applied) != 14 || old.CurrentVersion != 2014 {
		panic("original14 migration boundary differs")
	}
	forward, e := app.RunControllerMigrations(ctx, db)
	must(e)
	if len(forward.Applied) != 1 || forward.CurrentVersion != 3006 {
		panic("template forward migration differs")
	}
	reopened, e := app.RunControllerMigrations(ctx, db)
	must(e)
	if len(reopened.Applied) != 0 {
		panic("migration identity was reapplied")
	}
	key := make([]byte, 32)
	_, e = rand.Read(key)
	must(e)
	must(os.WriteFile(*keyPath, []byte(base64.StdEncoding.EncodeToString(key)+"\n"), 0600))
	codec := credentials.NewSecretCodec(key)
	must(codec.Err())
	secret := codec.Value().Encode([]byte("invalid-private-key-fixture"))
	must(secret.Err())
	tx := core.NewTransactor(db)
	credentialID := input.Sentinel + "-credential"
	_, e = storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: credentialID, Name: input.Sentinel, Kind: credentials.CredentialKindPrivateKey, Username: "proof", EncryptedSecret: secret.Value()})
	must(e)
	for _, id := range []string{input.SourceID, input.TargetID} {
		_, e = storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: id, Alias: id, Host: "127.0.0.1", SSHPort: 22, CredentialID: credentialID})
		must(e)
	}
	cr := storeclients.NewRepository(db, tx)
	_, e = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: input.ClientID, Name: input.Sentinel, Email: input.Sentinel + "@example.test", VLESSUUID: input.VLESSUUID, HY2Auth: input.HY2Auth, XrayUserStatIdentity: input.Sentinel + "-stat"})
	must(e)
	dr := storedrafts.NewRepository(db, tx)
	patch := drafts.NewPatchService(dr)
	source := document(input)
	source.Inbounds = []drafts.InboundConfig{}
	source.Outbounds = nil
	for _, p := range []ir.ProtocolKind{ir.ProtocolFreedom, ir.ProtocolBlackhole, ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolHysteria2, ir.ProtocolWireGuard} {
		v := carrier(input)
		v.ID = "source-" + string(p)
		v.Tag = "source-" + string(p)
		v.Protocol = p
		source.Outbounds = append(source.Outbounds, v)
	}
	_, e = patch.PatchDraft(ctx, input.SourceID, drafts.Patch{Outbounds: &source.Outbounds, Inbounds: &source.Inbounds, Core: &source.Core, RawPatch: &source.RawPatch})
	must(e)
	target := document(input)
	_, e = patch.PatchDraft(ctx, input.TargetID, drafts.Patch{Outbounds: &target.Outbounds, Inbounds: &target.Inbounds, Core: &target.Core, RawPatch: &target.RawPatch})
	must(e)
	_, e = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: input.TargetID, ClientID: input.ClientID, InboundIDs: []string{"target-inbound"}, Enabled: true})
	must(e)
	frozen, e := drafts.NewPreviewService(tx, dr, cr).CompileFrozen(ctx, input.TargetID)
	must(e)
	_, e = dr.CreateRevision(ctx, drafts.NodeRevision{RevisionID: input.Sentinel + "-revision", Frozen: frozen})
	must(e)
	must(dr.SetAppliedRevision(ctx, input.TargetID, input.Sentinel+"-revision"))
	pr := storetraffic.NewRepository(db)
	_, e = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: input.TargetID, QuotaBytes: 987654321, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(e)
	_, e = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: input.ClientID, QuotaBytes: 123456789, Enabled: true})
	must(e)
	_, e = storetraffic.NewContributionRepository(db).IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{NodeID: input.TargetID, Source: input.Sentinel, Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: input.ClientID, UplinkTotal: 123, DownlinkTotal: 456, UpdatedAt: time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)}}})
	must(e)
	tasks := storetasks.NewRepository(db, tx)
	_, e = tasks.Create(ctx, contracttask.Task{ID: input.Sentinel + "-task", Kind: "proof.history", NodeID: &input.TargetID, Payload: json.RawMessage(`{"sentinel":18446744073709551615}`), Status: contracttask.StatusQueued})
	must(e)
	_, e = tasks.UpdateStatus(ctx, input.Sentinel+"-task", contracttask.StatusSuccess, "history", 100)
	must(e)
	write(*output, map[string]any{"input": input, "old_migrations": old, "forward": forward, "reopen": reopened, "source": source, "target": target})
}
func document(i Input) drafts.Document {
	return drafts.Document{SchemaVersion: drafts.DocumentSchemaVersion, Inbounds: []drafts.InboundConfig{{ID: "target-inbound", Tag: "target-inbound", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: i.InboundPort, DefaultOutboundID: "target-existing", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}, UIOnlyFields: map[string]string{"sentinel": i.Sentinel}}}, Outbounds: []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "target-existing", Tag: "target-existing", Protocol: ir.ProtocolFreedom, UIOnlyFields: map[string]string{"sentinel": i.Sentinel}}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"}}}, Core: drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: fmt.Sprintf("127.0.0.1:%d", i.APIPort)}, RawPatch: drafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"warning"}}`)}}
}
func carrier(i Input) drafts.OutboundConfig {
	max := int64(9223372036854775807)
	zero := false
	return drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ProtocolConfig: json.RawMessage(`{"max":18446744073709551615,"zero":0,"order":[2,1]}`), UIOnlyFields: map[string]string{"sentinel": i.Sentinel}}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"}, Blackhole: outbound.BlackholeConfig{Response: outbound.BlackholeResponse{Type: outbound.BlackholeResponseNone}}, HTTP: outbound.HTTPConfig{Address: i.Address, Port: i.PortV1, Username: i.Username, Password: i.Password, UserLevel: 0}, Socks: outbound.SocksConfig{Address: i.Address, Port: i.PortV1, Username: i.Username, Password: i.Password}, Hysteria2: outbound.Hysteria2Config{Address: i.Address, Port: i.PortV1, Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, Auth: i.HY2Auth}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "proof.example.test"}}}, WireGuard: outbound.WireGuardConfig{PrivateKey: i.WGKey, Addresses: []string{"10.0.0.2/32"}, Peers: []outbound.WireGuardPeerConfig{{PublicKey: i.WGKey, PreSharedKey: i.Password, Endpoint: "127.0.0.1:51820"}}, Reserved: []byte{0, 2, 1}}, VLESS: outbound.VLESSConfig{ServiceUUID: i.Sentinel + "-inactive", Transport: transport.Config{XHTTP: &transport.XHTTPSettings{ScMaxBufferedPosts: &max, NoSSEHeader: &zero}}}}
}
func sqlLiteral(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
func snapshot(db *sql.DB, output string) {
	names, e := db.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	must(e)
	var tables []string
	for names.Next() {
		var n string
		must(names.Scan(&n))
		tables = append(tables, n)
	}
	must(names.Close())
	result := map[string]any{}
	for _, table := range tables {
		rows, e := db.Query(`SELECT * FROM "` + table + `" ORDER BY rowid`)
		must(e)
		cols, e := rows.Columns()
		must(e)
		values := []map[string]any{}
		for rows.Next() {
			v := make([]any, len(cols))
			ptr := make([]any, len(cols))
			for i := range v {
				ptr[i] = &v[i]
			}
			must(rows.Scan(ptr...))
			record := map[string]any{}
			for i, c := range cols {
				if b, ok := v[i].([]byte); ok {
					record[c] = map[string]any{"blob_hex": hex.EncodeToString(b)}
				} else {
					record[c] = v[i]
				}
			}
			values = append(values, record)
		}
		must(rows.Err())
		must(rows.Close())
		result[table] = values
	}
	write(output, result)
}
