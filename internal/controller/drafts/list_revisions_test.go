package drafts

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type revisionListSpy struct {
	seen      context.Context
	node      string
	calls     int
	revisions []NodeRevision
	err       error
}

func (s *revisionListSpy) ListRevisions(ctx context.Context, node string) ([]NodeRevision, error) {
	s.seen = ctx
	s.node = node
	s.calls++
	return s.revisions, s.err
}
func TestRevisionListDelegatesOnceAndPreservesOriginalError(t *testing.T) {
	ctx := context.Background()
	spy := &revisionListSpy{revisions: []NodeRevision{{RevisionID: "opaque"}}}
	got, err := NewRevisionListService(spy).ListRevisions(ctx, "exact node")
	if err != nil || spy.calls != 1 || spy.seen != ctx || spy.node != "exact node" || !reflect.DeepEqual(got, spy.revisions) {
		t.Fatal("list must preserve original collection and call exactly once")
	}
	cause := errors.New("original list error")
	spy.err = cause
	got, err = NewRevisionListService(spy).ListRevisions(ctx, "exact node")
	if err != cause || got != nil || spy.calls != 2 {
		t.Fatal("list failure must preserve original error and zero collection")
	}
}
