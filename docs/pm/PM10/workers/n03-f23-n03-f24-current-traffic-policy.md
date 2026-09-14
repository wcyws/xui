# N03-F23 / N03-F24 — Current Node TrafficPolicy

## 当前合同与真实 consumer

完整四字段 `TrafficPolicyDocument` 包含 `node_usage_mode`、`client_identities`、`inbound_identities`、`outbound_identities`；精确 DTO、验证和 upgrade 见 [完整 collection policy](n03-f23-n03-f24-full-collection-policy.md)。它是 collection/identity metadata，不是资格或跨节点账本。

`ReplaceCurrentTrafficPolicy(ctx, policy) error` 先完整验证，以一条 SQLite UPSERT 替换 singleton mode 与完整 policy JSON；`CurrentTrafficCollectionPolicy(ctx) (TrafficCollectionPolicy, error)` 单次读取同一行并严格解码/校验。missing、invalid/corrupt、DB failure 返回对应 DomainError/cause，无 default/fallback；替换不改 counters/cycle usage。

`CurrentNodeUsageMode(ctx)` 和 `NodeUsageModeProvider` 仅为仍保留的兼容 seam：委托完整 policy reader，再取 mode，没有独立 mode-only 存储。`traffic.NodeUsageMode` alias 与 SUM compatibility alias 保留。

`migrations/node/traffic.Definitions()` 已包含 v2 counters、v3 singleton、v5 full collection upgrade；`core.MigrateStateDB` 已将它们与 core/slots 定义组合、排序执行。PM08 [N08-F04](../../PM08/workers/n08-f04-apply-policy-document.md) 已严格 decode/Validate 并调用本 store；无需再接通该直接边。N05-F01 读取/采集、节点已应用映射、资格和完整 Apply 仍缺，policy 落库不能冒充运行限制成功。

## 初次 singleton/alias 固定验证

[Issue #768](https://github.com/wcyws/xui/issues/768) / [PR #769](https://github.com/wcyws/xui/pull/769)，[tracking #715](https://github.com/wcyws/xui/issues/715)。基线 `82f04308af3062cf8ace473ef317a16020cd3c57`；实现 `49c0b04feb30f7e2b10dbd18afbaaaa378874889`；strict JSON 修正 `27f146339542b4d0634c0a5630bb5564d1b9a20e`、`4fd7eb856263d71cbb2d6513870effbef8e94e89`；migration-entrypoint 修正 `e42ae33e36ce8a6ca0093ac7471d58e9c997922d`；最终 pushed head `a4e6e9990e13e8c1d30f79aa6ddd7cadb1d45b7f`，merge `19306d965bd0b081d223e5daa7cab4d55a245e5a`。原 Issue、PR、Worker、分支和临时工作区已收口。

当时调用枚举仅发现 node_usage 测试；defined type 改为 shared alias 保留 public 常量/string values、`NodeUsageModeInboundOutbound` 和 `ComputeNodeUsage` 签名。原 migration 修正令 Definitions 顺序提供 v2/v3，并移除重复 entrypoint；两个 counter 测试 helper 改为应用完整列表，未改 counter schema/行为断言。上述枚举与版本数量只描述固定提交，不是当前 consumer/迁移数量。

原 `go test -count=1 ./migrations/node/traffic ./internal/contracts/trafficpolicy ./internal/node/state/trafficpolicy ./internal/node/state/counters ./internal/node/traffic`、对应 vet、gofmt、diff/path check 及 merged-main focused test/vet 通过。证明 strict mode/JSON、singleton insert/replace、reopen、missing/invalid failure、counter 全字段不变及 alias/API 兼容；JSON exact-key/duplicate 与 migration-entrypoint review findings 已在原分支解决。原实现 head 全仓运行仅有已记录 permission-probe 环境失败，不作为当前 blocker。

完整四字段及 v5 的独立证据由后续 #821 提供，实际 Apply consumer 修正由 #824 提供，不重复恢复旧任务。

验证记录对应所列固定交付版本；本轮仅文档核对，未重跑产品测试。当前领域目标、缺口与完整索引见 [PM10 README](../README.md)。
