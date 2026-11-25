package systemops

import (
	"context"
	"fmt"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// CoreServiceLogs is one read of the selected node's service journal. ReadAt
// is the center's read time; Content retains the node's UTC journal entries.
type CoreServiceLogs struct {
	NodeID  string    `json:"node_id"`
	Core    string    `json:"core"`
	Unit    string    `json:"unit"`
	ReadAt  time.Time `json:"read_at"`
	Content string    `json:"content"`
}

type CoreServiceLogReader struct {
	runner CommandRunner
}

func NewCoreServiceLogReader(runner CommandRunner) *CoreServiceLogReader {
	return &CoreServiceLogReader{runner: runner}
}

// ReadCoreServiceLogs reads the most recent 50 entries from a fixed managed
// service, using the existing authenticated SSH connection for the node.
func (r *CoreServiceLogReader) ReadCoreServiceLogs(ctx context.Context, nodeID, core string) (CoreServiceLogs, error) {
	const op = "systemops.CoreServiceLogReader.ReadCoreServiceLogs"
	if nodeID == "" {
		return CoreServiceLogs{}, derrors.Invalid("node ID is required", op)
	}
	var unit string
	switch core {
	case "xray":
		unit = "xray.service"
	case "sing-box":
		unit = "sing-box.service"
	default:
		return CoreServiceLogs{}, derrors.Invalid("select xray or sing-box", op)
	}
	output, err := r.runner.Run(ctx, nodeID, "journalctl -u "+unit+" -n 50 --no-pager --utc -o short-iso-precise", nil)
	if err != nil {
		return CoreServiceLogs{}, derrors.Wrap(err, derrors.CodeUnavailable, "core service journal read failed")
	}
	if output.ExitCode != 0 {
		return CoreServiceLogs{}, derrors.Unavailable(fmt.Sprintf("core service journal query exited with status %d", output.ExitCode), op)
	}
	return CoreServiceLogs{NodeID: nodeID, Core: core, Unit: unit, ReadAt: time.Now().UTC(), Content: string(output.Stdout)}, nil
}
