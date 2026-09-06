# PM05 — Xray Domain & Protocol Model

- 范围：29 Functions / 74 Points；tracking [#22](https://github.com/wcyws/xui/issues/22)。
- 负责：`internal/xraymodel/ir`、`internal/xraymodel/inbound`、`internal/xraymodel/outbound`。
- 不负责：Transport/Security 最终渲染、SSH/部署、Web 表单、Traffic/Binding 持久化和额度生命周期。

## Current

- Active task/Worker：无。C12-F09/C12-F10 shared inbound carrier correction 已通过 PM fixed-head 验收，交付证据见 [`workers/inbound-advanced-stream-carrier-1071.md`](workers/inbound-advanced-stream-carrier-1071.md)。
- `ResolvedInbound` 与 `InboundIR` 已携带 exact typed Sockopt/FinalMask/XMUX；VLESS/HY2 builder 原样深拷贝 mutable slices/pointers，不解析 source、不设默认、不改变既有 validation/error。该 provider seam 已可供 PM06/C17-F02 消费；C11-F04 与 C17-F02 本身未实现。
- 已完成能力、旧 lifecycle 和验证证据按需查 closed Worker 文件、Git 与 GitHub；本 README 不重复流水。

完成的 lifecycle 与验证流水只查 Worker、Git 与 GitHub。
