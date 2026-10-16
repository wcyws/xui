//go:build linux

package telemetry

import (
	"fmt"
	"time"
)

// ResourceSampleView contains only an existing typed safe observation section.
// Section is an existing safe system, Xray or nullable Xray online section.
type ResourceSampleView struct {
	SampleID   string    `json:"sample_id"`
	ReceivedAt time.Time `json:"received_at"`
	Section    any       `json:"section"`
}

func ProjectResourceSample(sample TrafficSample, resource string) (ResourceSampleView, error) {
	o, err := ParseNodeSnapshot(sample.Raw)
	if err != nil {
		return ResourceSampleView{}, fmt.Errorf("parse resource history observation: %w", err)
	}
	if err := observationTargetMatches(sample.NodeID, o); err != nil {
		return ResourceSampleView{}, err
	}
	// Reuse exactly the same allowlisted fields, nulls and precise integer mapping.
	safe := projectObservation(o)
	out := ResourceSampleView{SampleID: signed(sample.SampleID), ReceivedAt: sample.ReceivedAt.UTC()}
	switch resource {
	case "system":
		out.Section = safe.System
	case "xray":
		out.Section = safe.Xray
	case "xray_online":
		out.Section = safe.XrayOnline
	default:
		return ResourceSampleView{}, fmt.Errorf("unknown resource history type")
	}
	return out, nil
}
