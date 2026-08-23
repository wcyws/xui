// Package command defines the typed seam shared by Node IPC command
// registration and later command dispatch.
package command

import "context"

// Handler processes one opaque command payload and returns an opaque response.
// Framing, schema, and version validation are outside this contract.
type Handler func(context.Context, []byte) ([]byte, error)
