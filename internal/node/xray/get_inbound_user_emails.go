package xray

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/node/xray/handler/command"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// GetInboundUserEmails reads the current statistics identities of every user
// in the specified running Xray inbound.
func (p *UserProvider) GetInboundUserEmails(ctx context.Context, actualTag string) ([]string, error) {
	conn, err := grpc.DialContext(
		ctx,
		p.endpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, getInboundUserEmailsError(p.endpoint, "dial", err)
	}
	defer conn.Close()

	response, err := command.NewHandlerServiceClient(conn).GetInboundUsers(ctx, &command.GetInboundUserRequest{Tag: actualTag})
	if err != nil {
		if ctx.Err() != nil {
			err = fmt.Errorf("%w: %w", ctx.Err(), err)
		}
		return nil, getInboundUserEmailsError(p.endpoint, "get-inbound-users", err)
	}

	emails := make([]string, 0, len(response.GetUsers()))
	for _, user := range response.GetUsers() {
		emails = append(emails, user.GetEmail())
	}
	return emails, nil
}

func getInboundUserEmailsError(endpoint, phase string, cause error) error {
	return fmt.Errorf(
		"xray user: module=xray function=GetInboundUserEmails endpoint=%q phase=%s: %w",
		endpoint,
		phase,
		cause,
	)
}
