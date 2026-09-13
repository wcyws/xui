package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestReplaceDraftPersistsCompleteReplacementAndReadsItBack(t *testing.T) {
	db, path := openReplaceDB(t)
	ctx := context.Background()
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	nodeID := "node-replace-real-chain"
	created, err := repository.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	service := controllerdrafts.NewReplaceService(repository)
	firstDocument := replaceDocument("first", 12001, `{"first":true}`)
	first, err := service.ReplaceDraft(ctx, controllerdrafts.Draft{
		NodeID:    nodeID,
		Version:   11,
		Document:  firstDocument,
		CreatedAt: time.Unix(1, 0),
		UpdatedAt: time.Unix(2, 0),
	})
	if err != nil {
		t.Fatalf("first ReplaceDraft() error = %v", err)
	}
	if first.NodeID != nodeID || first.Version != 11 {
		t.Fatalf("first persisted identity/version = (%q, %d), want (%q, 11)", first.NodeID, first.Version, nodeID)
	}
	if !reflect.DeepEqual(first.Document, firstDocument) {
		t.Fatalf("first persisted Document = %#v, want %#v", first.Document, firstDocument)
	}
	if !first.CreatedAt.Equal(created.CreatedAt) || first.UpdatedAt.IsZero() || first.UpdatedAt.Location() != time.UTC {
		t.Fatalf("first persisted timestamps = (%s, %s), want database CreatedAt and UTC UpdatedAt", first.CreatedAt, first.UpdatedAt)
	}

	secondDocument := replaceDocument("second", 12002, `{"second":90071992547409931234567890}`)
	second, err := service.ReplaceDraft(ctx, controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  27,
		Document: secondDocument,
	})
	if err != nil {
		t.Fatalf("second ReplaceDraft() error = %v", err)
	}
	if second.Version != 27 || !reflect.DeepEqual(second.Document, secondDocument) {
		t.Fatalf("second persisted Draft = %#v, want version %d and document %#v", second, 27, secondDocument)
	}
	if !second.CreatedAt.Equal(first.CreatedAt) || second.UpdatedAt.Before(first.UpdatedAt) {
		t.Fatalf("second persisted timestamps = (%s, %s), want created time retained and updated time advanced", second.CreatedAt, second.UpdatedAt)
	}
	if second.Document.Inbounds[0].ID == first.Document.Inbounds[0].ID || second.Document.Outbounds[0].ID == first.Document.Outbounds[0].ID {
		t.Fatalf("second replacement retained old typed members: %#v", second.Document)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened := openReopenedReplaceDB(t, path)
	defer reopened.Close()
	read, err := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened)).GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("reopen GetOrCreate() error = %v", err)
	}
	if !reflect.DeepEqual(read, second) {
		t.Fatalf("reopened Draft = %#v, want second persisted Draft %#v", read, second)
	}
}

type recordingDraftWriter struct {
	calls    int
	returned controllerdrafts.Draft
	err      error
}

func (w *recordingDraftWriter) Save(context.Context, controllerdrafts.Draft) (controllerdrafts.Draft, error) {
	w.calls++
	return w.returned, w.err
}

func replaceDocument(prefix string, port int, rawPatch string) controllerdrafts.Document {
	return controllerdrafts.Document{
		SchemaVersion: controllerdrafts.DocumentSchemaVersion,
		Inbounds: []controllerdrafts.InboundConfig{{
			ID:             prefix + "-inbound",
			Tag:            prefix + "-inbound-tag",
			Protocol:       ir.ProtocolVLESS,
			Listen:         "127.0.0.1",
			Port:           port,
			ProtocolConfig: json.RawMessage(`{"decryption":"none"}`),
			UIOnlyFields:   map[string]string{"label": prefix},
			Transport:      transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
			Security:       security.SecurityConfig{Kind: security.KindNone},
		}},
		Outbounds: []controllerdrafts.OutboundConfig{{
			OutboundConfig: ir.OutboundConfig{
				ID:       prefix + "-outbound",
				Tag:      prefix + "-outbound-tag",
				Protocol: ir.ProtocolFreedom,
			},
			Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"},
		}},
		Core: controllerdrafts.CoreMetadata{
			CoreType:      "xray",
			TargetVersion: "26.7.28",
			APIAddress:    fmt.Sprintf("127.0.0.1:%d", port),
		},
		RawPatch: controllerdrafts.RawPatch{Present: true, Value: json.RawMessage(rawPatch)},
	}
}

func openReplaceDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, path
}

func openReopenedReplaceDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("reopen RunControllerMigrations() error = %v", err)
	}
	return db
}

func TestReplaceDraftRejectsSchemaBeforeWriting(t *testing.T) {
	writer := &recordingDraftWriter{}
	service := controllerdrafts.NewReplaceService(writer)
	input := controllerdrafts.Draft{
		NodeID: "node-replace-schema",
		Document: func() controllerdrafts.Document {
			document := replaceDocument("schema", 12003, `{"secret":"not-to-be-logged"}`)
			document.SchemaVersion = "unsupported"
			return document
		}(),
	}

	got, err := service.ReplaceDraft(context.Background(), input)
	if !reflect.DeepEqual(got, controllerdrafts.Draft{}) || err == nil {
		t.Fatalf("invalid schema result = %#v, %v; want zero Draft and error", got, err)
	}
	if writer.calls != 0 {
		t.Fatalf("invalid schema Save calls = %d, want 0", writer.calls)
	}
	assertReplaceError(t, err, derrors.CodeInvalid, "schema")
	if strings.Contains(err.Error(), "not-to-be-logged") {
		t.Fatalf("schema error echoes document content: %v", err)
	}
}

func TestReplaceDraftPreservesWriterErrorAndZeroResult(t *testing.T) {
	cause := errors.New("draft writer failed")
	writer := &recordingDraftWriter{err: cause}
	service := controllerdrafts.NewReplaceService(writer)

	got, err := service.ReplaceDraft(context.Background(), controllerdrafts.Draft{
		NodeID:   "node-replace-writer-error",
		Version:  4,
		Document: replaceDocument("writer-error", 12004, `{"ok":true}`),
	})
	if !reflect.DeepEqual(got, controllerdrafts.Draft{}) || !errors.Is(err, cause) {
		t.Fatalf("writer error result = %#v, %v; want zero Draft and preserved cause", got, err)
	}
	if writer.calls != 1 {
		t.Fatalf("writer Save calls = %d, want 1", writer.calls)
	}
}

func TestReplaceDraftEncodingFailurePreservesExistingRow(t *testing.T) {
	db, _ := openReplaceDB(t)
	ctx := context.Background()
	nodeID := "node-replace-encoding-failure"
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	_, err := repository.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}
	valid := replaceDocument("encoding-original", 12005, `{"original":true}`)
	saved, err := controllerdrafts.NewReplaceService(repository).ReplaceDraft(ctx, controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  5,
		Document: valid,
	})
	if err != nil {
		t.Fatalf("initial ReplaceDraft() error = %v", err)
	}
	invalid := valid
	invalid.RawPatch.Value = json.RawMessage(`{"broken":"not-to-be-logged"`)
	got, err := controllerdrafts.NewReplaceService(repository).ReplaceDraft(ctx, controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  6,
		Document: invalid,
	})
	if !reflect.DeepEqual(got, controllerdrafts.Draft{}) || err == nil {
		t.Fatalf("encoding failure result = %#v, %v; want zero Draft and error", got, err)
	}
	if strings.Contains(err.Error(), "not-to-be-logged") {
		t.Fatalf("encoding error echoes document content: %v", err)
	}
	read, err := repository.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("read original Draft: %v", err)
	}
	if !reflect.DeepEqual(read, saved) {
		t.Fatalf("row after encoding failure = %#v, want original saved Draft %#v", read, saved)
	}
}

func TestReplaceDraftMissingRowDoesNotInsert(t *testing.T) {
	db, _ := openReplaceDB(t)
	ctx := context.Background()
	nodeID := "node-replace-missing"
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	got, err := controllerdrafts.NewReplaceService(repository).ReplaceDraft(ctx, controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  9,
		Document: replaceDocument("missing", 12006, `{"missing":true}`),
	})
	if !reflect.DeepEqual(got, controllerdrafts.Draft{}) || err == nil {
		t.Fatalf("missing row result = %#v, %v; want zero Draft and error", got, err)
	}
	if !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing row error = %v, want not-found and sql.ErrNoRows causes", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&count); err != nil {
		t.Fatalf("count missing draft rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("missing draft row count = %d, want 0", count)
	}
}

func assertReplaceError(t *testing.T, err error, wantCode derrors.Code, wantPhase string) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != "drafts.ReplaceService.ReplaceDraft" {
		t.Fatalf("domain op = %q, want drafts.ReplaceService.ReplaceDraft", domainErr.Op)
	}
	contextValues := make(map[string]string, len(domainErr.Context))
	for _, pair := range domainErr.Context {
		contextValues[pair.Key] = pair.Value
	}
	if contextValues["phase"] != wantPhase {
		t.Fatalf("domain phase = %q, want %q", contextValues["phase"], wantPhase)
	}
}
