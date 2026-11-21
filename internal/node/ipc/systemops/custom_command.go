package systemops

import (
	"context"
	"encoding/json"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contract "github.com/wcyws/xui/internal/contracts/systemops"
)

type CommandRunner interface {
	RunCustomCommand(context.Context, contract.CommandRequest) (contract.CommandResult, error)
}

func NewCustomCommandHandler(nodeID string, service CommandRunner) command.Handler {
	return func(ctx context.Context, raw []byte) ([]byte, error) {
		var envelope command.CommandRequest
		if json.Unmarshal(raw, &envelope) != nil || envelope.Command != contract.Command {
			return nil, commandError("command.request_invalid", nil)
		}
		request, err := contract.DecodeCommandRequest(envelope.Payload)
		if err != nil {
			return nil, commandError("command.request_invalid", err)
		}
		if request.NodeID != nodeID {
			return nil, commandError("command.node_mismatch", nil)
		}
		r, runErr := service.RunCustomCommand(ctx, request)
		data, err := json.Marshal(r)
		if err != nil {
			return nil, commandError("command.result_failed", err)
		}
		if runErr != nil {
			return data, commandError(r.ErrorCode, runErr)
		}
		return data, nil
	}
}

func commandError(code string, cause error) error {
	return derrors.New(derrors.Code(code), "System command failed").WithOp("ipc.HandleCustomCommand").WithWrap(cause)
}
