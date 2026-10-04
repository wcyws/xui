package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestGetRevisionOriginalValueWithoutTxAndAcrossReopen(t *testing.T) {
	db, path := openDraftDB(t)
	input := revisionInput()
	input.Frozen.Draft.Document.RawPatch.Value = json.RawMessage(`{"big":9007199254740993123,"decimal":2.370,"nil":null}`)
	created, err := storedrafts.NewRepository(db, storecore.NewTransactor(db)).CreateRevision(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE node_revisions SET created_at = ? WHERE revision_id = ?`, "2026-10-04T08:00:00.123456789+08:00", input.RevisionID); err != nil {
		t.Fatal(err)
	}
	created.CreatedAt = time.Date(2026, 10, 4, 0, 0, 0, 123456789, time.UTC)
	before := revisionRows(t, db)
	got, err := storedrafts.NewRepository(db, nil).GetRevision(context.Background(), input.RevisionID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, created) {
		t.Fatal("read did not preserve the full original frozen value and UTC timestamp")
	}
	got.Frozen.Compiled.Config["large"] = json.Number("0")
	got.Frozen.Draft.Document.RawPatch.Value[0] = '['
	if !reflect.DeepEqual(before, revisionRows(t, db)) {
		t.Fatal("read mutated persistence")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := openReopenedDraftDB(t, path)
	defer reopened.Close()
	got, err = storedrafts.NewRepository(reopened, nil).GetRevision(context.Background(), input.RevisionID)
	if err != nil || !reflect.DeepEqual(got, created) {
		t.Fatal("reopened read did not preserve the original revision", err)
	}
}

func TestGetRevisionMissingAndReadFailures(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	repo := storedrafts.NewRepository(db, nil)
	got, err := repo.GetRevision(context.Background(), "missing")
	if !errors.Is(err, sql.ErrNoRows) || !errors.Is(err, derrors.ErrNotFound) || !reflect.DeepEqual(got, drafts.NodeRevision{}) {
		t.Fatal("missing must preserve cause and return zero")
	}
	input := revisionInput()
	created, createErr := storedrafts.NewRepository(db, storecore.NewTransactor(db)).CreateRevision(context.Background(), input)
	if createErr != nil {
		t.Fatal(createErr)
	}
	raw, err := json.Marshal(created.Frozen)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, query, value string }{
		{"time", `UPDATE node_revisions SET created_at=? WHERE revision_id=?`, "private-invalid-time"},
		{"node", `UPDATE node_revisions SET node_id=? WHERE revision_id=?`, "other"},
		{"frozen", `UPDATE node_revisions SET frozen=? WHERE revision_id=?`, `{"Draft":{"Version":"private-invalid-version"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := db.Exec(`UPDATE node_revisions SET node_id=?, frozen=?, created_at=? WHERE revision_id=?`, created.Frozen.Draft.NodeID, string(raw), created.CreatedAt.Format(time.RFC3339Nano), input.RevisionID); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(tc.query, tc.value, input.RevisionID); err != nil {
				t.Fatal(err)
			}
			before := revisionRows(t, db)
			got, err := repo.GetRevision(context.Background(), input.RevisionID)
			var domain *derrors.DomainError
			if !errors.As(err, &domain) || domain.Code != storedrafts.CodeRevisionRepoGetFailed || !reflect.DeepEqual(got, drafts.NodeRevision{}) {
				t.Fatal("read failure must return stable code and zero")
			}
			if strings.Contains(err.Error(), "private-invalid") {
				t.Fatal("read diagnostics exposed persisted values")
			}
			if !reflect.DeepEqual(before, revisionRows(t, db)) {
				t.Fatal("read failure changed persistence")
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = repo.GetRevision(ctx, input.RevisionID)
	if !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation cause missing")
	}
}
