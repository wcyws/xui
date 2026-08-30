# PM10 — Traffic, Quota & Node Autonomy

- 范围：45 Functions / 131 Points；tracking [#715](https://github.com/wcyws/xui/issues/715)。
- 负责：`internal/contracts/trafficpolicy`、Controller traffic store/API、Node traffic/quota/enforcement 与相关 state/migrations。
- 不负责：Xray identity 生成、deployment Bundle 定义、telemetry 展示和 UI。

## Current

- Active task/Worker：无。N03-F23/N03-F24 full collection policy correction 已由 [#821](https://github.com/wcyws/xui/pull/821) 合入；N05-F01 未启动。
- `TrafficCollectionPolicy` 必须含 `node_usage_mode` 与 client/inbound/outbound identity arrays；数组可空，字段非空且禁止重复、冲突和一对多。N03-F23 原子替换完整文档且不改 usage/counters；N03-F24 单次读取，missing/invalid/corrupt 直接失败，无 fallback。
- 已交付 N05-F02/F03/F04/F05 与 N03-F12。N05-F01 仍等待 final-JSON-consistent identity/tag maps，以及 C23-F09 → N08-F04 的真实 build/apply 消费；不得用无关已完成 leaf 代替这些 blocker。
- provider/consumer 链为 PM04/C09-F08 → PM10/C23-F09 → PM08/N08-F04 → PM10 policy store/read → N05-F01。fake/no-op/schema-only 交付不解除 blocker。
- 下一项须结合 active catalog、真实 caller 和 fresh ownership 判断；历史 Review 不定义 current。

完成的 lifecycle、精确测试与迁移流水只查 Worker、Git 与 GitHub。
