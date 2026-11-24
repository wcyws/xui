//go:build linux

package telemetry

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"golang.org/x/crypto/ssh"
)

type ObservationNodeReader interface {
	Get(context.Context, string) (nodes.Node, error)
}
type ReadObservation struct {
	Observation NodeObservation
	ReadAt      time.Time
}
type NodeObservationReader struct {
	nodes  ObservationNodeReader
	runner NodeSnapshotRunner
}

func NewNodeObservationReader(nodes ObservationNodeReader, runner NodeSnapshotRunner) *NodeObservationReader {
	return &NodeObservationReader{nodes, runner}
}
func (r *NodeObservationReader) ReadNodeObservation(ctx context.Context, nodeID string) (ReadObservation, error) {
	if _, err := r.nodes.Get(ctx, nodeID); err != nil {
		return ReadObservation{}, err
	}
	result, err := r.runner.Run(ctx, nodeID, "xnode snapshot --json", nil)
	if err != nil {
		return ReadObservation{}, err
	}
	if result.ExitCode != 0 {
		return ReadObservation{}, fmt.Errorf("node observation exited with code %d", result.ExitCode)
	}
	o, err := ParseNodeSnapshot(result.Stdout)
	if err != nil {
		return ReadObservation{}, err
	}
	if o.Traffic.Error == nil && o.Traffic.Value.NodeID != nodeID || o.RuntimeConfirmation != nil && o.RuntimeConfirmation.Error == nil && o.RuntimeConfirmation.Value.NodeID != nodeID {
		return ReadObservation{}, fmt.Errorf("node observation target mismatch")
	}
	if c := o.NodeACycle; c != nil && c.Error == nil && c.Value.NodeID != nodeID {
		return ReadObservation{}, fmt.Errorf("node observation Node A cycle target mismatch")
	}
	return ReadObservation{Observation: o, ReadAt: time.Now().UTC()}, nil
}

const runtimeConfirmationCLI = "xnode snapshot --json --runtime-confirmation-only"

// ReadRuntimeConfirmation uses the dedicated live command when both Node
// components support it. An older CLI or Agent still reads one full snapshot.
func (r *NodeObservationReader) ReadRuntimeConfirmation(ctx context.Context, nodeID string) (ReadObservation, error) {
	if _, err := r.nodes.Get(ctx, nodeID); err != nil {
		return ReadObservation{}, err
	}
	result, err := r.runner.Run(ctx, nodeID, runtimeConfirmationCLI, nil)
	if stop := ctx.Err(); stop != nil {
		return ReadObservation{}, stop
	}
	if runtimeConfirmationUnsupported(result, err) {
		return r.ReadNodeObservation(ctx, nodeID)
	}
	if err != nil || result.ExitCode != 0 {
		return ReadObservation{}, errors.New("live runtime confirmation command failed")
	}
	section, err := parseRuntimeConfirmationResponse(result.Stdout)
	if err != nil {
		return ReadObservation{}, errors.New("invalid live runtime confirmation")
	}
	if section.Value.NodeID != nodeID {
		return ReadObservation{}, errors.New("live runtime confirmation target mismatch")
	}
	return ReadObservation{Observation: NodeObservation{RuntimeConfirmation: &section}, ReadAt: time.Now().UTC()}, nil
}

// Only the frozen flag diagnostic or the exact registry lookup miss proves
// that the lightweight collector did not run. No other failure is replayed.
func runtimeConfirmationUnsupported(result sshtransport.CommandResult, err error) bool {
	var exit *ssh.ExitError
	if result.ExitCode != 1 || !errors.As(err, &exit) || exit.ExitStatus() != 1 || exit.Signal() != "" {
		return false
	}
	const oldFlag = "flag provided but not defined: -runtime-confirmation-only\nUsage of snapshot:\n  -json\n    \tprint the raw snapshot response as JSON\nxnode: flag provided but not defined: -runtime-confirmation-only\n"
	if len(result.Stdout) == 0 {
		return bytes.Equal(result.Stderr, []byte(oldFlag))
	}
	return runtimeConfirmationUnavailableFrame(result.Stdout)
}

func runtimeConfirmationUnavailableFrame(raw []byte) bool {
	if !isRuntimeConfirmationFrame(raw) {
		return false
	}
	_, err := parseSnapshotEnvelope(raw)
	var miss *NodeSnapshotCommandError
	return errors.As(err, &miss) && miss.CommandError.Code == "node.ipc_command_not_found" &&
		miss.CommandError.Message == "command is not registered" &&
		slices.Equal(miss.CommandError.Context, []derrors.KeyValue{
			{Key: "event", Value: "COMMAND_NOT_FOUND"}, {Key: "command", Value: command.RuntimeConfirmationCommand},
		})
}
