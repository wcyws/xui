package drafts_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestListRevisionsRealOrderingEmptyAndNoPartial(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	writer := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	reader := storedrafts.NewRepository(db, nil)
	nodeID := revisionInput().Frozen.Draft.NodeID
	for _, tc := range []struct{ id, node, at string }{
		{"z", nodeID, "2026-10-04T08:00:00+08:00"},
		{"a", nodeID, "2026-10-04T00:00:00Z"},
		{"older", nodeID, "2026-10-03T23:59:59.999999999Z"},
		{"newest", nodeID, "2026-10-04T00:00:00.000000001Z"},
		{"other-node", "other", "2026-10-05T00:00:00Z"},
	} {
		input := revisionInput()
		input.RevisionID = tc.id
		input.Frozen.Draft.NodeID = tc.node
		input.Frozen.Compiled.NodeID = tc.node
		if _, err := writer.CreateRevision(context.Background(), input); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE node_revisions SET created_at=? WHERE revision_id=?`, tc.at, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	before := revisionRows(t, db)
	got, err := reader.ListRevisions(context.Background(), nodeID)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(got))
	for _, revision := range got {
		ids = append(ids, revision.RevisionID)
		if revision.CreatedAt.Location() != time.UTC || revision.Frozen.Compiled.Config["large"] != json.Number("90071992547409931234567890") {
			t.Fatal("original UTC/lossless Frozen lost")
		}
	}
	if !reflect.DeepEqual(ids, []string{"newest", "a", "z", "older"}) {
		t.Fatal("actual time descending and opaque ID tie order lost", ids)
	}
	empty, err := reader.ListRevisions(context.Background(), "empty")
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatal("empty must be non-nil []")
	}
	if !reflect.DeepEqual(before, revisionRows(t, db)) {
		t.Fatal("list changed history")
	}
	for _, tc := range []struct{ query, value string }{
		{`UPDATE node_revisions SET created_at=? WHERE revision_id='z'`, "private-bad-time"},
		{`UPDATE node_revisions SET frozen=? WHERE revision_id='z'`, `{"Draft":{"node_id":"wrong"},"Compiled":{"node_id":"wrong"}}`},
	} {
		if _, err := db.Exec(tc.query, tc.value); err != nil {
			t.Fatal(err)
		}
		got, err := reader.ListRevisions(context.Background(), nodeID)
		var domain *derrors.DomainError
		if !errors.As(err, &domain) || domain.Code != storedrafts.CodeRevisionRepoListFailed || got != nil {
			t.Fatal("bad persisted row must fail with no partial collection")
		}
	}
}
