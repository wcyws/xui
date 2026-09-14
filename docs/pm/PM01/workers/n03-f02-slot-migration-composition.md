# N03-F02：领域 migration 显式组合证据

当前 runner 合同见 [MigrateStateDB](n03-f02-migrate-state-db.md)。`internal/node/state/core/migrate.go` 显式组合 core、traffic、slots providers，统一排序并逐 migration 提交；repository 不隐式迁移或建第二套 metadata。PM08 的 slots provider 已包含 v6 单运行状态，当前结果不再是 A/B pair。

## 固定版本验证来源

[Issue #794](https://github.com/wcyws/xui/issues/794)、[PR #795](https://github.com/wcyws/xui/pull/795)，tracking [#21](https://github.com/wcyws/xui/issues/21)。实现 `a03e414685292c5ca1eefe8689e23cba326ca7cd`；legacy upgrade 补测 `35446c3a1ffb8c1a0f7a61ca590c5754f91c7490`；accepted head `3d3f486b2c0ec140205a4337f7e94a1da1aa58fa`；merge `fff482d9266e1b9135f38a83b372804ce68e6435`。

当次只修改 `internal/node/state/core/migrate.go`、`migrate_test.go` 和本说明；保留 definitions 校验、版本排序、逐项事务、幂等、版本/名称冲突与 cause，不复制 PM08 SQL。

当次 v1+v4 版本证明 fresh DB 的 core/slot metadata 与 A/B empty seed；从仅 v1 且含 `legacy.key` 的旧库只补 v4，保留旧值；replay/reopen 不重置数据。这是升级路径的固定版本证据，不是当前 schema 或恢复旧 Slot 产品流程的指令。

首轮 `c30ac607856dbaf4b1fcad371df5d699c0bdf55a` 缺少真实 legacy core-only replay 证明，由上述补测闭合。PM 当次运行 core/slot migration/repository tests、对应 race、vet、format/diff/path 检查通过；无新增技术债。后续 v6 的当前升级/回滚与数据保留证明见 README 的[单运行状态交接](../README.md#单运行状态-migration-交接1182)。
