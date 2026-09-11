package dashboard_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	"github.com/wcyws/xui/internal/controller/telemetry"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	snapshotmigrations "github.com/wcyws/xui/migrations/controller/snapshots"
)

func TestPersistedSummaryReaderGetDashboardSummaryReturnsFreshReadyAggregate(t *testing.T) {
	ctx := context.Background()
	db, nodeRepository, snapshotRepository := openPersistedSummaryDB(t, ctx)
	credential := seedPersistedSummaryCredential(t, ctx, db)
	node := seedPersistedSummaryNode(t, ctx, nodeRepository, credential.ID, "node-dashboard-ready")

	generatedAt := time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC)
	observedAt := generatedAt.Add(-30 * time.Second)
	if err := snapshotRepository.UpsertLatest(ctx, telemetry.NodeSnapshot{
		NodeID:     node.ID,
		State:      telemetry.NodeSnapshotStateReady,
		ObservedAt: observedAt,
	}); err != nil {
		t.Fatalf("SnapshotRepo.UpsertLatest() error = %v", err)
	}

	reader := controllerdashboard.NewPersistedSummaryReader(
		nodeRepository,
		snapshotRepository,
		func() time.Time { return generatedAt },
	)

	got, err := reader.GetDashboardSummary(ctx)
	if err != nil {
		t.Fatalf("GetDashboardSummary() error = %v", err)
	}
	want := controllerdashboard.Summary{
		State:       controllerdashboard.StateReady,
		GeneratedAt: generatedAt,
		Source: controllerdashboard.Source{
			Kind:       controllerdashboard.SourceKindPersistedNodeSnapshots,
			ObservedAt: observedAt,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetDashboardSummary() = %#v, want %#v", got, want)
	}
}

func TestPersistedSummaryReaderGetDashboardSummaryRejectsEmptyConfiguredSet(t *testing.T) {
	ctx := context.Background()
	_, nodeRepository, snapshotRepository := openPersistedSummaryDB(t, ctx)
	reader := controllerdashboard.NewPersistedSummaryReader(
		nodeRepository,
		snapshotRepository,
		func() time.Time { return time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC) },
	)

	got, err := reader.GetDashboardSummary(ctx)
	if !reflect.DeepEqual(got, controllerdashboard.Summary{}) {
		t.Fatalf("GetDashboardSummary() = %#v, want zero summary", got)
	}
	assertPersistedSummaryUnavailable(t, err, "node_list")
}

func TestPersistedSummaryReaderGetDashboardSummaryPreservesMissingSnapshotCause(t *testing.T) {
	ctx := context.Background()
	db, nodeRepository, snapshotRepository := openPersistedSummaryDB(t, ctx)
	credential := seedPersistedSummaryCredential(t, ctx, db)
	seedPersistedSummaryNode(t, ctx, nodeRepository, credential.ID, "node-dashboard-missing")
	reader := controllerdashboard.NewPersistedSummaryReader(
		nodeRepository,
		snapshotRepository,
		func() time.Time { return time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC) },
	)

	got, err := reader.GetDashboardSummary(ctx)
	if !reflect.DeepEqual(got, controllerdashboard.Summary{}) {
		t.Fatalf("GetDashboardSummary() = %#v, want zero summary", got)
	}
	assertPersistedSummaryUnavailable(t, err, "snapshot_read")
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("GetDashboardSummary() error = %v, want missing-snapshot cause", err)
	}
}

func TestPersistedSummaryReaderGetDashboardSummaryMapsNotReadyAndEarliestObservation(t *testing.T) {
	ctx := context.Background()
	generatedAt := time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC)
	db, nodeRepository, snapshotRepository := openPersistedSummaryDB(t, ctx)
	credential := seedPersistedSummaryCredential(t, ctx, db)
	observations := []struct {
		nodeID     string
		state      telemetry.NodeSnapshotState
		observedAt time.Time
	}{
		{nodeID: "node-dashboard-ready-aggregate", state: telemetry.NodeSnapshotStateReady, observedAt: generatedAt.Add(-30 * time.Second)},
		{nodeID: "node-dashboard-offline", state: telemetry.NodeSnapshotStateOffline, observedAt: generatedAt.Add(-80 * time.Second)},
		{nodeID: "node-dashboard-not-ready", state: telemetry.NodeSnapshotStateNotReady, observedAt: generatedAt.Add(-time.Minute)},
	}
	for _, observation := range observations {
		node := seedPersistedSummaryNode(t, ctx, nodeRepository, credential.ID, observation.nodeID)
		if err := snapshotRepository.UpsertLatest(ctx, telemetry.NodeSnapshot{
			NodeID:     node.ID,
			State:      observation.state,
			ObservedAt: observation.observedAt,
		}); err != nil {
			t.Fatalf("SnapshotRepo.UpsertLatest(%q) error = %v", node.ID, err)
		}
	}

	reader := controllerdashboard.NewPersistedSummaryReader(
		nodeRepository,
		snapshotRepository,
		func() time.Time { return generatedAt },
	)

	got, err := reader.GetDashboardSummary(ctx)
	if err != nil {
		t.Fatalf("GetDashboardSummary() error = %v", err)
	}
	want := controllerdashboard.Summary{
		State:       controllerdashboard.StateNotReady,
		GeneratedAt: generatedAt,
		Source: controllerdashboard.Source{
			Kind:       controllerdashboard.SourceKindPersistedNodeSnapshots,
			ObservedAt: generatedAt.Add(-80 * time.Second),
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetDashboardSummary() = %#v, want %#v", got, want)
	}
}

func TestPersistedSummaryReaderGetDashboardSummaryRejectsStaleAndFutureSnapshots(t *testing.T) {
	generatedAt := time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name       string
		observedAt time.Time
	}{
		{name: "stale", observedAt: generatedAt.Add(-91 * time.Second)},
		{name: "future", observedAt: generatedAt.Add(time.Second)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			db, nodeRepository, snapshotRepository := openPersistedSummaryDB(t, ctx)
			credential := seedPersistedSummaryCredential(t, ctx, db)
			node := seedPersistedSummaryNode(t, ctx, nodeRepository, credential.ID, "node-dashboard-"+tc.name)
			if err := snapshotRepository.UpsertLatest(ctx, telemetry.NodeSnapshot{
				NodeID:     node.ID,
				State:      telemetry.NodeSnapshotStateReady,
				ObservedAt: tc.observedAt,
			}); err != nil {
				t.Fatalf("SnapshotRepo.UpsertLatest() error = %v", err)
			}

			reader := controllerdashboard.NewPersistedSummaryReader(
				nodeRepository,
				snapshotRepository,
				func() time.Time { return generatedAt },
			)
			got, err := reader.GetDashboardSummary(ctx)
			if !reflect.DeepEqual(got, controllerdashboard.Summary{}) {
				t.Fatalf("GetDashboardSummary() = %#v, want zero summary", got)
			}
			assertPersistedSummaryUnavailable(t, err, "freshness")
		})
	}
}

func TestPersistedSummaryReaderGetDashboardSummaryAcceptsExactFreshnessBoundaryInUTC(t *testing.T) {
	ctx := context.Background()
	clockTime := time.Date(2026, time.September, 11, 20, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	generatedAt := clockTime.UTC()
	db, nodeRepository, snapshotRepository := openPersistedSummaryDB(t, ctx)
	credential := seedPersistedSummaryCredential(t, ctx, db)
	node := seedPersistedSummaryNode(t, ctx, nodeRepository, credential.ID, "node-dashboard-boundary")
	observedAt := generatedAt.Add(-90 * time.Second)
	if err := snapshotRepository.UpsertLatest(ctx, telemetry.NodeSnapshot{
		NodeID:     node.ID,
		State:      telemetry.NodeSnapshotStateReady,
		ObservedAt: observedAt,
	}); err != nil {
		t.Fatalf("SnapshotRepo.UpsertLatest() error = %v", err)
	}

	reader := controllerdashboard.NewPersistedSummaryReader(
		nodeRepository,
		snapshotRepository,
		func() time.Time { return clockTime },
	)
	got, err := reader.GetDashboardSummary(ctx)
	if err != nil {
		t.Fatalf("GetDashboardSummary() error = %v", err)
	}
	want := controllerdashboard.Summary{
		State:       controllerdashboard.StateReady,
		GeneratedAt: generatedAt,
		Source: controllerdashboard.Source{
			Kind:       controllerdashboard.SourceKindPersistedNodeSnapshots,
			ObservedAt: observedAt,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetDashboardSummary() = %#v, want %#v", got, want)
	}
}

func TestPersistedSummaryReaderGetDashboardSummaryRejectsUntrustedSnapshotProvenance(t *testing.T) {
	generatedAt := time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name     string
		snapshot func(string) telemetry.NodeSnapshot
	}{
		{
			name: "node_id_mismatch",
			snapshot: func(string) telemetry.NodeSnapshot {
				return telemetry.NodeSnapshot{
					NodeID:     "node-dashboard-other",
					State:      telemetry.NodeSnapshotStateReady,
					ObservedAt: generatedAt.Add(-time.Second),
				}
			},
		},
		{
			name: "zero_observation",
			snapshot: func(nodeID string) telemetry.NodeSnapshot {
				return telemetry.NodeSnapshot{NodeID: nodeID, State: telemetry.NodeSnapshotStateReady}
			},
		},
		{
			name: "unknown_state",
			snapshot: func(nodeID string) telemetry.NodeSnapshot {
				return telemetry.NodeSnapshot{
					NodeID:     nodeID,
					State:      telemetry.NodeSnapshotState("unknown"),
					ObservedAt: generatedAt.Add(-time.Second),
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			db, nodeRepository, _ := openPersistedSummaryDB(t, ctx)
			credential := seedPersistedSummaryCredential(t, ctx, db)
			seedPersistedSummaryNode(t, ctx, nodeRepository, credential.ID, "node-dashboard-provenance")
			reader := controllerdashboard.NewPersistedSummaryReader(
				nodeRepository,
				dashboardSnapshotReaderFunc(func(_ context.Context, nodeID string) (telemetry.NodeSnapshot, error) {
					return tc.snapshot(nodeID), nil
				}),
				func() time.Time { return generatedAt },
			)

			got, err := reader.GetDashboardSummary(ctx)
			if !reflect.DeepEqual(got, controllerdashboard.Summary{}) {
				t.Fatalf("GetDashboardSummary() = %#v, want zero summary", got)
			}
			assertPersistedSummaryUnavailable(t, err, "provenance")
		})
	}
}

func TestPersistedSummaryReaderGetDashboardSummaryPreservesProviderCauses(t *testing.T) {
	ctx := context.Background()
	generatedAt := time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC)
	db, nodeRepository, _ := openPersistedSummaryDB(t, ctx)
	credential := seedPersistedSummaryCredential(t, ctx, db)
	node := seedPersistedSummaryNode(t, ctx, nodeRepository, credential.ID, "node-dashboard-provider-error")
	providerCause := errors.New("snapshot provider sentinel")
	reader := controllerdashboard.NewPersistedSummaryReader(
		nodeRepository,
		dashboardSnapshotReaderFunc(func(context.Context, string) (telemetry.NodeSnapshot, error) {
			return telemetry.NodeSnapshot{}, providerCause
		}),
		func() time.Time { return generatedAt },
	)

	got, err := reader.GetDashboardSummary(ctx)
	if !reflect.DeepEqual(got, controllerdashboard.Summary{}) {
		t.Fatalf("GetDashboardSummary() = %#v, want zero summary", got)
	}
	domainErr := assertPersistedSummaryUnavailable(t, err, "snapshot_read")
	if !errors.Is(err, providerCause) {
		t.Fatalf("GetDashboardSummary() error = %v, want provider cause %v", err, providerCause)
	}
	if !hasSummaryErrorContext(domainErr, "node_id", node.ID) {
		t.Fatalf("GetDashboardSummary() error does not identify node %q", node.ID)
	}
}

func TestPersistedSummaryReaderGetDashboardSummaryRejectsInvalidContextAndDependencies(t *testing.T) {
	ctx := context.Background()
	db, nodeRepository, snapshotRepository := openPersistedSummaryDB(t, ctx)
	credential := seedPersistedSummaryCredential(t, ctx, db)
	seedPersistedSummaryNode(t, ctx, nodeRepository, credential.ID, "node-dashboard-dependencies")
	generatedAt := time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return generatedAt }

	var typedNilNodeLister *nilDashboardNodeLister
	var typedNilSnapshotReader *nilDashboardSnapshotReader
	var nilClock func() time.Time
	cases := []struct {
		name    string
		ctx     context.Context
		reader  *controllerdashboard.PersistedSummaryReader
		invalid bool
		phase   string
	}{
		{
			name:    "nil_context",
			ctx:     nil,
			reader:  controllerdashboard.NewPersistedSummaryReader(nodeRepository, snapshotRepository, clock),
			invalid: true,
			phase:   "context",
		},
		{
			name:   "nil_node_lister",
			ctx:    ctx,
			reader: controllerdashboard.NewPersistedSummaryReader(nil, snapshotRepository, clock),
			phase:  "dependencies",
		},
		{
			name:   "typed_nil_node_lister",
			ctx:    ctx,
			reader: controllerdashboard.NewPersistedSummaryReader(typedNilNodeLister, snapshotRepository, clock),
			phase:  "dependencies",
		},
		{
			name:   "nil_snapshot_reader",
			ctx:    ctx,
			reader: controllerdashboard.NewPersistedSummaryReader(nodeRepository, nil, clock),
			phase:  "dependencies",
		},
		{
			name:   "typed_nil_snapshot_reader",
			ctx:    ctx,
			reader: controllerdashboard.NewPersistedSummaryReader(nodeRepository, typedNilSnapshotReader, clock),
			phase:  "dependencies",
		},
		{
			name:   "nil_clock",
			ctx:    ctx,
			reader: controllerdashboard.NewPersistedSummaryReader(nodeRepository, snapshotRepository, nilClock),
			phase:  "dependencies",
		},
		{
			name:   "zero_clock",
			ctx:    ctx,
			reader: controllerdashboard.NewPersistedSummaryReader(nodeRepository, snapshotRepository, func() time.Time { return time.Time{} }),
			phase:  "clock",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.reader.GetDashboardSummary(tc.ctx)
			if !reflect.DeepEqual(got, controllerdashboard.Summary{}) {
				t.Fatalf("GetDashboardSummary() = %#v, want zero summary", got)
			}
			if tc.invalid {
				assertPersistedSummaryInvalid(t, err, tc.phase)
				return
			}
			assertPersistedSummaryUnavailable(t, err, tc.phase)
		})
	}
}

func TestPersistedSummaryReaderGetDashboardSummaryPreservesCanceledAndNodeListCauses(t *testing.T) {
	generatedAt := time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC)
	background := context.Background()
	db, nodeRepository, snapshotRepository := openPersistedSummaryDB(t, background)
	credential := seedPersistedSummaryCredential(t, background, db)
	seedPersistedSummaryNode(t, background, nodeRepository, credential.ID, "node-dashboard-canceled")

	canceled, cancel := context.WithCancel(background)
	cancel()
	canceledReader := controllerdashboard.NewPersistedSummaryReader(nodeRepository, snapshotRepository, func() time.Time { return generatedAt })
	_, canceledErr := canceledReader.GetDashboardSummary(canceled)
	assertPersistedSummaryUnavailable(t, canceledErr, "context")
	if !errors.Is(canceledErr, context.Canceled) {
		t.Fatalf("canceled GetDashboardSummary() error = %v, want context.Canceled cause", canceledErr)
	}

	listCause := errors.New("node list provider sentinel")
	listReader := controllerdashboard.NewPersistedSummaryReader(
		dashboardNodeListerFunc(func(context.Context, controllernodes.NodeFilter) ([]controllernodes.Node, error) {
			return nil, listCause
		}),
		snapshotRepository,
		func() time.Time { return generatedAt },
	)
	_, listErr := listReader.GetDashboardSummary(background)
	assertPersistedSummaryUnavailable(t, listErr, "node_list")
	if !errors.Is(listErr, listCause) {
		t.Fatalf("node-list GetDashboardSummary() error = %v, want provider cause %v", listErr, listCause)
	}
}

func assertPersistedSummaryInvalid(t *testing.T, err error, phase string) *derrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatal("GetDashboardSummary() error = nil, want invalid error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("GetDashboardSummary() error = %T, want *DomainError", err)
	}
	if domainErr.Code != derrors.CodeInvalid {
		t.Fatalf("error code = %q, want %q", domainErr.Code, derrors.CodeInvalid)
	}
	if domainErr.Op != "dashboard.PersistedSummaryReader.GetDashboardSummary" {
		t.Fatalf("error op = %q, want dashboard.PersistedSummaryReader.GetDashboardSummary", domainErr.Op)
	}
	if !hasSummaryErrorContext(domainErr, "event", "DASHBOARD_SUMMARY_READ") {
		t.Fatalf("error context = %#v, want DASHBOARD_SUMMARY_READ event", domainErr.Context)
	}
	if !hasSummaryErrorContext(domainErr, "phase", phase) {
		t.Fatalf("error context = %#v, want phase %q", domainErr.Context, phase)
	}
	return domainErr
}

// These adapters only supply malformed or failing boundary results; no test
// uses them to manufacture a ready summary.
type dashboardNodeListerFunc func(context.Context, controllernodes.NodeFilter) ([]controllernodes.Node, error)

func (f dashboardNodeListerFunc) List(ctx context.Context, filter controllernodes.NodeFilter) ([]controllernodes.Node, error) {
	return f(ctx, filter)
}

type dashboardSnapshotReaderFunc func(context.Context, string) (telemetry.NodeSnapshot, error)

func (f dashboardSnapshotReaderFunc) GetLatest(ctx context.Context, nodeID string) (telemetry.NodeSnapshot, error) {
	return f(ctx, nodeID)
}

type nilDashboardNodeLister struct{}

func (*nilDashboardNodeLister) List(context.Context, controllernodes.NodeFilter) ([]controllernodes.Node, error) {
	panic("typed-nil node lister must not be called")
}

type nilDashboardSnapshotReader struct{}

func (*nilDashboardSnapshotReader) GetLatest(context.Context, string) (telemetry.NodeSnapshot, error) {
	panic("typed-nil snapshot reader must not be called")
}

func openPersistedSummaryDB(t *testing.T, ctx context.Context) (*sql.DB, *storenodes.Repository, *storesnapshots.Repository) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	definitions := append(credentialmigrations.Definitions(), nodemigrations.Definitions()...)
	definitions = append(definitions, snapshotmigrations.Definitions()...)
	if _, err := storecore.NewMigrator(db, definitions).Migrate(ctx); err != nil {
		t.Fatalf("controller migrations error = %v", err)
	}

	return db, storenodes.NewRepository(db, storecore.NewTransactor(db)), storesnapshots.NewRepository(db, storecore.NewTransactor(db))
}

func seedPersistedSummaryCredential(t *testing.T, ctx context.Context, db *sql.DB) controllercredentials.SSHCredential {
	t.Helper()
	credential := controllercredentials.SSHCredential{
		ID:              "dashboard-summary-credential",
		Name:            "dashboard-summary-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-dashboard-summary-secret"),
	}
	_, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(ctx, credential)
	if err != nil {
		t.Fatalf("CredentialRepo.Create() error = %v", err)
	}
	return credential
}

func seedPersistedSummaryNode(t *testing.T, ctx context.Context, repository *storenodes.Repository, credentialID, nodeID string) controllernodes.Node {
	t.Helper()
	node, err := repository.Create(ctx, controllernodes.Node{
		ID:           nodeID,
		Alias:        nodeID,
		Host:         nodeID + ".example",
		SSHPort:      22,
		CredentialID: credentialID,
	})
	if err != nil {
		t.Fatalf("NodeRepo.Create(%q) error = %v", nodeID, err)
	}
	return node
}

func assertPersistedSummaryUnavailable(t *testing.T, err error, phase string) *derrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatal("GetDashboardSummary() error = nil, want unavailable error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("GetDashboardSummary() error = %T, want *DomainError", err)
	}
	if domainErr.Code != derrors.CodeUnavailable {
		t.Fatalf("error code = %q, want %q", domainErr.Code, derrors.CodeUnavailable)
	}
	if domainErr.Op != "dashboard.PersistedSummaryReader.GetDashboardSummary" {
		t.Fatalf("error op = %q, want dashboard.PersistedSummaryReader.GetDashboardSummary", domainErr.Op)
	}
	if !hasSummaryErrorContext(domainErr, "event", "DASHBOARD_SUMMARY_READ") {
		t.Fatalf("error context = %#v, want DASHBOARD_SUMMARY_READ event", domainErr.Context)
	}
	if !hasSummaryErrorContext(domainErr, "phase", phase) {
		t.Fatalf("error context = %#v, want phase %q", domainErr.Context, phase)
	}
	return domainErr
}

func hasSummaryErrorContext(domainErr *derrors.DomainError, key, want string) bool {
	for _, pair := range domainErr.Context {
		if pair.Key == key && pair.Value == want {
			return true
		}
	}
	return false
}
