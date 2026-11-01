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
	"os"
	"path/filepath"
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
	ID       string                      `json:"id"`
	Alias    string                      `json:"alias"`
	Host     string                      `json:"host"`
	RawPort  int                         `json:"raw_port"`
	HY2Port  int                         `json:"hy2_port"`
	APIPort  int                         `json:"api_port"`
	Quota    int64                       `json:"quota_bytes"`
	Mode     trafficpolicy.NodeUsageMode `json:"usage_mode"`
	Document drafts.Document             `json:"draft"`
	Bindings []struct {
		ClientID   string   `json:"client_id"`
		InboundIDs []string `json:"inbound_ids"`
		Enabled    bool     `json:"enabled"`
	} `json:"bindings"`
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
	ControllerPort int           `json:"controller_port"`
	RemoteRoot     string        `json:"remote_root"`
	Version        string        `json:"core_version"`
	Nodes          []nodeInput   `json:"nodes"`
	Clients        []clientInput `json:"clients"`
	Inbounds       []string      `json:"inbounds"`
	Legacy         []string      `json:"legacy"`
	ServerName     string        `json:"tls_server_name"`
	History        struct {
		Source         string  `json:"source"`
		NodeCycle      []int64 `json:"node_cycle"`
		NodeLifetime   []int64 `json:"node_lifetime"`
		ClientCycle    []int64 `json:"client_cycle"`
		ClientLifetime []int64 `json:"client_lifetime"`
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
	mode := flag.String("mode", "seed", "seed, snapshot, fault-on, fault-off, compile-cause, binding-cause, trust-read, bind-core")
	root := flag.String("root", "", "new private proof root")
	fixture := flag.String("input", "", "independently frozen input.json")
	key := flag.String("key", "", "own persistent Controller codec key")
	sshKey := flag.String("ssh-key", "", "authorized private key file; never printed")
	output := flag.String("output", "", "snapshot output file")
	nodeID := flag.String("node", "", "exact node for trust-read")
	coreBinary := flag.String("core-binary", "", "installed real Core binary for bind-core")
	coreConfig := flag.String("core-config", "", "canonical real Core config for bind-core")
	flag.Parse()
	if *root == "" {
		panic("explicit private root required")
	}
	ctx := context.Background()
	if *mode == "bind-core" {
		// This setup only binds the real unit. It must not open a Controller DB,
		// start/enable a Core or substitute a system manager.
		must(install.NewUnitInstaller().BindXrayService(*coreBinary, *coreConfig))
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
	case "snapshot":
		write(*output, snapshot(ctx, db))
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
	secret, e := os.ReadFile(*sshKey)
	must(e)
	encrypted, e := codec.Encode(secret).Into()
	must(e)
	_, e = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: "binding-proof-credential", Name: "Binding proof", Kind: credentials.CredentialKindPrivateKey, Username: "root", EncryptedSecret: encrypted})
	must(e)
	nr := sn.NewRepository(db, tx)
	cr := sc.NewRepository(db, tx)
	pr := st.NewRepository(db)
	for _, n := range f.Nodes {
		_, e = nr.Create(ctx, nodes.Node{ID: n.ID, Alias: n.Alias, Host: n.Host, SSHPort: 22, CredentialID: "binding-proof-credential"})
		must(e)
		_, e = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: n.ID, QuotaBytes: n.Quota, Mode: n.Mode})
		must(e)
	}
	for _, c := range f.Clients {
		_, e = cr.Create(ctx, clients.GlobalClient{ID: c.ID, Name: c.Name, Email: c.Email, VLESSUUID: c.UUID, HY2Auth: c.Auth, XrayUserStatIdentity: c.Stat})
		must(e)
		_, e = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: c.ID, QuotaBytes: c.Quota, Enabled: c.Enabled, ExpiresAt: c.ExpiresAt})
		must(e)
		// These prior history values are explicit setup, never claimed as traffic.
		_, e = st.NewContributionRepository(db).IngestClientContributions(ctx, ct.TrafficContributionSnapshot{NodeID: c.History.NodeID, Source: c.History.Source, Clients: []ct.DirectionalTrafficObservation{{ScopeID: c.ID, UplinkTotal: c.History.Uplink, DownlinkTotal: c.History.Downlink, UpdatedAt: c.History.UpdatedAt}}})
		must(e)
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
