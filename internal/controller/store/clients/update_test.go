package clients_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	client "github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	"modernc.org/sqlite"
)

func textPointer(s string) *string { return &s }

func TestClientUpdatePersistsFourFieldsPartialAndAllBindingsAfterReopen(t *testing.T) {
	db, path := openClientDB(t)
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	tx := storecore.NewTransactor(db)
	repo := storeclients.NewRepository(db, tx)
	seedBindingClient(t, db, "identity-1")
	before, err := repo.Get(ctx, "identity-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"node-z", "node-a"} {
		seedBindingNode(t, db, n)
		if _, err := repo.UpsertBinding(ctx, client.NodeClientBinding{NodeID: n, ClientID: before.ID, InboundIDs: []string{"inbound-1"}, Enabled: n == "node-a"}); err != nil {
			t.Fatal(err)
		}
	}
	bindings, err := repo.ListBindingsByClient(ctx, before.ID)
	if err != nil {
		t.Fatal(err)
	}
	updater := client.NewClientUpdater(tx, repo)
	saved, err := updater.UpdateClient(ctx, before.ID, client.ClientPatch{Name: textPointer("Updated identity"), Email: textPointer("updated@example.com"), VLESSUUID: textPointer("updated-vless"), HY2Auth: textPointer("updated-hy2")})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved.AffectedNodeIDs, []string{"node-a", "node-z"}) {
		t.Fatal("all bindings were not returned in node order")
	}
	if saved.Client.Name != "Updated identity" || saved.Client.Email != "updated@example.com" || saved.Client.VLESSUUID != "updated-vless" || saved.Client.HY2Auth != "updated-hy2" {
		t.Fatal("four mutable fields did not persist")
	}
	if saved.Client.ID != before.ID || saved.Client.XrayUserStatIdentity != before.XrayUserStatIdentity || !saved.Client.CreatedAt.Equal(before.CreatedAt) || !saved.Client.UpdatedAt.After(before.UpdatedAt) || saved.Client.UpdatedAt.Location() != time.UTC {
		t.Fatal("stable fields or repository timestamp changed incorrectly")
	}
	partial, err := updater.UpdateClient(ctx, before.ID, client.ClientPatch{Name: textPointer("Partial identity")})
	if err != nil {
		t.Fatal(err)
	}
	if partial.Client.Email != saved.Client.Email || partial.Client.VLESSUUID != saved.Client.VLESSUUID || partial.Client.HY2Auth != saved.Client.HY2Auth {
		t.Fatal("omitted fields were changed")
	}
	after, err := repo.ListBindingsByClient(ctx, before.ID)
	if err != nil || !reflect.DeepEqual(after, bindings) {
		t.Fatal("identity save changed bindings")
	}
	list, err := repo.List(ctx, client.ClientFilter{})
	if err != nil || len(list) != 1 || !reflect.DeepEqual(list[0], partial.Client) {
		t.Fatal("list did not read committed identity")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	read, err := storeclients.NewRepository(reopened, nil).Get(ctx, before.ID)
	if err != nil || !reflect.DeepEqual(read, partial.Client) {
		t.Fatal("reopened database did not preserve identity")
	}
}

func TestClientUpdateConflictAndBindingDecodeFailureRollback(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	ctx := context.Background()
	tx := storecore.NewTransactor(db)
	repo := storeclients.NewRepository(db, tx)
	seedBindingClient(t, db, "target")
	seedBindingClient(t, db, "other")
	before, err := repo.Get(ctx, "target")
	if err != nil {
		t.Fatal(err)
	}
	updater := client.NewClientUpdater(tx, repo)
	for _, patch := range []client.ClientPatch{{Name: textPointer("Must rollback"), VLESSUUID: textPointer("other-vless")}, {Email: textPointer("changed@example.com"), HY2Auth: textPointer("other-hy2")}} {
		got, err := updater.UpdateClient(ctx, before.ID, patch)
		var cause *sqlite.Error
		if !errors.Is(err, derrors.ErrConflict) || !errors.As(err, &cause) || !reflect.DeepEqual(got, client.ClientUpdate{}) {
			t.Fatal("conflict did not preserve SQLite cause and zero result")
		}
		read, err := repo.Get(ctx, before.ID)
		if err != nil || !reflect.DeepEqual(read, before) {
			t.Fatal("conflict changed stored identity")
		}
	}
	seedBindingNode(t, db, "node-corrupt")
	if _, err := db.Exec(`INSERT INTO node_client_bindings VALUES (?, ?, ?, ?, ?, ?)`, "node-corrupt", before.ID, `not-json`, 0, "2026-08-29T00:00:00Z", "2026-08-29T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	got, err := updater.UpdateClient(ctx, before.ID, client.ClientPatch{Name: textPointer("Must rollback")})
	if err == nil || errors.Unwrap(err) == nil || !reflect.DeepEqual(got, client.ClientUpdate{}) {
		t.Fatal("binding read failure returned partial success")
	}
	read, err := repo.Get(ctx, before.ID)
	if err != nil || !reflect.DeepEqual(read, before) {
		t.Fatal("binding read failure committed identity")
	}
}

func TestRepositoryUpdateStableFieldsCallerOwnedTxAndNotFound(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	seedBindingClient(t, db, "standalone")
	before, err := repo.Get(ctx, "standalone")
	if err != nil {
		t.Fatal(err)
	}
	input := before
	input.Name = "Standalone update"
	input.XrayUserStatIdentity = "ignored"
	input.CreatedAt = time.Unix(1, 0)
	input.UpdatedAt = time.Unix(2, 0)
	saved, err := repo.Update(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if saved.XrayUserStatIdentity != before.XrayUserStatIdentity || !saved.CreatedAt.Equal(before.CreatedAt) || !saved.UpdatedAt.After(input.UpdatedAt) {
		t.Fatal("caller changed stable fields or timestamps")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	input.Name = "Uncommitted update"
	txRepo := storeclients.NewRepository(nil, nil)
	if _, err := txRepo.UpdateTx(ctx, tx, input); err != nil {
		t.Fatal(err)
	}
	current, err := txRepo.GetTx(ctx, tx, input.ID)
	if err != nil || current.Name != input.Name {
		t.Fatal("UpdateTx did not use supplied transaction")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	current, err = repo.Get(ctx, input.ID)
	if err != nil || current.Name != saved.Name {
		t.Fatal("UpdateTx ended caller-owned transaction")
	}
	input.ID = "missing"
	got, err := repo.Update(ctx, input)
	if !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) || !reflect.DeepEqual(got, client.GlobalClient{}) {
		t.Fatal("update of missing client was not NotFound with cause")
	}
	empty, err := client.NewClientUpdater(storecore.NewTransactor(db), repo).UpdateClient(ctx, before.ID, client.ClientPatch{Name: textPointer("No bindings")})
	if err != nil || empty.AffectedNodeIDs == nil || len(empty.AffectedNodeIDs) != 0 {
		t.Fatal("existing client empty binding result was not a nonnil slice")
	}
}

// The real SQLite commit fails on a deferred foreign key after the service has
// finished its update/readback. This proves a computed result is not delivered
// before the transaction actually commits.
type deferredUpdateCommitFailure struct {
	db       *sql.DB
	clientID string
}

func (r deferredUpdateCommitFailure) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	return storecore.NewTransactor(r.db).WithTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `PRAGMA defer_foreign_keys = ON`); err != nil {
			return err
		}
		if err := fn(tx); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO node_client_bindings VALUES (?, ?, ?, ?, ?, ?)`, "missing-node", r.clientID, `[]`, 0, "2026-08-29T00:00:00Z", "2026-08-29T00:00:00Z")
		return err
	})
}

func TestClientUpdateRealCommitFailureReturnsZeroAndPreservesIdentity(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	ctx := context.Background()
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	seedBindingClient(t, db, "commit-target")
	before, err := repo.Get(ctx, "commit-target")
	if err != nil {
		t.Fatal(err)
	}
	runner := deferredUpdateCommitFailure{db: db, clientID: before.ID}
	got, err := client.NewClientUpdater(runner, repo).UpdateClient(ctx, before.ID, client.ClientPatch{Name: textPointer("Uncommitted name")})
	var cause *sqlite.Error
	if !errors.As(err, &cause) || !reflect.DeepEqual(got, client.ClientUpdate{}) {
		t.Fatal("failed real commit lost cause or returned success data")
	}
	read, err := repo.Get(ctx, before.ID)
	if err != nil || !reflect.DeepEqual(read, before) {
		t.Fatal("failed real commit persisted identity")
	}
}
