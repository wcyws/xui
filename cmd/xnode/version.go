// Package main implements the xnode bootstrap CLI (cmd/xnode). It is the actor
// for the N00 install/bootstrap Functions: it wires user-facing subcommands to
// the internal/node/install package and prints structured results.
//
// Commands:
//
//	xnode version                      - print the xnode binary version
//	xnode snapshot --json              - forward the Agent snapshot response
//	xnode traffic eligibility apply --json - apply eligibility JSON from stdin
//	xnode deploy apply --json --bundle <absolute-path> - apply an uploaded Bundle
//	xnode detect                       - N00-F05: print the detected environment
//	xnode init [flags]                 - N00-F01: initialize identity/state and install
//	xnode bootstrap [flags]            - N00-F01: compatibility alias for init
//	  -agent-binary string             - source xnode-agent binary to install
//	  -service-user string             - systemd unit User (default "xui")
//	  -dry-run                         - write units but skip daemon-reload (smoke)
//	xnode upgrade -agent-binary string - N00-F06: atomically upgrade the agent
//
// The CLI deliberately depends only on the standard library and the internal
// install, agent, and contracts packages. It does not import any controller,
// IPC, or state code.
package main

import (
	"fmt"
	"io"
	"os"
)

// xnodeVersion is the version reported by `xnode version`. It is a build-time
// constant overridden via -ldflags; the default carries a dev marker.
var xnodeVersion = "0.0.0-dev"

// stdout is the writer the CLI prints to. It is a package variable so tests can
// capture output without touching the real os.Stdout.
var stdout io.Writer = os.Stdout

// stderr is the writer used for flag diagnostics and command failures. Keeping
// it injectable lets tests prove that JSON stdout remains clean on errors.
var stderr io.Writer = os.Stderr

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(stderr, "xnode:", err)
		os.Exit(1)
	}
}

// run dispatches a subcommand. It is split out of main so it can be tested.
func run(args []string) error {
	if len(args) == 0 {
		printUsage(stdout)
		return nil
	}
	switch args[0] {
	case "version", "-v", "--version":
		fmt.Fprintln(stdout, "xnode", xnodeVersion)
		return nil
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	case "agent":
		return cmdAgent(args[1:])
	case "system":
		return cmdSystem(args[1:])
	case "snapshot":
		return cmdSnapshot(args[1:])
	case "traffic":
		return cmdTraffic(args[1:])
	case "state":
		return cmdState(args[1:])
	case "cert":
		return cmdCert(args[1:])
	case "core":
		return cmdCore(args[1:])
	case "deploy":
		return cmdDeploy(args[1:])
	case "detect":
		return cmdDetect(args[1:])
	case "init":
		return cmdInit(args[1:])
	case "bootstrap-managed":
		return cmdManagedBootstrap(args[1:])
	case "update-managed":
		return cmdManagementUpdate(args[1:])
	case "bootstrap":
		return cmdBootstrap(args[1:])
	case "upgrade":
		return cmdUpgrade(args[1:])
	default:
		return fmt.Errorf("unknown command %q (see `xnode help`)", args[0])
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `usage: xnode <command> [flags]

commands:
  version                print the xnode version
  agent health --json    query Agent and Core management health
  system command --json  execute a confirmed command through the root Agent
  snapshot --json        forward the Agent snapshot response
  state <action> --json   complete Node package export/preview/prepare/import/status
  cert policy apply --json
                         receive certificate policy from JSON stdin
  cert issue --json      issue the explicitly selected certificate profile
  cert renew --json      force renew the explicitly selected profile
  traffic policy apply --json
                         apply Node quota from JSON stdin through the Agent
  traffic eligibility apply --json
                         apply eligibility from JSON stdin through the Agent
  deploy apply --json --bundle <absolute-path>
                         apply an uploaded Bundle through the Agent
  core install --json    install a fixed trusted Core from private stdin
  detect                 detect and print the node environment (read-only)
  init                   initialize the node and persist its exact identity
  bootstrap              compatibility alias for init
  upgrade                atomically upgrade the installed agent binary
  help                   show this help`)
}
