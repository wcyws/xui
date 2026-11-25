package export

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"net"
	"strings"
	"time"
)

type ClientReader interface {
	Get(context.Context, string) (clients.GlobalClient, error)
}
type NodeReader interface {
	Get(context.Context, string) (nodes.Node, error)
}
type BindingReader interface {
	ListClientNodes(context.Context, string) ([]traffic.ClientNodeView, error)
}
type EligibilityReader interface {
	GetClientEligibility(context.Context, string, time.Time) (traffic.ClientEligibility, error)
}
type NodePolicyReader interface {
	GetNodePolicy(context.Context, string) (traffic.NodePolicyView, error)
}
type AppliedReader interface {
	ReadAppliedExportSource(context.Context, string) (drafts.AppliedExportSource, error)
}
type ObservationReader interface {
	ReadNodeObservation(context.Context, string) (telemetry.ReadObservation, error)
}

type RuntimeConfirmationReader interface {
	ReadRuntimeConfirmation(context.Context, string) (telemetry.ReadObservation, error)
}
type Service struct {
	clients      ClientReader
	nodes        NodeReader
	bindings     BindingReader
	eligibility  EligibilityReader
	policy       NodePolicyReader
	applied      AppliedReader
	saved        drafts.FrozenCompiler
	observations ObservationReader
}

func NewService(c ClientReader, n NodeReader, b BindingReader, e EligibilityReader, p NodePolicyReader, a AppliedReader, s drafts.FrozenCompiler, o ObservationReader) *Service {
	return &Service{c, n, b, e, p, a, s, o}
}
func validHost(host string) bool {
	if net.ParseIP(host) != nil {
		return true
	}
	if host == "" || len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}
func validateRequest(r ExportRequest) error {
	if strings.TrimSpace(r.ClientID) == "" || r.Format != "raw" && r.Format != "base64" && r.Format != "xray_json" || r.Source != "applied" && r.Source != "saved_draft" || len(r.Selection) == 0 {
		return derrors.Invalid("invalid static export request", "ExportStaticSubscription")
	}
	if r.Format == "xray_json" && (len(r.Selection) != 1 || r.LocalSOCKSPort == nil || *r.LocalSOCKSPort < 1 || *r.LocalSOCKSPort > 65535) {
		return derrors.Invalid("Xray JSON requires one connection and an explicit local SOCKS port from 1 to 65535", "ExportStaticSubscription")
	}
	seen := map[string]bool{}
	for _, s := range r.Selection {
		if strings.TrimSpace(s.NodeID) == "" || strings.TrimSpace(s.InboundID) == "" || s.NodeID != r.Selection[0].NodeID || seen[s.InboundID] || s.Advertised.Port < 1 || s.Advertised.Port > 65535 {
			return derrors.Invalid("invalid static export selection", "ExportStaticSubscription")
		}
		if s.EndpointSource == "hostname_binding" {
			if s.Advertised.Host != "" || s.TLS.ServerName != "" {
				return derrors.Invalid("hostname binding cannot be combined with manual host or SNI", "ExportStaticSubscription")
			}
		} else if s.EndpointSource != "" && s.EndpointSource != "manual" || !validHost(s.Advertised.Host) {
			return derrors.Invalid("invalid static export endpoint source or host", "ExportStaticSubscription")
		}
		seen[s.InboundID] = true
	}
	return nil
}

// BuildClientEndpoints reads each source and Node observation once, keeping the
// independent center facts and their read times separate from historical auth.
func (s *Service) BuildClientEndpoints(ctx context.Context, r ExportRequest) ([]PreparedEndpoint, error) {
	var read func(context.Context, string) (telemetry.ReadObservation, error)
	if s.observations != nil {
		read = s.observations.ReadNodeObservation
	}
	return s.buildClientEndpoints(ctx, r, read)
}

func (s *Service) buildClientEndpoints(ctx context.Context, r ExportRequest, read func(context.Context, string) (telemetry.ReadObservation, error)) ([]PreparedEndpoint, error) {
	client, err := s.clients.Get(ctx, r.ClientID)
	if err != nil {
		return nil, err
	}
	identityAt := time.Now().UTC()
	nodeID := r.Selection[0].NodeID
	node, err := s.nodes.Get(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	views, err := s.bindings.ListClientNodes(ctx, r.ClientID)
	if err != nil {
		return nil, err
	}
	bindingAt := time.Now().UTC()
	var current *clients.NodeClientBinding
	for _, v := range views {
		if v.Binding.NodeID == nodeID {
			b := v.Binding
			current = &b
			break
		}
	}
	eligibility, err := s.eligibility.GetClientEligibility(ctx, r.ClientID, time.Now().UTC())
	b := CenterB{ReadAt: time.Now().UTC()}
	if err != nil {
		if !errors.Is(err, derrors.ErrNotFound) {
			return nil, err
		}
		b.Reason = "client_policy_missing"
	} else {
		b.Eligible = ptr(eligibility.Eligible)
		b.Reason = string(eligibility.Reason)
		b.ExpiresAt = eligibility.ExpiresAt
	}
	policy, err := s.policy.GetNodePolicy(ctx, nodeID)
	var a *CenterA
	if err != nil {
		if !errors.Is(err, derrors.ErrNotFound) {
			return nil, err
		}
	} else {
		a = &CenterA{policy.QuotaBytes, string(policy.Mode), time.Now().UTC()}
	}
	var frozen drafts.FrozenCompilation
	var source *Source
	sourceReason := ""
	if r.Source == "applied" {
		got, err := s.applied.ReadAppliedExportSource(ctx, nodeID)
		if err != nil {
			return nil, err
		}
		sourceReason = got.Reason
		frozen = got.Frozen
		if sourceReason == "" {
			source = &Source{r.Source, ptr(got.RevisionID), frozen.Draft.Version, got.RecordedAt, got.ReadAt, false}
		}
	} else {
		got, err := s.saved.CompileFrozen(ctx, nodeID)
		if err != nil {
			if !errors.Is(err, derrors.ErrNotFound) {
				return nil, err
			}
			sourceReason = "no_saved_draft"
		} else {
			frozen = got
			source = &Source{r.Source, nil, got.Draft.Version, got.Draft.UpdatedAt, time.Now().UTC(), true}
		}
	}
	var obs telemetry.ReadObservation
	if read != nil {
		obs, err = read(ctx, nodeID)
		if err != nil {
			obs = telemetry.ReadObservation{}
		}
	}
	observationAt := obs.ReadAt
	if observationAt.IsZero() {
		observationAt = time.Now().UTC()
	}
	// The persistent revision decodes JSON numbers as json.Number; normalize the
	// final JSON once without recompiling or touching the source document.
	var config map[string]any
	if source != nil {
		d := json.NewDecoder(bytes.NewReader(frozen.Compiled.JSON))
		d.UseNumber()
		if err := d.Decode(&config); err != nil {
			return nil, fmt.Errorf("decode compiled export source: %w", err)
		}
	}
	rows := make([]PreparedEndpoint, 0, len(r.Selection))
	for _, selection := range r.Selection {
		row := Row{NodeID: nodeID, InboundID: selection.InboundID, Label: node.Alias + " / " + selection.InboundID, Source: source, Endpoint: Endpoint{AdvertisedHost: selection.Advertised.Host, AdvertisedPort: selection.Advertised.Port}, Identity: Identity{ReadAt: identityAt}, Binding: Binding{ReadAt: bindingAt}, CenterB: b, CenterA: a, Runtime: Runtime{State: "unknown", ReadAt: observationAt}, Status: "exportable", Reasons: []Reason{}}
		if current != nil {
			row.Binding.Present = true
			row.Binding.Enabled = current.Enabled
			row.Binding.Selected = contains(current.InboundIDs, selection.InboundID)
		}
		endpoint := PreparedEndpoint{Row: row, Selection: selection}
		if source == nil {
			endpoint.Row.Status = "blocked"
			endpoint.Row.Reasons = append(endpoint.Row.Reasons, Reason{Code: sourceReason, Message: "Selected configuration source is unavailable"})
		} else {
			endpoint.coreType = frozen.Compiled.CoreType
			resolveMember(&endpoint, config, frozen, r.ClientID, client)
			resolveHostnameBinding(&endpoint, frozen)
			projectRuntime(&endpoint.Row, obs, frozen, r.ClientID)
			projectPolicyDifferences(&endpoint.Row)
		}
		input := traffic.UnavailabilityInput{BindingPresent: row.Binding.Present, BindingEnabled: row.Binding.Enabled, BindingSelected: row.Binding.Selected, ClientEligible: b.Eligible, ClientReason: b.Reason}
		if a != nil {
			input.NodeQuotaBytes = &a.QuotaBytes
		}
		if endpoint.Row.Runtime.NodeA != nil {
			input.NodeAllowed = &endpoint.Row.Runtime.NodeA.Allowed
		}
		if endpoint.Row.Runtime.ClientB != nil && !endpoint.Row.Runtime.ClientB.Eligible {
			endpoint.Row.Status = "blocked"
			endpoint.Row.Reasons = append(endpoint.Row.Reasons, Reason{Code: "runtime_client_ineligible", Message: "Observed Client B is ineligible"})
		}
		if endpoint.Row.Runtime.Decision != nil {
			input.InboundAllowed = &endpoint.Row.Runtime.Decision.InboundAllowed
			input.ClientAllowed = &endpoint.Row.Runtime.Decision.ClientAllowed
		}
		for _, reason := range traffic.ExplainUnavailable(input) {
			endpoint.Row.Reasons = append(endpoint.Row.Reasons, reason)
			if reason.Code != "node_policy_missing" {
				endpoint.Row.Status = "blocked"
			}
		}
		rows = append(rows, endpoint)
	}
	return rows, nil
}

// Binding metadata and authentication come from the same selected Frozen.
// An older applied source must never borrow values from the editable Draft.
func resolveHostnameBinding(e *PreparedEndpoint, frozen drafts.FrozenCompilation) {
	if e.Selection.EndpointSource != "hostname_binding" || e.Final == nil {
		return
	}
	finalTLS := text(object(e.Final["streamSettings"])["security"]) == "tls"
	if e.coreType == compiler.SingBoxCoreType {
		// The native member resolver only retains Final for a supported TLS shape.
		_, finalTLS = e.Final["tls"]
	}
	reason := "hostname_binding_missing"
	for _, in := range frozen.Draft.Document.Inbounds {
		if in.ID != e.Selection.InboundID {
			continue
		}
		if in.Security.Kind != "tls" || in.Security.TLS == nil || !finalTLS {
			reason = "hostname_binding_not_tls"
		} else if validHost(in.AdvertisedAddress) && validHost(in.Security.TLS.ServerName) {
			e.Selection.Advertised.Host = in.AdvertisedAddress
			e.Selection.TLS.ServerName = in.Security.TLS.ServerName
			e.Row.Endpoint.AdvertisedHost = in.AdvertisedAddress
			return
		}
		break
	}
	e.Row.Status = "blocked"
	e.Row.Reasons = append(e.Row.Reasons, Reason{Code: reason, Message: "Selected configuration has no usable TLS hostname binding"})
	// No renderer may fill a missing binding from another source or manual input.
	e.Final, e.Member = nil, nil
}

// Only compare already associated, known facts. Differences are warnings;
// center limits and observed Node limits retain their independent blocking.
func projectPolicyDifferences(row *Row) {
	if row.Runtime.State == "unknown" || row.Runtime.State == "source_mismatch" {
		return
	}
	if center, node := row.CenterA, row.Runtime.NodeA; center != nil && node != nil && (center.QuotaBytes != node.QuotaBytes || center.UsageMode != node.UsageMode) {
		row.Reasons = append(row.Reasons, Reason{Code: "center_node_policy_pending_sync", Message: "Center Node A policy differs from the observed Node policy; synchronization is pending"})
	}
	if center, node := row.CenterB, row.Runtime.ClientB; center.Eligible != nil && node != nil {
		sameExpiry := center.ExpiresAt == nil && node.ExpiresAt == nil || center.ExpiresAt != nil && node.ExpiresAt != nil && center.ExpiresAt.Equal(*node.ExpiresAt)
		if *center.Eligible != node.Eligible || center.Reason != node.Reason || !sameExpiry {
			row.Reasons = append(row.Reasons, Reason{Code: "center_client_policy_pending_sync", Message: "Center Client B eligibility differs from the observed Node eligibility; synchronization is pending"})
		}
	}
}
func resolveMember(e *PreparedEndpoint, config map[string]any, frozen drafts.FrozenCompilation, clientID string, current clients.GlobalClient) {
	tag := ""
	name := ""
	for _, binding := range frozen.Compiled.InboundBindings {
		if binding.InboundID == e.Selection.InboundID && contains(binding.ClientIDs, clientID) {
			tag = binding.Tag
			e.Row.Protocol = binding.Protocol
			break
		}
	}
	for _, identity := range frozen.Compiled.ClientIdentities {
		if identity.ClientID == clientID {
			name = identity.CoreEmail
			break
		}
	}
	if frozen.Compiled.CoreType == compiler.SingBoxCoreType {
		resolveSingBoxMember(e, config, tag, name, current)
		return
	}
	for i, value := range array(config["inbounds"]) {
		in := object(value)
		if text(in["tag"]) != tag || tag == "" || name == "" {
			continue
		}
		e.Path = fmt.Sprintf("compiled.inbounds[%d]", i)
		e.Final = in
		if listen, ok := in["listen"].(string); ok {
			e.Row.Endpoint.Listen = &listen
		}
		if port, ok := integer(in["port"]); ok {
			e.Row.Endpoint.ListenPort = &port
		}
		settings := object(in["settings"])
		members := settings["clients"]
		if members == nil {
			members = settings["users"]
		}
		for _, m := range array(members) {
			member := object(m)
			if text(member["email"]) != name {
				continue
			}
			e.Member = member
			auth := current.VLESSUUID
			field := "id"
			if e.Row.Protocol == "hysteria" {
				auth = current.HY2Auth
				field = "auth"
			}
			observeIdentityChange(e, text(member[field]) != auth || name != current.XrayUserStatIdentity)
			return
		}
	}
	markSourceMemberMissing(e)
}

func observeIdentityChange(e *PreparedEndpoint, changed bool) {
	e.Row.Identity.ChangedSinceSource = ptr(changed)
	if changed {
		e.Row.Reasons = append(e.Row.Reasons, Reason{Code: "identity_changed_since_source", Message: "Current identity differs; source authentication is retained until explicit Push"})
	}
}

func markSourceMemberMissing(e *PreparedEndpoint) {
	e.Row.Status = "blocked"
	e.Row.Reasons = append(e.Row.Reasons, Reason{Code: "source_member_missing", Message: "Client is not a selected member of this source"})
}
func projectRuntime(row *Row, obs telemetry.ReadObservation, frozen drafts.FrozenCompilation, clientID string) {
	if row.Source.Unapplied {
		row.Runtime.State = "unapplied"
	}
	defer func() {
		if row.Runtime.State == "unknown" {
			row.Reasons = append(row.Reasons, Reason{Code: "runtime_unknown", Message: "Current Node execution and limits are unconfirmed"})
		}
	}()
	section := obs.Observation.RuntimeConfirmation
	if section == nil || section.Error != nil || !section.Value.Confirmed {
		return
	}
	c := section.Value
	if c.NodeID != row.NodeID {
		return
	}
	row.Runtime.RevisionID = ptr(c.RevisionID)
	row.Runtime.CoreType = ptr(c.CoreType)
	row.Runtime.CoreVersion = ptr(c.CoreVersion)
	row.Runtime.ObservedAt = ptr(c.ObservedAt)
	if !row.Source.Unapplied && c.RevisionID != *row.Source.RevisionID {
		row.Runtime.State = "source_mismatch"
		row.Status = "blocked"
		row.Reasons = append(row.Reasons, Reason{Code: "runtime_source_mismatch", Message: "Observed Node revision differs from the applied export source"})
		return
	}
	limits := c.Limits
	if limits == nil || len(limits.Decisions) == 0 || limits.Decisions[0].Scope.Type != "node" || limits.Decisions[0].Scope.ID != row.NodeID {
		return
	}
	node := limits.Decisions[0]
	row.Runtime.NodeA = &RuntimeA{limits.NodeQuotaBytes, string(limits.NodeUsageMode), limits.NodeCycleUsage, node.Allowed}
	if row.Source.Unapplied {
		return
	}
	if c.CoreType != frozen.Compiled.CoreType || strings.TrimPrefix(c.CoreVersion, "v") != strings.TrimPrefix(frozen.Compiled.TargetVersion, "v") {
		row.Runtime.NodeA = nil
		return
	}
	for _, eligibility := range limits.ClientEligibilities {
		if eligibility.ClientID == clientID {
			row.Runtime.ClientB = &RuntimeB{eligibility.Eligible, eligibility.Reason, eligibility.ExpiresAt}
			break
		}
	}
	selected := false
	var inboundAllowed *bool
	for _, decision := range limits.Decisions[1:] {
		switch decision.Scope.Type {
		case "inbound":
			selected = decision.Scope.ID == row.InboundID
			if selected {
				inboundAllowed = ptr(decision.Allowed)
			}
		case "client":
			if selected && decision.Scope.ID == clientID && inboundAllowed != nil {
				row.Runtime.Decision = &RuntimeDecision{*inboundAllowed, decision.Allowed, decision.Reason}
				selected = false
			}
		}
	}
	if row.Runtime.ClientB != nil && row.Runtime.Decision != nil {
		row.Runtime.State = "observed_allow"
		if !node.Allowed || !row.Runtime.ClientB.Eligible || !row.Runtime.Decision.InboundAllowed || !row.Runtime.Decision.ClientAllowed {
			row.Runtime.State = "observed_block"
		}
	}
}
func ptr[T any](v T) *T           { return &v }
func text(v any) string           { s, _ := v.(string); return s }
func object(v any) map[string]any { m, _ := v.(map[string]any); return m }
func array(v any) []any           { a, _ := v.([]any); return a }
func integer(v any) (int, bool) {
	switch n := v.(type) {
	case json.Number:
		i, e := n.Int64()
		return int(i), e == nil
	case float64:
		return int(n), n == float64(int(n))
	case int:
		return n, true
	}
	return 0, false
}
func contains(values []string, v string) bool {
	for _, s := range values {
		if s == v {
			return true
		}
	}
	return false
}
