package systemops

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
)

type tuningTestRunner struct {
	commands      []string
	applyExit     int
	writeExit     int
	readExit      int
	missingExit   bool
	missingAfter  bool
	beforeState   string
	beforeContent string
	afterValues   string
	readContent   string
}

const tuningTestBefore = "kernel_release=6.1-test\nnet.core.default_qdisc = fq_codel\nnet.ipv4.tcp_congestion_control = cubic\nnet.ipv4.tcp_fastopen = 1\n"
const tuningTestAfter = "kernel_release=6.1-test\nnet.core.default_qdisc = fq\nnet.ipv4.tcp_congestion_control = bbr\nnet.ipv4.tcp_fastopen = 3\n"

func (r *tuningTestRunner) RunStream(_ context.Context, _ string, command string, sink sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	r.commands = append(r.commands, command)
	result := sshtransport.CommandResult{}
	var err error
	switch command {
	case tuningBeforeCommand:
		state := r.beforeState
		if state == "" {
			state = "absent"
		}
		result.Stdout = []byte(tuningTestBefore + "persistence_before=" + state + "\n")
		if state == "owned" || state == "unowned" {
			result.Stdout = append(result.Stdout, []byte("persistence_content_base64="+base64.StdEncoding.EncodeToString([]byte(r.beforeContent))+"\n")...)
		}
		if state != "owned" && state != "absent" {
			result.ExitCode = 73
		}
	case tuningRuntimeCommand:
		result.ExitCode = r.applyExit
		result.Stdout = []byte("net.core.default_qdisc = fq\n")
		if r.missingExit {
			err = errors.New("actual missing exit status")
		}
	case tuningAfterCommand:
		result.Stdout = []byte(tuningTestAfter)
		if r.afterValues != "" {
			result.Stdout = []byte(r.afterValues)
		}
		if r.missingAfter {
			result.Stdout = []byte("kernel_release=6.1-test\nnet.core.default_qdisc = fq\n")
			result.ExitCode = 1
		}
	case tuningWriteCommand:
		result.ExitCode = r.writeExit
	case tuningReadCommand:
		result.Stdout = []byte(r.readContent)
		result.ExitCode = r.readExit
	default:
		panic("unexpected command")
	}
	_ = sink(sshtransport.StreamStdout, result.Stdout)
	if result.ExitCode != 0 {
		_ = sink(sshtransport.StreamStderr, []byte("real test tool error\n"))
	}
	return result, err
}

func TestNetworkTuningEvidenceAndOneAdmission(t *testing.T) {
	for _, tc := range []struct {
		name, outcome, persistence string
		runner                     tuningTestRunner
		stages                     int
		feedback                   bool
	}{
		{"applied", "applied", "verified", tuningTestRunner{readContent: networkTuningContent}, 5, false},
		{"nonzero-partial", "partial", "not_attempted", tuningTestRunner{applyExit: 9}, 3, false},
		{"nonzero-unchanged", "failed", "not_attempted", tuningTestRunner{applyExit: 9, afterValues: tuningTestBefore}, 3, false},
		{"exit0-mismatch", "partial", "not_attempted", tuningTestRunner{afterValues: "kernel_release=6.1-test\nnet.core.default_qdisc = fq\nnet.ipv4.tcp_congestion_control = cubic\nnet.ipv4.tcp_fastopen = 1\n"}, 3, false},
		{"persistence-error", "partial", "failed", tuningTestRunner{writeExit: 1, readContent: networkTuningMarker + "\nold owned bytes\n"}, 5, false},
		{"persistence-read-missing", "unknown", "unknown", tuningTestRunner{readExit: 1}, 5, false},
		{"missing-exit", "unknown", "not_attempted", tuningTestRunner{missingExit: true}, 3, false},
		{"missing-after", "unknown", "not_attempted", tuningTestRunner{missingAfter: true}, 3, false},
		{"unowned-before", "failed", "not_attempted", tuningTestRunner{beforeState: "unowned", beforeContent: "user config\n"}, 1, false},
		{"feedback-retains-applied-facts", "applied", "verified", tuningTestRunner{readContent: networkTuningContent}, 5, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &defaultTaskStore{tasks: make(map[string]contracttask.Task)}
			if tc.feedback {
				store.failAfter = 6
			}
			registry := tasks.NewHandlerRegistry()
			dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(store, registry))
			runner := tc.runner
			service := NewNetworkTuningService(upgradeNodeReader{}, &runner, tasks.NewTaskCreator(store), store, dispatcher)
			if err := registry.RegisterHandler(NetworkTuningTaskKind, service.HandleTask); err != nil {
				t.Fatal(err)
			}
			dispatcher.Start(t.Context())
			defer dispatcher.Shutdown()
			queued, err := service.ApplyNetworkTuning(t.Context(), "exact / node", NetworkTuningPreset)
			if err != nil {
				t.Fatal(err)
			}
			var initial TuningPayload
			if err := json.Unmarshal(queued.Payload, &initial); err != nil {
				t.Fatal(err)
			}
			if initial.Outcome != "queued" || len(initial.Stages) != 0 || initial.Before != nil || !reflect.DeepEqual(initial.Settings, tuningSettings()) {
				t.Fatal(initial)
			}
			var final contracttask.Task
			for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
				final, _ = store.Get(t.Context(), queued.ID)
				if final.Status == contracttask.StatusSuccess || final.Status == contracttask.StatusFailed {
					break
				}
				time.Sleep(time.Millisecond)
			}
			var result TuningPayload
			if err := json.Unmarshal(final.Payload, &result); err != nil {
				t.Fatal(err)
			}
			if result.NodeID != "exact / node" || result.Preset != NetworkTuningPreset || result.Outcome != tc.outcome || result.Persistence.Status != tc.persistence || len(result.Stages) != tc.stages {
				t.Fatal(result)
			}
			if tc.runner.missingExit && result.ExitCode != nil {
				t.Fatal("invented setting exit", result)
			}
			if tc.stages > 1 && !tc.runner.missingExit && (result.ExitCode == nil || *result.ExitCode != tc.runner.applyExit) {
				t.Fatal(result)
			}
			if tc.outcome == "applied" && !tc.feedback && (final.Status != contracttask.StatusSuccess || final.Progress != 100) {
				t.Fatal(final)
			}
			if tc.outcome != "applied" && (final.Status != contracttask.StatusFailed || final.Progress != 0) {
				t.Fatal(final)
			}
			if tc.feedback && (final.Status != contracttask.StatusFailed || result.ErrorCode != "tuning.feedback_failed" || result.After == nil || !result.After.Complete || result.Persistence.AfterContent == nil || *result.Persistence.AfterContent != networkTuningContent) {
				t.Fatal("feedback failure lost actual applied facts", final, result)
			}
			if err := service.HandleTask(t.Context(), queued); err == nil || len(runner.commands) != tc.stages {
				t.Fatal("admission was replayed")
			}
			if !tc.feedback && !strings.Contains(store.logs[len(store.logs)-2].Message, "reboot persistence") {
				t.Fatal("missing proof boundary")
			}
		})
	}
}

func TestNetworkTuningPersistenceOwnsOnlyMarkedRegularFile(t *testing.T) {
	for _, state := range []string{"absent", "owned", "unowned", "symlink", "directory"} {
		t.Run(state, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "tuning.conf")
			original := "user-owned content\n"
			switch state {
			case "owned", "unowned":
				if state == "owned" {
					original = networkTuningMarker + "\nold owned values\n"
				}
				if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				if err := os.WriteFile(filepath.Join(dir, "user.conf"), []byte(original), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("user.conf", path); err != nil {
					t.Fatal(err)
				}
			case "directory":
				if err := os.Mkdir(path, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			command := strings.ReplaceAll(tuningWriteCommand, NetworkTuningPersistencePath, path)
			output, err := exec.CommandContext(t.Context(), "sh", "-c", command).CombinedOutput()
			if state == "absent" || state == "owned" {
				if err != nil {
					t.Fatal(err, string(output))
				}
				got, err := os.ReadFile(path)
				if err != nil || string(got) != networkTuningContent {
					t.Fatal(err, string(got))
				}
				return
			}
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 73 {
				t.Fatal("did not refuse another owner's path", err, string(output))
			}
			info, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			if state == "directory" {
				if !info.IsDir() {
					t.Fatal("replaced the directory")
				}
			} else {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != original || state == "symlink" && info.Mode()&os.ModeSymlink == 0 {
					t.Fatal("changed the original path or target", err, string(got))
				}
			}
		})
	}
}

func TestNetworkTuningRejectsAndRecoveryPreservesObservations(t *testing.T) {
	store := &defaultTaskStore{tasks: make(map[string]contracttask.Task)}
	runner := &tuningTestRunner{}
	service := NewNetworkTuningService(customMissingNode{}, runner, tasks.NewTaskCreator(store), store, tasks.NewDispatcher(tasks.NewTaskRunner(store, tasks.NewHandlerRegistry())))
	for _, preset := range []string{"", "arbitrary", NetworkTuningPreset} {
		if _, err := service.ApplyNetworkTuning(t.Context(), "missing", preset); err == nil {
			t.Fatal("accepted invalid request")
		}
	}
	if len(store.tasks) != 0 {
		t.Fatal("invalid task created")
	}
	for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning, contracttask.StatusSuccess} {
		result := queuedTuning("preserved node")
		result.Before = tuningObservation([]byte(tuningTestBefore), defaultInt(0))
		result.After = tuningObservation([]byte(tuningTestAfter), defaultInt(0))
		result.ExitCode = defaultInt(23)
		result.Stages = []TuningStage{{Name: "apply_runtime", ExitCode: defaultInt(23)}}
		result.Persistence.BeforeContent = defaultString(networkTuningMarker + "\nold\n")
		raw, _ := json.Marshal(result)
		store.tasks[string(status)] = contracttask.Task{ID: string(status), Kind: NetworkTuningTaskKind, Status: status, Payload: raw}
	}
	if err := service.RecoverInterrupted(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning} {
		var got TuningPayload
		row := store.tasks[string(status)]
		if err := json.Unmarshal(row.Payload, &got); err != nil {
			t.Fatal(err)
		}
		if row.Status != contracttask.StatusFailed || got.Outcome != "unknown" || *got.ExitCode != 23 || got.Before == nil || got.After == nil || *got.Persistence.BeforeContent != networkTuningMarker+"\nold\n" || len(got.Stages) != 1 {
			t.Fatal(row, got)
		}
	}
	if store.tasks[string(contracttask.StatusSuccess)].Status != contracttask.StatusSuccess || len(runner.commands) != 0 || len(store.logs) != 0 {
		t.Fatal("recovery executed or rewrote terminal history")
	}
}
