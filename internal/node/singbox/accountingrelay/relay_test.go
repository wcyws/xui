package accountingrelay_test

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/singbox/accountingrelay"
)

const testTimeout = 5 * time.Second

type observations struct {
	mu     sync.Mutex
	events []accountingrelay.Observation
}

func (o *observations) record(event accountingrelay.Observation) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.events = append(o.events, event)
	return nil
}

func (o *observations) check(t *testing.T, want accountingrelay.Observation, balanced bool) {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	var total accountingrelay.Observation
	for _, event := range o.events {
		up := event.IngressUp > 0 && event.EgressDown == 0 && event.IngressDown == 0
		down := event.EgressDown > 0 && event.IngressUp == 0 && event.EgressUp == 0
		if !up && !down {
			t.Fatalf("expected one direction's pair, got %+v", event)
		}
		if balanced && (event.IngressUp != event.EgressUp || event.EgressDown != event.IngressDown) {
			t.Fatalf("expected both sides of the transfer in one event, got %+v", event)
		}
		total.IngressUp += event.IngressUp
		total.IngressDown += event.IngressDown
		total.EgressUp += event.EgressUp
		total.EgressDown += event.EgressDown
	}
	t.Logf("observations %+v, total %+v", o.events, total)
	if total != want {
		t.Fatalf("totals %+v, want %+v", total, want)
	}
}

func serveRelay(t *testing.T, flow accountingrelay.Flow, wrap func(net.Listener) net.Listener) string {
	t.Helper()
	listener := listenTCP(t)
	var source net.Listener = listener
	if wrap != nil {
		source = wrap(listener)
	}
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	go func() {
		finished <- accountingrelay.Serve(ctx, source, func(_ context.Context, username, password string) (accountingrelay.Flow, error) {
			if username != "stable-user" || password != "relay-test-password" {
				return accountingrelay.Flow{}, errors.New("invalid relay test credentials")
			}
			return flow, nil
		})
	}()
	t.Cleanup(func() {
		cancel()
		if err := await(t, finished); !errors.Is(err, context.Canceled) {
			t.Errorf("Serve returned %v", err)
		}
	})
	return listener.Addr().String()
}

func listenTCP(t *testing.T) *net.TCPListener {
	t.Helper()
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener
}

func dialTCP(t *testing.T, address string) *net.TCPConn {
	t.Helper()
	conn, err := net.DialTimeout("tcp4", address, testTimeout)
	if err != nil {
		t.Fatal(err)
	}
	tcp := conn.(*net.TCPConn)
	_ = tcp.SetDeadline(time.Now().Add(testTimeout))
	t.Cleanup(func() { _ = tcp.Close() })
	return tcp
}

func listenUDP(t *testing.T) *net.UDPConn {
	t.Helper()
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetDeadline(time.Now().Add(testTimeout))
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func await[T any](t *testing.T, events <-chan T) T {
	t.Helper()
	select {
	case value := <-events:
		return value
	case <-time.After(testTimeout):
		t.Fatal("timed out waiting for test result")
		var zero T
		return zero
	}
}

func write(t *testing.T, w io.Writer, payload []byte) {
	t.Helper()
	if n, err := w.Write(payload); err != nil || n != len(payload) {
		t.Fatalf("write %d/%d, %v", n, len(payload), err)
	}
}

func read(t *testing.T, r io.Reader, want []byte) {
	t.Helper()
	actual := make([]byte, len(want))
	if _, err := io.ReadFull(r, actual); err != nil || !slices.Equal(actual, want) {
		t.Fatalf("read %x, want %x (%v)", actual, want, err)
	}
}

func authenticate(t *testing.T, client net.Conn, password string, status byte) {
	t.Helper()
	write(t, client, []byte{5, 2, 0, 2})
	read(t, client, []byte{5, 2})
	user := "stable-user"
	request := append([]byte{1, byte(len(user))}, user...)
	request = append(request, byte(len(password)))
	write(t, client, append(request, password...))
	read(t, client, []byte{1, status})
}

func request(t *testing.T, client net.Conn, command, status byte, address []byte) netip.AddrPort {
	t.Helper()
	write(t, client, append([]byte{5, command, 0}, address...))
	read(t, client, []byte{5, status, 0, 1})
	var reply [6]byte
	if _, err := io.ReadFull(client, reply[:]); err != nil {
		t.Fatal(err)
	}
	return netip.AddrPortFrom(netip.AddrFrom4([4]byte(reply[:4])), binary.BigEndian.Uint16(reply[4:]))
}

func socketBytes(socket netip.AddrPort) []byte {
	ip := socket.Addr().As4()
	return binary.BigEndian.AppendUint16(append([]byte{1}, ip[:]...), socket.Port())
}

func domainBytes(domain string, port uint16) []byte {
	return binary.BigEndian.AppendUint16(append([]byte{3, byte(len(domain))}, domain...), port)
}

func tcpExchange(t *testing.T, target *net.TCPListener, response string) <-chan string {
	t.Helper()
	result := make(chan string, 1)
	_ = target.SetDeadline(time.Now().Add(testTimeout))
	go func() {
		conn, err := target.AcceptTCP()
		if err != nil {
			result <- err.Error()
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(testTimeout))
		received, err := io.ReadAll(conn)
		if err == nil && response != "" {
			_, err = io.WriteString(conn, response)
		}
		if err != nil {
			result <- err.Error()
			return
		}
		result <- string(received)
	}()
	return result
}

func TestTCPForwarding(t *testing.T) {
	const upload, download = "upload through TCP", "reply after FIN"
	target := listenTCP(t)
	received := tcpExchange(t, target, download)
	destination := "Relay.Example.:1234"
	var events observations
	done := make(chan struct{})
	flow := accountingrelay.Flow{
		Context: context.Background(), Record: events.record, Done: func() { close(done) },
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			if network != "tcp" || address != destination {
				return nil, fmt.Errorf("unexpected destination %s %s", network, address)
			}
			return (&net.Dialer{}).DialContext(ctx, network, target.Addr().String())
		},
	}
	client := dialTCP(t, serveRelay(t, flow, nil))
	authenticate(t, client, "relay-test-password", 0)
	request(t, client, 1, 0, domainBytes("Relay.Example.", 1234))
	write(t, client, []byte(upload))
	if err := client.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	read(t, client, []byte(download))
	await(t, done)
	if got := await(t, received); got != upload {
		t.Fatalf("target received %q, want %q", got, upload)
	}
	events.check(t, accountingrelay.Observation{IngressUp: 18, EgressUp: 18, IngressDown: 15, EgressDown: 15}, true)
}

func TestAuthenticationRejectsInvalidClients(t *testing.T) {
	var events observations
	flow := accountingrelay.Flow{Context: context.Background(), Dial: (&net.Dialer{}).DialContext, Record: events.record,
		Done: func() { t.Error("rejected client was admitted") }}
	address := serveRelay(t, flow, nil)
	unsupported := dialTCP(t, address)
	write(t, unsupported, []byte{5, 1, 0})
	read(t, unsupported, []byte{5, 255})
	wrongPassword := dialTCP(t, address)
	authenticate(t, wrongPassword, "wrong-password", 1)
	for _, client := range []*net.TCPConn{unsupported, wrongPassword} {
		if n, err := client.Read(make([]byte, 1)); n != 0 || !errors.Is(err, io.EOF) {
			t.Fatalf("authentication failure still connected: %d, %v", n, err)
		}
	}
	events.check(t, accountingrelay.Observation{}, true)
}

func udpDatagram(address, payload []byte) []byte {
	packet := append([]byte{0, 0, 0}, address...)
	return append(packet, payload...)
}

func sendUDP(t *testing.T, socket *net.UDPConn, peer netip.AddrPort, payload []byte) {
	t.Helper()
	if n, err := socket.WriteToUDPAddrPort(payload, peer); n != len(payload) || err != nil {
		t.Fatalf("UDP write %d/%d: %v", n, len(payload), err)
	}
}

func recvUDP(t *testing.T, socket *net.UDPConn, want []byte) netip.AddrPort {
	t.Helper()
	buffer := make([]byte, 65535)
	n, from, err := socket.ReadFromUDPAddrPort(buffer)
	if err != nil || !slices.Equal(buffer[:n], want) {
		t.Fatalf("UDP read %x, want %x (%v)", buffer[:n], want, err)
	}
	return from
}

func TestUDPDestinationsAndIsolation(t *testing.T) {
	first, second := listenUDP(t), listenUDP(t)
	firstAddr := first.LocalAddr().(*net.UDPAddr).AddrPort()
	secondAddr := second.LocalAddr().(*net.UDPAddr).AddrPort()
	var events observations
	done := make(chan struct{})
	flow := accountingrelay.Flow{
		Context: context.Background(), Record: events.record, Done: func() { close(done) },
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			if network != "udp" {
				return nil, fmt.Errorf("unexpected network %s", network)
			}
			switch address {
			case "Relay.Example.:" + strconv.Itoa(int(secondAddr.Port())):
				address = secondAddr.String()
			case firstAddr.String():
			default:
				return nil, fmt.Errorf("unexpected destination %s", address)
			}
			return (&net.Dialer{}).DialContext(ctx, network, address)
		},
	}
	control := dialTCP(t, serveRelay(t, flow, nil))
	authenticate(t, control, "relay-test-password", 0)
	relay := request(t, control, 3, 0, socketBytes(firstAddr))
	client, otherSource := listenUDP(t), listenUDP(t)
	sendUDP(t, client, relay, udpDatagram(socketBytes(firstAddr), []byte("first")))
	fromFirst := recvUDP(t, first, []byte("first"))
	sendUDP(t, first, fromFirst, []byte("answer-1"))
	if from := recvUDP(t, client, udpDatagram(socketBytes(firstAddr), []byte("answer-1"))); from != relay {
		t.Fatalf("unexpected relay source %s", from)
	}

	secondDestination := domainBytes("Relay.Example.", secondAddr.Port())
	sendUDP(t, otherSource, relay, udpDatagram(secondDestination, []byte("foreign")))
	fragment := udpDatagram(secondDestination, []byte("fragment"))
	fragment[2] = 1
	sendUDP(t, client, relay, fragment)
	sendUDP(t, client, relay, udpDatagram(secondDestination, []byte("payload-2")))
	fromSecond := recvUDP(t, second, []byte("payload-2"))
	sendUDP(t, second, fromSecond, []byte("ok"))
	recvUDP(t, client, udpDatagram(socketBytes(secondAddr), []byte("ok")))
	if err := control.Close(); err != nil {
		t.Fatal(err)
	}
	await(t, done)
	events.check(t, accountingrelay.Observation{IngressUp: 14, EgressUp: 14, IngressDown: 10, EgressDown: 10}, true)
}

type failingWriter struct {
	*net.TCPConn
	match string
	limit int
}

func (c failingWriter) Write(payload []byte) (int, error) {
	if c.match != "" && string(payload) != c.match {
		return c.TCPConn.Write(payload)
	}
	if c.limit == 0 {
		return 0, io.ErrClosedPipe
	}
	n, _ := c.TCPConn.Write(payload[:min(len(payload), c.limit)])
	return n, io.ErrClosedPipe
}

type failingListener struct{ net.Listener }

func (l failingListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return failingWriter{TCPConn: conn.(*net.TCPConn), match: "reply-after-request"}, nil
}

func TestTCPIndependentWriteFailures(t *testing.T) {
	t.Run("partial egress write", func(t *testing.T) {
		target := listenTCP(t)
		received := tcpExchange(t, target, "")
		var events observations
		done := make(chan struct{})
		flow := accountingrelay.Flow{
			Context: context.Background(), Record: events.record, Done: func() { close(done) },
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				conn, err := (&net.Dialer{}).DialContext(ctx, network, address)
				if err != nil {
					return nil, err
				}
				return failingWriter{TCPConn: conn.(*net.TCPConn), limit: 2}, nil
			},
		}
		client := dialTCP(t, serveRelay(t, flow, nil))
		authenticate(t, client, "relay-test-password", 0)
		request(t, client, 1, 0, socketBytes(target.Addr().(*net.TCPAddr).AddrPort()))
		write(t, client, []byte("partial"))
		await(t, done)
		if got := await(t, received); got != "pa" {
			t.Fatalf("target received %q, want pa", got)
		}
		events.check(t, accountingrelay.Observation{IngressUp: 7, EgressUp: 2}, false)
	})

	t.Run("failed ingress write", func(t *testing.T) {
		target := listenTCP(t)
		received := tcpExchange(t, target, "reply-after-request")
		var events observations
		done := make(chan struct{})
		flow := accountingrelay.Flow{Context: context.Background(), Dial: (&net.Dialer{}).DialContext,
			Record: events.record, Done: func() { close(done) }}
		client := dialTCP(t, serveRelay(t, flow, func(l net.Listener) net.Listener { return failingListener{l} }))
		authenticate(t, client, "relay-test-password", 0)
		request(t, client, 1, 0, socketBytes(target.Addr().(*net.TCPAddr).AddrPort()))
		write(t, client, []byte("hello"))
		_ = client.CloseWrite()
		await(t, done)
		if got := await(t, received); got != "hello" {
			t.Fatalf("target received %q, want hello", got)
		}
		if n, err := client.Read(make([]byte, 1)); n != 0 || !errors.Is(err, io.EOF) {
			t.Fatalf("failed downlink still produced data: %d, %v", n, err)
		}
		events.check(t, accountingrelay.Observation{IngressUp: 5, EgressUp: 5, EgressDown: 19}, false)
	})
}

func TestUDPPolicyCancellationDrains(t *testing.T) {
	target := listenUDP(t)
	targetAddress := target.LocalAddr().(*net.UDPAddr).AddrPort()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var events observations
	recorded, done := make(chan struct{}), make(chan struct{})
	flow := accountingrelay.Flow{
		Context: ctx, Dial: (&net.Dialer{}).DialContext, Done: func() { close(done) },
		Record: func(event accountingrelay.Observation) error {
			_ = events.record(event)
			close(recorded)
			return nil
		},
	}
	control := dialTCP(t, serveRelay(t, flow, nil))
	authenticate(t, control, "relay-test-password", 0)
	relay := request(t, control, 3, 0, socketBytes(targetAddress))
	client := listenUDP(t)
	sendUDP(t, client, relay, udpDatagram(socketBytes(targetAddress), []byte("active")))
	recvUDP(t, target, []byte("active"))
	await(t, recorded)
	cancel()
	if n, err := control.Read(make([]byte, 1)); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("UDP association control was not closed: %d, %v", n, err)
	}
	await(t, done)
	events.check(t, accountingrelay.Observation{IngressUp: 6, EgressUp: 6}, true)
}

func TestFailedDestinationDialDrains(t *testing.T) {
	for _, network := range []string{"tcp", "udp"} {
		t.Run(network, func(t *testing.T) {
			var events observations
			done := make(chan struct{})
			flow := accountingrelay.Flow{
				Context: context.Background(), Record: events.record, Done: func() { close(done) },
				Dial: func(_ context.Context, actual, address string) (net.Conn, error) {
					if actual != network || address != "192.0.2.10:53" {
						t.Errorf("unexpected trace %s %s", actual, address)
					}
					return nil, errors.New("test destination unavailable")
				},
			}
			client := dialTCP(t, serveRelay(t, flow, nil))
			authenticate(t, client, "relay-test-password", 0)
			destination := socketBytes(netip.MustParseAddrPort("192.0.2.10:53"))
			var want accountingrelay.Observation
			if network == "udp" {
				relay := request(t, client, 3, 0, destination)
				sendUDP(t, listenUDP(t), relay, udpDatagram(destination, []byte("ninebytes")))
				want.IngressUp = 9
			} else {
				request(t, client, 1, 1, destination)
			}
			await(t, done)
			if n, err := client.Read(make([]byte, 1)); n != 0 || !errors.Is(err, io.EOF) {
				t.Fatalf("dial failure still connected: %d, %v", n, err)
			}
			events.check(t, want, false)
		})
	}
}

func TestCancellationAndRecordFailureDrain(t *testing.T) {
	for _, reason := range []string{"policy cancellation", "record failure"} {
		t.Run(reason, func(t *testing.T) {
			target := listenTCP(t)
			received := tcpExchange(t, target, "")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			recording := make(chan accountingrelay.Observation, 1)
			release := make(chan struct{})
			var unblock sync.Once
			allowReturn := func() { unblock.Do(func() { close(release) }) }
			done := make(chan struct{})
			flow := accountingrelay.Flow{
				Context: ctx, Dial: (&net.Dialer{}).DialContext, Done: func() { close(done) },
				Record: func(event accountingrelay.Observation) error {
					recording <- event
					<-release
					if reason == "record failure" {
						return errors.New("test record failed")
					}
					return nil
				},
			}
			client := dialTCP(t, serveRelay(t, flow, nil))
			defer allowReturn()
			authenticate(t, client, "relay-test-password", 0)
			request(t, client, 1, 0, socketBytes(target.Addr().(*net.TCPAddr).AddrPort()))
			write(t, client, []byte("started"))
			if event := await(t, recording); event != (accountingrelay.Observation{IngressUp: 7, EgressUp: 7}) {
				t.Fatalf("unexpected pending event %+v", event)
			}
			if reason == "policy cancellation" {
				cancel()
			} else {
				allowReturn()
			}
			if n, err := client.Read(make([]byte, 1)); n != 0 || !errors.Is(err, io.EOF) {
				t.Fatalf("session was not closed: %d, %v", n, err)
			}
			if reason == "policy cancellation" {
				select {
				case <-done:
					t.Fatal("Done ran while Record was blocked")
				default:
				}
				allowReturn()
			}
			await(t, done)
			if got := await(t, received); got != "started" {
				t.Fatalf("target received %q, want started", got)
			}
			select {
			case extra := <-recording:
				t.Fatalf("unexpected extra event %+v", extra)
			default:
			}
		})
	}
}
