package telemetry

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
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
	release, asset, ok := coreversions.ControllerAsset(coreversions.Xray, coreversions.ProxyClient, runtime.GOARCH)
	if !ok {
		return ProbeInput{State: "unavailable", Reason: "official_client_unavailable"}
	}
	return executeProxyProbe(ctx, ProxyProbeBinary, release.Version, asset.BinarySHA256, source, selection)
}

func executeProxyProbe(ctx context.Context, binary, version, digest string, source ProbeSource, selection ProbeSelection) ProbeInput {
	unavailable := func(reason string) ProbeInput { return ProbeInput{State: "unavailable", Reason: reason} }
	if !matchesProxyProbeDigest(binary, digest) {
		return unavailable("official_client_unavailable")
	}
	rawVersion, err := exec.CommandContext(ctx, binary, "version").Output()
	if err != nil || !strings.HasPrefix(string(rawVersion), "Xray "+version+" ") {
		return unavailable("official_client_unavailable")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return unavailable("local_listener_unavailable")
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	input, err := source(ctx, selection, port)
	config := input.Config
	input.Config = nil
	unavailableWithSource := func(reason string) ProbeInput {
		input.State, input.Reason = "unavailable", reason
		return input
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return unavailableWithSource("source_timeout")
	}
	if ctx.Err() != nil || errors.Is(err, context.Canceled) {
		return unavailableWithSource("source_cancelled")
	}
	if err != nil {
		return unavailableWithSource("source_unavailable")
	}
	if len(config) == 0 {
		return input
	}
	file, err := os.CreateTemp("", "xui-probe-*.json")
	if err != nil {
		return unavailableWithSource("client_config_unavailable")
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(config)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		return unavailableWithSource("client_config_unavailable")
	}
	listener.Close()
	clientStartFailure := func() ProbeInput {
		switch ctx.Err() {
		case context.DeadlineExceeded:
			return unavailableWithSource("client_start_timeout")
		case context.Canceled:
			return unavailableWithSource("check_cancelled")
		default:
			return unavailableWithSource("client_start_failed")
		}
	}
	process := exec.CommandContext(ctx, binary, "run", "-config", file.Name())
	if err := process.Start(); err != nil {
		return clientStartFailure()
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
			return clientStartFailure()
		case <-done:
			exited = true
			return clientStartFailure()
		case <-startup.C:
			return unavailableWithSource("client_start_timeout")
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
		return unavailableWithSource("local_proxy_unavailable")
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
func matchesProxyProbeDigest(binary, want string) bool {
	file, err := os.Open(binary)
	if err != nil {
		return false
	}
	defer file.Close()
	digest := sha256.New()
	_, err = io.Copy(digest, file)
	return err == nil && hex.EncodeToString(digest.Sum(nil)) == want
}
