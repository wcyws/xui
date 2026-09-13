package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/drafts"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	_ "modernc.org/sqlite"
)

func TestRepositoryGetOrCreateCreatesIdempotentAndReopens(t *testing.T) {
	db, path := openDraftDB(t)
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))

	first, err := repository.GetOrCreate(context.Background(), "node-draft-basic")
	if err != nil {
		t.Fatalf("first GetOrCreate() error = %v", err)
	}
	if first.NodeID != "node-draft-basic" || first.Version != 1 {
		t.Fatalf("first Draft = %#v, want node ID and version 1", first)
	}
	if !reflect.DeepEqual(first.Document, drafts.EmptyDocument()) {
		t.Fatalf("first Document = %#v, want explicit empty document %#v", first.Document, drafts.EmptyDocument())
	}
	if first.CreatedAt.IsZero() || first.UpdatedAt.IsZero() || first.CreatedAt.Location() != time.UTC || first.UpdatedAt.Location() != time.UTC {
		t.Fatalf("first timestamps = (%v, %v), want non-zero UTC values", first.CreatedAt, first.UpdatedAt)
	}
	if !first.CreatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("first timestamps = (%v, %v), want the same creation time", first.CreatedAt, first.UpdatedAt)
	}

	second, err := repository.GetOrCreate(context.Background(), first.NodeID)
	if err != nil {
		t.Fatalf("idempotent GetOrCreate() error = %v", err)
	}
	if !reflect.DeepEqual(second, first) {
		t.Fatalf("idempotent Draft = %#v, want %#v", second, first)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened := openReopenedDraftDB(t, path)
	defer reopened.Close()
	reopenedDraft, err := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened)).GetOrCreate(context.Background(), first.NodeID)
	if err != nil {
		t.Fatalf("reopen GetOrCreate() error = %v", err)
	}
	if !reflect.DeepEqual(reopenedDraft, first) {
		t.Fatalf("reopen Draft = %#v, want %#v", reopenedDraft, first)
	}

	var count int
	if err := reopened.QueryRow(`SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, first.NodeID).Scan(&count); err != nil {
		t.Fatalf("count persisted draft: %v", err)
	}
	if count != 1 {
		t.Fatalf("persisted draft count = %d, want 1", count)
	}
}

func TestRepositoryGetOrCreateUsesOneTransaction(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	repository := storedrafts.NewRepository(db, runner)

	if _, err := repository.GetOrCreate(context.Background(), "node-draft-one-tx"); err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
}

func TestRepositoryGetOrCreateReadsTypedDocumentAndPreservesRawPatch(t *testing.T) {
	db, path := openDraftDB(t)

	document := seededDocument()
	seedDraftRow(t, db, "node-draft-typed", 7, document, "2026-09-13T01:02:03.000000004Z", "2026-09-13T05:06:07.000000008Z")
	if err := db.Close(); err != nil {
		t.Fatalf("close seeded DB: %v", err)
	}
	db = openReopenedDraftDB(t, path)
	defer db.Close()

	got, err := storedrafts.NewRepository(db, storecore.NewTransactor(db)).GetOrCreate(context.Background(), "node-draft-typed")
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}
	if got.Version != 7 || !got.CreatedAt.Equal(time.Date(2026, 9, 13, 1, 2, 3, 4, time.UTC)) || !got.UpdatedAt.Equal(time.Date(2026, 9, 13, 5, 6, 7, 8, time.UTC)) {
		t.Fatalf("persisted metadata = version %d, created %v, updated %v", got.Version, got.CreatedAt, got.UpdatedAt)
	}
	if got.Document.SchemaVersion != drafts.DocumentSchemaVersion || len(got.Document.Inbounds) != 1 || len(got.Document.Outbounds) != 1 {
		t.Fatalf("typed document shape = %#v", got.Document)
	}
	inbound := got.Document.Inbounds[0]
	if !reflect.DeepEqual(inbound.ProfileRefs, []ir.ProfileRef{{ProfileID: "profile-1"}}) {
		t.Fatalf("inbound profile refs = %#v", inbound.ProfileRefs)
	}
	if inbound.Security.TLS == nil || !inbound.Security.TLS.AllowInsecure || inbound.Security.TLS.ServerName != "seed.example" {
		t.Fatalf("inbound TLS = %#v, want preserved allowInsecure/server name", inbound.Security.TLS)
	}
	if inbound.Transport.Kind != transport.KindRaw || inbound.Transport.Raw == nil || inbound.Sockopt.Mark != 42 || inbound.Sockopt.TCPFastOpen != true {
		t.Fatalf("inbound transport/sockopt = %#v/%#v", inbound.Transport, inbound.Sockopt)
	}
	if inbound.Sockopt.HappyEyeballs == nil || !inbound.Sockopt.HappyEyeballs.PrioritizeIPv6 || inbound.Sockopt.HappyEyeballs.TryDelayMs != 250 || inbound.Sockopt.HappyEyeballs.Interleave != 2 || inbound.Sockopt.HappyEyeballs.MaxConcurrentTry != 6 {
		t.Fatalf("inbound happy eyeballs = %#v", inbound.Sockopt.HappyEyeballs)
	}
	if len(inbound.FinalMask.TCP) != 1 || inbound.FinalMask.TCP[0].Type != "rand" {
		t.Fatalf("inbound final mask = %#v", inbound.FinalMask)
	}
	if got.Document.Outbounds[0].Protocol != ir.ProtocolFreedom || got.Document.Outbounds[0].Freedom.DomainStrategy != "useipv4" || got.Document.Outbounds[0].Freedom.UserLevel != 7 || got.Document.Outbounds[0].Sockopt.Mark != -17 {
		t.Fatalf("typed outbound = %#v", got.Document.Outbounds[0])
	}
	if tcpFastOpen, ok := got.Document.Outbounds[0].Sockopt.TCPFastOpen.(float64); !ok || tcpFastOpen != 7 {
		t.Fatalf("outbound tcpFastOpen = %#v (%T), want float64(7)", got.Document.Outbounds[0].Sockopt.TCPFastOpen, got.Document.Outbounds[0].Sockopt.TCPFastOpen)
	}
	if got.Document.Core != document.Core {
		t.Fatalf("core metadata = %#v, want %#v", got.Document.Core, document.Core)
	}
	if !got.Document.RawPatch.Present || string(got.Document.RawPatch.Value) != `{"large":90071992547409931234567890}` {
		t.Fatalf("raw patch = present:%v value:%s, want exact object number", got.Document.RawPatch.Present, got.Document.RawPatch.Value)
	}

	encoded, err := json.Marshal(got.Document)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	encodedText := string(encoded)
	if strings.Contains(encodedText, "client_refs") || strings.Contains(encodedText, "clients") {
		t.Fatalf("typed document contains forbidden identity copy: %s", encodedText)
	}
}

func TestRepositoryGetOrCreatePreservesAbsentNullAndObjectPatchStates(t *testing.T) {
	db, path := openDraftDB(t)

	rows := []struct {
		nodeID  string
		present bool
		value   json.RawMessage
	}{
		{nodeID: "node-draft-patch-absent", value: json.RawMessage("null")},
		{nodeID: "node-draft-patch-null", present: true, value: json.RawMessage("null")},
		{nodeID: "node-draft-patch-object", present: true, value: json.RawMessage(`{"route":{"port":443}}`)},
	}
	for _, row := range rows {
		document := drafts.EmptyDocument()
		document.RawPatch = drafts.RawPatch{Present: row.present, Value: row.value}
		seedDraftRow(t, db, row.nodeID, 3, document, "2026-09-13T00:00:00Z", "2026-09-13T00:00:00Z")
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close patch seed DB: %v", err)
	}
	db = openReopenedDraftDB(t, path)
	defer db.Close()

	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	for _, row := range rows {
		got, err := repository.GetOrCreate(context.Background(), row.nodeID)
		if err != nil {
			t.Fatalf("GetOrCreate(%q) error = %v", row.nodeID, err)
		}
		if got.Document.RawPatch.Present != row.present || string(got.Document.RawPatch.Value) != string(row.value) {
			t.Fatalf("GetOrCreate(%q) raw patch = present:%v value:%s, want present:%v value:%s", row.nodeID, got.Document.RawPatch.Present, got.Document.RawPatch.Value, row.present, row.value)
		}
	}
}

func TestRepositoryGetOrCreateRejectsInvalidInputsAndCorruptRows(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	for _, tc := range []struct {
		name   string
		ctx    context.Context
		nodeID string
		code   derrors.Code
		phase  string
		cause  error
	}{
		{name: "nil_context", nodeID: "node-draft-invalid", code: derrors.CodeInvalid, phase: "context"},
		{name: "canceled_context", ctx: canceled, nodeID: "node-draft-invalid", code: storedrafts.CodeDraftRepoGetOrCreateFailed, phase: "context", cause: context.Canceled},
		{name: "empty_node_id", ctx: context.Background(), code: derrors.CodeInvalid, phase: "entity"},
		{name: "surrounding_node_id_whitespace", ctx: context.Background(), nodeID: " node-draft-invalid", code: derrors.CodeInvalid, phase: "entity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repository.GetOrCreate(tc.ctx, tc.nodeID)
			if !reflect.DeepEqual(got, drafts.Draft{}) {
				t.Fatalf("Draft = %#v, want zero Draft", got)
			}
			assertDraftError(t, err, tc.code, tc.phase)
			if tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Fatalf("error = %v, want cause %v", err, tc.cause)
			}
		})
	}

	seedDraftJSONRow(t, db, "node-draft-invalid-json-shape", 2, `{"schema_version":"wrong","inbounds":[],"outbounds":[],"core":{"core_type":"","target_version":"","api_address":""},"raw_patch":{"present":false,"value":null}}`, "2026-09-13T00:00:00Z", "2026-09-13T00:00:00Z")
	got, err := repository.GetOrCreate(context.Background(), "node-draft-invalid-json-shape")
	if !reflect.DeepEqual(got, drafts.Draft{}) {
		t.Fatalf("invalid document Draft = %#v, want zero Draft", got)
	}
	assertDraftError(t, err, storedrafts.CodeDraftRepoGetOrCreateFailed, "document")
	if err == nil || !strings.Contains(err.Error(), "schema_version") {
		t.Fatalf("invalid document error = %v, want schema-version cause", err)
	}
}

func seededDocument() drafts.Document {
	return drafts.Document{
		SchemaVersion: drafts.DocumentSchemaVersion,
		Inbounds: []drafts.InboundConfig{{
			ID:                "in-seeded",
			Tag:               "in-seeded-tag",
			Protocol:          ir.ProtocolVLESS,
			Listen:            "127.0.0.1",
			Port:              8443,
			ProfileRefs:       []ir.ProfileRef{{ProfileID: "profile-1"}},
			DefaultOutboundID: "out-seeded",
			TrafficPolicyRef:  "policy-1",
			ProtocolConfig:    json.RawMessage(`{"decryption":"none","flow":"xtls-rprx-vision"}`),
			UIOnlyFields:      map[string]string{"label": "seeded"},
			Transport:         transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
			Security: security.SecurityConfig{
				Kind: security.KindTLS,
				TLS:  &security.TLSSettings{AllowInsecure: true, ServerName: "seed.example", ALPN: []string{"h2"}},
			},
			Sockopt: advanced.SockoptConfig{
				Mark:           42,
				TCPFastOpen:    true,
				DomainStrategy: "useipv4",
				HappyEyeballs:  &advanced.HappyEyeballsConfig{PrioritizeIPv6: true, TryDelayMs: 250, Interleave: 2, MaxConcurrentTry: 6},
			},
			FinalMask: advanced.FinalMaskConfig{TCP: []advanced.TCPMask{{Type: "rand"}}},
			XMUX:      advanced.XMUXConfig{MaxConcurrency: "1-2"},
		}},
		Outbounds: []drafts.OutboundConfig{{
			OutboundConfig: ir.OutboundConfig{
				ID:             "out-seeded",
				Tag:            "out-seeded-tag",
				Protocol:       ir.ProtocolFreedom,
				SendThrough:    "192.0.2.10",
				ProtocolConfig: json.RawMessage(`{"ignored":"neutral"}`),
			},
			Sockopt: advanced.SockoptConfig{Mark: -17, TCPFastOpen: float64(7)},
			XMUX:    advanced.XMUXConfig{HMaxRequestTimes: "3-4"},
			Mux:     advanced.MuxConfig{Enabled: true, Concurrency: 7},
			Freedom: outbound.FreedomConfig{DomainStrategy: "useipv4", UserLevel: 7},
		}},
		Core:     drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:10085"},
		RawPatch: drafts.RawPatch{Present: true, Value: json.RawMessage(`{"large":90071992547409931234567890}`)},
	}
}

func seedDraftRow(t *testing.T, db *sql.DB, nodeID string, version int64, document drafts.Document, createdAt, updatedAt string) {
	t.Helper()
	encoded, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("json.Marshal(seed document) error = %v", err)
	}
	seedDraftJSONRow(t, db, nodeID, version, string(encoded), createdAt, updatedAt)
}

func seedDraftJSONRow(t *testing.T, db *sql.DB, nodeID string, version int64, document, createdAt, updatedAt string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO node_drafts (node_id, draft_version, document, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, nodeID, version, document, createdAt, updatedAt); err != nil {
		t.Fatalf("seed node_drafts row: %v", err)
	}
}

func assertDraftError(t *testing.T, err error, wantCode derrors.Code, wantPhase string) {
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
	if domainErr.Op != "storedrafts.Repository.GetOrCreate" {
		t.Fatalf("domain op = %q, want storedrafts.Repository.GetOrCreate", domainErr.Op)
	}
	context := make(map[string]string, len(domainErr.Context))
	for _, pair := range domainErr.Context {
		context[pair.Key] = pair.Value
	}
	if context["event"] != storedrafts.EventDraftRepoGetOrCreate {
		t.Fatalf("domain event = %q, want %q", context["event"], storedrafts.EventDraftRepoGetOrCreate)
	}
	if context["phase"] != wantPhase {
		t.Fatalf("domain phase = %q, want %q", context["phase"], wantPhase)
	}
}

type countingRunner struct {
	runner storedrafts.TxRunner
	calls  int
}

func (r *countingRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	return r.runner.WithTx(ctx, fn)
}

func openDraftDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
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

func openReopenedDraftDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("reopen RunControllerMigrations() error = %v", err)
	}
	return db
}
