// Private fixtures and whole-database observations for the normal node-template proof.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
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
	"golang.org/x/crypto/ssh"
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
type Input struct {
	Old            *Input          `json:"old"`
	OldRawPatch    drafts.RawPatch `json:"raw_patch"`
	GuardVLESSUUID string          `json:"guard_vless_uuid"`
	Preservation   struct {
		SourceQuotaBytes int64     `json:"source_quota_bytes"`
		TargetQuotaBytes int64     `json:"target_quota_bytes"`
		ClientQuotaBytes int64     `json:"client_quota_bytes"`
		UplinkTotal      int64     `json:"uplink_total"`
		DownlinkTotal    int64     `json:"downlink_total"`
		ObservedAt       time.Time `json:"observed_at"`
		TaskProgress     int       `json:"task_progress"`
	} `json:"preservation"`
	FixtureID          string `json:"fixture_id"`
	SourceID           string `json:"source_id"`
	TargetV1ID         string `json:"target_v1_id"`
	TargetV2ID         string `json:"target_v2_id"`
	RetryTargetID      string `json:"retry_target_id"`
	LegacyTargetID     string `json:"legacy_target_id"`
	ConfiguredTargetID string `json:"configured_target_id"`
	BindingTargetID    string `json:"binding_target_id"`
	AppliedTargetID    string `json:"applied_target_id"`
	MissingTargetID    string `json:"missing_target_id"`
	ClientID           string `json:"client_id"`
	GuardClientID      string `json:"guard_client_id"`
	TemplateName       string `json:"template_name"`
	TemplateNameV2     string `json:"template_name_v2"`
	Listen             string `json:"listen"`
	Interface          string `json:"interface"`
	CertificateFile    string `json:"certificate_file"`
	KeyFile            string `json:"key_file"`
	SourceAPIAddress   string `json:"source_api_address"`
	TargetV1APIAddress string `json:"target_v1_api_address"`
	TargetV2APIAddress string `json:"target_v2_api_address"`
	RetryAPIAddress    string `json:"retry_api_address"`
	VLESSUUID          string `json:"vless_uuid"`
	HY2Auth            string `json:"hy2_auth"`
	StatIdentity       string `json:"stat_identity"`
	VLESS              Entry  `json:"vless"`
	Hysteria2          Entry  `json:"hysteria2"`
	Outbounds          struct {
		Freedom   Entry `json:"freedom"`
		Blackhole Entry `json:"blackhole"`
		Socks     Entry `json:"socks"`
		HTTP      Entry `json:"http"`
		Hysteria2 Entry `json:"hysteria2"`
		WireGuard Entry `json:"wireguard"`
	} `json:"outbounds"`
	OutboundTemplateName string `json:"outbound_template_name"`
	OutboundInstanceTag  string `json:"outbound_instance_tag"`
	InboundTemplateName  string `json:"inbound_template_name"`
	InboundInstanceTag   string `json:"inbound_instance_tag"`
	InboundInstancePort  int    `json:"inbound_instance_port"`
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
	if *mode == "prepare" || *mode == "replace-prepare" {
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
		_, e = db.Exec(`CREATE TRIGGER fail_node_template_proof BEFORE UPDATE ON node_drafts WHEN NEW.node_id=` + sqlLiteral(i.RetryTargetID) + ` BEGIN SELECT RAISE(ABORT,'node_template_proof_save_failure'); END`)
		must(e)
		return
	case "replace-fail-on":
		_, e = db.Exec(`CREATE TRIGGER fail_node_template_proof AFTER UPDATE ON node_drafts WHEN NEW.node_id=` + sqlLiteral(i.RetryTargetID) + ` AND NEW.draft_version=OLD.draft_version+1 AND NEW.document<>OLD.document BEGIN SELECT RAISE(ABORT,'replace_node_template_postwrite_cause'); END`)
		must(e)
		return
	case "fail-off":
		_, e = db.Exec(`DROP TRIGGER fail_node_template_proof`)
		must(e)
		return
	case "prepare", "replace-prepare":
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
	cred := i.FixtureID + "-credential"
	_, e = storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: cred, Name: i.FixtureID, Kind: credentials.CredentialKindPrivateKey, Username: "proof", EncryptedSecret: secret.Value()})
	must(e)
	dr := storedrafts.NewRepository(db, tx)
	patch := drafts.NewPatchService(dr)
	if *mode == "replace-prepare" {
		prepareReplacement(ctx, db, tx, i, cred, dr, patch, *output)
		return
	}
	for _, id := range []string{i.SourceID, i.TargetV1ID, i.TargetV2ID, i.RetryTargetID, i.LegacyTargetID, i.ConfiguredTargetID, i.BindingTargetID, i.AppliedTargetID} {
		_, e = storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: id, Alias: id, Host: "127.0.0.1", SSHPort: 22, CredentialID: cred})
		must(e)
		_, e = dr.GetOrCreate(ctx, id)
		must(e)
	}
	save := func(id string, d drafts.Document) {
		_, e = patch.PatchDraft(ctx, id, drafts.Patch{Inbounds: &d.Inbounds, Outbounds: &d.Outbounds, Core: &d.Core, RawPatch: &d.RawPatch})
		must(e)
	}
	source := document(i)
	save(i.SourceID, source)
	save(i.ConfiguredTargetID, source)
	save(i.TargetV1ID, drafts.EmptyDocument())
	legacy := drafts.EmptyDocument()
	legacy.Outbounds = []drafts.OutboundConfig{source.Outbounds[0]}
	save(i.LegacyTargetID, legacy)
	cr := storeclients.NewRepository(db, tx)
	_, e = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: i.ClientID, Name: i.FixtureID, Email: i.FixtureID + "@example.test", VLESSUUID: i.VLESSUUID, HY2Auth: i.HY2Auth, XrayUserStatIdentity: i.StatIdentity})
	must(e)
	_, e = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: i.GuardClientID, Name: i.FixtureID + " guard", Email: i.FixtureID + "-guard@example.test", VLESSUUID: "7e1b208d-030d-4b4e-9985-984b4b1b4113", HY2Auth: i.FixtureID + "-guard-auth", XrayUserStatIdentity: i.FixtureID + "-guard-stat"})
	must(e)
	for _, id := range []string{i.SourceID, i.ConfiguredTargetID} {
		_, e = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: id, ClientID: i.ClientID, InboundIDs: []string{i.VLESS.ID, i.Hysteria2.ID}, Enabled: true})
		must(e)
	}
	_, e = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: i.BindingTargetID, ClientID: i.GuardClientID, InboundIDs: []string{}, Enabled: false})
	must(e)
	// Applied history is real, then the editable Document is explicitly emptied.
	save(i.AppliedTargetID, source)
	frozen, e := drafts.NewPreviewService(tx, dr, cr).CompileFrozen(ctx, i.AppliedTargetID)
	must(e)
	_, e = dr.CreateRevision(ctx, drafts.NodeRevision{RevisionID: i.FixtureID + "-applied-revision", Frozen: frozen})
	must(e)
	must(dr.SetAppliedRevision(ctx, i.AppliedTargetID, i.FixtureID+"-applied-revision"))
	save(i.AppliedTargetID, drafts.EmptyDocument())
	frozen, e = drafts.NewPreviewService(tx, dr, cr).CompileFrozen(ctx, i.ConfiguredTargetID)
	must(e)
	_, e = dr.CreateRevision(ctx, drafts.NodeRevision{RevisionID: i.FixtureID + "-history-revision", Frozen: frozen})
	must(e)
	must(dr.SetAppliedRevision(ctx, i.ConfiguredTargetID, i.FixtureID+"-history-revision"))
	pr := storetraffic.NewRepository(db)
	_, e = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: i.TargetV1ID, QuotaBytes: 987654321, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(e)
	_, e = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: i.ClientID, QuotaBytes: 123456789, Enabled: true})
	must(e)
	_, e = storetraffic.NewContributionRepository(db).IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{NodeID: i.ConfiguredTargetID, Source: i.FixtureID, Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: i.ClientID, UplinkTotal: 123, DownlinkTotal: 456, UpdatedAt: time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC)}}})
	must(e)
	_, e = db.Exec(`INSERT INTO node_snapshots(node_id,state,observed_at) VALUES(?,'ready','2026-10-10T00:00:00Z')`, i.TargetV1ID)
	must(e)
	tasks := storetasks.NewRepository(db, tx)
	_, e = tasks.Create(ctx, contracttask.Task{ID: i.FixtureID + "-task", Kind: "proof.history", NodeID: &i.ConfiguredTargetID, Payload: json.RawMessage(`{"sentinel":18446744073709551615}`), Status: contracttask.StatusQueued})
	must(e)
	_, e = tasks.UpdateStatus(ctx, i.FixtureID+"-task", contracttask.StatusSuccess, "history", 100)
	must(e)
	tr := storetemplates.NewRepository(db, tx)
	at := time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC)
	payload, e := json.Marshal(templates.OutboundSnapshot{SchemaVersion: templates.OutboundTemplateSchema, Type: "outbound", Version: 1, Source: templates.TemplateSource{NodeID: i.SourceID, OutboundID: i.Outbounds.Freedom.ID, DraftVersion: 2, SavedAt: at}, Outbound: source.Outbounds[0]})
	must(e)
	_, e = tr.Create(ctx, templates.Template{ID: i.FixtureID + "-legacy-outbound", Name: i.OutboundTemplateName + " baseline", Payload: payload})
	must(e)
	payload, e = json.Marshal(templates.InboundSnapshot{SchemaVersion: templates.InboundTemplateSchema, Type: "inbound", Version: 1, Source: templates.InboundTemplateSource{NodeID: i.SourceID, InboundID: i.Hysteria2.ID, DraftVersion: 2, SavedAt: at}, Inbound: source.Inbounds[1]})
	must(e)
	_, e = tr.Create(ctx, templates.Template{ID: i.FixtureID + "-legacy-inbound", Name: i.InboundTemplateName + " baseline", Payload: payload})
	must(e)
	sqlHash := sha256.Sum256([]byte(templatemigrations.CreateTemplatesSQL))
	write(*output, map[string]any{"input": i, "old_migrations": old, "forward": forward, "reopen": reopen, "source": source, "legacy_target": legacy, "original_3006_sql_sha256": hex.EncodeToString(sqlHash[:])})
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
	rows, e := db.Query(`SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name`)
	must(e)
	schema := []map[string]any{}
	for rows.Next() {
		var kind, name, table string
		var sqlText sql.NullString
		must(rows.Scan(&kind, &name, &table, &sqlText))
		var schemaSQL any
		if sqlText.Valid {
			schemaSQL = sqlText.String
		}
		schema = append(schema, map[string]any{"type": kind, "name": name, "table": table, "sql": schemaSQL})
	}
	must(rows.Close())
	result["schema"] = schema
	write(output, result)
}

// Replacement uses the same carriers and all-table snapshot as the original proof.
// It prepares old state only; the normal Templates page performs the replacement.
func prepareReplacement(ctx context.Context, db *sql.DB, tx *core.Transactor, i Input, cred string, dr *storedrafts.Repository, patch *drafts.PatchService, output string) {
	if i.Old == nil {
		panic("complete old caller input required")
	}
	for _, id := range []string{i.SourceID, i.TargetV1ID, i.RetryTargetID, i.BindingTargetID} {
		_, e := storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: id, Alias: id, Host: "127.0.0.1", SSHPort: 22, CredentialID: cred})
		must(e)
		_, e = dr.GetOrCreate(ctx, id)
		must(e)
	}
	seed := sha256.Sum256([]byte(i.FixtureID + "-host-key"))
	public, e := ssh.NewPublicKey(ed25519.NewKeyFromSeed(seed[:]).Public())
	must(e)
	_, e = storenodes.NewRepository(db, tx).SaveHostKey(ctx, nodes.HostKeyRecord{NodeID: i.TargetV1ID, Endpoint: "127.0.0.1:22", Algorithm: public.Type(), MarshaledPublicKey: public.Marshal(), Fingerprint: ssh.FingerprintSHA256(public)})
	must(e)
	save := func(id string, d drafts.Document) {
		_, e := patch.PatchDraft(ctx, id, drafts.Patch{Inbounds: &d.Inbounds, Outbounds: &d.Outbounds, Core: &d.Core, RawPatch: &d.RawPatch})
		must(e)
	}
	source, old := document(i), document(*i.Old)
	old.RawPatch = i.Old.OldRawPatch
	save(i.SourceID, source)
	cr := storeclients.NewRepository(db, tx)
	_, e = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: i.ClientID, Name: i.FixtureID, Email: i.FixtureID + "@example.test", VLESSUUID: i.VLESSUUID, HY2Auth: i.HY2Auth, XrayUserStatIdentity: i.StatIdentity})
	must(e)
	_, e = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: i.GuardClientID, Name: i.FixtureID + " guard", Email: i.FixtureID + "-guard@example.test", VLESSUUID: i.GuardVLESSUUID, HY2Auth: i.FixtureID + "-guard-auth", XrayUserStatIdentity: i.FixtureID + "-guard-stat"})
	must(e)
	_, e = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: i.SourceID, ClientID: i.ClientID, InboundIDs: []string{i.VLESS.ID, i.Hysteria2.ID}, Enabled: true})
	must(e)
	for _, id := range []string{i.TargetV1ID, i.RetryTargetID} {
		save(id, old)
		frozen, e := drafts.NewPreviewService(tx, dr, cr).CompileFrozen(ctx, id)
		must(e)
		revision := id + "-old-revision"
		_, e = dr.CreateRevision(ctx, drafts.NodeRevision{RevisionID: revision, Frozen: frozen})
		must(e)
		must(dr.SetAppliedRevision(ctx, id, revision))
	}
	save(i.BindingTargetID, old)
	_, e = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: i.BindingTargetID, ClientID: i.GuardClientID, InboundIDs: []string{}, Enabled: false})
	must(e)
	pr := storetraffic.NewRepository(db)
	for _, p := range []traffic.NodeQuotaPolicy{{NodeID: i.SourceID, QuotaBytes: i.Preservation.SourceQuotaBytes, Mode: trafficpolicy.NodeUsageModeOutboundOnly}, {NodeID: i.TargetV1ID, QuotaBytes: i.Preservation.TargetQuotaBytes, Mode: trafficpolicy.NodeUsageModeSumInOut}} {
		_, e = pr.PutNodeQuota(ctx, p)
		must(e)
	}
	_, e = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: i.ClientID, QuotaBytes: i.Preservation.ClientQuotaBytes, Enabled: true})
	must(e)
	_, e = storetraffic.NewContributionRepository(db).IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{NodeID: i.SourceID, Source: i.FixtureID, Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: i.ClientID, UplinkTotal: i.Preservation.UplinkTotal, DownlinkTotal: i.Preservation.DownlinkTotal, UpdatedAt: i.Preservation.ObservedAt}}})
	must(e)
	_, e = db.Exec(`INSERT INTO node_snapshots(node_id,state,observed_at) VALUES(?,'ready',?)`, i.TargetV1ID, i.Preservation.ObservedAt.Format(time.RFC3339Nano))
	must(e)
	tasks := storetasks.NewRepository(db, tx)
	_, e = tasks.Create(ctx, contracttask.Task{ID: i.FixtureID + "-task", Kind: "proof.history", NodeID: &i.TargetV1ID, Payload: json.RawMessage(`{"sentinel":18446744073709551615}`), Status: contracttask.StatusQueued})
	must(e)
	_, e = tasks.UpdateStatus(ctx, i.FixtureID+"-task", contracttask.StatusSuccess, "history", i.Preservation.TaskProgress)
	must(e)
	write(output, map[string]any{"input": i, "source": source, "old": old})
}
