package dd

import (
	"context"
	"encoding/json"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/bootstrap"
)

// PasswordPolicySource projects the most recent successful DD from the same
// Controller's task history. Reading it never reopens a DD execution admission.
func (s *Service) PasswordPolicySource(ctx context.Context, nodeID string) (*bootstrap.DDRecoverySource, error) {
	history, err := s.store.List(ctx, contracttask.TaskFilter{NodeID: nodeID, Kind: TaskKind})
	if err != nil {
		return nil, err
	}
	var latest *contracttask.Task
	byID := make(map[string]*contracttask.Task, len(history))
	for i := range history {
		t := &history[i]
		byID[t.ID] = t
		if t.Status == contracttask.StatusSuccess && (latest == nil || t.CreatedAt.After(latest.CreatedAt)) {
			latest = t
		}
	}
	if latest == nil {
		return nil, nil
	}
	var r Result
	if err := json.Unmarshal(latest.Payload, &r); err != nil {
		return nil, err
	}
	if r.NodeID != nodeID || r.Target.NodeID != nodeID || r.Outcome != "complete" || r.Phase != "complete" || r.WithoutBackup ||
		r.RootTaskID == "" || r.Attempts.Bootstrap.ID != r.RootTaskID || r.InstallationID == "" ||
		r.FinalSystem == nil || r.FinalSystem.NodeID != nodeID || r.FinalSystem.InstallationID != r.InstallationID ||
		!r.Attempts.Restore.Completed || r.Attempts.Restore.ID != r.RootTaskID || r.Restore == nil || r.Restore.NodeID != nodeID ||
		r.Restore.Installed == nil || r.Restore.Installed.RestoreID != r.RootTaskID ||
		r.Restore.Installed.NodeID != nodeID || r.Restore.Installed.Outcome != "complete" || r.Verification == nil || r.Verification.RequestID == "" {
		return nil, nil
	}
	// Every explicit resume references the previous failed Task, including
	// verify-only resumes after the management installation already completed.
	current, prev := latest, r.PreviousTaskID
	for current.ID != r.RootTaskID {
		parent := byID[prev]
		if parent == nil || parent.Status != contracttask.StatusFailed {
			return nil, nil
		}
		delete(byID, prev)
		var old Result
		if err := json.Unmarshal(parent.Payload, &old); err != nil {
			return nil, err
		}
		if old.RootTaskID != r.RootTaskID || old.NodeID != nodeID || old.InstallationID != r.InstallationID || old.Management.PlanID != r.Management.PlanID {
			return nil, nil
		}
		current, prev = parent, old.PreviousTaskID
	}
	if prev != "" {
		return nil, nil
	}
	step, management := r.Attempts.Bootstrap, r.Bootstrap
	if c := r.BootstrapContinuation; c != nil {
		step, management = c.Attempt, c.Result
	}
	if c := r.ManagementConfirmation; c != nil {
		step, management = c.Attempt, c.Result
	}
	if !step.Completed || step.ID == "" || management == nil || management.PlanID == "" ||
		management.NodeID != nodeID || management.Outcome != "managed" || management.Receipt == nil || management.Receipt.NodeID != nodeID || management.Receipt.Outcome != "managed" {
		return nil, nil
	}
	return &bootstrap.DDRecoverySource{
		Task: *latest, Management: management,
		Endpoint: r.Target.Endpoint, CredentialID: r.Target.CredentialID,
		Installation: bootstrap.DDInstallation{
			RootTaskID: r.RootTaskID, PreviousTaskID: r.PreviousTaskID, AttemptTaskID: step.ID,
			InstallationMarker: bootstrap.InstallationMarker{NodeID: nodeID, TaskID: r.Attempts.Bootstrap.ID, PlanID: management.PlanID},
		},
	}, nil
}
