package xray

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/node/xray/handler/command"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ListInboundTags reads actual handlers without requesting configuration or
// authentication. An RPC failure is never an empty successful observation.
func (p *UserProvider) ListInboundTags(ctx context.Context) ([]string, error) {
	conn, err := grpc.DialContext(ctx, p.endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, fmt.Errorf("xray list inbound tags dial: %w", err)
	}
	defer conn.Close()
	response, err := command.NewHandlerServiceClient(conn).ListInbounds(ctx, &command.ListInboundsRequest{IsOnlyTags: true})
	if err != nil {
		return nil, fmt.Errorf("xray list inbound tags RPC: %w", err)
	}
	tags := make([]string, 0, len(response.GetInbounds()))
	for _, inbound := range response.GetInbounds() {
		tags = append(tags, inbound.GetTag())
	}
	return tags, nil
}
