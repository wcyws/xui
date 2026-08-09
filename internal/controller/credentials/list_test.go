package credentials_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

func TestCredentialListReaderRealPersistenceAndCommonSerializer(t *testing.T) {
	ctx := context.Background()
	db, path := openReaderDB(t, ctx)
	codec := requireReaderCodec(t)
	creator := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	inputs := []credentials.SSHCredential{
		{
			ID:              "credential-list-zulu",
			Name:            "zulu display",
			Kind:            credentials.CredentialKindPrivateKey,
			Username:        "zulu-user",
			EncryptedSecret: encodeListSecret(t, codec, "zulu-plain-secret"),
		},
		{
			ID:              "credential-list-alpha",
			Name:            "alpha display",
			Kind:            credentials.CredentialKindPassword,
			Username:        "alpha-user",
			EncryptedSecret: encodeListSecret(t, codec, "alpha-plain-secret"),
		},
	}
	inputsBefore := cloneCredentialListEntities(inputs)
	for _, input := range inputs {
		if _, err := creator.Create(ctx, input); err != nil {
			t.Fatalf("Repository.Create(%q) error = %v", input.ID, err)
		}
	}
	if !reflect.DeepEqual(inputs, inputsBefore) {
		t.Fatalf("Create mutated caller entities: got %#v want %#v", inputs, inputsBefore)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()

	repo := storecredentials.NewRepository(reopened, nil)
	reader := credentials.NewCredentialListReader(repo)
	before := snapshotReaderDB(t, reopened)
	views, err := reader.ListCredentials(ctx)
	if err != nil {
		t.Fatalf("ListCredentials() error = %v", err)
	}
	if views == nil {
		t.Fatal("ListCredentials() returned nil views for non-empty table")
	}

	persisted, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("Repository.List() evidence error = %v", err)
	}
	want := make([]credentials.CredentialView, 0, len(persisted))
	for _, entity := range persisted {
		want = append(want, credentials.MaskCredential(entity))
	}
	if !reflect.DeepEqual(views, want) {
		t.Fatalf("ListCredentials() = %#v, want %#v", views, want)
	}
	if got, wantOrder := []string{views[0].Name, views[1].Name}, []string{"alpha display", "zulu display"}; !reflect.DeepEqual(got, wantOrder) {
		t.Fatalf("ListCredentials() order = %v, want %v", got, wantOrder)
	}

	rec := httptest.NewRecorder()
	common.WriteAPIResult(rec, result.Ok(views))
	assertCredentialListSerializedViews(t, rec, persisted)

	after := snapshotReaderDB(t, reopened)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("ListCredentials/serializer changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
	}
	if !reflect.DeepEqual(inputs, inputsBefore) {
		t.Fatalf("caller entities changed after read: got %#v want %#v", inputs, inputsBefore)
	}

	views[0].Name = "mutated-result"
	replayed, err := reader.ListCredentials(ctx)
	if err != nil {
		t.Fatalf("replayed ListCredentials() error = %v", err)
	}
	if replayed[0].Name != "alpha display" {
		t.Fatalf("replayed first view name = %q, want original value", replayed[0].Name)
	}
}

func TestCredentialListReaderReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openReaderDB(t, context.Background())
	defer db.Close()

	got, err := credentials.NewCredentialListReader(
		storecredentials.NewRepository(db, nil),
	).ListCredentials(context.Background())
	if err != nil {
		t.Fatalf("ListCredentials() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListCredentials() returned nil empty slice")
	}
	if len(got) != 0 {
		t.Fatalf("ListCredentials() length = %d, want 0", len(got))
	}
}

func TestCredentialListReaderPassesContextAndListErrorExactly(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "canceled", err: context.Canceled},
		{name: "deadline", err: context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			if tc.err == context.Canceled {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			} else {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, -time.Second)
				defer cancel()
			}
			lister := &recordingCredentialLister{err: tc.err}
			reader := credentials.NewCredentialListReader(lister)

			got, err := reader.ListCredentials(ctx)
			if got != nil {
				t.Fatalf("ListCredentials() views = %#v, want nil", got)
			}
			if err != tc.err {
				t.Fatalf("ListCredentials() error = %p (%v), want exact %p (%v)", err, err, tc.err, tc.err)
			}
			if lister.calls != 1 {
				t.Fatalf("lister calls = %d, want 1", lister.calls)
			}
			if lister.ctx != ctx {
				t.Fatalf("lister context = %p, want exact %p", lister.ctx, ctx)
			}
		})
	}
}

func TestCredentialListReaderPropagatesClosedRepositoryErrorIdentity(t *testing.T) {
	ctx := context.Background()
	db, _ := openReaderDB(t, ctx)
	codec := requireReaderCodec(t)
	creator := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	input := credentials.SSHCredential{
		ID:              "credential-list-closed",
		Name:            "closed repository",
		Kind:            credentials.CredentialKindPassword,
		Username:        "closed-user",
		EncryptedSecret: encodeListSecret(t, codec, "closed-plain-secret"),
	}
	if _, err := creator.Create(ctx, input); err != nil {
		t.Fatalf("Repository.Create() error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	delegator := &listRepositoryDelegator{repo: storecredentials.NewRepository(db, nil)}
	reader := credentials.NewCredentialListReader(delegator)
	got, gotErr := reader.ListCredentials(ctx)
	if got != nil {
		t.Fatalf("ListCredentials() views = %#v, want nil", got)
	}
	if delegator.err == nil {
		t.Fatal("delegator error = nil, want closed database error")
	}
	if gotErr != delegator.err {
		t.Fatalf("ListCredentials() error = %p, want exact repository error %p", gotErr, delegator.err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(gotErr, &domainErr) {
		t.Fatalf("ListCredentials() error = %T, want repository *DomainError", gotErr)
	}
	if domainErr.Err == nil || domainErr.Err.Error() != "sql: database is closed" {
		t.Fatalf("closed repository cause = %v, want sql: database is closed", domainErr.Err)
	}
}

func TestCredentialListReaderNilAndTypedNilDependenciesAreSafe(t *testing.T) {
	ctx := context.Background()
	var typedNil *recordingCredentialLister
	for _, tc := range []struct {
		name   string
		reader *credentials.CredentialListReader
	}{
		{name: "nil_receiver", reader: nil},
		{name: "nil_dependency", reader: credentials.NewCredentialListReader(nil)},
		{name: "typed_nil_dependency", reader: credentials.NewCredentialListReader(typedNil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.reader.ListCredentials(ctx)
			if got != nil {
				t.Fatalf("ListCredentials() views = %#v, want nil", got)
			}
			assertCredentialListUnavailableError(t, err)
		})
	}
}

func TestCredentialListReaderReturnsNoPartialViewsAndPreservesEntityAndViewIndependence(t *testing.T) {
	ctx := context.Background()
	entities := []credentials.SSHCredential{
		{
			ID:              "entity-a",
			Name:            "entity-a-name",
			Kind:            credentials.CredentialKindPassword,
			Username:        "entity-a-user",
			EncryptedSecret: []byte("entity-a-secret"),
			CreatedAt:       time.Date(2026, time.August, 9, 10, 0, 0, 0, time.UTC),
			UpdatedAt:       time.Date(2026, time.August, 9, 11, 0, 0, 0, time.UTC),
		},
		{
			ID:              "entity-b",
			Name:            "entity-b-name",
			Kind:            credentials.CredentialKindPrivateKey,
			Username:        "entity-b-user",
			EncryptedSecret: []byte("entity-b-secret"),
			CreatedAt:       time.Date(2026, time.August, 9, 12, 0, 0, 0, time.UTC),
			UpdatedAt:       time.Date(2026, time.August, 9, 13, 0, 0, 0, time.UTC),
		},
	}

	partialCause := errors.New("list returned partial rows")
	partialLister := &recordingCredentialLister{
		entities: entities,
		err:      partialCause,
	}
	reader := credentials.NewCredentialListReader(partialLister)
	beforePartial := cloneCredentialListEntities(entities)
	got, err := reader.ListCredentials(ctx)
	if got != nil {
		t.Fatalf("partial ListCredentials() views = %#v, want nil", got)
	}
	if err != partialCause {
		t.Fatalf("partial ListCredentials() error = %p, want exact %p", err, partialCause)
	}
	if !reflect.DeepEqual(entities, beforePartial) {
		t.Fatalf("partial failure mutated source entities: got %#v want %#v", entities, beforePartial)
	}

	lister := &recordingCredentialLister{entities: entities}
	reader = credentials.NewCredentialListReader(lister)
	first, err := reader.ListCredentials(ctx)
	if err != nil {
		t.Fatalf("first ListCredentials() error = %v", err)
	}
	if len(first) != len(entities) || first[0].Name != "entity-a-name" || first[1].Name != "entity-b-name" {
		t.Fatalf("first ListCredentials() = %#v, want source projection", first)
	}
	first[0].Name = "mutated-output"
	first[0].UpdatedAt = first[0].UpdatedAt.Add(time.Hour)
	entities[0].Name = "mutated-source"
	entities[0].UpdatedAt = entities[0].UpdatedAt.Add(2 * time.Hour)
	entities[0].EncryptedSecret[0] ^= 0xff
	if first[0].Name != "mutated-output" {
		t.Fatal("source entity mutation changed returned view")
	}
	if first[0].UpdatedAt.Equal(entities[0].UpdatedAt) {
		t.Fatal("source timestamp mutation changed returned view")
	}

	entities[0].Name = "entity-a-name"
	entities[0].UpdatedAt = beforePartial[0].UpdatedAt
	second, err := reader.ListCredentials(ctx)
	if err != nil {
		t.Fatalf("second ListCredentials() error = %v", err)
	}
	if second[0].Name != "entity-a-name" || second[0].UpdatedAt != beforePartial[0].UpdatedAt {
		t.Fatalf("second ListCredentials() = %#v, want fresh source projection", second)
	}
	if second[0].Name == first[0].Name || second[0].UpdatedAt == first[0].UpdatedAt {
		t.Fatal("replayed views share mutable state")
	}
	if lister.calls != 2 {
		t.Fatalf("successful lister calls = %d, want 2", lister.calls)
	}
}

func encodeListSecret(t *testing.T, codec credentials.SecretCodec, plain string) []byte {
	t.Helper()
	encoded := codec.Encode([]byte(plain))
	if encoded.IsErr() {
		t.Fatalf("SecretCodec.Encode(%q) error = %v", plain, encoded.Err())
	}
	return encoded.Value()
}

type recordingCredentialLister struct {
	entities []credentials.SSHCredential
	err      error
	calls    int
	ctx      context.Context
}

func (l *recordingCredentialLister) List(ctx context.Context) ([]credentials.SSHCredential, error) {
	if l == nil {
		panic("typed-nil lister must not be called")
	}
	l.calls++
	l.ctx = ctx
	return l.entities, l.err
}

type listRepositoryDelegator struct {
	repo *storecredentials.Repository
	err  error
}

func (d *listRepositoryDelegator) List(ctx context.Context) ([]credentials.SSHCredential, error) {
	items, err := d.repo.List(ctx)
	d.err = err
	return items, err
}

func cloneCredentialListEntities(items []credentials.SSHCredential) []credentials.SSHCredential {
	if items == nil {
		return nil
	}
	cloned := make([]credentials.SSHCredential, len(items))
	for i, item := range items {
		cloned[i] = item
		cloned[i].EncryptedSecret = append([]byte(nil), item.EncryptedSecret...)
	}
	return cloned
}

func assertCredentialListUnavailableError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want unavailable failure")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError", err)
	}
	if domainErr.Code != derrors.CodeUnavailable {
		t.Fatalf("error code = %q, want %q", domainErr.Code, derrors.CodeUnavailable)
	}
	if domainErr.Op != "credentials.CredentialListReader.ListCredentials" {
		t.Fatalf("error op = %q, want credentials.CredentialListReader.ListCredentials", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: credentials.EventCredentialList},
		{Key: "phase", Value: "dependencies"},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("error context = %#v, want %#v", domainErr.Context, wantContext)
	}
}

func assertCredentialListSerializedViews(t *testing.T, rec *httptest.ResponseRecorder, entities []credentials.SSHCredential) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("serializer status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("serializer content-type = %q, want application/json; charset=utf-8", got)
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode serializer envelope: %v; body=%s", err, rec.Body.Bytes())
	}
	if got, want := sortedJSONKeys(envelope), []string{"data", "ok", "request_id"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("envelope keys = %v, want %v", got, want)
	}
	var ok bool
	if err := json.Unmarshal(envelope["ok"], &ok); err != nil || !ok {
		t.Fatalf("envelope ok = %v, decode error = %v", ok, err)
	}
	var data []map[string]json.RawMessage
	if err := json.Unmarshal(envelope["data"], &data); err != nil {
		t.Fatalf("decode credential list data: %v", err)
	}
	if len(data) != len(entities) {
		t.Fatalf("serialized credential count = %d, want %d", len(data), len(entities))
	}
	for i, entity := range entities {
		if got, want := sortedJSONKeys(data[i]), []string{"name", "type", "updated_at"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("credential[%d] keys = %v, want %v", i, got, want)
		}
		var name, kind, updatedAt string
		if err := json.Unmarshal(data[i]["name"], &name); err != nil {
			t.Fatalf("decode credential[%d] name: %v", i, err)
		}
		if err := json.Unmarshal(data[i]["type"], &kind); err != nil {
			t.Fatalf("decode credential[%d] type: %v", i, err)
		}
		if err := json.Unmarshal(data[i]["updated_at"], &updatedAt); err != nil {
			t.Fatalf("decode credential[%d] updated_at: %v", i, err)
		}
		if name != entity.Name || kind != string(entity.Kind) || updatedAt != entity.UpdatedAt.Format(time.RFC3339Nano) {
			t.Fatalf("credential[%d] data = %q/%q/%q, want %q/%q/%q", i, name, kind, updatedAt, entity.Name, entity.Kind, entity.UpdatedAt.Format(time.RFC3339Nano))
		}
	}

	body := rec.Body.String()
	for _, forbidden := range []string{`"id"`, `"username"`, `"encrypted_secret"`, `"secret"`, `"created_at"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("serialized credential list contains forbidden field %q: %s", forbidden, body)
		}
	}
	for _, entity := range entities {
		for _, forbidden := range []string{entity.ID, entity.Username} {
			if strings.Contains(body, forbidden) {
				t.Fatalf("serialized credential list contains forbidden value %q: %s", forbidden, body)
			}
		}
	}
}

var _ credentials.CredentialLister = (*recordingCredentialLister)(nil)
var _ credentials.CredentialLister = (*listRepositoryDelegator)(nil)
