# N03-F12 / N05-F04 — 独立 cycle delta 与原子写回

## 当前合同

N03-F12 `AddDelta(scope, directionalDelta, cycleDelta, rawUplink, rawDownlink, xrayBootID)` 返回 `(TrafficCounter, error)`。同一 SQLite statement 以 directional delta 累计 uplink/downlink lifetime totals，以独立 `cycleDelta` 累计 `cycle_usage`，并替换 raw uplink/downlink、boot ID 和更新时间；RETURNING 返回已提交行。

N05-F04 `CounterService.ApplyCounterDelta` 按上述参数序列原样、恰一次转发，直接返回 committed row 或原 provider error identity/cause；不重算 mode、不增加 wrapper/retry/fallback。已交付的 N05-F01 对 node scope 传 [N05-F05](n05-f05-compute-node-usage.md) 计算结果，client/inbound/outbound scope 传 directional sum。

N05-F01 → N05-F04 → N03-F12 实际调用链已由 [#1349](https://github.com/wcyws/xui/pull/1349) 闭合。现有 schema 已有 cycle/raw/boot 列，本修正未新增 migration。完整 policy 存取及中心稳定身份/编译映射也已存在，不能从本片原交付范围推断它们尚缺；节点已应用映射、资格、采集调度、跨节点账本与 Agent 主链仍须闭合。

## 固定版本交付与验证

[Issue #813](https://github.com/wcyws/xui/issues/813) / [PR #814](https://github.com/wcyws/xui/pull/814)，tracking [#715](https://github.com/wcyws/xui/issues/715)；基线 `4930c253a9bfb3862eb48438055270e1aabcb803`，产品实现/验收 head `870fdbc7fd4137d291ddb92b251fef5377afca6a`，final reviewed head `9e140c07c666288921a0856c99050678984b4734`，merge `688aa00b5f89ec8fd580e754c15597e186676929`。Issue 已关闭，PR 已合并，原 Worker/分支/临时工作区已收口。

实际产品修改为 `internal/node/state/counters/repository.go`、`repository_test.go`、`internal/node/traffic/counter_service.go`、`counter_service_test.go`；没有 migration 或 workaround。

原启动基线、实现后、PM 独立验收与 merged-main 的 focused `go test -count=1 ./internal/node/state/counters ./internal/node/traffic`、对应 `go vet`、gofmt、diff/path checks 均通过，具体证明：

- insert/update 的 cycleDelta 独立于 directional totals；MAX/SUM/outbound-only 及非 node directional sum 形状；
- raw/boot 与累计值同次提交，returned equals persisted；statement 失败零修改并保留 error cause；close/reopen 持久化；
- service 以可观察 provider 证明全部参数 exact-once 原样转发、committed row 或同一 provider error。

本证据闭合 service/repository，未把未来 caller 或资格执行当作已实现。

验证记录对应所列固定交付版本；本轮仅文档核对，未重跑产品测试。当前领域目标、缺口与完整索引见 [PM10 README](../README.md)。
