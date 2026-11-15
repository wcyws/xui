package main

import (
	"errors"
	"flag"
	"io"
	"os"

	contract "github.com/wcyws/xui/internal/contracts/systemops"
	"github.com/wcyws/xui/internal/node/agent"
)

func cmdSystem(args []string) error {
	if len(args) == 0 || args[0] != "command" {
		return errors.New("system requires command")
	}
	fs := flag.NewFlagSet("system command", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOutput := fs.Bool("json", false, "print the unary system command response")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if !*jsonOutput || fs.NArg() != 0 {
		return errors.New("system command requires --json only")
	}
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.New("system command input could not be read")
	}
	if _, err := contract.DecodeCommandRequest(raw); err != nil {
		return err
	}
	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return err
	}
	response, envelope, err := forwardCommand(cfg.IPCSocketPath, contract.Command, raw)
	if err != nil {
		return err
	}
	if err := writeSnapshotResponse(response); err != nil {
		return err
	}
	if !*envelope.OK {
		return errors.New("Agent system command failed; see domain result")
	}
	return nil
}
