# C01-F35/C01-F36 — persisted Node Snapshot repository

任务：实现 `SnapshotRepo.UpsertLatest(ctx, snapshot)` 与 `SnapshotRepo.GetLatest(ctx, nodeID)` 的最小不可分 repository pair。

目标：为 Dashboard readiness 保存并读取每个已配置 Node 唯一、可信、单调不倒退的最新观测；repository 本身不负责 production composition；现行装配见下方消费链。

包含的 Function IDs：`C01-F35`、`C01-F36`。二者共用一个 type/schema，且 C01-F35 的持久化、重开与“不覆盖 latest”只能经 public C01-F36 seam 验证，因此不可再拆。

输入/输出与调用接口：

- `telemetry.NodeSnapshot { NodeID string; State NodeSnapshotState; ObservedAt time.Time }`；JSON key 固定 `node_id/state/observed_at`。
- `NodeSnapshotState` 只接受 `ready`、`not_ready`、`offline`。Node ID 必须非空且无首尾空白；观测时间必须非零并规范为 UTC。
- `UpsertLatest` 首次插入；严格更晚观测替换；同时间同状态幂等；更早观测或同时间不同状态返回 `CodeConflict` 且不覆盖。
- `GetLatest` 精确 Node ID 查询并返回 UTC 时间；缺少 Snapshot 返回 `CodeNotFound`。
- event 固定 `SNAPSHOT_REPO_UPSERT` / `SNAPSHOT_REPO_GET`；infra code 固定 `snapshots.repo_upsert_failed` / `snapshots.repo_get_failed`。invalid input 为 `CodeInvalid`；nil dependency 为 `CodeUnavailable`；upsert 的 Node FK 缺失为 `CodeNotFound`；其他 SQL/scan/time 错误保留 cause。

SQLite：migration `2007/create_node_snapshots`；表只含 `node_id TEXT PRIMARY KEY`、`state TEXT NOT NULL CHECK (state IN ('ready','not_ready','offline'))`、`observed_at TEXT NOT NULL`；`node_id` 外键引用 `nodes(id) ON UPDATE RESTRICT ON DELETE CASCADE`。无额外列、表、index、registry 或隐式 migration。

Freshness/aggregate handoff：已交付的 C28-F01 使用固定 90 秒 freshness。无配置 Node、任一 Snapshot missing/invalid/future/stale、读取失败或 provenance 不可信均 `unavailable`，且 unavailable 优先；完整 fresh 集合中任一 `offline|not_ready` 为 `not_ready`，否则 `ready`；source time 取最早观测。Task/C06-F09 不参与。

实现路径：`internal/controller/telemetry/snapshot.go`、`internal/controller/store/snapshots/**`、`migrations/controller/snapshots/**`。原 leaf 交付范围不包含 command、HTTP、Web、polling/parser 或 Task。

Reference 文件：按 [参考项目与提问顺序](../../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)先实际阅读适用源码、模板与调用流程，结合已冻结合同择优并记录来源；不以已有 PM 结论免除实际阅读。Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`、1Panel `2fcfe56a30a1c30ff29be2666dc082f5c7c61291`，以及 manifest 中既有 3x-ui/remnawave 证据；拒绝 callback/商业拓扑。

原交付验证范围：通过 public repository seams 与真实 migrated temp SQLite 验证 schema migration/idempotence/rollback、insert/get、newer replace、equal idempotence、stale/conflict 不覆盖、missing Node/Snapshot、invalid/nil dependency/closed DB cause、reopen persistence；实际通过记录见下方。

修改链路、调用关系与数据流闭环：本 pair 是 `C01-F35/C01-F36 → C28-F01 → C02-F58 → C29-F01` 的 repository provider；PM00 已在 `app/migrations.go` 注册 2007，command 用同一 DB 构造 NodeRepo/SnapshotRepo 与 PersistedSummaryReader，并经 BuildController 注入 Services。采集写入与 polling/parser 编排仍未闭合。

GitHub PM issue / Worker issue：[#805](https://github.com/wcyws/xui/issues/805) / [#1148](https://github.com/wcyws/xui/issues/1148)。branch `pm09/c01-f35-f36-snapshot-repository`，baseline `a24a743de595057ff96ae345088fe20205fbe4f1`。

明确允许但尚未完成的技术债及退出条件：无。

不在本任务处理：C28-F01 service、C02-F58、PM00 migration registration/composition、polling/collection/parser、Task、Web、其他 Function。

## 实现与验证证据

- `internal/controller/telemetry/snapshot.go` 现在提供唯一三字段 `NodeSnapshot` 与严格三值 `NodeSnapshotState`，并固定 `node_id/state/observed_at` JSON keys。
- `internal/controller/store/snapshots/**` 通过 caller-owned `*sql.DB`/`TxRunner` public seams 实现插入、严格更新、相等幂等、旧/冲突观测拒绝和精确读取；repository 不承担资源装配。
- `migrations/controller/snapshots/**` 提供 `2007/create_node_snapshots`，仅三列、固定 CHECK 与 Node cascade FK；真实 SQLite migration runner 已验证 fresh definitions、rollback metadata、重跑 idempotence。
- TDD slices 已分别提交：`0693fbb` migration、`3029fec` type/basic repository、`4432b2b` monotonic latest、`dbcbef1` typed failure behavior、`edb5d66` migration rollback evidence。
- 测试使用真实 migrated temporary SQLite，并通过 `UpsertLatest`/`GetLatest` 观察持久化、reopen、latest 不覆盖与 typed invalid/unavailable/not-found/conflict/infra causes；未使用 private-helper、call-count、mock/fake-ready。
- Ready gate（2026-09-11）已通过：`go test -count=1 ./internal/controller/telemetry ./internal/controller/store/snapshots ./migrations/controller/snapshots`、changed Go packages `go vet`、gofmt clean、`git diff --check`；`cfafba7...HEAD` exact allowlist 仅包含本 task 文档与三处指定代码路径。
- 固定 product baseline `a24a743...HEAD` 的 Standards/Spec 双轴 review 已完成；zero persisted timestamp finding 已由 `93fd84f` 修复并重验。Review 同时记录的 `docs/pm/PM09/README.md` 属于预先存在的 `cfafba7` PM setup 变更，Worker 未改动且不触碰 PM-owned 文件。
- 原唯一分支 PR：[#1150](https://github.com/wcyws/xui/pull/1150)，目标 `main`，已合并，merge `f3dd244798f76616800de9eb523376b5ae665ce6`。

## PM 验收

- PM 在 exact Worker head `770d8d727f6f41f4bccf9f6289fb14f82a877c2d` 独立核对全 diff、实现、错误与数据流，并 fresh 重跑 focused tests、changed-package vet、gofmt、`git diff --check` 和 Worker exact allowlist，全部通过。
- PM 以 product baseline `a24a743de595057ff96ae345088fe20205fbe4f1` 对同一 fixed head 再做 Standards/Spec 双轴只读复核，结果均为 PASS / 0 finding；无剩余 blocker 或明确技术债。
- 本轮只复核文档与当前源码/PR metadata，未重跑上述产品测试；领域状态见 [PM09 README](../README.md)。
