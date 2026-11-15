package systemops

import (
	"os"
	"testing"

	contract "github.com/wcyws/xui/internal/contracts/systemops"
)

func TestSystemCommandRealShell(t *testing.T) {
	s := NewCommandService("node-test")
	request := contract.CommandRequest{NodeID: "node-test", TaskID: "task-test", Command: `cat; printf 'stderr-独立\n' >&2; exit 23`, Stdin: []byte("stdin-独立 ' \" \\ end\n")}
	r, err := s.RunCustomCommand(t.Context(), request)
	if os.Geteuid() != 0 {
		if err == nil || r.Started || r.ExitCode != nil || r.ErrorCode != "command.root_required" {
			t.Fatal("unprivileged rejection", r, err)
		}
		return
	}
	if err == nil || !r.Started || r.ExitCode == nil || *r.ExitCode != 23 || !r.OutputComplete || string(r.Stdout) != "stdin-独立 ' \" \\ end\n" || string(r.Stderr) != "stderr-独立\n" {
		t.Fatal(r, err)
	}
	request.Command = `printf 'prefix'; kill -TERM $$`
	r, err = s.RunCustomCommand(t.Context(), request)
	if err == nil || r.ExitCode != nil || r.OutputComplete || string(r.Stdout) != "prefix" || r.ErrorCode != "command.exit_unknown" {
		t.Fatal("signal invented exit", r, err)
	}
}
