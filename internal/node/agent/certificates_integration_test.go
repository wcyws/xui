//go:build linux

package agent

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
)

// Source preparation only; --version does not contact DNS or a CA.
func TestACMEClientPrepareVM(t *testing.T) {
	output := os.Getenv("XUI_ACME_CLIENT_PROOF")
	if output == "" {
		t.Skip("explicit authorized VM preparation input required")
	}
	cfg, err := LoadAgentConfig()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(filepath.Dir(cfg.StateDBPath), "certificates", "client")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	client := cert.ACMEClient{Root: root}
	if err := client.InstallACMEClient(ctx); err != nil {
		t.Fatal(err)
	}
	facts := map[string]any{"commit": cert.ACMECommit, "root": root}
	for _, name := range []string{"acme.sh", "dnsapi/dns_cf.sh"} {
		path := filepath.Join(root, name)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(raw)
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		facts[name] = map[string]any{"sha256": hex.EncodeToString(h[:]), "mode": info.Mode().Perm()}
	}
	version, err := exec.CommandContext(ctx, "sh", filepath.Join(root, "acme.sh"), "--version").Output()
	if err != nil {
		t.Fatal(err)
	}
	facts["version"] = string(version)
	raw, err := json.MarshalIndent(facts, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, raw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Log(string(raw))
}

func TestCertificateRecoveryErrorKeepsOriginalAgentCommands(t *testing.T) {
	root, err := os.MkdirTemp("", "cert-agent-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	dbPath := filepath.Join(root, "state.db")
	db, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	if err := core.NewMetaRepository(db).SetMeta(core.NodeIDMetaKey, "node"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	broken := filepath.Join(root, "certificates", "broken")
	if err := os.MkdirAll(broken, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(broken, "policy.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	socket := filepath.Join(root, "a")
	go func() { done <- RunAgent(ctx, AgentConfig{StateDBPath: dbPath, IPCSocketPath: socket}) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	waitForAgentSocket(t, socket)
	snapshot := readAgentSnapshot(t, socket, "broken-certificate-domain")
	var sections map[string]json.RawMessage
	_ = json.Unmarshal(snapshot.Data, &sections)
	if !snapshot.OK || sections["traffic"] == nil || sections["certificates"] == nil || sections["certificate_autonomy"] == nil {
		t.Fatal("certificate domain disabled original snapshot")
	}
	var section struct {
		Error *string `json:"error"`
	}
	_ = json.Unmarshal(sections["certificate_autonomy"], &section)
	if section.Error == nil {
		t.Fatal("missing certificate failure")
	}
	for _, name := range []string{"agent.health", "deploy.apply"} {
		conn, err := net.Dial("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		request, _ := json.Marshal(command.CommandRequest{SchemaVersion: command.SchemaVersionV1, RequestID: name, Command: name, Payload: json.RawMessage(`{}`)})
		_, err = conn.Write(append(request, '\n'))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := bufio.NewReader(conn).ReadBytes('\n')
		conn.Close()
		if err != nil {
			t.Fatal(err)
		}
		var response command.CommandResponse
		if err := json.Unmarshal(raw, &response); err != nil {
			t.Fatal(err)
		}
		if response.RequestID != name || response.Type != command.ResponseType {
			t.Fatal("original command unreachable", name)
		}
		if name == "agent.health" {
			var health struct {
				DBHealthy bool `json:"db_healthy"`
			}
			if err := json.Unmarshal(response.Data, &health); err != nil || !health.DBHealthy || (!response.OK && (response.Error == nil || response.Error.Code != "node.agent_health_unhealthy")) {
				t.Fatal("original health provider was not reached", response.Error, err)
			}
			// This local fixture has no managed Core. Its original core-unhealthy
			// result is preserved; certificate failure must not stop the provider.
		}
		if name == "deploy.apply" && (response.OK || response.Error == nil || response.Error.Code != "node.deploy_apply_failed") {
			t.Fatal("independent Apply handler validation was not reached", response.Error)
		}
	}
}

// This explicit operator proof runs on the already-authorized sole-writer VM.
// It submits real local PEM through the production owner. It is not an ACME
// substitute, and the ordinary Agent service must be stopped by the driver.
func TestCertificateOwnerVM(t *testing.T) {
	path := os.Getenv("XUI_CERTIFICATE_OWNER_PROOF")
	if path == "" {
		t.Skip("explicit VM input and single-writer handoff required")
	}
	var in struct {
		Install         cert.InstallCertificateInput       `json:"install"`
		Output          string                             `json:"output"`
		WaitSeconds     int                                `json:"wait_seconds"`
		Eligibility     []trafficpolicy.EligibilityRequest `json:"eligibility"`
		NodeQuota       *trafficpolicy.NodeQuotaRequest    `json:"node_quota"`
		FailPersistence bool                               `json:"fail_persistence"`
		FailRecovery    bool                               `json:"fail_recovery"`
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadAgentConfig()
	if err != nil {
		t.Fatal(err)
	}
	db, err := core.OpenStateDB(cfg.StateDBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	meta := core.NewMetaRepository(db)
	nodeID, err := meta.GetMeta(core.NodeIDMetaKey)
	if err != nil {
		t.Fatal(err)
	}
	runtime := xray.NewRuntimeStatusProvider()
	counter := counters.NewCounterRepo(db)
	policy := statepolicy.NewRepository(db)
	eligibility := statepolicy.NewEligibilityStore(meta, policy)
	owner := newTrafficRuntime(nodeID, cfg, deploy.MatchedBundleFailureOutcomeInput{
		RunningRecord: deploy.MatchedBundleRunningRecordInput{
			SourceRetention: deploy.MatchedBundleSourceRetentionInput{
				PolicyCommit: deploy.MatchedBundlePolicyCommitInput{
					Enforcement: deploy.MatchedBundleEnforcementInput{
						Install:            deploy.MatchedBundleInstallInput{Target: deploy.NewBundleTargetValidator(meta), Counter: counter, Runtime: runtime, Eligibility: eligibility},
						EnforcementRuntime: runtime, Reports: enforcement.NewEnforcementRepo(db), APIAddress: cfg.Core.APIAddress},
					PolicyStore: policy}, StateDBPath: cfg.StateDBPath}, Running: stateslots.NewRunningConfigRepo(db)}, CurrentPolicy: eligibility}, runtime, counter)
	owner.eligibility, owner.db, owner.certificateInstaller = eligibility, db, cert.NewCertificateInstaller(meta)
	processCtx, stopProcess := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stopProcess()
	ctx, cancel := context.WithTimeout(processCtx, 90*time.Second)
	go owner.run(ctx)
	defer func() { cancel(); <-owner.done }()
	// Complete the owner's real initial tick before arming any fault. Otherwise
	// an injected certificate-recovery fault could hit unrelated startup work.
	if _, err := owner.CollectNodeACycle(ctx); err != nil {
		t.Fatal(err)
	}
	for _, request := range in.Eligibility {
		if _, err := owner.ApplyEligibility(ctx, request); err != nil {
			t.Fatal(err)
		}
	}
	before, err := counter.List(counters.CounterFilter{})
	if err != nil {
		t.Fatal(err)
	}
	sourceBefore, _, sourceErr := owner.pairedSource(ctx)
	digest := func(v any) string { b, _ := json.Marshal(v); h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
	waitStarted := time.Now().UTC()
	if in.WaitSeconds > 0 {
		if in.WaitSeconds > 60 {
			t.Fatal("proof wait exceeds one minute")
		}
		// Explicit local candidate wait: the ordinary owner tick continues.
		// This does not claim that external DNS propagation was observed.
		select {
		case <-time.After(time.Duration(in.WaitSeconds) * time.Second):
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if in.NodeQuota != nil {
		if _, err := owner.ApplyNodeQuota(ctx, *in.NodeQuota); err != nil {
			t.Fatal(err)
		}
	}
	submitted := time.Now().UTC()
	if in.FailPersistence {
		if _, err := db.Exec(`CREATE TRIGGER worker_2127_fail_cert BEFORE UPDATE ON node_meta WHEN NEW.key='cert.installations' BEGIN SELECT RAISE(ABORT,'worker-2127-install-persist-proof'); END`); err != nil {
			t.Fatal(err)
		}
		defer func() { _, _ = db.Exec(`DROP TRIGGER worker_2127_fail_cert`) }()
	}
	if in.FailRecovery {
		if _, err := db.Exec(`CREATE TRIGGER worker_2127_fail_recovery BEFORE INSERT ON enforcement_states BEGIN SELECT RAISE(ABORT,'worker-2127-recovery-proof'); END`); err != nil {
			t.Fatal(err)
		}
		defer func() { _, _ = db.Exec(`DROP TRIGGER IF EXISTS worker_2127_fail_recovery`) }()
	}
	result, commitErr := owner.InstallCertificateFiles(ctx, in.Install)
	var retry *cert.CommitResult
	if in.FailRecovery {
		if _, err := db.Exec(`DROP TRIGGER worker_2127_fail_recovery`); err != nil {
			t.Fatal(err)
		}
		service := cert.NewService(ctx, cfg.StateDBPath, nodeID, owner.certificateInstaller, owner)
		if _, err := service.ApplyCertificatePolicy(ctx, cert.Policy{ProfileID: in.Install.ProfileID, NodeID: nodeID, Hostname: in.Install.ExpectedDomains[0], ProviderID: "local-proof", ZoneID: "local-proof", Token: "local-proof-not-a-credential", CADirectory: "https://acme-staging-v02.api.letsencrypt.org/directory", CertificatePath: in.Install.TargetCertificatePath, PrivateKeyPath: in.Install.TargetPrivateKeyPath}); err != nil {
			t.Fatal(err)
		}
		select {
		case <-time.After(6 * time.Second):
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		value, retryErr := owner.InstallCertificateFiles(ctx, in.Install)
		retry = &value
		if retryErr == nil || value.FailurePhase != "owner_blocked" || value.InstallAttempted {
			t.Fatal("policy/tick/retry bypassed blocked", value, retryErr)
		}
	}
	after, err := counter.List(counters.CounterFilter{})
	if err != nil {
		t.Fatal(err)
	}
	sourceAfter, _, afterSourceErr := owner.pairedSource(ctx)
	value := struct {
		Result                    cert.CommitResult `json:"result"`
		Failed                    bool              `json:"failed"`
		Before, After             []counters.TrafficCounter
		WaitStarted, Submitted    time.Time
		SourceBefore, SourceAfter string
		BlockedRetry              *cert.CommitResult
	}{Result: result, Failed: commitErr != nil, Before: before, After: after, WaitStarted: waitStarted, Submitted: submitted, BlockedRetry: retry}
	if sourceErr == nil {
		value.SourceBefore = digest(sourceBefore)
	}
	if afterSourceErr == nil {
		value.SourceAfter = digest(sourceAfter)
	}
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(in.Output, encoded, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("result=%s", encoded)
	if in.FailPersistence {
		if commitErr == nil || result.FilesRestored == nil || !*result.FilesRestored || result.RuntimeRecovery == nil || result.RuntimeRecovery.Restored == in.FailRecovery {
			t.Fatalf("expected actual failed installation with restored files/runtime: %v", commitErr)
		}
	} else if commitErr != nil {
		t.Fatal(commitErr)
	}
}
