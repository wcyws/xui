//go:build linux

package app

import (
	"context"
	"encoding/json"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetemplates "github.com/wcyws/xui/internal/controller/store/templates"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/templates"
	domaintraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// Opt-in, fresh-root preparation only. The normal embedded executable and
// browser subsequently exercise the real Task/SSH chain; no SSH is used here.
func TestSystemUpgradeProductionSeed(t *testing.T) {
	root := os.Getenv("SYSTEM_UPGRADE_PRODUCTION_ROOT")
	if root == "" {
		t.Skip("explicit external input/fresh root required")
	}
	if _, err := os.Stat(filepath.Join(root, "controller.db")); !os.IsNotExist(err) {
		t.Fatal("fresh DB required")
	}
	var input struct {
		Case           string `json:"case"`
		NodeA          string `json:"node_a"`
		NodeB          string `json:"node_b"`
		NodeAAlias     string `json:"node_a_alias"`
		NodeBAlias     string `json:"node_b_alias"`
		ClientID       string `json:"client_identity"`
		Marker         string `json:"config_marker"`
		ControllerPort int    `json:"controller_port"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "input.json"))
	if err != nil || json.Unmarshal(raw, &input) != nil || input.NodeA == "" || input.NodeB == "" || input.NodeA == input.NodeB || input.ClientID == "" || input.Marker == "" {
		t.Fatal("external input required")
	}
	var guests rebootFixtureGuests
	raw, err = os.ReadFile(filepath.Join(root, "guests.json"))
	if err != nil || json.Unmarshal(raw, &guests) != nil {
		t.Fatal("caller-owned endpoints/resource required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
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
		side := []string{"a", "b"}[i]
		credentialInput, err := guests.credential(side)
		if err != nil {
			t.Fatal(err)
		}
		credentialInput.Name = input.Case + "-ssh-" + strconv.Itoa(i)
		credential, err := c.Services.CredentialCreator.CreateCredential(ctx, credentialInput)
		if err != nil {
			t.Fatal(err)
		}
		host := guests.Hosts[side]
		if host == "" {
			host = "127.0.0.1" // Original private-key, port-forwarded VM input.
		}
		if _, err := c.nodeRepository.Create(ctx, domainnodes.Node{ID: id, Alias: []string{input.NodeAAlias, input.NodeBAlias}[i], Host: host, SSHPort: guests.Ports[side], CredentialID: credential.ID}); err != nil {
			t.Fatal(err)
		}
	}
	tx := storecore.NewTransactor(db)
	clients := storeclients.NewRepository(db, tx)
	if _, err := clients.Create(ctx, domainclients.GlobalClient{ID: input.ClientID, Name: input.ClientID, Email: "preserved@example.invalid", VLESSUUID: "deac20bc-fd11-4a0a-8b4a-0917c6fcf635", HY2Auth: input.Marker + "-auth", XrayUserStatIdentity: input.ClientID + "@stat.invalid"}); err != nil {
		t.Fatal(err)
	}
	policy := storetraffic.NewRepository(db)
	if _, err := policy.PutClientPolicy(ctx, domaintraffic.GlobalClientPolicy{ClientID: input.ClientID, QuotaBytes: 123456, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	drafts := storedrafts.NewRepository(db, tx)
	for _, id := range []string{input.NodeA, input.NodeB} {
		if _, err := clients.UpsertBinding(ctx, domainclients.NodeClientBinding{NodeID: id, ClientID: input.ClientID, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}); err != nil {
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
		traffic := trafficcontract.TrafficContributionSnapshot{NodeID: id, Source: "declared-preservation-fixture", Node: &trafficcontract.NodeTrafficObservation{InboundTotal: 1234, OutboundTotal: 5678, CycleUsage: 90, UpdatedAt: time.Now().UTC()}, Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: input.ClientID, UplinkTotal: 1234, DownlinkTotal: 5678, CycleUsage: 90, UpdatedAt: time.Now().UTC()}}}
		if _, err := storetraffic.NewContributionRepository(db).IngestClientContributions(ctx, traffic); err != nil {
			t.Fatal(err)
		}
		section := func(value any) map[string]any { return map[string]any{"value": value, "duration_ns": 0, "error": nil} }
		observation, err := json.Marshal(map[string]any{"type": "response", "request_id": "declared-preserved", "ok": true, "data": map[string]any{"schema_version": telemetry.SnapshotSchemaVersion, "system": section(map[string]any{"unavailable": map[string]string{"fixture": "declared preserved observation"}}), "xray": section(map[string]any{"unavailable": map[string]string{"fixture": "declared preserved observation"}}), "running_config": section(nil), "traffic": section(traffic), "certificates": section([]any{})}})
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
	if _, err := storetemplates.NewRepository(db, tx).Create(ctx, templates.Template{ID: input.Case + "/preserved-template", Name: input.Marker, Payload: json.RawMessage(`{"schema_version":1,"fixture":"preserved"}`)}); err != nil {
		t.Fatal(err)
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
	if _, err := tasks.NewFeedback(repo).AppendLog(ctx, old.ID, contracttask.StreamSystem, contracttask.SourceRunner, "Declared preserved fixture terminal."); err != nil {
		t.Fatal(err)
	}

	kernelWriteJSON(t, filepath.Join(root, "controller.json"), map[string]any{"database": map[string]any{"path": cfg.DatabasePath, "busy_timeout": "5s"}, "http": map[string]any{"enabled": true, "bind_address": "127.0.0.1", "port": input.ControllerPort}, "https": map[string]any{"enabled": false}, "secret_codec": map[string]any{"key_file": cfg.SecretKeyFile}})
}
