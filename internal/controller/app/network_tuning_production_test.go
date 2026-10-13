//go:build linux

package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/systemops"
	"github.com/wcyws/xui/internal/controller/tasks"
	domaintraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

func TestNetworkTuningProductionComposition(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer closeControllerConnectionManager(c)
	if c.networkTuning == nil || c.Services.NetworkTuner != c.networkTuning {
		t.Fatal("network tuning not composed over original resources")
	}
	w := httptest.NewRecorder()
	httpapi.BuildRouter(c.Services).ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/nodes/missing/system/tuning", strings.NewReader(`{"preset":"bbr-fq-tfo"}`)))
	if w.Code != 404 {
		t.Fatal(w.Code, w.Body.String())
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&count); err != nil || count != 0 {
		t.Fatal("missing node created Task", err)
	}
	if _, err := db.Exec(`INSERT INTO tasks (id,kind,node_id,payload,status,phase,progress,created_at,updated_at) VALUES ('tuning-old','node.network.tuning',NULL,'{"node_id":"exact old","preset":"bbr-fq-tfo","settings":{"net.core.default_qdisc":"fq","net.ipv4.tcp_congestion_control":"bbr","net.ipv4.tcp_fastopen":"3"},"outcome":"queued","exit_code":23,"before":null,"after":null,"persistence":{"path":"/etc/sysctl.d/99-xui-network-tuning.conf","status":"not_attempted","before_content":null,"after_content":null},"stages":[]}','queued','',0,'2026-10-13T00:00:00Z','2026-10-13T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := c.networkTuning.RecoverInterrupted(t.Context()); err != nil {
		t.Fatal(err)
	}
	row, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).Get(t.Context(), "tuning-old")
	if err != nil || row.Status != contracttask.StatusFailed || !strings.Contains(string(row.Payload), `"exit_code":23`) || !strings.Contains(string(row.Payload), `"outcome":"unknown"`) {
		t.Fatal(row, err)
	}
}

// This opt-in seed prepares fresh repositories and encrypted credentials only.
// Execution belongs to the normal embedded executable, not a fixture provider.
func TestNetworkTuningProductionSeed(t *testing.T) {
	root := os.Getenv("NETWORK_TUNING_PRODUCTION_ROOT")
	if root == "" {
		t.Skip("requires external input and fresh run directory")
	}
	if _, err := os.Stat(filepath.Join(root, "controller.db")); !os.IsNotExist(err) {
		t.Fatal("fresh DB required")
	}
	var input struct {
		NodeID    string `json:"node_id"`
		NodeAlias string `json:"node_alias"`
		ClientID  string `json:"client_id"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "input.json"))
	if err != nil || json.Unmarshal(raw, &input) != nil || input.NodeID == "" || input.NodeAlias == "" || input.ClientID == "" {
		t.Fatal("external input required")
	}
	var profile struct {
		Host     string `json:"host"`
		Username string `json:"username"`
		Password string `json:"password"`
		Port     int    `json:"ssh_port"`
	}
	raw, err = os.ReadFile("/work/xui/.local/user-resources/node-test-vm-20261012.json")
	if err != nil || json.Unmarshal(raw, &profile) != nil || profile.Host != "10.1.2.22" {
		t.Fatal("authorized private VM profile required")
	}
	if profile.Port == 0 {
		profile.Port = 22
	}
	cfg := ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: 5 * time.Second, SecretKeyFile: filepath.Join(root, "secret-key")}
	db, err := OpenControllerDB(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := RunControllerMigrations(t.Context(), db); err != nil {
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
	credential, err := c.Services.CredentialCreator.CreateCredential(t.Context(), domaincredentials.CreateCredentialInput{Name: input.NodeID + "-ssh", Type: domaincredentials.CredentialKindPassword, Username: profile.Username, Secret: []byte(profile.Password)})
	if err != nil {
		t.Fatal("encrypted credential seed failed")
	}
	node, err := c.nodeRepository.Create(t.Context(), domainnodes.Node{ID: input.NodeID, Alias: input.NodeAlias, Host: profile.Host, SSHPort: profile.Port, CredentialID: credential.ID})
	if err != nil {
		t.Fatal(err)
	}
	// Observe with the production Go dialer so the actual negotiated algorithm
	// matches later consumers. This stops before authentication or commands.
	key, err := c.connectionManager.ObserveHostKey(t.Context(), node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.nodeRepository.SaveHostKey(t.Context(), key); err != nil {
		t.Fatal(err)
	}
	keyJSON, err := json.MarshalIndent(map[string]string{"algorithm": key.Algorithm, "fingerprint": key.Fingerprint, "endpoint": key.Endpoint}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go-observed-host-key.json"), append(keyJSON, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	clients := storeclients.NewRepository(db, tx)
	if _, err := clients.Create(t.Context(), domainclients.GlobalClient{ID: input.ClientID, Name: input.ClientID, Email: "preserved@example.invalid", VLESSUUID: "deac20bc-fd11-4a0a-8b4a-0917c6fcf635", HY2Auth: input.ClientID + "-preserved", XrayUserStatIdentity: input.ClientID + "@stat.invalid"}); err != nil {
		t.Fatal(err)
	}
	if _, err := clients.UpsertBinding(t.Context(), domainclients.NodeClientBinding{NodeID: node.ID, ClientID: input.ClientID, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	policy := storetraffic.NewRepository(db)
	if _, err := policy.PutClientPolicy(t.Context(), domaintraffic.GlobalClientPolicy{ClientID: input.ClientID, QuotaBytes: 123456, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := policy.PutNodeQuota(t.Context(), domaintraffic.NodeQuotaPolicy{NodeID: node.ID, QuotaBytes: 765432, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
		t.Fatal(err)
	}
	drafts := storedrafts.NewRepository(db, tx)
	draft, err := drafts.GetOrCreate(t.Context(), node.ID)
	if err != nil {
		t.Fatal(err)
	}
	draft.Version++
	draft.Document = draftCompileDocument()
	draft.Document.Inbounds[0].UIOnlyFields = map[string]string{"preservation_marker": input.ClientID}
	draft, err = drafts.Save(t.Context(), draft)
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := json.Marshal(map[string]string{"fixture": "preserved compilation", "marker": input.ClientID})
	if err != nil {
		t.Fatal(err)
	}
	revisionID := node.ID + "/preserved-revision"
	if _, err := drafts.CreateRevision(t.Context(), domaindrafts.NodeRevision{RevisionID: revisionID, Frozen: domaindrafts.FrozenCompilation{Draft: draft, Compiled: compiler.CompiledNode{NodeID: node.ID, JSON: compiled}}}); err != nil {
		t.Fatal(err)
	}
	if err := drafts.SetAppliedRevision(t.Context(), node.ID, revisionID); err != nil {
		t.Fatal(err)
	}
	traffic := trafficcontract.TrafficContributionSnapshot{NodeID: node.ID, Source: "declared-preservation-fixture", Node: &trafficcontract.NodeTrafficObservation{InboundTotal: 1234, OutboundTotal: 5678, CycleUsage: 90, UpdatedAt: time.Now().UTC()}, Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: input.ClientID, UplinkTotal: 1234, DownlinkTotal: 5678, CycleUsage: 90, UpdatedAt: time.Now().UTC()}}}
	if _, err := storetraffic.NewContributionRepository(db).IngestClientContributions(t.Context(), traffic); err != nil {
		t.Fatal(err)
	}
	repo := storetasks.NewRepository(db, tx)
	old, err := tasks.NewTaskCreator(repo).CreateTask(t.Context(), "preserved.terminal", &node.ID, json.RawMessage(`{"preserved":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdateStatus(t.Context(), old.ID, contracttask.StatusSuccess, "preserved", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := tasks.NewFeedback(repo).AppendLog(t.Context(), old.ID, contracttask.StreamSystem, contracttask.SourceRunner, "Declared preserved terminal fixture."); err != nil {
		t.Fatal(err)
	}
}

// Run only with the normal Controller stopped. These historical payloads do
// not grant execution authorization; Start must classify them without SSH.
func TestNetworkTuningProductionOldTasks(t *testing.T) {
	root := os.Getenv("NETWORK_TUNING_PRODUCTION_ROOT")
	if root == "" {
		t.Skip("explicit existing run required")
	}
	raw, err := os.ReadFile(filepath.Join(root, "input.json"))
	var input struct {
		NodeID string `json:"node_id"`
	}
	if err != nil || json.Unmarshal(raw, &input) != nil {
		t.Fatal(err)
	}
	db, err := OpenControllerDB(t.Context(), ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	creator := tasks.NewTaskCreator(repo)
	var seeded []contracttask.Task
	for _, kind := range []string{systemops.NetworkTuningTaskKind, systemops.AptUpdateTaskKind, systemops.KernelInstallTaskKind, systemops.KernelDefaultTaskKind, systemops.NodeRebootTaskKind, systemops.SystemUpgradeTaskKind, systemops.CustomCommandTaskKind} {
		for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning} {
			payload := map[string]any{"node_id": input.NodeID, "outcome": "queued", "exit_code": 23}
			switch kind {
			case systemops.NetworkTuningTaskKind:
				payload["exit_code"] = nil
				payload["preset"] = systemops.NetworkTuningPreset
				payload["settings"] = map[string]string{"net.core.default_qdisc": "fq", "net.ipv4.tcp_congestion_control": "bbr", "net.ipv4.tcp_fastopen": "3"}
				payload["before"], payload["after"] = nil, nil
				payload["persistence"] = map[string]any{"path": systemops.NetworkTuningPersistencePath, "status": "not_attempted", "before_content": nil, "after_content": nil}
				payload["stages"] = []any{}
				if status == contracttask.StatusRunning {
					// Preserve actual acquired facts from this run's real partial
					// execution across an explicitly declared historical fixture.
					raw, err := os.ReadFile(filepath.Join(root, "partial-get.json"))
					var actual struct {
						Payload map[string]any `json:"payload"`
					}
					if err != nil || json.Unmarshal(raw, &actual) != nil {
						t.Fatal("actual partial observation required")
					}
					payload = actual.Payload
				}
			case systemops.AptUpdateTaskKind:
				// Original apt recovery constructs its unknown payload. It never
				// restores execution; use its original no-exit historical premise.
				payload["exit_code"] = nil
			case systemops.CustomCommandTaskKind:
				payload["command"] = "must not replay"
				payload["output_complete"] = false
			case systemops.SystemUpgradeTaskKind:
				payload["mode"] = "upgrade"
			}
			raw, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			row, err := creator.CreateTask(t.Context(), kind, &input.NodeID, raw)
			if err != nil {
				t.Fatal(err)
			}
			if status == contracttask.StatusRunning {
				row, err = repo.UpdateStatus(t.Context(), row.ID, status, "preserved", 0)
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err := tasks.NewFeedback(repo).AppendLog(t.Context(), row.ID, contracttask.StreamSystem, contracttask.SourceRunner, "Declared historical Task; no current process authorization."); err != nil {
				t.Fatal(err)
			}
			seeded = append(seeded, row)
		}
	}
	raw, err = json.MarshalIndent(seeded, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "old-tasks.json"), append(raw, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}
