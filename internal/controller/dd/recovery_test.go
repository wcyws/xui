package dd

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

type ddArtifactTransfer struct {
	forbiddenReplay
	data      []byte
	cancel    context.CancelCauseFunc
	cause     error
	downloads int
}

func (d *ddArtifactTransfer) Download(ctx context.Context, _, _, local string) (sshtransport.TransferResult, error) {
	d.downloads++
	data := d.data
	if d.cancel != nil {
		data = data[:len(data)/2]
	}
	if err := os.WriteFile(local, data, 0600); err != nil {
		return sshtransport.TransferResult{}, err
	}
	if d.cancel != nil {
		d.cancel(d.cause)
		return sshtransport.TransferResult{Bytes: int64(len(data))}, context.Cause(ctx)
	}
	return sshtransport.TransferResult{Bytes: int64(len(data))}, nil
}

func TestDDArtifactCancellationKeepsCauseAndOriginalForExplicitRetrieval(t *testing.T) {
	r := ddArtifactRecord()
	r.Initial = bootstrap.Plan{NodeID: r.Result.NodeID}
	r.Result.Phase = "prepare"
	r.Result.Attempts.Prepare = Step{Attempted: true, Completed: true, Outcome: "complete"}
	data := []byte("same original private archive bytes")
	sum := sha256.Sum256(data)
	r.Artifacts = &installerArtifacts{Association: artifactAssociationFor(r), RemotePath: "/var/tmp/xui-dd/" + r.InstallationID + "/artifacts.tar", SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data))}
	store := &classificationStore{tasks: map[string]contracttask.Task{r.RootTaskID: {ID: r.RootTaskID, Kind: TaskKind}}}
	ctx, cancel := context.WithCancelCause(context.Background())
	cause := errors.New("original fixture transfer cancellation")
	transport := &ddArtifactTransfer{data: data, cancel: cancel, cause: cause}
	s := &Service{directory: t.TempDir(), store: store, transport: transport}
	path, _ := s.recordPath(r.RootTaskID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	err := s.retrieveInstallerArtifacts(ctx, r)
	if !errors.Is(err, cause) || !errors.Is(s.fail(ctx, r, "dd.prepare_artifacts_not_preserved", "partial", 30, err), cause) {
		t.Fatal("original cancellation cause was lost")
	}
	persisted, err := s.readRecord(r.RootTaskID)
	if err != nil || persisted.Artifacts.Retrieved || len(persisted.Artifacts.Downloads) != 1 || !persisted.Result.Attempts.Prepare.Completed || persisted.Result.Attempts.Reboot.Attempted {
		t.Fatalf("known prepare/partial retrieval facts differ: %v", err)
	}
	partialPath := persisted.Artifacts.LocalPath
	partial, _ := os.ReadFile(partialPath)
	if len(partial) == 0 || len(partial) >= len(data) {
		t.Fatal("partial original file missing")
	}
	transport.cancel = nil
	if err := s.retrieveInstallerArtifacts(context.Background(), persisted); err != nil {
		t.Fatal(err)
	}
	if transport.downloads != 2 || !persisted.Artifacts.Retrieved || len(persisted.Artifacts.Downloads) != 2 || persisted.Artifacts.LocalPath == partialPath {
		t.Fatal("explicit retrieval did not retain the predecessor partial file")
	}
	stillPartial, _ := os.ReadFile(partialPath)
	if string(stillPartial) != string(partial) {
		t.Fatal("explicit retrieval overwrote original partial bytes")
	}
	for _, file := range persisted.Artifacts.Downloads {
		info, _ := os.Stat(file)
		dir, _ := os.Stat(filepath.Dir(file))
		if info.Mode().Perm() != 0600 || dir.Mode().Perm() != 0700 {
			t.Fatal("private retrieval modes differ")
		}
	}
	confirmed, err := s.readRecord(r.RootTaskID)
	if err != nil || !confirmed.Artifacts.Retrieved {
		t.Fatal("retrieval confirmation was not persisted")
	}
	if err := s.retrieveInstallerArtifacts(context.Background(), confirmed); err != nil || transport.downloads != 2 {
		t.Fatal("complete original was redownloaded")
	}
	if err := os.WriteFile(confirmed.Artifacts.LocalPath, []byte("wrong archive"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.retrieveInstallerArtifacts(context.Background(), confirmed); err == nil || transport.downloads != 2 {
		t.Fatal("different complete local copy was consumed or redownloaded")
	}
}

func TestDDKnownPrepareWithoutArchiveStopsBeforeReboot(t *testing.T) {
	saved := ddUnchangedTrust()
	r := ddArtifactRecord()
	r.Initial = bootstrap.Plan{NodeID: saved.node.ID}
	r.Result.NodeID = saved.node.ID
	r.Trust = saved.trust
	r.Result.Target = Target{NodeID: saved.node.ID, Endpoint: saved.trust.Endpoint, CredentialID: saved.node.CredentialID, Disk: "/dev/vda", Architecture: "amd64"}
	r.FinalPath = "original-preserved-final"
	for _, step := range []*Step{&r.Result.Attempts.Capture, &r.Result.Attempts.Freeze, &r.Result.Attempts.Prepare} {
		step.Attempted, step.Completed, step.Outcome = true, true, "complete"
	}
	store := &classificationStore{tasks: map[string]contracttask.Task{r.RootTaskID: {ID: r.RootTaskID, Kind: TaskKind}}}
	transport := &forbiddenReplay{}
	s := &Service{directory: t.TempDir(), nodes: saved, trust: saved, store: store, transport: transport}
	path, _ := s.recordPath(r.RootTaskID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := s.execute(context.Background(), admission{plan: r, resume: true}); err == nil || transport.calls != 0 || r.Result.Attempts.Reboot.Attempted || !r.Result.Attempts.Prepare.Completed || r.Result.ErrorCode != "dd.prepare_artifacts_not_preserved" {
		t.Fatal("old known prepare without artifact receipt reached a Node operation")
	}
}

type ddArtifactConfirmationStore struct {
	*classificationStore
	payloads          int
	afterConfirmation func()
}

func (s *ddArtifactConfirmationStore) UpdatePayload(ctx context.Context, id string, raw json.RawMessage, phase string, progress int) error {
	if err := s.classificationStore.UpdatePayload(ctx, id, raw, phase, progress); err != nil {
		return err
	}
	s.payloads++
	if s.payloads == 2 {
		s.afterConfirmation()
	}
	return nil
}

func TestDDCancellationDuringArtifactConfirmationStopsBeforeReboot(t *testing.T) {
	saved := ddUnchangedTrust()
	r := ddArtifactRecord()
	r.Initial = bootstrap.Plan{NodeID: saved.node.ID}
	r.Result.NodeID, r.Trust = saved.node.ID, saved.trust
	r.Result.Target = Target{NodeID: saved.node.ID, Endpoint: saved.trust.Endpoint, CredentialID: saved.node.CredentialID, Disk: "/dev/vda", Architecture: "amd64"}
	r.FinalPath = "original-preserved-final"
	for _, step := range []*Step{&r.Result.Attempts.Capture, &r.Result.Attempts.Freeze, &r.Result.Attempts.Prepare} {
		step.Attempted, step.Completed, step.Outcome = true, true, "complete"
	}
	data := []byte("same original complete private archive")
	digest := sha256.Sum256(data)
	r.Artifacts = &installerArtifacts{Association: artifactAssociationFor(r), RemotePath: "/var/tmp/xui-dd/" + r.InstallationID + "/artifacts.tar", SHA256: hex.EncodeToString(digest[:]), Size: int64(len(data))}
	ctx, cancel := context.WithCancelCause(context.Background())
	cause := errors.New("original cancellation during durable artifact confirmation")
	store := &ddArtifactConfirmationStore{classificationStore: &classificationStore{tasks: map[string]contracttask.Task{r.RootTaskID: {ID: r.RootTaskID, Kind: TaskKind}}}, afterConfirmation: func() { cancel(cause) }}
	transport := &ddArtifactTransfer{data: data}
	s := &Service{directory: t.TempDir(), nodes: saved, trust: saved, store: store, transport: transport}
	path, _ := s.recordPath(r.RootTaskID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	err := s.execute(ctx, admission{plan: r, resume: true})
	if !errors.Is(err, cause) || transport.calls != 0 || transport.downloads != 1 || r.Result.Attempts.Reboot.Attempted || !r.Artifacts.Retrieved || r.Result.ErrorCode != "dd.prepare_artifacts_not_preserved" {
		t.Fatal("cancellation during confirmation lost cause or attempted reboot")
	}
	persisted, err := s.readRecord(r.RootTaskID)
	if err != nil || !persisted.Artifacts.Retrieved || persisted.Result.Attempts.Reboot.Attempted {
		t.Fatal("complete original was not retained before cancellation")
	}
	if err := s.retrieveInstallerArtifacts(context.Background(), persisted); err != nil || transport.downloads != 1 {
		t.Fatal("explicit continuation redownloaded the complete original")
	}
}

func TestDDTrustChangeDuringArtifactRetrievalStopsBeforeReboot(t *testing.T) {
	saved := ddUnchangedTrust()
	r := ddArtifactRecord()
	r.Initial = bootstrap.Plan{NodeID: saved.node.ID}
	r.Result.NodeID, r.Trust = saved.node.ID, saved.trust
	r.Result.Target = Target{NodeID: saved.node.ID, Endpoint: saved.trust.Endpoint, CredentialID: saved.node.CredentialID, Disk: "/dev/vda", Architecture: "amd64"}
	r.FinalPath = "original-preserved-final"
	for _, step := range []*Step{&r.Result.Attempts.Capture, &r.Result.Attempts.Freeze, &r.Result.Attempts.Prepare} {
		step.Attempted, step.Completed, step.Outcome = true, true, "complete"
	}
	data := []byte("same original complete private archive")
	digest := sha256.Sum256(data)
	r.Artifacts = &installerArtifacts{Association: artifactAssociationFor(r), RemotePath: "/var/tmp/xui-dd/" + r.InstallationID + "/artifacts.tar", SHA256: hex.EncodeToString(digest[:]), Size: int64(len(data))}
	transport := &ddArtifactTransfer{data: data}
	store := &ddArtifactConfirmationStore{classificationStore: &classificationStore{tasks: map[string]contracttask.Task{r.RootTaskID: {ID: r.RootTaskID, Kind: TaskKind}}}}
	s := &Service{directory: t.TempDir(), nodes: saved, trust: saved, store: store, transport: transport}
	store.afterConfirmation = func() {
		changed := saved
		changed.trust.Version = "2"
		s.trust = changed
	}
	path, _ := s.recordPath(r.RootTaskID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := s.execute(context.Background(), admission{plan: r, resume: true}); err == nil || transport.calls != 0 || transport.downloads != 1 || r.Result.Attempts.Reboot.Attempted || !r.Artifacts.Retrieved || r.Result.ErrorCode != "dd.trust_confirmation_required" || r.Trust != saved.trust {
		t.Fatal("Trust changed during retrieval but original reboot was attempted")
	}
}
