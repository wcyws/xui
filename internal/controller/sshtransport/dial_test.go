package sshtransport

import (
	"context"
	"crypto/ed25519"
	"encoding/pem"
	stderrors "errors"
	"net"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	domainerrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/credentials"
	"golang.org/x/crypto/ssh"
)

func TestDialInputAndDependencyFailuresDoNotCallNetwork(t *testing.T) {
	endpoint := Endpoint{Host: "example.test", Port: 22, ConnectTimeout: time.Second}
	validAuth := credentials.AuthMaterial{Username: "fixture-user", Password: []byte("fixture-password")}
	privateKey := fixturePrivateKey(0x61)
	encryptedBlock, err := ssh.MarshalPrivateKeyWithPassphrase(privateKey, "fixture", []byte("fixture-passphrase"))
	if err != nil {
		t.Fatalf("MarshalPrivateKeyWithPassphrase() error = %v", err)
	}
	cases := []struct {
		name       string
		ctx        context.Context
		endpoint   Endpoint
		auth       credentials.AuthMaterial
		verifier   HostKeyVerifier
		wantCode   domainerrors.Code
		wantPhase  string
		wantSecret []string
	}{
		{
			name:      "empty host",
			ctx:       context.Background(),
			endpoint:  Endpoint{Port: 22, ConnectTimeout: time.Second},
			auth:      validAuth,
			verifier:  acceptHostKey,
			wantCode:  domainerrors.CodeInvalid,
			wantPhase: phaseInput,
		},
		{
			name:      "leading host whitespace",
			ctx:       context.Background(),
			endpoint:  Endpoint{Host: " example.test", Port: 22, ConnectTimeout: time.Second},
			auth:      validAuth,
			verifier:  acceptHostKey,
			wantCode:  domainerrors.CodeInvalid,
			wantPhase: phaseInput,
		},
		{
			name:      "invalid port",
			ctx:       context.Background(),
			endpoint:  Endpoint{Host: "example.test", Port: 0, ConnectTimeout: time.Second},
			auth:      validAuth,
			verifier:  acceptHostKey,
			wantCode:  domainerrors.CodeInvalid,
			wantPhase: phaseInput,
		},
		{
			name:      "invalid connect timeout",
			ctx:       context.Background(),
			endpoint:  Endpoint{Host: "example.test", Port: 22},
			auth:      validAuth,
			verifier:  acceptHostKey,
			wantCode:  domainerrors.CodeInvalid,
			wantPhase: phaseInput,
		},
		{
			name:      "empty username",
			ctx:       context.Background(),
			endpoint:  endpoint,
			auth:      credentials.AuthMaterial{Password: validAuth.Password},
			verifier:  acceptHostKey,
			wantCode:  domainerrors.CodeInvalid,
			wantPhase: phaseInput,
		},
		{
			name:      "both auth materials",
			ctx:       context.Background(),
			endpoint:  endpoint,
			auth:      credentials.AuthMaterial{Username: validAuth.Username, Password: []byte("fixture-password"), PrivateKey: []byte("fixture-private-key")},
			verifier:  acceptHostKey,
			wantCode:  domainerrors.CodeInvalid,
			wantPhase: phaseInput,
			wantSecret: []string{
				"fixture-user",
				"fixture-password",
				"fixture-private-key",
			},
		},
		{
			name:      "no auth material",
			ctx:       context.Background(),
			endpoint:  endpoint,
			auth:      credentials.AuthMaterial{Username: validAuth.Username},
			verifier:  acceptHostKey,
			wantCode:  domainerrors.CodeInvalid,
			wantPhase: phaseInput,
		},
		{
			name:      "nil verifier",
			ctx:       context.Background(),
			endpoint:  endpoint,
			auth:      validAuth,
			wantCode:  domainerrors.CodeUnavailable,
			wantPhase: phaseDependencies,
		},
		{
			name:       "malformed private key",
			ctx:        context.Background(),
			endpoint:   endpoint,
			auth:       credentials.AuthMaterial{Username: validAuth.Username, PrivateKey: []byte("not-a-private-key")},
			verifier:   acceptHostKey,
			wantCode:   CodeSSHAuth,
			wantPhase:  string(CodeSSHAuth),
			wantSecret: []string{"not-a-private-key"},
		},
		{
			name:       "encrypted private key",
			ctx:        context.Background(),
			endpoint:   endpoint,
			auth:       credentials.AuthMaterial{Username: validAuth.Username, PrivateKey: pem.EncodeToMemory(encryptedBlock)},
			verifier:   acceptHostKey,
			wantCode:   CodeSSHAuth,
			wantPhase:  string(CodeSSHAuth),
			wantSecret: []string{"fixture-passphrase"},
		},
		{
			name:      "nil context",
			ctx:       nil,
			endpoint:  endpoint,
			auth:      validAuth,
			verifier:  acceptHostKey,
			wantCode:  domainerrors.CodeInvalid,
			wantPhase: phaseInput,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var calls atomic.Int32
			dialer := NewDialer(testCase.verifier)
			dialer.dialContext = func(context.Context, string, string) (net.Conn, error) {
				calls.Add(1)
				return nil, stderrors.New("network should not be called")
			}

			_, err := dialer.Dial(testCase.ctx, testCase.endpoint, testCase.auth)
			assertDialError(t, err, testCase.wantCode, testCase.wantPhase, testCase.endpoint, nil)
			if got := calls.Load(); got != 0 {
				t.Fatalf("network calls = %d, want 0", got)
			}
			for _, secret := range testCase.wantSecret {
				if strings.Contains(err.Error(), secret) {
					t.Fatalf("diagnostic contains sensitive fixture %q: %v", secret, err)
				}
			}
		})
	}
}

func TestDialClassifiesInjectedDNSAndConnectFailures(t *testing.T) {
	endpoint := Endpoint{Host: "example.test", Port: 22, ConnectTimeout: time.Second}
	auth := credentials.AuthMaterial{Username: "fixture-user", Password: []byte("fixture-password")}

	dnsErr := &net.DNSError{Err: "fixture lookup failed", Name: endpoint.Host, IsNotFound: true}
	dnsDialer := NewDialer(acceptHostKey)
	dnsDialer.dialContext = func(context.Context, string, string) (net.Conn, error) {
		return nil, dnsErr
	}
	_, err := dnsDialer.Dial(context.Background(), endpoint, auth)
	assertDialError(t, err, CodeSSHDNS, string(CodeSSHDNS), endpoint, dnsErr)

	connectErr := stderrors.New("fixture connect failed")
	connectDialer := NewDialer(acceptHostKey)
	connectDialer.dialContext = func(context.Context, string, string) (net.Conn, error) {
		return nil, connectErr
	}
	_, err = connectDialer.Dial(context.Background(), endpoint, auth)
	assertDialError(t, err, CodeSSHConnect, string(CodeSSHConnect), endpoint, connectErr)
}

func TestDialClassifiesInjectedConnectionRefusedAndTimeout(t *testing.T) {
	endpoint := Endpoint{Host: "example.test", Port: 22, ConnectTimeout: time.Second}
	auth := credentials.AuthMaterial{Username: "fixture-user", Password: []byte("fixture-password")}

	refusedErr := &net.OpError{
		Op:   "dial",
		Net:  "tcp",
		Addr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: endpoint.Port},
		Err:  syscall.ECONNREFUSED,
	}
	refusedDialer := NewDialer(acceptHostKey)
	refusedDialer.dialContext = func(context.Context, string, string) (net.Conn, error) {
		return nil, refusedErr
	}
	_, err := refusedDialer.Dial(context.Background(), endpoint, auth)
	assertDialError(t, err, CodeSSHConnect, string(CodeSSHConnect), endpoint, refusedErr)
	if !stderrors.Is(err, syscall.ECONNREFUSED) {
		t.Fatalf("connection-refused cause was not preserved: %v", err)
	}

	timeoutCause := fixtureTimeoutError{}
	timeoutErr := &net.OpError{Op: "dial", Net: "tcp", Addr: refusedErr.Addr, Err: timeoutCause}
	timeoutDialer := NewDialer(acceptHostKey)
	timeoutDialer.dialContext = func(context.Context, string, string) (net.Conn, error) {
		return nil, timeoutErr
	}
	_, err = timeoutDialer.Dial(context.Background(), endpoint, auth)
	assertDialError(t, err, CodeSSHConnect, string(CodeSSHConnect), endpoint, timeoutErr)
	var networkErr net.Error
	if !stderrors.As(err, &networkErr) || !networkErr.Timeout() {
		t.Fatalf("timeout-like cause was not preserved as a timeout net.Error: %v", err)
	}
}

func TestDialHandshakeCancellationClosesRawConnection(t *testing.T) {
	clientSide, serverSide := net.Pipe()
	defer serverSide.Close()
	var closeCalls atomic.Int32
	raw := &countingConn{Conn: clientSide, closeCalls: &closeCalls}
	dialer := NewDialer(acceptHostKey)
	dialer.dialContext = func(context.Context, string, string) (net.Conn, error) {
		return raw, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()

	_, err := dialer.Dial(ctx, Endpoint{Host: "example.test", Port: 22, ConnectTimeout: time.Second}, credentials.AuthMaterial{
		Username: "fixture-user",
		Password: []byte("fixture-password"),
	})
	assertDialError(t, err, CodeSSHAuth, string(CodeSSHAuth), Endpoint{Host: "example.test", Port: 22, ConnectTimeout: time.Second}, context.DeadlineExceeded)
	if got := closeCalls.Load(); got == 0 {
		t.Fatal("raw connection was not closed after handshake cancellation")
	}
}

func TestDialHandshakeCanceledContextClosesRawConnection(t *testing.T) {
	clientSide, serverSide := net.Pipe()
	defer serverSide.Close()
	var closeCalls atomic.Int32
	writeStarted := make(chan struct{})
	raw := &countingConn{Conn: clientSide, closeCalls: &closeCalls, writeStarted: writeStarted}
	dialer := NewDialer(acceptHostKey)
	dialer.dialContext = func(context.Context, string, string) (net.Conn, error) {
		return raw, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := dialer.Dial(ctx, Endpoint{Host: "example.test", Port: 22, ConnectTimeout: time.Second}, credentials.AuthMaterial{
			Username: "fixture-user",
			Password: []byte("fixture-password"),
		})
		result <- err
	}()

	select {
	case <-writeStarted:
		cancel()
	case err := <-result:
		t.Fatalf("Dial() returned before handshake cancellation: %v", err)
	case <-time.After(time.Second):
		t.Fatal("stalled handshake did not start")
	}
	err := <-result
	assertDialError(t, err, CodeSSHAuth, string(CodeSSHAuth), Endpoint{Host: "example.test", Port: 22, ConnectTimeout: time.Second}, context.Canceled)
	if got := closeCalls.Load(); got == 0 {
		t.Fatal("raw connection was not closed after canceled handshake")
	}
}

func TestSSHConnectionCloseIsConcurrentIdempotent(t *testing.T) {
	closeErr := stderrors.New("fixture close failure")
	var closeCalls atomic.Int32
	fakeConn := &fakeSSHConn{
		close: func() error {
			closeCalls.Add(1)
			return closeErr
		},
	}
	connection := &SSHConnection{client: &ssh.Client{Conn: fakeConn}}

	const callers = 64
	results := make(chan error, callers)
	var group sync.WaitGroup
	group.Add(callers)
	for range callers {
		go func() {
			defer group.Done()
			results <- connection.Close()
		}()
	}
	group.Wait()
	close(results)

	if got := closeCalls.Load(); got != 1 {
		t.Fatalf("underlying close calls = %d, want 1", got)
	}
	for err := range results {
		if !stderrors.Is(err, closeErr) {
			t.Fatalf("Close() error = %v, want %v", err, closeErr)
		}
	}
	if err := connection.Close(); !stderrors.Is(err, closeErr) {
		t.Fatalf("repeated Close() error = %v, want %v", err, closeErr)
	}
}

func assertDialError(t *testing.T, err error, wantCode domainerrors.Code, wantPhase string, endpoint Endpoint, wantCause error) *domainerrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want %s", wantCode)
	}
	var domainErr *domainerrors.DomainError
	if !stderrors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain error code = %s, want %s", domainErr.Code, wantCode)
	}
	if domainErr.Op != operation {
		t.Fatalf("domain error operation = %q, want %q", domainErr.Op, operation)
	}
	wantContext := []domainerrors.KeyValue{
		{Key: "event", Value: "SSH_DIAL"},
		{Key: "phase", Value: wantPhase},
		{Key: "host", Value: endpoint.Host},
		{Key: "port", Value: strconv.Itoa(endpoint.Port)},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain error context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if wantCause != nil && !stderrors.Is(err, wantCause) {
		t.Fatalf("errors.Is(error, cause) = false: %v", err)
	}
	return domainErr
}

func acceptHostKey(string, net.Addr, string, []byte) error {
	return nil
}

type countingConn struct {
	net.Conn
	closeCalls   *atomic.Int32
	writeStarted chan struct{}
	writeOnce    sync.Once
}

func (c *countingConn) Close() error {
	c.closeCalls.Add(1)
	return c.Conn.Close()
}

func (c *countingConn) Write(payload []byte) (int, error) {
	if c.writeStarted != nil {
		c.writeOnce.Do(func() { close(c.writeStarted) })
	}
	return c.Conn.Write(payload)
}

type fakeSSHConn struct {
	close func() error
}

func (c *fakeSSHConn) User() string          { return "" }
func (c *fakeSSHConn) SessionID() []byte     { return nil }
func (c *fakeSSHConn) ClientVersion() []byte { return nil }
func (c *fakeSSHConn) ServerVersion() []byte { return nil }
func (c *fakeSSHConn) RemoteAddr() net.Addr  { return nil }
func (c *fakeSSHConn) LocalAddr() net.Addr   { return nil }
func (c *fakeSSHConn) SendRequest(string, bool, []byte) (bool, []byte, error) {
	return false, nil, nil
}
func (c *fakeSSHConn) OpenChannel(string, []byte) (ssh.Channel, <-chan *ssh.Request, error) {
	return nil, nil, nil
}
func (c *fakeSSHConn) Close() error { return c.close() }
func (c *fakeSSHConn) Wait() error  { return nil }

type fixtureTimeoutError struct{}

func (fixtureTimeoutError) Error() string   { return "fixture connect timeout" }
func (fixtureTimeoutError) Timeout() bool   { return true }
func (fixtureTimeoutError) Temporary() bool { return true }

func fixturePrivateKey(seed byte) ed25519.PrivateKey {
	seedBytes := make([]byte, ed25519.SeedSize)
	for index := range seedBytes {
		seedBytes[index] = seed + byte(index)
	}
	return ed25519.NewKeyFromSeed(seedBytes)
}
