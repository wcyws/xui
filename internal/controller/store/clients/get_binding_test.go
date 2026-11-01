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
)

func TestGetBindingUsesCurrentCallerTransactionAndSixFieldDecoder(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	seedBindingReferences(t, db, "node-exact", "client-exact")
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()
	initial, err := repo.UpsertBinding(ctx, client.NodeClientBinding{NodeID: "node-exact", ClientID: "client-exact", InboundIDs: []string{"retired", "raw", "raw"}, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	// A nil standalone DB must not prevent the Tx reader seeing an uncommitted edit.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "UPDATE node_client_bindings SET enabled=0 WHERE node_id=? AND client_id=?", initial.NodeID, initial.ClientID); err != nil {
		t.Fatal(err)
	}
	got, err := storeclients.NewRepository(nil, nil).GetBindingTx(ctx, tx, initial.NodeID, initial.ClientID)
	initial.Enabled = false
	if err != nil || !reflect.DeepEqual(got, initial) {
		t.Fatalf("Tx read: %#v %v, want %#v", got, err, initial)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	initial.Enabled = true
	got, err = storeclients.NewRepository(db, nil).GetBinding(ctx, initial.NodeID, initial.ClientID)
	if err != nil || !reflect.DeepEqual(got, initial) {
		t.Fatalf("direct read: %#v %v", got, err)
	}
	got, err = repo.GetBinding(ctx, initial.NodeID, "missing")
	if !errors.Is(err, sql.ErrNoRows) || !errors.Is(err, derrors.ErrNotFound) || !reflect.DeepEqual(got, client.NodeClientBinding{}) {
		t.Fatalf("missing: %#v %v", got, err)
	}
	if _, err := db.Exec("UPDATE node_client_bindings SET inbound_ids='invalid-json'"); err != nil {
		t.Fatal(err)
	}
	got, err = repo.GetBinding(ctx, initial.NodeID, initial.ClientID)
	if err == nil || !reflect.DeepEqual(got, client.NodeClientBinding{}) {
		t.Fatalf("corrupt read: %#v %v", got, err)
	}
}
