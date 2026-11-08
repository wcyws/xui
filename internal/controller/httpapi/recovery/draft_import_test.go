package recovery

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	de "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type importHandlerTx struct{}

func (importHandlerTx) WithTx(_ context.Context, f func(*sql.Tx) error) error { return f(nil) }

type importHandlerRepo struct {
	reads, writes int
	ctx           context.Context
	id            string
	input         drafts.Draft
	cause         error
}

func (r *importHandlerRepo) GetTx(c context.Context, _ *sql.Tx, id string) (drafts.Draft, error) {
	r.reads++
	r.ctx = c
	r.id = id
	return drafts.Draft{NodeID: id, Version: 9007199254741011}, r.cause
}
func (r *importHandlerRepo) SaveTx(_ context.Context, _ *sql.Tx, d drafts.Draft) (drafts.Draft, error) {
	r.writes++
	r.input = d
	return d, r.cause
}
func importHandlerRequest(body string) *http.Request {
	r := httptest.NewRequest("POST", "/api/v1/nodes/worker/draft/import", strings.NewReader(body))
	r.SetPathValue("id", "worker /? exact")
	return r
}

func TestDraftImportHandlerRawTypedResponseAndErrors(t *testing.T) {
	repo := &importHandlerRepo{}
	h := NewDraftImportHandler(backup.NewDraftImportService(importHandlerTx{}, repo))
	body := `{"node_id":"source-ignored","draft_version":19,"document":{"schema_version":"xui-draft/v1","inbounds":null,"outbounds":[],"core":{},"raw_patch":{"present":true,"value":{"n":9007199254741029}}}}`
	r := importHandlerRequest(body).WithContext(common.WithRequestID(context.Background(), "worker-import-request"))
	w := httptest.NewRecorder()
	if e := h.Handle(w, r); e != nil {
		t.Fatal(e)
	}
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get(common.RequestIDHeader) != "worker-import-request" || repo.ctx != r.Context() || repo.id != r.PathValue("id") || repo.reads != 1 || repo.writes != 1 {
		t.Fatal("adapter response/path/context")
	}
	if !strings.Contains(w.Body.String(), `"draft_version":9007199254741012`) || !strings.Contains(w.Body.String(), `"n":9007199254741029`) {
		t.Fatal("number loss")
	}
	var env struct {
		OK   bool         `json:"ok"`
		Data drafts.Draft `json:"data"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &env); e != nil || !env.OK || env.Data.Document.Inbounds != nil {
		t.Fatal("null loss")
	}
	cause := errors.New("private dependency detail")
	repo.cause = de.New(de.CodeNotFound, "Draft not found").WithWrap(cause)
	w = httptest.NewRecorder()
	if e := h.Handle(w, importHandlerRequest(body)); !errors.Is(e, cause) || w.Code != 404 || strings.Contains(w.Body.String(), cause.Error()) {
		t.Fatal("cause or safe response")
	}
	badWriter := &draftExportWriter{header: make(http.Header), cause: cause}
	repo.cause = nil
	if e := h.Handle(badWriter, importHandlerRequest(body)); !errors.Is(e, cause) {
		t.Fatal("writer cause lost")
	}
	w = httptest.NewRecorder()
	if e := NewDraftImportHandler(nil).Handle(w, importHandlerRequest(body)); e == nil || w.Code != 503 {
		t.Fatal("missing service")
	}
}
func TestDraftImportHandlerRejectsBeforeProvider(t *testing.T) {
	for _, kind := range []string{"empty", "type", "broken", "tail", "size", "path", "space", "query", "bare-query"} {
		t.Run(kind, func(t *testing.T) {
			repo := &importHandlerRepo{}
			h := NewDraftImportHandler(backup.NewDraftImportService(importHandlerTx{}, repo))
			r := importHandlerRequest("{}")
			switch kind {
			case "empty":
				r = importHandlerRequest("")
			case "type":
				r = importHandlerRequest(`{"draft_version":"bad"}`)
			case "broken":
				r = importHandlerRequest("{")
			case "tail":
				r = importHandlerRequest("{} {}")
			case "size":
				r = importHandlerRequest(`{"p":"` + strings.Repeat("x", int(common.MaxJSONBody)) + `"}`)
			case "path":
				r.SetPathValue("id", "")
			case "space":
				r.SetPathValue("id", " worker")
			case "query":
				r.URL.RawQuery = "x=y"
			case "bare-query":
				r.URL.ForceQuery = true
			}
			w := httptest.NewRecorder()
			e := h.Handle(w, r)
			if e == nil || w.Code != 400 || repo.reads != 0 || repo.writes != 0 {
				t.Fatalf("%d calls=%d/%d", w.Code, repo.reads, repo.writes)
			}
			if kind == "type" {
				var c *json.UnmarshalTypeError
				if !errors.As(e, &c) {
					t.Fatal("decode cause lost")
				}
			}
		})
	}
}
