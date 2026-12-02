package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

const DownloadRecoveryKind = "node.onboard.download-recovery"

type RecoveryTarget struct {
	LoginMethod         string    `json:"login_method,omitempty"`
	Host                string    `json:"host"`
	Port                int       `json:"ssh_port"`
	CredentialID        string    `json:"credential_id"`
	CredentialUpdatedAt time.Time `json:"credential_updated_at"`
	TrustVersion        string    `json:"trust_version"`
}

type DownloadRecoveryState struct {
	Target *RecoveryTarget    `json:"target,omitempty"`
	Latest *contracttask.Task `json:"latest,omitempty"`
	Reason string             `json:"reason,omitempty"`
}

type DownloadRecoveryRequest struct {
	AfterTask string         `json:"after_task_id"`
	Target    RecoveryTarget `json:"target"`
	Password  string         `json:"password"`
}

type recoveryInput struct {
	trust       nodes.SSHTrustSnapshot
	target      RecoveryTarget
	planID      string
	releaseID   int64
	originalKey *OnboardingKey
}

// Only the in-process review of this exact trusted target admits a new Task.
type reviewedNode string

type authReview struct {
	loginMethod string
	trust       nodes.SSHTrustSnapshot
	updatedAt   time.Time
}

// RecordAuthReview retains the target of a separate verification, never its password.
func (s *Service) RecordAuthReview(nodeID string, trust nodes.SSHTrustSnapshot, updatedAt time.Time, checks []nodes.EditAuthCheck) {
	key := reviewedNode(nodeID)
	if len(checks) == 1 && checks[0].Source == "saved" && checks[0].Method == "publickey" && checks[0].Status == "verified" {
		s.pending.Store(key, authReview{trust: trust, updatedAt: updatedAt.UTC(), loginMethod: "publickey"})
		return
	}
	if len(checks) != 2 || checks[0].Source != "saved" || checks[0].Method != "publickey" ||
		(checks[0].Status != "verified" && checks[0].Status != "not_offered" && checks[0].Status != "rejected") ||
		checks[1].Source != "provided" || checks[1].Method != "password" || checks[1].Status != "verified" {
		s.pending.Delete(key)
		return
	}
	s.pending.Store(key, authReview{trust: trust, updatedAt: updatedAt.UTC()})
}

func knownDownloadFailure(t contracttask.Task, nodeID string, r OnboardingResult) bool {
	b := r.Bootstrap
	if t.Status != contracttask.StatusFailed || t.Phase != "management" ||
		r.Phase != "management" || r.InitialLogin != "verified" || r.Key != "saved" || r.Password != "unchanged" || r.Management != "failed" || r.Recovery != "pending" || r.Identity != nil ||
		b == nil || b.NodeID != nodeID || b.PlanID == "" || b.RetryRoot != "" || b.Outcome != "failed" || b.Phase != "download" || b.ErrorCode != "download_failed" {
		return false
	}
	receipt := b.Receipt
	return receipt != nil && (receipt.NodeID == "" || receipt.NodeID == nodeID) && receipt.Outcome == "failed" && receipt.Phase == "download" &&
		receipt.ErrorCode == "download_failed" && len(receipt.CompletedActions) == 0 && receipt.CoreBootID == "" && receipt.Health == nil &&
		len(receipt.Snapshot) == 0 && receipt.CoreConfigSHA256 == "" && receipt.AgentConfigSHA256 == "" && b.Confirmation == nil
}

// Resolve the persisted key without writing the credential or opening SSH.
func (s *Service) originalPublicKey(ctx context.Context, key *OnboardingKey) (ssh.PublicKey, error) {
	auth, err := s.onboardingAuth.ResolveAuth(ctx, credentials.CredentialRef{ID: key.CredentialID})
	if err != nil {
		return nil, err
	}
	defer clear(auth.PrivateKey)
	defer clear(auth.Password)
	signer, err := ssh.ParsePrivateKey(auth.PrivateKey)
	if auth.Username != "root" || err != nil || ssh.FingerprintSHA256(signer.PublicKey()) != key.Fingerprint {
		return nil, derrors.New(derrors.CodeConflict, "当前凭据的登录身份或实际公钥与首次接入不符。")
	}
	return signer.PublicKey(), nil
}

// Only a definitive download failure can expose a target for a new operation.
// A terminal, active or interrupted continuation is always read back by ID.
func (s *Service) downloadRecovery(ctx context.Context, nodeID string, original contracttask.Task) (*DownloadRecoveryState, onboardingInput, error) {
	var input onboardingInput
	if original.Kind != OnboardingKind || original.NodeID == nil || *original.NodeID != nodeID {
		return nil, input, nil
	}
	var r OnboardingResult
	if err := json.Unmarshal(original.Payload, &r); err != nil {
		return nil, input, err
	}
	if !knownDownloadFailure(original, nodeID, r) {
		return nil, input, nil
	}
	state := &DownloadRecoveryState{}
	prior, err := s.store.List(ctx, contracttask.TaskFilter{Kind: DownloadRecoveryKind, NodeID: nodeID})
	if err != nil {
		return nil, input, err
	}
	if len(prior) > 0 {
		var latest OnboardingResult
		if err := json.Unmarshal(prior[0].Payload, &latest); err != nil {
			return nil, input, err
		}
		if latest.SourceTask != original.ID || latest.AfterTask != original.ID {
			state.Reason = "已有其它关联操作，请核对原任务。"
			return state, input, nil
		}
		state.Latest = &prior[0]
		return state, input, nil
	}
	if r.OriginalKey == nil || r.OriginalKey.CredentialID == "" || r.OriginalKey.Fingerprint == "" {
		state.Reason = "缺少首次接入时的凭据 ID 或 SSH 公钥指纹，无法确认原专用钥。可查看原任务、编辑节点和复核认证。"
		return state, input, nil
	}
	node, err := s.nodes.Get(ctx, nodeID)
	if err != nil {
		return nil, input, err
	}
	if node.CredentialID != r.OriginalKey.CredentialID {
		state.Reason = "当前节点凭据与首次接入保存的凭据 ID 不符。"
		return state, input, nil
	}
	trust, err := s.managementUpdate.trust.ReadSSHTrust(ctx, nodeID)
	if err != nil {
		return nil, input, err
	}
	if !trust.Confirmed || trust.Version == "" || trust.TrustEndpoint != nodes.NodeEndpoint(node) || trust.Endpoint != trust.TrustEndpoint || trust.CredentialID != node.CredentialID {
		state.Reason = "请先在此节点核对并确认当前 SSH 主机身份。"
		return state, input, nil
	}
	if err := s.onboardingAdmission.CheckRecoveryTarget(ctx, node); err != nil {
		if code, _ := derrors.CodeOf(err); code != derrors.CodeConflict {
			return nil, input, err
		}
		state.Reason = "当前端点与其它节点或待确认的 SSH 身份存在冲突。"
		return state, input, nil
	}
	cred, err := s.onboardingCredentials.GetCredential(ctx, node.CredentialID)
	if err != nil {
		return nil, input, err
	}
	publicKey, err := s.originalPublicKey(ctx, r.OriginalKey)
	if err != nil {
		if code, _ := derrors.CodeOf(err); code != derrors.CodeConflict {
			return nil, input, err
		}
		state.Reason = "当前凭据的登录身份或实际公钥与首次接入不符。"
		return state, input, nil
	}
	target := RecoveryTarget{LoginMethod: r.LoginMethod, Host: node.Host, Port: node.SSHPort, CredentialID: node.CredentialID, CredentialUpdatedAt: cred.UpdatedAt, TrustVersion: trust.Version}
	state.Target = &target
	input = onboardingInput{node: node, publicKey: ssh.MarshalAuthorizedKey(publicKey), recovery: &recoveryInput{target: target, trust: trust, planID: r.Bootstrap.PlanID, releaseID: r.Bootstrap.ReleaseID, originalKey: r.OriginalKey}}
	return state, input, nil
}

func (s *Service) ContinueDownload(ctx context.Context, nodeID string, request DownloadRecoveryRequest) (contracttask.Task, error) {
	if nodeID == "" || request.AfterTask == "" {
		return contracttask.Task{}, derrors.ErrInvalid
	}
	admitted, err := s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		original, err := s.store.Get(ctx, request.AfterTask)
		if err != nil {
			return contracttask.Task{}, err
		}
		state, input, err := s.downloadRecovery(ctx, nodeID, original)
		if err != nil {
			return contracttask.Task{}, err
		}
		if state == nil {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "原任务未确认空节点的组件下载失败。")
		}
		if state.Latest != nil {
			return contracttask.Task{}, &ExistingOnboarding{TaskID: state.Latest.ID}
		}
		if state.Reason != "" {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, state.Reason)
		}
		target := state.Target
		if (target.LoginMethod == "publickey") != (request.Password == "") {
			return contracttask.Task{}, derrors.ErrInvalid
		}
		if target.LoginMethod != request.Target.LoginMethod || target.Host != request.Target.Host || target.Port != request.Target.Port || target.CredentialID != request.Target.CredentialID ||
			target.TrustVersion != request.Target.TrustVersion || !target.CredentialUpdatedAt.Equal(request.Target.CredentialUpdatedAt) {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "节点、凭据或信任版本已变化，请重新复核。")
		}
		review, ok := s.pending.Load(reviewedNode(nodeID))
		if !ok || review != (authReview{loginMethod: target.LoginMethod, trust: input.recovery.trust, updatedAt: target.CredentialUpdatedAt.UTC()}) {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "请先复核当前可信端点的接入认证方式。")
		}
		r := NewOnboardingResult()
		r.LoginMethod = target.LoginMethod
		r.OriginalKey = input.recovery.originalKey
		r.SourceTask, r.AfterTask = original.ID, request.AfterTask
		raw, err := json.Marshal(r)
		if err != nil {
			return contracttask.Task{}, err
		}
		t, err := s.creator.CreateTask(ctx, DownloadRecoveryKind, &nodeID, raw)
		if err == nil {
			s.pending.CompareAndDelete(reviewedNode(nodeID), review)
			input.password = []byte(request.Password)
			s.pending.Store(t.ID, input)
		}
		return t, err
	})
	var existing *ExistingOnboarding
	if errors.As(err, &existing) {
		return s.store.Get(ctx, existing.TaskID)
	}
	return admitted, err
}
