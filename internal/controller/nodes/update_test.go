package nodes_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
)

func TestNodeUpdaterMergesPresentFieldsAndPreservesAbsentFields(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "caller")
	current := nodes.Node{
		ID:           "node-update-merge",
		Alias:        "current-alias",
		Host:         "current.example",
		SSHPort:      22,
		CredentialID: "current-credential",
		CreatedAt:    time.Date(2026, time.August, 1, 2, 3, 4, 0, time.UTC),
		UpdatedAt:    time.Date(2026, time.August, 1, 2, 4, 4, 0, time.UTC),
	}
	alias := "replacement-alias"
	committed := current
	committed.Alias = alias
	committed.UpdatedAt = current.UpdatedAt.Add(time.Minute)
	repository := &recordingNodeUpdaterRepository{current: current, updated: committed}
	closer := &recordingNodeConnectionCloser{}

	got, err := nodes.NewNodeUpdater(repository, closer).UpdateNode(ctx, current.ID, nodes.UpdateNodePatch{Alias: &alias})
	if err != nil {
		t.Fatalf("UpdateNode() error = %v", err)
	}
	if !reflect.DeepEqual(got, committed) {
		t.Fatalf("UpdateNode() = %#v, want %#v", got, committed)
	}
	wantInput := current
	wantInput.Alias = alias
	if !reflect.DeepEqual(repository.updateInput, wantInput) {
		t.Fatalf("repository Update input = %#v, want %#v", repository.updateInput, wantInput)
	}
	if repository.getCalls != 1 || repository.updateCalls != 1 || closer.calls != 0 {
		t.Fatalf("dependency calls = get %d, update %d, close %d; want 1, 1, 0", repository.getCalls, repository.updateCalls, closer.calls)
	}
	if repository.getContext != ctx || repository.updateContext != ctx {
		t.Fatalf("repository contexts = %p/%p, want exact %p", repository.getContext, repository.updateContext, ctx)
	}
}

func TestNodeUpdaterRejectsEmptyPatchBeforeProviders(t *testing.T) {
	repository := &recordingNodeUpdaterRepository{}
	closer := &recordingNodeConnectionCloser{}

	got, err := nodes.NewNodeUpdater(repository, closer).UpdateNode(
		context.Background(),
		"node-update-empty-patch",
		nodes.UpdateNodePatch{},
	)
	if !reflect.DeepEqual(got, nodes.Node{}) {
		t.Fatalf("UpdateNode() = %#v, want zero node", got)
	}
	if !errors.Is(err, derrors.ErrInvalid) {
		t.Fatalf("UpdateNode() error = %v, want invalid error", err)
	}
	if repository.getCalls != 0 || repository.updateCalls != 0 || closer.calls != 0 {
		t.Fatalf("dependency calls = get %d, update %d, close %d; want 0, 0, 0", repository.getCalls, repository.updateCalls, closer.calls)
	}
}

type recordingNodeUpdaterRepository struct {
	current       nodes.Node
	updated       nodes.Node
	getErr        error
	updateErr     error
	getContext    context.Context
	updateContext context.Context
	updateInput   nodes.Node
	getCalls      int
	updateCalls   int
}

func (r *recordingNodeUpdaterRepository) Get(ctx context.Context, _ string) (nodes.Node, error) {
	r.getContext = ctx
	r.getCalls++
	if r.getErr != nil {
		return nodes.Node{}, r.getErr
	}
	return r.current, nil
}

func (r *recordingNodeUpdaterRepository) Update(ctx context.Context, input nodes.Node) (nodes.Node, error) {
	r.updateContext = ctx
	r.updateInput = input
	r.updateCalls++
	if r.updateErr != nil {
		return nodes.Node{}, r.updateErr
	}
	return r.updated, nil
}

type recordingNodeConnectionCloser struct {
	nodeID string
	calls  int
	err    error
}

func (c *recordingNodeConnectionCloser) CloseConnection(nodeID string) error {
	c.nodeID = nodeID
	c.calls++
	return c.err
}
