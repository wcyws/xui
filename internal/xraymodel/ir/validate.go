package ir

import "sort"

// ValidateGraph (C11-F03) inspects a [ResolvedIR] for the structural problems
// the Neutral IR layer can determine on its own and returns a structured
// [ValidationReport]. It does NOT emit Xray JSON; that is PM06's job.
//
// It checks, per the catalog contract "检查 tag、端口、ID、依赖循环":
//
//   - Duplicate inbound IDs ([validation.duplicate_id], severity error).
//   - Duplicate outbound IDs ([validation.duplicate_id], severity error).
//   - Duplicate inbound tags and duplicate outbound tags
//     ([validation.duplicate_tag], severity error).
//   - Dangling default-outbound references ([validation.dangling_ref], severity
//     error). These are normally caught by [ResolveReferences], but
//     ValidateGraph defends in depth for IR consumers that build a ResolvedIR
//     by other means.
//   - Inbound listen-port conflicts ([validation.port_conflict], severity
//     error): two inbounds sharing the same non-zero port.
//   - Unset inbound port ([validation.unset_port], severity error): a port of 0
//     is not a valid listener.
//   - Inbound protocol boundary ([validation.inbound_protocol_unsupported],
//     severity error): P0 inbounds are limited to VLESS and Hysteria2. Outbound
//     protocol kinds remain broader.
//   - Outbound dependency edges: dangling edges
//     ([validation.dangling_dependency], severity error) and cycles
//     ([validation.dependency_cycle], severity error) are checked on the
//     minimal Neutral IR graph field. This does not build relay or route
//     behavior. The reachability check
//     ([validation.unreachable_outbound]) instead flags outbounds that no
//     inbound references and that are not the implicit node-level defaults
//     (Freedom/Blackhole), since those are the catalog's "不可达" case.
//
// Findings are emitted in a stable order so the report is deterministic and
// golden-testable: errors before warnings, then by (object_type, object_id,
// code). The report's [ValidationReport.Valid] flag is true iff there are no
// SeverityError findings.
//
// ValidateGraph does NOT mutate its input and does NOT return an error: every
// problem is a finding. (A hard failure mode is reserved for
// [CodeValidationGraph] but is not produced by this milestone's checks.)
func ValidateGraph(irNode ResolvedIR) ValidationReport {
	var findings []Validation

	inboundByID := map[string]int{}
	inboundByTag := map[string]int{}
	portOwners := map[int]string{} // port -> first owning inbound id

	for i := range irNode.Inbounds {
		ib := &irNode.Inbounds[i]

		if !isAllowedInboundProtocol(ib.Protocol) {
			findings = append(findings, Validation{
				Severity:   SeverityError,
				Code:       "validation.inbound_protocol_unsupported",
				Message:    "inbound protocol is not allowed in P0; only vless and hysteria2 are supported",
				ObjectID:   ib.ID,
				ObjectType: "inbound",
				Path:       pathf("inbounds[id=%s].protocol", ib.ID),
			})
		}

		// Duplicate inbound ID.
		if ib.ID != "" {
			if _, dup := inboundByID[ib.ID]; dup {
				findings = append(findings, Validation{
					Severity:   SeverityError,
					Code:       "validation.duplicate_id",
					Message:    "inbound id is not unique within the node",
					ObjectID:   ib.ID,
					ObjectType: "inbound",
					Path:       pathf("inbounds[id=%s].id", ib.ID),
				})
			}
			inboundByID[ib.ID] = i
		}

		// Duplicate inbound tag.
		if ib.Tag != "" {
			if _, dup := inboundByTag[ib.Tag]; dup {
				findings = append(findings, Validation{
					Severity:   SeverityError,
					Code:       "validation.duplicate_tag",
					Message:    "inbound tag is not unique within the node",
					ObjectID:   ib.Tag,
					ObjectType: "inbound",
					Path:       pathf("inbounds[tag=%s].tag", ib.Tag),
				})
			}
			inboundByTag[ib.Tag] = i
		}

		// Unset port.
		if ib.Port == 0 {
			findings = append(findings, Validation{
				Severity:   SeverityError,
				Code:       "validation.unset_port",
				Message:    "inbound port is unset (0)",
				ObjectID:   ib.ID,
				ObjectType: "inbound",
				Path:       pathf("inbounds[id=%s].port", ib.ID),
			})
		} else if existing, taken := portOwners[ib.Port]; taken {
			// Port conflict: two inbounds share the same non-zero port.
			findings = append(findings, Validation{
				Severity:   SeverityError,
				Code:       "validation.port_conflict",
				Message:    "inbound port conflicts with another inbound",
				ObjectID:   ib.ID,
				ObjectType: "inbound",
				Path:       pathf("inbounds[id=%s].port", ib.ID),
			})
			_ = existing // the first owner is already named by its own finding path
		} else {
			portOwners[ib.Port] = ib.ID
		}
	}

	outboundByID := map[string]int{}
	outboundByTag := map[string]int{}
	referencedOutbounds := map[string]bool{}
	outboundDependencies := map[string]string{}

	for i := range irNode.Outbounds {
		ob := &irNode.Outbounds[i]

		if ob.ID != "" {
			if _, dup := outboundByID[ob.ID]; dup {
				findings = append(findings, Validation{
					Severity:   SeverityError,
					Code:       "validation.duplicate_id",
					Message:    "outbound id is not unique within the node",
					ObjectID:   ob.ID,
					ObjectType: "outbound",
					Path:       pathf("outbounds[id=%s].id", ob.ID),
				})
			}
			outboundByID[ob.ID] = i
		}
		if ob.Tag != "" {
			if _, dup := outboundByTag[ob.Tag]; dup {
				findings = append(findings, Validation{
					Severity:   SeverityError,
					Code:       "validation.duplicate_tag",
					Message:    "outbound tag is not unique within the node",
					ObjectID:   ob.Tag,
					ObjectType: "outbound",
					Path:       pathf("outbounds[tag=%s].tag", ob.Tag),
				})
			}
			outboundByTag[ob.Tag] = i
		}
	}
	for i := range irNode.Outbounds {
		ob := &irNode.Outbounds[i]
		if ob.ID == "" || ob.DependencyOutboundID == "" {
			continue
		}
		outboundDependencies[ob.ID] = ob.DependencyOutboundID
		if _, exists := outboundByID[ob.DependencyOutboundID]; !exists {
			findings = append(findings, Validation{
				Severity:   SeverityError,
				Code:       "validation.dangling_dependency",
				Message:    "outbound dependency does not resolve to an outbound",
				ObjectID:   ob.ID,
				ObjectType: "outbound",
				Path:       pathf("outbounds[id=%s].dependency_outbound_id", ob.ID),
			})
		}
	}

	// Inbound -> outbound references: dangling check + reachability bookkeeping.
	for i := range irNode.Inbounds {
		ib := &irNode.Inbounds[i]
		if ib.ResolvedOutboundID != "" {
			referencedOutbounds[ib.ResolvedOutboundID] = true
			if _, exists := outboundByID[ib.ResolvedOutboundID]; !exists {
				findings = append(findings, Validation{
					Severity:   SeverityError,
					Code:       "validation.dangling_ref",
					Message:    "inbound default outbound does not resolve to an outbound",
					ObjectID:   ib.ID,
					ObjectType: "inbound",
					Path:       pathf("inbounds[id=%s].default_outbound_id", ib.ID),
				})
			}
		}
	}

	// An outbound dependency means the target is also needed once the source is
	// reachable from an inbound. This keeps reachability meaningful for the
	// minimal graph without introducing route construction.
	queue := make([]string, 0, len(referencedOutbounds))
	for id := range referencedOutbounds {
		queue = append(queue, id)
	}
	for head := 0; head < len(queue); head++ {
		if dependency, ok := outboundDependencies[queue[head]]; ok && !referencedOutbounds[dependency] {
			referencedOutbounds[dependency] = true
			queue = append(queue, dependency)
		}
	}

	// Reachability: flag outbounds referenced by no inbound AND that are not
	// implicit node-level defaults (Freedom/Blackhole), which the catalog treats
	// as always-present. This is the "不可达" case the catalog asks about.
	for i := range irNode.Outbounds {
		ob := &irNode.Outbounds[i]
		if ob.ID == "" {
			continue
		}
		if referencedOutbounds[ob.ID] {
			continue
		}
		if isImplicitDefaultOutbound(ob.Protocol) {
			continue
		}
		findings = append(findings, Validation{
			Severity:   SeverityWarning,
			Code:       "validation.unreachable_outbound",
			Message:    "outbound is not referenced by any inbound and is not an implicit default",
			ObjectID:   ob.ID,
			ObjectType: "outbound",
			Path:       pathf("outbounds[id=%s]", ob.ID),
		})
	}

	// Dependency cycle check over the minimal outbound-to-outbound graph edge.
	cycles := detectDependencyCycles(irNode)
	findings = append(findings, cycles...)

	stableSortFindings(findings)
	report := ValidationReport{
		Valid:    !hasError(findings),
		Findings: findings,
	}
	if report.Findings == nil {
		report.Findings = []Validation{}
	}
	return report
}

// isImplicitDefaultOutbound reports whether a protocol kind is an implicit
// node-level default that need not be referenced by an inbound (Freedom acts as
// the catch-all route target; Blackhole is a deliberate drop). These are exempt
// from the reachability warning so the catalog's "always-present Freedom" rule
// does not produce noise.
func isImplicitDefaultOutbound(p ProtocolKind) bool {
	switch p {
	case ProtocolFreedom, ProtocolBlackhole:
		return true
	}
	return false
}

func isAllowedInboundProtocol(p ProtocolKind) bool {
	return p == ProtocolVLESS || p == ProtocolHysteria2
}

// detectDependencyCycles finds real cycles in the minimal outbound dependency
// graph. Dangling edges are reported by ValidateGraph and are excluded here so
// a missing target cannot masquerade as a cycle.
func detectDependencyCycles(irNode ResolvedIR) []Validation {
	outboundIDs := make(map[string]struct{}, len(irNode.Outbounds))
	edges := make(map[string]string, len(irNode.Outbounds))
	for i := range irNode.Outbounds {
		ob := &irNode.Outbounds[i]
		if ob.ID == "" {
			continue
		}
		outboundIDs[ob.ID] = struct{}{}
	}
	for i := range irNode.Outbounds {
		ob := &irNode.Outbounds[i]
		if ob.ID == "" || ob.DependencyOutboundID == "" {
			continue
		}
		if _, exists := outboundIDs[ob.DependencyOutboundID]; exists {
			edges[ob.ID] = ob.DependencyOutboundID
		}
	}

	ids := make([]string, 0, len(edges))
	for id := range edges {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	const (
		unvisited = uint8(iota)
		visiting
		visited
	)
	state := make(map[string]uint8, len(ids))
	stack := make([]string, 0, len(ids))
	cycleIDs := map[string]struct{}{}
	var visit func(string)
	visit = func(id string) {
		state[id] = visiting
		stack = append(stack, id)
		if next, ok := edges[id]; ok {
			switch state[next] {
			case unvisited:
				visit(next)
			case visiting:
				for i := len(stack) - 1; i >= 0; i-- {
					cycleIDs[stack[i]] = struct{}{}
					if stack[i] == next {
						break
					}
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[id] = visited
	}
	for _, id := range ids {
		if state[id] == unvisited {
			visit(id)
		}
	}

	cycleList := make([]string, 0, len(cycleIDs))
	for id := range cycleIDs {
		cycleList = append(cycleList, id)
	}
	sort.Strings(cycleList)
	findings := make([]Validation, 0, len(cycleList))
	for _, id := range cycleList {
		findings = append(findings, Validation{
			Severity:   SeverityError,
			Code:       "validation.dependency_cycle",
			Message:    "outbound dependency participates in a cycle",
			ObjectID:   id,
			ObjectType: "outbound",
			Path:       pathf("outbounds[id=%s].dependency_outbound_id", id),
		})
	}
	return findings
}

// hasError reports whether findings contains at least one SeverityError.
func hasError(findings []Validation) bool {
	for i := range findings {
		if findings[i].Severity == SeverityError {
			return true
		}
	}
	return false
}

// stableSortFindings sorts errors before warnings, then by
// (object_type, object_id, code), giving a deterministic, golden-testable
// report that does not depend on slice construction order.
func stableSortFindings(findings []Validation) {
	if len(findings) <= 1 {
		return
	}
	sort.SliceStable(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		// Errors before warnings.
		if a.Severity != b.Severity {
			return a.Severity == SeverityError
		}
		// Then by the complete finding identity, keeping equal reports independent
		// from the order in which checks happened to append their findings.
		if a.ObjectType != b.ObjectType {
			return a.ObjectType < b.ObjectType
		}
		if a.ObjectID != b.ObjectID {
			return a.ObjectID < b.ObjectID
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Message < b.Message
	})
}
