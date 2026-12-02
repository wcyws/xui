# 从运行总览查看同一台机器的时段用量

直属 PM16-2342 的唯一 W16-2362，任务 [#2362](https://github.com/wcyws/xui/issues/2362)，上级 [#2342](https://github.com/wcyws/xui/issues/2342)。C29-F01/F11 消费现有 C28 总览与历史。产品基线 ae71f849，PM 使用 codex/pm16-admin-workspace-2342，Worker 在 /work/xui/.worktrees/w16-node-history-2362 以冻结合同的 detached HEAD 实现并交回。一份产品 PR 由 PM 独验及合并。正式工具 /work/xui/tools/role-mailbox/role-mailbox，库 /work/xui/.local/role-mailbox/state.sqlite3。

## 管理员操作与来源

从总览中两台名称、地址可辨认的机器选定一台，进入这台机器的用量历史。选起止时间并查询，看各接收点原累计入、累计出、本周期和原行时间。换机器、重开或粘贴目标地址仍能定位同机。直开原统计入口可选择机器。明确查询范围及时间口径，分清真实零、缺采样行、范围无记录、查询错误。节点内资源、明细维度及全局用户历史分项可达，保留各自真实查询、分页及读数。沿原 Dashboard 卡及 StatisticsPage 的 provider/consumer 原地组织，详情按需，主要操作简体中文。既有健康与代理检查、当前模式和其他入口保全。无新增采集、远程执行、数据库或账本写、周期/区间换算。

读取 docs/README.md 启动链、12-02 用户完整原文、PRODUCT 中心节点身份、管理健康与两层计量，PM16 README 的「正常 Statistics」及其直接来源合同。Dashboard 卡已有 node_id，StatisticsPage 已有 getNodeTrafficHistory、NodeResourceHistory、NodeScopeHistory、ClientTrafficHistory。GET /api/v1/nodes/{id}/traffic-history 以中心 received_at 取 [from,to)，精确三值、source/state、行 updated_at、页 read_at 各依其义。完整合同见 PM09/workers/node-traffic-history.md；资源和 scope 及 PM10 用户入账沿原独立来源。参考本地 /work/xui/reference_projects/1panel-20260912 e7ef3574 frontend/src/views/host/monitor/index.vue 的 RouterButton 分项与单项内容区，以项目既有 React 路由和样式适配；保留上游归属。公共界面其余办理及整站单 YAML 安装发行由 #2342/#2357 接续。

## 路径与验收

允许 web/src 下 DashboardPage、StatisticsPage、直接关联的统计/总览组件、现有路由/样式/已有 API 的相关成员、直接受影响的既有测试及本文件。只动所需，保留业务与兼容行为；PM 管领域 README 和获授权 STATUS。Worker 用自己的独立新 Controller/SQLite 库与合法可区分历史输入，正常 production SPA 在桌面及 390px 操作，保存两种宽度的真实画面、节点/时段 GET 与完整精确响应和可见值，切换和重开核回同机。由真实历史来源覆盖有值和未采集，核全局用户与其他维度可达。向 PM 报首次真实集成；固定提交、可复跑材料和交付归 PM，PM 独立库/输入亲验。区间截止固定实现及证据交回；身份、时间或计量混用、权限/写冲突与上下文承压时先沿直属链核正。默认 sol/max 足以执行现有只读来源的有界 UI 改版。保留全部试用及受限配对；无现场需要、无获准债。
