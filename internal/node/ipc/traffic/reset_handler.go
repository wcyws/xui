package traffic

import (
	"context"
	"encoding/json"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contract "github.com/wcyws/xui/internal/contracts/traffic"
)

type NodeCycleResetter interface {
	ResetNodeCycle(context.Context, contract.NodeResetRequest) (contract.NodeResetResponse, error)
}

func NewNodeResetHandler(owner NodeCycleResetter) command.Handler {
	return func(ctx context.Context, raw []byte) ([]byte, error) {
		var envelope command.CommandRequest
		if err := json.Unmarshal(raw, &envelope); err != nil {
			return nil, nodeResetError(err)
		}
		request, err := contract.DecodeNodeResetRequest(envelope.Payload)
		if err != nil {
			return nil, nodeResetError(err)
		}
		result, resetErr := owner.ResetNodeCycle(ctx, request)
		data, err := json.Marshal(result)
		if err != nil {
			return nil, nodeResetError(err)
		}
		if resetErr != nil {
			return data, nodeResetError(resetErr)
		}
		return data, nil
	}
}
func nodeResetError(cause error) error {
	return derrors.New("node.traffic_reset_failed", "Node traffic reset failed").WithOp("ipc.HandleTrafficReset").WithContext("event", "CMD_TRAFFIC_RESET").WithWrap(cause)
}
