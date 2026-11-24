# 从下发任务查看同一节点采集时的运行确认

唯一 integrating PM `PM16-5-push-node-confirmation` 直属 `SUPERVISOR`，负责 C29-F17、C29-F02 的集成、独立验收、唯一产品 PR 和固定发行。C29-F10 的下发与找回入口沿 [#2263](deploy-task-return.md) 复用。基线 `3e381e5e28ae8ca28c87c5fb0048c9d00e4a45b0`，PM assigned `/work/xui/.worktrees/pm16-push-node-confirmation`，唯一分支 `codex/pm16-push-node-confirmation`。 [PM 指派及 #5 tracking](https://github.com/wcyws/xui/issues/5#issuecomment-7119289830) · [#1403 的用户流程](https://github.com/wcyws/xui/issues/1403#issuecomment-7078528122)

## 启动与适用合同

按[唯一启动链](../../../README.md)读用户要求、DELIVERY 和本任务，再完整读 PRODUCT 的[Controller 运行与交付](../../../core/PRODUCT.md#controller-运行与交付裁决)、[中心保存与节点应用](../../../core/PRODUCT.md#中心保存与节点应用)、[Task 列表 API](../../../core/PRODUCT.md#task-列表-api-ownership)，ARCHITECTURE 的[总体框架、Controller runtime](../../../core/ARCHITECTURE.md#总体框架)、[Controller 领域包](../../../core/ARCHITECTURE.md#2-controller-使用垂直领域包)与[依赖方向](../../../core/ARCHITECTURE.md#依赖方向)。Function 读 [C29-F17](../../../catalog/FUNCTION_CONTRACTS.md#c29-f17--taskspage)、[C29-F02](../../../catalog/FUNCTION_CONTRACTS.md#c29-f02--nodespage)、[原 Task 详情与日志](../../PM00/workers/task-feedback.md)的适用原 HTTP/读回与 UI 段、[Task 页面](c29-f17-tasks-page.md)、[原节点列表](c29-f02-nodes-page.md)、[#2011 详情合同](../../PM09/workers/node-latest-details.md)与 [WEB 对应 HTTP 和 UI 语义](../WEB.md#node-saved-details-2011)。GITHUB、WORKFLOW 取适用动作的完整小节。按 [Reference](../../../core/REFERENCES.md) 和以下源码核直接 provider/consumer。

## 可验收结果

1. 管理员从“部署应用”的已受理原任务进入 `/tasks?task_id=…`，也可用原任务列表或收藏地址读到该任务。原按 ID 读取的 `TaskRecord.kind === 'node.push'` 且 `node_id` 有值时，详情提供可见的“查看节点运行确认”链接。链接目标是原 `node_id` 的一次 URL 编码。其它类型或无节点 ID 的任务没有此入口。GET/SSE 的原现行任务、九字段和持久日志沿现入口，`payload` 保持 opaque，供管理员手动比较。
2. 进入原“节点工作区”后，从当前成功读取的持久列表中按精确 ID 选同一节点，打开已有 `NodeDetails`，使运行确认容易定位。读取列表中、失败或目标已失效时如实展示读取状态或该 ID 不可选。成功列表若缺目标，不请求该节点详情，也不选另一节点。关闭、手动选择其它行、显式重读、API/目标变化和卸载沿原失效规则。原列表、管理表单、按行打开详情、关闭和重读仍可用。
3. 在节点详情用简体中文给出“采集时运行确认”、采集时刻（原 `observed_at`，保留 UTC 精度）、运行修订（原 `revision_id`）、节点确认结果和已有原因。独立区分没有完整观察、观察少确认段、段失败或无值、段成功但 `confirmed=false`、以及 `confirmed=true`。段失败显示已有安全错误信息。false 显示采集时未确认、真实观察时间和已有原因；修订未知显示未取得。已确认仅描述采集当时的节点事实。节点接收时间与本次 HTTP 读取时间各沿原义。完整安全投影原字段与原详情其它区块保留。既有原因可用中文解释，保留原值。
4. 查询只读取中心已保存的观察。界面不从 payload、任务终态、`running_config` 或其他段推断确认，不替用户判断两份修订是否一致。导航和重读均没有额外 Push、采集、SSH、重试或状态写入。原定时采集和持久化继续独立运行。

## 直接实现与复用

- `web/src/pages/DeploymentsPage.tsx` 现 `Link` → `TasksPage.tsx`/`useTaskEvents` → PM00 `getTaskRecord(exactID)`/原 events；现任务 REST 和 router 登记见 `web/src/api/restApiClient.ts` 与 `internal/controller/httpapi/router.go`。仅从已显示的当前原任务取 kind/关联 ID。
- `NodesPage.tsx` 原 `listNodes` 取成功列表、现详情目标与隔离；`NodeDetails.tsx` 原 `getNodeDetail(exactID)` 控制请求和迟返。沿现 `?quota=` 导向已保存节点的页面惯例及 #2263 的编码链接；只扩详情目标入口和确认读法。`GET /api/v1/nodes/{id}` 经过 `internal/controller/httpapi/nodes/get.go`、`internal/controller/nodes/get.go`，由 `internal/controller/app/controller.go` 注入节点仓储与 `NewSavedObservationViewReader`。`SavedObservation.runtime_confirmation` 已由原独立快照安全投影，Node 端 `internal/node/metrics/runtime_confirmation.go` 给出 `no_live_window`、`window_invalid`、`limits_unconfirmed`。这个 GET 不启动 Node 命令。现有正常收录与作业 owner 继续沿 #2011、PM00、PM07/PM08 原权属。
- 按 XUI 基线直接复用上述代码。Remnawave backend 固定 `b22970cc` 与上游 `68536668` 的 `src/modules/nodes/nodes.service.ts#getOneNode` 均先按原 UUID 取数据库对象，缺对象即退出，再聚合所选节点的旧状态。XUI 已有按 exact ID 读取中心持久观察的实现；沿用该生产实现及其缺失/错误语义，不引入 Remnawave 的 Redis 状态或商业字段。打包复用项目 `Dockerfile`、`tools/release/controller/package.sh` 和 `install.sh`，旧固定发行与资产保持可用。

## 单写、证据与工作区间

唯一 Worker `WORKER-PM16-2265` 直属 `PM16-5-push-node-confirmation`，按 [#2265](https://github.com/wcyws/xui/issues/2265) 在 `/work/xui/.worktrees/w16-push-node-confirmation-2265` 从包含本合同的冻结提交 detached 启动。采用 `gpt-6.2-sol/max`，适用于已确认 provider 稳定的三处页面接线和定向验证。实际启动和收口回执沿原 Issue 及消息箱。

Worker 只写以下 tracked 路径，需要的临时材料放自己的 `.local/`：

```text
web/src/pages/TasksPage.tsx
web/src/pages/NodesPage.tsx
web/src/features/nodes/NodeDetails.tsx
web/src/pages/TasksPage.test.tsx
web/tests/TasksPage.component.test.mjs
web/tests/NodesPage.component.test.mjs
web/tests/NodeDetails.component.test.mjs
```

PM 单写本合同、[PM16 current](../README.md) 与 [PM00 部署说明](../../PM00/CONTROLLER_DEPLOYMENT.md)的本次发行段。产品通过同一分支和 PR，Worker detached 只交 exact commit 给 PM。所有 Git 与 wrapper 使用 `gc.auto=0`、`maintenance.auto=false`，fetch 加 `--no-auto-maintenance`。角色消息走[原工具](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) `/work/xui/tools/role-mailbox/role-mailbox` 与 `/work/xui/.local/role-mailbox/state.sqlite3`，首报 status，首次真实集成证据 checkpoint，实质 blocked/decision 或完整 delivered 后自然结束。现有共享主管树只协调，#2250 及归档材料、来宾和写权留原保管。无需业务删除或获准遗留债。

- Worker 在当前组件验证入口提供可运行证明，覆盖精确链接资格和编码、成功列表绑定、不可选与不同节点的隔离、确认值与缺失/失败分支、手动重读只读。运行定向测试与 typecheck，提供正常浏览器步骤、应核字段与测试实际覆盖。工期仅到可用实现与证据、交回单写和原 Role 正式 delivered；真实共同接口变化、需读 opaque payload、新后台动作、资源冲突、验证或上下文负担明显增长时向 PM 复核。若超出区间，保留本次证据、未完项和单写权，沿原任务交回；完整完成后由 PM 独验收口。
- PM 以自建隔离来宾和空 Controller 库，从正常发布包装服务。用自己添加的凭据和节点验证 SSH、按需初始化，保存一套可实际下发的配置。从正常部署页显式下发一次，保留原 HTTP 202/ID、精确任务详情、终态和实际运行修订。点击原任务链接，记录同一节点的已保存 GET、浏览器展示的确认值/时间/修订及与该节点独立原始观察的关系。对照进入前后的 API 方法/目标和 Task 读回，验证打开/重读期间零额外下发，正常后台采集独立于浏览器。缺段、错误和 false 由现有组件材料证明并准确标记。核正常包实际下载、SHA256、安装及运行，交付同一版一条安装命令。
- PM 本任到该一项可安装结果、独立证据、唯一 PR、固定发行及直属 Worker 的真验收与归档，正式给主管交付。解析 opaque payload、扩大 API/采集、#2250/归档资源写入、验证或上下文明显变重时沿直属链重核。到界移交主管继续原用户体验目标，承接新段前按 DELIVERY 核有界续任或实际交接。主管只收到脱敏材料。 [本任区间与交接](../../../core/DELIVERY.md#role-的防漂移与交接)

## PM 独立验收

Worker 的精确实施提交为 `f45023dfc15a86c6e41b413a136c364a17179c03`。PM 读完整差异及原 REST/provider，独立复跑 TasksPage、NodesPage、NodeDetails、DeploymentsPage、PolicyEntryPage、NodeDelete、CredentialDelete 组件、typecheck 和 Web 生产构建，均通过。组件分别证明缺完整观察、缺确认段、段错误或无值、`confirmed=false`、原目标不可选和迟返隔离。 [Worker 验证和交付](https://github.com/wcyws/xui/issues/2265#issuecomment-7119623971)

PM 以新建 Debian 12.15 amd64 来宾、Docker 20.10.24（overlay2）、空中心库和另一台新建节点来宾，用 Chromium `153.0.8010.12` 亲验。中心从 GitHub 取得固定包，校验包与运行镜像，HTTP 取得的 JS/CSS 与本版本构建字节一致。QEMU 内完整 Docker 构建的 Go 冷编译耗时，因此实际发布用同版 Go 1.25.14 执行仓库原 `web/build-production.sh`，再沿 Dockerfile 的固定 Debian 运行层、同 Go 基底的 CA 和固定 Xray 26.7.28 校验产物装镜像，使用原 `package.sh` 和 `install.sh`。源码以唯一产品 PR 的精确 Web 树核对。 [固定发行](https://github.com/wcyws/xui/releases/tag/controller-2265-zh.1)

| 正常页面操作 | 实际核对 |
|---|---|
| 从空库创建凭据和节点，测试 SSH 并初始化 | 首次测试的四项检查都为 `true`。中心首次信任的算法、地址和指纹与自建节点的独立 SSH 指纹一致。原初始化任务 `8d5f8ea8685bfcfe02039ff5d4b878a1` 为 `succeeded/completed`，使用节点组件 v0.1.6 和 Xray 26.7.28。 |
| 保存配置、节点额度与客户端绑定及额度，显式下发一次 | 原 HTTP 202 任务 `00265447405cb96ac526ff25d268be34`，节点 `c910d1d0f4b3fe0a539206a3bcba9914`。原精确 GET/SSE 的同号任务为 `succeeded/applied`、100，六条持久日志。原回执显示修订 `a25fa53037be140f3febe9f8adc49b11`。Xray 在节点回环 `127.0.0.1:24786` 实际监听。 |
| 点击「查看节点运行确认」 | 原成功节点列表选择同一 ID。原详情 GET、浏览器中文字段及同请求 ID 的 SQLite 原始节点观察一致，采集时已确认，修订 `a25fa53037be140f3febe9f8adc49b11`，`observed_at` 为 `2026-11-24T02:21:27.438314069Z`，中心收到于 `2026-11-24T02:21:31.406778744Z`。节点另一次独立原 CLI 查询也确认该修订，时间为 `2026-11-24T02:21:40.187382906Z`。 |
| 重读已保存观察，再返回原任务 | 初次与重读只有两次同节点详情 GET。中心读取时刻从 `02:21:45.589119165Z` 变为 `02:21:47.821789616Z`，返回同一采集记录。浏览器在这个区间只发送 GET。SQLite 的同一 Task、六条日志和观察原始字节保持，额外下发为零。返回后地址和详情仍为原任务号。 |

首次验收脚本误预期新节点 SSH 会返回确认挑战，之后另一次脚本选择器匹配了两处 API 地址输入。保留两个准备记录，在同库同节点依据原首次自动信任规则核指纹、使用精确输入控件接续。实际初始化和业务下发各受理一次。真节点正向覆盖一个回环入站。缺失和失败分支的证据来自定向组件。安装条件、命令和入口见[部署说明](../../PM00/CONTROLLER_DEPLOYMENT.md#一键部署并从原下发任务查看节点确认-2265)。精确合并与归档见原 Issue/消息箱。 [唯一产品 PR #2266](https://github.com/wcyws/xui/pull/2266)
