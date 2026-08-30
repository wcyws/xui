# N05-F01 identity、collector 与 report canonical Review

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

- 日期：2026-08-27
- Reviewer Session：`01a0421a-208b-7313-b30a-b297f6d2b794`
- Fresh baseline：`origin/main@149f578291998b197a1f69523fe4fd946121e12f`
- 范围：只冻结 N05-F01 `CollectTrafficOnce()` 的跨 PM identity、provider、写入与 report 合同；不实现产品代码，
  不启动 Function/Worker，也不审批普通产品 PR。

## 结论

N05-F01 现在**不可启动**。既有 raw-stats、boot-id、delta、counter 和 usage-mode leaves 都已交付，但 fresh
代码还缺三项真实 prerequisite：

1. PM04 尚无产品代码；catalog 中的 `GlobalClient`、`NodeClientBinding`、`ClientRepo` 和 C09-F08
   `ListNodeClients` 只是未实现合同。当前唯一真实 client typed seam 是 PM05 Neutral IR 的
   `ir.GlobalClient.ID` / `ir.ClientRef.ClientID`，而 `Name`、`ClientRef.Email` 都明确只是 display 信息。
2. PM10 `TrafficPolicyDocument` 与 N03-F24 目前只提供 `NodeUsageMode`，没有把 Xray user stat identity 显式
   映射到 PM04 stable `client_id`。Node 不得依赖 Controller，因此 N05-F01 不能直接调用 PM04 repository，
   也不能把 Xray `email`、完整 stat name 或 VLESS UUID/HY2 auth 当作数据库 `client_id`。
3. N03-F12/N05-F04 当前把 `cycle_usage` 固定增加 `uplink+downlink`，无法持久化
   `max_in_out`/`outbound_only` 的 node usage；且 active catalog 漏掉 N05-F01 对 N03-F10 baseline read 的
   直接调用。先修正这两个 provider 合同，才能得到可重启、可重试且不丢失 node usage 的真实写链。

不新增独立 Function ID。N03-F24 是唯一 node-local collection-policy read provider，但必须先从
`CurrentNodeUsageMode(ctx)` 修正为返回同一份已验证的 typed collection policy；N05-F01 只消费该 PM10-owned
node-local seam。PM04 C09-F08 仍是 Controller 侧 client identity provider，由 C23-F09 消费，不成为 Node 的
runtime dependency。

## Canonical identity 合同

### 三种身份严格分离

- `client_id`：PM04-owned stable Global Client database ID；持久化 counter 的 `scope_type=client` 只存它。
- `xray_user_stat_identity`：写入 Xray user `email` 字段、随后出现在
  `user>>><identity>>>traffic>>><direction>` 中的非展示 identity。P0 由 Controller 以
  `xui-client:<client_id>` 生成，并在下发文档中与 `client_id` 成对携带；consumer 不靠字符串相等或去前缀
  猜数据库 ID。
- display `name/email` 与协议 credential（VLESS UUID、HY2 auth/password）：只用于展示或认证，均不得进入
  traffic scope key，也不得用于反查 client。

PM10-owned `TrafficPolicyDocument` 的 collection 部分最小扩展为：

```text
TrafficCollectionPolicy {
  node_usage_mode: NodeUsageMode
  client_identities: []ClientTrafficIdentity
  inbound_identities: []TaggedTrafficIdentity
  outbound_identities: []TaggedTrafficIdentity
}

ClientTrafficIdentity {
  client_id: string
  xray_user_stat_identity: string
}

TaggedTrafficIdentity {
  object_id: string
  xray_tag: string
}
```

数组可以为空，但每个字段非空；同一 Xray identity/tag 或同一 canonical object ID 重复、冲突或映射到多个
对象时文档无效。PM04 C09-F08 提供 client/binding typed view；PM05/PM06 的 IR/compiler/bundle 组合提供与最终
Xray JSON 一致的 user identity 和 inbound/outbound ID↔tag；C23-F09 只读组合这些 provider 与 PM10 policy，
不读取或修改 Draft。N08-F04 strict decode 后由 N03-F23 原子替换完整文档；N03-F24 单次读取并返回完整 typed
`TrafficCollectionPolicy`，缺失、非法或存储损坏直接失败，无 default/fallback。

这不是商业计费、UI、审计或新的身份系统；它只是把已配置给 Xray 的 stats key 与 XUI canonical ID 显式
对应。Node 仍可在 Controller 离线时独立工作。

## CollectTrafficOnce 最小数据流

正式签名为：

```text
CollectTrafficOnce(ctx) (TrafficCollectReport, error)
```

每次调用严格按以下顺序执行，任一 pre-write 步骤失败都返回当前 report/error 且不写 counter：

1. 调 N03-F24 一次读取完整 typed `TrafficCollectionPolicy`。缺失/非法 mode 或 identity map 立即停止；不调用
   boot/stats/baseline/write。
2. 调 N04-F10 一次取得本次 Xray process-lifetime boot ID；失败即停止。
3. 调 N04-F06 一次：`QueryStats("", false)`。空 pattern 按官方实现匹配全部 counters；`reset=false` 是固定值，
   collector 永不重置 Xray raw counter。query 失败返回错误且不写本地状态。
4. 对每个 raw stat 调 N05-F02；未识别 name、非 traffic name、空 identity，以及无法从 policy map 映射到
   canonical ID 的 user/tag 都 debug-ignore，并计入 report。映射后的 key 只能是
   `node`、`client`、`inbound`、`outbound` canonical scope。每个 scope/direction 必须唯一；冲突或重复是配置/
   provider 错误，在写前失败。
5. 先聚合 raw values，再对全部目标 scope 调 N03-F10 读取 baseline；not-found 表示首次采集，使用零 raw/
   空 boot baseline，不是 fallback。其他 read failure 在任何写入前停止。
6. 对每个 scope 的 uplink/downlink 分别调 N05-F03。已有 baseline 的 boot ID 与当前值不同时
   `bootChanged=true`；boot 变化或同 boot `currentRaw < lastRaw` 都令 `delta=currentRaw`，保留 XUI 历史累计。
   用户主动 cycle reset 不修改 raw baseline，后续仍按同一规则计算。
7. node scope 使用本次全部 inbound raw/delta 与 outbound raw/delta 的各自总和，调 N05-F05 得到独立
   `cycle_delta`。N03-F12/N05-F04 必须先修正为原子接受
   `scope + directional_delta + cycle_delta + current_raw + boot_id`：client/inbound/outbound 的
   `cycle_delta=uplink_delta+downlink_delta`；node 的 `cycle_delta=ComputeNodeUsage(...)`。不得把 node usage 塞进
   某个 directional total。
8. 以 canonical `(scope_type, scope_id)` 排序后逐行调 N05-F04，node row 最后。每行由 N03-F12 单条 SQLite
   statement 原子累计 totals/cycle 并替换 raw+boot baseline。首次 write failure 立即停止，不重试、不继续后续
   行；已提交行保留，未提交行保持旧 baseline，下次采集据此自然补齐，不清空或回滚已提交历史。

`QueryStats`、boot、policy 和 baseline reads 是本次调用的 all-or-error provider 阶段；不建立多层 error
wrapper、内部 retry、全表事务或复杂补偿。错误保留原 provider cause，并只增加 N05-F01/phase 上下文。

## TrafficCollectReport

只保留 scheduler/shutdown diagnostics 与后续 telemetry 判断本次采集结果所需字段：

```text
TrafficCollectReport {
  raw_stats: int
  ignored_stats: int
  counters_updated: int
  committed_node_usage_delta: int64
  boot_changed: bool
}
```

- `raw_stats`：N04-F06 成功返回的 raw entry 数；query 前失败为 0。
- `ignored_stats`：因 name 不识别或 identity/tag 无映射而跳过的 raw entry 数；不会包含已识别但随后失败的项。
- `counters_updated`：本次已由 N03-F12 成功提交的 distinct scope rows；error 返回时可为部分值。
- `committed_node_usage_delta`：仅 node row 成功提交后设置为该行本次 `cycle_delta`，否则为 0。
- `boot_changed`：至少一个已有 baseline 与本次 boot ID 不同时为 true；首次采集不算 boot change。

不加入 timestamp、duration、mode、boot ID、identity 明细、总量快照、错误数组、价格/账单、UI 状态、审计字段
或 future metadata。N01-F03/N01-F06 只需要成功/error 与可记录的简短 report；N05-F07/N10-F04 后续 telemetry
从持久化 counters 读取完整 snapshot，不复制 report 为第二份状态。

## Prerequisites、Worker 与验证

N05-F01 只有在以下产品 provider correction 全部合入并被真实调用链消费后可启动：

1. PM04 实现 GlobalClient/Binding repository 与 C09-F08 typed read view，并明确 display/credential/stat identity
   分离；PM05/PM06 最终 Xray JSON 使用同一 `xray_user_stat_identity`，in/out 使用与文档映射一致的 tag。
2. C23-F09 生成含 mode 与三类 identity map 的完整 `TrafficPolicyDocument`；N08-F04→N03-F23 完整持久化，
   N03-F24 单次返回 typed collection policy。
3. N03-F12/N05-F04 correction 支持独立 `cycle_delta`；N05-F01→N03-F10 direct edge 已进入 active catalog。
4. N04-F06、N04-F10、N05-F02/F03/F05 与修正后的 N03-F10/N03-F12/N03-F24/N05-F04 均在 fresh main 可用。

完成上述 prerequisites 后，N05-F01 仍是一个 PM10-owned、5-point、单 Function Worker；允许产品路径只有
`internal/node/traffic/**` 及其 PM10 task/current 文档。最小验证使用 typed fakes 证明 exact call count/order、
policy/boot/query/baseline/write failure 停止点、首次 baseline、unknown identity ignore、boot change、same-boot
reset、三种 node mode、deterministic partial write report，以及真实 N03-F10/N03-F12 repository-shaped integration。
不得在本 Worker 顺带实现 scheduler、shutdown、quota/enforcement、policy apply/build、PM04 repository、
compiler、telemetry、retry/fallback 或 Agent startup composition。

## Fresh evidence 与 Reference

- main code：PM05 `internal/xraymodel/ir/types.go` 明确 `ClientID/GlobalClient.ID` 是稳定 identity，`Email/Name`
  仅 display；PM10 `stat_name.go` 返回 Xray name 中间 identity，`repository.go` 当前 hard-code cycle sum；PM04
  产品目录/迁移不存在。
- GitHub：PM10 tracking #715 OPEN；N05-F02 #716/#717（merge `32231e1`）、N05-F03 #722/#723
  (`6c4161f`)、N04-F06 #734/#739 (`1083beb`)、N04-F10 #753/#754 (`297dc07`) fresh CLOSED/MERGED。
- 官方 `XTLS/Xray-core`：`v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`；精确读取
  `app/dispatcher/default.go`、`app/proxyman/inbound/always.go`、`app/proxyman/outbound/handler.go`、
  `app/stats/command/command.go`。采用 user counter 使用 `MemoryUser.Email`、in/out 使用 tag、QueryStats
  `strings.Contains` 与 reset 语义；拒绝把官方 `email` 名称解释为 XUI display email 或 database ID。
- `MHSanaei/3x-ui@3883882726b708e8b3984b14152db8595d628c01`：精确读取
  `internal/database/model/node_client_traffic.go`、`client_global_traffic.go`、
  `internal/sub/service_orphaned_stats_test.go`。只观察其以 email 关联 traffic 的常见做法；因 XUI 有独立
  Global Client ID、多 Node binding 与 display 字段，拒绝复制 email-as-primary-identity 模型。
- 未读取 `remnawave/panel` 产品文件：current 代码、官方 Xray 与 3x-ui focused evidence 已足够，本次不需要
  用中心对象关系 Reference 扩大调查。

## 跨授权路径交接

本 Review 不修改 PM05/PM06/PM08 文档。Supervisor 后续启动相应 PM 时应把以下精确合同交给 owning PM：

- PM05/PM06：`ir.GlobalClient.ID`、最终 Xray user `email` 与 inbound/outbound tags 必须产出上述 identity map；
  display fields 不参与。
- PM08：N08-F04 与 N03-F23 必须 apply/store 完整 typed document，而不是只保存 mode；Apply 仍不清零 usage。

在这些 handoff 与 PM10 provider corrections 合入前，PM10 README/tracking 必须保持 N05-F01 blocked；文档或
fake schema 本身不算 prerequisite 完成。
