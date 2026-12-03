# 从运行总览查看同一台机器的时段用量

直属 PM16-2342 的唯一 W16-2362，任务 [#2362](https://github.com/wcyws/xui/issues/2362)，上级 [#2342](https://github.com/wcyws/xui/issues/2342)。C29-F01/F11 消费现有 C28 总览与历史。产品基线 ae71f849，PM 使用 codex/pm16-admin-workspace-2342，Worker 在 /work/xui/.worktrees/w16-node-history-2362 以冻结合同的 detached HEAD 实现并交回。一份产品 PR 由 PM 独验及合并。正式工具 /work/xui/tools/role-mailbox/role-mailbox，库 /work/xui/.local/role-mailbox/state.sqlite3。

## 管理员操作与来源

从总览中两台名称、地址可辨认的机器选定一台，进入这台机器的用量历史。选起止时间并查询，看各接收点原累计入、累计出、本周期和原行时间。换机器、重开或粘贴目标地址仍能定位同机。直开原统计入口可选择机器。明确查询范围及时间口径，分清真实零、缺采样行、范围无记录、查询错误。节点内资源、明细维度及全局用户历史分项可达，保留各自真实查询、分页及读数。沿原 Dashboard 卡及 StatisticsPage 的 provider/consumer 原地组织，详情按需，主要操作简体中文。既有健康与代理检查、当前模式和其他入口保全。无新增采集、远程执行、数据库或账本写、周期/区间换算。

读取 docs/README.md 启动链、12-02 用户完整原文、PRODUCT 中心节点身份、管理健康与两层计量，PM16 README 的「正常 Statistics」及其直接来源合同。Dashboard 卡已有 node_id，StatisticsPage 已有 getNodeTrafficHistory、NodeResourceHistory、NodeScopeHistory、ClientTrafficHistory。GET /api/v1/nodes/{id}/traffic-history 以中心 received_at 取 [from,to)，精确三值、source/state、行 updated_at、页 read_at 各依其义。完整合同见 PM09/workers/node-traffic-history.md；资源和 scope 及 PM10 用户入账沿原独立来源。参考本地 /work/xui/reference_projects/1panel-20260912 e7ef3574 frontend/src/views/host/monitor/index.vue 的 RouterButton 分项与单项内容区，以项目既有 React 路由和样式适配；保留上游归属。公共界面其余办理及整站单 YAML 安装发行由 #2342/#2357 接续。

## 路径与验收

允许 web/src 下 DashboardPage、StatisticsPage、直接关联的统计/总览组件、现有路由/样式/已有 API 的相关成员、直接受影响的既有测试及本文件。只动所需，保留业务与兼容行为；PM 管领域 README 和获授权 STATUS。Worker 用自己的独立新 Controller/SQLite 库与合法可区分历史输入，正常 production SPA 在桌面及 390px 操作，保存两种宽度的真实画面、节点/时段 GET 与完整精确响应和可见值，切换和重开核回同机。由真实历史来源覆盖有值和未采集，核全局用户与其他维度可达。向 PM 报首次真实集成；固定提交、可复跑材料和交付归 PM，PM 独立库/输入亲验。区间截止固定实现及证据交回；身份、时间或计量混用、权限/写冲突与上下文承压时先沿直属链核正。默认 sol/max 足以执行现有只读来源的有界 UI 改版。保留全部试用及受限配对；无现场需要、无获准债。

## Worker 固定实现与实测

产品由 `b27454aa` 和 `85d3bd74` 固定。总览复用已有节点详情的 SSH 地址，卡片按原 `node_id` 打开 `/statistics?node_id=…`。统计页按 URL 恢复节点和当前分项。节点、系统与内核、节点明细、全局用户入账一次展示一项，切换分项可回到原表单和已加载页。节点时间选择器按 UTC 整秒提交，原带时区和小数秒的 RFC3339 仍可从精确输入提交。三项原值、状态、来源、原接收和行时间保留，并沿原接口独立读取中心当前模式。健康、代理检查及详细资源继续走原入口。

沿用 1Panel 的路由驱动选中态和单内容区，用现有 React Router 链接及 XUI 面板样式承载。已有 GPL-3.0 许可与源码归属保留。上游 `79f0ba15` 的监控页使用 RouterViewCache，这里由原 React 组件保留表单和分页状态。[1Panel `host/monitor/index.vue`](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/host/monitor/index.vue) · [RouterButton](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/components/router-button/index.vue)

复跑入口 `/work/xui/.local/w16-node-history-2362/VERIFY.md`。最终原件在同根 `final-02/`，含 `result.json`、`1440-03-traffic-all.png`、`390-03-traffic-all.png` 及相应 HTML、可见文字、完整 HTTP 请求和响应。生产版 Chromium 实走两宽度，实际三页逐行比对原接收包、SQLite 接收时间、响应、可见三值和行时间。覆盖真实 0、已有接收点缺计量行、所选时段成功空、未采集节点、实际 400、当前模式、系统资源、三类节点明细和原 F11 用户入账。切换节点、刷新、粘贴目标地址与直开旧入口均实测。浏览器两宽度各 36 次 API 请求均为 GET，观测区间全库一致。正常构建与总览、统计直接回归通过。生产 Agent 在本地隔离库读取明确的测试 CounterRepo 输入，现场线路流量及内核就绪沿既有证据和各自验收链办理。

本任到界的接续点为 PM16-2342 在其独立库和输入上核同一候选，管理唯一产品 PR。全站固定包、独立绿联单 YAML 冷启动、LAN 回访及该版唯一发行沿 #2342 与 #2357。

## PM 独立验收

固定产品 `85d3bd74`，从本岗工作树运行生产构建并启动内嵌 SPA。独立新 SQLite 库通过中心 API 建立青浦与岚溪，按派工前选值在历史表放置有效 snapshot.xui/v1 接收记录和一条中央入账。PM 用真实 Chromium 在 1440×900 从青浦卡开始、390×844 从岚溪卡开始，两次均换到另一台、离开后重开目标 URL 并重新查询。八次查询的真实 GET 节点、起止时间、完整响应和可见行分别对照预定输入。两个宽度的页面宽度均与视口相等。[改版前手机](assets/node-history/pm/before-statistics-390.png) · [桌面青浦](assets/node-history/pm/1440-card-points.png) · [手机岚溪](assets/node-history/pm/390-card-points.png)

查询为 11 月 30 日 UTC 06:00（含）到 08:00（不含）。青浦在 06:00 的累计入、累计出、周期为 9007199254741281、0、72 B，06:19 缺节点计量行，07:41 为 9007199254741529、89、32 B。05:59 及 08:00 两条均排除。岚溪只返回 06:02 与 07:20 两条，分别为 481/722/13 与 587/881/112 B；各行原更新时间均在前一日，与中心接收时间逐行核对。两台另查 09:00 到 09:05 均显示无记录。两个宽度各自通过系统与内核、节点明细的原 GET 查到所选机器，通过全局用户 GET 查到 pm-river 在岚溪入账上传 173、下载 274 B。浏览的 API 请求全部为 GET，两条节点、七条节点历史、一条中央入账和零任务/日志的数据库读回与验前相同。

本岗留存 `/work/xui/.local/pm16-admin-2342/node-history/pm` 下的 expect.json、seed.py、accept.cjs、verify-screen.py、candidate-01 原始请求/可见行及前后库读回。已有历史的读侧由本套材料验证；原轮询写入的独立实测取上方 Worker 证据。绿联同版安装和发行归 #2357。
