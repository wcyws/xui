# C13-F12 — ValidateOutboundCombination

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

接口：`ValidateOutboundCombination(Config) ir.ValidationReport`。

## Implementation

- 2026-08-30：新增 `internal/xraymodel/outbound/outbound.go` 与
  `internal/xraymodel/outbound/outbound_test.go`。`outbound.Config` 直接引用
  `ir.ProtocolKind`、`transport.Config`、`security.SecurityConfig`、`advanced.FinalMaskConfig`；
  `ValidateOutboundCombination` 只读取这些值并返回现有 `ir.ValidationReport`。
- 冻结矩阵已实现：VLESS 接受 RAW/XHTTP/WebSocket/gRPC 与 None/TLS/REALITY，单独拒绝
  WebSocket+REALITY；Hysteria2 只接受 Hysteria+TLS；Freedom/WireGuard/SOCKS5/HTTP/Blackhole
  只接受零值 transport、`security.KindNone` 和空 FinalMask。VLESS/Hysteria2 的 FinalMask 只做
  组合层放行，不读取 nested mask/QUIC 值；standalone 的 FinalMask 仅以 TCP/UDP 长度和
  `QuicParams != nil` 判定，non-nil empty slice 仍为空。
- 稳定 codes 与 UI paths：`outbound.protocol_unsupported` → `protocol`；
  `outbound.transport_unsupported` → `transport.kind`；`outbound.security_unsupported` →
  `security.kind`；`outbound.transport_security_incompatible` → `transport.kind`；
  `outbound.final_mask_unsupported` → `final_mask`。unsupported protocol 只返回 protocol finding。
  其他 finding 按 protocol → transport → security → incompatibility → FinalMask 的固定追加顺序
  生成；不排序、不修改或替换输入。
- 测试覆盖全部合法 P0 transport/security 组合、Hysteria2、五类 standalone protocol、
  WebSocket+REALITY、错误 transport/security/FinalMask、unsupported protocol 仅 protocol、
  确定性、输入不变、non-nil empty slice 和 nested settings 不校验。

## Reference evidence

- 固定 Reference 已在本 Worker worktree 的 ignored `reference_projects/Xray-core` checkout，
  HEAD 为 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`（Xray-core `v26.7.28`）。实际查看文件仅为：
  `infra/conf/xray.go`、`infra/conf/transport_internet.go`、`infra/conf/hysteria.go`。
- 采用：`xray.go` 的 `OutboundDetourConfig.StreamSetting` 证明 outbound 可携带 stream surface；
  `transport_internet.go` 的 pinned `TransportProtocol.Build` 与 `StreamConfig.Build` 证明当前
  RAW/XHTTP/WebSocket/gRPC/Hysteria transport 名称，以及 REALITY 允许 RAW/XHTTP/gRPC、拒绝
  WebSocket 的组合事实；`hysteria.go` 的 `HysteriaClientConfig` 证明 Hysteria client 的 version 2
  基础语义。当前 validator 只使用这些组合层事实。
- 拒绝/不采用：Xray 的完整 outbound schema、settings arms、字段值校验、KCP/mKCP、HTTP/QUIC/
  HTTPUpgrade、其他 outbound protocol、deprecated/removed feature 语义，以及任何 Xray 或
  PM06 nested validator 规则；不把通用 `streamSettings` 能力扩张为当前 P0 builder 合同。

## Verification

- `go test -count=1 ./internal/xraymodel/outbound/...`：PASS（`ok github.com/wcyws/xui/internal/xraymodel/outbound`）。
- `go test -count=1 ./internal/xraymodel/...`：PASS（advanced/compiler/inbound/ir/outbound/security/transport 全部通过）。
- `go vet ./internal/xraymodel/...`：PASS（无输出，exit 0）。
- `test -z "$(gofmt -l internal/xraymodel/outbound)"`：PASS（exit 0）。
- `git diff --check`：PASS（exit 0）。

## PM fixed-head acceptance

- PM 在 exact repaired Ready head `dabf8e579c646cdd60f04c000984c7373b473cb5` 核对完整 diff 与 allowlist：
  产品仅新增 `internal/xraymodel/outbound/outbound.go`、`outbound_test.go`；Worker 文档仅本任务文件；其余
  变更是 PM05 README 与 PM-owned archive/index lifecycle。未修改 PM06-owned transport/security/advanced、
  shared IR、`go.mod` 或其他 Function。
- `outbound.Config` 直接引用四个既有 typed seam；validator 无 direct callee，只检查 frozen combination，
  不复制 nested schema/validator。VLESS/Hysteria2 与五类 standalone 协议的数据流、稳定 codes/paths、固定
  finding 顺序、unsupported protocol 单 finding、non-nil empty slice、确定性与输入不变均有直接测试。
- PM 现场通过 `go test -count=1 ./internal/xraymodel/outbound/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与 baseline diff check。
  docs-only repair 仅修正 Worker Session ID 与 FinalMask wording，`git diff --check` 通过。
- Reference 记录与 pinned source 一致；未删除 fallback、备用流程、降级或历史兼容逻辑。技术债 none，
  blocker none。

## Lifecycle closeout

- 唯一产品 PR #911 已以 merge commit `b55f98c78c444ceaa5bb6bdd4cf3936efc2443f3` 合入 `main`；Function
  Issue #910 已关闭。final PR head `286c26d7d4e2207193d421a18916f4651ac7078d`；实现 commit
  `bae253801b87a5004f417d0386a2b192274b9d15`；repaired Ready head
  `dabf8e579c646cdd60f04c000984c7373b473cb5`。
- merged-main 上 outbound/full xraymodel tests、xraymodel vet、gofmt 与 baseline diff check 全部通过。
