package xray

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/node/xray/stats/command"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// GetAllOnlineUsers returns complete official online keys. Successful emptiness
// remains a non-nil slice; endpoint ownership and deadlines belong to the caller.
func (p *StatsProvider) GetAllOnlineUsers(ctx context.Context) ([]string, error) {
	conn, err := grpc.DialContext(ctx, p.endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, fmt.Errorf("xray GetAllOnlineUsers phase=dial endpoint=%q: %w", p.endpoint, err)
	}
	defer conn.Close()
	response, err := command.NewStatsServiceClient(conn).GetAllOnlineUsers(ctx, &command.GetAllOnlineUsersRequest{})
	if err != nil {
		return nil, fmt.Errorf("xray GetAllOnlineUsers phase=query endpoint=%q: %w", p.endpoint, err)
	}
	return append([]string{}, response.GetUsers()...), nil
}
