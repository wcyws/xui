# PM16 — Web Application & Operations UI

- 建议波次：Wave 1 建立前端壳；Wave 3–5 分阶段实现页面
- 范围规模：16 个 Function ID / 38 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现统一 Web SPA 壳、节点与 Dashboard、Xray 配置、Client/Template/Export 以及部署、统计、证书、系统和 DD 页面。UI 只消费 REST DTO，不自行拼接 Xray JSON。

## 边界

**负责：**
- `web`
- `web/src/app`
- `web/src/api`
- `web/src/features/dashboard`
- `web/src/features/nodes`
- `web/src/features/xray`
- `web/src/features/clients`
- `web/src/features/templates`
- `web/src/features/export`
- `web/src/features/deployments`
- `web/src/features/statistics`
- `web/src/features/certificates`
- `web/src/features/system`
- `web/src/features/dd`

**不负责：**
- 自行生成 Xray JSON
- 后端领域规则
- 持久化和 SSH 实现

## 输入与交付

**主要输入：**
- Foundation（历史阶段）：无后端前置，以隔离 mock fixture 建立 SPA shell、路由和 API client 约定；
  production path 已移除 mock fallback。
- 里程碑 A：PM00 HTTP conventions、PM02 Node API、PM17 Draft API、PM06 validation DTO、PM09 Dashboard DTO。
- 里程碑 B：PM04 Client API、PM15 Template/Export API。
- 里程碑 C：PM07 Deployment、PM10 Traffic、PM12 Certificate、PM13 System、PM14 Recovery API。

**主要交付：**
- 实现统一 Web SPA 壳、节点与 Dashboard、Xray 配置、Client/Template/Export 以及部署、统计、证书、系统和 DD 页面。UI 只消费 REST DTO，不自行拼接 Xray JSON。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **里程碑 A：SPA 壳、Dashboard、Node 与 Xray 配置** — C29-F01, C29-F02, C29-F03, C29-F04, C29-F05, C29-F06, C29-F07, C29-F16
2. **里程碑 B：Client、Template 与 Export** — C29-F08, C29-F09, C29-F15
3. **里程碑 C：Deployment、Statistics、Certificate、System、DD** — C29-F10, C29-F11, C29-F12, C29-F13, C29-F14

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C29 | 16 | C29-F01, C29-F02, C29-F03, C29-F04, C29-F05, C29-F06, C29-F07, C29-F08, C29-F09, C29-F10, C29-F11, C29-F12, C29-F13, C29-F14, C29-F15, C29-F16 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- Foundation（历史阶段）：无；mock 仅限显式 dev/test/demo fixture，不进入 production provider。
- 里程碑 A：PM00、PM02、PM17、PM06、PM09。
- 里程碑 B：PM04、PM15。
- 里程碑 C：PM07、PM10、PM12、PM13、PM14。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Dashboard/Node 信息架构 | `remnawave/panel` | 节点列表、详情和状态聚合 |
| Xray/Client/Export UI | `MHSanaei/3x-ui` | 字段表单、round-trip、客户端和链接 |
| Xray 字段事实 | `XTLS/Xray-core` | 只在字段语义不明确时查询 |
| Relay/Certificate 产品流程 | `xeefei/X-Panel` | 只用于对应 Operations 页面 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

0. `WEB-SCAFFOLD` — 历史完成：建立 React/TypeScript/Vite、路由、API client 边界和隔离 fixture；
   production provider 不使用 mock。本项不占用 Function ID。
1. `C29-F01` — `DashboardPage()`
2. `C29-F02` — `NodesPage()`
3. `C29-F04` — `NodeXrayEditor(nodeID)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：Wave 1 Web Foundation、`WEB-PROD-HONESTY`、Dashboard production REST consumer 与
  `WEB-PROD-BUILD` 已实现；#656 的 `WEB-PROD-ARTIFACT` 实现和 PM16 验收已完成，交付在 PR #657。
- 当前任务：`WEB-PROD-ARTIFACT` Issue #656 / PR #657；代码与 PM fixed-head 验收已完成，PM16 正在执行
  merge、Issue、branch、worktree、Session、tracking 与跨 PM handoff 收口。
- Active Worker：无；#656 Worker Session `01a02d03-74bd-7873-abd6-cc259aff7f5f` 已交付、当前 idle，
  保留到 integrating-PM lifecycle 收口后归档。
  #653 Worker Session `01a02ced-b74a-7c81-8ec5-fbd0a6d5ee3f` 已归档。
  #629/#630 对应 Worker/PR lifecycle 已结束，旧 task/branch/head 只作历史证据。
- 已完成能力：
  - React 18 + TypeScript + Vite 工程壳（`web/`）
  - SPA 路由（Dashboard / Nodes / Xray / Deployments / NotFound + 其余 Wave 3–5 预留空路由）
  - `web/src/api`：可替换 `ApiClient` 边界 + REST DTO 类型 + 结构化错误（`Result<T>`/`ApiError`）+ production REST provider；mock 仅作显式注入
  - mock DTO / mock 数据 / 可观察 Task 阶段与日志
  - 基础展示组件：Task 阶段、错误、日志
  - Dashboard / Nodes / Xray 最小页面骨架；初始阶段的 mock 注入仅用于显式 dev/test/demo
  - `/deployments` 只读展示 `ApiClient.listTasks()` 返回的 task history，覆盖 loading/error/empty/non-empty provider order，并复用 `TaskCard`、phase/progress 与 logs；没有 mutation/action control
  - production `ApiProvider` 默认使用同源 REST client；Dashboard 只消费 `GET /api/v1/dashboard/summary` 的 readiness/provenance/freshness，REST client 的其他方法继续委托 `unavailableApiClient`；`mockApiClient` 仅保留给显式 dev/test/demo 注入
- `web/build-production.sh`：fresh npm install/build → 清理 PM00 ignored staging → 精确复制 `web/dist/**` →
  staged `index.html` fail-closed gate → 构建真实 `cmd/xpanel-controller` 到 ignored、确定的
  `web/xpanel-controller`；运行时不读取 `web/dist`
- #656 PM16 fixed-head 验收：Standards/Spec 双轴复核在 current 时态修正后 0 finding；fresh production
  build（59 modules）、stale-clean、exact asset diff、missing-index exit 1 且 Go 未调用/旧 binary 被清除、
  retained executable、typecheck、PM00 SPA/app/cmd tests、真实 HTTP/SPA/API/SIGTERM smoke、`bash -n`、
  strict allowlist 与 `git diff --check` 全部 PASS
- #629 Dashboard REST consumer fixed-head GREEN：wire `snake_case` 精确映射为 exact browser DTO，严格验证 `request_id`、state、RFC3339 timestamps、可信 source kind 与 503 `UNAVAILABLE` envelope；Dashboard 删除旧 counts/recent tasks UI，Nodes、Deployments、Xray 无新增 REST 请求；PM fresh `npm ci`/typecheck/build（59 modules）、12-path allowlist、source assertions、diff-check 与受控真实浏览器三态/其他页面边界全部 PASS
- C29-F10 bounded slice 验证（PM16 独立复现）：冻结 contract/allowlist hash、source parent、3-path diff 与 `git diff --check` ✓；fresh `npm ci`、`npm run typecheck`、`npm run build`（57 modules）✓；扩展 forbidden-literal `rg` 按预期 exit 1；采用 Zcode fixed-head normal + loading/error/empty/order browser oracle，未因重做而重做
- WEB-PROD-HONESTY PM16 fixed-head 验证：13-path allowlist、`git diff --check`、fresh `npm ci`、`npm run typecheck`、`npm run build`（58 modules）、no-mock/no-I/O source assertions全部 PASS；Playwright real-browser snapshot 对 Dashboard、Nodes、Deployments、Xray 均只见 `API unavailable` / `Network/unreachable`，零 fixture/mock label
- 阻塞/待协作：Dashboard summary contract 已由 PM09/PM00提供并由 #630消费；concrete HTTP lifecycle 已由
  #632落地。生产 SPA 的 #640/#641 build/provider 合同已冻结，#652/#654 已交付真实 PM00 embed provider 与
  `cmd/xpanel-controller`；#656 无实现 blocker，当前只余 integrating-PM lifecycle 收口。节点卡、总体流量、最近任务及其他操作 routes 仍等待各自真实 API。
- 技术债（已登记）：
  - 非 Dashboard routes 仍由 `unavailableApiClient` 显式返回 unavailable，待各自真实合同
  - 最小样式，无设计系统
  - `npm audit`：fresh `npm ci` 当前报告 3 moderate + 2 high；依赖升级不在本次 bounded slice，故保留
  - `mockApiClient` `runScript` 计时器在最后一个观察者退订后最多残留 ≤1 tick（有 `runningScripts` 守卫，无调用泄漏；非阻塞 Minor）
- 剩余边界：C29-F10 的 revisions、diff、compile、push、rollback 仍须等待真实 API/合同后由 PM16 实现；不得把本次 bounded slice 计为完整 C29-F10
- 下一项：收口 #656/#657 后，等待其他 PM 提供节点卡、总体流量、最近任务及其他操作 routes 的真实 API 合同；不恢复 production mock。
- 里程碑参考：建议起步第 0 步 `WEB-SCAFFOLD` 已完成；里程碑 C 的 C29-F10 仅完成只读 task-history 子集
