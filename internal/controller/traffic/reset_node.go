package traffic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	contract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/tasks"
)

const NodeResetTaskKind = "node.traffic.reset"

type NodeResetResult struct {
	NodeID         string                      `json:"node_id"`
	Outcome        string                      `json:"outcome"`
	Received       *contract.NodeResetResponse `json:"received"`
	TransportError string                      `json:"transport_error,omitempty"`
}
type NodeResetService struct {
	nodes      PolicyNodeReader
	runner     EligibilityRunner
	creator    *tasks.TaskCreator
	store      ClientResetTaskStore
	dispatcher *tasks.Dispatcher
	admission  sync.Map
}

func NewNodeResetService(nodes PolicyNodeReader, runner EligibilityRunner, creator *tasks.TaskCreator, store ClientResetTaskStore, dispatcher *tasks.Dispatcher) *NodeResetService {
	return &NodeResetService{nodes: nodes, runner: runner, creator: creator, store: store, dispatcher: dispatcher}
}
func (s *NodeResetService) ResetNodeTraffic(ctx context.Context, id string) (contracttask.Task, error) {
	if s == nil || s.nodes == nil || s.runner == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "Node reset runtime is unavailable")
	}
	if _, err := s.nodes.Get(ctx, id); err != nil {
		return contracttask.Task{}, err
	}
	payload, err := json.Marshal(NodeResetResult{NodeID: id, Outcome: "queued"})
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		accepted, err := s.creator.CreateTask(ctx, NodeResetTaskKind, &id, payload)
		if err == nil {
			s.admission.Store(accepted.ID, id)
		}
		return accepted, err
	})
}
func (s *NodeResetService) HandleTask(ctx context.Context, task contracttask.Task) error {
	value, ok := s.admission.LoadAndDelete(task.ID)
	if !ok {
		var result NodeResetResult
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			return err
		}
		result.Outcome = "unknown"
		return errors.Join(errors.New("Node reset input unavailable"), s.persistNodeReset(ctx, task.ID, result))
	}
	result := NodeResetResult{NodeID: value.(string), Outcome: "resetting"}
	fail := func(outcome string, cause error) error {
		result.Outcome = outcome
		return errors.Join(cause, s.persistNodeReset(ctx, task.ID, result))
	}
	if err := ctx.Err(); err != nil {
		return fail("cancelled", err)
	}
	if _, err := s.nodes.Get(ctx, result.NodeID); err != nil {
		if ctx.Err() != nil {
			return fail("cancelled", err)
		}
		return fail("reset_failed", err)
	}
	if err := s.persistNodeReset(ctx, task.ID, result); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return fail("cancelled", err)
	}
	stdin, err := json.Marshal(contract.NodeResetRequest{NodeID: result.NodeID})
	if err != nil {
		return err
	}
	output, runErr := s.runner.Run(ctx, result.NodeID, "xnode traffic reset --json", stdin)
	received, success, parseErr := parseNodeResetReceipt(output.Stdout, result.NodeID)
	result.Received = received
	if parseErr != nil {
		result.TransportError = "traffic.reset_protocol_failed"
	}
	if runErr != nil || output.ExitCode != 0 {
		result.TransportError = "traffic.reset_transport_failed"
	}
	if received == nil {
		return fail("unknown", errors.Join(runErr, parseErr, errors.New("Node reset receipt unavailable")))
	}
	if runErr != nil || output.ExitCode != 0 || !success {
		outcome := "reset_failed"
		if received.ResetCommitted == nil {
			outcome = "unknown"
		} else if *received.ResetCommitted {
			outcome = "enforcement_failed"
		}
		return fail(outcome, errors.Join(runErr, errors.New("Node traffic reset failed")))
	}
	result.Outcome = "completed"
	return s.persistNodeReset(ctx, task.ID, result)
}
func (s *NodeResetService) persistNodeReset(ctx context.Context, id string, result NodeResetResult) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.store.UpdatePayload(persistCtx, id, raw, result.Outcome, 0)
}
func (s *NodeResetService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: NodeResetTaskKind})
	if err != nil {
		return err
	}
	for _, task := range previous {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		var result NodeResetResult
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			return err
		}
		result.Outcome = "unknown"
		if err := s.persistNodeReset(ctx, task.ID, result); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}

func parseNodeResetReceipt(raw []byte, nodeID string) (*contract.NodeResetResponse, bool, error) {
	fail := func() (*contract.NodeResetResponse, bool, error) {
		return nil, false, errors.New("invalid or unassociated Node reset receipt")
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
	if envelope.Type == nil || *envelope.Type != command.ResponseType || envelope.RequestID == nil || !strings.HasPrefix(*envelope.RequestID, "xnode-") || envelope.OK == nil {
		return fail()
	}
	if *envelope.OK && envelope.Error != nil || !*envelope.OK && (envelope.Error == nil || envelope.Error.Code == "") {
		return fail()
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(envelope.Data, &fields); err != nil || len(fields) != 8 {
		return fail()
	}
	for _, key := range []string{"node_id", "reset_committed", "reset_epoch", "node_cycle_usage", "execution", "enforcement", "recovery", "failure_phase"} {
		v, found := fields[key]
		if !found || (key == "node_id" || key == "execution" || key == "failure_phase") && bytes.Equal(v, []byte("null")) {
			return fail()
		}
	}
	var data contract.NodeResetResponse
	if err := strictEligibilityJSON(envelope.Data, &data); err != nil {
		return fail()
	}
	if data.NodeID != nodeID {
		return fail()
	}
	committed := data.ResetCommitted != nil && *data.ResetCommitted
	if committed {
		if data.ResetEpoch == nil || data.ResetEpoch.IsZero() || data.ResetEpoch.Format(time.RFC3339Nano) != data.ResetEpoch.UTC().Format(time.RFC3339Nano) || data.NodeCycleUsage == nil || *data.NodeCycleUsage != 0 {
			return fail()
		}
	} else if data.ResetEpoch != nil || data.NodeCycleUsage != nil || data.Enforcement != nil || data.Recovery != nil {
		return fail()
	}
	validReport := func(r *trafficpolicy.EligibilityEnforcement) bool {
		return r == nil || r.NodeID == nodeID && r.RevisionID != "" && supportsTrafficExecution(r.CoreType) && (!r.Complete || r.CoreBootID != "")
	}
	if !validReport(data.Enforcement) {
		return fail()
	}
	if r := data.Recovery; r != nil {
		if !validReport(r.Enforcement) || r.Restored && (r.Enforcement == nil || !r.Enforcement.Complete || r.FailurePhase != "") {
			return fail()
		}
	}
	switch data.Execution {
	case "not_started":
		if data.ResetCommitted == nil || *data.ResetCommitted {
			return fail()
		}
	case "complete":
		if !committed || data.Enforcement == nil || !data.Enforcement.Complete {
			return fail()
		}
	case "unavailable":
		if !committed || data.Enforcement != nil || data.Recovery != nil {
			return fail()
		}
	case "partial":
		if !committed || data.Enforcement == nil && data.Recovery == nil {
			return fail()
		}
	case "error":
	default:
		return fail()
	}
	if *envelope.OK {
		if data.Execution != "complete" || data.FailurePhase != "" {
			return fail()
		}
	} else if data.Execution == "complete" || data.FailurePhase == "" {
		return fail()
	}
	return &data, *envelope.OK, nil
}
