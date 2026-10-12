package app

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"time"
)

const netHTTPServerShutdownTimeout = 5 * time.Second

// NetHTTPServer owns one concrete net/http listener lifecycle.
type NetHTTPServer struct {
	address string
}

var _ HTTPServer = (*NetHTTPServer)(nil)

// NewNetHTTPServer creates a server that will listen on the exact
// caller-provided address when Start is called.
func NewNetHTTPServer(address string) *NetHTTPServer {
	return &NetHTTPServer{address: address}
}

// Start listens, serves the supplied handler, and owns shutdown after ctx is
// canceled. It preserves listener and shutdown causes and treats normal Serve
// closure as nil.
func (s *NetHTTPServer) Start(ctx context.Context, handler http.Handler) error {
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return err
	}
	return serveNetHTTP(ctx, handler, listener)
}

// NetHTTPSServer owns one concrete TLS net/http listener lifecycle.
type NetHTTPSServer struct {
	address     string
	certificate tls.Certificate
}

var _ HTTPServer = (*NetHTTPSServer)(nil)

// NewNetHTTPSServer creates a TLS server that uses the already-loaded
// certificate and listens on the exact caller-provided address when Start is
// called.
func NewNetHTTPSServer(address string, certificate tls.Certificate) *NetHTTPSServer {
	return &NetHTTPSServer{address: address, certificate: certificate}
}

// Start listens, serves the supplied handler over TLS, and uses the same
// bounded shutdown lifecycle as NetHTTPServer.
func (s *NetHTTPSServer) Start(ctx context.Context, handler http.Handler) error {
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return err
	}
	return serveNetHTTP(
		ctx,
		handler,
		tls.NewListener(listener, &tls.Config{Certificates: []tls.Certificate{s.certificate}}),
	)
}

// HTTPServerCoordinator owns the fixed HTTP/HTTPS transport composition. Each
// configured transport is started once with the same child context and
// handler.
type HTTPServerCoordinator struct {
	httpServer  HTTPServer
	httpsServer HTTPServer
}

var _ HTTPServer = (*HTTPServerCoordinator)(nil)

// NewHTTPServerCoordinator creates a coordinator with one or both optional
// transports. At least one transport must be configured.
func NewHTTPServerCoordinator(httpServer, httpsServer HTTPServer) (*HTTPServerCoordinator, error) {
	if isNilLike(httpServer) && isNilLike(httpsServer) {
		return nil, errors.New("HTTP server coordinator requires at least one transport")
	}
	return &HTTPServerCoordinator{httpServer: httpServer, httpsServer: httpsServer}, nil
}

func (c *HTTPServerCoordinator) Start(ctx context.Context, handler http.Handler) error {
	transportCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan serverStartResult, 2)
	enabled := 0
	if !isNilLike(c.httpServer) {
		enabled++
		go startHTTPServerTransport(transportCtx, handler, "http", c.httpServer, results)
	}
	if !isNilLike(c.httpsServer) {
		enabled++
		go startHTTPServerTransport(transportCtx, handler, "https", c.httpsServer, results)
	}

	var firstErr error
	for completed := 0; completed < enabled; completed++ {
		result := <-results
		if result.err != nil && firstErr == nil {
			firstErr = &serverComponentError{component: result.component, cause: result.err}
			cancel()
		}
	}
	return firstErr
}

type serverStartResult struct {
	component string
	err       error
}

func startHTTPServerTransport(
	ctx context.Context,
	handler http.Handler,
	component string,
	server HTTPServer,
	results chan<- serverStartResult,
) {
	results <- serverStartResult{
		component: component,
		err:       server.Start(ctx, handler),
	}
}

type serverComponentError struct {
	component string
	cause     error
}

func (err *serverComponentError) Error() string {
	return err.component + " server: " + err.cause.Error()
}

func (err *serverComponentError) Unwrap() error {
	return err.cause
}

func serveNetHTTP(ctx context.Context, handler http.Handler, listener net.Listener) error {

	// Request-scoped streams must stop with the process before Shutdown waits
	// for them. Producer collection and SSH/DB ownership remain in the caller.
	server := &http.Server{Handler: handler, BaseContext: func(net.Listener) context.Context { return ctx }}
	serveErr := make(chan error, 1)
	serveReady := make(chan struct{}, 1)
	go func() {
		serveErr <- server.Serve(netHTTPReadyListener{Listener: listener, ready: serveReady})
	}()

	select {
	case <-serveReady:
	case err := <-serveErr:
		return netHTTPServeError(err)
	case <-ctx.Done():
		return shutdownNetHTTPServer(server, serveErr)
	}

	select {
	case err := <-serveErr:
		return netHTTPServeError(err)
	case <-ctx.Done():
		return shutdownNetHTTPServer(server, serveErr)
	}
}

func shutdownNetHTTPServer(server *http.Server, serveErr <-chan error) error {
	shutdownContext, cancel := context.WithTimeout(context.Background(), netHTTPServerShutdownTimeout)
	shutdownErr := server.Shutdown(shutdownContext)
	cancel()
	if shutdownErr != nil {
		_ = server.Close()
	}

	serveCause := <-serveErr
	if shutdownErr != nil {
		return shutdownErr
	}
	return netHTTPServeError(serveCause)
}

type netHTTPReadyListener struct {
	net.Listener
	ready chan<- struct{}
}

func (listener netHTTPReadyListener) Accept() (net.Conn, error) {
	select {
	case listener.ready <- struct{}{}:
	default:
	}
	return listener.Listener.Accept()
}

func netHTTPServeError(err error) error {
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
