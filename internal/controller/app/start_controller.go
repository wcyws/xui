package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"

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
func StartController(ctx context.Context, controller *Controller) (resultErr error) {
	childCtx, cancel := context.WithCancel(ctx)
	defer func() { resultErr = errors.Join(resultErr, closeControllerConnectionManager(controller)) }()
	defer cancel()

	handler := &controllerHTTPRequests{handler: httpapi.BuildRouter(controller.Services), ctx: childCtx, accepting: true}
	defer func() { cancel(); handler.stopAndWait(); slog.Info("CONTROLLER_HOLDER_DRAINED", "holder", "http_sse") }()
	if controller.Services.ControllerRecovery != nil {
		if err := controller.Services.ControllerRecovery.RecoverInterrupted(childCtx); err != nil {
			return startControllerError(err)
		}
	}
	if controller.nodeRecovery != nil {
		if err := controller.nodeRecovery.RecoverInterrupted(childCtx); err != nil {
			return err
		}
	}
	if controller.nodeDD != nil {
		if err := controller.nodeDD.RecoverInterrupted(childCtx); err != nil {
			return startControllerError(err)
		}
	}
	if controller.certificates != nil {
		if err := controller.certificates.RecoverInterruptedDNS(childCtx); err != nil {
			return startControllerError(err)
		}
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
	if controller.coreVersions != nil {
		if err := controller.coreVersions.RecoverInterrupted(childCtx); err != nil {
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
		defer func() { cancel(); <-done; slog.Info("CONTROLLER_HOLDER_DRAINED", "holder", "proxy_probe") }()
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
			if err := controller.networkTuning.RecoverInterruptedRouteTuning(childCtx); err != nil {
				return startControllerError(err)
			}
		}
		if controller.commandTemplates != nil {
			if err := controller.commandTemplates.RecoverInterrupted(childCtx); err != nil {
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
		defer func() {
			cancel()
			controller.dispatcher.Shutdown()
			slog.Info("CONTROLLER_HOLDER_DRAINED", "holder", "tasks")
		}()
	}

	if controller.clientCycles != nil {
		done := make(chan struct{})
		go func() { defer close(done); controller.clientCycles.Run(childCtx) }()
		defer func() { cancel(); <-done; slog.Info("CONTROLLER_HOLDER_DRAINED", "holder", "client_cycles") }()
	}

	if isNilLike(controller.NodePollingScheduler) {
		logNodePollingUnavailable(errNodePollingUnavailable)
	} else if cause := controller.NodePollingScheduler.ScheduleNodePolling(childCtx); cause != nil {
		logNodePollingUnavailable(cause)
	} else if waiter, ok := controller.NodePollingScheduler.(interface{ Wait() }); ok {
		defer func() { cancel(); waiter.Wait(); slog.Info("CONTROLLER_HOLDER_DRAINED", "holder", "node_polling") }()
	}

	serverErr := controller.HTTPServer.Start(childCtx, handler)
	cancel()
	handler.stopAndWait()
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

func closeControllerConnectionManager(controller *Controller) error {
	if controller == nil {
		return nil
	}
	if controller.unbindCredentialInvalidation != nil {
		controller.unbindCredentialInvalidation()
	}
	if controller.connectionManager != nil {
		err := controller.connectionManager.Close()
		if err == nil {
			slog.Info("CONTROLLER_HOLDER_DRAINED", "holder", "ssh")
		}
		return err
	}
	return nil
}

// ReleaseUnstartedResources is for the root's failed recovery first round or
// receipt write, before StartController has acquired lifecycle ownership.
func (c *Controller) ReleaseUnstartedResources() error { return closeControllerConnectionManager(c) }

// Server.Shutdown may close sockets after its bound without waiting for the
// handler goroutines themselves. The DB owner requires actual completion.
// Admission and WaitGroup.Add share the lock so no late handler borrows the
// old generation after stopAndWait begins.
type controllerHTTPRequests struct {
	handler   http.Handler
	ctx       context.Context
	mu        sync.Mutex
	accepting bool
	active    sync.WaitGroup
}

func (h *controllerHTTPRequests) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	if !h.accepting || h.ctx.Err() != nil {
		h.mu.Unlock()
		http.Error(w, "Controller is stopping", http.StatusServiceUnavailable)
		return
	}
	h.active.Add(1)
	h.mu.Unlock()
	defer h.active.Done()
	h.handler.ServeHTTP(w, r)
}
func (h *controllerHTTPRequests) stopAndWait() {
	h.mu.Lock()
	h.accepting = false
	h.mu.Unlock()
	h.active.Wait()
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
