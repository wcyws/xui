package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"golang.org/x/crypto/ssh"
)

type credentialProofInput struct {
	Literal         string `json:"literal"`
	SecretKeyBase64 string `json:"secret_key_base64"`
	RunDir          string `json:"run_dir"`
}

// TestCredentialInvalidationProduction uses original HTTP PATCH, migrated
// SQLite/AES codec, Build/StartController and the same manager's normal Run.
// Only the remote SSH service and unrelated pre-existing business state are
// fixtures. No SSHTest, manual eviction, replacement pool, compile or Push runs.
func TestCredentialInvalidationProduction(t *testing.T) {
	input, key := credentialProofLoad(t)
	dir := input.RunDir
	write := func(name string, value any) { credentialProofWrite(t, filepath.Join(dir, name), value) }
	write("input.json", input)
	write("oracle.json", map[string]any{
		"chain":               "Build/StartController HTTP PATCH -> committed SQLite -> synchronous List -> original shared CloseConnection -> normal Run",
		"prewarm_auth_counts": []int{1, 1, 1}, "first_rotation_auth_counts": []int{2, 2, 1},
		"final_auth_counts": []int{4, 3, 1}, "late_dial": "CONFLICT/publish, no remote command, old dial closed",
		"allowed_sql_changes": "target credential name/kind/username/encrypted_secret/updated_at only; exact id/created_at and all other table/schema bytes remain",
		"fixtures":            "controlled real SSH protocol endpoint; independent business state arranged before oracle; applied marker is preservation input, not remote Apply evidence",
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	db, err := OpenControllerDB(ctx, ControllerConfig{DatabasePath: filepath.Join(dir, "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := os.Chmod(filepath.Join(dir, "controller.db"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	codec := credentials.NewSecretCodec(key)
	if codec.IsErr() {
		t.Fatal(codec.Err())
	}
	for i := range key {
		key[i] = 0
	}
	httpServer := &credentialProofHTTP{ready: make(chan *httptest.Server, 1)}
	controller, err := BuildController(Dependencies{DB: db, SecretCodec: codec.Value(), SPA: http.NotFoundHandler(), HTTPServer: httpServer})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeControllerConnectionManager(controller) })
	target, err := controller.Services.CredentialCreator.CreateCredential(ctx, credentials.CreateCredentialInput{Name: input.Literal + "-target", Type: credentials.CredentialKindPassword, Username: "proof-user", Secret: []byte(input.Literal + "-old")})
	if err != nil {
		t.Fatal(err)
	}
	other, err := controller.Services.CredentialCreator.CreateCredential(ctx, credentials.CreateCredentialInput{Name: input.Literal + "-other", Type: credentials.CredentialKindPassword, Username: "proof-user", Secret: []byte(input.Literal + "-other-secret")})
	if err != nil {
		t.Fatal(err)
	}
	servers := []*credentialProofSSH{credentialProofStartSSH(t, input.Literal+"-old", "old"), credentialProofStartSSH(t, input.Literal+"-old", "old"), credentialProofStartSSH(t, input.Literal+"-other-secret", "other")}
	ids := make([]string, 3)
	for i, s := range servers {
		credentialID := target.ID
		if i == 2 {
			credentialID = other.ID
		}
		node, err := controller.Services.NodeCreator.CreateNode(ctx, nodes.CreateNodeInput{Alias: input.Literal + "-node-" + strconv.Itoa(i), Host: "127.0.0.1", Port: s.listener.Addr().(*net.TCPAddr).Port, Credential: credentialID})
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = node.ID
	}
	credentialProofSeedIndependent(t, db, ids[0], input.Literal)
	done := make(chan error, 1)
	go func() { done <- StartController(ctx, controller) }()
	server := <-httpServer.ready
	stopped := false
	t.Cleanup(func() {
		if !stopped {
			cancel()
			<-done
		}
	})
	run := func(i int, want string) {
		t.Helper()
		result, err := controller.connectionManager.Run(ctx, ids[i], "proof-read", nil)
		if err != nil || result.ExitCode != 0 || string(result.Stdout) != want {
			t.Fatal("normal shared Run did not receive expected authenticated marker", err)
		}
	}
	metrics := func() [][3]int {
		out := make([][3]int, 3)
		for i, s := range servers {
			out[i] = s.metrics()
		}
		return out
	}
	assertAuth := func(want []int) {
		t.Helper()
		for i, s := range servers {
			if s.metrics()[0] != want[i] {
				t.Fatal("unexpected authenticated connection count", metrics())
			}
		}
	}
	for i := range servers {
		want := "old"
		if i == 2 {
			want = "other"
		}
		run(i, want)
		run(i, want)
	}
	assertAuth([]int{1, 1, 1})
	before := credentialProofSnapshot(t, db)
	write("before.json", before)
	stages := map[string]any{"prewarm": metrics()}
	patch := func(body any, status int) map[string]json.RawMessage {
		t.Helper()
		raw, _ := json.Marshal(body)
		req, err := http.NewRequest(http.MethodPatch, server.URL+"/api/v1/credentials/"+target.ID, bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		response, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != status {
			t.Fatal("PATCH status", response.StatusCode)
		}
		if bytes.Contains(data, []byte(input.Literal+"-old")) || bytes.Contains(data, []byte(input.Literal+"-new")) || bytes.Contains(data, []byte("proof-user")) {
			t.Fatal("HTTP exposed credential material")
		}
		var envelope struct {
			OK        bool                       `json:"ok"`
			RequestID string                     `json:"request_id"`
			Data      map[string]json.RawMessage `json:"data"`
			Error     struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(data, &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.RequestID == "" {
			t.Fatal("request_id missing")
		}
		if status == 200 {
			if !envelope.OK || len(envelope.Data) != 4 {
				t.Fatal("original four-field safe view changed")
			}
			for _, field := range []string{"id", "name", "type", "updated_at"} {
				if _, ok := envelope.Data[field]; !ok {
					t.Fatal("view field missing")
				}
			}
			var got credentials.CredentialView
			viewRaw, _ := json.Marshal(envelope.Data)
			if err := json.Unmarshal(viewRaw, &got); err != nil {
				t.Fatal(err)
			}
			persisted, err := controller.Services.CredentialReader.GetCredential(ctx, target.ID)
			if err != nil || got != persisted {
				t.Fatal("view differs from exact committed projection", err)
			}
		} else if envelope.OK || len(envelope.Data) != 0 || envelope.Error.Code != "INTERNAL_ERROR" {
			t.Fatal("save failure envelope changed")
		}
		write("http-"+strconv.Itoa(len(stages))+".json", json.RawMessage(data))
		return envelope.Data
	}
	preserve := func(stage string, allow bool) {
		t.Helper()
		after := credentialProofSnapshot(t, db)
		credentialProofPreserved(t, before, after, target.ID, allow)
		write(stage+"-snapshot.json", after)
	}
	patch(map[string]any{"name": input.Literal + "-renamed", "type": "password", "username": "proof-user", "secret": nil}, 200)
	for i := 0; i < 2; i++ {
		run(i, "old")
	}
	assertAuth([]int{1, 1, 1})
	preserve("name-only", true)
	stages["name-only"] = metrics()
	// Real SQLite abort, not a failing repository mock. The trigger is removed
	// before schema comparison; no updated credential result is pre-arranged.
	failureBefore := credentialProofSnapshot(t, db)
	if _, err := db.Exec(`CREATE TRIGGER proof_reject_credential BEFORE UPDATE ON ssh_credentials BEGIN SELECT RAISE(ABORT, 'proof save rejected'); END`); err != nil {
		t.Fatal(err)
	}
	patch(map[string]any{"secret": input.Literal + "-new"}, 500)
	if _, err := db.Exec(`DROP TRIGGER proof_reject_credential`); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(failureBefore, credentialProofSnapshot(t, db)) {
		t.Fatal("failed SQLite save changed state")
	}
	for i := 0; i < 2; i++ {
		run(i, "old")
	}
	assertAuth([]int{1, 1, 1})
	stages["save-failure"] = metrics()
	for i := 0; i < 2; i++ {
		servers[i].setAuth(input.Literal+"-new", "new")
	}
	patch(map[string]any{"secret": input.Literal + "-new"}, 200)
	for i := 0; i < 2; i++ {
		credentialProofWait(t, func() bool { return servers[i].metrics()[1] == 1 })
		run(i, "new")
	}
	run(2, "other")
	assertAuth([]int{2, 2, 1})
	preserve("rotation", true)
	stages["rotation"] = metrics()
	// Explicitly saving the same text still invalidates without decrypt-to-compare.
	patch(map[string]any{"secret": input.Literal + "-new"}, 200)
	for i := 0; i < 2; i++ {
		credentialProofWait(t, func() bool { return servers[i].metrics()[1] == 2 })
	}
	entered, release := servers[0].gateNextAuth()
	var releaseOnce sync.Once
	releaseDial := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseDial()
	late := make(chan error, 1)
	go func() { _, err := controller.connectionManager.Run(ctx, ids[0], "proof-read", nil); late <- err }()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("late dial did not enter real authentication")
	}
	commandBefore := servers[0].metrics()[2]
	// Node 0 has no cached connection: this HTTP event must still increment the
	// original manager generation and reject the already-authenticating old dial.
	patch(map[string]any{"secret": input.Literal + "-newer"}, 200)
	for i := 0; i < 2; i++ {
		servers[i].setAuth(input.Literal+"-newer", "newer")
	}
	releaseDial()
	select {
	case err := <-late:
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) || domainErr.Code != derrors.CodeConflict {
			t.Fatal("late dial did not reach generation publish rejection", err)
		}
		found := false
		for _, kv := range domainErr.Context {
			if kv.Key == "phase" && kv.Value == "publish" {
				found = true
			}
		}
		if !found {
			t.Fatal("late rejection was not publish generation boundary")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("late dial did not finish")
	}
	credentialProofWait(t, func() bool { return servers[0].metrics()[1] == 3 })
	if servers[0].metrics()[2] != commandBefore {
		t.Fatal("invalidated late dial executed command")
	}
	for i := 0; i < 2; i++ {
		run(i, "newer")
	}
	run(2, "other")
	assertAuth([]int{4, 3, 1})
	preserve("late-generation", true)
	stages["late-generation"] = metrics()
	controller.unbindCredentialInvalidation()
	patch(map[string]any{"secret": input.Literal + "-detached"}, 200)
	for i := 0; i < 2; i++ {
		run(i, "newer")
	}
	run(2, "other")
	assertAuth([]int{4, 3, 1})
	preserve("detached", true)
	stages["detached"] = metrics()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Controller did not drain")
	}
	stopped = true
	// Post-exit update uses an independent live request context and committed
	// persistence, but the old source is detached and must not query Nodes.
	auth := []byte(input.Literal + "-after-exit")
	if _, err := controller.Services.CredentialUpdater.UpdateCredential(context.Background(), target.ID, credentials.CredentialUpdatePatch{Secret: &auth}); err != nil {
		t.Fatal("post-exit standalone save", err)
	}
	if _, err := controller.connectionManager.GetConnection(context.Background(), ids[0]); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatal("pool remained open after Controller exit", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatal("Controller incorrectly closed caller DB")
	}
	preserve("after-exit", true)
	for _, s := range servers {
		s.stop()
	}
	write("result.json", map[string]any{"stages": stages, "node_ids": ids, "credential_id": target.ID, "table_count": len(before) - 1, "state_preserved": true, "late_dial_publish_rejected": true, "http_drained": true, "ssh_stopped": true, "controller_pool_closed": true, "caller_db_open": true})
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	t.Log("original PATCH/SQLite/real SSH: both shared-credential Nodes reauthenticate; other Node caches; name-only/null/same fields and real failed save preserve cache; event rejects late dial; complete persisted state/schema preserved; detach/shutdown verified")
}

func credentialProofLoad(t *testing.T) (credentialProofInput, []byte) {
	t.Helper()
	var input credentialProofInput
	if path := os.Getenv("XUI_CREDENTIAL_INVALIDATION_TEST_INPUT"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &input); err != nil {
			t.Fatal(err)
		}
	} else {
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			t.Fatal(err)
		}
		input = credentialProofInput{Literal: "fixture-" + strconv.FormatInt(time.Now().UnixNano(), 10), SecretKeyBase64: base64.StdEncoding.EncodeToString(key), RunDir: t.TempDir()}
	}
	key, err := base64.StdEncoding.Strict().DecodeString(input.SecretKeyBase64)
	if err != nil || len(key) != 32 || input.Literal == "" || input.RunDir == "" {
		t.Fatal("proof input requires literal/fresh32-byte key/run_dir")
	}
	if err := os.MkdirAll(input.RunDir, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(input.RunDir, "controller.db")); !os.IsNotExist(err) {
		t.Fatal("proof requires fresh run_dir database")
	}
	return input, key
}
func credentialProofWrite(t *testing.T, path string, value any) {
	t.Helper()
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
}
func credentialProofWait(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for !ready() {
		select {
		case <-deadline:
			t.Fatal("SSH observation timeout")
		case <-ticker.C:
		}
	}
}

type credentialProofHTTP struct{ ready chan *httptest.Server }

func (s *credentialProofHTTP) Start(ctx context.Context, h http.Handler) error {
	server := httptest.NewServer(h)
	s.ready <- server
	<-ctx.Done()
	server.Close()
	return nil
}

type credentialProofSSH struct {
	listener                        net.Listener
	config                          *ssh.ServerConfig
	mu                              sync.Mutex
	conns                           []net.Conn
	password, marker                string
	authenticated, closed, commands int
	gateEntered, gateRelease        chan struct{}
	wg                              sync.WaitGroup
	once                            sync.Once
}

func credentialProofStartSSH(t *testing.T, password, marker string) *credentialProofSSH {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &credentialProofSSH{listener: listener, password: password, marker: marker}
	s.config = &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		s.mu.Lock()
		valid := meta.User() == "proof-user" && string(password) == s.password
		marker := s.marker
		entered, release := s.gateEntered, s.gateRelease
		s.gateEntered = nil
		s.gateRelease = nil
		s.mu.Unlock()
		if !valid {
			return nil, errors.New("authentication rejected")
		}
		if entered != nil {
			close(entered)
			<-release
		}
		return &ssh.Permissions{Extensions: map[string]string{"marker": marker}}, nil
	}}
	s.config.AddHostKey(signer)
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.conns = append(s.conns, conn)
			s.mu.Unlock()
			s.wg.Add(1)
			go func() { defer s.wg.Done(); s.serve(conn) }()
		}
	}()
	t.Cleanup(s.stop)
	return s
}
func (s *credentialProofSSH) setAuth(password, marker string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.password = password
	s.marker = marker
}
func (s *credentialProofSSH) metrics() [3]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return [3]int{s.authenticated, s.closed, s.commands}
}
func (s *credentialProofSSH) gateNextAuth() (chan struct{}, chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gateEntered = make(chan struct{})
	s.gateRelease = make(chan struct{})
	return s.gateEntered, s.gateRelease
}
func (s *credentialProofSSH) stop() {
	s.once.Do(func() {
		_ = s.listener.Close()
		s.mu.Lock()
		for _, c := range s.conns {
			_ = c.Close()
		}
		s.mu.Unlock()
		s.wg.Wait()
	})
}
func (s *credentialProofSSH) serve(raw net.Conn) {
	defer raw.Close()
	conn, channels, requests, err := ssh.NewServerConn(raw, s.config)
	if err != nil {
		return
	}
	s.mu.Lock()
	s.authenticated++
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.closed++; s.mu.Unlock() }()
	go ssh.DiscardRequests(requests)
	for next := range channels {
		if next.ChannelType() != "session" {
			_ = next.Reject(ssh.UnknownChannelType, "session required")
			continue
		}
		channel, reqs, err := next.Accept()
		if err != nil {
			continue
		}
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer channel.Close()
			for req := range reqs {
				var payload struct{ Command string }
				if req.Type != "exec" || ssh.Unmarshal(req.Payload, &payload) != nil || payload.Command != "proof-read" {
					_ = req.Reply(false, nil)
					continue
				}
				s.mu.Lock()
				s.commands++
				s.mu.Unlock()
				_ = req.Reply(true, nil)
				_, _ = channel.Write([]byte(conn.Permissions.Extensions["marker"]))
				_, _ = channel.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{0}))
				return
			}
		}()
	}
}

// Snapshot all persisted tables and complete schema, including ciphertext/key
// bytes. This reuses the existing all-table fixture snapshot implementation.
func credentialProofSnapshot(t *testing.T, db *sql.DB) map[string][]string {
	t.Helper()
	snapshot := clientDeleteDatabaseSnapshot(t, db, true)
	rows, err := db.Query(`SELECT type,name,tbl_name,sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY type,name`)
	if err != nil {
		t.Fatal(err)
	}
	schema := []string{}
	for rows.Next() {
		var typ, name, table string
		var sqlText sql.NullString
		if err := rows.Scan(&typ, &name, &table, &sqlText); err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal([]any{typ, name, table, sqlText})
		schema = append(schema, string(encoded))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	snapshot["@schema"] = schema
	return snapshot
}
func credentialProofPreserved(t *testing.T, before, after map[string][]string, target string, allow bool) {
	t.Helper()
	normalize := func(snapshot map[string][]string) map[string][]string {
		out := make(map[string][]string, len(snapshot))
		for table, rows := range snapshot {
			out[table] = append([]string{}, rows...)
			if table != "ssh_credentials" || !allow {
				continue
			}
			for i, row := range out[table] {
				var v []any
				if err := json.Unmarshal([]byte(row), &v); err != nil {
					t.Fatal(err)
				}
				if v[0] == target {
					for _, column := range []int{1, 2, 3, 4, 6} {
						v[column] = "allowed mutable"
					}
					raw, _ := json.Marshal(v)
					out[table][i] = string(raw)
				}
			}
		}
		return out
	}
	if !reflect.DeepEqual(normalize(before), normalize(after)) {
		t.Fatal("credential PATCH changed unrelated persisted table/schema or immutable fields")
	}
}

// Arrange meaningful unrelated persisted inputs without running their business
// workflows. Frozen revision/applied are preservation fixtures, not Compile/Apply.
func credentialProofSeedIndependent(t *testing.T, db *sql.DB, nodeID, literal string) {
	t.Helper()
	ctx := context.Background()
	tx := storecore.NewTransactor(db)
	clients := storeclients.NewRepository(db, tx)
	revisions := storedrafts.NewRepository(db, tx)
	clientID := literal + "-client"
	client, err := clients.Create(ctx, domainclients.GlobalClient{ID: clientID, Name: literal + "-client", Email: "proof@example.test", VLESSUUID: "11111111-1111-4111-8111-111111111111", HY2Auth: literal + "-hy2", XrayUserStatIdentity: literal + "-stat"})
	if err != nil {
		t.Fatal(err)
	}
	binding, err := clients.UpsertBinding(ctx, domainclients.NodeClientBinding{NodeID: nodeID, ClientID: clientID, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	draft, err := revisions.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	draft.Document = draftCompileDocument()
	draft, err = revisions.Save(ctx, draft)
	if err != nil {
		t.Fatal(err)
	}
	frozen := drafts.FrozenCompilation{Draft: draft, Bindings: []domainclients.NodeClientBinding{binding}, Clients: []domainclients.GlobalClient{client}, Compiled: compiler.CompiledNode{NodeID: nodeID, JSON: []byte(`{"fixture":"pre-existing compiled revision"}`)}}
	revision, err := revisions.CreateRevision(ctx, drafts.NodeRevision{RevisionID: literal + "-revision", Frozen: frozen})
	if err != nil {
		t.Fatal(err)
	}
	if err := revisions.SetAppliedRevision(ctx, nodeID, revision.RevisionID); err != nil {
		t.Fatal(err)
	}
	if _, err := storetraffic.NewContributionRepository(db).IngestClientContributions(ctx, contracttraffic.TrafficContributionSnapshot{NodeID: nodeID, Source: "persisted_node_counters", Clients: []contracttraffic.DirectionalTrafficObservation{{ScopeID: clientID, UplinkTotal: 371, DownlinkTotal: 593, UpdatedAt: time.Date(2026, 10, 10, 0, 0, 0, 1, time.UTC)}}}); err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO node_quota_policies(node_id,quota_bytes,mode) VALUES(?,123456,'sum_in_out')`, []any{nodeID}},
		{`INSERT INTO client_quota_policies(client_id,quota_bytes,enabled,expires_at) VALUES(?,654321,1,'2027-01-01T00:00:00Z')`, []any{clientID}},
		{`UPDATE client_traffic_usage SET cycle_uplink=31,cycle_downlink=59 WHERE client_id=?`, []any{clientID}},
		{`INSERT INTO tasks(id,kind,node_id,payload,status,phase,progress,created_at,updated_at) VALUES(?, 'retained_fixture', ?, '{"receipt":"old-unknown"}', 'failed','unknown',47,'2026-10-10T00:00:00Z','2026-10-10T01:00:00Z')`, []any{literal + "-task", nodeID}},
		{`INSERT INTO node_snapshots(node_id,state,observed_at) VALUES(?,'ready','2026-10-10T01:00:00Z')`, []any{nodeID}},
		{`INSERT INTO templates(id,name,payload,created_at,updated_at) VALUES(?,?,?,'2026-10-10T00:00:00Z','2026-10-10T01:00:00Z')`, []any{literal + "-template", literal + "-template", []byte(`{"kind":"inbound","id":"retained-template","port":12345}`)}},
	} {
		if _, err := db.Exec(item.sql, item.args...); err != nil {
			t.Fatal(err)
		}
	}
}
