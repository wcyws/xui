//go:build linux

package telemetry_test

import (
	"context"
	"errors"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/node/ipc/common"
	nt "github.com/wcyws/xui/internal/node/ipc/telemetry"
	"github.com/wcyws/xui/internal/node/metrics"
	"testing"
)

type exportNodeReader struct{}

func (exportNodeReader) Get(_ context.Context, id string) (nodes.Node, error) {
	return nodes.Node{ID: id}, nil
}

type exportSnapshotRunner struct {
	raw   []byte
	calls int
	exit  int
	err   error
}

func (r *exportSnapshotRunner) Run(_ context.Context, id, command string, input []byte) (sshtransport.CommandResult, error) {
	if command != "xnode snapshot --json" || input != nil {
		panic("unexpected transport")
	}
	r.calls++
	return sshtransport.CommandResult{Stdout: r.raw, ExitCode: r.exit}, r.err
}
func TestReadNodeObservationUsesOriginalRegistryParserOnce(t *testing.T) {
	f := newParserSnapshotFixture(t)
	reg := common.NewCommandRegistry()
	if err := reg.RegisterCommand(nt.CommandSnapshot, nt.NewSnapshotHandler(metrics.NewNodeSnapshotService(f.collectors))); err != nil {
		t.Fatal(err)
	}
	raw := runParserSnapshotCommand(t, reg, "actual-registry-export")
	runner := &exportSnapshotRunner{raw: raw}
	reader := telemetry.NewNodeObservationReader(exportNodeReader{}, runner)
	got, err := reader.ReadNodeObservation(context.Background(), f.nodeID)
	if err != nil || runner.calls != 1 || got.Observation.RequestID != "actual-registry-export" || string(got.Observation.Raw) != string(raw) || got.ReadAt.IsZero() {
		t.Fatal(got, err)
	}
	if _, err = reader.ReadNodeObservation(context.Background(), "wrong-node"); err == nil {
		t.Fatal("target mismatch accepted")
	}
	cause := errors.New("transport failure")
	runner.err = cause
	if _, err = reader.ReadNodeObservation(context.Background(), f.nodeID); !errors.Is(err, cause) {
		t.Fatal(err)
	}
	runner.err = nil
	runner.exit = 1
	runner.raw = []byte("invalid")
	if _, err = reader.ReadNodeObservation(context.Background(), f.nodeID); err == nil {
		t.Fatal("exit ignored")
	}
}
