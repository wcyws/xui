package certificates

import (
	"context"
	"encoding/json"
	"errors"
	"golang.org/x/crypto/ssh"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/node/cert"
)

const IssueTaskKind = "certificate.issue"
const RenewTaskKind = "certificate.renew"

type TaskStore interface {
	List(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error)
	UpdatePayload(context.Context, string, json.RawMessage, string, int) error
	UpdateStatus(context.Context, string, contracttask.Status, string, int) (contracttask.Task, error)
}
type TaskResult struct {
	NodeID    string                `json:"node_id"`
	ProfileID string                `json:"profile_id"`
	Outcome   string                `json:"outcome"`
	Phase     string                `json:"phase"`
	ErrorCode string                `json:"error_code,omitempty"`
	Policy    *cert.PolicyReceipt   `json:"policy"`
	Operation *cert.OperationResult `json:"operation"`
}
type admission struct {
	policy    cert.Policy
	operation string
}

func (s *Service) IssueCertificateNow(ctx context.Context, nodeID, profileID string) (contracttask.Task, error) {
	return s.enqueue(ctx, nodeID, profileID, "issue")
}
func (s *Service) RenewCertificateNow(ctx context.Context, nodeID, profileID string) (contracttask.Task, error) {
	return s.enqueue(ctx, nodeID, profileID, "renew")
}
func (s *Service) enqueue(ctx context.Context, nodeID, profileID, operation string) (contracttask.Task, error) {
	policy, err := s.freeze(ctx, nodeID, profileID)
	if err != nil {
		return contracttask.Task{}, err
	}
	kind := IssueTaskKind
	if operation == "renew" {
		kind = RenewTaskKind
	}
	encoded, _ := json.Marshal(TaskResult{NodeID: nodeID, ProfileID: profileID, Outcome: "queued", Phase: "prepared"})
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		task, err := s.creator.CreateTask(ctx, kind, &nodeID, encoded)
		if err == nil {
			s.pending.Store(task.ID, admission{policy: policy, operation: operation})
		}
		return task, err
	})
}
func (s *Service) HandleTask(ctx context.Context, task contracttask.Task) error {
	value, ok := s.pending.LoadAndDelete(task.ID)
	if !ok {
		return errors.New("certificate admission unavailable")
	}
	input := value.(admission)
	p := input.policy
	out := TaskResult{NodeID: p.NodeID, ProfileID: p.ProfileID, Outcome: "running", Phase: "policy"}
	jobCtx, cancel := context.WithTimeout(ctx, 21*time.Minute)
	defer cancel()
	if input.operation == "issue" {
		if err := s.persistTask(ctx, task.ID, out); err != nil {
			return err
		}
		raw, _ := json.Marshal(p)
		var receipt cert.PolicyReceipt
		known, err := s.runCommand(jobCtx, p.NodeID, "xnode cert policy apply --json", raw, &receipt)
		if receipt.ProfileID == p.ProfileID && receipt.NodeID == p.NodeID {
			out.Policy = &receipt
		}
		if err != nil || !receipt.Received || out.Policy == nil {
			out.Outcome = "failed"
			if !known {
				out.Outcome = "unknown"
			}
			out.ErrorCode = "certificate.policy_failed"
			if err == nil {
				err = errors.New("certificate policy receipt mismatch")
			}
			return errors.Join(err, s.persistTask(ctx, task.ID, out))
		}
	}
	out.Phase = input.operation
	if err := s.persistTask(ctx, task.ID, out); err != nil {
		return err
	}
	var raw []byte
	if input.operation == "issue" {
		raw, _ = json.Marshal(cert.ProfileRequest{ProfileID: p.ProfileID})
	} else {
		force := true
		raw, _ = json.Marshal(cert.RenewRequest{ProfileID: p.ProfileID, Force: &force})
	}
	var result cert.OperationResult
	known, err := s.runCommand(jobCtx, p.NodeID, "xnode cert "+input.operation+" --json", raw, &result)
	if result.ProfileID == p.ProfileID && result.NodeID == p.NodeID {
		out.Operation = &result
	} else {
		known = false
		if err == nil {
			err = errors.New("certificate operation receipt mismatch")
		}
	}
	if err != nil {
		out.Outcome = "failed"
		if !known {
			out.Outcome = "unknown"
		}
		out.ErrorCode = "certificate.operation_failed"
	} else {
		out.Outcome = result.Outcome
		if result.Outcome != "success" && result.Outcome != "skipped" {
			err = errors.New("certificate operation was not completed")
		}
	}
	return errors.Join(err, s.persistTask(ctx, task.ID, out))
}

// runCommand separates a truthful failed Node response from a lost or invalid
// receipt. Raw stdout/stderr and Node error strings are never persisted.
func (s *Service) runCommand(ctx context.Context, nodeID, name string, input []byte, output any) (bool, error) {
	run, runErr := s.transport.Run(ctx, nodeID, name, input)
	var exitError *ssh.ExitError
	if runErr != nil && (ctx.Err() != nil || !errors.As(runErr, &exitError)) {
		return false, &commandFailure{cause: runErr}
	}
	var response struct {
		Type      string          `json:"type"`
		RequestID string          `json:"request_id"`
		OK        *bool           `json:"ok"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(run.Stdout, &response); err != nil || response.Type != command.ResponseType || response.OK == nil || response.RequestID == "" {
		return false, errors.New("certificate response invalid")
	}
	if len(response.Data) == 0 || string(response.Data) == "null" || json.Unmarshal(response.Data, output) != nil {
		return false, errors.New("certificate response data unavailable")
	}
	if !*response.OK {
		if runErr != nil {
			return true, errors.Join(errors.New("certificate Node operation failed"), &commandFailure{cause: runErr})
		}
		return true, errors.New("certificate Node operation failed")
	}
	if run.ExitCode != 0 {
		return false, errors.New("certificate response exit mismatch")
	}
	return true, nil
}

// Preserve the transport cause for callers without exposing its raw text in
// the Dispatcher log or the Task's public result.
type commandFailure struct{ cause error }

func (e *commandFailure) Error() string { return "certificate SSH receipt unavailable" }
func (e *commandFailure) Unwrap() error { return e.cause }
func (s *Service) persistTask(ctx context.Context, id string, out TaskResult) error {
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	raw, err := json.Marshal(out)
	if err != nil {
		return err
	}
	progress := 0
	if out.Outcome == "success" {
		progress = 100
	}
	return s.store.UpdatePayload(persistCtx, id, raw, out.Phase, progress)
}
func (s *Service) RecoverInterrupted(ctx context.Context) error {
	for _, kind := range []string{IssueTaskKind, RenewTaskKind} {
		tasks, err := s.store.List(ctx, contracttask.TaskFilter{Kind: kind})
		if err != nil {
			return err
		}
		for _, task := range tasks {
			if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
				continue
			}
			var out TaskResult
			if err := json.Unmarshal(task.Payload, &out); err != nil {
				return err
			}
			out.Outcome, out.Phase, out.ErrorCode = "unknown", "process_interrupted", "certificate.process_interrupted"
			if err := s.persistTask(ctx, task.ID, out); err != nil {
				return err
			}
			if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "unknown", task.Progress); err != nil {
				return err
			}
		}
	}
	return nil
}
