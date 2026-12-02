//go:build linux

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http/httptest"
	"net/netip"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"golang.org/x/crypto/ssh"
)

// An old download failure contains no user-key identity. The test retains
// the original public keys outside the Controller as an independent oracle.
func TestLegacyDownloadFailureCredentialBinding(t *testing.T) {
	ctx := t.Context()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	c.dispatcher.Start(ctx)
	t.Cleanup(func() { c.dispatcher.Shutdown(); _ = closeControllerConnectionManager(c) })
	admit := onboardingAdmission{db: db, codec: deps.SecretCodec}
	b, _, keyB, err := admit.Admit(ctx, netip.MustParseAddr("192.0.2.20"), bootstrap.OnboardingRequest{Port: 22, Alias: "test node"})
	if err != nil {
		t.Fatal(err)
	}
	a, task, keyA, err := admit.Admit(ctx, netip.MustParseAddr("192.0.2.10"), bootstrap.OnboardingRequest{Port: 22, Alias: "test node"})
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == b.ID || a.CredentialID == b.CredentialID || bytes.Equal(keyA, keyB) {
		t.Fatal("admissions must have independent node and key identities")
	}

	// Freeze the legacy input independently of any current receipt writer.
	// The outer Bootstrap result identifies A, and its remote failure has no node_id.
	raw := json.RawMessage(`{"phase":"management","initial_login":"verified","key":"saved","password":"unchanged","management":"failed","recovery":"pending","bootstrap":{"node_id":"` + a.ID + `","plan_id":"fixture-plan","outcome":"failed","failure_phase":"download","error_code":"download_failed","receipt":{"phase":"download","outcome":"failed","error_code":"download_failed"}}}`)
	tx := storecore.NewTransactor(db)
	tasks := storetasks.NewRepository(db, tx)
	if err := tasks.UpdatePayload(ctx, task.ID, raw, "management", 15); err != nil {
		t.Fatal(err)
	}
	original, err := tasks.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "management", 15)
	if err != nil {
		t.Fatal(err)
	}

	offered := make(chan []byte, 2)
	peer := startCoreFixtureSSH(t, "", func(ctx context.Context, command string, _ []byte) (string, []byte, int) {
		if command != "true" || exec.CommandContext(ctx, "true").Run() != nil {
			t.Error("unexpected or failed verification command")
			return "", nil, 1
		}
		return "", nil, 0
	}, func(config *ssh.ServerConfig) {
		config.PublicKeyCallback = func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			offered <- ssh.MarshalAuthorizedKey(key)
			return nil, errors.New("no installed user keys")
		}
	})
	router := httpapi.BuildRouter(c.Services)
	call := func(method, path string, input any, want int) []byte {
		t.Helper()
		body, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/api/v1/nodes/"+path, bytes.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s %s: HTTP %d, want %d", method, path, w.Code, want)
		}
		return w.Body.Bytes()
	}
	nodeStore := storenodes.NewRepository(db, tx)
	trust := nodes.NewHostKeyProvider(nodeStore)
	if err := trust.VerifyHostKey(ctx, a.ID, nodes.NodeEndpoint(a), peer.hostKey.Type(), peer.hostKey.Marshal()); err != nil {
		t.Fatal(err)
	}
	const host = "127.0.0.1"
	port := peer.listener.Addr().(*net.TCPAddr).Port
	call("PATCH", a.ID, map[string]any{"host": host, "ssh_port": port}, 200)
	input := func(id string) nodes.EditAuthInput {
		t.Helper()
		cred, err := c.Services.CredentialReader.GetCredential(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return nodes.EditAuthInput{Host: host, Port: port, CredentialID: id, CredentialUpdatedAt: cred.UpdatedAt, Password: installedFixturePassword}
	}
	var conflict struct {
		Error struct{ Details nodes.SSHTrustRequired }
	}
	path := a.ID + "/verify-auth"
	if err := json.Unmarshal(call("POST", path, input(a.CredentialID), 409), &conflict); err != nil {
		t.Fatal(err)
	}
	candidate := conflict.Error.Details
	fingerprint := ssh.FingerprintSHA256(peer.hostKey)
	if candidate.NodeID != a.ID || candidate.Observed.Fingerprint != fingerprint {
		t.Fatal("wrong host key candidate")
	}
	call("POST", a.ID+"/ssh-host-key/confirm", nodes.ConfirmHostKeyInput{
		ExpectedVersion: candidate.Trusted.Version, Endpoint: candidate.Observed.Endpoint,
		Algorithm: candidate.Observed.Algorithm, Fingerprint: fingerprint,
	}, 200)

	verify := func(credentialID string, wantKey []byte) {
		t.Helper()
		var response struct{ Data []nodes.EditAuthCheck }
		if err := json.Unmarshal(call("POST", path, input(credentialID), 200), &response); err != nil {
			t.Fatal(err)
		}
		want := []nodes.EditAuthCheck{{Source: "saved", Method: "publickey", Status: "rejected"}, {Source: "provided", Method: "password", Status: "verified"}}
		if !reflect.DeepEqual(response.Data, want) {
			t.Fatalf("got authentication results %+v", response.Data)
		}
		select {
		case actual := <-offered:
			if !bytes.Equal(actual, wantKey) {
				t.Fatal("peer observed a different key from the independent admission oracle")
			}
		case <-time.After(time.Second):
			t.Fatal("peer did not observe the expected key")
		}
	}
	verify(a.CredentialID, keyA)
	before, err := trust.ReadSSHTrust(ctx, a.ID)
	if err != nil || !before.Confirmed || before.CredentialID != a.CredentialID {
		t.Fatal("missing confirmed original binding", err)
	}
	// Both keys still have a single current Node after these ordinary edits.
	call("PATCH", b.ID, map[string]string{"credential_id": a.CredentialID}, 200)
	call("PATCH", a.ID, map[string]string{"credential_id": b.CredentialID}, 200)
	after, err := trust.ReadSSHTrust(ctx, a.ID)
	wantTrust := before
	wantTrust.CredentialID = b.CredentialID
	if err != nil || after != wantTrust {
		t.Fatal("unexpected trust after credential swap", err)
	}
	verify(b.CredentialID, keyB)
	policy := call("GET", a.ID+"/onboarding/password-policy", nil, 200)
	if !strings.Contains(string(policy), "缺少首次接入时的凭据 ID 或 SSH 公钥指纹") {
		t.Fatal("legacy key gap missing from management state")
	}
	beforeReject := credentialProofSnapshot(t, db)
	response := call("POST", a.ID+"/onboarding/download-recovery", map[string]any{"after_task_id": task.ID, "password": installedFixturePassword}, 409)
	if !strings.Contains(string(response), "缺少首次接入") || !reflect.DeepEqual(beforeReject, credentialProofSnapshot(t, db)) {
		t.Fatal("legacy operation was admitted or reason lost")
	}
	preserved, err := tasks.Get(ctx, task.ID)
	if err != nil || !reflect.DeepEqual(original, preserved) {
		t.Fatal("original Task changed", err)
	}
	t.Log("peer observed original A, then original B; both saved keys rejected, current password verified twice; host trust/version and full legacy Task preserved")
}
