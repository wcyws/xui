# C13-F11 Worker — BuildBlackholeOutboundIR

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
只展开本任务点名历史：`docs/archive/2026-08-30_PM05_PRE_C13_F11.md`、
`docs/pm/PM05/workers/c13-f12-validate-outbound-combination-910.md` 和
`docs/pm/PM05/workers/c13-f05-build-freedom-outbound-ir-915.md`。不得递归读取全部文档。Zcode 未启用，禁止
列举、读取、恢复或管理任何 Zcode 对象。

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
