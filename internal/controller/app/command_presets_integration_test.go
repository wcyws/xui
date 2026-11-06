package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/systemops"
)

func TestCommandPresetsThroughControllerRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer closeControllerConnectionManager(controller)
	router := httpapi.BuildRouter(controller.Services)
	const path = "/api/v1/system/command-presets"

	type response struct {
		OK        bool            `json:"ok"`
		RequestID string          `json:"request_id"`
		Data      json.RawMessage `json:"data"`
		Error     struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	call := func(router http.Handler, method, target, body string, status int) response {
		t.Helper()
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		var got response
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != status ||
			got.RequestID == "" || w.Header().Get("X-Request-Id") != got.RequestID ||
			w.Header().Get("Cache-Control") != "no-store" || got.OK != (status < 300) {
			t.Fatalf("%s %s: status %d, headers %v, body %s, decode %v", method, target, w.Code, w.Header(), w.Body, err)
		}
		if got.Error.Code == "INTERNAL_ERROR" && strings.Contains(w.Body.String(), "private SQL diagnostic") {
			t.Fatal("internal SQL cause exposed")
		}
		return got
	}
	record := func(data json.RawMessage) systemops.CommandPreset {
		t.Helper()
		var fields map[string]json.RawMessage
		var preset systemops.CommandPreset
		if json.Unmarshal(data, &fields) != nil || len(fields) != 5 || json.Unmarshal(data, &preset) != nil ||
			preset.ID == "" || preset.CreatedAt.IsZero() || preset.UpdatedAt.IsZero() {
			t.Fatalf("invalid preset record %s", data)
		}
		return preset
	}
	input := func(name, command string) string {
		t.Helper()
		data, err := json.Marshal(map[string]string{"name": name, "command": command})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	if got := call(router, "GET", path, "", 200); string(got.Data) != "[]" {
		t.Fatal(string(got.Data))
	}
	unavailable := controller.Services
	unavailable.CommandPresets = nil
	if got := call(httpapi.BuildRouter(unavailable), "GET", path, "", 503); got.Error.Code != "UNAVAILABLE" {
		t.Fatal(got)
	}
	for _, body := range []string{
		`null`, `[]`, `{"name":"x"}`, `{"command":"x"}`, `{"name":null,"command":"x"}`,
		`{"name":"x","command":null}`, `{"name":"x","command":1}`,
		`{"name":"x","name":"x","command":"x"}`, `{"name":"x","command":"x","command":"x"}`,
		`{"Name":"x","command":"x"}`, `{"name":"x","command":"x","extra":""}`,
		`{"name":"x","command":"x"}{}`, `{"name":"\u3000","command":"x"}`,
		`{"name":"x","command":"\t\n"}`, `{"name":"x","command":"a\u0000b"}`,
		input("oversize", strings.Repeat("x", 1<<20)),
	} {
		if got := call(router, "POST", path, body, 400); got.Error.Code != "INVALID_ARGUMENT" && got.Error.Code != "API_BAD_JSON" {
			t.Fatal(got.Error.Code)
		}
	}

	name := "  栗 'quote' "
	command := "  printf '%s' \"上行\"\r\n\tprintf '%s' 'tail'  "
	created := record(call(router, "POST", path, input(name, command), 201).Data)
	if created.Name != name || created.Command != command || created.CreatedAt != created.UpdatedAt {
		t.Fatalf("creation changed stored value: %#v", created)
	}
	target := path + "/" + created.ID
	other := record(call(router, "POST", path, input(strings.TrimSpace(name), "true"), 201).Data)
	caseA := record(call(router, "POST", path, input("Case", "true"), 201).Data)
	caseB := record(call(router, "POST", path, input("case", "true"), 201).Data)
	if got := call(router, "POST", path, input(name, "false"), 409); got.Error.Code != "CONFLICT" {
		t.Fatal(got)
	}
	if got := call(router, "PUT", target, input(other.Name, "false"), 409); got.Error.Code != "CONFLICT" {
		t.Fatal(got)
	}
	call(router, "PUT", target, `{"name":"partial"}`, 400)

	replacement := command + "\n# replaced"
	updated := record(call(router, "PUT", target, input(name, replacement), 200).Data)
	if updated.ID != created.ID || updated.Name != name || updated.Command != replacement ||
		updated.CreatedAt != created.CreatedAt || !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("update changed identity or text: %#v", updated)
	}
	if _, err := db.Exec(`CREATE TRIGGER preset_write_fault AFTER UPDATE ON system_command_presets
		BEGIN SELECT RAISE(ABORT, 'private SQL diagnostic'); END`); err != nil {
		t.Fatal(err)
	}
	if got := call(router, "PUT", target, input("discarded", "false"), 500); got.Error.Code != "INTERNAL_ERROR" {
		t.Fatal(got)
	}
	if _, err := db.Exec(`DROP TRIGGER preset_write_fault;
		CREATE TRIGGER preset_readback_fault AFTER UPDATE OF command ON system_command_presets
		BEGIN UPDATE system_command_presets SET updated_at='invalid' WHERE id=NEW.id; END`); err != nil {
		t.Fatal(err)
	}
	call(router, "PUT", target, input("discarded", "false"), 500)
	if _, err := db.Exec(`DROP TRIGGER preset_readback_fault`); err != nil {
		t.Fatal(err)
	}

	var items []systemops.CommandPreset
	listed := call(router, "GET", path, "", 200)
	if err := json.Unmarshal(listed.Data, &items); err != nil || !reflect.DeepEqual(items, []systemops.CommandPreset{updated, caseA, caseB, other}) {
		t.Fatalf("list order or rollback differs: %s (%v)", listed.Data, err)
	}
	call(router, "DELETE", target, " ", 400)
	if got := call(router, "DELETE", target, "", 200); string(got.Data) != `{"preset_id":"`+created.ID+`"}` {
		t.Fatal(string(got.Data))
	}
	for _, method := range []string{"PUT", "DELETE"} {
		body := ""
		if method == "PUT" {
			body = input("missing", "true")
		}
		if got := call(router, method, target, body, 404); got.Error.Code != "NOT_FOUND" {
			t.Fatal(got)
		}
	}

	const exactID = "space /%2F"
	if _, err := db.Exec(`UPDATE system_command_presets SET id=? WHERE id=?`, exactID, other.ID); err != nil {
		t.Fatal(err)
	}
	exactPath := path + "/" + url.PathEscape(exactID)
	if got := record(call(router, "PUT", exactPath, input("exact", command), 200).Data); got.ID != exactID {
		t.Fatal(got)
	}
	if got := call(router, "DELETE", exactPath, "", 200); string(got.Data) != `{"preset_id":"space /%2F"}` {
		t.Fatal(string(got.Data))
	}
	for _, table := range []string{"tasks", "task_logs"} {
		var count int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatal(table, count, err)
		}
	}
}
