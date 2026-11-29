package app

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"github.com/wcyws/xui/internal/contracts/command"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app/spa"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/dd"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/events"
	"golang.org/x/crypto/ssh"
)

type ddLocalInput struct {
	Database          string            `json:"database"`
	KeyFile           string            `json:"key_file"`
	Early             string            `json:"early_package"`
	Final             string            `json:"final_package"`
	NodeID            string            `json:"node_id"`
	Release           bootstrap.Release `json:"release"`
	Options           dd.Options        `json:"options"`
	Evidence          string            `json:"evidence_directory"`
	OriginalInstaller *dd.Reference     `json:"original_installer,omitempty"`
	CancelArtifact    bool              `json:"cancel_artifact,omitempty"`
}

// The real SPA, public resolver, production HTTP and Dispatcher use a fresh
// database. Only the remote disk, export/freeze replies and installer are an
// isolated SSH/SFTP peer. No test command is executed on an actual Node.
func TestDDReinstallFirstContactBrowser(t *testing.T) {
	path := os.Getenv("XUI_DD_FIRST_CONTACT_INPUT")
	if path == "" {
		t.Skip("set XUI_DD_FIRST_CONTACT_INPUT to a new isolated DB and the complete development packages")
	}
	var input struct {
		ddLocalInput
		BrowserInput string                    `json:"browser_input"`
		Oracle       string                    `json:"browser_oracle"`
		Module       string                    `json:"playwright_module"`
		Chrome       string                    `json:"chromium"`
		Member       clients.GlobalClient      `json:"member"`
		Binding      clients.NodeClientBinding `json:"binding"`
	}
	raw, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(raw, &input) != nil || input.Database == "" || input.KeyFile == "" || input.Evidence == "" {
		t.Fatal("external isolated input required")
	}
	f, err := os.OpenFile(input.Database, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal("expected new development database:", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	cfg := ControllerConfig{DatabasePath: input.Database, DatabaseBusyTimeout: 5 * time.Second, SecretKeyFile: input.KeyFile}
	db, err := OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	codec, err := LoadControllerSecretCodec(cfg)
	if err != nil {
		t.Fatal(err)
	}
	web, err := spa.NewHandler()
	if err != nil {
		t.Fatal(err)
	}
	fixture := ddStartLocalSSH(t, input.NodeID, input.Early, input.Final)
	fixture.releaseOnce.Do(func() { close(fixture.release) })
	start := func(database *sql.DB, secret credentials.SecretCodec) (*Controller, *ddLocalHTTPServer, func()) {
		t.Helper()
		server := &ddLocalHTTPServer{ready: make(chan struct{})}
		c, err := BuildController(Dependencies{DB: database, SecretCodec: secret, SPA: web, HTTPServer: server, NodePollingScheduler: &buildControllerScheduler{}})
		if err != nil {
			t.Fatal(err)
		}
		run, stop := context.WithCancel(ctx)
		done := make(chan error, 1)
		go func() { done <- StartController(run, c) }()
		select {
		case <-server.ready:
		case err := <-done:
			t.Fatal(err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		return c, server, sync.OnceFunc(func() {
			stop()
			if err := <-done; err != nil {
				t.Error(err)
			}
		})
	}
	c, server, stop := start(db, codec)
	defer stop()
	host, portText, _ := net.SplitHostPort(fixture.listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	cred, err := c.Services.CredentialCreator.CreateCredential(ctx, credentials.CreateCredentialInput{Name: "DD developer peer", Type: credentials.CredentialKindPassword, Username: "root", Secret: []byte("local-dd-fixture-only")})
	if err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	if _, err := storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: input.NodeID, Alias: "DD developer peer", Host: host, SSHPort: port, CredentialID: cred.ID}); err != nil {
		t.Fatal(err)
	}
	clientRepo := storeclients.NewRepository(db, tx)
	if _, err := clientRepo.Create(ctx, input.Member); err != nil {
		t.Fatal(err)
	}
	if _, err := clientRepo.UpsertBinding(ctx, input.Binding); err != nil {
		t.Fatal(err)
	}
	if _, err := storetraffic.NewRepository(db).PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: input.Member.ID, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	// The production SSH test records the first key for the fresh saved Node.
	if _, err := c.Services.NodeSSHTester.TestNodeSSH(ctx, input.NodeID); err != nil {
		t.Fatal(err)
	}
	trust, err := c.nodeRepository.ReadSSHTrust(ctx, input.NodeID)
	if err != nil || !trust.Confirmed {
		t.Fatalf("first SSH trust was not confirmed: %v", err)
	}
	save := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(input.Evidence, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	browser := func(server *ddLocalHTTPServer, mode, request, oracle string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, "node", "../../../tools/verification/dd-reinstall.browser.mjs",
			"--base", server.server.URL, "--mode", mode, "--input", request, "--oracle", oracle, "--out", input.Evidence,
			"--module", input.Module, "--chrome", input.Chrome)
		output, err := cmd.CombinedOutput()
		save(mode+"-runner.log", output)
		if err != nil {
			t.Fatalf("%s: %v\n%s", mode, err, output)
		}
	}
	count := func(database *sql.DB) int {
		t.Helper()
		var n int
		if err := database.QueryRowContext(ctx, "SELECT count(*) FROM tasks").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	calls := fixture.calls()
	wrong := input.Options
	wrong.Bootstrap.NodeRelease = "v0.1.7-pm07.2"
	body, _ := json.Marshal(wrong)
	post, err := http.Post(server.server.URL+"/api/v1/nodes/"+url.PathEscape(input.NodeID)+"/dd", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	raw, err = io.ReadAll(post.Body)
	post.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	save("wrong-pair-response.json", raw)
	save("wrong-pair-request.json", body)
	if post.StatusCode != http.StatusBadRequest || count(db) != 0 || fixture.calls() != calls {
		t.Fatalf("mismatched release reached DD admission: %d, %s", post.StatusCode, raw)
	}
	browser(server, "cancel", input.BrowserInput, input.Oracle)
	if count(db) != 0 {
		t.Fatal("cancel created a Task")
	}
	browser(server, "confirm", input.BrowserInput, input.Oracle)
	raw, err = os.ReadFile(filepath.Join(input.Evidence, "browser-confirm-admission.json"))
	var accepted struct{ Data contracttask.Task }
	if err != nil || json.Unmarshal(raw, &accepted) != nil || accepted.Data.ID == "" {
		t.Fatal("browser 202 did not supply the original Task ID")
	}
	t.Logf("browser 202 node=%s Task=%s", input.NodeID, accepted.Data.ID)
	var terminal contracttask.Task
	for {
		terminal, err = c.Services.TaskReader.GetTask(ctx, accepted.Data.ID)
		if err != nil {
			t.Fatal(err)
		}
		if terminal.Status == contracttask.StatusFailed || terminal.Status == contracttask.StatusSuccess {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(25 * time.Millisecond):
		}
	}
	raw, err = json.Marshal(terminal)
	if err != nil {
		t.Fatal(err)
	}
	save("original-terminal-task.json", raw)
	var result dd.Result
	if err := json.Unmarshal(terminal.Payload, &result); err != nil {
		t.Fatal(err)
	}
	a := result.Attempts
	if terminal.Status != contracttask.StatusFailed || terminal.Phase != "prepare" || result.Outcome != "unknown" ||
		result.RootTaskID != accepted.Data.ID || result.Options != input.Options || result.InstallationID == "" ||
		result.FinalPackage == nil || result.FinalPackage.SHA256 != fixture.finalSHA || result.FinalSystem != nil ||
		result.Management.NodeRelease != input.Options.Bootstrap.NodeRelease ||
		!a.Capture.Completed || !a.Freeze.Completed || !a.Prepare.Attempted || a.Prepare.Completed ||
		a.Reboot.Attempted || a.Bootstrap.Attempted || a.Restore.Attempted || fixture.prepares() != 1 || count(db) != 1 {
		t.Fatalf("unexpected production result: %s", terminal.Payload)
	}
	stop()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	fixture.mu.Lock()
	beforeReopen := [3]int{len(fixture.commands), fixture.sftpReads, fixture.sftpWrites}
	fixture.mu.Unlock()
	reopenedDB, err := OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer reopenedDB.Close()
	reopenedCodec, err := LoadControllerSecretCodec(cfg)
	if err != nil {
		t.Fatal(err)
	}
	_, reopened, stopReopened := start(reopenedDB, reopenedCodec)
	defer stopReopened()
	readInput, _ := json.Marshal(map[string]any{"scenario": "first-contact-readback", "node_id": input.NodeID, "task_ids": []string{terminal.ID}})
	readOracle, _ := json.Marshal(map[string]any{"scenario": "first-contact-readback", "node_id": input.NodeID, "tasks": map[string]json.RawMessage{terminal.ID: raw}})
	save("readback-input.json", readInput)
	save("readback-oracle.json", readOracle)
	browser(reopened, "readback", filepath.Join(input.Evidence, "readback-input.json"), filepath.Join(input.Evidence, "readback-oracle.json"))
	fixture.mu.Lock()
	commands := append([]string(nil), fixture.commands...)
	sftpReads, sftpWrites := fixture.sftpReads, fixture.sftpWrites
	fixture.mu.Unlock()
	counts := [3]int{len(commands), sftpReads, sftpWrites}
	taskCount := count(reopenedDB)
	observations, err := json.Marshal(map[string]any{"ssh_commands": commands, "command_and_sftp_counts_before_reopen": beforeReopen, "command_and_sftp_counts_after_readback": counts, "tasks": taskCount})
	if err != nil {
		t.Fatal(err)
	}
	save("loopback-observations.json", observations)
	if taskCount != 1 || sftpReads != beforeReopen[1] || sftpWrites != beforeReopen[2] {
		t.Fatal("readback created another Task or transferred a Node file")
	}
	for _, command := range commands[beforeReopen[0]:] {
		if strings.HasPrefix(command, "xnode state ") || command == "/bin/sh -s" || strings.HasPrefix(command, "systemctl reboot") {
			t.Fatalf("readback issued a DD command: %s", command)
		}
	}
}

// A real composed Controller executes its normal HTTP DD handler and single
// Dispatcher against the original providers and authenticated SSH/SFTP. Only
// the Node installer/OS responses and once-created archive contents are fixtures.
func TestDDReinstallArtifactTransport(t *testing.T) {
	path := os.Getenv("XUI_DD_LOCAL_INPUT")
	if path == "" {
		t.Skip("set XUI_DD_LOCAL_INPUT to isolated DB/key/package copies")
	}
	var input ddLocalInput
	raw, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(raw, &input) != nil || input.Evidence == "" {
		t.Fatal("external isolated input required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cfg := ControllerConfig{DatabasePath: input.Database, DatabaseBusyTimeout: 5 * time.Second, SecretKeyFile: input.KeyFile}
	db, err := OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	codec, err := LoadControllerSecretCodec(cfg)
	if err != nil {
		t.Fatal(err)
	}
	fixture := ddStartLocalSSH(t, input.NodeID, input.Early, input.Final)
	fixture.artifactPrepare, fixture.artifactBlocking, fixture.controllerDirectory = true, input.CancelArtifact, filepath.Dir(input.Database)
	fixture.releaseOnce.Do(func() { close(fixture.release) })
	oldTransport := http.DefaultTransport
	defer func() { http.DefaultTransport = oldTransport }()
	build := func(server *ddLocalHTTPServer) *Controller {
		http.DefaultTransport = oldTransport
		c, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: server, NodePollingScheduler: &buildControllerScheduler{}})
		http.DefaultTransport = ddReleaseFixture(input.Release, oldTransport)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	server := &ddLocalHTTPServer{ready: make(chan struct{})}
	c := build(server)
	host, portText, _ := net.SplitHostPort(fixture.listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	if _, err := c.Services.NodeUpdater.UpdateNode(ctx, input.NodeID, nodes.UpdateNodePatch{Host: &host, SSHPort: &port}); err != nil {
		t.Fatal(err)
	}
	observed, err := c.connectionManager.ObserveHostKey(ctx, input.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	trust, err := c.nodeRepository.ReadSSHTrust(ctx, input.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Services.NodeHostKeyConfirmer.ConfirmHostKey(ctx, input.NodeID, nodes.ConfirmHostKeyInput{ExpectedVersion: trust.Version, Endpoint: observed.Endpoint, Algorithm: observed.Algorithm, Fingerprint: observed.Fingerprint}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Services.NodeSSHTester.TestNodeSSH(ctx, input.NodeID); err != nil {
		t.Fatal(err)
	}
	var stop context.CancelCauseFunc
	var done <-chan error
	shutdown := func(cause error) {
		if stop != nil {
			stop(cause)
			err := <-done
			stop = nil
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	defer shutdown(context.Canceled)
	start := func() {
		run, halt := context.WithCancelCause(ctx)
		stop = halt
		finished := make(chan error, 1)
		done = finished
		go func() { finished <- StartController(run, c) }()
		select {
		case <-server.ready:
		case err := <-done:
			t.Fatalf("start: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	request := func(method, route string, value any, want int) contracttask.Task {
		var body io.Reader
		if value != nil {
			raw, _ := json.Marshal(value)
			body = bytes.NewReader(raw)
		}
		req, _ := http.NewRequestWithContext(ctx, method, server.server.URL+route, body)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != want {
			t.Fatalf("%s: status=%d %s", route, resp.StatusCode, raw)
		}
		var envelope struct {
			OK   bool            `json:"ok"`
			Data json.RawMessage `json:"data"`
		}
		if json.Unmarshal(raw, &envelope) != nil {
			t.Fatal("invalid HTTP envelope")
		}
		if want != 200 && want != 202 {
			return contracttask.Task{}
		}
		var fields map[string]json.RawMessage
		var task contracttask.Task
		if json.Unmarshal(envelope.Data, &fields) != nil || len(fields) != 9 || !envelope.OK || json.Unmarshal(envelope.Data, &task) != nil {
			t.Fatal("original nine-field Task changed")
		}
		if err := os.WriteFile(filepath.Join(input.Evidence, "artifact-http-"+method+"-"+task.ID+".json"), raw, 0600); err != nil {
			t.Fatal(err)
		}
		return task
	}
	start()
	var before int
	if err := db.QueryRow("SELECT count(*) FROM tasks").Scan(&before); err != nil {
		t.Fatal(err)
	}
	first := request("POST", "/api/v1/nodes/"+url.PathEscape(input.NodeID)+"/dd", input.Options, 202)
	planPath := filepath.Join(filepath.Dir(input.Database), "node-dd-plans", first.ID, "plan.json")
	type artifacts struct {
		Association map[string]string `json:"association"`
		RemotePath  string            `json:"remote_path"`
		LocalPath   string            `json:"local_path"`
		SHA256      string            `json:"sha256"`
		Size        int64             `json:"size"`
		Retrieved   bool              `json:"retrieved"`
		Downloads   []string          `json:"downloads"`
	}
	read := func() (*artifacts, dd.Result) {
		raw, err := os.ReadFile(planPath)
		if err != nil {
			t.Fatal(err)
		}
		var record struct {
			Artifacts *artifacts `json:"installer_artifacts"`
			Result    dd.Result  `json:"result"`
		}
		if json.Unmarshal(raw, &record) != nil {
			t.Fatal("private record differs")
		}
		return record.Artifacts, record.Result
	}
	waitReboot := func() {
		for {
			fixture.mu.Lock()
			count := fixture.rebootCount
			fixture.mu.Unlock()
			if count == 1 {
				break
			}
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(10 * time.Millisecond):
			}
		}
		for {
			task, err := c.Services.TaskReader.GetTask(ctx, first.ID)
			if err != nil {
				t.Fatal(err)
			}
			if task.Phase == "wait-system" {
				break
			}
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	var partialPath, partialSHA string
	var partialSize int64
	var resumeID string
	if input.CancelArtifact {
		select {
		case <-fixture.artifactBlocked:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		for {
			a, _ := read()
			info, err := os.Stat(a.LocalPath)
			if err == nil && info.Size() > 0 {
				partialPath, partialSize = a.LocalPath, info.Size()
				break
			}
			select {
			case <-ctx.Done():
				t.Fatal("SFTP cancellation requires actual received bytes")
			case <-time.After(10 * time.Millisecond):
			}
		}
		calls := fixture.calls()
		request("GET", "/api/v1/tasks/"+first.ID, nil, 200)
		if fixture.calls() != calls {
			t.Fatal("GET made a Node/SFTP call")
		}
		cause := errors.New("original fixture SFTP transfer cancellation")
		stop(cause)
		fixture.mu.Lock()
		fixture.artifactBlocking = false
		prepares, reboots := fixture.prepareCount, fixture.rebootCount
		fixture.mu.Unlock()
		fixture.artifactReleaseOnce.Do(func() { close(fixture.artifactRelease) })
		shutdown(cause)
		a, result := read()
		partial, _ := os.ReadFile(partialPath)
		hash := sha256.Sum256(partial)
		partialSHA, partialSize = hex.EncodeToString(hash[:]), int64(len(partial))
		if a.Retrieved || partialSize == 0 || partialSize >= a.Size || prepares != 1 || reboots != 0 || !result.Attempts.Prepare.Completed || result.Attempts.Reboot.Attempted || result.ErrorCode != "dd.prepare_artifacts_not_preserved" {
			t.Fatal("canceled SFTP lost known prepare/partial bytes or rebooted")
		}
		original, err := c.Services.TaskReader.GetTask(ctx, first.ID)
		if err != nil || original.Status != contracttask.StatusFailed {
			t.Fatal("canceled original Task not durable")
		}
		calls = fixture.calls()
		server = &ddLocalHTTPServer{ready: make(chan struct{})}
		c = build(server)
		start()
		request("GET", "/api/v1/tasks/"+first.ID, nil, 200)
		if fixture.calls() != calls {
			t.Fatal("startup/GET retried prepare or SFTP")
		}
		resume := request("POST", "/api/v1/tasks/"+first.ID+"/dd/resume", dd.ResumeOptions{Confirm: true}, 202)
		resumeID = resume.ID
		for {
			task, err := c.Services.TaskReader.GetTask(ctx, resume.ID)
			if err != nil {
				t.Fatal(err)
			}
			if task.Phase == "wait-system" {
				break
			}
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(10 * time.Millisecond):
			}
		}
		preserved, _ := c.Services.TaskReader.GetTask(ctx, first.ID)
		if !bytes.Equal(preserved.Payload, original.Payload) || preserved.Status != original.Status {
			t.Fatal("resume rewrote original Task history")
		}
	} else {
		waitReboot()
	}
	a, result := read()
	fixture.mu.Lock()
	prepares, reboots, downloads, observedBeforeReboot := fixture.prepareCount, fixture.rebootCount, fixture.artifactDownloads, fixture.rebootAfterPreserved
	remoteSHA, remoteSize := fixture.artifactSHA, fixture.artifactSize
	fixture.mu.Unlock()
	wantDownloads := 1
	if input.CancelArtifact {
		wantDownloads = 2
	}
	if !a.Retrieved || a.SHA256 != remoteSHA || a.Size != remoteSize || a.Association["root_task_id"] != first.ID || a.Association["node_id"] != input.NodeID || a.Association["installation_id"] != result.InstallationID || a.Association["source_bundle_sha256"] != result.Installer.BundleSHA256 || prepares != 1 || reboots != 1 || downloads != wantDownloads || !observedBeforeReboot {
		t.Fatal("same archive was not durably verified before original once reboot")
	}
	for _, path := range a.Downloads {
		file, _ := os.Stat(path)
		dir, _ := os.Stat(filepath.Dir(path))
		if file.Mode().Perm() != 0600 || dir.Mode().Perm() != 0700 {
			t.Fatal("retrieval is not private")
		}
	}
	local, _ := os.ReadFile(a.LocalPath)
	hash := sha256.Sum256(local)
	if hex.EncodeToString(hash[:]) != remoteSHA || int64(len(local)) != remoteSize {
		t.Fatal("actual SFTP bytes differ from original archive")
	}
	if input.CancelArtifact {
		original, _ := os.ReadFile(partialPath)
		hash := sha256.Sum256(original)
		if partialPath == a.LocalPath || len(a.Downloads) != 2 || hex.EncodeToString(hash[:]) != partialSHA {
			t.Fatal("explicit resume overwrote the original partial archive")
		}
	}
	var after int
	db.QueryRow("SELECT count(*) FROM tasks").Scan(&after)
	if after != before+wantDownloads {
		t.Fatal("unexpected subordinate/replayed Task")
	}
	shutdown(context.Canceled)
	for _, id := range []string{first.ID, resumeID} {
		if id == "" {
			continue
		}
		var payload string
		db.QueryRow("SELECT payload FROM tasks WHERE id=?", id).Scan(&payload)
		for _, private := range []string{a.LocalPath, a.RemotePath, remoteSHA, "installer_artifacts"} {
			if strings.Contains(payload, private) {
				t.Fatal("private archive facts escaped into public Task")
			}
		}
	}
	originalCause, startupGET := "no transfer cancellation in this case", "not separately exercised; see cancellation case"
	if input.CancelArtifact {
		originalCause, startupGET = "original fixture SFTP transfer cancellation; DD errors.Is closure checked in recovery_test", "zero Node/SFTP calls"
	}
	report, _ := json.MarshalIndent(map[string]any{"boundary": "real normal HTTP/same SQLite/single Dispatcher/original providers/authenticated SSH-SFTP; Node installer/archive content/final OS responses are fixtures; no boot/VM/Bootstrap/full DD proof", "root_task_id": first.ID, "resume_task_id": resumeID, "prepare_calls": prepares, "reboot_calls": reboots, "artifact_downloads": downloads, "private_archive": a, "confirmed_before_reboot": observedBeforeReboot, "partial_path": partialPath, "partial_sha256": partialSHA, "partial_size": partialSize, "cancellation": input.CancelArtifact, "original_cause": originalCause, "startup_get": startupGET, "tasks_before": before, "tasks_after": after, "controller_shutdown": "natural cancellation; StartController drained"}, "", "  ")
	if err := os.WriteFile(filepath.Join(input.Evidence, "artifact-transport-result.json"), append(report, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

// The opt-in input is a caller-owned COPY of a DB/key and two complete packages.
// Only the loopback fixture's Node endpoint/trust is changed. Build/StartController,
// HTTP, SQLite, the single Dispatcher, original package/management providers and
// authenticated SSH/SFTP are real. Node command responses are an isolated state
// fixture; this test cannot prove a VM freeze, install, final OS or restoration.
func TestDDReinstallProductionComposition(t *testing.T) {
	path := os.Getenv("XUI_DD_LOCAL_INPUT")
	if path == "" {
		t.Skip("set XUI_DD_LOCAL_INPUT to isolated DB/key/package copies; never use a live Controller DB")
	}
	var input ddLocalInput
	raw, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(raw, &input) != nil || input.Database == "" || input.NodeID == "" || input.Evidence == "" {
		t.Fatal("external isolated input required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cfg := ControllerConfig{DatabasePath: input.Database, DatabaseBusyTimeout: 5 * time.Second, SecretKeyFile: input.KeyFile}
	db, err := OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	codec, err := LoadControllerSecretCodec(cfg)
	if err != nil {
		t.Fatal(err)
	}
	fixture := ddStartLocalSSH(t, input.NodeID, input.Early, input.Final)
	oldTransport := http.DefaultTransport
	http.DefaultTransport = ddReleaseFixture(input.Release, oldTransport)
	defer func() { http.DefaultTransport = oldTransport }()
	server := &ddLocalHTTPServer{ready: make(chan struct{})}
	build := func(server *ddLocalHTTPServer) *Controller {
		// An unrelated client clones the standard Transport during composition.
		// Apply the release fixture only after BuildController completes.
		http.DefaultTransport = oldTransport
		c, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: server, NodePollingScheduler: &buildControllerScheduler{}})
		http.DefaultTransport = ddReleaseFixture(input.Release, oldTransport)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	c := build(server)
	host, portText, _ := net.SplitHostPort(fixture.listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	if _, err = c.Services.NodeUpdater.UpdateNode(ctx, input.NodeID, nodes.UpdateNodePatch{Host: &host, SSHPort: &port}); err != nil {
		t.Fatal(err)
	}
	observed, err := c.connectionManager.ObserveHostKey(ctx, input.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	trust, err := c.nodeRepository.ReadSSHTrust(ctx, input.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.Services.NodeHostKeyConfirmer.ConfirmHostKey(ctx, input.NodeID, nodes.ConfirmHostKeyInput{ExpectedVersion: trust.Version, Endpoint: observed.Endpoint, Algorithm: observed.Algorithm, Fingerprint: observed.Fingerprint}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Services.NodeSSHTester.TestNodeSSH(ctx, input.NodeID); err != nil {
		t.Fatal(err)
	}
	var before int
	if err = db.QueryRow("SELECT count(*) FROM tasks").Scan(&before); err != nil {
		t.Fatal(err)
	}
	start := func(c *Controller, s *ddLocalHTTPServer) (context.CancelFunc, <-chan error) {
		run, stop := context.WithCancel(ctx)
		done := make(chan error, 1)
		go func() { done <- StartController(run, c) }()
		select {
		case <-s.ready:
		case err := <-done:
			t.Fatalf("start: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		return stop, done
	}
	stop, done := start(c, server)
	defer stop()
	request := func(s *ddLocalHTTPServer, method, path string, value any, want int) contracttask.Task {
		var body io.Reader
		if value != nil {
			b, _ := json.Marshal(value)
			body = bytes.NewReader(b)
		}
		req, _ := http.NewRequestWithContext(ctx, method, s.server.URL+path, body)
		if value != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != want {
			t.Fatalf("%s %s: status=%d body=%s", method, path, resp.StatusCode, b)
		}
		var envelope struct {
			OK   bool            `json:"ok"`
			Data json.RawMessage `json:"data"`
		}
		if json.Unmarshal(b, &envelope) != nil {
			t.Fatal("invalid envelope")
		}
		if want != 200 && want != 202 {
			return contracttask.Task{}
		}
		var fields map[string]json.RawMessage
		json.Unmarshal(envelope.Data, &fields)
		if !envelope.OK || len(fields) != 9 {
			t.Fatal("expected original nine-field Task")
		}
		var task contracttask.Task
		if json.Unmarshal(envelope.Data, &task) != nil {
			t.Fatal("invalid Task")
		}
		if err = os.WriteFile(filepath.Join(input.Evidence, "http-"+method+"-"+task.ID+".json"), b, 0600); err != nil {
			t.Fatal(err)
		}
		return task
	}
	postPath := "/api/v1/nodes/" + url.PathEscape(input.NodeID) + "/dd"
	first := request(server, "POST", postPath, input.Options, 202)
	if first.Kind != dd.TaskKind || first.Status != contracttask.StatusQueued {
		t.Fatal("DD acceptance differs")
	}
	stoppedBeforePrepare := make(chan contracttask.Task, 1)
	go func() {
		for {
			task, err := c.Services.TaskReader.GetTask(ctx, first.ID)
			if err != nil {
				return
			}
			if task.Status == contracttask.StatusFailed {
				stoppedBeforePrepare <- task
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-fixture.preparing:
				return
			case <-time.After(25 * time.Millisecond):
			}
		}
	}()
	select {
	case <-fixture.preparing:
	case failed := <-stoppedBeforePrepare:
		t.Fatalf("fixture stopped before prepare: %s", failed.Payload)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	active := request(server, "GET", "/api/v1/tasks/"+first.ID, nil, 200)
	var result dd.Result
	json.Unmarshal(active.Payload, &result)
	if result.FinalPackage == nil || result.FinalPackage.SHA256 != fixture.finalSHA || !result.Attempts.Capture.Completed || !result.Attempts.Freeze.Completed || !result.Attempts.Prepare.Attempted || result.Attempts.Reboot.Attempted || active.Phase != "prepare" {
		t.Fatalf("synchronous provider seam: phase=%s", active.Phase)
	}
	request(server, "POST", postPath, input.Options, 409)
	calls := fixture.calls()
	request(server, "GET", "/api/v1/tasks/"+first.ID, nil, 200)
	if fixture.calls() != calls {
		t.Fatal("GET executed a Node operation")
	}
	fixture.releaseOnce.Do(func() { close(fixture.release) })
	wait := func(id, phase string, terminal bool) contracttask.Task {
		for {
			task, err := c.Services.TaskReader.GetTask(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if task.Phase == phase && (!terminal || task.Status == contracttask.StatusFailed) {
				return task
			}
			select {
			case <-ctx.Done():
				t.Fatalf("waiting for %s/%s: %v", id, phase, ctx.Err())
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	failed := wait(first.ID, "prepare", true)
	json.Unmarshal(failed.Payload, &result)
	if result.Outcome != "unknown" || result.Attempts.Prepare.Outcome != "unknown" || failed.Progress == 100 {
		t.Fatal("failed preparation became completion")
	}
	request(server, "GET", "/api/v1/tasks/"+first.ID, nil, 200)
	var after int
	db.QueryRow("SELECT count(*) FROM tasks").Scan(&after)
	if after != before+1 {
		t.Fatal("DD created subordinate Tasks")
	}
	var originalBundleHistory []byte
	if input.OriginalInstaller != nil {
		// Arrange this caller-owned fixture as an old installer record. The
		// complete original reference comes from the preserved baseline source.
		planPath := filepath.Join(filepath.Dir(input.Database), "node-dd-plans", first.ID, "plan.json")
		raw, err := os.ReadFile(planPath)
		if err != nil {
			t.Fatal(err)
		}
		var private map[string]json.RawMessage
		if json.Unmarshal(raw, &private) != nil {
			t.Fatal("original private plan differs")
		}
		result.Installer = *input.OriginalInstaller
		oldStep := result.Attempts.Prepare
		persistFixture := func() {
			private["result"], _ = json.Marshal(result)
			raw, _ := json.Marshal(private)
			if err := os.WriteFile(planPath, raw, 0600); err != nil {
				t.Fatal(err)
			}
		}
		persistFixture()
		payload, _ := json.Marshal(result)
		taskStore := storetasks.NewRepository(db, storecore.NewTransactor(db))
		if err := taskStore.UpdatePayload(ctx, first.ID, payload, failed.Phase, failed.Progress); err != nil {
			t.Fatal(err)
		}
		originalBundleHistory = append([]byte(nil), payload...)
		result.Attempts.Prepare = dd.Step{ID: oldStep.ID}
		persistFixture()
		calls := fixture.calls()
		request(server, "POST", "/api/v1/tasks/"+first.ID+"/dd/resume", dd.ResumeOptions{Confirm: true}, 409)
		var count int
		db.QueryRow("SELECT count(*) FROM tasks").Scan(&count)
		if count != before+1 || fixture.calls() != calls {
			t.Fatal("unattempted old Bundle mismatch created a Task or reached the Node")
		}
		result.Attempts.Prepare = oldStep
		persistFixture()
	}
	resumed := request(server, "POST", "/api/v1/tasks/"+first.ID+"/dd/resume", dd.ResumeOptions{Confirm: true}, 202)
	if resumed.Kind != dd.TaskKind {
		t.Fatal("resume kind differs")
	}
	wait(resumed.ID, "wait-system", false)
	if fixture.prepares() != 1 {
		t.Fatal("explicit continuation replayed installer preparation")
	}
	stop()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	latest, err := c.Services.TaskReader.GetTask(ctx, resumed.ID)
	if err != nil {
		t.Fatal(err)
	}
	json.Unmarshal(latest.Payload, &result)
	if input.OriginalInstaller != nil && (!reflect.DeepEqual(result.Installer, *input.OriginalInstaller) || result.Attempts.Prepare.Outcome != "unknown") {
		t.Fatal("attempted unknown rebound/replayed its original installer")
	}
	if latest.Status != contracttask.StatusFailed || result.Outcome != "unknown" || result.RootTaskID != first.ID || result.PreviousTaskID != first.ID || result.FinalSystem != nil {
		t.Fatal("normal Controller interruption lost DD associations")
	}
	// A new composition uses the same caller DB/key. Startup and GET classify/read
	// the original facts without reconstructing a destructive admission.
	calls = fixture.calls()
	server2 := &ddLocalHTTPServer{ready: make(chan struct{})}
	c = build(server2)
	stop2, done2 := start(c, server2)
	request(server2, "GET", "/api/v1/tasks/"+first.ID, nil, 200)
	request(server2, "GET", "/api/v1/tasks/"+resumed.ID, nil, 200)
	if fixture.calls() != calls {
		t.Fatal("new Controller/read replayed a Node operation")
	}
	request(server2, "POST", "/api/v1/tasks/"+first.ID+"/dd/resume", dd.ResumeOptions{Confirm: true}, 409)
	stop2()
	if err := <-done2; err != nil {
		t.Fatal(err)
	}
	db.QueryRow("SELECT count(*) FROM tasks").Scan(&after)
	if after != before+2 {
		t.Fatal("expected only the two explicitly accepted DD Tasks")
	}
	if originalBundleHistory != nil {
		old, err := c.Services.TaskReader.GetTask(ctx, first.ID)
		if err != nil || !bytes.Equal(old.Payload, originalBundleHistory) {
			t.Fatal("old installer Task history changed")
		}
	}
	for _, id := range []string{first.ID, resumed.ID} {
		var payload string
		db.QueryRow("SELECT payload FROM tasks WHERE id=?", id).Scan(&payload)
		if strings.Contains(payload, fixture.directory) || strings.Contains(payload, "private-installer-output") || strings.Contains(payload, "CoreConfig") || strings.Contains(payload, "Snapshot") {
			t.Fatal("private installer/source escaped into Task")
		}
	}
	b, _ := json.MarshalIndent(map[string]any{"proof_boundary": "real local HTTP/SQLite/Dispatcher/providers with isolated SSH/SFTP command fixture; no VM or full DD proof", "root_task_id": first.ID, "resume_task_id": resumed.ID, "tasks_before": before, "tasks_after": after, "prepare_calls": fixture.prepares(), "final_package_sha256": fixture.finalSHA, "controller_shutdown": "natural context cancellation; all StartController holders drained", "new_controller_get": "no Node calls/replay; original unknown preserved", "bundle_stage_cases": input.OriginalInstaller != nil, "preserved_installer_bundle": result.Installer.BundleSHA256}, "", "  ")
	if err = os.WriteFile(filepath.Join(input.Evidence, "result.json"), append(b, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

// Only the prior DD install/bootstrap facts are arranged here. The initial
// restore really runs the original provider through SSH/SFTP and fails the plan
// upload after preparation/alignment. HTTP resume must perform the first import
// with that exact basis, without a second prepare or contribution ingestion.
// Neither the arranged final system nor Node receipts prove a real VM install.
func TestDDReinstallPreparedRestoreContinuation(t *testing.T) {
	path := os.Getenv("XUI_DD_LOCAL_INPUT")
	if path == "" {
		t.Skip("set XUI_DD_LOCAL_INPUT to isolated DB/key/package copies")
	}
	var input ddLocalInput
	raw, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(raw, &input) != nil {
		t.Fatal("external isolated input required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cfg := ControllerConfig{DatabasePath: input.Database, DatabaseBusyTimeout: 5 * time.Second, SecretKeyFile: input.KeyFile}
	db, err := OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	codec, err := LoadControllerSecretCodec(cfg)
	if err != nil {
		t.Fatal(err)
	}
	fixture := ddStartLocalSSH(t, input.NodeID, input.Early, input.Final)
	fixture.mu.Lock()
	fixture.restoreEnabled = true
	fixture.mu.Unlock()
	oldTransport := http.DefaultTransport
	defer func() { http.DefaultTransport = oldTransport }()
	build := func(server *ddLocalHTTPServer) *Controller {
		http.DefaultTransport = oldTransport
		c, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: server, NodePollingScheduler: &buildControllerScheduler{}})
		http.DefaultTransport = ddReleaseFixture(input.Release, oldTransport)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	c := build(&ddLocalHTTPServer{ready: make(chan struct{})})
	host, portText, _ := net.SplitHostPort(fixture.listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	if _, err = c.Services.NodeUpdater.UpdateNode(ctx, input.NodeID, nodes.UpdateNodePatch{Host: &host, SSHPort: &port}); err != nil {
		t.Fatal(err)
	}
	observed, err := c.connectionManager.ObserveHostKey(ctx, input.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	trust, err := c.nodeRepository.ReadSSHTrust(ctx, input.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.Services.NodeHostKeyConfirmer.ConfirmHostKey(ctx, input.NodeID, nodes.ConfirmHostKeyInput{ExpectedVersion: trust.Version, Endpoint: observed.Endpoint, Algorithm: observed.Algorithm, Fingerprint: observed.Fingerprint}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Services.NodeSSHTester.TestNodeSSH(ctx, input.NodeID); err != nil {
		t.Fatal(err)
	}
	c.dispatcher.Start(ctx)
	first, err := c.nodeDD.StartDD(ctx, input.NodeID, input.Options)
	if err != nil {
		c.dispatcher.Shutdown()
		t.Fatal(err)
	}
	fixture.releaseOnce.Do(func() { close(fixture.release) })
	taskStore := storetasks.NewRepository(db, storecore.NewTransactor(db))
	for {
		observed, readErr := taskStore.Get(ctx, first.ID)
		if readErr != nil || observed.Status == contracttask.StatusFailed || ctx.Err() != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	c.dispatcher.Shutdown()
	var result dd.Result
	json.Unmarshal(first.Payload, &result)
	file, err := os.Open(input.Final)
	if err != nil {
		t.Fatal(err)
	}
	var original backup.NodeRestoreResult
	_, restoreErr := c.nodeRecovery.ExecuteRestore(ctx, input.NodeID, result.Attempts.Restore.ID, file, func(value backup.NodeRestoreResult) error { original = value; return nil })
	file.Close()
	if restoreErr == nil || original.Preparation == nil || original.Alignment == nil || original.Installed != nil || fixture.imports() != 0 {
		t.Fatalf("expected original preparation/alignment before failed plan upload: %v", restoreErr)
	}
	// Missing original alignment cannot authorize a first import. An unknown
	// Node receipt permits only the one original-ID observation, before upload.
	unavailable := original
	unavailable.Alignment = nil
	calls := fixture.calls()
	_, err = c.nodeRecovery.ExecutePreparedRestore(ctx, input.NodeID, original.Preparation.RestoreID, nil, unavailable, func(backup.NodeRestoreResult) error { t.Fatal("missing original was consumed"); return nil })
	if err == nil || fixture.calls() != calls {
		t.Fatal("missing alignment reached the Node")
	}
	fixture.mu.Lock()
	fixture.restoreReceipt.Outcome = "unknown"
	fixture.mu.Unlock()
	_, err = c.nodeRecovery.ExecutePreparedRestore(ctx, input.NodeID, original.Preparation.RestoreID, nil, original, func(backup.NodeRestoreResult) error { t.Fatal("unknown original was consumed"); return nil })
	if err == nil || fixture.calls() != calls+1 || fixture.imports() != 0 || fixture.restorePrepares() != 1 {
		t.Fatal("unknown preparation did more than read its original receipt")
	}
	fixture.mu.Lock()
	fixture.restoreReceipt.Outcome = "prepared"
	fixture.mu.Unlock()
	plan, err := dd.BuildManagementPlan(ctx, input.NodeID, input.Options.Bootstrap, input.Final, filepath.Dir(input.Database), bootstrap.NewGitHubResolver())
	if err != nil {
		t.Fatal(err)
	}
	// Save only this isolated fixture's preceding DD facts in its actual plan.
	planPath := filepath.Join(filepath.Dir(input.Database), "node-dd-plans", first.ID, "plan.json")
	raw, err = os.ReadFile(planPath)
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]json.RawMessage
	json.Unmarshal(raw, &record)
	for _, step := range []*dd.Step{&result.Attempts.Capture, &result.Attempts.Freeze, &result.Attempts.Prepare, &result.Attempts.Reboot, &result.Attempts.Bootstrap} {
		step.Attempted, step.Completed, step.Outcome = true, true, "complete"
	}
	if input.OriginalInstaller != nil {
		result.Installer = *input.OriginalInstaller
	}
	result.Attempts.Restore.Attempted, result.Attempts.Restore.Outcome = true, "partial"
	result.Outcome, result.Phase, result.ErrorCode = "unknown", "restore", "dd.restore_not_complete"
	fixture.mu.Lock()
	fixture.installationID = result.InstallationID
	fixture.finalSystem, fixture.allowPlanUpload = true, true
	fixture.mu.Unlock()
	for key, value := range map[string]any{"result": result, "management": plan, "early_path": input.Early, "final_path": input.Final, "restore_result": original, "restore_preparation_attempted": true, "import_attempted": false} {
		record[key], _ = json.Marshal(value)
	}
	raw, _ = json.Marshal(record)
	if err = os.WriteFile(planPath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(result)
	if err = taskStore.UpdatePayload(ctx, first.ID, raw, "restore", 60); err != nil {
		t.Fatal(err)
	}
	if _, err = taskStore.UpdateStatus(ctx, first.ID, contracttask.StatusFailed, "restore", 60); err != nil {
		t.Fatal(err)
	}
	first, _ = taskStore.Get(ctx, first.ID)
	if err = c.connectionManager.CloseConnection(input.NodeID); err != nil {
		t.Fatal(err)
	}
	// A new composition cannot reuse the initial in-memory admission.
	server := &ddLocalHTTPServer{ready: make(chan struct{})}
	c = build(server)
	run, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- StartController(run, c) }()
	select {
	case <-server.ready:
	case err := <-done:
		stop()
		t.Fatalf("start: %v", err)
	case <-ctx.Done():
		stop()
		<-done
		t.Fatal(ctx.Err())
	}
	defer func() { stop(); <-done }()
	request := func(method, path string, body string, want int) contracttask.Task {
		req, _ := http.NewRequestWithContext(ctx, method, server.server.URL+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var envelope struct {
			Data contracttask.Task `json:"data"`
		}
		if resp.StatusCode != want || json.NewDecoder(resp.Body).Decode(&envelope) != nil {
			t.Fatalf("%s %s: status=%d", method, path, resp.StatusCode)
		}
		return envelope.Data
	}
	calls = fixture.calls()
	request("GET", "/api/v1/tasks/"+first.ID, "", 200)
	if fixture.calls() != calls {
		t.Fatal("GET replayed a Node operation")
	}
	resume := request("POST", "/api/v1/tasks/"+first.ID+"/dd/resume", `{"confirm":true}`, 202)
	wait := func(id string) contracttask.Task {
		for {
			task, err := taskStore.Get(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if task.Status == contracttask.StatusFailed || task.Status == contracttask.StatusSuccess {
				return task
			}
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	completed := wait(resume.ID)
	if fixture.imports() != 1 || fixture.restorePrepares() != 1 {
		json.Unmarshal(completed.Payload, &result)
		t.Fatalf("prepared DD resume must import once without reprepare: imports=%d prepares=%d phase=%s code=%s", fixture.imports(), fixture.restorePrepares(), result.Phase, result.ErrorCode)
	}
	fixture.mu.Lock()
	importPlan := fixture.importPlan
	fixture.mu.Unlock()
	if !reflect.DeepEqual(importPlan.Basis, *original.Alignment) || importPlan.RestoreID != original.Preparation.RestoreID || importPlan.PackageSHA256 != original.Source.PackageSHA256 {
		t.Fatal("first import changed original basis/association")
	}
	raw, _ = os.ReadFile(planPath)
	json.Unmarshal(raw, &record)
	var continued backup.NodeRestoreResult
	json.Unmarshal(record["restore_result"], &continued)
	if !reflect.DeepEqual(continued.Contributions, original.Contributions) || !reflect.DeepEqual(continued.Alignment, original.Alignment) {
		t.Fatal("continuation recomputed original alignment or ingested contributions again")
	}
	json.Unmarshal(completed.Payload, &result)
	if input.OriginalInstaller != nil && !reflect.DeepEqual(result.Installer, *input.OriginalInstaller) {
		t.Fatal("old reboot/final-system record was rebound to current installer")
	}
	if len(record["installer_artifacts"]) != 0 || fixture.artifactDownloads != 0 || fixture.prepares() != 1 {
		t.Fatal("old reboot/final-system continuation retrofitted artifacts or prepared again")
	}
	if completed.Status != contracttask.StatusFailed || result.Phase != "verify" || result.Outcome != "partial" {
		t.Fatal("fixture without telemetry must not claim complete DD")
	}
	next := request("POST", "/api/v1/tasks/"+resume.ID+"/dd/resume", `{"confirm":true}`, 202)
	wait(next.ID)
	if fixture.imports() != 1 || fixture.restorePrepares() != 1 {
		t.Fatal("later explicit continuation replayed an attempted operation")
	}
	preserved, _ := taskStore.Get(ctx, first.ID)
	if !bytes.Equal(preserved.Payload, first.Payload) {
		t.Fatal("original failed Task history changed")
	}
	raw, _ = json.MarshalIndent(map[string]any{"proof_boundary": "real local restore provider/HTTP/SQLite/Dispatcher/SSH-SFTP; prior final system/bootstrap and Node command outcomes are isolated fixtures; no VM/full DD proof", "root_task_id": first.ID, "resume_task_id": resume.ID, "next_task_id": next.ID, "prepare_calls": fixture.restorePrepares(), "import_calls": fixture.imports(), "original_restore": original, "continued_restore": continued, "import_plan": importPlan, "missing_alignment": "no Node calls", "unknown_preparation": "one original-ID status read; no prepare/upload/import", "outcome": result.Outcome, "old_installer_bundle": result.Installer.BundleSHA256, "artifact_downloads": fixture.artifactDownloads, "old_task_history": "preserved"}, "", "  ")
	if err = os.WriteFile(filepath.Join(input.Evidence, "prepared-restore-result.json"), append(raw, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

type ddLocalHTTPServer struct {
	ready  chan struct{}
	server *httptest.Server
}

func (s *ddLocalHTTPServer) Start(ctx context.Context, h http.Handler) error {
	s.server = httptest.NewServer(h)
	close(s.ready)
	<-ctx.Done()
	s.server.Close()
	return nil
}

type ddRoundTripper func(*http.Request) (*http.Response, error)

func (f ddRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func ddReleaseFixture(release bootstrap.Release, local http.RoundTripper) http.RoundTripper {
	assets := []map[string]any{}
	manifestAssets := []map[string]string{}
	for _, program := range []map[string]bootstrap.Asset{release.CLI, release.Agent} {
		for _, arch := range []string{"amd64", "arm64"} {
			a := program[arch]
			assets = append(assets, map[string]any{"id": a.ID, "name": a.Name, "browser_download_url": a.URL, "digest": "sha256:" + a.SHA256, "size": a.Size})
			manifestAssets = append(manifestAssets, map[string]string{"name": a.Name, "sha256": a.SHA256})
		}
	}
	manifest, _ := json.Marshal(map[string]any{"version": release.Tag, "source_commit": release.Commit, "assets": manifestAssets})
	hash := sha256.Sum256(manifest)
	manifestURL := "https://github.com/wcyws/xui-releases/releases/download/" + release.Tag + "/manifest.json"
	assets = append(assets, map[string]any{"id": int64(1), "name": "manifest.json", "browser_download_url": manifestURL, "digest": "sha256:" + hex.EncodeToString(hash[:]), "size": len(manifest)})
	return ddRoundTripper(func(r *http.Request) (*http.Response, error) {
		var value any
		switch {
		case r.URL.String() == manifestURL:
			return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(manifest)), Header: make(http.Header)}, nil
		case r.URL.Host == "api.github.com" && strings.HasSuffix(r.URL.Path, "/releases/tags/"+release.Tag):
			value = map[string]any{"id": release.ID, "tag_name": release.Tag, "draft": false, "assets": assets}
		case r.URL.Host == "api.github.com" && strings.HasSuffix(r.URL.Path, "/git/ref/tags/"+release.Tag):
			value = map[string]any{"object": map[string]string{"type": "commit", "sha": release.MetadataCommit}}
		case r.URL.Host == "api.github.com" && strings.HasSuffix(r.URL.Path, "/contents/releases/"+release.Tag+".json") && r.URL.Query().Get("ref") == release.MetadataCommit:
			value = map[string]string{"encoding": "base64", "content": base64.StdEncoding.EncodeToString(manifest)}
		case r.URL.Hostname() == "127.0.0.1":
			return local.RoundTrip(r)
		default:
			return nil, errors.New("local DD fixture refuses non-fixture network")
		}
		b, _ := json.Marshal(value)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b)), Header: make(http.Header)}, nil
	})
}

type ddLocalSSH struct {
	listener                                              net.Listener
	config                                                *ssh.ServerConfig
	directory, nodeID, early, final, finalSHA, earlySHA   string
	manifest                                              events.RuntimeManifest
	finalManifest                                         events.RuntimeManifest
	mu                                                    sync.Mutex
	commands                                              []string
	prepareCount                                          int
	preparing, release                                    chan struct{}
	releaseOnce                                           sync.Once
	connections                                           map[net.Conn]bool
	restoreEnabled, allowPlanUpload, finalSystem          bool
	installationID                                        string
	restorePrepareCount, importCount                      int
	preparation                                           command.StatePreparation
	importPlan                                            command.StateImportPlan
	restoreReceipt                                        command.StateRestoreResult
	artifactPrepare, artifactBlocking                     bool
	artifactRemote, artifactPath, artifactSHA             string
	artifactSize                                          int64
	artifactBlocked, artifactRelease                      chan struct{}
	artifactBlockOnce, artifactReleaseOnce                sync.Once
	artifactDownloads, rebootCount, sftpReads, sftpWrites int
	controllerDirectory, artifactRoot                     string
	rebootAfterPreserved                                  bool
}

func ddStartLocalSSH(t *testing.T, nodeID, early, final string) *ddLocalSSH {
	t.Helper()
	dir := t.TempDir()
	copy := func(from, name string) string {
		b, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, name)
		if err = os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	s := &ddLocalSSH{directory: dir, nodeID: nodeID, early: copy(early, "export.tar.gz"), final: copy(final, "final.tar.gz"), preparing: make(chan struct{}), release: make(chan struct{}), artifactBlocked: make(chan struct{}), artifactRelease: make(chan struct{}), connections: map[net.Conn]bool{}}
	s.earlySHA, _ = events.FileSHA256(context.Background(), s.early)
	s.finalSHA, _ = events.FileSHA256(context.Background(), s.final)
	f, err := os.Open(s.early)
	if err != nil {
		t.Fatal(err)
	}
	pack, err := events.StageRuntimePackage(context.Background(), f, dir)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	s.manifest = pack.Manifest
	pack.Cleanup()
	f, err = os.Open(s.final)
	if err != nil {
		t.Fatal(err)
	}
	pack, err = events.StageRuntimePackage(context.Background(), f, dir)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	s.finalManifest = pack.Manifest
	snapshot, err := events.SnapshotPackage(pack)
	if err != nil {
		t.Fatal(err)
	}
	s.preparation = command.StatePreparation{NodeID: nodeID, PackageSHA256: s.finalSHA, Package: snapshot, Start: snapshot, CutAt: &pack.Manifest.CutAt, CoreStoppedAt: &pack.Manifest.CoreStoppedAt, CertificateJobsDrained: true}
	pack.Cleanup()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	s.config = &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		if meta.User() != "root" || len(p) == 0 {
			return nil, errors.New("saved root password required")
		}
		return nil, nil
	}}
	s.config.AddHostKey(signer)
	s.listener, err = net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		s.releaseOnce.Do(func() { close(s.release) })
		s.artifactReleaseOnce.Do(func() { close(s.artifactRelease) })
		s.listener.Close()
		s.mu.Lock()
		defer s.mu.Unlock()
		for c := range s.connections {
			c.Close()
		}
	})
	go func() {
		for {
			c, err := s.listener.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.connections[c] = true
			s.mu.Unlock()
			go s.serve(c)
		}
	}()
	return s
}
func (s *ddLocalSSH) calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.commands) + s.sftpReads + s.sftpWrites
}
func (s *ddLocalSSH) prepares() int { s.mu.Lock(); defer s.mu.Unlock(); return s.prepareCount }
func (s *ddLocalSSH) imports() int  { s.mu.Lock(); defer s.mu.Unlock(); return s.importCount }
func (s *ddLocalSSH) restorePrepares() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.restorePrepareCount
}
func (s *ddLocalSSH) serve(conn net.Conn) {
	defer conn.Close()
	defer func() { s.mu.Lock(); delete(s.connections, conn); s.mu.Unlock() }()
	_, channels, requests, err := ssh.NewServerConn(conn, s.config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)
	for next := range channels {
		if next.ChannelType() != "session" {
			next.Reject(ssh.UnknownChannelType, "session only")
			continue
		}
		channel, requests, err := next.Accept()
		if err != nil {
			return
		}
		go s.session(channel, requests)
	}
}
func (s *ddLocalSSH) session(ch ssh.Channel, requests <-chan *ssh.Request) {
	defer ch.Close()
	for req := range requests {
		if req.Type == "subsystem" {
			var p struct{ Name string }
			if ssh.Unmarshal(req.Payload, &p) != nil || p.Name != "sftp" {
				req.Reply(false, nil)
				return
			}
			req.Reply(true, nil)
			server := sftp.NewRequestServer(ch, sftp.Handlers{FileGet: ddLocalDisk{s}, FilePut: ddLocalDisk{s}})
			server.Serve()
			server.Close()
			return
		}
		if req.Type != "exec" {
			req.Reply(false, nil)
			continue
		}
		var p struct{ Command string }
		if ssh.Unmarshal(req.Payload, &p) != nil {
			return
		}
		req.Reply(true, nil)
		s.mu.Lock()
		s.commands = append(s.commands, p.Command)
		restoreEnabled, installationID := s.restoreEnabled, s.installationID
		s.mu.Unlock()
		var value any
		status := 0
		switch {
		case p.Command == "true":
		case p.Command == "uname":
			io.WriteString(ch, "Linux\n")
		case p.Command == "cat /etc/os-release":
			io.WriteString(ch, "ID=debian\nVERSION_ID=12\n")
		case p.Command == "/bin/sh -s":
			b, _ := io.ReadAll(ch)
			if bytes.Contains(b, []byte("XUI_DD_TARGET")) {
				s.mu.Lock()
				final := s.finalSystem
				s.mu.Unlock()
				if final {
					io.WriteString(ch, "XUI_DD_TARGET\t13\tamd64\t/dev/vda\tfixture-final-disk\t/dev/vda1\tfixture-final-boot\tBIOS\n")
				} else {
					io.WriteString(ch, "XUI_DD_TARGET\t12\tamd64\t/dev/vda\tfixture-disk\t/dev/vda1\tfixture-old-boot\tBIOS\n")
				}
			} else if bytes.Contains(b, []byte("XUI_DD_PREPARED")) {
				s.mu.Lock()
				s.prepareCount++
				s.mu.Unlock()
				close(s.preparing)
				<-s.release
				s.mu.Lock()
				artifacts := s.artifactPrepare
				s.mu.Unlock()
				if artifacts {
					reply, err := s.artifactReply(b)
					if err != nil {
						status = 1
					} else {
						ch.Write(reply)
					}
				} else {
					io.WriteString(ch, "XUI_DD_PREPARE_FAILED\n")
					io.WriteString(ch.Stderr(), "private-installer-output\n")
					status = 1
				}
			} else {
				status = 1
			}
		case p.Command == "xnode state export --json":
			value = command.StateExportResult{Path: s.early, CreatedAt: s.manifest.CreatedAt, CutAt: s.manifest.CutAt, CoreStoppedAt: s.manifest.CoreStoppedAt}
		case strings.HasPrefix(p.Command, "xnode state cleanup --json --file "):
			value = map[string]bool{"removed": true}
		case p.Command == "xnode state inbox --json":
			path := filepath.Join(s.directory, "inbox")
			os.MkdirAll(path, 0700)
			value = map[string]string{"path": path}
		case strings.HasPrefix(p.Command, "xnode state preview --json --file "):
			if restoreEnabled {
				value = s.finalManifest
			} else {
				value = s.manifest
			}
		case p.Command == "cat /var/lib/xui/dd-installation.json" && restoreEnabled:
			b, _ := json.Marshal(map[string]string{"installation_id": installationID, "node_id": s.nodeID, "os_version": "13", "architecture": "amd64", "disk": "/dev/vda", "installer_commit": dd.InstallerCommit})
			ch.Write(b)
		case p.Command == "systemctl reboot --no-block":
			s.mu.Lock()
			s.rebootCount++
			artifacts := s.artifactPrepare
			directory, root, digest, size := s.controllerDirectory, s.artifactRoot, s.artifactSHA, s.artifactSize
			s.mu.Unlock()
			if !artifacts {
				status = 1
			}
			if artifacts {
				// Observe the actual original private record when reboot reaches
				// the SSH server. This observation does not gate the product.
				var record struct {
					Artifacts struct {
						Retrieved bool   `json:"retrieved"`
						LocalPath string `json:"local_path"`
						SHA256    string `json:"sha256"`
						Size      int64  `json:"size"`
					} `json:"installer_artifacts"`
				}
				raw, err := os.ReadFile(filepath.Join(directory, "node-dd-plans", root, "plan.json"))
				if err == nil && json.Unmarshal(raw, &record) == nil {
					local, err := os.ReadFile(record.Artifacts.LocalPath)
					hash := sha256.Sum256(local)
					s.mu.Lock()
					s.rebootAfterPreserved = err == nil && record.Artifacts.Retrieved && record.Artifacts.SHA256 == digest && record.Artifacts.Size == size && int64(len(local)) == size && hex.EncodeToString(hash[:]) == digest
					s.mu.Unlock()
				}
			}
		case strings.HasPrefix(p.Command, "xnode state prepare --json --id ") && restoreEnabled:
			fields := strings.Fields(p.Command)
			s.mu.Lock()
			s.restorePrepareCount++
			s.preparation.RestoreID = strings.Trim(fields[5], "'")
			s.restoreReceipt = command.StateRestoreResult{RestoreID: s.preparation.RestoreID, NodeID: s.nodeID, PackageSHA256: s.finalSHA, Outcome: "prepared", Phase: "alignment", AgentStopped: true, HandlersDrained: true, OwnerDrained: true, DatabaseClosed: true}
			value = s.preparation
			s.mu.Unlock()
		case strings.HasPrefix(p.Command, "xnode state status --json --id ") && restoreEnabled:
			s.mu.Lock()
			value = s.restoreReceipt
			s.mu.Unlock()
		case strings.HasPrefix(p.Command, "xnode state import --json < ") && restoreEnabled:
			raw, err := os.ReadFile(filepath.Join(s.directory, "inbox", "plan.json"))
			if err != nil {
				status = 1
				break
			}
			s.mu.Lock()
			json.Unmarshal(raw, &s.importPlan)
			s.importCount++
			s.restoreReceipt.Outcome, s.restoreReceipt.Phase = "complete", "complete"
			s.restoreReceipt.DatabaseInstalled, s.restoreReceipt.AlignmentInstalled, s.restoreReceipt.EnforcementComplete = true, true, true
			s.restoreReceipt.RevisionID, s.restoreReceipt.AgentPIDAfter, s.restoreReceipt.CoreBootID = s.finalManifest.RevisionID, 2, "fixture-core-boot"
			value = s.restoreReceipt
			s.mu.Unlock()
		case strings.HasPrefix(p.Command, "xnode state dd-freeze --json --id ") || strings.HasPrefix(p.Command, "xnode state dd-freeze-status --json --id "):
			fields := strings.Fields(p.Command)
			id := ""
			for i, v := range fields {
				if v == "--id" && i+1 < len(fields) {
					id = strings.Trim(fields[i+1], "'")
				}
			}
			value = backup.NodeFreezeResult{OperationID: id, NodeID: s.nodeID, SourcePackageSHA256: s.earlySHA, PackageSHA256: s.finalSHA, Phase: "complete", Outcome: "frozen", Path: s.final, CutAt: &s.finalManifest.CutAt, CoreStoppedAt: &s.finalManifest.CoreStoppedAt, CertificateJobsDrained: true, AgentPIDBefore: 1, AgentStopped: true, HandlersDrained: true, OwnerDrained: true, DatabaseClosed: true}
		default:
			status = 1
		}
		if value != nil {
			b, _ := json.Marshal(value)
			wire, _ := json.Marshal(command.CommandResponse{Type: command.ResponseType, RequestID: "isolated-dd-response", OK: true, Data: b})
			ch.Write(append(wire, '\n'))
		}
		var code [4]byte
		binary.BigEndian.PutUint32(code[:], uint32(status))
		ch.SendRequest("exit-status", false, code[:])
		return
	}
}

type ddLocalDisk struct{ s *ddLocalSSH }

func (d ddLocalDisk) Fileread(r *sftp.Request) (io.ReaderAt, error) {
	d.s.mu.Lock()
	d.s.sftpReads++
	artifact := r.Filepath == d.s.artifactRemote && d.s.artifactRemote != ""
	path := d.s.artifactPath
	if artifact {
		d.s.artifactDownloads++
	}
	d.s.mu.Unlock()
	if artifact {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		return ddArtifactReader{File: f, s: d.s}, nil
	}
	if r.Filepath != d.s.early && r.Filepath != d.s.final {
		return nil, os.ErrPermission
	}
	return os.Open(r.Filepath)
}
func (d ddLocalDisk) Filewrite(r *sftp.Request) (io.WriterAt, error) {
	d.s.mu.Lock()
	d.s.sftpWrites++
	planAllowed := d.s.allowPlanUpload
	d.s.mu.Unlock()
	if r.Filepath != filepath.Join(d.s.directory, "inbox", "selected.tar.gz") && !(planAllowed && r.Filepath == filepath.Join(d.s.directory, "inbox", "plan.json")) {
		return nil, os.ErrPermission
	}
	return os.OpenFile(r.Filepath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
}

// The Node command is an explicit fixture. Only the once-created private tar,
// associated receipt and authenticated SFTP byte transfer are real here.
func (s *ddLocalSSH) artifactReply(stdin []byte) ([]byte, error) {
	match := regexp.MustCompile(`printf %s '([A-Za-z0-9+/=]+)' \| base64 -d > "\$work/artifacts/association.json"`).FindSubmatch(stdin)
	if len(match) != 2 {
		return nil, errors.New("same prepare association missing")
	}
	association, err := base64.StdEncoding.DecodeString(string(match[1]))
	if err != nil {
		return nil, err
	}
	var fields map[string]string
	if json.Unmarshal(association, &fields) != nil || fields["node_id"] != s.nodeID {
		return nil, errors.New("fixture association differs")
	}
	kernel := bytes.Repeat([]byte("same prepared fixture kernel bytes\n"), 160000)
	initrd := []byte("fixture modified initrd; no installer or ABI proof\n")
	kernelHash, initrdHash := sha256.Sum256(kernel), sha256.Sum256(initrd)
	manifest := fmt.Sprintf("path\turl\tsha256\tsize\tsource_mode\tprivate_mode\ninputs/kernel\thttps://fixture.invalid/linux\t%x\t%d\t644\t600\noutputs/initrd.modified.gz\t-\t%x\t%d\t644\t600\n", kernelHash, len(kernel), initrdHash, len(initrd))
	var archive bytes.Buffer
	w := tar.NewWriter(&archive)
	for _, dir := range []string{"artifacts/", "artifacts/inputs/", "artifacts/outputs/"} {
		if err := w.WriteHeader(&tar.Header{Name: dir, Typeflag: tar.TypeDir, Mode: 0700}); err != nil {
			return nil, err
		}
	}
	for _, file := range []struct {
		name string
		raw  []byte
	}{{"artifacts/association.json", association}, {"artifacts/manifest.tsv", []byte(manifest)}, {"artifacts/inputs/kernel", kernel}, {"artifacts/outputs/initrd.modified.gz", initrd}} {
		if err := w.WriteHeader(&tar.Header{Name: file.name, Typeflag: tar.TypeReg, Mode: 0600, Size: int64(len(file.raw))}); err != nil {
			return nil, err
		}
		if _, err := w.Write(file.raw); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	path := filepath.Join(s.directory, "artifacts.tar")
	if err := os.WriteFile(path, archive.Bytes(), 0600); err != nil {
		return nil, err
	}
	hash := sha256.Sum256(archive.Bytes())
	s.mu.Lock()
	s.artifactRemote, s.artifactPath, s.artifactSHA, s.artifactSize = "/var/tmp/xui-dd/"+fields["installation_id"]+"/artifacts.tar", path, hex.EncodeToString(hash[:]), int64(archive.Len())
	s.artifactRoot = fields["root_task_id"]
	s.mu.Unlock()
	return []byte(fmt.Sprintf("XUI_DD_PREPARED\t%s\t%s\t%s\t%x\t%x\thttps://fixture.invalid/linux\thttps://fixture.invalid/initrd.gz\t\nXUI_DD_ARTIFACTS\t%s\t%x\t%d\n", fields["installation_id"], dd.InstallerCommit, fields["source_bundle_sha256"], kernelHash, initrdHash, match[1], hash, archive.Len())), nil
}

type ddArtifactReader struct {
	*os.File
	s *ddLocalSSH
}

func (r ddArtifactReader) ReadAt(p []byte, offset int64) (int, error) {
	r.s.mu.Lock()
	block := r.s.artifactBlocking
	r.s.mu.Unlock()
	if block && offset >= 2*1024*1024 {
		r.s.artifactBlockOnce.Do(func() { close(r.s.artifactBlocked) })
		<-r.s.artifactRelease
		return 0, io.ErrClosedPipe
	}
	return r.File.ReadAt(p, offset)
}
