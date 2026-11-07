package backup_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/recovery"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	draftmigrations "github.com/wcyws/xui/migrations/controller/drafts"
)

type exportTx struct {
	run func(context.Context, func(*sql.Tx) error) error
}

func (x exportTx) WithTx(c context.Context, f func(*sql.Tx) error) error { return x.run(c, f) }

type exportReader struct {
	read func(context.Context, *sql.Tx, string) (drafts.Draft, error)
}

func (x exportReader) GetTx(c context.Context, t *sql.Tx, id string) (drafts.Draft, error) {
	return x.read(c, t, id)
}

func TestDraftExportSavedSQLiteIsCompleteAndReadOnly(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.sqlite3"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	raw := `{"schema_version":"xui-draft/v1","inbounds":[{"id":"z","tag":"z","protocol":"vless","port":0,"protocol_config":{"big":9007199254740993123},"transport":{"Kind":"xhttp","Raw":{},"XHTTP":{"ScMaxBufferedPosts":9223372036854775807}},"security":{"Kind":"tls","TLS":{"ServerName":"秘密","Certificates":[{"ocspStapling":18446744073709551615}]}},"sockopt":{"tcpFastOpen":false,"happyEyeballs":{"tryDelayMs":18446744073709551615}},"final_mask":{"tcp":[{"type":"unknown","settings":{"decimal":2.370,"big":9007199254740993123}},{"type":"unknown","settings":null}],"quicParams":{"maxIdleTimeout":9223372036854775807}},"xmux":{"hKeepAlivePeriod":9223372036854775807}},{"id":"a","tag":"a","protocol":"hysteria2","port":0}],"outbounds":[{"id":"z","tag":"z","protocol":"freedom","protocol_config":{"big":-9223372036854775808},"vless":{"id":"unselected","download_settings":{"address":"download","transport":{"Kind":"xhttp","XHTTP":{"Mode":"auto"}},"security":{"Kind":"none"}}},"wireguard":{"private_key":"synthetic","reserved":"AQID"}},{"id":"a","tag":"a","protocol":"blackhole"}],"core":{"core_type":"xray","target_version":"synthetic","api_address":"127.0.0.1:19085"},"raw_patch":{"present":true,"value":{"big":9007199254740993123,"decimal":2.370,"long":0.27182818284590452353602874713526624977572470936995,"huge":123456789012345678901234567890123456789,"overflow":7e4000,"underflow":7e-4000,"exponent":1e+7,"null":null,"list":["z","a","z"]}}}`
	var document drafts.Document
	if err = json.Unmarshal([]byte(raw), &document); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"rich", "absent", "null"} {
		d, e := repo.GetOrCreate(ctx, id)
		if e != nil {
			t.Fatal(e)
		}
		d.Version = 9007199254740993
		d.Document = document
		if id != "rich" {
			d.Document = drafts.EmptyDocument()
			d.Document.RawPatch.Present = id == "null"
		}
		if _, e = repo.Save(ctx, d); e != nil {
			t.Fatal(e)
		}
	}
	if _, err = db.Exec(`UPDATE node_drafts SET created_at='2026-11-01T01:02:03.123456789Z', updated_at='2026-11-02T04:05:06.987654321Z', last_applied_revision='synthetic-applied'`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO node_drafts(node_id,draft_version,document,created_at,updated_at) VALUES('bad',1,'{"schema_version":"unsupported","secret":"hidden"}','bad-time','bad-time')`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`PRAGMA query_only=1`); err != nil {
		t.Fatal(err)
	}
	var before int
	db.QueryRow(`SELECT total_changes()`).Scan(&before)
	txRunner := storecore.NewTransactor(db)
	txCalls, reads := 0, 0
	service := backup.NewDraftExportService(exportTx{func(c context.Context, f func(*sql.Tx) error) error { txCalls++; return txRunner.WithTx(c, f) }}, exportReader{func(c context.Context, tx *sql.Tx, id string) (drafts.Draft, error) {
		reads++
		return repo.GetTx(c, tx, id)
	}})
	for _, id := range []string{"rich", "absent", "null"} {
		var want drafts.Draft
		if err = txRunner.WithTx(ctx, func(tx *sql.Tx) error { var e error; want, e = repo.GetTx(ctx, tx, id); return e }); err != nil {
			t.Fatal(err)
		}
		body, e := service.ExportNodeDraft(ctx, id)
		if e != nil {
			t.Fatal(e)
		}
		wantBytes, e := json.Marshal(want)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(body, wantBytes) {
			t.Fatal("export differs from complete saved Draft")
		}
		yamlBody, yamlErr := service.ExportNodeDraftYAML(ctx, id)
		if yamlErr != nil {
			t.Fatal(yamlErr)
		}
		assertDraftYAMLJSON(t, yamlBody, wantBytes)
		var fields map[string]json.RawMessage
		json.Unmarshal(body, &fields)
		if len(fields) != 6 {
			t.Fatalf("fields=%v", fields)
		}
		var got drafts.Draft
		if e = json.Unmarshal(body, &got); e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatal("typed roundtrip differs")
		}
		if id == "rich" {
			for _, token := range []string{"9007199254740993", "9223372036854775807", "18446744073709551615", "9007199254740993123", "-9223372036854775808", "2.370", "1e+7", "unselected"} {
				if !bytes.Contains(body, []byte(token)) {
					t.Fatalf("missing %s", token)
				}
			}
		}
	}
	if txCalls != 6 || reads != 6 {
		t.Fatalf("calls %d/%d", txCalls, reads)
	}
	for _, id := range []string{"missing", "bad"} {
		body, e := service.ExportNodeDraftYAML(ctx, id)
		if body != nil || e == nil {
			t.Fatalf("%s: %q/%v", id, body, e)
		}
		if id == "missing" && !errors.Is(e, sql.ErrNoRows) {
			t.Fatal(e)
		}
		if id == "bad" {
			var de interface{ Unwrap() error }
			if !errors.As(e, &de) || de.Unwrap() == nil {
				t.Fatal("lost read cause")
			}
		}
	}
	var after, count int
	db.QueryRow(`SELECT total_changes()`).Scan(&after)
	db.QueryRow(`SELECT COUNT(*) FROM node_drafts`).Scan(&count)
	if before != after || count != 4 {
		t.Fatalf("read mutated DB %d/%d rows=%d", before, after, count)
	}
}

func TestDraftExportSavedSQLitePreservesJSONStrings(t *testing.T) {
	// Public literals and decoded string expectations are fixed before export.
	cases := []struct {
		id, literal, key, value, targetVersion string
	}{
		{"slash", `{"a\/b":"c\/d"}`, "a/b", "c/d", "p1-public-slash"},
		{"surrogate_pair", `{"\ud83d\ude00":"\ud83d\ude00"}`, "\U0001f600", "\U0001f600", "p1-public-pair"},
		{"literal_nel", "{\"raw\u0085key\":\"raw\u0085tail\"}", "raw\u0085key", "raw\u0085tail", "typed\u0085tail"},
	}
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.sqlite3"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	txRunner := storecore.NewTransactor(db)
	repo := storedrafts.NewRepository(db, txRunner)
	wants := make([]drafts.Draft, 0, len(cases))
	createdAt := time.Date(2026, 11, 7, 1, 2, 3, 123456789, time.UTC)
	updatedAt := time.Date(2026, 11, 7, 4, 5, 6, 987654321, time.UTC)
	for _, tc := range cases {
		d, err := repo.GetOrCreate(ctx, tc.id)
		if err != nil {
			t.Fatal(err)
		}
		d.Version = 9007199254740993
		d.Document = drafts.EmptyDocument()
		d.Document.Core.TargetVersion = tc.targetVersion
		d.Document.RawPatch = drafts.RawPatch{Present: true, Value: json.RawMessage(tc.literal)}
		if _, err = repo.Save(ctx, d); err != nil {
			t.Fatal(err)
		}
		d.CreatedAt, d.UpdatedAt, d.LastAppliedRevision = createdAt, updatedAt, "p1-public-applied"
		wants = append(wants, d)
	}
	if _, err = db.Exec(`UPDATE node_drafts SET created_at=?, updated_at=?, last_applied_revision=?`, createdAt.Format(time.RFC3339Nano), updatedAt.Format(time.RFC3339Nano), "p1-public-applied"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`PRAGMA query_only=1`); err != nil {
		t.Fatal(err)
	}
	var before int
	if err = db.QueryRow(`SELECT total_changes()`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	txCalls, reads := 0, 0
	service := backup.NewDraftExportService(exportTx{func(c context.Context, f func(*sql.Tx) error) error {
		txCalls++
		return txRunner.WithTx(c, f)
	}}, exportReader{func(c context.Context, tx *sql.Tx, id string) (drafts.Draft, error) {
		reads++
		return repo.GetTx(c, tx, id)
	}})
	for i, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			wantBytes, err := json.Marshal(wants[i])
			if err != nil {
				t.Fatal(err)
			}
			body, err := service.ExportNodeDraft(ctx, tc.id)
			if err != nil || !bytes.Equal(body, wantBytes) {
				t.Fatalf("complete saved JSON/metadata: %s / %v", body, err)
			}
			var saved drafts.Draft
			if err = json.Unmarshal(body, &saved); err != nil {
				t.Fatal(err)
			}
			var raw map[string]string
			if err = json.Unmarshal(saved.Document.RawPatch.Value, &raw); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(raw, map[string]string{tc.key: tc.value}) || saved.Document.Core.TargetVersion != tc.targetVersion || !saved.Document.RawPatch.Present {
				t.Fatalf("F05 differs from manual string expectations: %q / %q", raw, saved.Document.Core.TargetVersion)
			}
			if txCalls != i*2+1 || reads != i*2+1 {
				t.Fatalf("JSON tx/read calls %d/%d", txCalls, reads)
			}
			yamlBody, err := service.ExportNodeDraftYAML(ctx, tc.id)
			if err != nil || len(yamlBody) == 0 {
				t.Fatalf("YAML body/error: %q / %v", yamlBody, err)
			}
			assertDraftYAMLJSON(t, yamlBody, wantBytes)
			if tc.id == "literal_nel" && !bytes.Contains(yamlBody, []byte(`\N`)) {
				t.Fatal("NEL must be emitted as a quoted escape")
			}
			if txCalls != i*2+2 || reads != i*2+2 {
				t.Fatalf("YAML tx/read calls %d/%d", txCalls, reads)
			}
		})
	}
	var after, count, revisions, queryOnly int
	for _, query := range []struct {
		sql string
		dst *int
	}{{`SELECT total_changes()`, &after}, {`SELECT COUNT(*) FROM node_drafts`, &count}, {`SELECT COUNT(*) FROM node_revisions`, &revisions}, {`PRAGMA query_only`, &queryOnly}} {
		if err = db.QueryRow(query.sql).Scan(query.dst); err != nil {
			t.Fatal(err)
		}
	}
	if txCalls != 6 || reads != 6 || before != after || count != 3 || revisions != 0 || queryOnly != 1 {
		t.Fatalf("calls=%d/%d changes=%d/%d drafts=%d revisions=%d query_only=%d", txCalls, reads, before, after, count, revisions, queryOnly)
	}
}

func TestDraftExportHTTPImportedDuplicateKeysUseLastWholeValue(t *testing.T) {
	// Public import literals and complete effective values precede any YAML.
	cases := []struct {
		id, raw, effective string
		version            int64
		keys               []string
	}{
		{"p2-scalar-central-2243", `{"k":1,"k":2}`, `{"k":2}`, 9007199254741273, []string{"k"}},
		{"p2-key-nested-central-2243", `{"k":1,"\u006b":9007199254741371,"obj":{"a":1},"obj":{"b":2},"nullable":3,"nullable":null,"items":[{"x":1,"x":2},{"x":1,"x":2},"keep","keep"],"decimal":0.3141592653589793238462643383279,"exponent":5.625000000000000000000000003e+210,"number_string":"9007199254741371"}`, `{"k":9007199254741371,"obj":{"b":2},"nullable":null,"items":[{"x":2},{"x":2},"keep","keep"],"decimal":0.3141592653589793238462643383279,"exponent":5.625000000000000000000000003e+210,"number_string":"9007199254741371"}`, 9007199254741311, []string{"k", "obj", "nullable", "items", "decimal", "exponent", "number_string"}},
	}
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "duplicates.sqlite3")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = storecore.NewMigrator(db, draftmigrations.Definitions()).Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	txRunner := storecore.NewTransactor(db)
	repo := storedrafts.NewRepository(db, txRunner)
	handler := recovery.NewDraftImportHandler(backup.NewDraftImportService(txRunner, repo))
	createdAt, _ := time.Parse(time.RFC3339Nano, "2026-11-03T01:02:03.004005006Z")
	initialUpdatedAt, _ := time.Parse(time.RFC3339Nano, "2026-11-04T02:03:04.005006007Z")
	const applied = "p2-target-marker-not-a-node-apply"
	saved := make([]drafts.Draft, 0, len(cases))
	wants := make([]drafts.Draft, 0, len(cases))
	for _, tc := range cases {
		if _, err = repo.GetOrCreate(ctx, tc.id); err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(`UPDATE node_drafts SET draft_version=?, created_at=?, updated_at=?, last_applied_revision=? WHERE node_id=?`, tc.version, createdAt.Format(time.RFC3339Nano), initialUpdatedAt.Format(time.RFC3339Nano), applied, tc.id); err != nil {
			t.Fatal(err)
		}
		document := drafts.EmptyDocument()
		document.Core = drafts.CoreMetadata{CoreType: "xray", TargetVersion: "p2-focused-only", APIAddress: "127.0.0.1:19086"}
		document.RawPatch = drafts.RawPatch{Present: true, Value: json.RawMessage(tc.raw)}
		wantDocument := document
		wantDocument.RawPatch.Value = json.RawMessage(tc.effective)
		file := `{"last_applied_revision":"source-marker-not-restored","node_id":"p2-source-metadata-not-the-target","draft_version":19,"document":{"schema_version":"xui-draft/v1","inbounds":[],"outbounds":[],"core":{"core_type":"xray","target_version":"p2-focused-only","api_address":"127.0.0.1:19086"},"raw_patch":{"present":true,"value":` + tc.raw + `}},"created_at":"2026-10-01T00:00:00Z","updated_at":"2026-10-02T00:00:00Z"}`
		request := httptest.NewRequest("POST", "/api/v1/nodes/"+tc.id+"/draft/import", strings.NewReader(file))
		request.SetPathValue("id", tc.id)
		response := httptest.NewRecorder()
		start := time.Now().UTC()
		if err = handler.Handle(response, request); err != nil {
			t.Fatal(err)
		}
		end := time.Now().UTC()
		var imported struct {
			OK   bool         `json:"ok"`
			Data drafts.Draft `json:"data"`
		}
		if err = json.Unmarshal(response.Body.Bytes(), &imported); err != nil || response.Code != 200 || !imported.OK {
			t.Fatalf("HTTP import: %d %s / %v", response.Code, response.Body, err)
		}
		d := imported.Data
		if d.NodeID != tc.id || d.Version != tc.version+1 || d.CreatedAt != createdAt || d.LastAppliedRevision != applied || d.UpdatedAt.Equal(initialUpdatedAt) || d.UpdatedAt.Before(start) || d.UpdatedAt.After(end) || !reflect.DeepEqual(d.Document, document) {
			t.Fatal("import changed target identity or lost the original raw members")
		}
		var stored drafts.Draft
		if err = txRunner.WithTx(ctx, func(tx *sql.Tx) error { var err error; stored, err = repo.GetTx(ctx, tx, tc.id); return err }); err != nil || !reflect.DeepEqual(stored, d) {
			t.Fatalf("full saved SQL/import identity: %v", err)
		}
		saved = append(saved, d)
		d.Document = wantDocument
		wants = append(wants, d)
	}
	if _, err = db.Exec(`PRAGMA query_only=1`); err != nil {
		t.Fatal(err)
	}
	var before int
	if err = db.QueryRow(`SELECT total_changes()`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	beforeBytes, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	txCalls, reads := 0, 0
	service := backup.NewDraftExportService(exportTx{func(c context.Context, f func(*sql.Tx) error) error {
		txCalls++
		return txRunner.WithTx(c, f)
	}}, exportReader{func(c context.Context, tx *sql.Tx, id string) (drafts.Draft, error) {
		reads++
		return repo.GetTx(c, tx, id)
	}})
	for i, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			original, err := json.Marshal(saved[i])
			if err != nil {
				t.Fatal(err)
			}
			body, err := service.ExportNodeDraft(ctx, tc.id)
			if err != nil || !bytes.Equal(body, original) || !bytes.Contains(body, []byte(tc.raw)) || txCalls != i*2+1 || reads != i*2+1 {
				t.Fatalf("original full F05 bytes/raw/calls: %q / %v / %d/%d", body, err, txCalls, reads)
			}
			yamlBody, err := service.ExportNodeDraftYAML(ctx, tc.id)
			if err != nil || len(yamlBody) == 0 || txCalls != i*2+2 || reads != i*2+2 {
				t.Fatalf("YAML bytes/error/calls: %q / %v / %d/%d", yamlBody, err, txCalls, reads)
			}
			// These two cases fit the ordinary consumer's numeric ranges. Its
			// decoded floats are deliberately not the precision oracle.
			var ordinary any
			if err = yaml.Unmarshal(yamlBody, &ordinary); err != nil {
				t.Fatalf("ordinary YAML consumer rejected saved Draft: %v", err)
			}
			want, err := json.Marshal(wants[i])
			if err != nil {
				t.Fatal(err)
			}
			assertDraftYAMLJSON(t, yamlBody, want)
			var node yaml.Node
			if err = yaml.Unmarshal(yamlBody, &node); err != nil {
				t.Fatal(err)
			}
			raw := node.Content[0]
			for _, key := range []string{"document", "raw_patch", "value"} {
				var field *yaml.Node
				for j := 0; j < len(raw.Content); j += 2 {
					if raw.Content[j].Value == key {
						field = raw.Content[j+1]
						break
					}
				}
				if field == nil {
					t.Fatalf("missing complete field %s", key)
				}
				raw = field
			}
			var keys []string
			for j := 0; j < len(raw.Content); j += 2 {
				keys = append(keys, raw.Content[j].Value)
			}
			if !reflect.DeepEqual(keys, tc.keys) {
				t.Fatalf("first key positions changed: %q", keys)
			}
		})
	}
	afterBytes, err := os.ReadFile(dbPath)
	if err != nil || !bytes.Equal(beforeBytes, afterBytes) {
		t.Fatalf("complete SQLite file changed: %v", err)
	}
	var after, count, revisions, migrations, queryOnly int
	for _, query := range []struct {
		sql string
		dst *int
	}{{`SELECT total_changes()`, &after}, {`SELECT COUNT(*) FROM node_drafts`, &count}, {`SELECT COUNT(*) FROM node_revisions`, &revisions}, {`SELECT COUNT(*) FROM schema_migrations`, &migrations}, {`PRAGMA query_only`, &queryOnly}} {
		if err = db.QueryRow(query.sql).Scan(query.dst); err != nil {
			t.Fatal(err)
		}
	}
	if txCalls != 4 || reads != 4 || before != after || count != 2 || revisions != 0 || migrations != 3 || queryOnly != 1 {
		t.Fatalf("calls=%d/%d changes=%d/%d drafts=%d revisions=%d migrations=%d query_only=%d", txCalls, reads, before, after, count, revisions, migrations, queryOnly)
	}
}

func TestDraftExportReturnsNoBytesWhenTransactionFailsAfterRead(t *testing.T) {
	cause := errors.New("commit failure")
	reads := 0
	s := backup.NewDraftExportService(exportTx{func(c context.Context, f func(*sql.Tx) error) error {
		if e := f(nil); e != nil {
			return e
		}
		return cause
	}}, exportReader{func(context.Context, *sql.Tx, string) (drafts.Draft, error) {
		reads++
		return drafts.Draft{Document: drafts.EmptyDocument()}, nil
	}})
	body, err := s.ExportNodeDraftYAML(context.Background(), "node")
	if body != nil || !errors.Is(err, cause) || reads != 1 {
		t.Fatalf("body/error/reads=%q/%v/%d", body, err, reads)
	}
}

func TestDraftExportPreservesMarshalAndContextCauses(t *testing.T) {
	tx := exportTx{func(c context.Context, f func(*sql.Tx) error) error { return f(nil) }}
	s := backup.NewDraftExportService(tx, exportReader{func(context.Context, *sql.Tx, string) (drafts.Draft, error) {
		d := drafts.EmptyDocument()
		d.RawPatch.Value = json.RawMessage("{")
		return drafts.Draft{Document: d}, nil
	}})
	body, err := s.ExportNodeDraftYAML(context.Background(), "node")
	var syntax *json.SyntaxError
	if body != nil || !errors.As(err, &syntax) {
		t.Fatalf("marshal cause=%v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s = backup.NewDraftExportService(storecore.NewTransactor(nil), exportReader{})
	body, err = s.ExportNodeDraftYAML(ctx, "node")
	if body != nil || !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// Compare every JSON value through Node scalar text, never float64 decoding.
func assertDraftYAMLJSON(t *testing.T, body, want []byte) {
	t.Helper()
	var document yaml.Node
	if err := yaml.Unmarshal(body, &document); err != nil {
		t.Fatal(err)
	}
	var encode func(*yaml.Node) json.RawMessage
	encode = func(n *yaml.Node) json.RawMessage {
		switch n.Kind {
		case yaml.DocumentNode:
			return encode(n.Content[0])
		case yaml.MappingNode:
			if len(n.Content) > 0 && n.Style&yaml.FlowStyle != 0 {
				t.Fatal("nonempty mapping must be block")
			}
			m := map[string]json.RawMessage{}
			for i := 0; i < len(n.Content); i += 2 {
				m[n.Content[i].Value] = encode(n.Content[i+1])
			}
			b, e := json.Marshal(m)
			if e != nil {
				t.Fatal(e)
			}
			return b
		case yaml.SequenceNode:
			if len(n.Content) > 0 && n.Style&yaml.FlowStyle != 0 {
				t.Fatal("nonempty sequence must be block")
			}
			a := make([]json.RawMessage, 0, len(n.Content))
			for _, c := range n.Content {
				a = append(a, encode(c))
			}
			b, e := json.Marshal(a)
			if e != nil {
				t.Fatal(e)
			}
			return b
		case yaml.ScalarNode:
			switch n.Tag {
			case "!!int", "!!float", "!!bool", "!!null":
				return json.RawMessage(n.Value)
			case "!!str":
				b, e := json.Marshal(n.Value)
				if e != nil {
					t.Fatal(e)
				}
				return b
			default:
				t.Fatalf("unexpected scalar tag %s", n.Tag)
			}
		}
		t.Fatal("unexpected YAML node")
		return nil
	}
	decode := func(b []byte) any {
		var v any
		d := json.NewDecoder(bytes.NewReader(b))
		d.UseNumber()
		if e := d.Decode(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	if !reflect.DeepEqual(decode(encode(&document)), decode(want)) {
		t.Fatal("complete YAML differs from original JSON values/types/number text")
	}
}
