//go:build linux

package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app/spa"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/singbox"
)

const proofSourceTag = "v0.1.7-pm07.16"
const proofSourceCommit = "ce104e1782d2ab81ccac18d5369db28c8efb179f"
const proofReleaseRepo = "wcyws/xui-releases"

type managementProofPair struct {
	sourceTag, sourceCommit, sourceMetadata string
	sourceID                                int64
	targetTag, coreVersion, coreSHA256      string
}

func TestManagementUpdateHTTPProduction(t *testing.T) {
	testManagementUpdateHTTPProduction(t, managementProofPair{
		sourceTag: proofSourceTag, sourceCommit: proofSourceCommit, sourceID: 461221102,
		targetTag: "management-v0.1.7-pm07.17", coreVersion: "1.14.5",
		coreSHA256: "c90cb751197910feabc43026491e451b8ed1800ef7d493d1e31cd32a0b6a4383",
	})
}

func TestManagementUpdateExistingSingBoxHTTPProduction(t *testing.T) {
	testManagementUpdateHTTPProduction(t, managementProofPair{
		sourceTag: "v0.1.7-pm07.7", sourceCommit: "c71dec65709e8374673db64ee56186e75e7e12c4",
		sourceMetadata: "beceffcb5ef9c1bfdb498abf738de8a25eedda73", sourceID: 457629666,
		targetTag: "management-v0.1.7-pm07.18", coreVersion: "1.14.4",
		coreSHA256: "1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a",
	})
}

func TestManagementUpdateFromManagementReleaseHTTPProduction(t *testing.T) {
	testManagementUpdateHTTPProduction(t, managementProofPair{
		sourceTag: "management-v0.1.7-pm07.18", sourceCommit: "5e505bc68809416f8d63204a0bce38b0ea1ba022",
		sourceMetadata: "c5ae31e7a103e1053c00887bf9e7211e7732bdfa", sourceID: 461271357,
		targetTag: "management-v0.1.7-pm07.19", coreVersion: "1.14.4",
		coreSHA256: "1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a",
	})
}

func TestManagementUpdateFromManagement18To23HTTPProduction(t *testing.T) {
	testManagementUpdateHTTPProduction(t, managementProofPair{
		sourceTag: "management-v0.1.7-pm07.18", sourceCommit: "5e505bc68809416f8d63204a0bce38b0ea1ba022",
		sourceMetadata: "c5ae31e7a103e1053c00887bf9e7211e7732bdfa", sourceID: 461271357,
		targetTag: "management-v0.1.7-pm07.23", coreVersion: "1.14.4",
		coreSHA256: "1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a",
	})
}

// Build and start the production Controller against real SQLite and authenticated
// loopback SSH. GitHub release responses are explicitly supplied by the test.
// The default remote receipt is synthetic. The optional isolated runner executes
// the exact command and stdin instead, through a separate private Node root.
func testManagementUpdateHTTPProduction(t *testing.T, pair managementProofPair) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	proofDir := os.Getenv("XUI_MANAGEMENT_PROOF_DIR")
	runner := os.Getenv("XUI_MANAGEMENT_NODE_RUNNER")
	installOnly := os.Getenv("XUI_MANAGEMENT_INSTALL_ONLY") == "1"
	browser := os.Getenv("XUI_MANAGEMENT_BROWSER_RUNNER")
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	record := func(name string, raw []byte) {
		t.Helper()
		if proofDir != "" {
			must(os.WriteFile(filepath.Join(proofDir, name), raw, 0600))
		}
	}
	oldRelease := makeManagementProofRelease(pair.sourceTag, pair.sourceCommit, pair.sourceID, nil)
	newRelease := makeManagementProofRelease(pair.targetTag, strings.Repeat("a", 40), 44017, nil)
	if runner != "" {
		oldRelease = makeManagementProofRelease(oldRelease.tag, oldRelease.source, oldRelease.id, managementProofDigests(t, proofDir, oldRelease.tag))
		newRelease = makeManagementProofRelease(newRelease.tag, newRelease.source, newRelease.id, managementProofDigests(t, proofDir, newRelease.tag))
	}
	if pair.sourceMetadata != "" {
		oldRelease.metadata = pair.sourceMetadata
	}
	var releaseAvailable atomic.Bool
	var wrongSourceID atomic.Bool
	var releaseReads atomic.Int32
	releaseTransport := managementProofTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/repos/"+proofReleaseRepo+"/releases/tags/"+newRelease.tag && !releaseAvailable.Load() {
			return proofHTTPResponse(404, nil), nil
		}
		if r.URL.Host == "api.github.com" || r.URL.Host == "github.com" {
			releaseReads.Add(1)
			source := oldRelease
			if wrongSourceID.Load() {
				source.id++
			}
			for _, release := range []managementProofRelease{source, newRelease} {
				if body, ok := release.response(r.URL.String()); ok {
					return proofHTTPResponse(200, body), nil
				}
			}
		}
		return nil, fmt.Errorf("unexpected release proof request %s", r.URL)
	})

	var commands atomic.Int32
	var nodeID string
	fixture := startCoreFixtureSSH(t, "", func(ctx context.Context, cmd string, stdin []byte) (string, []byte, int) {
		switch cmd {
		case "true":
			return "", nil, 0
		case "uname":
			return "Linux\n", nil, 0
		case "cat /etc/os-release":
			return "ID=debian\nVERSION_ID=12\n", nil, 0
		}
		if cmd != "/bin/sh -s" {
			if runner == "" {
				return "", []byte("unexpected SSH command"), 1
			}
			return runManagementProofCommand(ctx, runner, cmd, stdin)
		}
		number := commands.Add(1)
		if number == 1 {
			record("management-command.sh", stdin)
		}
		frozen := bytes.SplitN(stdin, []byte("<<'XUI_FROZEN_INPUT'\n"), 2)
		var input install.ManagementUpdateInput
		if len(frozen) != 2 || json.Unmarshal(bytes.SplitN(frozen[1], []byte("\n"), 2)[0], &input) != nil ||
			input.NodeID != nodeID || input.SourceRelease != pair.sourceTag || input.NodeRelease != newRelease.tag ||
			input.SourceAgentSHA256 != oldRelease.digest("xnode-agent", "amd64") || input.SourceCLISHA256 != oldRelease.digest("xnode", "amd64") ||
			input.AgentSHA256 != newRelease.digest("xnode-agent", "amd64") || input.CLISHA256 != newRelease.digest("xnode", "amd64") ||
			!bytes.Contains(stdin, []byte(`--proto '=https' --proto-redir '=https'`)) || !bytes.Contains(stdin, []byte(`update-managed --json`)) {
			t.Error("SSH did not receive the exact paired frozen update")
			return "", nil, 1
		}
		if number == 1 {
			parts := strings.Split(string(stdin), "<<'XUI_FROZEN_INPUT'\n")
			var arm64 install.ManagementUpdateInput
			if len(parts) != 3 || json.Unmarshal([]byte(strings.SplitN(parts[2], "\n", 2)[0]), &arm64) != nil ||
				arm64.ManagementUpdateIdentity != input.ManagementUpdateIdentity ||
				arm64.SourceCLISHA256 != oldRelease.digest("xnode", "arm64") || arm64.SourceAgentSHA256 != oldRelease.digest("xnode-agent", "arm64") ||
				arm64.CLISHA256 != newRelease.digest("xnode", "arm64") || arm64.AgentSHA256 != newRelease.digest("xnode-agent", "arm64") {
				t.Error("arm64 download did not receive the same frozen management identity and native digests")
				return "", nil, 1
			}
		}
		if runner != "" && !installOnly && number <= 2 {
			stdout, stderr, status := runManagementProofCommand(ctx, runner, cmd, stdin)
			record(fmt.Sprintf("node-command-%d.stdout.json", number), []byte(stdout))
			record(fmt.Sprintf("node-command-%d.stderr", number), stderr)
			return stdout, stderr, status
		}
		if number == 3 {
			return "", nil, -1
		}
		r := makeManagementProofReceipt(input, oldRelease, newRelease, pair.coreVersion, pair.coreSHA256)
		if number == 2 {
			r.Outcome, r.Phase, r.ErrorCode = "failed", "management-preflight", "management_update.management-preflight_failed"
			r.AgentReplaced, r.RestartRequested, r.CLIReplaced, r.After = false, false, false, nil
		} else if number == 4 {
			r.Outcome, r.Phase, r.ErrorCode = "partial", "management-cli-publish", "management_update.management-cli-publish_failed"
			r.CLIReplaced = false
			r.After.CLI = r.Before.CLI
		} else if number == 5 {
			r.After.Loaded.SHA256 = r.Before.Loaded.SHA256
		} else if number == 6 {
			r.Before.Core.Version = "1.14.5"
			r.Before.Core.BinarySHA256 = "c90cb751197910feabc43026491e451b8ed1800ef7d493d1e31cd32a0b6a4383"
		}
		status := 0
		if r.Outcome != "updated" {
			status = 1
		}
		raw, _ := json.Marshal(r)
		return string(raw), nil, status
	})
	root := t.TempDir()
	config := ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: time.Second, SecretKeyFile: filepath.Join(root, "secret-key")}
	key := make([]byte, 32)
	_, err := rand.Read(key)
	must(err)
	must(os.WriteFile(config.SecretKeyFile, []byte(base64.StdEncoding.EncodeToString(key)), 0600))
	db, err := OpenControllerDB(ctx, config)
	must(err)
	defer db.Close()
	_, err = RunControllerMigrations(ctx, db)
	must(err)
	codec, err := LoadControllerSecretCodec(config)
	must(err)
	server := managementProofServer{ready: make(chan *httptest.Server, 1)}
	spaHandler := http.NotFoundHandler()
	if browser != "" {
		spaHandler, err = spa.NewHandler()
		must(err)
	}
	controller, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: spaHandler, HTTPServer: server})
	must(err)
	originalTransport := http.DefaultTransport
	http.DefaultTransport = releaseTransport
	defer func() { http.DefaultTransport = originalTransport }()
	done := make(chan error, 1)
	go func() { done <- StartController(ctx, controller) }()
	var httpServer *httptest.Server
	select {
	case httpServer = <-server.ready:
	case err := <-done:
		t.Fatalf("Controller start: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("Controller start timeout")
	}
	defer func() {
		cancel()
		if done != nil {
			must(<-done)
		}
	}()
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))

	request := func(name, method, path, body string, want int) json.RawMessage {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, httpServer.URL+path, strings.NewReader(body))
		must(err)
		req.Header.Set("Content-Type", "application/json")
		response, err := httpServer.Client().Do(req)
		must(err)
		defer response.Body.Close()
		raw, err := io.ReadAll(response.Body)
		must(err)
		if name != "" {
			record(name+".json", raw)
		}
		if response.StatusCode != want {
			t.Fatalf("%s %s: HTTP %d, expected %d. %s", method, path, response.StatusCode, want, raw)
		}
		var envelope struct {
			OK   bool            `json:"ok"`
			Data json.RawMessage `json:"data"`
		}
		must(json.Unmarshal(raw, &envelope))
		return envelope.Data
	}
	logs := func(name, id string) {
		t.Helper()
		rows, err := repo.ListLogs(ctx, id, 0)
		must(err)
		if len(rows) < 1 {
			t.Fatal("Task logs were not persisted")
		}
		raw, err := json.Marshal(rows)
		must(err)
		record(name+".json", raw)
	}
	var credential struct {
		ID string `json:"id"`
	}
	must(json.Unmarshal(request("", "POST", "/api/v1/credentials", `{"name":"Local management proof","type":"password","username":"root","secret":"`+installedFixturePassword+`"}`, 200), &credential))
	var created struct{ ID string }
	port := fixture.listener.Addr().(*net.TCPAddr).Port
	must(json.Unmarshal(request("", "POST", "/api/v1/nodes", fmt.Sprintf(`{"alias":"Local management proof","host":"127.0.0.1","port":%d,"credential":%q}`, port, credential.ID), 200), &created))
	nodeID = created.ID
	nodePath := "/api/v1/nodes/" + nodeID
	updatePath := nodePath + "/management/update"
	body := `{"node_release":"` + newRelease.tag + `"}`
	taskCreator := tasks.NewTaskCreator(repo)
	prior, err := taskCreator.CreateTask(ctx, "node.bootstrap", &nodeID, json.RawMessage(`{"outcome":"managed","receipt":"prior source"}`))
	must(err)
	_, err = repo.UpdateStatus(ctx, prior.ID, contracttask.StatusSuccess, "completed", 100)
	must(err)
	_, err = tasks.NewFeedback(repo).AppendLog(ctx, prior.ID, contracttask.StreamSystem, contracttask.SourceRunner, "prior bootstrap receipt")
	must(err)
	priorPath := "/api/v1/tasks/" + prior.ID
	priorBefore := request("prior-task-before", "GET", priorPath, "", 200)

	type choice struct {
		NodeRelease       string `json:"node_release"`
		SourceNodeRelease string `json:"source_node_release"`
		CoreVersion       string `json:"core_version,omitempty"`
	}
	var versions struct {
		ManagementUpdate  choice   `json:"management_update"`
		ManagementUpdates []choice `json:"management_updates"`
	}
	must(json.Unmarshal(request("versions", "GET", "/api/v1/core/versions?core=sing-box", "", 200), &versions))
	if versions.ManagementUpdate != (choice{"management-v0.1.7-pm07.17", "v0.1.7-pm07.16", ""}) ||
		!reflect.DeepEqual(versions.ManagementUpdates, []choice{
			{"management-v0.1.7-pm07.17", "v0.1.7-pm07.16", "1.14.5"},
			{"management-v0.1.7-pm07.18", "v0.1.7-pm07.7", "1.14.4"},
			{"management-v0.1.7-pm07.19", "management-v0.1.7-pm07.18", "1.14.4"},
			{"management-v0.1.7-pm07.21", "bootstrap-v0.1.7-pm07.20", "1.14.6"},
			{"management-v0.1.7-pm07.22", "management-v0.1.7-pm07.21", "1.14.6"},
			{"management-v0.1.7-pm07.23", "management-v0.1.7-pm07.18", "1.14.4"},
		}) {
		t.Fatalf("unexpected fixed management choices: %+v", versions)
	}
	request("unconfirmed", "POST", updatePath, body, 409)
	if len(fixture.observed()) != 0 || releaseReads.Load() != 0 {
		t.Fatal("unconfirmed request reached SSH or trusted-release resolution")
	}
	request("", "POST", nodePath+"/test-ssh", "{}", 200)
	trustBefore, err := controller.nodeRepository.ReadSSHTrust(ctx, nodeID)
	must(err)
	request("wrong-tag", "POST", updatePath, `{"node_release":"v0.1.7-pm07.17"}`, 400)
	request("unknown-management-tag", "POST", updatePath, `{"node_release":"management-v0.1.7-pm07.99"}`, 400)
	request("extra-field", "POST", updatePath, `{"node_release":"`+newRelease.tag+`","force":true}`, 400)
	request("duplicate-field", "POST", updatePath, `{"node_release":"`+newRelease.tag+`","node_release":"`+newRelease.tag+`"}`, 400)
	request("selector", "POST", updatePath+"?core=sing-box", body, 400)
	request("missing-node", "POST", "/api/v1/nodes/missing/management/update", body, 404)
	request("bootstrap-rejected", "POST", nodePath+"/bootstrap", `{"node_release":"`+newRelease.tag+`","core":{"type":"xray","version":"26.7.28","api_address":"127.0.0.1:10085"}}`, 400)
	options := bootstrap.Options{NodeRelease: newRelease.tag, Core: bootstrap.CoreOptions{Type: catalog.Xray, Version: "26.7.28", APIAddress: "127.0.0.1:10085"}}
	if _, err := bootstrap.BuildReinstallPlan(ctx, nodeID, options, bootstrap.NewGitHubResolver()); err == nil {
		t.Fatal("DD accepted a management-only release")
	}
	if _, err := bootstrap.NewGitHubResolver().Resolve(ctx, newRelease.tag); err == nil {
		t.Fatal("ordinary release resolver accepted a management-only release")
	}
	if releaseReads.Load() != 0 {
		t.Fatal("invalid input reached release resolution")
	}
	request("unavailable-release", "POST", updatePath, body, 503)
	if pair.sourceMetadata != "" {
		releaseAvailable.Store(true)
		wrongSourceID.Store(true)
		request("wrong-source-release", "POST", updatePath, body, 503)
		wrongSourceID.Store(false)
	}
	all, err := repo.List(ctx, contracttask.TaskFilter{NodeID: nodeID})
	must(err)
	if commands.Load() != 0 || len(all) != 1 || all[0].ID != prior.ID {
		t.Fatal("invalid or unavailable input created a Task or executed a command")
	}
	if runner != "" {
		proc := exec.CommandContext(ctx, runner, ":prepare", nodeID)
		out, err := proc.CombinedOutput()
		record("prepare-node.log", out)
		if err != nil {
			t.Fatalf("isolated Node preparation: %v, %s", err, out)
		}
	}
	releaseAvailable.Store(true)
	var browserAcceptance json.RawMessage
	if browser != "" {
		request("", "PATCH", nodePath+"/draft", `{"core":{"core_type":"sing-box","target_version":"`+pair.coreVersion+`","api_address":"127.0.0.1:15900"}}`, 200)
		var stderr bytes.Buffer
		proc := exec.CommandContext(ctx, browser, httpServer.URL, nodeID, newRelease.tag)
		proc.Stderr = &stderr
		raw, err := proc.Output()
		record("browser-acceptance.json", raw)
		record("browser.stderr", stderr.Bytes())
		if err != nil {
			t.Fatalf("browser management update: %v, %s", err, &stderr)
		}
		var envelope struct {
			OK   bool            `json:"ok"`
			Data json.RawMessage `json:"data"`
		}
		must(json.Unmarshal(raw, &envelope))
		if !envelope.OK || len(envelope.Data) == 0 {
			t.Fatalf("browser did not receive HTTP acceptance: %s", raw)
		}
		browserAcceptance = envelope.Data
	}
	waitForTask := func(name, id, status, phase string) json.RawMessage {
		t.Helper()
		getPath := "/api/v1/tasks/" + id
		deadline := time.Now().Add(2 * time.Minute)
		for time.Now().Before(deadline) {
			raw := request("", "GET", getPath, "", 200)
			var state struct{ ID, Status, Phase string }
			must(json.Unmarshal(raw, &state))
			if state.Status == "failed" || state.Status == "succeeded" {
				final := request(name, "GET", getPath, "", 200)
				if state.ID != id || state.Status != status || phase != "" && state.Phase != phase {
					t.Fatalf("unexpected terminal Task %s", final)
				}
				return final
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("Task did not reach a terminal state")
		return nil
	}
	update := func(name, status, phase, outcome string) string {
		t.Helper()
		accepted := browserAcceptance
		if accepted == nil {
			accepted = request(name+"-accepted", "POST", updatePath, body, 202)
		}
		browserAcceptance = nil
		var task contracttask.Task
		must(json.Unmarshal(accepted, &task))
		if task.Kind != bootstrap.ManagementUpdateTaskKind || task.NodeID == nil || *task.NodeID != nodeID || task.Status != contracttask.StatusQueued {
			t.Fatalf("wrong accepted Task: %s", accepted)
		}
		terminal := waitForTask(name+"-final", task.ID, status, phase)
		var result struct {
			Payload struct {
				PlanID  string                           `json:"plan_id"`
				Source  bootstrap.Release                `json:"source"`
				Target  bootstrap.Release                `json:"target"`
				Outcome string                           `json:"outcome"`
				Receipt *install.ManagementUpdateReceipt `json:"receipt"`
			} `json:"payload"`
		}
		must(json.Unmarshal(accepted, &result))
		frozen := result.Payload
		must(json.Unmarshal(terminal, &result))
		p := result.Payload
		if p.PlanID == "" || p.Source.Tag != pair.sourceTag || p.Source.Commit != pair.sourceCommit || p.Source.ID != pair.sourceID ||
			p.Source.MetadataCommit != oldRelease.metadata || p.Target.Tag != pair.targetTag ||
			p.PlanID != frozen.PlanID || !reflect.DeepEqual(p.Source, frozen.Source) || !reflect.DeepEqual(p.Target, frozen.Target) ||
			p.Outcome != outcome || outcome == "updated" && (p.Receipt == nil || p.Receipt.OperationID != task.ID || p.Receipt.PlanID != p.PlanID ||
			p.Receipt.Before == nil || p.Receipt.After == nil || p.Receipt.Before.Core == nil || p.Receipt.After.Core == nil ||
			p.Receipt.Before.Core.Version != pair.coreVersion || p.Receipt.Before.Core.BinarySHA256 != pair.coreSHA256 || *p.Receipt.Before.Core != *p.Receipt.After.Core) {
			t.Fatalf("wrong persisted outcome: %s", terminal)
		}
		return task.ID
	}
	first := update("management", "succeeded", "completed", "updated")
	logs("management-logs", first)
	if runner != "" {
		raw, err := exec.CommandContext(ctx, runner, ":observe").CombinedOutput()
		record("after-management-node.json", raw)
		must(err)
		var installed contracttask.Task
		must(json.Unmarshal(request("core-install-accepted", "POST", nodePath+"/core/install?core=sing-box", `{"version":"1.14.6"}`, 202), &installed))
		if installed.Kind != "node.core.install" || installed.NodeID == nil || *installed.NodeID != nodeID {
			t.Fatalf("unexpected Core Task: %+v", installed)
		}
		final := waitForTask("core-install-final", installed.ID, "succeeded", "complete")
		var result struct{ Payload catalog.InstallReceipt }
		must(json.Unmarshal(final, &result))
		if result.Payload.ActualVersion == nil || *result.Payload.ActualVersion != "1.14.6" || result.Payload.Installed == nil || !*result.Payload.Installed || result.Payload.Outcome != "installed" {
			t.Fatalf("Core install did not publish the official payload: %s", final)
		}
		logs("core-install-logs", installed.ID)
		known := request("installed-files", "GET", nodePath+"/core/installed?core=sing-box", "", 200)
		var files struct {
			NodeID string `json:"node_id"`
			Files  []struct {
				Path, State string
				SHA256      *string
			} `json:"files"`
		}
		must(json.Unmarshal(known, &files))
		verified := map[string]string{}
		for _, file := range files.Files {
			if file.State == "verified" && file.SHA256 != nil {
				verified[file.Path] = *file.SHA256
			}
		}
		if files.NodeID != nodeID || len(verified) != 2 || verified[singbox.BinaryPath("", pair.coreVersion)] != pair.coreSHA256 ||
			verified[singbox.BinaryPath("", "1.14.6")] != "b25ff28e2c9e90e1d2f201736d156200f2d5cd22ce98578e40bdbb6c2cfc31d2" {
			t.Fatalf("unexpected independent installed-file observation: %s", known)
		}
		raw, err = exec.CommandContext(ctx, runner, ":observe").CombinedOutput()
		record("after-core-install-node.json", raw)
		must(err)
		beforeRaw, err := os.ReadFile(filepath.Join(proofDir, "after-management-node.json"))
		must(err)
		var before, after map[string]json.RawMessage
		must(json.Unmarshal(beforeRaw, &before))
		must(json.Unmarshal(raw, &after))
		if !reflect.DeepEqual(before, after) {
			t.Fatal("Core installation changed the original running Core, Agent or configuration")
		}
	}
	update("preflight-rejected", "failed", "management-preflight", "failed")
	update("lost-receipt", "failed", "unknown", "unknown")
	update("known-partial", "failed", "management-cli-publish", "partial")
	update("wrong-loaded-digest", "failed", "unknown", "unknown")
	wantCommands := int32(5)
	if pair.coreVersion == "1.14.4" {
		update("wrong-core-receipt", "failed", "unknown", "unknown")
		wantCommands++
	}
	if current := request("prior-task", "GET", priorPath, "", 200); !bytes.Equal(priorBefore, current) {
		t.Fatal("original bootstrap Task changed")
	}
	trustAfter, err := controller.nodeRepository.ReadSSHTrust(ctx, nodeID)
	must(err)
	if trustAfter != trustBefore {
		t.Fatal("original confirmed SSH trust changed")
	}
	logs("prior-logs", prior.ID)
	if commands.Load() != wantCommands {
		t.Fatalf("unexpected management execution count: %d", commands.Load())
	}
	for _, observed := range fixture.observed() {
		t.Logf("SSH command=%q stdin_bytes=%d status=%d", strings.Fields(observed.Command)[0], observed.Length, observed.Exit)
	}
	interrupted, err := taskCreator.CreateTask(ctx, bootstrap.ManagementUpdateTaskKind, &nodeID, json.RawMessage(`{"outcome":"running","phase":"management-agent-health"}`))
	must(err)
	_, err = repo.UpdateStatus(ctx, interrupted.ID, contracttask.StatusRunning, "management-agent-health", 17)
	must(err)
	cancel()
	must(<-done)
	done = nil
	if err := controller.bootstrap.RecoverInterrupted(t.Context()); err != nil {
		t.Fatal(err)
	}
	recovered, err := repo.Get(t.Context(), interrupted.ID)
	must(err)
	if recovered.Status != contracttask.StatusFailed || recovered.Phase != "unknown" || recovered.Progress != 17 ||
		!bytes.Contains(recovered.Payload, []byte(`"error_code":"management_update.process_interrupted"`)) || commands.Load() != wantCommands {
		t.Fatalf("interrupted Task was not classified at startup, or command replayed: %+v", recovered)
	}
	raw, err := json.Marshal(recovered)
	must(err)
	record("interrupted-task-classification.json", raw)
}

type managementProofServer struct{ ready chan *httptest.Server }

func (s managementProofServer) Start(ctx context.Context, handler http.Handler) error {
	server := httptest.NewServer(handler)
	defer server.Close()
	s.ready <- server
	<-ctx.Done()
	return nil
}

func runManagementProofCommand(ctx context.Context, runner, cmd string, stdin []byte) (string, []byte, int) {
	proc := exec.CommandContext(ctx, runner, cmd)
	proc.Stdin = bytes.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	proc.Stdout, proc.Stderr = &stdout, &stderr
	status := 0
	if err := proc.Run(); err != nil {
		status = 127
		if e, ok := err.(*exec.ExitError); ok {
			status = e.ExitCode()
		}
	}
	return stdout.String(), stderr.Bytes(), status
}

type managementProofTransport func(*http.Request) (*http.Response, error)

func (r managementProofTransport) RoundTrip(req *http.Request) (*http.Response, error) { return r(req) }

func proofHTTPResponse(status int, raw []byte) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(raw)), Header: make(http.Header)}
}

type managementProofRelease struct {
	tag, source, metadata string
	id                    int64
	assets                []map[string]any
	manifest              []byte
}

func makeManagementProofRelease(tag, source string, id int64, supplied map[string]string) managementProofRelease {
	r := managementProofRelease{tag: tag, source: source, metadata: fmt.Sprintf("%040x", id), id: id}
	declared := make([]map[string]string, 0, 4)
	for _, arch := range []string{"amd64", "arm64"} {
		for _, binary := range []string{"xnode", "xnode-agent"} {
			name := binary + "-" + tag + "-linux-" + arch
			digest := supplied[name]
			if digest == "" {
				digest = fmt.Sprintf("%x", sha256.Sum256([]byte(name)))
			}
			declared = append(declared, map[string]string{"name": name, "sha256": digest})
			r.addAsset(name, digest, 1)
		}
	}
	r.manifest, _ = json.Marshal(map[string]any{"version": tag, "source_commit": source, "assets": declared})
	r.addAsset("manifest.json", fmt.Sprintf("%x", sha256.Sum256(r.manifest)), len(r.manifest))
	return r
}

func (r *managementProofRelease) addAsset(name, digest string, size int) {
	r.assets = append(r.assets, map[string]any{"id": r.id*10 + int64(len(r.assets)), "name": name, "digest": "sha256:" + digest, "size": size,
		"browser_download_url": "https://github.com/" + proofReleaseRepo + "/releases/download/" + r.tag + "/" + name})
}

func managementProofDigests(t *testing.T, proofDir, tag string) map[string]string {
	t.Helper()
	digests := map[string]string{}
	for _, arch := range []string{"amd64", "arm64"} {
		for _, binary := range []string{"xnode", "xnode-agent"} {
			name := fmt.Sprintf("%s-%s-linux-%s", binary, tag, arch)
			hash, err := install.FileSHA256(filepath.Join(proofDir, "assets", tag, name))
			if arch == "arm64" && os.IsNotExist(err) {
				continue // The original optional runner only stages amd64.
			}
			if err != nil {
				t.Fatal(err)
			}
			digests[name] = hash
		}
	}
	return digests
}

func (r managementProofRelease) digest(binary, arch string) string {
	for _, asset := range r.assets {
		if asset["name"] == binary+"-"+r.tag+"-linux-"+arch {
			return strings.TrimPrefix(asset["digest"].(string), "sha256:")
		}
	}
	return ""
}

func (r managementProofRelease) response(url string) ([]byte, bool) {
	var value any
	const api = "https://api.github.com/repos/" + proofReleaseRepo
	switch url {
	case api + "/releases/tags/" + r.tag:
		value = map[string]any{"id": r.id, "tag_name": r.tag, "assets": r.assets}
	case api + "/git/ref/tags/" + r.tag:
		value = map[string]any{"object": map[string]string{"type": "commit", "sha": r.metadata}}
	case api + "/contents/releases/" + r.tag + ".json?ref=" + r.metadata:
		value = map[string]string{"encoding": "base64", "content": base64.StdEncoding.EncodeToString(r.manifest)}
	case "https://github.com/" + proofReleaseRepo + "/releases/download/" + r.tag + "/manifest.json":
		return r.manifest, true
	default:
		return nil, false
	}
	raw, _ := json.Marshal(value)
	return raw, true
}

func makeManagementProofReceipt(in install.ManagementUpdateInput, old, target managementProofRelease, coreVersion, coreHash string) install.ManagementUpdateReceipt {
	const arch = "amd64"
	core := &singbox.Runtime{PID: 707, Version: coreVersion, BootID: "707:527", BinarySHA256: coreHash, ConfigSHA256: strings.Repeat("c", 64), APIAddress: "127.0.0.1:15900"}
	now := time.Now().UTC()
	state := func(release managementProofRelease, pid int, inode uint64) *install.ManagementState {
		cli := install.ManagementBinary{Path: path.Join("/usr/local/bin", "xnode"), Version: release.tag, SHA256: release.digest("xnode", arch)}
		agent := install.ManagementBinary{Path: path.Join("/usr/local/bin", "xnode-agent"), Version: release.tag, SHA256: release.digest("xnode-agent", arch)}
		return &install.ManagementState{CLI: &cli, Agent: &agent, Loaded: &install.ManagementAgentProcess{ManagementBinary: agent, PID: pid, Inode: inode, MatchesInstalled: true},
			Core: core, SnapshotID: fmt.Sprintf("snapshot-%d", pid), AgentConfigSHA256: strings.Repeat("d", 64),
			Health: &install.ManagementUpdateHealth{NodeID: in.NodeID, ObservedAt: now, Health: command.AgentHealth{CoreType: "sing-box", DBHealthy: true, CoreHealthy: true}}}
	}
	return install.ManagementUpdateReceipt{ManagementUpdateIdentity: in.ManagementUpdateIdentity, Arch: arch, Phase: "completed", Outcome: "updated", ObservedAt: now,
		AgentReplaced: true, RestartRequested: true, CLIReplaced: true, Before: state(old, 401, 52), After: state(target, 402, 53)}
}
