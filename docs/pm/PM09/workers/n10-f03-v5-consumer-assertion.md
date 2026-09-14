# N10-F03 — migration consumer 断言修正证据

本文件保留 [#828](https://github.com/wcyws/xui/pull/828) 的独有失败、修复和验收证据；当前 N10-F03 合同见 [单运行配置 collector](n10-f03-collect-slot-snapshot.md)。#1184 已替换旧 collector 和其测试，不能把这里的 v5 固定断言当作当前 migration 目标。

## 原问题与修复

当时 `TestSlotSnapshotCollectorUsesProductionStateComposition` 只预期 core v1 与 slots v4；真实 `MigrateStateDB` 已应用 v1/core、v2/traffic counters、v3/current traffic policy、v4/core slots、v5/full traffic policy，CurrentVersion 为 5。非缓存 focused 命令明确暴露了这一差异。

实现 `d4d11d4` 只将 consumer 断言改为引用现有 migration constants，并验证该版本完整的 applied version/name 顺序及 current v5；没有修改生产代码、migration definitions、schema、其他 state、counter/raw baseline 或业务恢复逻辑。原数据读取链的合同已由 #1184 单运行状态替代，不在此保留双槽执行目标。

- 产品基线：`cae81c5fb438eefeb993737ff769f912f6064a0d`。
- 代码修改仅 `internal/node/metrics/slot_snapshot_test.go`；文档修改仅本文件。
- PR 初始 head：`d3b325d16f4ec135480ee8abe9b5a4f4f05cb2be`；PM 最终 reviewed head：`cff49ef04fa073c89be8d6f8ce275ba4eb45fcec`；merge：`7c5667065044834496bfc10f691fcbbeba33da3e`。
- Function [#806](https://github.com/wcyws/xui/issues/806)，领域 [tracking #805](https://github.com/wcyws/xui/issues/805)。该修正不计为新增 Function/points。

## 固定版本验证

原失败命令及修复后的 focused 复验为：

```sh
go test -count=1 ./internal/node/metrics -run '^TestSlotSnapshotCollectorUsesProductionStateComposition$' -v
```

修复后以下相关包的 `go test -count=1`、`go test -race -count=1`、`go build`、`go vet` 均通过：

```text
./internal/node/metrics ./internal/node/slots ./internal/node/state/core
./internal/node/state/slots ./internal/node/state/trafficpolicy ./internal/node/state/counters
./migrations/node/slots ./migrations/node/core ./migrations/node/traffic
```

gofmt 与 diff-check 通过，PM fixed-head review 无 finding。以上是 #828 对应版本的证据，本轮未重跑；现行 v6 单运行迁移与 collector 的证明由 [PM08 #1182](../../PM08/workers/running-state-1182.md)保存，当前入口见 [PM09 README](../README.md)。
