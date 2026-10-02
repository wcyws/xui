package common

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventCommandRequestInvalid identifies a request that cannot be accepted
	// by the unary command wire seam.
	EventCommandRequestInvalid = "COMMAND_REQUEST_INVALID"
	// CodeCommandRequestInvalid identifies malformed or incomplete requests.
	CodeCommandRequestInvalid derrors.Code = "node.ipc_command_request_invalid"
	// EventCommandNotFound identifies an exact registry lookup miss.
	EventCommandNotFound = "COMMAND_NOT_FOUND"
	// CodeCommandNotFound identifies an unregistered command name.
	CodeCommandNotFound derrors.Code = "node.ipc_command_not_found"

	commandHandleOperation = "ipc.HandleCommand"
)

// HandleCommand reads one newline-terminated request from conn, dispatches it
// through this registry, writes one final response frame, and closes conn.
func (r *CommandRegistry) HandleCommand(conn net.Conn) error {
	return r.handleCommand(context.Background(), conn)
}

func (r *CommandRegistry) handleCommand(ctx context.Context, conn net.Conn) error {
	defer conn.Close()

	line, readErr := bufio.NewReader(conn).ReadBytes('\n')
	rawRequest := bytes.TrimSuffix(line, []byte{'\n'})
	requestID := recoverCommandRequestID(rawRequest)

	request, err := decodeCommandRequest(rawRequest, readErr)
	if err != nil {
		return writeCommandResponse(conn, failureResponse(requestID, err))
	}
	requestID = request.RequestID

	if err := ValidateCommandVersion(request); err != nil {
		return writeCommandResponse(conn, failureResponse(requestID, err))
	}

	handler, ok := r.LookupCommand(request.Command)
	if !ok {
		err := derrors.New(CodeCommandNotFound, "command is not registered").
			WithOp(commandHandleOperation).
			WithContext("event", EventCommandNotFound, "command", request.Command)
		return writeCommandResponse(conn, failureResponse(requestID, err))
	}

	response, handlerErr := RecoverCommandPanic(handler)(ctx, rawRequest)
	if handlerErr != nil {
		failed := failureResponse(requestID, handlerErr)
		if json.Valid(response) {
			failed.Data = json.RawMessage(response)
		}
		return writeCommandResponse(conn, failed)
	}
	if response == nil {
		response = []byte("null")
	}
	if !json.Valid(response) {
		return writeCommandResponse(conn, failureResponse(requestID, errors.New("command handler returned invalid JSON")))
	}

	return writeCommandResponse(conn, command.CommandResponse{
		Type:      command.ResponseType,
		RequestID: requestID,
		OK:        true,
		Data:      json.RawMessage(response),
	})
}

func decodeCommandRequest(raw []byte, readErr error) (command.CommandRequest, error) {
	var request command.CommandRequest
	if readErr != nil {
		return request, invalidCommandRequest("")
	}
	if err := json.Unmarshal(raw, &request); err != nil {
		return request, invalidCommandRequest("")
	}
	for _, field := range []struct {
		missing bool
		name    string
	}{
		{request.SchemaVersion == "", "schema_version"},
		{request.RequestID == "", "request_id"},
		{request.Command == "", "command"},
		{len(request.Payload) == 0, "payload"},
	} {
		if field.missing {
			return request, invalidCommandRequest(field.name)
		}
	}
	return request, nil
}

func invalidCommandRequest(field string) error {
	err := derrors.New(CodeCommandRequestInvalid, "command request is invalid").
		WithOp(commandHandleOperation).
		WithContext("event", EventCommandRequestInvalid)
	if field != "" {
		err = err.WithContext("field", field)
	}
	return err
}

func recoverCommandRequestID(raw []byte) string {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return ""
	}
	var requestID string
	if err := json.Unmarshal(fields["request_id"], &requestID); err != nil {
		return ""
	}
	return requestID
}

func failureResponse(requestID string, err error) command.CommandResponse {
	return command.CommandResponse{
		Type:      command.ResponseType,
		RequestID: requestID,
		Error:     commandError(err),
	}
}

func commandError(err error) *command.CommandError {
	var domainErr *derrors.DomainError
	if errors.As(err, &domainErr) && domainErr != nil {
		return &command.CommandError{
			Code:    domainErr.Code,
			Message: domainErr.Message,
			Context: append([]derrors.KeyValue(nil), domainErr.Context...),
		}
	}
	return &command.CommandError{
		Code:    derrors.CodeInternal,
		Message: "internal error",
	}
}

func writeCommandResponse(conn net.Conn, response command.CommandResponse) error {
	encoded, err := json.Marshal(response)
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	written, err := conn.Write(encoded)
	if err != nil {
		return err
	}
	if written != len(encoded) {
		return io.ErrShortWrite
	}
	return nil
}
