# PM05 — Xray Domain & Protocol Model

- 范围：29 Functions / 74 Points；tracking [#22](https://github.com/wcyws/xui/issues/22)。
- 负责：`internal/xraymodel/ir`、`internal/xraymodel/inbound`、`internal/xraymodel/outbound`。
- 不负责：Transport/Security 最终渲染、SSH/部署、Web 表单、Traffic/Binding 持久化和额度生命周期。

## Current

- Active task：[#1071](https://github.com/wcyws/xui/issues/1071)，为 C12-F09/C12-F10 共享 typed inbound carrier 补齐 exact typed Sockopt/FinalMask/XMUX；Worker 正在创建，唯一 branch `pm05/inbound-advanced-stream-carrier`，任务见 [`workers/inbound-advanced-stream-carrier-1071.md`](workers/inbound-advanced-stream-carrier-1071.md)。
- 该修正只在 `internal/xraymodel/inbound/**` 原样深拷贝 advanced stream 数据，不解析 source、不设默认、不改变既有 builder validation/error；它解除 PM06/C17-F02 的 provider blocker，但不实现 C11-F04 或 C17-F02。
- 已完成能力、旧 lifecycle 和验证证据按需查 closed Worker 文件、Git 与 GitHub；本 README 不重复流水。

完成的 lifecycle 与验证流水只查 Worker、Git 与 GitHub。
