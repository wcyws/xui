# 真实 Task 进展与持久日志 — #2018

## 目标、责任与版本

正常 `/tasks` 持续显示真实后台任务的九字段状态、阶段、原始 progress 和独立持久日志；断开、重连、同 DB/key 新 Controller 与新 browser 仍按原 taskID 回看。必要生产样例是原 `node.push`，不是演示任务。完整原授权见 [Issue #2018](https://github.com/wcyws/xui/issues/2018) 与 `/work/xui/.local/supervisor-task-feedback-20261011/assignment.md`；领域 tracking [#17](https://github.com/wcyws/xui/issues/17)。

Integrating PM `PM00-2018` 直属 `SUPERVISOR`；唯一产品分支 `codex/pm00-task-feedback-2018`，assigned `/work/xui/.worktrees/pm00-task-feedback-2018`，原基线 `a36b5b18c4f2cd46885602b75bb8aab8a9e66fc8`。PM 首核 native/rollout `01a12ba1-9295-7683-9b0e-039c89e25e1a`、gpt-6-astra/medium、never/full、自有 capi，证据 `.local/task-feedback/preflight.md`。永久 PM00/PM07/PM16 ownership 不变。

用户最新安排（`sup2018-manual-handoff-20261011`）是“本次自然停止后手动交接”：停止新增独立目标/替代Worker/额外会话，现唯一Worker和#2018实现、返修、PM独立亲验、合并及正常子链/材料收口继续；完整交付后delivered并自然final，由Supervisor高层收口，用户手动交接。若确需安全交回或继任先沿原链decision，不自行创建。

冻结 v1（原提交 b22fdf3d），2026-10-11；文档窄补充按指令 `sup2018-catalog-caller-1201`。唯一正式 Worker 标识 `WORKER-PM00-2018`，直属 PM00-2018，assigned `/work/xui/.worktrees/worker-pm00-task-feedback-2018`，detached 于本合同提交；真实thread `01a12ba8-41f8-7632-ae9e-ca9e04ba0312`、首turn `01a12ba8-42e0-7481-afaa-f460519b3ab4` 已核native active/error=null及rollout，gpt-6.1-sol/max、never/full、自有capi；cwd列表1条/nextCursor=null，基线b22fdf3d。创建请求/结果与真实配置回执保留在 PM `.local/task-feedback/worker-request.json`、`worker-created.json` 和原 Issue。初始 gpt-6.1-sol/max：本结果需要共同实现持久顺序、流式读取、原 Push 生命周期与正常浏览器证明，选允许的 max 档；无辅助 agent。

共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，工具 `/work/xui/tools/role-mailbox/role-mailbox`。启动完整读 [README](../../../README.md) 唯一链，本文件是 Worker route；职责取 [DELIVERY](../../../core/DELIVERY.md)，通信/创建/正常 close 取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)。首次核配置/环境/cwd/HEAD并 report status，首次真实集成向 PM checkpoint，最后 delivered 后自然 final。只由 PM 联系、验收、合并和归档 Worker。

## 已读来源、真实调用链与不变边界

产品来源是 [PRODUCT](../../../core/PRODUCT.md) P0 第14项、Task列表与中心保存/节点应用；框架是 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体框架、资源所有权、垂直领域和依赖方向。当前缺口见 [STATUS](../../../core/STATUS.md#尚未闭合的主链)、[PM00](../README.md)、PM16 README 当前Task段/PLAN。旧 #1456/#1323 是历史交付，不是本轮任务。

PM 已直读 contract Task、TaskRepo Create/Get/UpdateStatus/UpdatePayload、TaskCreator/RunTask/registry/Dispatcher、BuildController/StartController/migrations/HTTP server、Task HTTP/router、deployment push/result 和 TasksPage/TaskRecord/restApiClient/useApiData/useWatchTask。九字段已生产持久化；Push只在最终结果 persistResult 更新 phase/progress，现页面只显示所选列表快照；rich Task/watchTask 是另一旧接口，不能替代生产记录。原 HTTP GET success 映射 succeeded；domain queued/running/success/failed 保持。

生产链：原 Push POST -> PrepareDeployment -> TaskCreator/Create -> 原 registry/单 Dispatcher/RunTask -> Push HandleTask 的实际 upload/apply/必要 observation/finalize/result -> 同 caller-owned Task SQLite -> Task events GET -> 同 production ApiClient -> `/tasks` 详情。GET/订阅不得调用 SSH、Apply、task writer 或 dispatcher。构造只注入，迁移仍原唯一 runner。原真实回包、partial/recovery、有限当前运行确认和 failed/unknown 含义全部保留，未改部分引用 [原 Push 合同](../../PM07/workers/center-push-1789.md) 与 [运行确认](../../PM09/workers/runtime-confirmation.md)，不重开 accepted。

关闭详情、切换任务、浏览器断连只取消自己的读取。生产执行仍用 process context；退出取消并排空任务后再关闭 SSH/DB。重开不重建历史日志、不恢复旧私有 plan、不重放 queued/running。原 Push RecoverInterrupted 分类可记录本次实际 process_interrupted 事实，不能声称观察到以前未记录的阶段。

## 持久日志与生产写入合同

- 新 `TaskLog` 独立于公共 Task：`task_id`、`sequence`、`stream`、`source`、`message`、`created_at`。sequence是task内从1开始正整数，精确taskID，stream仅stdout/stderr/system，repository产生UTC。#2018原producer只接task.runner/node.push安全system且原证明保持；[#2020](../../PM13/workers/apt-update.md)仅扩node.apt.update固定apt双流，[#2022](../../PM13/workers/kernel-install.md)仅扩node.kernel.install准确包安装真实apt双流，独立[#2024](../../PM13/workers/kernel-default.md)仅扩node.kernel.default标准GRUB默认操作双流/安全阶段及真实前后回读；[#2026](../../PM13/workers/node-reboot.md)只新增具名node.reboot标准重启双流/安全阶段及真实前后boot/SystemInfo，命令exit与新boot事实分开、unknown不重放，不扩#2018原证明。均沿原Feedback/SQL/GET/events/Tasks、UTF-8/URI处理与恢复顺序，无任意source/新日志平台；新增source不借用#2018原生产证明。 [#2035](../../PM13/workers/system-upgrade.md)仅扩具名node.system.upgrade标准apt双流/安全阶段，真实退出/包观察/kernel提示由该域判据保存；原UTF-8/URI、sequence/UTC与查询语义保持，不扩大#2018原证明。
- 同一 caller DB 新增前向 migration `3008/create_task_logs`；只新增日志表/所需 task-sequence 键，不改历史 migration identity/SQL，不回填日志，不删旧 Task，不增加 cache/中间件/第二持久来源。每条 append 在原 caller-owned transaction 中分配 sequence 并插入，同task并发成功记录顺序唯一；失败不宣称已提交，保原cause，不无限重试。不要在持有长读事务时等待新记录。
- repository `AppendLog(ctx, log)` 返回持久 sequence；日志只追加。单条 message 最多4096 UTF-8 bytes；无效 stream/source、空taskID/非法UTF-8/超限明确 invalid，缺Task not_found，DB/transaction失败保cause。服务 `AppendLog` 接最多65536 UTF-8 bytes，按字符边界拆成不大于4096 bytes的有序块；超总限先拒绝。分块若后续失败，已提交前缀如实保留并返回错误，不伪造整体原子性。
- `ListLogs(ctx, taskID, after)` 只读 `sequence > after` 升序，after 是非负整数，单次最多256条。缺Task not_found，存在但无日志返回空；不TrimSpace/默认替换ID，不因空结果建Task。禁止从最新payload/phase合成过去日志。
- 公共 Task service 提供最小 `SetPhase(ctx, taskID, phase, progress)` 与 `AppendLog` 接缝，供实际 producer 使用。SetPhase只改原phase/progress/updated_at，保status/payload/created_at；progress按producer真实值，本轮Push中间保持0，真实applied仍100，不发明25/50等百分比。
- RunTask 在实际 running/handler完成或失败点产生固定安全system记录；Push在实际进入 upload/apply、必要unknown observation、finalize及原结果落盘处记录安全阶段/结果。source明确，消息只来自固定文案与已知安全枚举/code；不复制配置、认证、完整回包、原始error或任意phase字符串到公开message。至少能在执行未终结时看到一个真实阶段及持久记录，最后看到真实结果。
- 反馈失败必须返回/保留原因，不能悄悄no-op；原handler错误和反馈错误可join。不得因新增日志失败跳过已经必要的原结果持久化、成功回执后的finalize或原安全恢复；已提交applied保留，不伪称回滚。原业务执行结果与日志失败分清，不能冒成功。最终Task终态写入位于该次producer最后日志尝试之后，避免terminal stream漏掉随后追加的本次结果。普通实现细节由Worker择优；若真实provider反证合同，先给PM事实与最小修正。

## SSE、回放与页面合同

`GET /api/v1/tasks/{id}/events` 只读，真实注册到原router（55->56），返回 `text/event-stream`、no-store。path ID精确，after省略为0；仅十进制非负int64，非法/重复值400。存在 `Last-Event-ID` 时使用它作续读cursor（同样验证），优先于初始query after；不接受请求body作为执行输入。

1. 初次从同DB读完整Task与一批日志，成功后才发SSE。missing404、无provider503、读取失败500走原common envelope；不能先写200掩盖初读错误。
2. `event: task` 的data是原九字段HTTP DTO，payload仍opaque，只success->succeeded；`event: log` 的data是独立TaskLog，`id`为该task的sequence。status事件不推进日志cursor。逐条JSON编码，换行不破坏SSE framing。
3. 使用请求作用域的短间隔读取（500ms）取得实际Task变化与后续日志，不建广播总线；一次读最多256，单个连接最多交付1024条日志。达到上限发 `event: page`，data含最后after及可继续标识然后结束；页面保留明确下一页/重新回看入口，不静默遗漏或一次载入全部历史。每页最多1024条，用户可沿原ID继续；普通任务未达上限持续展示进展。
4. Task终态且该次日志已读完后发 `event: end`，客户端关闭订阅，不持续重连已完成任务。queued/running无新日志仍可等待真实变化，必要heartbeat只作传输注释。断开/写失败及时退出；Controller停止能结束打开的SSE，不把它拖成正常shutdown错误，不提前关闭producer资源。
5. 开流后的真实读取失败发安全 `event: error` 并结束，不发成功/end；保留服务端cause。页面明确显示读取失败/断开与原最后已知状态，用户重连从已收sequence之后读，不重新Push或自动retry业务。正常page续页也是纯读，不新建任务。
6. 原列表仍固定20条，主列表原字段不扩伪分页。详情按选中taskID读取新鲜状态/事件，显示日志时间/sequence/stream/source/message和无记录/loading/读取错误/终态。加入 `/tasks?task_id=<encoded>` 定位，使新browser可直接回看不在当前20条内的原任务。关闭/切换/API来源变化卸载旧读取，迟到结果不能污染当前task；同源重连保已知cursor且不重复显示日志。React渲染文本，不用raw HTML。原rich Task/mock/unavailable接口保留，不重构不删除。

## 收窄后的 Worker 允许路径

以下是文件表，未发生必要变化的文件不用修改；同目录不自动获得全目录权限。新增文件已列出，确需其它文件先报PM核是否在上级授权内。

- `internal/contracts/task/task.go`，新增 `log.go`。
- `internal/controller/store/tasks/repository.go`、`update_status.go`、`update_payload.go`，新增 `logs.go`、`logs_test.go`、`update_phase.go`、`update_phase_test.go`；原 `repository_test.go`、`update_status_test.go` 只作受影响适配。
- `migrations/controller/tasks/migrations.go`、`migrations_test.go`。
- `internal/controller/tasks/run.go`、`run_test.go`、`run_integration_test.go`、`dispatcher_integration_test.go`，新增 `feedback.go`、`feedback_test.go`。
- `internal/controller/deployment/push.go`、`runtime_confirmation_test.go`，新增 `task_feedback_test.go`。
- `internal/controller/httpapi/tasks/handler.go`、`handler_test.go`，新增 `events.go`、`events_test.go`；`internal/controller/httpapi/router.go`、`router_test.go`。
- `internal/controller/app/controller.go`、`controller_test.go`、`http_server.go`、`http_server_test.go`、`start_controller.go`、`start_controller_test.go`、`migrations_test.go`、`migrations.go`、`center_push_integration_test.go`，新增 `task_feedback_integration_test.go`。
- 新增 `cmd/xpanel-controller/task_feedback_integration_test.go`（正常runController证明，不新增演示生产入口），原 `main.go` 仅有真实接线必要才改。
- `web/src/api/types.ts`、`ApiClient.ts`、`restApiClient.ts`、`unavailableApiClient.ts`、`mockApiClient.ts`、`index.ts`，新增 `taskEvents.ts`、`taskEvents.test.ts`；只新接口适配不重做旧mock。
- 新增 `web/src/hooks/useTaskEvents.ts`；`web/src/hooks/useApiData.ts`，`web/src/pages/TasksPage.tsx`、新增 `TasksPage.test.tsx`；`web/src/features/tasks/` 仅本结果必要组件/测试；`web/src/styles.css`。
- `web/package.json`、`web/package-lock.json`、`web/build-production.sh` 仅确有必要的本题测试/正常构建适配，不加无需求依赖。
- Worker 文档只写本文件“Worker交付”一节；一次性输入/脚本/browser/运行日志放 Worker 自己 `.local/task-feedback/`。交付必须含实际文件、命令、前提与限制，不能让PM验收时另造长期实验室。

Node Agent/Core/SSH协议、其它领域业务、go.mod/go.sum、Task Retry/Cancel/artifacts、治理工具/全局登记、其它web路径及历史保全均不在本题。业务删除仍需原链确认。已存在生产证明可只读复用入口，原件不改。

## 派工前 PM 独立 oracle 与随交材料

PM冻结以下预期，不接受Worker自写PASS作为oracle。实际PM literal保存在 PM `.local/task-feedback/pm-input.json`；Worker材料必须接受外部input与fresh root，不硬编码自己的DB/ID。PM亲跑前生成新的key，不能复用Worker数据。

- 两个真实Task A/B以两个明确Node/不同revision关联；实际原Push成功A必须依次出现running、进入upload/apply/finalize及applied安全结果，Task succeeded/raw progress100，日志都归A且严格升序。B用独立原Push的真实失败或缺证unknown路径，保failed/原安全结果，不能出现applied成功记录。至少A在实际远端等待点持有时，正常嵌入SPA可看到running/真实phase和非空日志；关闭详情/浏览器后释放，后台仅执行一次，重开同ID见终态及完整记录。
- 直接从SQL取全部A/B日志作为独立对照；HTTP after=k与Last-Event-ID=k必须恰为该task后缀且无重复。旧无日志Task显示无记录，不回填。>256与1024边界通过同库repository/service真实写入证明分批/页续接；不是生产演示任务。非法cursor400/missing404。
- 真实 SQLite 查询失败（如隔离库临时重命名日志表，保全再恢复）须经正常HTTP与页面看到错误，恢复后显式重连读取原记录；不能用mock错误或仅断网替代DB读错。一次真实append/transaction失败证明错误可观察、无假sequence/半条记录，必要时用AFTER INSERT RAISE(ABORT)证明回滚。
- 同DB/key停止后新建Controller进程、新browser，按保存task URL回看相同sequence/message/time；旧queued/running不重新执行，按原域恢复规则分类。SSE打开时进程正常停止也必须收完并退出。
- 在读取-only窗口做全库schema与行/列/BLOB前后对照和SSH exec计数：GET/关闭/重连零写零SSH。真实producer窗口只允许本次Task/日志、原Push revision/applied及原合法Node业务结果；default polling贡献/观察写入单独按来源归类，不将其算GET。原独立Draft/身份/Binding/A-B/历史及迁移身份保留。
- 最小随交：`run-production`入口/说明、外部input schema、normal executable构建与运行命令、浏览器自动操作脚本、SQLite/HTTP/SSE/SSH原记录与断言、fixture来源/版本/隔离边界。复用 `internal/controller/app/center_push_integration_test.go`、正常cmd入口及既有官方Core/私有CLI chroot思路，真正SSH/SFTP/CLI/UDS/Agent/Core运行；仅systemctl/busctl隔离，不称宿主systemd/Bootstrap验收。Worker说明退出与清理本次资源方法。
- 本结果相关 Go 包/真实生产关键测试、REST/组件/TypeScript及正常 `web/build-production.sh` 通过即可；已accepted且未改的完整Apply/协议矩阵引用原证据，不扩错误穷举、覆盖率或新验证专项。

## 同 PR 文档与 catalog 闭环（PM单写）

唯一行为合同是本任务；README定位能力，PRODUCT定义用户含义，ARCHITECTURE定义同库/生命周期，STATUS只更新实际缺口/owner，DELIVERY_STAGES闭合本条纵向链。PM更新 PM00 README本题/current和索引、PM16 README/PLAN实际Task部分、必要PM07 README与原Push合同当前后继段；不覆写历史验收版本。PROGRESS历史切片不改。

PM已按CSV正常解析并核MD对应正文；仅 C00-F04/C02-F01 的既有Worker task镜像少了#2011入口，同本次获授权字段一并原位修正。catalog授权只限 C00-F03/F04/F05、C01-F27/F28/F29/F30/F31、C02-F01/F05/F56/F57、C06-F03/F04/F05、C19-F04、C29-F17 的原授权字段；永久owner/points不变，不把构造注入写成业务调用。原名API表含planned路由，不以已列出冒称已实现。

本结果必要新直接边预计：C06-F03 -> C06-F05；C19-F04 -> C06-F04/C06-F05；C02-F05 -> C01-F28（直接读当前Task，已有C01-F31读日志）；C29-F17 -> C02-F56/C02-F57。原 C06-F04->C01-F29、C06-F05->C01-F30、C02-F57->C02-F05、C02-F01->C02-F57继续。bodyless events不调用DecodeJSON，删除该路由旧规划 C02-F57->C02-F02边；Supervisor指令 `sup2018-catalog-caller-1201` 补充授权仅C02-F02的CSV `called_by_or_actor`和MD `Caller / actor`移除C02-F57，其余caller原值/顺序及所有其他字段不改；C02-F03原common错误写入仍保留。若最终真实实现分层不同，PM按真实caller/callee同步上述授权端点，不凭计划造边，不扩未授权ID。API_COMMANDS补events完整wire/错误/cursor及生产接线，reference_manifest仅更新实际读取依据。

Supervisor指令 `sup2018-web-doc-1203` 补充PM单写 `docs/pm/PM16/WEB.md`：仅开头本题能力短句、API boundary中的Task方法/consumer/请求输出行、one-fetch/no-polling/replay及相应Task/stream契约、Tech debt本题已交/未交边界和唯一task链接；通用 `Every method returns Result<T>` 只按最终实际订阅形状作必需限定。原审读版本blob `994762abd1df4871ce592323e6860ff0b1c8bb78`。最终同产品PR按真实实现与PM亲验证据更新，不提前称完成；旧rich `listTasks/getTask/watchTask` 的unavailable/mock及未接远端stdout/stderr保持，其他领域正文不清理。此授权不给Worker新增文件或产品范围。

## Reference 本人实读与采用

- `remnawave/backend@b22970cc88481a7e278b5767721672a18f8b2ada`：`src/queue/_nodes/processors/start-node.processor.ts`，已看实际执行及结果更新/事件；采用在真实执行点反馈状态。拒绝BullMQ/Redis/cache/HTTP节点拓扑与自动重试，lastStatusMessage不是有序Task日志。不复制外部实现。
- SQLite 官方 `https://www.sqlite.org/lang_transaction.html`：多读单写、读快照及升级BUSY；采用短事务原子分配sequence，读stream不跨等待持事务，不加重试层。
- 当前Go标准库 `/usr/local/go/src/net/http/responsecontroller.go` Flush错误和 `server.go` BaseContext/Shutdown；采用真实flush和请求/进程退出关联。SSE官方 `https://html.spec.whatwg.org/multipage/server-sent-events.html` 的text/event-stream、event/id、Last-Event-ID/close；不将SSE断开当业务取消。
- React官方 `https://react.dev/reference/react/useEffect` 的setup/cleanup/dependencies；用任务/API来源变化清理订阅并隔离迟到数据。官方页面本轮缓存于PM `.local/task-feedback/`，Worker仍需本人定向阅读适用API。
- Zcode本结果涉及shared contract/migration/concurrency/lifecycle及必须共同验收的provider/UI，按current不投递主链，没有划算的独立旁包，不为填队列造任务。

## Worker交付

正式 `WORKER-PM00-2018` 在 assigned `/work/xui/.worktrees/worker-pm00-task-feedback-2018` 完成本冻结产品与可运行材料；直属 `PM00-2018`。唯一产品Draft PR仍为 [#2019](https://github.com/wcyws/xui/pull/2019)，Worker保持detached，不建branch/PR、不改current/catalog/全局tracking。首次native/rollout核到 `gpt-6.1-sol/max`、never/full、自有capi HOME/CODEX_HOME/auth/config/gh/socket/sudo与原HEAD，status及证据在本人 `.local/task-feedback/preflight.json`、`preflight.md`；首次真实Push集成已checkpoint。两临时指令均handled，完整#2018目标与用户本次自然停止后手动交接边界保持，无辅助agent。

**固定产品提交**：`0dbe4e295811c400415bd37f0af240a07dca32b8`（37个冻结允许文件，实现原同SQLite TaskLog/3008、RunTask/Push真实阶段与安全结果、bounded SSE/replay、正常Tasks UI及必要证明）；`72b109391a4b8851e2753da8debda6732ec0b456`（events直接从同TaskRepository.Get/ListLogs读取，避免额外领域边）。从冻结 `b22fdf3d4155ab089359eb4f0b72b3180dd363dd` 依次cherry-pick这两commit，再取仅Worker交付段的文档commit；最终精确清单落本人 `.local/task-feedback/commits.json`/交付报告，不声称PM验收或merge。

最终生产链是原POST/单Dispatcher/RunTask -> 原Push upload/apply/必要observation/finalize/result -> 同caller-owned Feedback/TaskRepository -> events -> production ApiClient -> `/tasks?task_id=<encoded>`。TaskLog独立六字段、task内连续正int64、UTC、4096字节UTF-8及65536字节预验证分块；无cache/第二持久源/新重试。各Append首句write在原事务中MAX+INSERT RETURNING；256短读、1024明确page/end，只有日志推进cursor。stream初读common400/404/503/500，已开DB错safeerror结束并保服务端cause，进程请求取消收SSE后沿原caller收Task/SSH/DB。反馈失败仍执行必要原handler/Finalize/result/recovery，保真实applied事实、可观察失败与终态后无本次新日志。生产message仅固定system安全文案，未接远端原始输出。旧rich Task/mock和公共九字段/payload含义保持；详情fresh读、来源切换清理、同source显式重连/去重、有界next/replay及新browser保存URL回看。

**本人适用Reference**：已实际读 `remnawave/backend@b22970cc88481a7e278b5767721672a18f8b2ada` 的start-node.processor.ts真实执行/结果段，采用执行点反馈、拒绝BullMQ/Redis/cache/拓扑/自动重试且未复制外部实现；SQLite官方transaction的snapshot/单写/upgradeBUSY，采用原短事务首句写；WHATWG SSE event/id/Last-Event-ID/close，使用同源Fetch ReadableStream显式重连以显示真实HTTP初读错误；Go实际ResponseController.Flush及Server.BaseContext/Shutdown；React官方Effect setup/cleanup/deps，用于task/API切换与迟到结果隔离。本轮缓存与采用/拒绝理由落本人 `.local/task-feedback/reference/` 与 `verification.md`，没有产品新依赖。

**PM可独立亲跑的随交入口**：本人 `.local/task-feedback/run-production`、`README.md`、`input.schema.json`、`browser.mjs`、`run-web-tests.mjs`。调用者提供外部input、全新root和新32-byte base64 key（不默认Worker常量），入口支持 `--input /absolute/pm-input.json --root /absolute/fresh-root --key-file /absolute/fresh-key --core /absolute/official-xray --build`，正常 `web/build-production.sh` 构建/运行normal executable与embedded SPA，保default polling；也可 `--binary /absolute/web/xpanel-controller` 指PM已构建同源binary。README含确切key生成/依赖/browser/隔离/退出清理命令，原生产fixture源在允许的app/task_feedback_integration_test.go，使用两个真实RunAgent与真正SSH/SFTP/静态CLI私有chroot/UDS/官方Core。仅systemctl/busctl隔离并借原smoke lock写本次初始absent的unit；不称宿主systemd/Bootstrap验收。

**最终原件**：本人 `.local/task-feedback/p5/`，`result.json`绑定源 `72b10939` 与normal binary SHA256 `a6ee1b6f312985680f4f0a4d8b52ec271914dc411b64903d084385769a80cba2`。A Task `6f7b503b8d7998d57dbc76d1f19d8e14` 在实际远端hold时正常SPA见running/apply/raw0及logs1..3，Close/browser.close后释放、Apply恰一次，newbrowser见succeeded/applied/raw100及1..6；B另一Node/不同revision在官方Core实际start绑定缺本机地址失败，保failed/install/raw0/原安全payload且无applied日志。SQL全量六字段与HTTP after/Last-Event-ID严格各task后缀；旧无日志、missing404/非法400、同库1030真实service记录/256短读/1024页/浏览器next/replay、真实AFTER INSERT ABORT seq0/恢复1031均通过。真实SQLite日志表重命名初读500及已开stream safeerror在正常页面可见，恢复显式Reconnect保持lastknown/cursor/原记录。

`p5/producer-before.json`/after/diff完整schema不变，真实producer实际只tasks/task_logs/node_revisions/node_drafts变化；Draft document/version/identity/time及所有旧Task原样、只A.last_applied_revision推进，A/B revision-node配对，client/Binding/SSH公钥与credential BLOB/历史迁移不变。`readonly-before.json`/after及SSH exec前后数组完全相同，GET/关闭/重连零写零SSH；正常startup/restart的poll贡献/观察另存controller日志，不算GET。SSE打开SIGTERM正常收完，同DB/key新Controller不同pid和新browser回看相同sequence/message/time；旧queued/running按原process_interrupted failed/unknown、无重执行，A/B Apply计数始终1。运行正常退出、本次unit恢复absent，DB/HTTP/SSE/SQL/SSH/browser原件完整保留；p1失败及p2/p3/p4通过早期原件不删。归集包与sha清单在本人 `.local/task-feedback/delivery.tar.gz`/`delivery-manifest.json`，PM无需另造实验室即可替换独立input/fresh DB-key运行。

**实际验证**：Go相关七包通过（Task store/runtime/migration、deployment、HTTP task/router、app）；真实反馈三处SQLite abort仍保持Apply/Finalize/result与真实applied事实、terminal顺序/错误cause，旧2006 SQL/metadata/Task前向保全通过。原关联TestCenterPushProductionChain本轮真实全链通过23.95s；新增正常runController openedSSE退出通过。REST/组件/TypeScript与正常production build通过；仅保留已有Vite大chunk/React Router未来flag警告，不加无需求机制。全部日志/命令/验证界限见本人 `.local/task-feedback/verification.md`。

**交给PM的最小集成适配**：原allowlist外 `cmd/xpanel-controller/production_polling_integration_test.go:70/195`写死3007，需仅末版本/日志文案改3008；`web/tests/TasksPage.component.test.mjs`旧container测试未包Router，需仅MemoryRouter包TasksPage。Worker未编辑原两文件，具体最小补丁在本人 `.local/task-feedback/minimal-test-adaptation.patch`，decision报告1211与后续具体证据沿原链给PM。cmd全部原测试经Go overlay仅该3007->3008替换通过64.375s（含真实default poll/Agent/CLI/SSH/贡献与cancel等待），旧component全部原断言经本地MemoryRouter适配通过；这是可审补丁证明，不能称原未经适配tests已全过或额外路径已授权。PM在唯一PR决定整合或授权适配，其余current/catalog、亲验/合并/accepted由PM单写；产品业务无待裁决调整。

## PM恢复与测试适配授权（2026-10-12）

Supervisor `sup2018-resume-natural-finish-20261012` 据用户明确授权恢复本题至自然完成；已解除本人旧native中断暂停并进入原Worker交付审读/独立验收。补充准确路径 `web/tests/TasksPage.component.test.mjs`，仅适配本题Router/Task接口并保原列表、九字段、opaque payload及错误恢复覆盖；`cmd/xpanel-controller/production_polling_integration_test.go`在原PM授权内，仅将迁移末版本断言/文案3007更新3008。PM已整合Worker随交最小补丁，未扩其他目录或Worker任务。原手动交接边界保持：当前#2018完整收口后自然返回，由Supervisor准备手动交接，不自动继任或新增独立目标。

## PM独立验收

2026-10-12，PM本人读固定Worker diff/provider/完整随交入口，产品整合837713c4/9916e7c9/ec9711b8，608246cb仅两处获准旧测试及授权记录。预先b22fdf3冻结oracle与PM原input使用新DB/key亲跑正常生产：节点feedback-pm-orchid-a/cobalt-b、client feedback-pm-heron；正常binary SHA256 `4c44ee7b76ab7713557e1cb5b578f270615e54a0c67e0d3b708b3cf9a7da5b32`。Worker脚本result.source_commit是fixture源dfc8e81，PM所有生产改动文件与其相同，不能混写binary归因。

- A真实Task `d7f5f9f8a7c5d39fa391129b3e63974b`在SSH/CLI/UDS/Agent/官方Core等待时，正常browser显示running/apply/raw0及持久1..3；关闭详情/browser后后台仍一次执行，succeeded/applied100及1..6。B `86abc4ca983b6dd11f795ebc058abeee`实际Core启动失败，failed/install0，原失败/恢复payload保留，无假applied；两Node/revision隔离。
- SQL完整六字段对照HTTP after/Last-Event-ID严格后缀；旧无日志为空、404/400，1030显式service边界fixture的256批/1024页与下一页6条、browser从头读取通过。真实AFTER INSERT ABORT返回0，恢复1031；真实查询失败初读500/开流error/页面保laststate、原表恢复后显式Reconnect通过。
- 同DB/key新Controller pid与新browser保原ID/sequence/message/time；打开SSE时SIGTERM正常退出，旧queued/running按process_interrupted failed/unknown分类，不重放。完整producer schema/行列/BLOB对照只node_drafts/node_revisions/tasks/task_logs变化，只A.applied推进；独立GET/关闭/重连窗口全库值及SSH exec数组完全相同。默认polling未关，启动/重开采集分列。
- 正常build/TS、七相关Go包、三个REST/组件命令通过；首轮cmd测试在build暂存完成前报embedded index missing，原失败保留，完成build后原cmd全部测试（无overlay）65.507s通过。PM独立raw audit脚本再次核SQL/SSE/完整快照/来源与资源，未以Worker PASS代验收。

实际命令、原件、binary归因与测试限制保存在PM `.local/task-feedback/pm-acceptance.md`、`pm-run1/`、`pm-audit.py`；Worker归档173项（manifest列172文件+manifest）sha256 `9acd50ce988b408a22cd272a07017fd3362ea072d94f754f78d56f211790b1fa`，已逐项校验。生产只真实安全system记录，远端stdout/stderr和旧rich接口仍未接；systemctl/busctl隔离不称宿主systemd/Bootstrap。未变原Apply/协议矩阵按原证据复用。

同PR文档按真实字段更新，catalog实际17ID/99字段，F02仅caller窄改，六新增边两端及旧DecodeJSON边移除一致，owner/points及其它字段保持；C01-F27未改。产品验收通过，最终merge、Issue关闭、Worker close/archive、Git与材料稳定保全入口取原Issue2018及消息箱，不在本提交预写成功。
