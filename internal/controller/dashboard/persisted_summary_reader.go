package dashboard

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

const (
	eventPersistedSummaryRead  = "DASHBOARD_SUMMARY_READ"
	operationPersistedSummary  = "dashboard.PersistedSummaryReader.GetDashboardSummary"
	persistedSnapshotFreshness = 90 * time.Second
)

// SnapshotReader is the C01-F36 exact latest-snapshot seam consumed by the
// persisted dashboard summary reader.
type SnapshotReader interface {
	GetLatest(context.Context, string) (telemetry.NodeSnapshot, error)
}

// PersistedSummaryReader aggregates the caller-owned configured Node set and
// latest persisted Node snapshots into the dashboard summary read model.
type PersistedSummaryReader struct {
	nodeLister     nodes.NodeLister
	snapshotReader SnapshotReader
	clock          func() time.Time
}

// NewPersistedSummaryReader binds the C01-F10 Node list, C01-F36 snapshot
// reader, and caller-owned clock used for the aggregate generation boundary.
func NewPersistedSummaryReader(nodeLister nodes.NodeLister, snapshotReader SnapshotReader, clock func() time.Time) *PersistedSummaryReader {
	return &PersistedSummaryReader{
		nodeLister:     nodeLister,
		snapshotReader: snapshotReader,
		clock:          clock,
	}
}

// GetDashboardSummary returns a ready/not-ready summary only after every
// configured Node has a complete, fresh, trusted persisted snapshot.
func (r *PersistedSummaryReader) GetDashboardSummary(ctx context.Context) (Summary, error) {
	if ctx == nil {
		return Summary{}, persistedSummaryInvalidError("context", nil)
	}
	if err := ctx.Err(); err != nil {
		return Summary{}, persistedSummaryUnavailableError("context", "", err)
	}
	if r == nil || isNilLike(r.nodeLister) || isNilLike(r.snapshotReader) || r.clock == nil {
		return Summary{}, persistedSummaryUnavailableError("dependencies", "", nil)
	}

	generatedAt := r.clock().UTC()
	if generatedAt.IsZero() {
		return Summary{}, persistedSummaryUnavailableError("clock", "", nil)
	}

	configuredNodes, err := r.nodeLister.List(ctx, nodes.NodeFilter{})
	if err != nil {
		return Summary{}, persistedSummaryUnavailableError("node_list", "", err)
	}
	if len(configuredNodes) == 0 {
		return Summary{}, persistedSummaryUnavailableError("node_list", "", errors.New("no configured nodes"))
	}

	state := StateReady
	var earliestObservedAt time.Time
	for _, configuredNode := range configuredNodes {
		if configuredNode.ID == "" || strings.TrimSpace(configuredNode.ID) != configuredNode.ID {
			return Summary{}, persistedSummaryUnavailableError("provenance", configuredNode.ID, errors.New("configured node ID is invalid"))
		}

		snapshot, err := r.snapshotReader.GetLatest(ctx, configuredNode.ID)
		if err != nil {
			return Summary{}, persistedSummaryUnavailableError("snapshot_read", configuredNode.ID, err)
		}
		if snapshot.NodeID != configuredNode.ID {
			return Summary{}, persistedSummaryUnavailableError("provenance", configuredNode.ID, errors.New("snapshot node ID does not match configured node"))
		}
		if snapshot.ObservedAt.IsZero() {
			return Summary{}, persistedSummaryUnavailableError("provenance", configuredNode.ID, errors.New("snapshot observation time is zero"))
		}

		observedAt := snapshot.ObservedAt.UTC()
		if observedAt.After(generatedAt) {
			return Summary{}, persistedSummaryUnavailableError("freshness", configuredNode.ID, errors.New("snapshot observation is from the future"))
		}
		if generatedAt.Sub(observedAt) > persistedSnapshotFreshness {
			return Summary{}, persistedSummaryUnavailableError("freshness", configuredNode.ID, errors.New("snapshot observation is stale"))
		}

		switch snapshot.State {
		case telemetry.NodeSnapshotStateReady:
		case telemetry.NodeSnapshotStateNotReady, telemetry.NodeSnapshotStateOffline:
			state = StateNotReady
		default:
			return Summary{}, persistedSummaryUnavailableError("provenance", configuredNode.ID, errors.New("snapshot state is unknown"))
		}

		if earliestObservedAt.IsZero() || observedAt.Before(earliestObservedAt) {
			earliestObservedAt = observedAt
		}
	}

	return Summary{
		State:       state,
		GeneratedAt: generatedAt,
		Source: Source{
			Kind:       SourceKindPersistedNodeSnapshots,
			ObservedAt: earliestObservedAt,
		},
	}, nil
}

func persistedSummaryInvalidError(phase string, cause error) error {
	return derrors.Invalid("persisted dashboard summary input is invalid", operationPersistedSummary,
		"event", eventPersistedSummaryRead,
		"phase", phase,
	).WithWrap(cause)
}

func persistedSummaryUnavailableError(phase, nodeID string, cause error) error {
	pairs := []string{
		"event", eventPersistedSummaryRead,
		"phase", phase,
	}
	if nodeID != "" {
		pairs = append(pairs, "node_id", nodeID)
	}
	return derrors.Unavailable("persisted dashboard summary is unavailable", operationPersistedSummary, pairs...).WithWrap(cause)
}

func isNilLike(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
