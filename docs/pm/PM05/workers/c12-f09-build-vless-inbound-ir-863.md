# C12-F09 — BuildVLESSInboundIR

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：实现单 Function `C12-F09 BuildVLESSInboundIR(inbound, clients)`。

目标：接收 PM05 的 resolved inbound 与 clients，先调用/复用 C12-F08
`ValidateInboundCombination`，只接受 VLESS，并输出 PM05-owned typed `InboundIR`。不写最终 Xray JSON alias，
不修改输入，不生成、替换或猜测凭据。

输入/输出与调用接口：保持 caller-shaped、无 import cycle 的最小公开接口。resolved inbound 必须携带
`ir.ResolvedInbound` 的稳定 ID/tag/listen/port/default outbound/policy 引用以及现有 typed
`transport.Config` / `security.SecurityConfig`；clients 使用现有 PM05 `ir.GlobalClient` identity payload 与
resolved client refs。输出在 `inbound` package 定义 typed `InboundIR`，确定性保留上述 inbound 字段，并把
每个 client 映射为稳定 client ID、合法 VLESS UUID、email 与独立 flow；server decryption 与 client flow
不得混为 security 字段。现有 fixture 已使用 client identity JSON `uuid`，现有 protocol config fixture 已使用
`flow`；采用这些 PM05 当前 payload 名称，decryption 使用独立 `decryption` 字段，不接受最终 Xray JSON 的
settings/client alias 作为第二套输入。

调用关系：本函数必须先用 inbound 的 protocol/transport/security 复用 C12-F08 validator；validator 失败即
停止。未来直接调用方为 C11-F04，但本任务只提供 caller-shaped external-package test，不实现或伪装 C11-F04。

失败语义：组合错误、非 VLESS、缺失/非法 UUID、malformed/不符合上述 shape 的 payload 返回 zero
`InboundIR` + typed PM05 error。错误 context 必须包含可用的稳定 `inbound_id`、对应 client 时的
`client_id`、以及精确 `path`，但 message/context/wrapped cause 不得包含 UUID、原始 payload 或其他凭据。
不得返回 partial output、fallback、retry 或 corrected input。空 clients 可按空列表成功；不得凭空创建 client。

确定性：client 输出遵循传入 clients 的稳定顺序，不做无合同排序或去重；同一输入重复调用结果一致。email
来自相同 stable client ID 的 resolved client ref；不得用 name 猜 email。输入及其 nested raw bytes/slices/pointers
保持不变。

允许产品路径：`internal/xraymodel/inbound/**`。仅当 caller/shared output 确有必要且能证明不产生 import cycle
时，允许精确修改 `internal/xraymodel/ir/types.go` 及直接测试；优先把 C12-specific typed output 留在 inbound
package。允许 Worker 文档路径：`docs/pm/PM05/workers/**`。不得修改 PM06、catalog、其他 PM current、
Supervisor current、`go.mod`、C12-F10、C11-F04、C13、C17-F02、compiler、raw patch、identity maps、
C23-F09 或 N05-F01。

最小证明：双 client RAW+REALITY（稳定 ID/UUID/email，decryption/flow 分离）；另一合法组合；WS+REALITY
在 C12-F08 停止；非 VLESS；missing/invalid UUID 与 malformed payload；deterministic；input unchanged；
error no-leak；external-package caller-shaped compile/use 无 import cycle。按需运行 focused test/race/vet/build、
gofmt 与 diff/path check。

错误/行为边界：用现有 shared DomainError contract 声明 PM05 namespaced typed code；不修改 shared error kernel。
UUID 只验证标准文本 UUID，不增加依赖或改 `go.mod`。不新增 registry、通用 schema、compiler orchestration、
fallback、retry 或无需求防御。不得删除业务代码、fallback、兼容、备用或降级逻辑；确需删除必须停止并报告 PM。

GitHub：PM tracking #22；Function Issue #863；唯一 branch
`pm05/c12-f09-build-vless-inbound-ir`；唯一产品 PR 待创建。

文档整理：本文件保存 Worker current、preflight、实现与验证证据；Worker 在 Ready handoff 前更新本文件。
PM 负责 PM05 README、#22、archive/index、PR 合并与 lifecycle 收口。发现 current/code/source 冲突或会改变
业务行为的歧义时停止，向 PM 写明路径、影响与选项，PM 再报 Supervisor，不自行发明。

上下文：严格从 `docs/README.md` 唯一启动链进入 Worker route，只展开本文件、C12-F08/F09 精确
catalog/source、现有 inbound/IR/transport/security API 与直接测试；旧历史只按本任务索引读取。使用创建流程
分配的 cwd/worktree、当前 `capi` 用户自己的 HOME/CODEX_HOME/认证/token 与完全访问；不得进入共享
`/work/xui`、其他 Role worktree。Worker 不列举、读取、恢复、管理或等待 Zcode，候选只报 PM。

## Worker preflight / handoff

- Session：`01a0508a-6167-7a73-ab91-649a9a2bb776`（正式独立 Worker，`gpt-5.6-luna` / reasoning
  `max`）。
- 用户/环境：`capi`，uid/gid `1002/0`，HOME `/home/capi`，CODEX_HOME `/home/capi/.codex`；
  danger-full-access、approval never、sudo root capability 与 GitHub auth/repo token 可用性已验证。
- cwd/worktree：`/home/capi/.codex/worktrees/7471/xui`；不得进入共享 `/work/xui` 或其他 Role worktree。
- baseline：`origin/main@de6dfd7f0eed95b7654ed845f6a7f3a8e637b242`；preflight head
  `bb18606abebe23a2705b1a1e846900233a56e860`；相对远端唯一 branch ahead/behind `0/0`，clean。
- GitHub：#22/#863 OPEN；无普通 C12-F09 PR。创建流程初始为 detached HEAD；PM 已明确授权同一 Worker
  fetch 后附着到唯一 `pm05/c12-f09-build-vless-inbound-ir`，不得创建第二 branch/Worker。
- PM 授权：上述 preflight 通过；附着唯一 branch并确认包含本记录后开始实现。

## 实现与 Ready 证据

- 产品实现仅新增 `internal/xraymodel/inbound/vless.go`：`ResolvedInbound` 把既有
  `ir.ResolvedInbound` 与 typed transport/security 组合；`InboundIR`/`ClientIR` 保持 PM05 typed 语义。
- `BuildVLESSInboundIR` 先调用 C12-F08；组合失败或非 VLESS 停止并返回 zero output。合法路径严格读取
  protocol `decryption`/`flow` 与 client identity `uuid`，按传入 client 顺序映射 stable ID、UUID、ref email
  和 flow；不修改输入、不生成凭据、不输出最终 settings/client JSON alias。
- typed error code 为 `xray.inbound.vless_invalid`；context 仅含可用的 `inbound_id`、`client_id`、`path` 或
  validator code，不包含 UUID、原始 payload 或其他凭据。
- 直接测试与 external-package caller-shaped 测试覆盖冻结矩阵；Worker focused test/race/vet/build、gofmt、
  diff check 均通过。
- 唯一产品 PR：[#864](https://github.com/wcyws/xui/pull/864)，关联 `Closes #863`、`Refs #22`；Worker Ready
  head `66762a5dee11b1bd551b7f98cb405fb30f47812f`，branch clean、ahead/behind `0/0`。

## PM fixed-head acceptance

- PM 在 exact Worker Ready head `66762a5dee11b1bd551b7f98cb405fb30f47812f` 核对：相对 `origin/main`
  仅修改 PM05-owned docs、`internal/xraymodel/inbound/**`，未使用共享 `ir/types.go` 例外，未扩张排除范围。
- 调用链为 `BuildVLESSInboundIR` → `ValidateInboundCombination`；失败均返回 zero `InboundIR` + typed error，
  合法路径完整保留 inbound identity/references 与 typed transport/security，clients 与 decryption/flow 数据闭环。
- PM 现场复跑 focused package tests、inbound race/vet/build、gofmt、diff check 全部通过；external-package test
  证明 caller-shaped 使用且无 import cycle。PR #864 为 CLEAN/MERGEABLE。
- 未删除业务代码、fallback、兼容、备用或降级逻辑。允许合并原 PR。

## Lifecycle closeout

- 产品 PR #864 已以 merge commit `3db5c63ac1949b0f438281f80d70b354c37389ea` 合入 `main`；Function
  Issue #863 已关闭。final PR head 为 `0276b82dd79e6611538f9ecae08f2ca62a88a56d`；实现 commit 为
  `c2620d40e0c1089f7300e072799b809de762a346`。
- merged-main 上 focused inbound/IR/transport/security tests、inbound race/vet/build、gofmt 与 diff check
  均通过。
- Worker Session `01a0508a-6167-7a73-ab91-649a9a2bb776` 已归档。Worker 最终确认 assigned worktree clean、
  无未推送 commit；PM 已回收 `/home/capi/.codex/worktrees/7471/xui`、本地 branch，远端产品 branch 已删除。
- C12-F09 只提供 typed VLESS inbound builder；未启动 C12-F10、C11-F04、C13、C17-F02、C23-F09、
  N05-F01 或下一 Function。

## Implementation evidence

- `internal/xraymodel/inbound/vless.go` 新增 PM05-owned `ResolvedInbound` 输入聚合，嵌入现有
  `ir.ResolvedInbound` 并独立携带 typed `transport.Config` / `security.SecurityConfig`；新增 typed
  `InboundIR` 与 `ClientIR`，不引入最终 Xray JSON alias。
- `BuildVLESSInboundIR` 首先调用现有 C12-F08 validator；合法 Hysteria2 组合随后按 C12-F09 合同拒绝，只有
  VLESS 进入 payload/client 映射。稳定 inbound ID/tag/listen/port/default outbound/resolved outbound/policy
  refs、typed transport/security、独立 `decryption`、按传入顺序的 client ID/UUID/email/flow 均保留。
- protocol payload 只读取当前 PM05 shape 的 `decryption` / `flow`；client identity 只读取严格 JSON shape 的
  `uuid` 并验证标准文本 UUID。email 只来自匹配 stable client ID 的 `ir.ClientRef.Email`，不从 name 猜测。
- 所有组合、非 VLESS、malformed payload、missing/invalid UUID、invalid client ID 错误均返回 zero output 与
  PM05 namespaced `DomainError`；context 仅包含可用的 `inbound_id`、对应 `client_id`、精确 `path` 和稳定
  validator code，不包装解析错误或泄漏 UUID/raw payload/credentials。输入及 nested raw bytes/slices/pointers
  保持不变；不生成、替换、排序、去重、fallback 或 retry。
- 实现 commit：`c2620d40e0c1089f7300e072799b809de762a346`；仅修改
  `internal/xraymodel/inbound/**`，未修改 `ir/types.go`、`go.mod` 或任何越界路径。

## Verification evidence

- `go test -count=1 ./internal/xraymodel/inbound ./internal/xraymodel/ir ./internal/xraymodel/transport ./internal/xraymodel/security`：通过。
- `go test -race ./internal/xraymodel/inbound`：通过。
- `go vet ./internal/xraymodel/inbound`、`go build ./internal/xraymodel/inbound`：通过。
- `gofmt -l internal/xraymodel/inbound`、`git diff --check`：无输出。
- direct + external-package caller-shaped tests 覆盖双 client RAW+REALITY、另一合法组合、WS+REALITY validator
  stop、合法组合后的 non-VLESS stop、missing/invalid UUID、malformed identity/protocol payload、determinism、
  input unchanged、zero output、typed error context 与 no-leak；external test 未产生 import cycle。

## Ready handoff

- 产品 PR：[#864](https://github.com/wcyws/xui/pull/864)，base `main`，head
  `pm05/c12-f09-build-vless-inbound-ir`；正文已关联 `Closes #863`、`Refs #22`。
- 当前唯一 branch 已推送；PR 创建时 product head 为 `c2620d40e0c1089f7300e072799b809de762a346`。
- 风险：无已知功能风险；payload/identity shape 采用 task 冻结的 PM05 当前字段，拒绝最终 Xray settings/client
  alias；未修改任何 shared error kernel、compiler、identity map 或其他 Function。
- Worker Ready：等待 PM fixed-head review/acceptance；不合并、不关闭 Issue、不归档自己、不启动其他 Function。
