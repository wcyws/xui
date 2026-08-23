package xray

import (
	"context"
	"fmt"
	"strconv"
)

// LogChunk is the captured output of a read-only Xray journal query.
type LogChunk struct {
	Content string
}

// ReadRecentLogs returns the requested recent entries from the fixed P0 Xray
// service journal without changing service or process state.
func (p *RuntimeStatusProvider) ReadRecentLogs(ctx context.Context, lines int) (LogChunk, error) {
	if lines <= 0 {
		return LogChunk{}, readRecentLogsError("validate", fmt.Errorf("lines must be greater than zero: %d", lines))
	}

	output, err := p.runner.Output(
		ctx,
		"journalctl",
		"-u",
		runtimeStatusUnit,
		"-n",
		strconv.Itoa(lines),
		"--no-pager",
	)
	if err != nil {
		return LogChunk{}, readRecentLogsError("journalctl", err)
	}

	return LogChunk{Content: string(output)}, nil
}

func readRecentLogsError(phase string, cause error) error {
	return fmt.Errorf(
		"xray logs: module=xray function=ReadRecentLogs unit=%q phase=%s: %w",
		runtimeStatusUnit,
		phase,
		cause,
	)
}
