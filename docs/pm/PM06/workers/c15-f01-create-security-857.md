# C15-F01 — CreateSecurity(kind)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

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

- 状态：C15-F01 已由 PM 验收并合并，Worker lifecycle 已归档。
- 下一步：无；不得恢复本 Worker 处理其他 Function。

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
- Preflight 阶段仅更新本 Worker 文档；授权实现后只修改了允许的 `internal/xraymodel/security/**` 与本 Worker 文档，
  尚未创建产品 PR。
- 当前结论：PM fixed-head 与 merged-main 验收通过；实现 commit 为
  `5ecb7a9e98da297f5b7c56e4d26115cda0e16cf4`。

## 实现与 Ready handoff 证据

- 实现：新增 PM06-owned `Kind`（`none`、`tls`、`reality`）、`TLSSettings`、`RealitySettings`、
  `SecurityConfig`、`ErrUnsupportedKind` 与 `CreateSecurity`。
- 语义：`none` 只返回 `KindNone` 且不激活 settings；`tls` 只激活空 typed `TLSSettings`；`reality` 只激活空
  typed `RealitySettings`；未知 kind 返回 `SecurityConfig{}` 与 sentinel `ErrUnsupportedKind`。
- 修改路径：
  - `internal/xraymodel/security/security.go`
  - `internal/xraymodel/security/security_test.go`
  - `internal/xraymodel/security/security_external_test.go`
- 验证结果：
  - `go test ./internal/xraymodel/security`：通过。
  - `go test -race ./internal/xraymodel/security`：通过。
  - `go vet ./internal/xraymodel/security`：通过。
  - `go build ./internal/xraymodel/security`：通过。
  - `gofmt`：通过；`git diff --check`：通过。
- 测试覆盖：none/tls/reality arm 形状、确定性、unknown kind sentinel error + zero output，以及外部
  `security_test` caller-shaped typed usage。
- 删除事实：未删除任何业务代码、fallback、兼容、备用或降级逻辑；未修改 C12-F08 或其他 PM 范围。
- 环境证据：因容器初始缺少 Go，按交付规则安装 Ubuntu `golang-go`；Go 1.25 toolchain 已就绪用于验证。
- 产品 PR：[#858](https://github.com/wcyws/xui/pull/858) MERGED，标题
  `[PM06][C15-F01] add typed security constructor`，base `main`，head
  `pm06/c15-f01-create-security`。final PR head 为
  `c7ec562622b2b5f7a6594ddbb34f5e590a8c20a0`，merge 为
  `98bbccb80bea2e5dd132d938a0cf042cf1b9a6d0`；#857 已关闭。
- 回收：Worker Session 已归档；clean worktree `/home/capi/.codex/worktrees/122b/xui` 与已合并本地 branch
  已回收；远端产品 branch 已删除。
