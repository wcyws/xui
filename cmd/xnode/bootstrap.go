package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/node/install"
)

// cmdDetect implements `xnode detect`. It runs the production environment
// detector and prints the report. It is read-only and never mutates the host,
// so it is the recommended host-touching smoke.
func cmdDetect(args []string) error {
	fs := flag.NewFlagSet("detect", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	res := install.NewEnvironmentDetector().Detect()
	if res.IsErr() {
		return res.Err()
	}
	printEnvironmentReport(stdout, res.Value())
	return nil
}

// cmdBootstrap implements the compatibility `xnode bootstrap` entrypoint. It
// shares the parser, config and printer with the canonical `xnode init` command.
func cmdBootstrap(args []string) error { return cmdInitNamed("bootstrap", args) }

// cmdInit implements the canonical `xnode init` entrypoint. By default it
// performs the full InitNode orchestration. With -dry-run it writes the
// systemd unit but skips daemon-reload, allowing a temp-rooted CLI smoke.
func cmdInit(args []string) error { return cmdInitNamed("init", args) }

func cmdInitNamed(command string, args []string) error {
	cfg, jsonOutput, err := parseInitConfig(command, args)
	if err != nil {
		return err
	}

	b := install.NewBootstrapper()
	out, initErr := b.InitNodeDetailed(cfg)
	if initErr != nil && cfg.CoreType == "" {
		return initErr
	}
	if jsonOutput {
		if err := printInitResultJSON(stdout, out); err != nil {
			return err
		}
	} else if initErr == nil {
		printInitResult(stdout, out)
	}
	if initErr != nil {
		return initErr
	}
	return nil
}

func parseInitConfig(command string, args []string) (install.InitNodeConfig, bool, error) {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(stderr)
	coreType := fs.String("core-type", "", "explicit management Core type")
	apiAddress := fs.String("api-address", "", "explicit loopback management API")
	agentBinary := fs.String("agent-binary", "", "source xnode-agent binary to install")
	serviceUser := fs.String("service-user", "", "systemd unit User (defaults to xui)")
	dryRun := fs.Bool("dry-run", false, "write units but skip the daemon-reload (smoke)")
	nodeID := fs.String("node-id", "", "authoritative exact Node ID (required)")
	stateDBPath := fs.String("state-db", "", "state database path (defaults to <var>/state.db)")
	root := fs.String("root", "", "layout root override (defaults to /)")
	jsonOutput := fs.Bool("json", false, "print only the InitResult JSON")
	if err := fs.Parse(args); err != nil {
		return install.InitNodeConfig{}, false, err
	}
	return install.InitNodeConfig{
		CoreType: *coreType, APIAddress: *apiAddress,
		NodeID:      *nodeID,
		AgentBinary: *agentBinary,
		ServiceUser: *serviceUser,
		DryRun:      *dryRun,
		StateDBPath: *stateDBPath,
		Root:        *root,
	}, *jsonOutput, nil
}

// cmdUpgrade implements `xnode upgrade -agent-binary <path>`.
func cmdUpgrade(args []string) error {
	fs := flag.NewFlagSet("upgrade", flag.ContinueOnError)
	agentBinary := fs.String("agent-binary", "", "new xnode-agent binary to upgrade to")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *agentBinary == "" {
		return fmt.Errorf("upgrade requires -agent-binary")
	}
	res, err := install.NewUpgrader().Upgrade(*agentBinary)
	if err != nil {
		return err
	}
	printUpgradeResult(stdout, *res)
	return nil
}

// ---- printers ----

func printEnvironmentReport(w io.Writer, r install.EnvironmentReport) {
	fmt.Fprintln(w, "environment:")
	fmt.Fprintf(w, "  os:        %s %s\n", r.OS, r.OSVersion)
	fmt.Fprintf(w, "  family:    %s\n", r.OSFamily)
	fmt.Fprintf(w, "  kernel:    %s\n", r.Kernel)
	fmt.Fprintf(w, "  arch:      %s\n", r.Arch)
	fmt.Fprintf(w, "  systemd:   available=%v (%s) unit_dir=%s\n", r.Systemd.Available, r.Systemd.Reason, r.Systemd.UnitDir)
	fmt.Fprintf(w, "  root:      %v\n", r.IsRoot)
	fmt.Fprintln(w, "  paths:")
	for _, k := range orderedKeys(r.Paths) {
		fmt.Fprintf(w, "    %-10s %s\n", k, r.Paths[k])
	}
	fmt.Fprintf(w, "  detected:  %s\n", r.DetectedAt.Format(time.RFC3339))
}

func printInitResult(w io.Writer, r install.InitResult) {
	fmt.Fprintln(w, "node initialization complete")
	fmt.Fprintf(w, "  canonical Agent configuration: %v\n", r.AgentConfigWritten)
	fmt.Fprintf(w, "  steps: %s\n", strings.Join(r.Steps, ", "))
	fmt.Fprintf(w, "  os:    %s %s (%s)\n", r.Environment.OS, r.Environment.OSVersion, r.Environment.Arch)
	fmt.Fprintf(w, "  dirs created: %d\n", len(r.Layout.Created))
	if r.Agent.Binary != "" {
		fmt.Fprintf(w, "  agent: %s version=%s replaced=%v\n", r.Agent.Binary, r.Agent.Version, r.Agent.Replaced)
	}
}

func printInitResultJSON(w io.Writer, r install.InitResult) error {
	return json.NewEncoder(w).Encode(r)
}

func printUpgradeResult(w io.Writer, r install.UpgradeResult) {
	fmt.Fprintln(w, "upgrade complete")
	fmt.Fprintf(w, "  binary:       %s\n", r.Binary)
	fmt.Fprintf(w, "  old version:  %s\n", r.OldVersion)
	fmt.Fprintf(w, "  new version:  %s\n", r.NewVersion)
	fmt.Fprintf(w, "  replaced:     %v\n", r.Replaced)
	fmt.Fprintf(w, "  rolled back:  %v\n", r.RolledBack)
}

// orderedKeys returns the standard layout-name order for stable printing.
func orderedKeys(m map[string]string) []string {
	order := []string{"bin", "etc", "etc/agent", "var", "opt", "run", "log", "units"}
	out := make([]string, 0, len(order))
	for _, k := range order {
		if _, ok := m[k]; ok {
			out = append(out, k)
		}
	}
	return out
}
