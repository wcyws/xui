//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	policycontract "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/ipc/deployment"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
)

// This test runs the production RunAgent registry, service and repositories,
// real xnode executable and pinned official Xray process/proc/API. Only the
// host service manager (busctl/systemctl) is controlled. The production unit
// writer owns a temporary, initially absent /etc/systemd/system/xray.service;
// CLI canonical config/socket are private under chroot. No product test knobs.
func TestDeployApplyProductionCLI(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to official Xray 26.7.28 / 5ca6f4b")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatal("pinned official Xray binary unavailable")
	}
	if os.Geteuid() != 0 {
		t.Fatal("this production unit/chroot smoke requires root")
	}
	lock, err := os.OpenFile("/tmp/xui-1779-production.lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	const unitPath = "/etc/systemd/system/xray.service"
	if _, err := os.Lstat(unitPath); !os.IsNotExist(err) {
		t.Fatal("smoke requires initially absent xray.service; existing host unit is preserved")
	}
	t.Cleanup(func() {
		if err := os.Remove(unitPath); err != nil && !os.IsNotExist(err) {
			t.Error(err)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	root := t.TempDir()
	apiPort, businessPort := deployTestPort(t), deployTestPort(t)
	apiAddress := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	config := []byte(fmt.Sprintf(`{
 "api":{"tag":"api","services":["HandlerService"]},
 "inbounds":[
  {"tag":"vless-main","listen":"127.0.0.1","port":%d,"protocol":"vless","settings":{"decryption":"none","clients":[
   {"email":"keep@example.test","id":"11111111-1111-4111-8111-111111111111"},
   {"email":"drop@example.test","id":"22222222-2222-4222-8222-222222222222"}]}},
  {"tag":"api","listen":"127.0.0.1","port":%d,"protocol":"dokodemo-door","settings":{"address":"127.0.0.1"}}
 ],"outbounds":[{"tag":"direct","protocol":"freedom"}],
 "routing":{"rules":[{"type":"field","inboundTag":["api"],"outboundTag":"api"}]}
}`, businessPort, apiPort))
	var compact bytes.Buffer
	if err := json.Compact(&compact, config); err != nil {
		t.Fatal(err)
	}
	config = compact.Bytes()
	const nodeID = "deploy-entry-node"
	quota := int64(15)
	policy := policycontract.TrafficPolicyDocument{
		NodeUsageMode: policycontract.NodeUsageModeSumInOut, NodeQuotaBytes: &quota,
		ClientIdentities:    []policycontract.ClientTrafficIdentity{{ClientID: "keep", XrayUserStatIdentity: "keep@example.test"}, {ClientID: "drop", XrayUserStatIdentity: "drop@example.test"}},
		InboundIdentities:   []policycontract.TaggedTrafficIdentity{{ObjectID: "vless-id", XrayTag: "vless-main"}},
		OutboundIdentities:  []policycontract.TaggedTrafficIdentity{{ObjectID: "direct-id", XrayTag: "direct"}},
		ClientEligibilities: []policycontract.ClientEligibility{{ClientID: "keep", Eligible: true}, {ClientID: "drop", Reason: "quota_exhausted"}},
		InboundMemberships:  []policycontract.InboundMembership{{InboundID: "vless-id", Protocol: "vless", ClientIDs: []string{"keep", "drop"}}},
	}
	if err := policy.ValidateFull(); err != nil {
		t.Fatal(err)
	}
	dbPath, active := filepath.Join(root, "state.db"), filepath.Join(root, "active config.json")
	db, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	if err := statecore.NewMetaRepository(db).SetMeta(statecore.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}
	if err := statepolicy.NewRepository(db).ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	counter := counters.NewCounterRepo(db)
	scope := counters.TrafficScope{Type: "node", ID: nodeID}
	if _, err := counter.AddDelta(scope, counters.TrafficDelta{Uplink: 500, Downlink: 500}, 8, 400, 400, "prior-boot"); err != nil {
		t.Fatal(err)
	}
	beforeCounter, err := counter.Get(scope)
	if err != nil || beforeCounter.CycleUsage != 8 {
		t.Fatal("exact same-DB cycle usage unavailable")
	}
	writeDeployFixture(t, active, config)
	setupDeployServiceTools(t, root, apiAddress)
	// An inherited confdir contains a genuinely invalid extra Xray file. The
	// unchanged official checker fails with this environment; production
	// TestConfig and the fixed service must both check/run only the candidate.
	confdir := filepath.Join(root, "agent-confdir")
	if err := os.Mkdir(confdir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeDeployFixture(t, filepath.Join(confdir, "extra.json"), []byte(`{"outbounds":[{"protocol":"invalid-extra-protocol"}]}`))
	t.Setenv("xray.location.confdir", confdir)
	t.Setenv("XRAY_LOCATION_CONFDIR", confdir)
	if output, err := exec.Command(binary, "run", "-test", "-c", active).CombinedOutput(); err == nil || !bytes.Contains(output, []byte("invalid-extra-protocol")) {
		t.Fatalf("official checker did not demonstrate inherited extra-file failure: %v %s", err, output)
	}
	if err := install.NewUnitInstaller().BindXrayService(binary, active); err != nil {
		t.Fatal(err)
	}
	configured := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	if got, err := xray.NewRuntimeStatusProvider().GetLoadedCore(ctx); err != nil || got != configured {
		t.Fatalf("stopped loaded binding %+v %v", got, err)
	}
	cliRoot := filepath.Join(root, "cli")
	for _, dir := range []string{"etc/xui/agent", "run/xui"} {
		if err := os.MkdirAll(filepath.Join(cliRoot, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeDeployFixture(t, filepath.Join(cliRoot, "etc/xui/agent/config.json"), []byte(fmt.Sprintf(`{"state_db_path":%q,"ipc_socket_path":"/run/xui/agent.sock","core":{"type":"xray","api_address":%q}}`, dbPath, apiAddress)))
	build := exec.Command("go", "build", "-o", filepath.Join(cliRoot, "xnode"), ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build real CLI: %v %s", err, output)
	}
	socket := filepath.Join(cliRoot, "run/xui/agent.sock")
	agentCtx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- agent.RunAgent(agentCtx, agent.AgentConfig{StateDBPath: dbPath, IPCSocketPath: socket, Core: agent.AgentCoreConfig{Type: "xray", APIAddress: apiAddress}})
	}()
	t.Cleanup(func() {
		stop()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("Agent did not finish active handlers")
		}
	})
	waitDeployFact(t, func() bool { _, err := os.Stat(socket); return err == nil })
	runCLI := func(path string) (command.CommandResponse, deployment.ApplyResponse, error) {
		process := exec.CommandContext(ctx, "chroot", cliRoot, "/xnode", "deploy", "apply", "--json", "--bundle", path)
		var output, diagnostic bytes.Buffer
		process.Stdout, process.Stderr = &output, &diagnostic
		err := process.Run()
		var response command.CommandResponse
		var data deployment.ApplyResponse
		if !bytes.HasSuffix(output.Bytes(), []byte{'\n'}) || bytes.Count(output.Bytes(), []byte{'\n'}) != 1 {
			t.Errorf("CLI did not preserve one NDJSON response: %q %s", output.String(), diagnostic.String())
		}
		if decodeErr := json.Unmarshal(output.Bytes(), &response); decodeErr != nil {
			t.Errorf("decode CLI response: %v %q %s", decodeErr, output.String(), diagnostic.String())
		}
		if decodeErr := json.Unmarshal(response.Data, &data); decodeErr != nil {
			t.Errorf("partial data missing: %v", decodeErr)
		}
		if !response.OK && (err == nil || response.Error == nil || response.Error.Code != deployment.CodeDeployApplyFailed || response.Error.Message != "Bundle apply failed" || !bytes.Contains(diagnostic.Bytes(), []byte("node.deploy_apply_failed"))) {
			t.Errorf("failure transport: %+v %v stderr=%s", response, err, diagnostic.String())
		}
		for _, secret := range []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222", `"CompleteConfig":`, `"EffectiveConfig":`, `"TrafficPolicy":`, `"Plan":`} {
			if bytes.Contains(output.Bytes(), []byte(secret)) {
				t.Errorf("wire contains excluded %s", secret)
			}
		}
		return response, data, err
	}
	initial := deployBundleFixture(t, root, "initial", nodeID, config, policy)
	response, data, err := runCLI(initial)
	if err != nil || !response.OK || data.Apply.Status != bundle.StatusSucceeded || data.Apply.RunningRevisionID != "initial" || !data.Enforcement.Complete || len(data.Enforcement.Recorded) != 4 || data.Enforcement.CoreBootID == "" || !data.Enforcement.CoreRebuilt {
		t.Fatalf("real success: %+v %+v %v", response, data, err)
	}
	if got, err := xray.NewUserProvider(apiAddress).GetInboundUserEmails(ctx, "vless-main"); err != nil || !reflect.DeepEqual(got, []string{"keep@example.test"}) {
		t.Fatalf("actual restricted API users: %v %v", got, err)
	}
	if got, err := deploy.ReadCurrentBundle(dbPath, stateslots.NewRunningConfigRepo(db), configured); err != nil || got.RevisionID != "initial" || !bytes.Equal(got.CompleteConfig, config) {
		t.Fatalf("real source/record: %+v %v", got, err)
	}
	t.Log("production CLI→RunAgent registry→same-DB F01/Apply/F05→official Core/proc/API→policy/source/record, with both inherited confdir variables excluded from checker: PASS")

	beforeFile, _ := os.ReadFile(active)
	beforeReports, _ := enforcement.NewEnforcementRepo(db).List()
	response, data, err = runCLI(filepath.Join(root, "missing-upload.json"))
	if err == nil || response.OK || data.FailurePhase != "read" || data.Apply.RuntimeState != bundle.RuntimeStateUnknown || data.Apply.RevisionID != "" || data.Apply.RunningRevisionID != "" || data.Apply.Stages != nil || !reflect.DeepEqual(data.Enforcement, (deployment.ApplyResponse{}).Enforcement) {
		t.Fatalf("receive refusal gained identity/stages: %+v %+v %v", response, data, err)
	}
	loadedPath := filepath.Join(root, "loaded.json")
	loaded, _ := os.ReadFile(loadedPath)
	writeDeployFixture(t, loadedPath, bytes.Replace(loaded, []byte(`"-config"`), []byte(`"-confdir"`), 1))
	response, data, err = runCLI(initial)
	writeDeployFixture(t, loadedPath, loaded)
	if err == nil || response.OK || data.FailurePhase != "binding" || data.Apply.RuntimeState != bundle.RuntimeStateUnknown || data.Apply.RevisionID != "" || data.Apply.Stages != nil || data.Enforcement.RevisionID != "" {
		t.Fatalf("ambiguous binding gained identity/stages: %+v %+v %v", response, data, err)
	}
	invalid := bytes.Replace(config, []byte(`"protocol":"freedom"`), []byte(`"protocol":"invalid-protocol"`), 1)
	rejected := deployBundleFixture(t, root, "checker-rejected", nodeID, invalid, policy)
	response, data, err = runCLI(rejected)
	if err == nil || response.OK || data.Apply.RuntimeState != bundle.RuntimeStateUnknown || data.Apply.RunningRevisionID != "" || len(data.Apply.Stages) != 2 || data.Apply.Stages[1].Name != bundle.StageCheckConfig || data.Apply.Stages[1].Status != bundle.StatusFailed {
		t.Fatalf("checker rejection facts: %+v %+v %v", response, data, err)
	}
	afterFile, _ := os.ReadFile(active)
	afterPolicy, policyErr := statepolicy.NewRepository(db).CurrentTrafficPolicy(ctx)
	afterCounter, counterErr := counter.Get(scope)
	afterReports, _ := enforcement.NewEnforcementRepo(db).List()
	if !bytes.Equal(beforeFile, afterFile) || policyErr != nil || counterErr != nil || !reflect.DeepEqual(afterPolicy, policy) || !reflect.DeepEqual(afterCounter, beforeCounter) || !reflect.DeepEqual(beforeReports, afterReports) {
		t.Fatal("checker rejection mutated effective file/policy/counter/reports")
	}
	t.Log("checker rejection keeps file/policy/counter, emits actual stages and unknown/empty running ID: PASS")

	if _, err := db.Exec(`CREATE TRIGGER reject_denied_node BEFORE INSERT ON enforcement_states WHEN NEW.scope_type='node' AND NEW.allowed=0 BEGIN SELECT RAISE(ABORT,'controlled denied-node report failure'); END`); err != nil {
		t.Fatal(err)
	}
	deniedPolicy := policy
	deniedQuota := int64(5)
	deniedPolicy.NodeQuotaBytes = &deniedQuota
	partial := deployBundleFixture(t, root, "partial", nodeID, config, deniedPolicy)
	response, data, err = runCLI(partial)
	if err == nil || response.OK || data.Apply.Status != bundle.StatusFailed || data.FailurePhase != "enforcement" || data.Enforcement.Complete || len(data.Enforcement.Actions) == 0 || len(data.Enforcement.Recorded) == 0 || data.Recovery == nil || !data.Recovery.Restored || !data.Recovery.Enforcement.Complete || data.Apply.RuntimeState != bundle.RuntimeStateRestored || data.Apply.RunningRevisionID != "initial" {
		t.Fatalf("real partial/recovery lost: %+v %+v %v", response, data, err)
	}
	if _, err := db.Exec(`DROP TRIGGER reject_denied_node`); err != nil {
		t.Fatal(err)
	}
	t.Logf("real partial failure→CLI: candidate Actions=%d Recorded=%d Complete=false; recovery Complete=true; overall ok=false", len(data.Enforcement.Actions), len(data.Enforcement.Recorded))

	first := deployBundleFixture(t, root, "serial-first", nodeID, config, policy)
	firstWire, _ := os.ReadFile(first)
	second := deployBundleFixture(t, root, "serial-second", nodeID, config, policy)
	writeDeployFixture(t, filepath.Join(root, "hold-stop"), nil)
	type result struct {
		response command.CommandResponse
		data     deployment.ApplyResponse
		err      error
	}
	firstDone, secondDone := make(chan result, 1), make(chan result, 1)
	go func() { r, d, e := runCLI(first); firstDone <- result{r, d, e} }()
	waitDeployFact(t, func() bool { _, err := os.Stat(filepath.Join(root, "stop-entered")); return err == nil })
	// Mutating the uploader's file after reception must not alter this attempt
	// or the exact original bytes eventually retained for its revision.
	writeDeployFixture(t, first, []byte("source changed after reception"))
	go func() { r, d, e := runCLI(second); secondDone <- result{r, d, e} }()
	// Observe both established UDS connections, so the assertion cannot pass
	// merely because the second CLI process has not connected yet.
	waitDeployFact(t, func() bool {
		unixSockets, err := os.ReadFile("/proc/net/unix")
		if err != nil {
			t.Fatal(err)
		}
		connected := 0
		for _, line := range strings.Split(string(unixSockets), "\n") {
			fields := strings.Fields(line)
			if len(fields) == 8 && fields[5] == "03" && fields[7] == socket {
				connected++
			}
		}
		return connected >= 2
	})
	select {
	case r := <-secondDone:
		t.Fatalf("second apply overlapped held window: %+v", r)
	default:
	}
	// Snapshot is still independently served while deploy holds the window.
	snapshot := exec.CommandContext(ctx, "chroot", cliRoot, "/xnode", "snapshot", "--json")
	if out, err := snapshot.Output(); err != nil || !bytes.Contains(out, []byte(`"ok":true`)) {
		t.Fatalf("snapshot blocked by Apply window: %s %v", out, err)
	}
	if err := os.Remove(filepath.Join(root, "hold-stop")); err != nil {
		t.Fatal(err)
	}
	r1, r2 := <-firstDone, <-secondDone
	if r1.err != nil || r2.err != nil || !r1.response.OK || !r2.response.OK || r1.data.Apply.RunningRevisionID != "serial-first" || r2.data.Apply.RunningRevisionID != "serial-second" {
		t.Fatalf("serial results %+v %+v", r1, r2)
	}
	retained, _ := os.ReadFile(filepath.Join(dbPath+".bundles", hex.EncodeToString([]byte("serial-first"))+".json"))
	if !bytes.Equal(retained, firstWire) {
		t.Fatal("retention reread the changed upload instead of received bytes")
	}
	log, _ := os.ReadFile(filepath.Join(root, "service.log"))
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	if len(lines) < 4 || strings.Join(lines[len(lines)-4:], ",") != "stop,start,stop,start" {
		t.Fatalf("overlapping service operations: %s", log)
	}
	temps, _ := filepath.Glob(filepath.Join(root, ".xui-received-*"))
	if len(temps) != 0 {
		t.Fatalf("received temporary files left: %v", temps)
	}
	if got, err := counter.Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatal("Apply/recovery altered exact traffic counters")
	}
	t.Log("two real requests have nonoverlapping windows; snapshot remains available; immutable receive/retention and own-temp cleanup: PASS")
}

func deployTestPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func writeDeployFixture(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func deployBundleFixture(t *testing.T, root, revision, nodeID string, config []byte, policy policycontract.TrafficPolicyDocument) string {
	t.Helper()
	policyJSON, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	b := bundle.NewBundle(bundle.Manifest{SchemaVersion: bundle.SchemaVersionV2, NodeID: nodeID, RevisionID: revision, CoreType: "xray", CoreVersion: "26.7.28"})
	for _, c := range []bundle.ComponentDescriptor{{Name: "core-config", Kind: bundle.KindCoreConfig, JSON: config}, {Name: "traffic-policy", Kind: bundle.KindTrafficPolicy, JSON: policyJSON}} {
		if err := b.AddComponent(c); err != nil {
			t.Fatal(err)
		}
	}
	wire, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, revision+".json")
	writeDeployFixture(t, path, wire)
	return path
}

func waitDeployFact(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if ready() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("controlled service fact did not arrive")
}

func setupDeployServiceTools(t *testing.T, root, api string) {
	t.Helper()
	const script = `#!/usr/bin/python3
import json,os,shlex,signal,socket,subprocess,sys,time
from pathlib import Path
r=Path(os.environ['XUI_TEST_SERVICE_ROOT'])
tool=Path(sys.argv[0]).name
a=sys.argv[1:]
def pid(): return int((r/'pid').read_text()) if (r/'pid').exists() else 0
if tool=='busctl':
 if 'call' in a:
  print(json.dumps({'type':'o','data':['/org/freedesktop/systemd1/unit/xray_2eservice']}))
 elif 'get-property' in a and a[-1]=='ExecStart':
  argv=json.loads((r/'loaded.json').read_text())
  print(json.dumps({'type':'a(sasbttttuii)','data':[[argv[0],argv,False,0,0,0,0,pid(),0,0]]}))
 else: sys.exit(11)
 sys.exit(0)
cmd=a[0]
if cmd=='daemon-reload':
 unit=Path('/etc/systemd/system/xray.service').read_text()
 line=next(x for x in unit.splitlines() if x.startswith('ExecStart='))
 argv=shlex.split(line.split('=',1)[1])
 (r/'loaded.json').write_text(json.dumps(argv))
elif cmd=='show':
 if '--property=FragmentPath' in a:
  print('FragmentPath=/etc/systemd/system/xray.service\nDropInPaths=')
 else:
  print('MainPID=%d\nExecMainStartTimestamp=n/a\nExecMainStatus=0'%pid())
elif cmd=='is-active':
 print('active' if pid() else 'inactive')
 sys.exit(0 if pid() else 3)
elif cmd=='stop':
 with (r/'service.log').open('a') as f: f.write('stop\n')
 if (r/'hold-stop').exists():
  (r/'stop-entered').touch()
  while (r/'hold-stop').exists(): time.sleep(.01)
 old=pid()
 if old:
  os.kill(old,signal.SIGTERM)
  for n in range(200):
   p=Path('/proc/%d/stat'%old)
   if not p.exists() or p.read_text().split(') ')[1].startswith('Z'): break
   time.sleep(.01)
 (r/'pid').write_text('0')
elif cmd=='start':
 with (r/'service.log').open('a') as f: f.write('start\n')
 argv=json.loads((r/'loaded.json').read_text())
 log=(r/'core.log').open('ab')
 process=subprocess.Popen(argv,stdout=log,stderr=log,start_new_session=True)
 host,port=os.environ['XUI_TEST_API'].rsplit(':',1)
 for n in range(300):
  if process.poll() is not None: sys.exit(9)
  try:
   s=socket.create_connection((host,int(port)),.05); s.close()
   (r/'pid').write_text(str(process.pid)); sys.exit(0)
  except OSError: time.sleep(.01)
 process.kill(); sys.exit(9)
else: sys.exit(11)
`
	for _, name := range []string{"systemctl", "busctl"} {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XUI_TEST_SERVICE_ROOT", root)
	t.Setenv("XUI_TEST_API", api)
	t.Cleanup(func() {
		data, _ := os.ReadFile(filepath.Join(root, "pid"))
		pid, _ := strconv.Atoi(string(data))
		if pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
		if t.Failed() {
			logs, _ := os.ReadFile(filepath.Join(root, "core.log"))
			t.Logf("official Core logs: %s", logs)
		}
	})
}
