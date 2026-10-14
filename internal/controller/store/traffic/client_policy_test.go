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
	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	trafficmigrations "github.com/wcyws/xui/migrations/controller/traffic"
)

func TestRepositoryClientPolicyRoundTripReplaceAndReopen(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db := openControllerDB(t, dbPath)
	base := runPreQuotaMigrations(t, db)
	if base.CurrentVersion != 2014 || len(base.Applied) != 11 {
		t.Fatalf("pre-client-policy migration report = %#v, want eleven migrations/current 2014", base)
	}
	nodeMigration := trafficmigrations.Definitions()[0]
	preClient, err := storecore.NewMigrator(db, []storecore.Migration{nodeMigration}).Migrate(ctx)
	if err != nil {
		t.Fatalf("2010 migration error = %v", err)
	}
	if !reflect.DeepEqual(preClient, storecore.MigrationReport{
		Applied:        []storecore.AppliedMigration{{Version: 2010, Name: "create_node_quota_policies"}},
		CurrentVersion: 2014,
	}) {
		t.Fatalf("pre-client-policy migration report = %#v, want only 2010 applied/current 2014", preClient)
	}
	first, err := app.RunControllerMigrations(ctx, db)
	if err != nil {
		t.Fatalf("RunControllerMigrations() upgrade error = %v", err)
	}
	if !reflect.DeepEqual(first, storecore.MigrationReport{
		Applied: []storecore.AppliedMigration{
			{Version: 2011, Name: "create_client_quota_policies"},
			{Version: 2012, Name: "create_client_contribution_ledger"},
			{Version: 2015, Name: "add_node_a_fixed_reset"},
			{Version: 2016, Name: "add_client_b_fixed_cycle"},
			{Version: 3006, Name: "create_templates"},
			{Version: 3007, Name: "create_node_observations"},
			{Version: 3008, Name: "create_task_logs"},
		},
		CurrentVersion: 3008,
	}) {
		t.Fatalf("RunControllerMigrations() upgrade report = %#v, want 2011, 2012, 2015, 3006, 3007 and 3008/current 3008", first)
	}

	seedClientPolicyIsolationRows(t, db)
	repository := storetraffic.NewRepository(db)
	nodePolicy := controllertraffic.NodeQuotaPolicy{
		NodeID:     "node-a",
		QuotaBytes: 11,
		Mode:       trafficpolicy.NodeUsageModeSumInOut,
	}
	if got, err := repository.PutNodeQuota(ctx, nodePolicy); err != nil {
		t.Fatalf("PutNodeQuota(node-a) error = %v", err)
	} else if got != nodePolicy {
		t.Fatalf("PutNodeQuota(node-a) = %#v, want %#v", got, nodePolicy)
	}
	before := readClientPolicyIsolationRows(t, db)

	expiryLocation := time.FixedZone("client-policy-input", 8*60*60)
	expiresAt := time.Date(2030, time.January, 2, 3, 4, 5, 123456789, expiryLocation)
	firstPolicy := controllertraffic.GlobalClientPolicy{
		ClientID:   "client-a",
		QuotaBytes: 0,
		Enabled:    false,
		ExpiresAt:  &expiresAt,
	}
	got, err := repository.PutClientPolicy(ctx, firstPolicy)
	if err != nil {
		t.Fatalf("PutClientPolicy(client-a) error = %v", err)
	}
	normalizedExpiry := expiresAt.UTC()
	wantFirst := firstPolicy
	wantFirst.ExpiresAt = &normalizedExpiry
	if !reflect.DeepEqual(got, wantFirst) {
		t.Fatalf("PutClientPolicy(client-a) = %#v, want %#v", got, wantFirst)
	}
	if firstPolicy.ExpiresAt.Location() != expiryLocation || !firstPolicy.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("PutClientPolicy(client-a) mutated caller expiry = %#v", firstPolicy.ExpiresAt)
	}
	if got, err := repository.GetClientPolicy(ctx, firstPolicy.ClientID); err != nil {
		t.Fatalf("GetClientPolicy(client-a) error = %v", err)
	} else if !reflect.DeepEqual(got, wantFirst) {
		t.Fatalf("GetClientPolicy(client-a) = %#v, want %#v", got, wantFirst)
	}
	var storedExpiry string
	if err := db.QueryRow(`SELECT expires_at FROM client_quota_policies WHERE client_id = ?`, firstPolicy.ClientID).Scan(&storedExpiry); err != nil {
		t.Fatalf("read stored client-a expiry: %v", err)
	}
	if storedExpiry != normalizedExpiry.Format(time.RFC3339Nano) {
		t.Fatalf("stored client-a expiry = %q, want UTC RFC3339Nano %q", storedExpiry, normalizedExpiry.Format(time.RFC3339Nano))
	}

	secondExpiresAt := time.Date(2031, time.February, 3, 4, 5, 6, 987654321, expiryLocation)
	secondInput := controllertraffic.GlobalClientPolicy{
		ClientID:   "client-b",
		QuotaBytes: 7,
		Enabled:    true,
		ExpiresAt:  &secondExpiresAt,
	}
	secondNormalizedExpiry := secondExpiresAt.UTC()
	secondPolicy := secondInput
	secondPolicy.ExpiresAt = &secondNormalizedExpiry
	if got, err := repository.PutClientPolicy(ctx, secondInput); err != nil {
		t.Fatalf("PutClientPolicy(client-b) error = %v", err)
	} else if !reflect.DeepEqual(got, secondPolicy) {
		t.Fatalf("PutClientPolicy(client-b) = %#v, want %#v", got, secondPolicy)
	}
	secondReplacement := secondPolicy
	secondReplacement.ExpiresAt = nil
	if got, err := repository.PutClientPolicy(ctx, secondReplacement); err != nil {
		t.Fatalf("clear client-b expiry PutClientPolicy() error = %v", err)
	} else if !reflect.DeepEqual(got, secondReplacement) {
		t.Fatalf("clear client-b expiry PutClientPolicy() = %#v, want %#v", got, secondReplacement)
	}
	var nullableExpiry sql.NullString
	if err := db.QueryRow(`SELECT expires_at FROM client_quota_policies WHERE client_id = ?`, secondReplacement.ClientID).Scan(&nullableExpiry); err != nil {
		t.Fatalf("read stored client-b expiry: %v", err)
	}
	if nullableExpiry.Valid {
		t.Fatalf("stored client-b expiry = %q, want SQL NULL", nullableExpiry.String)
	}

	replacement := controllertraffic.GlobalClientPolicy{
		ClientID:   firstPolicy.ClientID,
		QuotaBytes: 64,
		Enabled:    true,
		ExpiresAt:  &expiresAt,
	}
	replacement.ExpiresAt = &normalizedExpiry
	if got, err := repository.PutClientPolicy(ctx, replacement); err != nil {
		t.Fatalf("replacement PutClientPolicy() error = %v", err)
	} else if !reflect.DeepEqual(got, replacement) {
		t.Fatalf("replacement PutClientPolicy() = %#v, want %#v", got, replacement)
	}
	if got, err := repository.GetClientPolicy(ctx, replacement.ClientID); err != nil {
		t.Fatalf("GetClientPolicy(client-a) after replacement error = %v", err)
	} else if !reflect.DeepEqual(got, replacement) {
		t.Fatalf("GetClientPolicy(client-a) after replacement = %#v, want %#v", got, replacement)
	}
	if got, err := repository.GetClientPolicy(ctx, secondPolicy.ClientID); err != nil {
		t.Fatalf("GetClientPolicy(client-b) after client-a replacement error = %v", err)
	} else if !reflect.DeepEqual(got, secondReplacement) {
		t.Fatalf("GetClientPolicy(client-b) after client-a replacement = %#v, want %#v", got, secondReplacement)
	}
	if got, err := repository.GetNodeQuota(ctx, nodePolicy.NodeID); err != nil {
		t.Fatalf("GetNodeQuota(node-a) after client policy writes error = %v", err)
	} else if got != nodePolicy {
		t.Fatalf("GetNodeQuota(node-a) after client policy writes = %#v, want %#v", got, nodePolicy)
	}

	invalidPolicies := []controllertraffic.GlobalClientPolicy{
		{ClientID: replacement.ClientID, QuotaBytes: -1, Enabled: false},
		{ClientID: "", QuotaBytes: 9, Enabled: true},
	}
	for _, invalid := range invalidPolicies {
		got, err := repository.PutClientPolicy(ctx, invalid)
		if !errors.Is(err, derrors.ErrInvalid) {
			t.Fatalf("PutClientPolicy(%#v) error = %v, want invalid domain error", invalid, err)
		}
		if !reflect.DeepEqual(got, controllertraffic.GlobalClientPolicy{}) {
			t.Fatalf("PutClientPolicy(%#v) result = %#v, want zero result", invalid, got)
		}
	}
	if got, err := repository.GetClientPolicy(ctx, replacement.ClientID); err != nil {
		t.Fatalf("GetClientPolicy(client-a) after invalid replacements error = %v", err)
	} else if !reflect.DeepEqual(got, replacement) {
		t.Fatalf("GetClientPolicy(client-a) after invalid replacements = %#v, want %#v", got, replacement)
	}
	if got, err := repository.GetClientPolicy(ctx, ""); !errors.Is(err, derrors.ErrInvalid) || !reflect.DeepEqual(got, controllertraffic.GlobalClientPolicy{}) {
		t.Fatalf("GetClientPolicy(empty) = %#v, %v, want invalid and zero result", got, err)
	}

	missing, err := repository.GetClientPolicy(ctx, "missing-client")
	if !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetClientPolicy(missing-client) error = %v, want not-found with sql.ErrNoRows", err)
	}
	if !reflect.DeepEqual(missing, controllertraffic.GlobalClientPolicy{}) {
		t.Fatalf("GetClientPolicy(missing-client) result = %#v, want zero result", missing)
	}
	var policyCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM client_quota_policies`).Scan(&policyCount); err != nil {
		t.Fatalf("count client policy rows: %v", err)
	}
	if policyCount != 2 {
		t.Fatalf("client policy row count = %d, want two explicit clients", policyCount)
	}
	if after := readClientPolicyIsolationRows(t, db); !reflect.DeepEqual(after, before) {
		t.Fatalf("client policy writes changed existing Client/binding/Draft/Node rows: got %#v, want %#v", after, before)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	got, err = repository.PutClientPolicy(canceled, replacement)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled PutClientPolicy() error = %v, want context.Canceled", err)
	}
	if !reflect.DeepEqual(got, controllertraffic.GlobalClientPolicy{}) {
		t.Fatalf("canceled PutClientPolicy() result = %#v, want zero result", got)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}
	reopened := openControllerDB(t, dbPath)
	second, err := app.RunControllerMigrations(ctx, reopened)
	if err != nil {
		t.Fatalf("reopen RunControllerMigrations() error = %v", err)
	}
	if len(second.Applied) != 0 || second.CurrentVersion != 3008 {
		t.Fatalf("reopen migration report = %#v, want no applied migrations/current 3008", second)
	}
	repository = storetraffic.NewRepository(reopened)
	for _, want := range []controllertraffic.GlobalClientPolicy{replacement, secondReplacement} {
		got, err := repository.GetClientPolicy(ctx, want.ClientID)
		if err != nil {
			t.Fatalf("reopened GetClientPolicy(%q) error = %v", want.ClientID, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("reopened GetClientPolicy(%q) = %#v, want %#v", want.ClientID, got, want)
		}
	}
	if got, err := repository.GetNodeQuota(ctx, nodePolicy.NodeID); err != nil {
		t.Fatalf("reopened GetNodeQuota(node-a) error = %v", err)
	} else if got != nodePolicy {
		t.Fatalf("reopened GetNodeQuota(node-a) = %#v, want %#v", got, nodePolicy)
	}
	if got := readClientPolicyIsolationRows(t, reopened); !reflect.DeepEqual(got, before) {
		t.Fatalf("reopened existing Client/binding/Draft/Node rows = %#v, want %#v", got, before)
	}
	if err := reopened.Close(); err != nil {
		t.Fatalf("close reopened database: %v", err)
	}
	got, err = repository.GetClientPolicy(ctx, replacement.ClientID)
	if !reflect.DeepEqual(got, controllertraffic.GlobalClientPolicy{}) {
		t.Fatalf("closed-db GetClientPolicy() result = %#v, want zero result", got)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("closed-db GetClientPolicy() error = %T %v, want retained database cause", err, err)
	}
	if !errors.Is(err, domainErr.Err) {
		t.Fatalf("closed-db error does not retain cause %v: %v", domainErr.Err, err)
	}
}

func seedClientPolicyIsolationRows(t *testing.T, db *sql.DB) {
	t.Helper()
	const timestamp = "2030-01-02T03:04:05.000000000Z"
	execClientPolicyFixture(t, db, `INSERT INTO ssh_credentials (id, name, kind, username, encrypted_secret, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, "credential-a", "Credential A", "password", "root", []byte("secret"), timestamp, timestamp)
	execClientPolicyFixture(t, db, `INSERT INTO nodes (id, alias, host, ssh_port, credential_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, "node-a", "Node A", "node-a.example", 22, "credential-a", timestamp, timestamp)
	execClientPolicyFixture(t, db, `INSERT INTO clients (id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?), (?, ?, ?, ?, ?, ?, ?, ?)`,
		"client-a", "Client A", "a@example.test", "uuid-a", "auth-a", "stat-a", timestamp, timestamp,
		"client-b", "Client B", "b@example.test", "uuid-b", "auth-b", "stat-b", timestamp, timestamp)
	execClientPolicyFixture(t, db, `INSERT INTO node_client_bindings (node_id, client_id, inbound_ids, enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`, "node-a", "client-a", `["inbound-a"]`, 1, timestamp, timestamp)
	execClientPolicyFixture(t, db, `INSERT INTO node_drafts (node_id, draft_version, document, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, "node-a", 3, `{"marker":"draft-a"}`, timestamp, timestamp)
}

func execClientPolicyFixture(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("fixture SQL %q: %v", query, err)
	}
}

type clientPolicyIsolationRows struct {
	nodes    [][]any
	clients  [][]any
	bindings [][]any
	drafts   [][]any
}

func readClientPolicyIsolationRows(t *testing.T, db *sql.DB) clientPolicyIsolationRows {
	t.Helper()
	return clientPolicyIsolationRows{
		nodes:    readClientPolicyRows(t, db, `SELECT id, alias, host, ssh_port, credential_id, created_at, updated_at FROM nodes ORDER BY id`),
		clients:  readClientPolicyRows(t, db, `SELECT id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at FROM clients ORDER BY id`),
		bindings: readClientPolicyRows(t, db, `SELECT node_id, client_id, inbound_ids, enabled, created_at, updated_at FROM node_client_bindings ORDER BY node_id, client_id`),
		drafts:   readClientPolicyRows(t, db, `SELECT node_id, draft_version, document, created_at, updated_at FROM node_drafts ORDER BY node_id`),
	}
}

func readClientPolicyRows(t *testing.T, db *sql.DB, query string) [][]any {
	t.Helper()
	rows, err := db.Query(query)
	if err != nil {
		t.Fatalf("read preserved rows with %q: %v", query, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatalf("read preserved row columns: %v", err)
	}
	var result [][]any
	for rows.Next() {
		values := make([]any, len(columns))
		destinations := make([]any, len(values))
		for i := range values {
			destinations[i] = &values[i]
		}
		if err := rows.Scan(destinations...); err != nil {
			t.Fatalf("scan preserved row: %v", err)
		}
		result = append(result, values)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read preserved rows: %v", err)
	}
	return result
}
