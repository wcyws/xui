package xray

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestOnlineRPCUnimplementedRemainsFailure(t *testing.T) {
	endpoint := startStatsTestServer(t, &statsTestServer{})
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	got, err := NewStatsProvider(endpoint).GetAllOnlineUsers(ctx)
	if got != nil || status.Code(err) != codes.Unimplemented {
		t.Fatalf("%v %v", got, err)
	}
}
