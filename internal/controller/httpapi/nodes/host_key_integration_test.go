package nodes_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domain "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"golang.org/x/crypto/ssh"
)

func trustRequest(t *testing.T, router http.Handler, method, path string, input any, status int) json.RawMessage {
	t.Helper()
	body, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != status {
		t.Fatalf("%s %s: status %d want %d: %s", method, path, rec.Code, status, rec.Body)
	}
	var envelope struct {
		Data  json.RawMessage `json:"data"`
		Error struct {
			Details json.RawMessage `json:"details"`
		} `json:"error"`
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.RequestID == "" {
		t.Fatal("missing request_id")
	}
	if status == 409 {
		return envelope.Error.Details
	}
	return envelope.Data
}
func trustChallenge(t *testing.T, router http.Handler, id string) domain.SSHTrustRequired {
	t.Helper()
	var challenge domain.SSHTrustRequired
	if err := json.Unmarshal(trustRequest(t, router, "POST", "/api/v1/nodes/"+id+"/test-ssh", nil, 409), &challenge); err != nil {
		t.Fatal(err)
	}
	if challenge.NodeID != id || challenge.Trusted.Version == "" || challenge.Observed.Fingerprint == "" {
		t.Fatalf("incomplete challenge: %+v", challenge)
	}
	return challenge
}
func trustInput(c domain.SSHTrustRequired) domain.ConfirmHostKeyInput {
	return domain.ConfirmHostKeyInput{ExpectedVersion: c.Trusted.Version, Endpoint: c.Observed.Endpoint, Algorithm: c.Observed.Algorithm, Fingerprint: c.Observed.Fingerprint}
}

func TestHTTPSSHTrustFirstLegacyChangedAndCAS(t *testing.T) {
	ctx := context.Background()
	db := openNodeHandlerDB(t, ctx)
	codec := credentials.NewSecretCodec(bytes.Repeat([]byte{0x41}, 32)).Value()
	controller, err := app.BuildController(app.Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: &httpNodeSSHIntegrationHTTPServer{}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.StartController(ctx, controller) })
	router := httpapi.BuildRouter(controller.Services)
	server := startHTTPNodeSSHIntegrationServer(t)
	host, portText, _ := net.SplitHostPort(server.listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	var credential credentials.CredentialView
	json.Unmarshal(trustRequest(t, router, "POST", "/api/v1/credentials", map[string]any{"name": "onboarding", "type": "password", "username": httpNodeSSHIntegrationUser, "secret": httpNodeSSHIntegrationPassword}, 200), &credential)
	if credential.ID == "" {
		t.Fatal("credential ID missing")
	}
	var saved domain.Node
	json.Unmarshal(trustRequest(t, router, "POST", "/api/v1/nodes", map[string]any{"alias": "onboarding", "host": host, "port": port, "credential": credential.ID}, 200), &saved)
	path := "/api/v1/nodes/" + saved.ID
	trustRequest(t, router, "POST", path+"/test-ssh", nil, 200)
	var firstSeen, keyBefore string
	if err := db.QueryRow(`SELECT first_seen_at, hex(public_key) FROM node_ssh_host_keys WHERE node_id=?`, saved.ID).Scan(&firstSeen, &keyBefore); err != nil {
		t.Fatal(err)
	}
	// Simulate a preserved pre-2014 row (the migration test proves the actual upgrade).
	if _, err := db.Exec(`UPDATE node_ssh_host_keys SET endpoint=NULL,confirmed=0 WHERE node_id=?`, saved.ID); err != nil {
		t.Fatal(err)
	}
	legacy := trustChallenge(t, router, saved.ID)
	if legacy.Trusted.Endpoint != nil || legacy.Trusted.Confirmed {
		t.Fatal("legacy trust silently inferred")
	}
	// Malformed input and a candidate the server does not present cannot change trust.
	for _, invalid := range []any{nil, map[string]any{"expected_version": 1}, map[string]any{"expected_version": legacy.Trusted.Version, "endpoint": legacy.Observed.Endpoint, "algorithm": legacy.Observed.Algorithm, "fingerprint": legacy.Observed.Fingerprint, "extra": true}} {
		trustRequest(t, router, "POST", path+"/ssh-host-key/confirm", invalid, 400)
	}
	wrongCandidate := trustInput(legacy)
	wrongCandidate.Fingerprint = "SHA256:expired-candidate"
	trustRequest(t, router, "POST", path+"/ssh-host-key/confirm", wrongCandidate, 409)
	authenticated := server.handshakes.Load()
	trustRequest(t, router, "POST", path+"/ssh-host-key/confirm", trustInput(legacy), 200)
	if server.handshakes.Load() != authenticated {
		t.Fatal("confirmation authenticated or ran commands")
	}
	trustRequest(t, router, "POST", path+"/test-ssh", nil, 200)
	trustRequest(t, router, "POST", path+"/ssh-host-key/confirm", trustInput(legacy), 409)
	// A different real SSH endpoint/key requires confirmation, and keeps the old row.
	_, private, _ := ed25519.GenerateKey(rand.Reader)
	signer, _ := ssh.NewSignerFromKey(private)
	second := startHTTPNodeSSHIntegrationServer(t, func(config *ssh.ServerConfig) { config.AddHostKey(signer) })
	_, secondPortText, _ := net.SplitHostPort(second.listener.Addr().String())
	secondPort, _ := strconv.Atoi(secondPortText)
	trustRequest(t, router, "PATCH", path, map[string]any{"ssh_port": secondPort}, 200)
	changed := trustChallenge(t, router, saved.ID)
	if changed.Trusted.Fingerprint == changed.Observed.Fingerprint || changed.Trusted.Confirmed {
		t.Fatal("changed trust not rejected")
	}
	var retained string
	db.QueryRow(`SELECT hex(public_key) FROM node_ssh_host_keys WHERE node_id=?`, saved.ID).Scan(&retained)
	if retained != keyBefore {
		t.Fatal("ordinary test replaced key")
	}
	trustRequest(t, router, "POST", path+"/ssh-host-key/confirm", trustInput(changed), 200)
	trustRequest(t, router, "POST", path+"/test-ssh", nil, 200)
	var after string
	db.QueryRow(`SELECT first_seen_at FROM node_ssh_host_keys WHERE node_id=?`, saved.ID).Scan(&after)
	if after != firstSeen {
		t.Fatal("first_seen_at changed")
	}
	// Actually interleave a Node address update between fresh SSH observation and CAS.
	repo := storenodes.NewRepository(db, storecore.NewTransactor(db))
	manager := sshtransport.NewConnectionManager(repo, credentials.NewAuthResolver(storecredentials.NewRepository(db, storecore.NewTransactor(db)), codec), domain.NewHostKeyProvider(repo), time.Second)
	defer manager.Close()
	gate := &trustObservationGate{manager: manager, observed: make(chan struct{}), resume: make(chan struct{})}
	services := controller.Services
	services.NodeHostKeyConfirmer = domain.NewHostKeyConfirmer(repo, gate, manager)
	gatedRouter := httpapi.BuildRouter(services)
	// Mark pending without removing the trusted endpoint/key.
	trustRequest(t, router, "PATCH", path, map[string]any{"ssh_port": port}, 200)
	trustRequest(t, router, "PATCH", path, map[string]any{"ssh_port": secondPort}, 200)
	pending := trustChallenge(t, router, saved.ID)
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		body, _ := json.Marshal(trustInput(pending))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", path+"/ssh-host-key/confirm", bytes.NewReader(body))
		gatedRouter.ServeHTTP(rec, req)
		done <- rec
	}()
	select {
	case <-gate.observed:
	case <-time.After(5 * time.Second):
		t.Fatal("observation did not arrive")
	}
	trustRequest(t, router, "PATCH", path, map[string]any{"ssh_port": port}, 200)
	before, err := repo.ReadSSHTrust(ctx, saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	close(gate.resume)
	response := <-done
	if response.Code != 409 {
		t.Fatalf("interleaved confirm status %d", response.Code)
	}
	current, err := repo.ReadSSHTrust(ctx, saved.ID)
	if err != nil || current != before {
		t.Fatal("stale confirmation mutated current trust")
	}
	t.Log("HTTP create -> encrypted SQLite -> first SSH; legacy/changed confirmation, explicit retest, stale version and actual Node-update/CAS interleaving passed")
}

type trustObservationGate struct {
	manager          *sshtransport.ConnectionManager
	observed, resume chan struct{}
}

func (g *trustObservationGate) ObserveHostKey(ctx context.Context, id string) (domain.HostKeyRecord, error) {
	record, err := g.manager.ObserveHostKey(ctx, id)
	close(g.observed)
	<-g.resume
	return record, err
}
