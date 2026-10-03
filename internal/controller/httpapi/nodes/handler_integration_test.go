package nodes_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	httpnodes "github.com/wcyws/xui/internal/controller/httpapi/nodes"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"golang.org/x/crypto/ssh"
)

func TestHandleCreateNodeRealC03F01ServiceChain(t *testing.T) {
	ctx := context.Background()
	db := openNodeHandlerDB(t, ctx)
	credentialRepository := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	credential := controllercredentials.SSHCredential{
		ID:              "http-node-create-credential",
		Name:            "http-node-create-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-ciphertext"),
	}
	if _, err := credentialRepository.Create(ctx, credential); err != nil {
		t.Fatalf("credential Repository.Create() error = %v", err)
	}

	creator := controllernodes.NewNodeCreator(storenodes.NewRepository(db, storecore.NewTransactor(db)))
	h := httpnodes.NewCreateHandler(creator)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes",
		strings.NewReader(`{"alias":"http-node","host":"http-node.example","port":2222,"credential":"http-node-create-credential"}`),
	)
	rec := httptest.NewRecorder()

	if err := h.HandleCreateNode(rec, req); err != nil {
		t.Fatalf("HandleCreateNode() error = %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var envelope struct {
		OK   bool                 `json:"ok"`
		Data controllernodes.Node `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, rec.Body.String())
	}
	if !envelope.OK {
		t.Fatalf("success envelope = %#v, want ok", envelope)
	}
	if envelope.Data.ID == "" || envelope.Data.Alias != "http-node" || envelope.Data.Host != "http-node.example" || envelope.Data.SSHPort != 2222 || envelope.Data.CredentialID != credential.ID {
		t.Fatalf("response Node = %#v, want persisted C03-F01 fields", envelope.Data)
	}
	if envelope.Data.CreatedAt.IsZero() || !envelope.Data.CreatedAt.Equal(envelope.Data.UpdatedAt) || envelope.Data.CreatedAt.Location() != time.UTC {
		t.Fatalf("response timestamps = %#v/%#v, want one UTC timestamp", envelope.Data.CreatedAt, envelope.Data.UpdatedAt)
	}
}

func TestHandleListNodesRealBuildControllerSQLiteReflectsDynamicRows(t *testing.T) {
	ctx := context.Background()
	db := openNodeHandlerDB(t, ctx)
	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x64}, 32))
	if codecResult.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codecResult.Err())
	}
	controller, err := app.BuildController(app.Dependencies{
		DB:          db,
		SecretCodec: codecResult.Value(),
		SPA:         http.NotFoundHandler(),
		HTTPServer:  &httpNodeSSHIntegrationHTTPServer{},
	})
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}

	createdCredential, err := controller.Services.CredentialCreator.CreateCredential(ctx, controllercredentials.CreateCredentialInput{
		Name:     "http-node-list-credential",
		Type:     controllercredentials.CredentialKindPassword,
		Username: "root",
		Secret:   []byte("http-node-list-secret"),
	})
	if err != nil {
		t.Fatalf("CredentialCreator.CreateCredential() error = %v", err)
	}
	var credentialID string
	if err := db.QueryRowContext(ctx, "SELECT id FROM ssh_credentials WHERE name = ?", createdCredential.Name).Scan(&credentialID); err != nil {
		t.Fatalf("query credential ID: %v", err)
	}

	createNode := func(alias string) controllernodes.Node {
		t.Helper()
		created, createErr := controller.Services.NodeCreator.CreateNode(ctx, controllernodes.CreateNodeInput{
			Alias:      alias,
			Host:       alias + ".example",
			Port:       22,
			Credential: credentialID,
		})
		if createErr != nil {
			t.Fatalf("NodeCreator.CreateNode(%q) error = %v", alias, createErr)
		}
		return created
	}

	first := createNode("http-node-list-first")
	router := httpapi.BuildRouter(controller.Services)
	listNodes := func() []httpnodes.NodeSummaryResponse {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes?alias=ignored", panicRequestBody{})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("list status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
		}
		var envelope struct {
			OK   bool                            `json:"ok"`
			Data []httpnodes.NodeSummaryResponse `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("decode list envelope: %v; body=%s", err, rec.Body.String())
		}
		if !envelope.OK || envelope.Data == nil {
			t.Fatalf("list envelope = %#v, want ok=true with non-nil data", envelope)
		}
		return envelope.Data
	}

	got := listNodes()
	if len(got) != 1 || got[0].ID != first.ID || got[0].Alias != first.Alias {
		t.Fatalf("initial list = %#v, want only first persisted node %#v", got, first)
	}

	second := createNode("http-node-list-second")
	got = listNodes()
	if len(got) != 2 {
		t.Fatalf("dynamic list = %#v, want two persisted nodes", got)
	}
	wantIDs := []string{first.ID, second.ID}
	sort.Strings(wantIDs)
	if got[0].ID != wantIDs[0] || got[1].ID != wantIDs[1] {
		t.Fatalf("list IDs = [%q %q], want provider ID order [%q %q]", got[0].ID, got[1].ID, wantIDs[0], wantIDs[1])
	}
	byID := map[string]httpnodes.NodeSummaryResponse{got[0].ID: got[0], got[1].ID: got[1]}
	for _, want := range []controllernodes.Node{first, second} {
		listed, ok := byID[want.ID]
		if !ok {
			t.Fatalf("list omitted persisted node %q: %#v", want.ID, got)
		}
		if listed.Alias != want.Alias || listed.Host != want.Host || listed.SSHPort != want.SSHPort || listed.CredentialID != want.CredentialID || !listed.CreatedAt.Equal(want.CreatedAt) || !listed.UpdatedAt.Equal(want.UpdatedAt) {
			t.Fatalf("listed node = %#v, want persisted node %#v", listed, want)
		}
	}
}

func TestHandleUpdateNodeRealC03F02SQLiteProductionChain(t *testing.T) {
	ctx := context.Background()
	db := openNodeHandlerDB(t, ctx)
	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x65}, 32))
	if codecResult.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codecResult.Err())
	}
	controller, err := app.BuildController(app.Dependencies{
		DB:          db,
		SecretCodec: codecResult.Value(),
		SPA:         http.NotFoundHandler(),
		HTTPServer:  &httpNodeSSHIntegrationHTTPServer{},
	})
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}

	createdCredential, err := controller.Services.CredentialCreator.CreateCredential(ctx, controllercredentials.CreateCredentialInput{
		Name:     "http-node-update-credential",
		Type:     controllercredentials.CredentialKindPassword,
		Username: "root",
		Secret:   []byte("http-node-update-secret"),
	})
	if err != nil {
		t.Fatalf("CredentialCreator.CreateCredential() error = %v", err)
	}
	var credentialID string
	if err := db.QueryRowContext(ctx, "SELECT id FROM ssh_credentials WHERE name = ?", createdCredential.Name).Scan(&credentialID); err != nil {
		t.Fatalf("query credential ID: %v", err)
	}

	createdNode, err := controller.Services.NodeCreator.CreateNode(ctx, controllernodes.CreateNodeInput{
		Alias:      "http-node-update-before",
		Host:       "http-node-update.example",
		Port:       2222,
		Credential: credentialID,
	})
	if err != nil {
		t.Fatalf("NodeCreator.CreateNode() error = %v", err)
	}

	router := httpapi.BuildRouter(controller.Services)
	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/nodes/"+createdNode.ID,
		strings.NewReader(`{"alias":"http-node-update-after"}`),
	)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var envelope struct {
		OK   bool                 `json:"ok"`
		Data controllernodes.Node `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode update response: %v; body=%s", err, rec.Body.String())
	}
	if !envelope.OK {
		t.Fatalf("update envelope = %#v, want success", envelope)
	}
	if envelope.Data.ID != createdNode.ID ||
		envelope.Data.Alias != "http-node-update-after" ||
		envelope.Data.Host != createdNode.Host ||
		envelope.Data.SSHPort != createdNode.SSHPort ||
		envelope.Data.CredentialID != createdNode.CredentialID ||
		!envelope.Data.CreatedAt.Equal(createdNode.CreatedAt) {
		t.Fatalf("updated Node = %#v, want alias-only persisted patch of %#v", envelope.Data, createdNode)
	}
	if !envelope.Data.UpdatedAt.After(createdNode.UpdatedAt) {
		t.Fatalf("updated timestamp = %v, want after %v", envelope.Data.UpdatedAt, createdNode.UpdatedAt)
	}

	emptyReq := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/nodes/"+createdNode.ID,
		strings.NewReader(`{}`),
	)
	emptyRec := httptest.NewRecorder()
	router.ServeHTTP(emptyRec, emptyReq)
	if emptyRec.Code != http.StatusBadRequest {
		t.Fatalf("empty patch status = %d, want %d; body=%s", emptyRec.Code, http.StatusBadRequest, emptyRec.Body.String())
	}
	var emptyEnvelope struct {
		OK    bool `json:"ok"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(emptyRec.Body.Bytes(), &emptyEnvelope); err != nil {
		t.Fatalf("decode empty patch response: %v; body=%s", err, emptyRec.Body.String())
	}
	if emptyEnvelope.OK || emptyEnvelope.Error.Code != "INVALID_ARGUMENT" {
		t.Fatalf("empty patch envelope = %#v, want C03 invalid-argument error", emptyEnvelope)
	}
}

func TestHandleTestNodeSSHRealProductionPersistedChain(t *testing.T) {
	ctx := context.Background()
	server := startHTTPNodeSSHIntegrationServer(t)
	db := openNodeHandlerDB(t, ctx)
	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x63}, 32))
	if codecResult.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codecResult.Err())
	}
	controller, err := app.BuildController(app.Dependencies{
		DB:          db,
		SecretCodec: codecResult.Value(),
		SPA:         http.NotFoundHandler(),
		HTTPServer:  &httpNodeSSHIntegrationHTTPServer{},
	})
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}

	createdCredential, err := controller.Services.CredentialCreator.CreateCredential(ctx, controllercredentials.CreateCredentialInput{
		Name:     "http-node-ssh-credential",
		Type:     controllercredentials.CredentialKindPassword,
		Username: httpNodeSSHIntegrationUser,
		Secret:   []byte(httpNodeSSHIntegrationPassword),
	})
	if err != nil {
		t.Fatalf("CredentialCreator.CreateCredential() error = %v", err)
	}
	var credentialID string
	if err := db.QueryRowContext(ctx, "SELECT id FROM ssh_credentials WHERE name = ?", createdCredential.Name).Scan(&credentialID); err != nil {
		t.Fatalf("query credential ID: %v", err)
	}
	host, port := httpNodeSSHIntegrationServerEndpoint(t, server)
	createdNode, err := controller.Services.NodeCreator.CreateNode(ctx, controllernodes.CreateNodeInput{
		Alias:      "http-node-ssh",
		Host:       host,
		Port:       port,
		Credential: credentialID,
	})
	if err != nil {
		t.Fatalf("NodeCreator.CreateNode() error = %v", err)
	}

	router := httpapi.BuildRouter(controller.Services)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/"+createdNode.ID+"/test-ssh",
		panicRequestBody{},
	)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var envelope struct {
		OK   bool                          `json:"ok"`
		Data httpnodes.NodeSSHTestResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response envelope: %v; body=%s", err, rec.Body.String())
	}
	wantData := httpnodes.NodeSSHTestResponse{
		DNS:       true,
		Connect:   true,
		Auth:      true,
		Command:   true,
		Uname:     "Linux http-node-ssh\n",
		OSRelease: "ID=debian\nVERSION_ID=12\n",
	}
	if !envelope.OK || envelope.Data != wantData {
		t.Fatalf("response = %#v, want success data %#v", envelope, wantData)
	}
	if got := server.commandsSnapshot(); !reflect.DeepEqual(got, []string{"true", "uname", "cat /etc/os-release"}) {
		t.Fatalf("remote commands = %#v, want fixed read-only sequence", got)
	}
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes = %d, want one authenticated pooled connection", got)
	}
	if got := server.execs.Load(); got != 3 {
		t.Fatalf("remote execs = %d, want one per fixed command", got)
	}
	var algorithm string
	var publicKey []byte
	var fingerprint string
	if err := db.QueryRowContext(ctx, "SELECT algorithm, public_key, fingerprint FROM node_ssh_host_keys WHERE node_id = ?", createdNode.ID).Scan(&algorithm, &publicKey, &fingerprint); err != nil {
		t.Fatalf("persisted host-key query error = %v", err)
	}
	if algorithm != server.signer.PublicKey().Type() || !bytes.Equal(publicKey, server.signer.PublicKey().Marshal()) || fingerprint != ssh.FingerprintSHA256(server.signer.PublicKey()) {
		t.Fatalf("persisted host key = algorithm %q/fingerprint %q/key %x, want server host key", algorithm, fingerprint, publicKey)
	}

	if err := app.StartController(ctx, controller); err != nil {
		t.Fatalf("StartController() shutdown = %v, want clean fake server exit", err)
	}
}

func openNodeHandlerDB(t *testing.T, ctx context.Context) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db
}

const (
	httpNodeSSHIntegrationUser     = "http-node-ssh-user"
	httpNodeSSHIntegrationPassword = "http-node-ssh-password"
)

type httpNodeSSHIntegrationServer struct {
	listener net.Listener
	config   *ssh.ServerConfig
	signer   ssh.Signer

	acceptGroup  sync.WaitGroup
	connGroup    sync.WaitGroup
	sessionGroup sync.WaitGroup
	connectionMu sync.Mutex
	rawConns     []net.Conn
	serverConns  []*ssh.ServerConn

	handshakes atomic.Int32
	execs      atomic.Int32

	dataMu    sync.Mutex
	commands  []string
	closeOnce sync.Once
}

func startHTTPNodeSSHIntegrationServer(t *testing.T, configure ...func(*ssh.ServerConfig)) *httpNodeSSHIntegrationServer {
	t.Helper()
	seed := make([]byte, ed25519.SeedSize)
	for index := range seed {
		seed[index] = 0x51 + byte(index)
	}
	signer, err := ssh.NewSignerFromKey(ed25519.NewKeyFromSeed(seed))
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if meta.User() != httpNodeSSHIntegrationUser || !bytes.Equal(password, []byte(httpNodeSSHIntegrationPassword)) {
				return nil, errors.New("HTTP Node SSH integration authentication rejected")
			}
			return nil, nil
		},
	}
	config.AddHostKey(signer)
	for _, setup := range configure {
		setup(config)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := &httpNodeSSHIntegrationServer{listener: listener, config: config, signer: signer}
	server.acceptGroup.Add(1)
	go server.accept()
	t.Cleanup(server.close)
	return server
}

func (s *httpNodeSSHIntegrationServer) accept() {
	defer s.acceptGroup.Done()
	for {
		raw, err := s.listener.Accept()
		if err != nil {
			return
		}
		s.connectionMu.Lock()
		s.rawConns = append(s.rawConns, raw)
		s.connectionMu.Unlock()
		s.connGroup.Add(1)
		go s.handleConnection(raw)
	}
}

func (s *httpNodeSSHIntegrationServer) handleConnection(raw net.Conn) {
	defer s.connGroup.Done()
	defer raw.Close()
	serverConn, channels, requests, err := ssh.NewServerConn(raw, s.config)
	if err != nil {
		return
	}
	s.connectionMu.Lock()
	s.serverConns = append(s.serverConns, serverConn)
	s.connectionMu.Unlock()
	s.handshakes.Add(1)
	go func() {
		for request := range requests {
			if request.WantReply {
				_ = request.Reply(false, nil)
			}
		}
	}()
	for newChannel := range channels {
		if newChannel.ChannelType() != "session" {
			_ = newChannel.Reject(ssh.UnknownChannelType, "HTTP Node SSH integration supports sessions only")
			continue
		}
		channel, sessionRequests, err := newChannel.Accept()
		if err != nil {
			continue
		}
		s.sessionGroup.Add(1)
		go func() {
			defer s.sessionGroup.Done()
			s.handleSession(channel, sessionRequests)
		}()
	}
}

func (s *httpNodeSSHIntegrationServer) handleSession(channel ssh.Channel, requests <-chan *ssh.Request) {
	defer channel.Close()
	for request := range requests {
		if request.Type != "exec" {
			if request.WantReply {
				_ = request.Reply(false, nil)
			}
			continue
		}
		var message struct{ Command string }
		if err := ssh.Unmarshal(request.Payload, &message); err != nil {
			_ = request.Reply(false, nil)
			return
		}
		s.recordCommand(message.Command)
		if !request.WantReply || request.Reply(true, nil) != nil {
			return
		}
		s.execs.Add(1)
		_, _ = io.ReadAll(channel)
		s.executeCommand(channel, message.Command)
		return
	}
}

func (s *httpNodeSSHIntegrationServer) executeCommand(channel ssh.Channel, command string) {
	var stdout string
	switch command {
	case "true":
	case "uname":
		stdout = "Linux http-node-ssh\n"
	case "cat /etc/os-release":
		stdout = "ID=debian\nVERSION_ID=12\n"
	default:
		_, _ = channel.Stderr().Write([]byte("unexpected command"))
		s.sendExitStatus(channel, 1)
		return
	}
	_, _ = channel.Write([]byte(stdout))
	s.sendExitStatus(channel, 0)
}

func (s *httpNodeSSHIntegrationServer) sendExitStatus(channel ssh.Channel, code uint32) {
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, code)
	_, _ = channel.SendRequest("exit-status", false, payload)
}

func (s *httpNodeSSHIntegrationServer) recordCommand(command string) {
	s.dataMu.Lock()
	s.commands = append(s.commands, command)
	s.dataMu.Unlock()
}

func (s *httpNodeSSHIntegrationServer) commandsSnapshot() []string {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	return append([]string(nil), s.commands...)
}

func (s *httpNodeSSHIntegrationServer) close() {
	s.closeOnce.Do(func() {
		_ = s.listener.Close()
		s.acceptGroup.Wait()

		s.connectionMu.Lock()
		rawConns := append([]net.Conn(nil), s.rawConns...)
		serverConns := append([]*ssh.ServerConn(nil), s.serverConns...)
		s.connectionMu.Unlock()
		for _, connection := range serverConns {
			_ = connection.Close()
		}
		for _, connection := range rawConns {
			_ = connection.Close()
		}
		s.connGroup.Wait()
		s.sessionGroup.Wait()
	})
}

func httpNodeSSHIntegrationServerEndpoint(t *testing.T, server *httpNodeSSHIntegrationServer) (string, int) {
	t.Helper()
	host, portText, err := net.SplitHostPort(server.listener.Addr().String())
	if err != nil {
		t.Fatalf("SplitHostPort() error = %v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("Atoi() error = %v", err)
	}
	return host, port
}

type httpNodeSSHIntegrationHTTPServer struct{}

func (*httpNodeSSHIntegrationHTTPServer) Start(context.Context, http.Handler) error { return nil }
