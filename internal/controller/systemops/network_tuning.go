package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"
	"unicode/utf8"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
)

const NetworkTuningTaskKind = "node.network.tuning"
const tuningRuntimeCommand = "LC_ALL=C sysctl -w net.core.default_qdisc=fq net.ipv4.tcp_congestion_control=bbr net.ipv4.tcp_fastopen=3"
const tuningObserveCommand = `export LC_ALL=C
rc=0
printf 'kernel_release='
uname -r || rc=$?
sysctl net.core.default_qdisc net.ipv4.tcp_congestion_control net.ipv4.tcp_fastopen || rc=$?
`
const tuningBeforeCommand = tuningObserveCommand + `p='` + NetworkTuningPersistencePath + `'
if [ ! -d /etc/sysctl.d ] || [ ! -x /etc/sysctl.d ] || [ ! -r /etc/sysctl.d ]; then
  printf '%s\n' 'Persistence directory is unavailable or inaccessible.' >&2
  exit 73
fi
if [ -L "$p" ]; then
  printf '%s\n' 'persistence_before=symlink'
  exit 73
elif [ -e "$p" ]; then
  if [ ! -f "$p" ]; then
    printf '%s\n' 'persistence_before=nonregular'
    exit 73
  fi
  first=$(head -n 1 "$p") || exit $?
  if [ "$first" != '` + networkTuningMarker + `' ]; then
    printf '%s\n' 'persistence_before=unowned'
    exit 73
  fi
  content=$(base64 -w0 "$p") || exit $?
  printf '%s\n' "persistence_content_base64=$content"
  printf '%s\n' 'persistence_before=owned'
else
  printf '%s\n' 'persistence_before=absent'
fi
exit "$rc"`
const tuningAfterCommand = tuningObserveCommand + `exit "$rc"`
const tuningWriteCommand = `p='` + NetworkTuningPersistencePath + `'
if [ -L "$p" ]; then
  printf '%s\n' 'Refusing to replace a symbolic link.' >&2
  exit 73
elif [ -e "$p" ]; then
  if [ ! -f "$p" ]; then
    printf '%s\n' 'Refusing to replace a nonregular file.' >&2
    exit 73
  fi
  first=$(head -n 1 "$p") || exit $?
  if [ "$first" != '` + networkTuningMarker + `' ]; then
    printf '%s\n' 'Refusing to replace an unowned file.' >&2
    exit 73
  fi
else
  set -C
fi
umask 022
printf '%s\n' '` + networkTuningMarker + `' 'net.core.default_qdisc = fq' 'net.ipv4.tcp_congestion_control = bbr' 'net.ipv4.tcp_fastopen = 3' > "$p"`
const tuningReadCommand = `p='` + NetworkTuningPersistencePath + `'
if [ -L "$p" ] || [ ! -f "$p" ]; then
  printf '%s\n' 'Persistence path is not a regular file.' >&2
  exit 73
fi
cat "$p"`

type NetworkTuningService struct {
	nodes          AptNodeReader
	runner         AptStreamRunner
	creator        *tasks.TaskCreator
	store          AptTaskStore
	dispatcher     *tasks.Dispatcher
	admission      sync.Map
	routeAdmission sync.Map
}

func NewNetworkTuningService(nodes AptNodeReader, runner AptStreamRunner, creator *tasks.TaskCreator, store AptTaskStore, dispatcher *tasks.Dispatcher) *NetworkTuningService {
	return &NetworkTuningService{nodes: nodes, runner: runner, creator: creator, store: store, dispatcher: dispatcher}
}

func (s *NetworkTuningService) ApplyNetworkTuning(ctx context.Context, nodeID, preset string) (contracttask.Task, error) {
	if preset != NetworkTuningPreset {
		return contracttask.Task{}, derrors.New(derrors.CodeInvalid, "network tuning requires bbr-fq-tfo")
	}
	if s == nil || s.nodes == nil || s.runner == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "network tuning runtime is unavailable")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return contracttask.Task{}, err
	}
	raw, err := json.Marshal(queuedTuning(nodeID))
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		t, err := s.creator.CreateTask(ctx, NetworkTuningTaskKind, &nodeID, raw)
		if err == nil {
			s.admission.Store(t.ID, nodeID)
		}
		return t, err
	})
}

func (s *NetworkTuningService) HandleTask(ctx context.Context, t contracttask.Task) error {
	node, admitted := s.admission.LoadAndDelete(t.ID)
	if !admitted {
		return errors.New("network tuning was not accepted by this process")
	}
	result := queuedTuning(node.(string))
	cause := s.executeTuning(ctx, t.ID, &result)
	if ctx.Err() != nil {
		result.Outcome, result.ErrorCode = "unknown", "tuning.process_interrupted"
		cause = errors.Join(cause, context.Cause(ctx))
	}
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	message := "Tuning is " + result.Outcome + ". No automatic retry or rollback. Runtime values and the sysctl.d file do not prove reboot persistence, existing connection changes, application TFO use or Core readiness."
	_, logErr := tasks.NewFeedback(s.store).AppendLog(finalCtx, t.ID, contracttask.StreamSystem, contracttask.SourceNetworkTuning, message)
	if logErr != nil {
		result.ErrorCode = "tuning.feedback_failed"
	}
	return errors.Join(cause, logErr, s.persistTuning(finalCtx, t.ID, result, result.Outcome))
}

func (s *NetworkTuningService) executeTuning(ctx context.Context, id string, result *TuningPayload) error {
	if err := ctx.Err(); err != nil {
		result.Outcome, result.ErrorCode = "unknown", "tuning.process_interrupted"
		return err
	}
	var feedbackErr error
	run := func(name, command string) (sshtransport.CommandResult, *int, error) {
		r, exit, err, logErr := s.runTuningStage(ctx, id, result.NodeID, name, command)
		result.Stages = append(result.Stages, TuningStage{Name: name, ExitCode: exit})
		feedbackErr = errors.Join(feedbackErr, logErr)
		return r, exit, err
	}
	before, beforeExit, beforeErr := run("observe_before", tuningBeforeCommand)
	result.Before = tuningObservation(before.Stdout, beforeExit)
	fileState, content := tuningBeforeFile(before.Stdout)
	result.Persistence.BeforeContent = content
	if beforeErr != nil || beforeExit == nil || *beforeExit != 0 {
		result.Outcome, result.ErrorCode = "failed", "tuning.prepare_failed"
		if beforeExit == nil {
			result.Outcome, result.ErrorCode = "unknown", "tuning.observation_unconfirmed"
		}
		return errors.Join(beforeErr, feedbackErr, errors.New("network tuning preparation failed"))
	}
	if result.Before == nil || !result.Before.Complete || fileState != "absent" && (fileState != "owned" || content == nil) {
		result.Outcome, result.ErrorCode = "unknown", "tuning.observation_unconfirmed"
		return errors.Join(feedbackErr, errors.New("network tuning before observation is incomplete"))
	}
	// Save the acquired before facts before the first mutation.
	if err := errors.Join(feedbackErr, s.persistTuning(ctx, id, *result, "observe_before")); err != nil {
		result.Outcome, result.ErrorCode = "failed", "tuning.feedback_failed"
		return err
	}
	_, applyExit, applyErr := run("apply_runtime", tuningRuntimeCommand)
	result.ExitCode = applyExit
	result.Outcome, result.ErrorCode = "unknown", "tuning.observation_unconfirmed"
	if ctx.Err() != nil {
		return errors.Join(applyErr, feedbackErr)
	}
	// A real nonzero setting exit still requires an after observation.
	after, afterExit, afterErr := run("observe_after", tuningAfterCommand)
	result.After = tuningObservation(after.Stdout, afterExit)
	if result.ExitCode == nil || result.After == nil || !result.After.Complete {
		return errors.Join(applyErr, afterErr, feedbackErr, errors.New("network tuning runtime result is unknown"))
	}
	if *result.ExitCode != 0 || !tuningMatches(result.After) {
		result.Outcome, result.ErrorCode = "failed", "tuning.runtime_failed"
		if tuningChanged(result.Before, result.After) {
			result.Outcome = "partial"
		}
		return errors.Join(applyErr, afterErr, feedbackErr, errors.New("network tuning runtime values were not applied completely"))
	}
	// The runtime is confirmed. Subsequent file errors must preserve it.
	result.Outcome, result.ErrorCode = "partial", "tuning.persistence_failed"
	feedbackErr = errors.Join(feedbackErr, s.persistTuning(ctx, id, *result, "observe_after"))
	_, writeExit, writeErr := run("write_persistence", tuningWriteCommand)
	result.Persistence.Status = "failed"
	if writeExit == nil {
		result.Persistence.Status, result.Outcome = "unknown", "unknown"
	}
	if ctx.Err() != nil {
		return errors.Join(writeErr, feedbackErr)
	}
	read, readExit, readErr := run("read_persistence", tuningReadCommand)
	if readExit != nil && *readExit == 0 && utf8.Valid(read.Stdout) {
		text := string(read.Stdout)
		result.Persistence.AfterContent = &text
	}
	if readExit == nil || result.Persistence.AfterContent == nil {
		result.Persistence.Status, result.Outcome, result.ErrorCode = "unknown", "unknown", "tuning.persistence_unconfirmed"
	}
	if writeExit != nil && *writeExit == 0 && readExit != nil && *readExit == 0 && result.Persistence.AfterContent != nil && *result.Persistence.AfterContent == networkTuningContent {
		result.Persistence.Status, result.Outcome, result.ErrorCode = "verified", "applied", ""
	}
	if result.Outcome != "applied" {
		writeErr = errors.Join(writeErr, errors.New("network tuning persistence was not verified"))
	}
	if feedbackErr != nil {
		result.ErrorCode = "tuning.feedback_failed"
	}
	return errors.Join(applyErr, afterErr, writeErr, readErr, feedbackErr)
}

func (s *NetworkTuningService) runTuningStage(ctx context.Context, id, nodeID, name, command string) (sshtransport.CommandResult, *int, error, error) {
	return s.runTuningStageWith(ctx, id, name, func(sink sshtransport.StreamSink) (sshtransport.CommandResult, error) {
		return s.runner.RunStream(ctx, nodeID, command, sink)
	})
}

func (s *NetworkTuningService) runTuningStageWith(ctx context.Context, id, name string, run func(sshtransport.StreamSink) (sshtransport.CommandResult, error)) (sshtransport.CommandResult, *int, error, error) {
	feedback := tasks.NewFeedback(s.store)
	logErr := feedback.SetPhase(ctx, id, name, 0)
	_, err := feedback.AppendLog(ctx, id, contracttask.StreamSystem, contracttask.SourceNetworkTuning, "Starting tuning stage: "+name+".")
	logErr = errors.Join(logErr, err)
	output := newCustomCommandOutput(func(stream contracttask.LogStream, message string) error {
		_, err := feedback.AppendLog(ctx, id, stream, contracttask.SourceNetworkTuning, message)
		return err
	})
	r, runErr := run(func(stream sshtransport.Stream, data []byte) error {
		_ = output.Write(stream, data)
		return nil // Retain feedback failure without killing or replaying the command.
	})
	var exit *int
	var actualExit *ssh.ExitError
	if runErr == nil {
		exit = &r.ExitCode
	} else if errors.As(runErr, &actualExit) && actualExit.ExitStatus() >= 0 && actualExit.Signal() == "" {
		code := actualExit.ExitStatus()
		exit = &code
	}
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	output.emit = func(stream contracttask.LogStream, message string) error {
		_, err := feedback.AppendLog(finalCtx, id, stream, contracttask.SourceNetworkTuning, message)
		return err
	}
	logErr = errors.Join(logErr, output.Finish())
	raw, _ := json.Marshal(TuningStage{Name: name, ExitCode: exit})
	_, err = feedback.AppendLog(finalCtx, id, contracttask.StreamSystem, contracttask.SourceNetworkTuning, "Tuning stage result: "+string(raw))
	return r, exit, runErr, errors.Join(logErr, err)
}

func (s *NetworkTuningService) persistTuning(ctx context.Context, id string, result TuningPayload, phase string) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	progress := 0
	if result.Outcome == "applied" {
		progress = 100
	}
	return s.store.UpdatePayload(ctx, id, raw, phase, progress)
}

func (s *NetworkTuningService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: NetworkTuningTaskKind})
	if err != nil {
		return err
	}
	for _, t := range previous {
		if t.Status != contracttask.StatusQueued && t.Status != contracttask.StatusRunning {
			continue
		}
		var result TuningPayload
		if err := json.Unmarshal(t.Payload, &result); err != nil {
			return err
		}
		result.Outcome, result.ErrorCode = "unknown", "tuning.process_interrupted"
		if err := s.persistTuning(ctx, t.ID, result, "unknown"); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, t.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}
