package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/node/agent"
)

func cmdTrafficReset(args []string) error {
	fs := flag.NewFlagSet("traffic reset", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOutput := fs.Bool("json", false, "print the raw Agent response as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || !*jsonOutput {
		return errors.New("traffic reset requires --json")
	}
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	if _, err := traffic.DecodeNodeResetRequest(raw); err != nil {
		return err
	}
	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return fmt.Errorf("load Agent config: %w", err)
	}
	response, envelope, err := forwardCommand(cfg.IPCSocketPath, traffic.NodeResetCommand, raw)
	if err != nil {
		return err
	}
	n, err := stdout.Write(response)
	if err != nil {
		return err
	}
	if n != len(response) {
		return io.ErrShortWrite
	}
	if !*envelope.OK {
		if envelope.Error == nil {
			return errors.New("traffic reset failed without error envelope")
		}
		return fmt.Errorf("traffic reset failed: %s: %s", envelope.Error.Code, envelope.Error.Message)
	}
	return nil
}
