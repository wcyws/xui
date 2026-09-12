package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

func TestParseConfigPath(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "empty", want: ""},
		{name: "config", args: []string{"-config", "controller.json"}, want: "controller.json"},
		{name: "unknown flag", args: []string{"-unknown"}, wantErr: true},
		{name: "missing path", args: []string{"-config"}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseConfigPath(test.args)
			if test.wantErr {
				if err == nil {
					t.Fatal("parseConfigPath() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConfigPath() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("parseConfigPath() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestRunFailsClosedBeforeDatabaseWhenEmbeddedIndexIsMissing(t *testing.T) {
	if _, err := app.LoadEmbeddedSPA(); err == nil {
		t.Skip("generated SPA staging is present")
	}

	databasePath := filepath.Join(t.TempDir(), "controller.db")
	err := runController(context.Background(), nil, []string{
		"XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1",
		"XUI_CONTROLLER_DB_PATH=" + databasePath,
		"XUI_CONTROLLER_SECRET_KEY=AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=",
	})
	if err == nil {
		t.Fatal("runController() error = nil, want missing embedded index failure")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("runController() error = %T, want *DomainError", err)
	}
	if domainErr.Code != app.CodeAppConfigFailed {
		t.Fatalf("runController() code = %q, want %q", domainErr.Code, app.CodeAppConfigFailed)
	}
	if got := configErrorContext(domainErr, "phase"); got != "spa_embed" {
		t.Fatalf("runController() phase = %q, want spa_embed", got)
	}
	if _, err := os.Stat(databasePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("database stat error = %v, want database to remain unopened", err)
	}
}

func TestRunControllerServesPersistedDashboardSummaryFromProductionComposition(t *testing.T) {
	if _, err := app.LoadEmbeddedSPA(); err != nil {
		t.Skip("generated SPA staging is required for runController integration")
	}

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	databasePath := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        databasePath,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	transactor := storecore.NewTransactor(db)
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	const (
		credentialID = "run-controller-dashboard-credential"
		nodeID       = "run-controller-dashboard-node"
	)
	if _, err := storecredentials.NewRepository(db, transactor).Create(ctx, domaincredentials.SSHCredential{
		ID:              credentialID,
		Name:            credentialID,
		Kind:            domaincredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-run-controller-dashboard-secret"),
	}); err != nil {
		_ = db.Close()
		t.Fatalf("CredentialRepo.Create() error = %v", err)
	}
	if _, err := storenodes.NewRepository(db, transactor).Create(ctx, domainnodes.Node{
		ID:           nodeID,
		Alias:        nodeID,
		Host:         nodeID + ".example",
		SSHPort:      22,
		CredentialID: credentialID,
	}); err != nil {
		_ = db.Close()
		t.Fatalf("NodeRepo.Create() error = %v", err)
	}
	if err := storesnapshots.NewRepository(db, transactor).UpsertLatest(ctx, telemetry.NodeSnapshot{
		NodeID:     nodeID,
		State:      telemetry.NodeSnapshotStateReady,
		ObservedAt: time.Now().UTC().Add(-time.Second),
	}); err != nil {
		_ = db.Close()
		t.Fatalf("SnapshotRepo.UpsertLatest() error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close seeded database: %v", err)
	}

	port := reserveProductionCompositionPort(t)
	result := make(chan error, 1)
	go func() {
		result <- runController(ctx, nil, []string{
			"XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1",
			"XUI_CONTROLLER_HTTP_PORT=" + strconv.Itoa(port),
			"XUI_CONTROLLER_DB_PATH=" + databasePath,
			"XUI_CONTROLLER_SECRET_KEY=AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=",
		})
	}()

	body := waitForProductionDashboardSummary(t, result, "http://127.0.0.1:"+strconv.Itoa(port)+"/api/v1/dashboard/summary")
	if !strings.Contains(string(body), `"state":"ready"`) || !strings.Contains(string(body), `"kind":"persisted_node_snapshots"`) {
		t.Fatalf("dashboard summary response = %s, want persisted ready summary", body)
	}
	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("runController() after cancellation error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("runController() did not stop after cancellation")
	}
}

func reserveProductionCompositionPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve HTTP port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("release reserved HTTP port: %v", err)
	}
	return port
}

func waitForProductionDashboardSummary(t *testing.T, result <-chan error, url string) []byte {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	client := &http.Client{Timeout: 100 * time.Millisecond}
	var lastErr error
	for time.Now().Before(deadline) {
		select {
		case err := <-result:
			t.Fatalf("runController() exited before dashboard request: %v", err)
		default:
		}
		response, err := client.Get(url)
		if err == nil {
			body, readErr := io.ReadAll(response.Body)
			_ = response.Body.Close()
			if readErr != nil {
				t.Fatalf("read dashboard summary response: %v", readErr)
			}
			return body
		}
		lastErr = err
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("dashboard summary request did not become ready: %v", lastErr)
	return nil
}

func TestProductionCompositionDashboardSummaryReaderUsesRealRepositories(t *testing.T) {
	ctx := context.Background()
	generatedAt := time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC)
	observedAt := generatedAt.Add(-30 * time.Second)

	tests := []struct {
		name            string
		createNode      bool
		createSnapshot  bool
		snapshotState   telemetry.NodeSnapshotState
		wantUnavailable bool
		wantState       controllerdashboard.State
	}{
		{name: "no configured nodes", wantUnavailable: true},
		{name: "missing snapshot", createNode: true, wantUnavailable: true},
		{
			name:           "all snapshots ready",
			createNode:     true,
			createSnapshot: true,
			snapshotState:  telemetry.NodeSnapshotStateReady,
			wantState:      controllerdashboard.StateReady,
		},
		{
			name:           "offline snapshot makes aggregate not ready",
			createNode:     true,
			createSnapshot: true,
			snapshotState:  telemetry.NodeSnapshotStateOffline,
			wantState:      controllerdashboard.StateNotReady,
		},
		{
			name:           "not ready snapshot makes aggregate not ready",
			createNode:     true,
			createSnapshot: true,
			snapshotState:  telemetry.NodeSnapshotStateNotReady,
			wantState:      controllerdashboard.StateNotReady,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db, nodeRepository, snapshotRepository := openProductionCompositionDB(t, ctx)
			const credentialID = "production-composition-credential"
			const nodeID = "production-composition-node"
			if test.createNode {
				seedProductionCompositionCredential(t, ctx, db, credentialID)
				if _, err := nodeRepository.Create(ctx, domainnodes.Node{
					ID:           nodeID,
					Alias:        nodeID,
					Host:         nodeID + ".example",
					SSHPort:      22,
					CredentialID: credentialID,
				}); err != nil {
					t.Fatalf("NodeRepo.Create() error = %v", err)
				}
			}
			if test.createSnapshot {
				if err := snapshotRepository.UpsertLatest(ctx, telemetry.NodeSnapshot{
					NodeID:     nodeID,
					State:      test.snapshotState,
					ObservedAt: observedAt,
				}); err != nil {
					t.Fatalf("SnapshotRepo.UpsertLatest() error = %v", err)
				}
			}

			reader := controllerdashboard.NewPersistedSummaryReader(
				nodeRepository,
				snapshotRepository,
				func() time.Time { return generatedAt },
			)
			codecResult := domaincredentials.NewSecretCodec(bytes.Repeat([]byte{0x42}, 32))
			if codecResult.IsErr() {
				t.Fatalf("NewSecretCodec() error = %v", codecResult.Err())
			}
			controller, err := app.BuildController(app.Dependencies{
				DB:                     db,
				SecretCodec:            codecResult.Value(),
				DashboardSummaryReader: reader,
				SPA:                    http.NotFoundHandler(),
				HTTPServer:             &productionCompositionHTTPServer{},
			})
			if err != nil {
				t.Fatalf("BuildController() error = %v", err)
			}
			if controller.Services.DashboardSummaryReader != reader {
				t.Fatal("BuildController() did not retain the production dashboard reader")
			}

			got, err := controller.Services.DashboardSummaryReader.GetDashboardSummary(ctx)
			if test.wantUnavailable {
				if !reflect.DeepEqual(got, controllerdashboard.Summary{}) {
					t.Fatalf("GetDashboardSummary() = %#v, want zero summary", got)
				}
				if !errors.Is(err, derrors.ErrUnavailable) {
					t.Fatalf("GetDashboardSummary() error = %v, want unavailable", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("GetDashboardSummary() error = %v", err)
			}
			if got.State != test.wantState || !got.GeneratedAt.Equal(generatedAt) {
				t.Fatalf("GetDashboardSummary() = %#v, want state %q/generated_at %s", got, test.wantState, generatedAt)
			}
			if got.Source.Kind != controllerdashboard.SourceKindPersistedNodeSnapshots || !got.Source.ObservedAt.Equal(observedAt) {
				t.Fatalf("GetDashboardSummary() source = %#v, want persisted snapshot at %s", got.Source, observedAt)
			}
		})
	}
}

func openProductionCompositionDB(t *testing.T, ctx context.Context) (*sql.DB, *storenodes.Repository, *storesnapshots.Repository) {
	t.Helper()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	transactor := storecore.NewTransactor(db)
	return db, storenodes.NewRepository(db, transactor), storesnapshots.NewRepository(db, transactor)
}

func seedProductionCompositionCredential(t *testing.T, ctx context.Context, db *sql.DB, id string) {
	t.Helper()
	_, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(ctx, domaincredentials.SSHCredential{
		ID:              id,
		Name:            id,
		Kind:            domaincredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-production-composition-secret"),
	})
	if err != nil {
		t.Fatalf("CredentialRepo.Create() error = %v", err)
	}
}

type productionCompositionHTTPServer struct{}

func (*productionCompositionHTTPServer) Start(context.Context, http.Handler) error {
	return nil
}

func configErrorContext(err *derrors.DomainError, key string) string {
	for _, pair := range err.Context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}
