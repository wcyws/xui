package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestSavePersistsTypedDocumentAndReadsPersistedValuesAfterReopen(t *testing.T) {
	db, path := openDraftDB(t)
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()

	created, err := repository.GetOrCreate(ctx, "node-save-typed")
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}
	wantDocument := seededDocument()
	forgedCreatedAt := time.Date(2001, 2, 3, 4, 5, 6, 7, time.FixedZone("forged", 8*60*60))
	forgedUpdatedAt := time.Date(2002, 3, 4, 5, 6, 7, 8, time.FixedZone("forged", -8*60*60))
	input := drafts.Draft{
		NodeID:    created.NodeID,
		Version:   73,
		Document:  wantDocument,
		CreatedAt: forgedCreatedAt,
		UpdatedAt: forgedUpdatedAt,
	}
	before := time.Now().UTC()
	saved, err := repository.Save(ctx, input)
	after := time.Now().UTC()
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.NodeID != input.NodeID || saved.Version != input.Version {
		t.Fatalf("saved identity/version = (%q, %d), want (%q, %d)", saved.NodeID, saved.Version, input.NodeID, input.Version)
	}
	if !reflect.DeepEqual(saved.Document, wantDocument) {
		t.Fatalf("saved Document = %#v, want %#v", saved.Document, wantDocument)
	}
	if !saved.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("saved CreatedAt = %s, want database CreatedAt %s", saved.CreatedAt, created.CreatedAt)
	}
	if saved.CreatedAt.Equal(forgedCreatedAt) || saved.UpdatedAt.Equal(forgedUpdatedAt) {
		t.Fatalf("Save() trusted caller timestamps: saved = (%s, %s)", saved.CreatedAt, saved.UpdatedAt)
	}
	if saved.UpdatedAt.Before(before) || saved.UpdatedAt.After(after) || saved.UpdatedAt.Location() != time.UTC {
		t.Fatalf("saved UpdatedAt = %s, want UTC time in [%s, %s]", saved.UpdatedAt, before, after)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened := openReopenedDraftDB(t, path)
	defer reopened.Close()
	read, err := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened)).GetOrCreate(ctx, input.NodeID)
	if err != nil {
		t.Fatalf("reopen GetOrCreate() error = %v", err)
	}
	if !reflect.DeepEqual(read, saved) {
		t.Fatalf("reopened Draft = %#v, want saved %#v", read, saved)
	}
	if string(read.Document.RawPatch.Value) != `{"large":90071992547409931234567890}` {
		t.Fatalf("reopened RawPatch.Value = %s, want exact large number text", read.Document.RawPatch.Value)
	}
}

func TestSavePreservesRawPatchStatesAndLargeNumberAcrossReopen(t *testing.T) {
	db, path := openDraftDB(t)
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()
	cases := []struct {
		name    string
		nodeID  string
		version int64
		patch   drafts.RawPatch
		present bool
		value   string
	}{
		{
			name:   "absent",
			nodeID: "node-save-patch-absent",
			patch:  drafts.RawPatch{Present: false, Value: nil},
			value:  "null",
		},
		{
			name:    "present_null",
			nodeID:  "node-save-patch-null",
			version: 41,
			patch:   drafts.RawPatch{Present: true, Value: nil},
			present: true,
			value:   "null",
		},
		{
			name:    "present_object_large_number",
			nodeID:  "node-save-patch-object",
			version: 42,
			patch: drafts.RawPatch{
				Present: true,
				Value:   json.RawMessage(`{"large":90071992547409931234567890}`),
			},
			present: true,
			value:   `{"large":90071992547409931234567890}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			created, err := repository.GetOrCreate(ctx, tc.nodeID)
			if err != nil {
				t.Fatalf("GetOrCreate() error = %v", err)
			}
			document := drafts.EmptyDocument()
			document.RawPatch = tc.patch
			saved, err := repository.Save(ctx, drafts.Draft{
				NodeID:   tc.nodeID,
				Version:  tc.version,
				Document: document,
			})
			if err != nil {
				t.Fatalf("Save() error = %v", err)
			}
			if saved.Version != tc.version || !saved.CreatedAt.Equal(created.CreatedAt) {
				t.Fatalf("saved metadata = version %d, created %s", saved.Version, saved.CreatedAt)
			}
			assertRawPatch(t, saved.Document.RawPatch, tc.present, tc.value)
		})
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened := openReopenedDraftDB(t, path)
	defer reopened.Close()
	readRepository := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened))
	for _, tc := range cases {
		read, err := readRepository.GetOrCreate(ctx, tc.nodeID)
		if err != nil {
			t.Fatalf("reopen GetOrCreate(%q) error = %v", tc.nodeID, err)
		}
		assertRawPatch(t, read.Document.RawPatch, tc.present, tc.value)
	}
}

func TestSaveNotFoundDoesNotInsertAndPreservesCause(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))

	got, err := repository.Save(context.Background(), drafts.Draft{
		NodeID:   "node-save-missing",
		Version:  9,
		Document: seededDocument(),
	})
	if !reflect.DeepEqual(got, drafts.Draft{}) {
		t.Fatalf("Save() Draft = %#v, want zero Draft", got)
	}
	assertSaveError(t, err, derrors.CodeNotFound, "update")
	if !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Save() error = %v, want not-found code and sql.ErrNoRows cause", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, "node-save-missing").Scan(&count); err != nil {
		t.Fatalf("count missing draft rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("missing draft row count = %d, want 0", count)
	}
}

func TestSaveRejectsInvalidDocumentBeforeWritingAndPreservesRow(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	ctx := context.Background()
	seedRepository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	created, err := seedRepository.GetOrCreate(ctx, "node-save-invalid-document")
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}

	cases := []struct {
		name     string
		document drafts.Document
	}{
		{
			name: "unsupported_schema",
			document: func() drafts.Document {
				document := created.Document
				document.SchemaVersion = "unsupported"
				return document
			}(),
		},
		{
			name: "invalid_raw_json",
			document: func() drafts.Document {
				document := created.Document
				document.RawPatch = drafts.RawPatch{
					Present: true,
					Value:   json.RawMessage(`{"credential":"not-to-be-logged"`),
				}
				return document
			}(),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &countingRunner{runner: storecore.NewTransactor(db)}
			repository := storedrafts.NewRepository(db, runner)
			got, err := repository.Save(ctx, drafts.Draft{
				NodeID:    created.NodeID,
				Version:   99,
				Document:  tc.document,
				CreatedAt: time.Unix(1, 0),
				UpdatedAt: time.Unix(2, 0),
			})
			if !reflect.DeepEqual(got, drafts.Draft{}) {
				t.Fatalf("Save() Draft = %#v, want zero Draft", got)
			}
			assertSaveError(t, err, storedrafts.CodeDraftRepoSaveFailed, "document")
			if runner.calls != 0 {
				t.Fatalf("invalid document WithTx calls = %d, want 0", runner.calls)
			}
			if strings.Contains(err.Error(), "not-to-be-logged") {
				t.Fatalf("Save() error echoes document content: %v", err)
			}
			read, err := seedRepository.GetOrCreate(ctx, created.NodeID)
			if err != nil {
				t.Fatalf("read original Draft: %v", err)
			}
			if !reflect.DeepEqual(read, created) {
				t.Fatalf("row after invalid Save = %#v, want original %#v", read, created)
			}
		})
	}
}

func TestSaveUsesOneTransaction(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	ctx := context.Background()
	seedRepository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	if _, err := seedRepository.GetOrCreate(ctx, "node-save-one-tx"); err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	repository := storedrafts.NewRepository(db, runner)
	if _, err := repository.Save(ctx, drafts.Draft{
		NodeID:   "node-save-one-tx",
		Version:  2,
		Document: drafts.EmptyDocument(),
	}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("Save() WithTx calls = %d, want 1", runner.calls)
	}
}

func assertRawPatch(t *testing.T, got drafts.RawPatch, wantPresent bool, wantValue string) {
	t.Helper()
	if got.Present != wantPresent || string(got.Value) != wantValue {
		t.Fatalf("RawPatch = present:%v value:%s, want present:%v value:%s", got.Present, got.Value, wantPresent, wantValue)
	}
}

func assertSaveError(t *testing.T, err error, wantCode derrors.Code, wantPhase string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != "storedrafts.Repository.Save" {
		t.Fatalf("domain op = %q, want storedrafts.Repository.Save", domainErr.Op)
	}
	contextValues := make(map[string]string, len(domainErr.Context))
	for _, pair := range domainErr.Context {
		contextValues[pair.Key] = pair.Value
	}
	if contextValues["event"] != storedrafts.EventDraftRepoSave {
		t.Fatalf("domain event = %q, want %q", contextValues["event"], storedrafts.EventDraftRepoSave)
	}
	if contextValues["phase"] != wantPhase {
		t.Fatalf("domain phase = %q, want %q", contextValues["phase"], wantPhase)
	}
}
