package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
)

type customCommandRunner struct {
	calls         int
	node, command string
	err           error
	exit          int
	cancel        context.CancelFunc
}

func (r *customCommandRunner) RunStream(ctx context.Context, node, command string, sink sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	r.calls++
	r.node, r.command = node, command
	if err := sink(sshtransport.StreamStdout, []byte("first\n")); err != nil {
		return sshtransport.CommandResult{}, err
	}
	if err := sink(sshtransport.StreamStderr, []byte("second")); err != nil {
		return sshtransport.CommandResult{}, err
	}
	if r.cancel != nil {
		r.cancel()
		return sshtransport.CommandResult{}, context.Canceled
	}
	return sshtransport.CommandResult{ExitCode: r.exit, Stdout: []byte("do not reconstruct")}, r.err
}

func TestCustomCommandOriginalDispatcherOnceAndEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, outcome    string
		exit             int
		err              error
		feedback, cancel bool
	}{
		{name: "exit0", outcome: "completed"},
		{name: "nonzero", outcome: "failed", exit: 23},
		{name: "missing", outcome: "unknown", err: errors.New("no exit-status")},
		{name: "feedback", outcome: "completed", feedback: true},
		{name: "cancel", outcome: "unknown", cancel: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
			if tc.feedback {
				store.failAfter = 3
			}
			registry := tasks.NewHandlerRegistry()
			dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(store, registry))
			runner := &customCommandRunner{err: tc.err, exit: tc.exit}
			service := NewCustomCommandService(upgradeNodeReader{}, runner, tasks.NewTaskCreator(store), store, dispatcher)
			if err := registry.RegisterHandler(CustomCommandTaskKind, service.HandleTask); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.cancel {
				runner.cancel = cancel
			}
			dispatcher.Start(ctx)
			command := "  printf '%s' 'quoted | text'\nprintf err >&2  "
			queued, err := service.RunCustomCommand(t.Context(), "exact / Node", command)
			if err != nil {
				t.Fatal(err)
			}
			if queued.Kind != CustomCommandTaskKind || queued.Status != contracttask.StatusQueued || *queued.NodeID != "exact / Node" {
				t.Fatal(queued)
			}
			var final contracttask.Task
			for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
				final, _ = store.Get(t.Context(), queued.ID)
				if final.Status == contracttask.StatusSuccess || final.Status == contracttask.StatusFailed {
					break
				}
				time.Sleep(time.Millisecond)
			}
			dispatcher.Shutdown()
			var result CustomCommandResult
			if err := json.Unmarshal(final.Payload, &result); err != nil {
				t.Fatal(err)
			}
			if result.Command != command || result.NodeID != "exact / Node" || result.Outcome != tc.outcome || runner.calls != 1 || runner.command != command || runner.node != result.NodeID {
				t.Fatal(result, runner)
			}
			if tc.err != nil || tc.cancel {
				if result.ExitCode != nil || result.OutputComplete {
					t.Fatal("invented exit/completeness", result)
				}
			} else if result.ExitCode == nil || *result.ExitCode != tc.exit {
				t.Fatal(result)
			}
			if tc.feedback {
				if result.ErrorCode != "command.feedback_failed" || result.OutputComplete || final.Status != contracttask.StatusFailed {
					t.Fatal(result, final)
				}
			}
			if tc.name == "exit0" && (!result.OutputComplete || final.Status != contracttask.StatusSuccess) {
				t.Fatal(result, final)
			}
			if final.Progress != 0 {
				t.Fatal("invented percentage")
			}
			if err := service.HandleTask(t.Context(), queued); err == nil || runner.calls != 1 {
				t.Fatal("replayed old admission")
			}
		})
	}
}

type customMissingNode struct{}

func (customMissingNode) Get(context.Context, string) (domainnodes.Node, error) {
	return domainnodes.Node{}, errors.New("missing node")
}
func TestCustomCommandRejectsBeforeTaskCreationAndRecoveryPreservesFacts(t *testing.T) {
	store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
	dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(store, tasks.NewHandlerRegistry()))
	service := NewCustomCommandService(customMissingNode{}, &customCommandRunner{}, tasks.NewTaskCreator(store), store, dispatcher)
	for _, command := range []string{"", " \t\n", "x\x00y", "valid"} {
		if _, err := service.RunCustomCommand(t.Context(), "missing", command); err == nil {
			t.Fatal("accepted invalid/missing node")
		}
	}
	if len(store.tasks) != 0 {
		t.Fatal("created task before rejection")
	}
	node := "preserved"
	for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning, contracttask.StatusSuccess} {
		id := string(status)
		raw, _ := json.Marshal(CustomCommandResult{NodeID: node, Command: "do not replay", Outcome: "completed", ExitCode: defaultInt(23), OutputComplete: true})
		store.tasks[id] = contracttask.Task{ID: id, Kind: CustomCommandTaskKind, NodeID: &node, Payload: raw, Status: status}
	}
	before := string(store.tasks["success"].Payload)
	if err := service.RecoverInterrupted(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"queued", "running"} {
		var p CustomCommandResult
		_ = json.Unmarshal(store.tasks[id].Payload, &p)
		if p.Command != "do not replay" || p.ExitCode == nil || *p.ExitCode != 23 || !p.OutputComplete || p.Outcome != "unknown" || store.tasks[id].Status != contracttask.StatusFailed {
			t.Fatal(p)
		}
	}
	if string(store.tasks["success"].Payload) != before {
		t.Fatal("changed terminal task")
	}
}
