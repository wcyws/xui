# PM05 inbound advanced-stream carrier correction

## Final contract

- C12-F09 `BuildVLESSInboundIR` 与 C12-F10 `BuildHysteria2InboundIR` 共用的 `ResolvedInbound` / `InboundIR` 增加 exact typed `advanced.SockoptConfig`、`advanced.FinalMaskConfig`、`advanced.XMUXConfig`。
- 输入由已实现的 C11-F04 caller 供应；两个 builder 原样深拷贝 mutable slices/pointers，不解析 source、不查存储、不设默认、不推导值。
- 现有 protocol/transport/security/client validation、错误、determinism、input-preserving 与 invalid-input zero-output 保持不变。

## Implementation and verification

- 实现 `8b827f661ef9e5eb658e828578ab6d6761ee26cb`；nil-vs-empty 保真修正 `c9c23024419adf96ac2a9e63a16a0a0b1ad748d0`；PM accepted head `e8a905bf2ced9fbbec53f03156c8ade0028f99a1`。
- 变更仅含两个 inbound builder、一个最小 clone helper、focused tests 与 PM05 文档；未修改 forbidden paths，未删除业务/fallback/兼容/备用/降级逻辑。
- VLESS/HY2 均证明 non-zero/zero carrier、确定性、输入不变、nested mutable non-alias 与 RawMessage nil-vs-empty 保真；既有 invalid-input zero-output/error 测试通过。
- `go test -count=1 ./internal/xraymodel/inbound/...`、`go test -count=1 ./internal/xraymodel/...`、gofmt、`git diff --check` 全部通过；PM Standards/Spec review 无剩余 finding。

## Delivery

- Issue [#1071](https://github.com/wcyws/xui/issues/1071) 已关闭；PR [#1072](https://github.com/wcyws/xui/pull/1072) 已合并，final PR head `9c8acba7426d13c32186c421fa29f7211caf09e9`，merge commit `92b5349d3f7268ffcaed75ce1ae1dacc493f64f7`。

## Downstream and residuals

- 该 provider seam 已供 PM06/C17-F02 调用 C16-F03 `RenderSockopt`、C16-F06 `RenderFinalMask`、C16-F08 `RenderXMUX`；C11-F04 与 C17-F02 均已有独立实现。
- 明确遗留/技术债：无。
