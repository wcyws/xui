# C13-F11 Worker — BuildBlackholeOutboundIR

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## 任务与 GitHub

- Function：C13-F11 `BuildBlackholeOutboundIR(outbound)`；PM05 tracking #22；Function Issue #920。
- baseline：Supervisor #919 merge `c97876e94a62d95a9f0428665c42b965716b5e56`，包含 C13-F05 product #916
  `5c9db6f247663cd3fbdf3d6d8f2d89055f47efe5` 与 durable #917
  `3fa2e3a3b885a584237e0711b8e5266449b51035`。
- 唯一 branch：`pm05/c13-f11-build-blackhole-outbound-ir`；唯一产品 PR #921。

## 唯一启动链与 fresh 验收

严格从 `docs/README.md` 开始，完整读取 `docs/user/USER_REQUIREMENTS.md`、
`docs/user/USER_DIALOGUE.md` 索引、`docs/archive/README.md` 索引，再按 Worker route 读取本 task 与
`docs/pm/PM05/README.md` current；随后读取 C13-F11 active catalog/call edges/Reference manifest、目标代码。
旧证据只精确查 `docs/pm/PM05/workers/c13-f12-validate-outbound-combination-910.md` 和
`docs/pm/PM05/workers/c13-f05-build-freedom-outbound-ir-915.md`。不得递归读取全部文档。Worker 不列举、
读取、恢复、管理或等待 Zcode，候选只报 PM。

启动后先向唯一 PM 返回并等待验收：exact Session ID/Role、`gpt-5.6-luna` / reasoning `max`、当前 Linux
用户/uid/gid、`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、完全访问/approval、sudo/root 能力且未
切换 Linux `root`、创建流程分配的 cwd/独立 worktree、branch/HEAD/origin-main、GitHub auth、#22/#920/PR
状态。只使用 capi 自有配置、认证和 token；不进入、切换、读取或清理共享 `/work/xui`、Supervisor、PM、
旧 Worker 或其他 Role worktree。未通过 PM 启动验收不得实现。

## 输入、输出与调用链

- 输入：沿用 PM05-owned `ResolvedOutbound` 的 neutral identity，并增加最小 typed Blackhole response arm。
- 输出：PM05-owned `OutboundIR`；保持稳定、可 JSON 序列化的 neutral 名称，不写最终 Xray JSON aliases，
  且不得破坏既有 Freedom builder/serialization 行为。
- direct callee：已完成 C13-F12 `ValidateOutboundCombination`。必须真实调用，传 `ProtocolBlackhole`、
  `transport.Config{}`、`security.SecurityConfig{Kind: security.KindNone}`、
  `advanced.FinalMaskConfig{}`；不复制 PM06 类型或 nested validation。
- direct caller：唯一 C11-F04；仅提供清晰 handoff，不实现、不启动。
- 数据流：C11-F04（未来 consumer）→ `BuildBlackholeOutboundIR` → C13-F12 → neutral `OutboundIR`。

## Blackhole surface 与错误边界

pinned Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 仅支持 response type `none` 与
`http`。实现显式 typed response，二者均稳定映射；未知或空 response 直接返回零值 `OutboundIR` 与稳定
typed error/context。不要把 Reference 的 absent response 当作本产品输入 fallback，不增加 Raw passthrough、
默认替换、无需求抽象或完整 renderer validation。合法但非 Blackhole protocol 同样返回零值输出与 protocol
错误。构建不得修改输入，重复构建和序列化必须确定。

## 允许路径、文档与冲突上报

- 产品允许修改：仅 `internal/xraymodel/outbound/**`。
- Worker 文档允许修改：仅本文件及 `docs/pm/PM05/workers/**` 中本任务必要内容。
- 只读：`internal/xraymodel/ir/**`、`transport/**`、`security/**`、`advanced/**`、`compiler/**`、PM README、
  catalog、archive/index、`go.mod` 与其他 Function。
- 阶段性整理本 task 的 preflight、实现、Reference、验证、Ready handoff；只保留当前相关事实，发现应迁移
  历史或索引缺口时给 PM 精确位置与建议，由 PM 同 lifecycle 完成 archive/index。
- 若 current/代码/GitHub 冲突、必须越界或改变 shared schema/signature、遇到 C13-F06 relay 标识或
  C15-F03 冲突，立即停止并按 Worker → PM → Supervisor 上报，不自行裁决。
- 不删除业务 fallback、备用流程、降级或历史兼容逻辑；若确需删除，先说明当前作用、原因、影响并由 PM
  上报 Supervisor 取得用户确认。

## Reference

- manifest：`docs/catalog/reference_manifest.yaml` 的 Xray-core 条目；pinned commit 如上。
- 最少核对 `infra/conf/blackhole.go`、`proxy/blackhole/config.proto`、
  `infra/conf/blackhole_test.go`；在本文件记录实际文件及采用/拒绝内容。
- 采用 `none`/`http` typed response 和对应 wire/test 事实；产品合同要求显式两值，因此拒绝 absent-response
  fallback、未知 response、Raw passthrough 与无关 renderer 校验。

## 最小完成证据

- none/http 映射；非法 response；协议不匹配；neutral identity 字段保留；确定性；输入不变；错误时零值输出。
- 直接代码/测试证明真实调用 C13-F12，不以 mock/no-op 替代。
- `go test -count=1 ./internal/xraymodel/outbound/...`
- `go test -count=1 ./internal/xraymodel/...`
- `go vet ./internal/xraymodel/...`
- `test -z "$(gofmt -l internal/xraymodel/outbound)"`
- `git diff --check` 与 baseline allowlist diff。
- Ready handoff：exact head/commits、PR、实际路径、调用与数据流、验证、Reference、技术债/blocker、文档整理
  建议。Worker 不合并 PR、不关闭 Issue、不启动下一 Function。

## 禁止范围

不得启动 C13-F06–F10、C11-F04、C16-F06、C15-F03、C17-F01/F02/F03、C23-F09、N05-F01；不得预派
下一 Function，不自行裁决 C13-F06 relay 标识或 C15-F03 冲突。只做最低安全边界与最小功能测试。

## 启动验收

- exact Worker Session `01a0522b-1042-7850-b8af-61d283bee53a`，host
  `remote-ssh-codex-managed:capi`，模型 `gpt-5.6-luna` / reasoning `max`。
- 环境为 `uid=1002(capi)`、`gid=0(root)`，保留 `HOME=/home/capi` 与
  `CODEX_HOME=/home/capi/.codex`；完全访问/danger-full-access、approval `never`，具备 sudo/root 权限能力且
  未切换 Linux `root`。
- 创建流程分配的独立 worktree 为 `/home/capi/.codex/worktrees/2035/xui`。初始 detached HEAD
  `d59840205584b6689b8ae1ffbb89743c95cbb54a` 经 PM clean 释放 branch 后，Worker 已附着唯一
  `pm05/c13-f11-build-blackhole-outbound-ir`，local/remote 一致且 worktree clean。
- fresh `origin/main` 为 `c97876e94a62d95a9f0428665c42b965716b5e56`；#919、#916、#917 三个要求的
  baseline SHA 均为 HEAD ancestor。GitHub 账号 `wcyws`，#22/#920/#921 OPEN，PR 非 draft且 base/head 正确。
- PM 启动验收通过；Worker 先 fast-forward 到 PM 的启动验收提交，再开始实现。

## Implementation（2026-08-30）

- 实现 commit：`c3af218c5672082d3fdab9e514e1fae6c9f23486`。
- 在 `internal/xraymodel/outbound/blackhole.go` 新增 PM05-owned `BlackholeConfig`、typed
  `BlackholeResponse`/`BlackholeResponseType`、显式 `none`/`http` 常量和
  `BuildBlackholeOutboundIR`。`internal/xraymodel/outbound/freedom.go` 仅增加共享
  `ResolvedOutbound.Blackhole` 输入 arm 与可选 `OutboundIR.Blackhole` 输出 arm；Freedom builder 的既有
  JSON 形状保持不变。
- Builder 真实调用 `ValidateOutboundCombination`，传入 `ProtocolBlackhole`、字面零值
  `transport.Config{}`、语义 None `security.SecurityConfig{Kind: security.KindNone}` 和空
  `advanced.FinalMaskConfig{}`；随后要求输入 protocol 为 Blackhole 且 response type 显式为 `none` 或
  `http`。非法/空 response 与 protocol mismatch 均返回零值 `OutboundIR` 和
  `xray.outbound.blackhole_invalid` typed error/context。
- 输出保留 `ID`、`Tag`、`Protocol`、`SendThrough`、`DependencyOutboundID`，只复制 typed Blackhole arm；不
  修改输入、不引入 Raw passthrough、不执行 renderer 或 PM06 nested validation。C11-F04 及其他 Function
  未启动。
- 产品改动仅为 `internal/xraymodel/outbound/freedom.go`、`blackhole.go`、`blackhole_test.go`；Reference
  checkout 为 ignored 工作文件，不进入产品提交。

## Reference evidence（2026-08-30）

- manifest：`docs/catalog/reference_manifest.yaml` 的 `xray-core` 条目；实际 checkout
  `reference_projects/Xray-core` detached at `v26.7.28` commit
  `5ca6f4b7d4dc20a881d4330e498892697627ec0c`。
- 实际查看 `infra/conf/blackhole.go`：`Config.Response` 使用 JSON typed message loader，注册项只有
  `none` 与 `http`；采用显式两值映射，拒绝把 `Response == nil` 的 Reference 行为作为产品 fallback。
- 实际查看 `proxy/blackhole/config.proto`：wire `Config.response` 为 typed `response` message，
  `NoneResponse` 与 `HTTPResponse` 均为空 message；采用 typed response arm，不暴露 Raw passthrough。
- 实际查看 `infra/conf/blackhole_test.go`：`{"response":{"type":"http"}}` 映射到
  `HTTPResponse` typed message，`{}` 映射到 Reference zero config。采用前者的显式 none/http 事实；拒绝后者
  作为本产品输入，并拒绝未知 response、完整 Xray renderer/schema validation 与其他协议行为。

## Verification（2026-08-30）

- `go test -count=1 ./internal/xraymodel/outbound/...`：PASS。
- `go test -count=1 ./internal/xraymodel/...`：PASS（advanced/compiler/inbound/ir/outbound/security/transport）。
- `go vet ./internal/xraymodel/...`：PASS。
- `test -z "$(gofmt -l internal/xraymodel/outbound)"`：PASS。
- `git diff --check` 与 staged diff check：PASS。
- Worker 相对 PM 授权 head `deffe02d739153dd7cda8dca337b2481b83f4aa5` 的修改路径仅为上述 outbound 三个文件与本
  task 文档；相对 Supervisor baseline 的额外 PM README/启动验收文档变化均来自 PM lifecycle 提交，未由 Worker 修改。

## Ready handoff

- Function：C13-F11 `BuildBlackholeOutboundIR(outbound)`；实现 commit
  `c3af218c5672082d3fdab9e514e1fae6c9f23486`，当前唯一 branch 为
  `pm05/c13-f11-build-blackhole-outbound-ir`，目标 PR #921。
- 数据流：未来 C11-F04 → `BuildBlackholeOutboundIR` → C13-F12
  `ValidateOutboundCombination` → neutral `OutboundIR`；本 Worker 未实现或启动 C11-F04。
- 证据覆盖 none/http 映射、非法/空 response、protocol mismatch、neutral identity、确定性、输入不变、错误
  零值输出与真实 C13-F12 调用；Freedom 行为测试保持通过。
- 技术债/blocker：无。文档整理建议：C13-F11 生命周期收口后，PM05 可将本 task 的启动/实现/Reference/验证
  证据按 archive 相关性迁移，并在 archive 索引保留 Function、commit、PR 与 Reference 关键词；本 Worker 不
  修改 PM README、catalog 或 archive/index。

## PM fixed-head acceptance

- PM 在 exact Ready head `d987d2bed8f58551210d111609915833fb2f7fa3`（实现 commit
  `c3af218c5672082d3fdab9e514e1fae6c9f23486`）核对完整 diff 与 allowlist：Worker 产品修改仅
  `internal/xraymodel/outbound/blackhole.go`、`blackhole_test.go`、`freedom.go`，文档仅本 task；其余 PM
  README/archive/index 变化来自 lifecycle 提交。未修改 IR、transport、security、advanced、compiler、
  `go.mod` 或其他 Function。
- `ResolvedOutbound` → `BuildBlackholeOutboundIR` → C13-F12 `ValidateOutboundCombination` 调用链完整；传入
  `ProtocolBlackhole`、zero transport、semantic None security、empty FinalMask。输出保留 neutral identity 并
  映射显式 `none`/`http` typed response；非法/空 response 与 protocol mismatch 返回零值输出和稳定 typed
  error。既有 Freedom builder 与序列化测试保持通过。
- PM 现场通过 `go test -count=1 ./internal/xraymodel/outbound/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt、full-branch diff check 与
  Worker allowlist check；PR #921 head 精确一致且 mergeable/CLEAN。Reference 记录与 pinned source 一致，
  技术债/blocker none；允许合并原 PR #921。

## Lifecycle closeout

- 唯一产品 PR #921 已以 merge commit `f88bcb5350213ada92b87147ff850e88e3568122` 合入 `main`；Function
  Issue #920 已关闭。final PR head `4d0799ec29c2c66c195683331cdd022fc936b52f`，Worker Ready head
  `d987d2bed8f58551210d111609915833fb2f7fa3`，实现 commit
  `c3af218c5672082d3fdab9e514e1fae6c9f23486`。
- merged-main 上 outbound/full xraymodel tests、xraymodel vet、gofmt 与 baseline diff check 全部通过。
- Worker 最终确认 worktree clean、branch ahead/behind 0/0、无未推送 commit，且验收 head 为 product merge
  ancestor；随后 detach 到产品 merge。正式 Session `01a0522b-1042-7850-b8af-61d283bee53a` 已归档，assigned
  worktree、本地 branch 与远端 product branch 已 clean 回收。
- C13-F11 只交付 Blackhole typed arm/builder 并解除 C11-F04 的该项 direct-callee blocker；未启动
  C13-F06–F10、C11-F04 或其他 Function，未裁决 C13-F06 relay 标识或 C15-F03 冲突。技术债/blocker none。
- PM docs-only lifecycle closeout 由 PR #922 持久化，不属于第二个产品实现分支/PR。
