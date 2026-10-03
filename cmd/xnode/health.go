package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"

	"github.com/wcyws/xui/internal/node/agent"
)

func cmdAgent(args []string) error {
	if len(args) == 0 || args[0] != "health" {
		return errors.New("expected xnode agent health --json")
	}
	fs := flag.NewFlagSet("agent health", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOutput := fs.Bool("json", false, "print raw Agent health response")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if !*jsonOutput || fs.NArg() != 0 {
		return errors.New("expected xnode agent health --json")
	}
	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return fmt.Errorf("load Agent config: %w", err)
	}
	raw, envelope, err := forwardCommand(cfg.IPCSocketPath, "agent.health", json.RawMessage(`{}`))
	if err != nil {
		return err
	}
	if err := writeSnapshotResponse(raw); err != nil {
		return err
	}
	if !*envelope.OK {
		return fmt.Errorf("agent health failed: %v", envelope.Error)
	}
	return nil
}
