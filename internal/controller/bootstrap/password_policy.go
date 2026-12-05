package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

type InstallationMarker struct {
	NodeID string `json:"node_id"`
	TaskID string `json:"task_id"`
	PlanID string `json:"plan_id"`
}

type DDInstallation struct {
	InstallationMarker
	AttemptTaskID  string `json:"attempt_task_id"`
	RootTaskID     string `json:"root_task_id"`
	PreviousTaskID string `json:"previous_task_id,omitempty"`
}

type DDRecoverySource struct {
	Task                   contracttask.Task
	Installation           DDInstallation
	Management             *Result
	Endpoint, CredentialID string
}

func (s *Service) ConfigureDDRecovery(read func(context.Context, string) (*DDRecoverySource, error)) {
	s.ddRecovery = read
}

// PasswordPolicyState is a local read. Only the explicit POST admits SSH work.
type PasswordPolicyState struct {
	Workspace   bool                   `json:"workspace"`
	DD          *DDInstallation        `json:"dd_installation,omitempty"`
	Managed     *contracttask.Task     `json:"managed,omitempty"`
	Download    *DownloadRecoveryState `json:"download,omitempty"`
	input       policyInput
	Original    *contracttask.Task `json:"original"`
	Latest      *contracttask.Task `json:"latest"`
	CanContinue bool               `json:"can_continue"`
	Reason      string             `json:"reason,omitempty"`
}
type onboardingIdentity struct {
	Endpoint           string `json:"endpoint"`
	CredentialID       string `json:"credential_id"`
	HostFingerprint    string `json:"host_fingerprint"`
	UserKeyFingerprint string `json:"user_key_fingerprint"`
}

func sessionIdentity(n nodes.Node, session *sshtransport.NodeSession) onboardingIdentity {
	return onboardingIdentity{Endpoint: session.Trust.Endpoint, CredentialID: n.CredentialID, HostFingerprint: session.HostFingerprint, UserKeyFingerprint: session.UserKeyFingerprint}
}

type policyInput struct {
	requireRestored bool
	node            nodes.Node
	trust           nodes.SSHTrustSnapshot
	result          OnboardingResult
}

func (s *Service) policyInput(ctx context.Context, nodeID string, original contracttask.Task, dd *DDRecoverySource) (policyInput, string, error) {
	var r OnboardingResult
	if dd != nil {
		r = OnboardingResult{Bootstrap: dd.Management, Management: "managed", DD: &dd.Installation}
	} else if original.Kind == TaskKind {
		var installation Result
		if err := json.Unmarshal(original.Payload, &installation); err != nil {
			return policyInput{}, "", err
		}
		r = OnboardingResult{Bootstrap: &installation, Management: installation.Outcome}
	} else if err := json.Unmarshal(original.Payload, &r); err != nil {
		return policyInput{}, "", err
	}
	b := r.Bootstrap
	restored := original.Status == contracttask.StatusFailed && r.InitialLogin == "verified" && r.Key == "verified" && r.Password == "restored" && r.Recovery == "restored"
	if original.NodeID == nil || *original.NodeID != nodeID || (!restored && original.Status != contracttask.StatusSuccess) || r.Management != "managed" ||
		b == nil || b.NodeID != nodeID || b.Phase != "completed" || b.Outcome != "managed" || b.PlanID == "" || b.Receipt == nil ||
		b.Receipt.NodeID != nodeID || b.Receipt.Outcome != "managed" {
		return policyInput{}, "原接入结果未同时确认管理安装、密钥登录与口令恢复。", nil
	}
	n, err := s.nodes.Get(ctx, nodeID)
	if err != nil {
		return policyInput{}, "", err
	}
	trust, err := s.managementUpdate.trust.ReadSSHTrust(ctx, nodeID)
	if err != nil {
		return policyInput{}, "", err
	}
	if !trust.Confirmed || trust.Endpoint != nodes.NodeEndpoint(n) || trust.TrustEndpoint != trust.Endpoint || trust.CredentialID != n.CredentialID {
		return policyInput{}, fmt.Sprintf("节点 %s 的原 SSH 信任已变化（当前版本 %s），请从原节点核对。", nodeID, trust.Version), nil
	}
	if dd != nil && (dd.Endpoint != trust.Endpoint || dd.CredentialID != n.CredentialID) {
		return policyInput{}, "当前端点或管理凭据与 DD 恢复目标不符。", nil
	}
	cred, err := s.onboardingCredentials.GetCredential(ctx, n.CredentialID)
	if err != nil {
		return policyInput{}, "", err
	}
	if cred.Type != credentials.CredentialKindPrivateKey || (r.Identity != nil && (r.Identity.CredentialID != n.CredentialID || r.Identity.Endpoint != trust.Endpoint)) {
		return policyInput{}, "当前 SSH 管理身份与原接入记录不符。", nil
	}
	return policyInput{requireRestored: restored, node: n, trust: trust, result: r}, "", nil
}

func (s *Service) PasswordPolicy(ctx context.Context, nodeID string) (PasswordPolicyState, error) {
	var state PasswordPolicyState
	if nodeID == "" {
		return state, derrors.ErrInvalid
	}
	originals, err := s.store.List(ctx, contracttask.TaskFilter{NodeID: nodeID, Kind: OnboardingKind})
	if err != nil {
		return state, err
	}
	state.Workspace, err = s.onboardingAdmission.ManagedWorkspace(ctx, nodeID)
	if err != nil {
		return state, err
	}
	var source *contracttask.Task
	if len(originals) > 0 {
		state.Original = &originals[0]
		source = state.Original
		state.Download, _, err = s.downloadRecovery(ctx, nodeID, *source)
		if err != nil {
			return state, err
		}
		if state.Download != nil && state.Download.Latest != nil && state.Download.Latest.Status == contracttask.StatusSuccess {
			source = state.Download.Latest
		}
	}
	// Nodes installed from the original manual workflow keep that installation
	// task as proof of management. A registration alone has no such receipt.
	installations, err := s.store.List(ctx, contracttask.TaskFilter{NodeID: nodeID, Kind: TaskKind})
	if err != nil {
		return state, err
	}
	for i := range installations {
		t := &installations[i]
		if t.Status == contracttask.StatusSuccess && (source == nil || t.CreatedAt.After(source.CreatedAt)) {
			source = t
		}
	}
	var dd *DDRecoverySource
	if s.ddRecovery != nil {
		candidate, err := s.ddRecovery(ctx, nodeID)
		if err != nil {
			return state, err
		}
		if candidate != nil && (source == nil || candidate.Task.CreatedAt.After(source.CreatedAt)) {
			dd = candidate
			source = &dd.Task
			state.DD = &dd.Installation
			state.Workspace = true
		}
	}
	if source == nil {
		return state, nil
	}
	if source != state.Original {
		state.Managed = source
	}
	prior, err := s.store.List(ctx, contracttask.TaskFilter{NodeID: nodeID, Kind: PasswordPolicyKind})
	if err != nil {
		return state, err
	}
	var latestIdentity *onboardingIdentity
	for i := range prior {
		previous := &prior[i]
		var r OnboardingResult
		if err := json.Unmarshal(previous.Payload, &r); err != nil {
			return state, err
		}
		if r.SourceTask != source.ID {
			continue
		}
		state.Latest = previous
		latestIdentity = r.Identity
		retryable := previous.Status == contracttask.StatusFailed && ((r.Recovery == "restored" && r.Password == "restored") || r.Password == "unchanged")
		if !retryable && previous.Status != contracttask.StatusSuccess {
			return state, nil
		}
		break
	}
	state.input, state.Reason, err = s.policyInput(ctx, nodeID, *source, dd)
	if state.Latest != nil && state.Latest.Status == contracttask.StatusSuccess {
		// The continuation established key-only access after the original rollback.
		state.input.requireRestored = false
	}
	if state.input.result.Identity == nil {
		state.input.result.Identity = latestIdentity
	}
	state.CanContinue = err == nil && state.Reason == ""
	return state, err
}

func (s *Service) ContinuePasswordPolicy(ctx context.Context, nodeID, after string) (contracttask.Task, error) {
	if nodeID == "" || after == "" {
		return contracttask.Task{}, derrors.ErrInvalid
	}
	t, err := s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		state, err := s.PasswordPolicy(ctx, nodeID)
		if err != nil {
			return contracttask.Task{}, err
		}
		source := state.Managed
		if source == nil {
			source = state.Original
		}
		if source == nil {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "没有此节点的首次接入结果。")
		}
		current := source.ID
		if state.Latest != nil {
			var r OnboardingResult
			if err := json.Unmarshal(state.Latest.Payload, &r); err != nil {
				return contracttask.Task{}, err
			}
			if r.AfterTask == after && r.SourceTask == current {
				return contracttask.Task{}, &ExistingOnboarding{TaskID: state.Latest.ID}
			}
			current = state.Latest.ID
		}
		if after != current || !state.CanContinue {
			return contracttask.Task{}, derrors.New(derrors.CodeConflict, "此结果无法继续关闭密码登录，请核对节点与最新任务。 "+state.Reason)
		}
		input := state.input
		input.result.SourceTask = source.ID
		input.result.AfterTask = after
		input.result.Detail = ""
		input.result.Phase = "queued"
		input.result.Recovery = "pending"
		input.result.Password = "unchanged"
		input.result.Key = "saved"
		raw, err := json.Marshal(input.result)
		if err != nil {
			return contracttask.Task{}, err
		}
		t, err := s.creator.CreateTask(ctx, PasswordPolicyKind, &nodeID, raw)
		if err == nil {
			s.pending.Store(t.ID, input)
		}
		return t, err
	})
	var previous *ExistingOnboarding
	if errors.As(err, &previous) {
		return s.store.Get(ctx, previous.TaskID)
	}
	return t, err
}

func (s *Service) HandlePasswordPolicy(ctx context.Context, t contracttask.Task) error {
	value, ok := s.pending.LoadAndDelete(t.ID)
	if !ok {
		return errors.New("admitted password policy input unavailable")
	}
	input := value.(policyInput)
	r := &input.result
	p := onboardingProgress{service: s, ctx: ctx, taskID: t.ID, result: r}
	if err := p.save("verify_key", 10); err != nil {
		return err
	}
	recovery, err := s.openOnboarding(ctx, input.node, nil, &input.trust)
	if err != nil {
		return p.fail("原受信端点的已存密钥未能建立恢复会话。", err)
	}
	defer recovery.Close()
	if r.Identity != nil && *r.Identity != sessionIdentity(input.node, recovery) {
		return p.fail("已存管理身份或主机指纹与原接入回执不符。", errors.New("original SSH identity mismatch"))
	}
	r.Key = "verified"
	if err := p.save("policy_state", 35); err != nil {
		return err
	}
	action := "managed-state"
	if input.requireRestored {
		action = "policy-state"
	}
	out, err := recovery.Run(ctx, input.node.ID, "/bin/sh -s -- "+action+" "+t.ID, []byte(onboardingSSHD))
	if err != nil || (input.requireRestored && !recovery.PasswordOffered) {
		return p.fail("未能确认当前管理服务和安装记录。", errors.Join(errors.New("password policy precondition failed"), err))
	}
	expected := InstallationMarker{NodeID: input.node.ID, TaskID: r.SourceTask, PlanID: r.Bootstrap.PlanID}
	if r.DD != nil {
		expected = r.DD.InstallationMarker
	}
	var marker InstallationMarker
	if err := json.Unmarshal(out.Stdout, &marker); err != nil || marker != expected {
		return p.fail("远端安装记录与原节点、原任务或计划不符。", errors.New("original bootstrap identity mismatch"))
	}
	if r.DD != nil {
		r.ObservedMarker = &marker
	}
	key, err := s.openOnboarding(ctx, input.node, nil, &input.trust)
	if err != nil {
		return p.fail("第二个独立密钥会话未通过。", err)
	}
	defer key.Close()
	identity := sessionIdentity(input.node, key)
	if identity != sessionIdentity(input.node, recovery) {
		return p.fail("两次认证使用的管理身份不一致。", errors.New("independent SSH identities differ"))
	}
	// Older receipts have no fingerprint. Here the original bootstrap marker,
	// current trust and two independent saved-key handshakes are all verified.
	r.Identity = &identity
	return s.applyPasswordPolicy(ctx, input.node, recovery, key, &p)
}
