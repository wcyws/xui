# 全局 Client 删除工作区

合同 v1（metadata684/685补授），2026-10-04；能力任务 [#1835](https://github.com/wcyws/xui/issues/1835)，领域 [tracking830](https://github.com/wcyws/xui/issues/830)。integrating PM04-1835 直属 SUPERVISOR，永久 PM04/PM16/PM00/PM17 ownership 不变。完整授权源：`/work/xui/.local/supervisor-client-delete-20261004/assignment.md`。无获准未交债。

## 可验收结果与边界

在现 `/clients` 明确选择已读的全局身份，确认删除该身份及全部独立 Binding。同一 Controller SQLite 原子提交，返回本次实际受影响节点；原 Get/List 与进程重开反映真实持久结果。已有 Draft、其他身份/Binding、A/B 策略、历史累计/周期/贡献水位/raw 不变。原 Compiler 再次读取已保存中心状态时不再包含该身份；原显式 Push 前节点继续使用旧配置，Push 成功后新连接不再接受已删除身份。

本结果涉及 C01-F14/C09-F03/C02-F29 与 C29-F08 删除子集，复用 C01-F19 Tx 读侧及原 production composition/Compiler/Push。不新增独立解绑、Binding partial、Profile、回收站、批量删除、恢复、自动重试/Push/F12/SSH/Task，不宣称全 C29-F08 完成。不修改 schema/migration、PM10、Node/runtime、Compiler、Push、Task wire 或发行。

## 启动与单写者

唯一产品分支 `codex/pm04-client-delete-1835`，原基线 `bd80c626e2aa10b7fb66a7a44c48b3131ca1ac9e`。PM assigned cwd `/work/xui/.worktrees/pm04-client-delete-1835`；PM thread `01a10416-b79f-7ef3-963f-0645327e93bf`，实际首 turn `01a10416-b896-71d2-af39-c27064461a86`、`gpt-6.1-sol/max`、never/full。启动环境/规则 hash/独立可见证据：PM assigned `.local/pm04-client-delete-1835/startup.json`。

唯一正式 Worker 标识 `WORKER-PM04-1835`，父 `PM04-1835`；分配 cwd `/work/xui/.worktrees/worker-pm04-client-delete-1835`，detached 于包含本任务的冻结提交，返回小步提交，不另建产品分支/PR。初始选择 `gpt-6.1-sol/xhigh`：同库删除与节点范围原子性、历史保全及 React 目标/迟到响应隔离需同一结果判断，按 DELIVERY 在允许档位内选择；以实际启动回执确认生效，不把选择当运行事实。正式配置、启动与终态入口随后落 Issue/tracking。

本次已核正式 Worker thread `01a1041f-dcd4-7770-8844-47bfb715a497` / 非空 turn `01a1041f-dd95-7ff1-8be8-d3363f704feb`，实际 Sol/xhigh、never/full、rollout_exists=true、独立cwd过滤列表可见，授权 detached `a07c2fdf`。原始创建与可见回包在 PM assigned `.local/pm04-client-delete-1835/{worker-created,worker-visible}.json`；未预写Worker终验或产品交付。

统一消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`。首次 status、重要 checkpoint、attention→原目标处理→handle、暂停/恢复及自然返回只引 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)、[DELIVERY](../../../core/DELIVERY.md)。不 register 第二箱，不用辅助 agent 冒充正式 Worker。Worker 首次真实 SQLite→service→HTTP 集成证据 checkpoint 给 PM，继续授权工作；PM 冻结及首次能力级集成 checkpoint 给 SUPERVISOR。无 blocker 不等审批；只等下级时自然结束 turn。

PM 独占本任务文档、全部 current/catalog、共享 app/router、唯一产品 PR、独立终验/merge/Issue/tracking/Worker 接受归档与资源收口。Worker 只写下述产品子集与自有 `.local` 证据，不写 shared composition 或文档。涉及普通合同纠正由 PM 原位发布版本并给 Worker 精确取版回执；跨域冲突或未授权业务代码/fallback 删除沿 Worker→PM→SUPERVISOR 上报，不能自行扩大。

启动按 [docs/README](../../../README.md) 完整 USER_REQUIREMENTS/DELIVERY→本 Worker route；适用 PRODUCT 的“高级配置与用户身份”“中心保存与节点应用”“两层流量与限制”“流量计数清零语义”，ARCHITECTURE 总体/依赖方向/单一生成路径，catalog 本题 F14/F03/F29 和直接 F19/F01/F02/F03/C00-F04/C29-F08。Worker 不读/管理/等待 Zcode。

PM已实读原assignment的metadata684/685增量：仅补C09-F03与C01-F14 standalone→既有C01-F02 WithTx及其source/mirror直接caller/edges；F14 DeleteTx不自开事务。既有F02其余合同/owner/points/paths不变，同一产品PR/catalog提交落实；无产品合同变化，不为元数据重跑产品。指令/实际assignment hash与落实commit取1835/PM assigned `.local/pm04-client-delete-1835/metadata-684-685.json`。

## 精确输入、返回与错误

`DELETE /api/v1/clients/{id}`：唯一目标为 Go path value 的精确 `id`，不 trim、别名、查询筛选或请求 DTO。bodyless；handler 不读取 body，不调用 DecodeJSON；body/query 不覆盖目标。ID 非空、无首尾空白，沿现同类接口字符串规则，不新增格式校验。

成功 HTTP200，使用原 common envelope/request_id，data 精确为 `{"client_id":"<deleted ID>","affected_node_ids":["<node ID>"]}`。节点范围来自删除前本事务完整 Binding，含 disabled/空 inbound 关联，node_id ASC，无绑定为非 nil `[]`；不得把失败读范围降成空成功。domain `DeleteReport{ClientID string, AffectedNodeIDs []string}`；service `NewClientDeleter(transactor, repository)` / `DeleteClient(ctx, clientID) (DeleteReport, error)`。只在 commit 成功后回 report，任一失败回零值。

目标不存在 HTTP404 NOT_FOUND，重复删除仍404，不伪装幂等成功；原 sql.ErrNoRows cause 保留。输入语义错误 HTTP400 INVALID_ARGUMENT；缺真实依赖503 UNAVAILABLE；SQL/关联读取/commit 失败500 INTERNAL_ERROR，保原 cause/common writer error。adapter 不透出内部 SQL 或凭据；日志只用安全描述/opaque ID，复用 CLIENT_REPO_DELETE/API_CLIENT_DELETE 事件。

## 同库原子删除

C01-F14 提供 standalone `Delete(ctx, clientID) error` 与 caller-owned `DeleteTx(ctx, *sql.Tx, clientID) error`。standalone 用现注入 TxRunner；Tx 入口仅使用传入事务、不自开/结束。删除目标全部 `node_client_bindings` 后删除目标 `clients`，RowsAffected==0 为 NotFound；任何失败由 owner 回滚。现 Binding FK RESTRICT，必须以同一事务完成两表清理，不改 FK/schema，不删其他表。

C09-F03 在一次现 core.WithTx 内先调用现 C01-F19 `ListBindingsByClientTx` 核目标并读取完整范围，再调用 DeleteTx；成功提交后返回 ID 与真实范围。不能以直接 DB 读取冒作同事务，也不能先提交再查范围。现 F19/缺失语义保持，不过滤 enabled，不读策略/账本，不改 Draft/applied。

PM 用同一 transactor/clientRepository 构造 ClientDeleter 注入 `Services.ClientDeleter`，router 注册 `NewDeleteHandler`，route_count 34→35。原 Compiler/Push 不改，以原生产 consumer 验证已保存输入的变化。

## 网页行为

仅对当前明确读出的真实 GlobalClient 提供删除操作。先展示确认区域，明确 ID/name/email、删除身份及全部 Binding、保留历史、中心删除不等于节点已应用；取消不发请求，确认只发一次 bodyless DELETE，进行中阻止重复提交。无需显示协议凭据到确认/截图。

成功用真实 report 显示“中心已删除；本次未 Push，节点应用未核对”和实际受影响节点，给原 Xray compile 与 deployments 导航；空范围如实显示没有 Binding。移除该目标工作区及其页面内身份编辑缓存、刷新原列表，不自动选择其他 Client。只清已删除目标，不清其他身份/Binding/B 未提交输入或创建表单；删除成功但列表刷新失败仍保真实删除 report 与独立列表错误。

失败保目标及输入，显示安全 code/request_id。网络/无可信回包明确删除结果尚未核对，用户可显式 Get/List 核对，不自动重试或断言未删除。确认绑定当时目标；切换身份/卸载/API 更换后迟到响应不能清当前新目标或覆盖其输入/结果。沿原请求隔离风格，不建新状态框架。原 mock/fallback 保留，新方法在 mock/unavailable 明确 unavailable，不伪造删除。

## Worker 允许路径

- `internal/controller/clients/types.go`，新增本删除 `delete_client.go`、直接测试。
- `internal/controller/store/clients/` 新增本删除 `delete.go`、直接测试；必要测试可复用现 fixture，不改其他业务。
- `internal/controller/httpapi/clients/` 新增本删除 `delete.go`、直接测试；既有 helper 只作直接复用，不删除业务。
- `web/src/pages/ClientsPage.tsx`、`web/src/features/clients/` 本删除 consumer 与直接测试。
- `web/src/api/ApiClient.ts`、`types.ts`、`restApiClient.ts`、`mockApiClient.ts`、`unavailableApiClient.ts` 及对应 `web/tests` 直接测试。`index.ts` 未授权，不为新 DTO 出口扩大路径，必要时直接 import types。
- assigned `.local`：源码阅读、验证/构建/依赖/cache/fixture 证据全部保留。

其余代码/文档不写；PM 另负责 app/controller、httpapi/router 及直接 integration test。完成一段并验证后小步提交，给 PM commit/paths/命令/真实结果与反证；不 merge/关闭 Issue/回收自身资源，不读取其他 Role 未提交 diff 或个人认证。

## Reference 与旧成果

PM 本轮本人实读固定源码：Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `src/modules/users/users.service.ts:367` 和 `repositories/users.repository.ts:530`；3x-ui 实际 checkout `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/inbound.go:2052`。manifest 的旧观察不是本次 pin；采用明确中心目标/真实 repository 结果与事务，不采用 Remnawave 自动 RemoveUserFromNodeEvent 或 3x-ui 删除消失 email 统计。短依据见 [REFERENCE_NOTES](../REFERENCE_NOTES.md)，Worker 实读所用固定源，不照抄代码。

旧 #204/PR205 固定 head `d968a22385415a670bd1c1423b1f55e754042c40` 的唯一 Delete diff 已核：采用参数化 ID、单事务、RowsAffected 缺失/cause、持久重开和失败不成功的有效成果，适配当前 clients/全部 Binding/Tx consumer；旧 global_clients 主表-only 与欠债不继承。PM 在新能力实际全交付后才关闭替代，核全部 head/base 引用。旧203仍是Open205 base；全部旧依赖 heads/tree/refbundle/VM/shared.local 保全，其他 stack 不合不删。

## 最小证明与完整完成

Worker 用真实 Controller migrations+SQLite public seam 证明目标含 disabled 多Node范围/空Binding、身份与全部Binding一起消失、其他身份/Binding及Draft/策略/历史不变、缺失404、同库重开；用一个实际 SQL失败证明先清Binding后出错也回滚，不增加故障穷举或 call-count/private-helper 测试。HTTP/REST/page 直接证明精确DTO、确认/取消/成功/真实错误、刷新及目标迟到隔离；TypeScript/production build。普通缺依赖输入如实 unavailable。

PM 固定提交独立检查真实 diff/路径/生产注入/数据流，亲验正常 executable+migrations+SQLite+嵌入 SPA 的删除与保全、同库重开、一个真实失败不半删；亲验原 Compiler 删除后无该身份，原显式 Push 前旧凭据新连接仍可用、Push 成功后该身份新连接不可用而其他身份仍可用。不重跑前序1833/1825/1801历史 fixture，不启动保全VM，不扩全协议/Apply/自治/Bootstrap/unknown矩阵；system-manager 隔离等实际边界写清。

结束须唯一产品 PR 合并、领域及获准全局/catalog 同PR同步、Issue/tracking830/旧204205成果继承处置、Worker独立接受/自然final/精确archive读回与所有 ignored 保全后干净资源收口，再 PM→SUPERVISOR delivered。PM自身接受/归档与资源由 SUPERVISOR 完成；中间provider、checkpoint或Ready不算1835完成。小型终包只给入口/数量/真实证据，不输出巨大资源清单或 secret。

## PM独立验收与交付

PM独立审查Worker固定后端 `0688f97e` 与网页 `080a0fd0` 的16个允许路径，分别承接为 `aaeab4d9`、`fb9936da`；PM装配及真实integration为 `7d2641d5`。正常BuildController复用同一transactor/repository，DELETE经原router/Common writer；service一次WithTx完成范围读取与DeleteTx，无自动运行副作用。永久owner、534个Function与points不变；metadata684/685的同一catalog提交为 `8bfb013e`，F02仅反向caller补授，精确版本见1835。

独立运行本题domain/store/HTTP/app/router关键测试，覆盖真实14次migrations/current2014、含disabled双Node、完整其他身份/Binding保留、其他所有表逐值保留、真实SQL拒绝后两表回滚、缺失/重复404、同库关闭重开和原Compiler目标消失；日志在PM assigned `.local/pm04-client-delete-1835/pm-delete-integration.log`。本次REST/page直接测试、相关ClientsPage回归、TypeScript与production Vite构建均通过，日志在同目录 `pm-web-*.log`。

固定产品tree `8bfb013efd447a65e08cc04a8b53264063690fc4` 的正常Controller executable加载本次构建的compile-time嵌入SPA；通过新删除专用浏览器场景亲验确认真实ID/name/email、取消零请求、真实SQLite500保身份/Binding/B编辑、显式再次确认200返回完整disabled范围、成功只清目标/刷新列表、保其他身份草稿与创建输入。网页两次DELETE（一次真实失败、一次用户再次确认），零其他mutation；正常进程与页面重开后列表无目标且精确Get404。凭据不进入确认截图。

同一新场景经原Compiler、显式Push、SSH/SFTP/真实CLI/UDS/RunAgent及固定官方Core `26.7.28/5ca6f4b` 证明：中心删除后旧配置/历史Bundle/applied仍保持，旧身份新连接仍可用；原Compiler不含目标且保其他身份；用户显式Push成功后目标新连接被拒，其他身份仍可用，中心推进本次新applied。删除窗口内SSH/Task/Push均未发生，其他身份/Binding、Draft、A/B、累计/周期/贡献水位/raw保留。

实证入口为PM assigned `.local/pm04-client-delete-1835/live-proof.log`、新场景及overlay/build版本记录；结果和安全截图在 `.local/t/d-4278027865/{proof.json,browser-proof.json,confirmation.png,deleted-list.png}`。Go overlay只为同次构建嵌入本次Vite产物与新增删除专用证明，不替换产品实现。复用既有公开测试helper，不重跑前序1833/1825/1801生产fixture。Node/SSH/显式Draft/A-B为本次隔离预备输入，systemctl/busctl隔离宿主而启动真实Core；未启动保全VM，不宣称宿主systemd/Bootstrap或完整Apply/协议矩阵。

首次能力集成checkpoint已给SUPERVISOR，无合同反证或获准未交债。唯一产品PR、原204/205成果继承后的关闭、Worker接受/自然终态/归档读回和全部ignored保全后的normal回收以1835/tracking830终包为准；不预写未来merge或Role归档，PM自身交付后的验收归档由SUPERVISOR管理。
