// Package main implements the xnode bootstrap CLI (cmd/xnode). It is the actor
// for the N00 install/bootstrap Functions: it wires user-facing subcommands to
// the internal/node/install package and prints structured results.
//
// Commands:
//
//	xnode version                      - print the xnode binary version
//	xnode detect                       - N00-F05: print the detected environment
//	xnode bootstrap [flags]            - N00-F01: detect+dirs+agent+units
//	  -agent-binary string             - source xnode-agent binary to install
//	  -service-user string             - systemd unit User (default "xui")
//	  -uds-socket string               - agent UDS path (default /run/xui/agent.sock)
//	  -dry-run                         - write units but skip daemon-reload (smoke)
//	xnode upgrade -agent-binary string - N00-F06: atomically upgrade the agent
//
// The CLI deliberately depends only on the standard library and the internal
// install + contracts packages. It does not import any controller, agent, ipc,
// or state code.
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

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "xnode:", err)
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
	case "detect":
		return cmdDetect(args[1:])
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
  detect                 detect and print the node environment (read-only)
  bootstrap              initialize the node: directories, agent, systemd units
  upgrade                atomically upgrade the installed agent binary
  help                   show this help`)
}
