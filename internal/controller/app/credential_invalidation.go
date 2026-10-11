package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/wcyws/xui/internal/controller/credentials"
)

type credentialConnectionCloser interface{ CloseConnection(string) error }

const EventAppWireCredentialInvalidation = "APP_WIRE_CREDENTIAL_INVALIDATION"

// WireCredentialInvalidation binds this Controller's PM02 source to its
// existing shared manager. Each exact Node is attempted even after a failure.
func WireCredentialInvalidation(events *credentials.ChangeEvents, pool credentialConnectionCloser) func() {
	unbind := events.Bind(func(_ context.Context, nodeIDs []string) error {
		var failures []error
		for _, nodeID := range nodeIDs {
			if err := pool.CloseConnection(nodeID); err != nil {
				failures = append(failures, err)
			}
		}
		return errors.Join(failures...)
	})
	slog.Debug(EventAppWireCredentialInvalidation)
	return unbind
}
