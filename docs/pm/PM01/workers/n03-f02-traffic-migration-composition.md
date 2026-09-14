# N03-F02：traffic provider 组合证据

当前 runner 合同见 [MigrateStateDB](n03-f02-migrate-state-db.md)。`MigrateStateDB` 接收 caller-owned DB，显式组合 `migrations/node/{core,traffic,slots}.Definitions()`；排序、逐项事务和 metadata 仍由 PM01 runner 唯一负责，traffic schema/policy 由 PM10 负责。repository 不隐式 migrate/repair/seed/close。

## 固定版本验证来源

[Issue #817](https://github.com/wcyws/xui/issues/817)、[PR #818](https://github.com/wcyws/xui/pull/818)，tracking [#21](https://github.com/wcyws/xui/issues/21)。基线 `21ea2876378f9487a9d803eea0b43cdf18f5d282`；实现 `629cc40`；证据 `b738030e5d371fe38f619df8456dd5d66fbdf0ee`；accepted head `a94e49ffbbb7e05834bfc1023664b1cffb88ca8e`；merge `89f97d2650d6f725aea598f609fb693605fec255`。

当次只修改 `internal/node/state/core/migrate.go`、`migrate_test.go` 与本说明，未改 SQL、provider、版本名称、事务或错误语义。v1-v4 当次验证包含：

- fresh runner 建立 node_meta、traffic_counters、current_traffic_policy 和当时的 core_slots，metadata 精确对应 v1-v4。
- 历史 v1+v4 DB 只补 v2/v3，保留 node metadata 与当时 active Slot；replay/reopen 不改变已存数据。
- 同库 public counter `Get` 返回正常 ErrNotFound/sql.ErrNoRows 而非缺表；`AddDelta/Get` 与 policy `ReplaceCurrentTrafficPolicy/CurrentNodeUsageMode` 成功。
- `go test ./internal/node/state/core`、对应 race/vet、gofmt、diff/path 检查通过，无实现遗留债。

上述 v4 状态仅为该提交的保全/升级证据。当前 traffic provider 另含 v5，slots provider 另含 v6；生产 runner 返回 v6，最终使用 running_config，不以旧 A/B 或 CurrentVersion=4 断言约束当前消费者。
