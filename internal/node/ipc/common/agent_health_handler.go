package common

import (
	"context"
	"encoding/json"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventCommandAgentHealth identifies the Agent health command in
	// structured diagnostics.
	EventCommandAgentHealth = "CMD_AGENT_HEALTH"
	// CodeAgentHealthRequestInvalid identifies malformed Agent health requests.
	CodeAgentHealthRequestInvalid derrors.Code = "node.ipc_agent_health_request_invalid"

	agentHealthHandlerOperation = "ipc.HandleAgentHealth"
)

// AgentHealthProvider is the narrow read-only dependency used by the Agent
// health command handler.
type AgentHealthProvider func(context.Context) (command.AgentHealth, error)

// NewAgentHealthHandler adapts an AgentHealthProvider to the shared command
// handler contract. Request version validation remains owned by N02-F04.
func NewAgentHealthHandler(provider AgentHealthProvider) command.Handler {
	return func(ctx context.Context, payload []byte) ([]byte, error) {
		var request command.CommandRequest
		if err := json.Unmarshal(payload, &request); err != nil {
			return nil, derrors.New(CodeAgentHealthRequestInvalid, "agent health request is invalid").
				WithOp(agentHealthHandlerOperation).
				WithContext("event", EventCommandAgentHealth).
				WithWrap(err)
		}

		health, providerErr := provider(ctx)
		response, err := json.Marshal(health)
		if err != nil {
			return nil, err
		}
		return response, providerErr
	}
}
