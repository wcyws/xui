package common_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/ipc/common"
)

func TestRecoverCommandPanicPassesThroughResponseAndNilError(t *testing.T) {
	wantResponse := []byte("response")
	handler := command.Handler(func(context.Context, []byte) ([]byte, error) {
		return wantResponse, nil
	})

	var wrapped command.Handler = common.RecoverCommandPanic(handler)
	gotResponse, gotErr := wrapped(context.Background(), []byte("payload"))
	if gotErr != nil {
		t.Fatalf("wrapped handler error = %v, want nil", gotErr)
	}
	if !bytes.Equal(gotResponse, wantResponse) {
		t.Fatalf("wrapped handler response = %q, want %q", gotResponse, wantResponse)
	}
	if len(gotResponse) > 0 && &gotResponse[0] != &wantResponse[0] {
		t.Fatal("wrapped handler copied the response bytes")
	}
}

func TestRecoverCommandPanicPassesThroughOrdinaryErrorIdentity(t *testing.T) {
	wantResponse := []byte("partial-response")
	wantErr := errors.New("ordinary handler error")
	handler := command.Handler(func(context.Context, []byte) ([]byte, error) {
		return wantResponse, wantErr
	})

	gotResponse, gotErr := common.RecoverCommandPanic(handler)(context.Background(), nil)
	if gotErr != wantErr {
		t.Fatalf("wrapped handler error = %v, want identical error %v", gotErr, wantErr)
	}
	if !bytes.Equal(gotResponse, wantResponse) {
		t.Fatalf("wrapped handler response = %q, want %q", gotResponse, wantResponse)
	}
	if len(gotResponse) > 0 && &gotResponse[0] != &wantResponse[0] {
		t.Fatal("wrapped handler copied the response bytes")
	}
}

func TestRecoverCommandPanicReturnsStableErrorAndSafeDebugStack(t *testing.T) {
	const (
		panicValue = "panic-value-secret"
		payload    = "opaque-payload-secret"
	)
	var logs bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	handler := command.Handler(func(_ context.Context, gotPayload []byte) ([]byte, error) {
		if string(gotPayload) != payload {
			t.Fatalf("handler payload = %q, want %q", gotPayload, payload)
		}
		panic(panicValue)
	})

	gotResponse, gotErr := common.RecoverCommandPanic(handler)(context.Background(), []byte(payload))
	if gotResponse != nil {
		t.Fatalf("wrapped panic response = %q, want nil", gotResponse)
	}
	if gotErr == nil {
		t.Fatal("wrapped panic error = nil, want structured error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(gotErr, &domainErr) {
		t.Fatalf("wrapped panic error type = %T, want *errors.DomainError", gotErr)
	}
	if domainErr.Code != common.CodeCommandPanic {
		t.Fatalf("wrapped panic code = %q, want %q", domainErr.Code, common.CodeCommandPanic)
	}
	if domainErr.Op != "ipc.RecoverCommandPanic" {
		t.Fatalf("wrapped panic op = %q, want ipc.RecoverCommandPanic", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{{Key: "event", Value: common.EventCommandPanic}}
	if len(domainErr.Context) != len(wantContext) || domainErr.Context[0] != wantContext[0] {
		t.Fatalf("wrapped panic context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if domainErr.Err != nil {
		t.Fatalf("wrapped panic cause = %v, want nil", domainErr.Err)
	}

	if strings.Contains(gotErr.Error(), panicValue) || strings.Contains(gotErr.Error(), payload) {
		t.Fatalf("wrapped panic error leaks panic value or payload: %q", gotErr)
	}
	logOutput := logs.String()
	for _, want := range []string{common.EventCommandPanic, "op=ipc.RecoverCommandPanic", "stack=", "recover_command_panic_test.go"} {
		if !strings.Contains(logOutput, want) {
			t.Fatalf("panic debug log = %q, want %q", logOutput, want)
		}
	}
	if strings.Contains(logOutput, panicValue) || strings.Contains(logOutput, payload) {
		t.Fatalf("panic debug log leaks panic value or payload: %q", logOutput)
	}
}
