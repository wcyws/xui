package xray

import (
	"context"
	"errors"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray/handler/command"
	"github.com/wcyws/xui/internal/node/xray/handler/protocol"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type inboundUsersTestServer struct {
	command.UnimplementedHandlerServiceServer
	requests []*command.GetInboundUserRequest
	users    []*protocol.User
	err      error
	started  chan struct{}
}

func (s *inboundUsersTestServer) GetInboundUsers(ctx context.Context, request *command.GetInboundUserRequest) (*command.GetInboundUserResponse, error) {
	s.requests = append(s.requests, request)
	if s.started != nil {
		close(s.started)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if s.err != nil {
		return nil, s.err
	}
	return &command.GetInboundUserResponse{Users: s.users}, nil
}

func TestGetInboundUserEmailsPreservesRPCCancellation(t *testing.T) {
	service := &inboundUsersTestServer{started: make(chan struct{})}
	provider := NewUserProvider(startInboundUsersTestServer(t, service))
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		_, err := provider.GetInboundUserEmails(ctx, "actual-inbound")
		result <- err
	}()
	select {
	case <-service.started:
	case <-time.After(5 * time.Second):
		t.Fatal("GetInboundUsers RPC did not start")
	}
	cancel()
	err := <-result
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "phase=get-inbound-users") {
		t.Fatalf("canceled RPC error = %v, want wrapped context cause", err)
	}
}

func startInboundUsersTestServer(t *testing.T, service *inboundUsersTestServer) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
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

func TestGetInboundUserEmailsProjectsOriginalEmails(t *testing.T) {
	service := &inboundUsersTestServer{users: []*protocol.User{
		{Email: " B@example.test ", Level: 3},
		{Email: "a@example.test", Level: 4},
		{Email: " B@example.test ", Level: 5},
	}}
	provider := NewUserProvider(startInboundUsersTestServer(t, service))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	emails, err := provider.GetInboundUserEmails(ctx, "actual-inbound")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{" B@example.test ", "a@example.test", " B@example.test "}; !reflect.DeepEqual(emails, want) {
		t.Fatalf("emails = %q, want %q", emails, want)
	}
	if len(service.requests) != 1 || service.requests[0].GetTag() != "actual-inbound" || service.requests[0].GetEmail() != "" {
		t.Fatalf("requests = %v, want one unfiltered actual-inbound request", service.requests)
	}
}

func TestGetInboundUserEmailsEmptyAndCause(t *testing.T) {
	service := &inboundUsersTestServer{}
	endpoint := startInboundUsersTestServer(t, service)
	provider := NewUserProvider(endpoint)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	emails, err := provider.GetInboundUserEmails(ctx, "empty-inbound")
	if err != nil || emails == nil || len(emails) != 0 {
		t.Fatalf("empty inbound emails=%v error=%v", emails, err)
	}

	service.err = status.Error(codes.NotFound, "handler not found")
	emails, err = provider.GetInboundUserEmails(ctx, "missing-inbound")
	if emails != nil || status.Code(err) != codes.NotFound || !strings.Contains(err.Error(), "handler not found") {
		t.Fatalf("RPC error: emails=%v error=%v", emails, err)
	}
	for _, want := range []string{"function=GetInboundUserEmails", "endpoint=\"" + endpoint + "\"", "phase=get-inbound-users"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("RPC error %q missing %q", err, want)
		}
	}

	canceled, cancelRequest := context.WithCancel(context.Background())
	cancelRequest()
	emails, err = provider.GetInboundUserEmails(canceled, "empty-inbound")
	if emails != nil || !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "phase=dial") {
		t.Fatalf("canceled dial: emails=%v error=%v", emails, err)
	}
	expired, cancelDeadline := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancelDeadline()
	emails, err = provider.GetInboundUserEmails(expired, "empty-inbound")
	if emails != nil || !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "phase=dial") {
		t.Fatalf("expired dial: emails=%v error=%v", emails, err)
	}
}
