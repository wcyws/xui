package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domain "github.com/wcyws/xui/internal/controller/certificates"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/controller/tasks"
)

func TestCertificatesNormalSaveReadAndInterruptedTask(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	h := httpapi.BuildRouter(controller.Services)
	request := func(method, path, body string, status int) json.RawMessage {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s: status %d body %s", method, path, w.Code, w.Body.String())
		}
		var out struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Data
	}
	credential := request("POST", "/api/v1/credentials", `{"name":"fixture","type":"password","username":"root","secret":"fixture-ssh-password"}`, 200)
	var cv struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(credential, &cv)
	node := request("POST", "/api/v1/nodes", `{"alias":"Cedar","host":"127.0.0.1","port":9,"credential":"`+cv.ID+`"}`, 200)
	var nv struct{ ID string }
	_ = json.Unmarshal(node, &nv)
	const token = "CF-private-fixture-token"
	raw := request("POST", "/api/v1/cloudflare/providers", `{"name":"Cedar","zone_id":"zone-explicit","token":"`+token+`","ignored":true}`, 200)
	if bytes.Contains(raw, []byte(token)) || bytes.Contains(raw, []byte("encrypted")) {
		t.Fatal("provider secret exposed")
	}
	var provider domain.ProviderView
	_ = json.Unmarshal(raw, &provider)
	var encrypted []byte
	if err := db.QueryRow(`SELECT encrypted_token FROM dns_providers WHERE id=?`, provider.ID).Scan(&encrypted); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encrypted, []byte(token)) {
		t.Fatal("plaintext persisted")
	}
	decoded := deps.SecretCodec.Decode(encrypted)
	if decoded.IsErr() || string(decoded.Value()) != token {
		t.Fatal("codec persistence roundtrip failed")
	}
	host := request("POST", "/api/v1/hostnames", `{"node_id":"`+nv.ID+`","provider_id":"`+provider.ID+`","fqdn":"cedar.invalid"}`, 200)
	var hostname domain.Hostname
	_ = json.Unmarshal(host, &hostname)
	profile := request("POST", "/api/v1/certificate-profiles", `{"name":"Cedar","hostname_id":"`+hostname.ID+`","ca_directory":"https://acme-staging-v02.api.letsencrypt.org/directory","certificate_path":"/var/lib/xui/cedar/fullchain.pem","private_key_path":"/var/lib/xui/cedar/key.pem","account_email":null}`, 200)
	var saved domain.Profile
	_ = json.Unmarshal(profile, &saved)
	if saved.NodeID != nv.ID || saved.AccountEmail != nil {
		t.Fatal("lost typed relation or optional email")
	}
	if string(request("GET", "/api/v1/hostnames?node_id=another", "", 200)) != "[]" {
		t.Fatal("hostname filter ignored")
	}
	if string(request("GET", "/api/v1/certificate-profiles?node_id=another", "", 200)) != "[]" {
		t.Fatal("profile filter ignored")
	}
	request("POST", "/api/v1/cloudflare/providers", `{"name":"x","zone_id":"z","token":null}`, 400)
	request("POST", "/api/v1/certificate-profiles", `{"unknown":true}`, 400)
	request("DELETE", "/api/v1/nodes/"+nv.ID, "", 409)
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM tasks`).Scan(&count); err != nil || count != 0 {
		t.Fatal("Save created remote work", err)
	}
	// Classification reads the previous safe facts and never rebuilds private
	// admission from Task payload or dispatches an SSH action.
	store := storetasks.NewRepository(db, storecore.NewTransactor(db))
	payload, _ := json.Marshal(domain.TaskResult{NodeID: nv.ID, ProfileID: saved.ID, Outcome: "running", Phase: "issue"})
	queued, err := tasks.NewTaskCreator(store).CreateTask(context.Background(), domain.IssueTaskKind, &nv.ID, payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.certificates.RecoverInterrupted(context.Background()); err != nil {
		t.Fatal(err)
	}
	after, err := store.Get(context.Background(), queued.ID)
	if err != nil || after.Status != contracttask.StatusFailed || !bytes.Contains(after.Payload, []byte("process_interrupted")) {
		t.Fatal(after, err)
	}
	// A newly composed Controller with the same caller DB/key reads the saved
	// profile from the real repositories. No in-memory provider state is used.
	rebuilt, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	profiles, err := rebuilt.Services.Certificates.ListCertificateProfiles(context.Background(), nv.ID)
	if err != nil || len(profiles) != 1 || profiles[0].ID != saved.ID {
		t.Fatal(profiles, err)
	}
}
