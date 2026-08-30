# PM05 — Xray Domain & Protocol Model

- 范围：29 Functions / 74 Points；tracking [#22](https://github.com/wcyws/xui/issues/22)。
- 负责：`internal/xraymodel/ir`、`internal/xraymodel/inbound`、`internal/xraymodel/outbound`。
- 不负责：Transport/Security 最终渲染、SSH/部署、Web 表单、Traffic/Binding 持久化和额度生命周期。

## Current

- Active task/Worker：无。C13-F10 `BuildHTTPOutboundIR` 已由 [#946](https://github.com/wcyws/xui/pull/946) 合入；证据见 [`workers/c13-f10-build-http-outbound-ir-945.md`](workers/c13-f10-build-http-outbound-ir-945.md)。
- 已交付 typed neutral HTTP client arm/builder：单 TCP endpoint、可选成对 username/password 与 level；先调用 C13-F12 validator，保持确定性和输入不变，错误返回 zero output 且不泄露凭据。
- C11-F04 可消费该 HTTP arm，但仍等待 C13-F06。C13-F06 relay 标识尚未裁决，不得直接启动或自行选边；
  C15-F03 是另一项独立未决选择。冻结范围见 [`PRODUCT.md`](../../core/PRODUCT.md#未决事项)。
- 下一项由 Supervisor/PM 依据 active catalog、真实调用边和 fresh Issue/PR/branch/Zcode ownership 决定，不从旧建议恢复。

完成的 lifecycle 与验证流水只查 Worker、Git 与 GitHub。
