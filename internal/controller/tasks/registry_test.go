package tasks

import (
	"context"
	"errors"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

func TestHandlerRegistryRegistersLooksUpAndInvokesHandler(t *testing.T) {
	ctx := context.WithValue(context.Background(), "request", "value")
	wantTask := contracttask.Task{ID: "task-1", Kind: "probe", Status: contracttask.StatusQueued}
	wantErr := errors.New("handler failed")
	var gotContext context.Context
	var gotTask contracttask.Task
	handler := Handler(func(gotContextArg context.Context, gotTaskArg contracttask.Task) error {
		gotContext = gotContextArg
		gotTask = gotTaskArg
		return wantErr
	})

	registry := NewHandlerRegistry()
	if err := registry.RegisterHandler("probe", handler); err != nil {
		t.Fatalf("RegisterHandler() error = %v, want nil", err)
	}

	got, ok := registry.LookupHandler("probe")
	if !ok {
		t.Fatal("LookupHandler() found = false, want true")
	}
	if err := got(ctx, wantTask); err != wantErr {
		t.Fatalf("registered handler error = %v, want %v", err, wantErr)
	}
	if gotContext != ctx {
		t.Fatalf("handler context = %p, want exact caller context %p", gotContext, ctx)
	}
	if !reflect.DeepEqual(gotTask, wantTask) {
		t.Fatalf("handler task = %#v, want %#v", gotTask, wantTask)
	}
}

func TestHandlerRegistryRejectsDuplicateAndPreservesOriginalHandler(t *testing.T) {
	registry := NewHandlerRegistry()
	firstErr := errors.New("first")
	secondCalled := false
	first := Handler(func(context.Context, contracttask.Task) error { return firstErr })
	second := Handler(func(context.Context, contracttask.Task) error {
		secondCalled = true
		return nil
	})

	if err := registry.RegisterHandler("probe", first); err != nil {
		t.Fatalf("first RegisterHandler() error = %v, want nil", err)
	}
	if err := registry.RegisterHandler("probe", second); err == nil {
		t.Fatal("duplicate RegisterHandler() error = nil, want structured error")
	} else {
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) {
			t.Fatalf("duplicate error type = %T, want *errors.DomainError", err)
		}
		if domainErr.Code != CodeTaskHandlerAlreadyRegistered {
			t.Fatalf("duplicate error code = %q, want %q", domainErr.Code, CodeTaskHandlerAlreadyRegistered)
		}
		if len(domainErr.Context) != 2 || domainErr.Context[0] != (derrors.KeyValue{Key: "event", Value: EventTaskHandlerRegister}) ||
			domainErr.Context[1] != (derrors.KeyValue{Key: "kind", Value: "probe"}) {
			t.Fatalf("duplicate error context = %#v, want event and exact kind", domainErr.Context)
		}
	}

	got, ok := registry.LookupHandler("probe")
	if !ok {
		t.Fatal("LookupHandler() found = false after duplicate, want true")
	}
	if err := got(context.Background(), contracttask.Task{Kind: "probe"}); err != firstErr {
		t.Fatalf("handler after duplicate error = %v, want original %v", err, firstErr)
	}
	if secondCalled {
		t.Fatal("duplicate handler was invoked")
	}
}

func TestHandlerRegistryUnknownLookupDoesNotExecuteHandler(t *testing.T) {
	registry := NewHandlerRegistry()
	called := false
	if err := registry.RegisterHandler("known", func(context.Context, contracttask.Task) error {
		called = true
		return nil
	}); err != nil {
		t.Fatalf("RegisterHandler() error = %v, want nil", err)
	}

	handler, ok := registry.LookupHandler("unknown")
	if ok {
		t.Fatal("LookupHandler() found = true for unknown kind, want false")
	}
	if handler != nil {
		t.Fatal("LookupHandler() handler != nil for unknown kind")
	}
	if called {
		t.Fatal("unknown lookup executed a handler")
	}
}
