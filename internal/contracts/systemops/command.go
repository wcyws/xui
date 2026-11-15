// Package systemops owns the unary system.command domain DTOs.
package systemops

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

const Command = "system.command"

type CommandRequest struct {
	NodeID  string `json:"node_id"`
	TaskID  string `json:"task_id"`
	Command string `json:"command"`
	Stdin   []byte `json:"stdin"`
}

type CommandResult struct {
	NodeID         string `json:"node_id"`
	TaskID         string `json:"task_id"`
	Started        bool   `json:"started"`
	Stdout         []byte `json:"stdout"`
	Stderr         []byte `json:"stderr"`
	ExitCode       *int   `json:"exit_code"`
	OutputComplete bool   `json:"output_complete"`
	ErrorCode      string `json:"error_code"`
}

// ExactObject rejects duplicates before any map projection. Errors never
// include the input, which can contain private stdin or template parameters.
func ExactObject(raw []byte, names ...string) (map[string]json.RawMessage, error) {
	invalid := errors.New("invalid system command object")
	if !utf8.Valid(raw) {
		return nil, invalid
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	t, err := d.Token()
	if err != nil || t != json.Delim('{') {
		return nil, invalid
	}
	fields := make(map[string]json.RawMessage, len(names))
	for d.More() {
		t, err = d.Token()
		name, ok := t.(string)
		if err != nil || !ok {
			return nil, invalid
		}
		allowed := false
		for _, n := range names {
			if name == n {
				allowed = true
			}
		}
		if !allowed {
			return nil, invalid
		}
		if _, found := fields[name]; found {
			return nil, invalid
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return nil, invalid
		}
		fields[name] = value
	}
	if t, err = d.Token(); err != nil || t != json.Delim('}') {
		return nil, invalid
	}
	if _, err = d.Token(); err != io.EOF || len(fields) != len(names) {
		return nil, invalid
	}
	return fields, nil
}

func ValidTaskID(id string) bool {
	if id == "" || !utf8.ValidString(id) || strings.TrimSpace(id) != id {
		return false
	}
	for _, r := range id {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func DecodeCommandRequest(raw []byte) (CommandRequest, error) {
	var request CommandRequest
	fields, err := ExactObject(raw, "node_id", "task_id", "command", "stdin")
	if err != nil {
		return request, err
	}
	for _, value := range fields {
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return request, errors.New("invalid system command request")
		}
	}
	if json.Unmarshal(raw, &request) != nil || !ValidTaskID(request.NodeID) || !ValidTaskID(request.TaskID) || strings.TrimSpace(request.Command) == "" || strings.ContainsRune(request.Command, 0) || !utf8.ValidString(request.Command) {
		return CommandRequest{}, errors.New("invalid system command request")
	}
	return request, nil
}

func DecodeCommandResult(raw []byte) (CommandResult, error) {
	var result CommandResult
	fields, err := ExactObject(raw, "node_id", "task_id", "started", "stdout", "stderr", "exit_code", "output_complete", "error_code")
	if err != nil {
		return result, err
	}
	for name, value := range fields {
		if name != "exit_code" && bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return result, errors.New("invalid system command result")
		}
	}
	if json.Unmarshal(raw, &result) != nil || !ValidTaskID(result.NodeID) || !ValidTaskID(result.TaskID) || result.ExitCode != nil && (*result.ExitCode < 0 || !result.Started) || result.OutputComplete && (!result.Started || result.ExitCode == nil) {
		return CommandResult{}, errors.New("invalid system command result")
	}
	switch result.ErrorCode {
	case "", "command.nonzero_exit", "command.exit_unknown", "command.root_required", "command.start_failed", "command.cancelled":
	default:
		return CommandResult{}, errors.New("invalid system command error code")
	}
	if result.ExitCode != nil {
		if *result.ExitCode == 0 && result.ErrorCode != "" || *result.ExitCode != 0 && result.ErrorCode != "command.nonzero_exit" {
			return CommandResult{}, errors.New("inconsistent system command exit")
		}
	} else if result.Started {
		if result.ErrorCode != "command.exit_unknown" {
			return CommandResult{}, errors.New("inconsistent system command unknown")
		}
	} else if len(result.Stdout) != 0 || len(result.Stderr) != 0 || result.ErrorCode != "command.root_required" && result.ErrorCode != "command.start_failed" && result.ErrorCode != "command.cancelled" {
		return CommandResult{}, errors.New("inconsistent system command rejection")
	}

	return result, nil
}
