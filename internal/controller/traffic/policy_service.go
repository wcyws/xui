package traffic

import (
	"context"
	"database/sql"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/nodes"
	"time"
)

type PolicyRepository interface {
	GetNodeQuota(context.Context, string) (NodeQuotaPolicy, error)
	PutNodeQuota(context.Context, NodeQuotaPolicy) (NodeQuotaPolicy, error)
	GetClientPolicy(context.Context, string) (GlobalClientPolicy, error)
	PutClientPolicy(context.Context, GlobalClientPolicy) (GlobalClientPolicy, error)
}
type PolicyNodeReader interface {
	Get(context.Context, string) (nodes.Node, error)
}
type PolicyClientReader interface {
	Get(context.Context, string) (clients.GlobalClient, error)
}
type PolicyClientSynchronizer interface {
	SyncClientEligibility(context.Context, string) (ClientEligibilitySyncResult, error)
}
type PolicyNodeSynchronizer interface {
	SyncNodeQuota(context.Context, NodeQuotaPolicy) (NodeQuotaSyncResult, error)
}
type PolicyService struct {
	repository PolicyRepository
	nodes      PolicyNodeReader
	clients    PolicyClientReader
	nodeSync   PolicyNodeSynchronizer
	clientSync PolicyClientSynchronizer
	tx         ClientCycleTransactor
	clientTx   ClientCycleIdentityReader
	policyTx   ClientPolicyTransactionRepository
}

func NewPolicyService(r PolicyRepository, n PolicyNodeReader, c PolicyClientReader, a PolicyNodeSynchronizer, b PolicyClientSynchronizer) *PolicyService {
	return &PolicyService{repository: r, nodes: n, clients: c, nodeSync: a, clientSync: b}
}

type NodeQuotaPatch struct {
	QuotaBytes         *int64
	Mode               *policy.NodeUsageMode
	ResetPolicy        *policy.FixedResetPolicy
	ResetPolicyPresent bool
}
type ClientPolicyPatch struct {
	QuotaBytes         *int64
	Enabled            *bool
	ExpiresAt          *time.Time
	ExpiryPresent      bool
	ResetPolicy        *policy.FixedResetPolicy
	ResetPolicyPresent bool
}
type NodePolicyView struct {
	NodeID      string                   `json:"node_id"`
	QuotaBytes  int64                    `json:"quota_bytes"`
	Mode        policy.NodeUsageMode     `json:"node_usage_mode"`
	ResetPolicy *policy.FixedResetPolicy `json:"reset_policy"`
}
type ClientPolicyView struct {
	ClientID    string                   `json:"client_id"`
	QuotaBytes  int64                    `json:"quota_bytes"`
	Enabled     bool                     `json:"enabled"`
	ExpiresAt   *time.Time               `json:"expires_at"`
	ResetPolicy *policy.FixedResetPolicy `json:"reset_policy"`
}
type PolicySyncError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type NodePolicySaveResult struct {
	Saved     bool                `json:"saved"`
	Policy    NodePolicyView      `json:"policy"`
	Sync      NodeQuotaSyncResult `json:"sync"`
	SyncError *PolicySyncError    `json:"sync_error,omitempty"`
}
type ClientPolicySaveResult struct {
	Saved     bool                        `json:"saved"`
	Policy    ClientPolicyView            `json:"policy"`
	Sync      ClientEligibilitySyncResult `json:"sync"`
	SyncError *PolicySyncError            `json:"sync_error,omitempty"`
}

func nodePolicyView(p NodeQuotaPolicy) NodePolicyView {
	return NodePolicyView{NodeID: p.NodeID, QuotaBytes: p.QuotaBytes, Mode: p.Mode, ResetPolicy: p.ResetPolicy}
}
func clientPolicyView(p GlobalClientPolicy) ClientPolicyView {
	return ClientPolicyView{p.ClientID, p.QuotaBytes, p.Enabled, p.ExpiresAt, p.ResetPolicy}
}
func syncFailure() *PolicySyncError {
	return &PolicySyncError{"traffic.policy_sync_failed", "policy synchronization failed"}
}
func (s *PolicyService) GetNodePolicy(ctx context.Context, id string) (NodePolicyView, error) {
	if _, err := s.nodes.Get(ctx, id); err != nil {
		return NodePolicyView{}, err
	}
	p, err := s.repository.GetNodeQuota(ctx, id)
	return nodePolicyView(p), err
}
func (s *PolicyService) GetClientPolicy(ctx context.Context, id string) (ClientPolicyView, error) {
	if _, err := s.clients.Get(ctx, id); err != nil {
		return ClientPolicyView{}, err
	}
	p, err := s.repository.GetClientPolicy(ctx, id)
	return clientPolicyView(p), err
}
func (s *PolicyService) SetNodePolicy(ctx context.Context, id string, patch NodeQuotaPatch) (NodePolicySaveResult, error) {
	var out NodePolicySaveResult
	if patch.QuotaBytes == nil && patch.Mode == nil && !patch.ResetPolicyPresent {
		return out, derrors.Invalid("empty policy patch", "SetNodePolicy")
	}
	if _, err := s.nodes.Get(ctx, id); err != nil {
		return out, err
	}
	p, err := s.repository.GetNodeQuota(ctx, id)
	if err != nil {
		if !errors.Is(err, derrors.ErrNotFound) {
			return out, err
		}
		if patch.QuotaBytes == nil || patch.Mode == nil {
			return out, derrors.Invalid("quota_bytes and node_usage_mode required for new policy", "SetNodePolicy")
		}
		p.NodeID = id
	}
	if patch.QuotaBytes != nil {
		p.QuotaBytes = *patch.QuotaBytes
	}
	if patch.Mode != nil {
		p.Mode = *patch.Mode
	}
	if patch.ResetPolicyPresent {
		if patch.ResetPolicy != nil {
			if err := patch.ResetPolicy.Validate(); err != nil {
				return out, derrors.Invalid("invalid reset policy", "SetNodePolicy").WithWrap(err)
			}
			if !policy.SameResetPolicy(patch.ResetPolicy, p.RecentResetPolicy) && !patch.ResetPolicy.FirstResetAt.After(time.Now()) {
				return out, derrors.Invalid("new reset plan must start in the future", "SetNodePolicy")
			}
			normalized := *patch.ResetPolicy
			normalized.FirstResetAt = normalized.FirstResetAt.UTC()
			p.ResetPolicy = &normalized
			p.RecentResetPolicy = &normalized
		} else {
			p.ResetPolicy = nil
		}
	}
	p, err = s.repository.PutNodeQuota(ctx, p)
	if err != nil {
		return out, err
	}
	out.Saved = true
	out.Policy = nodePolicyView(p)
	out.Sync, err = s.nodeSync.SyncNodeQuota(ctx, p)
	if err != nil {
		out.SyncError = syncFailure()
	}
	return out, err
}
func (s *PolicyService) SetClientPolicy(ctx context.Context, id string, patch ClientPolicyPatch) (ClientPolicySaveResult, error) {
	var out ClientPolicySaveResult
	if patch.QuotaBytes == nil && patch.Enabled == nil && !patch.ExpiryPresent && !patch.ResetPolicyPresent {
		return out, derrors.Invalid("empty policy patch", "SetClientPolicy")
	}
	if s.tx == nil || s.clientTx == nil || s.policyTx == nil {
		return out, derrors.Unavailable("client policy transaction provider unavailable", "SetClientPolicy")
	}
	var p GlobalClientPolicy
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.policyTx.LockClientPolicyTx(ctx, tx, id); err != nil {
			return err
		}
		if _, err := s.clientTx.GetTx(ctx, tx, id); err != nil {
			return err
		}
		var err error
		p, err = s.policyTx.GetClientPolicyTx(ctx, tx, id)
		if err != nil {
			if !errors.Is(err, derrors.ErrNotFound) {
				return err
			}
			if patch.QuotaBytes == nil || patch.Enabled == nil {
				return derrors.Invalid("quota_bytes and enabled required for new policy", "SetClientPolicy")
			}
			p.ClientID = id
		}
		if patch.QuotaBytes != nil {
			p.QuotaBytes = *patch.QuotaBytes
		}
		if patch.Enabled != nil {
			p.Enabled = *patch.Enabled
		}
		if patch.ExpiryPresent {
			p.ExpiresAt = patch.ExpiresAt
		}
		if p.ExpiresAt != nil {
			utc := p.ExpiresAt.UTC()
			p.ExpiresAt = &utc
		}
		if patch.ResetPolicyPresent {
			if patch.ResetPolicy != nil {
				if err := patch.ResetPolicy.Validate(); err != nil {
					return derrors.Invalid("invalid reset policy", "SetClientPolicy").WithWrap(err)
				}
				if !policy.SameResetPolicy(patch.ResetPolicy, p.RecentResetPolicy) && !patch.ResetPolicy.FirstResetAt.After(time.Now()) {
					return derrors.Invalid("new reset plan must start in the future", "SetClientPolicy")
				}
				normalized := *patch.ResetPolicy
				normalized.FirstResetAt = normalized.FirstResetAt.UTC()
				p.ResetPolicy = &normalized
				p.RecentResetPolicy = &normalized
			} else {
				p.ResetPolicy = nil
			}
		}
		p, err = s.policyTx.PutClientPolicyTx(ctx, tx, p)
		return err
	})
	if err != nil {
		return out, err
	}
	out.Saved = true
	out.Policy = clientPolicyView(p)
	out.Sync, err = s.clientSync.SyncClientEligibility(ctx, id)
	if err != nil {
		out.SyncError = syncFailure()
	}
	return out, err
}

// NewTransactionalPolicyService binds explicit providers from the caller DB.
// The original constructor remains available for pure policy consumers.
func NewTransactionalPolicyService(r ClientPolicyTransactionRepository, n PolicyNodeReader, c ClientCycleIdentityReader, a PolicyNodeSynchronizer, b PolicyClientSynchronizer, tx ClientCycleTransactor) *PolicyService {
	s := NewPolicyService(r, n, c, a, b)
	s.tx, s.clientTx, s.policyTx = tx, c, r
	return s
}

type ClientPolicyTransactionRepository interface {
	PolicyRepository
	LockClientPolicyTx(context.Context, *sql.Tx, string) error
	GetClientPolicyTx(context.Context, *sql.Tx, string) (GlobalClientPolicy, error)
	PutClientPolicyTx(context.Context, *sql.Tx, GlobalClientPolicy) (GlobalClientPolicy, error)
}
