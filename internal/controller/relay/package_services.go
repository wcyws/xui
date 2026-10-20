package relay

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/events"
)

// VerifyPackageServices is only the existing complete-package verifier's new
// member category. It cannot recreate a deleted or incompatible RelayLink.
func (s *Service) VerifyPackageServices(ctx context.Context, nodeID string, members []events.PackageServiceMember) error {
	return s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		current, err := s.ReadRelaysTx(ctx, tx, nodeID)
		if err != nil {
			return err
		}
		for _, m := range members {
			found := false
			for _, r := range current {
				if r.LinkID != m.LinkID || r.ServiceID != m.ServiceID || r.Version != m.Version || r.Role != m.Role {
					continue
				}
				if r.Role == "landing" && (r.InboundID != m.InboundID || r.Member.StatIdentity != m.StatIdentity || m.OutboundID != "") {
					continue
				}
				if r.Role == "source" && (r.OutboundID != m.OutboundID || m.InboundID != "" || m.StatIdentity != "") {
					continue
				}
				link, err := s.links.GetTx(ctx, tx, r.LinkID)
				if err != nil {
					return err
				}
				p, err := decodePayload(link)
				if err != nil {
					return err
				}
				digest := sha256.Sum256([]byte(p.Credential.VLESSUUID))
				if hex.EncodeToString(digest[:]) != m.AuthenticationSHA256 {
					continue
				}
				found = true
				break
			}
			if !found {
				return relayError(derrors.CodeConflict, "package service no longer matches the current relay credential and owned association", nodeID, "services[link_id="+m.LinkID+"]")
			}
		}
		return nil
	})
}
