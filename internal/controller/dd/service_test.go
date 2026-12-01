package dd

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/command"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

const confirmedDD = `{"os_version":"13","target_disk":"/dev/vda","bootstrap":{"node_release":"v0.1.5","core":{"type":"xray","version":"26.9.9","api_address":"127.0.0.1:10085"}},"confirm":true}`
const firstContactDD = `{"os_version":"13","target_disk":"/dev/vda","bootstrap":{"node_release":"v0.1.7-pm07.3","core":{"type":"xray","version":"26.11.9","api_address":"127.0.0.1:10085"}},"confirm":true}`

func TestDDStrictConfirmationWire(t *testing.T) {
	for _, version := range []string{"26.7.28", "26.9.9"} {
		if _, err := ParseOptions([]byte(strings.ReplaceAll(confirmedDD, "26.9.9", version))); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ParseOptions([]byte(firstContactDD)); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{
		`null`, `{}`, confirmedDD + ` {}`, strings.Replace(confirmedDD, `"confirm":true`, `"confirm":false`, 1),
		strings.Replace(confirmedDD, `"confirm":true`, `"confirm":null`, 1), strings.Replace(confirmedDD, `"confirm":true`, `"confirm":"true"`, 1),
		strings.Replace(confirmedDD, `"confirm":true`, `"confirm":true,"confirm":true`, 1), strings.Replace(confirmedDD, `"os_version":"13"`, `"os_version":"11"`, 1),
		strings.Replace(confirmedDD, `"target_disk":"/dev/vda"`, `"target_disk":"/dev/vda\nreboot"`, 1),
		strings.Replace(confirmedDD, `"target_disk":"/dev/vda"`, `"target_disk":"/tmp/image"`, 1),
		strings.Replace(confirmedDD, `"node_release":"v0.1.5"`, `"node_release":"v0.1.5","retry_of":"old"`, 1),
		strings.Replace(confirmedDD, `"type":"xray"`, `"type":"other"`, 1), strings.Replace(confirmedDD, `"version":"26.9.9"`, `"version":"other"`, 1),
		strings.Replace(confirmedDD, `"version":"26.9.9"`, `"version":"26.9.9","version":"26.9.9"`, 1),
		strings.Replace(confirmedDD, `"confirm":true`, `"confirm":true,"script":"reboot"`, 1),
		strings.Replace(firstContactDD, "v0.1.7-pm07.3", "v0.1.7-pm07.2", 1),
		strings.Replace(firstContactDD, "v0.1.7-pm07.3", "v0.1.6", 1),
		strings.Replace(firstContactDD, `"node_release":"v0.1.7-pm07.3"`, `"node_release":"v0.1.7-pm07.3","retry_of":"old"`, 1),
	} {
		if _, err := ParseOptions([]byte(raw)); err == nil {
			t.Fatalf("accepted invalid wire %s", raw)
		}
	}
	for _, raw := range []string{`{"confirm":true}`, `{"confirm":true,"continue_without_backup":true}`} {
		if _, err := ParseResumeOptions([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	for _, raw := range []string{`{}`, `null`, `{"confirm":false}`, `{"confirm":null}`, `{"confirm":true,"confirm":true}`, `{"confirm":true,"continue_without_backup":false}`, `{"confirm":true,"continue_without_backup":null}`, `{"confirm":true,"retry_of":"old"}`, `{"confirm":true} {}`} {
		if _, err := ParseResumeOptions([]byte(raw)); err == nil {
			t.Fatalf("accepted resume %s", raw)
		}
	}
}

type classificationStore struct{ tasks map[string]contracttask.Task }

func (s *classificationStore) Get(_ context.Context, id string) (contracttask.Task, error) {
	return s.tasks[id], nil
}
func (s *classificationStore) List(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error) {
	out := []contracttask.Task{}
	for _, t := range s.tasks {
		out = append(out, t)
	}
	return out, nil
}
func (s *classificationStore) UpdatePayload(_ context.Context, id string, b json.RawMessage, phase string, progress int) error {
	t := s.tasks[id]
	t.Payload = b
	t.Phase = phase
	t.Progress = progress
	s.tasks[id] = t
	return nil
}
func (s *classificationStore) UpdateStatus(_ context.Context, id string, status contracttask.Status, phase string, progress int) (contracttask.Task, error) {
	t := s.tasks[id]
	t.Status = status
	t.Phase = phase
	t.Progress = progress
	s.tasks[id] = t
	return t, nil
}

type forbiddenReplay struct{ calls int }

func (r *forbiddenReplay) Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error) {
	r.calls++
	return sshtransport.CommandResult{}, errors.New("no admission")
}
func (r *forbiddenReplay) CloseConnection(string) error { r.calls++; return nil }
func (r *forbiddenReplay) Download(context.Context, string, string, string) (sshtransport.TransferResult, error) {
	r.calls++
	return sshtransport.TransferResult{}, errors.New("no admission")
}

func TestDDStartupClassifiesWithoutAdmissionOrReplay(t *testing.T) {
	old := Result{RootTaskID: "original", InstallationID: "installation", NodeID: "node", Outcome: "unknown", Phase: "prepare", ErrorCode: "dd.prepare_unknown", Attempts: Attempts{Prepare: Step{ID: "installation", Attempted: true, Outcome: "unknown"}}}
	raw, _ := json.Marshal(old)
	store := &classificationStore{tasks: map[string]contracttask.Task{
		"queued":  {ID: "queued", Kind: TaskKind, Status: contracttask.StatusQueued, Phase: "prepare", Progress: 20, Payload: raw},
		"running": {ID: "running", Kind: TaskKind, Status: contracttask.StatusRunning, Phase: "prepare", Progress: 20, Payload: raw},
		"old":     {ID: "old", Kind: TaskKind, Status: contracttask.StatusFailed, Phase: "prepare", Progress: 20, Payload: raw},
	}}
	transport := &forbiddenReplay{}
	s := &Service{store: store, transport: transport}
	if err := s.RecoverInterrupted(context.Background()); err != nil {
		t.Fatal(err)
	}
	if transport.calls != 0 {
		t.Fatal("startup made a Node request")
	}
	for _, id := range []string{"queued", "running"} {
		task := store.tasks[id]
		var result Result
		json.Unmarshal(task.Payload, &result)
		if task.Status != contracttask.StatusFailed || result.Outcome != "unknown" || result.InstallationID != old.InstallationID || !result.Attempts.Prepare.Attempted || result.Attempts.Prepare.Outcome != "unknown" {
			t.Fatal("original unknown/attempt association was lost")
		}
	}
	if string(store.tasks["old"].Payload) != string(raw) {
		t.Fatal("already failed original history was rewritten")
	}
}

func TestDDPublicRestoreProjectionOmitsPrivateMaterial(t *testing.T) {
	private := backup.NodeRestoreResult{Source: backup.NodeRestorePreview{PackageSHA256: strings.Repeat("a", 64)}, Preparation: &command.StatePreparation{OriginalDirectory: "/private/controller/original"}, Installed: &command.StateRestoreResult{OriginalDirectory: "/private/node/original"}}
	raw, err := json.Marshal(publicRestore(&private))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "/private/") || strings.Contains(string(raw), "manifest") {
		t.Fatal("private package/source escaped projection")
	}
	if private.Preparation.OriginalDirectory == "" || private.Installed.OriginalDirectory == "" {
		t.Fatal("sanitization changed private originals")
	}
}
