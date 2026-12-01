package traffic

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

type EligibilityNodeReader interface {
	ListClientNodes(context.Context, string) ([]ClientNodeView, error)
}
type EligibilityRunner interface {
	Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
}
type PerNodeEnforcementResult struct {
	NodeID         string                      `json:"node_id"`
	Received       *policy.EligibilityResponse `json:"received"`
	TransportError string                      `json:"transport_error,omitempty"`
}
type ClientEligibilitySyncResult struct {
	ClientID     string                     `json:"client_id"`
	PolicyID     string                     `json:"policy_id"`
	Nodes        []PerNodeEnforcementResult `json:"nodes"`
	FailurePhase string                     `json:"failure_phase,omitempty"`
}
type EligibilitySynchronizer struct {
	eligibility ClientEligibilityReader
	nodes       EligibilityNodeReader
	runner      EligibilityRunner
	recorder    ClientSyncRecorder
}

func NewEligibilitySynchronizer(eligibility ClientEligibilityReader, nodes EligibilityNodeReader, runner EligibilityRunner) *EligibilitySynchronizer {
	return &EligibilitySynchronizer{eligibility: eligibility, nodes: nodes, runner: runner}
}

// NewRecordedEligibilitySynchronizer binds the recorder owned by this caller's DB.
func NewRecordedEligibilitySynchronizer(e ClientEligibilityReader, n EligibilityNodeReader, r EligibilityRunner, recorder ClientSyncRecorder) *EligibilitySynchronizer {
	s := NewEligibilitySynchronizer(e, n, r)
	s.recorder = recorder
	return s
}

type eligibilitySyncError struct{ cause error }

func (e *eligibilitySyncError) Error() string { return "client eligibility synchronization failed" }
func (e *eligibilitySyncError) Unwrap() error { return e.cause }

func (s *EligibilitySynchronizer) SyncClientEligibility(ctx context.Context, clientID string) (result ClientEligibilitySyncResult, syncErr error) {
	result = ClientEligibilitySyncResult{ClientID: clientID, Nodes: []PerNodeEnforcementResult{}}
	var attempt *ClientSyncAttempt
	register := func(e *policy.ReceivedEligibility, targets []string) {
		if s.recorder == nil {
			return
		}
		var token [16]byte
		if _, err := rand.Read(token[:]); err != nil {
			slog.ErrorContext(ctx, "CONTROLLER_CLIENT_SYNC_RECORD", "client_id", clientID, "phase", "begin", "code", "traffic.client_sync_begin_failed", "cause", err)
			return
		}
		a := ClientSyncAttempt{AttemptID: hex.EncodeToString(token[:]), AttemptedAt: time.Now().UTC(), Eligibility: e, TargetNodeIDs: targets}
		if err := s.recorder.BeginClientSync(ctx, clientID, a); err != nil {
			slog.ErrorContext(ctx, "CONTROLLER_CLIENT_SYNC_RECORD", "client_id", clientID, "phase", "begin", "code", "traffic.client_sync_begin_failed", "cause", err)
			return
		}
		attempt = &a
	}
	defer func() {
		if attempt == nil {
			return
		}
		attempt.Sync = &result
		at := time.Now().UTC()
		attempt.SyncRecordedAt = &at
		if syncErr != nil {
			attempt.SyncError = &PolicySyncError{Code: "traffic.policy_sync_failed", Message: "policy synchronization failed"}
		}
		finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := s.recorder.FinishClientSync(finish, clientID, *attempt); err != nil {
			slog.ErrorContext(ctx, "CONTROLLER_CLIENT_SYNC_RECORD", "client_id", clientID, "phase", "finish", "code", "traffic.client_sync_finish_failed", "cause", err)
		}
	}()
	eligible, err := s.eligibility.GetClientEligibility(ctx, clientID, time.Now())
	if err != nil {
		result.FailurePhase = "eligibility"
		register(nil, nil)
		return result, &eligibilitySyncError{err}
	}
	value := policy.ClientEligibility{ClientID: eligible.ClientID, Eligible: eligible.Eligible, Reason: string(eligible.Reason), ExpiresAt: eligible.ExpiresAt}
	if value.ExpiresAt != nil {
		utc := value.ExpiresAt.UTC()
		value.ExpiresAt = &utc
	}
	result.PolicyID = policy.EligibilityContentID(value)
	input := &policy.ReceivedEligibility{ClientID: clientID, PolicyID: result.PolicyID, Eligible: value.Eligible, Reason: value.Reason, ExpiresAt: value.ExpiresAt}
	nodes, err := s.nodes.ListClientNodes(ctx, clientID)
	if err != nil {
		result.FailurePhase = "bindings"
		register(input, nil)
		return result, &eligibilitySyncError{err}
	}
	register(input, clientSyncTargets(nodes))
	seen := map[string]bool{}
	var failures []error
	for _, candidate := range nodes {
		nodeID := candidate.Binding.NodeID
		if seen[nodeID] {
			continue
		}
		seen[nodeID] = true
		request := policy.EligibilityRequest{NodeID: nodeID, ReceivedEligibility: policy.ReceivedEligibility{ClientID: clientID, PolicyID: result.PolicyID, Eligible: value.Eligible, Reason: value.Reason, ExpiresAt: value.ExpiresAt}}
		stdin, err := json.Marshal(request)
		if err != nil {
			return result, &eligibilitySyncError{err}
		}
		output, runErr := s.runner.Run(ctx, nodeID, "xnode traffic eligibility apply --json", stdin)
		received, ok, parseErr := parseEligibilityReceipt(output.Stdout, request)
		target := PerNodeEnforcementResult{NodeID: nodeID, Received: received}
		if parseErr != nil {
			target.TransportError = "eligibility.protocol_failed"
			failures = append(failures, parseErr)
		}
		if runErr != nil || output.ExitCode != 0 {
			target.TransportError = "eligibility.transport_failed"
			failures = append(failures, runErr, errors.New("eligibility command did not exit successfully"))
		}
		if parseErr == nil && !ok {
			failures = append(failures, errors.New("Node reported eligibility execution failure"))
		}
		result.Nodes = append(result.Nodes, target)
	}
	if err := errors.Join(failures...); err != nil {
		result.FailurePhase = "synchronize"
		return result, &eligibilitySyncError{err}
	}
	return result, nil
}

func parseEligibilityReceipt(raw []byte, request policy.EligibilityRequest) (*policy.EligibilityResponse, bool, error) {
	fail := func() (*policy.EligibilityResponse, bool, error) {
		return nil, false, errors.New("invalid or unassociated eligibility receipt")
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
	if err := json.Unmarshal(envelope.Data, &fields); err != nil || len(fields) != 9 {
		return fail()
	}
	for _, key := range []string{"node_id", "client_id", "policy_id", "saved", "applicability", "execution", "enforcement", "recovery", "failure_phase"} {
		v, found := fields[key]
		if !found || key != "enforcement" && key != "recovery" && bytes.Equal(v, []byte("null")) {
			return fail()
		}
	}
	var data policy.EligibilityResponse
	if err := strictEligibilityJSON(envelope.Data, &data); err != nil {
		return fail()
	}
	if data.NodeID != request.NodeID || data.ClientID != request.ClientID || data.PolicyID != request.PolicyID {
		return fail()
	}
	if data.Applicability != "applicable" && data.Applicability != "not_applicable" && data.Applicability != "unknown" {
		return fail()
	}
	switch data.Execution {
	case "complete", "not_applicable", "unavailable", "partial", "error":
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
		case "not_applicable":
			if data.Applicability != "not_applicable" || data.Enforcement != nil {
				return fail()
			}
		default:
			return fail()
		}
	} else if data.Execution == "complete" || data.Execution == "not_applicable" {
		return fail()
	}
	return &data, *envelope.OK, nil
}
func strictEligibilityJSON(raw []byte, dst any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	// json.Unmarshal rejects trailing values while preserving the strict decode.
	if !json.Valid(raw) {
		return fmt.Errorf("invalid single JSON value")
	}
	return nil
}
