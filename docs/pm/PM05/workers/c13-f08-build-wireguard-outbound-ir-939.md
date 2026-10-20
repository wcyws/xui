# C13-F08 — BuildWireGuardOutboundIR

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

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
  `wireguard_external_test.go`; the latter proves the exported caller
  shape.

## Reference evidence

- Manifest entry `docs/catalog/reference_manifest.yaml` pins Xray-core
  `v26.7.28` at
  `5ca6f4b7d4dc20a881d4330e498892697627ec0c`; the delivery checkout was verified at that exact commit.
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
  and all renderer/schema behavior. The current compiler omits the neutral-only Interface/Workers fields; the precise consumer boundary is recorded below.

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

## Lifecycle closeout

- PM05 accepted product head `ba5856cb81f4fb27e571f94e25602dcc7a0cd2ae` without product-code rework.
  Unique PR #940 merged as `29fd4c3fb3e2f87b7b6081a9ed870519707265e4`; Function Issue #939 is CLOSED.

## 当前 consumer 与保留字段

C11-F04 已调用本 builder；PM06 C17-F03 已消费 WireGuard arm。[#2147 的当前合同](../../PM16/workers/warp-wizard.md)只新增 typed `NoKernelTun bool/no_kernel_tun`、`DomainStrategy string/domain_strategy`，沿原 struct clone、Save/Frozen/BuildNodeIR 传入 renderer；true/非空分别输出对应 Core 字段，旧 zero 保原省略。账户生成/导入归独立 C13-F13 网络 service，本 builder 不连接外部 API、DB 或 SSH。`Interface` 为 opaque selector/hint，不是 `noKernelTun` 或 runtime tun 名；`Workers int32` 为中性 tuning hint，0 表示未设置，负值拒绝。二者仍保留在 typed IR；当前 `compiler/outbounds.go:renderWireGuardSettings` 不输出这两个字段，不能宣称目标 Core 支持。是否需要额外产品处理已报 Supervisor，本轮不删除字段或改变运行行为。
