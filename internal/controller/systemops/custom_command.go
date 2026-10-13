package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
)

const CustomCommandTaskKind = "node.custom.command"

func ValidCustomCommand(command string) bool {
	return strings.TrimSpace(command) != "" && !strings.ContainsRune(command, 0)
}

type CustomCommandResult struct {
	NodeID         string `json:"node_id"`
	Command        string `json:"command"`
	Outcome        string `json:"outcome"`
	ExitCode       *int   `json:"exit_code"`
	OutputComplete bool   `json:"output_complete"`
	ErrorCode      string `json:"error_code,omitempty"`
}

type customCommandAuthorization struct{ nodeID, command string }

type CustomCommandService struct {
	nodes      AptNodeReader
	runner     AptStreamRunner
	creator    *tasks.TaskCreator
	store      AptTaskStore
	dispatcher *tasks.Dispatcher
	admission  sync.Map
}

func NewCustomCommandService(nodes AptNodeReader, runner AptStreamRunner, creator *tasks.TaskCreator, store AptTaskStore, dispatcher *tasks.Dispatcher) *CustomCommandService {
	return &CustomCommandService{nodes: nodes, runner: runner, creator: creator, store: store, dispatcher: dispatcher}
}

func (s *CustomCommandService) RunCustomCommand(ctx context.Context, nodeID, command string) (contracttask.Task, error) {
	if !ValidCustomCommand(command) {
		return contracttask.Task{}, derrors.New(derrors.CodeInvalid, "command must be nonblank and contain no NUL")
	}
	if s == nil || s.nodes == nil || s.runner == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "custom command runtime is unavailable")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return contracttask.Task{}, err
	}
	raw, err := json.Marshal(CustomCommandResult{NodeID: nodeID, Command: command, Outcome: "queued"})
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		t, err := s.creator.CreateTask(ctx, CustomCommandTaskKind, &nodeID, raw)
		if err == nil {
			s.admission.Store(t.ID, customCommandAuthorization{nodeID, command})
		}
		return t, err
	})
}

func (s *CustomCommandService) HandleTask(ctx context.Context, t contracttask.Task) error {
	input, admitted := s.admission.LoadAndDelete(t.ID)
	if !admitted {
		return errors.New("custom command was not accepted by this process")
	}
	auth := input.(customCommandAuthorization)
	result := CustomCommandResult{NodeID: auth.nodeID, Command: auth.command, Outcome: "unknown", ErrorCode: "command.exit_unknown"}
	feedback := tasks.NewFeedback(s.store)
	cause := feedback.SetPhase(ctx, t.ID, "command_running", 0)
	if cause == nil {
		_, cause = feedback.AppendLog(ctx, t.ID, contracttask.StreamSystem, contracttask.SourceCustomCommand, "Starting the confirmed command once, with the saved SSH account and EOF stdin.")
	}
	var output *customCommandOutput
	streamsComplete := false
	if cause == nil {
		output = newCustomCommandOutput(func(stream contracttask.LogStream, message string) error {
			_, err := feedback.AppendLog(ctx, t.ID, stream, contracttask.SourceCustomCommand, message)
			return err
		})
		r, err := s.runner.RunStream(ctx, auth.nodeID, auth.command, func(stream sshtransport.Stream, data []byte) error {
			// Keep a feedback failure without closing or replaying the remote
			// command; Wait can still provide its actual exit evidence.
			_ = output.Write(stream, data)
			return nil
		})
		cause = err
		streamsComplete = err == nil && r.ExitCode == 0
		var exit *ssh.ExitError
		if err == nil {
			result.ExitCode = &r.ExitCode
		} else if errors.As(err, &exit) && exit.ExitStatus() >= 0 && exit.Signal() == "" {
			code := exit.ExitStatus()
			result.ExitCode = &code
		}
		if result.ExitCode != nil {
			if *result.ExitCode == 0 {
				result.Outcome, result.ErrorCode = "completed", ""
			} else {
				result.Outcome, result.ErrorCode = "failed", "command.nonzero_exit"
				cause = errors.Join(cause, errors.New("custom command exited nonzero"))
			}
		}
	} else {
		result.ErrorCode = "command.feedback_failed"
	}
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	var feedbackErr error
	if output != nil {
		output.emit = func(stream contracttask.LogStream, message string) error {
			_, err := feedback.AppendLog(finalCtx, t.ID, stream, contracttask.SourceCustomCommand, message)
			return err
		}
		feedbackErr = output.Finish()
		result.OutputComplete = streamsComplete && feedbackErr == nil
	}
	message := "Command exit is unknown; effects may already have occurred. No automatic retry."
	if result.Outcome == "completed" {
		message = "Command exited 0. This does not establish Core, configuration, limits or system readiness."
	}
	if result.Outcome == "failed" {
		message = "Command exited nonzero; effects may already have occurred. No automatic retry."
	}
	_, logErr := feedback.AppendLog(finalCtx, t.ID, contracttask.StreamSystem, contracttask.SourceCustomCommand, message)
	feedbackErr = errors.Join(feedbackErr, logErr)
	if feedbackErr != nil {
		result.OutputComplete = false
		result.ErrorCode = "command.feedback_failed"
	}
	return errors.Join(cause, feedbackErr, s.persistCustomCommand(finalCtx, t.ID, result))
}

func (s *CustomCommandService) persistCustomCommand(ctx context.Context, id string, result CustomCommandResult) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return s.store.UpdatePayload(ctx, id, raw, result.Outcome, 0)
}

func (s *CustomCommandService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: CustomCommandTaskKind})
	if err != nil {
		return err
	}
	for _, t := range previous {
		if t.Status != contracttask.StatusQueued && t.Status != contracttask.StatusRunning {
			continue
		}
		var result CustomCommandResult
		if err := json.Unmarshal(t.Payload, &result); err != nil {
			return err
		}
		result.Outcome, result.ErrorCode = "unknown", "command.process_interrupted"
		if err := s.persistCustomCommand(ctx, t.ID, result); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, t.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}
