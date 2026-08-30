# C13-F07 Worker — BuildHysteria2OutboundIR

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## 任务与 GitHub

- 唯一 Function：C13-F07 `BuildHysteria2OutboundIR(outbound)`；PM05 tracking #22；Function Issue #933。
- baseline：Reviewer selection #932 merge `c3af37da5464aa922301dacd2616e9d380661b20`，包含 #929/#930/#931。
- 唯一 branch：`pm05/c13-f07-build-hysteria2-outbound-ir`；唯一产品 PR 由 PM 在本 branch 创建并管理。

## 唯一启动链与 fresh 验收

严格从 `docs/README.md` 开始，完整读取 `docs/user/USER_REQUIREMENTS.md`、
`docs/user/USER_DIALOGUE.md` 索引和 `docs/archive/README.md` 索引，再按 Worker 路由读取本 task 与
`docs/pm/PM05/README.md` current；随后读取 C13-F07 active ownership/call edges/Reference manifest、目标代码
和测试。旧证据只精确查 C13-F12/F05/F11 Worker 证据、
C16-F06 Worker 证据与直接 provider 代码，不递归通读 docs。Worker 不列举、读取、恢复、管理或等待
Zcode，候选只报 PM。

启动后先向唯一 PM 返回并等待验收：exact Session ID/Role、`gpt-5.6-luna` / reasoning `max`、当前 Linux
用户/uid/gid、`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、完全访问/approval、sudo/root 能力且未
切换 Linux `root`、创建流程分配的 cwd/独立 worktree、branch/HEAD/origin-main、GitHub auth、#22/#933/PR
状态及重复项。只使用 capi 自有配置、认证和 token；不进入、切换、读取或清理共享 `/work/xui`、Supervisor、
PM、旧 Worker 或其他 Role worktree。未通过 PM 启动验收不得实现。若仅 token/credits/usage 不可用，保留
同一 Session，不归档、不替换，等待用户“继续”。

## 输入、输出与调用/数据流

- 输入：沿用 PM05-owned `ResolvedOutbound` neutral identity，增加最小 typed Hysteria2 arm；具体 shape 按
  现有 outbound 架构最小收敛，不新增通用 schema。
- 输出：PM05-owned `OutboundIR`；保留 identity、typed Hysteria transport、TLS security、FinalMask，并稳定
  映射 pinned Xray-core `v26.7.28` client surface `version=2`、`address`、`port`。
- direct callee/provider：C13-F12 `ValidateOutboundCombination`。必须 validator-first，真实传入输入 protocol、
  Hysteria transport、TLS security 与 FinalMask；不得写死一组合法 aggregate 绕过输入校验，也不得复制 PM06
  nested validator。
- direct caller/consumer：future C11-F04；只提供 caller-shaped seam 与精确交接，不实现、不启动。
- 数据流：future C11-F04 → `BuildHysteria2OutboundIR` → C13-F12 → neutral `OutboundIR` → future compiler。

## 冻结行为与错误边界

- 合法输入必须是 Hysteria2 protocol、Hysteria transport、TLS security、有效 endpoint，client version 固定 2；
  输出保留 transport/TLS/FinalMask，不修改输入，重复调用确定。
- 缺失或非法 address/port、组合 validator failure、protocol mismatch 均返回 zero `OutboundIR` 与稳定 typed
  no-leak error/context；无 partial output、fallback、retry 或隐式修正。
- endpoint 最小边界：address 必须非空且无首尾空白；port 必须在 `1..65535`。不要在本任务增加 DNS/IP
  解析、网络探测或通用 endpoint schema。

## 允许路径、文档与冲突上报

- 产品允许修改仅 `internal/xraymodel/outbound/**`；Worker 文档仅本文件。
- `internal/xraymodel/ir/**`、`inbound/**`、`transport/**`、`security/**`、`advanced/**`、`compiler/**`、PM
  README、archive/index、catalog、`go.mod` 和其他 Function 只读。
- Ready 前整理本 task 的 preflight、实现、Reference、验证与 handoff；跨 ownership 文档只向 PM 精确交接。
- 如需 shared signature/schema、新 error kernel、越界修改，或遇到 relay/allowInsecure 冲突，立即停止并按
  Worker → PM → Supervisor 上报，不自行裁决。
- 不删除业务代码、fallback、备用/降级或历史兼容逻辑；确需删除时先说明作用、原因、影响并等待用户确认。

## Reference 与最小证明

- 固定 Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`。最少核对
  `infra/conf/hysteria.go` 及它直接引用的 Hysteria client endpoint type/proto；记录实际文件、采用与拒绝。
- 复用并只读核对现有 HY2 inbound builder、Hysteria transport、TLS、FinalMask 与 outbound validator。
- 测试覆盖合法 HY2、validator failure、协议不匹配、endpoint 边界、typed error/zero output、确定性/输入不变、
  caller-shaped seam，并执行：
  - `go test -count=1 ./internal/xraymodel/outbound/...`
  - `go test -count=1 ./internal/xraymodel/...`
  - `go vet ./internal/xraymodel/...`
  - `test -z "$(gofmt -l internal/xraymodel/outbound)"`
  - `git diff --check` 与 baseline allowlist check

Ready handoff 必须给出 exact head/commits、PR、实际路径、调用与数据闭环、验证、Reference、技术债/blocker
及文档整理建议。Worker 不合并 PR、不关闭 Issue、不启动下一 Function。

## 禁止范围

C13-F06/F08/F09/F10、C15-F03、C11-F04、C17-F02/F03/F01、C23-F09、N05-F01；不预派后续链，不裁决
relay 或 allowInsecure 冲突，不做无关安全、覆盖率、审计、兼容或防御工程。
## 启动验收

- 2026-08-30 PM 验收通过：唯一正式 Worker Session `01a05268-e278-7c90-bd0e-8ae5d4bab43b`，host
  `remote-ssh-codex-managed:capi`，模型 `gpt-5.6-luna` / reasoning `max`，fresh status active。
- 环境为 `uid=1002(capi)`、`gid=0(root)`、groups `root/uucp/sudo`，使用自己的 `HOME=/home/capi` 与
  `CODEX_HOME=/home/capi/.codex`；完全访问/danger-full-access、approval `never`，`sudo -n` 可取得 uid 0，
  未切换 Linux root 用户。
- 创建流程分配的独立 worktree 为 `/home/capi/.codex/worktrees/3364/xui`；已附着唯一 branch
  `pm05/c13-f07-build-hysteria2-outbound-ir`，clean HEAD、remote 与授权 head
  `86f48aa426f9f337c2ba16b74e960f72e9d0b773` 一致。`origin/main` 与 baseline 均为
  `c3af37da5464aa922301dacd2616e9d380661b20` 且为 HEAD ancestor。
- GitHub 账号 `wcyws`；#22/#933/#934 均 OPEN，PR 非 draft、base/head 正确、mergeable/CLEAN。fresh 无重复
  C13-F07 Issue/PR/branch/Worker。启动前产品 diff 为空，仅有 PM lifecycle 文档。
- pinned Reference checkout 为 Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`；直接
  证据确认 `HysteriaClientConfig` 的 `Version int32`、`Address *Address`、`Port uint16`，Build 拒绝非 2
  version 并写入 `ServerEndpoint`。采用 version/address/port，拒绝 DNS/IP 解析、网络探测、Xray address
  normalization、完整 renderer/schema 与其他字段扩张。
- PM 授权 Worker fast-forward 到本启动验收提交后，在冻结 allowlist 内开始实现。

## Implementation（2026-08-30）

- 实现 commit：`a733fd244bf06b5b674e95cec723fdd307b8fc0d`。
- 在 `internal/xraymodel/outbound/freedom.go` 增加 PM05-owned `ResolvedOutbound.Hysteria2` 输入 arm 与可选
  `OutboundIR.Hysteria2` 输出 arm；在 `hysteria2.go` 增加最小 typed `Hysteria2Config`，保留
  `version`、`address`、`port`、typed Hysteria transport、TLS security 与 FinalMask。
- `BuildHysteria2OutboundIR` 先真实调用 C13-F12 `ValidateOutboundCombination`，传入输入的 protocol、Hysteria
  transport、TLS security 与 FinalMask；随后要求 protocol 为 Hysteria2、client version 为固定值 `2`，并只
  接受非空且无首尾空白的 address 与 `1..65535` 的 port。合法结果保留 neutral `ID`、`Tag`、`Protocol`、
  `SendThrough`、`DependencyOutboundID` 与完整 typed Hysteria2 arm；不解析、探测或修改 endpoint。
- validator failure、protocol mismatch、version 或 endpoint 失败均返回 zero `OutboundIR` 与
  `xray.outbound.hysteria2_invalid` typed no-leak error/context；无 partial output、fallback、retry 或隐式修正。
- 产品改动仅在 `internal/xraymodel/outbound/**`；未修改 shared IR、transport、security、advanced、compiler、
  C13-F12 或其他 Function。C11-F04 仅保留 caller-shaped exported seam，未实现或启动 caller。

## Reference evidence（2026-08-30）

- manifest：`docs/catalog/reference_manifest.yaml` 的 Xray-core 条目；实际 checkout
  `reference_projects/Xray-core` detached at `v26.7.28`
  (`5ca6f4b7d4dc20a881d4330e498892697627ec0c`)。
- 实际核对 `infra/conf/hysteria.go`：`HysteriaClientConfig` 使用 `Version int32`、`Address *Address`、
  `Port uint16`；Build 拒绝非 `2` version，并将 address/port 写入 Hysteria `ServerEndpoint`。采用固定 version、
  address、port 的 client surface。
- 直接 endpoint 证据来自 `proxy/hysteria/config.proto` 的 client `server` endpoint、
  `common/protocol/server_spec.proto` 的 `IPOrDomain address` 与 `uint32 port`，以及
  `common/net/address.proto` 对 IP/domain 两种 address 表示。采用字段存在与范围事实；拒绝 Xray address
  解析/normalization、DNS/IP 解析、网络探测、完整 renderer/schema validation 与本 Function 无关字段扩张。

## Verification（2026-08-30）

- `go test -count=1 ./internal/xraymodel/outbound/...`：PASS。
- `go test -count=1 ./internal/xraymodel/...`：PASS（advanced/compiler/inbound/ir/outbound/security/transport）。
- `go vet ./internal/xraymodel/...`：PASS。
- `test -z "$(gofmt -l internal/xraymodel/outbound)"`：PASS。
- `git diff --check` 与 staged diff check：PASS。
- 相对 PM 授权 head `a02ff7e1bf267914247e269c4e8593891f3b150c` 的 Worker allowlist 仅包含
  `internal/xraymodel/outbound/freedom.go`、`hysteria2.go`、`hysteria2_test.go`、
  `hysteria2_external_test.go`；baseline 分支差异中的 PM lifecycle 文档不属于本 Worker 修改。
- 测试覆盖合法 HY2 映射、validator failure、protocol mismatch、version/endpoint 边界、typed error/zero output、
  no-leak context、重复构建确定性、输入不变与外部 caller-shaped seam。

## Ready handoff（2026-08-30）

- Function：C13-F07 `BuildHysteria2OutboundIR(outbound)`；实现 commit `a733fd244bf06b5b674e95cec723fdd307b8fc0d`，
  目标 PR #934，唯一 branch `pm05/c13-f07-build-hysteria2-outbound-ir`。文档更新 commit 与最终 exact Ready
  head 将在本次 task 文档提交后由 Worker 精确回传 PM。
- 数据流：未来 C11-F04 → `BuildHysteria2OutboundIR` → C13-F12 `ValidateOutboundCombination` → neutral
  `OutboundIR` → future compiler；本 Worker 未实现或启动 caller/compiler/其他 Function。
- Reference 采用/拒绝边界、测试与 allowlist 证据如上；技术债/blocker：无。文档整理建议：PM05 lifecycle 收口时
  将本 task 的启动、实现、Reference、验证与 Ready 证据按 Function 归档，并在 archive index 保留 commit、PR
  与 pinned Reference 关键词；本 Worker 不修改 PM README、catalog 或 archive/index。

## PM fixed-head acceptance

- PM 在 exact Worker Ready head `84a711f5db9868f56124f3add0e24c94b195711b`（实现 commit
  `a733fd244bf06b5b674e95cec723fdd307b8fc0d`）核对完整 diff 与 allowlist；Worker 产品修改仅为
  `internal/xraymodel/outbound/freedom.go`、`hysteria2.go`、`hysteria2_test.go`、
  `hysteria2_external_test.go`，文档仅本 task。未修改 IR、inbound、transport、security、advanced、compiler、
  `go.mod` 或其他 Function。
- `ResolvedOutbound` → `BuildHysteria2OutboundIR` → C13-F12 `ValidateOutboundCombination` 调用链完整；validator
  接收输入 protocol、Hysteria transport、TLS security 与 FinalMask。合法结果保留 neutral identity 与完整 typed
  Hysteria2 arm，固定 version 2，address/port 最小边界明确；组合/protocol/version/endpoint 错误均返回 zero
  `OutboundIR` 和 `xray.outbound.hysteria2_invalid` typed no-leak error，无 partial/fallback/retry。
- PM 在该 exact head 独立通过 `go test -count=1 ./internal/xraymodel/outbound/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与 baseline full-branch
  `git diff --check`；PR #934 head 精确一致。Reference 记录与 pinned source 一致，技术债/blocker none；允许合并
  原 PR #934。

## Lifecycle closeout

- 唯一产品 PR #934 已以 merge commit `23f15a3bcda4043fa7881744d93c5e6a1ccf28ba` 合入 `main`；Function
  Issue #933 已关闭。final PR head `80f38ae04ea571074ef5279b7e161dcef0277f87`，Worker Ready head
  `84a711f5db9868f56124f3add0e24c94b195711b`，实现 commit
  `a733fd244bf06b5b674e95cec723fdd307b8fc0d`。
- merged-main 上 outbound/full xraymodel tests、xraymodel vet、gofmt 与 baseline diff check 全部通过。
- Worker 最终确认 clean detached worktree、无未推送 commit，所有 Worker/branch commits 均为 product merge
  ancestor；随后正式 Session `01a05268-e278-7c90-bd0e-8ae5d4bab43b` 已归档，assigned worktree、本地 branch
  与远端 product branch 已 clean 回收。
- C13-F07 解除 future C11-F04 的 Hysteria2 outbound direct-callee blocker；C11-F04 仍等待 C13-F06/F08/F09/F10。
  未启动相邻 Function，未裁决 relay/allowInsecure，未删除业务/fallback/备用/降级/兼容逻辑。技术债/blocker
  none。
