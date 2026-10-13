package systemops

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/controller/tasks"
	_ "modernc.org/sqlite"
)

type cleanupReadFixture struct {
	active, names, requiredBy, dependencyActive string
	mutations                                   int
}

func (r *cleanupReadFixture) Run(_ context.Context, _ string, command string, _ []byte) (sshtransport.CommandResult, error) {
	var output string
	switch {
	case command == "cat /etc/os-release":
		output = "ID=debian\nVERSION_ID=12\n"
	case strings.Contains(command, "for tool in"):
		output = "systemd 252\napt 2.6.1\n"
	case command == cleanupPackagesCommand:
		output = "fixture-main\tall\t3.1.0\tinstalled\tno\tno\toptional\n"
	case strings.Contains(command, "systemctl show"):
		id, active, names, required := "fixture.service", r.active, r.names, r.requiredBy
		if strings.Contains(command, "dependent.service") {
			id, active, names, required = "dependent.service", r.dependencyActive, "dependent.service", ""
		}
		if names == "" {
			names = id
		}
		output = "Id=" + id + "\nNames=" + names + "\nLoadState=loaded\nActiveState=" + active + "\nSubState=running\nMainPID=123\nResult=success\nUnitFileState=enabled\nFragmentPath=/lib/systemd/system/" + id + "\nKillMode=control-group\nRefuseManualStop=no\nRequiredBy=" + required + "\nRequisiteOf=\nBoundBy=\nConsistsOf=\nPropagatesStopTo=\nWants=\nRequires=\nRequisite=\nBindsTo=\nUpholds=\nStopWhenUnneeded=no\n"
	case strings.Contains(command, "unit") || strings.Contains(command, "if [ -e"):
		output = "present\n"
	case strings.Contains(command, "dpkg-query -S"):
		return sshtransport.CommandResult{ExitCode: 1, Stderr: []byte("dpkg-query: no path found matching pattern\n")}, nil
	default:
		return sshtransport.CommandResult{}, errors.New("unexpected read command")
	}
	return sshtransport.CommandResult{Stdout: []byte(output)}, nil
}

func (r *cleanupReadFixture) RunStream(context.Context, string, string, sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	r.mutations++
	return sshtransport.CommandResult{}, errors.New("mutation must not run in an expired selection check")
}

func TestProviderCleanupReprepareAndPrivateAdmission(t *testing.T) {
	runner := &cleanupReadFixture{active: "active"}
	store := &defaultTaskStore{tasks: make(map[string]contracttask.Task)}
	registry := tasks.NewHandlerRegistry()
	dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(store, registry))
	service := NewProviderCleanupService(upgradeNodeReader{}, runner, runner, tasks.NewTaskCreator(store), store, dispatcher)
	enter, done := make(chan struct{}), make(chan error, 1)
	if err := registry.RegisterHandler(ProviderCleanupTaskKind, func(ctx context.Context, task contracttask.Task) error {
		<-enter
		err := service.HandleTask(ctx, task)
		done <- err
		return err
	}); err != nil {
		t.Fatal(err)
	}
	dispatcher.Start(t.Context())
	defer dispatcher.Shutdown()
	selection := CleanupSelection{Services: []string{"fixture.service"}, Packages: []CleanupPackageID{}}
	plan, err := service.PrepareProviderCleanup(t.Context(), "exact / node", selection)
	if err != nil || plan.Status != "ready" || plan.Snapshot == nil {
		t.Fatal(plan, err)
	}
	second, err := service.PrepareProviderCleanup(t.Context(), "exact / node", selection)
	if err != nil || *second.Snapshot != *plan.Snapshot {
		t.Fatal("collection time changed snapshot", second, err)
	}
	request := CleanupRequest{CleanupSelection: selection, Snapshot: *plan.Snapshot}
	queued, err := service.RemoveProviderBloat(t.Context(), "exact / node", request)
	if err != nil {
		t.Fatal(err)
	}
	request.Services[0] = "changed-by-caller.service"
	runner.active = "inactive"
	close(enter)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expired state executed")
		}
	case <-time.After(time.Second):
		t.Fatal("expired cleanup did not finish")
	}
	row, _ := store.Get(t.Context(), queued.ID)
	var payload CleanupPayload
	if err := json.Unmarshal(row.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Outcome != "failed" || payload.ErrorCode != "cleanup.selection_expired" || payload.ExitCode != nil || payload.Selection.Services[0] != "fixture.service" || runner.mutations != 0 {
		t.Fatal(payload, runner.mutations)
	}
	if err := service.HandleTask(t.Context(), queued); err == nil || runner.mutations != 0 {
		t.Fatal("private authorization replayed")
	}
	runner.active, runner.names = "active", "fixture.service ssh.service"
	plan, err = service.PrepareProviderCleanup(t.Context(), "exact / node", CleanupSelection{Services: []string{"fixture.service"}, Packages: []CleanupPackageID{}})
	if err != nil || plan.Status != "blocked" || plan.Snapshot != nil {
		t.Fatal("management alias accepted", plan, err)
	}
	runner.names, runner.requiredBy, runner.dependencyActive = "", "dependent.service", "active"
	plan, err = service.PrepareProviderCleanup(t.Context(), "exact / node", CleanupSelection{Services: []string{"fixture.service"}, Packages: []CleanupPackageID{}})
	if err != nil || plan.Status != "blocked" || len(plan.Before.Services[0].StopTargets) != 1 || plan.Before.Services[0].StopTargets[0] != "dependent.service" {
		t.Fatal("unselected active stop impact accepted", plan, err)
	}
}

// This opt-in check executes the production private V3 gate over the seeded
// real SSH providers. Its approval deliberately excludes the fixture's real
// reverse dependency; APT must refuse before dpkg changes either package.
func TestProviderCleanupActualV3RangeGate(t *testing.T) {
	root := os.Getenv("PROVIDER_CLEANUP_PRODUCTION_ROOT")
	if root == "" {
		t.Skip("requires independently observed, explicitly owned VM fixtures")
	}
	var input struct {
		NodeID           string `json:"node_id"`
		SuccessPackage   string `json:"success_package"`
		DependentPackage string `json:"dependent_package"`
		Version          string `json:"success_version"`
		Architecture     string `json:"architecture"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "input.json"))
	if err != nil || json.Unmarshal(raw, &input) != nil {
		t.Fatal("external input required")
	}
	selection := CleanupSelection{Services: []string{}, Packages: []CleanupPackageID{{input.SuccessPackage, input.Architecture}}}
	if !selection.Valid() || !cleanupVersion.MatchString(input.Version) {
		t.Fatal("exact fixture identity required")
	}
	key, err := os.ReadFile(filepath.Join(root, "secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.Strict().DecodeString(strings.TrimSuffix(string(key), "\n"))
	if err != nil {
		t.Fatal("invalid private run key")
	}
	codec := credentials.NewSecretCodec(decoded)
	if codec.IsErr() {
		t.Fatal("invalid private run key")
	}
	dbPath := filepath.Join(root, "controller.db")
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatal("existing owned run DB required")
	}
	db, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tx := storecore.NewTransactor(db)
	nodeRepo := storenodes.NewRepository(db, tx)
	manager := sshtransport.NewConnectionManager(nodeRepo, credentials.NewAuthResolver(storecredentials.NewRepository(db, tx), codec.Value()), nodes.NewHostKeyProvider(nodeRepo), 5*time.Second)
	defer manager.Close()
	command := cleanupRemoveCommand([]CleanupAction{{"remove", input.SuccessPackage, input.Architecture, input.Version}}, selection)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	result, cause := manager.RunStream(ctx, input.NodeID, command, func(sshtransport.Stream, []byte) error { return nil })
	for name, data := range map[string][]byte{"v3-range-gate.stdout": result.Stdout, "v3-range-gate.stderr": result.Stderr, "v3-range-gate.command": []byte(command)} {
		if err := os.WriteFile(filepath.Join(root, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	exit := actualGRUBExit(result, cause)
	proof, err := json.MarshalIndent(map[string]any{"exit_code": exit, "approval": selection, "actual_extra_package": input.DependentPackage, "producer": "production cleanupRemoveCommand and authenticated SSH RunStream"}, "", "  ")
	if err != nil || os.WriteFile(filepath.Join(root, "v3-range-gate.json"), append(proof, '\n'), 0600) != nil {
		t.Fatal("could not preserve V3 gate evidence")
	}
	if cause == nil || exit == nil || *exit != 100 || !strings.Contains(string(result.Stdout), input.DependentPackage) || !strings.Contains(string(result.Stderr), "returned an error code (74)") || strings.Contains(string(result.Stdout), "Removing ") {
		t.Fatal("actual APT did not reject the changed plan before dpkg; see private run originals")
	}
}
