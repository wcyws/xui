// prepare provisions only original domain fixtures. Templates and instances are
// created exclusively by the normal browser/API in run.mjs; the six legacy
// outbound snapshots below are baseline compatibility fixtures.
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
	storetemplates "github.com/wcyws/xui/internal/controller/store/templates"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/templates"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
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
	"sort"
	"strings"
	"time"
)

type InboundInput struct {
	SourceInboundID string `json:"source_inbound_id"`
	TemplateName    string `json:"template_name"`
	TagV1           string `json:"tag_v1"`
	PortV1          int    `json:"port_v1"`
	TagV2           string `json:"tag_v2"`
	PortV2          int    `json:"port_v2"`
	EditedTag       string `json:"edited_tag"`
	EditedPort      int    `json:"edited_port"`
	UnsavedPort     int    `json:"unsaved_port"`
}
type Input struct {
	SourceID         string       `json:"source_id"`
	TargetID         string       `json:"target_id"`
	ClientID         string       `json:"client_id"`
	DisabledClientID string       `json:"disabled_client_id"`
	TemplatePrefix   string       `json:"template_prefix"`
	ExistingPort     int          `json:"existing_port"`
	APIPort          int          `json:"api_port"`
	Listen           string       `json:"listen"`
	Interface        string       `json:"interface"`
	CertificateFile  string       `json:"certificate_file"`
	KeyFile          string       `json:"key_file"`
	VLESSUUID        string       `json:"vless_uuid"`
	HY2Auth          string       `json:"hy2_auth"`
	StatIdentity     string       `json:"stat_identity"`
	VLESS            InboundInput `json:"vless"`
	Hysteria2        InboundInput `json:"hysteria2"`
	Refs             struct {
		DefaultID  string `json:"default_id"`
		DefaultTag string `json:"default_tag"`
		DialerID   string `json:"dialer_id"`
		DialerTag  string `json:"dialer_tag"`
	} `json:"refs"`
	Outbound struct {
		TemplateName     string `json:"template_name"`
		Tag              string `json:"tag"`
		SourceOutboundID string `json:"source_outbound_id"`
	} `json:"outbound"`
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
	credentialID := input.TemplatePrefix + "-credential"
	_, e = storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: credentialID, Name: input.TemplatePrefix, Kind: credentials.CredentialKindPrivateKey, Username: "proof", EncryptedSecret: secret.Value()})
	must(e)
	for _, id := range []string{input.SourceID, input.TargetID} {
		_, e = storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: id, Alias: id, Host: "127.0.0.1", SSHPort: 22, CredentialID: credentialID})
		must(e)
	}
	cr := storeclients.NewRepository(db, tx)
	_, e = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: input.ClientID, Name: input.TemplatePrefix, Email: input.TemplatePrefix + "@example.test", VLESSUUID: input.VLESSUUID, HY2Auth: input.HY2Auth, XrayUserStatIdentity: input.StatIdentity})
	must(e)
	dr := storedrafts.NewRepository(db, tx)
	patch := drafts.NewPatchService(dr)
	source := document(input)
	source.Inbounds = []drafts.InboundConfig{inboundCarrier(input, ir.ProtocolVLESS, input.VLESS.SourceInboundID), inboundCarrier(input, ir.ProtocolHysteria2, input.Hysteria2.SourceInboundID)}
	source.Outbounds = nil
	tr := storetemplates.NewRepository(db, tx)
	for n, p := range []ir.ProtocolKind{ir.ProtocolFreedom, ir.ProtocolBlackhole, ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolHysteria2, ir.ProtocolWireGuard} {
		v := outboundCarrier(input)
		v.ID = fmt.Sprintf("legacy-source-%d", n)
		if p == ir.ProtocolHTTP {
			v.ID = input.Outbound.SourceOutboundID
		}
		v.Tag = fmt.Sprintf("legacy-source-tag-%d", n)
		v.Protocol = p
		source.Outbounds = append(source.Outbounds, v)
		payload, err := json.Marshal(templates.OutboundSnapshot{SchemaVersion: templates.OutboundTemplateSchema, Type: "outbound", Version: 1, Source: templates.TemplateSource{NodeID: input.SourceID, OutboundID: v.ID, DraftVersion: 2, SavedAt: time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)}, Outbound: v})
		must(err)
		_, err = tr.Create(ctx, templates.Template{ID: fmt.Sprintf("%s-legacy-%d", input.TemplatePrefix, n), Name: fmt.Sprintf("%s legacy %s", input.TemplatePrefix, p), Payload: payload})
		must(err)
	}
	_, e = patch.PatchDraft(ctx, input.SourceID, drafts.Patch{Outbounds: &source.Outbounds, Inbounds: &source.Inbounds, Core: &source.Core, RawPatch: &source.RawPatch})
	must(e)
	target := document(input)
	_, e = patch.PatchDraft(ctx, input.TargetID, drafts.Patch{Outbounds: &target.Outbounds, Inbounds: &target.Inbounds, Core: &target.Core, RawPatch: &target.RawPatch})
	must(e)
	_, e = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: input.TargetID, ClientID: input.ClientID, InboundIDs: []string{"inbound-1"}, Enabled: true})
	must(e)
	_, e = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: input.SourceID, ClientID: input.ClientID, InboundIDs: []string{input.VLESS.SourceInboundID, input.Hysteria2.SourceInboundID}, Enabled: true})
	must(e)
	_, e = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: input.DisabledClientID, Name: input.TemplatePrefix + " disabled", Email: input.TemplatePrefix + "-disabled@example.test", VLESSUUID: "7e1b208d-030d-4b4e-9985-984b4b1b4113", HY2Auth: input.TemplatePrefix + "-disabled-auth", XrayUserStatIdentity: input.TemplatePrefix + "-disabled-stat"})
	must(e)
	_, e = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: input.TargetID, ClientID: input.DisabledClientID, InboundIDs: []string{"inbound-2", "inbound-4"}, Enabled: false})
	must(e)
	_, e = db.Exec(`INSERT INTO node_snapshots(node_id,state,observed_at) VALUES(?,'ready','2026-10-09T00:00:00Z')`, input.TargetID)
	must(e)
	frozen, e := drafts.NewPreviewService(tx, dr, cr).CompileFrozen(ctx, input.TargetID)
	must(e)
	_, e = dr.CreateRevision(ctx, drafts.NodeRevision{RevisionID: input.TemplatePrefix + "-revision", Frozen: frozen})
	must(e)
	must(dr.SetAppliedRevision(ctx, input.TargetID, input.TemplatePrefix+"-revision"))
	pr := storetraffic.NewRepository(db)
	_, e = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: input.TargetID, QuotaBytes: 987654321, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(e)
	_, e = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: input.ClientID, QuotaBytes: 123456789, Enabled: true})
	must(e)
	_, e = storetraffic.NewContributionRepository(db).IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{NodeID: input.TargetID, Source: input.TemplatePrefix, Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: input.ClientID, UplinkTotal: 123, DownlinkTotal: 456, UpdatedAt: time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)}}})
	must(e)
	tasks := storetasks.NewRepository(db, tx)
	_, e = tasks.Create(ctx, contracttask.Task{ID: input.TemplatePrefix + "-task", Kind: "proof.history", NodeID: &input.TargetID, Payload: json.RawMessage(`{"sentinel":18446744073709551615}`), Status: contracttask.StatusQueued})
	must(e)
	_, e = tasks.UpdateStatus(ctx, input.TemplatePrefix+"-task", contracttask.StatusSuccess, "history", 100)
	must(e)
	write(*output, map[string]any{"input": input, "old_migrations": old, "forward": forward, "reopen": reopened, "source": source, "target": target})
}
func document(i Input) drafts.Document {
	return drafts.Document{SchemaVersion: drafts.DocumentSchemaVersion, Inbounds: []drafts.InboundConfig{{ID: "inbound-1", Tag: i.TemplatePrefix + "-existing", Protocol: ir.ProtocolVLESS, Listen: i.Listen, Port: i.ExistingPort, DefaultOutboundID: i.Refs.DefaultID, ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}, UIOnlyFields: map[string]string{"witness": i.TemplatePrefix}}}, Outbounds: []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: i.Refs.DefaultID, Tag: i.Refs.DefaultTag, Protocol: ir.ProtocolFreedom}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"}}, {OutboundConfig: ir.OutboundConfig{ID: i.Refs.DialerID, Tag: i.Refs.DialerTag, Protocol: ir.ProtocolFreedom}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIP"}}}, Core: drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: fmt.Sprintf("127.0.0.1:%d", i.APIPort)}, RawPatch: drafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"warning"}}`)}}
}
func ptr[T any](v T) *T { return &v }
func inboundCarrier(i Input, p ir.ProtocolKind, id string) drafts.InboundConfig {
	c := drafts.InboundConfig{ID: id, Tag: i.TemplatePrefix + "-source-" + string(p), Protocol: p, Listen: i.Listen, Port: i.VLESS.PortV1, DefaultOutboundID: i.Refs.DefaultID, ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), UIOnlyFields: map[string]string{"witness": i.TemplatePrefix}, Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "template.fixture.test", ALPN: []string{"h2", "http/1.1"}, Certificates: []security.TLSCertificate{{CertificateFile: i.CertificateFile, KeyFile: i.KeyFile, OCSPStapling: 3600}}}}, Sockopt: advanced.SockoptConfig{Interface: i.Interface, TCPFastOpen: false, CustomSockopt: []advanced.CustomSockoptConfig{}}, XMUX: advanced.XMUXConfig{HKeepAlivePeriod: 0}}
	if p == ir.ProtocolVLESS {
		c.Sockopt.DialerProxy = "source-dialer-secret"
	} else {
		c.Port = i.Hysteria2.PortV1
		c.ProtocolConfig = json.RawMessage(`{"version":2}`)
		c.Transport = transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, Auth: i.TemplatePrefix + "-opaque-transport-auth", Masquerade: &transport.HysteriaMasqueradeSettings{Type: ptr("file"), Dir: ptr("/fixture/" + i.TemplatePrefix), RewriteHost: ptr(false), StatusCode: ptr(int32(0))}}}
		c.Security.TLS.ALPN = []string{"h3"}
	}
	return c
}
func outboundCarrier(i Input) drafts.OutboundConfig {
	max := int64(9223372036854775807)
	zero := false
	return drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ProtocolConfig: json.RawMessage(`{"max":18446744073709551615,"zero":0,"order":[2,1]}`), UIOnlyFields: map[string]string{"witness": i.TemplatePrefix}}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"}, Blackhole: outbound.BlackholeConfig{Response: outbound.BlackholeResponse{Type: outbound.BlackholeResponseNone}}, HTTP: outbound.HTTPConfig{Address: i.Listen, Port: i.VLESS.PortV1, Username: i.TemplatePrefix + "-username", Password: i.HY2Auth}, Socks: outbound.SocksConfig{Address: i.Listen, Port: i.VLESS.PortV1, Username: i.TemplatePrefix + "-username", Password: i.HY2Auth}, Hysteria2: outbound.Hysteria2Config{Address: i.Listen, Port: i.Hysteria2.PortV1, Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, Auth: i.HY2Auth}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "fixture.test"}}}, WireGuard: outbound.WireGuardConfig{PrivateKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", Addresses: []string{"10.0.0.2/32"}, Peers: []outbound.WireGuardPeerConfig{{PublicKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", PreSharedKey: i.HY2Auth, Endpoint: "127.0.0.1:51820"}}, Reserved: []byte{0, 2, 1}}, VLESS: outbound.VLESSConfig{ServiceUUID: i.TemplatePrefix + "-inactive", Transport: transport.Config{XHTTP: &transport.XHTTPSettings{ScMaxBufferedPosts: &max, NoSSEHeader: &zero}}}}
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
		rows, e := db.Query(`SELECT * FROM "` + table + `"`)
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
		sort.Slice(values, func(i, j int) bool {
			a, _ := json.Marshal(values[i])
			b, _ := json.Marshal(values[j])
			return string(a) < string(b)
		})
		result[table] = values
	}
	rows, e := db.Query(`SELECT type,name,tbl_name,sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY type,name`)
	must(e)
	schema := []map[string]any{}
	for rows.Next() {
		var kind, name, table string
		var sqlText sql.NullString
		must(rows.Scan(&kind, &name, &table, &sqlText))
		schema = append(schema, map[string]any{"type": kind, "name": name, "table": table, "sql": sqlText.String})
	}
	must(rows.Close())
	result["schema"] = schema
	write(output, result)
}
