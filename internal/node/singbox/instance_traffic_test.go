package singbox

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCollectInstanceTraffic(t *testing.T) {
	// Keep the production systemd lookup and /proc read separate from the
	// synthetic HTTP response. Only the test process represents the unit here.
	pid := os.Getpid()
	dir := t.TempDir()
	systemctl := fmt.Sprintf("#!/bin/sh\nprintf 'ActiveState=active\\nMainPID=%d\\n'\n", pid)
	if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte(systemctl), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	bootID, err := processBootID(pid)
	if err != nil || !strings.HasPrefix(bootID, strconv.Itoa(pid)+":") {
		t.Fatalf("test process identity: %q, %v", bootID, err)
	}

	var responseBody atomic.Value
	responseBody.Store("")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.RequestURI() != "/connections" {
			t.Errorf("management request = %s %s", r.Method, r.URL.RequestURI())
		}
		_, _ = w.Write([]byte(responseBody.Load().(string)))
	}))
	defer server.Close()
	runtime := Runtime{PID: pid, BootID: bootID, Version: Version, APIAddress: strings.TrimPrefix(server.URL, "http://")}

	for _, sample := range []struct {
		name, totals, at string
		upload, download int64
	}{
		{"first sealed sample", "\"downloadTotal\":11387,\"uploadTotal\":244", "2030-01-02T03:04:05Z", 244, 11387},
		{"second sealed sample", "\"downloadTotal\":150943,\"uploadTotal\":57472", "2030-01-02T03:04:35Z", 57472, 150943},
		{"zero on same process", "\"downloadTotal\":0,\"uploadTotal\":0", "2030-01-02T03:05:05Z", 0, 0},
		{"exact int64", "\"downloadTotal\":9223372036854775807,\"uploadTotal\":9007199254740993", "2030-01-02T03:05:35.123456789Z", 9007199254740993, 9223372036854775807},
	} {
		t.Run(sample.name, func(t *testing.T) {
			const connection = "synthetic-connection-marker.example"
			responseBody.Store("{" + sample.totals + `,"connections":[{"metadata":{"host":"` + connection + `"},"upload":71,"download":19}],"memory":42}`)
			at, err := time.Parse(time.RFC3339Nano, sample.at)
			if err != nil {
				t.Fatal(err)
			}
			clock := func() time.Time { return at.In(time.FixedZone("test", 8*60*60)) }
			got, err := collectInstanceTraffic(context.Background(), "test-node", runtime, clock)
			if err != nil {
				t.Fatal(err)
			}
			want := InstanceTraffic{
				NodeID: "test-node", Source: "sing-box.clash.connections", CoreVersion: "1.14.4", BootID: bootID,
				ObservedAt: at, UploadBytes: sample.upload, DownloadBytes: sample.download,
			}
			if *got != want {
				t.Fatalf("sample = %+v, want %+v", got, want)
			}
			wire, err := json.Marshal(got)
			if err != nil || bytes.Contains(wire, []byte(connection)) || bytes.Contains(wire, []byte(`"connections"`)) {
				t.Fatalf("unsafe sample wire: %s, %v", wire, err)
			}
			t.Logf("upload=%d download=%d sampled=%s", got.UploadBytes, got.DownloadBytes, got.ObservedAt.Format(time.RFC3339Nano))
		})
	}

	for _, test := range []struct {
		name, body string
		status     int
		changed    bool
	}{
		{"missing top-level total", `{"uploadTotal":0,"connections":[{"downloadTotal":29}]}`, http.StatusOK, false},
		{"null total", `{"uploadTotal":0,"downloadTotal":null}`, http.StatusOK, false},
		{"negative total", `{"uploadTotal":0,"downloadTotal":-1}`, http.StatusOK, false},
		{"overflow", `{"uploadTotal":0,"downloadTotal":9223372036854775808}`, http.StatusOK, false},
		{"HTTP failure", `{"uploadTotal":0,"downloadTotal":0}`, http.StatusServiceUnavailable, false},
		{"process changed", `{"uploadTotal":0,"downloadTotal":0}`, http.StatusOK, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := instanceTrafficServer(t, test.status, test.body)
			defer server.Close()
			runtime := Runtime{PID: pid, BootID: bootID, Version: Version, APIAddress: strings.TrimPrefix(server.URL, "http://")}
			if test.changed {
				runtime.BootID += "-previous"
			}
			if sample, err := CollectInstanceTraffic(context.Background(), "test-node", runtime); sample != nil || err == nil {
				t.Fatalf("invalid sample was usable: %+v, %v", sample, err)
			}
		})
	}
}

func instanceTrafficServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.RequestURI() != "/connections" {
			t.Errorf("management request = %s %s", r.Method, r.URL.RequestURI())
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}
