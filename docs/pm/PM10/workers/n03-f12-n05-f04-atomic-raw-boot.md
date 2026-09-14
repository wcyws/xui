# N03-F12 / N05-F04 — Atomic raw and boot baseline correction

任务：修正 `N03-F12 CounterRepo.AddDelta` 与 `N05-F04 ApplyCounterDelta` 的同一 cohesive seam，使一次成功 collection 的 directional delta、新 raw uplink/downlink baseline 与 Xray boot identity 原子提交。

包含 Function IDs：N03-F12、N05-F04。Function Issue #759；PM tracking #715；唯一 branch `pm10/n03-f12-n05-f04-raw-boot-759`；只允许一个产品 PR。

当前缺口：现有 `AddDelta` 的单条 SQLite upsert 只累加 totals/cycle，明确保持 `last_raw_uplink`、`last_raw_downlink`、`xray_boot_id` 不变；现有 `ApplyCounterDelta` 只传 scope/delta。因此 N05-F01 无法原子闭合 baseline read → delta compute → new baseline write。

要求的数据流：exact `TrafficScope` + directional `TrafficDelta` + current raw uplink/downlink + current Xray boot ID → `CounterService.ApplyCounterDelta` → `CounterRepo.AddDelta` → 单条 SQLite insert/upsert 同时累加 totals/cycle、替换 raw/boot baseline → 返回同一 statement committed `TrafficCounter`。

最小行为：首次 insert 与 conflict update 都写入所给 raw/boot；既有 repository error code/event/cause 保持，service 直接透传，不增加 wrapper、日志、retry、fallback、理论校验、schema/migration 或无需求抽象。若改变 public signature/type，先向 PM 报告 exact compatibility impact；仓内 call sites fresh 核验后走最小 seam，不扩张产品含义。

允许代码：`internal/node/state/counters/**`、`internal/node/traffic/counter_service.go`、`internal/node/traffic/counter_service_test.go`。允许文档：本文件与 PM10 README 的本任务 current；按相关性整理/归档并同步索引，只有真实相关历史才迁移。不得修改其他 PM owned code/current、active catalog、source、core migration composition 或 Zcode。

最小证明：SQLite/repository/service tests 证明 exact scope、insert/update 的 delta totals/cycle 与 raw/boot 同一 committed row、returned equals persisted，以及 repository failure identity/cause 经过 N05-F04 不丢失。运行 focused test/vet、gofmt、fixed-head diff/path check；完成 fixed-head Standards + Spec review。

不在本任务：N03-F10、N05-F01、policy reader、user→client/report contract、PM08 provider、scheduler/Agent runtime、quota/enforcement、Controller/UI、shared migration wiring。

启动按 [docs/README 唯一链](../../../README.md#唯一启动链)及 [PM/Worker 路由](../../../routes/PM_INDEX.md)执行；按相关性读取本任务与直接依赖。模型、权限、实际 assigned cwd、自有配置认证和 Git/GitHub 生命周期统一按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)及 [GITHUB](../../../core/GITHUB.md)核验，不沿用旧账号、目录或 Session 指令。

## Final evidence

- 实现 head `7b471acec525f868b16f74d6509ee2f0761f2636`；PR #760 与最终 lifecycle 查 GitHub/Git，不在本文件保存动态状态。
- `TrafficScope`、`TrafficDelta`、`TrafficCounter` 表示不变；repo/service seam 追加 raw uplink/downlink 与 boot ID。exact scope + delta + raw/boot 经单条 SQLite upsert 同时累加 totals/cycle、替换 baseline 并返回 committed counter；service 透传 repository error identity/cause。
- focused state/traffic tests、vet、gofmt、diff/path check 已通过。N05-F01 orchestration、policy reader、identity/report、scheduler/runtime、quota/enforcement 和 UI 不属于本交付。
