package xray

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray/handler/command"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type removeVLESSUserTestServer struct {
	command.UnimplementedHandlerServiceServer
	request *command.AlterInboundRequest
	err     error
	started chan struct{}
}

func (s *removeVLESSUserTestServer) AlterInbound(ctx context.Context, request *command.AlterInboundRequest) (*command.AlterInboundResponse, error) {
	s.request = request
	if s.started != nil {
		close(s.started)
		<-ctx.Done()
	}
	if s.err != nil {
		return nil, s.err
	}
	return &command.AlterInboundResponse{}, nil
}

func startRemoveVLESSUserTestServer(t *testing.T, service *removeVLESSUserTestServer) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for HandlerService test server: %v", err)
	}
	server := grpc.NewServer()
	command.RegisterHandlerServiceServer(server, service)
	go func() {
		_ = server.Serve(listener)
	}()
	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
	})
	return listener.Addr().String()
}

func TestUserProviderRemoveVLESSUserSendsRemoveOperation(t *testing.T) {
	service := &removeVLESSUserTestServer{}
	endpoint := startRemoveVLESSUserTestServer(t, service)
	provider := NewUserProvider(endpoint)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := provider.RemoveVLESSUser(ctx, "vless-in", "target@example.test"); err != nil {
		t.Fatalf("RemoveVLESSUser() error = %v", err)
	}
	if service.request == nil {
		t.Fatal("RemoveVLESSUser() did not reach HandlerService")
	}
	if service.request.GetTag() != "vless-in" {
		t.Fatalf("AlterInbound tag = %q, want %q", service.request.GetTag(), "vless-in")
	}
	if service.request.GetOperation() == nil {
		t.Fatal("AlterInbound operation = nil")
	}
	if got := service.request.GetOperation().GetType(); got != "xray.app.proxyman.command.RemoveUserOperation" {
		t.Fatalf("operation type = %q, want official RemoveUserOperation type", got)
	}
	operation := new(command.RemoveUserOperation)
	if err := proto.Unmarshal(service.request.GetOperation().GetValue(), operation); err != nil {
		t.Fatalf("unmarshal RemoveUserOperation: %v", err)
	}
	if operation.GetEmail() != "target@example.test" {
		t.Fatalf("operation email = %q, want %q", operation.GetEmail(), "target@example.test")
	}
}

func TestUserProviderRemoveVLESSUserPreservesRPCFailure(t *testing.T) {
	wantCause := status.Error(codes.NotFound, "user not found")
	service := &removeVLESSUserTestServer{err: wantCause}
	endpoint := startRemoveVLESSUserTestServer(t, service)
	provider := NewUserProvider(endpoint)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := provider.RemoveVLESSUser(ctx, "vless-in", "missing@example.test")
	if err == nil {
		t.Fatal("RemoveVLESSUser() error = nil, want RPC failure")
	}
	if !errors.Is(err, wantCause) {
		t.Fatalf("RemoveVLESSUser() error = %v, does not wrap RPC cause", err)
	}
	if status.Code(err) != codes.NotFound {
		t.Fatalf("status.Code(RemoveVLESSUser error) = %s, want %s", status.Code(err), codes.NotFound)
	}
	for _, want := range []string{"function=RemoveVLESSUser", "phase=alter-inbound", "user not found"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("RemoveVLESSUser() error = %q, missing %q", err, want)
		}
	}
}

func TestUserProviderRemoveVLESSUserUsesContextCancellation(t *testing.T) {
	service := &removeVLESSUserTestServer{started: make(chan struct{})}
	endpoint := startRemoveVLESSUserTestServer(t, service)
	provider := NewUserProvider(endpoint)
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- provider.RemoveVLESSUser(ctx, "vless-in", "target@example.test")
	}()

	select {
	case <-service.started:
	case <-time.After(5 * time.Second):
		t.Fatal("HandlerService did not receive RemoveVLESSUser request")
	}
	cancel()
	err := <-errCh
	if err == nil {
		t.Fatal("RemoveVLESSUser() error = nil, want canceled RPC")
	}
	if status.Code(err) != codes.Canceled {
		t.Fatalf("status.Code(RemoveVLESSUser error) = %s, want %s", status.Code(err), codes.Canceled)
	}
	if !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("RemoveVLESSUser() error = %q, missing cancellation cause", err)
	}
}
