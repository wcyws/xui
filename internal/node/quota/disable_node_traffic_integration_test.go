package quota

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray"
)

func TestDisableNodeTrafficAgainstPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned Xray integration test")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !strings.Contains(string(version), "26.7.28") || !strings.Contains(string(version), "5ca6f4b") {
		t.Fatalf("XRAY_BINARY version = %q, error = %v; want pinned v26.7.28 / 5ca6f4b", version, err)
	}

	for _, partial := range []bool{false, true} {
		name := "all business inbounds"
		if partial {
			name = "real Core missing second handler"
		}
		t.Run(name, func(t *testing.T) {
			apiEndpoint := loopbackEndpoint(t)
			firstEndpoint := loopbackEndpoint(t)
			secondEndpoint := loopbackEndpoint(t)
			echo := startEnableVLESSEcho(t)
			firstID := "11111111-1111-4111-8111-111111111111"
			secondID := "22222222-2222-4222-8222-222222222222"
			configPath := writePinnedDisableInboundConfig(t, apiEndpoint, firstEndpoint, secondEndpoint,
				firstID, secondID, "node-first@example.test", "node-second@example.test")
			completeConfig, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatal(err)
			}
			process := exec.Command(binary, "run", "-c", configPath)
			var logs bytes.Buffer
			process.Stdout, process.Stderr = &logs, &logs
			if err := process.Start(); err != nil {
				t.Fatalf("start pinned Xray: %v", err)
			}
			done := make(chan struct{})
			go func() { _ = process.Wait(); close(done) }()
			t.Cleanup(func() {
				_ = process.Process.Kill()
				select {
				case <-done:
				case <-time.After(2 * time.Second):
					t.Error("pinned Xray did not exit after cleanup")
				}
				if t.Failed() && logs.Len() > 0 {
					t.Logf("pinned Xray logs:\n%s", logs.String())
				}
			})
			for _, endpoint := range []string{apiEndpoint, firstEndpoint, secondEndpoint} {
				waitForDisableVLESSClientTCP(t, endpoint, done)
			}
			payload := []byte("n06-f10-node-quota-roundtrip")
			assertEnableVLESSRoundTrip(t, firstEndpoint, firstID, echo, payload)
			assertEnableVLESSRoundTrip(t, secondEndpoint, secondID, echo, payload)
			assertNodeTrafficAPIResponds(t, binary, apiEndpoint)

			provider := xray.NewUserProvider(apiEndpoint)
			if partial {
				if err := provider.RemoveInbound(context.Background(), "business-control"); err != nil {
					t.Fatalf("prepare real missing handler: %v", err)
				}
			}
			request := NodeTrafficDisableRequest{
				Plan: EnforcementPlan{Node: Decision{Allowed: false, Reason: "node_quota"}, Inbounds: []InboundPlan{
					{InboundID: "first-stable", XrayTag: "business-target", Protocol: "vless"},
					{InboundID: "second-stable", XrayTag: "business-control", Protocol: "vless"},
				}},
				CompleteConfig: completeConfig,
			}
			ids, err := DisableNodeTraffic(context.Background(), provider, request)
			if partial {
				if want := []string{"first-stable"}; !reflect.DeepEqual(ids, want) {
					t.Fatalf("partial successful IDs = %#v, want %#v", ids, want)
				}
				if err == nil || !strings.Contains(err.Error(), `inbound_id="second-stable"`) ||
					!strings.Contains(err.Error(), `tag="business-control"`) || !strings.Contains(err.Error(), "phase=remove-inbound") {
					t.Fatalf("missing real Core handler error = %v, want failed ID/tag and provider RPC cause", err)
				}
			} else if err != nil || !reflect.DeepEqual(ids, []string{"first-stable", "second-stable"}) {
				t.Fatalf("DisableNodeTraffic(): IDs = %#v, error = %v", ids, err)
			}
			assertEnableVLESSAuthFails(t, firstEndpoint, firstID, echo, payload)
			assertEnableVLESSAuthFails(t, secondEndpoint, secondID, echo, payload)
			assertNodeTrafficAPIResponds(t, binary, apiEndpoint)
		})
	}
}

func assertNodeTrafficAPIResponds(t *testing.T, binary, endpoint string) {
	t.Helper()
	if output, err := exec.Command(binary, "api", "lsi", "--server="+endpoint).CombinedOutput(); err != nil {
		t.Fatalf("pinned Xray API did not respond: %v (%s)", err, output)
	}
}
