package traffic

import (
	"context"
	"errors"
	"fmt"
	"sort"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/xray"
)

const collectTrafficOnceOperation = "node.traffic.CollectTrafficOnce"

// TrafficCollectReport contains only facts from one collection call. Counter
// fields count successful AddDelta calls; committed_node_usage_delta is zero
// until the node scope's own write succeeds.
type TrafficCollectReport struct {
	RawStats                int
	IgnoredStats            int
	CountersUpdated         int
	CommittedNodeUsageDelta int64
	BootChanged             bool
}

// TrafficCollectionPolicyProvider supplies the complete persisted collection
// policy. The provider owns policy storage and validation.
type TrafficCollectionPolicyProvider interface {
	CurrentTrafficCollectionPolicy(context.Context) (trafficpolicy.TrafficCollectionPolicy, error)
}

// XrayBootProvider supplies the identity of the actual Xray process serving
// the stats endpoint.
type XrayBootProvider interface {
	GetXrayBootID(context.Context) (string, error)
}

// TrafficStatsProvider reads the Xray stats collection without resetting it.
type TrafficStatsProvider interface {
	QueryStats(context.Context, string, bool) ([]xray.RawStat, error)
}

// CounterReader reads one exact persisted traffic scope baseline.
type CounterReader interface {
	Get(counters.TrafficScope) (counters.TrafficCounter, error)
}

// CounterDeltaApplier writes one exact scope and returns its committed row.
type CounterDeltaApplier interface {
	ApplyCounterDelta(counters.TrafficScope, counters.TrafficDelta, int64, int64, int64, string) (counters.TrafficCounter, error)
}

// TrafficCollector performs one synchronous collection against caller-owned
// providers. nodeID must come from MetaRepository.GetMeta(core.NodeIDMetaKey)
// before construction; this collector does not create or infer identity.
type TrafficCollector struct {
	nodeID         string
	policyProvider TrafficCollectionPolicyProvider
	bootProvider   XrayBootProvider
	statsProvider  TrafficStatsProvider
	counterReader  CounterReader
	deltaApplier   CounterDeltaApplier
}

// NewTrafficCollector binds the stable node identity and existing provider
// seams for one serial CollectTrafficOnce invocation.
func NewTrafficCollector(
	nodeID string,
	policyProvider TrafficCollectionPolicyProvider,
	bootProvider XrayBootProvider,
	statsProvider TrafficStatsProvider,
	counterReader CounterReader,
	deltaApplier CounterDeltaApplier,
) *TrafficCollector {
	return &TrafficCollector{
		nodeID:         nodeID,
		policyProvider: policyProvider,
		bootProvider:   bootProvider,
		statsProvider:  statsProvider,
		counterReader:  counterReader,
		deltaApplier:   deltaApplier,
	}
}

// CollectTrafficOnce reads the complete policy, gets one stable Xray stats
// snapshot, reads every needed baseline before any write, then commits client,
// inbound and outbound scopes in canonical order followed by node. The node
// counter has two special lanes: TrafficDelta.Uplink is the aggregate of all
// mapped inbound scope uplink+downlink values, and TrafficDelta.Downlink is the
// corresponding aggregate for mapped outbound scopes. Its raw and lifetime
// fields use the same two-lane meaning; node cycle usage then applies the
// configured max/sum/outbound-only mode to those lanes.
func (c *TrafficCollector) CollectTrafficOnce(ctx context.Context) (TrafficCollectReport, error) {
	var report TrafficCollectReport
	if c == nil {
		return report, collectTrafficOnceError("dependencies", errors.New("collector must not be nil"))
	}
	if c.nodeID == "" {
		return report, collectTrafficOnceError("dependencies", errors.New("node id must not be empty"))
	}
	if c.policyProvider == nil || c.bootProvider == nil || c.statsProvider == nil || c.counterReader == nil || c.deltaApplier == nil {
		return report, collectTrafficOnceError("dependencies", errors.New("collection providers must not be nil"))
	}

	policy, err := c.policyProvider.CurrentTrafficCollectionPolicy(ctx)
	if err != nil {
		return report, collectTrafficOnceError("policy_read", err)
	}
	if err := policy.Validate(); err != nil {
		return report, collectTrafficOnceError("policy_validate", err)
	}

	bootBefore, err := c.bootProvider.GetXrayBootID(ctx)
	if err != nil {
		return report, collectTrafficOnceError("boot_before", err)
	}
	stats, err := c.statsProvider.QueryStats(ctx, "", false)
	if err != nil {
		return report, collectTrafficOnceError("stats_read", err)
	}
	report.RawStats = len(stats)
	bootAfter, err := c.bootProvider.GetXrayBootID(ctx)
	if err != nil {
		return report, collectTrafficOnceError("boot_after", err)
	}
	if bootBefore != bootAfter {
		report.BootChanged = true
		return report, collectTrafficOnceError(
			"boot_check",
			fmt.Errorf("xray boot changed during stats read: before=%q after=%q", bootBefore, bootAfter),
		)
	}

	measurements, mappings := newCollectionMeasurements(policy)
	for _, stat := range stats {
		parsed, recognized := ParseXrayStatName(stat.Name)
		if !recognized {
			report.IgnoredStats++
			continue
		}
		scope, mapped := mappings[parsed.Scope][parsed.ID]
		if !mapped {
			report.IgnoredStats++
			continue
		}
		measurement := measurements[scope]
		measurement.observed = true
		switch parsed.Direction {
		case DirectionUplink:
			measurement.currentRaw.Uplink += stat.Value
		case DirectionDownlink:
			measurement.currentRaw.Downlink += stat.Value
		}
	}

	ordered := orderedMeasurements(measurements)
	for _, measurement := range ordered {
		baseline, found, err := c.readBaseline(measurement.scope)
		if err != nil {
			return report, err
		}
		measurement.baseline = baseline
		measurement.baselineFound = found
	}

	nodeSourceObserved := false
	for _, measurement := range ordered {
		if measurement.sourceLane != noNodeLane && measurement.observed {
			nodeSourceObserved = true
			break
		}
	}

	var nodeBaseline scopeBaseline
	if nodeSourceObserved {
		baseline, found, err := c.readBaseline(counters.TrafficScope{Type: "node", ID: c.nodeID})
		if err != nil {
			return report, err
		}
		nodeBaseline = scopeBaseline{counter: baseline, found: found}
		if found && baseline.XrayBootID != bootBefore {
			report.BootChanged = true
		}
	}

	for _, measurement := range ordered {
		if !measurement.observed {
			continue
		}
		bootChanged := measurement.baselineFound && measurement.baseline.XrayBootID != bootBefore
		if bootChanged {
			report.BootChanged = true
		}
		measurement.delta = counters.TrafficDelta{
			Uplink:   ComputeDelta(measurement.baseline.LastRawUplink, measurement.currentRaw.Uplink, bootChanged),
			Downlink: ComputeDelta(measurement.baseline.LastRawDownlink, measurement.currentRaw.Downlink, bootChanged),
		}
	}

	var nodeDelta, nodeRaw, sourceLifetime counters.TrafficDelta
	for _, measurement := range ordered {
		if measurement.sourceLane == noNodeLane {
			continue
		}
		currentRaw := measurement.currentRaw
		if !measurement.observed && measurement.baselineFound {
			currentRaw = counters.TrafficDelta{
				Uplink:   measurement.baseline.LastRawUplink,
				Downlink: measurement.baseline.LastRawDownlink,
			}
		}
		laneRaw := currentRaw.Uplink + currentRaw.Downlink
		laneDelta := measurement.delta.Uplink + measurement.delta.Downlink
		laneLifetime := int64(0)
		if measurement.baselineFound {
			laneLifetime = measurement.baseline.UplinkTotal + measurement.baseline.DownlinkTotal
		}

		switch measurement.sourceLane {
		case inboundNodeLane:
			nodeRaw.Uplink += laneRaw
			sourceLifetime.Uplink += laneLifetime
			nodeDelta.Uplink += laneDelta
		case outboundNodeLane:
			nodeRaw.Downlink += laneRaw
			sourceLifetime.Downlink += laneLifetime
			nodeDelta.Downlink += laneDelta
		}
	}
	if nodeSourceObserved {
		if sourceLifetime.Uplink < nodeBaseline.counter.UplinkTotal || sourceLifetime.Downlink < nodeBaseline.counter.DownlinkTotal {
			return report, collectTrafficOnceError(
				"node_reconcile",
				fmt.Errorf(
					"node lifetime baseline exceeds mapped source totals: source=(%d,%d) node=(%d,%d)",
					sourceLifetime.Uplink,
					sourceLifetime.Downlink,
					nodeBaseline.counter.UplinkTotal,
					nodeBaseline.counter.DownlinkTotal,
				),
			)
		}
		nodeDelta.Uplink += sourceLifetime.Uplink - nodeBaseline.counter.UplinkTotal
		nodeDelta.Downlink += sourceLifetime.Downlink - nodeBaseline.counter.DownlinkTotal
	}

	for _, measurement := range ordered {
		if !measurement.observed {
			continue
		}
		cycleDelta := measurement.delta.Uplink + measurement.delta.Downlink
		if _, err := c.deltaApplier.ApplyCounterDelta(
			measurement.scope,
			measurement.delta,
			cycleDelta,
			measurement.currentRaw.Uplink,
			measurement.currentRaw.Downlink,
			bootBefore,
		); err != nil {
			return report, collectTrafficOnceWriteError(measurement.scope, err)
		}
		report.CountersUpdated++
	}

	if nodeSourceObserved {
		nodeUsage := ComputeNodeUsage(policy.NodeUsageMode, NodeUsageDeltas{
			Inbound:  nodeDelta.Uplink,
			Outbound: nodeDelta.Downlink,
		})
		if _, err := c.deltaApplier.ApplyCounterDelta(
			counters.TrafficScope{Type: "node", ID: c.nodeID},
			nodeDelta,
			nodeUsage,
			nodeRaw.Uplink,
			nodeRaw.Downlink,
			bootBefore,
		); err != nil {
			return report, collectTrafficOnceWriteError(counters.TrafficScope{Type: "node", ID: c.nodeID}, err)
		}
		report.CountersUpdated++
		report.CommittedNodeUsageDelta = nodeUsage
	}

	return report, nil
}

type nodeLane uint8

const (
	noNodeLane nodeLane = iota
	inboundNodeLane
	outboundNodeLane
)

type scopeMeasurement struct {
	scope         counters.TrafficScope
	sourceLane    nodeLane
	currentRaw    counters.TrafficDelta
	delta         counters.TrafficDelta
	baseline      counters.TrafficCounter
	baselineFound bool
	observed      bool
}

type scopeBaseline struct {
	counter counters.TrafficCounter
	found   bool
}

func newCollectionMeasurements(policy trafficpolicy.TrafficCollectionPolicy) (map[counters.TrafficScope]*scopeMeasurement, map[Scope]map[string]counters.TrafficScope) {
	measurements := make(map[counters.TrafficScope]*scopeMeasurement)
	mappings := map[Scope]map[string]counters.TrafficScope{
		ScopeUser:     {},
		ScopeInbound:  {},
		ScopeOutbound: {},
	}
	for _, identity := range policy.ClientIdentities {
		scope := counters.TrafficScope{Type: "client", ID: identity.ClientID}
		measurements[scope] = &scopeMeasurement{scope: scope}
		mappings[ScopeUser][identity.XrayUserStatIdentity] = scope
	}
	for _, identity := range policy.InboundIdentities {
		scope := counters.TrafficScope{Type: "inbound", ID: identity.ObjectID}
		measurements[scope] = &scopeMeasurement{scope: scope, sourceLane: inboundNodeLane}
		mappings[ScopeInbound][identity.XrayTag] = scope
	}
	for _, identity := range policy.OutboundIdentities {
		scope := counters.TrafficScope{Type: "outbound", ID: identity.ObjectID}
		measurements[scope] = &scopeMeasurement{scope: scope, sourceLane: outboundNodeLane}
		mappings[ScopeOutbound][identity.XrayTag] = scope
	}
	return measurements, mappings
}

func orderedMeasurements(measurements map[counters.TrafficScope]*scopeMeasurement) []*scopeMeasurement {
	ordered := make([]*scopeMeasurement, 0, len(measurements))
	for _, measurement := range measurements {
		ordered = append(ordered, measurement)
	}
	sort.Slice(ordered, func(i, j int) bool {
		left, right := ordered[i].scope, ordered[j].scope
		rank := func(scopeType string) int {
			switch scopeType {
			case "client":
				return 0
			case "inbound":
				return 1
			case "outbound":
				return 2
			default:
				return 3
			}
		}
		if rank(left.Type) != rank(right.Type) {
			return rank(left.Type) < rank(right.Type)
		}
		return left.ID < right.ID
	})
	return ordered
}

func (c *TrafficCollector) readBaseline(scope counters.TrafficScope) (counters.TrafficCounter, bool, error) {
	baseline, err := c.counterReader.Get(scope)
	if err == nil {
		return baseline, true, nil
	}
	if errors.Is(err, derrors.ErrNotFound) {
		return counters.TrafficCounter{}, false, nil
	}
	return counters.TrafficCounter{}, false, collectTrafficOnceReadError(scope, err)
}

func collectTrafficOnceError(phase string, cause error) error {
	return fmt.Errorf("%s phase=%s: %w", collectTrafficOnceOperation, phase, cause)
}

func collectTrafficOnceReadError(scope counters.TrafficScope, cause error) error {
	return collectTrafficOnceError(
		"baseline_read",
		fmt.Errorf("scope_type=%q scope_id=%q: %w", scope.Type, scope.ID, cause),
	)
}

func collectTrafficOnceWriteError(scope counters.TrafficScope, cause error) error {
	return collectTrafficOnceError(
		"write",
		fmt.Errorf("scope_type=%q scope_id=%q: %w", scope.Type, scope.ID, cause),
	)
}
