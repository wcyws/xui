package traffic_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	"github.com/wcyws/xui/internal/controller/store/core"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

func TestClientNodeReaderListClientNodes(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations: %v", err)
	}

	for _, clientID := range []string{"client-main", "client-empty", "client-zero-missing-usage", "client-zero-real-usage"} {
		seedClientNodeTestClient(t, db, clientID)
	}
	for _, nodeID := range []string{"node-a", "node-b", "node-old", "node-zero"} {
		seedClientNodeTestNode(t, db, nodeID)
	}
	bindings := storeclients.NewRepository(db, core.NewTransactor(db))
	ledger := storetraffic.NewContributionRepository(db)
	reader := controllertraffic.NewClientNodeReader(bindings, ledger)

	boundB, err := bindings.UpsertBinding(ctx, clients.NodeClientBinding{
		NodeID: "node-b", ClientID: "client-main", InboundIDs: []string{"inbound/z", "inbound,二"}, Enabled: true,
	})
	if err != nil {
		t.Fatalf("bind node-b: %v", err)
	}
	boundA, err := bindings.UpsertBinding(ctx, clients.NodeClientBinding{
		NodeID: "node-a", ClientID: "client-main", InboundIDs: []string{"inbound/a"}, Enabled: false,
	})
	if err != nil {
		t.Fatalf("bind node-a: %v", err)
	}
	for _, clientID := range []string{"client-main", "client-empty"} {
		if _, err := bindings.UpsertBinding(ctx, clients.NodeClientBinding{
			NodeID: "node-old", ClientID: clientID, Enabled: true,
		}); err != nil {
			t.Fatalf("bind historical Node to %q: %v", clientID, err)
		}
	}
	for _, clientID := range []string{"client-zero-missing-usage", "client-zero-real-usage"} {
		if _, err := bindings.UpsertBinding(ctx, clients.NodeClientBinding{
			NodeID: "node-zero", ClientID: clientID, Enabled: true,
		}); err != nil {
			t.Fatalf("bind zero Client %q: %v", clientID, err)
		}
	}

	sourceTime := time.Date(2020, 1, 2, 3, 4, 5, 123456789, time.UTC)
	ingest := func(nodeID, clientID string, up, down int64) controllertraffic.ContributionIngestResult {
		t.Helper()
		result, err := ledger.IngestClientContributions(ctx, traffic.TrafficContributionSnapshot{
			NodeID: nodeID,
			Source: "persisted_node_counters",
			Clients: []traffic.DirectionalTrafficObservation{{
				ScopeID: clientID, UplinkTotal: up, DownlinkTotal: down, UpdatedAt: sourceTime,
			}},
		})
		if err != nil {
			t.Fatalf("ingest %s/%s: %v", nodeID, clientID, err)
		}
		return result
	}
	booked := ingest("node-b", "client-main", 120, 45)
	ingest("node-old", "client-main", 7, 9)
	ingest("node-old", "client-empty", 3, 4)
	if _, err := db.Exec(`DELETE FROM node_client_bindings WHERE node_id = ?`, "node-old"); err != nil {
		t.Fatalf("remove historical bindings: %v", err)
	}
	zeroMissing := ingest("node-zero", "client-zero-missing-usage", 0, 0)
	ingest("node-zero", "client-zero-real-usage", 0, 0)
	if _, err := db.Exec(`UPDATE client_traffic_usage SET cycle_uplink = 2, cycle_downlink = 3 WHERE client_id = ?`, "client-main"); err != nil {
		t.Fatalf("set separate B cycle fixture: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO client_traffic_usage
    (client_id, lifetime_uplink, lifetime_downlink, cycle_uplink, cycle_downlink, received_at)
    VALUES (?, 0, 0, 0, 0, ?)`, "client-zero-real-usage", "2026-09-21T01:02:03.000000004Z"); err != nil {
		t.Fatalf("seed real zero usage: %v", err)
	}

	before, err := ledger.GetClientLedger(ctx, "client-main")
	if err != nil {
		t.Fatal(err)
	}
	if before.Usage == nil || before.Usage.CycleUplink != 2 || before.Usage.CycleDownlink != 3 ||
		before.Usage.LifetimeUplink != 127 || before.Usage.LifetimeDownlink != 54 || len(before.Watermarks) != 2 {
		t.Fatalf("global B/history fixture = %#v", before)
	}
	var changesBefore, changesAfter int64
	if err := db.QueryRow(`SELECT total_changes()`).Scan(&changesBefore); err != nil {
		t.Fatal(err)
	}

	got, err := reader.ListClientNodes(ctx, "client-main")
	if err != nil {
		t.Fatalf("ListClientNodes: %v", err)
	}
	if len(got) != 2 || !reflect.DeepEqual(got[0].Binding, boundA) || !reflect.DeepEqual(got[1].Binding, boundB) {
		t.Fatalf("current bindings/order/fields = %#v, want %#v then %#v", got, boundA, boundB)
	}
	if got[0].BookedLifetime != nil {
		t.Fatalf("disabled node without contribution = %#v, want nil", got[0].BookedLifetime)
	}
	wantBooked := controllertraffic.ClientLedgerWatermark{
		NodeID: "node-b", UplinkHighWatermark: 120, DownlinkHighWatermark: 45,
		Source: "persisted_node_counters", SourceUpdatedAt: sourceTime, ReceivedAt: booked.ReceivedAt,
	}
	if got[1].BookedLifetime == nil || !reflect.DeepEqual(*got[1].BookedLifetime, wantBooked) {
		t.Fatalf("booked lifetime = %#v, want %#v", got[1].BookedLifetime, wantBooked)
	}
	if !boundA.CreatedAt.Equal(got[0].Binding.CreatedAt) || !boundA.UpdatedAt.Equal(got[0].Binding.UpdatedAt) {
		t.Fatal("binding timestamps changed")
	}

	empty, err := reader.ListClientNodes(ctx, "client-empty")
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("existing unbound Client = %#v, %v, want nonnil empty", empty, err)
	}
	emptyLedger, err := ledger.GetClientLedger(ctx, "client-empty")
	if err != nil || len(emptyLedger.Watermarks) != 1 || emptyLedger.Watermarks[0].NodeID != "node-old" {
		t.Fatalf("historical contribution for unbound Client = %#v, %v", emptyLedger, err)
	}
	missing, err := reader.ListClientNodes(ctx, "client-missing")
	if missing != nil || !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing Client = %#v, %v, want nil and F19 sql.ErrNoRows", missing, err)
	}
	for _, tc := range []struct {
		clientID string
		usage    bool
	}{
		{"client-zero-missing-usage", false},
		{"client-zero-real-usage", true},
	} {
		entries, err := reader.ListClientNodes(ctx, tc.clientID)
		if err != nil || len(entries) != 1 || entries[0].BookedLifetime == nil {
			t.Fatalf("zero Client view %q = %#v, %v, want one nonnil booked watermark", tc.clientID, entries, err)
		}
		if entries[0].BookedLifetime.NodeID != "node-zero" || entries[0].BookedLifetime.UplinkHighWatermark != 0 ||
			entries[0].BookedLifetime.DownlinkHighWatermark != 0 {
			t.Fatalf("zero Client booked lifetime %q = %#v", tc.clientID, entries[0].BookedLifetime)
		}
		state, err := ledger.GetClientLedger(ctx, tc.clientID)
		if err != nil || len(state.Watermarks) != 1 || (state.Usage != nil) != tc.usage {
			t.Fatalf("zero Client ledger %q = %#v, %v", tc.clientID, state, err)
		}
		if state.Watermarks[0].UplinkHighWatermark != 0 || state.Watermarks[0].DownlinkHighWatermark != 0 {
			t.Fatalf("zero watermarks %q = %#v", tc.clientID, state.Watermarks)
		}
		if !tc.usage && !state.Watermarks[0].ReceivedAt.Equal(zeroMissing.ReceivedAt) {
			t.Fatalf("zero watermark received_at = %v, want %v", state.Watermarks[0].ReceivedAt, zeroMissing.ReceivedAt)
		}
	}
	if err := db.QueryRow(`SELECT total_changes()`).Scan(&changesAfter); err != nil {
		t.Fatal(err)
	}
	after, err := ledger.GetClientLedger(ctx, "client-main")
	if err != nil || changesAfter != changesBefore || !reflect.DeepEqual(after, before) {
		t.Fatalf("read changed DB: changes=%d -> %d, ledger=%#v -> %#v, error=%v", changesBefore, changesAfter, before, after, err)
	}
	if _, err := db.Exec("PRAGMA query_only = ON"); err != nil {
		t.Fatal(err)
	}
	if again, err := reader.ListClientNodes(ctx, "client-main"); err != nil || !reflect.DeepEqual(again, got) {
		t.Fatalf("query_only read = %#v, %v, want %#v", again, err, got)
	}
}

func TestClientNodeReaderProviderErrors(t *testing.T) {
	ctx := context.Background()
	cause := errors.New("provider failed")
	partial := []clients.NodeClientBinding{{NodeID: "node-a", ClientID: "client-main"}}
	ledgerCalls := 0
	reader := controllertraffic.NewClientNodeReader(
		clientBindingReaderFunc(func(context.Context, string) ([]clients.NodeClientBinding, error) { return partial, cause }),
		clientLedgerReaderFunc(func(context.Context, string) (controllertraffic.ClientLedger, error) {
			ledgerCalls++
			return controllertraffic.ClientLedger{}, nil
		}),
	)
	if got, err := reader.ListClientNodes(ctx, "client-main"); got != nil || err != cause || ledgerCalls != 0 {
		t.Fatalf("F19 failure = %#v, %v, F05 calls=%d", got, err, ledgerCalls)
	}

	reader = controllertraffic.NewClientNodeReader(
		clientBindingReaderFunc(func(context.Context, string) ([]clients.NodeClientBinding, error) { return partial, nil }),
		clientLedgerReaderFunc(func(context.Context, string) (controllertraffic.ClientLedger, error) {
			ledgerCalls++
			return controllertraffic.ClientLedger{Watermarks: []controllertraffic.ClientLedgerWatermark{{NodeID: "node-a"}}}, cause
		}),
	)
	if got, err := reader.ListClientNodes(ctx, "client-main"); got != nil || err != cause || ledgerCalls != 1 {
		t.Fatalf("F05 failure = %#v, %v, F05 calls=%d", got, err, ledgerCalls)
	}
}

type clientBindingReaderFunc func(context.Context, string) ([]clients.NodeClientBinding, error)

func (f clientBindingReaderFunc) ListBindingsByClient(ctx context.Context, clientID string) ([]clients.NodeClientBinding, error) {
	return f(ctx, clientID)
}

type clientLedgerReaderFunc func(context.Context, string) (controllertraffic.ClientLedger, error)

func (f clientLedgerReaderFunc) GetClientLedger(ctx context.Context, clientID string) (controllertraffic.ClientLedger, error) {
	return f(ctx, clientID)
}

func seedClientNodeTestClient(t *testing.T, db *sql.DB, clientID string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO clients
    (id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at)
    VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, clientID, clientID, clientID+"@example.com", clientID+"-vless",
		clientID+"-hy2", clientID+"-stat", "2026-08-29T00:00:00Z", "2026-08-29T00:00:00Z"); err != nil {
		t.Fatalf("seed Client %q: %v", clientID, err)
	}
}

func seedClientNodeTestNode(t *testing.T, db *sql.DB, nodeID string) {
	t.Helper()
	credentialID := nodeID + "-credential"
	if _, err := db.Exec(`INSERT INTO ssh_credentials
    (id, name, kind, username, encrypted_secret, created_at, updated_at)
    VALUES (?, ?, 'password', ?, ?, ?, ?)`, credentialID, nodeID, "test-user", []byte("test-secret"),
		"2026-08-29T00:00:00Z", "2026-08-29T00:00:00Z"); err != nil {
		t.Fatalf("seed credential %q: %v", credentialID, err)
	}
	if _, err := db.Exec(`INSERT INTO nodes
    (id, alias, host, ssh_port, credential_id, created_at, updated_at)
    VALUES (?, ?, ?, 22, ?, ?, ?)`, nodeID, nodeID, nodeID+".example.com", credentialID,
		"2026-08-29T00:00:00Z", "2026-08-29T00:00:00Z"); err != nil {
		t.Fatalf("seed Node %q: %v", nodeID, err)
	}
}
