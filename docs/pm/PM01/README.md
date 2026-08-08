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

- 状态：Wave 1 启动中，N00 Node Install Foundation（N00-F01..F06）已实现；PR #31 的 Reviewer Blocker/Important/Minor 已由正式 Worker 修复并经 PM01 独立复验，等待 Reviewer 复审
- 当前任务：收敛 PR #31（Issue #24）评审结论，不启动 N01/N02/N03
- Active Worker：无（`PR31-REVIEW-REMEDIATION`，N00-F02/F04/F06，已完成 commit `8e4f39a`）
  - Branch：`pm01/node-install-foundation`（从 `main` @ `c914ec8` 新建）
  - 启动门禁：PR #19 已合入 `main`（merge commit `abc7047`）✅
  - Worker 文件：[`workers/node-install-foundation.md`](workers/node-install-foundation.md)
- 已完成能力：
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
- Reviewer 收敛证据：review #4887530833 的 1 个 Blocker、2 个 Important、1 个 Minor 均已映射到 N00-F06/F02/F04 并修复；PM01 在 commit `8e4f39a` 上独立执行 `gofmt -l`、目标 `go vet`、目标测试、`go test -count=1 ./...`、`go run ./cmd/xnode version`、只读 `go run ./cmd/xnode detect`，全部通过；等待 Reviewer 复审，不自行合并。
- 阻塞/待协作：仅等待 Reviewer 对 PR #31 复审；未阻塞相邻 PM。
- 下游交接（PM09/PM13/PM10/PM12/PM08 等 Node 调用方）：
  - 安装布局：`install.Layout{}` 提供 `Path(name)`/`Paths()`/`AgentBinaryPath()`；逻辑名 `bin`/`etc`/`etc/agent`/`var`/`opt`/`run`/`log`/`units`。
  - 编排入口：`install.NewBootstrapper().InitNode(cfg)`（幂等，可重复执行）；升级入口 `install.NewUpgrader().Upgrade(path)`。
  - systemd unit 由 `install.RenderAgentUnit(AgentUnitSpec{})` 渲染，默认 `User=xui`、`UDSSocket=/run/xui/agent.sock`；不 enable/start、不创建系统用户、不设 capability（留给后续 PM01 Agent 任务）。
- 限制/技术债：
  - 仅实现 N00 六个 Function；未启动 N01 Agent 生命周期、N02 UDS、N03 Node DB（state.db 仅建目录占位，不创建）。
  - unit 默认 service user 为 `xui` 但本任务不创建该系统用户；daemon-reload 注入但不在单元测试操作真实 systemd。
  - 无新增 Go 第三方依赖；新增 Go 1.25.0 工具链（官方 tarball）。
- 建议下一项：PR 合入后由 Supervisor 决定是否启动 N01 Agent 生命周期或并发其他 PM；PM01 不自行推进。
