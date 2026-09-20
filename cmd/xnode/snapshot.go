package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/agent"
)

// cmdSnapshot implements the JSON-only snapshot forwarding command. The Agent
// owns the socket path; the CLI only transports the existing command wire.
func cmdSnapshot(args []string) error {
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOutput := fs.Bool("json", false, "print the raw snapshot response as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected non-flag arguments to 'xnode snapshot'")
	}
	if !*jsonOutput {
		return errors.New("snapshot requires --json")
	}

	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return fmt.Errorf("load Agent config: %w", err)
	}

	response, envelope, err := forwardSnapshot(cfg.IPCSocketPath)
	if err != nil {
		return err
	}
	if err := writeSnapshotResponse(response); err != nil {
		return err
	}
	if !*envelope.OK {
		return snapshotCommandError(envelope.Error)
	}
	return nil
}

type snapshotResponseEnvelope struct {
	Type      string                `json:"type"`
	RequestID string                `json:"request_id"`
	OK        *bool                 `json:"ok"`
	Error     *command.CommandError `json:"error"`
}

// forwardSnapshot sends one command and returns the original response bytes.
// The response data is never decoded or re-encoded by the CLI.
func forwardSnapshot(socketPath string) ([]byte, snapshotResponseEnvelope, error) {
	requestID := fmt.Sprintf("xnode-%d", time.Now().UnixNano())
	request, err := json.Marshal(command.CommandRequest{
		SchemaVersion: command.SchemaVersionV1,
		RequestID:     requestID,
		Command:       "snapshot",
		Payload:       json.RawMessage(`{}`),
	})
	if err != nil {
		return nil, snapshotResponseEnvelope{}, fmt.Errorf("encode snapshot request: %w", err)
	}
	request = append(request, '\n')

	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, snapshotResponseEnvelope{}, fmt.Errorf("connect to Agent IPC socket %q: %w", socketPath, err)
	}
	defer conn.Close()

	written, err := conn.Write(request)
	if err != nil {
		return nil, snapshotResponseEnvelope{}, fmt.Errorf("write snapshot request: %w", err)
	}
	if written != len(request) {
		return nil, snapshotResponseEnvelope{}, io.ErrShortWrite
	}
	response, err := io.ReadAll(conn)
	if err != nil {
		return nil, snapshotResponseEnvelope{}, fmt.Errorf("read snapshot response: %w", err)
	}

	envelope, err := decodeSnapshotResponse(response, requestID)
	if err != nil {
		return nil, snapshotResponseEnvelope{}, err
	}
	return response, envelope, nil
}

func decodeSnapshotResponse(raw []byte, requestID string) (snapshotResponseEnvelope, error) {
	if len(raw) == 0 || !bytes.HasSuffix(raw, []byte{'\n'}) || bytes.IndexByte(raw, '\n') != len(raw)-1 {
		return snapshotResponseEnvelope{}, errors.New("snapshot response is not one newline-terminated JSON frame")
	}

	var envelope snapshotResponseEnvelope
	if err := json.Unmarshal(bytes.TrimSuffix(raw, []byte{'\n'}), &envelope); err != nil {
		return snapshotResponseEnvelope{}, fmt.Errorf("decode snapshot response: %w", err)
	}
	if envelope.Type != command.ResponseType {
		return snapshotResponseEnvelope{}, fmt.Errorf("snapshot response type %q, want %q", envelope.Type, command.ResponseType)
	}
	if envelope.RequestID == "" || envelope.RequestID != requestID {
		return snapshotResponseEnvelope{}, fmt.Errorf("snapshot response request_id %q does not match request", envelope.RequestID)
	}
	if envelope.OK == nil {
		return snapshotResponseEnvelope{}, errors.New("snapshot response is missing ok")
	}
	return envelope, nil
}

func snapshotCommandError(commandErr *command.CommandError) error {
	if commandErr == nil {
		return errors.New("snapshot command failed without an error envelope")
	}
	if commandErr.Code == "" {
		return fmt.Errorf("snapshot command failed: %s", commandErr.Message)
	}
	return fmt.Errorf("snapshot command failed: %s: %s", commandErr.Code, commandErr.Message)
}

func writeSnapshotResponse(response []byte) error {
	written, err := stdout.Write(response)
	if err != nil {
		return fmt.Errorf("write snapshot response: %w", err)
	}
	if written != len(response) {
		return io.ErrShortWrite
	}
	return nil
}
