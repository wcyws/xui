//go:build linux

package telemetry

import (
	"context"
	"fmt"
	"strconv"

	traffic "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/node/cert"
)

// NewSavedObservationViewReader parses the same stored command bytes with the
// existing parser. It never executes SSH or changes any state.
func NewSavedObservationViewReader(reader SavedObservationReader) func(context.Context, string) (*nodes.SavedObservationView, error) {
	return func(ctx context.Context, id string) (*nodes.SavedObservationView, error) {
		saved, err := reader.GetObservation(ctx, id)
		if err != nil || saved == nil {
			return nil, err
		}
		o, err := ParseNodeSnapshot(saved.Raw)
		if err != nil {
			return nil, fmt.Errorf("parse persisted complete observation: %w", err)
		}
		if err := observationTargetMatches(id, o); err != nil {
			return nil, err
		}
		v := projectObservation(o)
		v.SingBoxRuntime = projectSingBoxRuntime(id, o)
		if a := v.CertificateAutonomy; a != nil && a.Value != nil && a.Value.NodeID != id {
			code := "certificate_autonomy.target_mismatch"
			a.Value = nil
			a.Error = &code
		}
		v.NodeID = id
		v.ReceivedAt = saved.ReceivedAt
		return &v, nil
	}
}
func signed(v int64) string    { return strconv.FormatInt(v, 10) }
func unsigned(v uint64) string { return strconv.FormatUint(v, 10) }
func safeSection[T any](value T, duration int64, failure *string) nodes.ObservationSection[T] {
	var err *string
	if failure != nil {
		code := "section_failed"
		err = &code
	}
	return nodes.ObservationSection[T]{Value: value, DurationNS: signed(duration), Error: err}
}
func safeUnavailable(raw map[string]string) map[string]string {
	if raw == nil {
		return nil
	}
	result := make(map[string]string, len(raw))
	for k := range raw {
		result[k] = "unavailable"
	}

	return result
}
func projectObservation(o NodeObservation) nodes.SavedObservationView {
	s := o.System.Value
	system := nodes.ObservedSystem{Unavailable: safeUnavailable(s.Unavailable)}
	if v := s.CPU; v != nil {
		system.CPU = &nodes.ObservedCPU{UsagePercent: v.UsagePercent, SampleIntervalMS: v.SampleIntervalMS}
	}
	if v := s.Load; v != nil {
		system.Load = &nodes.ObservedLoad{Load1: v.Load1, Load5: v.Load5, Load15: v.Load15}
	}
	if v := s.Memory; v != nil {
		system.Memory = &nodes.ObservedMemory{TotalBytes: unsigned(v.TotalBytes), AvailableBytes: unsigned(v.AvailableBytes), UsedBytes: unsigned(v.UsedBytes)}
	}
	if v := s.Swap; v != nil {
		system.Swap = &nodes.ObservedSwap{TotalBytes: unsigned(v.TotalBytes), FreeBytes: unsigned(v.FreeBytes), UsedBytes: unsigned(v.UsedBytes)}
	}
	if v := s.Disk; v != nil {
		system.Disk = &nodes.ObservedDisk{Path: v.Path, TotalBytes: unsigned(v.TotalBytes), FreeBytes: unsigned(v.FreeBytes), UsedBytes: unsigned(v.UsedBytes)}
	}
	if v := s.Network; v != nil {
		var entries []nodes.ObservedNetwork
		if *v != nil {
			entries = make([]nodes.ObservedNetwork, 0, len(*v))
		}
		for _, n := range *v {
			entries = append(entries, nodes.ObservedNetwork{Name: n.Name, ReceivedBytes: unsigned(n.ReceivedBytes), SentBytes: unsigned(n.SentBytes)})
		}
		system.Network = &entries
	}
	if v := s.Uptime; v != nil {
		system.Uptime = &nodes.ObservedUptime{Seconds: unsigned(v.Seconds)}
	}
	if v := s.Kernel; v != nil {
		system.Kernel = &nodes.ObservedKernel{Release: v.Release}
	}
	x := o.Xray.Value
	xray := nodes.ObservedXray{Version: x.Version, Unavailable: safeUnavailable(x.Unavailable)}
	if v := x.Runtime; v != nil {
		xray.Runtime = &nodes.ObservedRuntime{PID: v.PID, RSSBytes: unsigned(v.RSSBytes), StartedAt: v.StartedAt, ExitStatus: v.ExitStatus}
	}
	if v := x.AutomaticRestartCount; v != nil {
		text := unsigned(*v)
		xray.AutomaticRestartCount = &text
	}
	if v := x.Listeners; v != nil {
		var listeners []nodes.ObservedListener
		if *v != nil {
			listeners = make([]nodes.ObservedListener, 0, len(*v))
		}
		for _, l := range *v {
			listeners = append(listeners, nodes.ObservedListener{Protocol: l.Protocol, Address: l.Address, Port: l.Port})
		}
		xray.Listeners = &listeners
	}
	var running *nodes.ObservedRunningConfig
	if v := o.RunningConfig.Value; v != nil {
		running = &nodes.ObservedRunningConfig{SourceRevisionID: v.SourceRevisionID, RequestedRevisionID: v.RequestedRevisionID, RunningRevisionID: v.RunningRevisionID, CoreType: v.CoreType, CoreVersion: v.CoreVersion, RuntimeState: string(v.RuntimeState), Status: string(v.Status)}
	}
	t := o.Traffic.Value
	tv := nodes.ObservedTraffic{NodeID: t.NodeID, Source: t.Source, Clients: projectDirections(t.Clients), Inbounds: projectDirections(t.Inbounds), Outbounds: projectDirections(t.Outbounds)}
	if n := t.Node; n != nil {
		tv.Node = &nodes.ObservedNodeTraffic{InboundTotal: signed(n.InboundTotal), OutboundTotal: signed(n.OutboundTotal), CycleUsage: signed(n.CycleUsage), UpdatedAt: n.UpdatedAt}
	}
	var certificates []nodes.ObservedCertificate
	if o.Certificates.Value != nil {
		certificates = make([]nodes.ObservedCertificate, 0, len(o.Certificates.Value))
	}
	for _, v := range o.Certificates.Value {
		certificates = append(certificates, nodes.ObservedCertificate{ProfileID: v.ProfileID, DNSNames: v.DNSNames, NotAfter: v.NotAfter, LastResult: nodes.ObservedInstallation{Stage: v.LastResult.Stage, Outcome: v.LastResult.Outcome, Time: v.LastResult.Time, FailureStep: v.LastResult.FailureStep}})
	}
	result := nodes.SavedObservationView{SchemaVersion: o.SchemaVersion, RequestID: o.RequestID, System: safeSection(system, o.System.DurationNS, o.System.Error), Xray: safeSection(xray, o.Xray.DurationNS, o.Xray.Error), RunningConfig: safeSection(running, o.RunningConfig.DurationNS, o.RunningConfig.Error), Traffic: safeSection(tv, o.Traffic.DurationNS, o.Traffic.Error), Certificates: safeSection(certificates, o.Certificates.DurationNS, o.Certificates.Error)}
	if c := o.RuntimeConfirmation; c != nil {
		var confirmation *nodes.ObservedConfirmation
		if c.Error == nil {
			v := c.Value
			confirmation = &nodes.ObservedConfirmation{NodeID: v.NodeID, RevisionID: v.RevisionID, CoreType: v.CoreType, CoreVersion: v.CoreVersion, ObservedAt: v.ObservedAt, Confirmed: v.Confirmed, Reason: v.Reason}
			if l := v.Limits; l != nil {
				limits := &nodes.ObservedLimits{NodeUsageMode: string(l.NodeUsageMode), NodeQuotaBytes: signed(l.NodeQuotaBytes), NodeCycleUsage: signed(l.NodeCycleUsage)}
				if l.ClientEligibilities != nil {
					limits.ClientEligibilities = make([]nodes.ObservedEligibility, 0, len(l.ClientEligibilities))
				}
				if l.Decisions != nil {
					limits.Decisions = make([]nodes.ObservedDecision, 0, len(l.Decisions))
				}
				for _, e := range l.ClientEligibilities {
					limits.ClientEligibilities = append(limits.ClientEligibilities, nodes.ObservedEligibility{ClientID: e.ClientID, Eligible: e.Eligible, Reason: e.Reason, ExpiresAt: e.ExpiresAt})
				}
				for _, d := range l.Decisions {
					limits.Decisions = append(limits.Decisions, nodes.ObservedDecision{Scope: nodes.ObservedScope{Type: d.Scope.Type, ID: d.Scope.ID}, Allowed: d.Allowed, Reason: d.Reason})
				}
				confirmation.Limits = limits
			}
		}
		section := safeSection(confirmation, c.DurationNS, c.Error)
		result.RuntimeConfirmation = &section
	}
	if c := o.NodeACycle; c != nil {
		var cycle *nodes.ObservedNodeACycle
		if c.Error == nil {
			v := c.Value
			cycle = &nodes.ObservedNodeACycle{NodeID: v.NodeID, PlanID: v.PlanID, NextResetAt: v.NextResetAt, LastResetAt: v.LastResetAt, LastCommittedAt: v.LastCommittedAt, Execution: v.Execution, FailurePhase: v.FailurePhase, ObservedAt: v.ObservedAt}
			if p := v.ResetPolicy; p != nil {
				cycle.ResetPolicy = &nodes.ObservedFixedReset{Kind: p.Kind, FirstResetAt: p.FirstResetAt}
				if p.Kind == "fixed" {
					cycle.ResetPolicy.IntervalSeconds = signed(p.IntervalSeconds)
				}
			}
		}
		section := safeSection(cycle, c.DurationNS, c.Error)
		result.NodeACycle = &section
	}
	if c := o.XrayOnline; c != nil {
		var value *nodes.ObservedXrayOnline
		if c.Error == nil {
			v := c.Value
			value = &nodes.ObservedXrayOnline{NodeID: v.NodeID, Source: v.Source, RevisionID: v.RevisionID, CoreType: v.CoreType, CoreVersion: v.CoreVersion, ObservedAt: v.ObservedAt, ClientIDs: append([]string{}, v.ClientIDs...)}
		}
		section := safeSection(value, c.DurationNS, c.Error)
		if c.Error != nil {
			code := "xray_online.read_failed"
			switch *c.Error {
			case "xray_online.source_unavailable", "xray_online.not_enabled", "xray_online.unsupported", "xray_online.generation_changed", "xray_online.read_failed", "xray_online.identity_unknown", "xray_online.invalid":
				code = *c.Error
			}
			section.Error = &code
		}
		result.XrayOnline = &section
	}
	if c := o.SingBoxInstanceTraffic; c != nil || o.SingBoxRuntime != nil {
		var section *nodes.ObservationSection[*nodes.ObservedSingBoxInstanceTraffic]
		if c != nil {
			var value *nodes.ObservedSingBoxInstanceTraffic
			if v := c.Value; v != nil && c.Error == nil {
				value = &nodes.ObservedSingBoxInstanceTraffic{
					NodeID: v.NodeID, Source: v.Source, CoreVersion: v.CoreVersion, ObservedAt: v.ObservedAt,
					UploadBytes: signed(v.UploadBytes), DownloadBytes: signed(v.DownloadBytes),
				}
			}
			projected := safeSection(value, c.DurationNS, c.Error)
			section = &projected
		}
		result.SingBoxInstanceTraffic = &section
	}
	if a := o.CertificateAutonomy; a != nil {
		var value *cert.AutonomyObservation
		if a.Error == nil {
			v := a.Value
			value = &v
		}
		section := safeSection(value, a.DurationNS, a.Error)
		if a.Error != nil {
			code := "certificate_autonomy.unavailable"
			section.Error = &code
		}
		result.CertificateAutonomy = &section
	}
	return result
}
func projectDirections(raw []traffic.DirectionalTrafficObservation) []nodes.ObservedDirectionalTraffic {
	if raw == nil {
		return nil
	}
	result := make([]nodes.ObservedDirectionalTraffic, 0, len(raw))
	for _, v := range raw {
		result = append(result, nodes.ObservedDirectionalTraffic{ScopeID: v.ScopeID, UplinkTotal: signed(v.UplinkTotal), DownlinkTotal: signed(v.DownlinkTotal), CycleUsage: signed(v.CycleUsage), UpdatedAt: v.UpdatedAt})
	}
	return result
}
