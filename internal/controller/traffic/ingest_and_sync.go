package traffic

import (
	"context"
	"errors"

	contract "github.com/wcyws/xui/internal/contracts/traffic"
)

type ContributionIngester interface {
	IngestClientContributions(context.Context, contract.TrafficContributionSnapshot) (ContributionIngestResult, error)
}
type ClientEligibilitySynchronizer interface {
	SyncClientEligibility(context.Context, string) (ClientEligibilitySyncResult, error)
}
type GlobalUsageUpdate struct {
	Ingested      bool                          `json:"ingested"`
	Contribution  ContributionIngestResult      `json:"contribution"`
	ClientResults []ClientEligibilitySyncResult `json:"client_results"`
}
type ContributionCoordinator struct {
	repository ContributionIngester
	sync       ClientEligibilitySynchronizer
}

func NewContributionCoordinator(repository ContributionIngester, sync ClientEligibilitySynchronizer) *ContributionCoordinator {
	return &ContributionCoordinator{repository, sync}
}
func (c *ContributionCoordinator) IngestClientContributions(ctx context.Context, snapshot contract.TrafficContributionSnapshot) (GlobalUsageUpdate, error) {
	contribution, err := c.repository.IngestClientContributions(ctx, snapshot)
	if err != nil {
		return GlobalUsageUpdate{}, err
	}
	result := GlobalUsageUpdate{Ingested: true, Contribution: contribution, ClientResults: []ClientEligibilitySyncResult{}}
	seen := map[string]bool{}
	var failures []error
	for _, client := range snapshot.Clients {
		if seen[client.ScopeID] {
			continue
		}
		seen[client.ScopeID] = true
		synced, err := c.sync.SyncClientEligibility(ctx, client.ScopeID)
		result.ClientResults = append(result.ClientResults, synced)
		if err != nil {
			failures = append(failures, err)
		}
	}
	if err := errors.Join(failures...); err != nil {
		return result, &eligibilitySyncError{err}
	}
	return result, nil
}
