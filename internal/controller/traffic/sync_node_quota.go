package traffic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/wcyws/xui/internal/contracts/command"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

type NodeQuotaSyncResult struct {
	NodeID         string                    `json:"node_id"`
	PolicyID       string                    `json:"policy_id"`
	Received       *policy.NodeQuotaResponse `json:"received"`
	TransportError string                    `json:"transport_error,omitempty"`
}
type NodeQuotaSynchronizer struct{ runner EligibilityRunner }

func NewNodeQuotaSynchronizer(r EligibilityRunner) *NodeQuotaSynchronizer {
	return &NodeQuotaSynchronizer{r}
}
func (s *NodeQuotaSynchronizer) SyncNodeQuota(ctx context.Context, p NodeQuotaPolicy) (NodeQuotaSyncResult, error) {
	request := policy.NodeQuotaRequest{NodeID: p.NodeID, ReceivedNodeQuota: policy.ReceivedNodeQuota{PolicyID: policy.NodeQuotaContentID(p.QuotaBytes, p.Mode, p.ResetPolicy), NodeQuotaBytes: p.QuotaBytes, NodeUsageMode: p.Mode, ResetPolicy: p.ResetPolicy, ResetPolicyPresent: true}}
	result := NodeQuotaSyncResult{NodeID: p.NodeID, PolicyID: request.PolicyID}
	stdin, err := json.Marshal(request)
	if err != nil {
		return result, err
	}
	output, runErr := s.runner.Run(ctx, p.NodeID, "xnode traffic policy apply --json", stdin)
	received, ok, parseErr := parseNodeQuotaReceipt(output.Stdout, request)
	result.Received = received
	if parseErr != nil {
		result.TransportError = "policy.protocol_failed"
	}
	if runErr != nil || output.ExitCode != 0 {
		result.TransportError = "policy.transport_failed"
	}
	if parseErr != nil || runErr != nil || output.ExitCode != 0 || !ok {
		return result, errors.Join(parseErr, runErr, errors.New("Node quota synchronization failed"))
	}
	return result, nil
}
func parseNodeQuotaReceipt(raw []byte, request policy.NodeQuotaRequest) (*policy.NodeQuotaResponse, bool, error) {
	fail := func() (*policy.NodeQuotaResponse, bool, error) {
		return nil, false, errors.New("invalid or unassociated Node quota receipt")
	}
	var envelope struct {
		Type      *string               `json:"type"`
		RequestID *string               `json:"request_id"`
		OK        *bool                 `json:"ok"`
		Data      json.RawMessage       `json:"data"`
		Error     *command.CommandError `json:"error"`
	}
	if err := strictEligibilityJSON(raw, &envelope); err != nil {
		return fail()
	}
	if envelope.Type == nil || *envelope.Type != command.ResponseType || envelope.RequestID == nil || *envelope.RequestID == "" || envelope.OK == nil {
		return fail()
	}
	if *envelope.OK && envelope.Error != nil || !*envelope.OK && (envelope.Error == nil || envelope.Error.Code == "") {
		return fail()
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(envelope.Data, &fields); err != nil || len(fields) != 8 {
		return fail()
	}
	for _, key := range []string{"node_id", "policy_id", "saved", "applicability", "execution", "enforcement", "recovery", "failure_phase"} {
		v, found := fields[key]
		if !found || key != "enforcement" && key != "recovery" && bytes.Equal(v, []byte("null")) {
			return fail()
		}
	}
	var data policy.NodeQuotaResponse
	if err := strictEligibilityJSON(envelope.Data, &data); err != nil {
		return fail()
	}
	if data.NodeID != request.NodeID || data.PolicyID != request.PolicyID {
		return fail()
	}
	if data.Applicability != "applicable" && data.Applicability != "unknown" {
		return fail()
	}
	switch data.Execution {
	case "complete", "unavailable", "partial", "error":
	default:
		return fail()
	}
	if r := data.Enforcement; r != nil {
		if r.NodeID != request.NodeID || r.RevisionID == "" || !supportsTrafficExecution(r.CoreType) {
			return fail()
		}
	}
	if *envelope.OK {
		if !data.Saved || data.FailurePhase != "" {
			return fail()
		}
		switch data.Execution {
		case "complete":
			r := data.Enforcement
			if data.Applicability != "applicable" || r == nil || !r.Complete || r.CoreBootID == "" {
				return fail()
			}
		default:
			return fail()
		}
	} else if data.Execution == "complete" {
		return fail()
	}
	if !*envelope.OK {
		if data.FailurePhase == "" {
			return fail()
		}
		if !data.Saved {
			saveFailed := data.Execution == "error" && data.FailurePhase == "save"
			ownerUnavailable := data.Execution == "unavailable" && data.FailurePhase == "owner"
			if (!saveFailed && !ownerUnavailable) || data.Applicability != "unknown" || data.Enforcement != nil || data.Recovery != nil {
				return fail()
			}
		}
		if data.Execution == "unavailable" && (data.Applicability != "unknown" || data.Enforcement != nil) {
			return fail()
		}
		if data.Execution == "partial" && (!data.Saved || data.Applicability != "applicable" || data.Enforcement == nil && data.Recovery == nil) {
			return fail()
		}
	}
	if r := data.Recovery; r != nil && r.Enforcement != nil {
		e := r.Enforcement
		if e.NodeID != request.NodeID || e.RevisionID == "" || !supportsTrafficExecution(e.CoreType) || r.Restored && (!e.Complete || e.CoreBootID == "") {
			return fail()
		}
	}
	return &data, *envelope.OK, nil
}

func supportsTrafficExecution(coreType string) bool {
	return coreType == "xray" || coreType == "sing-box"
}
