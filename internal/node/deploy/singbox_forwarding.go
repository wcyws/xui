package deploy

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"sync"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/traffic"
)

// singBoxForwarding is the continuous owner of admission and writes to the
// existing local traffic ledger. Deployment holds its separate operation lock
// while parking sessions. Active pumps can still commit while that lock is held.
type singBoxForwarding struct {
	mu          sync.Mutex
	wg          sync.WaitGroup
	ctx         context.Context
	generation  context.Context
	cancel      context.CancelFunc
	config      singBoxAccountingConfig
	nodeID      string
	counter     *counters.CounterRepo
	policy      trafficpolicy.TrafficPolicyDocument
	cycle       int64
	eligibility map[string]trafficpolicy.ClientEligibility
	accepting   bool
	failed      error
	listenerErr error
	connections map[*singBoxForwardedFlow]struct{}
}

type singBoxForwardedFlow struct {
	clientID string
	cancel   context.CancelFunc
	timer    *time.Timer
}

func newSingBoxForwarding(ctx context.Context, nodeID string, counter *counters.CounterRepo) *singBoxForwarding {
	return &singBoxForwarding{ctx: ctx, nodeID: nodeID, counter: counter, connections: make(map[*singBoxForwardedFlow]struct{})}
}

func (f *singBoxForwarding) stop() {
	f.mu.Lock()
	f.accepting = false
	if f.cancel != nil {
		f.cancel()
	}
	f.mu.Unlock()
	f.wg.Wait()
}

func (f *singBoxForwarding) start(config singBoxAccountingConfig, policy trafficpolicy.TrafficPolicyDocument, cycle int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listenerErr != nil {
		return f.listenerErr
	}
	f.activate(config, policy, cycle)
	return nil
}

// activate publishes this generation while the forwarding lock is held.
func (f *singBoxForwarding) activate(config singBoxAccountingConfig, policy trafficpolicy.TrafficPolicyDocument, cycle int64) {
	f.generation, f.cancel = context.WithCancel(f.ctx)
	f.config = config
	f.setPolicy(policy, cycle)
	f.accepting, f.failed = true, nil
}

func (f *singBoxForwarding) closeDenied() {
	now := time.Now()
	for session := range f.connections {
		if !f.allowed(session.clientID, now) {
			session.cancel()
		}
	}
}

func (f *singBoxForwarding) setPolicy(policy trafficpolicy.TrafficPolicyDocument, cycle int64) {
	f.policy, f.cycle = policy, cycle
	f.eligibility = make(map[string]trafficpolicy.ClientEligibility, len(policy.ClientEligibilities))
	for _, entry := range policy.ClientEligibilities {
		f.eligibility[entry.ClientID] = entry
	}
	f.closeDenied()
	for session := range f.connections {
		session.setExpiry(f.eligibility[session.clientID].ExpiresAt)
	}
}

func (s *singBoxForwardedFlow) setExpiry(expiresAt *time.Time) {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if expiresAt != nil {
		s.timer = time.AfterFunc(time.Until(*expiresAt), s.cancel)
	}
}

func (f *singBoxForwarding) allowed(clientID string, now time.Time) bool {
	if f.cycle >= *f.policy.NodeQuotaBytes {
		return false
	}
	eligibility := f.eligibility[clientID]
	return eligibility.Eligible && (eligibility.ExpiresAt == nil || now.Before(*eligibility.ExpiresAt))
}

type singBoxRelayFlow struct {
	ctx    context.Context
	dial   func(context.Context, string, string) (net.Conn, error)
	record func(counters.ForwardedTraffic) error
	done   func()
}

func (f *singBoxForwarding) authorize(ctx context.Context, user, password string) (singBoxRelayFlow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	member, ok := f.config.members[user]
	if !f.accepting || f.failed != nil || !ok || subtle.ConstantTimeCompare([]byte(member.password), []byte(password)) != 1 || !f.allowed(member.clientID, time.Now()) {
		return singBoxRelayFlow{}, errors.New("sing-box forwarding admission denied")
	}
	sessionCtx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(f.generation, cancel)
	session := &singBoxForwardedFlow{clientID: member.clientID, cancel: cancel}
	session.setExpiry(f.eligibility[member.clientID].ExpiresAt)
	f.connections[session] = struct{}{}
	f.wg.Add(1)
	config := f.config
	return singBoxRelayFlow{
		ctx:  sessionCtx,
		dial: config.dial,
		record: func(event counters.ForwardedTraffic) error {
			return f.record(member.clientID, config, event)
		},
		done: func() {
			stop()
			cancel()
			f.mu.Lock()
			session.setExpiry(nil)
			delete(f.connections, session)
			f.mu.Unlock()
			f.wg.Done()
		},
	}, nil
}

func (f *singBoxForwarding) record(clientID string, config singBoxAccountingConfig, event counters.ForwardedTraffic) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	usage := traffic.ComputeNodeUsage(f.policy.NodeUsageMode, traffic.NodeUsageDeltas{
		Inbound:  event.Inbound.Uplink + event.Inbound.Downlink,
		Outbound: event.Outbound.Uplink + event.Outbound.Downlink,
	})
	if err := f.counter.AddForwardedTraffic(f.nodeID, clientID, config.inboundID, config.outboundID, event, usage); err != nil {
		f.failed = err
		f.accepting = false
		f.cancel()
		return err
	}
	f.cycle += usage
	if usage != 0 && f.cycle >= *f.policy.NodeQuotaBytes {
		f.closeDenied()
	}
	return nil
}

func (c singBoxAccountingConfig) dial(ctx context.Context, network, destination string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(destination)
	if err != nil {
		return nil, err
	}
	if c.bindIPv4 == "" && c.bindIPv6 == "" {
		return (&net.Dialer{}).DialContext(ctx, network, destination)
	}
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	for _, address := range addresses {
		bind := c.bindIPv6
		if address.Is4() {
			bind = c.bindIPv4
		}
		dialer := &net.Dialer{}
		if bind != "" {
			if network == "udp" {
				dialer.LocalAddr = &net.UDPAddr{IP: net.ParseIP(bind)}
			} else {
				dialer.LocalAddr = &net.TCPAddr{IP: net.ParseIP(bind)}
			}
		}
		conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(address.String(), port))
		if dialErr == nil {
			return conn, nil
		}
		err = errors.Join(err, dialErr)
	}
	return nil, err
}
