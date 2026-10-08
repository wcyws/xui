package app

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

func TestInboundCopyPersistsThroughProductionRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = controller.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{Name: "copy-fixture", Type: domaincredentials.CredentialKindPassword, Username: "root", Secret: []byte("public-fixture")})
	if err != nil {
		t.Fatal(err)
	}
	var cred string
	if err := db.QueryRow("SELECT id FROM ssh_credentials WHERE name = 'copy-fixture'").Scan(&cred); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, name := range []string{"source", "target"} {
		node, err := controller.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{Alias: name, Host: name + ".example.test", Port: 22, Credential: cred})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, node.ID)
	}
	router := httpapi.BuildRouter(controller.Services)
	source := patchDraftThroughRouter(t, router, ids[0], draftCompileDocument())
	target := draftCompileDocument()
	target.Inbounds = []drafts.InboundConfig{}
	before := patchDraftThroughRouter(t, router, ids[1], target)
	var copied struct {
		Draft     drafts.Draft      `json:"draft"`
		InboundID string            `json:"inbound_id"`
		Bindings  []json.RawMessage `json:"bindings"`
	}
	copied = bindingRequest[struct {
		Draft     drafts.Draft      `json:"draft"`
		InboundID string            `json:"inbound_id"`
		Bindings  []json.RawMessage `json:"bindings"`
	}](t, router, http.MethodPost, "/api/v1/nodes/"+ids[0]+"/inbounds/draft-compile-inbound/copy", `{"target_node_id":"`+ids[1]+`","tag":"copied","port":15443,"default_outbound_id":"draft-compile-outbound","binding_defaults":{}}`)
	if copied.InboundID != "inbound-1" || copied.Draft.Version != before.Version+1 || len(copied.Bindings) != 0 || copied.Bindings == nil {
		t.Fatalf("copy result mismatch: id=%s version=%d", copied.InboundID, copied.Draft.Version)
	}
	read := bindingRequest[drafts.DraftView](t, router, http.MethodGet, "/api/v1/nodes/"+ids[1]+"/draft", "")
	if read.Draft.Document.Inbounds[0].Tag != "copied" || read.Draft.Document.Inbounds[0].Port != 15443 {
		t.Fatal("copy not persisted")
	}
	original := bindingRequest[drafts.DraftView](t, router, http.MethodGet, "/api/v1/nodes/"+ids[0]+"/draft", "")
	if original.Draft.Version != source.Version {
		t.Fatal("source changed")
	}
}
