# N03-F12 — CounterRepo.AddDelta

## 当前接口与数据流

```go
AddDelta(scope TrafficScope, directionalDelta TrafficDelta,
    cycleDelta, rawUplink, rawDownlink int64, xrayBootID string) (TrafficCounter, error)
```

实现 `internal/node/state/counters/repository.go`；直接 caller 为 N05-F04。`TrafficScope{Type, ID}` 的类型为 `node|inbound|client|outbound`，`TrafficDelta{Uplink, Downlink}` 为 int64 bytes。一次 SQLite `INSERT ... ON CONFLICT ... DO UPDATE ... RETURNING` 按精确 scope 插入或累计：

- `UplinkTotal += directionalDelta.Uplink`、`DownlinkTotal += directionalDelta.Downlink`；
- `CycleUsage += cycleDelta`，不在 repository 内固定为 directional sum 或重算模式；
- 同时替换 `LastRawUplink`、`LastRawDownlink`、`XrayBootID` 和 `UpdatedAt`，返回同一 statement 的 committed row。

node 的 cycleDelta 由未来 caller 采用 [N05-F05](n05-f05-compute-node-usage.md) 的结果；其他计数 scope 按 directional sum 传入。原子写回和独立 cycle 的现行证明见 [N03-F12/N05-F04 修正](n03-f12-n05-f04-independent-cycle-delta.md)。未来 N05-F01 的完整采集链仍缺。

schema 位于 `migrations/node/traffic/migrations.go`，production `core.MigrateStateDB` 已组合该域 migration；repository 只绑定调用方的已迁移 DB。稳定 event 为 `COUNTER_REPO_DELTA`，failure code 为 `node.counter_repo_delta_failed`，写入/返回失败保留 cause；没有 retry/fallback。event 不等于 DomainError code。

## 初次交付的固定证据

[Issue #742](https://github.com/wcyws/xui/issues/742) / [PR #743](https://github.com/wcyws/xui/pull/743)，merge `ff8b7bda2ced85f7678f9170a7c4821665f0e9a2`；基线 `3642e1396ded5ddc0f37744e8d3792f1725df189`、实现 `2678909`。产品文件为 repository、对应测试和 traffic migration。

该版本的 SQLite 验证证明首次创建、重复累计、scope 隔离、原子性/并发不丢增量、reopen、RETURNING 与持久行一致。`go test -count=1 ./internal/node/state/core ./internal/node/state/counters ./internal/node/traffic ./migrations/node/core ./migrations/node/traffic`、新增包 vet、gofmt、diff/path check 通过。原全仓运行只在 `internal/node/ipc/common` 的 `TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe` 失败并单独复现；这是固定版本环境证据，不是当前 blocker。

初次交付验证不能替代后来 raw/boot、独立 cycle 的证明；当前调用使用上方完整签名。

验证记录对应所列固定交付版本；本轮仅文档核对，未重跑产品测试。当前领域目标、缺口与完整索引见 [PM10 README](../README.md)。
