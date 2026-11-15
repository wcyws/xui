package systemops

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"

	contract "github.com/wcyws/xui/internal/contracts/systemops"
)

type CommandService struct{ nodeID string }

func NewCommandService(nodeID string) *CommandService { return &CommandService{nodeID: nodeID} }

func (s *CommandService) RunCustomCommand(ctx context.Context, request contract.CommandRequest) (contract.CommandResult, error) {
	r := contract.CommandResult{NodeID: s.nodeID, TaskID: request.TaskID, Stdout: []byte{}, Stderr: []byte{}}
	if request.NodeID != s.nodeID {
		return r, errors.New("system command Node identity mismatch")
	}
	if os.Geteuid() != 0 {
		r.ErrorCode = "command.root_required"
		return r, errors.New("system command requires root Agent")
	}
	if err := ctx.Err(); err != nil {
		r.ErrorCode = "command.cancelled"
		return r, err
	}
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", request.Command)
	// A process group keeps cancellation bounded even when the shell has a
	// child holding the output pipes. It belongs solely to this invocation.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.Stdin = bytes.NewReader(request.Stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Start(); err != nil {
		r.ErrorCode = "command.start_failed"
		return r, errors.Join(errors.New("system command child could not start"), err)
	}
	r.Started = true
	err := cmd.Wait()
	r.Stdout = append(r.Stdout, stdout.Bytes()...)
	r.Stderr = append(r.Stderr, stderr.Bytes()...)
	if state, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && state.Exited() && cmd.ProcessState.ExitCode() >= 0 {
		code := cmd.ProcessState.ExitCode()
		r.ExitCode = &code
		r.OutputComplete = true
		if code != 0 {
			r.ErrorCode = "command.nonzero_exit"
		}
	} else {
		r.ErrorCode = "command.exit_unknown"
	}
	return r, err
}
