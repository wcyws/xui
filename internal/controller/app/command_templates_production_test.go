package app

import (
	"bytes"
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
	"github.com/wcyws/xui/internal/controller/credentials"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	domainsystemops "github.com/wcyws/xui/internal/controller/systemops"
	"github.com/wcyws/xui/internal/controller/tasks"
	domaintraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"golang.org/x/crypto/ssh"
)

func TestCommandTemplateProductionComposition(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer c.ReleaseUnstartedResources()
	if c.commandTemplates == nil || c.Services.CommandTemplates != c.commandTemplates {
		t.Fatal("production service was not shared")
	}
	router := httpapi.BuildRouter(c.Services)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/system/command-templates", nil))
	var catalog struct {
		Data domainsystemops.CommandTemplateCatalog `json:"data"`
	}
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" ||
		json.Unmarshal(w.Body.Bytes(), &catalog) != nil || len(catalog.Data.Templates) != 2 ||
		catalog.Data.Templates[0].ID != "journal-unit" || catalog.Data.Templates[0].Version != "1" ||
		catalog.Data.Templates[1].ID != "https-basic-status" || catalog.Data.Templates[1].Version != "2" {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, action := range []string{"preview", "run"} {
		w = httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/nodes/missing/command-templates/journal-unit/"+action, strings.NewReader(`{"template_version":"1","params":{"unit":"fixture.service","lines":"2"}}`)))
		if w.Code != 404 {
			t.Fatal(action, w.Code, w.Body.String())
		}
	}
	credential, err := c.Services.CredentialCreator.CreateCredential(t.Context(), credentials.CreateCredentialInput{Name: "template-account", Type: credentials.CredentialKindPassword, Username: "ssh-Juniper-account", Secret: []byte("credential-fixture")})
	if err != nil {
		t.Fatal(err)
	}
	node, err := c.nodeRepository.Create(t.Context(), nodes.Node{ID: "template-node", Alias: "Juniper", Host: "example.invalid", SSHPort: 22, CredentialID: credential.ID})
	if err != nil {
		t.Fatal(err)
	}
	// The real Get can read opaque bytes; a successful preview must not decode them.
	if _, err := db.Exec("UPDATE ssh_credentials SET encrypted_secret=? WHERE id=?", []byte("not-codec-ciphertext"), credential.ID); err != nil {
		t.Fatal(err)
	}
	httpsPath := "/api/v1/nodes/" + node.ID + "/command-templates/https-basic-status/"
	httpsBody := `{"template_version":"2","params":{"url":"https://example.invalid/?item=[3-5]","username":"Basic-Juniper","password":"only-private"}}`
	oldBody := strings.Replace(httpsBody, `"template_version":"2"`, `"template_version":"1"`, 1)
	for _, action := range []string{"preview", "run"} {
		w = httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", httpsPath+action, strings.NewReader(oldBody)))
		if w.Code != http.StatusBadRequest || strings.Contains(w.Body.String(), "only-private") {
			t.Fatalf("HTTPS v1 %s: status %d", action, w.Code)
		}
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", httpsPath+"preview", strings.NewReader(httpsBody)))
	var response struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || len(response.Data) != 9 || string(response.Data["template_version"]) != `"2"` || string(response.Data["ssh_username"]) != `"ssh-Juniper-account"` || strings.Contains(w.Body.String(), "only-private") || strings.Contains(w.Body.String(), "not-codec-ciphertext") {
		t.Fatal(w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/credentials/"+credential.ID, nil))
	response.Data = nil
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || len(response.Data) != 4 || strings.Contains(w.Body.String(), "ssh-Juniper-account") {
		t.Fatal("original credential projection changed", w.Code, w.Body.String())
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&count); err != nil || count != 0 {
		t.Fatal("preview/rejected run created Task", count, err)
	}

	oldCommand := `curl -q --config - --basic --request GET --proto '=https' --silent --output /dev/null --write-out '%{http_code}\n' --connect-timeout 10 --max-time 30 2>/dev/null
rc=$?
if [ "$rc" -ne 0 ]; then printf 'HTTPS request exited %s\n' "$rc" >&2; fi
exit "$rc"`
	exitCode := 0
	v1Payload, err := json.Marshal(domainsystemops.CommandTemplateResult{
		CommandTemplatePublic: domainsystemops.CommandTemplatePublic{
			NodeID: node.ID, TemplateID: "https-basic-status", TemplateVersion: "1",
			Params:         map[string]string{"url": "https://example.invalid/old", "username": "history"},
			DisplayCommand: oldCommand,
			DisplayStdin:   "url = \"https://example.invalid/old\"\nuser = \"history:<secret>\"\n",
		},
		Outcome: "completed", ExitCode: &exitCode, OutputComplete: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	taskRepo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	oldTask, err := tasks.NewTaskCreator(taskRepo).CreateTask(t.Context(), "node.command.template", &node.ID, v1Payload)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.UpdateStatus(t.Context(), oldTask.ID, contracttask.StatusSuccess, "terminal", 100); err != nil {
		t.Fatal(err)
	}
	if err := c.commandTemplates.RecoverInterrupted(t.Context()); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/tasks/"+oldTask.ID, nil))
	response.Data = nil
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &response) != nil ||
		string(response.Data["id"]) != `"`+oldTask.ID+`"` || string(response.Data["status"]) != `"succeeded"` ||
		!bytes.Equal(response.Data["payload"], v1Payload) {
		t.Fatal("historical HTTPS v1 Task did not round-trip unchanged", w.Code)
	}
}

// Explicit normal preparation: the only VM authentication input arrives on
// private stdin and is encrypted by the original production credential service.
func TestCommandTemplateProductionSeed(t *testing.T) {
	root := os.Getenv("COMMAND_TEMPLATES_PRODUCTION_ROOT")
	if root == "" {
		t.Skip("explicit external normal input required")
	}
	if _, err := os.Stat(filepath.Join(root, "controller.db")); !os.IsNotExist(err) {
		t.Fatal("fresh Controller DB required")
	}
	var input struct {
		NodeID          string `json:"node_id"`
		NodeAlias       string `json:"node_alias"`
		PreservedNodeID string `json:"preserved_node_id"`
		ClientID        string `json:"client_id"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "input.json"))
	if err != nil || json.Unmarshal(raw, &input) != nil || input.NodeID == "" || input.PreservedNodeID == "" || input.ClientID == "" {
		t.Fatal("external input invalid")
	}
	var profile struct {
		Mode       string `json:"mode"`
		Host       string `json:"host"`
		Username   string `json:"username"`
		Password   string `json:"password"`
		PrivateKey string `json:"private_key"`
		HostKey    string `json:"host_key"`
		Port       int    `json:"ssh_port"`
	}
	if json.NewDecoder(os.Stdin).Decode(&profile) != nil {
		t.Fatal("restricted resource input unavailable")
	}
	kind, secret := credentials.CredentialKindPassword, []byte(profile.Password)
	var pin ssh.PublicKey
	switch profile.Mode {
	case "":
		if profile.Host != "10.1.2.6" || profile.Username == "" || profile.Password == "" || profile.Port == 0 {
			t.Fatal("restricted resource input unavailable")
		}
	case "guest":
		if profile.Host != "127.0.0.1" || profile.Username != "root" || profile.Port < 1024 || profile.Port > 65535 || profile.Password != "" {
			t.Fatal("isolated guest connection input invalid")
		}
		kind, secret = credentials.CredentialKindPrivateKey, []byte(profile.PrivateKey)
		if _, err := ssh.ParsePrivateKey(secret); err != nil {
			t.Fatal("isolated guest private key unavailable")
		}
		var err error
		pin, _, _, _, err = ssh.ParseAuthorizedKey([]byte(profile.HostKey))
		if err != nil || pin.Type() != ssh.KeyAlgoED25519 {
			t.Fatal("isolated guest host key pin invalid")
		}
	default:
		t.Fatal("restricted resource input unavailable")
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
	defer c.ReleaseUnstartedResources()
	credential, err := c.Services.CredentialCreator.CreateCredential(t.Context(), credentials.CreateCredentialInput{Name: input.NodeID + "-SSH", Type: kind, Username: profile.Username, Secret: secret})
	if err != nil {
		t.Fatal("resource credential preparation failed")
	}
	node, err := c.nodeRepository.Create(t.Context(), nodes.Node{ID: input.NodeID, Alias: input.NodeAlias, Host: profile.Host, SSHPort: profile.Port, CredentialID: credential.ID})
	if err != nil {
		t.Fatal(err)
	}
	key, err := c.connectionManager.ObserveHostKey(t.Context(), node.ID)
	if err != nil {
		t.Fatal("production trust observation failed")
	}
	if pin != nil && (key.Algorithm != pin.Type() || !bytes.Equal(key.MarshaledPublicKey, pin.Marshal())) {
		t.Fatal("isolated guest host key differs from the supplied pin")
	}
	if _, err := c.nodeRepository.SaveHostKey(t.Context(), key); err != nil {
		t.Fatal(err)
	}
	independent, err := c.Services.CredentialCreator.CreateCredential(t.Context(), credentials.CreateCredentialInput{Name: input.PreservedNodeID + "-offline", Type: credentials.CredentialKindPassword, Username: "preserved-login", Secret: []byte("declared-independent-credential")})
	if err != nil {
		t.Fatal(err)
	}
	preserved, err := c.nodeRepository.Create(t.Context(), nodes.Node{ID: input.PreservedNodeID, Alias: "Independent preserved Node", Host: "127.0.0.2", SSHPort: 1, CredentialID: independent.ID})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	tx := storecore.NewTransactor(db)
	clients := storeclients.NewRepository(db, tx)
	if _, err := clients.Create(ctx, domainclients.GlobalClient{ID: input.ClientID, Name: input.ClientID, Email: "preserved@example.invalid", VLESSUUID: "57b1fc63-463e-4e9a-9f73-b1cb27697183", HY2Auth: "declared-independent-HY2", XrayUserStatIdentity: input.ClientID + "@stat.invalid"}); err != nil {
		t.Fatal(err)
	}
	if _, err := clients.UpsertBinding(ctx, domainclients.NodeClientBinding{NodeID: preserved.ID, ClientID: input.ClientID, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	policy := storetraffic.NewRepository(db)
	if _, err := policy.PutClientPolicy(ctx, domaintraffic.GlobalClientPolicy{ClientID: input.ClientID, QuotaBytes: 123456, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := policy.PutNodeQuota(ctx, domaintraffic.NodeQuotaPolicy{NodeID: preserved.ID, QuotaBytes: 765432, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
		t.Fatal(err)
	}
	drafts := storedrafts.NewRepository(db, tx)
	draft, err := drafts.GetOrCreate(ctx, preserved.ID)
	if err != nil {
		t.Fatal(err)
	}
	draft.Version++
	draft.Document = draftCompileDocument()
	draft.Document.Inbounds[0].UIOnlyFields = map[string]string{"preservation_marker": input.ClientID}
	draft, err = drafts.Save(ctx, draft)
	if err != nil {
		t.Fatal(err)
	}
	revisionID := preserved.ID + "/declared-preserved"
	if _, err := drafts.CreateRevision(ctx, domaindrafts.NodeRevision{RevisionID: revisionID, Frozen: domaindrafts.FrozenCompilation{Draft: draft, Compiled: compiler.CompiledNode{NodeID: preserved.ID, JSON: []byte(`{"fixture":"declared preserved compilation"}`)}}}); err != nil {
		t.Fatal(err)
	}
	if err := drafts.SetAppliedRevision(ctx, preserved.ID, revisionID); err != nil {
		t.Fatal(err)
	}
	snapshot := trafficcontract.TrafficContributionSnapshot{NodeID: preserved.ID, Source: "declared-independent-contribution", Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: input.ClientID, UplinkTotal: 1234, DownlinkTotal: 5678, UpdatedAt: time.Now().UTC()}}}
	if _, err := storetraffic.NewContributionRepository(db).IngestClientContributions(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	repo := storetasks.NewRepository(db, tx)
	old, err := tasks.NewTaskCreator(repo).CreateTask(ctx, "preserved.terminal", &preserved.ID, json.RawMessage(`{"preserved":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdateStatus(ctx, old.ID, contracttask.StatusSuccess, "preserved", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := tasks.NewFeedback(repo).AppendLog(ctx, old.ID, contracttask.StreamSystem, contracttask.SourceRunner, "Declared independent preserved terminal."); err != nil {
		t.Fatal(err)
	}
}
