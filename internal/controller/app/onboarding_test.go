package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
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
	if _, err = ssh.ParsePrivateKey(auth.PrivateKey); err != nil {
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
