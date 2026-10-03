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
	if len(args) > 0 && args[0] == "reset" {
		return cmdTrafficReset(args[1:])
	}
	if len(args) < 2 || (args[0] != "eligibility" && args[0] != "policy") || args[1] != "apply" {
		return errors.New("traffic requires eligibility or policy apply --json")
	}
	fs := flag.NewFlagSet("traffic "+args[0]+" apply", flag.ContinueOnError)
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
	commandName := trafficpolicy.EligibilityCommand
	if args[0] == "policy" {
		commandName = trafficpolicy.NodeQuotaCommand
		_, err = trafficpolicy.DecodeNodeQuotaRequest(raw)
	} else {
		_, err = trafficpolicy.DecodeEligibilityRequest(raw)
	}
	if err != nil {
		return err
	}
	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return fmt.Errorf("load Agent config: %w", err)
	}
	response, envelope, err := forwardCommand(cfg.IPCSocketPath, commandName, raw)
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
			return errors.New("traffic apply failed without error envelope")
		}
		return fmt.Errorf("traffic apply failed: %s: %s", envelope.Error.Code, envelope.Error.Message)
	}
	return nil
}
