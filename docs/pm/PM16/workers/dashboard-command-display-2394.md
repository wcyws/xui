# 管理就绪汇总与命令目标展示

PM16-2394 直属 SUPERVISOR [#1403](https://github.com/wcyws/xui/issues/1403)。PM [#2394](https://github.com/wcyws/xui/issues/2394) 集成唯一 W16-2395 [#2395](https://github.com/wcyws/xui/issues/2395) 的 C29-F01/F13 结果。原 12 月 4 日第 3、4 项与末段要求管理员一眼辨认真实状态、办理对象和下一步，按需打开细节。发行 #2389 在固定 `99453ba8` 的 1440px 和 390px 成品中，记录有效 503 被标成网络无法连接、普通命令区域夹入长节点 ID。证据已由 PM 对照原始响应和页面，两处须由各自真实数据驱动。[反馈原文](../../../archive/2026-12-04_USER_ALPHA3_FEEDBACK.md) · [原反证及允许范围](https://github.com/wcyws/xui/issues/2394)

## C29-F01 · 运行总览

一级「运行总览」从原 `restApiClient.getDashboardSummary()` 单次同源 GET 读取 C02-F58。合法 HTTP 200 的 `ready` 与 `not_ready` 仍按各自状态、生成时间、可信来源及观测时间展示。

仅 HTTP 503 加现有有效 `ok:false / UNAVAILABLE` 信封表示中心回答本次无法提供可信就绪汇总。页首用简短中文说明「暂时无法取得管理就绪汇总」和可在下方查看各节点的管理状态与观测时间。保留原安全错误文字、原码及请求标识供管理员展开核对，使用现有 ErrorBlock 承接展示。原因精度以实际响应为限。读取失败时无可信汇总值、节点归因或具体数量。已有健康、观察、探针和在线身份区域各从自己的来源读取，已有历史保持原时间与范围。

原 fetch 拒绝仍属网络无法连接。坏 JSON、坏 200、坏 503 信封或其它不满足本接口合同的响应仍为非法响应。既有 GET、刷新和独立读取、C28-F01 汇总算法、C02-F58 DTO 及信封保持。[当前 Web 消费合同](dashboard-rest-consumer-629.md) · [汇总来源合同](../../PM09/workers/dashboard-summary-read-contract-625.md) · [产品语义](../../../core/PRODUCT.md#dashboard-persisted-snapshot-readiness)

## C29-F13 · 系统维护

从系统维护选择已有管理资格的节点，进入「快捷命令与执行」。普通命令区域使用所选节点的名称、SSH host:port；常用动作与受理后的「查看原命令任务」用动作文字。来自另一节点的原任务即使仍可回看，也不得被冠以当前选中节点。原链接继续携带同一接受任务 ID，详情可读原目标与原记录。

打开原最终确认，先看到准确名称和 SSH 地址、完整原命令及影响提示，完整节点 ID 可在同一个确认内按需展开。保持原 `SystemPage` 的已保存目标、确认失效与 pending 规则；取消零 POST，明确确认才向原 `/api/v1/nodes/{id}/commands` 提交一次精确 node.id 和未改写的命令。HTTP 202 只代表接受。原 Task 的节点、kind、结果、日志、未知边界和回访原 Task 的数据继续使用同一记录。中心快捷命令库、权限与执行合同沿原行为。[公共运维合同](admin-system-operations.md) · [PM13 原命令合同](../../PM13/workers/custom-command.md#system-确认与既有行为) · [产品和 Task 合同](../../../core/PRODUCT.md#task-列表-api-ownership)

## 实际采用的界面层次

固定 1Panel `283ce138757092ef1a7688589010d1a45e8dba84` 的节点抽屉以名称选择、地址辅助识别，点击只选择当前行；行操作按可见性选出常用项，其余收入「更多」菜单；抽屉以内容和底部动作分区。三个文件已与当时上游 `34fab0a0ab461c385bd2fac3b46a08e7bd13b07b` 核为同内容。复用 XUI 原选择目标、ErrorBlock、原命令确认与浏览器的 `details`，使正常状态、名址和动作在主层，内部证据与准确 ID 按需打开。1Panel 的 Vue/Element Plus 组件及其节点授权模型不进入本 React 成品。[节点抽屉](https://github.com/1Panel-dev/1Panel/blob/283ce138757092ef1a7688589010d1a45e8dba84/frontend/src/layout/components/Sidebar/components/node-drawer/index.vue) · [常用动作及更多](https://github.com/1Panel-dev/1Panel/blob/283ce138757092ef1a7688589010d1a45e8dba84/frontend/src/components/table/TableOperationActions.vue) · [详情布局](https://github.com/1Panel-dev/1Panel/blob/283ce138757092ef1a7688589010d1a45e8dba84/frontend/src/components/drawer-pro/index.vue)

## 本任与验收

- PM 工作树 `/work/xui/.worktrees/pm16-dashboard-feedback-2394`，唯一分支 `codex/pm16-dashboard-feedback-2394`，产品起点 `99453ba8b65ce828961b242ccf620ccee96f492f`。Worker 工作树 `/work/xui/.worktrees/w16-dashboard-feedback-2395`，detached 在本合同冻结提交。用默认 Sol 6.2 max、never/full，依据是两个直接消费点已定位、既有合同承接。实际创建、基线和状态见 W16-2395 的启动回执。
- Worker 允许写 `web/src/api/restApiClient.ts`，直接需要时写 `web/src/api/errors.ts`、`web/src/components/Errors.tsx`，以及 `web/src/pages/DashboardPage.tsx`、`web/src/features/system/CustomCommandPanel.tsx`。定向验证允许 `web/tests/restApiClient.contract.test.mjs`、`web/tests/SystemPage.component.test.mjs`、`web/tests/system-operations.browser.mjs`、`tools/pm13-custom-command/browser.mjs` 对应断言和现有链接选择器。Worker 原位维护本文件的「实现与证明」，PM 维护 README、WEB、F01 REST 与公共 System 的现行展示合同和唯一产品 PR。
- Worker 读 [唯一启动链](../../../README.md)、[产品定义与交付](../../../core/PRODUCT.md)、架构的 [Web 依赖](../../../core/ARCHITECTURE.md#依赖方向)、上列完整适用合同及实际 provider/consumer；按 [通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) 给直属 PM 首次 status、首次真实集成 checkpoint、结果交付。共用命令 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`。日常技术自主完成，发现范围或产品反证交 PM。
- Worker 实现、焦点验证和可运行材料一并交回。最低证明涵盖有效 503 对照 200、fetch 拒绝和 malformed，正常动作层次及精确回执/链接，并提供能从嵌入 SPA 验证的入口和必要输入。PM 同自己独立输入使用正式 web/build-production.sh，分别从 1440px 和 390px 主导航复走真实 503、独立节点观察及所选命令目标、展开精确核对、取消与原任务回访。相邻历史证明沿原版本引用。
- PM 本任到唯一产品 PR 合入、两宽实证及给主管可固定 SHA、历史观察和诊断边界，收口 Worker 与领域任务。Worker 本任到交回两个真实消费点、合约证据、源码提交及自有运行环境退出，由 PM 接续验收。发现须改汇总 provider 或执行合同、涉及跨域或发行现场、反证扩大、关键证据缺失或上下文承压时先核本任，再把具体反证沿直属链交回；可独立部分继续。
- 仅用本地隔离中心和自造数据；Worker 的测试素材放其自有 `.local/2395/`。发行材料由 PM 阅读获准证据后给出本合同事实，私人原图、密钥、库、发行现场、专用 NAS/Docker 入口和已有 VM 都沿原保管。#2373 全局、#2389 重固定/现场/公开由原主管与发行 PM 接续，已经 accepted 的角色保持收口。本结果无获准延期债。

## 实现与证明

`restApiClient.getDashboardSummary()` 在 HTTP 503 时用现有 `parseBackendError` 检查信封，只接受 `UNAVAILABLE` 为后台汇总不可用。`DashboardPage` 用原 `ErrorBlock` 给出查看各节点管理状态与观测时间的指引，展开后保留本次错误原文、错误码与请求标识。两个合法 200、fetch 拒绝与非法响应沿用原分支。节点健康卡沿其独立的 GET 读取。

`CustomCommandPanel` 采用上文 1Panel 源码的名称、地址和动作优先层次，直接使用 `SystemPage` 传入的已选节点和原确认。完整节点 ID 放在确认内的浏览器折叠区。提交仍按原已确认的 `node.id` 与命令全文执行。受理区使用「命令任务已受理」和「查看原命令任务」，路径携带原任务 ID，选另一台机器时仍指向原任务。两份既有浏览器脚本同步了命令确认的可见内容或回访链接，路径仍核对最初受理的 ID。

正式构建 `CGO_ENABLED=0 bash web/build-production.sh`、`node web/tests/restApiClient.contract.test.mjs` 和 `node web/tests/SystemPage.component.test.mjs` 均通过。REST 回归逐次核对原同源 GET、200 `ready/not_ready`、有效 503、错误状态与信封组合、坏 JSON 及 fetch 拒绝。组件回归保留原确认失效和 pending 断言，并核对切换节点时的原回访链接。两个既有浏览器脚本通过语法检查。旧 `system-operations` 全链尝试在清单等待具有管理资格的「节点运维」入口时超时。按 PM 指令停止第二次准备，旧场失败留本地，历史验收沿其固定版本引用。

在本树 `.local/2395/run-final`，Chromium 从 1440px 与 390px 主导航实际进入两页。两宽的汇总请求均由同一自建 Controller 返回真实 503/`UNAVAILABLE`。节点卡另收 200，显示自建库中预置的 `not_ready` 和观测时间。第三条登记缺失观察，前两条的状态和时间由实际 provider 读取。展开诊断与各自原始响应吻合。两宽各选不同测试节点，展开准确节点 ID、取消产生零 POST，随后最终确认各发一次原命令且获 202。切换到另一台后，从原回访链接读回最初 ID 与原目标，实际回环 SSH 退出码均为 0。关闭 Controller 后按受理 ID 读取 SQLite，原 Task 和 stdout 与页面观察相符。

复跑先按本地环境设置 Go、`XUI_2395_PLAYWRIGHT` 为 Playwright `index.mjs` 绝对路径、`XUI_2395_CHROMIUM` 为浏览器绝对路径。在成品所在工作树的 `.local/2395` 放入交回的 `run-commands.sh`、`proof.py`、`browser.mjs` 和独立输入 JSON，以 `input.json` 的两个名称、宽度、命令和预期 stdout 为格式。执行 `bash .local/2395/run-commands.sh 新运行目录名 .local/2395/独立输入.json`。入口复用 `web/tests/system-operations.local.py` 的回环 Controller、OpenSSH 和 Agent 准备逻辑，依赖本地 Linux、Python 3、Node/npm、Go、OpenSSH 及非交互 sudo。脚本、哈希、原始结果与证据索引见 Worker 本树 `.local/2395/delivery.md`。

首次按实时采集等待时，精简 chroot 缺少 systemd，实际保存了独立节点观察但没有健康快照，见 `run-01.log`。最终场以仅写自建库的输入验证原汇总和节点卡读侧，实际命令、接受、回访及日志走原链。实时管理健康采集、历史现场及发布由原证据与各自负责方承接。首次真实集成检查点 `6964`，本轮进程已退出并读回监听释放。接续点为 PM 在自己的合入候选及独立输入上验收两宽，再集成唯一产品 PR。

## PM 独立验收

在候选 `67dc5823c808ce31b6cc83612261de0cd064bf49` 用 `web/build-production.sh` 生成嵌入成品，Go 1.26.0，二进制 SHA256 `e88451b01e6374659c32a6bcd48318f2a1a06e83e74e84b7866e91a63e68f305`。PM 使用不同于 Worker 的两台回环 OpenSSH 端点、各自新密钥及预先给定的原命令和双流预期。从主导航的桌面侧栏和手机菜单实际打开两个页面。等同旧产品源码的本地基线同时重现两处 UI 反证。

| 宽度 | 运行总览 | 系统维护 |
| --- | --- | --- |
| 1440px | 真实汇总 503 和独立节点卡 200，展开可核本次原码、原文及对应请求标识。 | 按榆湾的名称与地址选机。确认内核对完整 ID、原命令及影响。取消零 POST，明确确认一次 202，换机后回访榆湾原任务。 |
| 390px | 同一成品真实汇总 503，独立请求标识。节点卡可读最近、历史和缺测，页面无横向溢出。 | 按澄屿的名称与地址选机。准确核对后取消零 POST，明确确认一次 202，换机后的原链接仍打开澄屿的受理任务。 |

两份原 202 请求的目标 ID 和命令逐项相符。原任务详情、SSE 与关停后 SQLite 持久记录按最初受理 ID 回读，各自 stdout、stderr 和退出 0 与独立输入一致，回环 SSH 各执行一次。生产 provider 另用自造健康快照返回真实 200 `ready` 及 `not_ready`，正常页面保留判定与来源时间。浏览器定向中断和坏响应分别显示连接失败与格式无效，REST 回归覆盖有效和非法信封。前后截图及原始响应在自有受限环境保留。

观察快照来自本地预置数据，验证中心读侧和页面对时效的解释。调度采集、整版绿联安装及现场状态仍依原证据与 [#2389](https://github.com/wcyws/xui/issues/2389)。显示纠正沿用原 API、执行、权限、历史和日志合同。PM 的中心与两台 SSH 监听已释放。
