# 已保存配置 Push 与精确 Task 结果 — #1793

## 冻结合同 v1

一个结果：用户在 `/deployments` 选择真实持久 Node，明确 Push 已保存配置，保留返回 queued Task ID，手动 Refresh 同一 ID 并查看真实结果。仅交 C29-F10 的这一子集；Diff/Compile/Rollback、rich history/logs/stream、编辑/保存、Bootstrap 与现场 unknown 确认仍是原 owner 的目标。

- integrating PM `PM16-1793` → `SUPERVISOR`；任务 [#1793](https://github.com/wcyws/xui/issues/1793)，tracking [#5](https://github.com/wcyws/xui/issues/5)，唯一产品分支 `codex/pm16-saved-push-1793`，唯一 PR 在本页及 README 登记。
- 初始产品基线 `070bc45e5807832056df9853f0c98a9cc000564d`。Worker `WORKER-PM16-1793` → `PM16-1793`，assigned `/work/xui/.worktrees/worker-pm16-saved-push-1793`，detached 于包含本合同的冻结提交；返回提交由 PM 集成，不另建分支/PR。
- Worker 初始 `gpt-6.1-sol/high`：稳定 HTTP DTO 的普通 UI/adapter 实现，按 DELIVERY 可在原会话新 turn 升档。PM 实际 `gpt-6.1-sol/max`。原生 thread/turn、精确冻结提交及启动回执留 Issue/PR 与 PM `.local/pm16-1793/`，不据活动状态推断交付。
- 共享唯一 mailbox `/work/xui/.local/role-mailbox/state.sqlite3`；入口 `/work/xui/tools/role-mailbox/role-mailbox`。按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md) 连接/通信，首核后 status，错误前提/阻塞及时报告，独立结果最终 delivered 后自然 final。

## 启动与适用 current

先完整读 [docs 入口](../../../README.md)、USER_REQUIREMENTS、DELIVERY，再本任务作为 Worker route；读取 [PM16 README](../README.md) 当前合同、[WEB](../WEB.md) API/production executable 与 [产物合同](web-production-artifact-656.md)。读取 PRODUCT 的中心保存与节点应用、Task 列表 API ownership、不可违反边界；ARCHITECTURE 的总体框架、注册方式、依赖方向。由 [catalog 导航](../../../catalog/README.md) 完整取 C29-F10/C02-F08/C02-F22/C02-F56 和直接 provider C03-F05/C19-F04/C06-F10，读取 [API_COMMANDS](../../../catalog/API_COMMANDS.md) 的中心 Push 和 Task 读取合同；代码核生产注册/消费。来源判断 [Reviewer](https://github.com/wcyws/xui/issues/1403#issuecomment-5959810632) 仅本项与 Reference，不重读其他候选研究。Role/Git 生命周期只引 current DELIVERY/GITHUB，不恢复旧任务派遣步骤。

## 输入、输出与调用链

- `useNodes` / `ApiClient.listNodes` → `GET /api/v1/nodes`，七字段真实持久 Node summary，使用现有类型和顺序，不伪造在线状态。明确选择目标后才允许 Push。
- 新 seam `pushNodeConfig(nodeID): Promise<Result<TaskRecord>>` → `POST /api/v1/nodes/{encodeURIComponent(nodeID)}/push`，JSON body **只能 `{}`**。202 common envelope 的 `data` 是完整 queued Task；保留原 `data.id`。不提交 Draft/Core/Slot 覆盖。
- 新 seam `getTaskRecord(taskID): Promise<Result<TaskRecord>>` → `GET /api/v1/tasks/{encodeURIComponent(taskID)}`，200 common envelope；手动 Refresh 精确返回 ID。GET 无 body/query，不用最近20条 Task 猜结果。
- 既有 `TaskRecord` 九字段原样：`id/kind/node_id/payload/status/phase/progress/created_at/updated_at`。`kind/payload` opaque JSON；`node_id=null` 保留；progress 保原整数，不换算百分比、不制造 logs/phases 或转换 rich Task。
- 202/queued 只表示接受。**仅 GET 后端 `status=succeeded` 且 `phase=applied` 显示应用完成**；`failed/unknown` 结果未知，普通失败显示后端状态/阶段。UI 不读取 payload 推断成功。Refresh 失败可见并保留已有 Task 证据；POST 运输/无有效回包时可见“结果未知”，不能宣称 Node 确定失败或成功。
- 每次显式动作仅一次请求，无轮询、自动重试、自动重放。选择变化不把原 Task 改绑目标。原 rich history、mock 行为全部保留；新的真实区域不受 rich listTasks unavailable 遮挡。mock 新增方法明确 unavailable，不编造 Push 成功。
- REST 复用原 TaskRecord parser 与 `Result`/结构化 `ApiError`，后端 code/message/request_id/details 继续可见；不添加新错误载体。
- 真实链为 REST → 已交生产 C02-F22 / PM07 Prepare/同库冻结/compile/revision/策略 → Task/runner → SSH/SFTP → CLI/UDS/Agent/官方 Core → 本次整体回包/Finalize → TaskRepo → C02-F56 / C06-F10。不重做 #1790 后端。Previous 每请求 nil，限制与 unknown 债仍归 PM09（必要 PM08）→PM07，不添加成功 cache 或 unknown 证明体系。

## 精确允许路径与职责

Worker 仅可修改：

- `web/src/pages/DeploymentsPage.tsx`
- `web/src/api/ApiClient.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `web/tests/restApiClient.contract.test.mjs`
- `web/tests/DeploymentsPage.component.test.mjs`（新）
- 本任务文件：实现/最小验证/反证证据。

Worker 自己 `.local` 可保存临时材料；node_modules/dist 和 production generated staging/binary 可按现行 build ignored 生成。PM 单写 README、WEB 与 #1793 授权 catalog 四行/三边，Worker 不写共享 catalog。不修改 backend/node/contracts/migrations、TasksPage、types、App/router、package/lock 或其他 tracked 路径；不删除旧 rich history/mock 业务。确有遗漏路径或合同反证，先暂停冲突部分向 PM 给最小事实、影响与调整建议，普通技术实现自主处理，跨目标/ownership 由 PM→Supervisor。

## Reference 与最小证据

PM 已实际核 `/work/xui/reference_projects/MHSanaei__3x-ui` commit `2730e4d071ae7d05225d44930463fccfa89b630e`，读 `frontend/src/pages/index/IndexPage.tsx` 的 stop/restart（约111–119行）→真实 refresh。采用显式操作与状态读取分开的普通流程；XUI Refresh 必须手动，拒绝该项目 endpoint/envelope、操作后自动读取、重启等额外行为。Worker 实读此源码，记录采用边界，不做设计专项。

Worker：现有工具完成 typecheck/build、受影响 REST/组件行为验证，证明 `{}`/202/ID、手动 GET、成功/unknown/错误显示及无自动再 Push，保原 rich 区域；小步验证后提交。提供 commit、实际路径和最小验证/遗留，超权限文档交 PM。

PM：固定候选 head 独立读 diff/真实生产 consumer，运行 ordinary typecheck/build 与受影响验证；用既有 build-production 生成嵌入 SPA，在真实 Controller/同库及 SSH/SFTP/CLI/UDS/Agent/官方 Core 链至少一次浏览器 Push→202 queued ID→手动 GET 同 ID→实际终态，另保 unknown 真实来源/显示证据。可复用 #1790 准备数据/隔离技术，必须明确 canonical config/identity/binary/API/service 预备、systemctl/busctl 受控隔离宿主、私有 CLI chroot/同文件路径映射；不以 mock fetch 代替闭环，不重验 Apply 全矩阵。PM 独立验收、唯一产品 PR 合并、Issue/current、Worker accepted/自然 final/精确 archive 读回与干净树回收后才向 Supervisor delivered。PM 归档/树回收由 Supervisor 完成。

## 当前任务状态

实现、独立验收及 Worker 收口已完成；唯一产品 PR [#1794](https://github.com/wcyws/xui/pull/1794) 包含代码、领域合同和授权 catalog。产品合并/Issue/分支及 PM 资源最终事实在 tracking [#5](https://github.com/wcyws/xui/issues/5) 最终包记录，不在本页循环追加 merge SHA。无实现阻塞或新增债，PM 的整体能力交付由 Supervisor 接受/收口。

## Worker 实现与最小证据

- 首核：root 自有 `/root`、`/root/.codex` 与 config/auth 文件；原 thread `01a0fe1c-5deb-7321-8638-6db93939701c` live 为 `gpt-6.1-sol/high`，assigned cwd 干净 detached `c238444107efa64d0b15138191149329e47a5d40`。全局配置的 Astra/medium 未覆盖本 turn 的显式 Sol/high；首核已向 PM status。
- Reference 实读：`MHSanaei/3x-ui` 实际 HEAD `2730e4d071ae7d05225d44930463fccfa89b630e`，`frontend/src/pages/index/IndexPage.tsx` 的 `stopXray/restartXray` 显式 POST→refresh 调用。采用显式操作与真实状态读取分开；XUI 只手动 Refresh，不采用其自动读取、重启、endpoint/envelope，未复制参考代码。
- PM catalog `5f699950` 已 fetch、完整读四个对应 CSV/MD 合同及三条边并精确 cherry-pick 为 `eedf28fd5cf1594e7634e7fe2ad4888893c83423`，已回执 `pm16-1793-catalog-v1`。PM 集成时仅选 Worker 后续实现/证据提交，不重复此 catalog 提交。
- HTTP adapter：新 Push 仅 POST JSON `{}`，只接受 202 完整 queued Task；新精确 GET 无 body/query，拒绝返回另一 ID，复用原 parser/Result/ApiError。mock/unavailable 新方法明确不可用，旧行为保留。`npm run typecheck`、`node tests/restApiClient.contract.test.mjs` 已通过；覆盖原九字段、编码 ID、opaque/null payload、真实错误诊断与运输结果未知，每次调用一次请求。
- 环境：在 assigned `web/` 执行 `npm ci` 安装锁定依赖，仅生成 ignored node_modules；未修改 package/lock。
- 页面：独立已保存配置 Push 区域复用 `useNodes`；明确选 Node 才可提交，进行中按钮禁用；接受后保留九字段 Task，选择变化不改绑任务。仅手动 GET 后端 `succeeded/applied` 显示应用完成，`failed/unknown` 保持未知；普通失败显示原状态/阶段，Refresh 错误保留原证据并显示后端诊断。原 rich history 渲染链未删除。
- 页面最小验证：`npm run typecheck`、`node tests/DeploymentsPage.component.test.mjs` 通过。实际挂载 `DeploymentsPage` 注入生产 REST client，以 HTTP 响应 fixture 验证选择→POST `{}`/202→准确 ID→手动 GET、运输未知、opaque payload 不判成功、进度原整数/null Node、读取错误后恢复、无自动请求及原 mock rich history/logs。此组件证据不是实际 Node 链终验。
- 最终 Web 构建：assigned `web/` 的 `npm run build` 通过（tsc + Vite，61 modules）；ignored `web/dist` 已生成。`git diff --check` 通过，自查调用链为页面→ApiClient→production REST→既有注册路由；Worker 自有 diff 仅精确 allowlist 七个 Web 文件及本任务，未改 PM README/WEB/catalog、backend/types/router/package/lock；catalog 仅接收上述 PM 提交。
- 小步实现提交：`b21b336c78153ee1085948af4d66ab1a4cafc7e6`（HTTP adapter/REST验证/任务证据）、`f12f8430192bef5c38000c4577f362975db09de0`（页面/组件验证/任务证据）。最终证据提交与 committed exact HEAD 随 mailbox delivered 返回；PM 只顺序集成 Worker 实现/证据提交，排除已在 PM 分支的 catalog。
- 交付边界：Worker 未 push/merge，未新增分支/PR，未做实际 Controller/Node 或 production embed 终验。PM 按本页真实链合同独立验收；README/WEB 的 API boundary/current 和共享 catalog 继续 PM 单写。无新增债；既有 unknown 现场确认债及其 owner 按冻结合同保持。


## PM独立验收与交付

- PM 固定候选 `e13bc25afdb815ed5bad1a9c6691569b38024e0a` 独立读取全部 code/test diff、production ApiProvider/REST 和已注册 Controller provider/caller；Worker head `512078644935ab4d39797e93e66f02865f03b83c` 的三个实现/证据提交精确集成，代码内容相同。只有授权七个 Web 文件、三份 PM16 文档和 catalog 四行/三边改变；CSV/MD 完整对应字段一致，owner/points/path/task 映射未变。最终追加仅文档，不重复产品测试。
- 本 PM fresh 命令：`bash web/build-production.sh`（npm ci/build、61 modules、staging、真实 ignored `web/xpanel-controller`）、`npm --prefix web run typecheck`、`node web/tests/restApiClient.contract.test.mjs`、`node web/tests/DeploymentsPage.component.test.mjs` 均 PASS；`git diff --check` PASS。PM 首次 typecheck 因 assigned 树尚无 node_modules 未执行，production build 的 canonical npm ci 补齐后通过；package/lock 未改。浏览器前用 Playwright 安装 Chromium 155 及实际缺少的 Ubuntu 运行库，浏览器资产和配置在 PM `.local/pm16-1793/`，未增加产品依赖。
- 实际 executable SHA256 `d1fd9f387a483d9145c6971f85a1b637a6d5f703e48c0bf058e87b2bad7d0851`，嵌入新 `index-DoTu7OO1.js`；浏览器直接加载该 executable 的 `/deployments`，默认 production REST，未覆盖 fetch/route。截图已实际查看，既有 rich unavailable 不遮挡选择/Push/Refresh。
- 一次成功：浏览器 POST JSON `{}` 得到 202/queued Task `2f939d7614f908943ac1f72fc4db1766`，仍显示接受；明确点击 Refresh → GET 同 ID 得到 `succeeded/applied`，才显示完成。真实同库冻结/编译/revision/匹配策略、SSH认证/SFTP、CLI/UDS/RunAgent/Node SQLite、官方 Xray 26.7.28/5ca6f4b process/proc/API实际执行；实际允许用户集、Complete 和中心 applied `bb0d64ee75de10b7d2fc4d2c541febeb` 配对。
- 一次真实 unknown：第二次浏览器显式 POST{} → queued Task `e2e0863aa4b73ac0dec5f4966fdd333c`；SSH fixture 只在实际 CLI/Node 执行结束后丢回包，生产 PM07 真实 snapshot/parser 保存观察。手动 GET 此 ID 为 `failed/unknown`，页面明确结果未知；payload 即使含匹配的 running revision / applied / succeeded 观察原值，也不驱动成功。中心 applied 仍为第一次成功标识。恰两次 Apply/两次 SFTP，无重放；整个生产进程还按既有 scheduler采集，snapshot 共8次，不能把这个总数误报为新增 UI 轮询或只进行一次 snapshot。
- 浏览器网络保存并核对：1个 Node GET、2个 Push POST、2个对应 Task GET；两份 POST body均精确{}、四个 Task响应均完整九字段，无最近列表、轮询、retry或重放。REST/组件证明覆盖 POST运输结果未知、Refresh错误保原证据/后端诊断、普通失败、opaque/null/progress原值及保留原 mock rich history/logs；这些响应 fixture 证据与上述真实浏览器链明确分开。
- PM fixture 从已交 #1790 `internal/controller/app/center_push_integration_test.go` 复用准备和受控工具，放 assigned `.local/pm16-1793/fixture/chain_test.go`；用真实新 executable 替代其旧注入SPA，并只留浏览器成功/丢回包两条路径。运行 `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray PM16_REPO=<PM assigned cwd> PM16_EVIDENCE=<PM cwd>/.local/pm16-1793/real-chain TMPDIR=<PM cwd>/.local go test ./.local/pm16-1793/fixture -run '^TestBrowserPushFixture$' -v -count=1 -timeout=25m`，PASS、无 SKIP。浏览器通过 signal 文件协调场景继续，但请求和业务结果均由真实服务产生。
- 证据边界：Node canonical config/identity/binary/API/service、VLESS Draft/身份/绑定及 A/B策略明确预备；systemctl/busctl受控隔离宿主daemon，使用上游 smoke 文件锁及“宿主unit初始不存在”门槛。CLI在私有chroot，SFTP canonical path只映射到同一物理文件供chroot外真实Agent消费。没有声称 Bootstrap、实际宿主systemd或完整编辑/Profile流程已交，也没有重新验证整个 Apply/恢复矩阵。fixture正常停止，测试owned `xray.service` 已移除，原节点计量/限制与 Previous每请求nil不变。
- Worker delivery564已由PM独立验收accept；原turn `01a0fe1c-5ed0-7dc1-853c-8eebd20f5e57` 自然completed/error=null，定向末页核final_answer；精确thread `01a0fe1c-5deb-7321-8638-6db93939701c` archive后在archived列表读回，干净detached Worker树已回收，没有另建Worker分支/PR或唤醒旧Role。PM归档/PM树回收仍由Supervisor处理。
- 本地完整证据入口 `.local/pm16-1793/pm-independent-acceptance.md`、`proof.json`、`browser/` PNG/trace/network/原HTTP body、`real-chain/` 真实来源、`pm-real-chain.log`、ordinary检查日志和Worker归档读回；Supervisor回收PM树前保全所需运行证据。永久可审查合同及上述实际结果随本产品PR和tracking保存。
- 后继边界：本次只接通 C29-F10 的已保存配置 Push/单 Task结果；Diff/Compile/Rollback、编辑/保存、rich stream/logs、Bootstrap和持续限制仍未交付。unknown现场运行/完整限制确认仍归PM09（必要PM08）→PM07，未用旧confirmed行/持久匹配升级applied，未增加成功cache。Zcode公开四队列本轮fresh为空，本结果是主线直接消费，没有值得另拆的独立旁路。
