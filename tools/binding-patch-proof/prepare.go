// Explicit proof setup and complete SQLite capture. Runtime is the original
// cmd/xpanel-controller, xnode CLI, RunAgent and official Core.
package main

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	ct "github.com/wcyws/xui/internal/contracts/traffic"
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
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/xray"
	"golang.org/x/crypto/ssh"
	"modernc.org/sqlite"
)

type nodeInput struct {
	ID               string                      `json:"id"`
	Alias            string                      `json:"alias"`
	Host             string                      `json:"host"`
	SSHPort          int                         `json:"ssh_port"`
	CredentialRef    string                      `json:"credential_ref"`
	OriginalStateRef string                      `json:"original_state_ref"`
	RawPort          int                         `json:"raw_port"`
	HY2Port          int                         `json:"hy2_port"`
	APIPort          int                         `json:"api_port"`
	Quota            int64                       `json:"quota_bytes"`
	Mode             trafficpolicy.NodeUsageMode `json:"usage_mode"`
	Document         drafts.Document             `json:"draft"`
	History          struct {
		Uplink   int64 `json:"uplink_total"`
		Downlink int64 `json:"downlink_total"`
		Cycle    int64 `json:"cycle_usage"`
	} `json:"history"`
	MappedHistorySource string            `json:"mapped_history_source"`
	MappedScopeHistory  []json.RawMessage `json:"mapped_scope_history"`
	Bindings            []struct {
		ClientID   string   `json:"client_id"`
		InboundIDs []string `json:"inbound_ids"`
		Enabled    bool     `json:"enabled"`
	} `json:"bindings"`
}

type scopeHistory struct {
	Type        string `json:"scope_type"`
	ID          string `json:"scope_id"`
	Uplink      int64  `json:"uplink_total"`
	Downlink    int64  `json:"downlink_total"`
	Cycle       int64  `json:"cycle_usage"`
	RawUplink   int64  `json:"last_raw_uplink"`
	RawDownlink int64  `json:"last_raw_downlink"`
	Boot        string `json:"xray_boot_id"`
	UpdatedAt   string `json:"updated_at"`
}

// This mode only writes declared preparation material. It opens no DB, reads
// no key and invokes no Compiler, Controller, Node, Core or remote provider.
func writeNodeHistoryFor(n nodeInput, clients []clientInput, root string) {
	if n.MappedHistorySource == "" {
		panic("explicit artificial mapped history source required")
	}
	columns := []string{"scope_type", "scope_id", "uplink_total", "downlink_total", "cycle_usage", "last_raw_uplink", "last_raw_downlink", "xray_boot_id", "updated_at"}
	expected := map[string]bool{}
	for _, c := range clients {
		expected["client/"+c.ID] = true
	}
	for _, inbound := range n.Document.Inbounds {
		expected["inbound/"+inbound.ID] = true
	}
	for _, outbound := range n.Document.Outbounds {
		expected["outbound/"+outbound.ID] = true
	}
	var rows [][]any
	var inboundLifetime, outboundLifetime int64
	for _, raw := range n.MappedScopeHistory {
		var fields map[string]json.RawMessage
		must(json.Unmarshal(raw, &fields))
		if len(fields) != len(columns) {
			panic("each artificial scope row must declare exactly nine fields")
		}
		for _, column := range columns {
			if len(fields[column]) == 0 || string(fields[column]) == "null" {
				panic("each artificial scope field must be explicitly declared")
			}
		}
		var row scopeHistory
		must(json.Unmarshal(raw, &row))
		key := row.Type + "/" + row.ID
		if !expected[key] {
			panic("artificial scope must match a unique original literal mapping")
		}
		delete(expected, key)
		if row.Uplink < 0 || row.Downlink < 0 || row.Cycle < 0 || row.RawUplink < 0 || row.RawDownlink < 0 || row.Boot == "" {
			panic("nonnegative counter fields and an explicit artificial boot marker required")
		}
		_, err := time.Parse(time.RFC3339Nano, row.UpdatedAt)
		must(err)
		rows = append(rows, []any{row.Type, row.ID, row.Uplink, row.Downlink, row.Cycle, row.RawUplink, row.RawDownlink, row.Boot, row.UpdatedAt})
		if row.Type == "inbound" {
			inboundLifetime += row.Uplink + row.Downlink
		} else if row.Type == "outbound" {
			outboundLifetime += row.Uplink + row.Downlink
		}
	}
	if len(expected) != 0 || inboundLifetime < n.History.Uplink || outboundLifetime < n.History.Downlink {
		panic("complete mapped artificial baselines must cover preserved Node lifetime")
	}
	declared := map[string]any{"source": n.MappedHistorySource, "columns": columns, "rows": rows, "node_id": n.ID, "node_history": []int64{n.History.Uplink, n.History.Downlink, n.History.Cycle}, "original_state_ref": n.OriginalStateRef}
	write(filepath.Join(root, n.ID+"-node-history-material.json"), declared)
	bytes, err := json.Marshal(declared)
	must(err)
	script := "import json, sqlite3, sys\nmaterial=json.loads(" + strconv.Quote(string(bytes)) + ")\n" + `db=sqlite3.connect('file:'+sys.argv[1]+'?mode=rw',uri=True)
columns=material['columns']
query='SELECT '+','.join(columns)+' FROM traffic_counters ORDER BY scope_type,scope_id'
before=db.execute(query).fetchall()
original_node=next(row for row in before if row[0]=='node' and row[1]==material['node_id'])
assert material['node_history'][0]>=original_node[2] and material['node_history'][1]>=original_node[3] and material['node_history'][2]>=original_node[4], 'never zero/reduce existing Node history'
with db:
 row=db.execute("UPDATE traffic_counters SET uplink_total=?,downlink_total=?,cycle_usage=? WHERE scope_type='node' AND scope_id=?",(*material['node_history'],material['node_id']))
 assert row.rowcount==1, 'exact original Node row required'
 db.executemany('INSERT INTO traffic_counters ('+','.join(columns)+') VALUES(?,?,?,?,?,?,?,?,?)',material['rows'])
after=db.execute(query).fetchall()
current_node=next(row for row in after if row[0]=='node' and row[1]==material['node_id'])
assert current_node[5:]==original_node[5:], 'retain original Node raw/boot/time'
print(json.dumps({'source':material['source'],'preparation_only':True,'columns':columns,'before':before,'after':after}))
`
	must(os.WriteFile(filepath.Join(root, n.ID+"-node-history-seed.py"), []byte(script), 0600))
}

// Material-only mode: each existing canonical Node gets its own declaration.
func writeNodeHistoryMaterial(f input, root string) {
	for _, n := range f.Nodes {
		writeNodeHistoryFor(n, f.Clients, root)
	}
	pairs := map[string]bool{}
	totals := map[string][2]int64{}
	for _, snapshot := range f.Contributions {
		for _, c := range snapshot.Clients {
			key := snapshot.NodeID + "/" + c.ScopeID
			if pairs[key] {
				panic("duplicate declared Node-client contribution")
			}
			pairs[key] = true
			var matched bool
			for _, n := range f.Nodes {
				if n.ID != snapshot.NodeID {
					continue
				}
				for _, raw := range n.MappedScopeHistory {
					var row scopeHistory
					must(json.Unmarshal(raw, &row))
					if row.Type == "client" && row.ID == c.ScopeID {
						if row.Uplink != c.UplinkTotal || row.Downlink != c.DownlinkTotal || row.Cycle != c.CycleUsage || row.UpdatedAt != c.UpdatedAt.Format(time.RFC3339Nano) {
							panic("mapped Client and declared contribution must agree")
						}
						matched = true
					}
				}
			}
			if !matched {
				panic("contribution must map to its exact canonical Node/Client")
			}
			total := totals[c.ScopeID]
			total[0] += c.UplinkTotal
			total[1] += c.DownlinkTotal
			totals[c.ScopeID] = total
		}
	}
	if len(pairs) != len(f.Nodes)*len(f.Clients) {
		panic("four explicit Node-client contributions required")
	}
	for _, c := range f.Clients {
		if totals[c.ID] != [2]int64{c.History.Uplink, c.History.Downlink} {
			panic("global Client baseline must equal its two declared Node contributions")
		}
	}
	write(filepath.Join(root, "controller-history-material.json"), map[string]any{"source": "four declared artificial Node-client contributions, then independent global cycles; not observed traffic", "contributions": f.Contributions, "clients": f.Clients})
}

type clientInput struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	UUID      string     `json:"vless_uuid"`
	Auth      string     `json:"hy2_auth"`
	Stat      string     `json:"xray_user_stat_identity"`
	Quota     int64      `json:"quota_bytes"`
	Enabled   bool       `json:"policy_enabled"`
	ExpiresAt *time.Time `json:"expires_at"`
	History   struct {
		NodeID        string    `json:"node_id"`
		Source        string    `json:"source"`
		Uplink        int64     `json:"uplink_total"`
		Downlink      int64     `json:"downlink_total"`
		CycleUplink   int64     `json:"cycle_uplink"`
		CycleDownlink int64     `json:"cycle_downlink"`
		UpdatedAt     time.Time `json:"updated_at"`
	} `json:"history"`
}
type input struct {
	ControllerPort int `json:"controller_port"`
	Credentials    []struct {
		ID             string `json:"id"`
		Username       string `json:"username"`
		PrivateKeyFile string `json:"private_key_file"`
	} `json:"credentials"`
	Contributions []ct.TrafficContributionSnapshot `json:"contributions"`
	RemoteRoot    string                           `json:"remote_root"`
	Version       string                           `json:"core_version"`
	Nodes         []nodeInput                      `json:"nodes"`
	Clients       []clientInput                    `json:"clients"`
	Inbounds      []string                         `json:"inbounds"`
	Legacy        []string                         `json:"legacy"`
	ServerName    string                           `json:"tls_server_name"`
	History       struct {
		Source         string    `json:"source"`
		NodeCycle      []int64   `json:"node_cycle"`
		NodeLifetime   [][]int64 `json:"node_lifetime"`
		ClientCycle    [][]int64 `json:"client_cycle"`
		ClientLifetime [][]int64 `json:"client_lifetime"`
	} `json:"history_setup"`
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func write(path string, v any) {
	b, e := json.MarshalIndent(v, "", "  ")
	must(e)
	must(os.WriteFile(path, append(b, '\n'), 0600))
}
func main() {
	mode := flag.String("mode", "seed", "seed, node-history-material, snapshot, fault-on, fault-off, compile-cause, binding-cause, trust-read, bind-core")
	root := flag.String("root", "", "new private proof root")
	fixture := flag.String("input", "", "independently frozen input.json")
	key := flag.String("key", "", "own persistent Controller codec key")
	output := flag.String("output", "", "snapshot output file")
	nodeID := flag.String("node", "", "exact node for trust-read")
	coreBinary := flag.String("core-binary", "", "installed real Core binary for bind-core")
	coreConfig := flag.String("core-config", "", "canonical real Core config for bind-core")
	flag.Parse()
	if *root == "" {
		panic("explicit private root required")
	}
	ctx := context.Background()
	if *mode == "node-history-material" {
		var f input
		b, err := os.ReadFile(*fixture)
		must(err)
		must(json.Unmarshal(b, &f))
		writeNodeHistoryMaterial(f, *root)
		return
	}
	if *mode == "bind-core" {
		// This setup only binds the real unit. It must not open a Controller DB,
		// start/enable a Core or substitute a system manager.
		must(install.NewUnitInstaller().BindXrayService(*coreBinary, *coreConfig))
		return
	}
	if *mode == "snapshot" {
		// Capture existing state without the production startup write-health probe.
		path, err := filepath.Abs(filepath.Join(*root, "controller.db"))
		must(err)
		source := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}
		db, err := sql.Open("sqlite", source.String())
		must(err)
		defer db.Close()
		write(*output, snapshot(ctx, db))
		return
	}
	db, e := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(*root, "controller.db"), DatabaseBusyTimeout: 5 * time.Second})
	must(e)
	defer db.Close()
	switch *mode {
	case "trust-read":
		observed, err := sn.NewRepository(db, core.NewTransactor(db)).ReadSSHTrust(ctx, *nodeID)
		must(err)
		key, err := ssh.ParsePublicKey([]byte(observed.Key))
		must(err)
		write(*output, nodes.ConfirmHostKeyInput{ExpectedVersion: observed.Version, Endpoint: observed.Endpoint, Algorithm: observed.Algorithm, Fingerprint: ssh.FingerprintSHA256(key)})
		return
	case "compile-cause", "binding-cause":
		var f input
		b, err := os.ReadFile(*fixture)
		must(err)
		must(json.Unmarshal(b, &f))
		codec, err := app.LoadControllerSecretCodec(app.ControllerConfig{SecretKeyFile: *key})
		must(err)
		spa, err := app.LoadEmbeddedSPA()
		must(err)
		controller, err := app.BuildController(app.Dependencies{DB: db, SecretCodec: codec, SPA: spa, HTTPServer: app.NewNetHTTPServer("127.0.0.1:0")})
		must(err)
		if *mode == "binding-cause" {
			disabled := false
			_, err = controller.Services.NodeClientBindingUpdater.UpdateNodeClientBinding(ctx, f.Nodes[0].ID, f.Clients[0].ID, clients.NodeClientBindingPatch{Enabled: &disabled})
			if err == nil {
				panic("expected original SQLite fault")
			}
			var original *sqlite.Error
			if !errors.As(err, &original) {
				panic("original SQLite cause missing")
			}
			chain := []map[string]string{}
			var collect func(error)
			collect = func(current error) {
				chain = append(chain, map[string]string{"type": fmt.Sprintf("%T", current), "message": current.Error()})
				if joined, ok := current.(interface{ Unwrap() []error }); ok {
					for _, child := range joined.Unwrap() {
						collect(child)
					}
				} else if child := errors.Unwrap(current); child != nil {
					collect(child)
				}
			}
			collect(err)
			write(*output, map[string]any{"source": "supplementary same-DB original caller-service failure diagnosis; does not replace the normal UI HTTP request", "error_chain": chain, "sqlite": map[string]any{"code": original.Code() & 255, "extended_code": original.Code(), "message": original.Error()}})
			return
		}
		_, err = controller.Services.DraftCompiler.CompilePreview(ctx, f.Nodes[0].ID)
		chain := []string{}
		for err != nil {
			chain = append(chain, fmt.Sprint(err))
			err = errors.Unwrap(err)
		}
		write(*output, chain)
		return
	case "fault-on":
		_, e = db.Exec(`CREATE TRIGGER binding_patch_proof_fault AFTER UPDATE ON node_client_bindings BEGIN UPDATE clients SET name='must rollback'; SELECT RAISE(ABORT,'binding_patch_proof_fault'); END`)
		must(e)
		return
	case "fault-off":
		_, e = db.Exec(`DROP TRIGGER binding_patch_proof_fault`)
		must(e)
		return
	case "seed":
	default:
		panic("unknown proof mode")
	}
	var f input
	b, e := os.ReadFile(*fixture)
	must(e)
	must(json.Unmarshal(b, &f))
	if len(f.Nodes) != 2 || len(f.Clients) != 2 {
		panic("two explicit nodes and clients required")
	}
	_, e = app.RunControllerMigrations(ctx, db)
	must(e)
	tx := core.NewTransactor(db)
	codec, e := app.LoadControllerSecretCodec(app.ControllerConfig{SecretKeyFile: *key})
	must(e)
	for _, credential := range f.Credentials {
		secret, err := os.ReadFile(credential.PrivateKeyFile)
		must(err)
		encrypted, err := codec.Encode(secret).Into()
		must(err)
		_, err = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: credential.ID, Name: "this Task declared independent credential", Kind: credentials.CredentialKindPrivateKey, Username: credential.Username, EncryptedSecret: encrypted})
		must(err)
	}

	nr := sn.NewRepository(db, tx)
	cr := sc.NewRepository(db, tx)
	pr := st.NewRepository(db)
	for _, n := range f.Nodes {
		_, e = nr.Create(ctx, nodes.Node{ID: n.ID, Alias: n.Alias, Host: n.Host, SSHPort: n.SSHPort, CredentialID: n.CredentialRef})
		must(e)
		_, e = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: n.ID, QuotaBytes: n.Quota, Mode: n.Mode})
		must(e)
	}
	for _, c := range f.Clients {
		_, e = cr.Create(ctx, clients.GlobalClient{ID: c.ID, Name: c.Name, Email: c.Email, VLESSUUID: c.UUID, HY2Auth: c.Auth, XrayUserStatIdentity: c.Stat})
		must(e)
		_, e = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: c.ID, QuotaBytes: c.Quota, Enabled: c.Enabled, ExpiresAt: c.ExpiresAt})
		must(e)
	}
	// First ingest all four artificial Node-client contributions; only then set
	// each independent global Client cycle. This path is not run in material work.
	for _, contribution := range f.Contributions {
		_, e = st.NewContributionRepository(db).IngestClientContributions(ctx, contribution)
		must(e)
	}
	for _, c := range f.Clients {
		_, e = db.Exec(`UPDATE client_traffic_usage SET cycle_uplink=?,cycle_downlink=? WHERE client_id=?`, c.History.CycleUplink, c.History.CycleDownlink, c.ID)
		must(e)
	}

	for _, n := range f.Nodes {
		if n.Document.SchemaVersion != drafts.DocumentSchemaVersion {
			panic("complete explicit Draft required")
		}
		for _, binding := range n.Bindings {
			_, e = cr.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: n.ID, ClientID: binding.ClientID, InboundIDs: binding.InboundIDs, Enabled: binding.Enabled})
			must(e)
		}
		doc := n.Document
		write(filepath.Join(*root, n.ID+"-draft.json"), map[string]any{"inbounds": doc.Inbounds, "outbounds": doc.Outbounds, "core": doc.Core, "raw_patch": doc.RawPatch})
	}
	plan, e := xray.BuildCoreInstallPlan(f.Nodes[0].ID, f.Version)
	must(e)
	write(filepath.Join(*root, "core-install-plan.json"), plan)
	write(filepath.Join(*root, "controller-config.json"), map[string]any{"database": map[string]any{"path": filepath.Join(*root, "controller.db"), "busy_timeout": "5s"}, "http": map[string]any{"enabled": true, "bind_address": "127.0.0.1", "port": f.ControllerPort}, "https": map[string]any{"enabled": false}, "secret_codec": map[string]any{"key_file": *key}})
	write(filepath.Join(*root, "setup.json"), map[string]any{"source": "explicit seeded proof history, not observed traffic", "node_history": f.History})
}

// One committed view includes every schema object/table/column/type and BLOB.
func snapshot(ctx context.Context, db *sql.DB) any {
	tx, e := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	must(e)
	defer tx.Rollback()
	rows, e := tx.QueryContext(ctx, `SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name`)
	must(e)
	var schema [][]any
	var tables []string
	for rows.Next() {
		var kind, name, table string
		var statement sql.NullString
		must(rows.Scan(&kind, &name, &table, &statement))
		schema = append(schema, []any{kind, name, table, statement})
		if kind == "table" {
			tables = append(tables, name)
		}
	}
	must(rows.Err())
	must(rows.Close())
	data := map[string]any{}
	for _, table := range tables {
		rows, e = tx.QueryContext(ctx, `SELECT * FROM "`+strings.ReplaceAll(table, `"`, `""`)+`"`)
		must(e)
		columns, e := rows.Columns()
		must(e)
		types, e := rows.ColumnTypes()
		must(e)
		declared := []string{}
		for _, t := range types {
			declared = append(declared, t.DatabaseTypeName())
		}
		must(rows.Close())
		typeColumns := make([]string, len(columns))
		for i, column := range columns {
			typeColumns[i] = `typeof("` + strings.ReplaceAll(column, `"`, `""`) + `")`
		}
		rows, e = tx.QueryContext(ctx, `SELECT *,`+strings.Join(typeColumns, ",")+` FROM "`+strings.ReplaceAll(table, `"`, `""`)+`"`)
		must(e)
		records := [][]any{}
		storageTypes := [][]string{}
		for rows.Next() {
			values := make([]any, 2*len(columns))
			ptrs := make([]any, len(values))
			for i := range values {
				ptrs[i] = &values[i]
			}
			must(rows.Scan(ptrs...))
			row := values[:len(columns)]
			cellTypes := make([]string, len(columns))
			for i := range columns {
				cellTypes[i] = values[len(columns)+i].(string)
			}
			for i, v := range row {
				if blob, ok := v.([]byte); ok {
					row[i] = map[string]string{"blob_hex": hex.EncodeToString(blob)}
				}
			}
			records = append(records, row)
			storageTypes = append(storageTypes, cellTypes)
		}
		must(rows.Err())
		must(rows.Close())
		data[table] = map[string]any{"columns": columns, "types": declared, "rows": records, "storage_types": storageTypes}
	}
	must(tx.Commit())
	return map[string]any{"schema": schema, "tables": data}
}
