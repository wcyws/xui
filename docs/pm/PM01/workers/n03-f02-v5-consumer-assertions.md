# N03-F02：v5 consumer 断言修正证据

本次历史修正仅更新 `internal/node/state/core/migrate_test.go`，未改变 production runner、provider、事务或数据保留行为。当前版本与组合合同见 [MigrateStateDB](n03-f02-migrate-state-db.md)，最新消费者使用 v6 单运行状态。

## 固定版本验证来源

[PR #826](https://github.com/wcyws/xui/pull/826)，关联 [#817](https://github.com/wcyws/xui/issues/817) 与 tracking [#21](https://github.com/wcyws/xui/issues/21)。实现 `b657f405d51e92b46689f94266e6e359c1d36b82`；证据 `f066c004a48a4692a7121938e1978efdbb806639`；accepted head `8a25a93d6d44019694a6f2621564d70ed0aa62a0`；merge `280a5a474b7180bf03c985be0ac233aa176624df`。

当次 fresh/retry 验证 core v1、traffic v2/v3、slots v4、traffic full-policy v5 的排序与 metadata；historical v1+v4 只补 v2/v3/v5，second run/reopen/replay 为 no-op，保留 node metadata 与当时 Slot seed。所有版本/名称断言使用 provider 常量，未建立第二版本合同。

当次 `go test ./internal/node/state/core -run '^TestMigrateStateDB_' -count=1`、core package/race/build/vet、trafficpolicy package、gofmt/diff/path 检查通过。基线 `1703a637bce8de1a4a0e8370ac8cfd3333b3ed22` 的差异仅该测试文件与本说明；没有业务删除或新增技术债。

v5 是该次验收范围，不能再作为当前 schema 上限。v6 消费断言已由 [#1184](https://github.com/wcyws/xui/pull/1184) 同步；升级继续保留 node meta、traffic/policy 数据，旧 active 只迁为未核实来源，不伪造运行成功。
