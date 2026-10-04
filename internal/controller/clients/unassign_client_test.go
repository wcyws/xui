package clients_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	clients "github.com/wcyws/xui/internal/controller/clients"
)

type unassignRepository struct {
	ctx              context.Context
	nodeID, clientID string
	calls            int
	err              error
}

func (r *unassignRepository) DeleteBinding(ctx context.Context, nodeID, clientID string) error {
	r.ctx, r.nodeID, r.clientID = ctx, nodeID, clientID
	r.calls++
	return r.err
}

func TestUnassignCallsOnlyExactProviderAndReportsAfterSuccess(t *testing.T) {
	ctx := context.Background()
	r := &unassignRepository{}
	s := clients.NewClientUnassigner(r)
	report, err := s.UnassignClientFromNode(ctx, "node /?", "client /?")
	if err != nil || r.calls != 1 || r.ctx != ctx || r.nodeID != "node /?" || r.clientID != "client /?" || !reflect.DeepEqual(report, clients.DeleteReport{ClientID: r.clientID, AffectedNodeIDs: []string{r.nodeID}}) {
		t.Fatal("exact provider call/report changed")
	}
	r.err = errors.New("provider failure")
	report, err = s.UnassignClientFromNode(ctx, r.nodeID, r.clientID)
	if err != r.err || r.calls != 2 || !reflect.DeepEqual(report, clients.DeleteReport{}) {
		t.Fatal("failure must return original provider error and zero report")
	}
}
