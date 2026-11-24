//go:build linux

package metrics

import (
	"context"
	"time"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/singbox"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

// NodeSnapshotCollectors contains the five existing Node-local snapshot
// collectors composed by BuildNodeSnapshot.
type NodeSnapshotCollectors struct {
	CertificateAutonomy func(context.Context) (cert.AutonomyObservation, error)
	XrayOnline          func(context.Context) (XrayOnline, error)
	ManagementHealth    func(context.Context) (ManagementHealth, error)
	System              func() SystemMetrics
	Xray                func(context.Context) XrayMetrics
	RunningConfig       func() (*stateslots.RunningConfigState, error)
	Traffic             func() (trafficcontract.TrafficContributionSnapshot, error)
	Certificates        func() ([]cert.CertificateSnapshot, error)
	NodeACycle          func(context.Context) (trafficpolicy.NodeACycleObservation, error)
	RuntimeConfirmation func(context.Context) (RuntimeConfirmation, error)
	SingBox             func(context.Context) (singbox.Runtime, error)

	SingBoxInstanceTraffic func(context.Context, singbox.Runtime) (*singbox.InstanceTraffic, error)
}

// SnapshotSection retains one collector's value, elapsed call duration, and
// any error returned by that collector.
type SnapshotSection[T any] struct {
	Value    T
	Duration time.Duration
	Err      error
}

// NodeSnapshot is the typed composition of the five independent Node-local
// observations. It does not add identity, readiness, or a shared timestamp.
type NodeSnapshot struct {
	CertificateAutonomy *SnapshotSection[cert.AutonomyObservation]
	XrayOnline          *SnapshotSection[XrayOnline]
	ManagementHealth    *SnapshotSection[ManagementHealth]
	System              SnapshotSection[SystemMetrics]
	Xray                SnapshotSection[XrayMetrics]
	RunningConfig       SnapshotSection[*stateslots.RunningConfigState]
	Traffic             SnapshotSection[trafficcontract.TrafficContributionSnapshot]
	Certificates        SnapshotSection[[]cert.CertificateSnapshot]
	NodeACycle          *SnapshotSection[trafficpolicy.NodeACycleObservation]
	RuntimeConfirmation *SnapshotSection[RuntimeConfirmation]
	SingBox             *SnapshotSection[singbox.Runtime]

	SingBoxInstanceTraffic *SnapshotSection[*singbox.InstanceTraffic]
}

// BuildNodeSnapshot invokes each supplied collector once, in F01 through F05
// order, retaining each value, call duration, and returned error separately.
func BuildNodeSnapshot(ctx context.Context, collectors NodeSnapshotCollectors) NodeSnapshot {
	var snapshot NodeSnapshot

	startedAt := time.Now()
	snapshot.System.Value = collectors.System()
	snapshot.System.Duration = time.Since(startedAt)

	startedAt = time.Now()
	snapshot.Xray.Value = collectors.Xray(ctx)
	snapshot.Xray.Duration = time.Since(startedAt)

	startedAt = time.Now()
	snapshot.RunningConfig.Value, snapshot.RunningConfig.Err = collectors.RunningConfig()
	snapshot.RunningConfig.Duration = time.Since(startedAt)

	startedAt = time.Now()
	snapshot.Traffic.Value, snapshot.Traffic.Err = collectors.Traffic()
	snapshot.Traffic.Duration = time.Since(startedAt)

	startedAt = time.Now()
	snapshot.Certificates.Value, snapshot.Certificates.Err = collectors.Certificates()
	snapshot.Certificates.Duration = time.Since(startedAt)

	if collectors.RuntimeConfirmation != nil {
		startedAt = time.Now()
		value, err := collectors.RuntimeConfirmation(ctx)
		snapshot.RuntimeConfirmation = &SnapshotSection[RuntimeConfirmation]{Value: value, Err: err, Duration: time.Since(startedAt)}
	}
	if collectors.SingBox != nil {
		startedAt := time.Now()
		value, err := collectors.SingBox(ctx)
		snapshot.SingBox = &SnapshotSection[singbox.Runtime]{Value: value, Err: err, Duration: time.Since(startedAt)}
		if collectors.SingBoxInstanceTraffic != nil {
			startedAt := time.Now()
			var traffic *singbox.InstanceTraffic
			if err == nil {
				traffic, err = collectors.SingBoxInstanceTraffic(ctx, value)
			}
			snapshot.SingBoxInstanceTraffic = &SnapshotSection[*singbox.InstanceTraffic]{Value: traffic, Err: err, Duration: time.Since(startedAt)}
		}
	}
	if collectors.NodeACycle != nil {
		startedAt = time.Now()
		value, err := collectors.NodeACycle(ctx)
		snapshot.NodeACycle = &SnapshotSection[trafficpolicy.NodeACycleObservation]{Value: value, Err: err, Duration: time.Since(startedAt)}
	}
	if collectors.ManagementHealth != nil {
		startedAt = time.Now()
		value, err := collectors.ManagementHealth(ctx)
		snapshot.ManagementHealth = &SnapshotSection[ManagementHealth]{Value: value, Err: err, Duration: time.Since(startedAt)}
	}
	if collectors.XrayOnline != nil {
		startedAt = time.Now()
		value, err := collectors.XrayOnline(ctx)
		snapshot.XrayOnline = &SnapshotSection[XrayOnline]{Value: value, Err: err, Duration: time.Since(startedAt)}
	}
	if collectors.CertificateAutonomy != nil {
		startedAt = time.Now()
		value, err := collectors.CertificateAutonomy(ctx)
		snapshot.CertificateAutonomy = &SnapshotSection[cert.AutonomyObservation]{Value: value, Err: err, Duration: time.Since(startedAt)}
	}
	return snapshot
}
