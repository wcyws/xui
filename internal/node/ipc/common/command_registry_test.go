package common_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/ipc/common"
)

func TestCommandRegistryRegistersAndInvokesHandler(t *testing.T) {
	registry := common.NewCommandRegistry()
	handler := command.Handler(func(_ context.Context, payload []byte) ([]byte, error) {
		if got := string(payload); got != "request" {
			t.Errorf("handler payload = %q, want %q", got, "request")
		}
		return []byte("response"), nil
	})

	if err := registry.RegisterCommand("status", handler); err != nil {
		t.Fatalf("RegisterCommand() error = %v, want nil", err)
	}

	got, ok := registry.LookupCommand("status")
	if !ok {
		t.Fatal("LookupCommand() found = false, want true")
	}
	response, err := got(context.Background(), []byte("request"))
	if err != nil {
		t.Fatalf("registered handler error = %v, want nil", err)
	}
	if string(response) != "response" {
		t.Fatalf("registered handler response = %q, want %q", response, "response")
	}
}

func TestCommandRegistryRejectsDuplicateAndPreservesOriginalHandler(t *testing.T) {
	registry := common.NewCommandRegistry()
	first := command.Handler(func(context.Context, []byte) ([]byte, error) {
		return []byte("first"), nil
	})
	second := command.Handler(func(context.Context, []byte) ([]byte, error) {
		return []byte("second"), nil
	})

	if err := registry.RegisterCommand("status", first); err != nil {
		t.Fatalf("first RegisterCommand() error = %v, want nil", err)
	}
	if err := registry.RegisterCommand("status", second); err == nil {
		t.Fatal("duplicate RegisterCommand() error = nil, want structured error")
	} else {
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) {
			t.Fatalf("duplicate error type = %T, want *errors.DomainError", err)
		}
		if domainErr.Code != common.CodeCommandAlreadyRegistered {
			t.Fatalf("duplicate error code = %q, want %q", domainErr.Code, common.CodeCommandAlreadyRegistered)
		}
		if got := contextValue(domainErr, "event"); got != common.EventCommandRegister {
			t.Fatalf("duplicate error event = %q, want %q", got, common.EventCommandRegister)
		}
		if got := contextValue(domainErr, "name"); got != "status" {
			t.Fatalf("duplicate error name = %q, want %q", got, "status")
		}
	}

	got, ok := registry.LookupCommand("status")
	if !ok {
		t.Fatal("LookupCommand() found = false after duplicate, want true")
	}
	response, err := got(context.Background(), nil)
	if err != nil {
		t.Fatalf("original handler error = %v, want nil", err)
	}
	if string(response) != "first" {
		t.Fatalf("handler after duplicate = %q, want original %q", response, "first")
	}
}

func TestCommandRegistryRejectsConcurrentDuplicates(t *testing.T) {
	registry := common.NewCommandRegistry()
	first := command.Handler(func(context.Context, []byte) ([]byte, error) {
		return []byte("first"), nil
	})
	if err := registry.RegisterCommand("status", first); err != nil {
		t.Fatalf("first RegisterCommand() error = %v, want nil", err)
	}

	const attempts = 16
	results := make(chan error, attempts)
	var waitGroup sync.WaitGroup
	waitGroup.Add(attempts)
	for range attempts {
		go func() {
			defer waitGroup.Done()
			results <- registry.RegisterCommand("status", command.Handler(func(context.Context, []byte) ([]byte, error) {
				return []byte("replacement"), nil
			}))
		}()
	}
	waitGroup.Wait()
	close(results)

	for err := range results {
		if err == nil {
			t.Fatal("concurrent duplicate RegisterCommand() error = nil, want structured error")
		}
		if code, ok := derrors.CodeOf(err); !ok || code != common.CodeCommandAlreadyRegistered {
			t.Fatalf("concurrent duplicate error code = (%q, %v), want (%q, true)", code, ok, common.CodeCommandAlreadyRegistered)
		}
	}

	got, ok := registry.LookupCommand("status")
	if !ok {
		t.Fatal("LookupCommand() found = false after concurrent duplicates, want true")
	}
	response, err := got(context.Background(), nil)
	if err != nil {
		t.Fatalf("original handler error = %v, want nil", err)
	}
	if string(response) != "first" {
		t.Fatalf("handler after concurrent duplicates = %q, want original %q", response, "first")
	}
}

func contextValue(err *derrors.DomainError, key string) string {
	for _, pair := range err.Context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}
