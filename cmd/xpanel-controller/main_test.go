package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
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
