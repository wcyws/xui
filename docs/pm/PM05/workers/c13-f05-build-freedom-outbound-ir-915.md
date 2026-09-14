# C13-F05 — BuildFreedomOutboundIR

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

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

## Supervisor 裁决

- 选择语义 None：C13-F05 调用 C13-F12 时显式传
  `security.SecurityConfig{Kind: security.KindNone}`；这表示未启用/无 security 配置，不要求 Go 字面零值。
- `transport.Config{}` 与 `advanced.FinalMaskConfig{}` 仍保持字面零值。
- 不修改 C13-F12 已交付 validator，不扩大其他 standalone protocol 行为。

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
- 数据流：C11-F04 → `BuildFreedomOutboundIR` → C13-F12 `ValidateOutboundCombination`。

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
  技术债 none，blocker none。

## Lifecycle closeout

- 唯一产品 PR #916 已以 merge commit `5c9db6f247663cd3fbdf3d6d8f2d89055f47efe5` 合入 `main`；Function
  Issue #915 已关闭。final PR head `85eeed13d5cd480fab74cd019c79b53a2ea2f36f`，Worker final Ready head
  `a7a0c342b9640de6e298f0f3c95860d9527a592c`，实现 commit
  `1141a56780a0b6341a57c298aac2a76b1455fe7f`。
- merged-main 上 outbound/full xraymodel tests、xraymodel vet、gofmt 与 baseline diff check 全部通过。
