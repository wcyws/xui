//go:build linux

package certificates

import (
	"context"
	"time"

	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/node/cert"
)

type StatusView struct {
	NodeID            string                     `json:"node_id"`
	SavedProfiles     []Profile                  `json:"saved_profiles"`
	Installations     []cert.CertificateSnapshot `json:"installations"`
	InstallationError *string                    `json:"installation_error"`
	Autonomy          *cert.AutonomyObservation  `json:"autonomy"`
	AutonomyError     *string                    `json:"autonomy_error"`
	ReceivedAt        *time.Time                 `json:"received_at"`
	ReadAt            time.Time                  `json:"read_at"`
	ErrorCode         *string                    `json:"error_code"`
}

func (s *Service) GetCertificateStatus(ctx context.Context, nodeID string) (StatusView, error) {
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return StatusView{}, err
	}
	profiles, err := s.profiles.ListProfiles(ctx, nodeID)
	if err != nil {
		return StatusView{}, err
	}
	view := StatusView{NodeID: nodeID, SavedProfiles: profiles, ReadAt: time.Now().UTC()}
	readCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	read, err := telemetry.NewNodeObservationReader(s.nodes, s.transport).ReadNodeObservation(readCtx, nodeID)
	if err != nil {
		code := "certificate_observation.unavailable"
		view.ErrorCode = &code
		return view, nil
	}
	view.ReceivedAt = &read.ReadAt
	o := read.Observation
	if o.Certificates.Error != nil {
		code := "certificate_snapshot.failed"
		view.InstallationError = &code
	} else {
		view.Installations = o.Certificates.Value
	}
	if a := o.CertificateAutonomy; a != nil {
		if a.Error != nil || a.Value.NodeID != nodeID {
			code := "certificate_autonomy.unavailable"
			view.AutonomyError = &code
		} else {
			view.Autonomy = &a.Value
		}
	}
	return view, nil
}
