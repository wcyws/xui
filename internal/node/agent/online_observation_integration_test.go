//go:build linux

package agent_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/metrics"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// Real official Core/SQLite/RunAgent/UDS. Only system-manager commands use the
// existing isolated process adapter. No online RPC values are supplied by tests.
func TestOnlineObservationProductionOwner(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("official XRAY_BINARY required")
	}
	if _, err := os.Stat("/etc/systemd/system/xray.service"); !os.IsNotExist(err) {
		t.Fatal("preserve host xray unit")
	}
	t.Cleanup(func() { os.Remove("/etc/systemd/system/xray.service") })
	root := t.TempDir()
	os.Chmod(root, 0700)
	active := filepath.Join(root, "active.json")
	api := net.JoinHostPort("127.0.0.1", fmtPort(t))
	pushWriteFile(t, active, []byte(`{"outbounds":[{"protocol":"freedom"}]}`))
	pushServiceTools(t, root, binary, active, api)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	defer xray.NewRuntimeStatusProvider().StopActive(context.Background())
	dbPath := filepath.Join(root, "state.db")
	db, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	if err = statecore.NewMetaRepository(db).SetMeta(statecore.NodeIDMetaKey, "online-node"); err != nil {
		t.Fatal(err)
	}
	_, err = counters.NewCounterRepo(db).AddDelta(counters.TrafficScope{Type: "node", ID: "online-node"}, counters.TrafficDelta{}, 0, 0, 0, "prepared")
	if err != nil {
		t.Fatal(err)
	}
	cfg := agent.AgentConfig{StateDBPath: dbPath, IPCSocketPath: filepath.Join(root, "a"), Core: agent.AgentCoreConfig{Type: "xray", APIAddress: api}}
	start := func() func() {
		runCtx, stop := context.WithCancel(ctx)
		done := make(chan error, 1)
		go func() { done <- agent.RunAgent(runCtx, cfg) }()
		pushWait(t, func() bool {
			select {
			case e := <-done:
				t.Fatalf("Agent startup: %v", e)
			default:
			}
			_, e := os.Stat(cfg.IPCSocketPath)
			return e == nil
		})
		return func() {
			stop()
			if e := <-done; e != nil {
				t.Fatal(e)
			}
		}
	}
	stop := start()
	defer func() {
		if stop != nil {
			stop()
		}
	}()
	snapshot := func(reason string) {
		r := trafficCommand(t, cfg.IPCSocketPath, "snapshot", map[string]any{})
		var data struct {
			Online struct {
				Value metrics.XrayOnline `json:"value"`
				Error *string            `json:"error"`
			} `json:"xray_online"`
		}
		if !r.OK || json.Unmarshal(r.Data, &data) != nil {
			t.Fatal("snapshot failed")
		}
		if reason != "" {
			if data.Online.Error == nil || *data.Online.Error != "xray_online."+reason {
				t.Fatalf("expected %s: %s", reason, r.Data)
			}
		} else if data.Online.Error != nil || data.Online.Value.ClientIDs == nil || len(data.Online.Value.ClientIDs) != 0 {
			t.Fatalf("expected real successful empty: %s", r.Data)
		}
	}
	snapshot("source_unavailable")
	vPort := pushPort(t)
	apiFragment, e := compiler.CompileLocalAPI(api)
	if e != nil {
		t.Fatal(e)
	}
	makeBundle := func(revision string, online bool) string {
		config := compiler.CompilePolicyStats(ir.NodeIR{})
		config["policy"].(map[string]any)["levels"].(map[string]any)["0"].(map[string]any)["statsUserOnline"] = online
		config["api"] = apiFragment.API
		config["inbounds"] = []any{apiFragment.Inbound, map[string]any{"tag": "v", "protocol": "vless", "listen": "127.0.0.1", "port": vPort, "settings": map[string]any{"decryption": "none", "clients": []any{}}}}
		config["routing"] = map[string]any{"rules": []any{apiFragment.Rule}}
		config["outbounds"] = []any{map[string]any{"protocol": "freedom", "tag": "out", "settings": map[string]any{"finalRules": []any{map[string]any{"action": "allow", "network": []string{"tcp"}, "ip": []string{"127.0.0.0/8"}}}}}}
		quota := int64(1 << 30)
		policy := trafficpolicy.TrafficPolicyDocument{NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut, NodeQuotaBytes: &quota, ClientIdentities: []trafficpolicy.ClientTrafficIdentity{}, InboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "v", XrayTag: "v"}}, OutboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "out", XrayTag: "out"}}, ClientEligibilities: []trafficpolicy.ClientEligibility{}, InboundMemberships: []trafficpolicy.InboundMembership{{InboundID: "v", Protocol: "vless", ClientIDs: []string{}}}}
		b := bundle.NewBundle(bundle.Manifest{SchemaVersion: bundle.SchemaVersionV2, NodeID: "online-node", RevisionID: revision, CoreType: "xray", CoreVersion: "26.7.28"})
		for kind, v := range map[bundle.Kind]any{bundle.KindCoreConfig: config, bundle.KindTrafficPolicy: policy} {
			raw, _ := json.Marshal(v)
			if e := b.AddComponent(bundle.ComponentDescriptor{Kind: kind, JSON: raw}); e != nil {
				t.Fatal(e)
			}
		}
		raw, e := json.Marshal(b)
		if e != nil {
			t.Fatal(e)
		}
		path := filepath.Join(root, revision+".json")
		pushWriteFile(t, path, raw)
		return path
	}
	apply := func(path string) {
		r := trafficCommand(t, cfg.IPCSocketPath, "deploy.apply", map[string]any{"bundle_path": path})
		if !r.OK {
			t.Fatalf("Apply failed: %s %v", r.Data, r.Error)
		}
	}
	apply(makeBundle("old", false))
	snapshot("not_enabled")
	apply(makeBundle("new", true))
	snapshot("")
	// A real runtime identity outside the paired Bundle must make the whole
	// online extension unavailable, never a partial successful empty list.
	const extraUUID = "77777777-7777-4777-8777-777777777777"
	if e := xray.NewUserProvider(api).AddVLESSUser(ctx, "v", xray.VLESSUser{UUID: extraUUID, CoreEmail: "unmapped-online-proof"}); e != nil {
		t.Fatal(e)
	}
	var sourceIP net.IP
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil {
			sourceIP = n.IP
			break
		}
	}
	if sourceIP == nil {
		t.Fatal("nonloopback source required for real online proof")
	}
	conn, e := (&net.Dialer{Timeout: time.Second, LocalAddr: &net.TCPAddr{IP: sourceIP}}).DialContext(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(vPort)))
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	target := trafficEcho(t)
	host, portText, _ := net.SplitHostPort(target)
	port, _ := strconv.Atoi(portText)
	id, _ := hex.DecodeString(strings.ReplaceAll(extraUUID, "-", ""))
	wire := append([]byte{0}, id...)
	wire = append(wire, 0, 1, byte(port>>8), byte(port), 1)
	wire = append(wire, net.ParseIP(host).To4()...)
	wire = append(wire, []byte("identity-proof")...)
	conn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, e := conn.Write(wire); e != nil {
		t.Fatal(e)
	}
	echo := make([]byte, 2+len("identity-proof"))
	if _, e := io.ReadFull(conn, echo); e != nil {
		t.Fatal(e)
	}
	snapshot("identity_unknown")
	conn.Close()
	pushWait(t, func() bool {
		keys, e := xray.NewStatsProvider(api).GetAllOnlineUsers(ctx)
		return e == nil && len(keys) == 0
	})
	snapshot("")
	before, _ := os.ReadFile(filepath.Join(root, "service.log"))
	for i := 0; i < 2; i++ {
		snapshot("")
	}
	after, _ := os.ReadFile(filepath.Join(root, "service.log"))
	if !bytes.Equal(before, after) {
		t.Fatal("observation mutated Core")
	}
	// External restart must not acquire generation evidence from a row/file/PID.
	if _, e := exec.Command("systemctl", "restart", "xray.service").Output(); e != nil {
		t.Fatal(e)
	}
	snapshot("generation_changed")
	stop()
	stop = nil
	// A normal startup rebuild installs a known generation; force only the later
	// report write to fail, so Complete/confirmable remain false with a real Core.
	_, err = db.Exec(`CREATE TRIGGER fail_online_proof_report BEFORE INSERT ON enforcement_states BEGIN SELECT RAISE(ABORT,'online-proof-report-failure'); END`)
	if err != nil {
		t.Fatal(err)
	}
	cfg.TrafficInterval = time.Hour
	stop = start()
	// Only the startup tick may have failed/rebuilt. Once the blocked owner
	// serves reads, neither SQLite state nor service mutations may advance.
	snapshot("")
	var beforeVersion, afterVersion int
	if e := db.QueryRow("PRAGMA data_version").Scan(&beforeVersion); e != nil {
		t.Fatal(e)
	}
	beforeServices, _ := os.ReadFile(filepath.Join(root, "service.log"))
	snapshot("")
	snapshot("")
	if e := db.QueryRow("PRAGMA data_version").Scan(&afterVersion); e != nil {
		t.Fatal(e)
	}
	afterServices, _ := os.ReadFile(filepath.Join(root, "service.log"))
	if beforeVersion != afterVersion || !bytes.Equal(beforeServices, afterServices) {
		t.Fatal("online reads mutated blocked owner state or Core")
	}
	t.Log("real successful empty independent of failed quota receipt; no read recovery; old flag and external generation rejected")
}
func fmtPort(t *testing.T) string { return strconv.Itoa(pushPort(t)) }
