//go:build linux

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/wcyws/xui/internal/node/agent"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := agent.LoadAgentConfig()
	if err != nil {
		err = fmt.Errorf("load Agent config: %w", err)
	} else {
		err = agent.RunAgent(ctx, cfg)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, fmt.Errorf("run xnode-agent: %w", err))
		os.Exit(1)
	}
}
