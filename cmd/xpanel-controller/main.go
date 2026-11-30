package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/credentials"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := runController(ctx, os.Args[1:], os.Environ()); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runController(ctx context.Context, args, environment []string) (resultErr error) {
	configPath, err := parseConfigPath(args)
	if err != nil {
		return err
	}

	cfg, err := app.LoadControllerConfig(configPath, environmentMap(environment))
	if err != nil {
		return err
	}
	codec, err := app.LoadControllerSecretCodec(cfg)
	if err != nil {
		return err
	}
	certificate, err := app.LoadControllerTLSCertificate(cfg)
	if err != nil {
		return err
	}
	spaHandler, err := app.LoadEmbeddedSPA()
	if err != nil {
		return err
	}

	db, err := openControllerState(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() {
		if db != nil {
			resultErr = errors.Join(resultErr, db.Close())
		}
	}()
	var controller *app.Controller
	var recovery *backup.RecoveryService
	// Keep the current restore receipt while its new service generation owns
	// the listeners. A failed Start must correct that same receipt and retain
	// an explicit local unavailable result, rather than leave complete behind.
	var restoredTaskID, restoredDirectory string
	var restoredResult backup.RestoreResult
	for {
		if controller == nil {
			controller, recovery, err = buildControllerGeneration(ctx, cfg, codec, certificate, spaHandler, db)
			if err != nil {
				return err
			}
		}
		generationCtx, cancel := context.WithCancel(ctx)
		finished := make(chan error, 1)
		go func(c *app.Controller) { finished <- app.StartController(generationCtx, c) }(controller)
		var request *backup.RestoreRequest
		select {
		case err := <-finished:
			cancel()
			if restoredTaskID != "" && (err != nil || ctx.Err() == nil) {
				if err == nil {
					err = errors.New("restored Controller service stopped without process cancellation")
				}
				restoredResult.Outcome = "unknown"
				restoredResult.ErrorCode = "controller.restore_service_start_failed"
				persist, cancelPersistence := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
				writeErr := backup.RecordRestoreResult(persist, db, restoredTaskID, restoredResult, true)
				cancelPersistence()
				return retainUnavailableRecovery(restoredDirectory, restoredResult, errors.Join(err, writeErr, recovery.DiscardPending()))
			}
			return errors.Join(err, recovery.DiscardPending())
		case request = <-recovery.Requests():
			// A new explicit request is admitted by the working generation;
			// subsequent failures belong to this request, not the previous one.
			restoredTaskID = ""
			cancel()
		}
		drainErr := <-finished
		controller = nil // all old services, pools and readers are now retired
		value := backup.RestoreResult{Outcome: "failed", Source: request.Preview, ErrorCode: "controller.restore_failed"}
		if drainErr != nil || ctx.Err() != nil {
			value.Outcome = "unknown"
			value.ErrorCode = "controller.restore_drain_failed"
			persist, cancelPersistence := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			writeErr := backup.RecordRestoreResult(persist, db, request.TaskID, value, true)
			cancelPersistence()
			return errors.Join(drainErr, writeErr, request.Cleanup())
		}
		slog.Info("CONTROLLER_RECOVERY_DRAINED", "task_id", request.TaskID)
		snapshot, retainedDir, prepareErr := recovery.PrepareSwitch(ctx, request)
		if snapshot.Path != "" {
			value.RetainedCopy = backup.RetainedCopy(cfg.DatabasePath, snapshot.Path)
		}
		if prepareErr != nil {
			slog.Error("CONTROLLER_RECOVERY_FAILED", "phase", "prepare", "cause", prepareErr)
			if err := backup.RecordRestoreResult(ctx, db, request.TaskID, value, true); err != nil {
				return errors.Join(prepareErr, err, request.Cleanup())
			}
			if err := request.Cleanup(); err != nil {
				return err
			}
			continue // original DB is unchanged; build fresh services over it
		}
		closeErr := db.Close()
		db = nil
		if closeErr != nil {
			return retainUnavailableRecovery(retainedDir, value, errors.Join(closeErr, request.Cleanup()))
		}
		slog.Info("CONTROLLER_RECOVERY_DB_CLOSED", "task_id", request.TaskID)
		installed := false
		value.DatabaseInstalled = &installed
		installErr := storecore.RestoreControllerDB(cfg.DatabasePath, request.CandidatePath, retainedDir)
		if installErr == nil {
			installed = true
			slog.Info("CONTROLLER_RECOVERY_INSTALLED", "task_id", request.TaskID)
			db, installErr = openControllerState(ctx, cfg)
			if installErr == nil {
				controller, recovery, installErr = buildControllerGeneration(ctx, cfg, codec, certificate, spaHandler, db)
			}
		}
		if installErr != nil {
			slog.Error("CONTROLLER_RECOVERY_FAILED", "phase", "reopen", "cause", installErr)
			if db != nil {
				installErr = errors.Join(installErr, db.Close())
				db = nil
			}
			recoverErr := storecore.RecoverControllerDB(cfg.DatabasePath, snapshot.Path, retainedDir)
			if recoverErr == nil {
				db, recoverErr = openControllerState(ctx, cfg)
			}
			if recoverErr != nil {
				return retainUnavailableRecovery(retainedDir, value, errors.Join(installErr, recoverErr, request.Cleanup()))
			}
			restored := true
			value.OriginalRestored = &restored
			value.ErrorCode = "controller.restore_reopen_failed_original_restored"
			if err := backup.RecordRestoreResult(ctx, db, request.TaskID, value, true); err != nil {
				return retainUnavailableRecovery(retainedDir, value, errors.Join(installErr, err, request.Cleanup()))
			}
			if err := request.Cleanup(); err != nil {
				return err
			}
			controller = nil
			continue
		}
		slog.Info("CONTROLLER_RECOVERY_REBUILT", "task_id", request.TaskID)
		reconciled, reconcileErr := controller.ReconcileControllerRecovery(ctx, db)
		value.Reconciliation = &reconciled
		value.Outcome = "complete"
		value.ErrorCode = ""
		if reconcileErr != nil {
			value.Outcome = "partial"
			value.ErrorCode = "controller.restore_reconciliation_partial"
			slog.Error("CONTROLLER_RECOVERY_PARTIAL", "task_id", request.TaskID, "cause", reconcileErr)
		}
		persist, cancelPersistence := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		writeErr := backup.RecordRestoreResult(persist, db, request.TaskID, value, true)
		cancelPersistence()
		cleanupErr := request.Cleanup()
		if writeErr != nil || cleanupErr != nil {
			return retainUnavailableRecovery(retainedDir, value, errors.Join(writeErr, cleanupErr, controller.ReleaseUnstartedResources()))
		}
		slog.Info("CONTROLLER_RECOVERY_RECONCILED", "task_id", request.TaskID, "outcome", value.Outcome)
		restoredTaskID, restoredDirectory, restoredResult = request.TaskID, retainedDir, value
		// Only now may the new generation admit HTTP/Tasks and start normal
		// polling, fixed B and proxy checks. No old DB pointer is reused.
	}
}

func openControllerState(ctx context.Context, cfg app.ControllerConfig) (*sql.DB, error) {
	db, err := app.OpenControllerDB(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if _, err = app.RunControllerMigrations(ctx, db); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

func buildControllerGeneration(ctx context.Context, cfg app.ControllerConfig, codec credentials.SecretCodec, certificate *tls.Certificate, spa http.Handler, db *sql.DB) (*app.Controller, *backup.RecoveryService, error) {
	schema, err := storecore.ReadControllerSchema(ctx, db)
	if err != nil {
		return nil, nil, err
	}
	recovery := backup.NewRecoveryService(backup.NewPackageService(db, filepath.Dir(cfg.DatabasePath), backup.EffectiveConfig{
		DatabasePath: cfg.DatabasePath, DatabaseBusyTimeout: cfg.DatabaseBusyTimeout.String(), HTTPEnabled: cfg.HTTPEnabled, HTTPBindAddress: cfg.HTTPBindAddress, HTTPPort: cfg.HTTPPort,
		HTTPSEnabled: cfg.HTTPSEnabled, HTTPSBindAddress: cfg.HTTPSBindAddress, HTTPSPort: cfg.HTTPSPort, HTTPSCertificateFile: cfg.HTTPSCertificateFile, HTTPSPrivateKeyFile: cfg.HTTPSPrivateKeyFile,
	}, controllerSourceVersion()), codec, schema)
	transactor := storecore.NewTransactor(db)
	nodeRepository := storenodes.NewRepository(db, transactor)
	snapshotRepository := storesnapshots.NewRepository(db, transactor)
	reader := controllerdashboard.NewPersistedSummaryReader(nodeRepository, snapshotRepository, time.Now)
	server, err := buildHTTPServer(cfg, certificate)
	if err != nil {
		return nil, nil, err
	}
	controller, err := app.BuildController(app.Dependencies{DB: db, SecretCodec: codec, DashboardSummaryReader: reader, SPA: spa, HTTPServer: server, ControllerRecovery: recovery})
	if err != nil {
		return nil, nil, err
	}
	controller.NodePollingScheduler = app.NewProductionNodePollingScheduler(controller, db)
	return controller, recovery, nil
}

func controllerSourceVersion() string {
	// git archive expands this in the fixed source project, before Docker filters .git.
	const archiveRevision = "3aefe5415104635cadbffb051d68912cebaf219a"
	if len(archiveRevision) == 40 {
		return archiveRevision
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				return setting.Value
			}
		}
		if info.Main.Version != "" {
			return info.Main.Version
		}
	}
	return "development (version unavailable)"
}

func retainUnavailableRecovery(directory string, value backup.RestoreResult, cause error) error {
	value.Outcome = "unknown"
	value.ErrorCode = "controller.restore_service_unavailable"
	data, marshalErr := json.MarshalIndent(struct {
		backup.RestoreResult
		Cause string `json:"cause"`
	}{value, cause.Error()}, "", "  ")
	var writeErr error
	if marshalErr == nil {
		writeErr = os.WriteFile(filepath.Join(directory, "restore-result.json"), data, 0600)
	}
	return fmt.Errorf("Controller recovery unavailable; retained original and result at %s: %w", directory, errors.Join(cause, marshalErr, writeErr))
}

func parseConfigPath(args []string) (string, error) {
	if len(args) == 0 {
		return "", nil
	}
	if len(args) == 2 && args[0] == "-config" && args[1] != "" {
		return args[1], nil
	}
	return "", errors.New("usage: xpanel-controller [-config path]")
}

func environmentMap(values []string) map[string]string {
	environment := make(map[string]string, len(values))
	for _, value := range values {
		name, content, ok := strings.Cut(value, "=")
		if ok {
			environment[name] = content
		}
	}
	return environment
}

func buildHTTPServer(cfg app.ControllerConfig, certificate *tls.Certificate) (app.HTTPServer, error) {
	var httpServer app.HTTPServer
	if cfg.HTTPEnabled {
		httpServer = app.NewNetHTTPServer(net.JoinHostPort(cfg.HTTPBindAddress, strconv.Itoa(cfg.HTTPPort)))
	}

	var httpsServer app.HTTPServer
	if cfg.HTTPSEnabled {
		if certificate == nil {
			return nil, errors.New("HTTPS certificate is required when HTTPS is enabled")
		}
		httpsServer = app.NewNetHTTPSServer(
			net.JoinHostPort(cfg.HTTPSBindAddress, strconv.Itoa(cfg.HTTPSPort)),
			*certificate,
		)
	}

	return app.NewHTTPServerCoordinator(httpServer, httpsServer)
}
