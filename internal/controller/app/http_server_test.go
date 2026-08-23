package app

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/httpapi"
)

func TestNetHTTPServerBuildRouterLifecycle(t *testing.T) {
	address := freeTCPAddress(t)
	router := httpapi.BuildRouter(httpapi.Services{
		SPA: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "spa")
		}),
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startErr := make(chan error, 1)
	go func() {
		startErr <- NewNetHTTPServer(address).Start(ctx, router)
	}()

	baseURL := "http://" + address
	spaResponse := waitForHTTP(t, baseURL+"/")
	spaBody, err := io.ReadAll(spaResponse.Body)
	if err != nil {
		spaResponse.Body.Close()
		t.Fatalf("read SPA response: %v", err)
	}
	if err := spaResponse.Body.Close(); err != nil {
		t.Fatalf("close SPA response: %v", err)
	}
	if spaResponse.StatusCode != http.StatusOK || string(spaBody) != "spa" {
		t.Fatalf("SPA response = status %d body %q, want 200 and %q", spaResponse.StatusCode, spaBody, "spa")
	}

	summaryResponse := waitForHTTP(t, baseURL+"/api/v1/dashboard/summary")
	defer summaryResponse.Body.Close()
	if summaryResponse.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("summary status = %d, want %d; body=%s", summaryResponse.StatusCode, http.StatusServiceUnavailable, readBody(t, summaryResponse))
	}
	var summaryEnvelope struct {
		OK    bool `json:"ok"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(summaryResponse.Body).Decode(&summaryEnvelope); err != nil {
		t.Fatalf("decode summary response: %v", err)
	}
	if summaryEnvelope.OK || summaryEnvelope.Error.Code != "UNAVAILABLE" {
		t.Fatalf("summary envelope = %#v, want ok=false and UNAVAILABLE", summaryEnvelope)
	}

	cancel()
	select {
	case err := <-startErr:
		if err != nil {
			t.Fatalf("Start after context cancellation = %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not return after context cancellation")
	}
	waitForTCPClosed(t, address)
}

func TestNetHTTPSServerTLSLifecycle(t *testing.T) {
	certificate, err := tls.X509KeyPair([]byte(startupPreflightTestCertificate), []byte(startupPreflightTestPrivateKey))
	if err != nil {
		t.Fatalf("load test certificate: %v", err)
	}

	address := freeTCPAddress(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startErr := make(chan error, 1)
	go func() {
		startErr <- NewNetHTTPSServer(address, certificate).Start(ctx, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "tls")
		}))
	}()

	response := waitForHTTPS(t, "https://"+address)
	body, err := io.ReadAll(response.Body)
	if err != nil {
		response.Body.Close()
		t.Fatalf("read HTTPS response: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close HTTPS response: %v", err)
	}
	if response.StatusCode != http.StatusOK || string(body) != "tls" {
		t.Fatalf("HTTPS response = status %d body %q, want 200 and %q", response.StatusCode, body, "tls")
	}

	cancel()
	select {
	case err := <-startErr:
		if err != nil {
			t.Fatalf("HTTPS Start after context cancellation = %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("HTTPS Start did not return after context cancellation")
	}
	waitForTCPClosed(t, address)
}

func TestHTTPServerCoordinatorStartsEnabledTransportsOnce(t *testing.T) {
	testHandler := &coordinatorTestHandler{}
	for _, test := range []struct {
		name         string
		httpEnabled  bool
		httpsEnabled bool
	}{
		{name: "HTTP only", httpEnabled: true},
		{name: "HTTPS only", httpsEnabled: true},
		{name: "HTTP and HTTPS", httpEnabled: true, httpsEnabled: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var httpServer, httpsServer *coordinatorTestServer
			if test.httpEnabled {
				httpServer = newCoordinatorTestServer()
			}
			if test.httpsEnabled {
				httpsServer = newCoordinatorTestServer()
			}

			coordinator, err := NewHTTPServerCoordinator(httpServer, httpsServer)
			if err != nil {
				t.Fatalf("NewHTTPServerCoordinator() error = %v", err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			startErr := make(chan error, 1)
			go func() {
				startErr <- coordinator.Start(ctx, testHandler)
			}()

			if httpServer != nil {
				waitForCoordinatorCall(t, httpServer)
				if httpServer.calls != 1 {
					t.Fatalf("HTTP Start calls = %d, want 1", httpServer.calls)
				}
				if httpServer.handler != testHandler {
					t.Fatal("HTTP transport did not receive the shared handler")
				}
			}
			if httpsServer != nil {
				waitForCoordinatorCall(t, httpsServer)
				if httpsServer.calls != 1 {
					t.Fatalf("HTTPS Start calls = %d, want 1", httpsServer.calls)
				}
				if httpsServer.handler != testHandler {
					t.Fatal("HTTPS transport did not receive the shared handler")
				}
			}
			if httpServer != nil && httpsServer != nil && httpServer.ctx != httpsServer.ctx {
				t.Fatal("HTTP and HTTPS transports did not receive the same child context")
			}

			cancel()
			select {
			case err := <-startErr:
				if err != nil {
					t.Fatalf("coordinator after context cancellation = %v, want nil", err)
				}
			case <-time.After(time.Second):
				t.Fatal("coordinator did not wait for enabled transports to exit")
			}
		})
	}
}

func TestHTTPServerCoordinatorRequiresTransport(t *testing.T) {
	if _, err := NewHTTPServerCoordinator(nil, nil); err == nil {
		t.Fatal("NewHTTPServerCoordinator(nil, nil) = nil error, want validation error")
	}
}

func TestHTTPServerCoordinatorParentCancellationWaitsForBoth(t *testing.T) {
	release := make(chan struct{})
	httpServer := newCoordinatorTestServer()
	httpServer.cancelObserved = make(chan struct{})
	httpServer.release = release
	httpsServer := newCoordinatorTestServer()
	httpsServer.cancelObserved = make(chan struct{})
	httpsServer.release = release

	coordinator, err := NewHTTPServerCoordinator(httpServer, httpsServer)
	if err != nil {
		t.Fatalf("NewHTTPServerCoordinator() error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startErr := make(chan error, 1)
	go func() {
		startErr <- coordinator.Start(ctx, &coordinatorTestHandler{})
	}()
	waitForCoordinatorCall(t, httpServer)
	waitForCoordinatorCall(t, httpsServer)

	cancel()
	select {
	case <-httpServer.cancelObserved:
	case <-time.After(time.Second):
		t.Fatal("HTTP transport did not observe parent cancellation")
	}
	select {
	case <-httpsServer.cancelObserved:
	case <-time.After(time.Second):
		t.Fatal("HTTPS transport did not observe parent cancellation")
	}
	select {
	case err := <-startErr:
		t.Fatalf("coordinator returned before both transports were released: %v", err)
	default:
	}

	close(release)
	select {
	case err := <-startErr:
		if err != nil {
			t.Fatalf("coordinator after releasing both transports = %v, want nil", err)
		}
	case <-time.After(time.Second):
		t.Fatal("coordinator did not return after both transports exited")
	}
}

func TestNetHTTPServerOccupiedAddressPreservesListenError(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("open occupied listener: %v", err)
	}
	defer listener.Close()

	err = NewNetHTTPServer(listener.Addr().String()).Start(context.Background(), http.NotFoundHandler())
	if err == nil {
		t.Fatal("Start on an occupied address = nil, want listen error")
	}
	var operationError *net.OpError
	if !errors.As(err, &operationError) {
		t.Fatalf("Start error = %T %v, want *net.OpError", err, err)
	}
	if !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("Start error = %v, want EADDRINUSE cause", err)
	}
}

func TestNetHTTPServerGracefulShutdownTimeoutReturnsCause(t *testing.T) {
	address := freeTCPAddress(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	handlerStarted := make(chan struct{})
	handlerFinished := make(chan struct{})
	startErr := make(chan error, 1)
	go func() {
		startErr <- NewNetHTTPServer(address).Start(ctx, http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
			close(handlerStarted)
			_, _ = request.Body.Read(make([]byte, 1))
			close(handlerFinished)
		}))
	}()

	connection := dialTCP(t, address)
	defer connection.Close()
	if _, err := io.WriteString(connection, "GET / HTTP/1.1\r\nHost: "+address+"\r\nConnection: keep-alive\r\nContent-Length: 1\r\n\r\n"); err != nil {
		t.Fatalf("write blocking request: %v", err)
	}
	select {
	case <-handlerStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("blocking handler did not start")
	}

	cancel()
	select {
	case err := <-startErr:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Start after graceful timeout = %v, want context deadline exceeded", err)
		}
	case <-time.After(7 * time.Second):
		t.Fatal("Start did not return after graceful shutdown timeout")
	}
	select {
	case <-handlerFinished:
	case <-time.After(2 * time.Second):
		t.Fatal("forced close did not unblock active handler")
	}
}

func freeTCPAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve free TCP address: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("release free TCP address: %v", err)
	}
	return address
}

func waitForHTTP(t *testing.T, url string) *http.Response {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		response, err := http.Get(url)
		if err == nil {
			return response
		}
		lastErr = err
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("GET %s did not become reachable: %v", url, lastErr)
	return nil
}

func waitForHTTPS(t *testing.T, url string) *http.Response {
	t.Helper()
	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	t.Cleanup(transport.CloseIdleConnections)
	client := &http.Client{Transport: transport}
	deadline := time.Now().Add(2 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		response, err := client.Get(url)
		if err == nil {
			return response
		}
		lastErr = err
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("GET %s did not become reachable: %v", url, lastErr)
	return nil
}

func waitForTCPClosed(t *testing.T, address string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err != nil {
			return
		}
		_ = connection.Close()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("TCP listener at %s still accepts connections", address)
}

func dialTCP(t *testing.T, address string) net.Conn {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err == nil {
			return connection
		}
		lastErr = err
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("dial %s: %v", address, lastErr)
	return nil
}

type coordinatorTestHandler struct{}

func (*coordinatorTestHandler) ServeHTTP(http.ResponseWriter, *http.Request) {}

type coordinatorTestServer struct {
	calls          int
	ctx            context.Context
	handler        http.Handler
	called         chan struct{}
	cancelObserved chan struct{}
	release        <-chan struct{}
	err            error
}

func newCoordinatorTestServer() *coordinatorTestServer {
	return &coordinatorTestServer{called: make(chan struct{})}
}

func (s *coordinatorTestServer) Start(ctx context.Context, handler http.Handler) error {
	s.calls++
	s.ctx = ctx
	s.handler = handler
	close(s.called)
	if s.err != nil {
		return s.err
	}
	<-ctx.Done()
	if s.cancelObserved != nil {
		close(s.cancelObserved)
	}
	if s.release != nil {
		<-s.release
	}
	return nil
}

func waitForCoordinatorCall(t *testing.T, server *coordinatorTestServer) {
	t.Helper()
	select {
	case <-server.called:
	case <-time.After(time.Second):
		t.Fatal("coordinator did not call transport Start")
	}
}

func readBody(t *testing.T, response *http.Response) string {
	t.Helper()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	return strings.TrimSpace(string(body))
}
