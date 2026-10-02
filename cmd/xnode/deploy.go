package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/wcyws/xui/internal/node/agent"
)

func cmdDeploy(args []string) error {
	if len(args) == 0 || args[0] != "apply" {
		return errors.New("deploy requires 'apply --json --bundle /absolute/path/to/bundle.json'")
	}
	fs := flag.NewFlagSet("deploy apply", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOutput := fs.Bool("json", false, "print the raw Agent response as JSON")
	bundlePath := fs.String("bundle", "", "absolute path to the uploaded Bundle")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 || !*jsonOutput || !filepath.IsAbs(*bundlePath) {
		return errors.New("deploy apply requires --json and --bundle /absolute/path/to/bundle.json")
	}
	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		return fmt.Errorf("load Agent config: %w", err)
	}
	payload, err := json.Marshal(struct {
		BundlePath string `json:"bundle_path"`
	}{*bundlePath})
	if err != nil {
		return err
	}
	response, envelope, err := forwardCommand(cfg.IPCSocketPath, "deploy.apply", payload)
	if err != nil {
		return err
	}
	written, err := stdout.Write(response)
	if err != nil {
		return fmt.Errorf("write deploy.apply response: %w", err)
	}
	if written != len(response) {
		return io.ErrShortWrite
	}
	if !*envelope.OK {
		if envelope.Error == nil {
			return errors.New("deploy.apply failed without an error envelope")
		}
		return fmt.Errorf("deploy.apply failed: %s: %s", envelope.Error.Code, envelope.Error.Message)
	}
	return nil
}
