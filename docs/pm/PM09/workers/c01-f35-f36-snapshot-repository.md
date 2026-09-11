# C01-F35/C01-F36 — persisted Node Snapshot repository

任务：实现 `SnapshotRepo.UpsertLatest(ctx, snapshot)` 与 `SnapshotRepo.GetLatest(ctx, nodeID)` 的最小不可分 repository pair。

目标：为 Dashboard readiness 保存并读取每个已配置 Node 唯一、可信、单调不倒退的最新观测；本任务不接 production composition。

包含的 Function IDs：`C01-F35`、`C01-F36`。二者共用一个 type/schema，且 C01-F35 的持久化、重开与“不覆盖 latest”只能经 public C01-F36 seam 验证，因此不可再拆。

输入/输出与调用接口：

- `telemetry.NodeSnapshot { NodeID string; State NodeSnapshotState; ObservedAt time.Time }`；JSON key 固定 `node_id/state/observed_at`。
- `NodeSnapshotState` 只接受 `ready`、`not_ready`、`offline`。Node ID 必须非空且无首尾空白；观测时间必须非零并规范为 UTC。
- `UpsertLatest` 首次插入；严格更晚观测替换；同时间同状态幂等；更早观测或同时间不同状态返回 `CodeConflict` 且不覆盖。
- `GetLatest` 精确 Node ID 查询并返回 UTC 时间；缺少 Snapshot 返回 `CodeNotFound`。
- event 固定 `SNAPSHOT_REPO_UPSERT` / `SNAPSHOT_REPO_GET`；infra code 固定 `snapshots.repo_upsert_failed` / `snapshots.repo_get_failed`。invalid input 为 `CodeInvalid`；nil dependency 为 `CodeUnavailable`；upsert 的 Node FK 缺失为 `CodeNotFound`；其他 SQL/scan/time 错误保留 cause。

SQLite：migration `2007/create_node_snapshots`；表只含 `node_id TEXT PRIMARY KEY`、`state TEXT NOT NULL CHECK (state IN ('ready','not_ready','offline'))`、`observed_at TEXT NOT NULL`；`node_id` 外键引用 `nodes(id) ON UPDATE RESTRICT ON DELETE CASCADE`。无额外列、表、index、registry 或隐式 migration。

Freshness/aggregate handoff：后续 C28-F01 使用固定 90 秒 freshness。无配置 Node、任一 Snapshot missing/invalid/future/stale、读取失败或 provenance 不可信均 `unavailable`，且 unavailable 优先；完整 fresh 集合中任一 `offline|not_ready` 为 `not_ready`，否则 `ready`；source time 取最早观测。Task/C06-F09 不参与。

主要代码路径：`internal/controller/telemetry/snapshot.go`、`internal/controller/store/snapshots/**`、`migrations/controller/snapshots/**`。

允许修改的代码路径：同主要代码路径。

允许修改的文档路径：本文件。PM README/tracking 由 PM 管理，Worker 不修改。

禁止路径：`web/**`、`cmd/xpanel-controller/**`、`internal/controller/app/**`、`internal/controller/httpapi/**`、PM00 task/store/composition、C02-F58、其他 PM/Node path、catalog/global current、aliases/fallback/mock/fake-ready。

Reference 文件：只使用 PM 已冻结结论；无需读取外部源码。Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`、1Panel `2fcfe56a30a1c30ff29be2666dc082f5c7c61291`，以及 manifest 中既有 3x-ui/remnawave 证据；拒绝 callback/商业拓扑。

完成后如何证明行为：按 vertical RED→GREEN，通过 public repository seams 与真实 migrated temp SQLite 验证 schema migration/idempotence/rollback、insert/get、newer replace、equal idempotence、stale/conflict 不覆盖、missing Node/Snapshot、invalid/nil dependency/closed DB cause、reopen persistence；运行 focused packages、changed Go packages `go vet`、`gofmt`、`git diff --check`、exact allowlist。禁止 private-helper/call-count 测试与无关矩阵。

修改链路、调用关系与数据流闭环：本 pair 是 `C01-F35/C01-F36 → C28-F01 → C02-F58 → C29-F01` 的 repository provider；PM00 production migration/composition 是独立后续 gate。

GitHub PM issue / Worker issue：[#805](https://github.com/wcyws/xui/issues/805) / [#1148](https://github.com/wcyws/xui/issues/1148)。branch `pm09/c01-f35-f36-snapshot-repository`，baseline `a24a743de595057ff96ae345088fe20205fbe4f1`。

明确允许但尚未完成的技术债及退出条件：无。

不在本任务处理：C28-F01 service、C02-F58、PM00 migration registration/composition、polling/collection/parser、Task、Web、其他 Function。

文档整理：Worker 只维护本任务证据并删除作废描述；PM 负责 README、tracking、PR、Issue 和生命周期收口。

上下文规则：完整遵守 `docs/README.md` 唯一启动链；Worker 读本 task、目标代码与关联 Issue/PR。历史精确对象仅 `docs/archive/2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md` 和 `docs/archive/2026-09-11_USER_REFERENCE_FIRST_UNAVAILABLE.md`，但本实现无需恢复其他历史。

路径隔离：项目代码、项目文档和 Git 修改只在 App 分配的独立 assigned worktree；可正常只读调用机器级工具和公共 skill。不得进入/修改其他 Role worktree、读取其未提交 diff，或读取/修改个人 Codex 认证、token、memory。保留当前 Linux 用户自己的 `HOME`/`CODEX_HOME`，具 root 权限但不切换用户。

启动核验：fresh 报告 task/session、model/reasoning、runtime、用户/uid/HOME/CODEX_HOME/root capability、filesystem/approval、cwd/独立 worktree、clean/branch/baseline/origin/main、GitHub identity、live Issue/PR/branch/code/catalog；失败立即回 PM，不创建替代链。

文档冲突：无；发现真实冲突时写明路径、事实和影响后报 PM，不自行猜测。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。

## 实现与验证证据

- `internal/controller/telemetry/snapshot.go` 现在提供唯一三字段 `NodeSnapshot` 与严格三值 `NodeSnapshotState`，并固定 `node_id/state/observed_at` JSON keys。
- `internal/controller/store/snapshots/**` 通过 caller-owned `*sql.DB`/`TxRunner` public seams 实现插入、严格更新、相等幂等、旧/冲突观测拒绝和精确读取；不接 production composition。
- `migrations/controller/snapshots/**` 提供 `2007/create_node_snapshots`，仅三列、固定 CHECK 与 Node cascade FK；真实 SQLite migration runner 已验证 fresh definitions、rollback metadata、重跑 idempotence。
- TDD slices 已分别提交：`0693fbb` migration、`3029fec` type/basic repository、`4432b2b` monotonic latest、`dbcbef1` typed failure behavior、`edb5d66` migration rollback evidence。
- 测试使用真实 migrated temporary SQLite，并通过 `UpsertLatest`/`GetLatest` 观察持久化、reopen、latest 不覆盖与 typed invalid/unavailable/not-found/conflict/infra causes；未使用 private-helper、call-count、mock/fake-ready。
- Ready gate（2026-09-11）已通过：`go test -count=1 ./internal/controller/telemetry ./internal/controller/store/snapshots ./migrations/controller/snapshots`、changed Go packages `go vet`、gofmt clean、`git diff --check`；`cfafba7...HEAD` exact allowlist 仅包含本 task 文档与三处指定代码路径。
- 固定 product baseline `a24a743...HEAD` 的 Standards/Spec 双轴 review 已完成；zero persisted timestamp finding 已由 `93fd84f` 修复并重验。Review 同时记录的 `docs/pm/PM09/README.md` 属于预先存在的 `cfafba7` PM setup 变更，Worker 未改动且不触碰 PM-owned 文件。
- 原唯一分支 PR：[#1150](https://github.com/wcyws/xui/pull/1150)，目标 `main`，保持 Open 交 PM 验收；Worker 不合并、关闭 Issue 或回收 branch/worktree。

## PM 验收

- PM 在 exact Worker head `770d8d727f6f41f4bccf9f6289fb14f82a877c2d` 独立核对全 diff、实现、错误与数据流，并 fresh 重跑 focused tests、changed-package vet、gofmt、`git diff --check` 和 Worker exact allowlist，全部通过。
- PM 以 product baseline `a24a743de595057ff96ae345088fe20205fbe4f1` 对同一 fixed head 再做 Standards/Spec 双轴只读复核，结果均为 PASS / 0 finding；无剩余 blocker 或明确技术债。
- merge/Issue/branch/Session/worktree 的动态收口证据只写 GitHub tracking 与 fresh lifecycle，不在本 task 文件预写 SHA。
