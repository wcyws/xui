package bootstrap

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/netip"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

const OnboardingKind = "node.onboard"
const PasswordPolicyKind = "node.onboard.password-policy"

type OnboardingAdmission interface {
	ManagedWorkspace(context.Context, string) (bool, error)
	CheckRecoveryTarget(context.Context, nodes.Node) error
	Admit(context.Context, netip.Addr, OnboardingRequest) (nodes.Node, contracttask.Task, []byte, error)
}

type ExistingOnboarding struct{ TaskID string }

func (*ExistingOnboarding) Error() string { return "existing onboarding task" }

type onboardingInput struct {
	recovery            *recoveryInput
	node                nodes.Node
	password, publicKey []byte
}

type OnboardingKey struct {
	CredentialID string `json:"credential_id"`
	Fingerprint  string `json:"fingerprint"`
}

type OnboardingResult struct {
	DD             *DDInstallation         `json:"dd_installation,omitempty"`
	ObservedMarker *InstallationMarker     `json:"observed_marker,omitempty"`
	OriginalKey    *OnboardingKey          `json:"original_key,omitempty"`
	Identity       *onboardingIdentity     `json:"ssh_identity,omitempty"`
	AfterTask      string                  `json:"after_task,omitempty"`
	SourceTask     string                  `json:"source_task,omitempty"`
	Phase          string                  `json:"phase"`
	LoginMethod    string                  `json:"login_method,omitempty"`
	InitialLogin   string                  `json:"initial_login"`
	Key            string                  `json:"key"`
	Password       string                  `json:"password"`
	Management     string                  `json:"management"`
	Recovery       string                  `json:"recovery"`
	Detail         string                  `json:"detail,omitempty"`
	Trust          *nodes.SSHTrustRequired `json:"trust_conflict,omitempty"`
	Bootstrap      *Result                 `json:"bootstrap,omitempty"`
}

func NewOnboardingResult() OnboardingResult {
	return OnboardingResult{Phase: "queued", InitialLogin: "pending", Key: "saved", Password: "unchanged", Management: "pending", Recovery: "pending"}
}

func (s *Service) ConfigureOnboarding(admission OnboardingAdmission, manager *sshtransport.ConnectionManager, reader *credentials.CredentialReader, auth *credentials.AuthResolver) {
	s.onboardingAuth = auth
	s.onboardingAdmission, s.onboardingSSH, s.onboardingCredentials = admission, manager, reader
}

type OnboardingRequest struct {
	NodeID       string `json:"node_id,omitempty"`
	AfterTask    string `json:"after_task_id,omitempty"`
	IP           string `json:"ip"`
	Port         int    `json:"ssh_port"`
	Alias        string `json:"alias"`
	Password     string `json:"password"`
	PrivateKey   string `json:"private_key"`
	CredentialID string `json:"credential_id"`
}

func (s *Service) Onboard(ctx context.Context, input OnboardingRequest) (contracttask.Task, error) {
	ip, err := netip.ParseAddr(strings.TrimSpace(input.IP))
	if err != nil || ip.Zone() != "" || input.Port < 0 || input.Port > 65535 {
		return contracttask.Task{}, derrors.New(derrors.CodeInvalid, "请填写节点 IP 和有效的 SSH 端口。")
	}
	if input.Port == 0 {
		input.Port = 22
	}
	if strings.TrimSpace(input.Alias) == "" {
		input.Alias = ip.Unmap().String()
	}
	methods := 0
	for _, source := range []string{input.Password, input.PrivateKey, input.CredentialID} {
		if source != "" {
			methods++
		}
	}
	if methods != 1 {
		return contracttask.Task{}, derrors.New(derrors.CodeInvalid, "请选择一种 root 认证方式。")
	}
	if s.onboardingAdmission == nil || s.onboardingSSH == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "节点接入服务不可用。")
	}
	task, err := s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		node, task, pub, err := s.onboardingAdmission.Admit(ctx, ip.Unmap(), input)
		if err == nil {
			s.pending.Store(task.ID, onboardingInput{node: node, password: []byte(input.Password), publicKey: pub})
		}
		return task, err
	})
	var existing *ExistingOnboarding
	if errors.As(err, &existing) {
		return s.store.Get(ctx, existing.TaskID)
	}
	return task, err
}

//go:embed onboarding-sshd.sh
var onboardingSSHD string

//go:embed onboarding-system-bus.sh
var onboardingSystemBus string

func (s *Service) HandleOnboarding(ctx context.Context, task contracttask.Task) error {
	value, ok := s.pending.LoadAndDelete(task.ID)
	if !ok {
		return errors.New("original onboarding input unavailable")
	}
	input := value.(onboardingInput)
	defer clear(input.password)
	node := input.node
	var result OnboardingResult
	if err := json.Unmarshal(task.Payload, &result); err != nil {
		return err
	}
	progress := onboardingProgress{service: s, ctx: ctx, taskID: task.ID, result: &result, recovery: input.recovery}
	save, fail := progress.save, progress.fail
	loginPhase := "password_login"
	if len(input.password) == 0 {
		loginPhase = "key_login"
	}
	if err := save(loginPhase, 5); err != nil {
		return err
	}
	initial, err := progress.openSession(ctx, node, input.password, nil)
	clear(input.password)
	if err != nil {
		result.InitialLogin = "failed"
		var challenge *nodes.SSHTrustRequired
		if errors.As(err, &challenge) {
			return fail("目标主机身份已变化。", err)
		}
		if code, _ := derrors.CodeOf(err); code == sshtransport.CodeSSHConnect || code == sshtransport.CodeSSHDNS {
			return fail("未连接到目标 SSH 服务，首次登录未完成。", err)
		}
		return fail("未通过目标主机身份与 root 认证检查。", err)
	}
	defer initial.Close()
	result.InitialLogin = "verified"

	if err := save("environment_check", 10); err != nil {
		return err
	}
	out, err := initial.Run(ctx, node.ID, "/bin/sh -s", []byte(onboardingPreflight))
	if err != nil {
		detail := "无法确认空 Debian 12/13 的 systemd 管理环境。"
		switch out.ExitCode {
		case 41:
			detail = "目标已有管理组件，请从原管理入口核对。"
			marker := strings.TrimSpace(string(out.Stdout))
			if marker != "" && !strings.ContainsAny(marker, "\r\n") && len(marker) <= 256 {
				detail = "空机检查发现已有组件：" + marker + "。已保留原服务。"
			}
		case 42:
			detail = "管理端口 10085 已占用。"
		}
		result.Management = "failed"
		return fail(detail, err)
	}
	// This is preparation for a fresh install. Explicit download recovery
	// stays bound to its original plan and prerequisites.
	if input.recovery == nil {
		out, err = initial.Run(ctx, node.ID, "/bin/sh -s", []byte(onboardingSystemBus))
		if err != nil {
			detail := "系统总线准备未完成，请核对节点状态。"
			switch out.ExitCode {
			case 43:
				detail = "更新 Debian 软件包索引失败，无法准备系统总线。"
			case 44:
				detail = "安装 Debian dbus 软件包失败。"
			case 45:
				detail = "启动 Debian 系统总线服务失败。"
			case 46:
				detail = "无法通过系统总线读取已加载的 systemd 单元。"
			}
			result.Management = "failed"
			return fail(detail, err)
		}
	}
	if err := save("management", 15); err != nil {
		return err
	}
	options := Options{NodeRelease: "v0.1.7-pm07.3", Core: CoreOptions{Type: "xray", Version: "26.11.9", APIAddress: "127.0.0.1:10085"}}
	resolver := s.resolver
	if input.recovery != nil {
		resolver = ResolverForRecordedRelease(resolver, options.NodeRelease, input.recovery.releaseID)
	}
	plan, err := BuildBootstrapPlan(ctx, node.ID, options, resolver)
	if err != nil {
		result.Management = "failed"
		return fail("无法取得已冻结的管理组件或安装计划。", err)
	}
	if input.recovery != nil && plan.ID != input.recovery.planID {
		result.Management = "failed"
		return fail("当前固定安装计划与原下载失败的计划不符。", errors.New("original bootstrap plan differs"))
	}
	// Bind ExecutePlan to the original authenticated connection throughout.
	management := NewService(s.nodes, s.resolver, initial, nil, nil, nil)
	_, err = management.ExecutePlan(ctx, task.ID, plan, func(r Result, progress int) error {
		result.Bootstrap = &r
		result.Management = r.Outcome
		return save("management", 15+progress)
	})
	if err != nil {
		if result.Management == "running" {
			result.Management = "unknown"
		}
		return fail("管理环境准备未完成，请核对安装回执。", err)
	}

	if loginPhase == "password_login" {
		if err := save("install_key", 55); err != nil {
			return err
		}
		_, err = initial.Run(ctx, node.ID, "/bin/sh -s", []byte(installOnboardingKey+shellSingleQuote(strings.TrimSpace(string(input.publicKey)))+"\n"))
		if err != nil {
			result.Key = "unknown"
			return fail("公钥安装未确认，原密码策略保留。", err)
		}
		result.Key = "installed"
	}
	if err := save("verify_key", 65); err != nil {
		return err
	}
	keySession, err := progress.openSession(ctx, node, nil, &initial.Trust)
	if err != nil {
		result.Key = "verification_failed"
		return fail("中心已保存密钥，新的密钥连接未通过。", err)
	}
	defer keySession.Close()
	identity := sessionIdentity(node, keySession)
	result.Identity = &identity
	return s.applyPasswordPolicy(ctx, node, initial, keySession, &progress)
}

type onboardingProgress struct {
	recovery *recoveryInput
	service  *Service
	ctx      context.Context
	taskID   string
	result   *OnboardingResult
	progress int
}

func (r *onboardingProgress) openSession(ctx context.Context, node nodes.Node, password []byte, trust *nodes.SSHTrustSnapshot) (*sshtransport.NodeSession, error) {
	if r.recovery == nil {
		dialCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		fingerprint := ""
		if r.result.OriginalKey != nil {
			fingerprint = r.result.OriginalKey.Fingerprint
		}
		return r.service.onboardingSSH.OpenOnboardingSession(dialCtx, node, password, trust, fingerprint)
	}
	check := func(checkCtx context.Context) error {
		if err := r.service.onboardingAdmission.CheckRecoveryTarget(checkCtx, node); err != nil {
			return err
		}
		cred, err := r.service.onboardingCredentials.GetCredential(checkCtx, node.CredentialID)
		if err != nil {
			return err
		}
		if !cred.UpdatedAt.Equal(r.recovery.target.CredentialUpdatedAt) {
			return derrors.New(derrors.CodeConflict, "接入凭据已变化。")
		}
		return nil
	}
	dialCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return r.service.onboardingSSH.OpenBoundOnboardingSession(dialCtx, node, password, r.recovery.trust, check, r.result.OriginalKey.Fingerprint)
}

func (r *onboardingProgress) save(phase string, progress int) error {
	r.result.Phase = phase
	r.progress = progress
	raw, err := json.Marshal(r.result)
	if err != nil {
		return err
	}
	return r.service.persistPayload(r.ctx, r.taskID, raw, phase, progress)
}

func (r *onboardingProgress) fail(detail string, err error) error {
	var challenge *nodes.SSHTrustRequired
	if errors.As(err, &challenge) {
		r.result.Trust = challenge
		detail += " 请从原节点测试 SSH，核实新指纹后按原信任版本确认。"
	}
	r.result.Detail = detail
	return errors.Join(err, r.save(r.result.Phase, r.progress))
}

func (s *Service) openOnboarding(ctx context.Context, node nodes.Node, password []byte, trust *nodes.SSHTrustSnapshot) (*sshtransport.NodeSession, error) {
	dialCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return s.onboardingSSH.OpenOnboardingSession(dialCtx, node, password, trust, "")
}

func (s *Service) applyPasswordPolicy(ctx context.Context, node nodes.Node, initial, keySession *sshtransport.NodeSession, progress *onboardingProgress) error {
	result, save, fail := progress.result, progress.save, progress.fail
	run := func(runCtx context.Context, peer *sshtransport.NodeSession, action string) error {
		_, err := peer.Run(runCtx, node.ID, "/bin/sh -s -- "+action+" "+progress.taskID, []byte(onboardingSSHD))
		return err
	}
	result.Key = "verified"
	if err := run(ctx, keySession, "check"); err != nil {
		return fail("密钥已登录，未能核实 root 恢复会话或 Debian SSH 服务。", err)
	}
	if err := run(ctx, initial, "check"); err != nil {
		return fail("原管理连接无法用于恢复，保留原密码设置。", err)
	}
	result.Recovery = "session_verified"
	// An already key-only peer needs no drop-in or reload. Observe it once
	// more with the same identity after both recovery checks.
	if !keySession.PasswordOffered {
		fresh, err := progress.openSession(ctx, node, nil, &keySession.Trust)
		if err != nil {
			return fail("无法复核当前密钥登录。", err)
		}
		defer fresh.Close()
		if fresh.PasswordOffered || sessionIdentity(node, fresh) != sessionIdentity(node, keySession) {
			return fail("新连接的认证方式或管理身份不一致。", errors.New("SSH policy or identity changed"))
		}
		result.Password, result.Recovery = "disabled", "verified"
		return save("completed", 100)
	}
	// From this point a lost reply is ambiguous. The remote rollback timer
	// outlives the Controller, and the original session can restore at once.
	result.Password = "unknown"
	if err := save("password_policy", 75); err != nil {
		return err
	}
	restore := func(reason string, cause error) error {
		restoreCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
		defer cancel()
		err := run(restoreCtx, initial, "restore")
		if err == nil {
			result.Password = "restored"
			result.Recovery = "restored"
			return fail(reason+" 已恢复并重载原 SSH 策略。", cause)
		}
		result.Recovery = "unknown"
		return fail(reason+" SSH 策略恢复结果未知，请核对原节点与回滚计时器。", errors.Join(cause, err))
	}
	if err := run(ctx, keySession, "restrict"); err != nil {
		return restore("收紧密码策略未完成。", err)
	}
	result.Recovery = "armed"
	if err := save("observe_password", 90); err != nil {
		return restore("未能保存复核阶段。", err)
	}
	fresh, err := progress.openSession(ctx, node, nil, &initial.Trust)
	if err != nil {
		return restore("重载后的独立 SSH 密钥连接未建立。", err)
	}
	defer fresh.Close()
	if result.Identity != nil && *result.Identity != sessionIdentity(node, fresh) {
		return restore("重载后的管理身份已变化。", errors.New("post-reload SSH identity mismatch"))
	}
	if fresh.PasswordOffered {
		return restore("重载后的新会话仍提供口令认证。", errors.New("peer still offers password authentication"))
	}
	if err := run(ctx, fresh, "confirm"); err != nil {
		return restore("新密钥已登录，远端策略确认命令失败。", err)
	}
	result.Password = "disabled"
	result.Recovery = "verified"
	return save("completed", 100)
}

const onboardingPreflight = `set -eu
[ "$(id -u)" = 0 ] && [ -d /run/systemd/system ] || exit 40
. /etc/os-release
[ "$ID" = debian ] || exit 40
case "$VERSION_ID" in 12|13) ;; *) exit 40;; esac
units_checked=yes
for unit in sing-box.service xray.service xnode-agent.service; do
 state=$(systemctl show -p LoadState --value "$unit") || [ "$?" = 4 ] || { units_checked=no; break; }
 [ "$state" = not-found ] || { printf '%s (%s)\n' "$unit" "$state"; exit 41; }
done
for path in /usr/bin/sing-box /usr/local/bin/sing-box /usr/local/bin/xray /usr/bin/xray /etc/xui/agent/config.json /etc/xui/core/config.json /opt/xui/cores/*/* /var/lib/xui/bootstrap-input.json; do
 [ ! -e "$path" ] && [ ! -L "$path" ] || { printf '%s\n' "$path"; exit 41; }
done
[ "$units_checked" = yes ] || exit 40
set -- /proc/net/tcp
if [ -r /proc/net/tcp6 ]; then set -- "$@" /proc/net/tcp6; fi
listeners=$(awk -v port="$(printf '%04X' 10085)" '$4 == "0A" && $2 ~ (":" port "$") {print $2}' "$@")
[ -z "$listeners" ] || exit 42
`

const installOnboardingKey = `set -eu
umask 077
cd /root
[ ! -L .ssh ]
mkdir -p .ssh
[ ! -L .ssh/authorized_keys ]
append_key() {
 if ! grep -qxF -- "$1" .ssh/authorized_keys 2>/dev/null; then
  printf '\n%s\n' "$1" >> .ssh/authorized_keys
 fi
}
append_key `

func (s *Service) recoverOnboarding(ctx context.Context, kind string) error {
	history, err := s.store.List(ctx, contracttask.TaskFilter{Kind: kind})
	if err != nil {
		return err
	}
	for _, t := range history {
		if t.Status != contracttask.StatusRunning && t.Status != contracttask.StatusQueued {
			continue
		}
		var r OnboardingResult
		if err := json.Unmarshal(t.Payload, &r); err != nil {
			return err
		}
		switch r.Phase {
		case "password_login", "key_login":
			if r.InitialLogin == "pending" {
				r.InitialLogin = "unknown"
			}
		case "management":
			if r.Management == "running" {
				r.Management = "unknown"
			}
		case "install_key":
			r.Key = "unknown"
		case "password_policy", "observe_password":
			r.Password = "unknown"
			r.Recovery = "unknown"
		}
		r.Detail = "中心进程中断，最后记录阶段为 " + r.Phase + "。请核对节点实际状态。"
		r.Phase = "unknown"
		raw, err := json.Marshal(r)
		if err != nil {
			return err
		}
		if err = s.persistPayload(ctx, t.ID, raw, r.Phase, t.Progress); err != nil {
			return err
		}
		if _, err = s.store.UpdateStatus(ctx, t.ID, contracttask.StatusFailed, r.Phase, t.Progress); err != nil {
			return err
		}
	}
	return nil
}
