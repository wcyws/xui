package sshtransport

import (
	"bytes"
	"context"
	stderrors "errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

type runStreamTestEvent struct {
	stream Stream
	data   []byte
}

func TestConnectionManagerRunStreamUsesPersistedPoolAndSeparatesOutput(t *testing.T) {
	server := startRunSSHServer(t)
	_, node, manager := newRunManager(t, server, "node-run-stream-real")

	var eventsMu sync.Mutex
	var events []runStreamTestEvent
	result, err := manager.RunStream(context.Background(), node.ID, runSuccessCommand, func(stream Stream, data []byte) error {
		eventsMu.Lock()
		events = append(events, runStreamTestEvent{stream: stream, data: append([]byte(nil), data...)})
		eventsMu.Unlock()
		return nil
	})
	if err != nil {
		t.Fatalf("RunStream() error = %v", err)
	}

	eventsMu.Lock()
	gotEvents := append([]runStreamTestEvent(nil), events...)
	eventsMu.Unlock()
	if got, want := string(result.Stdout), "stdout:"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if got, want := string(result.Stderr), "stderr:"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
	if result.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0", result.ExitCode)
	}
	if got, want := string(streamBytes(gotEvents, StreamStdout)), string(result.Stdout); got != want {
		t.Fatalf("streamed stdout = %q, want %q", got, want)
	}
	if got, want := string(streamBytes(gotEvents, StreamStderr)), string(result.Stderr); got != want {
		t.Fatalf("streamed stderr = %q, want %q", got, want)
	}
	if len(gotEvents) == 0 {
		t.Fatal("RunStream() delivered no sink events")
	}
	for _, event := range gotEvents {
		if event.stream != StreamStdout && event.stream != StreamStderr {
			t.Fatalf("sink stream = %q, want stdout or stderr", event.stream)
		}
	}
	if got := server.commandsSnapshot(); len(got) != 1 || got[0] != runSuccessCommand {
		t.Fatalf("recorded command = %#v, want exact command %q", got, runSuccessCommand)
	}
	waitForManagerCount(t, "RunStream session cleanup", server.activeSessions.Load, 0)
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("handshakes = %d, want one pooled connection", got)
	}

	_, err = manager.RunStream(context.Background(), node.ID, runSuccessCommand, func(Stream, []byte) error { return nil })
	if err != nil {
		t.Fatalf("RunStream() pooled reuse error = %v", err)
	}
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("handshakes after pooled reuse = %d, want 1", got)
	}
	if got := server.execs.Load(); got != 2 {
		t.Fatalf("remote exec count = %d, want one new session per call", got)
	}
}

func TestConnectionManagerRunStreamNonZeroPreservesExitCauseAndSafeDiagnostics(t *testing.T) {
	server := startRunSSHServer(t)
	_, node, manager := newRunManager(t, server, "node-run-stream-failure")

	var eventsMu sync.Mutex
	var events []runStreamTestEvent
	result, err := manager.RunStream(context.Background(), node.ID, runFailureCommand, func(stream Stream, data []byte) error {
		eventsMu.Lock()
		events = append(events, runStreamTestEvent{stream: stream, data: append([]byte(nil), data...)})
		eventsMu.Unlock()
		return nil
	})
	if err == nil {
		t.Fatal("RunStream() non-zero error = nil")
	}
	if got, want := string(result.Stdout), "failure-stdout"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if got, want := string(result.Stderr), "failure-stderr"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
	if result.ExitCode != 23 {
		t.Fatalf("exit code = %d, want 23", result.ExitCode)
	}
	var exitErr *ssh.ExitError
	if !stderrors.As(err, &exitErr) {
		t.Fatalf("error = %T, want *ssh.ExitError cause", err)
	}
	eventsMu.Lock()
	gotEvents := append([]runStreamTestEvent(nil), events...)
	eventsMu.Unlock()
	if got, want := string(streamBytes(gotEvents, StreamStdout)), string(result.Stdout); got != want {
		t.Fatalf("streamed stdout = %q, want %q", got, want)
	}
	if got, want := string(streamBytes(gotEvents, StreamStderr)), string(result.Stderr); got != want {
		t.Fatalf("streamed stderr = %q, want %q", got, want)
	}
	assertRunDiagnostics(t, err, node.ID, "run-failure", "wait", "23", runFailureCommand, []string{"remote-argument"})
}

func TestConnectionManagerRunStreamStartFailureUsesSafeDiagnostics(t *testing.T) {
	server := startRunSSHServer(t)
	_, node, manager := newRunManager(t, server, "node-run-stream-start-failure")

	var callbacks atomic.Int32
	result, err := manager.RunStream(context.Background(), node.ID, runRejectCommand, func(Stream, []byte) error {
		callbacks.Add(1)
		return nil
	})
	if err == nil {
		t.Fatal("RunStream() start-failure error = nil")
	}
	if result.Stdout != nil || result.Stderr != nil || result.ExitCode != 0 {
		t.Fatalf("start-failure result = %#v, want zero result", result)
	}
	if got := callbacks.Load(); got != 0 {
		t.Fatalf("start-failure callbacks = %d, want 0", got)
	}
	assertRunDiagnostics(t, err, node.ID, "run-reject", "start", "", runRejectCommand, []string{"start-secret-argument"})
}

func TestConnectionManagerRunStreamSinkFailureClosesSessionAndReusesPool(t *testing.T) {
	server := startRunSSHServer(t)
	_, node, manager := newRunManager(t, server, "node-run-stream-sink-failure")
	sinkErr := stderrors.New("fixed stream sink failure")

	var eventsMu sync.Mutex
	var events []runStreamTestEvent
	result, err := manager.RunStream(context.Background(), node.ID, runSuccessCommand, func(stream Stream, data []byte) error {
		eventsMu.Lock()
		events = append(events, runStreamTestEvent{stream: stream, data: append([]byte(nil), data...)})
		eventsMu.Unlock()
		return sinkErr
	})
	if err != sinkErr {
		t.Fatalf("sink failure error = %v, want original %v", err, sinkErr)
	}
	eventsMu.Lock()
	gotEvents := append([]runStreamTestEvent(nil), events...)
	eventsMu.Unlock()
	if len(gotEvents) != 1 {
		t.Fatalf("sink callbacks = %d, want exactly one", len(gotEvents))
	}
	if got, want := string(streamBytes(gotEvents, gotEvents[0].stream)), string(outputForStream(result, gotEvents[0].stream)); got != want {
		t.Fatalf("failed stream output = %q, want %q", got, want)
	}
	if got := streamBytes(gotEvents, otherStream(gotEvents[0].stream)); len(got) != 0 {
		t.Fatalf("later stream output = %q, want empty", got)
	}
	waitForManagerCount(t, "sink-failure session cleanup", server.activeSessions.Load, 0)
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("handshakes after sink failure = %d, want pooled connection retained", got)
	}

	if _, err := manager.RunStream(context.Background(), node.ID, runSuccessCommand, func(Stream, []byte) error { return nil }); err != nil {
		t.Fatalf("RunStream() after sink failure error = %v", err)
	}
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("handshakes after sink-failure reuse = %d, want 1", got)
	}
}

func TestConnectionManagerRunStreamCancellationReturnsCauseAndReusesPool(t *testing.T) {
	server := startRunSSHServer(t)
	_, node, manager := newRunManager(t, server, "node-run-stream-cancel")
	cancelCause := stderrors.New("fixed stream cancellation cause")
	cancelCtx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)

	resultCh := make(chan struct {
		result CommandResult
		err    error
	}, 1)
	go func() {
		result, err := manager.RunStream(cancelCtx, node.ID, runCancelCommand, func(stream Stream, data []byte) error {
			return nil
		})
		resultCh <- struct {
			result CommandResult
			err    error
		}{result: result, err: err}
	}()
	select {
	case <-server.cancelStarted:
		cancel(cancelCause)
	case <-time.After(time.Second):
		cancel(cancelCause)
		t.Fatal("cancellation command did not start")
	}

	var canceled struct {
		result CommandResult
		err    error
	}
	select {
	case canceled = <-resultCh:
	case <-time.After(time.Second):
		t.Fatal("RunStream() did not return promptly after cancellation")
	}
	if canceled.err != cancelCause {
		t.Fatalf("canceled error = %v, want unchanged cause %v", canceled.err, cancelCause)
	}
	if got, want := string(canceled.result.Stdout), "cancel-partial-stdout"; got != want {
		t.Fatalf("canceled stdout = %q, want %q", got, want)
	}
	if got, want := string(canceled.result.Stderr), "cancel-partial-stderr"; got != want {
		t.Fatalf("canceled stderr = %q, want %q", got, want)
	}
	waitForManagerCount(t, "canceled session cleanup", server.activeSessions.Load, 0)
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("handshakes after cancellation = %d, want pooled connection retained", got)
	}
	if _, err := manager.RunStream(context.Background(), node.ID, runSuccessCommand, func(Stream, []byte) error { return nil }); err != nil {
		t.Fatalf("RunStream() after cancellation error = %v", err)
	}
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("handshakes after cancellation reuse = %d, want 1", got)
	}
}

func TestConnectionManagerRunStreamPropagatesProviderErrorUnchanged(t *testing.T) {
	providerErr := stderrors.New("fixed RunStream provider failure")
	manager := NewConnectionManager(
		&recordingManagerNodeRepository{err: providerErr},
		&recordingManagerAuthResolver{},
		controllernodes.NewHostKeyProvider(&recordingManagerHostKeyRepository{}),
		time.Second,
	)

	var callbacks atomic.Int32
	result, err := manager.RunStream(context.Background(), "node-run-stream-provider", "command --secret", func(Stream, []byte) error {
		callbacks.Add(1)
		return nil
	})
	if err != providerErr {
		t.Fatalf("RunStream() error = %v, want unchanged provider error %v", err, providerErr)
	}
	if callbacks.Load() != 0 {
		t.Fatalf("provider failure callbacks = %d, want 0", callbacks.Load())
	}
	if result.Stdout != nil || result.Stderr != nil || result.ExitCode != 0 {
		t.Fatalf("provider failure result = %#v, want zero result", result)
	}
}

func TestRunStreamDeliverySerializesConcurrentSinks(t *testing.T) {
	var active atomic.Int32
	var maximum atomic.Int32
	delivery := &runStreamDelivery{
		sink: func(_ Stream, _ []byte) error {
			current := active.Add(1)
			for {
				previous := maximum.Load()
				if current <= previous || maximum.CompareAndSwap(previous, current) {
					break
				}
			}
			time.Sleep(10 * time.Millisecond)
			active.Add(-1)
			return nil
		},
	}

	start := make(chan struct{})
	var group sync.WaitGroup
	group.Add(2)
	go func() {
		defer group.Done()
		<-start
		_, _ = delivery.write(StreamStdout, []byte("stdout"))
	}()
	go func() {
		defer group.Done()
		<-start
		_, _ = delivery.write(StreamStderr, []byte("stderr"))
	}()
	close(start)
	group.Wait()

	if got := maximum.Load(); got != 1 {
		t.Fatalf("maximum concurrent sinks = %d, want 1", got)
	}
	result := delivery.result(nil)
	if !bytes.Equal(result.Stdout, []byte("stdout")) || !bytes.Equal(result.Stderr, []byte("stderr")) {
		t.Fatalf("delivery result = %#v, want separated concurrent output", result)
	}
}

func streamBytes(events []runStreamTestEvent, stream Stream) []byte {
	var result []byte
	for _, event := range events {
		if event.stream == stream {
			result = append(result, event.data...)
		}
	}
	return result
}

func outputForStream(result CommandResult, stream Stream) []byte {
	if stream == StreamStdout {
		return result.Stdout
	}
	return result.Stderr
}

func otherStream(stream Stream) Stream {
	if stream == StreamStdout {
		return StreamStderr
	}
	return StreamStdout
}
