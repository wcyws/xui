package deploy

import (
	certificatemigrations "github.com/wcyws/xui/migrations/controller/certificates"
	clientmigrations "github.com/wcyws/xui/migrations/controller/clients"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	draftmigrations "github.com/wcyws/xui/migrations/controller/drafts"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	relaymigrations "github.com/wcyws/xui/migrations/controller/relay"
	snapshotmigrations "github.com/wcyws/xui/migrations/controller/snapshots"
	taskmigrations "github.com/wcyws/xui/migrations/controller/tasks"
	templatemigrations "github.com/wcyws/xui/migrations/controller/templates"
	trafficmigrations "github.com/wcyws/xui/migrations/controller/traffic"
	_ "modernc.org/sqlite"

	"bytes"
	"context"
	"database/sql"
	"encoding/json"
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

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	controllerdeployment "github.com/wcyws/xui/internal/controller/deployment"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/quota"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

// The official Core and production repositories run here. The existing
// systemctl script only isolates the host; it does not prove production
// systemd binding or a complete ApplyBundle/F05 caller.
func TestInstallMatchedBundleConfigProductionBundleAndCore(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to the pinned official Xray binary")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatalf("pinned official Xray: %v, %s", err, version)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	root := t.TempDir()
	const nodeID = "matched-node"
	const revisionID = "matched-revision"
	now := time.Date(2026, 9, 29, 8, 0, 0, 0, time.UTC)
	apiPort, vlessPort, hysteriaPort := effectiveTestPort(t), effectiveTestPort(t), effectiveTestPort(t)
	complete := effectiveTestConfig(t, root, apiPort, vlessPort, hysteriaPort)
	matched := matchedInstallTestBundle(t, ctx, root, nodeID, revisionID, complete, now)
	manifest := matched.Manifest()
	policyJSON := matched.TrafficPolicy()
	var candidate trafficpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(policyJSON, &candidate); err != nil || candidate.ValidateFull() != nil {
		t.Fatalf("production matched policy: %v", err)
	}
	if !bytes.Equal(matched.CoreConfig(), complete) {
		t.Fatal("production Bundle changed the complete Core JSON")
	}
	received := matchedInstallTestWire(t, root, "received.json", matched)

	nodeDB, err := statecore.OpenStateDB(filepath.Join(root, "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer nodeDB.Close()
	nodeDB.SetMaxOpenConns(1)
	if _, err := statecore.MigrateStateDB(nodeDB); err != nil {
		t.Fatal(err)
	}
	meta := statecore.NewMetaRepository(nodeDB)
	if err := meta.SetMeta(statecore.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}
	policyRepo := statepolicy.NewRepository(nodeDB)
	oldPolicy := effectiveTestPolicy()
	oldQuota := int64(5) // CycleUsage=8: reading this singleton would deny every user.
	oldPolicy.NodeQuotaBytes = &oldQuota
	if err := policyRepo.ReplaceCurrentTrafficPolicy(ctx, oldPolicy); err != nil {
		t.Fatal(err)
	}
	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, complete, 0o640); err != nil {
		t.Fatal(err)
	}
	core := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	runningRepo := stateslots.NewRunningConfigRepo(nodeDB)
	oldRunning := stateslots.RunningConfigState{
		RequestedRevisionID: "old-revision", RunningRevisionID: "old-revision",
		CoreType: "xray", CoreVersion: "26.7.28", BinaryPath: binary, ConfigPath: active,
		RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded,
	}
	if err := runningRepo.Upsert(oldRunning); err != nil {
		t.Fatal(err)
	}
	counterRepo := counters.NewCounterRepo(nodeDB)
	runtime := newEffectiveTestRuntime(t, root)
	input := MatchedBundleInstallInput{
		Eligibility:  statepolicy.NewEligibilityStore(meta, statepolicy.NewRepository(nodeDB)),
		ReceivedPath: received, Target: NewBundleTargetValidator(meta), Counter: counterRepo,
		Runtime: runtime, Core: core, Now: now,
	}
	noCounter, err := InstallMatchedBundleConfig(ctx, input)
	if err == nil || noCounter.FailurePhase != "evaluate" || !errors.Is(err, sql.ErrNoRows) ||
		noCounter.Plan.NodeID != "" || noCounter.CompleteConfig != nil || runtime.stops != 0 {
		t.Fatalf("missing exact Node counter result=%#v error=%v stops=%d", noCounter, err, runtime.stops)
	}
	if _, err := counterRepo.AddDelta(counters.TrafficScope{Type: "node", ID: nodeID}, counters.TrafficDelta{Uplink: 500, Downlink: 500}, 8, 400, 400, "old-boot"); err != nil {
		t.Fatal(err)
	}
	beforeCounter, err := counterRepo.Get(counters.TrafficScope{Type: "node", ID: nodeID})
	if err != nil || beforeCounter.CycleUsage != 8 || beforeCounter.UplinkTotal+beforeCounter.DownlinkTotal == 8 {
		t.Fatalf("counter setup: %#v, %v", beforeCounter, err)
	}
	oldPlan, err := quota.EvaluateAllPolicies(ctx, nodeID, policyRepo, counterRepo, now)
	if err != nil || oldPlan.Node.Allowed {
		t.Fatalf("old singleton does not visibly differ: %#v, %v", oldPlan, err)
	}
	var writesBefore int
	if err := nodeDB.QueryRowContext(ctx, "SELECT total_changes()").Scan(&writesBefore); err != nil {
		t.Fatal(err)
	}

	oldCore, err := runtime.StartConfiguredCore(ctx, core)
	if err != nil || oldCore.PID <= 0 {
		t.Fatalf("old official Core: %#v, %v", oldCore, err)
	}
	apiAddress := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 2)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 2)
	oldFile, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}

	wrongManifest := manifest
	wrongManifest.NodeID = "another-node"
	wrongTarget := matchedInstallTestVariant(t, root, "wrong-target.json", wrongManifest, matched, nil, nil)
	badInput := input
	badInput.ReceivedPath = wrongTarget
	wrong, err := InstallMatchedBundleConfig(ctx, badInput)
	if err == nil || wrong.FailurePhase != "target" || !errors.Is(err, ErrBundleTargetMismatch) || wrong.Plan.NodeID != "" || runtime.stops != 0 {
		t.Fatalf("wrong target result=%#v error=%v stops=%d", wrong, err, runtime.stops)
	}
	fourFields := trafficpolicy.TrafficPolicyDocument{
		NodeUsageMode: candidate.NodeUsageMode, ClientIdentities: candidate.ClientIdentities,
		InboundIdentities: candidate.InboundIdentities, OutboundIdentities: candidate.OutboundIdentities,
	}
	fourJSON, err := json.Marshal(fourFields)
	if err != nil {
		t.Fatal(err)
	}
	incomplete := matchedInstallTestVariant(t, root, "incomplete.json", manifest, matched, nil, fourJSON)
	badInput.ReceivedPath = incomplete
	missing, err := InstallMatchedBundleConfig(ctx, badInput)
	if err == nil || missing.FailurePhase != "policy" || missing.Plan.NodeID != "" || runtime.stops != 0 {
		t.Fatalf("incomplete policy result=%#v error=%v stops=%d", missing, err, runtime.stops)
	}
	invalidConfig := bytes.Replace(complete, []byte(`"protocol":"freedom"`), []byte(`"protocol":"not-a-protocol"`), 1)
	if bytes.Equal(invalidConfig, complete) {
		t.Fatal("test did not corrupt outbound protocol")
	}
	invalid := matchedInstallTestVariant(t, root, "invalid-config.json", manifest, matched, invalidConfig, nil)
	badInput.ReceivedPath = invalid
	rejected, err := InstallMatchedBundleConfig(ctx, badInput)
	if err == nil || rejected.FailurePhase != "install" || !strings.Contains(err.Error(), "phase=check") || !errors.Is(err, xray.ErrConfigInvalid) ||
		rejected.ReceivedPath != invalid || rejected.Plan.NodeID != nodeID || !bytes.Equal(rejected.TrafficPolicyJSON, policyJSON) ||
		rejected.Install.Check.RevisionID != revisionID || rejected.Install.Check.TestResult.ExitCode != 23 || rejected.Install.ConfigReplaced || runtime.stops != 0 {
		t.Fatalf("official check rejection result=%#v error=%v stops=%d", rejected.Install, err, runtime.stops)
	}
	if current, err := os.ReadFile(active); err != nil || !bytes.Equal(current, oldFile) {
		t.Fatalf("pre-Stop rejection changed active file: %v", err)
	}
	if status, err := xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx); err != nil || status.PID != oldCore.PID {
		t.Fatalf("pre-Stop rejection changed old Core: %#v, %v", status, err)
	}

	installed, err := InstallMatchedBundleConfig(ctx, input)
	if err != nil || installed.FailurePhase != "" || installed.ReceivedPath != received || installed.Manifest.RevisionID != revisionID ||
		!bytes.Equal(installed.CompleteConfig, complete) || !bytes.Equal(installed.TrafficPolicyJSON, policyJSON) ||
		!reflect.DeepEqual(installed.TrafficPolicy, candidate) || installed.Plan.NodeID != nodeID || !installed.Plan.Node.Allowed ||
		len(installed.Plan.Inbounds) != 2 || len(installed.Plan.Inbounds[0].Members) != 2 || len(installed.Plan.Inbounds[1].Members) != 2 ||
		!installed.Plan.Inbounds[0].Members[0].Decision.Allowed || installed.Plan.Inbounds[0].Members[1].Decision.Allowed ||
		!installed.Plan.Inbounds[1].Members[0].Decision.Allowed || installed.Plan.Inbounds[1].Members[1].Decision.Allowed ||
		!installed.Install.ConfigReplaced || !installed.Install.Check.TestResult.Started || installed.Install.RebuiltStatus.PID <= 0 || runtime.stops != 1 {
		t.Fatalf("matched install result=%#v error=%v stops=%d", installed, err, runtime.stops)
	}
	if current, err := os.ReadFile(active); err != nil || !bytes.Equal(current, installed.Install.EffectiveConfig) ||
		bytes.Contains(current, []byte("hy-drop-auth")) || bytes.Contains(current, []byte("drop@example.test")) {
		t.Fatalf("effective file did not use matched policy: %v", err)
	}
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 1)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 1)
	if !bytes.Contains(installed.CompleteConfig, []byte("hy-drop-auth")) || !bytes.Contains(installed.TrafficPolicyJSON, []byte("client_eligibilities")) {
		t.Fatal("original authenticated source or complete policy was lost")
	}
	gotPolicy, err := policyRepo.CurrentTrafficPolicy(ctx)
	if err != nil || !reflect.DeepEqual(gotPolicy, oldPolicy) {
		t.Fatalf("old singleton changed: %v", err)
	}
	gotCounter, err := counterRepo.Get(counters.TrafficScope{Type: "node", ID: nodeID})
	if err != nil || !reflect.DeepEqual(gotCounter, beforeCounter) {
		t.Fatalf("counter changed: %#v, %v", gotCounter, err)
	}
	gotRunning, err := runningRepo.Get()
	if err != nil || gotRunning == nil || !reflect.DeepEqual(*gotRunning, oldRunning) {
		t.Fatalf("running record changed: %#v, %v", gotRunning, err)
	}
	var writesAfter int
	if err := nodeDB.QueryRowContext(ctx, "SELECT total_changes()").Scan(&writesAfter); err != nil || writesAfter != writesBefore {
		t.Fatalf("node DB writes changed from %d to %d: %v", writesBefore, writesAfter, err)
	}

	// The checked candidate is valid. A business port occupied after Stop makes
	// the real subsequent start fail, preserving the outer and inner phases.
	var occupied net.Listener
	runtime.afterStop = func() error {
		var listenErr error
		occupied, listenErr = net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(vlessPort)))
		return listenErr
	}
	defer func() {
		if occupied != nil {
			occupied.Close()
		}
	}()
	failed, err := InstallMatchedBundleConfig(ctx, input)
	var exitErr *exec.ExitError
	if err == nil || failed.FailurePhase != "install" || !strings.Contains(err.Error(), "phase=start") || !errors.As(err, &exitErr) ||
		failed.ReceivedPath != received || !bytes.Equal(failed.TrafficPolicyJSON, policyJSON) || failed.Plan.NodeID != nodeID ||
		!failed.Install.ConfigReplaced || failed.Install.Check.TestResult.ExitCode != 0 || failed.Install.StopStatus.PID != 0 ||
		failed.Install.RebuiltStatus.PID != 0 || runtime.stops != 2 {
		t.Fatalf("real start failure result=%#v error=%v stops=%d", failed, err, runtime.stops)
	}
	if current, err := os.ReadFile(active); err != nil || !bytes.Equal(current, failed.Install.EffectiveConfig) {
		t.Fatalf("failed start lost replaced-file fact: %v", err)
	}
	if gotPolicy, err := policyRepo.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(gotPolicy, oldPolicy) {
		t.Fatalf("failed start changed old policy: %v", err)
	}
	if err := nodeDB.QueryRowContext(ctx, "SELECT total_changes()").Scan(&writesAfter); err != nil || writesAfter != writesBefore {
		t.Fatalf("failed start wrote node DB: %d to %d, %v", writesBefore, writesAfter, err)
	}
}

func matchedInstallTestBundle(t *testing.T, ctx context.Context, root, nodeID, revisionID string, complete []byte, now time.Time) *bundle.Bundle {
	t.Helper()
	controllerDB, err := matchedTestControllerDB(ctx, filepath.Join(root, "controller.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer controllerDB.Close()
	if _, err := matchedTestMigrate(ctx, controllerDB); err != nil {
		t.Fatal(err)
	}
	compiled := compiler.CompiledNode{
		NodeID: nodeID, CoreType: "xray", TargetVersion: "26.7.28", JSON: complete,
		ClientIdentities: []compiler.ClientIdentity{
			{ClientID: "keep", CoreEmail: "keep@example.test"}, {ClientID: "drop", CoreEmail: "drop@example.test"},
			{ClientID: "hy-keep", CoreEmail: "hy-keep@example.test"}, {ClientID: "hy-drop", CoreEmail: "hy-drop@example.test"},
		},
		InboundBindings: []compiler.InboundBinding{
			{InboundID: "vless-id", Tag: "vless-main", Protocol: "vless", ClientIDs: []string{"keep", "drop"}},
			{InboundID: "hy-id", Tag: "hy-main", Protocol: "hysteria", ClientIDs: []string{"hy-keep", "hy-drop"}},
		},
		OutboundIdentities: []compiler.OutboundIdentity{{OutboundID: "direct-id", Tag: "direct", Protocol: "freedom"}},
	}
	revision, err := storedrafts.NewRepository(controllerDB, storecore.NewTransactor(controllerDB)).CreateRevision(ctx, controllerdrafts.NodeRevision{
		RevisionID: revisionID, Frozen: controllerdrafts.FrozenCompilation{
			Draft: controllerdrafts.Draft{NodeID: nodeID, Version: 1}, Compiled: compiled,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	policies := storetraffic.NewRepository(controllerDB)
	for _, id := range []string{"keep", "drop", "hy-keep", "hy-drop"} {
		if _, err := policies.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: id, QuotaBytes: 100, Enabled: id == "keep" || id == "hy-keep"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := policies.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 15, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
		t.Fatal(err)
	}
	quotaPolicy, err := policies.GetNodeQuota(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	eligibility := controllertraffic.NewClientEligibilityService(policies, storetraffic.NewContributionRepository(controllerDB))
	built, err := controllerdeployment.BuildMatchedPolicyBundle(ctx, revision, quotaPolicy, eligibility, now)
	if err != nil {
		t.Fatal(err)
	}
	return built
}

func matchedInstallTestWire(t *testing.T, root, name string, built *bundle.Bundle) string {
	t.Helper()
	wire, err := json.Marshal(built)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, name)
	if err := os.WriteFile(path, wire, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func matchedInstallTestVariant(t *testing.T, root, name string, manifest bundle.Manifest, base *bundle.Bundle, config, policy json.RawMessage) string {
	t.Helper()
	variant := bundle.NewBundle(manifest)
	for _, component := range base.Components() {
		switch component.Kind {
		case bundle.KindCoreConfig:
			if config != nil {
				component.JSON = config
			}
		case bundle.KindTrafficPolicy:
			if policy != nil {
				component.JSON = policy
			}
		}
		if err := variant.AddComponent(component); err != nil {
			t.Fatal(err)
		}
	}
	return matchedInstallTestWire(t, root, name, variant)
}

// The original fixture connection policy and migration groups, without the
// app composition root's dependency back into this same deploy package.
func matchedTestControllerDB(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout%3D1000&_pragma=foreign_keys%3DON")
	if err != nil {
		return nil, err
	}
	closeFailure := func(err error) (*sql.DB, error) { return nil, errors.Join(err, db.Close()) }
	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		return closeFailure(err)
	}
	if _, err := storecore.NewHealthChecker(db).Health(ctx); err != nil {
		return closeFailure(err)
	}
	return db, nil
}
func matchedTestMigrate(ctx context.Context, db *sql.DB) (storecore.MigrationReport, error) {
	definitions := make([]storecore.Migration, 0)
	definitions = append(definitions, credentialmigrations.Definitions()...)
	definitions = append(definitions, nodemigrations.Definitions()...)
	definitions = append(definitions, clientmigrations.Definitions()...)
	definitions = append(definitions, taskmigrations.Definitions()...)
	definitions = append(definitions, snapshotmigrations.Definitions()...)
	definitions = append(definitions, draftmigrations.Definitions()...)
	definitions = append(definitions, trafficmigrations.Definitions()...)
	definitions = append(definitions, templatemigrations.Definitions()...)
	definitions = append(definitions, certificatemigrations.Definitions()...)
	definitions = append(definitions, relaymigrations.Definitions()...)
	return storecore.NewMigrator(db, definitions).Migrate(ctx)
}
