package app

import (
	"context"
	"errors"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/httpapi"
)

const (
	// EventAppComponentUnavailable identifies an optional Controller component
	// that could not be made available during startup.
	EventAppComponentUnavailable = "APP_COMPONENT_UNAVAILABLE"
	// EventAppStart identifies a hard Controller listener start failure.
	EventAppStart = "APP_START"
	// EventAppShutdown identifies normal or failed context-driven shutdown.
	EventAppShutdown = "APP_SHUTDOWN"

	// CodeAppStart identifies a hard Controller listener start failure.
	CodeAppStart derrors.Code = "APP_START"
	// CodeAppShutdown identifies a Controller shutdown failure after caller
	// context cancellation.
	CodeAppShutdown derrors.Code = "APP_SHUTDOWN"
)

var errNodePollingUnavailable = errors.New("node polling scheduler is unavailable")

// StartController builds the Controller router once, starts the optional
// polling scheduler, and blocks in the caller-owned HTTP server until it
// exits. HTTP, polling and accepted Push execution share the derived process
// context. Push tasks are collected before the shared SSH manager is closed;
// the caller can then close its database.
func StartController(ctx context.Context, controller *Controller) error {
	childCtx, cancel := context.WithCancel(ctx)
	defer closeControllerConnectionManager(controller)
	defer cancel()

	handler := httpapi.BuildRouter(controller.Services)
	if controller.certificates != nil {
		if err := controller.certificates.RecoverInterrupted(childCtx); err != nil {
			return startControllerError(err)
		}
	}
	if controller.deployment != nil {
		if err := controller.deployment.RecoverInterrupted(childCtx); err != nil {
			return startControllerError(err)
		}
	}
	if controller.bootstrap != nil {
		if err := controller.bootstrap.RecoverInterrupted(childCtx); err != nil {
			return startControllerError(err)
		}
	}
	if controller.clientReset != nil {
		if err := controller.clientReset.RecoverInterrupted(childCtx); err != nil {
			return startControllerError(err)
		}
	}
	if controller.nodeReset != nil {
		if err := controller.nodeReset.RecoverInterrupted(childCtx); err != nil {
			return startControllerError(err)
		}
	}
	if controller.probeService != nil {
		if err := controller.probeService.RecoverInterrupted(childCtx); err != nil {
			return startControllerError(err)
		}
	}
	if controller.proxyProber != nil {
		done := make(chan struct{})
		go func() { defer close(done); controller.proxyProber.Run(childCtx) }()
		defer func() { cancel(); <-done }()
	}
	if controller.dispatcher != nil {
		if controller.providerCleanup != nil {
			if err := controller.providerCleanup.RecoverInterrupted(childCtx); err != nil {
				return startControllerError(err)
			}
		}
		if controller.networkTuning != nil {
			if err := controller.networkTuning.RecoverInterrupted(childCtx); err != nil {
				return startControllerError(err)
			}
		}
		if controller.customCommand != nil {
			if err := controller.customCommand.RecoverInterrupted(childCtx); err != nil {
				return startControllerError(err)
			}
		}
		if controller.systemUpgrade != nil {
			if err := controller.systemUpgrade.RecoverInterrupted(childCtx); err != nil {
				return startControllerError(err)
			}
		}
		if controller.nodeReboot != nil {
			if err := controller.nodeReboot.RecoverInterrupted(childCtx); err != nil {
				return startControllerError(err)
			}
		}
		if controller.kernelDefault != nil {
			if err := controller.kernelDefault.RecoverInterrupted(childCtx); err != nil {
				return startControllerError(err)
			}
		}
		if controller.kernelInstall != nil {
			if err := controller.kernelInstall.RecoverInterrupted(childCtx); err != nil {
				return startControllerError(err)
			}
		}
		if controller.aptUpdate != nil {
			if err := controller.aptUpdate.RecoverInterrupted(childCtx); err != nil {
				return startControllerError(err)
			}
		}
		controller.dispatcher.Start(childCtx)
		defer func() { cancel(); controller.dispatcher.Shutdown() }()
	}

	if controller.clientCycles != nil {
		done := make(chan struct{})
		go func() { defer close(done); controller.clientCycles.Run(childCtx) }()
		defer func() { cancel(); <-done }()
	}

	if isNilLike(controller.NodePollingScheduler) {
		logNodePollingUnavailable(errNodePollingUnavailable)
	} else if cause := controller.NodePollingScheduler.ScheduleNodePolling(childCtx); cause != nil {
		logNodePollingUnavailable(cause)
	}

	serverErr := controller.HTTPServer.Start(childCtx, handler)
	if ctx.Err() != nil {
		if serverErr == nil {
			slog.Info(EventAppShutdown, "component", "http")
			return nil
		}
		slog.Error(EventAppShutdown, "component", "http", "cause", serverErr)
		return shutdownControllerError(serverErr)
	}
	if serverErr == nil {
		return nil
	}

	cancel()
	slog.Error(EventAppStart, "component", serverErrorComponent(serverErr), "cause", serverErr)
	return startControllerError(serverErr)
}

func closeControllerConnectionManager(controller *Controller) {
	if controller == nil {
		return
	}
	if controller.unbindCredentialInvalidation != nil {
		controller.unbindCredentialInvalidation()
	}
	if controller.connectionManager != nil {
		_ = controller.connectionManager.Close()
	}
}

func logNodePollingUnavailable(cause error) {
	slog.Error(
		EventAppComponentUnavailable,
		"component", "node_polling",
		"cause", cause,
	)
}

func startControllerError(cause error) error {
	return derrors.New(CodeAppStart, "controller start failed").
		WithOp("app.StartController").
		WithContext(
			"event", EventAppStart,
			"phase", "http_server",
			"component", serverErrorComponent(cause),
		).
		WithWrap(cause)
}

func shutdownControllerError(cause error) error {
	return derrors.New(CodeAppShutdown, "controller shutdown failed").
		WithOp("app.StartController").
		WithContext(
			"event", EventAppShutdown,
			"phase", "http_server",
			"component", "http",
		).
		WithWrap(cause)
}

func serverErrorComponent(cause error) string {
	var componentErr *serverComponentError
	if errors.As(cause, &componentErr) {
		return componentErr.component
	}
	return "http"
}
