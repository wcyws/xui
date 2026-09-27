package xray

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/node/xray/handler/command"
	"github.com/wcyws/xui/internal/node/xray/handler/protocol"
	"github.com/wcyws/xui/internal/node/xray/handler/serial"
	"github.com/wcyws/xui/internal/node/xray/handler/vless"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

// VLESSUser is the authentication user from the same running configuration as
// the inbound tag. CoreEmail is the Xray statistics identity.
type VLESSUser struct {
	UUID      string
	CoreEmail string
	Flow      string
}

// AddVLESSUser adds one authentication user to the specified Xray inbound.
func (p *UserProvider) AddVLESSUser(ctx context.Context, inboundTag string, user VLESSUser) error {
	if user.CoreEmail == "" {
		return fmt.Errorf("xray user: module=xray function=AddVLESSUser: CoreEmail is empty")
	}

	conn, err := grpc.DialContext(
		ctx,
		p.endpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return addVLESSUserError(p.endpoint, "dial", err)
	}
	defer conn.Close()

	account := &vless.Account{Id: user.UUID, Flow: user.Flow}
	accountValue, err := proto.Marshal(account)
	if err != nil {
		return addVLESSUserError(p.endpoint, "encode-account", err)
	}
	operation := &command.AddUserOperation{User: &protocol.User{
		Email: user.CoreEmail,
		Account: &serial.TypedMessage{
			Type:  string(account.ProtoReflect().Descriptor().FullName()),
			Value: accountValue,
		},
	}}
	operationValue, err := proto.Marshal(operation)
	if err != nil {
		return addVLESSUserError(p.endpoint, "encode-operation", err)
	}

	_, err = command.NewHandlerServiceClient(conn).AlterInbound(
		ctx,
		&command.AlterInboundRequest{
			Tag: inboundTag,
			Operation: &serial.TypedMessage{
				Type:  string(operation.ProtoReflect().Descriptor().FullName()),
				Value: operationValue,
			},
		},
	)
	if err != nil {
		return addVLESSUserError(p.endpoint, "alter-inbound", err)
	}
	return nil
}

func addVLESSUserError(endpoint, phase string, cause error) error {
	return fmt.Errorf(
		"xray user: module=xray function=AddVLESSUser endpoint=%q phase=%s: %w",
		endpoint,
		phase,
		cause,
	)
}
