# PM04 — Clients, Node Bindings & Repositories

- 建议波次：Wave 2
- 范围规模：29 个 Function ID / 77 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。
- 长期 tracking：[GitHub Issue #830](https://github.com/wcyws/xui/issues/830)。

## 任务目标

实现全局 Client、节点绑定及 Client Repository/REST adapters。

## 边界

**负责：**
- `internal/controller/clients`
- `internal/controller/httpapi/clients`
- `internal/controller/store/clients`
- `migrations/controller/clients`

**不负责：**
- Draft/Revision 生命周期
- Xray JSON 编译
- Traffic Policy/Quota 的保存、额度/到期/reset 生命周期
- Node 本地配额执行

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM05 client identity field contract

**主要交付：**
- 实现全局 Client、节点绑定及 Client Repository/REST adapters。
- C09-F08 向 PM10/C23-F09 提供 typed Node Client identity view：stable `client_id` 与非展示
  `xray_user_stat_identity` 显式成对；display name/email、VLESS UUID、HY2 auth/password 均不得作为 traffic
  counter key。精确 consumer 合同见
  [`N05-F01 identity/report canonical Review`](../../core/REVIEW_2026-08-27_N05_F01_IDENTITY_REPORT_CONTRACT.md)。
- Client Binding 只维护 ClientRef、Inbound 关联和 enabled 等非 Traffic 字段；quota/expiry/reset 的执行请求必须交给 PM10，PM04 不把这些字段写入 Draft。`C09-F09` 只构造 reset request DTO，不执行 reset。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Client/Binding Repository** — C01-F11, C01-F12, C01-F13, C01-F14, C01-F15, C01-F16, C01-F17, C01-F18, C01-F19, C01-F20
2. **Client 与节点绑定服务** — C09-F01, C09-F02, C09-F03, C09-F04, C09-F05, C09-F06, C09-F07, C09-F08, C09-F09, C09-F10, C09-F11, C09-F12
3. **Client REST adapters** — C02-F25, C02-F26, C02-F27, C02-F28, C02-F29, C02-F30, C02-F31

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 10 | C01-F11, C01-F12, C01-F13, C01-F14, C01-F15, C01-F16, C01-F17, C01-F18, C01-F19, C01-F20 |
| C02 | 7 | C02-F25, C02-F26, C02-F27, C02-F28, C02-F29, C02-F30, C02-F31 |
| C09 | 12 | C09-F01, C09-F02, C09-F03, C09-F04, C09-F05, C09-F06, C09-F07, C09-F08, C09-F09, C09-F10, C09-F11, C09-F12 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM05 client identity field contract

**主要调用方：** PM15(2), PM11(1), PM10(1)

**主要被调用方：** PM00(14), PM17(3)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Client/Node/Binding | `remnawave/panel` | 观察多节点 Client 关系 |
| Client 字段与交互 | `MHSanaei/3x-ui` | 观察常用字段和管理交互 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `C01-F11` — `ClientRepo.Create(ctx, client)`
2. `C01-F12` — `ClientRepo.Get(ctx, clientID)`
3. `C09-F01` — `CreateClient(input)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## Current — C01-F16 delivered

- Delivered Function：C01-F16 `ClientRepo.UpsertBinding(ctx, binding)`；Codex Function
  [Issue #836](https://github.com/wcyws/xui/issues/836)，产品
  [PR #837](https://github.com/wcyws/xui/pull/837)，tracking #830。PM fixed-head accepted Worker handoff
  `a5e676924589a6b6c8044d2c697e2101c073d007`；exact merge/current SHA 与资源回收证据记录在 live tracking。
- Worker Session `01a04c10-ce22-7042-b092-059f6f08cbd9`，`gpt-5.6-luna/max`，root saved project
  worktree `/root/.codex/worktrees/84c1/xui`；baseline
  `origin/main@1c2549600de3ac76b0e7405918559c1c2e1b2d33`。任务已验收，收口后不再计为 Active；详细实现证据见
  [`workers/c01-f16-client-binding-upsert.md`](workers/c01-f16-client-binding-upsert.md)。
- Typed `NodeClientBinding` 只含 `NodeID`、stable `ClientID`/ClientRef、`InboundIDs`、`Enabled` 与持久化时间；
  不复制 GlobalClient credential/stat identity，不含 Traffic Policy、quota、expiry、reset 或 compiler/map 字段。
- production-composed migration `2004/create_node_client_bindings` 以 `(node_id, client_id)` 为唯一键，引用现有
  `nodes/clients` 并保持 RESTRICT/no-cascade；合法 upsert 只进入一次 caller-owned `TxRunner`，事务内完成
  node/client lookup、insert-or-update 与 readback。update 保留 `created_at`、刷新 `updated_at`，失败无部分状态；
  debug event 为 `BINDING_REPO_UPSERT`。
- PM fixed-head 验收通过 focused/affected tests、race 与 `git diff --check`；严格 allowlist、migration composition、
  unique/FK、insert/update/readback、missing reference、rollback/no-partial-state 和 close/reopen 数据闭环均已核对。
- 直接 consumers 仍是 C09-F04/C09-F05。本能力是内部 repository provider；C01-F18、C09-F08、C23-F09、
  N05-F01 与 compiler maps 未实现、未解锁。单函数完成后 PM04 不自动启动相邻 Function。

## Delivered dependency — C01-F11

- Original PM Session `01a04b40-3175-7010-89b9-744cf2862e9b` 因 root 账号 usage limit 失败并归为
  `notLoaded`。replacement PM Session `01a04bed-1327-7fd1-8c54-c139794d5604`，`gpt-5.6-sol/medium`；
  root saved project 独立 worktree `/root/.codex/worktrees/e298/xui`，`uid=0(root)`、`HOME=/root`、
  `CODEX_HOME=/root/.codex`、unrestricted filesystem / full access、approval disabled。fresh baseline：
  `origin/main@c2ce7020fcd49c249bf3c6b32e0ff912048e807a`。
- Delivered Function：C01-F11 `ClientRepo.Create(ctx, client)`；Codex Function
  [Issue #831](https://github.com/wcyws/xui/issues/831) 已关闭，产品
  [PR #834](https://github.com/wcyws/xui/pull/834) 已合并。本能力是内部基础 provider，尚不宣称用户可达。
- Original Worker Session `01a04b46-0937-7f72-a608-8fb15b5aef7e`，`gpt-5.6-luna/max`，assigned
  worktree `/root/.codex/worktrees/4615/xui`，baseline
  `origin/main@c2ce7020fcd49c249bf3c6b32e0ff912048e807a`。original turn 因 usage limit 失败；同一 Session
  两次 recovery turn 均无 assistant/tool item 空完成；但归档前已把 committed handoff 推送到远端并创建
  PR #834，因此 replacement PM 按 committed evidence 继续，没有创建 replacement Worker。Worker 已归档，
  clean worktree 已回收，不再计为 Active。
- Exact SHA：accepted/final head `b2458279cbefd63a3fb593d6e15a34fe80e35e94`，implementation
  `bfb1cd3bd40986678022efc6cd869a50851eecbc`，merge/current
  `568e9b576276f02c558a0064e61d635af3ec449d`。唯一实现 branch 已由 GitHub merge lifecycle 删除。

### 冻结合同与最小数据流

- PM04 落盘最小 typed `GlobalClient`，字段只覆盖调用方显式提供的 stable `client_id`、display name/email、
  VLESS UUID、HY2 auth 和独立的 `xray_user_stat_identity`；repository 保存原值，不生成、推导或重写
  credential/stat identity。
- `ClientRepo.Create(ctx, client)` 使用 caller-owned Controller SQLite DB 与 PM00 `TxRunner` seam，在真实
  SQLite transaction 中插入并返回同一对象。数据库唯一约束和结构化错误区分 invalid/conflict/
  persistence failure；失败不产生部分状态，close/reopen 后记录仍可读。
- migration 由 `migrations/controller/clients.Definitions()` 贡献给唯一 PM00 Migrator；production
  `app.RunControllerMigrations` 必须最小追加该 definition，禁止新建 runner/registry/`init()`、改变 DB
  lifecycle 或重构共享 migration core。
- 直接 consumer 只有 C09-F01。后续依赖链是 C01-F16 → C01-F18 → C09-F08 → PM10 C23-F09；本轮不实现、
  不解锁或不宣称完成这些 Function。C09-F08 和 N05-F01 继续 blocked。

### 验证与下游交接

- 允许产品路径：`internal/controller/clients/**`、`internal/controller/store/clients/**`、
  `migrations/controller/clients/**`；仅当 production composition 必须消费 definition 时，允许最小修改
  `internal/controller/app/migrations.go` 及其直接断言测试。Worker 文档只在 `docs/pm/PM04/workers/**`。
- 明确不做：binding functions、C09 service/HTTP、C09-F08、C23-F09、Traffic Policy、compiler/maps、
  N05-F01、UI、其他 CRUD、额外 schema 抽象、fallback/retry/理论性防御。预计不删除任何业务、fallback
  或兼容代码；若实际需要删除，Worker 必须停止并按 Worker → PM → Supervisor 报告作用、原因和影响。
- PM fixed-head 验收已运行 focused/affected tests、race、`go build ./...`、`go vet ./...` 和
  `git diff --check`，全部通过；真实 migration → repository create → database close/reopen → direct
  SQL/readback 数据闭环、四类唯一冲突、persistence failure 无部分状态与 strict allowlist 均已现场核对。
- Identity handoff：stable `client_id`、display email/name、VLESS UUID/HY2 auth 与
  `xray_user_stat_identity` 严格分离。PM05 Neutral IR 的 `GlobalClient.ID`/`ClientRef.ClientID` 只是相邻
  read-only identity 语义，不是 PM04 persistence 类型；后续 C09-F08/C23-F09 必须显式成对传递
  client/stat identity，Node runtime 不依赖 Controller PM04 package。

### 历史边界

- 旧“未启动”current 已按相关性迁至
  [`archive/2026-08-29_PM04_PRE_C01_F11.md`](../../archive/2026-08-29_PM04_PRE_C01_F11.md)，并同步全局
  archive index；旧状态仅作线索，不能恢复为 Active。
- Zcode 未启用。本 lifecycle 不打开、接管、复用、关闭或管理任何历史 Zcode Issue/PR；Issue #831 是新的
  Codex Function Issue，tracking #830 只记录本 PM 的 Codex current。
