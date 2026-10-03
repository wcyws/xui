package clients_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	httpclients "github.com/wcyws/xui/internal/controller/httpapi/clients"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

func TestUpdateClientHTTPRealSQLiteAndExactBody(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	repo := storeclients.NewRepository(db, tx)
	before, err := repo.Create(ctx, domainclients.GlobalClient{ID: "http-client", Name: "Old", Email: "old@example.com", VLESSUUID: "http-vless", HY2Auth: "http-auth", XrayUserStatIdentity: "stable-stat"})
	if err != nil {
		t.Fatal(err)
	}
	handler := httpclients.NewUpdateHandler(domainclients.NewClientUpdater(tx, repo))
	invoke := func(body string) (*httptest.ResponseRecorder, error) {
		r := httptest.NewRequest(http.MethodPatch, "/api/v1/clients/http-client", strings.NewReader(body)).WithContext(common.WithRequestID(ctx, "update-request"))
		r.SetPathValue("id", before.ID)
		w := httptest.NewRecorder()
		err := handler.HandleUpdateClient(w, r)
		return w, err
	}
	w, err := invoke(`{"name":"Updated","email":"new@example.com","vless_uuid":"new-http-vless","hy2_auth":"new-http-auth"}`)
	if err != nil || w.Code != 200 {
		t.Fatal("real PATCH failed")
	}
	var success struct {
		OK        bool   `json:"ok"`
		RequestID string `json:"request_id"`
		Data      struct {
			Client clientJSON `json:"client"`
			Nodes  []string   `json:"affected_node_ids"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &success); err != nil {
		t.Fatal(err)
	}
	persisted, err := repo.Get(ctx, before.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !success.OK || success.RequestID != "update-request" || success.Data.Client != clientJSONFromDomain(persisted) || success.Data.Nodes == nil || len(success.Data.Nodes) != 0 {
		t.Fatal("PATCH envelope did not return persistent client and empty array")
	}
	if persisted.ID != before.ID || persisted.XrayUserStatIdentity != before.XrayUserStatIdentity || !persisted.CreatedAt.Equal(before.CreatedAt) {
		t.Fatal("stable fields changed")
	}
	for _, tc := range []struct{ body, code string }{
		{``, "API_BAD_JSON"}, {`{`, "API_BAD_JSON"}, {`[]`, "API_BAD_JSON"}, {`"name"`, "API_BAD_JSON"}, {`{"name":7}`, "API_BAD_JSON"}, {`{"name":"a"}{}`, "API_BAD_JSON"},
		{`null`, "INVALID_ARGUMENT"}, {`{}`, "INVALID_ARGUMENT"}, {`{"name":null}`, "INVALID_ARGUMENT"}, {`{"name":""}`, "INVALID_ARGUMENT"}, {`{"email":" padded"}`, "INVALID_ARGUMENT"},
		{`{"Name":"alias"}`, "INVALID_ARGUMENT"}, {`{"id":"other","name":"a"}`, "INVALID_ARGUMENT"}, {`{"xray_user_stat_identity":"other"}`, "INVALID_ARGUMENT"}, {`{"created_at":"ignored"}`, "INVALID_ARGUMENT"}, {`{"unknown":true}`, "INVALID_ARGUMENT"}, {`{"name":"first","name":null}`, "INVALID_ARGUMENT"},
	} {
		w, err := invoke(tc.body)
		var failure struct {
			RequestID string `json:"request_id"`
			Error     struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err == nil || w.Code != 400 || json.Unmarshal(w.Body.Bytes(), &failure) != nil || failure.Error.Code != tc.code || failure.RequestID != "update-request" {
			t.Fatalf("body boundary got status %d code %s; want %s", w.Code, failure.Error.Code, tc.code)
		}
	}
	w, err = invoke(`{"name":"first","name":"last"}`)
	after, readErr := repo.Get(ctx, before.ID)
	if err != nil || readErr != nil || w.Code != 200 || after.Name != "last" || after.Email != persisted.Email {
		t.Fatal("duplicate last value or omitted field semantics changed")
	}
}

type failingClientUpdater struct{ err error }

func (s failingClientUpdater) UpdateClient(context.Context, string, domainclients.ClientPatch) (domainclients.ClientUpdate, error) {
	return domainclients.ClientUpdate{}, s.err
}

func TestUpdateClientHTTPErrorMappingAndWriterCause(t *testing.T) {
	cause := errors.New("update failed")
	for _, tc := range []struct {
		code   derrors.Code
		status int
		wire   string
	}{{derrors.CodeNotFound, 404, "NOT_FOUND"}, {derrors.CodeConflict, 409, "CONFLICT"}, {derrors.CodeUnavailable, 503, "UNAVAILABLE"}, {derrors.CodeInternal, 500, "INTERNAL_ERROR"}} {
		handler := httpclients.NewUpdateHandler(failingClientUpdater{derrors.New(tc.code, "safe update failure").WithWrap(cause)})
		req := httptest.NewRequest(http.MethodPatch, "/api/v1/clients/client", strings.NewReader(`{"name":"valid"}`))
		req.SetPathValue("id", "client")
		w := httptest.NewRecorder()
		err := handler.HandleUpdateClient(w, req)
		if !errors.Is(err, cause) || w.Code != tc.status || !strings.Contains(w.Body.String(), tc.wire) {
			t.Fatal("domain HTTP mapping or cause was lost")
		}
	}
	writerCause := errors.New("writer failed")
	handler := httpclients.NewUpdateHandler(failingClientUpdater{derrors.New(derrors.CodeInternal, "safe failure").WithWrap(cause)})
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/clients/client", strings.NewReader(`{"name":"valid"}`))
	err := handler.HandleUpdateClient(updateFailWriter{writerCause}, req)
	if !errors.Is(err, cause) || !errors.Is(err, writerCause) {
		t.Fatal("writer and service causes were not both preserved")
	}
}

type updateFailWriter struct{ err error }

func (w updateFailWriter) Header() http.Header       { return http.Header{} }
func (w updateFailWriter) WriteHeader(int)           {}
func (w updateFailWriter) Write([]byte) (int, error) { return 0, w.err }
