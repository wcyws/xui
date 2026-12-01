package accountingrelay_test

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/singbox/accountingrelay"
)

func TestNativeSingBoxOutbound(t *testing.T) {
	binary := os.Getenv("XUI_ACCOUNTINGRELAY_SING_BOX")
	if binary == "" {
		t.Skip("set XUI_ACCOUNTINGRELAY_SING_BOX to the official sing-box 1.14.6 binary")
	}
	version, err := exec.Command(binary, "version").CombinedOutput()
	if err != nil || !bytes.HasPrefix(version, []byte("sing-box version 1.14.6\n")) ||
		!bytes.Contains(version, []byte("Revision: a713aee3058f97f3facc98e85244a3e73c82dca1\n")) {
		t.Fatalf("unexpected official version: %s (%v)", version, err)
	}
	t.Logf("%s", version)

	tcpTarget, udpTarget := listenTCP(t), listenUDP(t)
	tcpAddress := tcpTarget.Addr().(*net.TCPAddr).AddrPort()
	udpAddress := udpTarget.LocalAddr().(*net.UDPAddr).AddrPort()
	targetReceived := tcpExchange(t, tcpTarget, "native tcp response")
	udpReservation, tcpReservation := listenUDP(t), listenTCP(t)
	udpClientAddress := udpReservation.LocalAddr().(*net.UDPAddr).AddrPort()
	tcpClientAddress := tcpReservation.Addr().(*net.TCPAddr).AddrPort()
	var events observations
	done := make(chan struct{}, 2)
	const udpDomain = "relay-test.invalid"
	flow := accountingrelay.Flow{
		Context: context.Background(), Record: events.record, Done: func() { done <- struct{}{} },
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			if network == "tcp" && address == tcpAddress.String() {
				return (&net.Dialer{}).DialContext(ctx, network, address)
			}
			if network == "udp" && address == net.JoinHostPort(udpDomain, fmt.Sprint(udpAddress.Port())) {
				return (&net.Dialer{}).DialContext(ctx, network, udpAddress.String())
			}
			return nil, fmt.Errorf("unexpected native destination %s %s", network, address)
		},
	}
	relay := serveRelay(t, flow, nil)
	_, relayPort, err := net.SplitHostPort(relay)
	if err != nil {
		t.Fatal(err)
	}
	config := fmt.Sprintf(`{
		"inbounds": [
			{"type":"direct","tag":"udp-test","listen":"127.0.0.1","listen_port":%d,"network":"udp","override_address":%q,"override_port":%d},
			{"type":"mixed","tag":"tcp-test","listen":"127.0.0.1","listen_port":%d}
		],
		"outbounds": [{"type":"socks","tag":"relay","server":"127.0.0.1","server_port":%s,"version":"5","username":"stable-user","password":"relay-test-password"}],
		"route": {"final":"relay"}
	}`, udpClientAddress.Port(), udpDomain, udpAddress.Port(), tcpClientAddress.Port(), relayPort)
	_ = udpReservation.Close()
	_ = tcpReservation.Close()
	stop := startNativeSingBox(t, binary, config, tcpClientAddress.String())

	// The mixed inbound supplies an independent client endpoint. Its real
	// outbound authenticates to the relay and sends CONNECT over TCP.
	client := dialTCP(t, tcpClientAddress.String())
	write(t, client, []byte{5, 1, 0})
	read(t, client, []byte{5, 0})
	request(t, client, 1, 0, socketBytes(tcpAddress))
	write(t, client, []byte("native tcp upload"))
	if err := client.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	read(t, client, []byte("native tcp response"))
	if got := await(t, targetReceived); got != "native tcp upload" {
		t.Fatalf("TCP target got %q", got)
	}

	// The direct inbound is a normal UDP tunnel. The same native SOCKS
	// outbound uses UDP ASSOCIATE and an independent client UDP socket.
	udpClient := listenUDP(t)
	sendUDP(t, udpClient, udpClientAddress, []byte("native datagram"))
	from := recvUDP(t, udpTarget, []byte("native datagram"))
	sendUDP(t, udpTarget, from, []byte("native udp reply"))
	recvUDP(t, udpClient, []byte("native udp reply"))
	stop()
	await(t, done)
	await(t, done)
	events.check(t, accountingrelay.Observation{IngressUp: 32, IngressDown: 35, EgressUp: 32, EgressDown: 35}, true)
}

func startNativeSingBox(t *testing.T, binary, config, address string) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, binary, "run", "--disable-color", "-c", "stdin")
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(config)
	var logs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &logs, &logs
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	finished := make(chan struct{})
	var runErr error
	go func() {
		runErr = cmd.Wait()
		close(finished)
	}()
	var once sync.Once
	stop := func() {
		once.Do(func() {
			cancel()
			await(t, finished)
			t.Logf("native sing-box output:\n%s", &logs)
			if cmd.ProcessState.ExitCode() != 0 {
				t.Errorf("native sing-box exited: %v", runErr)
			}
		})
	}
	t.Cleanup(stop)
	deadline := time.NewTimer(testTimeout)
	defer deadline.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-finished:
			t.Fatalf("native sing-box exited before listening: %v\n%s", runErr, &logs)
		case <-deadline.C:
			t.Fatal("native sing-box did not start listening")
		case <-ticker.C:
			if conn, err := net.DialTimeout("tcp4", address, 50*time.Millisecond); err == nil {
				_ = conn.Close()
				return stop
			}
		}
	}
}
