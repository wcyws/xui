# PM09 — Telemetry, Events & Dashboard Read Models

- 范围：42 Functions / 113 Points；tracking [#805](https://github.com/wcyws/xui/issues/805)。
- 负责：Controller telemetry/dashboard/snapshot 与 Node metrics/events/telemetry IPC。
- 不负责：Quota/enforcement、Draft 和部署执行。

## Current

- Active task/Worker：无。C28-F01 concrete persisted Dashboard readiness reader 已由 [#1153](https://github.com/wcyws/xui/pull/1153) 交付；Function [#1152](https://github.com/wcyws/xui/issues/1152)，任务与 Worker 证据见 [`workers/c28-f01-persisted-summary-reader.md`](workers/c28-f01-persisted-summary-reader.md)。
- 最小 `NodeSnapshot` 固定为 `NodeID string`、`State ready|not_ready|offline`、`ObservedAt time.Time`；共享类型唯一落在 `internal/controller/telemetry/snapshot.go`。SQLite migration 固定 `2007/create_node_snapshots`，表 `node_snapshots(node_id PRIMARY KEY, state, observed_at)`，`node_id` 外键指向 `nodes(id)` 并随 Node 删除；不新增第二表、额外字段、index、alias 或 fallback。
- C01-F35 严格保留 latest：更晚观测替换；完全相同时间与状态幂等；更早观测或相同时间但状态冲突返回 typed conflict 且不覆盖。C01-F36 精确按 Node ID 读取，缺少 Snapshot 返回 typed not-found；invalid/unavailable/infrastructure failures 沿用现有 DomainError 风格并保留 cause。
- C28-F01 freshness 固定 90 秒（active catalog 默认 30 秒 polling 的三个周期）。无配置 Node、任一 Snapshot 缺失/不完整/来自未来/超过 90 秒、provider/read failure 或 provenance 无法证明均为 `unavailable`，且优先级高于其他 Node 的 offline/not-ready；仅完整 fresh 集合中任一明确 `offline|not_ready` 才为 `not_ready`，其余全 `ready` 才为 `ready`。`source.observed_at` 取参与可信集合的最早时间，`generated_at` 取聚合时间。
- Reference：Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 提供 last-seen/last-check 与多上报周期判定证据；1Panel `2fcfe56a30a1c30ff29be2666dc082f5c7c61291` 提供真实 `shotTime` 与 Dashboard 观测加载失败返回错误证据；既有 3x-ui/remnawave 证据仅支持显式节点状态与多节点聚合。不复制 callback、商业拓扑或无关字段。
- 最短调用链冻结为 `C01-F35/C01-F36 → C28-F01 → C02-F58 → C29-F01`；PM00 单独负责 production migration/composition injection，PM16 只消费 HTTP。Task/C06-F09 不得接回 summary。
- production `MigrateStateDB` 依次组合 v1–v5；N10-F03 经 N07-F01 读取 SlotPair，真实 migration → repository → service → collector 闭环由测试证明。
- Dashboard summary read-side、shared route、production REST consumer 与 HTTP lifecycle 已交付；缺少可信 provider/read model 时诚实返回 `503 UNAVAILABLE`，不伪造状态。
- C01-F35/F36 PM fixed-head 验收已通过：Worker exact code/evidence head `770d8d727f6f41f4bccf9f6289fb14f82a877c2d`；focused tests、changed-package vet、gofmt、diff check 与 exact allowlist fresh PASS；Standards/Spec 双轴均 0 finding。review 发现的 persisted zero timestamp 缺口已在原分支修复并重验；无 blocker 或明确技术债。
- C28-F01 PM fixed-head 验收已通过：Worker exact handoff head `5aa9d2e069b4766172388f682e2462a4f7f909f6`；`go test -count=1 ./internal/controller/dashboard ./internal/controller/httpapi/dashboard`、dashboard vet、gofmt、diff check 与 exact setup allowlist fresh PASS；修复后 Standards/Spec 双轴均 0 finding，无 blocker 或明确技术债。
- C28-F01 concrete reader 必须同时使用 C01-F10 `NodeRepo.List(empty NodeFilter)` 的配置 Node 全集与 C01-F36 `GetLatest`；只枚举 snapshot 行会漏掉尚无 Snapshot 的新配置 Node 并违反 unavailable 裁决。此只读依赖不修改 PM02 代码或输出 DTO。
- concrete reader 只实现 `internal/controller/dashboard/**` read model；production migration registration/composition 仍由 PM00 单独接入。polling/collection/parser、N05-F01、C23-F09、其他 telemetry collectors 和 quota 不在本任务。
- Dashboard polling 合同来源如需追溯，按需读取 [`../../archive/2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md`](../../archive/2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md)。

Session、SHA、测试与分支回收只查 Worker、Git 与 GitHub。
