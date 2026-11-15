package recovery

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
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

func TestDraftImportHandlerYAMLAndOriginalJSONMediaTypes(t *testing.T) {
	const yaml = "node_id: ignored-source\ndraft_version: 9007199254741771\ndocument:\n  schema_version: xui-draft/v1\n  inbounds: null\n  outbounds: []\n  raw_patch: {present: false, value: {n: !!int 888888888888888888888888888888888888888888, decimal: 8.900}}\n"
	const originalJSON = `{"document":{"schema_version":"xui-draft/v1","inbounds":[],"outbounds":null,"raw_patch":{"present":true,"value":null}}}`
	for _, media := range []string{"application/yaml", "Application/YAML; charset=utf-8", "", "application/json", "text/yaml", "application/x-yaml", "application/octet-stream", "invalid media type", "application/yaml; broken"} {
		t.Run(media, func(t *testing.T) {
			repo := &importHandlerRepo{}
			h := NewDraftImportHandler(backup.NewDraftImportService(importHandlerTx{}, repo))
			body := originalJSON
			isYAML := media == "application/yaml" || media == "Application/YAML; charset=utf-8"
			if isYAML {
				body = yaml
			}
			r := importHandlerRequest(body).WithContext(common.WithRequestID(context.Background(), "yaml-focused-request"))
			r.Header.Set("Content-Type", media)
			w := httptest.NewRecorder()
			if err := h.Handle(w, r); err != nil || w.Code != 200 || repo.reads != 1 || repo.writes != 1 || repo.ctx != r.Context() || repo.id != r.PathValue("id") || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get(common.RequestIDHeader) != "yaml-focused-request" {
				t.Fatalf("original provider/transport differs: %d %v", w.Code, err)
			}
			if isYAML && (!strings.Contains(w.Body.String(), `888888888888888888888888888888888888888888`) || !strings.Contains(w.Body.String(), `8.900`) || repo.input.Document.RawPatch.Present || repo.input.Document.Inbounds != nil || repo.input.Document.Outbounds == nil) {
				t.Fatal("YAML raw/presence/null changed")
			}
			// The target's original current version wins over source metadata.
			if repo.input.Version != 9007199254741012 || repo.input.NodeID != r.PathValue("id") {
				t.Fatal("source metadata used as target or concurrency token")
			}
		})
	}
	for _, media := range []string{"", "application/json", "text/plain", "application/yaml; broken"} {
		r := importHandlerRequest("{")
		r.Header.Set("Content-Type", media)
		w := httptest.NewRecorder()
		if err := NewDraftImportHandler(nil).Handle(w, r); err == nil || w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"API_BAD_JSON"`) {
			t.Fatal("original ignored media-type / API_BAD_JSON behavior changed")
		}
	}
}

type yamlImportBodyError struct{ cause error }

func (r yamlImportBodyError) Read([]byte) (int, error) { return 0, r.cause }

func TestDraftImportHandlerYAMLBoundsAndCauseBeforeProvider(t *testing.T) {
	for _, kind := range []string{"empty", "comment", "empty-doc", "syntax", "type", "doc-type", "trailing", "size", "io", "path", "query", "bare-query", "duplicate", "cycle"} {
		t.Run(kind, func(t *testing.T) {
			repo := &importHandlerRepo{}
			h := NewDraftImportHandler(backup.NewDraftImportService(importHandlerTx{}, repo))
			r := importHandlerRequest("{}")
			cause := errors.New("private raw I/O cause")
			switch kind {
			case "empty":
				r = importHandlerRequest("")
			case "comment":
				r = importHandlerRequest("# comment\n")
			case "empty-doc":
				r = importHandlerRequest("---\n...\n")
			case "syntax":
				r = importHandlerRequest("node_id: [")
			case "type":
				r = importHandlerRequest("draft_version: wrong")
			case "doc-type":
				r = importHandlerRequest("document: {inbounds: true}")
			case "trailing":
				r = importHandlerRequest("{}\n---\n{}")
			case "size":
				r = importHandlerRequest(strings.Repeat("#", int(common.MaxJSONBody)+1))
			case "io":
				r.Body = io.NopCloser(yamlImportBodyError{cause})
			case "path":
				r.SetPathValue("id", " worker")
			case "query":
				r.URL.RawQuery = "format=yaml"
			case "bare-query":
				r.URL.ForceQuery = true
			case "duplicate":
				r = importHandlerRequest("node_id: first\nnode_id: second")
			case "cycle":
				r = importHandlerRequest("document: {raw_patch: {value: &loop [*loop]}}")
			}
			r.Header.Set("Content-Type", "application/yaml")
			w := httptest.NewRecorder()
			err := h.Handle(w, r)
			if err == nil || w.Code != 400 || repo.reads != 0 || repo.writes != 0 || !strings.Contains(w.Body.String(), `"code":"INVALID_ARGUMENT"`) || strings.Contains(w.Body.String(), cause.Error()) {
				t.Fatalf("before-provider/safe invalid error differs: %d %v", w.Code, err)
			}
			if kind == "type" {
				var typed *json.UnmarshalTypeError
				if !errors.As(err, &typed) {
					t.Fatal("original typed cause lost")
				}
			}
			if kind == "size" {
				var size *http.MaxBytesError
				if !errors.As(err, &size) {
					t.Fatal("original body limit cause lost")
				}
			}
			if kind == "io" && !errors.Is(err, cause) {
				t.Fatal("original reader cause lost")
			}
		})
	}
	const prefix = "document: {schema_version: xui-draft/v1, inbounds: [], outbounds: [], raw_patch: {present: false, value: null}}\n#"
	for _, body := range []string{prefix + strings.Repeat("x", int(common.MaxJSONBody)-len(prefix)), "document: {schema_version: xui-draft/v1, raw_patch: {present: false, value: '" + strings.Repeat("<", 190000) + "'}}"} {
		repo := &importHandlerRepo{}
		r := importHandlerRequest(body)
		r.Header.Set("Content-Type", "application/yaml")
		w := httptest.NewRecorder()
		if err := NewDraftImportHandler(backup.NewDraftImportService(importHandlerTx{}, repo)).Handle(w, r); err != nil || w.Code != 200 || repo.reads != 1 || repo.writes != 1 {
			t.Fatalf("exact body boundary or escaped JSON expansion rejected: %d %v", w.Code, err)
		}
	}
}
