package deploy

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
)

func TestApplyPolicyDocumentStoresAllModesAndIdentitiesFromBundleTrafficPolicy(t *testing.T) {
	cases := []struct {
		name string
		mode contractpolicy.NodeUsageMode
	}{
		{name: "max_in_out", mode: contractpolicy.NodeUsageModeMaxInOut},
		{name: "sum_in_out", mode: contractpolicy.NodeUsageModeSumInOut},
		{name: "outbound_only", mode: contractpolicy.NodeUsageModeOutboundOnly},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := applyPolicyFixture(tc.mode)
			store := &recordingTrafficPolicyStore{}
			got, err := ApplyPolicyDocument(context.Background(), bundleTrafficPolicy(t, want), store)
			if err != nil {
				t.Fatalf("ApplyPolicyDocument() error = %v", err)
			}
			if got != (PolicyApplyResult{Applied: true}) {
				t.Fatalf("ApplyPolicyDocument() result = %#v, want applied result", got)
			}
			if store.calls != 1 {
				t.Fatalf("ReplaceCurrentTrafficPolicy() calls = %d, want 1", store.calls)
			}
			if !reflect.DeepEqual(store.policy, want) {
				t.Fatalf("stored policy = %#v, want %#v", store.policy, want)
			}
		})
	}
}

func TestApplyPolicyDocumentRejectsStrictDecodeFailuresWithoutStore(t *testing.T) {
	valid := string(marshalApplyPolicyDocument(t, applyPolicyFixture(contractpolicy.NodeUsageModeSumInOut)))
	cases := []struct {
		name   string
		policy json.RawMessage
	}{
		{name: "missing field", policy: json.RawMessage(`{"node_usage_mode":"sum_in_out","client_identities":[],"inbound_identities":[]}`)},
		{name: "unknown mode", policy: json.RawMessage(`{"node_usage_mode":"invalid","client_identities":[],"inbound_identities":[],"outbound_identities":[]}`)},
		{name: "unknown field", policy: json.RawMessage(valid[:len(valid)-1] + `,"extra":true}`)},
		{name: "duplicate field", policy: json.RawMessage(`{"node_usage_mode":"sum_in_out","node_usage_mode":"max_in_out","client_identities":[],"inbound_identities":[],"outbound_identities":[]}`)},
		{name: "conflicting identity", policy: json.RawMessage(`{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"client-a","xray_user_stat_identity":"identity-a"},{"client_id":"client-a","xray_user_stat_identity":"identity-b"}],"inbound_identities":[],"outbound_identities":[]}`)},
		{name: "malformed JSON", policy: json.RawMessage(`{"node_usage_mode":`)},
		{name: "trailing value", policy: json.RawMessage(valid + `{}`)},
		{name: "invalid identity", policy: json.RawMessage(`{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"","xray_user_stat_identity":"identity-a"}],"inbound_identities":[],"outbound_identities":[]}`)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &recordingTrafficPolicyStore{}
			got, err := ApplyPolicyDocument(context.Background(), tc.policy, store)
			if err == nil {
				t.Fatal("ApplyPolicyDocument() error = nil, want strict decode/validation error")
			}
			if got != (PolicyApplyResult{}) {
				t.Fatalf("ApplyPolicyDocument() result = %#v on error, want zero result", got)
			}
			if store.calls != 0 {
				t.Fatalf("ReplaceCurrentTrafficPolicy() calls = %d, want 0", store.calls)
			}
		})
	}
}

func TestApplyPolicyDocumentStopsOnStoreFailureAndPreservesCause(t *testing.T) {
	cause := errors.New("policy store unavailable")
	store := &recordingTrafficPolicyStore{err: cause}

	want := applyPolicyFixture(contractpolicy.NodeUsageModeSumInOut)
	got, err := ApplyPolicyDocument(
		context.Background(),
		bundleTrafficPolicy(t, want),
		store,
	)
	if err == nil {
		t.Fatal("ApplyPolicyDocument() error = nil, want store error")
	}
	if !errors.Is(err, cause) {
		t.Fatalf("errors.Is(err, cause) = false: %v", err)
	}
	if got != (PolicyApplyResult{}) {
		t.Fatalf("ApplyPolicyDocument() result = %#v on store error, want zero result", got)
	}
	if store.calls != 1 {
		t.Fatalf("ReplaceCurrentTrafficPolicy() calls = %d, want 1", store.calls)
	}
}

func TestApplyPolicyDocumentRealRepositorySuccessPreservesCounters(t *testing.T) {
	db := openApplyPolicyTestDB(t)
	seedApplyPolicyCounter(t, db)
	repo := statepolicy.NewRepository(db)
	oldPolicy := applyPolicyFixture(contractpolicy.NodeUsageModeMaxInOut)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), oldPolicy); err != nil {
		t.Fatalf("seed current policy: %v", err)
	}
	before := readApplyPolicyCounter(t, db)

	want := applyPolicyFixture(contractpolicy.NodeUsageModeOutboundOnly)
	got, err := ApplyPolicyDocument(
		context.Background(),
		bundleTrafficPolicy(t, want),
		repo,
	)
	if err != nil {
		t.Fatalf("ApplyPolicyDocument() error = %v", err)
	}
	if got != (PolicyApplyResult{Applied: true}) {
		t.Fatalf("ApplyPolicyDocument() result = %#v, want applied result", got)
	}
	assertApplyPolicyDocument(t, repo, want)
	if after := readApplyPolicyCounter(t, db); !reflect.DeepEqual(after, before) {
		t.Fatalf("traffic counter changed from %#v to %#v", before, after)
	}
}

func TestApplyPolicyDocumentRealRepositoryFailurePreservesPolicyAndCounters(t *testing.T) {
	db := openApplyPolicyTestDB(t)
	seedApplyPolicyCounter(t, db)
	repo := statepolicy.NewRepository(db)
	oldPolicy := applyPolicyFixture(contractpolicy.NodeUsageModeSumInOut)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), oldPolicy); err != nil {
		t.Fatalf("seed current policy: %v", err)
	}
	before := readApplyPolicyCounter(t, db)

	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TRIGGER reject_current_policy_update
BEFORE UPDATE ON current_traffic_policy
BEGIN
    SELECT RAISE(ABORT, 'policy store failure');
END`); err != nil {
		t.Fatalf("create policy failure trigger: %v", err)
	}

	want := applyPolicyFixture(contractpolicy.NodeUsageModeOutboundOnly)
	got, err := ApplyPolicyDocument(
		context.Background(),
		bundleTrafficPolicy(t, want),
		repo,
	)
	if err == nil {
		t.Fatal("ApplyPolicyDocument() error = nil, want store failure")
	}
	if got != (PolicyApplyResult{}) {
		t.Fatalf("ApplyPolicyDocument() result = %#v on store error, want zero result", got)
	}
	assertApplyPolicyDocument(t, repo, oldPolicy)
	if after := readApplyPolicyCounter(t, db); !reflect.DeepEqual(after, before) {
		t.Fatalf("traffic counter changed from %#v to %#v", before, after)
	}
}

func applyPolicyFixture(mode contractpolicy.NodeUsageMode) contractpolicy.TrafficPolicyDocument {
	return contractpolicy.TrafficPolicyDocument{
		NodeUsageMode: mode,
		ClientIdentities: []contractpolicy.ClientTrafficIdentity{
			{ClientID: "client-a", XrayUserStatIdentity: "xui-client:client-a"},
			{ClientID: "client-b", XrayUserStatIdentity: "xui-client:client-b"},
		},
		InboundIdentities: []contractpolicy.TaggedTrafficIdentity{
			{ObjectID: "inbound-a", XrayTag: "inbound-tag-a"},
			{ObjectID: "inbound-b", XrayTag: "inbound-tag-b"},
		},
		OutboundIdentities: []contractpolicy.TaggedTrafficIdentity{
			{ObjectID: "outbound-a", XrayTag: "outbound-tag-a"},
			{ObjectID: "outbound-b", XrayTag: "outbound-tag-b"},
		},
	}
}

func marshalApplyPolicyDocument(t *testing.T, policy contractpolicy.TrafficPolicyDocument) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(policy)
	if err != nil {
		t.Fatalf("json.Marshal(policy): %v", err)
	}
	return data
}

func bundleTrafficPolicy(t *testing.T, policy contractpolicy.TrafficPolicyDocument) json.RawMessage {
	t.Helper()
	b := bundle.NewBundle(bundle.Manifest{})
	if err := b.AddComponent(bundle.ComponentDescriptor{
		Kind: bundle.KindTrafficPolicy,
		JSON: marshalApplyPolicyDocument(t, policy),
	}); err != nil {
		t.Fatalf("AddComponent(): %v", err)
	}
	return b.TrafficPolicy()
}

type recordingTrafficPolicyStore struct {
	calls  int
	policy contractpolicy.TrafficPolicyDocument
	err    error
}

func (s *recordingTrafficPolicyStore) ReplaceCurrentTrafficPolicy(_ context.Context, policy contractpolicy.TrafficPolicyDocument) error {
	s.calls++
	s.policy = policy
	return s.err
}

type applyPolicyCounterRow struct {
	uplinkTotal     int64
	downlinkTotal   int64
	cycleUsage      int64
	lastRawUplink   int64
	lastRawDownlink int64
	xrayBootID      string
	updatedAt       string
}

func openApplyPolicyTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	if _, err := statecore.MigrateStateDB(db); err != nil {
		_ = db.Close()
		t.Fatalf("MigrateStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func seedApplyPolicyCounter(t *testing.T, db *sql.DB) {
	t.Helper()
	_, err := db.Exec(`
INSERT INTO traffic_counters (
    scope_type, scope_id, uplink_total, downlink_total, cycle_usage,
    last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at
) VALUES ('node', 'node-a', 11, 13, 24, 101, 202, 'boot-a', '2026-08-24T00:00:00Z')`)
	if err != nil {
		t.Fatalf("seed traffic counter: %v", err)
	}
}

func readApplyPolicyCounter(t *testing.T, db *sql.DB) applyPolicyCounterRow {
	t.Helper()
	var row applyPolicyCounterRow
	err := db.QueryRow(`
SELECT uplink_total, downlink_total, cycle_usage,
       last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at
FROM traffic_counters
WHERE scope_type = 'node' AND scope_id = 'node-a'`).Scan(
		&row.uplinkTotal,
		&row.downlinkTotal,
		&row.cycleUsage,
		&row.lastRawUplink,
		&row.lastRawDownlink,
		&row.xrayBootID,
		&row.updatedAt,
	)
	if err != nil {
		t.Fatalf("read traffic counter: %v", err)
	}
	return row
}

func assertApplyPolicyDocument(t *testing.T, repo *statepolicy.Repository, want contractpolicy.TrafficPolicyDocument) {
	t.Helper()
	got, err := repo.CurrentTrafficCollectionPolicy(context.Background())
	if err != nil {
		t.Fatalf("CurrentTrafficCollectionPolicy() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CurrentTrafficCollectionPolicy() = %#v, want %#v", got, want)
	}
}
