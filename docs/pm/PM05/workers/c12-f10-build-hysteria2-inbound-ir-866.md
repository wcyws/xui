# C12-F10 — BuildHysteria2InboundIR

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：实现单 Function `C12-F10 BuildHysteria2InboundIR(inbound, clients)`。

目标：接收 PM05 resolved Hysteria2 inbound 与 clients，先调用 C12-F08 `ValidateInboundCombination`，仅接受
Hysteria2，并复用 C12-F09 已建立的 PM05-owned typed `InboundIR` seam。输出保留稳定 inbound
ID/tag/listen/port/default outbound/resolved outbound/traffic policy reference 与 typed transport/security；按传入
顺序确定性映射 stable client ID 与合法 Hysteria2 auth identity。不生成、替换或猜测 credential，不写最终
Xray JSON alias，不修改输入。

输入/输出与接口：复用 `inbound.ResolvedInbound`、`inbound.InboundIR`、`inbound.ClientIR` 与
`ir.GlobalClient`。现有 PM05 `GlobalClient.Identity` 注释已明确其承载 Hysteria2 password，PM04 caller-owned
client 字段为 `HY2Auth`；因此本 Function 冻结 identity payload 为严格对象 `{"hy2_auth":"<non-empty trimmed
auth>"}`，不用最终 Xray `auth` alias。protocol payload 冻结为严格对象 `{"version":2}`，输出在既有 typed
seam 最小增加 `InboundIR.Hysteria2Version int` 与 `ClientIR.Hysteria2Auth string`；不得增加最终 Xray
`settings/users/auth` 结构或把 auth 塞入 VLESS `UUID`。合法组合只接受 Hysteria transport + TLS security。

失败语义：组合错误、非 HY2、malformed payload、缺失/非法 auth identity 返回 zero `InboundIR` + typed
PM05 error。context 只含稳定 `inbound_id`、对应 `client_id`、精确 field path/code，不得泄漏 credential 或 raw
payload。无 partial、fallback、retry 或 corrected input。

调用关系：`BuildHysteria2InboundIR` → C12-F08 `ValidateInboundCombination`；未来 caller 是 C11-F04，但本任务
只用 external-package caller-shaped test 证明无 import cycle，不实现或伪装 C11-F04。

允许产品路径：`internal/xraymodel/inbound/**`。只有确需共享 caller/output 且证明无 import cycle 时才可最小修改
`internal/xraymodel/ir/types.go` 及直接测试；优先复用 F09 seam。允许 Worker 文档路径仅
`docs/pm/PM05/workers/**`。不得修改 PM README、archive/index、catalog、其他 PM current、Supervisor current、
`go.mod`、C11-F04、C17-F02、C13、compiler、最终 JSON alias、identity maps、C23-F09、N05-F01 或其他 Function。

最小验证：合法多 client HY2；validator failure；合法组合后的 non-HY2 stop；malformed protocol payload；
missing/invalid auth identity；deterministic；input unchanged；zero output + typed no-leak error；caller-shaped external
use/no import cycle。按需运行 focused test、race、vet、build、gofmt 与 diff/path check。

边界：不新增 registry、通用 schema、credential generator、fallback/retry、无需求防御或共享 error kernel 变更。
不得删除业务代码、fallback、兼容、备用或降级逻辑；如发现必须删除或合同冲突，停止并向 PM 报告精确路径、
影响和选项，不自行决定。

GitHub：PM tracking #22；唯一 Function Issue #866；唯一 branch
`pm05/c12-f10-build-hysteria2-inbound-ir`；唯一产品 PR 待创建。

文档整理：本文件保存 Worker current、preflight、实现、验证与 Ready 证据；Worker 在 Ready handoff 前更新。
PM 负责 PM05 README、#22、archive/index、PR 合并与 lifecycle 收口。

上下文：严格从 `docs/README.md` 唯一启动链进入 Worker route，只展开本文件、C12-F08/F09/F10 精确合同、
直接相关现有代码/测试；历史只按索引精确读取。使用创建流程分配的独立 cwd/worktree、当前 `capi` 用户自己的
HOME/CODEX_HOME/认证/token 与完全访问；不得进入共享或其他 Role worktree。禁止列举、读取、恢复或管理
Zcode 对象。

## Worker preflight / handoff

- 唯一正式 Worker Session：`01a0509c-702b-7da3-81d8-fbc152d6aeb4`（`gpt-5.6-luna` / reasoning
  `max`），assigned worktree `/home/capi/.codex/worktrees/4b14/xui`。
- 用户/环境：`capi`，uid/gid `1002/0`，HOME `/home/capi`，CODEX_HOME `/home/capi/.codex`；
  danger-full-access、approval never、`sudo -n id -u = 0`，GitHub account/token/repo scope 可用且 token 未输出。
- Git：Worker preflight HEAD `3a2170e364237dd94b1f185df630f89e7442a33b`，baseline
  `origin/main@2f2fc1ce63ab76bec78e3ac2285773994adbe106`，相对 `origin/main...HEAD=0/1`，worktree clean；
  初始 detached。唯一 local/remote branch `pm05/c12-f10-build-hysteria2-inbound-ir` 指向同一 preflight head，
  tracking target 为 `origin/pm05/c12-f10-build-hysteria2-inbound-ir`。
- GitHub：#22/#866 OPEN；精确 branch/Function 查询无普通产品 PR。task SHA-256
  `c579f5cf2745e0de5bd3a15b1a39302bbf41d0bb4a31b7c2ac2cd5fe0cd3d30b`（本次合同回写前）。
- materialization pending 期间产生的两个重复 Session 已由 PM 立即停止并归档；二者未修改、未创建 branch/PR、
  未实现，worktree clean 且已回收。它们不计为 Active Worker。
- PM seam 裁决：基于现有 `ir.GlobalClient.Identity` 注释、PM04 `HY2Auth` typed caller field 与 source
  `version=2/users/auth` 行为，采用上述 `hy2_auth` 输入与 `Hysteria2Version`/`Hysteria2Auth` typed output；不把
  final JSON alias 当 typed seam。Worker须先附着唯一 branch、fast-forward 到 PM 授权 head，再开始实现。

## Implementation evidence

- 已附着唯一 branch `pm05/c12-f10-build-hysteria2-inbound-ir`，fast-forward 到授权 head
  `329cf0d60f60d115d5c2693e5beab1b461a66aee`；实现仅修改 `internal/xraymodel/inbound/**` 与本任务文件。
- 新增 `BuildHysteria2InboundIR`：首先调用 C12-F08 validator；只接受 Hysteria2 + Hysteria transport + TLS，严格解析
  protocol payload `{"version":2}` 与 client identity `{"hy2_auth":"<non-empty trimmed auth>"}`。
- 复用 F09 typed seam，最小增加 `InboundIR.Hysteria2Version` 与 `ClientIR.Hysteria2Auth`；保留稳定 inbound 字段、typed
  transport/security、按传入顺序的 client ID/email/auth，不写最终 Xray JSON alias，不把 auth 写入 UUID。
- 组合错误、non-HY2、malformed payload、missing/invalid auth/client ID 均返回 zero `InboundIR` + namespaced typed
  error；context 只含稳定 ID、精确 path/code/client ID，不泄漏 credential/raw payload。输入不变，无 partial/fallback/retry。
- 新增 direct tests 与 external-package caller-shaped test，覆盖合法多 client、validator/non-HY2 stop、严格 payload/auth、
  deterministic、input unchanged、zero output、typed no-leak error 与无 import cycle。

## Verification evidence

- `go test -count=1 ./internal/xraymodel/inbound ./internal/xraymodel/ir ./internal/xraymodel/transport ./internal/xraymodel/security`：通过。
- `go test -race ./internal/xraymodel/inbound`：通过。
- `go vet ./internal/xraymodel/inbound`、`go build ./internal/xraymodel/inbound`：通过。
- `test -z "$(gofmt -l internal/xraymodel/inbound)"`、`git diff --check`：通过。
- 未修改 `internal/xraymodel/ir/types.go`、`go.mod`、shared error kernel、PM README、archive/index 或其他 Function。

## Ready handoff

- 产品 PR：[#867](https://github.com/wcyws/xui/pull/867)，base `main`，head
  `pm05/c12-f10-build-hysteria2-inbound-ir`；正文已关联 `Closes #866`、`Refs #22`，当前 OPEN，未合并、未关闭
  Issue。
- 实现 commit：`da580830afa3353e69424a23738a728c24c12e70`；Ready task-evidence commit 将在本段落提交后成为最新
  branch head，并继续推送到同一 PR branch。
- 当前无已知功能遗留项；实现未修改 shared `ir/types.go`、shared error kernel、`go.mod`、compiler、最终 JSON
  alias、identity maps 或其他 Function。

## PM fixed-head repair

- 按 PM fixed-head review 修复 `parseHysteria2Identity`：只接受非空且已满足
  `strings.TrimSpace(auth) == auth` 的 exact auth，拒绝 padded/whitespace-only auth，不再改写 credential。
- 合法多 client fixture 已改为 exact auth；新增 padded auth 与空 `clients[0].id` 的 zero-output、精确 path、no-leak 回归。
- PM review 同步完成文档 hygiene；产品实现仍只在 `internal/xraymodel/inbound/**`。
- 修复后 focused tests、inbound race、vet、build、gofmt 与 `git diff --check` 全部通过；继续使用 PR #867、同一 branch，
  不合并、不关闭 Issue。

## PM fixed-head acceptance

- PM 在 exact repaired Ready head `2ce620b7972d246c9e66a2c01406d15c7bbdd93f` 核对完整 diff/allowlist：产品
  仅修改 `internal/xraymodel/inbound/**`，文档仅 PM05 Worker task、PM README 与 PM-owned archive/index；未使用
  shared `ir/types.go` 例外，未修改 `go.mod`、shared error kernel、其他 PM 或其他 Function。
- 调用链为 `BuildHysteria2InboundIR` → C12-F08 `ValidateInboundCombination`；合法路径严格映射 version=2、
  stable inbound identity/references、typed Hysteria transport/TLS security 与按输入顺序的 stable client
  ID/email/exact HY2 auth。VLESS UUID/flow/decryption 与 HY2 version/auth 保持独立 typed 字段。
- 组合、non-HY2、protocol payload、auth 与 client ID 错误均返回 zero `InboundIR` + typed error；context 只有
  stable inbound/client ID、path/validation code，不含 raw payload/credential。padded credential 被拒绝且不改写。
- PM 现场复跑 focused inbound/IR/transport/security tests、inbound race/vet/build、gofmt 与 diff check 全部通过；
  external caller-shaped test 证明无 import cycle。未删除业务、fallback、兼容、备用或降级逻辑。允许合并原 PR。

## Lifecycle closeout

- 唯一产品 PR #867 已以 merge commit `f90e8b5406c3438eae512fbe13b5dca5d020b552` 合入 `main`；Function
  Issue #866 已关闭。final PR head `10989b950484ba450df25c454e67e829ea1c5807`；实现 commit
  `da580830afa3353e69424a23738a728c24c12e70`；repaired Ready head
  `2ce620b7972d246c9e66a2c01406d15c7bbdd93f`。
- merged-main 上 focused inbound/IR/transport/security tests、inbound race/vet/build、gofmt 与 baseline diff check
  全部通过。
- Worker 最终确认 assigned worktree clean 且无未推送 Worker commit；Session
  `01a0509c-702b-7da3-81d8-fbc152d6aeb4` 已归档，assigned worktree、本地 branch 与远端产品 branch 已 clean
  回收。
- C12-F10 完成只解除 C11-F04 的 HY2 inbound builder blocker；未启动 C11-F04、C17-F02、C13、C23-F09、
  N05-F01 或下一 Function。
