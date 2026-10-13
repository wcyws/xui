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
	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/systemops"
	"github.com/wcyws/xui/internal/controller/tasks"
	domaintraffic "github.com/wcyws/xui/internal/controller/traffic"
)

func TestCustomCommandProductionComposition(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer closeControllerConnectionManager(c)
	if c.customCommand == nil || c.Services.CustomCommandRunner != c.customCommand {
		t.Fatal("production service not shared")
	}
	router := httpapi.BuildRouter(c.Services)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/nodes/missing/commands", strings.NewReader(`{"command":"true"}`)))
	if w.Code != 404 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code, w.Body.String())
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&count); err != nil || count != 0 {
		t.Fatal("missing node wrote task", err)
	}
	node := "recover-command"
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	old, err := tasks.NewTaskCreator(repo).CreateTask(t.Context(), systemops.CustomCommandTaskKind, &node, json.RawMessage(`{"node_id":"recover-command","command":"must not replay","outcome":"queued","exit_code":null,"output_complete":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.customCommand.RecoverInterrupted(t.Context()); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(t.Context(), old.ID)
	if err != nil || got.Status != contracttask.StatusFailed || !strings.Contains(string(got.Payload), `"command":"must not replay"`) {
		t.Fatal(got, err)
	}
}

// Opt-in fresh DB/key preparation. The normal executable/browser performs
// execution afterwards; credentials are read from the original private profile.
func TestCustomCommandProductionSeed(t *testing.T) {
	root := os.Getenv("CUSTOM_COMMAND_PRODUCTION_ROOT")
	if root == "" {
		t.Skip("explicit external manifest and fresh run required")
	}
	if _, err := os.Stat(filepath.Join(root, "controller.db")); !os.IsNotExist(err) {
		t.Fatal("fresh DB required")
	}
	var manifest struct {
		NodeAlias string `json:"node_alias"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "input.json"))
	if err != nil || json.Unmarshal(raw, &manifest) != nil || manifest.NodeAlias == "" {
		t.Fatal("external manifest required")
	}
	var profile struct {
		Host     string `json:"host"`
		Username string `json:"username"`
		Password string `json:"password"`
		Port     int    `json:"ssh_port"`
	}
	raw, err = os.ReadFile("/work/xui/.local/user-resources/node-test-vm-20261012.json")
	if err != nil || json.Unmarshal(raw, &profile) != nil {
		t.Fatal("original private profile unavailable")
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
	credential, err := c.Services.CredentialCreator.CreateCredential(t.Context(), domaincredentials.CreateCredentialInput{Name: "custom-command-proof", Type: domaincredentials.CredentialKindPassword, Username: profile.Username, Secret: []byte(profile.Password)})
	if err != nil {
		t.Fatal("credential preparation failed")
	}
	node, err := c.nodeRepository.Create(t.Context(), domainnodes.Node{ID: "custom-command-proof-node", Alias: manifest.NodeAlias, Host: profile.Host, SSHPort: profile.Port, CredentialID: credential.ID})
	if err != nil {
		t.Fatal(err)
	}
	// Independent state, unrelated to Task execution, must survive the run.
	if _, err := c.Services.DraftReader.GetOrCreateDraft(t.Context(), node.ID); err != nil {
		t.Fatal(err)
	}
	clientID := "custom-command-preserved-client"
	clients := storeclients.NewRepository(db, storecore.NewTransactor(db))
	if _, err := clients.Create(t.Context(), domainclients.GlobalClient{ID: clientID, Name: clientID, Email: "preserved@example.invalid", VLESSUUID: "deac20bc-fd11-4a0a-8b4a-0917c6fcf635", HY2Auth: "declared-preservation-fixture", XrayUserStatIdentity: "preserved@stat.invalid"}); err != nil {
		t.Fatal(err)
	}
	policy := storetraffic.NewRepository(db)
	if _, err := policy.PutClientPolicy(t.Context(), domaintraffic.GlobalClientPolicy{ClientID: clientID, QuotaBytes: 123456, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := policy.PutNodeQuota(t.Context(), domaintraffic.NodeQuotaPolicy{NodeID: node.ID, QuotaBytes: 765432, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
		t.Fatal(err)
	}
	traffic := trafficcontract.TrafficContributionSnapshot{NodeID: node.ID, Source: "declared-preservation-fixture", Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: clientID, UplinkTotal: 1234, DownlinkTotal: 5678, UpdatedAt: time.Now().UTC()}}}
	if _, err := storetraffic.NewContributionRepository(db).IngestClientContributions(t.Context(), traffic); err != nil {
		t.Fatal(err)
	}
}
