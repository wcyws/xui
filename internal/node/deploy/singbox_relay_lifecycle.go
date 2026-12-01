package deploy

import (
	"context"
	"database/sql"
	"errors"
	"net"

	"github.com/wcyws/xui/internal/node/singbox/accountingrelay"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
)

// StartSingBoxAccounting binds an internal listener, restores any applied
// source and returns a shutdown function that drains all active commits.
func (s *SingBoxApplyService) StartSingBoxAccounting(ctx context.Context, nodeID, dbPath string, db *sql.DB, store *statepolicy.EligibilityStore, policies *statepolicy.Repository) (func(), error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	d := s.configureRuntime(ctx, nodeID, dbPath, db, listener, store, policies)
	done := make(chan struct{})
	go func() {
		defer close(done)
		err := accountingrelay.Serve(ctx, listener, func(ctx context.Context, user, password string) (accountingrelay.Flow, error) {
			flow, err := d.forwarding.authorize(ctx, user, password)
			if err != nil {
				return accountingrelay.Flow{}, err
			}
			return accountingrelay.Flow{Context: flow.ctx, Dial: flow.dial, Done: flow.done, Record: func(value accountingrelay.Observation) error {
				return flow.record(counters.ForwardedTraffic{
					Inbound:  counters.TrafficDelta{Uplink: value.IngressUp, Downlink: value.IngressDown},
					Outbound: counters.TrafficDelta{Uplink: value.EgressUp, Downlink: value.EgressDown},
				})
			}}, nil
		})
		if ctx.Err() == nil {
			d.forwarding.mu.Lock()
			d.forwarding.listenerErr = errors.Join(errors.New("sing-box accounting listener stopped"), err)
			d.forwarding.mu.Unlock()
			d.forwarding.stop()
		}
	}()
	closeRelay := func() {
		cancel()
		_ = listener.Close()
		d.forwarding.stop()
		<-done
	}
	if err := d.recoverAtStartup(ctx); err != nil {
		closeRelay()
		s.singBoxRuntime = nil
		return nil, err
	}
	return closeRelay, nil
}

func (s *SingBoxApplyService) SingBoxAccountingReady() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.singBoxRuntime == nil {
		return false
	}
	f := s.singBoxRuntime.forwarding
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.listenerErr == nil && f.failed == nil
}

func (s *SingBoxApplyService) SingBoxAccountingApplied() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.singBoxRuntime != nil && s.singBoxRuntime.current != nil
}
