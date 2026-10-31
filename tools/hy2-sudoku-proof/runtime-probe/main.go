package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/wcyws/xui/internal/node/xray"
)

// Read the running process through production commands and /proc, without
// replacing the command runner or invoking Agent recovery on a read failure.
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p := xray.NewRuntimeStatusProvider()
	for i := 0; i < 3; i++ {
		configured, err := p.GetLoadedCore(ctx)
		if err != nil {
			fail(i, "GetLoadedCore", err)
		}
		if configured.Binary != os.Args[1] || configured.ConfigPath != os.Args[2] {
			fail(i, "GetLoadedCore", errors.New("loaded binding differs from original running Core"))
		}
		boot, err := p.GetXrayBootID(ctx)
		if err != nil {
			fail(i, "GetXrayBootID", err)
		}
		if boot != os.Args[3] {
			fail(i, "GetXrayBootID", fmt.Errorf("running identity changed: %s", boot))
		}
		b, _ := json.Marshal(map[string]any{"iteration": i, "loaded": configured, "boot_id": boot})
		fmt.Println(string(b))
		time.Sleep(250 * time.Millisecond)
	}
}

func fail(iteration int, phase string, err error) {
	record := map[string]any{"iteration": iteration, "phase": phase, "error": err.Error()}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		record["child_exit"] = exit.ExitCode()
		record["child_state"] = exit.ProcessState.String()
		record["child_stderr"] = string(exit.Stderr)
	}
	b, _ := json.Marshal(record)
	fmt.Println(string(b))
	os.Exit(1)
}
