package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func TestBuildControllerComposesDraftValidationThroughProductionRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}
	if _, ok := controller.Services.DraftValidator.(*controllerdrafts.ValidationService); !ok {
		t.Fatalf("DraftValidator = %T, want real *drafts.ValidationService", controller.Services.DraftValidator)
	}

	ctx := context.Background()
	if _, err := controller.Services.CredentialCreator.CreateCredential(ctx, controllercredentials.CreateCredentialInput{
		Name:     "draft-validate-credential",
		Type:     controllercredentials.CredentialKindPassword,
		Username: "root",
		Secret:   []byte("draft-validate-secret"),
	}); err != nil {
		t.Fatalf("CreateCredential() error = %v", err)
	}
	var credentialID string
	if err := db.QueryRowContext(ctx, "SELECT id FROM ssh_credentials WHERE name = ?", "draft-validate-credential").Scan(&credentialID); err != nil {
		t.Fatalf("query credential ID = %v", err)
	}
	node, err := controller.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{
		Alias:      "draft-validate-node",
		Host:       "127.0.0.1",
		Port:       22,
		Credential: credentialID,
	})
	if err != nil {
		t.Fatalf("CreateNode() error = %v", err)
	}

	clientRepository := storeclients.NewRepository(db, storecore.NewTransactor(db))
	const clientID = "draft-validate-client"
	wantClient := controllerclients.GlobalClient{
		ID:                   clientID,
		Name:                 "draft validate client",
		Email:                "draft-validate@example.test",
		VLESSUUID:            "33333333-3333-4333-8333-333333333333",
		HY2Auth:              "draft-validate-hy2-auth",
		XrayUserStatIdentity: "draft-validate-stat",
	}
	if _, err := clientRepository.Create(ctx, wantClient); err != nil {
		t.Fatalf("ClientRepository.Create() error = %v", err)
	}
	wantBinding, err := clientRepository.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID:     node.ID,
		ClientID:   clientID,
		InboundIDs: []string{"draft-compile-inbound"},
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("ClientRepository.UpsertBinding() error = %v", err)
	}

	router := httpapi.BuildRouter(controller.Services)
	document := draftCompileDocument()
	saved := patchDraftThroughRouter(t, router, node.ID, document)
	draftRepository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	savedBeforeValidation, err := draftRepository.GetOrCreate(ctx, node.ID)
	if err != nil {
		t.Fatalf("Draft read before validation = %v", err)
	}
	wantClient, err = clientRepository.Get(ctx, clientID)
	if err != nil {
		t.Fatalf("Client read before validation = %v", err)
	}
	wantBindings, err := clientRepository.ListBindingsByNode(ctx, node.ID)
	if err != nil {
		t.Fatalf("Binding read before validation = %v", err)
	}
	if !reflect.DeepEqual(savedBeforeValidation, saved) || !reflect.DeepEqual(wantBindings, []controllerclients.NodeClientBinding{wantBinding}) {
		t.Fatalf("saved validation inputs = Draft %#v bindings %#v, want persisted Draft %#v binding %#v", savedBeforeValidation, wantBindings, saved, wantBinding)
	}

	status, report, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
	if status != http.StatusOK || apiErr != nil || !report.Valid {
		t.Fatalf("valid Draft validation status/report/error = %d/%#v/%#v, want 200/valid/nil", status, report, apiErr)
	}
	assertDraftValidationStateUnchanged(t, draftRepository, clientRepository, ctx, node.ID, savedBeforeValidation, wantClient, wantBindings)

	invalidDocument := document
	invalidDocument.Inbounds = append([]controllerdrafts.InboundConfig(nil), document.Inbounds...)
	invalidDocument.Inbounds[0].Port = 0
	invalidSaved := patchDraftThroughRouter(t, router, node.ID, invalidDocument)
	savedBeforeInvalidValidation, err := draftRepository.GetOrCreate(ctx, node.ID)
	if err != nil {
		t.Fatalf("Draft read before invalid validation = %v", err)
	}
	status, report, apiErr = postDraftValidateThroughRouter(t, router, node.ID)
	if status != http.StatusOK || apiErr != nil || report.Valid || len(report.Findings) == 0 {
		t.Fatalf("invalid Draft validation status/report/error = %d/%#v/%#v, want 200/invalid report/nil", status, report, apiErr)
	}
	if finding := report.Findings[0]; finding != (ir.Validation{
		Severity:   ir.SeverityError,
		Code:       "validation.unset_port",
		Message:    "neutral ir: graph validation failed",
		ObjectID:   "draft-compile-inbound",
		ObjectType: "inbound",
		Path:       "inbounds[id=draft-compile-inbound].port",
	}) {
		t.Fatalf("invalid Draft finding = %#v, want structured inbound finding", finding)
	}
	assertDraftValidationStateUnchanged(t, draftRepository, clientRepository, ctx, node.ID, savedBeforeInvalidValidation, wantClient, wantBindings)
	if !reflect.DeepEqual(savedBeforeInvalidValidation, invalidSaved) {
		t.Fatalf("invalid saved Draft = %#v, want PATCH result %#v", savedBeforeInvalidValidation, invalidSaved)
	}

	const missingNodeID = "draft-validate-missing"
	status, report, apiErr = postDraftValidateThroughRouter(t, router, missingNodeID)
	if status != http.StatusNotFound || apiErr == nil || apiErr.Code != common.APINotFound || !reflect.DeepEqual(report, ir.ValidationReport{}) {
		t.Fatalf("missing Draft validation status/report/error = %d/%#v/%#v, want 404/zero report/NOT_FOUND", status, report, apiErr)
	}
	var missingRows int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM node_drafts WHERE node_id = ?", missingNodeID).Scan(&missingRows); err != nil {
		t.Fatalf("missing Draft row count = %v", err)
	}
	if missingRows != 0 {
		t.Fatalf("missing Draft row count = %d, want 0", missingRows)
	}
}

func postDraftValidateThroughRouter(t *testing.T, router http.Handler, nodeID string) (int, ir.ValidationReport, *common.APIError) {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/"+nodeID+"/draft/validate",
		strings.NewReader(`{}`),
	))
	var envelope struct {
		OK    bool                `json:"ok"`
		Data  ir.ValidationReport `json:"data"`
		Error *common.APIError    `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode Draft validation response = %v; body=%s", err, recorder.Body.String())
	}
	if recorder.Code == http.StatusOK && !envelope.OK {
		t.Fatalf("successful Draft validation envelope = %#v", envelope)
	}
	return recorder.Code, envelope.Data, envelope.Error
}

func assertDraftValidationStateUnchanged(
	t *testing.T,
	draftRepository *storedrafts.Repository,
	clientRepository *storeclients.Repository,
	ctx context.Context,
	nodeID string,
	wantDraft controllerdrafts.Draft,
	wantClient controllerclients.GlobalClient,
	wantBindings []controllerclients.NodeClientBinding,
) {
	t.Helper()
	gotDraft, err := draftRepository.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("Draft read after validation = %v", err)
	}
	if !reflect.DeepEqual(gotDraft, wantDraft) {
		t.Fatalf("Draft after validation = %#v, want unchanged %#v", gotDraft, wantDraft)
	}
	gotClient, err := clientRepository.Get(ctx, wantClient.ID)
	if err != nil {
		t.Fatalf("Client read after validation = %v", err)
	}
	if !reflect.DeepEqual(gotClient, wantClient) {
		t.Fatalf("Client after validation = %#v, want unchanged %#v", gotClient, wantClient)
	}
	gotBindings, err := clientRepository.ListBindingsByNode(ctx, nodeID)
	if err != nil {
		t.Fatalf("Binding read after validation = %v", err)
	}
	if !reflect.DeepEqual(gotBindings, wantBindings) {
		t.Fatalf("Bindings after validation = %#v, want unchanged %#v", gotBindings, wantBindings)
	}
}
