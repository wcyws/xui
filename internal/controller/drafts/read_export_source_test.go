package drafts_test

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	"reflect"
	"testing"
)

func TestReadAppliedExportSourceKeepsImmutableSourceAndStorageFailures(t *testing.T) {
	ctx := context.Background()
	f := seedPreviewFixture(t, "node-export-source")
	reader := drafts.NewAppliedExportSourceReader(f.transactor, f.drafts, f.drafts)
	missing, err := reader.ReadAppliedExportSource(ctx, "absent")
	if err != nil || missing.Reason != "no_applied_revision" {
		t.Fatal(missing, err)
	}
	var count int
	if err = f.db.QueryRow(`SELECT count(*) FROM node_drafts WHERE node_id='absent'`).Scan(&count); err != nil || count != 0 {
		t.Fatal("read created missing draft", count, err)
	}
	empty, err := reader.ReadAppliedExportSource(ctx, f.saved.NodeID)
	if err != nil || empty.Reason != "no_applied_revision" {
		t.Fatal(empty, err)
	}
	frozen, err := drafts.NewPreviewService(f.transactor, f.drafts, f.clients).CompileFrozen(ctx, f.saved.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	rev, err := drafts.NewRevisionService(f.drafts).CreateRevision(ctx, frozen)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.drafts.SetAppliedRevision(ctx, f.saved.NodeID, rev.RevisionID); err != nil {
		t.Fatal(err)
	}
	// A decodable current document that cannot compile must not change the original source.
	document := f.saved.Document
	document.Core.CoreType = "invalid"
	raw, _ := json.Marshal(document)
	if _, err = f.db.Exec(`UPDATE node_drafts SET document=? WHERE node_id=?`, string(raw), f.saved.NodeID); err != nil {
		t.Fatal(err)
	}
	if _, err = drafts.NewPreviewService(f.transactor, f.drafts, f.clients).CompileFrozen(ctx, f.saved.NodeID); err == nil {
		t.Fatal("expected current compile failure")
	}
	got, err := reader.ReadAppliedExportSource(ctx, f.saved.NodeID)
	if err != nil || got.Reason != "" || got.RevisionID != rev.RevisionID || !got.RecordedAt.Equal(rev.CreatedAt) || got.Frozen.Draft.Version != frozen.Draft.Version || !reflect.DeepEqual(got.Frozen.Compiled.JSON, frozen.Compiled.JSON) {
		t.Fatal(got, err)
	}
	if _, err = f.db.Exec(`UPDATE node_drafts SET last_applied_revision='missing' WHERE node_id=?`, f.saved.NodeID); err != nil {
		t.Fatal(err)
	}
	got, err = reader.ReadAppliedExportSource(ctx, f.saved.NodeID)
	if err != nil || got.Reason != "applied_revision_missing" {
		t.Fatal(got, err)
	}
	// Isolate a corrupt cross-node revision returned by the repository seam.
	wrong := rev
	wrong.Frozen.Draft.NodeID = "other"
	mismatched := drafts.NewAppliedExportSourceReader(f.transactor, f.drafts, mismatchedRevision{wrong})
	got, err = mismatched.ReadAppliedExportSource(ctx, f.saved.NodeID)
	if err != nil || got.Reason != "applied_revision_node_mismatch" {
		t.Fatal(got, err)
	}
	if _, err = f.db.Exec(`UPDATE node_drafts SET document='{}' WHERE node_id=?`, f.saved.NodeID); err != nil {
		t.Fatal(err)
	}
	got, err = reader.ReadAppliedExportSource(ctx, f.saved.NodeID)
	if err == nil || got.Reason != "" {
		t.Fatal("decode failure hidden", got, err)
	}
	f.db.Close()
	got, err = reader.ReadAppliedExportSource(ctx, f.saved.NodeID)
	if err == nil || errors.Is(err, context.Canceled) || got.Reason != "" {
		t.Fatal("SQL failure hidden", got, err)
	}
}

type mismatchedRevision struct{ value drafts.NodeRevision }

func (r mismatchedRevision) GetRevision(context.Context, string) (drafts.NodeRevision, error) {
	return r.value, nil
}
