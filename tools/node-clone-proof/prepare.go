// Private fixtures and whole-database observations for the normal node-clone proof.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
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
	templatemigrations "github.com/wcyws/xui/migrations/controller/templates"
	trafficmigrations "github.com/wcyws/xui/migrations/controller/traffic"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Entry struct {
	ID          string `json:"id"`
	Tag         string `json:"tag"`
	Port        int    `json:"port"`
	EditedTag   string `json:"edited_tag"`
	EditedPort  int    `json:"edited_port"`
	UnsavedPort int    `json:"unsaved_port"`
}
type CloneRequest struct {
	Alias      string `json:"alias"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Credential string `json:"credential"`
	APIAddress string `json:"api_address"`
}
type Input struct {
	FixtureID             string                      `json:"fixture_id"`
	SourceID              string                      `json:"source_id"`
	ZeroSourceID          string                      `json:"zero_source_id"`
	MissingPolicySourceID string                      `json:"missing_policy_source_id"`
	MissingDraftSourceID  string                      `json:"missing_draft_source_id"`
	UnsupportedSourceID   string                      `json:"unsupported_source_id"`
	GuardNodeID           string                      `json:"guard_node_id"`
	ClientID              string                      `json:"client_id"`
	GuardClientID         string                      `json:"guard_client_id"`
	SourceCredentialID    string                      `json:"source_credential_id"`
	NewCredentialID       string                      `json:"new_credential_id"`
	SourceHost            string                      `json:"source_host"`
	SourceSSHPort         int                         `json:"source_ssh_port"`
	SourceQuota           int64                       `json:"source_quota"`
	SourceQuotaV2         int64                       `json:"source_quota_v2"`
	SourceMode            trafficpolicy.NodeUsageMode `json:"source_mode"`
	SourceModeV2          trafficpolicy.NodeUsageMode `json:"source_mode_v2"`
	Clone                 CloneRequest                `json:"clone"`
	ZeroClone             CloneRequest                `json:"zero_clone"`
	MissingPolicyClone    CloneRequest                `json:"missing_policy_clone"`
	RetryClone            CloneRequest                `json:"retry_clone"`
	Listen                string                      `json:"listen"`
	Interface             string                      `json:"interface"`
	CertificateFile       string                      `json:"certificate_file"`
	KeyFile               string                      `json:"key_file"`
	SourceAPIAddress      string                      `json:"source_api_address"`
	VLESSUUID             string                      `json:"vless_uuid"`
	HY2Auth               string                      `json:"hy2_auth"`
	StatIdentity          string                      `json:"stat_identity"`
	VLESS                 Entry                       `json:"vless"`
	Hysteria2             Entry                       `json:"hysteria2"`
	Outbounds             struct {
		Freedom   Entry `json:"freedom"`
		Blackhole Entry `json:"blackhole"`
		Socks     Entry `json:"socks"`
		HTTP      Entry `json:"http"`
		Hysteria2 Entry `json:"hysteria2"`
		WireGuard Entry `json:"wireguard"`
	} `json:"outbounds"`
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
func ptr[T any](v T) *T { return &v }
func main() {
	mode := flag.String("mode", "prepare", "prepare, snapshot, fail-on or fail-off")
	inputPath := flag.String("input", "", "caller input")
	dbPath := flag.String("db", "", "fresh SQLite")
	keyPath := flag.String("key", "", "fresh key")
	output := flag.String("output", "", "observation JSON")
	flag.Parse()
	b, e := os.ReadFile(*inputPath)
	must(e)
	var i Input
	must(json.Unmarshal(b, &i))
	ctx := context.Background()
	if *mode == "prepare" {
		for _, p := range []string{*dbPath, *keyPath} {
			if _, e = os.Stat(p); !os.IsNotExist(e) {
				panic("fresh DB/key required")
			}
		}
		must(os.MkdirAll(filepath.Dir(*dbPath), 0700))
		must(os.MkdirAll(filepath.Dir(*keyPath), 0700))
	}
	db, e := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: *dbPath, DatabaseBusyTimeout: 5 * time.Second})
	must(e)
	defer db.Close()
	switch *mode {
	case "snapshot":
		snapshot(db, *output)
		return
	case "fail-on":
		_, e = db.Exec(`CREATE TRIGGER fail_node_clone_proof BEFORE UPDATE ON node_drafts WHEN (SELECT alias FROM nodes WHERE id=NEW.node_id)=` + sqlLiteral(i.RetryClone.Alias) + ` BEGIN SELECT RAISE(ABORT,'node_clone_after_node_insert_sql_cause'); END`)
		must(e)
		return
	case "fail-off":
		_, e = db.Exec(`DROP TRIGGER fail_node_clone_proof`)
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
		panic("original14 differs")
	}
	forward, e := app.RunControllerMigrations(ctx, db)
	must(e)
	if len(forward.Applied) != 1 || forward.CurrentVersion != 3006 {
		panic("forward differs")
	}
	reopen, e := app.RunControllerMigrations(ctx, db)
	must(e)
	if len(reopen.Applied) != 0 {
		panic("reapplied migration")
	}
	key := make([]byte, 32)
	_, e = rand.Read(key)
	must(e)
	must(os.WriteFile(*keyPath, []byte(base64.StdEncoding.EncodeToString(key)+"\n"), 0600))
	must(os.Chmod(*keyPath, 0600))
	codec := credentials.NewSecretCodec(key)
	must(codec.Err())
	secret := codec.Value().Encode([]byte("invalid-private-key-fixture"))
	must(secret.Err())
	tx := core.NewTransactor(db)
	for _, id := range []string{i.SourceCredentialID, i.NewCredentialID} {
		_, e = storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: id, Name: id, Kind: credentials.CredentialKindPrivateKey, Username: "proof", EncryptedSecret: secret.Value()})
		must(e)
	}
	nr := storenodes.NewRepository(db, tx)
	dr := storedrafts.NewRepository(db, tx)
	source := document(i)
	for _, id := range []string{i.SourceID, i.ZeroSourceID, i.MissingPolicySourceID, i.MissingDraftSourceID, i.UnsupportedSourceID, i.GuardNodeID} {
		_, e = nr.Create(ctx, nodes.Node{ID: id, Alias: id, Host: i.SourceHost, SSHPort: i.SourceSSHPort, CredentialID: i.SourceCredentialID})
		must(e)
		if id == i.MissingDraftSourceID {
			continue
		}
		d, e := dr.GetOrCreate(ctx, id)
		must(e)
		d.Version = 7
		d.Document = source
		if id == i.UnsupportedSourceID {
			d.Document = document(i)
			d.Document.Inbounds[0].Protocol = ir.ProtocolKind("trojan")
		}
		_, e = drafts.NewReplaceService(dr).ReplaceDraft(ctx, d)
		must(e)
	}
	cr := storeclients.NewRepository(db, tx)
	_, e = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: i.ClientID, Name: i.FixtureID, Email: i.FixtureID + "@example.test", VLESSUUID: i.VLESSUUID, HY2Auth: i.HY2Auth, XrayUserStatIdentity: i.StatIdentity})
	must(e)
	_, e = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: i.GuardClientID, Name: i.FixtureID + " guard", Email: i.FixtureID + "-guard@example.test", VLESSUUID: "7e1b208d-030d-4b4e-9985-984b4b1b4113", HY2Auth: i.FixtureID + "-guard-auth", XrayUserStatIdentity: i.FixtureID + "-guard-stat"})
	must(e)
	_, e = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: i.SourceID, ClientID: i.ClientID, InboundIDs: []string{i.VLESS.ID, i.Hysteria2.ID}, Enabled: true})
	must(e)
	_, e = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: i.GuardNodeID, ClientID: i.GuardClientID, InboundIDs: []string{}, Enabled: false})
	must(e)
	frozen, e := drafts.NewPreviewService(tx, dr, cr).CompileFrozen(ctx, i.SourceID)
	must(e)
	_, e = dr.CreateRevision(ctx, drafts.NodeRevision{RevisionID: i.FixtureID + "-source-revision", Frozen: frozen})
	must(e)
	must(dr.SetAppliedRevision(ctx, i.SourceID, i.FixtureID+"-source-revision"))
	_, e = db.Exec(`INSERT INTO node_ssh_host_keys(node_id,algorithm,public_key,fingerprint,first_seen_at,updated_at,endpoint,confirmed,trust_version) VALUES(?,'ssh-ed25519',?,'proof-fingerprint','2026-10-10T00:00:00Z','2026-10-10T00:00:00Z',?,1,3)`, i.SourceID, []byte(i.FixtureID+"-source-public-key"), i.SourceHost+":"+fmt.Sprint(i.SourceSSHPort))
	must(e)
	pr := storetraffic.NewRepository(db)
	_, e = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: i.SourceID, QuotaBytes: i.SourceQuota, Mode: i.SourceMode})
	must(e)
	_, e = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: i.ZeroSourceID, QuotaBytes: 0, Mode: trafficpolicy.NodeUsageModeOutboundOnly})
	must(e)
	_, e = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: i.GuardNodeID, QuotaBytes: 246813579, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(e)
	_, e = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: i.ClientID, QuotaBytes: 123456789, Enabled: true})
	must(e)
	_, e = storetraffic.NewContributionRepository(db).IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{NodeID: i.SourceID, Source: i.FixtureID, Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: i.ClientID, UplinkTotal: 123, DownlinkTotal: 456, UpdatedAt: time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC)}}})
	must(e)
	_, e = db.Exec(`INSERT INTO node_snapshots(node_id,state,observed_at) VALUES(?,'ready','2026-10-10T00:00:00Z')`, i.SourceID)
	must(e)
	tasks := storetasks.NewRepository(db, tx)
	_, e = tasks.Create(ctx, contracttask.Task{ID: i.FixtureID + "-task", Kind: "proof.history", NodeID: &i.SourceID, Payload: json.RawMessage(`{"sentinel":18446744073709551615}`), Status: contracttask.StatusQueued})
	must(e)
	_, e = tasks.UpdateStatus(ctx, i.FixtureID+"-task", contracttask.StatusSuccess, "history", 100)
	must(e)
	tr := storetemplates.NewRepository(db, tx)
	payload, e := json.Marshal(templates.OutboundSnapshot{SchemaVersion: templates.OutboundTemplateSchema, Type: "outbound", Version: 1, Source: templates.TemplateSource{NodeID: i.SourceID, OutboundID: i.Outbounds.Freedom.ID, DraftVersion: 7, SavedAt: time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC)}, Outbound: source.Outbounds[0]})
	must(e)
	_, e = tr.Create(ctx, templates.Template{ID: i.FixtureID + "-preserved-template", Name: i.FixtureID + " original", Payload: payload})
	must(e)
	sqlHash := sha256.Sum256([]byte(templatemigrations.CreateTemplatesSQL))
	write(*output, map[string]any{"input": i, "old_migrations": old, "forward": forward, "reopen": reopen, "source": source, "original_3006_sql_sha256": hex.EncodeToString(sqlHash[:])})
}
func document(i Input) drafts.Document {
	d := drafts.EmptyDocument()
	d.Core = drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: i.SourceAPIAddress}
	d.RawPatch = drafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"warning","witness":18446744073709551615}}`)}
	for n, entry := range []Entry{i.Outbounds.Freedom, i.Outbounds.Blackhole, i.Outbounds.Socks, i.Outbounds.HTTP, i.Outbounds.Hysteria2, i.Outbounds.WireGuard} {
		c := outboundCarrier(i)
		c.ID = entry.ID
		c.Tag = entry.Tag
		c.Protocol = []ir.ProtocolKind{ir.ProtocolFreedom, ir.ProtocolBlackhole, ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolHysteria2, ir.ProtocolWireGuard}[n]
		if c.Protocol == ir.ProtocolHTTP {
			c.DependencyOutboundID = i.Outbounds.Freedom.ID
		}
		if c.Protocol == ir.ProtocolSocks {
			c.Sockopt.DialerProxy = i.Outbounds.Freedom.Tag
		}
		d.Outbounds = append(d.Outbounds, c)
	}
	for n, entry := range []Entry{i.VLESS, i.Hysteria2} {
		c := drafts.InboundConfig{ID: entry.ID, Tag: entry.Tag, Port: entry.Port, Listen: i.Listen, DefaultOutboundID: i.Outbounds.Freedom.ID, Protocol: ir.ProtocolVLESS, ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), UIOnlyFields: map[string]string{"witness": i.FixtureID}, Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "fixture.test", Certificates: []security.TLSCertificate{{CertificateFile: i.CertificateFile, KeyFile: i.KeyFile}}, ALPN: []string{"h2", "http/1.1"}}}, Sockopt: advanced.SockoptConfig{Interface: i.Interface, TCPFastOpen: false}, XMUX: advanced.XMUXConfig{HKeepAlivePeriod: 0}}
		if n == 0 {
			c.Sockopt.DialerProxy = i.Outbounds.Freedom.Tag
		} else {
			c.Protocol = ir.ProtocolHysteria2
			c.ProtocolConfig = json.RawMessage(`{"version":2}`)
			c.Transport = transport.Config{Kind: transport.KindHysteria}
			c.Transport.Hysteria = &transport.HysteriaSettings{Version: 2, Auth: i.FixtureID + "-transport-secret", Masquerade: &transport.HysteriaMasqueradeSettings{Type: ptr("file"), Dir: ptr("/fixture/" + i.FixtureID), RewriteHost: ptr(false), StatusCode: ptr(int32(0))}}
			c.Security.TLS.ALPN = []string{"h3"}
		}
		d.Inbounds = append(d.Inbounds, c)
	}
	return d
}
func outboundCarrier(i Input) drafts.OutboundConfig {
	max := int64(9223372036854775807)
	zero := false
	return drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ProtocolConfig: json.RawMessage(`{"max":18446744073709551615,"zero":0,"null":null,"order":[2,1]}`), UIOnlyFields: map[string]string{"witness": i.FixtureID}}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"}, Blackhole: outbound.BlackholeConfig{Response: outbound.BlackholeResponse{Type: outbound.BlackholeResponseNone}}, HTTP: outbound.HTTPConfig{Address: i.Listen, Port: i.VLESS.Port, Username: i.FixtureID + "-username", Password: i.HY2Auth}, Socks: outbound.SocksConfig{Address: i.Listen, Port: i.VLESS.Port, Username: i.FixtureID + "-username", Password: i.HY2Auth}, Hysteria2: outbound.Hysteria2Config{Version: 2, Address: i.Listen, Port: i.Hysteria2.Port, Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, Auth: i.HY2Auth}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "fixture.test"}}}, WireGuard: outbound.WireGuardConfig{PrivateKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", Addresses: []string{"10.0.0.2/32"}, Peers: []outbound.WireGuardPeerConfig{{PublicKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", PreSharedKey: i.HY2Auth, Endpoint: "127.0.0.1:51820"}}, Reserved: []byte{0, 2, 1}}, VLESS: outbound.VLESSConfig{ServiceUUID: i.FixtureID + "-inactive", Transport: transport.Config{XHTTP: &transport.XHTTPSettings{ScMaxBufferedPosts: &max, NoSSEHeader: &zero}}}}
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
