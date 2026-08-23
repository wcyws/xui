// Package command defines the typed seam shared by Node IPC command
// registration and later command dispatch.
package command

import "context"

// SchemaVersionV1 is the one command request schema version currently
// supported by Node IPC.
const SchemaVersionV1 = "command.xui/v1"

// CommandRequest is the minimum request contract shared by Node IPC command
// validation and future dispatch.
type CommandRequest struct {
	SchemaVersion string `json:"schema_version"`
}

// Handler processes one opaque command payload and returns an opaque response.
// Framing remains outside this contract; request schema and version validation
// use CommandRequest and SchemaVersionV1.
type Handler func(context.Context, []byte) ([]byte, error)
