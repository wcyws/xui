package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

const rebootTestOldBoot = "940f2ea0-aaf1-4dc0-a679-80885f959911"
const rebootTestNewBoot = "22c2ee1b-1595-4064-8e83-5b686a791c10"
const rebootTestThirdBoot = "453bda98-fb4c-4ec3-afd2-a1799a2f8e7b"

type rebootTestRunner struct {
	t              *testing.T
	reads          []string
	executions     int
	closes         []string
	bootReads      int
	commandErr     error
	exitCode       int
	sameBoot       bool
	prepareChanged bool
	onCommand      func()
	infoFailure    bool
	closeErr       error
	verifyChanged  bool
}

func (r *rebootTestRunner) Run(ctx context.Context, node, command string, stdin []byte) (sshtransport.CommandResult, error) {
	r.t.Helper()
	if node != "node / exact" || stdin != nil {
		r.t.Fatal(node, stdin)
	}
	if err := ctx.Err(); err != nil {
		return sshtransport.CommandResult{}, err
	}
	r.reads = append(r.reads, command)
	if command == nodeBootIDCommand {
		r.bootReads++
		boot := rebootTestOldBoot
		if (r.executions > 0 && !r.sameBoot) || (r.prepareChanged && r.bootReads == 2) {
			boot = rebootTestNewBoot
		}
		if r.verifyChanged && r.executions > 0 && r.bootReads%2 == 0 {
			boot = rebootTestThirdBoot
		}
		return sshtransport.CommandResult{Stdout: []byte(boot + "\n")}, nil
	}
	if r.infoFailure && r.executions > 0 {
		return sshtransport.CommandResult{}, errors.New("incomplete new system information")
	}
	commands := []string{osReleaseCommand, kernelCommand, architectureCommand, packagesCommand, servicesCommand}
	for i, expected := range commands {
		if command == expected {
			return sshtransport.CommandResult{Stdout: []byte(successfulResponses()[i].stdout)}, nil
		}
	}
	r.t.Fatal("unexpected read", command)
	return sshtransport.CommandResult{}, nil
}

func (r *rebootTestRunner) RunStream(ctx context.Context, node, command string, sink sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	r.t.Helper()
	if node != "node / exact" || command != nodeRebootCommand {
		r.t.Fatal(node, command)
	}
	if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > rebootCommandTimeout {
		r.t.Fatal("command is not bounded")
	}
	r.executions++
	if r.onCommand != nil {
		r.onCommand()
	}
	if err := sink(sshtransport.StreamStderr, []byte("standard command test observation\n")); err != nil {
		return sshtransport.CommandResult{}, err
	}
	return sshtransport.CommandResult{ExitCode: r.exitCode}, r.commandErr
}

func (r *rebootTestRunner) CloseConnection(node string) error {
	r.closes = append(r.closes, node)
	return r.closeErr
}

func rebootTestService(t *testing.T, runner *rebootTestRunner) (*NodeRebootService, *defaultTaskStore, contracttask.Task) {
	t.Helper()
	store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
	id, node := "one-original-task", "node / exact"
	task, err := store.Create(context.Background(), contracttask.Task{ID: id, Kind: NodeRebootTaskKind, NodeID: &node, Status: contracttask.StatusRunning, Payload: json.RawMessage(`{"outcome":"queued"}`)})
	if err != nil {
		t.Fatal(err)
	}
	runner.t = t
	service := NewNodeRebootService(nil, runner, runner, runner, NewSystemInfoReader(runner), nil, store, nil)
	service.admission.Store(id, node)
	return service, store, task
}

func rebootTestResult(t *testing.T, store *defaultTaskStore, id string) NodeRebootResult {
	t.Helper()
	task, _ := store.Get(context.Background(), id)
	var result NodeRebootResult
	if err := json.Unmarshal(task.Payload, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestNodeRebootSameKernelNewBootAndMissingExitKeepDistinctFacts(t *testing.T) {
	for _, missing := range []bool{false, true} {
		t.Run(map[bool]string{false: "real-zero", true: "missing-exit"}[missing], func(t *testing.T) {
			runner := &rebootTestRunner{}
			if missing {
				runner.commandErr = errors.New("SSH session ended without exit status")
			}
			service, store, task := rebootTestService(t, runner)
			if err := service.HandleTask(context.Background(), task); err != nil {
				t.Fatal(err)
			}
			result := rebootTestResult(t, store, task.ID)
			if result.Outcome != "rebooted" || result.Stage != "complete" || result.Before.BootID != rebootTestOldBoot || result.After.BootID != rebootTestNewBoot || result.Before.SystemInfo.Kernel != result.After.SystemInfo.Kernel || len(result.After.SystemInfo.Packages) != 2 || len(result.After.SystemInfo.Services) != 3 {
				t.Fatalf("incomplete new boot facts: %+v", result)
			}
			if missing && (result.ExitCode != nil || result.CommandOutcome != "unknown") || !missing && (result.ExitCode == nil || *result.ExitCode != 0 || result.CommandOutcome != "accepted") {
				t.Fatalf("exit evidence changed: %+v", result)
			}
			latest, _ := store.Get(context.Background(), task.ID)
			if latest.Progress != 100 || runner.executions != 1 || !reflect.DeepEqual(runner.closes, []string{"node / exact"}) {
				t.Fatal(latest.Progress, runner.executions, runner.closes)
			}
			// Both a stale original Task and the latest recorded Task have no
			// second admission. They must not overwrite the persisted proof.
			logs := len(store.logs)
			for _, repeat := range []contracttask.Task{task, latest} {
				if err := service.HandleTask(context.Background(), repeat); err == nil {
					t.Fatal("duplicate invocation was authorized")
				}
				after, _ := store.Get(context.Background(), task.ID)
				if !reflect.DeepEqual(after, latest) || len(store.logs) != logs || runner.executions != 1 {
					t.Fatal("noadmission rewrote facts or repeated SSH")
				}
			}
		})
	}
}

func TestNodeRebootKnownNonzeroCannotBeWashedByExternalNewBoot(t *testing.T) {
	runner := &rebootTestRunner{exitCode: 7}
	service, store, task := rebootTestService(t, runner)
	if err := service.HandleTask(context.Background(), task); err == nil {
		t.Fatal("nonzero command succeeded")
	}
	result := rebootTestResult(t, store, task.ID)
	if result.Outcome != "failed" || result.CommandOutcome != "failed" || result.ExitCode == nil || *result.ExitCode != 7 || result.After != nil || runner.bootReads != 2 || runner.executions != 1 {
		t.Fatalf("known refusal was changed by later boot: %+v", result)
	}
	latest, _ := store.Get(context.Background(), task.ID)
	if err := service.HandleTask(context.Background(), latest); err == nil {
		t.Fatal("failed command was replayed")
	}
	again, _ := store.Get(context.Background(), task.ID)
	if !reflect.DeepEqual(again, latest) || runner.executions != 1 {
		t.Fatal("recorded nonzero was lost")
	}
}

func TestNodeRebootDetachedCloseErrorStillReadsNewTrustedGeneration(t *testing.T) {
	runner := &rebootTestRunner{closeErr: errors.New("detached connection already closed")}
	service, store, task := rebootTestService(t, runner)
	if err := service.HandleTask(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	result := rebootTestResult(t, store, task.ID)
	if result.Outcome != "rebooted" || result.After.SystemInfo == nil || runner.executions != 1 || len(runner.closes) != 1 {
		t.Fatal("detached socket close became reboot evidence or stopped recovery", result)
	}
}

func TestNodeRebootPreparationChangeAndFeedbackFailureSendNoCommand(t *testing.T) {
	for _, feedbackFailure := range []bool{false, true} {
		runner := &rebootTestRunner{prepareChanged: !feedbackFailure}
		service, store, task := rebootTestService(t, runner)
		if feedbackFailure {
			store.failAfter = 1 // First phase saved, next feedback cannot commit.
		}
		if err := service.HandleTask(context.Background(), task); err == nil {
			t.Fatal("preparation failure succeeded")
		}
		result := rebootTestResult(t, store, task.ID)
		if runner.executions != 0 || result.ExitCode != nil || result.CommandOutcome != "not_started" || result.Outcome != "failed" || result.Before == nil {
			t.Fatal(runner.executions, result)
		}
	}
}

func TestNodeRebootOldBootAndIncompleteNewInfoRemainUnknownWithinBound(t *testing.T) {
	for _, sameBoot := range []bool{true, false} {
		runner := &rebootTestRunner{sameBoot: sameBoot, infoFailure: !sameBoot}
		service, store, task := rebootTestService(t, runner)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
		defer cancel()
		start := time.Now()
		if err := service.HandleTask(ctx, task); err == nil {
			t.Fatal("unconfirmed new boot succeeded")
		}
		result := rebootTestResult(t, store, task.ID)
		if result.Outcome != "unknown" || result.CommandOutcome != "accepted" || result.ExitCode == nil || *result.ExitCode != 0 || result.After == nil || result.After.SystemInfo != nil || runner.executions != 1 || time.Since(start) > time.Second {
			t.Fatalf("bad bounded partial facts: %+v", result)
		}
		latest, _ := store.Get(context.Background(), task.ID)
		if latest.Progress != 0 {
			t.Fatal("unconfirmed progress", latest.Progress)
		}
	}
}

func TestNodeRebootChangingNewBootCannotAcceptCrossBootSystemInfo(t *testing.T) {
	runner := &rebootTestRunner{verifyChanged: true}
	service, store, task := rebootTestService(t, runner)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if err := service.HandleTask(ctx, task); err == nil {
		t.Fatal("system information spanning two new boots was accepted")
	}
	result := rebootTestResult(t, store, task.ID)
	if result.Outcome != "unknown" || result.Before.BootID != rebootTestOldBoot || result.After.BootID != rebootTestThirdBoot || result.After.SystemInfo != nil || result.ExitCode == nil || *result.ExitCode != 0 || runner.executions != 1 {
		t.Fatal("changing new boot lost its partial facts or became success")
	}
	latest, _ := store.Get(context.Background(), task.ID)
	if latest.Progress != 0 {
		t.Fatal("cross-boot progress was confirmed")
	}
}

func TestNodeRebootMissingExitAndOldBootStayUnknownWithZeroProgress(t *testing.T) {
	runner := &rebootTestRunner{sameBoot: true, commandErr: errors.New("no SSH exit was observed")}
	service, store, task := rebootTestService(t, runner)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if err := service.HandleTask(ctx, task); err == nil {
		t.Fatal("missing exit and old boot were accepted")
	}
	result := rebootTestResult(t, store, task.ID)
	latest, _ := store.Get(context.Background(), task.ID)
	if result.Outcome != "unknown" || result.CommandOutcome != "unknown" || result.ExitCode != nil || result.After.BootID != rebootTestOldBoot || result.After.SystemInfo != nil || latest.Progress != 0 || runner.executions != 1 {
		t.Fatal("missing exit or new-boot proof was fabricated")
	}
}

type rebootFailureStore struct {
	*defaultTaskStore
	logCause     error
	finalCause   error
	commandRan   bool
	finalFailure bool
}

func (s *rebootFailureStore) AppendLog(ctx context.Context, log contracttask.TaskLog) (int64, error) {
	if s.commandRan && s.logCause != nil && log.Stream == contracttask.StreamSystem {
		return 0, s.logCause
	}
	return s.defaultTaskStore.AppendLog(ctx, log)
}

func (s *rebootFailureStore) UpdatePayload(ctx context.Context, id string, raw json.RawMessage, phase string, progress int) error {
	if s.finalCause != nil && progress == 100 {
		s.finalFailure = true
		return s.finalCause
	}
	return s.defaultTaskStore.UpdatePayload(ctx, id, raw, phase, progress)
}

func TestNodeRebootPostCommandFeedbackAndFinalPersistenceKeepFailureCauses(t *testing.T) {
	for _, failLog := range []bool{true, false} {
		t.Run(map[bool]string{true: "post-command-log", false: "final-persistence"}[failLog], func(t *testing.T) {
			runner := &rebootTestRunner{}
			service, original, task := rebootTestService(t, runner)
			cause := errors.New("declared original persistence cause")
			store := &rebootFailureStore{defaultTaskStore: original}
			if failLog {
				store.logCause = cause
			} else {
				store.finalCause = cause
			}
			runner.onCommand = func() { store.commandRan = true }
			service.store = store
			if err := service.HandleTask(context.Background(), task); err == nil || !errors.Is(err, cause) {
				t.Fatal("new-boot observation hid the original feedback/persistence error")
			}
			result := rebootTestResult(t, original, task.ID)
			if runner.executions != 1 {
				t.Fatal("feedback failure repeated the reboot command")
			}
			if failLog {
				if result.Outcome != "rebooted" || result.After.SystemInfo == nil || result.ErrorCode != "reboot.feedback_failed" || result.ExitCode == nil || *result.ExitCode != 0 || result.CommandOutcome != "accepted" {
					t.Fatal("known new boot or feedback failure was lost")
				}
			} else {
				latest, _ := original.Get(context.Background(), task.ID)
				if !store.finalFailure || latest.Progress != 0 || result.Outcome != "unknown" || result.ExitCode == nil || *result.ExitCode != 0 {
					t.Fatal("failed final persistence produced a false persisted success")
				}
			}
		})
	}
}

func TestNodeRebootOutputUsesOriginalSafeFeedback(t *testing.T) {
	runner := &rebootTestRunner{}
	service, store, task := rebootTestService(t, runner)
	if err := service.HandleTask(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, log := range store.logs {
		if log.Source != contracttask.SourceNodeReboot || !log.ValidInput(contracttask.MaxLogInputBytes) {
			t.Fatal("invalid feedback", log)
		}
		if log.Stream == contracttask.StreamStderr && strings.Contains(log.Message, "standard command test observation") {
			found = true
		}
	}
	if !found {
		t.Fatal("stderr was not persisted")
	}
}
