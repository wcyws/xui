# PM05 — Xray Domain & Protocol Model

- 范围：29 Functions / 74 Points；tracking [#22](https://github.com/wcyws/xui/issues/22)。
- 负责：`internal/xraymodel/ir`、`internal/xraymodel/inbound`、`internal/xraymodel/outbound`。
- 不负责：Transport/Security 最终渲染、SSH/部署、Web 表单、Traffic/Binding 持久化和额度生命周期。

## Current

- Active task/Worker：无。C13-F06 `BuildVLESSOutboundIR` 的产品 PR [#1017](https://github.com/wcyws/xui/pull/1017) 已通过 PM fixed-head 验收；证据见 [`workers/c13-f06-build-vless-outbound-ir-1016.md`](workers/c13-f06-build-vless-outbound-ir-1016.md)。
- 已交付 typed neutral VLESS relay outbound arm：单一 landing endpoint、对应 RelayLink 的系统内部 service UUID、RAW transport、REALITY security 与 FinalMask；不复用 GlobalClient/ClientRef/email。builder 先真实调用 C13-F12，失败返回 zero output typed no-leak error，成功保持确定性、输入不变且不 alias typed seams。
- C11-F04 已获得全部 PM05 outbound builder provider，但本轮未实现或启动；是否成为下一项仍须 fresh 排重。C15-F03 仍是独立未决选择。
- C13-F10 `BuildHTTPOutboundIR` 已由 [#946](https://github.com/wcyws/xui/pull/946) 合入；证据见 [`workers/c13-f10-build-http-outbound-ir-945.md`](workers/c13-f10-build-http-outbound-ir-945.md)。
- 冻结范围见 [`PRODUCT.md`](../../core/PRODUCT.md#中转入口身份与内部凭据)。

完成的 lifecycle 与验证流水只查 Worker、Git 与 GitHub。
