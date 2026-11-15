// Local fixture preparation and read-only inspection for #2247. No Node runs.
// Reuses the committed JSON import setup's real repositories and snapshots.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	nodetraffic "github.com/wcyws/xui/migrations/node/traffic"
)

type fixture struct {
	Target     nodes.Node `json:"target"`
	Other      nodes.Node `json:"other"`
	Credential struct {
		ID, Name, Username, PlainSecret string
		Kind                            credentials.CredentialKind
	} `json:"credential"`
	InitialTarget drafts.Draft                `json:"initial_target"`
	InitialOther  drafts.Draft                `json:"initial_other"`
	Primary       drafts.Draft                `json:"primary"`
	Nullable      drafts.Draft                `json:"nullable"`
	Clients       []clients.GlobalClient      `json:"clients"`
	Bindings      []clients.NodeClientBinding `json:"bindings"`
	AMarker       struct {
		ClientID string `json:"client_id"`
		NodeID   string `json:"node_id"`
		Uplink   int64  `json:"uplink"`
		Downlink int64  `json:"downlink"`
	} `json:"a_marker"`
	BMarker struct {
		ClientID string          `json:"client_id"`
		Uplink   int64           `json:"uplink"`
		Downlink int64           `json:"downlink"`
		Version  json.RawMessage `json:"version"`
	} `json:"b_marker"`
	RevisionID string `json:"revision_id"`
	EditTag    string `json:"edit_tag"`
}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func read(p string, v any)  { b, e := os.ReadFile(p); must(e); must(json.Unmarshal(b, v)) }
func output(v any)          { b, e := json.Marshal(v); must(e); fmt.Println(string(b)) }
func quote(s string) string { return `"` + s + `"` }
func main() {
	mode := flag.String("mode", "setup", "setup, snapshot, expected")
	root := flag.String("root", "", "new independent run root")
	inputPath := flag.String("input", "", "external immutable fixture input")
	expectedPath := flag.String("expected", "", "external immutable expected")
	flag.Parse()
	if *mode == "expected" {
		// Keep every original expectation member. Only Document values use the
		// exact existing Go typed decode; the runner reads other constraints
		// losslessly from the original file, never from this typed view.
		var e map[string]json.RawMessage
		read(*expectedPath, &e)
		var documents map[string]drafts.Document
		must(json.Unmarshal(e["documents"], &documents))
		normalized, err := json.Marshal(documents)
		must(err)
		e["documents"] = normalized
		output(e)
		return
	}
	var f fixture
	read(*inputPath, &f)
	ctx := context.Background()
	dbPath := filepath.Join(*root, "controller.sqlite3")
	if *mode == "setup" {
		if _, e := os.Stat(*root); !os.IsNotExist(e) {
			panic("setup requires a new run root")
		}
		must(os.MkdirAll(*root, 0700))
		key := make([]byte, 32)
		_, e := rand.Read(key)
		must(e)
		must(os.WriteFile(filepath.Join(*root, "secret.key"), []byte(base64.StdEncoding.EncodeToString(key)+"\n"), 0600))
		db, e := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: dbPath, DatabaseBusyTimeout: time.Second})
		must(e)
		defer db.Close()
		_, e = app.RunControllerMigrations(ctx, db)
		must(e)
		tx := storecore.NewTransactor(db)
		codec := credentials.NewSecretCodec(key)
		if codec.IsErr() {
			panic(codec.Err())
		}
		cipher := codec.Value().Encode([]byte(f.Credential.PlainSecret))
		if cipher.IsErr() {
			panic(cipher.Err())
		}
		_, e = storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: f.Credential.ID, Name: f.Credential.Name, Username: f.Credential.Username, Kind: f.Credential.Kind, EncryptedSecret: cipher.Value()})
		must(e)
		nr := storenodes.NewRepository(db, tx)
		for _, n := range []nodes.Node{f.Target, f.Other} {
			_, e = nr.Create(ctx, n)
			must(e)
		}
		dr := storedrafts.NewRepository(db, tx)
		for _, d := range []drafts.Draft{f.InitialTarget, f.InitialOther} {
			_, e = dr.GetOrCreate(ctx, d.NodeID)
			must(e)
			_, e = dr.Save(ctx, d)
			must(e)
			_, e = db.ExecContext(ctx, `UPDATE node_drafts SET created_at=?,updated_at=?,last_applied_revision=? WHERE node_id=?`, d.CreatedAt.Format(time.RFC3339Nano), d.UpdatedAt.Format(time.RFC3339Nano), d.LastAppliedRevision, d.NodeID)
			must(e)
		}
		cr := storeclients.NewRepository(db, tx)
		for _, c := range f.Clients {
			_, e = cr.Create(ctx, c)
			must(e)
		}
		for _, b := range f.Bindings {
			_, e = cr.UpsertBinding(ctx, b)
			must(e)
		}
		// History/applied are explicit local fixtures, not an executed node revision.
		_, e = dr.CreateRevision(ctx, drafts.NodeRevision{RevisionID: f.RevisionID, Frozen: drafts.FrozenCompilation{Draft: f.InitialTarget, Clients: f.Clients, Bindings: f.Bindings, Compiled: compiler.CompiledNode{NodeID: f.Target.ID}}})
		must(e)
		// Exactly the existing Node schema, placed in this test DB as an A marker only.
		_, e = db.ExecContext(ctx, nodetraffic.CreateTrafficCountersSQL)
		must(e)
		a := f.AMarker
		for _, scope := range []struct{ kind, id string }{{"node", a.NodeID}, {"client", a.ClientID}} {
			_, e = db.ExecContext(ctx, `INSERT INTO traffic_counters(scope_type,scope_id,uplink_total,downlink_total,cycle_usage,last_raw_uplink,last_raw_downlink,xray_boot_id,updated_at) VALUES(?,?,?,?,?,?,?,?,?)`, scope.kind, scope.id, a.Uplink, a.Downlink, a.Uplink+a.Downlink, a.Uplink, a.Downlink, "worker-local-fixture", f.InitialTarget.UpdatedAt.Format(time.RFC3339Nano))
			must(e)
		}
		b := f.BMarker
		_, e = db.ExecContext(ctx, `INSERT INTO client_traffic_usage(client_id,lifetime_uplink,lifetime_downlink,cycle_uplink,cycle_downlink,received_at) VALUES(?,?,?,?,?,?)`, b.ClientID, b.Uplink, b.Downlink, b.Uplink, b.Downlink, f.InitialTarget.UpdatedAt.Format(time.RFC3339Nano))
		must(e)
		_, e = db.ExecContext(ctx, `INSERT INTO client_contribution_watermarks(node_id,client_id,uplink_high_watermark,downlink_high_watermark,source,source_updated_at,received_at) VALUES(?,?,?,?,?,?,?)`, a.NodeID, a.ClientID, a.Uplink, a.Downlink, "worker-independent-fixture", f.InitialTarget.UpdatedAt.Format(time.RFC3339Nano), f.InitialTarget.UpdatedAt.Format(time.RFC3339Nano))
		must(e)
		_, e = db.ExecContext(ctx, `INSERT INTO client_contribution_history(node_id,client_id,uplink_delta,downlink_delta,source,source_updated_at,received_at) VALUES(?,?,?,?,?,?,?)`, a.NodeID, b.ClientID, b.Uplink, b.Downlink, "worker-independent-fixture", f.InitialTarget.UpdatedAt.Format(time.RFC3339Nano), f.InitialTarget.UpdatedAt.Format(time.RFC3339Nano))
		must(e)
		output(map[string]any{"database": dbPath, "fixture": true, "node_execution": false, "unconsumed": map[string]any{"b_marker.version": b.Version}})
		return
	}
	if *mode != "snapshot" {
		panic("unknown mode")
	}
	db, e := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: dbPath, DatabaseBusyTimeout: time.Second})
	must(e)
	defer db.Close()
	_, e = db.ExecContext(ctx, "PRAGMA query_only=1")
	must(e)
	schema := []any{}
	tables := map[string]any{}
	r, e := db.QueryContext(ctx, `SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name`)
	must(e)
	var names []string
	for r.Next() {
		var kind, name, table string
		var sqlText sql.NullString
		must(r.Scan(&kind, &name, &table, &sqlText))
		schema = append(schema, []any{kind, name, table, sqlText.String})
		if kind == "table" {
			names = append(names, name)
		}
	}
	must(r.Err())
	must(r.Close())
	for _, name := range names {
		rows, e := db.QueryContext(ctx, "SELECT * FROM "+quote(name))
		must(e)
		columns, e := rows.Columns()
		must(e)
		values := [][]any{}
		for rows.Next() {
			v := make([]any, len(columns))
			p := make([]any, len(columns))
			for i := range v {
				p[i] = &v[i]
			}
			must(rows.Scan(p...))
			for i, x := range v {
				if n, ok := x.(int64); ok {
					v[i] = json.Number(strconv.FormatInt(n, 10))
				}
				if b, ok := x.([]byte); ok {
					v[i] = map[string]string{"blob": base64.StdEncoding.EncodeToString(b)}
				}
			}
			values = append(values, v)
		}
		must(rows.Err())
		must(rows.Close())
		sort.Slice(values, func(i, j int) bool {
			a, _ := json.Marshal(values[i])
			b, _ := json.Marshal(values[j])
			return string(a) < string(b)
		})
		tables[name] = map[string]any{"columns": columns, "rows": values}
	}
	dr := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	documents := map[string]drafts.Draft{}
	must(storecore.NewTransactor(db).WithTx(ctx, func(tx *sql.Tx) error {
		for _, n := range []nodes.Node{f.Target, f.Other} {
			d, e := dr.GetTx(ctx, tx, n.ID)
			if e != nil {
				return e
			}
			documents[n.ID] = d
		}
		return nil
	}))
	output(map[string]any{"drafts": documents, "state": map[string]any{"schema": schema, "tables": tables}})
}
