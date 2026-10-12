package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/tasks"
)

const NodeRebootTaskKind = "node.reboot"
const nodeRebootCommand = "LC_ALL=C SYSTEMCTL_SKIP_AUTO_KEXEC=1 SYSTEMCTL_SKIP_AUTO_SOFT_REBOOT=1 systemctl --no-ask-password --check-inhibitors=yes reboot"
const nodeBootIDCommand = "cat /proc/sys/kernel/random/boot_id"
const rebootPrepareTimeout = 30 * time.Second
const rebootCommandTimeout = 30 * time.Second
const rebootRecoveryTimeout = 300 * time.Second
const rebootProbeTimeout = 5 * time.Second
const rebootProbeInterval = 2 * time.Second

var rebootBootID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type RebootConnectionCloser interface {
	CloseConnection(string) error
}

// RebootSystemInfo maps the existing complete C25-F01 observation into the
// domain-owned Task payload. It is not another system information provider.
type RebootSystemInfo struct {
	OS        string              `json:"os"`
	OSVersion string              `json:"os_version"`
	Kernel    string              `json:"kernel"`
	Arch      string              `json:"arch"`
	Packages  []RebootPackageInfo `json:"packages"`
	Services  []RebootServiceInfo `json:"services"`
}

type RebootPackageInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type RebootServiceInfo struct {
	Unit   string `json:"unit"`
	Load   string `json:"load"`
	Active string `json:"active"`
	Sub    string `json:"sub"`
}

type RebootObservation struct {
	BootID     string            `json:"boot_id"`
	ObservedAt time.Time         `json:"observed_at"`
	SystemInfo *RebootSystemInfo `json:"system_info"`
}

// NodeRebootResult keeps command exit evidence separate from new-boot proof.
type NodeRebootResult struct {
	NodeID         string             `json:"node_id"`
	Outcome        string             `json:"outcome"`
	Stage          string             `json:"stage"`
	CommandOutcome string             `json:"command_outcome"`
	ExitCode       *int               `json:"exit_code"`
	Before         *RebootObservation `json:"before"`
	After          *RebootObservation `json:"after"`
	ErrorCode      string             `json:"error_code,omitempty"`
}

type NodeRebootService struct {
	nodes      AptNodeReader
	reader     CommandRunner
	runner     AptStreamRunner
	closer     RebootConnectionCloser
	info       *SystemInfoReader
	creator    *tasks.TaskCreator
	store      AptTaskStore
	dispatcher *tasks.Dispatcher
	admission  sync.Map
}

func NewNodeRebootService(nodes AptNodeReader, reader CommandRunner, runner AptStreamRunner, closer RebootConnectionCloser, info *SystemInfoReader, creator *tasks.TaskCreator, store AptTaskStore, dispatcher *tasks.Dispatcher) *NodeRebootService {
	return &NodeRebootService{nodes: nodes, reader: reader, runner: runner, closer: closer, info: info, creator: creator, store: store, dispatcher: dispatcher}
}

func (s *NodeRebootService) RebootNode(ctx context.Context, nodeID string) (contracttask.Task, error) {
	if s == nil || s.nodes == nil || s.reader == nil || s.runner == nil || s.closer == nil || s.info == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "node reboot runtime is unavailable")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return contracttask.Task{}, err
	}
	raw, err := json.Marshal(NodeRebootResult{NodeID: nodeID, Outcome: "queued", Stage: "queued", CommandOutcome: "not_started"})
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		task, err := s.creator.CreateTask(ctx, NodeRebootTaskKind, &nodeID, raw)
		if err == nil {
			s.admission.Store(task.ID, nodeID)
		}
		return task, err
	})
}

func (s *NodeRebootService) HandleTask(ctx context.Context, task contracttask.Task) error {
	node, admitted := s.admission.LoadAndDelete(task.ID)
	if !admitted {
		// Refusing execution must not rewrite recorded facts, even when the
		// caller passes an old queued Task after this Task already executed.
		return errors.New("node reboot was not accepted by this process")
	}
	result := NodeRebootResult{NodeID: node.(string), Outcome: "failed", Stage: "queued", CommandOutcome: "not_started", ErrorCode: "reboot.prepare_failed"}
	prepareCtx, cancelPrepare := context.WithTimeout(ctx, rebootPrepareTimeout)
	err := s.rebootPhase(prepareCtx, task.ID, &result, "prepare", "Reading the current boot and complete Debian system information before reboot.")
	if err == nil {
		result.Before, err = s.readBoot(prepareCtx, result.NodeID)
	}
	if err == nil {
		var info SystemInfo
		info, err = s.info.GetSystemInfo(prepareCtx, result.NodeID)
		if err == nil && (info.OS != "debian" || (info.OSVersion != "12" && info.OSVersion != "13")) {
			err = errors.New("node reboot supports Debian 12 and 13")
		}
		if err == nil {
			var end *RebootObservation
			end, err = s.readBoot(prepareCtx, result.NodeID)
			if err == nil && end.BootID != result.Before.BootID {
				err = errors.New("boot changed during reboot preparation")
			}
			if err == nil {
				result.Before.SystemInfo = rebootSystemInfo(info)
			}
		}
	}
	if err == nil {
		err = s.persistReboot(prepareCtx, task.ID, result)
	}
	cancelPrepare()
	if err != nil {
		return s.finishReboot(ctx, task.ID, result, err, nil)
	}
	if err = s.rebootPhase(ctx, task.ID, &result, "command", "Executing the standard reboot command once, respecting shutdown inhibitors and the existing boot arrangement."); err != nil {
		result.ErrorCode = "reboot.feedback_failed"
		return s.finishReboot(ctx, task.ID, result, err, err)
	}

	feedback := tasks.NewFeedback(s.store)
	output := newAptOutput(func(stream contracttask.LogStream, message string) error {
		_, err := feedback.AppendLog(ctx, task.ID, stream, contracttask.SourceNodeReboot, message)
		return err
	})
	commandCtx, cancelCommand := context.WithTimeout(ctx, rebootCommandTimeout)
	command, commandErr := s.runner.RunStream(commandCtx, result.NodeID, nodeRebootCommand, output.Write)
	recoveryCtx, cancelRecovery := context.WithTimeout(ctx, rebootRecoveryTimeout)
	defer cancelRecovery()
	result.ExitCode = actualGRUBExit(command, commandErr)
	cancelCommand()
	result.Outcome, result.CommandOutcome, result.ErrorCode = "unknown", "unknown", "reboot.exit_unknown"
	if result.ExitCode != nil {
		if *result.ExitCode == 0 {
			result.CommandOutcome, result.ErrorCode = "accepted", "reboot.recovery_unconfirmed"
		} else {
			result.Outcome, result.CommandOutcome, result.ErrorCode = "failed", "failed", "reboot.nonzero_exit"
			if commandErr == nil {
				commandErr = errors.New("standard reboot command exited with a nonzero status")
			}
		}
	}
	// The shared provider only closes the command session. Evict the exact
	// pooled Node connection before any read; the original auth/trust applies.
	closeErr := s.closer.CloseConnection(result.NodeID)
	persistCtx, cancelPersist := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	output.emit = func(stream contracttask.LogStream, message string) error {
		_, err := feedback.AppendLog(persistCtx, task.ID, stream, contracttask.SourceNodeReboot, message)
		return err
	}
	feedbackErr := errors.Join(output.Finish(), s.persistReboot(persistCtx, task.ID, result))
	if closeErr != nil && result.CommandOutcome != "failed" {
		// CloseConnection evicts before closing the detached socket. Its
		// close error cannot return that socket to the pool.
		_, logErr := feedback.AppendLog(persistCtx, task.ID, contracttask.StreamSystem, contracttask.SourceNodeReboot, "The old SSH connection was invalidated; closing its detached socket reported an error. Recovery still uses the original authentication and recorded host-key trust.")
		feedbackErr = errors.Join(feedbackErr, logErr)
	}
	cancelPersist()
	if result.CommandOutcome == "failed" {
		return s.finishReboot(ctx, task.ID, result, errors.Join(commandErr, closeErr), feedbackErr)
	}
	if ctx.Err() != nil {
		result.ErrorCode = "reboot.process_cancelled"
		return s.finishReboot(ctx, task.ID, result, context.Cause(ctx), feedbackErr)
	}

	feedbackErr = errors.Join(feedbackErr, s.rebootPhase(recoveryCtx, task.ID, &result, "recovery", "The command result is recorded. Observing for up to 300 seconds without sending another reboot; acceptance or SSH connectivity is not new-boot proof."))
	err = s.observeReboot(recoveryCtx, task.ID, &result, &feedbackErr)
	if err == nil {
		// A missing exit stays null/unknown even when independent observation
		// proves reboot. Transient read/command disconnects do not undo proof.
		result.Outcome, result.Stage, result.ErrorCode = "rebooted", "complete", ""
	} else if ctx.Err() != nil {
		result.ErrorCode = "reboot.process_cancelled"
	} else {
		result.ErrorCode = "reboot.recovery_unconfirmed"
		err = errors.Join(commandErr, closeErr, err)
	}
	return s.finishReboot(ctx, task.ID, result, err, feedbackErr)
}

func (s *NodeRebootService) readBoot(ctx context.Context, nodeID string) (*RebootObservation, error) {
	probeCtx, cancel := context.WithTimeout(ctx, rebootProbeTimeout)
	defer cancel()
	read, err := s.reader.Run(probeCtx, nodeID, nodeBootIDCommand, nil)
	if err != nil {
		return nil, err
	}
	bootID := strings.TrimSuffix(string(read.Stdout), "\n")
	if read.ExitCode != 0 || !rebootBootID.MatchString(bootID) {
		return nil, errors.New("valid Linux boot ID was not observed")
	}
	return &RebootObservation{BootID: bootID, ObservedAt: time.Now().UTC()}, nil
}

func (s *NodeRebootService) observeReboot(ctx context.Context, taskID string, result *NodeRebootResult, feedbackErr *error) error {
	var readCause error
	for ctx.Err() == nil {
		observed, err := s.readBoot(ctx, result.NodeID)
		if err != nil {
			readCause = errors.Join(err, s.closer.CloseConnection(result.NodeID))
		} else {
			result.After = observed
			if observed.BootID != result.Before.BootID {
				if result.Stage != "verify" {
					*feedbackErr = errors.Join(*feedbackErr, s.rebootPhase(ctx, taskID, result, "verify", "A different Linux boot ID was observed. Reading complete system information within the same new boot."))
				}
				verifyCtx, cancel := context.WithTimeout(ctx, rebootPrepareTimeout)
				info, infoErr := s.info.GetSystemInfo(verifyCtx, result.NodeID)
				if infoErr == nil {
					end, endErr := s.readBoot(verifyCtx, result.NodeID)
					if endErr == nil && verifyCtx.Err() == nil && end.BootID == observed.BootID {
						observed.SystemInfo = rebootSystemInfo(info)
						cancel()
						return nil
					}
					if endErr == nil {
						result.After = end
					}
					err = endErr
				} else {
					err = infoErr
				}
				cancel()
				if err != nil {
					readCause = errors.Join(err, s.closer.CloseConnection(result.NodeID))
				}
			}
			// Save partial real observations too. Do not publish fabricated full
			// information when the read failed or crossed another boot.
			*feedbackErr = errors.Join(*feedbackErr, s.persistReboot(ctx, taskID, *result))
		}
		timer := time.NewTimer(rebootProbeInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return errors.Join(context.Cause(ctx), readCause)
		case <-timer.C:
		}
	}
	return errors.Join(context.Cause(ctx), readCause)
}

func rebootSystemInfo(info SystemInfo) *RebootSystemInfo {
	result := &RebootSystemInfo{OS: info.OS, OSVersion: info.OSVersion, Kernel: info.Kernel, Arch: info.Arch, Packages: make([]RebootPackageInfo, len(info.Packages)), Services: make([]RebootServiceInfo, len(info.Services))}
	for i, p := range info.Packages {
		result.Packages[i] = RebootPackageInfo{p.Name, p.Version}
	}
	for i, service := range info.Services {
		result.Services[i] = RebootServiceInfo{service.Unit, service.Load, service.Active, service.Sub}
	}
	return result
}

func (s *NodeRebootService) rebootPhase(ctx context.Context, id string, result *NodeRebootResult, stage, message string) error {
	result.Stage = stage
	feedback := tasks.NewFeedback(s.store)
	if err := feedback.SetPhase(ctx, id, "reboot_"+stage, 0); err != nil {
		return err
	}
	if err := s.persistReboot(ctx, id, *result); err != nil {
		return err
	}
	_, err := feedback.AppendLog(ctx, id, contracttask.StreamSystem, contracttask.SourceNodeReboot, message)
	return err
}

func (s *NodeRebootService) persistReboot(ctx context.Context, id string, result NodeRebootResult) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	progress := 0
	if result.Outcome == "rebooted" {
		progress = 100
	}
	return s.store.UpdatePayload(ctx, id, raw, "reboot_"+result.Stage, progress)
}

func (s *NodeRebootService) finishReboot(ctx context.Context, id string, result NodeRebootResult, cause, feedbackErr error) error {
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	message := "The reboot result remains unknown. No new boot with complete system information was confirmed; no automatic retry."
	if result.Outcome == "rebooted" {
		message = "A different Linux boot ID and complete system information were confirmed in that same new boot. The recorded kernel is actually running; this does not establish Core, configuration or limit readiness."
	} else if result.CommandOutcome == "failed" {
		message = "The standard reboot command exited with a nonzero status. Reboot was not confirmed; no forced alternative or automatic retry."
	} else if result.CommandOutcome == "not_started" {
		message = "Reboot preparation or feedback failed. No reboot command was sent."
	}
	_, logErr := tasks.NewFeedback(s.store).AppendLog(finalCtx, id, contracttask.StreamSystem, contracttask.SourceNodeReboot, message)
	feedbackErr = errors.Join(feedbackErr, logErr)
	if feedbackErr != nil {
		result.ErrorCode = "reboot.feedback_failed"
	}
	return errors.Join(cause, feedbackErr, s.persistReboot(finalCtx, id, result))
}

// RecoverInterrupted only classifies recorded tasks. Payload never restores
// this process's one-time admission or authorizes another SSH operation.
func (s *NodeRebootService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: NodeRebootTaskKind})
	if err != nil {
		return err
	}
	for _, task := range previous {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		var result NodeRebootResult
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			return err
		}
		result.Outcome, result.ErrorCode = "unknown", "reboot.process_interrupted"
		if err := s.persistReboot(ctx, task.ID, result); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}
