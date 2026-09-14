# N03-F23/N03-F24 — 完整 collection policy 存取

## Typed contract

```text
TrafficPolicyDocument / TrafficCollectionPolicy {
  node_usage_mode: NodeUsageMode
  client_identities: []ClientTrafficIdentity{client_id, xray_user_stat_identity}
  inbound_identities: []TaggedTrafficIdentity{object_id, xray_tag}
  outbound_identities: []TaggedTrafficIdentity{object_id, xray_tag}
}
```

JSON 四字段均必需。mode 只允许 `max_in_out`、`sum_in_out`、`outbound_only`；数组可空，每个元素的 ID/identity 非空。同类映射中的 canonical ID 或 Xray identity/tag 重复、冲突、一对多均无效。严格拒绝 missing/unknown/duplicate/null/损坏/尾随内容，不增加 display、credential、商业计费、资格或第二套 policy 状态。三类 identity 数组不是 client→inbound membership。

## 存取、迁移与调用边

- N03-F23 `ReplaceCurrentTrafficPolicy(ctx, TrafficPolicyDocument) error`：完整 validation 后单条 UPSERT 原子替换 singleton mode/JSON；失败不替换旧 policy，成功/失败均不修改 traffic counters 或 cycle usage。
- N03-F24 `CurrentTrafficCollectionPolicy(ctx) (TrafficCollectionPolicy, error)`：单次 QueryRow 返回完整 typed policy；missing、非法 mode/map、corrupt JSON、mode/JSON 不一致或 DB 错误直接失败，保留 cause，无 default/fallback。
- `CurrentNodeUsageMode` 兼容方法委托同一完整 reader，只返回 mode。
- PM10 migration v5 为 v3 mode-only 存储补 policy JSON，保留原 mode、回填合法空 identity 数组，不伪造映射。`core.MigrateStateDB` 已组合 core/traffic/slots migration，fresh store/read 路径已存在；当前 migration 组合也包括后续单运行配置 v6。
- PM08 [N08-F04 ApplyPolicyDocument](../../PM08/workers/n08-f04-apply-policy-document.md) 已消费完整文档并调用 N03-F23，#824 已修正对应测试。`Applied=true` 只证明本次 policy 替换；上层 N08-F06/完整 Apply 仍未实现。

产品源码：`internal/contracts/trafficpolicy/trafficpolicy.go`、`internal/node/state/trafficpolicy/repository.go`、`migrations/node/traffic/migrations.go`；composition 为 `internal/node/state/core/migrate.go`。

## 已有身份来源与剩余产品目标

PM04 `NodeClientListReader.ListNodeClients` 已返回稳定 ClientID、binding 与 `XrayUserStatIdentity`。PM06 `CompileInbounds` 使用显式稳定统计身份覆盖 Core email，同时返回 `ClientIdentities`（ClientID/CoreEmail）与 `InboundBindings`（InboundID/tag/protocol/ClientIDs）；PM17 持久预览已从同一事务冻结 Draft/绑定/客户端资料后送入真实 compiler。

这些中心 provider 已交付，不能继续列为“等待 PM04/编译器”。N05-F01、将同次产物关联到节点实际已应用映射、资格/限制评估与 N06-F05、跨节点贡献账本/资格同步、Agent 生产装配仍缺。C23-F09→部署→N08-F06→N08-F04 的完整目标链尚未闭合，不因已有 leaf/store 而宣布全部完成。

## 固定版本证据

[Issue #820](https://github.com/wcyws/xui/issues/820) / [PR #821](https://github.com/wcyws/xui/pull/821)，[tracking #715](https://github.com/wcyws/xui/issues/715)。产品基线 `70cfc9a2039af11c29735f7760650b2fdc477287`、冻结 `1c9cb20f1d7b6400fbd7faf7040da224bd6f6882`；实现 `6ea99cd0d9c569f9fe8bd1ff977a1c44cca4f0c1`；PM accepted `81186bd56316b9cd0f26d3bef13f9180c1c3bf4c`，final reviewed `c2b2f0304302b20acacf9c8d8f8bef8f52ddf4a1`，merge `eea5fd22ccbd252c36767e3e1edcefb5512bb5b5`。原 Issue/PR/Worker 与交付分支/工作区已收口。

原 `go test ./internal/contracts/trafficpolicy ./internal/node/state/trafficpolicy ./migrations/node/traffic`，contract/store 分别 `go test -race`，三包 vet、gofmt、diff/path checks 通过。PM 在 merged product head 独立复跑 focused test/race/vet、`go build ./...` 与范围检查通过。证明四字段严格语义、完整原子替换/单次读取、invalid/corrupt/missing 失败、失败零替换、reopen、v3 forward upgrade、production MigrateStateDB 后完整存取及 counters/cycle 不变。

旧探索运行的 mode-only struct 比较 build failure 已由 [#824](https://github.com/wcyws/xui/pull/824) 修复；迁移版本硬编码也已由后续单运行状态交付更新，当前 core 断言使用 v6，metrics fixture 直接调用 production MigrateStateDB。原 failure 不再是下游待办。独有旧版本验证保留在上述固定提交和 PM08 correction 记录，不能据旧失败重启产品任务。

验证记录对应所列固定交付版本；本轮仅文档核对，未重跑产品测试。当前领域目标、缺口与完整索引见 [PM10 README](../README.md)。
