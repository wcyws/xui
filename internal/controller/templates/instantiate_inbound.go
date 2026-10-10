package templates

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
)

func (s *Service) instantiateInbound(ctx context.Context, tx *sql.Tx, current Template, input InstantiateInput) (InstantiateResult, error) {
	snapshot, err := readInboundSnapshot(current)
	if err != nil {
		return InstantiateResult{}, err
	}
	target, err := s.drafts.GetTx(ctx, tx, input.TargetNodeID)
	if err != nil {
		return InstantiateResult{}, err
	}
	if s.bindings == nil {
		return InstantiateResult{}, derrors.New(derrors.CodeUnavailable, "template binding reader is unavailable")
	}
	bindings, err := s.bindings.ListBindingsByNodeTx(ctx, tx, input.TargetNodeID)
	if err != nil {
		return InstantiateResult{}, err
	}
	occupied := make(map[string]bool)
	for _, v := range target.Document.Inbounds {
		if v.Tag == input.Tag || (v.Port != 0 && v.Port == input.Port) {
			return InstantiateResult{}, derrors.New(derrors.CodeConflict, "target inbound tag or port is already used")
		}
		occupied[v.ID] = true
	}
	for _, b := range bindings {
		for _, id := range b.InboundIDs {
			occupied[id] = true
		}
	}
	if input.DefaultOutboundID != "" && !slices.ContainsFunc(target.Document.Outbounds, func(v drafts.OutboundConfig) bool { return v.ID == input.DefaultOutboundID }) {
		return InstantiateResult{}, derrors.New(derrors.CodeInvalid, "explicit target outbound was not found")
	}
	if (snapshot.Inbound.Sockopt.DialerProxy == "") != (input.DialerProxyOutboundID == "") {
		return InstantiateResult{}, derrors.New(derrors.CodeInvalid, "saved dialer reference requires its explicit target choice")
	}
	dialerTag := ""
	if input.DialerProxyOutboundID != "" {
		dialer, err := uniqueCopyOutbound(target.Document.Outbounds, input.DialerProxyOutboundID)
		if err != nil {
			return InstantiateResult{}, err
		}
		count := 0
		for _, v := range target.Document.Outbounds {
			if v.Tag == dialer.Tag {
				count++
			}
		}
		if dialer.Tag == "" || count != 1 {
			return InstantiateResult{}, derrors.New(derrors.CodeInvalid, "selected dialer outbound tag must be unique and nonempty")
		}
		dialerTag = dialer.Tag
	}
	id := ""
	for n := 1; ; n++ {
		id = fmt.Sprintf("inbound-%d", n)
		if !occupied[id] {
			break
		}
	}
	created, err := inbound.CreateInbound(input.TargetNodeID, inbound.CreateInput{Source: inbound.InboundConfig(snapshot.Inbound), ID: id, Tag: input.Tag, Port: input.Port, DefaultOutboundID: input.DefaultOutboundID})
	if err != nil {
		return InstantiateResult{}, err
	}
	created.Sockopt.DialerProxy = dialerTag
	inbounds := append(slices.Clone(target.Document.Inbounds), drafts.InboundConfig(created))
	saved, err := drafts.NewPatchService(copyDraftTx{s.drafts, tx}).PatchDraft(ctx, input.TargetNodeID, drafts.Patch{Inbounds: &inbounds})
	if err != nil {
		return InstantiateResult{}, err
	}
	return InstantiateResult{TemplateID: current.ID, TemplateVersion: snapshot.Version, InboundID: created.ID, Draft: saved}, nil
}
