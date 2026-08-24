package xray

import (
	"context"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray/stats/command"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type statsTestServer struct {
	command.UnimplementedStatsServiceServer
	request  *command.QueryStatsRequest
	response *command.QueryStatsResponse
	err      error
}

func (s *statsTestServer) QueryStats(_ context.Context, request *command.QueryStatsRequest) (*command.QueryStatsResponse, error) {
	s.request = request
	if s.err != nil {
		return nil, s.err
	}
	return s.response, nil
}

func startStatsTestServer(t *testing.T, service *statsTestServer) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for stats gRPC server: %v", err)
	}
	server := grpc.NewServer()
	command.RegisterStatsServiceServer(server, service)
	go func() {
		_ = server.Serve(listener)
	}()
	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
	})
	return listener.Addr().String()
}

func TestStatsProviderQueryStatsForwardsRequestAndMapsResponse(t *testing.T) {
	service := &statsTestServer{
		response: &command.QueryStatsResponse{
			Stat: []*command.Stat{
				{Name: "user>>>alice>>>traffic>>>uplink", Value: 123},
				{Name: "user>>>alice>>>traffic>>>downlink", Value: 456},
			},
		},
	}
	endpoint := startStatsTestServer(t, service)
	provider := NewStatsProvider(endpoint)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	got, err := provider.QueryStats(ctx, "user>>>alice", true)
	if err != nil {
		t.Fatalf("QueryStats() error = %v", err)
	}

	want := []RawStat{
		{Name: "user>>>alice>>>traffic>>>uplink", Value: 123},
		{Name: "user>>>alice>>>traffic>>>downlink", Value: 456},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("QueryStats() = %#v, want %#v", got, want)
	}
	if service.request == nil {
		t.Fatal("QueryStats() did not reach the production gRPC server")
	}
	if service.request.GetPattern() != "user>>>alice" {
		t.Fatalf("request pattern = %q, want %q", service.request.GetPattern(), "user>>>alice")
	}
	if !service.request.GetReset_() {
		t.Fatal("request reset = false, want true")
	}

	got, err = provider.QueryStats(ctx, "user>>>alice", false)
	if err != nil {
		t.Fatalf("QueryStats(reset=false) error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("QueryStats(reset=false) = %#v, want %#v", got, want)
	}
	if service.request.GetReset_() {
		t.Fatal("request reset = true, want false")
	}
}

func TestStatsProviderQueryStatsPreservesFailureContextAndCause(t *testing.T) {
	service := &statsTestServer{
		err: status.Error(codes.Unavailable, "stats service unavailable"),
	}
	endpoint := startStatsTestServer(t, service)
	provider := NewStatsProvider(endpoint)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	got, err := provider.QueryStats(ctx, "user>>>alice", false)
	if err == nil {
		t.Fatal("QueryStats() error = nil, want gRPC failure")
	}
	if got != nil {
		t.Fatalf("QueryStats() stats = %#v, want nil on failure", got)
	}
	message := err.Error()
	for _, want := range []string{
		"module=xray",
		"function=QueryStats",
		"endpoint=\"" + endpoint + "\"",
		"phase=query",
		"stats service unavailable",
	} {
		if !strings.Contains(message, want) {
			t.Fatalf("QueryStats() error = %q, missing %q", message, want)
		}
	}
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("status.Code(QueryStats error) = %s, want %s", status.Code(err), codes.Unavailable)
	}
}
