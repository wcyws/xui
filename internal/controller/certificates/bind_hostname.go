package certificates

import (
	"context"
	"database/sql"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

type DraftPatcher interface {
	PatchDraft(context.Context, string, drafts.Patch) (drafts.Draft, error)
}

// ConfigureHostnameBinding injects the existing same-database read and save
// providers. Construction performs no business operation.
func (s *Service) ConfigureHostnameBinding(tx drafts.TxRunner, reader drafts.DraftReader, patcher DraftPatcher) {
	s.bindingTx, s.bindingDrafts, s.bindingPatcher = tx, reader, patcher
}

// BindHostnameToInbound copies one existing TLS target and saves the complete
// Inbounds group through the original standalone Patch. The short read
// transaction ends before Patch; these calls do not provide atomic read/write.
func (s *Service) BindHostnameToInbound(ctx context.Context, nodeID, inboundID string, in HostnameBindingInput) (drafts.Draft, error) {
	if !present(nodeID) || !present(inboundID) || !present(in.HostnameID) || !present(in.ProfileID) || in.CertificateIndex == nil {
		return drafts.Draft{}, invalid("explicit Node, inbound, hostname, Profile and certificate index are required")
	}
	if s.bindingTx == nil || s.bindingDrafts == nil || s.bindingPatcher == nil {
		return drafts.Draft{}, derrors.New(derrors.CodeUnavailable, "hostname binding save service unavailable")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return drafts.Draft{}, err
	}
	h, err := s.cloudflare.GetHostname(ctx, in.HostnameID)
	if err != nil {
		return drafts.Draft{}, err
	}
	p, err := s.profiles.GetProfile(ctx, in.ProfileID)
	if err != nil {
		return drafts.Draft{}, err
	}
	if h.NodeID != nodeID || p.NodeID != nodeID || p.HostnameID != h.ID {
		return drafts.Draft{}, invalid("hostname and Profile must belong to the selected Node and each other")
	}
	var saved drafts.Draft
	err = s.bindingTx.WithTx(ctx, func(tx *sql.Tx) error {
		var err error
		saved, err = s.bindingDrafts.GetTx(ctx, tx, nodeID)
		return err
	})
	if err != nil {
		return drafts.Draft{}, err
	}
	for i, target := range saved.Document.Inbounds {
		if target.ID != inboundID {
			continue
		}
		if target.Security.Kind != security.KindTLS || !transport.ValidateTransport(target.Transport.Kind, target.Transport).Valid || !security.ValidateSecurity(target.Security, target.Protocol, target.Transport, transport.SideInbound).Valid {
			return drafts.Draft{}, invalid("selected inbound must be an existing legal P0 TLS target")
		}
		index := *in.CertificateIndex
		certs := target.Security.TLS.Certificates
		if index < 0 || index > len(certs) || index < len(certs) && certs[index].Usage != "" && certs[index].Usage != "encipherment" {
			return drafts.Draft{}, invalid("select a server certificate entry or explicitly append one")
		}
		value, err := inbound.CreateInbound(nodeID, inbound.CreateInput{Source: inbound.InboundConfig(target), ID: target.ID, Tag: target.Tag, Port: target.Port, DefaultOutboundID: target.DefaultOutboundID})
		if err != nil {
			return drafts.Draft{}, err
		}
		value.Tag = target.Tag // Binding preserves an existing empty tag, too.
		value.AdvertisedAddress, value.Security.TLS.ServerName = h.FQDN, h.FQDN
		if index == len(certs) {
			value.Security.TLS.Certificates = append(value.Security.TLS.Certificates, security.TLSCertificate{Usage: "encipherment"})
		}
		value.Security.TLS.Certificates[index].CertificateFile = p.CertificatePath
		value.Security.TLS.Certificates[index].KeyFile = p.PrivateKeyPath
		saved.Document.Inbounds[i] = drafts.InboundConfig(value)
		return s.bindingPatcher.PatchDraft(ctx, nodeID, drafts.Patch{Inbounds: &saved.Document.Inbounds})
	}
	return drafts.Draft{}, derrors.New(derrors.CodeNotFound, "selected inbound was not found")
}
