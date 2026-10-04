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

func TestDeleteBindingExactPersistenceAndFailure(t *testing.T) {
	db, path := openClientDB(t)
	defer db.Close()
	ctx := context.Background()
	seedBindingReferences(t, db, "node-a", "client-a")
	seedBindingNode(t, db, "node-b")
	seedBindingClient(t, db, "client-b")
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	for _, binding := range []client.NodeClientBinding{
		{NodeID: "node-a", ClientID: "client-a", InboundIDs: []string{}, Enabled: false},
		{NodeID: "node-b", ClientID: "client-a", InboundIDs: []string{"inbound"}, Enabled: true},
		{NodeID: "node-a", ClientID: "client-b", InboundIDs: []string{}, Enabled: true},
	} {
		if _, err := repo.UpsertBinding(ctx, binding); err != nil {
			t.Fatal(err)
		}
	}
	identity, err := repo.Get(ctx, "client-a")
	if err != nil {
		t.Fatal(err)
	}
	retained, err := repo.ListBindingsByNode(ctx, "node-b")
	if err != nil {
		t.Fatal(err)
	}
	// Direct deletion needs the same DB only, never a transaction runner.
	direct := storeclients.NewRepository(db, nil)
	for _, pair := range [][2]string{{"missing", "client-a"}, {"node-a", "missing"}, {" node-a", "client-a"}} {
		if err := direct.DeleteBinding(ctx, pair[0], pair[1]); !errors.Is(err, sql.ErrNoRows) || !errors.Is(err, derrors.ErrNotFound) {
			t.Fatal("wrong exact target was not NotFound")
		}
	}
	if err := direct.DeleteBinding(ctx, "node-a", "client-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := deleteBindingRow(db, "node-a", "client-a"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("disabled/empty binding survived")
	}
	if got, err := repo.Get(ctx, "client-a"); err != nil || !reflect.DeepEqual(identity, got) {
		t.Fatal("global identity changed")
	}
	if got, err := repo.ListBindingsByNode(ctx, "node-b"); err != nil || !reflect.DeepEqual(retained, got) {
		t.Fatal("other node changed")
	}
	if _, err := deleteBindingRow(db, "node-a", "client-b"); err != nil {
		t.Fatal("other client changed")
	}
	if err := direct.DeleteBinding(ctx, "node-a", "client-a"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("missing result lost cause")
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_binding_delete BEFORE DELETE ON node_client_bindings BEGIN SELECT RAISE(ABORT, 'fixture-abort'); END`); err != nil {
		t.Fatal(err)
	}
	report, err := client.NewClientUnassigner(direct).UnassignClientFromNode(ctx, "node-b", "client-a")
	var cause *sqlite.Error
	if !errors.As(err, &cause) || !reflect.DeepEqual(report, client.DeleteReport{}) {
		t.Fatal("SQL failure lost cause or reported success")
	}
	if got, err := repo.ListBindingsByNode(ctx, "node-b"); err != nil || !reflect.DeepEqual(retained, got) {
		t.Fatal("SQL failure changed binding")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	repo = storeclients.NewRepository(reopened, nil)
	if _, err := deleteBindingRow(reopened, "node-a", "client-a"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("deletion did not persist")
	}
	if got, err := repo.Get(ctx, "client-a"); err != nil || !reflect.DeepEqual(identity, got) {
		t.Fatal("identity not preserved after reopen")
	}
	if got, err := repo.ListBindingsByNode(ctx, "node-b"); err != nil || !reflect.DeepEqual(retained, got) {
		t.Fatal("retained binding not preserved after reopen")
	}
	t.Log("disabled/empty exact binding deleted; wrong keys and SQL failure preserved state; same DB reopen consistent")
}

func deleteBindingRow(db *sql.DB, nodeID, clientID string) (int, error) {
	var exists int
	err := db.QueryRow(`SELECT 1 FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, nodeID, clientID).Scan(&exists)
	return exists, err
}
