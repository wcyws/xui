package main

import (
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

// cmdBootstrap implements `xnode bootstrap`. By default it performs the full
// InitNode orchestration. With -dry-run it writes the systemd unit but skips the
// daemon-reload, giving a no-host-mutation smoke for the units step; combined
// with a temp-staged agent binary and the production paths it still creates
// directories and installs the agent, so prefer running dry-run in environments
// where daemon-reload must not run.
func cmdBootstrap(args []string) error {
	fs := flag.NewFlagSet("bootstrap", flag.ContinueOnError)
	agentBinary := fs.String("agent-binary", "", "source xnode-agent binary to install")
	serviceUser := fs.String("service-user", "", "systemd unit User (defaults to xui)")
	udsSocket := fs.String("uds-socket", "", "agent UDS path (defaults to /run/xui/agent.sock)")
	dryRun := fs.Bool("dry-run", false, "write units but skip the daemon-reload (smoke)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	b := install.NewBootstrapper()
	cfg := install.InitNodeConfig{
		AgentBinary: *agentBinary,
		ServiceUser: *serviceUser,
		UDSSocket:   *udsSocket,
		DryRun:      *dryRun,
	}
	res := b.InitNode(cfg)
	if res.IsErr() {
		return res.Err()
	}
	printInitResult(stdout, res.Value())
	return nil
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
	fmt.Fprintln(w, "bootstrap complete")
	fmt.Fprintf(w, "  steps: %s\n", strings.Join(r.Steps, ", "))
	fmt.Fprintf(w, "  os:    %s %s (%s)\n", r.Environment.OS, r.Environment.OSVersion, r.Environment.Arch)
	fmt.Fprintf(w, "  dirs created: %d\n", len(r.Layout.Created))
	if r.Agent.Binary != "" {
		fmt.Fprintf(w, "  agent: %s version=%s replaced=%v\n", r.Agent.Binary, r.Agent.Version, r.Agent.Replaced)
	}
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
