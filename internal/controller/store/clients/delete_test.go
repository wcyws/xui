package clients_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	"modernc.org/sqlite"
)

func TestClientDeleteStandaloneAndCallerOwnedTransaction(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	seedBindingReferences(t, db, "node", "target")
	if _, err := repo.UpsertBinding(ctx, client.NodeClientBinding{NodeID: "node", ClientID: "target", InboundIDs: []string{}, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	// No repository DB or runner exists: only this caller's transaction is used.
	txRepo := storeclients.NewRepository(nil, nil)
	if err := txRepo.DeleteTx(ctx, tx, "target"); err != nil {
		t.Fatal(err)
	}
	if _, err := txRepo.GetTx(ctx, tx, "target"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("Tx identity survived deletion")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, "target"); err != nil {
		t.Fatal("DeleteTx ended owner transaction")
	}
	if bindings, err := repo.ListBindingsByClient(ctx, "target"); err != nil || len(bindings) != 1 {
		t.Fatal("owner rollback did not restore bindings")
	}
	if err := repo.Delete(ctx, "target"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, "target"); !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("standalone missing result/cause lost")
	}
}

type deferredDeleteCommitFailure struct{ db *sql.DB }

func (r deferredDeleteCommitFailure) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	return storecore.NewTransactor(r.db).WithTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `PRAGMA defer_foreign_keys = ON`); err != nil {
			return err
		}
		if err := fn(tx); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO node_client_bindings VALUES ('missing-node', 'commit-target', '[]', 0, '2026-10-04T00:00:00Z', '2026-10-04T00:00:00Z')`)
		return err
	})
}

func TestClientDeleteCommitFailureReturnsZeroAndPreservesState(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	ctx := context.Background()
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	seedBindingReferences(t, db, "node", "commit-target")
	if _, err := repo.UpsertBinding(ctx, client.NodeClientBinding{NodeID: "node", ClientID: "commit-target", InboundIDs: []string{}, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	before, err := repo.Get(ctx, "commit-target")
	if err != nil {
		t.Fatal(err)
	}
	bindings, err := repo.ListBindingsByClient(ctx, before.ID)
	if err != nil {
		t.Fatal(err)
	}
	report, err := client.NewClientDeleter(deferredDeleteCommitFailure{db}, repo).DeleteClient(ctx, before.ID)
	var cause *sqlite.Error
	if !errors.As(err, &cause) || !reflect.DeepEqual(report, client.DeleteReport{}) {
		t.Fatal("failed commit returned success/report or lost SQL cause")
	}
	after, err := repo.Get(ctx, before.ID)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("commit failure removed identity")
	}
	afterBindings, err := repo.ListBindingsByClient(ctx, before.ID)
	if err != nil || !reflect.DeepEqual(bindings, afterBindings) {
		t.Fatal("commit failure changed bindings")
	}
}
