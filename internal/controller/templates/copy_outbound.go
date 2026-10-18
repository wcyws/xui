package templates

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

type OutboundCopyInput struct {
	Tag, DependencyOutboundID, DialerProxyOutboundID, DownloadDialerProxyOutboundID string
}
type OutboundCopyResult struct {
	Draft      drafts.Draft
	OutboundID string
}
type OutboundCopier struct {
	tx     TxRunner
	drafts DraftRepository
}

func NewOutboundCopier(tx TxRunner, drafts DraftRepository) *OutboundCopier {
	return &OutboundCopier{tx: tx, drafts: drafts}
}

// CopyOutbound reads saved values and appends one independent copy in the original Draft transaction.
func (s *OutboundCopier) CopyOutbound(ctx context.Context, sourceNodeID, outboundID, targetNodeID string, input OutboundCopyInput) (OutboundCopyResult, error) {
	if ctx == nil || sourceNodeID == "" || outboundID == "" || targetNodeID == "" || sourceNodeID == targetNodeID || input.Tag == "" {
		return OutboundCopyResult{}, derrors.New(derrors.CodeInvalid, "outbound copy input is invalid")
	}
	if s == nil || s.tx == nil || s.drafts == nil {
		return OutboundCopyResult{}, derrors.New(derrors.CodeUnavailable, "outbound copy is unavailable")
	}
	var result OutboundCopyResult
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		source, err := s.drafts.GetTx(ctx, tx, sourceNodeID)
		if err != nil {
			return err
		}
		target, err := s.drafts.GetTx(ctx, tx, targetNodeID)
		if err != nil {
			return err
		}
		original, err := uniqueCopyOutbound(source.Document.Outbounds, outboundID)
		if err != nil {
			return err
		}
		downloadDialer := ""
		if original.VLESS.DownloadSettings != nil && original.VLESS.DownloadSettings.Sockopt != nil {
			downloadDialer = original.VLESS.DownloadSettings.Sockopt.DialerProxy
		}
		if (downloadDialer == "") != (input.DownloadDialerProxyOutboundID == "") || (original.DependencyOutboundID == "") != (input.DependencyOutboundID == "") || (original.Sockopt.DialerProxy == "") != (input.DialerProxyOutboundID == "") {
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
			downloadTag := ""
			if v.VLESS.DownloadSettings != nil && v.VLESS.DownloadSettings.Sockopt != nil {
				downloadTag = v.VLESS.DownloadSettings.Sockopt.DialerProxy
			}
			if v.Tag == input.Tag || (v.Sockopt.DialerProxy != "" && v.Sockopt.DialerProxy == input.Tag) || (downloadTag != "" && downloadTag == input.Tag) {
				return derrors.New(derrors.CodeConflict, "target outbound tag is reserved")
			}
		}
		for _, v := range target.Document.Inbounds {
			occupied[v.DefaultOutboundID] = true
			if v.Sockopt.DialerProxy != "" && v.Sockopt.DialerProxy == input.Tag {
				return derrors.New(derrors.CodeConflict, "target outbound tag is reserved")
			}
		}
		id := ""
		for n := 1; ; n++ {
			id = fmt.Sprintf("outbound-%d", n)
			if !occupied[id] {
				break
			}
		}
		// Go checks structural correspondence with the persisted carrier, including JSON tags.
		created, err := outbound.CreateOutbound(targetNodeID, outbound.CreateInput{Source: outbound.OutboundConfig(original), ID: id, Tag: input.Tag, DependencyOutboundID: input.DependencyOutboundID, DialerProxy: dialerTag, DownloadDialerProxy: &downloadDialerTag})
		if err != nil {
			return err
		}
		outbounds := append(slices.Clone(target.Document.Outbounds), drafts.OutboundConfig(created))
		saved, err := drafts.NewPatchService(copyDraftTx{s.drafts, tx}).PatchDraft(ctx, targetNodeID, drafts.Patch{Outbounds: &outbounds})
		if err != nil {
			return err
		}
		result = OutboundCopyResult{Draft: saved, OutboundID: id}
		return nil
	})
	if err != nil {
		if _, ok := derrors.CodeOf(err); ok {
			return OutboundCopyResult{}, err
		}
		return OutboundCopyResult{}, derrors.New("templates.copy_outbound_failed", "outbound copy transaction failed").WithWrap(err)
	}
	return result, nil
}
func uniqueCopyOutbound(values []drafts.OutboundConfig, id string) (drafts.OutboundConfig, error) {
	var found drafts.OutboundConfig
	count := 0
	for _, v := range values {
		if v.ID == id {
			found = v
			count++
		}
	}
	if count == 0 {
		return drafts.OutboundConfig{}, derrors.New(derrors.CodeNotFound, "saved outbound was not found")
	}
	if count != 1 {
		return drafts.OutboundConfig{}, derrors.New(derrors.CodeInvalid, "saved outbound ID is not unique")
	}
	return found, nil
}
