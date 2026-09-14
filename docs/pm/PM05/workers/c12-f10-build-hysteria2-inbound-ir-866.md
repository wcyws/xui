# C12-F10 — BuildHysteria2InboundIR

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

接口：`BuildHysteria2InboundIR(ResolvedInbound, []ir.GlobalClient) (InboundIR, error)`。

## Implementation evidence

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

## PM fixed-head repair

- 按 PM fixed-head review 修复 `parseHysteria2Identity`：只接受非空且已满足
  `strings.TrimSpace(auth) == auth` 的 exact auth，拒绝 padded/whitespace-only auth，不再改写 credential。
- 合法多 client fixture 已改为 exact auth；新增 padded auth 与空 `clients[0].id` 的 zero-output、精确 path、no-leak 回归。
- PM review 同步完成文档 hygiene；产品实现仍只在 `internal/xraymodel/inbound/**`。
- 修复后 focused tests、inbound race、vet、build、gofmt 与 `git diff --check` 全部通过。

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
  external caller-shaped test 证明无 import cycle。未删除业务、fallback、兼容、备用或降级逻辑。

## Lifecycle closeout

- 唯一产品 PR #867 已以 merge commit `f90e8b5406c3438eae512fbe13b5dca5d020b552` 合入 `main`；Function
  Issue #866 已关闭。final PR head `10989b950484ba450df25c454e67e829ea1c5807`；实现 commit
  `da580830afa3353e69424a23738a728c24c12e70`；repaired Ready head
  `2ce620b7972d246c9e66a2c01406d15c7bbdd93f`。
- merged-main 上 focused inbound/IR/transport/security tests、inbound race/vet/build、gofmt 与 baseline diff check
  全部通过。
