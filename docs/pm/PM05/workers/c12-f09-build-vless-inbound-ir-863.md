# C12-F09 — BuildVLESSInboundIR

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

接口：`BuildVLESSInboundIR(ResolvedInbound, []ir.GlobalClient) (InboundIR, error)`。空 clients 返回空列表，不创建身份；client顺序遵循输入，稳定统计身份由compiler另行接收，不能用此处Email替代。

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

## PM fixed-head acceptance

- PM 在 exact Worker Ready head `66762a5dee11b1bd551b7f98cb405fb30f47812f` 核对：相对 `origin/main`
  仅修改 PM05-owned docs、`internal/xraymodel/inbound/**`，未使用共享 `ir/types.go` 例外，未扩张排除范围。
- 调用链为 `BuildVLESSInboundIR` → `ValidateInboundCombination`；失败均返回 zero `InboundIR` + typed error，
  合法路径完整保留 inbound identity/references 与 typed transport/security，clients 与 decryption/flow 数据闭环。
- PM 现场复跑 focused package tests、inbound race/vet/build、gofmt、diff check 全部通过；external-package test
  证明 caller-shaped 使用且无 import cycle。
- 未删除业务代码、fallback、兼容、备用或降级逻辑。

## Lifecycle closeout

- 产品 PR #864 已以 merge commit `3db5c63ac1949b0f438281f80d70b354c37389ea` 合入 `main`；Function
  Issue #863 已关闭。final PR head 为 `0276b82dd79e6611538f9ecae08f2ca62a88a56d`；实现 commit 为
  `c2620d40e0c1089f7300e072799b809de762a346`。
- merged-main 上 focused inbound/IR/transport/security tests、inbound race/vet/build、gofmt 与 diff check
  均通过。
