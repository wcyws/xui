package quota

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/node/xray/handler/command"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type disableVLESSClientCall struct {
	tag   string
	email string
}

type disableVLESSClientTestServer struct {
	command.UnimplementedHandlerServiceServer

	mu        sync.Mutex
	calls     []disableVLESSClientCall
	removed   []string
	failTag   string
	failErr   error
	blockTag  string
	started   chan struct{}
	startOnce sync.Once
}

func (s *disableVLESSClientTestServer) AlterInbound(ctx context.Context, request *command.AlterInboundRequest) (*command.AlterInboundResponse, error) {
	operation := new(command.RemoveUserOperation)
	if raw := request.GetOperation(); raw != nil {
		if err := proto.Unmarshal(raw.GetValue(), operation); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}

	tag := request.GetTag()
	s.mu.Lock()
	s.calls = append(s.calls, disableVLESSClientCall{tag: tag, email: operation.GetEmail()})
	failTag, failErr, blockTag := s.failTag, s.failErr, s.blockTag
	s.mu.Unlock()

	if tag == blockTag {
		if s.started != nil {
			s.startOnce.Do(func() { close(s.started) })
		}
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if tag == failTag {
		return nil, failErr
	}

	s.mu.Lock()
	s.removed = append(s.removed, tag)
	s.mu.Unlock()
	return &command.AlterInboundResponse{}, nil
}

func startDisableVLESSClientTestServer(t *testing.T, service *disableVLESSClientTestServer) string {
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

func (s *disableVLESSClientTestServer) snapshot() (calls []disableVLESSClientCall, removed []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	calls = append([]disableVLESSClientCall(nil), s.calls...)
	removed = append([]string(nil), s.removed...)
	return calls, removed
}

func TestDisableVLESSClientRemovesEachExplicitInboundInOrder(t *testing.T) {
	service := &disableVLESSClientTestServer{}
	provider := xray.NewUserProvider(startDisableVLESSClientTestServer(t, service))
	binding := VLESSClientBinding{
		Email:       "exact-core-email@example.test",
		InboundTags: []string{"vless-a", "vless-b", "vless-c"},
	}

	if err := DisableVLESSClient(context.Background(), provider, binding); err != nil {
		t.Fatalf("DisableVLESSClient() error = %v", err)
	}

	calls, removed := service.snapshot()
	if len(calls) != len(binding.InboundTags) {
		t.Fatalf("HandlerService calls = %d, want %d", len(calls), len(binding.InboundTags))
	}
	for i, wantTag := range binding.InboundTags {
		if calls[i].tag != wantTag {
			t.Errorf("call %d tag = %q, want %q", i, calls[i].tag, wantTag)
		}
		if calls[i].email != binding.Email {
			t.Errorf("call %d email = %q, want unchanged Core email %q", i, calls[i].email, binding.Email)
		}
	}
	if !equalStrings(removed, binding.InboundTags) {
		t.Fatalf("successful removals = %v, want %v", removed, binding.InboundTags)
	}
}

func TestDisableVLESSClientStopsAtFirstFailureAndPreservesCause(t *testing.T) {
	wantCause := status.Error(codes.NotFound, "target user not found")
	service := &disableVLESSClientTestServer{
		failTag: "vless-b",
		failErr: wantCause,
	}
	provider := xray.NewUserProvider(startDisableVLESSClientTestServer(t, service))

	err := DisableVLESSClient(context.Background(), provider, VLESSClientBinding{
		Email:       "target@example.test",
		InboundTags: []string{"vless-a", "vless-b", "vless-c"},
	})
	if err == nil {
		t.Fatal("DisableVLESSClient() error = nil, want first failure")
	}
	if !errors.Is(err, wantCause) {
		t.Fatalf("DisableVLESSClient() error = %v, does not preserve RPC cause", err)
	}
	if status.Code(err) != codes.NotFound {
		t.Fatalf("status.Code(DisableVLESSClient error) = %s, want %s", status.Code(err), codes.NotFound)
	}
	if !strings.Contains(err.Error(), `inbound_tag="vless-b"`) {
		t.Fatalf("DisableVLESSClient() error = %q, missing failing inbound tag", err)
	}

	calls, removed := service.snapshot()
	if len(calls) != 2 || calls[0].tag != "vless-a" || calls[1].tag != "vless-b" {
		t.Fatalf("HandlerService call sequence = %v, want [vless-a vless-b]", calls)
	}
	if !equalStrings(removed, []string{"vless-a"}) {
		t.Fatalf("successful removals = %v, want only prior successful target", removed)
	}
}

func TestDisableVLESSClientPreservesCancellationAndStopsAtCanceledTarget(t *testing.T) {
	service := &disableVLESSClientTestServer{
		blockTag: "vless-a",
		started:  make(chan struct{}),
	}
	provider := xray.NewUserProvider(startDisableVLESSClientTestServer(t, service))
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- DisableVLESSClient(ctx, provider, VLESSClientBinding{
			Email:       "cancel@example.test",
			InboundTags: []string{"vless-a", "vless-b"},
		})
	}()

	select {
	case <-service.started:
	case <-time.After(5 * time.Second):
		t.Fatal("HandlerService did not receive the first removal")
	}
	cancel()

	var err error
	select {
	case err = <-errCh:
	case <-time.After(5 * time.Second):
		t.Fatal("DisableVLESSClient() did not return after cancellation")
	}
	if err == nil {
		t.Fatal("DisableVLESSClient() error = nil, want cancellation")
	}
	if status.Code(err) != codes.Canceled {
		t.Fatalf("status.Code(DisableVLESSClient error) = %s, want %s", status.Code(err), codes.Canceled)
	}
	if !strings.Contains(err.Error(), `inbound_tag="vless-a"`) || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("DisableVLESSClient() error = %q, missing cancellation or failing tag", err)
	}

	calls, _ := service.snapshot()
	if len(calls) != 1 || calls[0].tag != "vless-a" {
		t.Fatalf("HandlerService calls after cancellation = %v, want only vless-a", calls)
	}
}

func TestDisableVLESSClientRejectsNoExplicitInboundTargets(t *testing.T) {
	err := DisableVLESSClient(context.Background(), nil, VLESSClientBinding{Email: "target@example.test"})
	if err == nil {
		t.Fatal("DisableVLESSClient() error = nil, want missing-target error")
	}
	if !strings.Contains(err.Error(), "no inbound targets") {
		t.Fatalf("DisableVLESSClient() error = %q, missing no-target context", err)
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
