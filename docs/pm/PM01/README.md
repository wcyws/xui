# PM01 — Node Platform Foundation

- 建议波次：Wave 1
- 范围规模：24 个 Function ID / 68 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

建立 xnode/xnode-agent、安装布局、Agent 生命周期、UDS common、Node SQLite 核心与 Meta Repository。

## 边界

**负责：**
- `cmd/xnode`
- `cmd/xnode-agent`
- `internal/contracts/command`
- `internal/node/install`
- `internal/node/agent`
- `internal/node/ipc/common`
- `internal/node/state/core`
- `migrations/node/core`

**不负责：**
- Controller 侧节点 CRUD
- 领域 IPC handler
- Xray Slot/流量/证书状态

## 输入与交付

**主要输入：**
- PM00 result/error contracts

**主要交付：**
- 建立 xnode/xnode-agent、安装布局、Agent 生命周期、UDS common、Node SQLite 核心与 Meta Repository。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Node 环境与安装布局** — N00-F01, N00-F02, N00-F03, N00-F04, N00-F05, N00-F06
2. **Agent 生命周期** — N01-F01, N01-F02, N01-F03, N01-F04, N01-F05, N01-F06
3. **UDS/IPC common** — N02-F01, N02-F02, N02-F03, N02-F04, N02-F05, N02-F06, N02-F07
4. **Node DB 与 Meta State** — N03-F01, N03-F02, N03-F03, N03-F04, N03-F05

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| N00 | 6 | N00-F01, N00-F02, N00-F03, N00-F04, N00-F05, N00-F06 |
| N01 | 6 | N01-F01, N01-F02, N01-F03, N01-F04, N01-F05, N01-F06 |
| N02 | 7 | N02-F01, N02-F02, N02-F03, N02-F04, N02-F05, N02-F06, N02-F07 |
| N03 | 5 | N03-F01, N03-F02, N03-F03, N03-F04, N03-F05 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 result/error contracts

**主要调用方：** PM08(2), PM12(2)

**主要被调用方：** PM09(6), PM13(5), PM10(4), PM12(3), PM08(3)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 安装目录与 systemd | `XTLS/Xray-install` | 观察 service user、FHS 和升级布局；Agent/UDS 为 XUI 自有设计 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `N00-F05` — `DetectNodeEnvironment()`
2. `N00-F04` — `CreateNodeDirectories()`
3. `N01-F02` — `LoadAgentConfig()`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：N00 Node Install Foundation（N00-F01..F06）已通过 PR #31 合入 `main`；N03-F01 已通过 PR #56 合入 `main`；N03-F02 已通过 PR #58 合入 `main`；N03-F04 已通过 PR #60 以 merge commit `392b075` 合入 `main`；N03-F01 root-portable test 基线维护已由 PM 验收并以 PR #62 合入 `main`（merge commit `0cae142645ca614fe9a629f166780a06d3380f0a`），Function 完成数不变；N03-F05 Worker correction 已在分支 `pm01/n03-f05-set-meta-66` 完成，Ready PR #67 待 PM/Supervisor 处理
- 当前任务：N03-F05 `SetMeta(key, value)`（issue #66）已在固定代码 head `ca6ab85` 完成 PM findings correction；补齐 rejected insert/no-row 原子性证据，任务证据见 [`workers/n03-f05-set-meta.md`](workers/n03-f05-set-meta.md)
- Active Worker：无；N03-F05 formal Worker 已在 handoff 后停止，分支 `pm01/n03-f05-set-meta-66` 的 Ready PR #67 保持 OPEN、非 Draft 且未合并；不启动 N03-F03 或其他 Function
- Ownership 解释：活动 catalog 与阶段裁决将 Node state core 的 PM/Session 集成交给 PM01；历史 worker package `WP-PM00-015` 与旧 PM00 interface-owner 字段保留为来源事实，本切片只记录差异、不修改 catalog
- 已完成能力：
  - `internal/node/state/core`：`OpenStateDB(path)` 打开 Node 本地 SQLite，DSN 对每个物理连接设置精确 5 秒 busy timeout，返回前在真实连接上建立并验证 WAL/timeout；失败关闭新 DB并返回 `node.db_open_failed`（含 phase/path/cause），成功记录 `NODE_DB_OPEN`；不运行 migration、不创建 schema。
  - `internal/node/state/core` + `migrations/node/core`：`MigrateStateDB(db)` 作为唯一 Node migration runner，v1 `create_node_meta` 只创建 Node 自有 `schema_migrations` 与 `node_meta`；definitions 写前校验，单项 schema/version record 同事务，重跑幂等，version/name 冲突稳定失败，nil/closed DB 保留 cause；与 Controller metadata/runner 完全独立。
  - `internal/node/state/core`：`NewMetaRepository(db).GetMeta(key)` 对 exact 非空 key 严格只读查询 `node_meta` 并逐字节返回值；missing 通过共享 `ErrNotFound` 区分，invalid/nil/closed/SQL 失败均为带 `NODE_META_GET` 的结构化错误且保留底层 cause，不打开、迁移、关闭或修改 DB。
  - `internal/node/state/core`：N03-F05 `SetMeta(key, value)` 复用 caller-owned DB，以单条 SQLite UPSERT 精确写入 key/value 并刷新 `updated_at`；空 value 合法、同值重放幂等，invalid/unavailable/SQL write 失败保持 `node.meta_*` 诊断与 cause，错误和 debug event 不泄漏 value；rejected update 保留旧行，rejected insert 不留下新行。
  - `internal/node/install`：N00 六个 Function 全部实现 —
    - `N00-F05 DetectNodeEnvironment()` → `EnvironmentReport`（OS/kernel/arch/systemd/paths/isRoot，只读）。
    - `N00-F04 CreateNodeDirectories()` → `LayoutReport`（集中定义 FHS 布局，含 `/opt/xui`，生产 Root 报告为 `/`，幂等，失败带 `path` Context）。
    - `N00-F02 InstallAgent(binary)` → `InstallResult`（同目录 staging + chmod + 原子 rename；`src == dst` 与 staging 失败不损坏 live binary；返回版本/hash/target）。
    - `N00-F03 InstallSystemdUnits(templates)` → `error`（渲染最小 unit、写入、可注入 daemon-reload；支持 dry-run）。
    - `N00-F01 InitNode(config)` → `InitResult`（detect→dirs→agent→units 顺序编排，幂等，失败在正确步骤停止并保留底层 code）。
    - `N00-F06 UpgradeNodePackage(binary)` → `UpgradeResult`（同目录 staging 校验后单次原子 rename 覆盖；swap 失败保持旧 binary 与 live target，且不虚报 rollback；回显新旧版本）。
  - 副作用（FS / 进程 / 版本 / 时钟）全部通过 `Filesystem`/`CommandRunner`/`VersionReader`/`Clock` 小接口注入；默认实现真实可用，测试用 temp dir + fake runner。
  - 错误用 PM00 `DomainError`/`Result` + PM01 namespaced `node.*` code（`node.directory_create_failed` 等，见 `errors.go`）。
  - `cmd/xnode`：bootstrap CLI（`version`/`detect`/`bootstrap`/`upgrade`），`detect` 为只读 smoke。
- Reviewer 收敛证据：N03-F01 portability 在首轮固定 head `e894f693` 发现 Standards judgement call 1（测试名漂移）与 Spec finding 1（context helper 未比较 phase/event value），同一 Worker/分支/PR 修正后在固定 code head `61297e1b` 重跑 Standards 与 Spec 均为 0 findings；PM fresh 的 root focused ×100、普通用户 focused、focused/package race、`gofmt -l`、`git diff --check`、`go vet ./...`、`go test -count=1 ./...`、允许/禁止路径与 Function declarations `54 -> 54` 全部通过。N03-F04 在固定 PM head `2a56862` 上双轴审查为 0 findings并通过同类 fresh gates；N03-F02 固定点 `70bbae2` 与原 N03-F01 固定点 `c3fac8f` 的双轴评审同为 0 findings；历史 N00 review #4887530833 findings 已修复，PR #31 已 MERGED。
- 阻塞/待协作：无；N03-F04 只建立 DB-bound、严格只读的 Meta repository seam，F01/F02 仍是唯一 open/migration seam；领域 Repository 和其他 state schema 保持未实现。
- 下游交接（PM09/PM13/PM10/PM12/PM08 等 Node 调用方）：
  - 安装布局：`install.Layout{}` 提供 `Path(name)`/`Paths()`/`AgentBinaryPath()`；逻辑名 `bin`/`etc`/`etc/agent`/`var`/`opt`/`run`/`log`/`units`。
  - 编排入口：`install.NewBootstrapper().InitNode(cfg)`（幂等，可重复执行）；升级入口 `install.NewUpgrader().Upgrade(path)`。
  - systemd unit 由 `install.RenderAgentUnit(AgentUnitSpec{})` 渲染，默认 `User=xui`、`UDSSocket=/run/xui/agent.sock`；不 enable/start、不创建系统用户、不设 capability（留给后续 PM01 Agent 任务）。
- 限制/技术债：
  - 已实现 N00 六个 Function、N03-F01 OpenStateDB、N03-F02 MigrateStateDB、N03-F04 GetMeta 与 N03-F05 SetMeta；未启动 N01 Agent 生命周期、N02 UDS、N03-F03 或任何领域 migration/schema。
  - PR #62 已合入 `main`；其改动仅将 N03-F01 失败清理测试改为 root/普通用户均真实失败的 SQLite `mode=ro` 输入并加强精确 context 断言，无 production 行为、schema、migration、repository 或 Function 计数变化。
  - unit 默认 service user 为 `xui` 但本任务不创建该系统用户；daemon-reload 注入但不在单元测试操作真实 systemd。
  - 无新增 Go 第三方依赖；新增 Go 1.25.0 工具链（官方 tarball）。
- 建议下一项：先由 PM 在同一 N03-F05 Worker/PR 上完成现场复核并交 Supervisor 处理 Ready PR；在该生命周期结束前不启动 N03-F03 或其他 Function。N03-F05 不代表 `node.id` production writer 已完成。
