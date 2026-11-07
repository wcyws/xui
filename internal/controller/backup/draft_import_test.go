package backup_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/drafts"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

type importTx struct {
	runner drafts.TxRunner
	calls  int
	fail   error
}

func (r *importTx) WithTx(c context.Context, f func(*sql.Tx) error) error {
	r.calls++
	return r.runner.WithTx(c, func(tx *sql.Tx) error {
		if e := f(tx); e != nil {
			return e
		}
		return r.fail
	})
}

type importRepo struct {
	*storedrafts.Repository
	reads, writes int
}

func (r *importRepo) GetTx(c context.Context, tx *sql.Tx, id string) (drafts.Draft, error) {
	r.reads++
	return r.Repository.GetTx(c, tx, id)
}
func (r *importRepo) SaveTx(c context.Context, tx *sql.Tx, d drafts.Draft) (drafts.Draft, error) {
	r.writes++
	return r.Repository.SaveTx(c, tx, d)
}

func TestDraftImportCompleteReplacementAndTransaction(t *testing.T) {
	ctx := context.Background()
	db, e := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "import.sqlite3"), DatabaseBusyTimeout: time.Second})
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = app.RunControllerMigrations(ctx, db); e != nil {
		t.Fatal(e)
	}
	tx := &importTx{runner: storecore.NewTransactor(db)}
	repo := &importRepo{Repository: storedrafts.NewRepository(db, tx.runner)}
	for _, id := range []string{"worker-target", "worker-other"} {
		if _, e = repo.Repository.GetOrCreate(ctx, id); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = db.Exec(`UPDATE node_drafts SET draft_version=9007199254741007,created_at='2024-05-06T07:08:09Z',last_applied_revision='worker-retained-history' WHERE node_id='worker-target'`); e != nil {
		t.Fatal(e)
	}
	read := func(id string) drafts.Draft {
		var d drafts.Draft
		if e := tx.runner.WithTx(ctx, func(t *sql.Tx) error { var e error; d, e = repo.Repository.GetTx(ctx, t, id); return e }); e != nil {
			t.Fatal(e)
		}
		return d
	}
	before, other := read("worker-target"), read("worker-other")
	var source drafts.Draft
	raw := `{"node_id":"foreign-source","draft_version":76,"created_at":"2003-04-05T06:07:08Z","last_applied_revision":"foreign-applied","document":{"schema_version":"xui-draft/v1","inbounds":[{"id":"w-maple","tag":"w-maple","protocol":"vless","port":1443,"protocol_config":{"decryption":"none","flow":"","n":9007199254741021},"transport":{"Kind":"raw","Raw":{"Header":{"Type":"http"}}},"security":{"Kind":"tls","TLS":{"ServerName":"worker.invalid","Certificates":[{"ocspStapling":18446744073709551615}]}},"sockopt":{"happyEyeballs":{"tryDelayMs":18446744073709551615}},"xmux":{"hKeepAlivePeriod":9223372036854775807}},{"id":"w-cedar","tag":"w-cedar","protocol":"hysteria2","port":7443}],"outbounds":[{"id":"w-freedom","tag":"w-freedom","protocol":"freedom","vless":{"download_settings":{"address":"inactive.worker.invalid","port":1234}}},{"id":"w-freedom","tag":"duplicate","protocol":"freedom"}],"core":{"core_type":"xray","target_version":"26.7.28","api_address":"127.0.0.1:19851"},"raw_patch":{"present":true,"value":{"number":9007199254741023,"decimal":3.140,"order":["cedar","maple","cedar"]}}}}`
	if e = json.Unmarshal([]byte(raw), &source); e != nil {
		t.Fatal(e)
	}
	service := backup.NewDraftImportService(tx, repo)
	saved, e := service.ImportNodeDraft(ctx, "worker-target", source)
	if e != nil {
		t.Fatal(e)
	}
	if tx.calls != 1 || repo.reads != 1 || repo.writes != 1 {
		t.Fatalf("calls=%d/%d/%d", tx.calls, repo.reads, repo.writes)
	}
	if !reflect.DeepEqual(saved.Document, source.Document) || saved.NodeID != before.NodeID || saved.Version != before.Version+1 || saved.CreatedAt != before.CreatedAt || saved.LastAppliedRevision != before.LastAppliedRevision || !saved.UpdatedAt.After(before.UpdatedAt) {
		t.Fatal("replacement or target metadata differs")
	}
	if !reflect.DeepEqual(saved, read("worker-target")) || !reflect.DeepEqual(other, read("worker-other")) {
		t.Fatal("saved readback or other Draft differs")
	}
	for _, pair := range []struct {
		in, out bool
		present bool
		value   string
	}{{true, false, false, "null"}, {false, true, true, "null"}, {true, true, true, `{"n":9007199254741027}`}} {
		d := drafts.EmptyDocument()
		if pair.in {
			d.Inbounds = nil
		}
		if pair.out {
			d.Outbounds = nil
		}
		d.RawPatch = drafts.RawPatch{Present: pair.present, Value: json.RawMessage(pair.value)}
		got, e := service.ImportNodeDraft(ctx, "worker-target", drafts.Draft{Document: d})
		if e != nil || !reflect.DeepEqual(got.Document, d) {
			t.Fatalf("null replacement %v", e)
		}
	}
	before = read("worker-target")
	writes := repo.writes
	invalid := source
	invalid.Document.SchemaVersion = "wrong"
	if d, e := service.ImportNodeDraft(ctx, "worker-target", invalid); e == nil || !reflect.DeepEqual(d, drafts.Draft{}) || repo.writes != writes {
		t.Fatal("schema saved or nonzero failure")
	}
	if d, e := service.ImportNodeDraft(ctx, "absent-target", source); !errors.Is(e, sql.ErrNoRows) || !reflect.DeepEqual(d, drafts.Draft{}) {
		t.Fatal("missing was initialized or cause lost")
	}
	cause := errors.New("bounded failure after save")
	tx.fail = cause
	if d, e := service.ImportNodeDraft(ctx, "worker-target", source); !errors.Is(e, cause) || !reflect.DeepEqual(d, drafts.Draft{}) {
		t.Fatal("transaction failure returned saved result")
	}
	if !reflect.DeepEqual(before, read("worker-target")) {
		t.Fatal("failed transaction changed target")
	}
	if d, e := backup.NewDraftImportService(nil, nil).ImportNodeDraft(ctx, "worker-target", source); e == nil || !reflect.DeepEqual(d, drafts.Draft{}) {
		t.Fatal("dependency failure")
	}
}
