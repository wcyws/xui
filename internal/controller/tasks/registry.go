package tasks

import (
	"context"
	"sync"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

const (
	// EventTaskHandlerRegister identifies task handler registration diagnostics.
	EventTaskHandlerRegister = "TASK_HANDLER_REGISTER"
	// CodeTaskHandlerAlreadyRegistered identifies a duplicate task handler kind.
	CodeTaskHandlerAlreadyRegistered derrors.Code = "controller.task_handler_already_registered"

	taskHandlerRegistryRegisterOp = "tasks.HandlerRegistry.RegisterHandler"
)

// Handler processes a complete Controller task.
type Handler func(context.Context, contracttask.Task) error

// HandlerRegistry stores process-local task handlers by their exact kinds.
type HandlerRegistry struct {
	mu       sync.RWMutex
	handlers map[string]Handler
}

// NewHandlerRegistry creates an empty caller-owned task handler registry.
func NewHandlerRegistry() *HandlerRegistry {
	return &HandlerRegistry{handlers: make(map[string]Handler)}
}

// RegisterHandler installs handler under kind. A kind can be registered only
// once; a duplicate attempt returns a structured error and leaves the
// original handler installed.
func (r *HandlerRegistry) RegisterHandler(kind string, handler Handler) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.handlers[kind]; exists {
		return derrors.New(CodeTaskHandlerAlreadyRegistered, "task handler kind already registered").
			WithOp(taskHandlerRegistryRegisterOp).
			WithContext("event", EventTaskHandlerRegister, "kind", kind)
	}
	r.handlers[kind] = handler
	return nil
}

// LookupHandler returns the handler registered under kind, if any.
func (r *HandlerRegistry) LookupHandler(kind string) (Handler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handler, ok := r.handlers[kind]
	return handler, ok
}
