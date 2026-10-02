package drafts_test

import (
	"context"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestAppliedRevisionPreservesLaterEditAndReopens(t *testing.T) {
	ctx := context.Background()
	db, path := openDraftDB(t)
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	revision := revisionInput()
	draft, err := repo.GetOrCreate(ctx, revision.Frozen.Draft.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateRevision(ctx, revision); err != nil {
		t.Fatal(err)
	}
	draft.Version++
	draft.Document = seededDocument()
	draft.Document.Inbounds[0].Tag = "newer-edit"
	edited, err := repo.Save(ctx, draft)
	if err != nil {
		t.Fatal(err)
	}
	if edited.LastAppliedRevision != "" {
		t.Fatal("save advanced applied")
	}
	if err := repo.SetAppliedRevision(ctx, draft.NodeID, revision.RevisionID); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := openReopenedDraftDB(t, path)
	defer reopened.Close()
	repo = storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened))
	got, err := repo.GetOrCreate(ctx, draft.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	want := edited
	want.LastAppliedRevision = revision.RevisionID
	if !reflect.DeepEqual(got, want) {
		t.Fatal("finalize changed the later Draft edit or timestamps")
	}
	if err := repo.SetAppliedRevision(ctx, "another-node", revision.RevisionID); err == nil {
		t.Fatal("accepted revision belonging to another Node")
	} else if code, _ := derrors.CodeOf(err); code != derrors.CodeInvalid {
		t.Fatalf("wrong code %s", code)
	}
	got.Version++
	afterSave, err := repo.Save(ctx, got)
	if err != nil {
		t.Fatal(err)
	}
	if afterSave.LastAppliedRevision != revision.RevisionID {
		t.Fatal("save lost applied marker")
	}
}
