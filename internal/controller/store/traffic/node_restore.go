package traffic

import (
	"context"
	"time"

	traffic "github.com/wcyws/xui/internal/contracts/traffic"
)

// PrepareNodeRestoreBasis is called under the shared polling exclusion, after
// the final real observations and the candidate's prior coordinate were booked
// by IngestClientContributions. H is read from that original ledger.
func (r *ContributionRepository) PrepareNodeRestoreBasis(ctx context.Context, id, digest string, start traffic.TrafficContributionSnapshot) (traffic.NodeRecoveryBasis, error) {
	basis := traffic.NodeRecoveryBasis{Kind: traffic.ExplicitNodeRestore, NodeID: start.NodeID, RestoreID: id, PackageSHA256: digest, EstablishedAt: time.Now().UTC(), Previous: start.Recovery, Clients: []traffic.RecoveryClientBasis{}}
	for _, c := range start.Clients {
		var up, down int64
		if err := r.db.QueryRowContext(ctx, getContributionWatermarkSQL, start.NodeID, c.ScopeID).Scan(&up, &down); err != nil {
			return traffic.NodeRecoveryBasis{}, err
		}
		basis.Clients = append(basis.Clients, traffic.RecoveryClientBasis{ClientID: c.ScopeID, StartUplink: c.UplinkTotal, StartDownlink: c.DownlinkTotal, BookedUplink: up, BookedDownlink: down})
	}
	return basis, nil
}
