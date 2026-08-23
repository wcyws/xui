package common

import (
	"sync"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	EventCommandRegister                      = "NODE_IPC_COMMAND_REGISTER"
	CodeCommandAlreadyRegistered derrors.Code = "node.ipc_command_already_registered"

	commandRegistryRegisterOp = "ipc.CommandRegistry.RegisterCommand"
)

// CommandRegistry stores process-local command handlers by their exact names.
type CommandRegistry struct {
	mu       sync.RWMutex
	handlers map[string]command.Handler
}

// NewCommandRegistry creates an empty command registry.
func NewCommandRegistry() *CommandRegistry {
	return &CommandRegistry{handlers: make(map[string]command.Handler)}
}

// RegisterCommand installs handler under name. A name can be registered only
// once; a duplicate attempt returns a structured error and leaves the
// original handler installed.
func (r *CommandRegistry) RegisterCommand(name string, handler command.Handler) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.handlers[name]; exists {
		return derrors.New(CodeCommandAlreadyRegistered, "command already registered").
			WithOp(commandRegistryRegisterOp).
			WithContext("event", EventCommandRegister, "name", name)
	}
	r.handlers[name] = handler
	return nil
}

// LookupCommand returns the handler registered under name, if any.
func (r *CommandRegistry) LookupCommand(name string) (command.Handler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handler, ok := r.handlers[name]
	return handler, ok
}
