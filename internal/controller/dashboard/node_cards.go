package dashboard

import (
	"context"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"net"
	"strings"
	"time"
)

type ManagementView struct {
	State      string     `json:"state"`
	ObservedAt *time.Time `json:"observed_at"`
}
type NodeCard struct {
	NodeID     string                     `json:"node_id"`
	Alias      string                     `json:"alias"`
	Management ManagementView             `json:"management"`
	Candidates []telemetry.ProbeCandidate `json:"candidates"`
	Selections []telemetry.ProbeRecord    `json:"selections"`
}
type NodeCards struct {
	Nodes      nodes.NodeLister
	Snapshots  SnapshotReader
	Probes     telemetry.ProbeRepository
	Candidates telemetry.ProbeCandidateReader
}

func (s *NodeCards) GetNodeCards(ctx context.Context) ([]NodeCard, error) {
	all, err := s.Nodes.List(ctx, nodes.NodeFilter{})
	if err != nil {
		return nil, err
	}
	out := []NodeCard{}
	for _, node := range all {
		card := NodeCard{NodeID: node.ID, Alias: node.Alias, Management: ManagementView{State: "unavailable"}}
		snapshot, err := s.Snapshots.GetLatest(ctx, node.ID)
		if err == nil {
			card.Management.ObservedAt = &snapshot.ObservedAt
			if !snapshot.ObservedAt.IsZero() && !snapshot.ObservedAt.After(time.Now()) && time.Since(snapshot.ObservedAt) <= 90*time.Second {
				card.Management.State = string(snapshot.State)
			}
		}
		card.Candidates, err = s.Candidates(ctx, node.ID)
		if err != nil {
			return nil, err
		}
		card.Selections, err = s.GetSelections(ctx, node.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, card)
	}
	return out, nil
}
func (s *NodeCards) GetSelections(ctx context.Context, id string) ([]telemetry.ProbeRecord, error) {
	// Candidate reader verifies the actual Node, without initializing Draft.
	if _, err := s.Candidates(ctx, id); err != nil {
		return nil, err
	}
	records, err := s.Probes.ListProbeSelections(ctx, id)
	if err != nil {
		return nil, err
	}
	for i := range records {
		r := records[i].Result
		if r != nil && (r.ObservedAt.IsZero() || r.ObservedAt.After(time.Now()) || time.Since(r.ObservedAt) > telemetry.ProxyProbeFreshness) {
			r.State = "stale"
		}
	}
	return records, nil
}
func (s *NodeCards) PutSelections(ctx context.Context, id string, selections []telemetry.ProbeSelection) ([]telemetry.ProbeRecord, error) {
	candidates, err := s.Candidates(ctx, id)
	if err != nil {
		return nil, err
	}
	if selections == nil {
		return nil, derrors.New(derrors.CodeInvalid, "selections must be an explicit array")
	}
	seen := map[string]bool{}
	for _, sel := range selections {
		if sel.NodeID != id || seen[sel.InboundID] || strings.TrimSpace(sel.ClientID) == "" || sel.Advertised.Port < 1 || sel.Advertised.Port > 65535 || !probeHostValid(sel.Advertised.Host) {
			return nil, derrors.New(derrors.CodeInvalid, "invalid or duplicate probe selection")
		}
		seen[sel.InboundID] = true
		found := false
		for _, candidate := range candidates {
			if candidate.InboundID == sel.InboundID {
				for _, client := range candidate.ClientIDs {
					if client == sel.ClientID {
						found = true
					}
				}
			}
		}
		if !found {
			return nil, derrors.New(derrors.CodeInvalid, "select an existing inbound and bound client")
		}
	}
	return s.Probes.ReplaceProbeSelections(ctx, id, selections, time.Now().UTC())
}
func probeHostValid(host string) bool {
	if net.ParseIP(host) != nil {
		return true
	}
	if host == "" || strings.ContainsAny(host, " /:@?#\\") {
		return false
	}
	for _, r := range host {
		if r > 127 {
			return false
		}
	}
	return true
}
