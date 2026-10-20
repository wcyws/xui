//go:build linux

package telemetry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/wcyws/xui/internal/controller/nodes"
)

const EventNodePollSchedule = "NODE_POLL_SCHEDULE"

// NodePollingScheduler pulls every persisted Node through the existing snapshot poller.
type NodePollingScheduler struct {
	source nodes.NodeLister
	poller *NodeSnapshotPoller
	done   chan struct{}
}

func NewNodePollingScheduler(source nodes.NodeLister, poller *NodeSnapshotPoller) *NodePollingScheduler {
	return &NodePollingScheduler{source: source, poller: poller}
}

// ScheduleNodePolling verifies the first persisted list before starting background work.
// A nil result means the loop started, not that any Node was polled successfully.
func (s *NodePollingScheduler) ScheduleNodePolling(ctx context.Context) error {
	if ctx == nil {
		return errors.New("schedule node polling: context is nil")
	}
	if s == nil || s.source == nil || s.poller == nil {
		return errors.New("schedule node polling: required dependency is nil")
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("schedule node polling: %w", err)
	}

	first, err := s.source.List(ctx, nodes.NodeFilter{})
	if err != nil {
		return fmt.Errorf("schedule node polling: list nodes: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("schedule node polling: %w", err)
	}

	s.done = make(chan struct{})
	go func() {
		defer close(s.done)
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		s.run(ctx, first, ticker.C)
	}()
	return nil
}

// Wait is the completion barrier after the caller cancels the scheduling
// context. Schedule returning nil alone only means the loop was started.
func (s *NodePollingScheduler) Wait() {
	if s != nil && s.done != nil {
		<-s.done
	}
}

func (s *NodePollingScheduler) run(ctx context.Context, first []nodes.Node, ticks <-chan time.Time) {
	s.pollNodes(ctx, first)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			if ctx.Err() != nil {
				return
			}
			current, err := s.source.List(ctx, nodes.NodeFilter{})
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				slog.ErrorContext(ctx, EventNodePollSchedule, "phase", "list", "cause", err)
				continue
			}
			s.pollNodes(ctx, current)
		}
	}
}

func (s *NodePollingScheduler) pollNodes(ctx context.Context, list []nodes.Node) {
	for _, node := range list {
		if ctx.Err() != nil {
			return
		}
		if _, err := s.poller.PollNode(ctx, node.ID); err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.ErrorContext(ctx, EventNodePollSchedule, "phase", "poll", "node_id", node.ID, "cause", err)
		}
	}
}
