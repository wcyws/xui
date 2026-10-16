# C13-F06 — BuildVLESSOutboundIR

接口与当前消费见 [PM05 README](../README.md)。以下验证对应所列交付提交，本轮文档整理不重作产品验收。

## 内部 ServiceUUID 分支合同与数据流

以下合同及历史验证适用于 `service_uuid` 内部分支。[普通 VLESS 上游 #2081](vless-upstream-draft.md)
扩展同一 typed arm 的显式 `id` 与可选 uint32 `level`，复用真实 C13-F12 matrix；双来源/缺来源与内部 level 失败。
普通上游认证不是 GlobalClient 入口身份，不替代本页内部来源或 RAW+REALITY/canonical UUID 限制。

- 输入沿用 PM05 `ResolvedOutbound` 的 neutral `ID`、`Tag`、`Protocol`、`SendThrough`、`DependencyOutboundID`，增加最小 typed `VLESSConfig` arm：单一 landing `Address`/`Port`、单一系统内部 RelayLink VLESS `ServiceUUID`、显式 `Encryption`/`Flow`、现有 typed `transport.Config`、`security.SecurityConfig`、`advanced.FinalMaskConfig`。
- 禁止输入或输出 `ir.GlobalClient`、`ir.ClientRef`、email、用户 client ID/name 或普通用户 identity；`ServiceUUID` 只能来自对应 RelayLink 的内部 service credential。不得生成、替换或猜测 UUID。
- 输出为 PM05-owned `OutboundIR`，保留全部 neutral 字段和 typed VLESS arm，不写最终 Xray JSON alias。
- direct provider：C13-F12 `ValidateOutboundCombination`。必须第一步真实传入 input protocol/transport/security/final-mask；失败立即停止。不得复制或改动 matrix。
- 直接 consumer：C11-F04，已在 `internal/xraymodel/node.go` 调用本 builder。
- 数据流：RelayLink 来源的显式 carrier/C11-F04 → `ResolvedOutbound.VLESS` → `BuildVLESSOutboundIR` → C13-F12 → typed `OutboundIR.VLESS` → PM06 C17-F03 compiler。

## 内部分支行为、错误与最小证明

- 内部 ServiceUUID 分支仅接受 `VLESS + RAW + REALITY`。RAW/REALITY 为输入中的现有 typed seams；普通上游使用的新合同不改现有 C13-F12 更宽 combination matrix。
- endpoint 最小边界：address 非空且无首尾空白；port 为 `1..65535`；ServiceUUID 是标准 canonical UUID 文本。不得增加 DNS/IP 解析、探测、通用 endpoint/schema 或 email/user-level 字段。
- validator failure、protocol mismatch、非 RAW/REALITY、endpoint/UUID 失败均返回 zero `OutboundIR` 与稳定 PM05 typed no-leak error/context；context 只保留 outbound ID、path、stable validation code，不包含 address、UUID、REALITY key 或其他 credential。无 partial output、fallback、retry、隐式修正。
- 重复调用确定；不得修改或 alias 输入及其 nested transport/security/final-mask slices/pointers。必要时做最小深拷贝，禁止通用 clone 抽象。
- public seam 最小测试证明：真实 validator-first stop；内部 identity 与 GlobalClient/ClientRef/email 分离；RAW+REALITY 主映射；protocol/combination/endpoint/UUID 失败的 typed error/zero output/no leak；determinism/no mutation/no alias。不得做覆盖率、安全审计或无关矩阵。

## Implementation and Reference evidence

- RED→GREEN: the initial public-seam test compile failed because `BuildVLESSOutboundIR`, `VLESSConfig`, and the VLESS arms did not exist; the focused outbound suite then passed after the minimum implementation was added.
- Implementation: `VLESSConfig` contains one landing `Address`/`Port`, one internal `ServiceUUID`, and the existing typed transport/security/final-mask seams. `BuildVLESSOutboundIR` calls C13-F12 first with the actual four typed inputs, narrows P0 to VLESS+RAW+REALITY, preserves neutral identity fields, returns zero output with `xray.outbound.vless_invalid` typed context on failure, and deep-copies the VLESS typed seams on success.
- Pinned Reference checked at Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`: `infra/conf/vless.go` builds a single `vnext` endpoint and enforces one `vnext`/one `users` member; `proxy/vless/outbound/config.proto` carries one `ServerEndpoint vnext`; `proxy/vless/account.proto` carries the UUID `id` on one VLESS account. Adopted only the one-endpoint/one-user/UUID shape; rejected Xray renderer/schema details and extra account fields (`email`, reverse/test fields) from this neutral builder.
- Verification: `go test -count=1 ./internal/xraymodel/outbound/...`, `go test -count=1 ./internal/xraymodel/...`, `go vet ./internal/xraymodel/...`, `test -z "$(gofmt -l internal/xraymodel/outbound)"`, and `git diff --check` all pass. Tests cover public caller shape, validator-first stop, P0 restriction, protocol/endpoint/UUID failures with zero output and no secret leakage, neutral identity mapping, determinism, no input mutation, and no nested seam aliasing.

## PM fixed-head acceptance

- PM 在 exact Worker Ready head `644babc4b009e59b5a46e8efeedbe3f049d40989` 独立核对完整 diff 与 baseline allowlist：产品仅修改 `internal/xraymodel/outbound/**`，Worker 证据仅本文件；PM README 是 branch setup 中的 PM-owned lifecycle 修改。未触碰 catalog、compiler、Relay repository/schema 或其他 ownership。
- public seam 与实现直接证明 `BuildVLESSOutboundIR` 第一阶段把 actual protocol/transport/security/final-mask 传给 C13-F12；随后只接受 VLESS+RAW+REALITY，并映射单一 endpoint、内部 service UUID 和 neutral identity。错误均为 zero `OutboundIR`、稳定 typed no-leak context；成功结果确定、不修改或 alias nested typed seams。
- PM fresh 通过 `go test -count=1 ./internal/xraymodel/outbound/...`、`go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与 `git diff --check`。Reference 记录与 pinned source 一致；无 fallback、兼容、matrix 或越界扩张。

## 交付与后续 carrier

[Issue #1016](https://github.com/wcyws/xui/issues/1016)、[PR #1017](https://github.com/wcyws/xui/pull/1017)，merge `a49f674629ffe9825bb3c0b226d3c91962f66649`。实现 commit `ab85cc1666996e77f69e4e2a73c64f0b86c46497`。

[后续 carrier #1088](outbound-typed-carrier-1087.md) 已增加显式 `Encryption`/`Flow`；缺 encryption 返回 `vless.encryption` 错误，无隐式 `none`。PM06 `CompileOutbounds` 已调用 `RenderVLESSEncryption` 消费二者，内部 ServiceUUID 分支 VLESS + RAW + REALITY 限制保持。

输入来自 C11-F04 已实现聚合；RelayLink 内部凭据的业务来源仍须由 Relay 领域负责，builder 不创建普通用户或内部凭据。产品边界见 [中转入口身份与内部凭据](../../../core/PRODUCT.md#中转入口身份与内部凭据)。
