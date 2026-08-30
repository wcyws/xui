# C13-F05 Worker — BuildFreedomOutboundIR

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## 任务

- Function：C13-F05 `BuildFreedomOutboundIR(outbound)`。
- PM：PM05；tracking #22；Function Issue #915。
- baseline：Supervisor dispatch #914 merge
  `4b8e1373586fc66a5f48f123bf88bb21972c472b`；其中包含 C13-F12 product #911
  `b55f98c78c444ceaa5bb6bdd4cf3936efc2443f3` 与 closeout #912
  `13b11c650a341f4e67fe08646240f9d9d96e0ba4`。
- 唯一实现 branch：`pm05/c13-f05-build-freedom-outbound-ir`；唯一产品 PR #916。

## 启动与环境

严格从 `docs/README.md` 唯一启动链开始：完整读取 current 用户要求、对话索引、archive 索引，再按 Worker
route 读取本任务文件，并只展开本文件点名的历史。不得递归读取全部 `docs/`。Worker 不列举、读取、
恢复、管理或等待 Zcode，候选只报 PM。

fresh 核验自身正式 Session、Worker Role、`gpt-5.6-luna` / reasoning `max`、当前 Linux 用户 `capi`、
`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、完全访问/approval、cwd 与创建流程分配的独立 worktree、
Git/GitHub auth/token、HEAD/branch/origin/main。root 只表示当前用户具备 sudo/root 级权限能力，不切换 Linux
`root` 用户。只在分配 worktree 工作，不进入、切换或清理共享 `/work/xui`、Supervisor、PM 或旧 Role
worktree；不要做全局 worktree/Session 枚举。

启动后先向 PM 返回 exact Session ID、模型/reasoning、uid/gid、HOME/CODEX_HOME、权限、cwd/worktree、
branch、HEAD/origin/main、GitHub 登录与 #22/#915/产品 PR 状态；未通过 PM 启动验收前不得实现。

## 输入、输出与调用关系

- 输入：PM05-owned Freedom input，加 neutral `ir.ResolvedOutbound` 身份字段；具体 public type 保持最小并沿用
  已有 inbound builder 风格。
- 输出：PM05-owned、稳定可 JSON 序列化的 `OutboundIR`；不使用最终 Xray JSON 字段别名。
- direct callee：已完成 C13-F12 `ValidateOutboundCombination`。必须真实调用，传入 `ProtocolFreedom` 和零值
  `transport.Config`、`security.SecurityConfig`、`advanced.FinalMaskConfig`；不得复制 PM06 类型/规则。
- direct caller：C11-F04，仅交接，不实现、不启动。

## Freedom surface 与错误边界

以 pinned Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 为权威，最小和完整输入覆盖：

- `domainStrategy`；
- `redirect`；
- `userLevel`；
- `fragment`：`packets`、`length`、`interval`、`maxSplit`；
- `noises[]`：`type`、`packet`、`delay`、`applyTo`；
- `proxyProtocol`；
- `finalRules`：`action`、`network`、`port`、`ip`、`blockDelay`。

只支持 pinned plural `noises` 与 `finalRules`。不恢复 removed singular `noise` 或 legacy `ipsBlocked`；不增加
`targetStrategy` alias。builder 只承担当前 typed mapping 和 caller-local 最小输入有效性；不复制 Xray-core
完整 renderer validation，也不增加无需求 fallback、防御性工程或抽象层。C13-F12 失败时返回零值输出和稳定
typed error/context，且不得修改输入。

## 允许路径与文档责任

- 产品允许修改：`internal/xraymodel/outbound/**`。
- Worker 文档允许修改：本文件及 `docs/pm/PM05/workers/**` 中本任务必要内容。
- 只读：`internal/xraymodel/ir/**`、`transport/**`、`security/**`、`advanced/**`、PM README、catalog、archive。
- 若必须越界、修改共享 schema/signature、删除 fallback/备用流程/降级或历史兼容代码，立即停止并向 PM
  写明路径、影响和所需选择；PM 再上报 Supervisor，不自行裁决。
- 阶段性整理本任务 current/证据；Reference 实际文件、采用与拒绝必须写入本文件。若发现相关历史需迁移
  或索引缺口，只给 PM 精确位置与建议，由 PM 收口。

## Reference

- manifest：`docs/catalog/reference_manifest.yaml` 的 Xray-core 条目。
- pinned commit：`5ca6f4b7d4dc20a881d4330e498892697627ec0c`。
- 至少核对 `infra/conf/freedom.go`、`proxy/freedom/config.proto` 与相关 pinned test；记录实际文件、采用和
  拒绝内容。
- 仅在当前实现问题需要时读取；不拉取无关项目或扩大 Reference 范围。

## 完成证据

- 最小与完整 Freedom 映射；稳定 JSON 序列化。
- 输入不变与重复构建确定性。
- 真实 C13-F12 调用证据；非法/错误路径返回零值输出。
- `go test -count=1 ./internal/xraymodel/outbound/...`
- `go test -count=1 ./internal/xraymodel/...`
- `go vet ./internal/xraymodel/...`
- `gofmt`、`git diff --check` 与 baseline allowlist diff。
- Ready handoff 给 PM：exact head/commits、PR、实际路径、provider/consumer 与数据流、验证、Reference、
  技术债/blocker、文档整理建议。Worker 不合并 PR、不关闭 Issue、不启动下一 Function。

## 不在本任务处理

C13-F06–F11、C11-F04、C16-F06、C15-F03、C17-F01/F02/F03、C23-F09、N05-F01；不预派任何后续链，
不裁决 C15-F03 冲突。

## 启动验收

- exact Worker Session：`01a0520e-c2b2-71e0-a4ec-789a6ddc6829`，host
  `remote-ssh-codex-managed:capi`，模型 `gpt-5.6-luna` / reasoning `max`。
- 环境：`uid=1002(capi)`、`gid=0(root)`，保留 `/home/capi` 与 `/home/capi/.codex`；完全访问、approval
  `never`、具备 sudo/root 权限能力且未切换 Linux `root`。
- assigned worktree：`/home/capi/.codex/worktrees/5e2a/xui`，启动时 clean、detached at
  `07d13a5cc64fc7a4c06567d0797c6d9e2d19b6d3`；同名 local/origin branch 指向同一 head。
- fresh `origin/main` 为 `4b8e1373586fc66a5f48f123bf88bb21972c472b`；三个要求的 baseline SHA 均为 ancestor。
- GitHub：账号 `wcyws`，#22/#915/#916 OPEN，PR base/head 正确；未发现路径或产品合同冲突。
- PM 启动验收通过；Worker 可附着唯一 branch 并开始实现。

## 当前 blocker

- fresh 代码确认 `security.KindNone == "none"`，而 `security.SecurityConfig{}` 的 `Kind == ""`。
- C13-F12 `validateNoCombinationSettings` 要求 `Security.Kind == security.KindNone`；因此本轮要求的字面零值
  `SecurityConfig{}` 会稳定产生 `outbound.security_unsupported` at `security.kind`，Freedom builder 无法成功。
- Worker 已停止编码且未改产品代码。PM 已向 Supervisor 上报两个会改变合同的选择：把“零值”解释为
  语义 None 并传 `KindNone`，或修改已交付 C13-F12 接受字面零值；等待唯一裁决后只恢复本 Function。

## Supervisor 裁决

- 选择语义 None：C13-F05 调用 C13-F12 时显式传
  `security.SecurityConfig{Kind: security.KindNone}`；这表示未启用/无 security 配置，不要求 Go 字面零值。
- `transport.Config{}` 与 `advanced.FinalMaskConfig{}` 仍保持字面零值。
- 不修改 C13-F12 已交付 validator，不扩大其他 standalone protocol 行为；blocker 已解除，恢复同一 Worker。

## 实现与验证记录（2026-08-30）

- 在 `internal/xraymodel/outbound/freedom.go` 新增 PM05-owned `FreedomConfig`、typed fragment/noise/final-rule
  输入和 `OutboundIR`；`BuildFreedomOutboundIR(ResolvedOutbound)` 保留 neutral `ID`、`Tag`、`Protocol`、
  `SendThrough`、`DependencyOutboundID`，并把 typed Freedom settings 放入 `freedom` arm。JSON 只使用
  neutral snake_case 名称，不输出 Xray final aliases。
- Builder 先真实调用 `ValidateOutboundCombination`，传 `ProtocolFreedom`、`transport.Config{}`、
  `security.SecurityConfig{Kind: security.KindNone}` 和 `advanced.FinalMaskConfig{}`；随后只做 Freedom protocol
  的 caller-local 检查。validator 失败或 protocol 不匹配均返回零值 `OutboundIR` 与稳定
  `xray.outbound.freedom_invalid` typed error/context；不解析或复制 Xray renderer 的完整规则。
- `internal/xraymodel/outbound/freedom_test.go` 覆盖最小/完整 Freedom 映射、neutral JSON field/alias 边界、
  重复构建与 JSON 确定性、输入不变、非 Freedom protocol 的零值输出和 typed error。
- 验证通过：`go test -count=1 ./internal/xraymodel/outbound/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、`gofmt`、`git diff --check`。
- Reference 采用内容已在实现前核验记录：pinned `infra/conf/freedom.go` 的字段集合与 `config.proto` wire
  surface；`infra/conf/freedom_test.go` 的 domainStrategy/redirect/userLevel 与 finalRules 形状样本。拒绝
  `targetStrategy`、singular `noise`、`ipsBlocked`，不引入 Reference 中与本 Function 无关的 renderer 校验。
- 数据流：C11-F04 → `BuildFreedomOutboundIR` → C13-F12 `ValidateOutboundCombination`；本 Function 不启动
  caller、compiler 或其他 outbound Function。当前技术债/blocker：无。

## Ready handoff（2026-08-30）

- 实现 commit：`1141a56780a0b6341a57c298aac2a76b1455fe7f`；已 push 到唯一 branch
  `pm05/c13-f05-build-freedom-outbound-ir`，本地 HEAD 与远端同步，worktree clean。
- 产品 PR #916：<https://github.com/wcyws/xui/pull/916>，OPEN、非 draft、未 merge；Ready 评论：
  <https://github.com/wcyws/xui/pull/916#issuecomment-5468009865>。#915 与 tracking #22 保持 OPEN；未合并 PR、未关闭 Issue、未启动后续 Function。
- 变更范围仅 `internal/xraymodel/outbound/freedom.go`、`internal/xraymodel/outbound/freedom_test.go` 与本 Worker task；无 shared schema/signature、PM06、fallback/备用流程/降级/历史兼容代码变更。
- Ready 验证证据：outbound/full `go test`、`go vet`、`gofmt`、`git diff --check` 均通过；无已知 blocker/technical debt。

## PM fixed-head acceptance

- PM 在 exact final Worker Ready head `a7a0c342b9640de6e298f0f3c95860d9527a592c`（实现 commit
  `1141a56780a0b6341a57c298aac2a76b1455fe7f`）核对完整 diff 与 allowlist：
  产品只新增 `internal/xraymodel/outbound/freedom.go`、`freedom_test.go`；Worker 文档只更新本任务文件；其余
  lifecycle 变更由 PM 落盘，未修改 IR/transport/security/advanced、C13-F12 或其他 Function。
- `ResolvedOutbound` → `BuildFreedomOutboundIR` → `ValidateOutboundCombination` 调用链完整；传入
  `ProtocolFreedom`、字面零值 transport/FinalMask 和语义 None security。输出保留 neutral identity 并完整
  映射 pinned Freedom typed surface；错误返回零值输出，未恢复 removed/legacy aliases。
- PM 现场通过 `go test -count=1 ./internal/xraymodel/outbound/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与 full-branch diff check。
  技术债 none，blocker none；允许合并原 PR #916。

## Lifecycle closeout

- 唯一产品 PR #916 已以 merge commit `5c9db6f247663cd3fbdf3d6d8f2d89055f47efe5` 合入 `main`；Function
  Issue #915 已关闭。final PR head `85eeed13d5cd480fab74cd019c79b53a2ea2f36f`，Worker final Ready head
  `a7a0c342b9640de6e298f0f3c95860d9527a592c`，实现 commit
  `1141a56780a0b6341a57c298aac2a76b1455fe7f`。
- merged-main 上 outbound/full xraymodel tests、xraymodel vet、gofmt 与 baseline diff check 全部通过。
- Worker 最终确认 detached worktree clean、无未推送 commit 且产品 branch 已无 ahead；Session
  `01a0520e-c2b2-71e0-a4ec-789a6ddc6829` 已归档，assigned worktree、本地 branch 与远端 product branch
  已 clean 回收。
- C13-F05 只交付 Freedom builder 并解除 C11-F04 的该项 direct-callee blocker；未启动 C13-F06–F11、
  C11-F04 或其他 Function。技术债/blocker none。
