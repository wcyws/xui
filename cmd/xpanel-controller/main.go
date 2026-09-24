package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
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

func runController(ctx context.Context, args, environment []string) error {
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

	db, err := app.OpenControllerDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		return err
	}
	transactor := storecore.NewTransactor(db)
	nodeRepository := storenodes.NewRepository(db, transactor)
	snapshotRepository := storesnapshots.NewRepository(db, transactor)
	dashboardSummaryReader := controllerdashboard.NewPersistedSummaryReader(
		nodeRepository,
		snapshotRepository,
		time.Now,
	)

	server, err := buildHTTPServer(cfg, certificate)
	if err != nil {
		return err
	}
	controller, err := app.BuildController(app.Dependencies{
		DB:                     db,
		SecretCodec:            codec,
		DashboardSummaryReader: dashboardSummaryReader,
		SPA:                    spaHandler,
		HTTPServer:             server,
		NodePollingScheduler:   nil,
	})
	if err != nil {
		return err
	}
	controller.NodePollingScheduler = app.NewProductionNodePollingScheduler(controller, db)

	return app.StartController(ctx, controller)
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
