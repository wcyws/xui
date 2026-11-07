package recovery

import (
	"bytes"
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

type draftExportTx struct{}

func (draftExportTx) WithTx(_ context.Context, f func(*sql.Tx) error) error { return f(nil) }

type draftExportRead struct {
	calls int
	err   error
	got   context.Context
	id    string
}

func (s *draftExportRead) GetTx(c context.Context, _ *sql.Tx, id string) (drafts.Draft, error) {
	s.calls++
	s.got = c
	s.id = id
	return drafts.Draft{NodeID: id, Version: 9007199254740993, Document: drafts.EmptyDocument()}, s.err
}

type draftExportWriter struct {
	header http.Header
	cause  error
	writes int
}

func (s *draftExportWriter) Header() http.Header       { return s.header }
func (s *draftExportWriter) WriteHeader(int)           {}
func (s *draftExportWriter) Write([]byte) (int, error) { s.writes++; return 0, s.cause }
func draftExportRequest(body io.Reader) *http.Request {
	r := httptest.NewRequest("GET", "/api/v1/nodes/node/draft/export", body)
	r.SetPathValue("id", "node /?中文")
	return r
}

func TestDraftExportHandlerBytesHeadersAndWriterCause(t *testing.T) {
	reader := &draftExportRead{}
	h := NewDraftExportHandler(backup.NewDraftExportService(draftExportTx{}, reader))
	r := draftExportRequest(nil).WithContext(common.WithRequestID(context.Background(), "original-request"))
	w := httptest.NewRecorder()
	if err := h.Handle(w, r); err != nil {
		t.Fatal(err)
	}
	want, _ := json.Marshal(drafts.Draft{NodeID: r.PathValue("id"), Version: 9007199254740993, Document: drafts.EmptyDocument()})
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) || reader.calls != 1 || reader.got != r.Context() || reader.id != r.PathValue("id") {
		t.Fatalf("response=%d %s calls=%d", w.Code, w.Body, reader.calls)
	}
	for k, v := range map[string]string{"Content-Type": "application/json; charset=utf-8", "Content-Disposition": "attachment; filename=xui-node-draft.json", "Cache-Control": "no-store", "X-Request-Id": "original-request"} {
		if w.Header().Get(k) != v {
			t.Fatalf("%s=%q", k, w.Header().Get(k))
		}
	}
	if w.Result().ContentLength != int64(len(want)) {
		t.Fatal("length")
	}
	cause := errors.New("writer disconnected")
	bad := &draftExportWriter{header: make(http.Header), cause: cause}
	if err := h.Handle(bad, r); !errors.Is(err, cause) || bad.writes != 1 {
		t.Fatalf("write=%d %v", bad.writes, err)
	}
}

func TestDraftExportHandlerRejectsInputsBeforeReading(t *testing.T) {
	for _, kind := range []string{"id-empty", "id-space", "query", "bare-query", "body"} {
		t.Run(kind, func(t *testing.T) {
			reader := &draftExportRead{}
			h := NewDraftExportHandler(backup.NewDraftExportService(draftExportTx{}, reader))
			r := draftExportRequest(nil)
			switch kind {
			case "id-empty":
				r.SetPathValue("id", "")
			case "id-space":
				r.SetPathValue("id", " node")
			case "query":
				r.URL.RawQuery = "format=unknown"
			case "bare-query":
				r.URL.ForceQuery = true
			case "body":
				r.Body = io.NopCloser(strings.NewReader("{}"))
			}
			w := httptest.NewRecorder()
			err := h.Handle(w, r)
			if err == nil || w.Code != 400 || reader.calls != 0 || w.Header().Get("Content-Disposition") != "" || w.Header().Get("X-Request-Id") == "" {
				t.Fatalf("%d %v calls=%d", w.Code, err, reader.calls)
			}
		})
	}
}
func TestDraftExportHandlerOriginalErrorsRemainSafe(t *testing.T) {
	cause := errors.New("secret document SQL content")
	for _, row := range []struct {
		code   de.Code
		status int
	}{{de.CodeNotFound, 404}, {"drafts.repo_get_failed", 500}, {de.CodeUnavailable, 503}} {
		reader := &draftExportRead{err: de.New(row.code, "safe message").WithWrap(cause)}
		h := NewDraftExportHandler(backup.NewDraftExportService(draftExportTx{}, reader))
		w := httptest.NewRecorder()
		err := h.Handle(w, draftExportRequest(nil))
		if !errors.Is(err, cause) || w.Code != row.status || strings.Contains(w.Body.String(), cause.Error()) || w.Header().Get("Content-Disposition") != "" || w.Header().Get("X-Request-Id") == "" {
			t.Fatalf("%d %s %v", w.Code, w.Body, err)
		}
		if strings.Contains(w.Body.String(), "\"document\"") {
			t.Fatal("error has document")
		}
	}
	w := httptest.NewRecorder()
	err := NewDraftExportHandler(nil).Handle(w, draftExportRequest(nil))
	if err == nil || w.Code != 503 {
		t.Fatal("unavailable")
	}
}

func TestDraftExportHandlerFormatsAndGuards(t *testing.T) {
	for _, format := range []string{"json", "yaml"} {
		reader := &draftExportRead{}
		service := backup.NewDraftExportService(draftExportTx{}, reader)
		h := NewDraftExportHandler(service)
		r := draftExportRequest(nil)
		r.URL.RawQuery = "format=" + format
		w := httptest.NewRecorder()
		if e := h.Handle(w, r); e != nil {
			t.Fatal(e)
		}
		var want []byte
		var e error
		mime := "application/json; charset=utf-8"
		if format == "yaml" {
			want, e = service.ExportNodeDraftYAML(r.Context(), r.PathValue("id"))
			mime = "application/yaml"
		} else {
			want, e = service.ExportNodeDraft(r.Context(), r.PathValue("id"))
		}
		if e != nil || w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) || reader.calls != 2 || w.Result().ContentLength != int64(len(want)) {
			t.Fatalf("%s: %d %v", format, w.Code, e)
		}
		if w.Header().Get("Content-Type") != mime || w.Header().Get("Content-Disposition") != "attachment; filename=xui-node-draft."+format {
			t.Fatal(w.Header())
		}
	}
	for _, query := range []string{"format=", "format", "format=YAML", "format=%20yaml", "format=yaml&format=json", "source=saved", "format=yaml&other=x", "format=%zz", "format=yaml;x=x", "&"} {
		reader := &draftExportRead{}
		r := draftExportRequest(nil)
		r.URL.RawQuery = query
		w := httptest.NewRecorder()
		e := NewDraftExportHandler(backup.NewDraftExportService(draftExportTx{}, reader)).Handle(w, r)
		if e == nil || w.Code != 400 || reader.calls != 0 || w.Header().Get("Content-Disposition") != "" {
			t.Fatalf("query %q: %d calls %d", query, w.Code, reader.calls)
		}
	}
	for _, format := range []string{"json", "yaml"} {
		cause := errors.New("original private cause")
		for _, row := range []struct {
			code   de.Code
			status int
		}{{de.CodeNotFound, 404}, {"drafts.repo_get_failed", 500}, {de.CodeUnavailable, 503}} {
			reader := &draftExportRead{err: de.New(row.code, "safe").WithWrap(cause)}
			r := draftExportRequest(nil)
			r.URL.RawQuery = "format=" + format
			w := httptest.NewRecorder()
			e := NewDraftExportHandler(backup.NewDraftExportService(draftExportTx{}, reader)).Handle(w, r)
			if !errors.Is(e, cause) || w.Code != row.status || strings.Contains(w.Body.String(), cause.Error()) || w.Header().Get("Content-Disposition") != "" {
				t.Fatal(w.Code, e)
			}
		}
		reader := &draftExportRead{}
		r := draftExportRequest(strings.NewReader("{}"))
		r.URL.RawQuery = "format=" + format
		w := httptest.NewRecorder()
		e := NewDraftExportHandler(backup.NewDraftExportService(draftExportTx{}, reader)).Handle(w, r)
		if e == nil || w.Code != 400 || reader.calls != 0 {
			t.Fatal("body read provider")
		}
	}
}
