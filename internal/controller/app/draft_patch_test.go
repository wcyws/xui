package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildControllerComposesDraftPatchThroughProductionRouter(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := OpenControllerDB(ctx, ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := RunControllerMigrations(ctx, db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}

	codec := domaincredentials.NewSecretCodec([]byte("0123456789abcdef0123456789abcdef"))
	if codec.IsErr() {
		_ = db.Close()
		t.Fatalf("NewSecretCodec() error = %v", codec.Err())
	}

	controller, err := BuildController(Dependencies{
		DB:          db,
		SecretCodec: codec.Value(),
		SPA:         http.NotFoundHandler(),
		HTTPServer:  draftPatchTestServer{},
	})
	if err != nil {
		_ = db.Close()
		t.Fatalf("BuildController() error = %v", err)
	}
	if _, ok := controller.Services.DraftPatcher.(*domaindrafts.PatchService); !ok {
		_ = db.Close()
		t.Fatalf("DraftPatcher = %T, want real *drafts.PatchService", controller.Services.DraftPatcher)
	}

	router := httpapi.BuildRouter(controller.Services)
	nodeID := "draft-composition-node"
	wantDocument := draftPatchTestDocument()
	initialBody, err := json.Marshal(draftPatchTestRequest{
		Inbounds:  wantDocument.Inbounds,
		Outbounds: wantDocument.Outbounds,
		Core:      wantDocument.Core,
		RawPatch:  wantDocument.RawPatch,
	})
	if err != nil {
		_ = db.Close()
		t.Fatalf("marshal initial Draft PATCH: %v", err)
	}

	first := performDraftPatchRequest(t, router, nodeID, initialBody)
	if first.Version != 2 || first.NodeID != nodeID {
		t.Fatalf("initial response metadata = %#v, want node %q/version 2", first, nodeID)
	}
	if !reflect.DeepEqual(first.Document, wantDocument) {
		t.Fatalf("initial response Document = %#v, want %#v", first.Document, wantDocument)
	}
	if first.CreatedAt.IsZero() || first.UpdatedAt.IsZero() {
		t.Fatalf("initial response timestamps = %v/%v, want persisted timestamps", first.CreatedAt, first.UpdatedAt)
	}

	second := performDraftPatchRequest(t, router, nodeID, []byte(`{"outbounds":[]}`))
	wantDocument.Outbounds = []domaindrafts.OutboundConfig{}
	if second.Version != 3 {
		t.Fatalf("partial response version = %d, want 3", second.Version)
	}
	if !reflect.DeepEqual(second.Document, wantDocument) {
		t.Fatalf("partial response Document = %#v, want %#v", second.Document, wantDocument)
	}
	if !first.CreatedAt.Equal(second.CreatedAt) {
		t.Fatalf("partial response CreatedAt = %v, want initial %v", second.CreatedAt, first.CreatedAt)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close controller DB: %v", err)
	}
	reopened, err := OpenControllerDB(ctx, ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen OpenControllerDB() error = %v", err)
	}
	defer reopened.Close()
	if _, err := RunControllerMigrations(ctx, reopened); err != nil {
		t.Fatalf("reopen RunControllerMigrations() error = %v", err)
	}

	read, err := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened)).GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("reopen Draft read error = %v", err)
	}
	if read.Version != second.Version || !reflect.DeepEqual(read.Document, second.Document) {
		t.Fatalf("reopened Draft = %#v, want version %d and Document %#v", read, second.Version, second.Document)
	}
}

type draftPatchTestRequest struct {
	Inbounds  []domaindrafts.InboundConfig  `json:"inbounds"`
	Outbounds []domaindrafts.OutboundConfig `json:"outbounds"`
	Core      domaindrafts.CoreMetadata     `json:"core"`
	RawPatch  domaindrafts.RawPatch         `json:"raw_patch"`
}

type draftPatchTestServer struct{}

func (draftPatchTestServer) Start(context.Context, http.Handler) error { return nil }

func performDraftPatchRequest(t *testing.T, router http.Handler, nodeID string, body []byte) domaindrafts.Draft {
	t.Helper()
	request := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/nodes/"+nodeID+"/draft",
		strings.NewReader(string(body)),
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("Draft PATCH status = %d, want 200; body=%s", response.Code, response.Body.String())
	}

	var envelope struct {
		OK   bool               `json:"ok"`
		Data domaindrafts.Draft `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode Draft PATCH response: %v; body=%s", err, response.Body.String())
	}
	if !envelope.OK {
		t.Fatalf("Draft PATCH response = %#v, want success", envelope)
	}
	return envelope.Data
}

func draftPatchTestDocument() domaindrafts.Document {
	return domaindrafts.Document{
		SchemaVersion: domaindrafts.DocumentSchemaVersion,
		Inbounds: []domaindrafts.InboundConfig{{
			ID:             "composition-inbound",
			Tag:            "composition-inbound-tag",
			Protocol:       ir.ProtocolVLESS,
			Listen:         "127.0.0.1",
			Port:           443,
			ProtocolConfig: json.RawMessage(`{"decryption":"none"}`),
			Transport:      transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
			Security:       security.SecurityConfig{Kind: security.KindNone},
		}},
		Outbounds: []domaindrafts.OutboundConfig{{
			OutboundConfig: ir.OutboundConfig{
				ID:       "composition-outbound",
				Tag:      "composition-outbound-tag",
				Protocol: ir.ProtocolFreedom,
			},
			Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"},
		}},
		Core: domaindrafts.CoreMetadata{
			CoreType:      "xray",
			TargetVersion: "26.7.28",
			APIAddress:    "127.0.0.1:10085",
		},
		RawPatch: domaindrafts.RawPatch{
			Present: true,
			Value:   json.RawMessage(`{"large":90071992547409931234567890}`),
		},
	}
}
