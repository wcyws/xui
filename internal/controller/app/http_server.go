package app

import (
	"context"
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

	server := &http.Server{Handler: handler}
	serveErr := make(chan error, 1)
	serveReady := make(chan struct{}, 1)
	go func() {
		serveErr <- server.Serve(netHTTPReadyListener{Listener: listener, ready: serveReady})
	}()

	select {
	case <-serveReady:
	case err := <-serveErr:
		return netHTTPServeError(err)
	}

	select {
	case err := <-serveErr:
		return netHTTPServeError(err)
	case <-ctx.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), netHTTPServerShutdownTimeout)
		shutdownErr := server.Shutdown(shutdownContext)
		cancel()
		if shutdownErr != nil {
			_ = server.Close()
		}

		serveErr := <-serveErr
		if shutdownErr != nil {
			return shutdownErr
		}
		return netHTTPServeError(serveErr)
	}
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
