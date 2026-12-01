package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contract "github.com/wcyws/xui/internal/contracts/systemops"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
)

func TestCommandTemplatePublicProjectionAndExactValues(t *testing.T) {
	s := NewCommandTemplateService(upgradeNodeReader{}, templateCredentialGetter{}, nil, nil, nil, nil)
	params := map[string]string{"url": "https://example.test/a?quoted=\"raw\"", "username": " Juniper '用户\\name ", "password": " W-独立'\"\\secret "}
	a, _, err := s.prepare(t.Context(), "node", "https-basic-status", "2", params)
	if err != nil {
		t.Fatal(err)
	}
	wantCommand := `curl -q --globoff --config - --basic --request GET --proto '=https' --silent --output /dev/null --write-out '%{http_code}\n' --connect-timeout 10 --max-time 30 2>/dev/null
rc=$?
if [ "$rc" -ne 0 ]; then printf 'HTTPS request exited %s\n' "$rc" >&2; fi
exit "$rc"`
	if a.preview.TemplateVersion != "2" || a.preview.DisplayCommand != wantCommand || a.command != wantCommand {
		t.Fatal("HTTPS v2 version or fixed command differs")
	}
	want := "url = \"https://example.test/a?quoted=\\\"raw\\\"\"\nuser = \" Juniper '用户\\\\name :<secret>\"\n"
	if a.preview.DisplayStdin != want {
		t.Fatalf("public config mismatch: %q", a.preview.DisplayStdin)
	}
	if _, found := a.preview.Params["password"]; found {
		t.Fatal("password was projected")
	}
	raw, _ := json.Marshal(a.preview)
	if strings.Contains(string(raw), "secret ") || strings.Contains(string(raw), "password") {
		t.Fatal("private value reached public result")
	}
	if !strings.Contains(string(a.stdin), "W-独立'\\\"\\\\secret ") {
		t.Fatal("execution value was normalized")
	}
	if _, _, err := renderCommandTemplate("https-basic-status", map[string]string{"url": "x"}); err == nil {
		t.Fatal("missingkey did not fail")
	}
	for _, lines := range []string{"0", "01", "201", " 1", "1 "} {
		if ValidateCommandTemplateParams("journal-unit", map[string]string{"unit": "fixture.service", "lines": lines}) == nil {
			t.Fatal("accepted invalid lines", lines)
		}
	}
	j, err := s.PreviewCommandTemplate(t.Context(), "node", "journal-unit", "1", map[string]string{"unit": "fixture@exact.service", "lines": "200"})
	if err != nil || j.TemplateVersion != "1" || j.DisplayCommand != "journalctl --no-pager --output=cat --unit='fixture@exact.service' --lines=200" || j.DisplayStdin != "" {
		t.Fatal(j, err)
	}
}

func TestCommandTemplateHTTPSHostname(t *testing.T) {
	for _, tt := range []struct {
		name  string
		url   string
		valid bool
	}{
		{name: "port only", url: "https://:443/status"},
		{name: "empty host", url: "https:///status"},
		{name: "empty bracketed host", url: "https://[]:443/status"},
		{name: "DNS", url: "https://example.test:8443/status", valid: true},
		{name: "IPv6", url: "https://[2001:db8::1]:8443/status", valid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			params := map[string]string{"url": tt.url, "username": "test-user", "password": "test-password"}
			if err := ValidateCommandTemplateParams("https-basic-status", params); (err == nil) != tt.valid {
				t.Fatalf("ValidateCommandTemplateParams(%q) = %v, want valid=%t", tt.url, err, tt.valid)
			}
		})
	}
}

func TestCommandTemplateHTTPSVersionAtAdmission(t *testing.T) {
	params := map[string]string{"url": "https://example.test/?item=[3-5]", "username": "test-user", "password": "test-password"}
	service := NewCommandTemplateService(nil, nil, nil, nil, nil, nil)
	_, err := service.PreviewCommandTemplate(t.Context(), "node", "https-basic-status", "1", params)
	if !errors.Is(err, derrors.ErrInvalid) {
		t.Fatal("HTTPS v1 preview reached the service dependencies", err)
	}
	task, err := service.RunCommandTemplate(t.Context(), "node", "https-basic-status", "1", params)
	if !errors.Is(err, derrors.ErrInvalid) || task.ID != "" {
		t.Fatal("HTTPS v1 reached admission", err)
	}

	store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
	dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(store, tasks.NewHandlerRegistry()))
	dispatcher.Start(t.Context())
	defer dispatcher.Shutdown()
	service = NewCommandTemplateService(upgradeNodeReader{}, templateCredentialGetter{}, &templateTestRunner{}, tasks.NewTaskCreator(store), store, dispatcher)
	queued, err := service.RunCommandTemplate(t.Context(), "node", "https-basic-status", "2", params)
	var payload CommandTemplateResult
	if err != nil || queued.ID == "" || queued.Status != contracttask.StatusQueued ||
		json.Unmarshal(queued.Payload, &payload) != nil || payload.TemplateVersion != "2" ||
		!strings.HasPrefix(payload.DisplayCommand, "curl -q --globoff --config - ") ||
		strings.Contains(string(queued.Payload), params["password"]) {
		t.Fatal("HTTPS v2 admission did not retain the public version and command", err)
	}
}

type templateTestRunner struct {
	calls     int
	exit      int
	mismatch  bool
	transport error
}

func (r *templateTestRunner) Run(_ context.Context, nodeID, shell string, stdin []byte) (sshtransport.CommandResult, error) {
	r.calls++
	if shell != commandTemplateCLI {
		return sshtransport.CommandResult{}, errors.New("wrong CLI")
	}
	input, err := contract.DecodeCommandRequest(stdin)
	if err != nil {
		return sshtransport.CommandResult{}, err
	}
	result := contract.CommandResult{NodeID: nodeID, TaskID: input.TaskID, Started: true, Stdout: []byte("真实输出\n"), Stderr: []byte("独立stderr"), ExitCode: &r.exit, OutputComplete: true}
	if r.mismatch {
		result.TaskID = "different-task"
	}
	if r.exit != 0 {
		result.ErrorCode = "command.nonzero_exit"
	}
	data, _ := json.Marshal(result)
	wire, _ := json.Marshal(command.CommandResponse{Type: command.ResponseType, RequestID: "xnode-123", OK: r.exit == 0, Data: data})
	return sshtransport.CommandResult{Stdout: append(wire, '\n'), ExitCode: 0}, r.transport
}
func TestCommandTemplateAdmissionExitAndFeedback(t *testing.T) {
	for _, tc := range []struct {
		name               string
		exit               int
		mismatch, feedback bool
		transport          error
		outcome            string
	}{
		{name: "completed", outcome: "completed"}, {name: "child23-cli0", exit: 23, outcome: "failed"},
		{name: "mismatch", mismatch: true, outcome: "unknown"}, {name: "transport", transport: context.Canceled, outcome: "unknown"},
		{name: "feedback", feedback: true, outcome: "completed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
			if tc.feedback {
				store.failAfter = 3
			}
			registry := tasks.NewHandlerRegistry()
			dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(store, registry))
			runner := &templateTestRunner{exit: tc.exit, mismatch: tc.mismatch, transport: tc.transport}
			service := NewCommandTemplateService(upgradeNodeReader{}, templateCredentialGetter{}, runner, tasks.NewTaskCreator(store), store, dispatcher)
			if err := registry.RegisterHandler(CommandTemplateTaskKind, service.HandleTask); err != nil {
				t.Fatal(err)
			}
			dispatcher.Start(t.Context())
			queued, err := service.RunCommandTemplate(t.Context(), "node", "journal-unit", "1", map[string]string{"unit": "fixture.service", "lines": "2"})
			if err != nil {
				t.Fatal(err)
			}
			var final contracttask.Task
			for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
				final, _ = store.Get(t.Context(), queued.ID)
				if final.Status == contracttask.StatusSuccess || final.Status == contracttask.StatusFailed {
					break
				}
				time.Sleep(time.Millisecond)
			}
			dispatcher.Shutdown()
			var result CommandTemplateResult
			if json.Unmarshal(final.Payload, &result) != nil || result.Outcome != tc.outcome || runner.calls != 1 {
				t.Fatal(result, runner.calls)
			}
			if tc.outcome == "unknown" && (result.ExitCode != nil || result.OutputComplete) {
				t.Fatal("invented exit", result)
			}
			if tc.outcome != "unknown" && (result.ExitCode == nil || *result.ExitCode != tc.exit) {
				t.Fatal("lost child exit", result)
			}
			if tc.feedback && (result.OutputComplete || final.Status != contracttask.StatusFailed || result.ErrorCode != "command.feedback_failed") {
				t.Fatal("lost feedback failure", result, final.Status)
			}
			if service.HandleTask(t.Context(), queued) == nil || runner.calls != 1 {
				t.Fatal("replayed admission")
			}
		})
	}
}

type templateCredentialGetter struct{}

func (templateCredentialGetter) Get(context.Context, string) (credentials.SSHCredential, error) {
	return credentials.SSHCredential{Username: "login-Juniper", EncryptedSecret: []byte("opaque-never-decode")}, nil
}
