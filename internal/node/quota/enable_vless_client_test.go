package quota

import (
	"context"
	"net"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/node/xray/handler/command"
	"github.com/wcyws/xui/internal/node/xray/handler/vless"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

type enableVLESSClientTestServer struct {
	command.UnimplementedHandlerServiceServer
	mu    sync.Mutex
	calls []VLESSClientEnableTarget
}

func (s *enableVLESSClientTestServer) AlterInbound(_ context.Context, request *command.AlterInboundRequest) (*command.AlterInboundResponse, error) {
	operation := new(command.AddUserOperation)
	if err := proto.Unmarshal(request.GetOperation().GetValue(), operation); err != nil {
		return nil, err
	}
	account := new(vless.Account)
	if err := proto.Unmarshal(operation.GetUser().GetAccount().GetValue(), account); err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.calls = append(s.calls, VLESSClientEnableTarget{
		InboundTag: request.GetTag(),
		User: xray.VLESSUser{
			UUID: account.GetId(), CoreEmail: operation.GetUser().GetEmail(), Flow: account.GetFlow(),
		},
	})
	s.mu.Unlock()
	return &command.AlterInboundResponse{}, nil
}

func TestEnableVLESSClientPassesEachTargetUnchanged(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	service := &enableVLESSClientTestServer{}
	server := grpc.NewServer()
	command.RegisterHandlerServiceServer(server, service)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { server.Stop(); _ = listener.Close() })

	targets := []VLESSClientEnableTarget{
		{InboundTag: "first", User: xray.VLESSUser{UUID: "11111111-1111-4111-8111-111111111111", CoreEmail: "first@example.test", Flow: ""}},
		{InboundTag: "second", User: xray.VLESSUser{UUID: "22222222-2222-4222-8222-222222222222", CoreEmail: "second@example.test", Flow: "xtls-rprx-vision"}},
	}
	if err := EnableVLESSClient(context.Background(), xray.NewUserProvider(listener.Addr().String()), targets); err != nil {
		t.Fatalf("EnableVLESSClient() = %v", err)
	}
	service.mu.Lock()
	got := append([]VLESSClientEnableTarget(nil), service.calls...)
	service.mu.Unlock()
	if !reflect.DeepEqual(got, targets) {
		t.Fatalf("Core AddUser calls = %+v, want %+v", got, targets)
	}
}

func TestEnableVLESSClientRejectsNoTargets(t *testing.T) {
	err := EnableVLESSClient(context.Background(), nil, nil)
	if err == nil || !strings.Contains(err.Error(), "no inbound targets") {
		t.Fatalf("EnableVLESSClient() = %v, want missing targets error", err)
	}
}
