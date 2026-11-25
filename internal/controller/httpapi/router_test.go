package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	domainsystemops "github.com/wcyws/xui/internal/controller/systemops"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

type routerRebooter struct{ target string }

type routerProviderCleaner struct {
	reads, writes int
	target        string
}

func (s *routerProviderCleaner) PrepareProviderCleanup(_ context.Context, id string, selection domainsystemops.CleanupSelection) (domainsystemops.CleanupPlan, error) {
	s.reads++
	s.target = id
	return domainsystemops.CleanupPlan{NodeID: id, Selection: selection, Status: "blocked", Reasons: []string{}, AptActions: []domainsystemops.CleanupAction{}}, nil
}
func (s *routerProviderCleaner) RemoveProviderBloat(_ context.Context, id string, _ domainsystemops.CleanupRequest) (contracttask.Task, error) {
	s.writes++
	s.target = id
	return contracttask.Task{ID: "original-cleanup", Kind: domainsystemops.ProviderCleanupTaskKind, NodeID: &id, Status: contracttask.StatusQueued}, nil
}
func TestBuildRouterProviderCleanupExactRoutes(t *testing.T) {
	s := &routerProviderCleaner{}
	router := BuildRouter(Services{ProviderCleaner: s, SPA: http.NotFoundHandler()})
	path := "/api/v1/nodes/node%2Fexact%20%252F/system/services/remove"
	for _, method := range []string{"GET", "POST"} {
		target, body, status := path+"?service=fixture.service", "", 200
		if method == "POST" {
			target, body, status = path, `{"services":["fixture.service"],"packages":[],"snapshot":"`+strings.Repeat("a", 64)+`"}`, 202
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, target, strings.NewReader(body)))
		if w.Code != status || s.target != "node/exact %2F" {
			t.Fatal(w.Code, s)
		}
	}
	if s.reads != 1 || s.writes != 1 {
		t.Fatal(s)
	}
}

type routerNetworkTuner struct{ target, preset string }

func (s *routerNetworkTuner) ApplyNetworkTuning(_ context.Context, id, preset string) (contracttask.Task, error) {
	s.target, s.preset = id, preset
	return contracttask.Task{ID: "original-tuning", Kind: "node.network.tuning", NodeID: &id, Status: contracttask.StatusQueued}, nil
}

func TestBuildRouterNetworkTuningExactRoute(t *testing.T) {
	s := &routerNetworkTuner{}
	router := BuildRouter(Services{NetworkTuner: s, SPA: http.NotFoundHandler()})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/nodes/node%2Fexact%20%252F/system/tuning", strings.NewReader(`{"preset":"bbr-fq-tfo"}`)))
	if w.Code != 202 || s.target != "node/exact %2F" || s.preset != "bbr-fq-tfo" {
		t.Fatal(w.Code, s)
	}
}

func (s *routerRebooter) RebootNode(_ context.Context, id string) (contracttask.Task, error) {
	s.target = id
	return contracttask.Task{ID: "one-original", Kind: "node.reboot", NodeID: &id, Status: contracttask.StatusQueued}, nil
}

func TestBuildRouterNodeRebootExactBodylessRoute(t *testing.T) {
	service := &routerRebooter{}
	router := BuildRouter(Services{NodeRebooter: service, SPA: http.NotFoundHandler()})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest("POST", "/api/v1/nodes/node%2Fexact%20one/system/reboot", nil))
	if response.Code != 202 || service.target != "node/exact one" || !strings.Contains(response.Body.String(), `"status":"queued"`) {
		t.Fatal(response.Code, service.target, response.Body.String())
	}
}

type routerUpgrader struct{ target, mode string }

func (s *routerUpgrader) RunSystemUpgrade(_ context.Context, id, mode string) (contracttask.Task, error) {
	s.target, s.mode = id, mode
	return contracttask.Task{ID: "original-upgrade", Kind: "node.system.upgrade", NodeID: &id, Status: contracttask.StatusQueued}, nil
}
func TestBuildRouterSystemUpgradeExactRoute(t *testing.T) {
	service := &routerUpgrader{}
	router := BuildRouter(Services{SystemUpgrader: service, SPA: http.NotFoundHandler()})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/nodes/node%2Fexact%20%252F/system/upgrade", strings.NewReader(`{"mode":"dist-upgrade"}`)))
	if w.Code != 202 || service.target != "node/exact %2F" || service.mode != "dist-upgrade" {
		t.Fatal(w.Code, service.target, service.mode)
	}
}

func TestBuildRouter(t *testing.T) {
	var logs strings.Builder
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	services := routerTestServices{}
	clientCreator := &routerClientCreator{value: domainclients.GlobalClient{ID: "router-client-id"}}
	nodeCreator := &routerNodeCreator{}
	nodeListReader := &routerNodeListReader{}
	nodeSSHTester := &routerNodeSSHTester{}
	spaCalls := 0
	router := BuildRouter(Services{
		CredentialReader:     &services.reader,
		CredentialListReader: &services.listReader,
		CredentialCreator:    &services.creator,
		CredentialUpdater:    &services.updater,
		CredentialDeleter:    &services.deleter,
		ClientCreator:        clientCreator,
		NodeCreator:          nodeCreator,
		NodeListReader:       nodeListReader,
		NodeSSHTester:        nodeSSHTester,
		SPA: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			spaCalls++
			_, _ = io.WriteString(w, "spa")
		}),
	})

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		service    string
		wantID     string
		wantStatus int
	}{
		{
			name:       "list",
			method:     http.MethodGet,
			path:       "/api/v1/credentials",
			service:    "list",
			wantStatus: http.StatusOK,
		},
		{
			name:       "create",
			method:     http.MethodPost,
			path:       "/api/v1/credentials",
			body:       `{"name":"created","type":"password","username":"root","secret":"secret"}`,
			service:    "create",
			wantStatus: http.StatusOK,
		},
		{
			name:       "get",
			method:     http.MethodGet,
			path:       "/api/v1/credentials/credential-123",
			service:    "get",
			wantID:     "credential-123",
			wantStatus: http.StatusOK,
		},
		{
			name:       "update",
			method:     http.MethodPatch,
			path:       "/api/v1/credentials/credential-123",
			body:       `{"name":"updated"}`,
			service:    "update",
			wantID:     "credential-123",
			wantStatus: http.StatusOK,
		},
		{
			name:       "delete",
			method:     http.MethodDelete,
			path:       "/api/v1/credentials/credential-123",
			service:    "delete",
			wantID:     "credential-123",
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := map[string]int{
				"list":   services.listReader.calls,
				"create": services.creator.calls,
				"get":    services.reader.calls,
				"update": services.updater.calls,
				"delete": services.deleter.calls,
			}
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			if recorder.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, tc.wantStatus, recorder.Body.String())
			}
			calls := map[string]int{
				"list":   services.listReader.calls,
				"create": services.creator.calls,
				"get":    services.reader.calls,
				"update": services.updater.calls,
				"delete": services.deleter.calls,
			}
			if calls[tc.service]-before[tc.service] != 1 {
				t.Fatalf("%s service calls = %d, want one new call", tc.service, calls[tc.service]-before[tc.service])
			}
			for name, count := range calls {
				if name != tc.service && count-before[name] != 0 {
					t.Fatalf("unexpected %s service calls = %d, want 0 new calls", name, count-before[name])
				}
			}

			switch tc.service {
			case "get":
				if services.reader.id != tc.wantID {
					t.Fatalf("get service ID = %q, want %q", services.reader.id, tc.wantID)
				}
			case "update":
				if services.updater.id != tc.wantID {
					t.Fatalf("update service ID = %q, want %q", services.updater.id, tc.wantID)
				}
			case "delete":
				if services.deleter.id != tc.wantID {
					t.Fatalf("delete service ID = %q, want %q", services.deleter.id, tc.wantID)
				}
			}
		})
	}

	clientCreateContext := context.WithValue(context.Background(), routerClientContextKey("caller"), "value")
	clientCreateResponse := httptest.NewRecorder()
	clientCreateRequest := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/clients",
		strings.NewReader(`{"id":"router-client-id","name":"router client","email":"router@example.com","vless_uuid":"router-vless","hy2_auth":"router-hy2","xray_user_stat_identity":"router-stat"}`),
	).WithContext(clientCreateContext)
	router.ServeHTTP(clientCreateResponse, clientCreateRequest)
	if clientCreateResponse.Code != http.StatusOK {
		t.Fatalf("client create status = %d, want %d; body=%s", clientCreateResponse.Code, http.StatusOK, clientCreateResponse.Body.String())
	}
	if clientCreator.calls != 1 {
		t.Fatalf("client creator calls = %d, want 1", clientCreator.calls)
	}
	if clientCreator.ctx != clientCreateContext {
		t.Fatalf("client creator context = %p, want exact request context %p", clientCreator.ctx, clientCreateContext)
	}
	if clientCreator.input.ID != "router-client-id" || clientCreator.input.Name != "router client" || clientCreator.input.Email != "router@example.com" || clientCreator.input.VLESSUUID != "router-vless" || clientCreator.input.HY2Auth != "router-hy2" || clientCreator.input.XrayUserStatIdentity != "router-stat" {
		t.Fatalf("client creator input = %#v, want decoded request fields", clientCreator.input)
	}

	nodeResponse := httptest.NewRecorder()
	router.ServeHTTP(nodeResponse, httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes",
		strings.NewReader(`{"alias":"router-node","host":"router-node.example","port":22,"credential":"credential-123"}`),
	))
	if nodeResponse.Code != http.StatusOK {
		t.Fatalf("node create status = %d, want %d; body=%s", nodeResponse.Code, http.StatusOK, nodeResponse.Body.String())
	}
	if nodeCreator.calls != 1 {
		t.Fatalf("node creator calls = %d, want 1", nodeCreator.calls)
	}

	nodeListResponse := httptest.NewRecorder()
	router.ServeHTTP(nodeListResponse, httptest.NewRequest(http.MethodGet, "/api/v1/nodes?alias=ignored", nil))
	if nodeListResponse.Code != http.StatusOK {
		t.Fatalf("node list status = %d, want %d; body=%s", nodeListResponse.Code, http.StatusOK, nodeListResponse.Body.String())
	}
	if nodeListReader.calls != 1 {
		t.Fatalf("node list reader calls = %d, want 1", nodeListReader.calls)
	}
	if !reflect.DeepEqual(nodeListReader.filter, domainnodes.NodeFilter{}) {
		t.Fatalf("node list reader filter = %#v, want empty NodeFilter", nodeListReader.filter)
	}

	nodeSSHResponse := httptest.NewRecorder()
	router.ServeHTTP(nodeSSHResponse, httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/route-node-id/test-ssh?node_id=query-node-id",
		nil,
	))
	if nodeSSHResponse.Code != http.StatusOK {
		t.Fatalf("node SSH test status = %d, want %d; body=%s", nodeSSHResponse.Code, http.StatusOK, nodeSSHResponse.Body.String())
	}
	if nodeSSHTester.calls != 1 || nodeSSHTester.nodeID != "route-node-id" {
		t.Fatalf("node SSH tester calls/id = %d/%q, want 1/route-node-id", nodeSSHTester.calls, nodeSSHTester.nodeID)
	}

	unknownAPI := httptest.NewRecorder()
	router.ServeHTTP(unknownAPI, httptest.NewRequest(http.MethodGet, "/api/v1/unknown", nil))
	if unknownAPI.Code != http.StatusNotFound {
		t.Fatalf("unknown API status = %d, want %d", unknownAPI.Code, http.StatusNotFound)
	}
	if spaCalls != 0 {
		t.Fatalf("SPA calls after unknown API path = %d, want 0", spaCalls)
	}

	spaResponse := httptest.NewRecorder()
	router.ServeHTTP(spaResponse, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if spaResponse.Code != http.StatusOK || spaResponse.Body.String() != "spa" {
		t.Fatalf("SPA response = status %d body %q, want 200 and %q", spaResponse.Code, spaResponse.Body.String(), "spa")
	}
	if spaCalls != 1 {
		t.Fatalf("SPA calls = %d, want 1", spaCalls)
	}

	if got := strings.Count(logs.String(), EventRouterBuilt); got != 1 {
		t.Fatalf("router build log count = %d, want 1; logs=%s", got, logs.String())
	}
	if !strings.Contains(logs.String(), "route_count=107") {
		t.Fatalf("router build log route count missing: %s", logs.String())
	}
}

func TestBuildRouterDraftGetUsesExactPathIDAndContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), routerDraftGetContextKey{}, "caller")
	reader := &routerDraftReader{}
	router := BuildRouter(Services{
		DraftReader: reader,
		SPA:         http.NotFoundHandler(),
	})
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/nodes/route-node-id/draft?node_id=query-node-id",
		nil,
	).WithContext(ctx)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("Draft GET route status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if reader.calls != 1 {
		t.Fatalf("Draft reader calls = %d, want 1", reader.calls)
	}
	if reader.ctx != ctx {
		t.Fatalf("Draft reader context = %p, want exact context %p", reader.ctx, ctx)
	}
	if reader.nodeID != "route-node-id" {
		t.Fatalf("Draft reader node ID = %q, want route-node-id", reader.nodeID)
	}
	var envelope struct {
		OK   bool                   `json:"ok"`
		Data domaindrafts.DraftView `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode Draft GET response: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.Data.Draft.NodeID != "route-node-id" {
		t.Fatalf("Draft GET response = %#v, want successful route view", envelope)
	}
}

func TestBuildRouterDraftCompileUsesExactPathIDAndContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), routerDraftCompileContextKey{}, "caller")
	compilerSpy := &routerDraftCompiler{}
	router := BuildRouter(Services{
		DraftCompiler: compilerSpy,
		SPA:           http.NotFoundHandler(),
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/route-node-id/draft/compile?node_id=query-node-id",
		strings.NewReader(`{}`),
	).WithContext(ctx)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("Draft compile route status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if compilerSpy.calls != 1 {
		t.Fatalf("Draft compiler calls = %d, want 1", compilerSpy.calls)
	}
	if compilerSpy.ctx != ctx {
		t.Fatalf("Draft compiler context = %p, want exact context %p", compilerSpy.ctx, ctx)
	}
	if compilerSpy.nodeID != "route-node-id" {
		t.Fatalf("Draft compiler node ID = %q, want route-node-id", compilerSpy.nodeID)
	}
	var envelope struct {
		OK   bool                            `json:"ok"`
		Data httpdrafts.CompileDraftResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode Draft compile response: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.Data.NodeID != "route-node-id" {
		t.Fatalf("Draft compile response = %#v, want successful route-node artifact", envelope)
	}
}

func TestBuildRouterDraftValidateUsesExactPathIDAndContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), routerDraftValidateContextKey{}, "caller")
	validator := &routerDraftValidator{}
	router := BuildRouter(Services{
		DraftValidator: validator,
		SPA:            http.NotFoundHandler(),
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/route-node-id/draft/validate?node_id=query-node-id",
		strings.NewReader(`{}`),
	).WithContext(ctx)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("Draft validate route status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if validator.calls != 1 {
		t.Fatalf("Draft validator calls = %d, want 1", validator.calls)
	}
	if validator.ctx != ctx {
		t.Fatalf("Draft validator context = %p, want exact context %p", validator.ctx, ctx)
	}
	if validator.nodeID != "route-node-id" {
		t.Fatalf("Draft validator node ID = %q, want route-node-id", validator.nodeID)
	}
	var envelope struct {
		OK   bool                `json:"ok"`
		Data ir.ValidationReport `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode Draft validate response: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || !envelope.Data.Valid || len(envelope.Data.Findings) != 1 || envelope.Data.Findings[0].Code != "router.validation" {
		t.Fatalf("Draft validate response = %#v, want successful validation report", envelope)
	}
}

func TestBuildRouterKernelListUsesExactPathIDAndContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), routerKernelContextKey{}, "caller")
	reader := &routerKernelListReader{}
	router := BuildRouter(Services{
		KernelListReader: reader,
		SPA:              http.NotFoundHandler(),
	})
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/nodes/route-node-id/system/kernels?node_id=query-node-id",
		nil,
	).WithContext(ctx)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("kernel list route status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if reader.calls != 1 {
		t.Fatalf("kernel list reader calls = %d, want 1", reader.calls)
	}
	if reader.ctx != ctx {
		t.Fatalf("kernel list reader context = %p, want exact context %p", reader.ctx, ctx)
	}
	if reader.nodeID != "route-node-id" {
		t.Fatalf("kernel list reader node ID = %q, want route-node-id", reader.nodeID)
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data []struct {
			Name         string `json:"name"`
			Version      string `json:"version"`
			Architecture string `json:"architecture"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode kernel list route response: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || len(envelope.Data) != 1 || envelope.Data[0].Name != "linux-image-route" {
		t.Fatalf("kernel list route envelope = %#v, want one kernel success", envelope)
	}
}

func TestBuildRouterClientGet(t *testing.T) {
	ctx := context.WithValue(context.Background(), routerClientContextKey("caller"), "value")
	reader := &routerClientReader{value: domainclients.GlobalClient{ID: "client-route-id"}}
	router := BuildRouter(Services{
		ClientReader: reader,
		SPA:          http.NotFoundHandler(),
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/clients/client-route-id", nil).WithContext(ctx)
	req.SetPathValue("id", "client-route-id")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("client route status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if reader.calls != 1 {
		t.Fatalf("client reader calls = %d, want 1", reader.calls)
	}
	if reader.ctx != ctx {
		t.Fatalf("client reader context = %p, want exact request context %p", reader.ctx, ctx)
	}
	if reader.id != "client-route-id" {
		t.Fatalf("client reader ID = %q, want %q", reader.id, "client-route-id")
	}
}

func TestBuildRouterTaskGetUsesExactPathAndContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), routerTaskContextKey{}, "caller")
	reader := &routerTaskReader{task: contracttask.Task{ID: "route-task-id", Payload: []byte(`{}`)}}
	router := BuildRouter(Services{
		TaskReader: reader,
		SPA:        http.NotFoundHandler(),
	})
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/tasks/route-task-id?task_id=query-task-id",
		nil,
	).WithContext(ctx)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("task route status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if reader.calls != 1 {
		t.Fatalf("task reader calls = %d, want 1", reader.calls)
	}
	if reader.ctx != ctx {
		t.Fatalf("task reader context = %p, want exact context %p", reader.ctx, ctx)
	}
	if reader.id != "route-task-id" {
		t.Fatalf("task reader ID = %q, want route-task-id", reader.id)
	}
}

func TestBuildRouterTaskListUsesExactQueryLimitAndContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), routerTaskContextKey{}, "caller")
	reader := &routerTaskListReader{items: []contracttask.Task{{ID: "route-list-task", Payload: []byte(`{}`)}}}
	router := BuildRouter(Services{
		TaskListReader: reader,
		SPA:            http.NotFoundHandler(),
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?limit=2", nil).WithContext(ctx)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("task list route status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if reader.calls != 1 {
		t.Fatalf("task list reader calls = %d, want 1", reader.calls)
	}
	if reader.ctx != ctx {
		t.Fatalf("task list reader context = %p, want exact context %p", reader.ctx, ctx)
	}
	if reader.limit != 2 {
		t.Fatalf("task list reader limit = %d, want 2", reader.limit)
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode task list route response: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || len(envelope.Data) != 1 || envelope.Data[0].ID != "route-list-task" {
		t.Fatalf("task list route envelope = %#v, want one task success", envelope)
	}
}

func TestBuildRouterDashboardSummary(t *testing.T) {
	generatedAt := time.Date(2026, time.August, 20, 10, 11, 12, 123456789, time.UTC)
	observedAt := time.Date(2026, time.August, 20, 10, 0, 0, 0, time.UTC)
	validSummary := func(state controllerdashboard.State) controllerdashboard.Summary {
		return controllerdashboard.Summary{
			State:       state,
			GeneratedAt: generatedAt,
			Source: controllerdashboard.Source{
				Kind:       controllerdashboard.SourceKindPersistedNodeSnapshots,
				ObservedAt: observedAt,
			},
		}
	}
	var typedNil *routerSummaryReader

	for _, tc := range []struct {
		name            string
		reader          controllerdashboard.SummaryReader
		wantStatus      int
		wantUnavailable bool
		wantSummary     controllerdashboard.Summary
		wantCalls       int
	}{
		{
			name:            "nil reader",
			reader:          nil,
			wantStatus:      http.StatusServiceUnavailable,
			wantUnavailable: true,
		},
		{
			name:            "typed nil reader",
			reader:          typedNil,
			wantStatus:      http.StatusServiceUnavailable,
			wantUnavailable: true,
		},
		{
			name:        "ready reader",
			reader:      &routerSummaryReader{summary: validSummary(controllerdashboard.StateReady)},
			wantStatus:  http.StatusOK,
			wantSummary: validSummary(controllerdashboard.StateReady),
			wantCalls:   1,
		},
		{
			name:        "not ready reader",
			reader:      &routerSummaryReader{summary: validSummary(controllerdashboard.StateNotReady)},
			wantStatus:  http.StatusOK,
			wantSummary: validSummary(controllerdashboard.StateNotReady),
			wantCalls:   1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := BuildRouter(Services{
				DashboardSummaryReader: tc.reader,
				SPA:                    http.NotFoundHandler(),
			})
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/summary", nil))

			if recorder.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, tc.wantStatus, recorder.Body.String())
			}

			if tc.wantUnavailable {
				var envelope struct {
					OK    bool `json:"ok"`
					Error struct {
						Code string `json:"code"`
					} `json:"error"`
				}
				if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
					t.Fatalf("decode unavailable envelope: %v", err)
				}
				if envelope.OK || envelope.Error.Code != "UNAVAILABLE" {
					t.Fatalf("envelope = %#v, want ok=false and UNAVAILABLE", envelope)
				}
			} else {
				var envelope struct {
					OK   bool                         `json:"ok"`
					Data *controllerdashboard.Summary `json:"data"`
				}
				if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
					t.Fatalf("decode summary envelope: %v", err)
				}
				if !envelope.OK || envelope.Data == nil {
					t.Fatalf("envelope = %#v, want ok=true with data", envelope)
				}
				if !reflect.DeepEqual(*envelope.Data, tc.wantSummary) {
					t.Fatalf("summary = %#v, want %#v", *envelope.Data, tc.wantSummary)
				}
			}

			if reader, ok := tc.reader.(*routerSummaryReader); ok && reader != nil && reader.calls != tc.wantCalls {
				t.Fatalf("reader calls = %d, want %d", reader.calls, tc.wantCalls)
			}
		})
	}
}

type routerSummaryReader struct {
	summary controllerdashboard.Summary
	calls   int
}

type routerKernelListReader struct {
	calls  int
	ctx    context.Context
	nodeID string
}

func (r *routerKernelListReader) ListAvailableKernels(ctx context.Context, nodeID string) ([]domainsystemops.KernelPackage, error) {
	r.calls++
	r.ctx = ctx
	r.nodeID = nodeID
	return []domainsystemops.KernelPackage{{Name: "linux-image-route", Version: "1", Architecture: "amd64"}}, nil
}

type routerKernelContextKey struct{}

func (r *routerSummaryReader) GetDashboardSummary(context.Context) (controllerdashboard.Summary, error) {
	if r == nil {
		panic("typed-nil summary reader must not be called")
	}
	r.calls++
	return r.summary, nil
}

type routerTestServices struct {
	reader     routerCredentialReader
	listReader routerCredentialListReader
	creator    routerCredentialCreator
	updater    routerCredentialUpdater
	deleter    routerCredentialDeleter
}

type routerDraftGetContextKey struct{}

type routerDraftReader struct {
	calls  int
	ctx    context.Context
	nodeID string
}

func (r *routerDraftReader) GetOrCreateDraft(ctx context.Context, nodeID string) (domaindrafts.DraftView, error) {
	r.calls++
	r.ctx = ctx
	r.nodeID = nodeID
	return domaindrafts.DraftView{Draft: domaindrafts.Draft{NodeID: nodeID}}, nil
}

type routerDraftCompileContextKey struct{}

type routerDraftCompiler struct {
	calls  int
	ctx    context.Context
	nodeID string
}

func (c *routerDraftCompiler) CompilePreview(ctx context.Context, nodeID string) (compiler.CompiledNode, error) {
	c.calls++
	c.ctx = ctx
	c.nodeID = nodeID
	return compiler.CompiledNode{NodeID: nodeID, JSON: []byte(`{}`)}, nil
}

type routerDraftValidateContextKey struct{}

type routerDraftValidator struct {
	calls  int
	ctx    context.Context
	nodeID string
}

func (v *routerDraftValidator) ValidateDraft(ctx context.Context, nodeID string) (ir.ValidationReport, error) {
	v.calls++
	v.ctx = ctx
	v.nodeID = nodeID
	return ir.ValidationReport{
		Valid: true,
		Findings: []ir.Validation{{
			Code: "router.validation",
		}},
	}, nil
}

type routerCredentialReader struct {
	calls int
	id    string
}

type routerClientReader struct {
	value domainclients.GlobalClient
	calls int
	ctx   context.Context
	id    string
}

type routerClientCreator struct {
	value domainclients.GlobalClient
	calls int
	ctx   context.Context
	input domainclients.GlobalClient
}

func (r *routerClientCreator) CreateClient(ctx context.Context, input domainclients.GlobalClient) (domainclients.GlobalClient, error) {
	r.calls++
	r.ctx = ctx
	r.input = input
	return r.value, nil
}

func (r *routerClientReader) GetClient(ctx context.Context, clientID string) (domainclients.GlobalClient, error) {
	r.calls++
	r.ctx = ctx
	r.id = clientID
	return r.value, nil
}

type routerClientContextKey string

type routerTaskContextKey struct{}

type routerTaskReader struct {
	task  contracttask.Task
	calls int
	ctx   context.Context
	id    string
}

func (r *routerTaskReader) GetTask(ctx context.Context, taskID string) (contracttask.Task, error) {
	r.calls++
	r.ctx = ctx
	r.id = taskID
	return r.task, nil
}

type routerTaskListReader struct {
	items []contracttask.Task
	err   error
	calls int
	ctx   context.Context
	limit int
}

func (r *routerTaskListReader) GetRecentTasks(ctx context.Context, limit int) ([]contracttask.Task, error) {
	r.calls++
	r.ctx = ctx
	r.limit = limit
	return r.items, r.err
}

func (s *routerCredentialReader) GetCredential(_ context.Context, id string) (domaincredentials.CredentialView, error) {
	s.calls++
	s.id = id
	return domaincredentials.CredentialView{}, nil
}

type routerCredentialListReader struct {
	calls int
}

func (s *routerCredentialListReader) ListCredentials(context.Context) ([]domaincredentials.CredentialView, error) {
	s.calls++
	return []domaincredentials.CredentialView{}, nil
}

type routerCredentialCreator struct {
	calls int
}

func (s *routerCredentialCreator) CreateCredential(context.Context, domaincredentials.CreateCredentialInput) (domaincredentials.CredentialView, error) {
	s.calls++
	return domaincredentials.CredentialView{}, nil
}

type routerCredentialUpdater struct {
	calls int
	id    string
}

func (s *routerCredentialUpdater) UpdateCredential(_ context.Context, id string, _ domaincredentials.CredentialUpdatePatch) (domaincredentials.CredentialView, error) {
	s.calls++
	s.id = id
	return domaincredentials.CredentialView{}, nil
}

type routerCredentialDeleter struct {
	calls int
	id    string
}

func (s *routerCredentialDeleter) DeleteCredential(_ context.Context, id string) (domaincredentials.DeleteReport, error) {
	s.calls++
	s.id = id
	return domaincredentials.DeleteReport{ID: id}, nil
}

type routerNodeCreator struct {
	calls int
}

func (s *routerNodeCreator) CreateNode(context.Context, domainnodes.CreateNodeInput) (domainnodes.Node, error) {
	s.calls++
	return domainnodes.Node{ID: "router-node-id"}, nil
}

type routerNodeListReader struct {
	calls  int
	filter domainnodes.NodeFilter
}

func (r *routerNodeListReader) ListNodes(_ context.Context, filter domainnodes.NodeFilter) ([]domainnodes.NodeSummary, error) {
	r.calls++
	r.filter = filter
	return []domainnodes.NodeSummary{}, nil
}

type routerNodeSSHTester struct {
	calls  int
	nodeID string
}

func (t *routerNodeSSHTester) TestNodeSSH(_ context.Context, nodeID string) (domainnodes.SSHTestResult, error) {
	t.calls++
	t.nodeID = nodeID
	return domainnodes.SSHTestResult{
		DNS: true, Connect: true, Auth: true, Command: true,
		Uname:     []byte("Linux router-test\n"),
		OSRelease: []byte("ID=debian\nVERSION_ID=12\n"),
	}, nil
}

func TestBuildRouterRoutesNodePatchWithExactPathID(t *testing.T) {
	want := domainnodes.Node{ID: "updated-node", Alias: "updated-alias"}
	updater := &routerNodeUpdater{updated: want}
	router := BuildRouter(Services{
		NodeUpdater: updater,
		SPA:         http.NotFoundHandler(),
	})
	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/nodes/route-node-id?alias=query-alias",
		strings.NewReader(`{"alias":"body-alias"}`),
	)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if updater.calls != 1 {
		t.Fatalf("service calls = %d, want 1", updater.calls)
	}
	if updater.nodeID != "route-node-id" {
		t.Fatalf("service node ID = %q, want route-node-id", updater.nodeID)
	}
	alias := "body-alias"
	if !reflect.DeepEqual(updater.patch, domainnodes.UpdateNodePatch{Alias: &alias}) {
		t.Fatalf("service patch = %#v, want alias body value", updater.patch)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var envelope struct {
		OK   bool             `json:"ok"`
		Data domainnodes.Node `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response envelope: %v; body=%s", err, rec.Body.String())
	}
	if !envelope.OK || !reflect.DeepEqual(envelope.Data, want) {
		t.Fatalf("response envelope = %#v, want success with %#v", envelope, want)
	}
}

type routerNodeUpdater struct {
	updated domainnodes.Node
	calls   int
	nodeID  string
	patch   domainnodes.UpdateNodePatch
}

type routerNodeDeleter struct {
	id    string
	calls int
}

func (d *routerNodeDeleter) DeleteNode(_ context.Context, id string) (domainnodes.DeleteReport, error) {
	d.id = id
	d.calls++
	return domainnodes.DeleteReport{ID: id}, nil
}

func TestBuildRouterNodeDeleteExactEncodedID(t *testing.T) {
	d := &routerNodeDeleter{}
	router := BuildRouter(Services{NodeDeleter: d, SPA: http.NotFoundHandler()})
	r := httptest.NewRecorder()
	router.ServeHTTP(r, httptest.NewRequest("DELETE", "/api/v1/nodes/exact%2FNode%20%252F", nil))
	if r.Code != 200 || d.calls != 1 || d.id != "exact/Node %2F" {
		t.Fatal(r.Code, d.id, r.Body.String())
	}
}

func (u *routerNodeUpdater) UpdateNode(_ context.Context, nodeID string, patch domainnodes.UpdateNodePatch) (domainnodes.Node, error) {
	u.calls++
	u.nodeID = nodeID
	u.patch = patch
	return u.updated, nil
}

type routerRevisionServices struct {
	ctx                   context.Context
	nodeID, revisionID    string
	listCalls, resetCalls int
}

func (s *routerRevisionServices) ListRevisions(ctx context.Context, nodeID string) ([]domaindrafts.NodeRevision, error) {
	s.ctx = ctx
	s.nodeID = nodeID
	s.listCalls++
	return []domaindrafts.NodeRevision{}, nil
}
func (s *routerRevisionServices) ResetDraftToRevision(ctx context.Context, nodeID, revisionID string) (domaindrafts.Draft, error) {
	s.ctx = ctx
	s.nodeID = nodeID
	s.revisionID = revisionID
	s.resetCalls++
	return domaindrafts.Draft{NodeID: nodeID}, nil
}
func TestBuildRouterRevisionListAndRestoreExactTarget(t *testing.T) {
	ctx := context.WithValue(context.Background(), routerDraftGetContextKey{}, "restore-context")
	services := &routerRevisionServices{}
	router := BuildRouter(Services{RevisionLister: services, DraftResetter: services, SPA: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})})
	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/api/v1/nodes/node%2Falpha%20%3F/revisions", ""},
		{"POST", "/api/v1/nodes/node%2Falpha%20%3F/draft/restore", `{"revision_id":"opaque/history ?"}`},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)).WithContext(ctx))
		if w.Code != 200 || services.ctx != ctx || services.nodeID != "node/alpha ?" {
			t.Fatal("new route must preserve method, exact decoded Node/context")
		}
	}
	if services.listCalls != 1 || services.resetCalls != 1 || services.revisionID != "opaque/history ?" {
		t.Fatal("new routes must call exactly once with explicit ID")
	}
}

type routerClientUnassigner struct {
	ctx              context.Context
	nodeID, clientID string
	calls            int
}

func (s *routerClientUnassigner) UnassignClientFromNode(ctx context.Context, nodeID, clientID string) (domainclients.DeleteReport, error) {
	s.ctx, s.nodeID, s.clientID = ctx, nodeID, clientID
	s.calls++
	return domainclients.DeleteReport{ClientID: clientID, AffectedNodeIDs: []string{nodeID}}, nil
}

func TestBuildRouterClientUnassignExactBinding(t *testing.T) {
	ctx := context.WithValue(context.Background(), routerDraftGetContextKey{}, "unassign-context")
	service := &routerClientUnassigner{}
	router := BuildRouter(Services{ClientUnassigner: service, SPA: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/v1/clients/client%2Falpha%3F/bindings/node%2Fbeta%3F?client_id=another&node_id=another", strings.NewReader("ignored body")).WithContext(ctx))
	if w.Code != http.StatusOK || service.calls != 1 || service.ctx != ctx || service.nodeID != "node/beta?" || service.clientID != "client/alpha?" {
		t.Fatal("unassign route must preserve the exact two decoded path IDs and context")
	}
	// The wire uses snake_case; check it directly without a second domain DTO.
	var wire struct {
		OK   bool `json:"ok"`
		Data struct {
			ClientID        string   `json:"client_id"`
			AffectedNodeIDs []string `json:"affected_node_ids"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &wire); err != nil {
		t.Fatal(err)
	}
	if !wire.OK || wire.Data.ClientID != service.clientID || !reflect.DeepEqual(wire.Data.AffectedNodeIDs, []string{service.nodeID}) {
		t.Fatal("unassign route did not return the actual single-node report")
	}
}
