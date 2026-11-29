package systemops

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
)

const routeTestObservation = "kernel_release=6.12\n" +
	"net.core.default_qdisc = fq_codel\n" +
	"net.ipv4.tcp_congestion_control = cubic\n" +
	"net.ipv4.tcp_wmem = 4096\t16384\t4194304\n" +
	"net.ipv4.tcp_rmem = 4096\t131072\t6291456\n" +
	"net.core.wmem_max = 212992\n" +
	"net.core.rmem_max = 212992\n" +
	"net.ipv4.tcp_notsent_lowat = 4294967295\n" +
	"net.ipv4.tcp_mtu_probing = 0\n" +
	"net.ipv4.tcp_slow_start_after_idle = 1\n"

func routeTestBefore(t *testing.T) *TuningObservation {
	t.Helper()
	zero := 0
	before := routeObservation([]byte(routeTestObservation), &zero)
	if before == nil || !before.Complete {
		t.Fatalf("incomplete test observation: %+v", before)
	}
	return before
}

func TestRouteRestoreRequiresAttributionPerKeyAndFile(t *testing.T) {
	before := routeTestBefore(t)
	settings := make(TuningValues, len(before.Values))
	for key, value := range before.Values {
		settings[key] = value
	}
	fq, wmem := "fq", "4096 16384 5097152"
	settings[routeQdisc], settings[routeWmem] = &fq, &wmem
	absent := &RouteTuningFile{State: "absent"}
	currentValues := make(TuningValues, len(before.Values))
	for key, value := range before.Values {
		currentValues[key] = value
	}
	currentValues[routeQdisc] = &fq
	current := RouteTuningPayload{Before: &TuningObservation{Values: currentValues}, Persistence: RouteTuningPersistence{Before: absent}}
	original := RouteTuningPayload{Before: before, Settings: settings, Persistence: RouteTuningPersistence{Before: absent}}
	if routeCurrentBelongsToApply(&current, &original) {
		t.Fatal("a planned but unobserved change was accepted")
	}
	original.After = &TuningObservation{Values: TuningValues{routeQdisc: &fq}}
	if !routeCurrentBelongsToApply(&current, &original) {
		t.Fatal("the individually observed part of a partial write was rejected")
	}
	other := "999999"
	current.Before.Values[routeRmemMax] = &other
	if routeCurrentBelongsToApply(&current, &original) {
		t.Fatal("a later runtime value was accepted")
	}
	current.Before.Values[routeRmemMax] = before.Values[routeRmemMax]
	current.Persistence.Before = routeFileForSettings(settings)
	original.FileAttempted = true
	if routeCurrentBelongsToApply(&current, &original) {
		t.Fatal("an unobserved file was accepted")
	}
	original.Persistence.After = routeFileForSettings(settings)
	if !routeCurrentBelongsToApply(&current, &original) {
		t.Fatal("the observed exact file was rejected")
	}
	current.Persistence.Before.Content = append(current.Persistence.Before.Content, '#')
	if routeCurrentBelongsToApply(&current, &original) {
		t.Fatal("a later file change was accepted")
	}
}

func TestRouteTuningManagedFileCommandsPreserveOriginalBytes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, filepath.Base(RouteTuningPersistencePath))
	run := func(script string, input []byte) ([]byte, int) {
		t.Helper()
		script = strings.ReplaceAll(script, RouteTuningPersistencePath, path)
		script = strings.ReplaceAll(script, "/etc/sysctl.d", dir)
		cmd := exec.CommandContext(t.Context(), "sh", "-c", script)
		cmd.Stdin = bytes.NewReader(input)
		out, err := cmd.CombinedOutput()
		if err == nil {
			return out, 0
		}
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("run shell: %v", err)
		}
		return out, exit.ExitCode()
	}
	read := func(expected *RouteTuningFile) {
		t.Helper()
		out, code := run(routeReadFile, nil)
		if code != 0 || !routeSameFile(routeObservedFile(out), expected) {
			t.Fatalf("file read: exit %d, stdout %q", code, out)
		}
	}
	write := func(from, to *RouteTuningFile, code int) {
		t.Helper()
		if out, got := run(routeWriteFile, routeFileInput(from, to)); got != code {
			t.Fatalf("file write: exit %d, want %d, output %q", got, code, out)
		}
	}
	absent := &RouteTuningFile{State: "absent"}
	original := &RouteTuningFile{State: "owned", Content: []byte(routeTuningMarker + "\n# \xff\r\n# no final newline")}
	applied := routeFileForSettings(routeTestBefore(t).Values)
	read(absent)
	write(absent, original, 0)
	read(original)
	write(absent, applied, 74)
	read(original)
	write(original, applied, 0)
	read(applied)
	write(applied, original, 0)
	read(original)
	write(original, absent, 0)
	read(absent)
	foreign := filepath.Join(dir, "foreign.conf")
	if err := os.WriteFile(foreign, []byte("other owner's file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(foreign, path); err != nil {
		t.Fatal(err)
	}
	write(absent, applied, 74)
	if out, code := run(routeReadFile, nil); code != 73 || routeObservedFile(out).State != "symlink" {
		t.Fatalf("read symlink: exit %d, output %q", code, out)
	}
	if got, err := os.ReadFile(foreign); err != nil || string(got) != "other owner's file\n" {
		t.Fatalf("foreign file: %q, %v", got, err)
	}
}

// A scripted runner drives domain transitions that require writable sysctls.
// The production SSH path is also exercised separately against a real sshd.
type routeTestSSH struct {
	store   *defaultTaskStore
	node    domainnodes.Node
	trust   domainnodes.SSHTrustSnapshot
	stages  int
	values  TuningValues
	file    *RouteTuningFile
	failKey string
}

func (r *routeTestSSH) Get(_ context.Context, id string) (domainnodes.Node, error) {
	if id != r.node.ID {
		return domainnodes.Node{}, derrors.New(derrors.CodeNotFound, "node missing")
	}
	return r.node, nil
}
func (r *routeTestSSH) ReadSSHTrust(context.Context, string) (domainnodes.SSHTrustSnapshot, error) {
	return r.trust, nil
}
func (r *routeTestSSH) RunStream(context.Context, string, string, sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	return sshtransport.CommandResult{}, errors.New("route must use confirmed SSH")
}
func (r *routeTestSSH) RunConfirmed(ctx context.Context, id string, trust domainnodes.SSHTrustSnapshot, command string, stdin []byte) (sshtransport.CommandResult, error) {
	r.stages++
	if id != r.node.ID || trust != r.trust {
		return sshtransport.CommandResult{}, errors.New("wrong endpoint")
	}
	var out strings.Builder
	var running *RouteTuningPayload
	switch {
	case command == routeWriteFile || strings.Contains(command, "\nsysctl -w "):
		for _, kind := range []string{RouteTuningApplyKind, RouteTuningRestoreKind} {
			items, _ := r.store.List(ctx, contracttask.TaskFilter{Kind: kind})
			for _, item := range items {
				if item.Status == contracttask.StatusRunning {
					var stored RouteTuningPayload
					if json.Unmarshal(item.Payload, &stored) == nil {
						running = &stored
					}
				}
			}
		}
		if running == nil || !running.RuntimeAttempted || running.Before == nil || !running.Before.Complete ||
			!routeSameFile(running.Persistence.Before, r.file) {
			return sshtransport.CommandResult{}, errors.New("before facts were not saved before write")
		}
		if command == routeWriteFile {
			if !running.FileAttempted || running.After == nil || !routeMatches(running.After.Values, running.Settings) {
				return sshtransport.CommandResult{}, errors.New("runtime result was not saved before file write")
			}
			part := strings.Split(string(stdin), "\n")
			content, err := base64.StdEncoding.DecodeString(part[3])
			if err != nil {
				return sshtransport.CommandResult{}, err
			}
			r.file = &RouteTuningFile{State: part[2], Content: content}
		} else {
			if command != routeWriteRuntime(r.values, running.Settings) {
				return sshtransport.CommandResult{}, errors.New("wrong runtime write")
			}
			for _, key := range routeTuningKeys {
				if r.failKey == key {
					return sshtransport.CommandResult{ExitCode: 1}, nil
				}
				value := *running.Settings[key]
				if key == routeWmem || key == routeRmem {
					value = strings.Join(strings.Fields(value), "\t")
				}
				r.values[key] = &value
			}
		}
	case strings.Contains(command, "tcp_available_congestion_control"):
	case strings.Contains(command, "uname -r"), strings.Contains(command, "persistence_state"):
		if strings.Contains(command, "uname -r") {
			fmt.Fprintln(&out, "kernel_release=6.12")
			for _, key := range routeTuningKeys {
				fmt.Fprintf(&out, "%s = %s\n", key, *r.values[key])
			}
		}
		if strings.Contains(command, "persistence_state") {
			fmt.Fprintf(&out, "persistence_state=%s\n", r.file.State)
			if r.file.State == "owned" {
				fmt.Fprintf(&out, "persistence_content=%s\n", base64.StdEncoding.EncodeToString(r.file.Content))
			}
		}
	default:
		return sshtransport.CommandResult{}, errors.New("unexpected route command")
	}
	return sshtransport.CommandResult{Stdout: []byte(out.String())}, nil
}

func TestRouteTuningApplyAndRestoreKeepOriginalTask(t *testing.T) {
	for _, tc := range []struct {
		name    string
		file    *RouteTuningFile
		partial bool
	}{
		{"originally-absent", &RouteTuningFile{State: "absent"}, false},
		{"exact-original-bytes", &RouteTuningFile{State: "owned", Content: []byte(routeTuningMarker + "\n# \xff")}, false},
		{"observed-partial-runtime", &RouteTuningFile{State: "absent"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &defaultTaskStore{tasks: map[string]contracttask.Task{}}
			node := domainnodes.Node{ID: "one", Alias: "first", Host: "127.0.0.1", SSHPort: 22, CredentialID: "saved"}
			reader := &routeTestSSH{store: store, node: node, values: routeTestBefore(t).Values, file: tc.file}
			reader.trust = domainnodes.SSHTrustSnapshot{Endpoint: domainnodes.NodeEndpoint(node), TrustEndpoint: domainnodes.NodeEndpoint(node),
				CredentialID: node.CredentialID, Confirmed: true, Key: "proved key", Version: "3"}
			if tc.partial {
				reader.failKey = routeRmem
			}
			registry := tasks.NewHandlerRegistry()
			dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(store, registry))
			service := NewNetworkTuningService(reader, reader, tasks.NewTaskCreator(store), store, dispatcher)
			for _, kind := range []string{RouteTuningApplyKind, RouteTuningRestoreKind} {
				if err := registry.RegisterHandler(kind, service.HandleRouteTask); err != nil {
					t.Fatal(err)
				}
			}
			dispatcher.Start(t.Context())
			defer dispatcher.Shutdown()
			loss := 0.5
			input := RouteTuningInput{Mode: "direct", ClientMbps: 200, Window: RouteTuningWindow{Kind: "unknown"},
				FirstHop: RouteTuningHop{RTTMillis: 60, LossPercent: &loss},
				Server:   RouteTuningNode{NodeID: node.ID, PortMbps: 800, MemoryMiB: 2048, Congestion: "bbr"}}
			plan, err := service.PreviewRouteTuning(t.Context(), input)
			if err != nil || reader.stages != 0 {
				t.Fatalf("preview touched SSH or failed: %+v %v", plan, err)
			}
			apply, err := service.ApplyRouteTuning(t.Context(), node.ID, RouteTuningApplyRequest{Input: input, PreviewID: plan.ID})
			if err != nil {
				t.Fatal(err)
			}
			final := routeTestTerminal(t, store, apply.ID)
			var payload RouteTuningPayload
			if json.Unmarshal(final.Payload, &payload) != nil ||
				tc.partial && payload.Outcome != "partial" || !tc.partial && payload.Outcome != "applied" {
				t.Fatalf("apply result: %s", final.Payload)
			}
			reader.failKey = ""
			restorePlan, err := service.PreviewRouteRestore(t.Context(), node.ID, apply.ID)
			if err != nil || !routeSameFile(tc.file, restorePlan.OriginalFile) ||
				!routeMatches(restorePlan.Settings, routeTestBefore(t).Values) {
				t.Fatalf("restore preview: %+v, %v", restorePlan, err)
			}
			restore, err := service.RestoreRouteTuning(t.Context(), node.ID, apply.ID, restorePlan.PreviewID)
			if err != nil {
				t.Fatal(err)
			}
			finished := routeTestTerminal(t, store, restore.ID)
			if json.Unmarshal(finished.Payload, &payload) != nil || payload.Outcome != "restored" ||
				payload.OriginalTaskID != apply.ID || !routeSameFile(payload.Persistence.After, tc.file) ||
				!routeMatches(payload.After.Values, routeTestBefore(t).Values) {
				t.Fatalf("restore result: %s", finished.Payload)
			}
			preserved, err := store.Get(t.Context(), apply.ID)
			if err != nil || !bytes.Equal(preserved.Payload, final.Payload) || preserved.Status != final.Status {
				t.Fatalf("original task changed: %+v, %v", preserved, err)
			}
		})
	}
}

func routeTestTerminal(t *testing.T, store *defaultTaskStore, id string) contracttask.Task {
	t.Helper()
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
		got, err := store.Get(t.Context(), id)
		if err == nil && (got.Status == contracttask.StatusSuccess || got.Status == contracttask.StatusFailed) {
			return got
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("task %s did not finish", id)
	return contracttask.Task{}
}
