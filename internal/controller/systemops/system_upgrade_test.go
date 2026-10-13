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
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
)

type upgradeNodeReader struct{}

func (upgradeNodeReader) Get(context.Context, string) (domainnodes.Node, error) {
	return domainnodes.Node{}, nil
}

type upgradeRunner struct {
	beforeErr, afterErr, runErr error
	exit                        int
	reads                       int
	mode                        string
	store                       *defaultTaskStore
	probe                       string
	cancel                      context.CancelFunc
}

func (r *upgradeRunner) RunStream(ctx context.Context, node, command string, sink sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	if command == systemPackagesCommand {
		r.reads++
		if r.reads == 1 {
			return sshtransport.CommandResult{Stdout: []byte("z\t1\tamd64\tinstalled\na\t2\tarm64\tconfig-files\n")}, r.beforeErr
		}
		return sshtransport.CommandResult{Stdout: []byte("z\t3\tamd64\tunpacked\nnew\t1\tamd64\tinstalled\n")}, r.afterErr
	}
	if command == systemRebootProbe {
		return sshtransport.CommandResult{Stdout: []byte(r.probe)}, nil
	}
	r.mode = strings.TrimPrefix(command, systemUpgradePrefix)
	// The before evidence must already be durable when apt starts.
	for _, task := range r.store.tasks {
		var p SystemUpgradeResult
		_ = json.Unmarshal(task.Payload, &p)
		if p.Before == nil {
			return sshtransport.CommandResult{}, errors.New("before snapshot was not saved")
		}
	}
	_ = sink(sshtransport.StreamStdout, []byte("stdout https://user:secret@repo.example/\n"))
	_ = sink(sshtransport.StreamStderr, []byte("stderr\n"))
	if r.cancel != nil {
		r.cancel()
		return sshtransport.CommandResult{}, context.Canceled
	}
	return sshtransport.CommandResult{ExitCode: r.exit}, r.runErr
}

func TestSystemUpgradeOriginalDispatcherPreservesExecutionAndObservations(t *testing.T) {
	for _, tc := range []struct {
		name, mode, outcome, code   string
		exit                        int
		beforeErr, afterErr, runErr error
		feedback                    bool
		cancel                      bool
	}{
		{"upgrade", "upgrade", "completed", "", 0, nil, nil, nil, false, false},
		{"dist-upgrade", "dist-upgrade", "completed", "", 0, nil, nil, nil, false, false},
		{"partial-nonzero", "upgrade", "failed", "upgrade.nonzero_exit", 100, nil, nil, nil, false, false},
		{"missing-exit", "upgrade", "unknown", "upgrade.exit_unknown", 0, nil, nil, errors.New("missing SSH exit"), false, false},
		{"after-missing", "upgrade", "unknown", "upgrade.observation_unconfirmed", 0, nil, errors.New("after read failed"), nil, false, false},
		{"prepare-failed", "upgrade", "failed", "upgrade.prepare_failed", 0, errors.New("before read failed"), nil, nil, false, false},
		{"feedback-preserves", "upgrade", "completed", "upgrade.feedback_failed", 0, nil, nil, nil, true, false},
		{"cancel", "upgrade", "unknown", "upgrade.process_interrupted", 0, nil, nil, nil, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
			registry := tasks.NewHandlerRegistry()
			dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(store, registry))
			runner := &upgradeRunner{store: store, beforeErr: tc.beforeErr, afterErr: tc.afterErr, runErr: tc.runErr, exit: tc.exit, probe: "NEEDRESTART-VER: 3.6\nNEEDRESTART-KCUR: 6.1.0-52-amd64\nNEEDRESTART-KEXP: 6.1.0-53-amd64\nNEEDRESTART-KSTA: 3\n"}
			if tc.feedback {
				store.failAfter = 2
			}
			service := NewSystemUpgradeService(upgradeNodeReader{}, runner, tasks.NewTaskCreator(store), store, dispatcher)
			if err := registry.RegisterHandler(SystemUpgradeTaskKind, service.HandleTask); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancel {
				runner.cancel = cancel
			}
			dispatcher.Start(ctx)
			defer dispatcher.Shutdown()
			queued, err := service.RunSystemUpgrade(context.Background(), "exact / Node", tc.mode)
			if err != nil {
				t.Fatal(err)
			}
			if queued.Kind != SystemUpgradeTaskKind || queued.Status != contracttask.StatusQueued || queued.Phase != "" || queued.Progress != 0 {
				t.Fatal(queued)
			}
			var final contracttask.Task
			deadline := time.Now().Add(time.Second)
			for time.Now().Before(deadline) {
				final, _ = store.Get(context.Background(), queued.ID)
				if final.Status == contracttask.StatusSuccess || final.Status == contracttask.StatusFailed {
					break
				}
				time.Sleep(time.Millisecond)
			}
			var result SystemUpgradeResult
			if err := json.Unmarshal(final.Payload, &result); err != nil {
				t.Fatal(err)
			}
			if result.NodeID != "exact / Node" || result.Mode != tc.mode || result.Outcome != tc.outcome || result.ErrorCode != tc.code {
				t.Fatalf("%+v", result)
			}
			if tc.outcome == "completed" || tc.exit == 100 {
				if result.ExitCode == nil || *result.ExitCode != tc.exit || len(result.Changes) != 3 || result.Changes[0].Name != "a" || result.Changes[0].After != nil || result.Changes[1].Before != nil || result.Changes[2].After.Status != "unpacked" || result.RebootRequired == nil || !*result.RebootRequired {
					t.Fatalf("execution/changes lost: %+v", result)
				}
			}
			if tc.runErr != nil || tc.cancel {
				if result.ExitCode != nil || result.After != nil || result.Changes != nil {
					t.Fatal("invented zero/after", result)
				}
			}
			if tc.beforeErr != nil && (result.Before != nil || result.ExitCode != nil || runner.mode != "") {
				t.Fatal("mutated after failed prepare")
			}
			if tc.outcome == "completed" && final.Progress != 100 || tc.outcome != "completed" && final.Progress != 0 {
				t.Fatal(final.Progress)
			}
			if err := service.HandleTask(context.Background(), queued); err == nil {
				t.Fatal("stale Task was reauthorized")
			}
			again, _ := store.Get(context.Background(), queued.ID)
			if !reflect.DeepEqual(final, again) {
				t.Fatal("duplicate overwrote evidence")
			}
		})
	}
}

func TestSystemUpgradeRecoveryPreservesAllPayloadEvidence(t *testing.T) {
	store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
	zero, nonzero := 0, 100
	for i, exit := range []*int{nil, &zero, &nonzero} {
		for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning, contracttask.StatusSuccess} {
			result := SystemUpgradeResult{NodeID: "old / Node", Mode: "dist-upgrade", Outcome: "completed", ExitCode: exit, Before: &SystemPackageSnapshot{Packages: []SystemPackage{{"p", "1", "amd64", "unpacked"}}}, After: &SystemPackageSnapshot{Packages: []SystemPackage{{"p", "2", "amd64", "installed"}}}, Changes: []SystemPackageChange{}, RebootObservation: &SystemRebootObservation{Source: "needrestart.kernel", KernelStatus: 1}}
			raw, _ := json.Marshal(result)
			id := string(rune('a'+i)) + string(status)
			store.tasks[id] = contracttask.Task{ID: id, Kind: SystemUpgradeTaskKind, Status: status, Payload: raw}
		}
	}
	service := NewSystemUpgradeService(nil, nil, nil, store, nil)
	before := make(map[string]contracttask.Task)
	for k, v := range store.tasks {
		before[k] = v
	}
	if err := service.RecoverInterrupted(context.Background()); err != nil {
		t.Fatal(err)
	}
	for id, previous := range before {
		latest := store.tasks[id]
		if previous.Status == contracttask.StatusSuccess {
			if !reflect.DeepEqual(previous, latest) {
				t.Fatal("terminal changed")
			}
			continue
		}
		var a, b SystemUpgradeResult
		_ = json.Unmarshal(previous.Payload, &a)
		_ = json.Unmarshal(latest.Payload, &b)
		a.Outcome, a.ErrorCode = "unknown", "upgrade.process_interrupted"
		if !reflect.DeepEqual(a, b) || latest.Status != contracttask.StatusFailed || latest.Phase != "unknown" {
			t.Fatal("recovery lost observations", latest)
		}
	}
}

func TestSystemUpgradeInputAndKernelProbeTruth(t *testing.T) {
	for _, mode := range []string{"", " upgrade", "Upgrade", "dist-upgrade ", "upgrade; reboot"} {
		if _, err := (*SystemUpgradeService)(nil).RunSystemUpgrade(context.Background(), "missing", mode); err == nil {
			t.Fatal(mode)
		}
	}
	for _, status := range []string{"0", "1", "2", "3"} {
		raw := "NEEDRESTART-VER: 3.11\nNEEDRESTART-KSTA: " + status + "\nNEEDRESTART-KCUR: 6.1.0-52-amd64\nNEEDRESTART-KEXP: 6.1.0-53-amd64\n"
		if systemKernelObservation([]byte(raw)) == nil {
			t.Fatal(status)
		}
		for _, invalid := range []string{raw + "NEEDRESTART-KSTA: 3\n", strings.Replace(raw, "NEEDRESTART-KEXP: 6.1.0-53-amd64\n", "", 1), strings.Replace(raw, "NEEDRESTART-VER: 3.11", "NEEDRESTART-VER: bad version", 1)} {
			if systemKernelObservation([]byte(invalid)) != nil {
				t.Fatal(invalid)
			}
		}
	}
}
