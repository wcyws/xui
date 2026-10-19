//go:build linux

package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
)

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
		if response.Error != nil && response.Error.Code == "node.command_not_found" {
			t.Fatal("original handler missing", name)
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
		Install cert.InstallCertificateInput `json:"install"`
		Output  string                       `json:"output"`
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
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	go owner.run(ctx)
	defer func() { cancel(); <-owner.done }()
	result, commitErr := owner.InstallCertificateFiles(ctx, in.Install)
	value := struct {
		Result cert.CommitResult `json:"result"`
		Failed bool              `json:"failed"`
	}{result, commitErr != nil}
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(in.Output, encoded, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("result=%s", encoded)
	if commitErr != nil {
		t.Fatal(commitErr)
	}
}
