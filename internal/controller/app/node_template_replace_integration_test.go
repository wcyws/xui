package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetemplates "github.com/wcyws/xui/internal/controller/store/templates"
	"github.com/wcyws/xui/internal/controller/templates"
	"modernc.org/sqlite"
)

func TestNodeTemplateReplacementPostWriteSQLCauseAndRetry(t *testing.T) {
	_, db, c, ids := inboundCopyFixture(t)
	ctx := context.Background()
	router := httpapi.BuildRouter(c.Services)
	source := patchDraftThroughRouter(t, router, ids[0], ordinaryNodeReuseDocument())
	old := source.Document
	old.Core.APIAddress = "127.0.0.1:21997"
	old.RawPatch = drafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"error"}}`)}
	before := patchDraftThroughRouter(t, router, ids[1], old)
	txr := core.NewTransactor(db)
	dr := storedrafts.NewRepository(db, txr)
	cr := storeclients.NewRepository(db, txr)
	frozen, err := drafts.NewPreviewService(txr, dr, cr).CompileFrozen(ctx, ids[1])
	if err != nil {
		t.Fatal(err)
	}
	if _, err = dr.CreateRevision(ctx, drafts.NodeRevision{RevisionID: "replace-1997-old", Frozen: frozen}); err != nil {
		t.Fatal(err)
	}
	if err = dr.SetAppliedRevision(ctx, ids[1], "replace-1997-old"); err != nil {
		t.Fatal(err)
	}
	before.LastAppliedRevision = "replace-1997-old"
	view, err := c.Services.TemplateService.CreateTemplate(ctx, templates.TemplateInput{Type: "node", Name: "replace-1997", SourceNodeID: ids[0]})
	if err != nil {
		t.Fatal(err)
	}
	input := templates.InstantiateInput{Type: "node", TargetNodeID: ids[1], APIAddress: "127.0.0.1:21998"}
	if _, err = c.Services.TemplateService.InstantiateTemplate(ctx, view.ID, input); !errors.Is(err, derrors.ErrConflict) {
		t.Fatal("old guard changed", err)
	}
	input.ReplaceDocument = true
	if _, err = db.Exec(`CREATE TRIGGER replace_fail AFTER UPDATE ON node_drafts WHEN NEW.node_id='` + ids[1] + `' AND NEW.document<>OLD.document AND NEW.draft_version=OLD.draft_version+1 BEGIN SELECT RAISE(ABORT,'replace_node_template_postwrite_cause'); END`); err != nil {
		t.Fatal(err)
	}
	result, err := c.Services.TemplateService.InstantiateTemplate(ctx, view.ID, input)
	var domain *derrors.DomainError
	var driver *sqlite.Error
	if err == nil || !errors.As(err, &domain) || !errors.As(err, &driver) || !errors.Is(err, driver) || !strings.Contains(driver.Error(), "replace_node_template_postwrite_cause") || !reflect.DeepEqual(result, templates.InstantiateResult{}) {
		t.Fatal("SQL cause/zero result", err)
	}
	t.Logf("real target UPDATE entered AFTER trigger; errors.Is/As retain original SQL cause: %v", err)
	req := httptest.NewRequest("POST", "/api/v1/templates/"+view.ID+"/instantiate", strings.NewReader(`{"type":"node","target_node_id":"`+ids[1]+`","api_address":"127.0.0.1:21998","replace_document":true}`))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 500 || strings.Contains(rec.Body.String(), `"data"`) || strings.Contains(rec.Body.String(), "postwrite_cause") || !strings.Contains(rec.Body.String(), "request_id") {
		t.Fatal(rec.Code, rec.Body)
	}
	after, err := dr.GetOrCreate(ctx, ids[1])
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Fatal("partial target", err)
	}
	history, err := dr.GetRevision(ctx, "replace-1997-old")
	if err != nil || !reflect.DeepEqual(history.Frozen, frozen) {
		t.Fatal("history changed", err)
	}
	if _, err = db.Exec(`DROP TRIGGER replace_fail`); err != nil {
		t.Fatal(err)
	}
	result, err = c.Services.TemplateService.InstantiateTemplate(ctx, view.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	want := source.Document
	want.Core.APIAddress = input.APIAddress
	if !reflect.DeepEqual(result.Draft.Document, want) || result.Draft.Version != before.Version+1 || result.Draft.CreatedAt != before.CreatedAt || result.Draft.LastAppliedRevision != before.LastAppliedRevision {
		t.Fatal("retry/document/envelope")
	}
	// All bindings remain a guard, even a disabled row with no inbound IDs.
	if _, err = c.Services.ClientCreator.CreateClient(ctx, clients.GlobalClient{ID: "replace-guard", Name: "guard", Email: "replace-guard@example.test", VLESSUUID: "639a9658-0c1e-4eac-9f10-15188c1cd2e2", HY2Auth: "replace-guard-auth", XrayUserStatIdentity: "replace-guard-stat"}); err != nil {
		t.Fatal(err)
	}
	if _, err = cr.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: ids[1], ClientID: "replace-guard", InboundIDs: []string{}, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Services.TemplateService.InstantiateTemplate(ctx, view.ID, input); !errors.Is(err, derrors.ErrConflict) {
		t.Fatal("empty disabled binding accepted", err)
	}
	input.TargetNodeID = "replace-missing"
	if _, err = c.Services.TemplateService.InstantiateTemplate(ctx, view.ID, input); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	var count int
	if err = db.QueryRow(`SELECT count(*) FROM node_drafts WHERE node_id='replace-missing'`).Scan(&count); err != nil || count != 0 {
		t.Fatal("missing initialized", err)
	}
}

func TestNodeTemplateReplacementOneCallerTransactionCurrentAndSave(t *testing.T) {
	_, db, c, ids := inboundCopyFixture(t)
	ctx := context.Background()
	router := httpapi.BuildRouter(c.Services)
	patchDraftThroughRouter(t, router, ids[0], draftCompileDocument())
	before := patchDraftThroughRouter(t, router, ids[1], draftCompileDocument())
	view, err := c.Services.TemplateService.CreateTemplate(ctx, templates.TemplateInput{Type: "node", Name: "replace-current", SourceNodeID: ids[0]})
	if err != nil {
		t.Fatal(err)
	}
	txr := core.NewTransactor(db)
	dr := &nodeProofDrafts{Repository: storedrafts.NewRepository(db, txr), target: ids[1]}
	tr := storetemplates.NewRepository(db, txr)
	cr := storeclients.NewRepository(db, txr)
	cause := errors.New("replacement caller failed after real SaveTx")
	calls, reads := 0, 0
	runner := inboundTemplateRunner(func(ctx context.Context, work func(*sql.Tx) error) error {
		calls++
		return txr.WithTx(ctx, func(tx *sql.Tx) error {
			dr.tx = tx
			current, e := tr.GetTx(ctx, tx, view.ID)
			if e != nil {
				return e
			}
			var snapshot templates.NodeSnapshot
			if e = json.Unmarshal(current.Payload, &snapshot); e != nil {
				return e
			}
			snapshot.Version = 9
			snapshot.Document.Core.TargetVersion = "current-in-tx"
			current.Payload, e = json.Marshal(snapshot)
			if e != nil {
				return e
			}
			if _, e = tr.UpdateTx(ctx, tx, current); e != nil {
				return e
			}
			if _, e = tx.Exec(`UPDATE node_drafts SET draft_version=23 WHERE node_id=?`, ids[1]); e != nil {
				return e
			}
			if e = work(tx); e != nil {
				return e
			}
			saved, e := dr.Repository.GetTx(ctx, tx, ids[1])
			if e != nil {
				return e
			}
			if saved.Version != 24 || saved.Document.Core.TargetVersion != "current-in-tx" || saved.Document.Core.APIAddress != "caller-replace" {
				t.Fatal("current tx not consumed")
			}
			return cause
		})
	})
	reader := inboundTemplateReadOnlyBindings{read: func(ctx context.Context, tx *sql.Tx, id string) ([]clients.NodeClientBinding, error) {
		if tx != dr.tx || id != ids[1] {
			t.Fatal("wrong tx/source read")
		}
		reads++
		return cr.ListBindingsByNodeTx(ctx, tx, id)
	}}
	result, err := templates.NewService(runner, dr, tr, reader).InstantiateTemplate(ctx, view.ID, templates.InstantiateInput{Type: "node", TargetNodeID: ids[1], APIAddress: "caller-replace", ReplaceDocument: true})
	if !errors.Is(err, cause) || !reflect.DeepEqual(result, templates.InstantiateResult{}) || calls != 1 || reads != 1 || dr.saves != 1 {
		t.Fatal("one tx/save/cause", err, calls, reads, dr.saves)
	}
	after, err := dr.Repository.GetOrCreate(ctx, ids[1])
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Fatal("caller rollback", err)
	}
	current, err := c.Services.TemplateService.GetTemplate(ctx, view.ID)
	if err != nil || current.Version != 1 {
		t.Fatal("template partial commit", err)
	}
}
