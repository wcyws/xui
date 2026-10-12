package tasks_test

import (
	"context"
	"reflect"
	"testing"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
)

func TestSetPhasePreservesPublicTaskOtherFields(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	r := storetasks.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()
	before, err := r.Create(ctx, contracttask.Task{ID: "phase", Kind: "probe", Payload: []byte(`{"opaque":true}`), Status: contracttask.StatusQueued})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.SetPhase(ctx, "phase", "upload", 0); err != nil {
		t.Fatal(err)
	}
	after, err := r.Get(ctx, "phase")
	if err != nil || after.Phase != "upload" || !after.UpdatedAt.After(before.UpdatedAt) {
		t.Fatalf("phase not persisted %#v %v", after, err)
	}
	after.Phase, after.UpdatedAt = before.Phase, before.UpdatedAt
	if !reflect.DeepEqual(before, after) {
		t.Fatal("SetPhase changed public state beyond phase/progress/updated_at")
	}
}
