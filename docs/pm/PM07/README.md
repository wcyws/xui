# PM07 — Controller Deployment & Slot Planning

- 范围：22 Functions / 83 Points；tracking [#7](https://github.com/wcyws/xui/issues/7)。
- 负责：`internal/contracts/bundle`、`internal/controller/coreversions`、`deployment`、相关 deployment/slots HTTP adapters。
- 不负责：Node Slot 实现、Xray IR 字段和 UI。

## Current

- Active task/Worker：无。`BUNDLE-CORE-NEUTRAL-CORRECTION` 已合入；证据见 [`workers/bundle-core-neutral-correction.md`](workers/bundle-core-neutral-correction.md)。
- PM07 是 `internal/contracts/bundle` 唯一落盘方。Bundle v1 使用 core-neutral opaque JSON，`Manifest` wire 为 `bundle.xui/v1`，TrafficPolicy 独立透传，不回写 Draft。
- PM08 消费 `Bundle`、`Manifest`、`CoreConfig()`、`TrafficPolicy()` 与阶段结果；不得回引 Xray-named Bundle API，也不得直接修改 PM07-owned contract。
- `Digest` 只描述，不承担校验；TrafficPolicy schema 只认 PM10。Controller deployment 下一项须 fresh 选择，不从旧 Wave 建议恢复。

完成的 lifecycle、PR 和测试流水只查 Worker、Git 与 GitHub。
