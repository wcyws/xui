package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	"golang.org/x/crypto/ssh"
)

// The IPv6 documentation endpoint is deliberately unreachable. This
// exercises the production admission, failure projection and return path
// without supplying a real machine or executing any remote mutation.
func TestOnboardHTTPAdmissionAndOriginalTask(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	newController := func() (*Controller, http.Handler) {
		c, err := BuildController(deps)
		if err != nil {
			t.Fatal(err)
		}
		c.dispatcher.Start(context.Background())
		return c, httpapi.BuildRouter(c.Services)
	}
	post := func(router http.Handler, body string) (int, contracttask.Task) {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest("POST", "/api/v1/nodes/onboard", strings.NewReader(body)))
		var envelope struct {
			Data contracttask.Task `json:"data"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
			t.Error(err)
		}
		if strings.Contains(response.Body.String(), "private-input") {
			t.Error("password leaked")
		}
		return response.Code, envelope.Data
	}
	c, router := newController()
	shutdown := func(c *Controller) { c.dispatcher.Shutdown(); _ = closeControllerConnectionManager(c) }
	if status, _ := post(router, `{"ip":"invalid","password":"private-input"}`); status != 400 {
		t.Error(status)
	}
	body := `{"ip":"2001:db8::2322","password":"private-input"}`
	results := make(chan contracttask.Task, 2)
	for range 2 {
		go func() {
			status, task := post(router, body)
			if status != 202 {
				t.Error(status)
			}
			results <- task
		}()
	}
	a, b := <-results, <-results
	if a.NodeID == nil || b.NodeID == nil || *a.NodeID != *b.NodeID || a.ID == "" || a.ID != b.ID {
		t.Fatal("different node/task for concurrent input")
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		var status contracttask.Status
		if err := db.QueryRow("SELECT status FROM tasks WHERE id=?", a.ID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status == contracttask.StatusFailed {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("onboarding task did not finish: %s", status)
		}
		time.Sleep(10 * time.Millisecond)
	}
	shutdown(c)
	var id string
	if err := db.QueryRow("SELECT credential_id FROM nodes WHERE id=?", *a.NodeID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	auth, err := credentials.NewAuthResolver(storecredentials.NewRepository(db, nil), deps.SecretCodec).ResolveAuth(context.Background(), credentials.CredentialRef{ID: id})
	if err != nil {
		t.Fatal(err)
	}
	if auth.Username != "root" || len(auth.Password) != 0 {
		t.Fatal("unexpected saved login")
	}
	signer, err := ssh.ParsePrivateKey(auth.PrivateKey)
	if err != nil {
		t.Fatal("saved private key did not decode")
	}
	var encrypted []byte
	if err = db.QueryRow("SELECT encrypted_secret FROM ssh_credentials WHERE id=?", id).Scan(&encrypted); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encrypted, []byte("PRIVATE KEY")) {
		t.Fatal("key persisted in clear")
	}
	c, router = newController()
	defer shutdown(c)
	status, again := post(router, body)
	if status != 202 || again.ID != a.ID || again.Status != contracttask.StatusFailed {
		t.Fatalf("original task after reopen = %d %s %s", status, again.ID, again.Status)
	}
	for _, record := range []contracttask.Task{a, b, again} {
		var result bootstrap.OnboardingResult
		if err := json.Unmarshal(record.Payload, &result); err != nil || result.OriginalKey == nil ||
			result.OriginalKey.CredentialID != id || result.OriginalKey.Fingerprint != ssh.FingerprintSHA256(signer.PublicKey()) {
			t.Fatal("admission key missing or changed across queue, failure or reopening")
		}
	}
	var facts map[string]any
	if err = json.Unmarshal(again.Payload, &facts); err != nil {
		t.Fatal(err)
	}
	if facts["initial_login"] != "failed" || facts["password"] != "unchanged" || facts["management"] != "pending" {
		t.Fatalf("unexpected failure phases %v", facts)
	}
	for _, table := range []string{"tasks", "nodes", "ssh_credentials"} {
		var count int
		if err = db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 1 {
			t.Fatalf("%s count=%d err=%v", table, count, err)
		}
	}
	var logs int
	if err = db.QueryRow("SELECT count(*) FROM task_logs WHERE message LIKE '%private-input%'").Scan(&logs); err != nil || logs != 0 {
		t.Fatalf("unsafe log count=%d err=%v", logs, err)
	}
	// Editing the endpoint invalidates the existing trust version. Neither
	// its previous address nor its edited address may admit another identity.
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO node_ssh_host_keys
      (node_id,algorithm,public_key,fingerprint,first_seen_at,updated_at,endpoint,confirmed,trust_version)
      VALUES (?,?,?,?,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP,?,0,2)`,
		*a.NodeID, key.Type(), key.Marshal(), ssh.FingerprintSHA256(key), "[2001:db8::2322]:22"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE nodes SET host=? WHERE id=?", "2001:db8::2323", *a.NodeID); err != nil {
		t.Fatal(err)
	}
	for _, ip := range []string{"2001:db8::2322", "2001:db8::2323"} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest("POST", "/api/v1/nodes/onboard", strings.NewReader(`{"ip":"`+ip+`","password":"private-input"}`)))
		if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), *a.NodeID) || !strings.Contains(response.Body.String(), "版本 2") {
			t.Fatalf("target %s did not stop at the original node and trust version", ip)
		}
	}

}

// A reopened node management page reads only local state. A legacy receipt
// can be continued without any historical timestamp or initial trust version.
func TestPasswordPolicyOriginalReceiptAndConcurrentAdmission(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	c.dispatcher.Start(t.Context())
	t.Cleanup(func() { c.dispatcher.Shutdown(); _ = closeControllerConnectionManager(c) })
	router := httpapi.BuildRouter(c.Services)
	n := "aaaaaaaaaaaaaaaaaaaaaaaaaa005993"
	original := "bbbbbbbbbbbbbbbbbbbbbbbbbb005993"
	credentialID := "cccccccccccccccccccccccccc005993"
	// A fresh synthetic endpoint deliberately has no peer. The native browser
	// and OpenSSH fixture covers the subsequent successful remote operations.
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	encrypted := deps.SecretCodec.Encode(pem.EncodeToMemory(block)).Value()
	host, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO ssh_credentials(id,name,kind,username,encrypted_secret,created_at,updated_at) VALUES(?,?,?,?,?,?,?)", credentialID, "test", "private_key", "root", encrypted, ts, ts)
	exec("INSERT INTO nodes(id,alias,host,ssh_port,credential_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?)", n, "before", "2001:db8::5993", 22, credentialID, ts, ts)
	exec("INSERT INTO node_ssh_host_keys(node_id,algorithm,public_key,fingerprint,first_seen_at,updated_at,endpoint,confirmed,trust_version) VALUES(?,?,?,?,?,?,?,?,?)", n, host.Type(), host.Marshal(), ssh.FingerprintSHA256(host), ts, ts, "[2001:db8::5993]:22", 1, 7)
	path := "/api/v1/nodes/" + n + "/onboarding/password-policy"
	request := func(method, url, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, url, strings.NewReader(body)))
		return w
	}
	var r = bootstrap.OnboardingResult{Phase: "observe_password", InitialLogin: "verified", Key: "verified", Password: "restored", Management: "managed", Recovery: "unknown",
		Bootstrap: &bootstrap.Result{NodeID: n, PlanID: "test-plan", Phase: "completed", Outcome: "managed", Receipt: &bootstrap.Receipt{NodeID: n, Outcome: "managed"}}}
	payload, _ := json.Marshal(r)
	exec("INSERT INTO tasks(id,kind,node_id,payload,status,phase,progress,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)", original, bootstrap.OnboardingKind, n, string(payload), "failed", r.Phase, 90, ts, ts)
	state := func() bootstrap.PasswordPolicyState {
		t.Helper()
		w := request("GET", path, "")
		var env struct {
			Data bootstrap.PasswordPolicyState `json:"data"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &env) != nil {
			t.Fatal("state read", w.Code)
		}
		return env.Data
	}
	body := `{"after_task_id":"` + original + `"}`
	if state().CanContinue || request("POST", path, body).Code != 409 {
		t.Fatal("unknown recovery admitted")
	}
	r.Recovery = "restored"
	payload, _ = json.Marshal(r)
	exec("UPDATE tasks SET payload=? WHERE id=?", string(payload), original)
	if w := request("PATCH", "/api/v1/nodes/"+n, `{"alias":"改名后的原节点"}`); w.Code != 200 {
		t.Fatal("alias edit", w.Code)
	}
	if !state().CanContinue || state().Latest != nil {
		t.Fatal("alias edit invalidated identity or started work")
	}
	exec("UPDATE node_ssh_host_keys SET confirmed=0 WHERE node_id=?", n)
	if state().CanContinue || request("POST", path, body).Code != 409 {
		t.Fatal("unconfirmed peer admitted")
	}
	exec("UPDATE node_ssh_host_keys SET confirmed=1 WHERE node_id=?", n)
	if request("POST", path, `{"after_task_id":"unrelated"}`).Code != 409 {
		t.Fatal("wrong source task admitted")
	}
	accepted := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { accepted <- request("POST", path, body) }()
	}
	var id string
	for range 2 {
		w := <-accepted
		var env struct {
			Data contracttask.Task `json:"data"`
		}
		if w.Code != 202 || json.Unmarshal(w.Body.Bytes(), &env) != nil || env.Data.ID == "" || env.Data.NodeID == nil || *env.Data.NodeID != n || env.Data.Kind != bootstrap.PasswordPolicyKind {
			t.Fatal("invalid accepted task", w.Code)
		}
		if id != "" && env.Data.ID != id {
			t.Fatal("duplicate operation")
		}
		id = env.Data.ID
	}
	final := state()
	if final.Original == nil || final.Original.ID != original || final.Original.Status != contracttask.StatusFailed || !bytes.Equal(final.Original.Payload, payload) || final.Latest == nil || final.Latest.ID != id {
		t.Fatal("original receipt or association lost")
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tasks WHERE node_id=?", n).Scan(&count); err != nil || count != 2 {
		t.Fatal("wrong number of tasks", count, err)
	}
}
