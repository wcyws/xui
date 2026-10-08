package templates

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
)

type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}
type DraftRepository interface {
	GetTx(context.Context, *sql.Tx, string) (drafts.Draft, error)
	SaveTx(context.Context, *sql.Tx, drafts.Draft) (drafts.Draft, error)
}
type ClientRepository interface {
	ListBindingsByNodeTx(context.Context, *sql.Tx, string) ([]clients.NodeClientBinding, error)
	UpsertBindingTx(context.Context, *sql.Tx, clients.NodeClientBinding) (clients.NodeClientBinding, error)
}
type CopyInput struct {
	Tag               string
	Port              int
	DefaultOutboundID string
	BindingDefaults   map[string]bool
}
type CopyResult struct {
	Draft     drafts.Draft
	InboundID string
	Bindings  []clients.NodeClientBinding
}
type InboundCopier struct {
	tx      TxRunner
	drafts  DraftRepository
	clients ClientRepository
}

func NewInboundCopier(tx TxRunner, drafts DraftRepository, clients ClientRepository) *InboundCopier {
	return &InboundCopier{tx: tx, drafts: drafts, clients: clients}
}

// CopyInbound copies saved configuration and membership in a single center transaction.
func (s *InboundCopier) CopyInbound(ctx context.Context, sourceNodeID, inboundID, targetNodeID string, input CopyInput) (CopyResult, error) {
	if ctx == nil || sourceNodeID == "" || inboundID == "" || targetNodeID == "" || sourceNodeID == targetNodeID || input.Tag == "" || input.Port < 1 || input.Port > 65535 || input.BindingDefaults == nil {
		return CopyResult{}, derrors.New(derrors.CodeInvalid, "inbound copy input is invalid")
	}
	if s == nil || s.tx == nil || s.drafts == nil || s.clients == nil {
		return CopyResult{}, derrors.New(derrors.CodeUnavailable, "inbound copy is unavailable")
	}
	var result CopyResult
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		source, err := s.drafts.GetTx(ctx, tx, sourceNodeID)
		if err != nil {
			return err
		}
		target, err := s.drafts.GetTx(ctx, tx, targetNodeID)
		if err != nil {
			return err
		}
		sourceBindings, err := s.clients.ListBindingsByNodeTx(ctx, tx, sourceNodeID)
		if err != nil {
			return err
		}
		targetBindings, err := s.clients.ListBindingsByNodeTx(ctx, tx, targetNodeID)
		if err != nil {
			return err
		}
		sourceIndex := slices.IndexFunc(source.Document.Inbounds, func(v drafts.InboundConfig) bool { return v.ID == inboundID })
		if sourceIndex < 0 {
			return derrors.New(derrors.CodeNotFound, "saved source inbound was not found")
		}
		occupied := make(map[string]bool)
		for _, v := range target.Document.Inbounds {
			if v.Tag == input.Tag || (v.Port != 0 && v.Port == input.Port) {
				return derrors.New(derrors.CodeConflict, "target inbound tag or port is already used")
			}
			occupied[v.ID] = true
		}
		for _, b := range targetBindings {
			for _, id := range b.InboundIDs {
				occupied[id] = true
			}
		}
		if input.DefaultOutboundID != "" && !slices.ContainsFunc(target.Document.Outbounds, func(v drafts.OutboundConfig) bool { return v.ID == input.DefaultOutboundID }) {
			return derrors.New(derrors.CodeInvalid, "explicit target outbound was not found")
		}
		id := ""
		for n := 1; ; n++ {
			id = fmt.Sprintf("inbound-%d", n)
			if !occupied[id] {
				break
			}
		}
		// These distinct, structurally identical carriers are converted field-for-field;
		// Go rejects a conversion if either schema gains an unmatched field.
		created, err := inbound.CreateInbound(targetNodeID, inbound.CreateInput{Source: inbound.InboundConfig(source.Document.Inbounds[sourceIndex]), ID: id, Tag: input.Tag, Port: input.Port, DefaultOutboundID: input.DefaultOutboundID})
		if err != nil {
			return err
		}
		inbounds := append(slices.Clone(target.Document.Inbounds), drafts.InboundConfig(created))
		saved, err := drafts.NewPatchService(copyDraftTx{s.drafts, tx}).PatchDraft(ctx, targetNodeID, drafts.Patch{Inbounds: &inbounds})
		if err != nil {
			return err
		}
		members := make([]string, 0)
		for _, b := range sourceBindings {
			if slices.Contains(b.InboundIDs, inboundID) {
				members = append(members, b.ClientID)
			}
		}
		bindings, err := CopyClientSet(ctx, clients.NewClientAssigner(copyBindingTx{s.clients, tx}), members, targetNodeID, id, targetBindings, input.BindingDefaults)
		if err != nil {
			return err
		}
		result = CopyResult{Draft: saved, InboundID: id, Bindings: bindings}
		return nil
	})
	if err != nil {
		if _, ok := derrors.CodeOf(err); ok {
			return CopyResult{}, err
		}
		return CopyResult{}, derrors.New("templates.copy_inbound_failed", "inbound copy transaction failed").WithWrap(err)
	}
	return result, nil
}

type copyDraftTx struct {
	repo DraftRepository
	tx   *sql.Tx
}

func (a copyDraftTx) GetOrCreate(ctx context.Context, id string) (drafts.Draft, error) {
	return a.repo.GetTx(ctx, a.tx, id)
}
func (a copyDraftTx) Save(ctx context.Context, v drafts.Draft) (drafts.Draft, error) {
	return a.repo.SaveTx(ctx, a.tx, v)
}

type copyBindingTx struct {
	repo ClientRepository
	tx   *sql.Tx
}

func (a copyBindingTx) UpsertBinding(ctx context.Context, v clients.NodeClientBinding) (clients.NodeClientBinding, error) {
	return a.repo.UpsertBindingTx(ctx, a.tx, v)
}
