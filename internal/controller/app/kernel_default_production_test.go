//go:build linux

package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/systemops"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/controller/telemetry"
	domaintraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

// Opt-in data preparation and lifecycle control only. The normal executable
// owns its embedded SPA, HTTP, shared SSH, Dispatcher and persistent Tasks.
// SSH targets are real external QEMU guests prepared by the material runner.
func TestKernelDefaultProductionFixture(t *testing.T) {
	root := os.Getenv("KERNEL_DEFAULT_PRODUCTION_ROOT")
	if root == "" {
		t.Skip("use .local/kernel-default/run-production with a fresh root/key and external input")
	}
	var input struct {
		Case     string `json:"case"`
		NodeA    string `json:"node_a"`
		NodeB    string `json:"node_b"`
		Expected string `json:"expected_entry_id"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "input.json"))
	if err != nil || json.Unmarshal(raw, &input) != nil || input.NodeA == "" || input.NodeB == "" || input.NodeA == input.NodeB {
		t.Fatal("external input required")
	}
	var guests struct {
		Ports        map[string]int `json:"ports"`
		PasswordFile string         `json:"password_file"`
	}
	raw, err = os.ReadFile(filepath.Join(root, "guests.json"))
	if err != nil || json.Unmarshal(raw, &guests) != nil || guests.Ports["a"] == 0 || guests.Ports["b"] == 0 {
		t.Fatal("real guest endpoints required")
	}
	password, err := os.ReadFile(guests.PasswordFile)
	if err != nil || len(password) == 0 {
		t.Fatal("fresh private SSH credential required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Minute)
	defer cancel()
	cfg := ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: 5 * time.Second, SecretKeyFile: filepath.Join(root, "secret-key")}
	db, err := OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	codec, err := LoadControllerSecretCodec(cfg)
	if err != nil {
		t.Fatal(err)
	}
	c, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: &buildControllerServer{}})
	if err != nil {
		t.Fatal(err)
	}
	defer closeControllerConnectionManager(c)
	for i, id := range []string{input.NodeA, input.NodeB} {
		credential, err := c.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{Name: input.Case + "-ssh-" + strconv.Itoa(i), Type: domaincredentials.CredentialKindPassword, Username: "root", Secret: password})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.nodeRepository.Create(ctx, domainnodes.Node{ID: id, Alias: input.Case + []string{" Alpha", " Beta"}[i], Host: "127.0.0.1", SSHPort: guests.Ports[[]string{"a", "b"}[i]], CredentialID: credential.ID}); err != nil {
			t.Fatal(err)
		}
	}
	tx := storecore.NewTransactor(db)
	clients := storeclients.NewRepository(db, tx)
	clientID := input.Case + "/preserved-client"
	if _, err := clients.Create(ctx, domainclients.GlobalClient{ID: clientID, Name: clientID, Email: "preserved@example.invalid", VLESSUUID: "a7a18bc5-bc2e-4da4-8279-8d43fab594c6", HY2Auth: "fixture-preserved-auth", XrayUserStatIdentity: clientID + "@stat.invalid"}); err != nil {
		t.Fatal(err)
	}
	policy := storetraffic.NewRepository(db)
	if _, err := policy.PutClientPolicy(ctx, domaintraffic.GlobalClientPolicy{ClientID: clientID, QuotaBytes: 123456, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	drafts := storedrafts.NewRepository(db, tx)
	for _, id := range []string{input.NodeA, input.NodeB} {
		if _, err := clients.UpsertBinding(ctx, domainclients.NodeClientBinding{NodeID: id, ClientID: clientID, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}); err != nil {
			t.Fatal(err)
		}
		if _, err := policy.PutNodeQuota(ctx, domaintraffic.NodeQuotaPolicy{NodeID: id, QuotaBytes: 765432, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
			t.Fatal(err)
		}
		draft, err := drafts.GetOrCreate(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		draft.Version++
		draft.Document = draftCompileDocument()
		if _, err := drafts.Save(ctx, draft); err != nil {
			t.Fatal(err)
		}
		if _, err := drafts.CreateRevision(ctx, domaindrafts.NodeRevision{RevisionID: id + "/preserved", Frozen: domaindrafts.FrozenCompilation{Draft: draft, Compiled: compiler.CompiledNode{NodeID: id, JSON: []byte(`{"fixture":"preserved compiled revision"}`)}}}); err != nil {
			t.Fatal(err)
		}
		if err := drafts.SetAppliedRevision(ctx, id, id+"/preserved"); err != nil {
			t.Fatal(err)
		}
		traffic := trafficcontract.TrafficContributionSnapshot{
			NodeID: id, Source: "fixture-preserved",
			Node:    &trafficcontract.NodeTrafficObservation{InboundTotal: 1234, OutboundTotal: 5678, CycleUsage: 90, UpdatedAt: time.Now().UTC()},
			Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: clientID, UplinkTotal: 1234, DownlinkTotal: 5678, CycleUsage: 90, UpdatedAt: time.Now().UTC()}},
		}
		if _, err := storetraffic.NewContributionRepository(db).IngestClientContributions(ctx, traffic); err != nil {
			t.Fatal(err)
		}
		// A declared fixture observation supplies non-empty original BLOB and
		// A-counter evidence; this is not a live Node collection result.
		section := func(value any) map[string]any { return map[string]any{"value": value, "duration_ns": 0, "error": nil} }
		observation, err := json.Marshal(map[string]any{"type": "response", "request_id": "fixture-preserved", "ok": true, "data": map[string]any{
			"schema_version": telemetry.SnapshotSchemaVersion,
			"system":         section(map[string]any{"unavailable": map[string]string{"fixture": "declared preserved observation"}}),
			"xray":           section(map[string]any{"unavailable": map[string]string{"fixture": "declared preserved observation"}}),
			"running_config": section(nil), "traffic": section(traffic), "certificates": section([]any{}),
		}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := telemetry.ParseNodeSnapshot(observation); err != nil {
			t.Fatal(err)
		}
		if err := storesnapshots.NewRepository(db, tx).UpsertObservation(ctx, telemetry.SavedNodeObservation{NodeID: id, ReceivedAt: time.Now().UTC(), Raw: observation}); err != nil {
			t.Fatal(err)
		}
	}
	repo := storetasks.NewRepository(db, tx)
	creator := tasks.NewTaskCreator(repo)
	old, err := creator.CreateTask(ctx, "preserved.terminal", &input.NodeB, json.RawMessage(`{"preserved":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdateStatus(ctx, old.ID, contracttask.StatusSuccess, "preserved", 0); err != nil {
		t.Fatal(err)
	}
	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(pushPort(t)))
	kernelWriteJSON(t, filepath.Join(root, "controller.json"), map[string]any{"database": map[string]any{"path": cfg.DatabasePath, "busy_timeout": "5s"}, "http": map[string]any{"enabled": true, "bind_address": "127.0.0.1", "port": mustFeedbackPort(t, address)}, "https": map[string]any{"enabled": false}, "secret_codec": map[string]any{"key_file": cfg.SecretKeyFile}})
	var child *exec.Cmd
	var done chan error
	start := func() {
		child = exec.Command(os.Getenv("KERNEL_DEFAULT_PRODUCTION_BINARY"), "-config", filepath.Join(root, "controller.json"))
		log, err := os.OpenFile(filepath.Join(root, "controller.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		child.Stdout, child.Stderr = log, log
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		done = make(chan error, 1)
		go func() { done <- child.Wait(); _ = log.Close() }()
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			response, err := http.Get("http://" + address + "/api/v1/tasks?limit=20")
			if err == nil {
				_ = response.Body.Close()
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("normal Controller did not start")
	}
	stop := func() {
		if child == nil {
			return
		}
		_ = child.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(15 * time.Second):
			_ = child.Process.Kill()
			<-done
			t.Error("Controller did not stop gracefully")
		}
		child = nil
	}
	defer stop()
	start()
	kernelWriteJSON(t, filepath.Join(root, "ready.json"), map[string]any{"base": "http://" + address, "pid": child.Process.Pid})
	processed := map[int]bool{}
	for ctx.Err() == nil {
		var command struct {
			ID int    `json:"id"`
			Op string `json:"op"`
		}
		raw, err := os.ReadFile(filepath.Join(root, "command.json"))
		if err != nil || json.Unmarshal(raw, &command) != nil || processed[command.ID] {
			time.Sleep(25 * time.Millisecond)
			continue
		}
		processed[command.ID] = true
		response := map[string]any{"id": command.ID, "op": command.Op}
		switch command.Op {
		case "restart":
			stop()
			start()
			response["pid"] = child.Process.Pid
			kernelWriteJSON(t, filepath.Join(root, "ready.json"), map[string]any{"base": "http://" + address, "pid": child.Process.Pid})
		case "seed":
			for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning} {
				payload, err := json.Marshal(systemops.KernelDefaultResult{NodeID: input.NodeB, Selection: systemops.KernelDefaultSelection{EntryID: input.Expected, Snapshot: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}, Outcome: "queued", Stage: "queued"})
				if err != nil {
					t.Fatal(err)
				}
				task, err := creator.CreateTask(ctx, systemops.KernelDefaultTaskKind, &input.NodeB, payload)
				if err != nil {
					t.Fatal(err)
				}
				if status == contracttask.StatusRunning {
					if _, err := repo.UpdateStatus(ctx, task.ID, status, "kernel_default_generate", 0); err != nil {
						t.Fatal(err)
					}
				}
				response[string(status)] = task.ID
			}
		case "finish":
			stop()
			kernelWriteJSON(t, filepath.Join(root, fmt.Sprintf("response-%d.json", command.ID)), response)
			return
		default:
			t.Fatalf("unknown fixture control %s", command.Op)
		}
		kernelWriteJSON(t, filepath.Join(root, fmt.Sprintf("response-%d.json", command.ID)), response)
	}
	t.Fatal(ctx.Err())
}

func TestKernelDefaultRecoveryPreservesRealRepositoryFacts(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer closeControllerConnectionManager(c)
	ctx := context.Background()
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	nodeID := "preserved exact / Node"
	selection := systemops.KernelDefaultSelection{EntryID: "gnulinux-menu>gnulinux-version-id", Snapshot: strings.Repeat("a", 64)}
	zero, nonzero := 0, 7
	for _, code := range []*int{nil, &zero, &nonzero} {
		result := systemops.KernelDefaultResult{NodeID: nodeID, Selection: selection, Outcome: "queued", Stage: "generate", ExitCode: code, GenerateExit: code}
		if code != nil {
			result.Before = &systemops.KernelDefaultState{NodeID: nodeID, Status: "unsupported", Reason: "recorded_observation"}
			result.After = &systemops.KernelDefaultState{NodeID: nodeID, Status: "unsupported", Reason: "recorded_after"}
		}
		raw, _ := json.Marshal(result)
		task, err := tasks.NewTaskCreator(repo).CreateTask(ctx, systemops.KernelDefaultTaskKind, &nodeID, raw)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.UpdateStatus(ctx, task.ID, contracttask.StatusRunning, "kernel_default_generate", 0); err != nil {
			t.Fatal(err)
		}
		if err := c.kernelDefault.RecoverInterrupted(ctx); err != nil {
			t.Fatal(err)
		}
		latest, err := repo.Get(ctx, task.ID)
		if err != nil {
			t.Fatal(err)
		}
		var actual systemops.KernelDefaultResult
		if err := json.Unmarshal(latest.Payload, &actual); err != nil {
			t.Fatal(err)
		}
		result.Outcome, result.ErrorCode = "unknown", "kernel_default.process_interrupted"
		if latest.Status != contracttask.StatusFailed || !reflect.DeepEqual(actual, result) || latest.NodeID == nil || *latest.NodeID != nodeID || latest.Progress != 0 {
			t.Fatalf("task=%+v actual=%+v expected=%+v", latest, actual, result)
		}
		if err := c.kernelDefault.RecoverInterrupted(ctx); err != nil {
			t.Fatal(err)
		}
		again, _ := repo.Get(ctx, task.ID)
		if !reflect.DeepEqual(again, latest) {
			t.Fatal("terminal task was rewritten")
		}
	}
}
