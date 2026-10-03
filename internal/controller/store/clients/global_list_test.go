package clients_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	client "github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

func TestGlobalListEmptyOrderedEightFieldsAndReopen(t *testing.T) {
	db, path := openClientDB(t)
	ctx := context.Background()
	reader := storeclients.NewRepository(db, nil)
	empty, err := reader.List(ctx, client.ClientFilter{})
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty list = %#v, %v", empty, err)
	}
	creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
	for _, id := range []string{"zulu", "alpha"} {
		_, err := creator.Create(ctx, client.GlobalClient{ID: id, Name: "name " + id, Email: id + "@example.com", VLESSUUID: "vless-" + id, HY2Auth: "hy2-" + id, XrayUserStatIdentity: "stat-" + id})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE clients SET created_at = ?, updated_at = ? WHERE id = ?`, "2026-10-04T08:00:00.123456789+08:00", "2026-10-04T08:01:00.987654321+08:00", id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := reader.List(ctx, client.ClientFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "alpha" || got[1].ID != "zulu" {
		t.Fatalf("list order = %#v", got)
	}
	for _, item := range got {
		exact, err := reader.Get(ctx, item.ID)
		if err != nil || !reflect.DeepEqual(item, exact) {
			t.Fatalf("list != Get: %#v / %#v, %v", item, exact, err)
		}
		if item.CreatedAt.Location() != time.UTC || item.UpdatedAt.Location() != time.UTC {
			t.Fatal("list times must be UTC")
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	after, err := storeclients.NewRepository(reopened, nil).List(ctx, client.ClientFilter{})
	if err != nil || !reflect.DeepEqual(got, after) {
		t.Fatalf("reopen list = %#v, %v", after, err)
	}
}

func TestGlobalListFailureReturnsNoPartialAndPreservesCause(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	reader := storeclients.NewRepository(db, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := reader.List(ctx, client.ClientFilter{})
	if got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled list = %#v, %v", got, err)
	}
	// A valid first row followed by corrupt stored time must not leak partial data.
	creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
	for _, id := range []string{"alpha", "zulu"} {
		if _, err := creator.Create(context.Background(), client.GlobalClient{ID: id, Name: id, Email: id, VLESSUUID: id, HY2Auth: id, XrayUserStatIdentity: id}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`UPDATE clients SET updated_at = 'bad-time' WHERE id = 'zulu'`); err != nil {
		t.Fatal(err)
	}
	got, err = reader.List(context.Background(), client.ClientFilter{})
	var parseErr *time.ParseError
	if got != nil || !errors.As(err, &parseErr) {
		t.Fatalf("corrupt list = %#v, %v", got, err)
	}
}
