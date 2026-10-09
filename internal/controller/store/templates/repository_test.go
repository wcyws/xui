package templates_test

import (
	"context"
	"database/sql"
	"errors"
	core "github.com/wcyws/xui/internal/controller/store/core"
	repo "github.com/wcyws/xui/internal/controller/store/templates"
	domain "github.com/wcyws/xui/internal/controller/templates"
	migration "github.com/wcyws/xui/migrations/controller/templates"
	"path/filepath"
	"reflect"
	"testing"
)

func TestOpaqueCRUDCallerTransactionRollbackAndReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "templates.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = core.NewMigrator(db, migration.Definitions()).Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	txr := core.NewTransactor(db)
	r := repo.NewRepository(db, txr)
	empty, err := r.List(ctx, domain.TemplateFilter{})
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatal("empty list differs")
	}
	payload := []byte{0, 255, 'b', 'a'}
	v, err := r.Create(ctx, domain.Template{ID: " b opaque/ ? ", Name: "same", Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	payload[0] = 9
	v.Payload[1] = 0
	got, err := r.Get(ctx, v.ID)
	if err != nil || !reflect.DeepEqual(got.Payload, []byte{0, 255, 'b', 'a'}) || got.CreatedAt.IsZero() {
		t.Fatal("opaque value aliased")
	}
	if _, err = r.Create(ctx, domain.Template{ID: v.ID, Name: "same", Payload: []byte{1}}); err == nil {
		t.Fatal("duplicate accepted")
	}
	updated, err := r.Update(ctx, domain.Template{ID: v.ID, Name: "new", Payload: []byte{7, 0}})
	if err != nil || !updated.CreatedAt.Equal(got.CreatedAt) || !updated.UpdatedAt.After(got.UpdatedAt) {
		t.Fatal("update time or identity differs")
	}
	cause := errors.New("caller rollback")
	err = txr.WithTx(ctx, func(tx *sql.Tx) error {
		if _, e := r.CreateTx(ctx, tx, domain.Template{ID: "a", Name: "same", Payload: []byte{1}}); e != nil {
			return e
		}
		inside, e := r.GetTx(ctx, tx, "a")
		if e != nil || inside.ID != "a" {
			t.Fatal("caller tx read failed")
		}
		return cause
	})
	if !errors.Is(err, cause) {
		t.Fatal("cause lost")
	}
	if _, err = r.Get(ctx, "a"); err == nil {
		t.Fatal("caller rollback persisted")
	}
	db.Close()
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r = repo.NewRepository(db, core.NewTransactor(db))
	got, err = r.Get(ctx, v.ID)
	if err != nil || !reflect.DeepEqual(got, updated) {
		t.Fatal("reopen differs")
	}
	if err = r.Delete(ctx, v.ID); err != nil {
		t.Fatal(err)
	}
	if err = r.Delete(ctx, v.ID); err == nil {
		t.Fatal("missing delete accepted")
	}
}
