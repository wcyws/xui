package xray

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/node/xray/handler/command"
	"github.com/wcyws/xui/internal/node/xray/handler/serial"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

// UserProvider removes VLESS authentication users through Xray's HandlerService.
// The endpoint is supplied by the caller and is not read from configuration.
type UserProvider struct {
	endpoint string
}

// NewUserProvider returns a provider for the supplied Xray gRPC endpoint.
func NewUserProvider(endpoint string) *UserProvider {
	return &UserProvider{endpoint: endpoint}
}

// RemoveVLESSUser removes the user identified by email from an Xray inbound.
// Xray owns email lookup and normalization; this method sends one AlterInbound
// request and preserves failures from dialing, encoding, or the RPC.
func (p *UserProvider) RemoveVLESSUser(ctx context.Context, inboundTag, email string) error {
	conn, err := grpc.DialContext(
		ctx,
		p.endpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return removeVLESSUserError(p.endpoint, "dial", err)
	}
	defer conn.Close()

	operation := &command.RemoveUserOperation{Email: email}
	value, err := proto.Marshal(operation)
	if err != nil {
		return removeVLESSUserError(p.endpoint, "encode", err)
	}

	_, err = command.NewHandlerServiceClient(conn).AlterInbound(
		ctx,
		&command.AlterInboundRequest{
			Tag: inboundTag,
			Operation: &serial.TypedMessage{
				Type:  string(operation.ProtoReflect().Descriptor().FullName()),
				Value: value,
			},
		},
	)
	if err != nil {
		return removeVLESSUserError(p.endpoint, "alter-inbound", err)
	}
	return nil
}

func removeVLESSUserError(endpoint, phase string, cause error) error {
	return fmt.Errorf(
		"xray user: module=xray function=RemoveVLESSUser endpoint=%q phase=%s: %w",
		endpoint,
		phase,
		cause,
	)
}
