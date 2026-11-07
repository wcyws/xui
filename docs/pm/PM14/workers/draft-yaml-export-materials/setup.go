// Local synthetic setup only. The final Document is authored via the normal SPA Save.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
func run() error {
	input := flag.String("input", "", "literal input")
	out := flag.String("root", "", "new output")
	mode := flag.String("mode", "setup", "setup or read-only snapshot")
	keyFile := flag.String("key-file", "", "existing Base64 key")
	port := flag.Int("node-port", 1, "unused fixture SSHPort, no listener")
	flag.Parse()
	if *mode == "snapshot" {
		return snapshot(filepath.Join(*out, "controller.sqlite3"))
	}
	if *mode != "setup" {
		return fmt.Errorf("unknown mode")
	}
	if e := os.Mkdir(*out, 0700); e != nil {
		return e
	}
	raw, e := os.ReadFile(*input)
	if e != nil {
		return e
	}
	var in struct {
		NodeID    string            `json:"node_id"`
		NodeAlias string            `json:"node_alias"`
		Version   string            `json:"initial_draft_version"`
		Created   string            `json:"initial_created_at"`
		Updated   string            `json:"initial_updated_at"`
		Applied   string            `json:"initial_last_applied_revision"`
		Document  json.RawMessage   `json:"document"`
		Unsaved   map[string]string `json:"unsaved_texts"`
	}
	if e = json.Unmarshal(raw, &in); e != nil {
		return e
	}
	version, e := strconv.ParseInt(in.Version, 10, 64)
	if e != nil {
		return e
	}
	var document drafts.Document
	if e = json.Unmarshal(in.Document, &document); e != nil {
		return e
	}
	if document.SchemaVersion != drafts.DocumentSchemaVersion {
		return fmt.Errorf("unsupported input document")
	}
	if _, e = time.Parse(time.RFC3339Nano, in.Created); e != nil {
		return e
	}
	if _, e = time.Parse(time.RFC3339Nano, in.Updated); e != nil {
		return e
	}
	var key []byte
	if *keyFile != "" {
		b, e := os.ReadFile(*keyFile)
		if e != nil {
			return e
		}
		key, e = base64.StdEncoding.Strict().DecodeString(strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r"))
		if e != nil {
			return e
		}
	} else {
		key = make([]byte, 32)
		if _, e = rand.Read(key); e != nil {
			return e
		}
	}
	keyPath := filepath.Join(*out, "controller.key")
	if e = os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(key)+"\n"), 0600); e != nil {
		return e
	}
	codec := credentials.NewSecretCodec(key)
	if codec.IsErr() {
		return codec.Err()
	}
	ctx := context.Background()
	db, e := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(*out, "controller.sqlite3"), DatabaseBusyTimeout: time.Second})
	if e != nil {
		return e
	}
	defer db.Close()
	migrations, e := app.RunControllerMigrations(ctx, db)
	if e != nil {
		return e
	}
	tx := storecore.NewTransactor(db)
	credential, e := credentials.NewCredentialCreator(storecredentials.NewRepository(db, tx), codec.Value()).CreateCredential(ctx, credentials.CreateCredentialInput{Name: "synthetic-unusable-draft-export", Type: credentials.CredentialKindPrivateKey, Username: "synthetic-unusable", Secret: []byte("W14-2244 SYNTHETIC UNUSABLE PRIVATE KEY; NEVER SSH")})
	if e != nil {
		return e
	}
	node, e := storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: in.NodeID, Alias: in.NodeAlias, Host: "127.0.0.1", SSHPort: *port, CredentialID: credential.ID})
	if e != nil {
		return e
	}
	repo := storedrafts.NewRepository(db, tx)
	if _, e = repo.GetOrCreate(ctx, in.NodeID); e != nil {
		return e
	}
	if _, e = db.ExecContext(ctx, `UPDATE node_drafts SET draft_version=?,created_at=?,updated_at=?,last_applied_revision=? WHERE node_id=?`, version, in.Created, in.Updated, in.Applied, in.NodeID); e != nil {
		return e
	}
	groups := map[string]json.RawMessage{}
	if e = json.Unmarshal(in.Document, &groups); e != nil {
		return e
	}
	write := func(name string, value any) error {
		b, e := json.MarshalIndent(value, "", "  ")
		if e != nil {
			return e
		}
		return os.WriteFile(filepath.Join(*out, name), b, 0600)
	}
	if e = write("groups.json", groups); e != nil {
		return e
	}
	if e = write("setup.json", map[string]any{"node": node, "credential_id": credential.ID, "migrations": migrations, "initial_draft_version": in.Version, "initial_document": drafts.EmptyDocument(), "secret": "synthetic encrypted unusable key; not real authentication", "foreign_keys": true}); e != nil {
		return e
	}
	fmt.Println("synthetic fullschema setup complete; final document awaits normal SPA PATCH")
	return nil
}

// Directly reused from accepted draft-json-import-materials/setup.go's
// query_only whole schema/table/row/BLOB observation; no expected generation.
func snapshot(dbPath string) error {
	ctx := context.Background()
	db, e := sql.Open("sqlite", "file:"+dbPath+"?mode=ro")
	if e != nil {
		return e
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, e = db.ExecContext(ctx, "PRAGMA query_only=1"); e != nil {
		return e
	}
	schema := []any{}
	tables := map[string]any{}
	names := []string{}
	rows, e := db.QueryContext(ctx, `SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name`)
	if e != nil {
		return e
	}
	for rows.Next() {
		var kind, name, table string
		var text sql.NullString
		if e = rows.Scan(&kind, &name, &table, &text); e != nil {
			return e
		}
		schema = append(schema, []any{kind, name, table, text.String})
		if kind == "table" {
			names = append(names, name)
		}
	}
	if e = rows.Err(); e != nil {
		return e
	}
	if e = rows.Close(); e != nil {
		return e
	}
	for _, name := range names {
		r, e := db.QueryContext(ctx, "SELECT * FROM "+quote(name))
		if e != nil {
			return e
		}
		columns, e := r.Columns()
		if e != nil {
			return e
		}
		values := [][]any{}
		for r.Next() {
			v := make([]any, len(columns))
			ptr := make([]any, len(columns))
			for i := range v {
				ptr[i] = &v[i]
			}
			if e = r.Scan(ptr...); e != nil {
				return e
			}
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
		if e = r.Err(); e != nil {
			return e
		}
		if e = r.Close(); e != nil {
			return e
		}
		sort.Slice(values, func(i, j int) bool {
			a, _ := json.Marshal(values[i])
			b, _ := json.Marshal(values[j])
			return string(a) < string(b)
		})
		tables[name] = map[string]any{"columns": columns, "rows": values}
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"schema": schema, "tables": tables})
}
func quote(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }
