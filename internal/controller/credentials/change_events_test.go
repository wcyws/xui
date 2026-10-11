package credentials

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/nodes"
)

type changeListerFunc func(context.Context, nodes.NodeFilter) ([]nodes.Node, error)

func (f changeListerFunc) List(ctx context.Context, filter nodes.NodeFilter) ([]nodes.Node, error) {
	return f(ctx, filter)
}

func TestChangeEventsExactMappingUnbindAndCause(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "original")
	calls := 0
	listCause := errors.New("private dependency material")
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	source := NewChangeEvents(changeListerFunc(func(got context.Context, filter nodes.NodeFilter) ([]nodes.Node, error) {
		calls++
		if got != ctx || filter != (nodes.NodeFilter{}) {
			t.Fatal("original context/filter changed")
		}
		if calls == 3 {
			return nil, listCause
		}
		return []nodes.Node{{ID: "node-z", CredentialID: "opaque"}, {ID: "other", CredentialID: "opaque "}, {ID: "node-a", CredentialID: "opaque"}}, nil
	}))
	if err := source.CredentialChanged(ctx, "opaque"); err != nil || calls != 0 {
		t.Fatal("unbound source queried")
	}
	var received [][]string
	unbind := source.Bind(func(got context.Context, ids []string) error {
		if got != ctx {
			t.Fatal("callback context changed")
		}
		received = append(received, ids)
		return nil
	})
	if err := source.CredentialChanged(ctx, "opaque"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(received[0], []string{"node-z", "node-a"}) {
		t.Fatal("exact mapping/order changed")
	}
	if err := source.CredentialChanged(ctx, "absent"); err != nil || len(received[1]) != 0 {
		t.Fatal("empty association changed")
	}
	err := source.CredentialChanged(ctx, "opaque")
	if !errors.Is(err, listCause) || len(received) != 2 {
		t.Fatal("list failure cause/callback boundary")
	}
	if !strings.Contains(logs.String(), "phase=list_nodes") || strings.Contains(logs.String(), listCause.Error()) {
		t.Fatal("unsafe/missing warning")
	}
	unbind()
	unbind()
	if err := source.CredentialChanged(ctx, "opaque"); err != nil || calls != 3 {
		t.Fatal("unbound notification queried old mapping")
	}
}

func TestChangeEventsUnbindAllowsEnteredNotificationToFinish(t *testing.T) {
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	source := NewChangeEvents(changeListerFunc(func(context.Context, nodes.NodeFilter) ([]nodes.Node, error) {
		return []nodes.Node{{ID: "n", CredentialID: "c"}}, nil
	}))
	unbind := source.Bind(func(context.Context, []string) error { close(entered); <-release; return nil })
	go func() { done <- source.CredentialChanged(context.Background(), "c") }()
	<-entered
	unbind()
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := source.CredentialChanged(context.Background(), "c"); err != nil {
		t.Fatal(err)
	}
}
