package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
)

type defaultTaskStore struct {
	mu        sync.Mutex
	tasks     map[string]contracttask.Task
	logs      []contracttask.TaskLog
	failAfter int
}

func (s *defaultTaskStore) Create(_ context.Context, task contracttask.Task) (contracttask.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task.CreatedAt, task.UpdatedAt = time.Now().UTC(), time.Now().UTC()
	s.tasks[task.ID] = task
	return task, nil
}

func (s *defaultTaskStore) Get(_ context.Context, id string) (contracttask.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tasks[id], nil
}

func (s *defaultTaskStore) UpdateStatus(_ context.Context, id string, status contracttask.Status, phase string, progress int) (contracttask.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.tasks[id]
	task.Status, task.Phase, task.Progress = status, phase, progress
	s.tasks[id] = task
	return task, nil
}

func (s *defaultTaskStore) UpdatePayload(_ context.Context, id string, payload json.RawMessage, phase string, progress int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.tasks[id]
	task.Payload, task.Phase, task.Progress = payload, phase, progress
	s.tasks[id] = task
	return nil
}

func (s *defaultTaskStore) SetPhase(_ context.Context, id, phase string, progress int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.tasks[id]
	task.Phase, task.Progress = phase, progress
	s.tasks[id] = task
	return nil
}

func (s *defaultTaskStore) AppendLog(_ context.Context, log contracttask.TaskLog) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failAfter > 0 && len(s.logs) >= s.failAfter {
		return 0, errors.New("actual test feedback failure")
	}
	s.logs = append(s.logs, log)
	return int64(len(s.logs)), nil
}

func (s *defaultTaskStore) List(_ context.Context, filter contracttask.TaskFilter) ([]contracttask.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var list []contracttask.Task
	for _, task := range s.tasks {
		if task.Kind == filter.Kind {
			list = append(list, task)
		}
	}
	return list, nil
}

type defaultTaskRunner struct {
	*defaultReadRunner
	executed      []string
	writeExit     int
	generateExit  int
	unknownExit   bool
	unconfirmed   bool
	failReadback  bool
	feedbackStore *defaultTaskStore
}

func (r *defaultTaskRunner) RunStream(_ context.Context, _ string, command string, sink sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	r.executed = append(r.executed, command)
	if command != kernelDefaultGenerateCommand {
		if r.unknownExit {
			return sshtransport.CommandResult{}, errors.New("no SSH exit was received")
		}
		if r.writeExit != 0 {
			_ = sink("stderr", []byte("Read-only file system\n"))
			return sshtransport.CommandResult{ExitCode: r.writeExit}, nil
		}
		entry := "gnulinux-advanced-test>gnulinux-" + defaultTestRelease + "-advanced-test"
		r.files = map[string][]byte{"file:" + kernelDefaultDropIn: []byte(kernelDefaultMarker + "\nGRUB_DEFAULT='" + entry + "'\n"), "mode:" + kernelDefaultDropIn: []byte("644\n")}
		_ = sink("stdout", []byte("drop-in written\n"))
		return sshtransport.CommandResult{}, nil
	}
	if r.feedbackStore != nil {
		r.feedbackStore.mu.Lock()
		r.feedbackStore.failAfter = len(r.feedbackStore.logs)
		r.feedbackStore.mu.Unlock()
	}
	_ = sink("stdout", []byte("generated\n"))
	_ = sink("stderr", []byte("Found linux image\n"))
	if !r.unconfirmed {
		r.config = defaultTestConfig("gnulinux-advanced-test>gnulinux-"+defaultTestRelease+"-advanced-test", true)
	}
	if r.failReadback {
		r.readErr = errors.New("readback unavailable")
	}
	return sshtransport.CommandResult{ExitCode: r.generateExit}, nil
}

func TestDefaultTaskPreservesActualExitAndRequiresEffectiveReadback(t *testing.T) {
	for _, test := range []struct {
		name                                 string
		write, generate                      int
		unknown, unconfirmed, read, feedback bool
		outcome                              string
		calls                                int
		wantExit                             *int
	}{
		{name: "set", outcome: "set", calls: 2, wantExit: defaultInt(0)},
		{name: "write failure", write: 2, outcome: "failed", calls: 1, wantExit: defaultInt(2)},
		{name: "generate failure", generate: 7, outcome: "failed", calls: 2, wantExit: defaultInt(7)},
		{name: "no exit", unknown: true, outcome: "unknown", calls: 1},
		{name: "exit zero without effective change", unconfirmed: true, outcome: "unknown", calls: 2, wantExit: defaultInt(0)},
		{name: "readback failure", read: true, outcome: "unknown", calls: 2, wantExit: defaultInt(0)},
		{name: "feedback failure preserves confirmed result", feedback: true, outcome: "set", calls: 2, wantExit: defaultInt(0)},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Background()
			store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
			runner := &defaultTaskRunner{defaultReadRunner: &defaultReadRunner{config: defaultTestConfig("0", true), env: "saved_entry=gnulinux-simple-test\nnext_entry=gnulinux-simple-test\nprev_saved_entry=gnulinux-simple-test\n"}, writeExit: test.write, generateExit: test.generate, unknownExit: test.unknown, unconfirmed: test.unconfirmed, failReadback: test.read}
			if test.feedback {
				runner.feedbackStore = store
			}
			reader := NewKernelDefaultReader(defaultReadNodes{}, runner)
			state, err := reader.GetKernelDefault(ctx, "node")
			if err != nil || state.Status != "ready" {
				t.Fatalf("read=%+v %v", state, err)
			}
			registry := tasks.NewHandlerRegistry()
			dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(store, registry))
			service := NewKernelDefaultService(defaultReadNodes{}, reader, runner, tasks.NewTaskCreator(store), store, dispatcher)
			if err := registry.RegisterHandler(KernelDefaultTaskKind, service.HandleTask); err != nil {
				t.Fatal(err)
			}
			dispatcher.Start(ctx)
			accepted, err := service.SetDefaultKernel(ctx, "node", KernelDefaultSelection{state.Entries[0].EntryID, *state.Snapshot})
			if err != nil || accepted.Status != contracttask.StatusQueued {
				t.Fatal(accepted, err)
			}
			var task contracttask.Task
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				task, _ = store.Get(ctx, accepted.ID)
				if task.Status == contracttask.StatusFailed || task.Status == contracttask.StatusSuccess {
					break
				}
				time.Sleep(time.Millisecond)
			}
			dispatcher.Shutdown()
			var result KernelDefaultResult
			if err := json.Unmarshal(task.Payload, &result); err != nil {
				t.Fatal(err)
			}
			if result.Outcome != test.outcome || len(runner.executed) != test.calls || result.ExitCode == nil != (test.wantExit == nil) || result.ExitCode != nil && *result.ExitCode != *test.wantExit {
				t.Fatalf("result=%+v executed=%v", result, runner.executed)
			}
			if result.Outcome == "set" && task.Progress != 100 || result.Outcome != "set" && task.Progress != 0 {
				t.Fatal(task.Progress)
			}
			if test.feedback && (result.ErrorCode != "kernel_default.feedback_failed" || task.Status != contracttask.StatusFailed) {
				t.Fatal(result, task.Status)
			}
			if result.Outcome != "set" && task.Status != contracttask.StatusFailed {
				t.Fatal(task.Status)
			}
		})
	}
}

func defaultInt(value int) *int { return &value }

func TestDefaultExpiredSelectionAndStoredPayloadDoNotAuthorizeWrite(t *testing.T) {
	ctx := context.Background()
	runner := &defaultTaskRunner{defaultReadRunner: &defaultReadRunner{config: defaultTestConfig("0", true)}}
	reader := NewKernelDefaultReader(defaultReadNodes{}, runner)
	state, err := reader.GetKernelDefault(ctx, "node")
	if err != nil {
		t.Fatal(err)
	}
	store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
	service := NewKernelDefaultService(defaultReadNodes{}, reader, runner, nil, store, nil)
	for _, admitted := range []bool{true, false} {
		selection := KernelDefaultSelection{state.Entries[0].EntryID, strings.Repeat("c", 64)}
		raw, _ := json.Marshal(KernelDefaultResult{NodeID: "node", Selection: selection, Outcome: "queued", Stage: "queued"})
		task := contracttask.Task{ID: "expired", NodeID: defaultString("node"), Kind: KernelDefaultTaskKind, Payload: raw, Status: contracttask.StatusRunning}
		store.tasks[task.ID] = task
		if admitted {
			service.admission.Store(task.ID, kernelDefaultAuthorization{"node", selection})
		}
		if err := service.HandleTask(ctx, task); err == nil || len(runner.executed) != 0 {
			t.Fatal("unconfirmed payload authorized mutation")
		}
	}
}

func defaultString(value string) *string { return &value }

func TestDefaultRecoveryKeepsRecordedFactsAndDoesNotReplay(t *testing.T) {
	ctx := context.Background()
	store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
	before := KernelDefaultState{NodeID: "node", Status: "unsupported", Reason: "observed"}
	selection := KernelDefaultSelection{"gnulinux-version-id", strings.Repeat("d", 64)}
	for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning, contracttask.StatusSuccess} {
		result := KernelDefaultResult{NodeID: "node", Selection: selection, Outcome: "queued", Stage: "generate"}
		if status != contracttask.StatusQueued {
			result.ExitCode, result.GenerateExit, result.Before = defaultInt(7), defaultInt(7), &before
		}
		raw, _ := json.Marshal(result)
		store.tasks[string(status)] = contracttask.Task{ID: string(status), Kind: KernelDefaultTaskKind, NodeID: defaultString("node"), Status: status, Payload: raw, Progress: 0}
	}
	terminal := string(store.tasks["success"].Payload)
	service := NewKernelDefaultService(nil, nil, nil, nil, store, nil)
	if err := service.RecoverInterrupted(ctx); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"queued", "running"} {
		task := store.tasks[id]
		var result KernelDefaultResult
		_ = json.Unmarshal(task.Payload, &result)
		if task.Status != contracttask.StatusFailed || result.Outcome != "unknown" || result.ErrorCode != "kernel_default.process_interrupted" || result.Selection != selection || result.NodeID != "node" || id == "queued" && result.ExitCode != nil || id == "running" && (result.ExitCode == nil || *result.ExitCode != 7 || result.Before == nil) {
			t.Fatalf("%s %+v %+v", id, task, result)
		}
	}
	if string(store.tasks["success"].Payload) != terminal {
		t.Fatal("terminal record changed")
	}
}
