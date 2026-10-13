package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	domainsystemops "github.com/wcyws/xui/internal/controller/systemops"
	domaintasks "github.com/wcyws/xui/internal/controller/tasks"
	_ "modernc.org/sqlite"
)

var (
	errBuildControllerServerCalled    = errors.New("HTTPServer.Start was called")
	errBuildControllerSchedulerCalled = errors.New("NodePollingScheduler.ScheduleNodePolling was called")
)

func TestBuildController(t *testing.T) {
	deps, db, spa, server, scheduler := buildControllerTestDependencies(t)

	var typedNilSPA *buildControllerSPA
	var typedNilServer *buildControllerServer
	var typedNilScheduler *buildControllerScheduler
	var typedNilDashboardSummaryReader *buildControllerSummaryReader

	tests := []struct {
		name           string
		mutate         func(Dependencies) Dependencies
		wantDependency string
	}{
		{
			name: "valid composition",
			mutate: func(deps Dependencies) Dependencies {
				return deps
			},
		},
		{
			name: "nil database",
			mutate: func(deps Dependencies) Dependencies {
				deps.DB = nil
				return deps
			},
			wantDependency: "db",
		},
		{
			name: "zero secret codec",
			mutate: func(deps Dependencies) Dependencies {
				deps.SecretCodec = domaincredentials.SecretCodec{}
				return deps
			},
			wantDependency: "secret_codec",
		},
		{
			name: "nil SPA",
			mutate: func(deps Dependencies) Dependencies {
				deps.SPA = nil
				return deps
			},
			wantDependency: "spa",
		},
		{
			name: "typed nil SPA",
			mutate: func(deps Dependencies) Dependencies {
				deps.SPA = typedNilSPA
				return deps
			},
			wantDependency: "spa",
		},
		{
			name: "nil HTTP server",
			mutate: func(deps Dependencies) Dependencies {
				deps.HTTPServer = nil
				return deps
			},
			wantDependency: "http_server",
		},
		{
			name: "typed nil HTTP server",
			mutate: func(deps Dependencies) Dependencies {
				deps.HTTPServer = typedNilServer
				return deps
			},
			wantDependency: "http_server",
		},
		{
			name: "nil polling scheduler is optional",
			mutate: func(deps Dependencies) Dependencies {
				deps.NodePollingScheduler = nil
				return deps
			},
		},
		{
			name: "typed nil polling scheduler is optional",
			mutate: func(deps Dependencies) Dependencies {
				deps.NodePollingScheduler = typedNilScheduler
				return deps
			},
		},
		{
			name: "nil dashboard summary reader is optional",
			mutate: func(deps Dependencies) Dependencies {
				deps.DashboardSummaryReader = nil
				return deps
			},
		},
		{
			name: "typed nil dashboard summary reader is optional",
			mutate: func(deps Dependencies) Dependencies {
				deps.DashboardSummaryReader = typedNilDashboardSummaryReader
				return deps
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mutatedDeps := test.mutate(deps)
			controller, err := BuildController(mutatedDeps)
			if test.wantDependency == "" {
				if err != nil {
					t.Fatalf("BuildController() error = %v", err)
				}
				if controller == nil {
					t.Fatal("BuildController() controller is nil")
				}
				assertBuildControllerServices(t, controller, mutatedDeps, db, spa, server, scheduler)
				return
			}

			if controller != nil {
				t.Fatal("BuildController() controller is non-nil for invalid dependencies")
			}
			assertBuildControllerError(t, err, test.wantDependency)
		})
	}

	if server.calls != 0 {
		t.Fatalf("HTTPServer.Start calls = %d, want 0", server.calls)
	}
	if scheduler.calls != 0 {
		t.Fatalf("NodePollingScheduler.ScheduleNodePolling calls = %d, want 0", scheduler.calls)
	}
	if spa.calls != 0 {
		t.Fatalf("SPA calls = %d, want 0", spa.calls)
	}
}

func TestBuildControllerComposesClientReaderThroughProductionRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}

	ctx := context.Background()
	persisted, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).Create(ctx, domainclients.GlobalClient{
		ID:                   "app-composed-client",
		Name:                 "app composed",
		Email:                "app-composed@example.com",
		VLESSUUID:            "app-composed-vless",
		HY2Auth:              "app-composed-hy2",
		XrayUserStatIdentity: "app-composed-stat",
	})
	if err != nil {
		t.Fatalf("ClientRepo.Create() error = %v", err)
	}

	router := httpapi.BuildRouter(controller.Services)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/clients/"+persisted.ID, nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("client route status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		OK   bool               `json:"ok"`
		Data clientHTTPResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode client response: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK {
		t.Fatalf("client response envelope = %#v, want success", envelope)
	}
	if envelope.Data.ID != persisted.ID ||
		envelope.Data.Name != persisted.Name ||
		envelope.Data.Email != persisted.Email ||
		envelope.Data.VLESSUUID != persisted.VLESSUUID ||
		envelope.Data.HY2Auth != persisted.HY2Auth ||
		envelope.Data.XrayUserStatIdentity != persisted.XrayUserStatIdentity ||
		!envelope.Data.CreatedAt.Equal(persisted.CreatedAt) ||
		!envelope.Data.UpdatedAt.Equal(persisted.UpdatedAt) {
		t.Fatalf("client response data = %#v, want persisted %#v", envelope.Data, persisted)
	}
}

func TestBuildControllerComposesTaskReaderThroughProductionRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}
	if _, ok := controller.Services.TaskReader.(*domaintasks.TaskReader); !ok {
		t.Fatalf("TaskReader = %T, want real C06-F10 reader", controller.Services.TaskReader)
	}

	ctx := context.Background()
	nodeID := "app-task-node"
	payload := json.RawMessage(`{"opaque":["app",{"secret":"must-survive"}]}`)
	taskRepository := storetasks.NewRepository(db, storecore.NewTransactor(db))
	created, err := taskRepository.Create(ctx, contracttask.Task{
		ID:      "app-composed-task",
		Kind:    "probe",
		NodeID:  &nodeID,
		Payload: payload,
		Status:  contracttask.StatusQueued,
	})
	if err != nil {
		t.Fatalf("TaskRepository.Create() error = %v", err)
	}
	persisted, err := taskRepository.UpdateStatus(ctx, created.ID, contracttask.StatusSuccess, "terminal", 100)
	if err != nil {
		t.Fatalf("TaskRepository.UpdateStatus() error = %v", err)
	}
	if persisted.Status != contracttask.StatusSuccess {
		t.Fatalf("persisted task status = %q, want success", persisted.Status)
	}

	router := httpapi.BuildRouter(controller.Services)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(
		http.MethodGet,
		"/api/v1/tasks/"+created.ID+"?task_id=query-task-id",
		nil,
	))

	if recorder.Code != http.StatusOK {
		t.Fatalf("task route status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			ID        string          `json:"id"`
			Kind      string          `json:"kind"`
			NodeID    *string         `json:"node_id"`
			Payload   json.RawMessage `json:"payload"`
			Status    string          `json:"status"`
			Phase     string          `json:"phase"`
			Progress  int             `json:"progress"`
			CreatedAt time.Time       `json:"created_at"`
			UpdatedAt time.Time       `json:"updated_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode task response: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.Data.ID != persisted.ID || envelope.Data.Kind != persisted.Kind || envelope.Data.NodeID == nil || *envelope.Data.NodeID != nodeID || string(envelope.Data.Payload) != string(payload) || envelope.Data.Status != "succeeded" || envelope.Data.Phase != persisted.Phase || envelope.Data.Progress != persisted.Progress || !envelope.Data.CreatedAt.Equal(persisted.CreatedAt) || !envelope.Data.UpdatedAt.Equal(persisted.UpdatedAt) {
		t.Fatalf("task response data = %#v, want complete persisted DTO with wire status succeeded", envelope.Data)
	}
}

func TestBuildControllerComposesTaskListThroughProductionRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}
	if _, ok := controller.Services.TaskListReader.(*controllerdashboard.RecentTaskReader); !ok {
		t.Fatalf("TaskListReader = %T, want real C28-F04 reader", controller.Services.TaskListReader)
	}

	ctx := context.Background()
	nodeID := "app-task-list-node"
	fixtures := []struct {
		input     contracttask.Task
		status    contracttask.Status
		phase     string
		progress  int
		createdAt time.Time
		updatedAt time.Time
	}{
		{
			input: contracttask.Task{
				ID:      "app-task-list-newest",
				Kind:    "probe",
				NodeID:  &nodeID,
				Payload: json.RawMessage(`{"opaque":["newest",{"secret":"must-survive"}]}`),
				Status:  contracttask.StatusQueued,
			},
			status:    contracttask.StatusSuccess,
			phase:     "terminal",
			progress:  100,
			createdAt: time.Date(2026, time.September, 8, 8, 0, 0, 0, time.UTC),
			updatedAt: time.Date(2026, time.September, 8, 10, 0, 0, 0, time.UTC),
		},
		{
			input: contracttask.Task{
				ID:      "app-task-list-older",
				Kind:    "resume",
				Payload: json.RawMessage(`{"opaque":"older"}`),
				Status:  contracttask.StatusQueued,
			},
			status:    contracttask.StatusFailed,
			phase:     "failed",
			progress:  13,
			createdAt: time.Date(2026, time.September, 7, 8, 0, 0, 0, time.UTC),
			updatedAt: time.Date(2026, time.September, 7, 10, 0, 0, 0, time.UTC),
		},
		{
			input: contracttask.Task{
				ID:      "app-task-list-oldest",
				Kind:    "probe",
				Payload: json.RawMessage(`{"opaque":"oldest"}`),
				Status:  contracttask.StatusQueued,
			},
			status:    contracttask.StatusRunning,
			phase:     "working",
			progress:  42,
			createdAt: time.Date(2026, time.September, 6, 8, 0, 0, 0, time.UTC),
			updatedAt: time.Date(2026, time.September, 6, 10, 0, 0, 0, time.UTC),
		},
	}
	taskRepository := storetasks.NewRepository(db, storecore.NewTransactor(db))
	for _, fixture := range fixtures {
		if _, err := taskRepository.Create(ctx, fixture.input); err != nil {
			t.Fatalf("TaskRepository.Create(%q) error = %v", fixture.input.ID, err)
		}
		if _, err := taskRepository.UpdateStatus(ctx, fixture.input.ID, fixture.status, fixture.phase, fixture.progress); err != nil {
			t.Fatalf("TaskRepository.UpdateStatus(%q) error = %v", fixture.input.ID, err)
		}
		if _, err := db.ExecContext(ctx,
			"UPDATE tasks SET created_at = ?, updated_at = ? WHERE id = ?",
			fixture.createdAt.Format(time.RFC3339Nano),
			fixture.updatedAt.Format(time.RFC3339Nano),
			fixture.input.ID,
		); err != nil {
			t.Fatalf("set deterministic task timestamps for %q: %v", fixture.input.ID, err)
		}
	}

	router := httpapi.BuildRouter(controller.Services)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/tasks?limit=2", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("task list route status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data []struct {
			ID        string          `json:"id"`
			Kind      string          `json:"kind"`
			NodeID    *string         `json:"node_id"`
			Payload   json.RawMessage `json:"payload"`
			Status    string          `json:"status"`
			Phase     string          `json:"phase"`
			Progress  int             `json:"progress"`
			CreatedAt time.Time       `json:"created_at"`
			UpdatedAt time.Time       `json:"updated_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode task list response: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || len(envelope.Data) != 2 {
		t.Fatalf("task list envelope = %#v, want success with first two provider-ordered tasks", envelope)
	}
	for index, fixture := range fixtures[:2] {
		got := envelope.Data[index]
		wantStatus := string(fixture.status)
		if fixture.status == contracttask.StatusSuccess {
			wantStatus = "succeeded"
		}
		if got.ID != fixture.input.ID || got.Kind != fixture.input.Kind || got.Status != wantStatus || got.Phase != fixture.phase || got.Progress != fixture.progress || !got.CreatedAt.Equal(fixture.createdAt) || !got.UpdatedAt.Equal(fixture.updatedAt) || string(got.Payload) != string(fixture.input.Payload) {
			t.Fatalf("task list item %d = %#v, want complete production task %#v", index, got, fixture)
		}
		if fixture.input.NodeID == nil {
			if got.NodeID != nil {
				t.Fatalf("task list item %d node ID = %q, want nil", index, *got.NodeID)
			}
		} else if got.NodeID == nil || *got.NodeID != *fixture.input.NodeID {
			t.Fatalf("task list item %d node ID = %v, want %q", index, got.NodeID, *fixture.input.NodeID)
		}
	}
}

func TestBuildControllerComposesClientCreatorThroughProductionRouter(t *testing.T) {
	deps, _, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}

	router := httpapi.BuildRouter(controller.Services)
	createResponse := httptest.NewRecorder()
	router.ServeHTTP(createResponse, httptest.NewRequest(
		http.MethodPost,
		"/api/v1/clients",
		strings.NewReader(`{"id":"app-created-client","name":"app created","email":"app-created@example.com","vless_uuid":"app-created-vless","hy2_auth":"app-created-hy2","xray_user_stat_identity":"app-created-stat","created_at":"2020-01-01T00:00:00Z","updated_at":"2020-01-02T00:00:00Z"}`),
	))

	if createResponse.Code != http.StatusOK {
		t.Fatalf("client create status = %d, want %d; body=%s", createResponse.Code, http.StatusOK, createResponse.Body.String())
	}
	var createEnvelope struct {
		OK   bool               `json:"ok"`
		Data clientHTTPResponse `json:"data"`
	}
	if err := json.Unmarshal(createResponse.Body.Bytes(), &createEnvelope); err != nil {
		t.Fatalf("decode client create response: %v; body=%s", err, createResponse.Body.String())
	}
	if !createEnvelope.OK {
		t.Fatalf("client create response = %#v, want success", createEnvelope)
	}
	created := createEnvelope.Data
	if created.ID != "app-created-client" || created.Name != "app created" || created.Email != "app-created@example.com" || created.VLESSUUID != "app-created-vless" || created.HY2Auth != "app-created-hy2" || created.XrayUserStatIdentity != "app-created-stat" {
		t.Fatalf("created client = %#v, want all persisted request fields", created)
	}
	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() || !created.CreatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("created timestamps = %#v/%#v, want persisted non-zero equal timestamps", created.CreatedAt, created.UpdatedAt)
	}

	readResponse := httptest.NewRecorder()
	router.ServeHTTP(readResponse, httptest.NewRequest(http.MethodGet, "/api/v1/clients/"+created.ID, nil))
	if readResponse.Code != http.StatusOK {
		t.Fatalf("client readback status = %d, want %d; body=%s", readResponse.Code, http.StatusOK, readResponse.Body.String())
	}
	var readEnvelope struct {
		OK   bool               `json:"ok"`
		Data clientHTTPResponse `json:"data"`
	}
	if err := json.Unmarshal(readResponse.Body.Bytes(), &readEnvelope); err != nil {
		t.Fatalf("decode client readback response: %v; body=%s", err, readResponse.Body.String())
	}
	if !readEnvelope.OK || !reflect.DeepEqual(readEnvelope.Data, created) {
		t.Fatalf("client readback = %#v, want created %#v", readEnvelope.Data, created)
	}
}

func TestBuildControllerComposesKernelListReaderThroughProductionRouter(t *testing.T) {
	deps, _, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}
	if _, ok := controller.Services.KernelListReader.(*domainsystemops.KernelListReader); !ok {
		t.Fatalf("KernelListReader = %T, want real C25-F04 reader", controller.Services.KernelListReader)
	}

	router := httpapi.BuildRouter(controller.Services)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/nodes/missing-node/system/kernels", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("kernel list route status = %d, want %d; body=%s", recorder.Code, http.StatusInternalServerError, recorder.Body.String())
	}
	var envelope struct {
		OK    bool `json:"ok"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode kernel list route error: %v; body=%s", err, recorder.Body.String())
	}
	if envelope.OK || envelope.Error.Code != "INTERNAL_ERROR" {
		t.Fatalf("kernel list route error envelope = %#v, want INTERNAL_ERROR", envelope)
	}
}

func buildControllerTestDependencies(t *testing.T) (Dependencies, *sql.DB, *buildControllerSPA, *buildControllerServer, *buildControllerScheduler) {
	t.Helper()

	db, err := OpenControllerDB(context.Background(), ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}

	codec := domaincredentials.NewSecretCodec([]byte("0123456789abcdef0123456789abcdef"))
	if codec.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codec.Err())
	}

	spa := &buildControllerSPA{}
	server := &buildControllerServer{}
	scheduler := &buildControllerScheduler{}
	return Dependencies{
		DB:                     db,
		SecretCodec:            codec.Value(),
		SPA:                    spa,
		HTTPServer:             server,
		NodePollingScheduler:   scheduler,
		DashboardSummaryReader: &buildControllerSummaryReader{},
	}, db, spa, server, scheduler
}

func assertBuildControllerServices(t *testing.T, controller *Controller, deps Dependencies, db *sql.DB, spa *buildControllerSPA, server *buildControllerServer, scheduler *buildControllerScheduler) {
	t.Helper()

	if controller.Services.ClientListReader == nil ||
		controller.Services.ClientReader == nil ||
		controller.Services.ClientCreator == nil ||
		controller.Services.ClientAssigner == nil ||
		controller.Services.ClientUnassigner == nil ||
		controller.Services.CredentialReader == nil ||
		controller.Services.CredentialListReader == nil ||
		controller.Services.CredentialCreator == nil ||
		controller.Services.CredentialUpdater == nil ||
		controller.Services.CredentialDeleter == nil ||
		controller.Services.NodeCreator == nil ||
		controller.Services.NodeListReader == nil ||
		controller.Services.NodeSSHTester == nil ||
		controller.Services.NodeHostKeyConfirmer == nil ||
		controller.Services.TaskReader == nil ||
		controller.Services.TaskListReader == nil ||
		controller.Services.KernelListReader == nil ||
		controller.Services.KernelDefaultReader == nil ||
		controller.Services.KernelDefaultSetter == nil ||
		controller.Services.NodeRebooter == nil ||
		controller.Services.SystemUpgrader == nil ||
		controller.Services.NetworkTuner == nil ||
		controller.Services.DraftDiffer == nil || controller.Services.RevisionLister == nil || controller.Services.DraftResetter == nil {
		t.Fatal("Controller.Services has a nil client, credential, Node, Task, or system operations seam")
	}
	if controller.Services.SPA != deps.SPA {
		t.Fatal("Controller.Services.SPA is not the injected SPA")
	}
	if controller.Services.DashboardSummaryReader != deps.DashboardSummaryReader {
		t.Fatal("Controller.Services.DashboardSummaryReader is not the injected reader")
	}
	if controller.HTTPServer != deps.HTTPServer {
		t.Fatal("Controller.HTTPServer is not the injected server")
	}
	if controller.NodePollingScheduler != deps.NodePollingScheduler {
		t.Fatal("Controller.NodePollingScheduler is not the injected scheduler")
	}

	ctx := context.Background()
	created, err := controller.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{
		Name:     "initial",
		Type:     domaincredentials.CredentialKindPassword,
		Username: "root",
		Secret:   []byte("initial-secret"),
	})
	if err != nil {
		t.Fatalf("CreateCredential() error = %v", err)
	}
	if created.Name != "initial" || created.Type != domaincredentials.CredentialKindPassword {
		t.Fatalf("created view = %#v, want initial/password", created)
	}

	var credentialID string
	if err := db.QueryRowContext(ctx, "SELECT id FROM ssh_credentials WHERE name = ?", "initial").Scan(&credentialID); err != nil {
		t.Fatalf("query created credential ID: %v", err)
	}

	createdNode, err := controller.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{
		Alias:      "initial-node",
		Host:       "initial-node.example",
		Port:       2222,
		Credential: credentialID,
	})
	if err != nil {
		t.Fatalf("CreateNode() error = %v", err)
	}
	if createdNode.ID == "" || createdNode.Alias != "initial-node" || createdNode.Host != "initial-node.example" || createdNode.SSHPort != 2222 || createdNode.CredentialID != credentialID {
		t.Fatalf("created node = %#v, want real Node composition fields", createdNode)
	}
	if createdNode.CreatedAt.IsZero() || !createdNode.CreatedAt.Equal(createdNode.UpdatedAt) {
		t.Fatalf("created node timestamps = %#v/%#v, want one repository-owned timestamp", createdNode.CreatedAt, createdNode.UpdatedAt)
	}
	var persistedNode struct {
		Alias        string
		Host         string
		SSHPort      int
		CredentialID string
	}
	if err := db.QueryRowContext(ctx, `
SELECT alias, host, ssh_port, credential_id
FROM nodes
WHERE id = ?`, createdNode.ID).Scan(
		&persistedNode.Alias,
		&persistedNode.Host,
		&persistedNode.SSHPort,
		&persistedNode.CredentialID,
	); err != nil {
		t.Fatalf("query created node: %v", err)
	}
	if persistedNode.Alias != createdNode.Alias || persistedNode.Host != createdNode.Host || persistedNode.SSHPort != createdNode.SSHPort || persistedNode.CredentialID != createdNode.CredentialID {
		t.Fatalf("persisted node = %#v, want returned Node fields", persistedNode)
	}
	listedNodes, err := controller.Services.NodeListReader.ListNodes(ctx, domainnodes.NodeFilter{})
	if err != nil {
		t.Fatalf("ListNodes() error = %v", err)
	}
	if len(listedNodes) != 1 {
		t.Fatalf("listed nodes = %#v, want one persisted node", listedNodes)
	}
	if listedNodes[0].ID != createdNode.ID || listedNodes[0].Alias != createdNode.Alias || listedNodes[0].Host != createdNode.Host || listedNodes[0].SSHPort != createdNode.SSHPort || listedNodes[0].CredentialID != createdNode.CredentialID || !listedNodes[0].CreatedAt.Equal(createdNode.CreatedAt) || !listedNodes[0].UpdatedAt.Equal(createdNode.UpdatedAt) {
		t.Fatalf("listed node = %#v, want persisted Node summary %#v", listedNodes[0], createdNode)
	}
	got, err := controller.Services.CredentialReader.GetCredential(ctx, credentialID)
	if err != nil {
		t.Fatalf("GetCredential() error = %v", err)
	}
	if got.Name != "initial" || got.Type != domaincredentials.CredentialKindPassword {
		t.Fatalf("read view = %#v, want initial/password", got)
	}

	listed, err := controller.Services.CredentialListReader.ListCredentials(ctx)
	if err != nil {
		t.Fatalf("ListCredentials() error = %v", err)
	}
	if len(listed) != 1 || listed[0].Name != "initial" {
		t.Fatalf("listed views = %#v, want one initial credential", listed)
	}

	updatedName := "updated"
	updatedSecret := []byte("updated-secret")
	updated, err := controller.Services.CredentialUpdater.UpdateCredential(ctx, credentialID, domaincredentials.CredentialUpdatePatch{
		Name:   &updatedName,
		Secret: &updatedSecret,
	})
	if err != nil {
		t.Fatalf("UpdateCredential() error = %v", err)
	}
	if updated.Name != "updated" || updated.Type != domaincredentials.CredentialKindPassword {
		t.Fatalf("updated view = %#v, want updated/password", updated)
	}

	if _, err := db.ExecContext(ctx, "DELETE FROM nodes WHERE id = ?", createdNode.ID); err != nil {
		t.Fatalf("delete test node: %v", err)
	}
	deleted, err := controller.Services.CredentialDeleter.DeleteCredential(ctx, credentialID)
	if err != nil {
		t.Fatalf("DeleteCredential() error = %v", err)
	}
	if deleted.ID != credentialID {
		t.Fatalf("DeleteCredential() report ID = %q, want %q", deleted.ID, credentialID)
	}
	var remaining int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ssh_credentials").Scan(&remaining); err != nil {
		t.Fatalf("count credentials after delete: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("credentials after delete = %d, want 0", remaining)
	}

	if spa.calls != 0 || server.calls != 0 || scheduler.calls != 0 {
		t.Fatalf("consumer calls after composition = spa:%d server:%d scheduler:%d, want all 0", spa.calls, server.calls, scheduler.calls)
	}
}

type clientHTTPResponse struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Email                string    `json:"email"`
	VLESSUUID            string    `json:"vless_uuid"`
	HY2Auth              string    `json:"hy2_auth"`
	XrayUserStatIdentity string    `json:"xray_user_stat_identity"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func TestStartControllerClosesComposedSSHConnectionManager(t *testing.T) {
	deps, _, _, server, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}

	if err := StartController(context.Background(), controller); !errors.Is(err, errBuildControllerServerCalled) {
		t.Fatalf("StartController() error = %v, want HTTP server cause", err)
	}
	if _, err := controller.connectionManager.GetConnection(context.Background(), "closed-manager-node"); err == nil {
		t.Fatal("StartController() left composed SSH connection manager open")
	} else if code, ok := derrors.CodeOf(err); !ok || code != derrors.CodeUnavailable {
		t.Fatalf("closed manager error code = %q (ok=%v), want unavailable", code, ok)
	}
	if server.calls != 1 {
		t.Fatalf("HTTPServer.Start calls = %d, want 1", server.calls)
	}
}

func assertBuildControllerError(t *testing.T, err error, dependency string) {
	t.Helper()
	if err == nil {
		t.Fatal("BuildController() error = nil for invalid dependencies")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("BuildController() error = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Code != CodeAppBuildFailed {
		t.Fatalf("BuildController() error code = %q, want %q", domainErr.Code, CodeAppBuildFailed)
	}
	if got := buildControllerContext(domainErr, "event"); got != EventAppBuildComponent {
		t.Fatalf("BuildController() event = %q, want %q", got, EventAppBuildComponent)
	}
	if got := buildControllerContext(domainErr, "phase"); got != "dependencies" {
		t.Fatalf("BuildController() phase = %q, want dependencies", got)
	}
	if got := buildControllerContext(domainErr, "dependency"); got != dependency {
		t.Fatalf("BuildController() dependency = %q, want %q", got, dependency)
	}
	if domainErr.Err == nil {
		t.Fatal("BuildController() DomainError lost dependency cause")
	}
	if dependency == "secret_codec" {
		code, ok := derrors.CodeOf(domainErr.Err)
		if !ok || code != domaincredentials.CodeSecretCodecInvalidKey {
			t.Fatalf("BuildController() codec cause code = %q (ok=%v), want %q", code, ok, domaincredentials.CodeSecretCodecInvalidKey)
		}
	}
}

func buildControllerContext(err *derrors.DomainError, key string) string {
	for _, pair := range err.Context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}

type buildControllerSPA struct {
	calls int
}

func (s *buildControllerSPA) ServeHTTP(http.ResponseWriter, *http.Request) {
	s.calls++
}

type buildControllerServer struct {
	calls int
}

func (s *buildControllerServer) Start(context.Context, http.Handler) error {
	s.calls++
	return errBuildControllerServerCalled
}

type buildControllerScheduler struct {
	calls int
}

func (s *buildControllerScheduler) ScheduleNodePolling(context.Context) error {
	s.calls++
	return errBuildControllerSchedulerCalled
}

func TestBuildControllerComposesNodeUpdater(t *testing.T) {
	deps, _, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}
	if _, ok := controller.Services.NodeUpdater.(*domainnodes.NodeUpdater); !ok {
		t.Fatalf("NodeUpdater = %T, want real C03-F02 updater", controller.Services.NodeUpdater)
	}
}

type buildControllerSummaryReader struct{}

func (*buildControllerSummaryReader) GetDashboardSummary(context.Context) (controllerdashboard.Summary, error) {
	return controllerdashboard.Summary{}, nil
}

// This exercises the production composition and real SQLite, including HTTP
// creation, all eight persisted fields, deterministic order and reopen.
func TestBuildControllerGlobalClientListThroughHTTP(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	deps.NodePollingScheduler = nil
	deps.DashboardSummaryReader = nil
	buildRouter := func() http.Handler {
		built, err := BuildController(deps)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = built.connectionManager.Close() })
		return httpapi.BuildRouter(built.Services)
	}
	router := buildRouter()
	readList := func(router http.Handler) []clientHTTPResponse {
		t.Helper()
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/clients", nil))
		var envelope struct {
			OK        bool                 `json:"ok"`
			RequestID string               `json:"request_id"`
			Data      []clientHTTPResponse `json:"data"`
		}
		if recorder.Code != http.StatusOK {
			t.Fatalf("list status=%d body=%s", recorder.Code, recorder.Body.String())
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if !envelope.OK || envelope.RequestID == "" || envelope.Data == nil {
			t.Fatalf("invalid list envelope=%s", recorder.Body.String())
		}
		return envelope.Data
	}
	if got := readList(router); len(got) != 0 {
		t.Fatalf("empty list=%#v", got)
	}
	created := make(map[string]clientHTTPResponse)
	for _, id := range []string{"zulu", "alpha"} {
		input := map[string]string{"id": id, "name": "name " + id, "email": id + "@example.com", "vless_uuid": "uuid-" + id, "hy2_auth": "auth-" + id, "xray_user_stat_identity": "stat-" + id}
		body, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/clients", strings.NewReader(string(body))))
		if recorder.Code != http.StatusOK {
			t.Fatalf("create status=%d body=%s", recorder.Code, recorder.Body.String())
		}
		var envelope struct {
			Data clientHTTPResponse `json:"data"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		created[id] = envelope.Data
	}
	// List must not initialize any independent business state.
	for _, table := range []string{"node_client_bindings", "node_drafts", "node_revisions", "client_quota_policies", "client_traffic_usage", "tasks"} {
		var count int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("unexpected state before list in %s", table)
		}
	}
	got := readList(router)
	if len(got) != 2 || got[0].ID != "alpha" || got[1].ID != "zulu" {
		t.Fatalf("list order=%#v", got)
	}
	for _, item := range got {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/clients/"+item.ID, nil))
		var envelope struct {
			Data clientHTTPResponse `json:"data"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if recorder.Code != http.StatusOK || !reflect.DeepEqual(item, created[item.ID]) || !reflect.DeepEqual(item, envelope.Data) {
			t.Fatalf("list/create/Get mismatch for %s", item.ID)
		}
	}
	for _, table := range []string{"node_client_bindings", "node_drafts", "node_revisions", "client_quota_policies", "client_traffic_usage", "tasks"} {
		var count int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("list initialized %s", table)
		}
	}
	var seq int
	var schema, path string
	if err := db.QueryRow("PRAGMA database_list").Scan(&seq, &schema, &path); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenControllerDB(context.Background(), ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	deps.DB = reopened
	if after := readList(buildRouter()); !reflect.DeepEqual(got, after) {
		t.Fatalf("reopened HTTP list=%#v, want=%#v", after, got)
	}
}

func TestBuildControllerAllClientsExporterAndRoute(t *testing.T) {
	deps, _, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	if any(controller.Services.StaticExporter) != any(controller.Services.AllClientsExporter) {
		t.Fatal("export routes must share one service")
	}
	w := httptest.NewRecorder()
	httpapi.BuildRouter(controller.Services).ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/subscriptions/export/all-clients", strings.NewReader(`{"clients":[]}`)))
	if w.Code != 400 || !strings.Contains(w.Body.String(), "INVALID_ARGUMENT") {
		t.Fatal(w.Code, w.Body.String())
	}
}
