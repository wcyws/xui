# 从原下发任务读回当次节点执行结果

管理员在「部署应用」选择「查看原任务详情与日志」，进入该笔下发的任务详情。公共简中页面要分别说明下发目标、当次实际运行修订、该节点额度执行判断与来源。研发和后续返修归 PM16，产品集成者 PM00-2318 用自己保管的两笔原任务独验并最终合并。[研发 Issue #2332](https://github.com/wcyws/xui/issues/2332) · [原公开记录](https://github.com/wcyws/xui/issues/2318#issuecomment-7282323829)

## 数据与可验收行为

基线 `feaf504d` 的 C29-F10 部署导航、C29-F17 精确 Task GET 和 events 已接入。复用 TasksPage、useTaskEvents、taskLabels 和原详情 JSON、日志、同节点观察入口。生产者在 internal/controller/deployment/push.go 将 PushResult 序列化到任务 payload。result.go 按节点公开字段解码回执，internal/contracts/bundle/bundle.go 定义 apply 的 JSON 名称，internal/node/quota/apply_enforcement_plan.go 按实际作用域记录决定。只做该 wire 的直接页面适配。

- 目标来自 payload.revision_id。回执来源为本任务 payload.receipt，request_id 标识该笔应答。绑定失败取 data.failure_phase，保留既有任务阶段。data.apply.nodeId 标识节点，runningRevisionId 是请求后已知实际运行修订，revisionId 是请求目标。恢复或失败时如实表达有来源的事实。
- 两项结论分别判断。额度判断取回执 data.enforcement 的 NodeID、RevisionID 与本任务节点、实际运行修订相符，Recorded 中 Scope.Type 为 node、Scope.ID 为同节点的一行布尔 Allowed。只有其他 scope、身份不符、相应字段缺失均不能补该结论。Complete、Actions、总状态、当前观察都不提供该判断；限制也不能擅自解释为已经测到耗尽。
- 按 Issue 的失败/允许两种公开事实在现有小型验证中断言可见中文、来源和缺证，再核身份错配、其它 scope 和旧 Task。原 JSON、持久日志和当前节点观察链接继续工作。PM16 亲自运行原页的直接验证并核实际生产序列化。两笔私件只由 PM00 读回。

## 执行和接续

从 docs/README.md 唯一链进入本合同。读 PRODUCT 的中心保存与节点应用、两层流量，11/28 公共简中优先、PM16 WEB/TasksPage、C29-F10/F17、#2018 任务事件页和 #2265 独立观察入口。精确输入以原生产者和上述公开记录为准。Worker W16-2332 直属 PM16-2332，使用共享 role-mailbox 按 WORKFLOW 回执与报告；首报含实取基线、身份、配置和区间。唯一产品分支 codex/pm16-push-task-receipt-2332；Worker 在 PM 指定的 detached 树提交，PM 快进同一分支并交唯一 PR。Worker 可写 TasksPage.tsx、必要的直接 UI 组件及现有 TasksPage 小验证。PM 维护本合同、README、受影响的 WEB 与 C29-F17 现状。其他路径经直属确认。源码、测试与现场分别归其有权 owner。

本任只到该界面候选、可运行的研发证据和同题返修交清。若原身份/字段不足、同义结果在途、写权冲突、涉及 API 或现场、上下文承压，报具体差异并沿直属链确认接续。无 helper、现场、私件或新下发。保全 .6/#2250、.38、两试用、原 data/钥及 #2330/#2331。Worker 与 PM 同用 root 自有 daemon 和授权环境，Astra/high 处理混合字段及历史回执身份，never/full。运行配置和回执在本题 role-mailbox。

## 研发验收与产品接续

PM16 在 assigned 分支快进至 Worker 首笔 `5c080a56` 及返修 `4a6412d0`，检查 Task GET/events 渲染与生产者的序列化。基线仅能从 JSON 查回执；此版本可从「本次下发结果与节点回执」直接读字段。节点绑定失败时同时显示目标修订、「回执未确认」和「未取得匹配的节点级执行记录」。有匹配记录显示「允许（来自本次回执的节点级执行记录）」。旧记录缺请求 ID 时，其他有来源的字段独立显示。

在同一源码运行 `node web/tests/TasksPage.component.test.mjs`、`node web/tests/DeploymentsPage.component.test.mjs` 和 `npm --prefix web run build` 均通过。前两项使用现有组件验证入口；回执输入按公开事实和 Go wire 构造，覆盖混入其他 scope、节点/修订不符、旧记录、原 JSON 与持久日志。打开任务只读取 Tasks 接口，点击独立观察链接后进入同一节点，并可显式重读。[Worker 源码](https://github.com/wcyws/xui/commit/4a6412d062d652c0aee10070706e2c3a26de6cc5) · [单一 PR #2333](https://github.com/wcyws/xui/pull/2333)

PM00-2318 从同一 PR 固定版本在其有权工作副本经「部署应用 → 查看原任务详情与日志」分别读原 Task `4ec19340e3991ed758fee65dec00687a` 和 `68875a1043b464e9c572ed0df31a701e`。本任续到此次独验反馈及原 PR 收口：研发亲验和返修均在这条父子提交链，交接会重复核对字段和基线差异；原件、合并和发布权限明确。若验收引出其他产品能力或新的权限依赖，向直属主管交清届时的成果与写权。
