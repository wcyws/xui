package common

import (
	"context"
	"fmt"
)

// ServeCommands accepts command connections until ctx is canceled or the
// listener fails. Each connection is dispatched independently.
func ServeCommands(ctx context.Context, listener *UnixListener, registry *CommandRegistry) error {
	done := make(chan struct{})
	cancelCloseStarted := make(chan struct{})
	listenerClosed := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			close(cancelCloseStarted)
			_ = listener.Close()
			close(listenerClosed)
		case <-done:
		}
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-cancelCloseStarted:
				<-listenerClosed
				return nil
			default:
				return fmt.Errorf("accept command connection: %w", err)
			}
		}
		go func() {
			_ = registry.HandleCommand(conn)
		}()
	}
}
