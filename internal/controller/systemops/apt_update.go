package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
)

const AptUpdateTaskKind = "node.apt.update"
const aptUpdateCommand = "LC_ALL=C apt-get -q=1 --error-on=any update"

type AptNodeReader interface {
	Get(context.Context, string) (domainnodes.Node, error)
}

type AptStreamRunner interface {
	RunStream(context.Context, string, string, sshtransport.StreamSink) (sshtransport.CommandResult, error)
}

type AptTaskStore interface {
	tasks.FeedbackRepository
	UpdatePayload(context.Context, string, json.RawMessage, string, int) error
	UpdateStatus(context.Context, string, contracttask.Status, string, int) (contracttask.Task, error)
	List(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error)
}

// AptUpdateResult records execution evidence, independently of log persistence.
type AptUpdateResult struct {
	NodeID    string `json:"node_id"`
	Outcome   string `json:"outcome"`
	ExitCode  *int   `json:"exit_code"`
	ErrorCode string `json:"error_code,omitempty"`
}

type AptUpdateService struct {
	nodes      AptNodeReader
	runner     AptStreamRunner
	creator    *tasks.TaskCreator
	store      AptTaskStore
	dispatcher *tasks.Dispatcher
	admission  sync.Map
}

func NewAptUpdateService(nodes AptNodeReader, runner AptStreamRunner, creator *tasks.TaskCreator, store AptTaskStore, dispatcher *tasks.Dispatcher) *AptUpdateService {
	return &AptUpdateService{nodes: nodes, runner: runner, creator: creator, store: store, dispatcher: dispatcher}
}

func (s *AptUpdateService) RunAptUpdate(ctx context.Context, nodeID string) (contracttask.Task, error) {
	if s == nil || s.nodes == nil || s.runner == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "apt update runtime is unavailable")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return contracttask.Task{}, err
	}
	raw, err := json.Marshal(AptUpdateResult{NodeID: nodeID, Outcome: "queued"})
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		t, err := s.creator.CreateTask(ctx, AptUpdateTaskKind, &nodeID, raw)
		if err == nil {
			s.admission.Store(t.ID, nodeID)
		}
		return t, err
	})
}

func (s *AptUpdateService) HandleTask(ctx context.Context, task contracttask.Task) error {
	node, admitted := s.admission.LoadAndDelete(task.ID)
	result := AptUpdateResult{Outcome: "unknown", ErrorCode: "apt.exit_unknown"}
	if task.NodeID != nil {
		result.NodeID = *task.NodeID
	}
	if !admitted {
		return errors.Join(errors.New("apt update was not accepted by this process"), s.persist(ctx, task.ID, result))
	}
	result.NodeID = node.(string)
	feedback := tasks.NewFeedback(s.store)
	if err := feedback.SetPhase(ctx, task.ID, "apt_running", 0); err != nil {
		result.ErrorCode = "apt.feedback_failed"
		return errors.Join(err, s.persist(ctx, task.ID, result))
	}
	if _, err := feedback.AppendLog(ctx, task.ID, contracttask.StreamSystem, contracttask.SourceAptUpdate, "Starting fixed apt index refresh."); err != nil {
		result.ErrorCode = "apt.feedback_failed"
		return errors.Join(err, s.persist(ctx, task.ID, result))
	}
	output := newAptOutput(func(stream contracttask.LogStream, message string) error {
		_, err := feedback.AppendLog(ctx, task.ID, stream, contracttask.SourceAptUpdate, message)
		return err
	})
	commandResult, runErr := s.runner.RunStream(ctx, result.NodeID, aptUpdateCommand, output.Write)
	// RunStream only returns nil after Wait has an actual exit status and both
	// stream copies completed. A zero-valued CommandResult is not evidence.
	if runErr == nil && commandResult.ExitCode == 0 {
		result.Outcome, result.ErrorCode = "completed", ""
		result.ExitCode = &commandResult.ExitCode
	} else {
		var exit *ssh.ExitError
		if errors.As(runErr, &exit) && exit.ExitStatus() >= 0 && exit.Signal() == "" {
			code := exit.ExitStatus()
			result.Outcome, result.ErrorCode, result.ExitCode = "failed", "apt.nonzero_exit", &code
		} else if runErr == nil && commandResult.ExitCode != 0 {
			result.Outcome, result.ErrorCode, result.ExitCode = "failed", "apt.nonzero_exit", &commandResult.ExitCode
			runErr = errors.New("apt exited with a nonzero status")
		}
	}
	// Final output/result persistence gets a fresh bound after cancellation;
	// no output is reconstructed from the aggregate CommandResult buffers.
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	output.emit = func(stream contracttask.LogStream, message string) error {
		_, err := feedback.AppendLog(persistCtx, task.ID, stream, contracttask.SourceAptUpdate, message)
		return err
	}
	finishErr := output.Finish()
	if finishErr != nil {
		result.ErrorCode = "apt.feedback_failed"
	}
	persistErr := s.persist(persistCtx, task.ID, result)
	message := "Apt exit was not confirmed; indexes may be partially changed. No automatic retry."
	switch result.Outcome {
	case "completed":
		message = "Apt exited 0. Review warnings; use the independent kernel Refresh to read available indexes."
	case "failed":
		message = "Apt exited with a nonzero status; some indexes may remain old or partially changed."
	}
	_, logErr := feedback.AppendLog(persistCtx, task.ID, contracttask.StreamSystem, contracttask.SourceAptUpdate, message)
	return errors.Join(runErr, finishErr, persistErr, logErr)
}

func (s *AptUpdateService) persist(ctx context.Context, taskID string, result AptUpdateResult) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.store.UpdatePayload(persistCtx, taskID, raw, result.Outcome, 0)
}

func (s *AptUpdateService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: AptUpdateTaskKind})
	if err != nil {
		return err
	}
	for _, task := range previous {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		result := AptUpdateResult{Outcome: "unknown", ErrorCode: "apt.process_interrupted"}
		if task.NodeID != nil {
			result.NodeID = *task.NodeID
		}
		if err := s.persist(ctx, task.ID, result); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}
