package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	task "github.com/wcyws/xui/internal/contracts/task"
	domain "github.com/wcyws/xui/internal/controller/certificates"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/controller/tasks"
)

type dnsRoundTrip func(*http.Request) (*http.Response, error)

func (f dnsRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Actual official SDK over HTTP, real BuildController/router/registry/runner and
// SQLite. This peer is protocol evidence only, never a Cloudflare cloud result.
func TestCloudflareDNSProductionChain(t *testing.T) {
	var mu sync.Mutex
	pendingReadbackFailure := false
	records := map[string]map[string]any{}
	writes := 0
	mode := ""
	lastBody := map[string]any{}
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer dns-private-fixture" {
			t.Error("saved provider Bearer not used")
		}
		reply := func(status int, value any) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(value)
		}
		good := func(result any) {
			reply(200, map[string]any{"success": true, "result": result, "result_info": map[string]any{"page": 1, "per_page": 100}})
		}
		if r.URL.Path == "/client/v4/zones/zone-proof" {
			good(map[string]any{"id": "zone-proof", "name": "frt.cc.cd"})
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/client/v4/zones/zone-proof/dns_records/")
		if r.Method == "GET" {
			if pendingReadbackFailure && !strings.HasSuffix(r.URL.Path, "/dns_records") {
				pendingReadbackFailure = false
				reply(500, map[string]any{"success": false, "errors": []any{map[string]any{"code": 1000}}})
				return
			}

			if strings.HasSuffix(r.URL.Path, "/dns_records") {
				result := []map[string]any{}
				if r.URL.Query().Get("page") == "" {
					for _, v := range records {
						result = append(result, v)
					}
				}
				good(result)
				return
			}
			if v, ok := records[id]; ok {
				good(v)
			} else {
				reply(404, map[string]any{"success": false, "errors": []any{map[string]any{"code": 81044, "message": "private-fixture-error"}}})
			}
			return
		}
		writes++
		lastBody = map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&lastBody)
		if mode == "server_error" || mode == "timeout" {
			status := 500
			if mode == "timeout" {
				status = 408
			}
			reply(status, map[string]any{"success": false, "errors": []any{map[string]any{"code": 1000}}})
			return
		}
		if mode == "reject" {
			reply(403, map[string]any{"success": false, "errors": []any{map[string]any{"code": 10000, "message": "dns-private-fixture"}}})
			return
		}
		if r.Method == "POST" {
			id = fmt.Sprintf("record-%d", writes)
			records[id] = map[string]any{"id": id, "name": lastBody["name"], "type": lastBody["type"], "content": lastBody["content"], "ttl": lastBody["ttl"], "proxied": lastBody["proxied"], "proxiable": true, "comment": "keep", "tags": []string{"keep"}}
		} else {
			for k, v := range lastBody {
				records[id][k] = v
			}
		}
		if records[id]["proxied"] == true {
			records[id]["ttl"] = 1
		}
		if mode == "drop" {
			conn, _, _ := w.(http.Hijacker).Hijack()
			_ = conn.Close()
			return
		}
		if mode == "readback_fail" {
			pendingReadbackFailure = true
		}
		good(records[id])
	}))
	defer peer.Close()
	original := http.DefaultTransport
	target, _ := url.Parse(peer.URL)
	originalClientTransport := http.DefaultClient.Transport
	http.DefaultClient.Transport = dnsRoundTrip(func(r *http.Request) (*http.Response, error) {
		c := r.Clone(r.Context())
		u := *r.URL
		u.Scheme = target.Scheme
		u.Host = target.Host
		c.URL = &u
		return original.RoundTrip(c)
	})
	defer func() { http.DefaultClient.Transport = originalClientTransport }()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer c.ReleaseUnstartedResources()
	c.dispatcher.Start(context.Background())
	defer c.dispatcher.Shutdown()
	router := httpapi.BuildRouter(c.Services)
	request := func(method, path, body string, status int) json.RawMessage {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		var env struct{ Data json.RawMessage }
		_ = json.Unmarshal(w.Body.Bytes(), &env)
		return env.Data
	}
	var credential struct{ ID string }
	_ = json.Unmarshal(request("POST", "/api/v1/credentials", `{"name":"fixture","type":"password","username":"root","secret":"local-only"}`, 200), &credential)
	var node struct{ ID string }
	_ = json.Unmarshal(request("POST", "/api/v1/nodes", `{"alias":"DNS","host":"127.0.0.1","port":9,"credential":"`+credential.ID+`"}`, 200), &node)
	var provider domain.ProviderView
	_ = json.Unmarshal(request("POST", "/api/v1/cloudflare/providers", `{"name":"DNS","zone_id":"zone-proof","token":"dns-private-fixture"}`, 200), &provider)
	var hostname domain.Hostname
	_ = json.Unmarshal(request("POST", "/api/v1/hostnames", `{"node_id":"`+node.ID+`","provider_id":"`+provider.ID+`","fqdn":"worker-dns-2192.frt.cc.cd"}`, 200), &hostname)
	path := "/api/v1/hostnames/" + hostname.ID + "/dns-records"
	store := storetasks.NewRepository(db, storecore.NewTransactor(db))
	wait := func(raw json.RawMessage) task.Task {
		t.Helper()
		var accepted task.Task
		_ = json.Unmarshal(raw, &accepted)
		if accepted.Kind != domain.DNSUpsertTaskKind && accepted.Kind != domain.DNSProxyTaskKind {
			t.Fatal(accepted)
		}
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
			v, e := store.Get(context.Background(), accepted.ID)
			if e != nil {
				t.Fatal(e)
			}
			if v.Status != task.StatusQueued && v.Status != task.StatusRunning {
				if strings.Contains(string(v.Payload), "dns-private-fixture") {
					t.Fatal("secret leaked")
				}
				return v
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("task timeout")
		return task.Task{}
	}
	outcome := func(v task.Task, want string) domain.DNSTaskResult {
		t.Helper()
		var r domain.DNSTaskResult
		_ = json.Unmarshal(v.Payload, &r)
		if r.Outcome != want || v.NodeID == nil || *v.NodeID != node.ID {
			t.Fatalf("result %s", v.Payload)
		}
		return r
	}
	create := func(typ, ip string) domain.DNSTaskResult {
		v := wait(request("POST", path, fmt.Sprintf(`{"type":%q,"content":%q,"ttl":300,"proxied":false}`, typ, ip), 202))
		r := outcome(v, "success")
		if r.Before != nil || r.Mutation == nil || r.Observed == nil || v.Progress != 100 {
			t.Fatal(r)
		}
		return r
	}
	// Missing explicit fields create neither Task nor HTTP mutation.
	request("POST", path, `{"type":"A","content":"192.0.2.121","ttl":300}`, 400)
	request("POST", path, `{"type":"AAAA","content":"192.0.2.121","ttl":300,"proxied":false}`, 400)
	var list domain.DNSRecords
	_ = json.Unmarshal(request("GET", path, "", 200), &list)
	if list.Records == nil || len(list.Records) != 0 {
		t.Fatal(list)
	}
	survivor := create("A", "192.0.2.123")
	a := create("A", "192.0.2.121")
	aaaa := create("AAAA", "2001:db8::121")
	_ = json.Unmarshal(request("GET", path, "", 200), &list)
	if len(list.Records) != 3 {
		t.Fatal(list)
	}
	mu.Lock()
	records["readonly-txt"] = map[string]any{"id": "readonly-txt", "name": hostname.FQDN, "type": "TXT", "content": "read-only fixture", "ttl": 300, "proxied": false, "proxiable": false}
	readOnlyWrites := writes
	mu.Unlock()
	_ = json.Unmarshal(request("GET", path, "", 200), &list)
	if len(list.Records) != 4 {
		t.Fatal("non-address record projection unavailable", list)
	}
	outcome(wait(request("POST", path+"/readonly-txt/proxy", `{"proxied":true}`, 202)), "failed")
	mu.Lock()
	if writes != readOnlyWrites {
		t.Error("non-address record mutated")
	}
	mu.Unlock()
	v := wait(request("POST", path, fmt.Sprintf(`{"record_id":%q,"type":"A","content":"192.0.2.122","ttl":600,"proxied":false}`, a.Mutation.ID), 202))
	updated := outcome(v, "success")
	if updated.Before.Content != "192.0.2.121" || updated.Observed.Content != "192.0.2.122" {
		t.Fatal(updated)
	}
	for _, proxy := range []bool{true, false} {
		v = wait(request("POST", path+"/"+a.Mutation.ID+"/proxy", fmt.Sprintf(`{"proxied":%t}`, proxy), 202))
		outcome(v, "success")
		mu.Lock()
		if len(lastBody) != 1 || lastBody["proxied"] != proxy || records[a.Mutation.ID]["comment"] != "keep" || records[survivor.Mutation.ID]["content"] != "192.0.2.123" || records[aaaa.Mutation.ID]["content"] != "2001:db8::121" {
			t.Error("sparse proxy or survivor mismatch")
		}
		mu.Unlock()
	}
	// Target type mismatch has zero mutation.
	mu.Lock()
	beforeWrites := writes
	mu.Unlock()
	outcome(wait(request("POST", path, fmt.Sprintf(`{"record_id":%q,"type":"AAAA","content":"2001:db8::122","ttl":600,"proxied":false}`, a.Mutation.ID), 202)), "failed")
	mu.Lock()
	if writes != beforeWrites {
		t.Error("mismatched type written")
	}
	mu.Unlock()
	// A real SQL failure before mutation must stop the external request.
	_, err = db.Exec(`CREATE TRIGGER dns_proof_stop BEFORE UPDATE ON tasks WHEN NEW.phase='mutation' BEGIN SELECT RAISE(ABORT,'proof persistence failure'); END`)
	if err != nil {
		t.Fatal(err)
	}
	failed := wait(request("POST", path, `{"type":"A","content":"192.0.2.124","ttl":300,"proxied":false}`, 202))
	if failed.Status != task.StatusFailed || failed.Phase != "checking_record" {
		t.Fatal(failed)
	}
	mu.Lock()
	if writes != beforeWrites {
		t.Error("mutation after persist failure")
	}
	mu.Unlock()
	_, _ = db.Exec(`DROP TRIGGER dns_proof_stop`)
	for _, test := range []struct{ mode, want string }{{"reject", "failed"}, {"drop", "unknown"}, {"server_error", "unknown"}, {"timeout", "unknown"}, {"readback_fail", "unknown"}} {
		mu.Lock()
		mode = test.mode
		start := writes
		mu.Unlock()
		v = wait(request("POST", path, `{"type":"A","content":"192.0.2.125","ttl":300,"proxied":false}`, 202))
		r := outcome(v, test.want)
		mu.Lock()
		if writes != start+1 {
			t.Error("SDK retried mutation")
		}
		mode = ""
		mu.Unlock()
		if test.mode == "reject" && (r.HTTPStatus == nil || *r.HTTPStatus != 403 || len(r.CFErrorCodes) != 1 || r.CFErrorCodes[0] != 10000) {
			t.Fatal(r)
		}
		if test.mode == "readback_fail" && (r.Mutation == nil || r.Observed != nil || r.HTTPStatus == nil || *r.HTTPStatus != 500) {
			t.Fatal(r)
		}
		if test.mode == "drop" && (r.HTTPStatus != nil || r.Mutation != nil) {
			t.Fatal(r)
		}
	}
	// Only DNS unfinished tasks are classified. Recorded mutation survives.
	raw, _ := json.Marshal(updated)
	queued, err := tasks.NewTaskCreator(store).CreateTask(context.Background(), domain.DNSUpsertTaskKind, &node.ID, raw)
	if err != nil {
		t.Fatal(err)
	}
	rebuilt, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer rebuilt.ReleaseUnstartedResources()
	if err = rebuilt.certificates.RecoverInterruptedDNS(context.Background()); err != nil {
		t.Fatal(err)
	}
	classified, _ := store.Get(context.Background(), queued.ID)
	r := outcome(classified, "unknown")
	if classified.Status != task.StatusFailed || r.Phase != "process_interrupted" || r.Mutation == nil || r.Requested.Content != "192.0.2.122" {
		t.Fatal(classified)
	}
	mu.Lock()
	finalWrites := writes
	mu.Unlock()
	if err = rebuilt.certificates.RecoverInterruptedDNS(context.Background()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	if writes != finalWrites {
		t.Error("interrupted mutation replayed")
	}
	mu.Unlock()
	t.Log("real SDK/HTTP/SQLite: A+AAAA, exact-ID update, sparse proxy on/off, preserved survivors, zero-write prechecks/persistence failure, single-attempt rejection/unknown, interrupted facts preserved with zero replay")
}
