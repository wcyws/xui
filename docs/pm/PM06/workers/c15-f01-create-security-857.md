# C15-F01 — CreateSecurity(kind)

任务：实现 PM06-owned typed `SecurityConfig` constructor。

- 包含的 Function ID：C15-F01。
- 输入/输出：`CreateSecurity(kind)` 接受仅 `none`、`tls`、`reality`；返回 typed `SecurityConfig`。
- 合同：none 不产生 settings；tls/reality 各自只激活对应 typed settings arm；合法输入确定性；未知 kind
  返回 zero value + error，无 fallback、默认猜测、partial output 或外部状态修改。
- 直接关系：为后续 PM05 C12-F08 caller 提供真实类型面；本任务只用 caller-shaped typed test 证明可消费，
  不修改或启动 C12-F08。
- 允许产品路径：`internal/xraymodel/security/**`。
- 允许文档路径：`docs/pm/PM06/workers/**`；本文件保存 Worker current 与证据。
- 禁止路径/范围：PM05、catalog、其他 PM current、Supervisor global current；其他 C15/C17、compiler
  orchestration、identity maps、C23-F09、N05-F01、完整 TLS/REALITY 细节、证书 UI、inbound validator、
  通用扩展框架。
- 代码风格：按现有 `internal/xraymodel/transport.CreateTransport` 收敛最小 `Kind`、typed settings/config、
  sentinel error 与 constructor，不新增无需求抽象。
- 验证：none/tls/reality 形状、unknown kind error + zero output、一个 caller-shaped typed usage、输入不变
  （如适用），以及 focused test/race/vet/build、gofmt、`git diff --check`。
- 删除边界：不得删除业务代码、fallback、兼容、备用或降级逻辑；确需删除立即停止并报 PM。
- 冲突边界：若 current/source/代码对会影响真实行为的字段或 none/tls/reality 初始语义仍有冲突或缺失，
  停止实现并向 PM 返回精确位置、影响与待裁决项，不自行发明。
- GitHub：PM tracking #298；Function Issue #857；唯一 branch `pm06/c15-f01-create-security`；唯一产品 PR
  尚未创建，完成后由同一 branch 创建并关联 #857/#298。
- baseline：`08343e0bad7c33cebb99d15f036c12611abcfb9f`。
- 文档整理：Worker 在本文件持续记录 Session、环境、branch/head、实现、验证、PR 和 Ready handoff；需要
  迁移 PM current/archive 时只给 PM 精确建议，由 PM 完成。
- 上下文：遵守 `docs/README.md` 唯一启动链，按 Worker route 只读取本任务所需对象；无需展开 Zcode 或其他
  历史对象。

## 当前状态

- 状态：preflight 已完成，等待 PM 授权实现。
- 下一步：等待 PM 明确授权；授权前不修改产品代码、不创建 PR。

## 启动 preflight 证据

- 正式 Worker Session：`01a05065-218a-71f0-bdd5-3fcc0f1824a0`，当前 active；模型
  `gpt-5.6-luna`，reasoning `max`。
- Linux 身份：用户 `capi`，uid `1002`，gid `0`，所属组包含 `root`、`sudo`；保持创建者用户环境，未切换用户。
- 环境：`HOME=/home/capi`；`CODEX_HOME=/home/capi/.codex`。
- 权限：创建时为完全访问；runtime filesystem/sandbox 为 `danger-full-access`、无 filesystem sandbox；approval
  policy 为 `never`。当前有效 uid 不是 root，但 `sudo -n -l` fresh 检查可用，具备 root capability。
- 分配位置：host `remote-ssh-codex-managed:capi`，独立 cwd/worktree
  `/home/capi/.codex/worktrees/122b/xui`；未进入共享 `/work/xui` 或其他 Role worktree。
- Git：当前 branch `pm06/c15-f01-create-security`；HEAD
  `76dcc8bb0c494dd4d9466fabda67ed9b76e9804a`（prep head `76dcc8b`）；工作树干净。
- Baseline：`origin/main` 为 `08343e0bad7c33cebb99d15f036c12611abcfb9f`，且为 prep head 祖先；远端同名 branch
  当前也是 `76dcc8bb0c494dd4d9466fabda67ed9b76e9804a`。
- Origin：`https://github.com/wcyws/xui.git`。
- GitHub 认证：`gh auth status --hostname github.com` fresh 成功，active account `wcyws`，HTTPS Git 操作，
  token 已由 `/home/capi/.config/gh/hosts.yml` 提供且具备 `repo` scope；未输出 token 明文。
- 本轮范围：仅更新本 Worker 文档；未修改 `internal/xraymodel/security/**`，未创建产品 PR。
- 当前结论：等待 PM 授权实现。
