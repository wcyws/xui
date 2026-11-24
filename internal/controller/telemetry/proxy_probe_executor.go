package telemetry

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/contracts/coreversions"
	"golang.org/x/net/proxy"
)

const ProxyProbeTarget = "https://www.google.com/generate_204"
const ProxyProbeBinary = "/usr/local/lib/xui/xray"

// ExecuteProxyProbe uses one short-lived official client and one HTTPS request.
// Core output and source config are deliberately never returned or logged.
func ExecuteProxyProbe(ctx context.Context, source ProbeSource, selection ProbeSelection) ProbeInput {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	unavailable := func(reason string) ProbeInput { return ProbeInput{State: "unavailable", Reason: reason} }
	release, asset, ok := coreversions.ControllerAsset(coreversions.Xray, coreversions.ProxyClient, runtime.GOARCH)
	if !ok || !matchesProxyProbeDigest(asset.BinarySHA256) {
		return unavailable("official_client_unavailable")
	}
	version, err := exec.CommandContext(ctx, ProxyProbeBinary, "version").Output()
	if err != nil || !strings.HasPrefix(string(version), "Xray "+release.Version+" ") {
		return unavailable("official_client_unavailable")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return unavailable("local_listener_unavailable")
	}
	port := listener.Addr().(*net.TCPAddr).Port
	input, err := source(ctx, selection, port)
	if err != nil {
		listener.Close()
		return unavailable("source_unavailable")
	}
	if len(input.Config) == 0 {
		listener.Close()
		return input
	}
	file, err := os.CreateTemp("", "xui-probe-*.json")
	if err != nil {
		listener.Close()
		return unavailable("client_config_unavailable")
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(input.Config)
	closeErr := file.Close()
	input.Config = nil
	if writeErr != nil || closeErr != nil {
		listener.Close()
		return unavailable("client_config_unavailable")
	}
	listener.Close()
	process := exec.CommandContext(ctx, ProxyProbeBinary, "run", "-config", file.Name())
	if err := process.Start(); err != nil {
		return unavailable("client_start_failed")
	}
	done := make(chan error, 1)
	go func() { done <- process.Wait() }()
	exited := false
	defer func() {
		if !exited {
			_ = process.Process.Kill()
			<-done
		}
	}()
	// Only loopback listener readiness is retried, never the remote request.
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	startup := time.NewTimer(3 * time.Second)
	defer startup.Stop()
	ready := false
	for !ready {
		select {
		case <-ctx.Done():
			input.State, input.Reason = "unavailable", "check_cancelled"
			return input
		case <-done:
			exited = true
			input.State, input.Reason = "unavailable", "client_start_failed"
			return input
		case <-startup.C:
			input.State, input.Reason = "unavailable", "client_start_timeout"
			return input
		case <-ticker.C:
			conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 20*time.Millisecond)
			if err == nil {
				conn.Close()
				ready = true
			}
		}
	}
	dialer, err := proxy.SOCKS5("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), nil, &net.Dialer{})
	if err != nil {
		return unavailable("local_proxy_unavailable")
	}
	transport := &http.Transport{DialContext: dialer.(proxy.ContextDialer).DialContext, TLSHandshakeTimeout: 15 * time.Second, DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, ProxyProbeTarget, nil)
	response, err := client.Do(req)
	input.State, input.Reason = "failed", "proxy_https_request_failed"
	if err != nil {
		return input
	}
	response.Body.Close()
	if response.StatusCode == http.StatusNoContent {
		input.State, input.Reason = "success", "http_204"
	} else {
		input.Reason = fmt.Sprintf("target_http_%d", response.StatusCode)
	}
	return input
}

// Verify the packaged digest before executing the official client.
func matchesProxyProbeDigest(want string) bool {
	file, err := os.Open(ProxyProbeBinary)
	if err != nil {
		return false
	}
	defer file.Close()
	digest := sha256.New()
	_, err = io.Copy(digest, file)
	return err == nil && hex.EncodeToString(digest.Sum(nil)) == want
}
