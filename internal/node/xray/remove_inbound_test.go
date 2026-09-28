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
)

type removeInboundTestServer struct {
	command.UnimplementedHandlerServiceServer
	request *command.RemoveInboundRequest
	err     error
	started chan struct{}
}

func (s *removeInboundTestServer) RemoveInbound(ctx context.Context, request *command.RemoveInboundRequest) (*command.RemoveInboundResponse, error) {
	s.request = request
	if s.started != nil {
		close(s.started)
		<-ctx.Done()
	}
	if s.err != nil {
		return nil, s.err
	}
	return &command.RemoveInboundResponse{}, nil
}

func startRemoveInboundTestServer(t *testing.T, service *removeInboundTestServer) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for HandlerService test server: %v", err)
	}
	server := grpc.NewServer()
	command.RegisterHandlerServiceServer(server, service)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
	})
	return listener.Addr().String()
}

func TestUserProviderRemoveInboundSendsExactTag(t *testing.T) {
	service := &removeInboundTestServer{}
	provider := NewUserProvider(startRemoveInboundTestServer(t, service))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := provider.RemoveInbound(ctx, "business-vless"); err != nil {
		t.Fatalf("RemoveInbound() error = %v", err)
	}
	if service.request == nil {
		t.Fatal("RemoveInbound() did not reach HandlerService")
	}
	if got := service.request.GetTag(); got != "business-vless" {
		t.Fatalf("RemoveInbound tag = %q, want business-vless", got)
	}
}

func TestUserProviderRemoveInboundPreservesRPCFailure(t *testing.T) {
	wantCause := status.Error(codes.NotFound, "handler not found: missing-inbound")
	service := &removeInboundTestServer{err: wantCause}
	provider := NewUserProvider(startRemoveInboundTestServer(t, service))

	err := provider.RemoveInbound(context.Background(), "missing-inbound")
	if err == nil || !errors.Is(err, wantCause) {
		t.Fatalf("RemoveInbound() error = %v, want wrapped RPC cause", err)
	}
	if status.Code(err) != codes.NotFound {
		t.Fatalf("status.Code(RemoveInbound error) = %s, want %s", status.Code(err), codes.NotFound)
	}
	for _, want := range []string{"function=RemoveInbound", "phase=remove-inbound", "handler not found"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("RemoveInbound() error = %q, missing %q", err, want)
		}
	}
}

func TestUserProviderRemoveInboundUsesContextCancellation(t *testing.T) {
	service := &removeInboundTestServer{started: make(chan struct{})}
	provider := NewUserProvider(startRemoveInboundTestServer(t, service))
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- provider.RemoveInbound(ctx, "business-vless") }()

	select {
	case <-service.started:
	case <-time.After(5 * time.Second):
		t.Fatal("HandlerService did not receive RemoveInbound request")
	}
	cancel()
	err := <-errCh
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("RemoveInbound() error = %v, want context cancellation", err)
	}
}
