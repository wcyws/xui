package xray

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/node/xray/handler/command"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// RemoveInbound removes the handler identified by the caller's actual Xray tag.
// The endpoint and context are supplied by the caller; Xray owns tag lookup.
func (p *UserProvider) RemoveInbound(ctx context.Context, actualTag string) error {
	conn, err := grpc.DialContext(
		ctx,
		p.endpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return removeInboundError(p.endpoint, "dial", contextCause(ctx, err))
	}
	defer conn.Close()

	_, err = command.NewHandlerServiceClient(conn).RemoveInbound(ctx, &command.RemoveInboundRequest{Tag: actualTag})
	if err != nil {
		return removeInboundError(p.endpoint, "remove-inbound", contextCause(ctx, err))
	}
	return nil
}

func contextCause(ctx context.Context, cause error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return cause
}

func removeInboundError(endpoint, phase string, cause error) error {
	return fmt.Errorf(
		"xray user: module=xray function=RemoveInbound endpoint=%q phase=%s: %w",
		endpoint,
		phase,
		cause,
	)
}
