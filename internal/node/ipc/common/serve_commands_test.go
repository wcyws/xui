package common

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
)

func TestServeCommandsDispatchesMultipleConnectionsAndCleansUpOnCancel(t *testing.T) {
	path := serveCommandsSocketPath(t)
	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket() error = %v", err)
	}
	registry := successRegistry(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- ServeCommands(ctx, listener, registry)
	}()

	for _, requestID := range []string{"request-1", "request-2"} {
		response := sendUnixCommand(t, path, request(requestID, "test.success"))
		assertSuccessResponse(t, response, requestID)
	}

	cancel()
	if err := waitServeCommands(t, done); err != nil {
		t.Fatalf("ServeCommands() after cancel error = %v", err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("socket after cancel error = %v, want os.ErrNotExist", err)
	}

	reopened, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket(same path after cancel) error = %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatalf("reopened.Close() error = %v", err)
	}
}

func TestServeCommandsPreservesUnmarkedAcceptFailure(t *testing.T) {
	path := serveCommandsSocketPath(t)
	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket() error = %v", err)
	}
	registry := successRegistry(t)
	done := make(chan error, 1)
	go func() {
		done <- ServeCommands(context.Background(), listener, registry)
	}()

	if err := listener.Close(); err != nil {
		t.Fatalf("listener.Close() error = %v", err)
	}
	err = waitServeCommands(t, done)
	if err == nil {
		t.Fatal("ServeCommands() error = nil, want Accept failure")
	}
	if !errors.Is(err, net.ErrClosed) {
		t.Fatalf("ServeCommands() error = %v, want errors.Is(net.ErrClosed)", err)
	}
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		t.Fatalf("ServeCommands() error type = %T, want preserved *net.OpError: %v", err, err)
	}
}

func TestServeCommandsContinuesAfterConnectionFailures(t *testing.T) {
	t.Run("malformed request", func(t *testing.T) {
		withServingRegistry(t, successRegistry(t), func(path string) {
			response := sendUnixCommand(t, path, []byte("{not-json\n"))
			var got command.CommandResponse
			decodeServeResponse(t, response, &got)
			if got.OK || got.Error == nil || got.Error.Code != CodeCommandRequestInvalid {
				t.Fatalf("malformed response = %+v, want invalid-request failure", got)
			}
			assertSuccessResponse(t, sendUnixCommand(t, path, request("after-malformed", "test.success")), "after-malformed")
		})
	})

	t.Run("response write failure", func(t *testing.T) {
		registry := successRegistry(t)
		handlerStarted := make(chan struct{})
		allowResponse := make(chan struct{})
		if err := registry.RegisterCommand("test.write-failure", func(context.Context, []byte) ([]byte, error) {
			close(handlerStarted)
			<-allowResponse
			return []byte(`{"value":"unread"}`), nil
		}); err != nil {
			t.Fatalf("RegisterCommand() error = %v", err)
		}

		withServingRegistry(t, registry, func(path string) {
			conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
			if err != nil {
				t.Fatalf("net.DialUnix() error = %v", err)
			}
			if _, err := conn.Write(request("write-failure", "test.write-failure")); err != nil {
				t.Fatalf("conn.Write() error = %v", err)
			}
			<-handlerStarted
			if err := conn.Close(); err != nil {
				t.Fatalf("conn.Close() error = %v", err)
			}
			close(allowResponse)

			assertSuccessResponse(t, sendUnixCommand(t, path, request("after-write-failure", "test.success")), "after-write-failure")
		})
	})

	t.Run("handler failure", func(t *testing.T) {
		registry := successRegistry(t)
		if err := registry.RegisterCommand("test.handler-failure", func(context.Context, []byte) ([]byte, error) {
			return nil, errors.New("handler failure")
		}); err != nil {
			t.Fatalf("RegisterCommand() error = %v", err)
		}

		withServingRegistry(t, registry, func(path string) {
			response := sendUnixCommand(t, path, request("handler-failure", "test.handler-failure"))
			var got command.CommandResponse
			decodeServeResponse(t, response, &got)
			if got.OK || got.Error == nil || got.Error.Code != "internal" {
				t.Fatalf("handler failure response = %+v, want internal failure", got)
			}
			assertSuccessResponse(t, sendUnixCommand(t, path, request("after-handler-failure", "test.success")), "after-handler-failure")
		})
	})
}

func TestServeCommandsWaitsForActiveHandlerAndClosesIdleReader(t *testing.T) {
	path := serveCommandsSocketPath(t)
	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewCommandRegistry()
	started, release, canceled := make(chan struct{}), make(chan struct{}), make(chan struct{})
	if err := registry.RegisterCommand("test.active", func(ctx context.Context, _ []byte) ([]byte, error) {
		close(started)
		<-ctx.Done()
		close(canceled)
		<-release
		return nil, ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- ServeCommands(ctx, listener, registry) }()
	active, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer active.Close()
	idle, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer idle.Close()
	if _, err := active.Write(request("active", "test.active")); err != nil {
		t.Fatal(err)
	}
	<-started
	cancel()
	<-canceled
	select {
	case err := <-done:
		t.Fatalf("returned while active handler still owns its resources: %v", err)
	default:
	}
	close(release)
	if err := waitServeCommands(t, done); err != nil {
		t.Fatal(err)
	}
}

func successRegistry(t *testing.T) *CommandRegistry {
	t.Helper()
	registry := NewCommandRegistry()
	if err := registry.RegisterCommand("test.success", func(context.Context, []byte) ([]byte, error) {
		return []byte(`{"value":"ok"}`), nil
	}); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}
	return registry
}

func withServingRegistry(t *testing.T, registry *CommandRegistry, run func(path string)) {
	t.Helper()
	path := serveCommandsSocketPath(t)
	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket() error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- ServeCommands(ctx, listener, registry)
	}()

	run(path)
	cancel()
	if err := waitServeCommands(t, done); err != nil {
		t.Fatalf("ServeCommands() after cancel error = %v", err)
	}
}

func serveCommandsSocketPath(t *testing.T) string {
	t.Helper()
	parent := t.TempDir()
	if err := os.Chmod(parent, 0700); err != nil {
		t.Fatalf("os.Chmod(socket parent) error = %v", err)
	}
	return filepath.Join(parent, "agent.sock")
}

func sendUnixCommand(t *testing.T, path string, request []byte) []byte {
	t.Helper()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatalf("net.Dial() error = %v", err)
	}
	defer conn.Close()
	if _, err := conn.Write(request); err != nil {
		t.Fatalf("conn.Write() error = %v", err)
	}
	response, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("ReadBytes() error = %v", err)
	}
	return response
}

func request(requestID, name string) []byte {
	return []byte(`{"schema_version":"command.xui/v1","request_id":"` + requestID + `","command":"` + name + `","payload":{}}` + "\n")
}

func assertSuccessResponse(t *testing.T, raw []byte, requestID string) {
	t.Helper()
	var got command.CommandResponse
	decodeServeResponse(t, raw, &got)
	if got.Type != command.ResponseType || got.RequestID != requestID || !got.OK || got.Error != nil || string(got.Data) != `{"value":"ok"}` {
		t.Fatalf("response = %+v, want typed success for request_id %q", got, requestID)
	}
}

func decodeServeResponse(t *testing.T, raw []byte, response *command.CommandResponse) {
	t.Helper()
	if err := json.Unmarshal(raw, response); err != nil {
		t.Fatalf("json.Unmarshal(response) error = %v; raw = %q", err, raw)
	}
}

func waitServeCommands(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(3 * time.Second):
		t.Fatal("ServeCommands() did not return")
		return nil
	}
}
