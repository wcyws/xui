package clients_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
)

type patchTx struct {
	cause error
	calls int
}

func (r *patchTx) WithTx(_ context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	if err := fn(nil); err != nil {
		return err
	}
	return r.cause
}

type patchRepo struct {
	row      client.NodeClientBinding
	getError error
	writes   int
}

func (r *patchRepo) GetBindingTx(context.Context, *sql.Tx, string, string) (client.NodeClientBinding, error) {
	return r.row, r.getError
}
func (r *patchRepo) UpsertBindingTx(_ context.Context, _ *sql.Tx, row client.NodeClientBinding) (client.NodeClientBinding, error) {
	r.writes++
	r.row = row
	return row, nil
}

func TestBindingPatchPresenceAndCommitFailure(t *testing.T) {
	ctx := context.Background()
	row := client.NodeClientBinding{NodeID: "node", ClientID: "client", InboundIDs: []string{"retired", "raw", "raw"}, Enabled: true}
	repo := &patchRepo{row: row}
	tx := &patchTx{}
	s := client.NewNodeClientBindingUpdater(tx, repo)
	enabled := false
	got, err := s.UpdateNodeClientBinding(ctx, "node", "client", client.NodeClientBindingPatch{Enabled: &enabled})
	if err != nil || got.Enabled || !reflect.DeepEqual(got.InboundIDs, row.InboundIDs) || tx.calls != 1 {
		t.Fatalf("patch: %#v %v calls=%d", got, err, tx.calls)
	}
	empty := []string{}
	got, err = s.UpdateNodeClientBinding(ctx, "node", "client", client.NodeClientBindingPatch{InboundIDs: &empty})
	if err != nil || got.Enabled || got.InboundIDs == nil || len(got.InboundIDs) != 0 {
		t.Fatalf("empty: %#v %v", got, err)
	}
	cause := errors.New("commit failed")
	tx.cause = cause
	got, err = s.UpdateNodeClientBinding(ctx, "node", "client", client.NodeClientBindingPatch{Enabled: &enabled})
	if !errors.Is(err, cause) || !reflect.DeepEqual(got, client.NodeClientBinding{}) {
		t.Fatalf("commit: %#v %v", got, err)
	}
	tx.cause = nil
	repo.getError = derrors.ErrNotFound
	before := repo.writes
	got, err = s.UpdateNodeClientBinding(ctx, "node", "client", client.NodeClientBindingPatch{Enabled: &enabled})
	if !errors.Is(err, derrors.ErrNotFound) || repo.writes != before || !reflect.DeepEqual(got, client.NodeClientBinding{}) {
		t.Fatalf("missing: %#v %v", got, err)
	}
	null := []string(nil)
	for _, patch := range []client.NodeClientBindingPatch{{}, {InboundIDs: &null}, {InboundIDs: &[]string{" raw"}}} {
		before := tx.calls
		_, err := s.UpdateNodeClientBinding(ctx, "node", "client", patch)
		if !errors.Is(err, derrors.ErrInvalid) || tx.calls != before {
			t.Fatalf("invalid: %v", err)
		}
	}
}
