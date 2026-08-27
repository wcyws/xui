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
	// CommandSlotList is the registered name for the read-only slot list
	// command.
	CommandSlotList = "slot.list"
	// EventCommandSlotList identifies the slot list command in diagnostics.
	EventCommandSlotList = "CMD_SLOT_LIST"
	// CodeSlotListRequestInvalid identifies a slot list request that cannot be
	// decoded by the handler.
	CodeSlotListRequestInvalid derrors.Code = "node.ipc_slot_list_request_invalid"

	slotListHandlerOperation = "ipc.HandleSlotList"
)

// SlotListProvider is the N07-F01 read-only slot service seam consumed by the
// command handler.
type SlotListProvider interface {
	GetSlots() (stateslots.SlotPair, error)
}

// NewSlotListHandler adapts the N07-F01 slot provider to the shared command
// handler contract. Request version validation remains owned by N02-F04 and
// N02-F03.
func NewSlotListHandler(provider SlotListProvider) command.Handler {
	return func(_ context.Context, payload []byte) ([]byte, error) {
		var request command.CommandRequest
		if err := json.Unmarshal(payload, &request); err != nil {
			return nil, derrors.New(CodeSlotListRequestInvalid, "slot list request is invalid").
				WithOp(slotListHandlerOperation).
				WithContext("event", EventCommandSlotList).
				WithWrap(err)
		}

		pair, providerErr := provider.GetSlots()
		response, err := json.Marshal(pair)
		if err != nil {
			return nil, err
		}
		return response, providerErr
	}
}
