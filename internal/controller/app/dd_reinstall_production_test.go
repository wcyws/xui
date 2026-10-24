package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"github.com/wcyws/xui/internal/contracts/command"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/dd"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/node/events"
	"golang.org/x/crypto/ssh"
)

type ddLocalInput struct {
	Database string            `json:"database"`
	KeyFile  string            `json:"key_file"`
	Early    string            `json:"early_package"`
	Final    string            `json:"final_package"`
	NodeID   string            `json:"node_id"`
	Release  bootstrap.Release `json:"release"`
	Options  dd.Options        `json:"options"`
	Evidence string            `json:"evidence_directory"`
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
	for _, id := range []string{first.ID, resumed.ID} {
		var payload string
		db.QueryRow("SELECT payload FROM tasks WHERE id=?", id).Scan(&payload)
		if strings.Contains(payload, fixture.directory) || strings.Contains(payload, "private-installer-output") || strings.Contains(payload, "CoreConfig") || strings.Contains(payload, "Snapshot") {
			t.Fatal("private installer/source escaped into Task")
		}
	}
	b, _ := json.MarshalIndent(map[string]any{"proof_boundary": "real local HTTP/SQLite/Dispatcher/providers with isolated SSH/SFTP command fixture; no VM or full DD proof", "root_task_id": first.ID, "resume_task_id": resumed.ID, "tasks_before": before, "tasks_after": after, "prepare_calls": fixture.prepares(), "final_package_sha256": fixture.finalSHA, "controller_shutdown": "natural context cancellation; all StartController holders drained", "new_controller_get": "no Node calls/replay; original unknown preserved"}, "", "  ")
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
	raw, _ = json.MarshalIndent(map[string]any{"proof_boundary": "real local restore provider/HTTP/SQLite/Dispatcher/SSH-SFTP; prior final system/bootstrap and Node command outcomes are isolated fixtures; no VM/full DD proof", "root_task_id": first.ID, "resume_task_id": resume.ID, "next_task_id": next.ID, "prepare_calls": fixture.restorePrepares(), "import_calls": fixture.imports(), "original_restore": original, "continued_restore": continued, "import_plan": importPlan, "missing_alignment": "no Node calls", "unknown_preparation": "one original-ID status read; no prepare/upload/import", "outcome": result.Outcome}, "", "  ")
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
	listener                                            net.Listener
	config                                              *ssh.ServerConfig
	directory, nodeID, early, final, finalSHA, earlySHA string
	manifest                                            events.RuntimeManifest
	finalManifest                                       events.RuntimeManifest
	mu                                                  sync.Mutex
	commands                                            []string
	prepareCount                                        int
	preparing, release                                  chan struct{}
	releaseOnce                                         sync.Once
	connections                                         map[net.Conn]bool
	restoreEnabled, allowPlanUpload, finalSystem        bool
	installationID                                      string
	restorePrepareCount, importCount                    int
	preparation                                         command.StatePreparation
	importPlan                                          command.StateImportPlan
	restoreReceipt                                      command.StateRestoreResult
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
	s := &ddLocalSSH{directory: dir, nodeID: nodeID, early: copy(early, "export.tar.gz"), final: copy(final, "final.tar.gz"), preparing: make(chan struct{}), release: make(chan struct{}), connections: map[net.Conn]bool{}}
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
func (s *ddLocalSSH) calls() int    { s.mu.Lock(); defer s.mu.Unlock(); return len(s.commands) }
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
				io.WriteString(ch, "XUI_DD_PREPARE_FAILED\n")
				io.WriteString(ch.Stderr(), "private-installer-output\n")
				status = 1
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
	if r.Filepath != d.s.early && r.Filepath != d.s.final {
		return nil, os.ErrPermission
	}
	return os.Open(r.Filepath)
}
func (d ddLocalDisk) Filewrite(r *sftp.Request) (io.WriterAt, error) {
	d.s.mu.Lock()
	planAllowed := d.s.allowPlanUpload
	d.s.mu.Unlock()
	if r.Filepath != filepath.Join(d.s.directory, "inbox", "selected.tar.gz") && !(planAllowed && r.Filepath == filepath.Join(d.s.directory, "inbox", "plan.json")) {
		return nil, os.ErrPermission
	}
	return os.OpenFile(r.Filepath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
}
