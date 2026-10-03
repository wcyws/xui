package clients_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/controller/clients"
)

type listProvider struct {
	items []clients.GlobalClient
	err   error
	ctx   context.Context
}

func (p *listProvider) List(ctx context.Context, _ clients.ClientFilter) ([]clients.GlobalClient, error) {
	p.ctx = ctx
	return p.items, p.err
}
func TestClientListReaderPreservesProviderResultAndFailure(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "list-context")
	p := &listProvider{items: []clients.GlobalClient{{ID: "a", HY2Auth: "auth", XrayUserStatIdentity: "stat"}, {ID: "z"}}}
	reader := clients.NewClientListReader(p)
	got, err := reader.ListClients(ctx, clients.ClientFilter{})
	if err != nil || p.ctx != ctx || !reflect.DeepEqual(got, p.items) {
		t.Fatalf("list = %#v, %v", got, err)
	}
	p.err = errors.New("provider sentinel")
	got, err = reader.ListClients(ctx, clients.ClientFilter{})
	if got != nil || err != p.err {
		t.Fatalf("failed list = %#v, %v", got, err)
	}
}
