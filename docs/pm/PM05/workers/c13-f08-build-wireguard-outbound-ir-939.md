# PM05 Worker — C13-F08 BuildWireGuardOutboundIR

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：C13-F08 `BuildWireGuardOutboundIR(outbound)`。

目标：把 resolved WireGuard/WARP outbound 映射为 PM05-owned typed neutral `OutboundIR`。依据 pinned
Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 冻结本任务要求的 private key、addresses、
peers（endpoint/public key/pre-shared key）、reserved bytes、interface、MTU、workers；不实现 WARP 账户向导。

包含的 Function IDs：仅 C13-F08。

输入/输出与调用接口：输入为扩展现有 `ResolvedOutbound` 的 typed WireGuard arm；输出为扩展现有
`OutboundIR` 的 typed WireGuard arm。必须先真实调用 C13-F12 `ValidateOutboundCombination`；future direct
caller 是 C11-F04 `BuildNodeIR`，本轮不启动 caller。保持 neutral ID/tag/protocol/send-through/dependency
identity、确定性和输入不变。

主要代码路径：`internal/xraymodel/outbound/**`。

允许修改的代码路径：仅 `internal/xraymodel/outbound/**`。

允许修改的文档路径：仅本文件。PM README、tracking、archive/index 和 GitHub lifecycle 由 PM 完成。

错误行为：validator failure、protocol mismatch 或明确字段错误均返回 zero `OutboundIR` 与 typed no-leak
domain error；不得产生 partial output、fallback 或 retry。按现有 outbound builder 风格做证明本合同所需的
最小字段校验，不引入通用 schema 或无需求抽象。

Reference：manifest `docs/catalog/reference_manifest.yaml` 的 Xray-core 条目；精确读取 pinned checkout 的
`infra/conf/wireguard.go` 及其直接 WireGuard config 类型。记录实际 commit、查看文件、采用与拒绝内容。

最小 DoD：完整合法映射；reserved/interface；协议不匹配；validator failure；exported caller-shaped seam；
确定性与输入不变。运行 focused outbound tests、`go test ./internal/xraymodel/...`、
`go vet ./internal/xraymodel/...`、gofmt 与相对 baseline 的 allowlist/diff 检查。

修改链路、调用关系与数据流闭环：resolved WireGuard arm → C13-F12 validator → typed WireGuard arm in
`OutboundIR`；所有失败停止并返回零输出；不连接 renderer/compiler。

GitHub：PM tracking #22；Function Issue #939；唯一实现 branch
`pm05/c13-f08-build-wireguard-outbound-ir`；唯一产品 PR 由本 Worker 创建并关联 #939/#22，PM review、返修、
验收和合并。

不在本任务处理：C13-F06 relay、C13-F09/F10、C11-F04、C15-F03 allowInsecure/removed-feature、renderer、
compiler、WARP 账户生成/导入；不得删除或裁决任何 fallback、备用、降级或兼容业务逻辑。

文档整理：Ready 前把实现、commit、实际路径、Reference、验证与遗留更新到本文件；去重并修正过时 current。
若发现需修改 PM README 或 archive index，给 PM 精确位置、影响与建议，不越权修改。

上下文规则：严格从 `docs/README.md` 唯一启动链开始；读取 USER_REQUIREMENTS、USER_DIALOGUE 索引、archive
索引、Worker route（本文件）、本文件、PRODUCT/DELIVERY/GITHUB、active catalog/call edges、C13-F12/C13-F07
精确任务历史与上述 Reference；不得递归通读 docs、全部 PM、全部 catalog 或历史。Worker 不读取、列举、
恢复、管理或等待 Zcode，候选只报 PM。

环境与冲突上报：只使用当前 Linux 用户 capi 自己的 HOME/CODEX_HOME/认证/token 和 sudo/root 级权限；只在
创建流程分配的独立 cwd/worktree 工作，不进入或清理 `/work/xui`、PM/Supervisor/Reviewer/其他 Role
worktree。启动先 fresh 核验 Session/Role、`gpt-5.6-luna`/reasoning `max`、uid/HOME/CODEX_HOME、完全访问、
cwd/worktree、GitHub token、origin/main、#22/#939、唯一 branch/PR 与 Active Role；baseline 是创建时 fresh
main/branch head。合同、文档或路径冲突立即停止并报 PM，不自行猜测。仅 token/credits/usage 不可用时保留
Session/branch/worktree，等待 PM 恢复；不记项目 blocker、不归档、不替换、不跨用户。

## Worker preflight / resumed execution

- 2026-08-30 fresh startup was accepted by PM05. The exact Worker Session is
  `01a05285-403d-7f43-9421-4f113e0a7071`; Role is the sole C13-F08 Worker;
  model/reasoning is `gpt-5.6-luna` / `max`.
- The current Linux user is `capi` (`uid=1002`, `gid=0`, groups include
  `root`/`sudo`), using `HOME=/home/capi`, `CODEX_HOME=/home/capi/.codex`, its
  own configuration/authentication/token, and fully accessible filesystem with
  approval policy `never`; Linux user was not switched to `root`.
- Assigned cwd/worktree is `/home/capi/.codex/worktrees/91bb/xui`. The Worker
  uses only this worktree and did not enter or clean `/work/xui` or another
  Role worktree.
- The fresh task branch is
  `pm05/c13-f08-build-wireguard-outbound-ir`, tracking the same remote branch.
  PM-authorized resumed HEAD is `7597c371c11761ab00d19e9c76ea3c8d812a5528`;
  `origin/main` is `dbef4b48724181c0f0ac44d2d2c67ee9b11adc41`. Function Issue
  #939 and PM tracking #22 are OPEN; no duplicate product PR existed at
  resume.
- PM05 resolved the pinned-source surface discrepancy: `Interface string` and
  `Workers int32` are PM05-owned neutral fields. `Interface` is an opaque
  selector/hint and is not `noKernelTun` or the runtime tun name; `Workers` is
  a neutral tuning hint, with `0` unset and negative values invalid. This
  builder maps both without claiming pinned-renderer support.

## Implementation

- Implementation commit: `dcec07c3f722370d47c9b3fa1b3925604420e6b7`
  (`feat(pm05): build wireguard outbound ir`).
- Added the typed `WireGuardConfig` arm to `ResolvedOutbound` and `OutboundIR`
  and implemented `BuildWireGuardOutboundIR` in
  `internal/xraymodel/outbound/wireguard.go`.
- The builder first calls C13-F12 with the input protocol, zero transport,
  `KindNone` security, and an empty FinalMask. Unknown protocols stop at that
  validator failure; valid standalone non-WireGuard protocols then stop at the
  explicit protocol mismatch.
- The accepted neutral surface is exactly `PrivateKey`, `Addresses`, typed
  `Peers` (`Endpoint`, `PublicKey`, `PreSharedKey`), `Reserved`, `Interface`,
  `MTU`, and `Workers`. It checks only the task boundaries: required/nonblank
  key/address/peer fields, no edge whitespace on addresses and required peer
  text, optional nonblank pre-shared key, nil/empty-or-three reserved bytes,
  and non-negative MTU/Workers. Key decoding, normalization, network probing,
  WARP account generation, and renderer behavior are not implemented.
- Address, peer, and reserved slices are copied before returning the typed arm;
  neutral identity (`ID`, `Tag`, `Protocol`, `SendThrough`, and
  `DependencyOutboundID`) is preserved. All failures return zero `OutboundIR`
  and a typed `xray.outbound.wireguard_invalid` error with only safe path/code
  context.
- Focused tests are in `internal/xraymodel/outbound/wireguard_test.go` and
  `wireguard_external_test.go`; the latter proves the exported future-caller
  shape without starting C11-F04.

## Reference evidence

- Manifest entry `docs/catalog/reference_manifest.yaml` pins Xray-core
  `v26.7.28` at
  `5ca6f4b7d4dc20a881d4330e498892697627ec0c`; the current detached checkout in
  this assigned worktree was verified at that exact commit.
- Direct files read: `infra/conf/wireguard.go` and
  `proxy/wireguard/config.proto`. The current source provides the SecretKey,
  Address, peer Endpoint/PublicKey/PreSharedKey, MTU, and Reserved surfaces;
  it validates Reserved as empty or exactly three bytes. The builder adopts
  those field meanings as neutral concepts while exposing the user-frozen
  `PrivateKey`/`Addresses` names.
- Historical worker evidence read from `e18b52a` and `8626311^`:
  `WireGuardConfig.NumWorkers` existed as the historical `json:"workers"`
  int/int32 surface; commit `8626311` removed it from the pinned current
  config. The neutral `Workers int32` field is therefore retained only by the
  explicit current PM05 contract, with no claim that the pinned renderer
  consumes it.
- `Interface` is neutral-only because neither the pinned config nor proto has
  that field. The runtime `CalculateInterfaceName`/tun helper and
  `NoKernelTun` were explicitly rejected as mappings. Also rejected are Xray
  key decoding/normalization, `AllowedIPs`, `KeepAlive`, `DomainStrategy`,
  and all renderer/schema behavior. Renderer consumer reconciliation is a
  handoff limitation, not a blocker or tech-debt Issue for this Function.

## Verification

- `go test -count=1 ./internal/xraymodel/outbound/...`: PASS.
- `go test -count=1 ./internal/xraymodel/...`: PASS for advanced, compiler,
  inbound, ir, outbound, security, and transport packages.
- `go vet ./internal/xraymodel/...`: PASS (no output, exit 0).
- `test -z "$(gofmt -l internal/xraymodel/outbound)"`: PASS.
- `git diff --check`: PASS; staged product diff check also passed.
- Product allowlist at implementation commit contains only
  `internal/xraymodel/outbound/freedom.go`, `wireguard.go`,
  `wireguard_test.go`, and `wireguard_external_test.go`; no PM06/shared IR,
  renderer/compiler, caller, fallback, downgrade, or compatibility logic was
  changed.

## Handoff data flow and document follow-up

`ResolvedOutbound` WireGuard arm → C13-F12 `ValidateOutboundCombination` →
field-boundary checks → copied typed WireGuard arm in `OutboundIR` → future
compiler. Every failure stops before output construction; C11-F04 remains a
future caller and was not started.

Technical debt: none. Blocker: none after PM05's explicit neutral-field
裁决. PM-owned README, tracking #22, Issue/PR metadata and archive/index were
completed during lifecycle closeout. The archive index entry remains the
historical pointer for the pre-C13-F08 snapshot.

## Ready handoff

- Function: C13-F08 `BuildWireGuardOutboundIR(outbound)`; PM tracking #22;
  Function Issue #939; unique product PR #940:
  https://github.com/wcyws/xui/pull/940.
- Unique branch:
  `pm05/c13-f08-build-wireguard-outbound-ir`; implementation commit is
  `dcec07c3f722370d47c9b3fa1b3925604420e6b7`; exact pushed Ready evidence
  head before the PR-link-only document commit is
  `a2f9e50c76699145274948b8853981bfd1a86410`.
- Actual modified paths are only `internal/xraymodel/outbound/freedom.go`,
  `internal/xraymodel/outbound/wireguard.go`,
  `internal/xraymodel/outbound/wireguard_test.go`,
  `internal/xraymodel/outbound/wireguard_external_test.go`, and this task
  document. The ignored pinned Reference checkout is not product output.
- The PR records the minimum focused/full tests, vet, gofmt, allowlist/diff
  evidence, pinned Reference and historical workers evidence. PM review,
  acceptance, merge, Issue closure, branch/worktree cleanup and Session
  lifecycle remain with PM05; this Worker has not performed them.

## Lifecycle closeout

- PM05 accepted product head `ba5856cb81f4fb27e571f94e25602dcc7a0cd2ae` without product-code rework.
  Unique PR #940 merged as `29fd4c3fb3e2f87b7b6081a9ed870519707265e4`; Function Issue #939 is CLOSED.
- PM-owned README, tracking #22, Issue/PR metadata and archive/index were synchronized. Worker Session
  `01a05285-403d-7f43-9421-4f113e0a7071` is archived; its clean assigned worktree and local/remote product branch
  were recovered.
- C13-F08 is complete with no blocker or technical debt. Future C11-F04 remains blocked on C13-F06/F09/F10, and a
  future renderer must explicitly consume or adjudicate neutral-only Interface/Workers; neither consumer is started here.
