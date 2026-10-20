package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/cert"
)

func cmdCert(args []string) error {
	if len(args) == 0 {
		return errors.New("cert requires policy apply, issue, or renew --json")
	}
	name := args[0]
	rest := args[1:]
	if name == "policy" {
		if len(rest) == 0 || rest[0] != "apply" {
			return errors.New("cert policy requires apply --json")
		}
		rest = rest[1:]
	}
	fs := flag.NewFlagSet("cert "+name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOutput := fs.Bool("json", false, "print the raw Agent response")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if fs.NArg() != 0 || !*jsonOutput {
		return errors.New("cert requires --json")
	}
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	commandName := ""
	switch name {
	case "policy":
		commandName = cert.PolicyCommand
		_, err = cert.DecodePolicy(raw)
	case "issue":
		commandName = cert.IssueCommand
		_, err = cert.DecodeProfileRequest(raw)
	case "renew":
		commandName = cert.RenewCommand
		_, err = cert.DecodeRenewRequest(raw)
	default:
		return errors.New("unknown cert command")
	}
	if err != nil {
		return errors.New("invalid certificate request")
	}
	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return fmt.Errorf("load Agent config: %w", err)
	}
	response, envelope, err := forwardCommand(cfg.IPCSocketPath, commandName, raw)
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
		return errors.New("certificate operation failed; read response data")
	}
	return nil
}
