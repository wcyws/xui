package deploy

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"modernc.org/sqlite"
)

// The Start script isolates the host unit; install Stop/status and F05 use
// production providers against the pinned official Core and migrated Node DB.
func TestInstallMatchedBundleWithEnforcementProductionBundleAndCore(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to the pinned official Xray binary")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatalf("pinned official Xray: %v, %s", err, version)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	root := t.TempDir()
	const nodeID, revisionID = "bundle-node", "bundle-revision"
	now := time.Date(2026, 9, 29, 8, 0, 0, 0, time.UTC)
	apiPort, vlessPort, hysteriaPort := effectiveTestPort(t), effectiveTestPort(t), effectiveTestPort(t)
	complete := effectiveTestConfig(t, root, apiPort, vlessPort, hysteriaPort)
	built := matchedInstallTestBundle(t, ctx, root, nodeID, revisionID, complete, now)
	received := matchedInstallTestWire(t, root, "received.json", built)

	db, err := core.OpenStateDB(filepath.Join(root, "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	meta := core.NewMetaRepository(db)
	if err := meta.SetMeta(core.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}
	counter := counters.NewCounterRepo(db)
	if _, err := counter.AddDelta(counters.TrafficScope{Type: "node", ID: nodeID}, counters.TrafficDelta{Uplink: 500, Downlink: 500}, 8, 400, 400, "old-boot"); err != nil {
		t.Fatal(err)
	}
	reports := enforcement.NewEnforcementRepo(db)
	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, complete, 0o640); err != nil {
		t.Fatal(err)
	}
	configured := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	runtime := newEffectiveTestRuntime(t, root)
	old, err := runtime.StartConfiguredCore(ctx, configured)
	if err != nil || old.PID <= 0 {
		t.Fatalf("old official Core: %#v, %v", old, err)
	}
	apiAddress := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 2)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 2)
	input := MatchedBundleEnforcementInput{
		Install: MatchedBundleInstallInput{
			Eligibility:  statepolicy.NewEligibilityStore(meta, statepolicy.NewRepository(db)),
			ReceivedPath: received, Target: NewBundleTargetValidator(meta), Counter: counter,
			Runtime: runtime, Core: configured, Now: now,
		},
		EnforcementRuntime: xray.NewRuntimeStatusProvider(), Reports: reports, APIAddress: apiAddress,
	}

	missing := input
	missing.Reports = nil
	preflight, err := InstallMatchedBundleWithEnforcement(ctx, missing)
	if err == nil || preflight.FailurePhase != "input" || runtime.stops != 0 || preflight.Matched.ReceivedPath != "" {
		t.Fatalf("F05 dependency preflight = %#v, %v; stops=%d", preflight, err, runtime.stops)
	}

	invalidConfig := bytes.Replace(complete, []byte(`"protocol":"freedom"`), []byte(`"protocol":"not-a-protocol"`), 1)
	if bytes.Equal(invalidConfig, complete) {
		t.Fatal("test did not corrupt outbound protocol")
	}
	invalid := matchedInstallTestVariant(t, root, "invalid.json", built.Manifest(), built, invalidConfig, nil)
	badInput := input
	badInput.Install.ReceivedPath = invalid
	failedInstall, err := InstallMatchedBundleWithEnforcement(ctx, badInput)
	if err == nil || failedInstall.FailurePhase != "install" || failedInstall.Matched.FailurePhase != "install" ||
		!errors.Is(err, xray.ErrConfigInvalid) || !strings.Contains(err.Error(), "phase=check") ||
		failedInstall.Matched.Install.Check.TestResult.ExitCode != 23 || failedInstall.Matched.Install.ConfigReplaced ||
		failedInstall.Matched.Plan.NodeID != nodeID || failedInstall.Enforcement.CoreBootID != "" || runtime.stops != 0 {
		t.Fatalf("real install rejection = %#v, %v; stops=%d", failedInstall, err, runtime.stops)
	}
	if rows, err := reports.List(); err != nil || len(rows) != 0 {
		t.Fatalf("install rejection entered F05: %#v, %v", rows, err)
	}

	applied, err := InstallMatchedBundleWithEnforcement(ctx, input)
	if err != nil || applied.FailurePhase != "" || applied.Matched.FailurePhase != "" ||
		applied.Matched.ReceivedPath != received || applied.Matched.Manifest.RevisionID != revisionID ||
		!bytes.Equal(applied.Matched.CompleteConfig, complete) ||
		!bytes.Equal(applied.Matched.TrafficPolicyJSON, built.TrafficPolicy()) ||
		!applied.Matched.Install.ConfigReplaced || applied.Matched.Install.RebuiltStatus.PID <= 0 ||
		!applied.Enforcement.Complete || !applied.Enforcement.CoreRebuilt || applied.Enforcement.RevisionID != revisionID ||
		applied.Enforcement.Core != configured || applied.Enforcement.APIAddress != apiAddress || runtime.stops != 1 {
		t.Fatalf("same Bundle Install to F05 = %#v, %v; stops=%d", applied, err, runtime.stops)
	}
	if !bytes.Contains(applied.Matched.CompleteConfig, []byte("22222222-2222-4222-8222-222222222222")) ||
		!bytes.Contains(applied.Matched.CompleteConfig, []byte("hy-drop-auth")) ||
		bytes.Contains(applied.Matched.Install.EffectiveConfig, []byte("hy-drop-auth")) {
		t.Fatal("original authentication was lost or effective restriction not applied")
	}
	actualFile, err := os.ReadFile(active)
	if err != nil || !bytes.Equal(actualFile, applied.Matched.Install.EffectiveConfig) {
		t.Fatalf("actual effective file: %v", err)
	}
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 1)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 1)
	users := xray.NewUserProvider(apiAddress)
	for tag, want := range map[string]string{"vless-main": "keep@example.test", "hy-main": "hy-keep@example.test"} {
		actual, err := users.GetInboundUserEmails(ctx, tag)
		if err != nil || !reflect.DeepEqual(actual, []string{want}) {
			t.Fatalf("running %s users = %#v, %v", tag, actual, err)
		}
	}
	boot, err := input.EnforcementRuntime.GetXrayBootID(ctx)
	if err != nil || boot != applied.Enforcement.CoreBootID ||
		!strings.HasPrefix(boot, strconv.Itoa(applied.Matched.Install.RebuiltStatus.PID)+":") {
		t.Fatalf("actual Core boot = %q, %v; receipt=%#v", boot, err, applied.Enforcement)
	}
	rows, err := reports.List()
	if err != nil || len(rows) != 7 || len(applied.Enforcement.Recorded) != 7 {
		t.Fatalf("actual F16 reports = %#v, %v; receipt=%#v", rows, err, applied.Enforcement.Recorded)
	}
	byScope := make(map[counters.TrafficScope]enforcement.EnforcementState, len(rows))
	for _, row := range rows {
		byScope[row.Scope] = row
	}
	for _, row := range applied.Enforcement.Recorded {
		if byScope[row.Scope] != row {
			t.Fatalf("F16 row differs from this Plan receipt: %#v", row)
		}
	}
	for _, client := range []struct {
		id      string
		allowed bool
	}{{"keep", true}, {"drop", false}, {"hy-keep", true}, {"hy-drop", false}} {
		if byScope[counters.TrafficScope{Type: "client", ID: client.id}].Allowed != client.allowed {
			t.Fatalf("F16 client decision differs for %s", client.id)
		}
	}
	for _, inbound := range []string{"vless-id", "hy-id"} {
		if !byScope[counters.TrafficScope{Type: "inbound", ID: inbound}].Allowed {
			t.Fatalf("F16 inbound decision differs for %s", inbound)
		}
	}
	if !byScope[counters.TrafficScope{Type: "node", ID: nodeID}].Allowed {
		t.Fatal("F16 node decision differs")
	}

	// The next real install rebuilds Core again. F16 fails after client rows
	// commit, so the new entry must preserve both successful install and partial F05.
	if _, err := db.Exec(`CREATE TRIGGER fail_node_report BEFORE UPDATE ON enforcement_states
		WHEN NEW.scope_type = 'node' AND NEW.scope_id = 'bundle-node'
		BEGIN SELECT RAISE(FAIL, 'node report rejected'); END`); err != nil {
		t.Fatal(err)
	}
	var writesBefore int
	if err := db.QueryRow(`SELECT total_changes()`).Scan(&writesBefore); err != nil {
		t.Fatal(err)
	}
	partial, err := InstallMatchedBundleWithEnforcement(ctx, input)
	var writesAfter int
	if scanErr := db.QueryRow(`SELECT total_changes()`).Scan(&writesAfter); scanErr != nil {
		t.Fatal(scanErr)
	}
	var sqliteErr *sqlite.Error
	if err == nil || partial.FailurePhase != "enforcement" || partial.Matched.FailurePhase != "" ||
		!errors.As(err, &sqliteErr) || !strings.Contains(err.Error(), "node report rejected") ||
		!partial.Matched.Install.ConfigReplaced || partial.Matched.Install.RebuiltStatus.PID <= 0 ||
		partial.Enforcement.Complete || len(partial.Enforcement.Recorded) != 6 ||
		partial.Enforcement.CoreBootID == "" || runtime.stops != 2 || writesAfter-writesBefore != 6 ||
		!bytes.Equal(partial.Matched.CompleteConfig, complete) ||
		!reflect.DeepEqual(partial.Matched.Plan, applied.Matched.Plan) ||
		!reflect.DeepEqual(partial.Matched.TrafficPolicy, applied.Matched.TrafficPolicy) {
		t.Fatalf("real F16 failure = %#v, %v; stops=%d", partial, err, runtime.stops)
	}
}
