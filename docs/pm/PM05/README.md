# PM05 — Xray Domain & Protocol Model

- 范围：29 Functions / 74 Points；tracking [#22](https://github.com/wcyws/xui/issues/22)。
- 负责：`internal/xraymodel/ir`、`internal/xraymodel/inbound`、`internal/xraymodel/outbound`。
- 不负责：Transport/Security 最终渲染、SSH/部署、Web 表单、Traffic/Binding 持久化和额度生命周期。

## Current

- Active task/Worker：C13-F06 `BuildVLESSOutboundIR`，Function [#1016](https://github.com/wcyws/xui/issues/1016)，branch `pm05/c13-f06-build-vless-outbound-ir`；Worker task 为 [`workers/c13-f06-build-vless-outbound-ir-1016.md`](workers/c13-f06-build-vless-outbound-ir-1016.md)。唯一正式 Worker 待 PM 完成 fresh 启动验收。
- 产品合同已由 PR #1015 冻结：VLESS relay outbound 使用对应 RelayLink 的系统内部 service UUID，不复用 GlobalClient/ClientRef/email；P0 仅 VLESS + RAW + REALITY。C13-F06 先真实调用 C13-F12，并向 future C11-F04 提供 typed neutral seam。
- C13-F10 `BuildHTTPOutboundIR` 已由 [#946](https://github.com/wcyws/xui/pull/946) 合入；证据见 [`workers/c13-f10-build-http-outbound-ir-945.md`](workers/c13-f10-build-http-outbound-ir-945.md)。
- C15-F03 仍是独立未决选择，本任务不处理。冻结范围见 [`PRODUCT.md`](../../core/PRODUCT.md#中转入口身份与内部凭据)。

完成的 lifecycle 与验证流水只查 Worker、Git 与 GitHub。
