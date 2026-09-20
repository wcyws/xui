package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

// This hand-built carrier supplements the real CompileFrozen chain below with
// large-number and complete-field serialization coverage; it is not a compile
// or product-fixture proof.
func TestCreateRevisionPersistsCompleteFrozenValueAndRemainsAppendOnly(t *testing.T) {
	db, path := openDraftDB(t)
	input := revisionInput()
	wantFrozen := cloneFrozen(t, input.Frozen)

	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	created, err := repository.CreateRevision(context.Background(), input)
	if err != nil {
		t.Fatalf("CreateRevision() error = %v", err)
	}
	if input.Frozen.Draft.Document.Inbounds[0].Tag != "in-seeded-tag" || input.Frozen.Compiled.Config["large"] != json.Number("90071992547409931234567890") {
		t.Fatalf("CreateRevision() mutated input source or compiled config: %#v", input)
	}
	if created.RevisionID != input.RevisionID || !reflect.DeepEqual(created.Frozen, wantFrozen) {
		t.Fatalf("created revision = %#v, want independent persisted value", created)
	}
	if created.CreatedAt.IsZero() || created.CreatedAt.Location() != time.UTC || !created.CreatedAt.After(input.CreatedAt) {
		t.Fatalf("created timestamp = %s, want generated UTC timestamp after caller timestamp", created.CreatedAt)
	}

	input.Frozen.Draft.Document.Inbounds[0].Tag = "changed-after-insert"
	created.Frozen.Compiled.Config["large"] = json.Number("0")
	created.Frozen.Compiled.JSON[0] = '['

	secondInput := revisionInput()
	secondInput.RevisionID = "revision-2"
	if _, err := repository.CreateRevision(context.Background(), secondInput); err != nil {
		t.Fatalf("CreateRevision() with same source version error = %v", err)
	}

	duplicate := revisionInput()
	duplicate.Frozen.Compiled.Config["large"] = json.Number("1")
	got, err := repository.CreateRevision(context.Background(), duplicate)
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate CreateRevision() error = %v, want conflict", err)
	}
	if !reflect.DeepEqual(got, drafts.NodeRevision{}) {
		t.Fatalf("duplicate result = %#v, want zero revision", got)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened := openReopenedDraftDB(t, path)
	defer reopened.Close()

	var storedNodeID, storedFrozen, storedCreatedAt string
	if err := reopened.QueryRow(`SELECT node_id, frozen, created_at FROM node_revisions WHERE revision_id = ?`, input.RevisionID).Scan(&storedNodeID, &storedFrozen, &storedCreatedAt); err != nil {
		t.Fatalf("observe persisted revision: %v", err)
	}
	if storedNodeID != input.Frozen.Draft.NodeID {
		t.Fatalf("persisted node_id = %q, want %q", storedNodeID, input.Frozen.Draft.NodeID)
	}
	if !strings.Contains(storedFrozen, "90071992547409931234567890") {
		t.Fatalf("persisted frozen JSON = %q, want exact large number", storedFrozen)
	}
	decodedFrozen, err := decodeFrozen(storedFrozen)
	if err != nil {
		t.Fatalf("decode persisted frozen JSON: %v", err)
	}
	if !reflect.DeepEqual(decodedFrozen, wantFrozen) {
		t.Fatalf("persisted frozen = %#v, want %#v", decodedFrozen, wantFrozen)
	}
	if storedCreatedAt != created.CreatedAt.Format(time.RFC3339Nano) {
		t.Fatalf("persisted created_at = %q, want %q", storedCreatedAt, created.CreatedAt.Format(time.RFC3339Nano))
	}
	var count int
	if err := reopened.QueryRow(`SELECT COUNT(*) FROM node_revisions`).Scan(&count); err != nil {
		t.Fatalf("count persisted revisions: %v", err)
	}
	if count != 2 {
		t.Fatalf("persisted revision count = %d, want 2", count)
	}
}

func TestCreateRevisionPersistsRealCompiledFrozenChain(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-revision-real-chain"
	clientID := "client-revision-real-chain"
	db, path := openDraftDB(t)
	transactor := storecore.NewTransactor(db)

	credentialID := "credential-" + nodeID
	if _, err := storecredentials.NewRepository(db, transactor).Create(ctx, controllercredentials.SSHCredential{
		ID:              credentialID,
		Name:            "revision-real-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-revision-test-ciphertext"),
	}); err != nil {
		t.Fatalf("credential Create() error = %v", err)
	}
	if _, err := storenodes.NewRepository(db, transactor).Create(ctx, controllernodes.Node{
		ID:           nodeID,
		Alias:        "revision-real-node",
		Host:         "127.0.0.1",
		SSHPort:      22,
		CredentialID: credentialID,
	}); err != nil {
		t.Fatalf("node Create() error = %v", err)
	}

	clientRepository := storeclients.NewRepository(db, transactor)
	if _, err := clientRepository.Create(ctx, controllerclients.GlobalClient{
		ID:                   clientID,
		Name:                 "revision-real-client",
		Email:                "revision-real-client@example.test",
		VLESSUUID:            "11111111-1111-4111-8111-111111111111",
		HY2Auth:              "revision-real-hy2-auth",
		XrayUserStatIdentity: "revision-real-stat@example.test",
	}); err != nil {
		t.Fatalf("client Create() error = %v", err)
	}
	if _, err := clientRepository.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID: nodeID, ClientID: clientID, InboundIDs: []string{"revision-vless"}, Enabled: true,
	}); err != nil {
		t.Fatalf("binding UpsertBinding() error = %v", err)
	}

	draftRepository := storedrafts.NewRepository(db, transactor)
	if _, err := draftRepository.GetOrCreate(ctx, nodeID); err != nil {
		t.Fatalf("Draft GetOrCreate() error = %v", err)
	}
	saved, err := draftRepository.Save(ctx, drafts.Draft{
		NodeID:   nodeID,
		Version:  23,
		Document: revisionRealDocument(),
	})
	if err != nil {
		t.Fatalf("Draft Save() error = %v", err)
	}

	frozen, err := drafts.NewPreviewService(transactor, draftRepository, clientRepository).CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatalf("CompileFrozen() error = %v", err)
	}
	if frozen.Draft.NodeID != nodeID || frozen.Draft.Version != saved.Version || frozen.Compiled.NodeID != nodeID || len(frozen.Clients) != 1 || len(frozen.Bindings) != 1 {
		t.Fatalf("CompileFrozen() chain shape = %#v, want one real Draft/client/binding and compiled node", frozen)
	}
	wantFrozen := cloneFrozen(t, frozen)

	sourceBeforeMutation := captureRevisionSourceState(t, db, nodeID, clientID)
	mutateRevisionSourceTables(t, db, frozen.Draft, clientID)
	sourceAtRevision := captureRevisionSourceState(t, db, nodeID, clientID)
	if reflect.DeepEqual(sourceBeforeMutation, sourceAtRevision) {
		t.Fatal("real Draft/client/binding source state did not change after the test mutation")
	}

	input := drafts.NodeRevision{
		RevisionID: "real-revision-1",
		Frozen:     frozen,
		CreatedAt:  time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	created, err := storedrafts.NewRepository(db, transactor).CreateRevision(ctx, input)
	if err != nil {
		t.Fatalf("CreateRevision() after CompileFrozen() error = %v", err)
	}
	if !reflect.DeepEqual(created.Frozen, wantFrozen) {
		t.Fatalf("created real Frozen = %#v, want same-call frozen value %#v", created.Frozen, wantFrozen)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close real-chain DB: %v", err)
	}
	reopened := openReopenedDraftDB(t, path)
	defer reopened.Close()
	if got := captureRevisionSourceState(t, reopened, nodeID, clientID); !reflect.DeepEqual(got, sourceAtRevision) {
		t.Fatalf("real source state after reopen = %#v, want unchanged post-mutation state %#v", got, sourceAtRevision)
	}

	var storedFrozen string
	if err := reopened.QueryRow(`SELECT frozen FROM node_revisions WHERE revision_id = ?`, input.RevisionID).Scan(&storedFrozen); err != nil {
		t.Fatalf("read real persisted Frozen: %v", err)
	}
	decodedFrozen, err := decodeFrozen(storedFrozen)
	if err != nil {
		t.Fatalf("decode real persisted Frozen: %v", err)
	}
	if !reflect.DeepEqual(decodedFrozen, wantFrozen) {
		t.Fatalf("reopened real Frozen = %#v, want original CompileFrozen value %#v", decodedFrozen, wantFrozen)
	}

	assertRealRevisionFailureLeavesState(t, reopened, nodeID, clientID, input, "duplicate", func(candidate *drafts.NodeRevision) {
		candidate.Frozen = cloneFrozen(t, candidate.Frozen)
		candidate.Frozen.Compiled.APIAddress = "127.0.0.1:19086"
	}, nil, nil)
	assertRealRevisionFailureLeavesState(t, reopened, nodeID, clientID, input, "encoding", func(candidate *drafts.NodeRevision) {
		candidate.RevisionID = "real-revision-encoding-failure"
		candidate.Frozen.Compiled.Config = map[string]any{"unsupported": func() {}}
	}, nil, nil)
	transactionCause := errors.New("forced real-chain commit failure")
	assertRealRevisionFailureLeavesState(t, reopened, nodeID, clientID, input, "transaction", func(candidate *drafts.NodeRevision) {
		candidate.RevisionID = "real-revision-transaction-failure"
	}, &revisionFailureRunner{db: reopened, mode: "commit", cause: transactionCause}, transactionCause)

	var revisionCount int
	if err := reopened.QueryRow(`SELECT COUNT(*) FROM node_revisions`).Scan(&revisionCount); err != nil {
		t.Fatalf("count real persisted revisions: %v", err)
	}
	if revisionCount != 1 {
		t.Fatalf("real persisted revision count = %d, want one successful revision", revisionCount)
	}
}

func TestCreateRevisionRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	repository := storedrafts.NewRepository(db, runner)
	base := revisionInput()
	cases := []struct {
		name   string
		mutate func(*drafts.NodeRevision)
	}{
		{name: "empty_revision_id", mutate: func(input *drafts.NodeRevision) { input.RevisionID = "" }},
		{name: "blank_revision_id", mutate: func(input *drafts.NodeRevision) { input.RevisionID = " revision-1" }},
		{name: "invalid_node_id", mutate: func(input *drafts.NodeRevision) { input.Frozen.Draft.NodeID = " node-1" }},
		{name: "non_positive_version", mutate: func(input *drafts.NodeRevision) { input.Frozen.Draft.Version = 0 }},
		{name: "compiled_node_mismatch", mutate: func(input *drafts.NodeRevision) { input.Frozen.Compiled.NodeID = "other-node" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := base
			tc.mutate(&candidate)
			got, err := repository.CreateRevision(context.Background(), candidate)
			assertRevisionError(t, err, derrors.CodeInvalid, "entity", candidate)
			if !reflect.DeepEqual(got, drafts.NodeRevision{}) {
				t.Fatalf("invalid result = %#v, want zero revision", got)
			}
		})
	}
	if runner.calls != 0 {
		t.Fatalf("invalid WithTx calls = %d, want 0", runner.calls)
	}
}

func TestCreateRevisionMapsTransactionFailuresAndPreservesCause(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	cases := []struct {
		name      string
		mode      string
		cause     error
		wantPhase string
	}{
		{name: "transaction", mode: "begin", cause: errors.New("forced transaction failure"), wantPhase: "transaction"},
		{name: "insert", mode: "insert", cause: sql.ErrTxDone, wantPhase: "insert"},
		{name: "commit", mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := revisionInput()
			input.RevisionID = "failure-" + tc.name
			runner := &revisionFailureRunner{db: db, mode: tc.mode, cause: tc.cause}
			got, err := storedrafts.NewRepository(db, runner).CreateRevision(context.Background(), input)
			assertRevisionError(t, err, storedrafts.CodeRevisionRepoCreateFailed, tc.wantPhase, input)
			if !errors.Is(err, tc.cause) {
				t.Fatalf("failure error = %v, want cause %v", err, tc.cause)
			}
			if !reflect.DeepEqual(got, drafts.NodeRevision{}) {
				t.Fatalf("failure result = %#v, want zero revision", got)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM node_revisions WHERE revision_id = ?`, input.RevisionID).Scan(&count); err != nil {
				t.Fatalf("observe failed revision row: %v", err)
			}
			if count != 0 {
				t.Fatalf("failed revision rows = %d, want 0", count)
			}
		})
	}
}

func assertRealRevisionFailureLeavesState(
	t *testing.T,
	db *sql.DB,
	nodeID, clientID string,
	input drafts.NodeRevision,
	kind string,
	mutate func(*drafts.NodeRevision),
	runner storedrafts.TxRunner,
	wantCause error,
) {
	t.Helper()
	beforeState := captureRevisionSourceState(t, db, nodeID, clientID)
	beforeRows := revisionRows(t, db)
	candidate := input
	mutate(&candidate)
	if runner == nil {
		runner = storecore.NewTransactor(db)
	}

	got, err := storedrafts.NewRepository(db, runner).CreateRevision(context.Background(), candidate)
	switch kind {
	case "duplicate":
		if !errors.Is(err, derrors.ErrConflict) {
			t.Fatalf("duplicate real CreateRevision() error = %v, want conflict", err)
		}
	case "encoding":
		assertRevisionError(t, err, storedrafts.CodeRevisionRepoCreateFailed, "encode", candidate)
	case "transaction":
		assertRevisionError(t, err, storedrafts.CodeRevisionRepoCreateFailed, "commit", candidate)
		if !errors.Is(err, wantCause) {
			t.Fatalf("transaction failure error = %v, want cause %v", err, wantCause)
		}
	default:
		t.Fatalf("unknown real revision failure kind %q", kind)
	}
	if !reflect.DeepEqual(got, drafts.NodeRevision{}) {
		t.Fatalf("%s result = %#v, want zero revision", kind, got)
	}
	if got := captureRevisionSourceState(t, db, nodeID, clientID); !reflect.DeepEqual(got, beforeState) {
		t.Fatalf("%s changed real source/snapshot state: got %#v, want %#v", kind, got, beforeState)
	}
	if got := revisionRows(t, db); !reflect.DeepEqual(got, beforeRows) {
		t.Fatalf("%s changed node_revisions rows: got %#v, want %#v", kind, got, beforeRows)
	}
}

type revisionSourceState struct {
	drafts    []string
	clients   []string
	bindings  []string
	nodes     []string
	snapshots []string
}

func captureRevisionSourceState(t *testing.T, db *sql.DB, nodeID, clientID string) revisionSourceState {
	t.Helper()
	return revisionSourceState{
		drafts: revisionQueryRows(t, db, `
SELECT node_id, draft_version, document, created_at, updated_at
FROM node_drafts
WHERE node_id = ?`, nodeID),
		clients: revisionQueryRows(t, db, `
SELECT id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at
FROM clients
WHERE id = ?`, clientID),
		bindings: revisionQueryRows(t, db, `
SELECT node_id, client_id, inbound_ids, enabled, created_at, updated_at
FROM node_client_bindings
WHERE node_id = ? AND client_id = ?`, nodeID, clientID),
		nodes: revisionQueryRows(t, db, `
SELECT id, alias, host, ssh_port, credential_id, created_at, updated_at
FROM nodes
WHERE id = ?`, nodeID),
		snapshots: revisionQueryRows(t, db, `
SELECT node_id, state, observed_at
FROM node_snapshots
WHERE node_id = ?`, nodeID),
	}
}

func revisionRows(t *testing.T, db *sql.DB) []string {
	t.Helper()
	return revisionQueryRows(t, db, `
SELECT revision_id, node_id, frozen, created_at
FROM node_revisions
ORDER BY revision_id`)
}

func revisionQueryRows(t *testing.T, db *sql.DB, query string, args ...any) []string {
	t.Helper()
	rows, err := db.Query(query, args...)
	if err != nil {
		t.Fatalf("query revision state: %v", err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatalf("revision state columns: %v", err)
	}
	result := make([]string, 0)
	for rows.Next() {
		raw := make([]any, len(columns))
		dest := make([]any, len(columns))
		for i := range raw {
			dest[i] = &raw[i]
		}
		if err := rows.Scan(dest...); err != nil {
			t.Fatalf("scan revision state: %v", err)
		}
		values := make([]any, len(raw))
		for i, value := range raw {
			if bytes, ok := value.([]byte); ok {
				values[i] = string(bytes)
				continue
			}
			values[i] = value
		}
		result = append(result, fmt.Sprintf("%#v", values))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate revision state: %v", err)
	}
	return result
}

func mutateRevisionSourceTables(t *testing.T, db *sql.DB, saved drafts.Draft, clientID string) {
	t.Helper()
	mutatedDocument := saved.Document
	mutatedDocument.Core.APIAddress = "127.0.0.1:19086"
	encodedDocument, err := json.Marshal(mutatedDocument)
	if err != nil {
		t.Fatalf("marshal mutated real Draft: %v", err)
	}
	if _, err := db.Exec(`
UPDATE node_drafts
SET draft_version = ?, document = ?, updated_at = ?
WHERE node_id = ?`, saved.Version+1, string(encodedDocument), "2026-09-20T02:03:04Z", saved.NodeID); err != nil {
		t.Fatalf("mutate real Draft: %v", err)
	}
	if _, err := db.Exec(`
UPDATE clients
SET name = ?, email = ?, vless_uuid = ?, hy2_auth = ?, xray_user_stat_identity = ?, updated_at = ?
WHERE id = ?`,
		"revision-real-client-mutated",
		"revision-real-client-mutated@example.test",
		"99999999-9999-4999-8999-999999999999",
		"revision-real-hy2-auth-mutated",
		"revision-real-stat-mutated@example.test",
		"2026-09-20T02:03:04Z",
		clientID,
	); err != nil {
		t.Fatalf("mutate real client: %v", err)
	}
	if _, err := db.Exec(`
UPDATE node_client_bindings
SET enabled = ?, updated_at = ?
WHERE node_id = ? AND client_id = ?`, 0, "2026-09-20T02:03:04Z", saved.NodeID, clientID); err != nil {
		t.Fatalf("mutate real binding: %v", err)
	}
}

func revisionRealDocument() drafts.Document {
	return drafts.Document{
		SchemaVersion: drafts.DocumentSchemaVersion,
		Inbounds: []drafts.InboundConfig{{
			ID:                "revision-vless",
			Tag:               "revision-vless",
			Protocol:          ir.ProtocolVLESS,
			Listen:            "127.0.0.1",
			Port:              12001,
			DefaultOutboundID: "revision-direct",
			ProtocolConfig:    json.RawMessage(`{"decryption":"none"}`),
			Transport:         transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
			Security:          security.SecurityConfig{Kind: security.KindNone},
		}},
		Outbounds: []drafts.OutboundConfig{{
			OutboundConfig: ir.OutboundConfig{
				ID:       "revision-direct",
				Tag:      "revision-direct",
				Protocol: ir.ProtocolFreedom,
			},
			Freedom: outbound.FreedomConfig{},
		}},
		Core: drafts.CoreMetadata{
			CoreType:      "xray",
			TargetVersion: "26.7.28",
			APIAddress:    "127.0.0.1:19085",
		},
		RawPatch: drafts.RawPatch{
			Present: true,
			Value:   json.RawMessage(`{"log":{"loglevel":"warning"},"real_chain":true}`),
		},
	}
}

func revisionInput() drafts.NodeRevision {
	nodeID := "node-revision"
	return drafts.NodeRevision{
		RevisionID: "revision-1",
		Frozen: drafts.FrozenCompilation{
			Draft: drafts.Draft{
				NodeID:    nodeID,
				Version:   7,
				Document:  seededDocument(),
				CreatedAt: time.Date(2026, 9, 20, 1, 2, 3, 4, time.UTC),
				UpdatedAt: time.Date(2026, 9, 20, 5, 6, 7, 8, time.UTC),
			},
			Bindings: []controllerclients.NodeClientBinding{{
				NodeID: nodeID, ClientID: "client-1", InboundIDs: []string{"in-seeded"}, Enabled: true,
				CreatedAt: time.Date(2026, 9, 20, 1, 2, 3, 4, time.UTC), UpdatedAt: time.Date(2026, 9, 20, 5, 6, 7, 8, time.UTC),
			}},
			Clients: []controllerclients.GlobalClient{{
				ID: "client-1", Name: "revision-client", Email: "client@example.test", VLESSUUID: "vless-secret", HY2Auth: "hy2-secret", XrayUserStatIdentity: "stat-secret",
				CreatedAt: time.Date(2026, 9, 20, 1, 2, 3, 4, time.UTC), UpdatedAt: time.Date(2026, 9, 20, 5, 6, 7, 8, time.UTC),
			}},
			Compiled: compiler.CompiledNode{
				NodeID: nodeID, CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:10085",
				Config: map[string]any{
					"large":  json.Number("90071992547409931234567890"),
					"nested": map[string]any{"exact": json.Number("90071992547409931234567891")},
				},
				JSON:               []byte(`{"large":90071992547409931234567890}`),
				ClientIdentities:   []compiler.ClientIdentity{{ClientID: "client-1", CoreEmail: "client@example.test"}},
				InboundBindings:    []compiler.InboundBinding{{InboundID: "in-seeded", Tag: "in-seeded-tag", Protocol: "vless", ClientIDs: []string{"client-1"}}},
				OutboundIdentities: []compiler.OutboundIdentity{{OutboundID: "out-seeded", Tag: "out-seeded-tag", Protocol: "freedom"}},
				Warnings:           []ir.Warning{{Code: "warning.test", Message: "retained", ObjectID: "in-seeded", Path: "/inbounds/0"}},
				Validation:         ir.ValidationReport{Valid: true, Findings: []ir.Validation{{Severity: ir.SeverityWarning, Code: "validation.test", Message: "retained", ObjectID: "in-seeded", ObjectType: "inbound", Path: "/inbounds/0"}}},
				Trace:              compiler.TraceMap{"inbound": {"in-seeded": {"/inbounds/0"}}},
			},
		},
		CreatedAt: time.Date(2000, 1, 1, 0, 0, 0, 0, time.FixedZone("caller", 3600)),
	}
}

func cloneFrozen(t *testing.T, input drafts.FrozenCompilation) drafts.FrozenCompilation {
	t.Helper()
	encoded, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("json.Marshal(frozen) error = %v", err)
	}
	decoded, err := decodeFrozen(string(encoded))
	if err != nil {
		t.Fatalf("decode cloned frozen value: %v", err)
	}
	return decoded
}

func decodeFrozen(raw string) (drafts.FrozenCompilation, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var frozen drafts.FrozenCompilation
	if err := decoder.Decode(&frozen); err != nil {
		return drafts.FrozenCompilation{}, err
	}
	return frozen, nil
}

func assertRevisionError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, input drafts.NodeRevision) {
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
	if domainErr.Op != "storedrafts.Repository.CreateRevision" {
		t.Fatalf("domain op = %q, want storedrafts.Repository.CreateRevision", domainErr.Op)
	}
	context := make(map[string]string, len(domainErr.Context))
	for _, pair := range domainErr.Context {
		context[pair.Key] = pair.Value
	}
	if context["event"] != storedrafts.EventRevisionRepoCreate || context["phase"] != wantPhase || context["revision_id"] != input.RevisionID || context["node_id"] != input.Frozen.Draft.NodeID {
		t.Fatalf("domain context = %#v, want event/phase/opaque IDs", context)
	}
	if strings.Contains(err.Error(), "vless-secret") || strings.Contains(err.Error(), "hy2-secret") || strings.Contains(err.Error(), "stat-secret") {
		t.Fatalf("revision error leaks source identity: %v", err)
	}
}

type revisionFailureRunner struct {
	db    *sql.DB
	mode  string
	cause error
}

func (r *revisionFailureRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	if r.mode == "begin" {
		return r.cause
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if r.mode == "insert" {
		_ = tx.Rollback()
		return fn(tx)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	_ = tx.Rollback()
	return r.cause
}
