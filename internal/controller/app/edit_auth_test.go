//go:build linux

package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

func TestEditAuthExistingNode(t *testing.T) {
	ctx := context.Background()
	pub, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	clientKey, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	privatePEM, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		t.Fatal(err)
	}
	const password = "fixture-2324"
	var keys, passwords atomic.Int32
	var denyKey atomic.Bool
	execute := func(ctx context.Context, cmd string, _ []byte) (string, []byte, int) {
		switch cmd {
		case "true", "uname", "cat /etc/os-release":
			parts := strings.Fields(cmd)
			output, err := exec.CommandContext(ctx, parts[0], parts[1:]...).Output()
			if err == nil {
				return string(output), nil, 0
			}
		}
		t.Errorf("unexpected or failed command %q", cmd)
		return "", nil, 1
	}
	configure := func(config *ssh.ServerConfig) {
		config.PasswordCallback = func(meta ssh.ConnMetadata, supplied []byte) (*ssh.Permissions, error) {
			passwords.Add(1)
			if meta.User() == "edit-user" && string(supplied) == password {
				return nil, nil
			}
			return nil, errors.New("denied")
		}
		config.PublicKeyCallback = func(meta ssh.ConnMetadata, supplied ssh.PublicKey) (*ssh.Permissions, error) {
			keys.Add(1)
			if !denyKey.Load() && meta.User() == "edit-user" && bytes.Equal(supplied.Marshal(), clientKey.Marshal()) {
				return nil, nil
			}
			return nil, errors.New("denied")
		}
	}
	peer := startCoreFixtureSSH(t, "", execute, configure)
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = closeControllerConnectionManager(controller) })
	credential, err := controller.Services.CredentialCreator.CreateCredential(ctx, credentials.CreateCredentialInput{Name: "edit key", Username: "edit-user", Type: credentials.CredentialKindPrivateKey, Secret: pem.EncodeToMemory(privatePEM)})
	if err != nil {
		t.Fatal(err)
	}
	port := peer.listener.Addr().(*net.TCPAddr).Port
	node, err := controller.Services.NodeCreator.CreateNode(ctx, nodes.CreateNodeInput{Alias: "编辑验证", Host: "127.0.0.1", Port: port, Credential: credential.ID})
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(controller.Services)
	path := "/api/v1/nodes/" + node.ID
	call := func(method, suffix string, input any, want int) []byte {
		t.Helper()
		var body []byte
		if input != nil {
			body, err = json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, path+suffix, bytes.NewReader(body)))
		if w.Code != want || strings.Contains(w.Body.String(), password) {
			t.Fatalf("%s: unexpected or unsafe response (%d)", suffix, w.Code)
		}
		return w.Body.Bytes()
	}
	call("POST", "/test-ssh", nil, 200)
	fingerprint := ssh.FingerprintSHA256(peer.hostKey)
	input := nodes.EditAuthInput{Host: "localhost", Port: port, CredentialID: credential.ID, CredentialUpdatedAt: credential.UpdatedAt, Password: password}
	call("PATCH", "", map[string]string{"host": input.Host}, 200)
	before := keys.Load()
	var conflict struct {
		Error struct{ Details nodes.SSHTrustRequired }
	}
	if err := json.Unmarshal(call("POST", "/verify-auth", input, 409), &conflict); err != nil {
		t.Fatal(err)
	}
	candidate := conflict.Error.Details
	if candidate.NodeID != node.ID || candidate.Observed.Fingerprint != fingerprint || candidate.Trusted.Version == "" {
		t.Fatal("wrong trust challenge")
	}
	call("POST", "/ssh-host-key/confirm", nodes.ConfirmHostKeyInput{ExpectedVersion: candidate.Trusted.Version, Endpoint: candidate.Observed.Endpoint, Algorithm: candidate.Observed.Algorithm, Fingerprint: fingerprint}, 200)
	if keys.Load() != before || passwords.Load() != 0 {
		t.Fatal("trust observation or confirmation attempted user authentication")
	}
	stored := credentialProofSnapshot(t, db)
	check := func(wantKey, wantPassword string) {
		t.Helper()
		var reply struct{ Data []nodes.EditAuthCheck }
		if err := json.Unmarshal(call("POST", "/verify-auth", input, 200), &reply); err != nil {
			t.Fatal(err)
		}
		want := []nodes.EditAuthCheck{{Source: "saved", Method: "publickey", Status: wantKey}}
		if wantPassword != "" {
			want = append(want, nodes.EditAuthCheck{Source: "provided", Method: "password", Status: wantPassword})
		}
		if !reflect.DeepEqual(want, reply.Data) {
			t.Fatalf("method results %#v, want %#v", reply.Data, want)
		}
	}
	calls := [2]int32{keys.Load(), passwords.Load()}
	stale := input
	stale.CredentialUpdatedAt = stale.CredentialUpdatedAt.Add(-time.Second)
	call("POST", "/verify-auth", stale, 409)
	stale = input
	stale.Host = "127.0.0.1"
	call("POST", "/verify-auth", stale, 409)
	if keys.Load() != calls[0] || passwords.Load() != calls[1] {
		t.Fatal("stale input reached authentication")
	}
	check("verified", "verified")
	denyKey.Store(true)
	check("rejected", "verified")
	denyKey.Store(false)
	input.Password = "wrong"
	check("verified", "rejected")
	input.Password = ""
	check("verified", "")
	if !reflect.DeepEqual(stored, credentialProofSnapshot(t, db)) {
		t.Fatal("authentication changed persisted state")
	}

	if module := os.Getenv("XUI_EDIT_AUTH_PLAYWRIGHT"); module != "" {
		dist, err := filepath.Abs("../../../web/dist")
		if err != nil {
			t.Fatal(err)
		}
		controller.Services.SPA = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/nodes" {
				http.ServeFile(w, r, filepath.Join(dist, "index.html"))
				return
			}
			http.FileServer(http.Dir(dist)).ServeHTTP(w, r)
		})
		server := httptest.NewServer(httpapi.BuildRouter(controller.Services))
		defer server.Close()
		browser := exec.Command("node", "../../../web/tests/node-edit-auth.browser.mjs", server.URL, module, node.ID, password, fingerprint)
		if output, err := browser.CombinedOutput(); err != nil {
			t.Fatalf("browser: %v\n%s", err, output)
		}
		t.Log("Chromium verified PATCH, trust confirmation, explicit retest, independent key and password results")
	}

	// A key-only peer mirrors a managed host with password login disabled.
	keyOnly := startCoreFixtureSSH(t, "", execute, configure, func(c *ssh.ServerConfig) { c.PasswordCallback = nil })
	input.Host = "localhost"
	input.Port = keyOnly.listener.Addr().(*net.TCPAddr).Port
	input.Password = password
	call("PATCH", "", map[string]any{"host": input.Host, "ssh_port": input.Port}, 200)
	if err := json.Unmarshal(call("POST", "/verify-auth", input, 409), &conflict); err != nil {
		t.Fatal(err)
	}
	candidate = conflict.Error.Details
	if candidate.Observed.Fingerprint != ssh.FingerprintSHA256(keyOnly.hostKey) {
		t.Fatal("key-only peer fingerprint mismatch")
	}
	call("POST", "/ssh-host-key/confirm", nodes.ConfirmHostKeyInput{ExpectedVersion: candidate.Trusted.Version, Endpoint: candidate.Observed.Endpoint, Algorithm: candidate.Observed.Algorithm, Fingerprint: candidate.Observed.Fingerprint}, 200)
	check("verified", "not_offered")
	keyOnly.close()
	check("unreachable", "unreachable")
}
