package templates

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/traffic"
)

type CloneNodeInput struct {
	Alias, Host, Credential, APIAddress string
	Port                                int
}
type CloneNodeSource struct {
	NodeID       string    `json:"node_id"`
	DraftVersion int64     `json:"draft_version"`
	SavedAt      time.Time `json:"saved_at"`
}
type CloneNodeResult struct {
	Node       nodes.Node              `json:"node"`
	Draft      drafts.Draft            `json:"draft"`
	Source     CloneNodeSource         `json:"source"`
	NodePolicy *traffic.NodePolicyView `json:"node_policy"`
}
type CloneNodeRecords interface {
	CloneNodeRecord(context.Context, *sql.Tx, string, nodes.CreateNodeInput) (nodes.Node, error)
}
type CloneNodeDrafts interface {
	DraftRepository
	GetOrCreateTx(context.Context, *sql.Tx, string) (drafts.Draft, error)
}
type NodeCloner struct {
	tx     TxRunner
	nodes  CloneNodeRecords
	drafts CloneNodeDrafts
	policy traffic.CloneNodePolicyRepository
}

func NewNodeCloner(tx TxRunner, records CloneNodeRecords, documents CloneNodeDrafts, policy traffic.CloneNodePolicyRepository) *NodeCloner {
	return &NodeCloner{tx, records, documents, policy}
}

// CloneNode owns one transaction across the fresh record, complete saved Draft
// and optional A. It never reads membership or runs a node operation.
func (s *NodeCloner) CloneNode(ctx context.Context, sourceID string, input CloneNodeInput) (CloneNodeResult, error) {
	if ctx == nil || sourceID == "" || input.APIAddress == "" {
		return CloneNodeResult{}, derrors.Invalid("node clone input is invalid", "CloneNode")
	}
	if s == nil || s.tx == nil || s.nodes == nil || s.drafts == nil || s.policy == nil {
		return CloneNodeResult{}, derrors.Unavailable("node clone is unavailable", "CloneNode")
	}
	var result CloneNodeResult
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		source, err := s.drafts.GetTx(ctx, tx, sourceID)
		if err != nil {
			return err
		}
		if source.Document.Core.CoreType == "sing-box" {
			return derrors.Invalid("sing-box 原生配置不支持克隆，请选择已保存的 Xray 源", "CloneNode")
		}
		if err := nodeProtocols(source.Document); err != nil {
			return err
		}
		// The original typed codec preserves opaque number tokens and presence.
		encoded, err := json.Marshal(source.Document)
		if err != nil {
			return derrors.New(derrors.CodeInternal, "node clone document encoding failed").WithOp("CloneNode").WithWrap(err)
		}
		var document drafts.Document
		if err := json.Unmarshal(encoded, &document); err != nil {
			return derrors.New(derrors.CodeInternal, "node clone document decoding failed").WithOp("CloneNode").WithWrap(err)
		}
		node, err := s.nodes.CloneNodeRecord(ctx, tx, sourceID, nodes.CreateNodeInput{Alias: input.Alias, Host: input.Host, Port: input.Port, Credential: input.Credential})
		if err != nil {
			return err
		}
		target, err := s.drafts.GetOrCreateTx(ctx, tx, node.ID)
		if err != nil {
			return err
		}
		document.Core.APIAddress = input.APIAddress
		target.Version, target.Document = 2, document
		saved, err := drafts.NewReplaceService(copyDraftTx{s.drafts, tx}).ReplaceDraft(ctx, target)
		if err != nil {
			return err
		}
		policy, err := traffic.CloneNodePolicy(ctx, tx, s.policy, sourceID, node.ID)
		if err != nil {
			return err
		}
		result = CloneNodeResult{node, saved, CloneNodeSource{source.NodeID, source.Version, source.UpdatedAt}, policy}
		return nil
	})
	if err != nil {
		return CloneNodeResult{}, err
	}
	return result, nil
}
