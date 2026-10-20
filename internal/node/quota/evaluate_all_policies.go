package quota

import (
	"context"
	"fmt"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/counters"
)

// FullTrafficPolicyReader reads the current complete matched policy.
type FullTrafficPolicyReader interface {
	CurrentTrafficPolicy(context.Context) (trafficpolicy.TrafficPolicyDocument, error)
}

// NodeCounterReader reads one persisted Node traffic counter.
type NodeCounterReader interface {
	Get(counters.TrafficScope) (counters.TrafficCounter, error)
}

// EnforcementPlan contains decisions and final compiled targets; it does not
// claim that those decisions have been applied to the running Core.
type EnforcementPlan struct {
	NodeID   string
	Node     Decision
	Inbounds []InboundPlan
}

type InboundPlan struct {
	InboundID string
	XrayTag   string
	Protocol  string
	Decision  Decision
	Members   []MemberPlan
}

type MemberPlan struct {
	ServiceID            string
	ClientID             string
	XrayUserStatIdentity string
	Decision             Decision
}

func (m MemberPlan) IdentityID() string {
	if m.ServiceID != "" {
		return m.ServiceID
	}
	return m.ClientID
}

// EvaluateAllPolicies combines one complete policy and the exact persisted
// node cycle counter with the local Node, inbound, and client decisions.
func EvaluateAllPolicies(ctx context.Context, nodeID string, policyReader FullTrafficPolicyReader, counterReader NodeCounterReader, now time.Time) (EnforcementPlan, error) {
	policy, err := policyReader.CurrentTrafficPolicy(ctx)
	if err != nil {
		return EnforcementPlan{}, fmt.Errorf("quota: EvaluateAllPolicies: current traffic policy: %w", err)
	}
	counter, err := counterReader.Get(counters.TrafficScope{Type: "node", ID: nodeID})
	if err != nil {
		return EnforcementPlan{}, fmt.Errorf("quota: EvaluateAllPolicies: node counter: %w", err)
	}
	nodeDecision, err := EvaluateNodePolicy(policy, counter.CycleUsage)
	if err != nil {
		return EnforcementPlan{}, fmt.Errorf("quota: EvaluateAllPolicies: node policy: %w", err)
	}

	eligibilities := make(map[string]trafficpolicy.ClientEligibility, len(policy.ClientEligibilities))
	for _, received := range policy.ClientEligibilities {
		eligibilities[received.ClientID] = received
	}
	clientIdentities := make(map[string]string, len(policy.ClientIdentities))
	for _, identity := range policy.ClientIdentities {
		clientIdentities[identity.ClientID] = identity.XrayUserStatIdentity
	}
	serviceIdentities := map[string]string{}
	for _, v := range policy.ServiceIdentities {
		serviceIdentities[v.ServiceID] = v.XrayUserStatIdentity
	}
	inboundTags := make(map[string]string, len(policy.InboundIdentities))
	for _, identity := range policy.InboundIdentities {
		inboundTags[identity.ObjectID] = identity.XrayTag
	}

	plan := EnforcementPlan{NodeID: nodeID, Node: nodeDecision, Inbounds: make([]InboundPlan, 0, len(policy.InboundMemberships))}
	for _, binding := range policy.InboundMemberships {
		parent := EvaluateInboundPolicy(binding, nodeDecision)
		inbound := InboundPlan{
			InboundID: binding.InboundID,
			XrayTag:   inboundTags[binding.InboundID],
			Protocol:  binding.Protocol,
			Decision:  parent,
			Members:   make([]MemberPlan, 0, len(binding.ClientIDs)),
		}
		for _, clientID := range binding.ClientIDs {
			decision, err := EvaluateClientPolicy(binding, eligibilities[clientID], parent, now)
			if err != nil {
				return EnforcementPlan{}, fmt.Errorf("quota: EvaluateAllPolicies: inbound %q client %q: %w", binding.InboundID, clientID, err)
			}
			inbound.Members = append(inbound.Members, MemberPlan{
				ClientID: clientID, XrayUserStatIdentity: clientIdentities[clientID], Decision: decision,
			})
		}
		for _, id := range binding.ServiceIDs {
			inbound.Members = append(inbound.Members, MemberPlan{ServiceID: id, XrayUserStatIdentity: serviceIdentities[id], Decision: parent})
		}
		plan.Inbounds = append(plan.Inbounds, inbound)
	}
	return plan, nil
}
