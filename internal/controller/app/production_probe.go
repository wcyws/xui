package app

import (
	"context"
	"database/sql"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/drafts"
	domainexport "github.com/wcyws/xui/internal/controller/export"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"slices"
)

func productionProbeSource(exporter *domainexport.Service, reader domainexport.RuntimeConfirmationReader) telemetry.ProbeSource {
	return func(ctx context.Context, s telemetry.ProbeSelection, port int) (telemetry.ProbeInput, error) {
		result, err := exporter.ExportProxyProbe(ctx, domainexport.ExportRequest{
			ClientID: s.ClientID, LocalSOCKSPort: &port,
			Selection: []domainexport.Selection{{
				NodeID: s.NodeID, InboundID: s.InboundID,
				Advertised: domainexport.Advertised{Host: s.Advertised.Host, Port: s.Advertised.Port},
				TLS:        domainexport.TLSInput{ServerName: s.TLS.ServerName, RealityShortID: s.TLS.RealityShortID, PinSHA256: s.TLS.PinSHA256},
			}},
		}, reader)
		return probeInputFromExport(result, err)
	}
}

func probeInputFromExport(result domainexport.ExportResult, err error) (telemetry.ProbeInput, error) {
	input := telemetry.ProbeInput{State: "unavailable", Reason: "source_unavailable"}
	if len(result.Rows) != 1 {
		return input, err
	}
	row := result.Rows[0]
	if row.Source != nil && row.Source.RevisionID != nil {
		input.RevisionID = *row.Source.RevisionID
	}
	if err != nil {
		return input, err
	}
	if result.Artifact != nil {
		if row.Runtime.State != "observed_allow" {
			input.Reason = "runtime_unknown"
			return input, nil
		}
		input.Config = []byte(result.Artifact.Content)
		return input, nil
	}
	if row.Status == "unsupported" {
		input.State = "unsupported"
		input.Reason = "unsupported_parameter"
	} else if row.Source != nil {
		input.State = "blocked"
		input.Reason = "connection_blocked"
	}
	// Only renderer reason codes, never raw provider/Core text or URI.
	if len(row.Reasons) > 0 {
		input.Reason = row.Reasons[0].Code
	}
	return input, nil
}

func productionProbeCandidates(tx *storecore.Transactor, nodes *storenodes.Repository, draftRepo *storedrafts.Repository, clientRepo *storeclients.Repository) telemetry.ProbeCandidateReader {
	return func(ctx context.Context, id string) ([]telemetry.ProbeCandidate, error) {
		if _, err := nodes.Get(ctx, id); err != nil {
			return nil, err
		}
		var draft drafts.Draft
		var bindings []clients.NodeClientBinding
		err := tx.WithTx(ctx, func(sqlTx *sql.Tx) error {
			var err error
			draft, err = draftRepo.GetTx(ctx, sqlTx, id)
			if errors.Is(err, derrors.ErrNotFound) {
				return nil
			}
			if err != nil {
				return err
			}
			bindings, err = clientRepo.ListBindingsByNodeTx(ctx, sqlTx, id)
			return err
		})
		if err != nil {
			return nil, err
		}
		out := []telemetry.ProbeCandidate{}
		for _, inbound := range draft.Document.Inbounds {
			c := telemetry.ProbeCandidate{InboundID: inbound.ID, Label: inbound.Tag, ClientIDs: []string{}}
			for _, binding := range bindings {
				if slices.Contains(binding.InboundIDs, inbound.ID) {
					c.ClientIDs = append(c.ClientIDs, binding.ClientID)
				}
			}
			out = append(out, c)
		}
		return out, nil
	}
}
