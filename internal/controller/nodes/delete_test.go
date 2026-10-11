package nodes_test

import (
	"context"
	"errors"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
)

type unusedDeleteRepo struct {
	calls int
	ctx   context.Context
	id    string
	err   error
}

func (r *unusedDeleteRepo) DeleteUnused(ctx context.Context, id string) error {
	r.calls++
	r.ctx = ctx
	r.id = id
	return r.err
}

func TestNodeDeleterExactSingleDelegateAndErrorIdentity(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "caller")
	repo := &unusedDeleteRepo{}
	d := nodes.NewNodeDeleter(repo)
	report, err := d.DeleteNode(ctx, "exact/Node %2F")
	if err != nil || report.ID != "exact/Node %2F" || repo.calls != 1 || repo.ctx != ctx || repo.id != report.ID {
		t.Fatalf("report=%v err=%v", report, err)
	}
	for _, cause := range []error{derrors.Conflict("node is in use", "guard"), derrors.NotFound("missing", "exists"), errors.New("original transaction cause")} {
		repo.err = cause
		report, err = d.DeleteNode(ctx, repo.id)
		if err != cause || report != (nodes.DeleteReport{}) {
			t.Fatalf("lost error/report: %v %v", report, err)
		}
	}
	before := repo.calls
	for _, id := range []string{"", " id", "id "} {
		if _, err := d.DeleteNode(ctx, id); !errors.Is(err, derrors.ErrInvalid) {
			t.Fatal(err)
		}
	}
	if _, err := d.DeleteNode(nil, "id"); !errors.Is(err, derrors.ErrInvalid) || repo.calls != before {
		t.Fatal("invalid input delegated")
	}
	var nilRepo *unusedDeleteRepo
	var nilDeleter *nodes.NodeDeleter
	for _, d := range []*nodes.NodeDeleter{nilDeleter, nodes.NewNodeDeleter(nilRepo)} {
		if _, err := d.DeleteNode(ctx, "id"); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatal(err)
		}
	}
}
