package sshtransport

import (
	"bytes"
	"context"
	stderrors "errors"
	"strconv"
	"strings"

	domainerrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

const (
	runOperation = "sshtransport.Run"
	runEvent     = "SSH_RUN"

	runPhaseSession = "session"
	runPhaseStart   = "start"
	runPhaseWait    = "wait"

	// CodeSSHRun identifies a failure while creating or executing one remote
	// command session.
	CodeSSHRun domainerrors.Code = "SSH_RUN"
)

// CommandResult contains the complete separated output and exit status from
// one remote command execution.
type CommandResult struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Run executes command through one new session on the authenticated pooled
// connection for nodeID. The pooled connection remains owned by the manager;
// only the per-call session is closed here.
func (m *ConnectionManager) Run(ctx context.Context, nodeID string, command string, stdin []byte) (CommandResult, error) {
	connection, err := m.GetConnection(ctx, nodeID)
	if err != nil {
		return CommandResult{}, err
	}
	return runCommand(ctx, connection, nodeID, command, stdin)
}

// RunConfirmed uses one connection authenticated against the trust captured at
// admission. A newly confirmed identity does not authorize an older request.
func (m *ConnectionManager) RunConfirmed(ctx context.Context, nodeID string, expected nodes.SSHTrustSnapshot, command string, stdin []byte) (CommandResult, error) {
	changed := domainerrors.New(domainerrors.CodeConflict, "saved SSH trust changed; confirm and test SSH before submitting again")
	current, err := m.hostKeyProvider.ReadSSHTrust(ctx, nodeID)
	if err != nil {
		return CommandResult{}, err
	}
	if current != expected || !current.Confirmed || current.Endpoint != current.TrustEndpoint {
		return CommandResult{}, changed
	}
	connection, err := m.GetConnection(ctx, nodeID)
	if err != nil {
		return CommandResult{}, err
	}
	m.mu.Lock()
	current, err = m.hostKeyProvider.ReadSSHTrust(ctx, nodeID)
	matches := m.cache[nodeID] == connection && m.snapshots[nodeID] == expected && current == expected
	m.mu.Unlock()
	if err != nil {
		return CommandResult{}, err
	}
	if !matches {
		return CommandResult{}, changed
	}
	return runCommand(ctx, connection, nodeID, command, stdin)
}

func runCommand(ctx context.Context, connection *SSHConnection, nodeID, command string, stdin []byte) (CommandResult, error) {
	if err := ctx.Err(); err != nil {
		return CommandResult{}, err
	}

	session, err := connection.client.NewSession()
	if err != nil {
		return CommandResult{}, newRunError(runPhaseSession, nodeID, command, safeRunCause(err), nil)
	}
	closed := false
	closeSession := func() {
		if closed {
			return
		}
		closed = true
		_ = session.Close()
	}
	defer closeSession()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr
	session.Stdin = bytes.NewReader(stdin)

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
		if ctxErr := ctx.Err(); ctxErr != nil {
			return commandResult(&stdout, &stderr, execution.err), ctxErr
		}
	case <-ctx.Done():
		closeSession()
		execution = <-executionDone
		return commandResult(&stdout, &stderr, execution.err), ctx.Err()
	}

	result := commandResult(&stdout, &stderr, execution.err)
	if execution.err == nil {
		return result, nil
	}

	if execution.phase == runPhaseStart {
		return result, newRunError(runPhaseStart, nodeID, command, safeRunCause(execution.err), nil)
	}
	var exitErr *ssh.ExitError
	if stderrors.As(execution.err, &exitErr) {
		return result, newRunError(runPhaseWait, nodeID, command, exitErr, &result.ExitCode)
	}
	return result, newRunError(runPhaseWait, nodeID, command, safeRunCause(execution.err), nil)
}

type runExecution struct {
	phase string
	err   error
}

func commandResult(stdout, stderr *bytes.Buffer, waitErr error) CommandResult {
	result := CommandResult{
		Stdout: stdout.Bytes(),
		Stderr: stderr.Bytes(),
	}
	var exitErr *ssh.ExitError
	if stderrors.As(waitErr, &exitErr) {
		result.ExitCode = exitErr.ExitStatus()
	}
	return result
}

func newRunError(phase, nodeID, command string, cause error, exitCode *int) *domainerrors.DomainError {
	context := []domainerrors.KeyValue{
		{Key: "event", Value: runEvent},
		{Key: "phase", Value: phase},
		{Key: "node_id", Value: nodeID},
		{Key: "command_name", Value: runCommandName(command)},
	}
	if exitCode != nil {
		context = append(context, domainerrors.KeyValue{Key: "exit_code", Value: strconv.Itoa(*exitCode)})
	}
	return &domainerrors.DomainError{
		Code:    CodeSSHRun,
		Message: "SSH command execution failed",
		Op:      runOperation,
		Context: context,
		Err:     cause,
	}
}

func runCommandName(command string) string {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

type runCause struct {
	cause   error
	message string
}

func (c runCause) Error() string {
	return c.message
}

func (c runCause) Unwrap() error {
	return c.cause
}

func safeRunCause(cause error) error {
	if cause == nil {
		return nil
	}
	return runCause{cause: cause, message: "SSH session operation failed"}
}
