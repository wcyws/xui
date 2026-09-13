// Package deployment contains Node deployment IPC command handlers.
package deployment

import (
	"context"
	"encoding/json"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

const (
	// CommandRuntimeStatus is the registered name for the running-state command.
	CommandRuntimeStatus = "runtime.status"
	// EventCommandRuntimeStatus identifies the runtime status command in
	// diagnostics.
	EventCommandRuntimeStatus = "CMD_RUNTIME_STATUS"
	// CodeRuntimeStatusRequestInvalid identifies a runtime status request that
	// cannot be decoded by the handler.
	CodeRuntimeStatusRequestInvalid derrors.Code = "node.ipc_runtime_status_request_invalid"

	runtimeStatusHandlerOperation = "ipc.HandleRuntimeStatus"
)

// RunningConfigProvider is the N07-F01 running-state service seam consumed by
// the command handler.
type RunningConfigProvider interface {
	GetRunningConfig() (*stateslots.RunningConfigState, error)
}

// NewRuntimeStatusHandler adapts the N07-F01 running-state provider to the
// shared command handler contract. Request version validation remains owned by
// N02-F04 and N02-F03.
func NewRuntimeStatusHandler(provider RunningConfigProvider) command.Handler {
	return func(_ context.Context, payload []byte) ([]byte, error) {
		var request command.CommandRequest
		if err := json.Unmarshal(payload, &request); err != nil {
			return nil, derrors.New(CodeRuntimeStatusRequestInvalid, "runtime status request is invalid").
				WithOp(runtimeStatusHandlerOperation).
				WithContext("event", EventCommandRuntimeStatus).
				WithWrap(err)
		}

		state, providerErr := provider.GetRunningConfig()
		response, err := json.Marshal(state)
		if err != nil {
			return nil, err
		}
		return response, providerErr
	}
}
