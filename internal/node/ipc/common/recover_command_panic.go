package common

import (
	"context"
	"log/slog"
	"runtime/debug"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventCommandPanic identifies a recovered command-handler panic in
	// diagnostics.
	EventCommandPanic = "COMMAND_PANIC"
	// CodeCommandPanic identifies a recovered command-handler panic in the
	// structured error returned to the command path.
	CodeCommandPanic derrors.Code = "node.ipc_command_panic"

	commandPanicOp = "ipc.RecoverCommandPanic"
)

// RecoverCommandPanic wraps a command handler so one handler panic becomes a
// stable command error while the panic stack remains available for debugging.
func RecoverCommandPanic(handler command.Handler) command.Handler {
	return func(ctx context.Context, payload []byte) (response []byte, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Debug(
					EventCommandPanic,
					"op", commandPanicOp,
					"stack", string(debug.Stack()),
				)
				response = nil
				err = derrors.New(CodeCommandPanic, "command handler panicked").
					WithOp(commandPanicOp).
					WithContext("event", EventCommandPanic)
			}
		}()

		return handler(ctx, payload)
	}
}
