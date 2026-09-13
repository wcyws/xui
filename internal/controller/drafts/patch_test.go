package drafts_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

func TestPatchDraftPersistsSelectedGroupsAndReopens(t *testing.T) {
	db, path := openReplaceDB(t)
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	service := controllerdrafts.NewPatchService(repository)
	ctx := context.Background()
	nodeID := "node-patch-real-chain"

	initial := replaceDocument("initial", 13001, `{"large":90071992547409931234567890}`)
	inbounds := initial.Inbounds
	outbounds := initial.Outbounds
	core := initial.Core
	rawPatch := initial.RawPatch
	saved, err := service.PatchDraft(ctx, nodeID, controllerdrafts.Patch{
		Inbounds:  &inbounds,
		Outbounds: &outbounds,
		Core:      &core,
		RawPatch:  &rawPatch,
	})
	if err != nil {
		t.Fatalf("initial PatchDraft() error = %v", err)
	}
	if saved.Version != 2 || !reflect.DeepEqual(saved.Document, initial) {
		t.Fatalf("initial persisted Draft = %#v, want version 2 and %#v", saved, initial)
	}
	if saved.CreatedAt.IsZero() || saved.UpdatedAt.IsZero() || saved.CreatedAt.Location() != time.UTC || saved.UpdatedAt.Location() != time.UTC {
		t.Fatalf("initial timestamps = (%s, %s), want non-zero UTC database values", saved.CreatedAt, saved.UpdatedAt)
	}

	replacementOutbounds := []controllerdrafts.OutboundConfig{{
		OutboundConfig: ir.OutboundConfig{
			ID:       "replacement-outbound",
			Tag:      "replacement-outbound-tag",
			Protocol: ir.ProtocolFreedom,
		},
		Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv6"},
	}}
	previous := saved
	saved, err = service.PatchDraft(ctx, nodeID, controllerdrafts.Patch{Outbounds: &replacementOutbounds})
	if err != nil {
		t.Fatalf("outbound replacement PatchDraft() error = %v", err)
	}
	wantDocument := previous.Document
	wantDocument.Outbounds = replacementOutbounds
	assertPatchProgress(t, saved, previous, 3, wantDocument)
	if saved.Document.Inbounds[0].ID != initial.Inbounds[0].ID || saved.Document.Core != initial.Core {
		t.Fatalf("unselected groups after outbound replacement = %#v, want initial inbound/core", saved.Document)
	}
	assertPatchRawPatch(t, saved.Document.RawPatch, true, `{"large":90071992547409931234567890}`)

	emptyOutbounds := []controllerdrafts.OutboundConfig{}
	previous = saved
	saved, err = service.PatchDraft(ctx, nodeID, controllerdrafts.Patch{Outbounds: &emptyOutbounds})
	if err != nil {
		t.Fatalf("outbound clear PatchDraft() error = %v", err)
	}
	wantDocument = previous.Document
	wantDocument.Outbounds = emptyOutbounds
	assertPatchProgress(t, saved, previous, 4, wantDocument)

	presentNull := controllerdrafts.RawPatch{Present: true}
	previous = saved
	saved, err = service.PatchDraft(ctx, nodeID, controllerdrafts.Patch{RawPatch: &presentNull})
	if err != nil {
		t.Fatalf("present-null RawPatch() error = %v", err)
	}
	wantDocument = previous.Document
	wantDocument.RawPatch = controllerdrafts.RawPatch{Present: true, Value: json.RawMessage("null")}
	assertPatchProgress(t, saved, previous, 5, wantDocument)
	assertPatchRawPatch(t, saved.Document.RawPatch, true, "null")

	presentAbsent := controllerdrafts.RawPatch{}
	previous = saved
	saved, err = service.PatchDraft(ctx, nodeID, controllerdrafts.Patch{RawPatch: &presentAbsent})
	if err != nil {
		t.Fatalf("absent RawPatch() error = %v", err)
	}
	wantDocument = previous.Document
	wantDocument.RawPatch = controllerdrafts.RawPatch{Value: json.RawMessage("null")}
	assertPatchProgress(t, saved, previous, 6, wantDocument)
	assertPatchRawPatch(t, saved.Document.RawPatch, false, "null")

	zeroCore := controllerdrafts.CoreMetadata{}
	previous = saved
	saved, err = service.PatchDraft(ctx, nodeID, controllerdrafts.Patch{Core: &zeroCore})
	if err != nil {
		t.Fatalf("zero Core() error = %v", err)
	}
	wantDocument = previous.Document
	wantDocument.Core = zeroCore
	assertPatchProgress(t, saved, previous, 7, wantDocument)

	previous = saved
	saved, err = service.PatchDraft(ctx, nodeID, controllerdrafts.Patch{})
	if err != nil {
		t.Fatalf("empty PatchDraft() error = %v", err)
	}
	assertPatchProgress(t, saved, previous, 8, previous.Document)

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened := openReopenedReplaceDB(t, path)
	defer reopened.Close()
	read, err := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened)).GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("reopen GetOrCreate() error = %v", err)
	}
	if !reflect.DeepEqual(read, saved) {
		t.Fatalf("reopened Draft = %#v, want final saved Draft %#v", read, saved)
	}
	if read.Version != 8 || len(read.Document.Inbounds) != 1 || len(read.Document.Outbounds) != 0 || read.Document.Core != (controllerdrafts.CoreMetadata{}) {
		t.Fatalf("reopened final state = %#v, want version 8, retained inbound, cleared outbound, zero Core", read)
	}
	assertPatchRawPatch(t, read.Document.RawPatch, false, "null")
}

func TestPatchDraftEncodingFailurePreservesExistingRow(t *testing.T) {
	db, _ := openReplaceDB(t)
	defer db.Close()
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	service := controllerdrafts.NewPatchService(repository)
	ctx := context.Background()
	nodeID := "node-patch-encoding-failure"

	document := replaceDocument("original", 13002, `{"original":true}`)
	inbounds := document.Inbounds
	outbounds := document.Outbounds
	core := document.Core
	rawPatch := document.RawPatch
	saved, err := service.PatchDraft(ctx, nodeID, controllerdrafts.Patch{
		Inbounds:  &inbounds,
		Outbounds: &outbounds,
		Core:      &core,
		RawPatch:  &rawPatch,
	})
	if err != nil {
		t.Fatalf("initial PatchDraft() error = %v", err)
	}

	invalidRawPatch := controllerdrafts.RawPatch{
		Present: true,
		Value:   json.RawMessage(`{"secret":"not-to-be-logged"`),
	}
	got, err := service.PatchDraft(ctx, nodeID, controllerdrafts.Patch{RawPatch: &invalidRawPatch})
	if !reflect.DeepEqual(got, controllerdrafts.Draft{}) || err == nil {
		t.Fatalf("encoding failure result = %#v, %v; want zero Draft and error", got, err)
	}
	if strings.Contains(err.Error(), "not-to-be-logged") {
		t.Fatalf("encoding error echoes document content: %v", err)
	}
	assertPatchError(t, err, storedrafts.CodeDraftRepoSaveFailed, "document")

	read, err := repository.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("read original Draft: %v", err)
	}
	if !reflect.DeepEqual(read, saved) {
		t.Fatalf("row after encoding failure = %#v, want original saved Draft %#v", read, saved)
	}
}

func TestPatchDraftPreservesProviderErrorsAndReturnsZeroDraft(t *testing.T) {
	getCause := errors.New("get provider cause")
	getProviderErr := derrors.New("draft.provider_get_failed", "provider get failed").WithWrap(getCause)
	getRepository := &patchRepositoryStub{getErr: getProviderErr}
	got, err := controllerdrafts.NewPatchService(getRepository).PatchDraft(
		context.Background(),
		"node-patch-provider-get",
		controllerdrafts.Patch{},
	)
	if !reflect.DeepEqual(got, controllerdrafts.Draft{}) || err != getProviderErr || !errors.Is(err, getCause) {
		t.Fatalf("GetOrCreate provider result = %#v, %v; want zero Draft and original provider cause", got, err)
	}
	if getRepository.getCalls != 1 || getRepository.saveCalls != 0 {
		t.Fatalf("GetOrCreate provider calls = get:%d save:%d, want 1/0", getRepository.getCalls, getRepository.saveCalls)
	}

	saveCause := errors.New("save provider cause")
	saveProviderErr := derrors.New("draft.provider_save_failed", "provider save failed").WithWrap(saveCause)
	saveRepository := &patchRepositoryStub{
		draft: controllerdrafts.Draft{
			NodeID:   "node-patch-provider-save",
			Version:  11,
			Document: controllerdrafts.EmptyDocument(),
		},
		saveErr: saveProviderErr,
	}
	got, err = controllerdrafts.NewPatchService(saveRepository).PatchDraft(
		context.Background(),
		saveRepository.draft.NodeID,
		controllerdrafts.Patch{},
	)
	if !reflect.DeepEqual(got, controllerdrafts.Draft{}) || err != saveProviderErr || !errors.Is(err, saveCause) {
		t.Fatalf("Save provider result = %#v, %v; want zero Draft and original provider cause", got, err)
	}
	if saveRepository.getCalls != 1 || saveRepository.saveCalls != 1 || saveRepository.savedInput.Version != 12 {
		t.Fatalf("Save provider calls/input = get:%d save:%d version:%d, want 1/1/12", saveRepository.getCalls, saveRepository.saveCalls, saveRepository.savedInput.Version)
	}
}

func TestPatchDraftRejectsInvalidContextAndMissingRepository(t *testing.T) {
	service := controllerdrafts.NewPatchService(nil)
	if got, err := service.PatchDraft(nil, "node-patch-invalid", controllerdrafts.Patch{}); !reflect.DeepEqual(got, controllerdrafts.Draft{}) || err == nil {
		t.Fatalf("nil context result = %#v, %v; want zero Draft and error", got, err)
	} else {
		assertPatchError(t, err, derrors.CodeInvalid, "context")
	}

	if got, err := service.PatchDraft(context.Background(), "node-patch-unavailable", controllerdrafts.Patch{}); !reflect.DeepEqual(got, controllerdrafts.Draft{}) || err == nil {
		t.Fatalf("missing repository result = %#v, %v; want zero Draft and error", got, err)
	} else {
		assertPatchError(t, err, derrors.CodeUnavailable, "dependencies")
	}
}

type patchRepositoryStub struct {
	draft      controllerdrafts.Draft
	getErr     error
	saveErr    error
	savedInput controllerdrafts.Draft
	getCalls   int
	saveCalls  int
}

func (r *patchRepositoryStub) GetOrCreate(context.Context, string) (controllerdrafts.Draft, error) {
	r.getCalls++
	return r.draft, r.getErr
}

func (r *patchRepositoryStub) Save(_ context.Context, input controllerdrafts.Draft) (controllerdrafts.Draft, error) {
	r.saveCalls++
	r.savedInput = input
	return r.draft, r.saveErr
}

func assertPatchProgress(t *testing.T, got, previous controllerdrafts.Draft, wantVersion int64, wantDocument controllerdrafts.Document) {
	t.Helper()
	if got.Version != wantVersion {
		t.Fatalf("PatchDraft() version = %d, want %d", got.Version, wantVersion)
	}
	if !reflect.DeepEqual(got.Document, wantDocument) {
		t.Fatalf("PatchDraft() Document = %#v, want %#v", got.Document, wantDocument)
	}
	if !got.CreatedAt.Equal(previous.CreatedAt) {
		t.Fatalf("PatchDraft() CreatedAt = %s, want unchanged %s", got.CreatedAt, previous.CreatedAt)
	}
	if got.UpdatedAt.Before(previous.UpdatedAt) || got.UpdatedAt.Location() != time.UTC {
		t.Fatalf("PatchDraft() UpdatedAt = %s, want UTC time not before %s", got.UpdatedAt, previous.UpdatedAt)
	}
}

func assertPatchRawPatch(t *testing.T, got controllerdrafts.RawPatch, wantPresent bool, wantValue string) {
	t.Helper()
	if got.Present != wantPresent || string(got.Value) != wantValue {
		t.Fatalf("RawPatch = present:%v value:%s, want present:%v value:%s", got.Present, got.Value, wantPresent, wantValue)
	}
}

func assertPatchError(t *testing.T, err error, wantCode derrors.Code, wantPhase string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode || domainErr.Op != "storedrafts.Repository.Save" && wantCode == storedrafts.CodeDraftRepoSaveFailed {
		t.Fatalf("domain error = %#v, want code %q", domainErr, wantCode)
	}
	contextValues := make(map[string]string, len(domainErr.Context))
	for _, pair := range domainErr.Context {
		contextValues[pair.Key] = pair.Value
	}
	if contextValues["phase"] != wantPhase {
		t.Fatalf("domain phase = %q, want %q", contextValues["phase"], wantPhase)
	}
}
