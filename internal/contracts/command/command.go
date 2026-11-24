// Package command defines the typed seam shared by Node IPC command
// registration and later command dispatch.
package command

import (
	"context"
	"encoding/json"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// SchemaVersionV1 is the one command request schema version currently
// supported by Node IPC.
const SchemaVersionV1 = "command.xui/v1"

// RuntimeConfirmationCommand requests only the existing live confirmation section.
const RuntimeConfirmationCommand = "runtime.confirmation"

// CommandRequest is the newline-delimited JSON request accepted by Node IPC
// command dispatch.
type CommandRequest struct {
	SchemaVersion string          `json:"schema_version"`
	RequestID     string          `json:"request_id"`
	Command       string          `json:"command"`
	Payload       json.RawMessage `json:"payload"`
}

// ResponseType identifies the one unary response frame currently supported by
// Node IPC. The value also reserves the discriminator for future log frames.
const ResponseType = "response"

// CommandResponse is the one final response frame written for a command
// request.
type CommandResponse struct {
	Type      string          `json:"type"`
	RequestID string          `json:"request_id"`
	OK        bool            `json:"ok"`
	Data      json.RawMessage `json:"data,omitempty"`
	Error     *CommandError   `json:"error,omitempty"`
}

// CommandError is the safe wire view of a command failure. It intentionally
// has no operation, cause, panic, or debug fields.
type CommandError struct {
	Code    derrors.Code       `json:"code"`
	Message string             `json:"message"`
	Context []derrors.KeyValue `json:"context"`
}

// Handler processes one opaque command request and returns an opaque response.
// Framing remains outside this contract; request schema and version validation
// use CommandRequest and SchemaVersionV1.
type Handler func(context.Context, []byte) ([]byte, error)
