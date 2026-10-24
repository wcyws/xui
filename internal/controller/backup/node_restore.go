package backup

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
)

type NodeRestoreResult struct {
	NodeID        string                             `json:"node_id"`
	Outcome       string                             `json:"outcome"`
	Source        NodeRestorePreview                 `json:"source"`
	Preparation   *command.StatePreparation          `json:"preparation"`
	Alignment     *contracttraffic.NodeRecoveryBasis `json:"alignment"`
	Contributions []traffic.ContributionIngestResult `json:"contributions"`
	Installed     *command.StateRestoreResult        `json:"installed"`
	ErrorCode     string                             `json:"error_code,omitempty"`
}

func (s *NodeRecoveryService) RestoreNode(ctx context.Context, id string, input io.Reader) (contracttask.Task, error) {
	u, err := s.stageNode(ctx, id, input)
	if err != nil {
		return contracttask.Task{}, err
	}
	payload, err := json.Marshal(NodeRestoreResult{NodeID: id, Outcome: "queued", Source: u.preview})
	if err != nil {
		return contracttask.Task{}, errors.Join(err, s.cleanupNodeUpload(ctx, id, u))
	}
	task, err := s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		task, err := s.creator.CreateTask(ctx, NodeRestoreTaskKind, &id, payload)
		if err == nil {
			s.admission.Store(task.ID, u)
		}
		return task, err
	})
	if err != nil {
		return contracttask.Task{}, errors.Join(err, s.cleanupNodeUpload(ctx, id, u))
	}
	return task, nil
}
func (s *NodeRecoveryService) HandleTask(ctx context.Context, task contracttask.Task) error {
	input, ok := s.admission.LoadAndDelete(task.ID)
	if !ok {
		return s.nodeInterrupted(ctx, task)
	}
	_, err := s.executeRestore(ctx, *task.NodeID, task.ID, input.(*nodeUpload), nil, func(result NodeRestoreResult) error {
		return s.persistNodeRestore(ctx, task.ID, result)
	})
	return err
}

// ExecuteRestore is the DD handler's synchronous entry. Every invocation must
// come from that handler's fresh in-memory admission, never a persisted Task.
// It stages and previews the same original package, then uses the original
// prepare/alignment/import execution below without enqueueing a child Task.
func (s *NodeRecoveryService) ExecuteRestore(ctx context.Context, nodeID, restoreID string, input io.Reader, save func(NodeRestoreResult) error) (NodeRestoreResult, error) {
	u, err := s.stageNode(ctx, nodeID, input)
	if err != nil {
		return NodeRestoreResult{}, err
	}
	return s.executeRestore(ctx, nodeID, restoreID, u, nil, save)
}

// ExecutePreparedRestore consumes the original preparation/alignment under a
// fresh DD admission whose import has never been attempted. A prepared Node
// receipt confirms the original candidate is retained; every advanced/unknown
// receipt stays read-only. Public node.restore admission is unchanged.
func (s *NodeRecoveryService) ExecutePreparedRestore(ctx context.Context, nodeID, restoreID string, input io.Reader, original NodeRestoreResult, save func(NodeRestoreResult) error) (NodeRestoreResult, error) {
	prep, basis := original.Preparation, original.Alignment
	if prep == nil || basis == nil || original.Installed != nil || original.NodeID != nodeID || original.Source.TargetNodeID != nodeID || prep.RestoreID != restoreID || prep.NodeID != nodeID || prep.PackageSHA256 != original.Source.PackageSHA256 || basis.RestoreID != restoreID || basis.NodeID != nodeID || basis.PackageSHA256 != prep.PackageSHA256 {
		return original, errors.New("original Node preparation/alignment association is unavailable")
	}
	receipt, err := s.ReadRestoreReceipt(ctx, nodeID, restoreID, prep.PackageSHA256)
	if err != nil {
		return original, err
	}
	if receipt.Outcome != "prepared" || receipt.Phase != "alignment" || !receipt.AgentStopped || !receipt.HandlersDrained || !receipt.OwnerDrained || !receipt.DatabaseClosed || receipt.DatabaseInstalled || receipt.AlignmentInstalled || receipt.EnforcementComplete {
		return original, errors.New("original Node restore is not confirmed prepared before its first import")
	}
	u, err := s.stageNode(ctx, nodeID, input)
	if err != nil {
		return original, err
	}
	if u.preview.PackageSHA256 != prep.PackageSHA256 {
		return original, errors.Join(errors.New("original prepared Node package differs"), s.cleanupNodeUpload(ctx, nodeID, u))
	}
	return s.executeRestore(ctx, nodeID, restoreID, u, &original, save)
}

func (s *NodeRecoveryService) executeRestore(ctx context.Context, nodeID, restoreID string, u *nodeUpload, prepared *NodeRestoreResult, save func(NodeRestoreResult) error) (NodeRestoreResult, error) {
	// Once accepted, original inputs and failure material remain private and
	// retained. No later Task payload can reconstruct this destructive admission.
	result := NodeRestoreResult{NodeID: nodeID, Outcome: "preparing", Source: u.preview, Contributions: []traffic.ContributionIngestResult{}}
	if prepared != nil {
		result = *prepared
		result.Outcome, result.ErrorCode = "alignment", ""
	}
	persist := func() error { return save(result) }
	if err := persist(); err != nil {
		return result, err
	}
	err := s.poller.WithRecovery(ctx, func() error {
		if err := s.verifyMembers(ctx, result.NodeID, u.pack.Manifest.Members, u.pack.Manifest.Services); err != nil {
			result.Outcome = "failed"
			result.ErrorCode = "node.restore_identity_changed"
			return err
		}
		if prepared == nil {
			// Current SSH/Agent observations are useful when available, but a genuine
			// disaster is not refused merely because the old Agent/DB cannot be read.
			observation, readErr := telemetry.ReadNodeSnapshot(ctx, s.ssh, result.NodeID)
			if readErr == nil && observation.Traffic.Error == nil {
				if observation.Traffic.Value.NodeID != result.NodeID {
					return errors.New("current Node identity differs")
				}
				booked, err := s.ledger.IngestClientContributions(ctx, observation.Traffic.Value)
				if err != nil {
					return err
				}
				result.Contributions = append(result.Contributions, booked)
			}
			var prep command.StatePreparation
			cmd := "xnode state prepare --json --id " + nodeShellQuote(restoreID) + " --file " + nodeShellQuote(u.remotePath)
			output, runErr := s.ssh.RunStream(ctx, result.NodeID, cmd, func(sshtransport.Stream, []byte) error { return nil })
			parseErr := decodeNodeState(output.Stdout, &prep)
			if runErr != nil || output.ExitCode != 0 || parseErr != nil {
				result.Outcome = "unknown"
				result.ErrorCode = "node.restore_prepare_unknown"
				return errors.Join(runErr, parseErr, errors.New("Node preparation not confirmed"))
			}
			if prep.RestoreID != restoreID || prep.NodeID != result.NodeID || prep.PackageSHA256 != u.preview.PackageSHA256 {
				return errors.New("Node preparation association differs")
			}
			result.Preparation = &prep
			result.Outcome = "alignment"
			if err := persist(); err != nil {
				return err
			}
			for _, snapshot := range []contracttraffic.TrafficContributionSnapshot{prep.Package, prep.Start} {
				if snapshot.NodeID != result.NodeID {
					return errors.New("Node recovery snapshot identity differs")
				}
				booked, err := s.ledger.IngestClientContributions(ctx, snapshot)
				if err != nil {
					return err
				}
				result.Contributions = append(result.Contributions, booked)
			}
			if prep.Current != nil {
				booked, err := s.ledger.IngestClientContributions(ctx, *prep.Current)
				if err != nil {
					return err
				}
				result.Contributions = append(result.Contributions, booked)
			}
			basis, err := s.ledger.PrepareNodeRestoreBasis(ctx, restoreID, prep.PackageSHA256, prep.Start)
			if err != nil {
				return err
			}
			result.Alignment = &basis
		}
		// A continuation retains the original booked contributions and exact
		// basis (including EstablishedAt); it never prepares or ingests again.
		prep, basis := *result.Preparation, *result.Alignment
		if err := s.verifyMembers(ctx, result.NodeID, u.pack.Manifest.Members, u.pack.Manifest.Services); err != nil {
			return err
		}
		plan := command.StateImportPlan{RestoreID: restoreID, NodeID: result.NodeID, PackageSHA256: prep.PackageSHA256, Basis: basis, Eligibilities: []policy.ReceivedEligibility{}}
		seen := map[string]bool{}
		for _, member := range u.pack.Manifest.Members {
			if seen[member.ClientID] {
				continue
			}
			seen[member.ClientID] = true
			value, err := s.eligibility.GetClientEligibility(ctx, member.ClientID, time.Now())
			if err != nil {
				return err
			}
			eligibility := policy.ClientEligibility{ClientID: value.ClientID, Eligible: value.Eligible, Reason: string(value.Reason), ExpiresAt: value.ExpiresAt}
			plan.Eligibilities = append(plan.Eligibilities, policy.ReceivedEligibility{ClientID: member.ClientID, PolicyID: policy.EligibilityContentID(eligibility), Eligible: eligibility.Eligible, Reason: eligibility.Reason, ExpiresAt: eligibility.ExpiresAt})
		}
		localPlan := filepath.Join(u.directory, "plan.json")
		raw, err := json.Marshal(plan)
		if err != nil {
			return err
		}
		if err := os.WriteFile(localPlan, raw, 0600); err != nil {
			return err
		}
		remotePlan := filepath.Join(filepath.Dir(u.remotePath), "plan.json")
		if _, err := s.ssh.Upload(ctx, result.NodeID, localPlan, remotePlan); err != nil {
			return err
		}
		result.Outcome = "installing"
		if err := persist(); err != nil {
			return err
		}
		output, runErr := s.ssh.RunStream(ctx, result.NodeID, "xnode state import --json < "+nodeShellQuote(remotePlan), func(sshtransport.Stream, []byte) error { return nil })
		var installed command.StateRestoreResult
		parseErr := decodeNodeState(output.Stdout, &installed)
		if parseErr != nil || runErr != nil || output.ExitCode != 0 {
			// A single bounded read of the original ID can settle a lost response.
			// There is no import retry, including after a process interruption.
			observeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if err := s.run(observeCtx, result.NodeID, "xnode state status --json --id "+nodeShellQuote(restoreID), &installed); err != nil {
				result.Outcome = "unknown"
				result.ErrorCode = "node.restore_result_unknown"
				return errors.Join(runErr, parseErr, err)
			}
		}
		if installed.RestoreID != restoreID || installed.NodeID != result.NodeID || installed.PackageSHA256 != prep.PackageSHA256 {
			return errors.New("Node restore result association differs")
		}
		result.Installed = &installed
		result.Outcome = installed.Outcome
		if installed.Outcome != "complete" || !installed.DatabaseInstalled || !installed.AlignmentInstalled || !installed.EnforcementComplete {
			result.ErrorCode = "node.restore_partial"
			return errors.New("Node restore did not complete")
		}
		result.Outcome = "complete"
		return nil
	})
	if err != nil && result.ErrorCode == "" {
		result.ErrorCode = "node.restore_failed"
		if result.Preparation != nil {
			result.Outcome = "partial"
		} else if result.Outcome != "failed" {
			result.Outcome = "unknown"
		}
	}
	return result, errors.Join(err, persist())
}
func (s *NodeRecoveryService) persistNodeRestore(ctx context.Context, id string, result NodeRestoreResult) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	persist, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	progress := 0
	if result.Outcome == "complete" {
		progress = 100
	}
	return s.store.UpdatePayload(persist, id, raw, result.Outcome, progress)
}
func (s *NodeRecoveryService) ReadNodeRestore(ctx context.Context, nodeID, taskID string) (command.StateRestoreResult, error) {
	task, err := s.store.Get(ctx, taskID)
	if err != nil {
		return command.StateRestoreResult{}, err
	}
	if task.Kind != NodeRestoreTaskKind || task.NodeID == nil || *task.NodeID != nodeID {
		return command.StateRestoreResult{}, errors.New("Node restore Task association differs")
	}
	var original NodeRestoreResult
	if err := json.Unmarshal(task.Payload, &original); err != nil {
		return command.StateRestoreResult{}, err
	}
	return s.ReadRestoreReceipt(ctx, nodeID, taskID, original.Source.PackageSHA256)
}

// ReadRestoreReceipt observes the exact DD-associated original operation. It
// never prepares or imports state, and the expected package remains explicit.
func (s *NodeRecoveryService) ReadRestoreReceipt(ctx context.Context, nodeID, restoreID, packageSHA256 string) (command.StateRestoreResult, error) {
	var receipt command.StateRestoreResult
	err := s.run(ctx, nodeID, "xnode state status --json --id "+nodeShellQuote(restoreID), &receipt)
	if err == nil && (receipt.RestoreID != restoreID || receipt.NodeID != nodeID || receipt.PackageSHA256 != packageSHA256) {
		err = errors.New("Node restore result association differs")
	}
	return receipt, err
}
