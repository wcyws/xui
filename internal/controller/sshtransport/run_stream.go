package sshtransport

import (
	"bytes"
	"context"
	"errors"
	"sync"

	"golang.org/x/crypto/ssh"
)

// Stream identifies one remote command output stream.
type Stream string

const (
	StreamStdout Stream = "stdout"
	StreamStderr Stream = "stderr"
)

// StreamSink receives output while a remote command is running.
type StreamSink func(stream Stream, data []byte) error

// RunStream executes command through one new session on the authenticated
// pooled connection and delivers stdout/stderr as they arrive. The pooled
// connection remains owned by the manager; only the per-call session is
// closed here.
func (m *ConnectionManager) RunStream(
	ctx context.Context,
	nodeID string,
	command string,
	sink StreamSink,
) (CommandResult, error) {
	connection, err := m.GetConnection(ctx, nodeID)
	if err != nil {
		return CommandResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return CommandResult{}, context.Cause(ctx)
	}

	session, err := connection.client.NewSession()
	if err != nil {
		return CommandResult{}, newRunError(runPhaseSession, nodeID, command, safeRunCause(err), nil)
	}

	var closeOnce sync.Once
	closeSession := func() {
		closeOnce.Do(func() {
			_ = session.Close()
		})
	}
	defer closeSession()

	delivery := &runStreamDelivery{
		sink:         sink,
		closeSession: closeSession,
	}
	session.Stdout = &runStreamWriter{delivery: delivery, stream: StreamStdout}
	session.Stderr = &runStreamWriter{delivery: delivery, stream: StreamStderr}

	executionDone := make(chan runExecution, 1)
	go func() {
		if err := session.Start(command); err != nil {
			executionDone <- runExecution{phase: runPhaseStart, err: err}
			return
		}
		executionDone <- runExecution{phase: runPhaseWait, err: session.Wait()}
	}()

	var execution runExecution
	select {
	case execution = <-executionDone:
	case <-ctx.Done():
		closeSession()
		execution = <-executionDone
		return delivery.result(execution.err), context.Cause(ctx)
	}

	result := delivery.result(execution.err)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return result, context.Cause(ctx)
	}
	if sinkErr := delivery.sinkError(); sinkErr != nil {
		return result, sinkErr
	}
	if execution.err == nil {
		return result, nil
	}

	if execution.phase == runPhaseStart {
		return result, newRunError(runPhaseStart, nodeID, command, safeRunCause(execution.err), nil)
	}
	var exitErr *ssh.ExitError
	if errors.As(execution.err, &exitErr) {
		return result, newRunError(runPhaseWait, nodeID, command, exitErr, &result.ExitCode)
	}
	return result, newRunError(runPhaseWait, nodeID, command, safeRunCause(execution.err), nil)
}

type runStreamDelivery struct {
	mu           sync.Mutex
	sink         StreamSink
	closeSession func()
	sinkErr      error
	stdout       bytes.Buffer
	stderr       bytes.Buffer
}

func (d *runStreamDelivery) write(stream Stream, data []byte) (int, error) {
	d.mu.Lock()
	if d.sinkErr != nil {
		err := d.sinkErr
		d.mu.Unlock()
		return 0, err
	}

	var output *bytes.Buffer
	switch stream {
	case StreamStdout:
		output = &d.stdout
	case StreamStderr:
		output = &d.stderr
	}
	_, _ = output.Write(data)

	err := d.sink(stream, append([]byte(nil), data...))
	if err == nil {
		d.mu.Unlock()
		return len(data), nil
	}
	d.sinkErr = err
	closeSession := d.closeSession
	d.mu.Unlock()
	closeSession()
	return len(data), err
}

func (d *runStreamDelivery) result(waitErr error) CommandResult {
	d.mu.Lock()
	defer d.mu.Unlock()
	return commandResult(&d.stdout, &d.stderr, waitErr)
}

func (d *runStreamDelivery) sinkError() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sinkErr
}

type runStreamWriter struct {
	delivery *runStreamDelivery
	stream   Stream
}

func (w *runStreamWriter) Write(data []byte) (int, error) {
	return w.delivery.write(w.stream, data)
}
