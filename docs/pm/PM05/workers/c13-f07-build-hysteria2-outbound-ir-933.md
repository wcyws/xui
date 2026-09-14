# C13-F07 — BuildHysteria2OutboundIR

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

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
  C13-F12 或其他 Function。C11-F04 已实现并调用本 builder。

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
  `git diff --check`；PR #934 head 精确一致。Reference 记录与 pinned source 一致，技术债/blocker none。

## Lifecycle closeout

- 唯一产品 PR #934 已以 merge commit `23f15a3bcda4043fa7881744d93c5e6a1ccf28ba` 合入 `main`；Function
  Issue #933 已关闭。final PR head `80f38ae04ea571074ef5279b7e161dcef0277f87`，Worker Ready head
  `84a711f5db9868f56124f3add0e24c94b195711b`，实现 commit
  `a733fd244bf06b5b674e95cec723fdd307b8fc0d`。
- merged-main 上 outbound/full xraymodel tests、xraymodel vet、gofmt 与 baseline diff check 全部通过。
