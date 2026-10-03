package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/agent"
)

func cmdTraffic(args []string) error {
	if len(args) < 2 || args[0] != "eligibility" || args[1] != "apply" {
		return errors.New("traffic requires eligibility apply --json")
	}
	fs := flag.NewFlagSet("traffic eligibility apply", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOutput := fs.Bool("json", false, "print the raw Agent response as JSON")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	if fs.NArg() != 0 || !*jsonOutput {
		return errors.New("traffic eligibility apply requires --json")
	}
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	if _, err := trafficpolicy.DecodeEligibilityRequest(raw); err != nil {
		return err
	}
	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return fmt.Errorf("load Agent config: %w", err)
	}
	response, envelope, err := forwardCommand(cfg.IPCSocketPath, trafficpolicy.EligibilityCommand, raw)
	if err != nil {
		return err
	}
	written, err := stdout.Write(response)
	if err != nil {
		return err
	}
	if written != len(response) {
		return io.ErrShortWrite
	}
	if !*envelope.OK {
		if envelope.Error == nil {
			return errors.New("eligibility apply failed without error envelope")
		}
		return fmt.Errorf("eligibility apply failed: %s: %s", envelope.Error.Code, envelope.Error.Message)
	}
	return nil
}
