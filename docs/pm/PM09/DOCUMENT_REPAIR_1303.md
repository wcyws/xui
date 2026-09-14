# PM09 第二轮文档修复

本批基线 `82bb9b110dc19ff56ace8b3efc79c11817cc4a06`；沿用 [#1303](https://github.com/wcyws/xui/issues/1303)、[PR #1304](https://github.com/wcyws/xui/pull/1304)、`codex/docs-repair-1303`，领域 [tracking #805](https://github.com/wcyws/xui/issues/805)。只修改 `docs/pm/PM09/**`，没有产品实现或测试运行；报告入口见 [README](README.md)。

正式 PM09 任务 `01a09f95-0cb4-7943-b19a-9e2350fa79dc`；assigned cwd `/home/capi/.codex/worktrees/617e/xui`。运行记录确认 `gpt-6-astra/medium`、`danger-full-access/never`；capi 使用自身 HOME/CODEX_HOME/config/auth，GH 身份 wcyws，sudo 可用，未输出凭据。初始 detached HEAD 干净且与总 PR 远端基线一致；未创建 Worker、subagent 或其他任务。提交推送回执见 #1303/#805；总 PR 合并与全局收口由 Supervisor 完成，assigned worktree 保留。

## 逐文件结果

基线下 PM09 共七份文档，全部逐行阅读并修订；新增本报告一份，没有未读的原 PM09 文档。

| 文件 | 修复与保留 |
|---|---|
| [README](README.md) | 删除 read model/offline 尚待实现及 polling 初始化等于 summary readiness 的错误前提；明确独立 scheduler 与已装配 reader、Task List 消费、#1184 单配置读取，补齐六份 task 本地索引与 #805；保留未实现采集/运行确认目标及领域规划。 |
| [SnapshotRepo](workers/c01-f35-f36-snapshot-repository.md) | 删除未来 production gate 和 #1150 待验收；说明同库 Node/Snapshot、migration 2007、BuildController 已接入；保留三字段、单调 latest、SQL/错误、Reference 固定版本、独有验证与原 leaf 范围。 |
| [PersistedSummaryReader](workers/c28-f01-persisted-summary-reader.md) | 改正未来装配与 #1153 待收口；保留 90 秒、完整 Node 集合、unavailable 优先、最早 provenance、cause 及 fixed-head 验证。 |
| [RecentTaskReader](workers/c28-f04-recent-tasks.md) | 删除 #1115 Ready 待合并和 future dashboard HTTP actor；改为 C02-F76/TaskListReader/TasksPage 真实消费；保留 provider 排序、完整 Task/opaque payload、items+error、原测试与非相关 UID-0 失败观察。 |
| [Summary HTTP](workers/dashboard-summary-read-contract-625.md) | 删除真实 provider/read model 须实现；说明已有持久读链、scheduler nil 与采集缺口，不改 DTO/503/cause 合同。 |
| [N10-F03 collector](workers/n10-f03-collect-slot-snapshot.md) | 删除 Closed banner、旧 SlotPair/GetSlots 执行合同和重复派遣步骤；改为 RunningConfigSnapshotCollector 的实际透传链，保留 #807 固定提交与独立验证来源、#1184 替代关系。 |
| [N10-F03 assertion evidence](workers/n10-f03-v5-consumer-assertion.md) | 删除旧 A/B 输出目标、v5 作为 current、旧会话/目录操作说明；保留 #828 的真实 migration 断言失败、constants 修复、精确 head/merge、验证命令及未动生产/migration/raw baseline 的边界。 |

## 阅读范围与证据

**全文文档**：唯一启动链 `docs/README.md` → USER_REQUIREMENTS → USER_DIALOGUE 索引 → archive/README 索引 → routes/PM_INDEX → PM09 README；DELIVERY、GITHUB、ZCODE_COLLABORATION、STATUS、PRODUCT；上表七份原文；PM08 `workers/running-state-1182.md`；archive 的 `2026-09-13_USER_RUNNING_STATE_APPROVAL.md` 与 `2026-09-14_USER_DOCUMENT_REPAIR_ROUND2.md`。索引中其余历史未展开。

**全文源码**：

- `cmd/xpanel-controller/main.go`；`internal/controller/app/{controller,start_controller,migrations}.go`；`internal/controller/httpapi/router.go`。
- `internal/controller/dashboard/{summary,persisted_summary_reader,recent_tasks}.go`；`internal/controller/telemetry/snapshot.go`；`internal/controller/store/snapshots/{repository,upsert,get}.go`；`migrations/controller/snapshots/migrations.go`。
- `internal/controller/httpapi/dashboard/handler.go`、`internal/controller/httpapi/tasks/handler.go`、`internal/controller/tasks/list.go`、`internal/controller/store/tasks/list.go`、`internal/controller/store/nodes/list.go`。
- `internal/node/metrics/slot_snapshot.go` 与测试、`internal/node/slots/service.go`、`internal/node/state/slots/repository.go`。
- `web/src/api/context.tsx`、`web/src/pages/DashboardPage.tsx`、`web/src/pages/TasksPage.tsx`。

**局部**：ROUND2_BATCH2 的 PM09 七文件阅读行与四条 owner 问题全文；ROUND2、REVIEW_PROGRESS 的 PM09 待办；catalog FUNCTION_CONTRACTS 的完整 C01-F35/F36、C02-F58/F76、C22-F01–F04、C28-F01/F04、N10-F03 段及相应 ownership CSV/调用边，API_COMMANDS 中 Dashboard/Task List/snapshot/runtime.status 行；Web REST 的 `getDashboardSummary/listTaskRecords` 和 hooks 对应调用。未把上述大文件算全文。catalog 是目标调用合同，不把规划中的 C22/N10-F06 等边算成实现。

**只作定位扫描**：相关目录文件列表、production 中 polling/Snapshot/collector 符号、文档失效词与 PM09 入链链接。未全文读其他 PM 的任务集、全部 catalog、其余源码/测试、外部 Reference 源码或旧长对话；保留的 Reference/旧测试只是既有固定证据，不宣称本次重新研究或复验。

Live GitHub 核验 #1115/#1150/#1153/#1184 均已合并，merge 分别为 `2c571dd7`、`f3dd2447`、`e3bcbe46`、`0b19d8bd`；#1304 仍是唯一 OPEN 总 PR；#805/#1303 正文与 #621/#288 当前记录已读取。产品状态同时由上述代码调用链支撑，非仅依赖 PR 状态。

## 保留缺口与跨域交接

- 实际 command 注入持久 reader，scheduler 仍 nil；startup 仅记录 polling 不可用，summary 按真实 Snapshot/freshness 返回。PRODUCT 的组件不可用真实展示目标保留，summary 不能冒充 polling 健康；完整采集、polling/parser/存储编排、Node snapshot/事件及生产 Agent 装配仍未闭合。
- N10-F03 是持久观察的读取，不是运行确认；完整 Apply/真实运行回报/中心 applied 核对仍保留。三字段 readiness Snapshot 不替代运行配置、流量贡献或事件 DTO；不更改 PRODUCT，不删除其他 state/raw baseline/恢复合同。
- Supervisor：`docs/core/REVIEW_2026-09-14_ROUND2_BATCH2.md` 的“交给 owner 的精确后续”四行 PM09 问题、顶部 PM09 未决措辞及七文件结论应清理为本报告结果；`docs/core/REVIEW_2026-09-14_ROUND2.md:34,38` 的 PM09 待办已解决。`docs/core/REVIEW_PROGRESS.md:7`、`docs/core/STATUS.md`“本次工作”的 PM09 待处理，以及 `docs/archive/README.md` 本轮修订索引需同步本报告。既有 Reviewer 阅读计数不因本批复读重复增加。
- 范围外源码注释：`internal/controller/dashboard/summary.go:44–45` 仍称 concrete provider/read model 由 later composition 提供；建议后续授权代码文档维护时改为 caller 注入、production command 已构造 reader。本轮允许路径不含源码，未修改。
- 所核对 API/catalog 的 PM09 相关接口与当前修订一致，无需本轮改 catalog；有效后继规划边保留。以上跨域文件未修改，不记为全局修复完成。

## 验证

逐份对照当前实现/合同人工复核；本批八份文档的 45 个本地链接（含 6 个锚点）、其他文档指向 PM09 的 8 个入链（无锚点）、允许路径及 `git diff --check` 通过；23 个外部链接未逐一联网验证，所列关键 PR 状态另经 GitHub 查询。未运行产品测试；链接通过不等于内容审核或产品验收。原七份文档均保留在原路径，失效内容直接删除，没有搬存旧快照；用户原文未改。

Zcode: none（fresh #288 仍是可选 mock-only corpus，本批没有新增 DTO/产品消费者或实现触发其价值条件；本轮明确禁止额外投递，polling、migration/composition 也属协议排除范围。不制造任务、不操作旧 stack/保全 refs）。
