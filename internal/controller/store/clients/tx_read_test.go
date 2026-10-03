package clients_test

import (
	"context"
	"database/sql"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
)

func TestRepositoryTxReadsUncommittedClientAndBindingsAndPreservesDirectReads(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	db.SetMaxOpenConns(1)

	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("BeginTx() error = %v", err)
	}
	defer tx.Rollback()

	const (
		nodeID   = "node-tx-read"
		clientID = "client-tx-read"
	)
	for _, statement := range []struct {
		query string
		args  []any
	}{
		{
			query: `INSERT INTO ssh_credentials (id, name, kind, username, encrypted_secret, created_at, updated_at)
VALUES (?, ?, 'password', ?, ?, ?, ?)`,
			args: []any{
				nodeID + "-credential",
				"tx-read-credential",
				"tx-read-user",
				[]byte("tx-read-secret"),
				"2026-08-29T00:00:00Z",
				"2026-08-29T00:00:00Z",
			},
		},
		{
			query: `INSERT INTO nodes (id, alias, host, ssh_port, credential_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
			args: []any{
				nodeID,
				"tx-read-node",
				"tx-read.example.com",
				22,
				nodeID + "-credential",
				"2026-08-29T00:00:00Z",
				"2026-08-29T00:00:00Z",
			},
		},
		{
			query: `INSERT INTO clients (id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			args: []any{
				clientID,
				"Tx Read Client",
				"tx-read@example.com",
				"tx-read-vless",
				"tx-read-hy2",
				"tx-read-stat",
				"2026-08-29T00:00:00Z",
				"2026-08-29T00:00:01Z",
			},
		},
		{
			query: `INSERT INTO node_client_bindings (node_id, client_id, inbound_ids, enabled, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)`,
			args: []any{
				nodeID,
				clientID,
				`["inbound/tx-read", "inbound,二"]`,
				0,
				"2026-08-29T00:00:02Z",
				"2026-08-29T00:00:03Z",
			},
		},
	} {
		if _, err := tx.ExecContext(ctx, statement.query, statement.args...); err != nil {
			t.Fatalf("uncommitted seed %q: %v", statement.query, err)
		}
	}

	// A nil repository database makes accidental fallback to r.db observable;
	// both reads must use only the uncommitted transaction.
	txRepo := storeclients.NewRepository(nil, nil)
	gotClient, err := txRepo.GetTx(ctx, tx, clientID)
	if err != nil {
		t.Fatalf("GetTx() error = %v", err)
	}
	wantClient := client.GlobalClient{
		ID:                   clientID,
		Name:                 "Tx Read Client",
		Email:                "tx-read@example.com",
		VLESSUUID:            "tx-read-vless",
		HY2Auth:              "tx-read-hy2",
		XrayUserStatIdentity: "tx-read-stat",
		CreatedAt:            mustParseTxReadTime(t, "2026-08-29T00:00:00Z"),
		UpdatedAt:            mustParseTxReadTime(t, "2026-08-29T00:00:01Z"),
	}
	if !reflect.DeepEqual(gotClient, wantClient) {
		t.Fatalf("GetTx() = %#v, want %#v", gotClient, wantClient)
	}

	gotBindings, err := txRepo.ListBindingsByNodeTx(ctx, tx, nodeID)
	if err != nil {
		t.Fatalf("ListBindingsByNodeTx() error = %v", err)
	}
	wantBindings := []client.NodeClientBinding{{
		NodeID:     nodeID,
		ClientID:   clientID,
		InboundIDs: []string{"inbound/tx-read", "inbound,二"},
		Enabled:    false,
		CreatedAt:  mustParseTxReadTime(t, "2026-08-29T00:00:02Z"),
		UpdatedAt:  mustParseTxReadTime(t, "2026-08-29T00:00:03Z"),
	}}
	if !reflect.DeepEqual(gotBindings, wantBindings) {
		t.Fatalf("ListBindingsByNodeTx() = %#v, want %#v", gotBindings, wantBindings)
	}

	gotByClient, err := txRepo.ListBindingsByClientTx(ctx, tx, clientID)
	if err != nil || !reflect.DeepEqual(gotByClient, wantBindings) {
		t.Fatal("ListBindingsByClientTx did not read complete uncommitted disabled binding")
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit() error = %v", err)
	}
	completedClient, err := txRepo.GetTx(ctx, tx, clientID)
	assertClientGetError(t, err, storeclients.CodeClientRepoGetFailed, "query", clientID, sql.ErrTxDone)
	if !reflect.DeepEqual(completedClient, client.GlobalClient{}) {
		t.Fatalf("completed GetTx() = %#v, want zero client", completedClient)
	}
	completedBindings, err := txRepo.ListBindingsByNodeTx(ctx, tx, nodeID)
	assertListBindingsByNodeError(t, err, storeclients.CodeClientRepoListBindingsByNodeFailed, "node_lookup", nodeID, sql.ErrTxDone)
	if completedBindings != nil {
		t.Fatalf("completed ListBindingsByNodeTx() = %#v, want nil", completedBindings)
	}

	directRepo := storeclients.NewRepository(db, nil)
	if got, err := directRepo.Get(ctx, clientID); err != nil || !reflect.DeepEqual(got, wantClient) {
		t.Fatalf("direct Get() = %#v, %v; want %#v, nil", got, err, wantClient)
	}
	if got, err := directRepo.ListBindingsByNode(ctx, nodeID); err != nil || !reflect.DeepEqual(got, wantBindings) {
		t.Fatalf("direct ListBindingsByNode() = %#v, %v; want %#v, nil", got, err, wantBindings)
	}
}

func TestRepositoryGetTxPreservesNotFoundAndFailureZeroValue(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("BeginTx() error = %v", err)
	}
	defer tx.Rollback()

	ctx := context.Background()
	repo := storeclients.NewRepository(nil, nil)
	nilTxClient, err := storeclients.NewRepository(db, nil).GetTx(ctx, nil, "client-tx-nil")
	assertClientGetError(t, err, derrors.CodeUnavailable, "dependencies", "client-tx-nil", nil)
	if !reflect.DeepEqual(nilTxClient, client.GlobalClient{}) {
		t.Fatalf("nil-tx GetTx() = %#v, want zero client", nilTxClient)
	}
	missing, err := repo.GetTx(ctx, tx, "client-tx-missing")
	assertClientGetError(t, err, derrors.CodeNotFound, "lookup", "client-tx-missing", sql.ErrNoRows)
	if !reflect.DeepEqual(missing, client.GlobalClient{}) {
		t.Fatalf("missing GetTx() = %#v, want zero client", missing)
	}

	const clientID = "client-tx-invalid-time"
	if _, err := tx.ExecContext(ctx, `INSERT INTO clients
(id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		clientID,
		"Invalid Time",
		"invalid-time@example.com",
		"invalid-time-vless",
		"invalid-time-hy2",
		"invalid-time-stat",
		"not-a-timestamp",
		"2026-08-29T00:00:00Z",
	); err != nil {
		t.Fatalf("invalid-time seed: %v", err)
	}
	failed, err := repo.GetTx(ctx, tx, clientID)
	assertClientGetError(t, err, storeclients.CodeClientRepoGetFailed, "parse_created_at", clientID, nil)
	if !reflect.DeepEqual(failed, client.GlobalClient{}) {
		t.Fatalf("failed GetTx() = %#v, want zero client", failed)
	}
}

func TestRepositoryListBindingsByNodeTxPreservesNotFoundAndNoPartialResult(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	const nodeID = "node-tx-list"
	seedBindingNode(t, db, nodeID)
	seedBindingClient(t, db, "client-tx-list-alpha")
	seedBindingClient(t, db, "client-tx-list-zulu")

	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("BeginTx() error = %v", err)
	}
	defer tx.Rollback()
	ctx := context.Background()
	repo := storeclients.NewRepository(nil, nil)
	nilTxBindings, err := storeclients.NewRepository(db, nil).ListBindingsByNodeTx(ctx, nil, "node-tx-list-nil")
	assertListBindingsByNodeError(t, err, derrors.CodeUnavailable, "dependencies", "node-tx-list-nil", nil)
	if nilTxBindings != nil {
		t.Fatalf("nil-tx ListBindingsByNodeTx() = %#v, want nil", nilTxBindings)
	}

	missing, err := repo.ListBindingsByNodeTx(ctx, tx, "node-tx-list-missing")
	assertListBindingsByNodeError(t, err, derrors.CodeNotFound, "lookup", "node-tx-list-missing", sql.ErrNoRows)
	if missing != nil {
		t.Fatalf("missing ListBindingsByNodeTx() = %#v, want nil", missing)
	}

	for _, statement := range []struct {
		clientID string
		enabled  int
		inbound  string
	}{
		{clientID: "client-tx-list-alpha", enabled: 1, inbound: `["inbound/alpha"]`},
		{clientID: "client-tx-list-zulu", enabled: 1, inbound: `not-json`},
	} {
		if _, err := tx.ExecContext(ctx, `INSERT INTO node_client_bindings
(node_id, client_id, inbound_ids, enabled, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)`,
			nodeID,
			statement.clientID,
			statement.inbound,
			statement.enabled,
			"2026-08-29T00:00:00Z",
			"2026-08-29T00:00:00Z",
		); err != nil {
			t.Fatalf("binding seed %q: %v", statement.clientID, err)
		}
	}

	got, err := repo.ListBindingsByNodeTx(ctx, tx, nodeID)
	assertListBindingsByNodeError(t, err, storeclients.CodeClientRepoListBindingsByNodeFailed, "decode", nodeID, nil)
	if got != nil {
		t.Fatalf("failed ListBindingsByNodeTx() = %#v, want nil", got)
	}
}

func mustParseTxReadTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		t.Fatalf("parse tx-read time %q: %v", value, err)
	}
	return parsed.UTC()
}
