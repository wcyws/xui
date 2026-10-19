package templates

import (
	"context"
	"database/sql"
	"fmt"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"slices"
)

// InstantiateTemplate reads the current snapshot and saves one independent value
// in the caller-owned transaction. It never rereads or changes the source.
func (s *Service) InstantiateTemplate(ctx context.Context, id string, input InstantiateInput) (InstantiateResult, error) {
	if ctx == nil || id == "" || input.TargetNodeID == "" {
		return InstantiateResult{}, derrors.New(derrors.CodeInvalid, "template instantiation input is invalid")
	}
	if input.Type == "node" {
		if input.APIAddress == "" || input.Tag != "" || input.Port != 0 || input.DefaultOutboundID != "" || input.DependencyOutboundID != "" || input.DialerProxyOutboundID != "" || input.DownloadDialerProxyOutboundID != "" {
			return InstantiateResult{}, derrors.New(derrors.CodeInvalid, "template instantiation input is invalid")
		}
	} else if input.ReplaceDocument || input.Tag == "" || input.APIAddress != "" || (input.Type != "" && input.Type != "inbound") || (input.Type == "inbound" && (input.Port < 1 || input.Port > 65535 || input.DependencyOutboundID != "" || input.DownloadDialerProxyOutboundID != "")) || (input.Type == "" && (input.Port != 0 || input.DefaultOutboundID != "")) {
		return InstantiateResult{}, derrors.New(derrors.CodeInvalid, "template instantiation input is invalid")
	}
	if err := s.available(); err != nil {
		return InstantiateResult{}, err
	}
	var result InstantiateResult
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		current, err := s.templates.GetTx(ctx, tx, id)
		if err != nil {
			return err
		}
		kind, err := snapshotType(current)
		if err != nil {
			return err
		}
		if kind == "node" {
			if input.Type != "node" {
				return derrors.New(derrors.CodeInvalid, "template type does not match request")
			}
			result, err = s.instantiateNode(ctx, tx, current, input)
			return err
		}
		if kind == "inbound" {
			if input.Type != "inbound" {
				return derrors.New(derrors.CodeInvalid, "template type does not match request")
			}
			result, err = s.instantiateInbound(ctx, tx, current, input)
			return err
		}
		if input.Type != "" {
			return derrors.New(derrors.CodeInvalid, "template type does not match request")
		}
		snapshot, err := readSnapshot(current)
		if err != nil {
			return err
		}
		original := snapshot.Outbound
		target, err := s.drafts.GetTx(ctx, tx, input.TargetNodeID)
		if err != nil {
			return err
		}
		if (original.DependencyOutboundID == "") != (input.DependencyOutboundID == "") || (original.Sockopt.DialerProxy == "") != (input.DialerProxyOutboundID == "") || (downloadDialer(original) == "") != (input.DownloadDialerProxyOutboundID == "") {
			return derrors.New(derrors.CodeInvalid, "each saved reference requires its explicit target choice")
		}
		if input.DependencyOutboundID != "" {
			if _, err := uniqueCopyOutbound(target.Document.Outbounds, input.DependencyOutboundID); err != nil {
				return err
			}
		}
		resolveDialerTag := func(id string) (string, error) {
			if id == "" {
				return "", nil
			}
			dialer, err := uniqueCopyOutbound(target.Document.Outbounds, id)
			if err != nil {
				return "", err
			}
			if dialer.Tag == "" {
				return "", derrors.New(derrors.CodeInvalid, "selected dialer outbound has no tag")
			}
			count := 0
			for _, v := range target.Document.Outbounds {
				if v.Tag == dialer.Tag {
					count++
				}
			}
			if count != 1 {
				return "", derrors.New(derrors.CodeInvalid, "selected dialer outbound tag is not unique")
			}
			return dialer.Tag, nil
		}
		dialerTag, err := resolveDialerTag(input.DialerProxyOutboundID)
		if err != nil {
			return err
		}
		downloadDialerTag, err := resolveDialerTag(input.DownloadDialerProxyOutboundID)
		if err != nil {
			return err
		}
		occupied := make(map[string]bool)
		for _, v := range target.Document.Outbounds {
			occupied[v.ID] = true
			occupied[v.DependencyOutboundID] = true
			if v.Tag == input.Tag || (v.Sockopt.DialerProxy != "" && v.Sockopt.DialerProxy == input.Tag) || (downloadDialer(v) != "" && downloadDialer(v) == input.Tag) {
				return derrors.New(derrors.CodeConflict, "target outbound tag is reserved")
			}
		}
		for _, v := range target.Document.Inbounds {
			occupied[v.DefaultOutboundID] = true
			if v.Sockopt.DialerProxy != "" && v.Sockopt.DialerProxy == input.Tag {
				return derrors.New(derrors.CodeConflict, "target outbound tag is reserved")
			}
		}
		newID := ""
		for n := 1; ; n++ {
			newID = fmt.Sprintf("outbound-%d", n)
			if !occupied[newID] {
				break
			}
		}
		// Go checks structural correspondence with the persisted carrier, including JSON tags.
		created, err := outbound.CreateOutbound(input.TargetNodeID, outbound.CreateInput{Source: outbound.OutboundConfig(original), ID: newID, Tag: input.Tag, DependencyOutboundID: input.DependencyOutboundID, DialerProxy: dialerTag, DownloadDialerProxy: &downloadDialerTag})
		if err != nil {
			return err
		}
		outbounds := append(slices.Clone(target.Document.Outbounds), drafts.OutboundConfig(created))
		saved, err := drafts.NewPatchService(copyDraftTx{s.drafts, tx}).PatchDraft(ctx, input.TargetNodeID, drafts.Patch{Outbounds: &outbounds})
		if err != nil {
			return err
		}

		result = InstantiateResult{TemplateID: id, TemplateVersion: snapshot.Version, OutboundID: created.ID, Draft: saved}
		return nil
	})
	if err != nil {
		return InstantiateResult{}, serviceError(err)
	}
	return result, nil
}
