# 中心保存到真实 Push 与已应用确认 — #1789

当前后继合同路由：本任务原始回包/unknown 边界和历史证据保留。#1823 的有限只读现场确认由 [PM09 唯一任务](../../PM09/workers/runtime-confirmation.md) 承接，只消费本次 Push 原有一次观察；不扩大为历史 unknown 扫描或重放。

## 当前任务

Integrating PM `PM07-1789`，直接上级 `SUPERVISOR`；能力目标 [#1789](https://github.com/wcyws/xui/issues/1789)，领域 tracking [#7](https://github.com/wcyws/xui/issues/7)。唯一产品分支 `codex/pm07-center-push-1789`，PM assigned cwd `/work/xui/.worktrees/pm07-center-push-1789`。

首次核验：干净工作树、实际分支与指派一致，HEAD 与 fresh `origin/main` 均为 `ee536b0cd37423023a63daaac2dee8ff05373e2a`；原生 thread `01a0fd6a-d0b6-7ec2-9c34-26bc620681b8` 实际 `gpt-6.1-sol/max`。当前 Linux root 自有 HOME/CODEX_HOME/config/auth 已核属主及可用性；完全访问/never。Git 仅使用本树精确 per-command safe.directory。

本次结果是已保存中心 Draft/身份经一次冻结、编译与不可变 revision，匹配七字段策略，真实 SFTP/SSH、生产 Node CLI/UDS/Agent/实际 Core，最终以本次真实运行与限制成功证据推进中心 applied。必须接通 HTTP push、Task 与生产 composition；失败/partial 不推进 applied，丢回执保持 unknown，实际读取核对且不自动重放。生产 Node 前提预备不冒称 Bootstrap 闭合。

冻结版本 v1（2026-10-03）：完整授权、允许路径与保持条件见 #1789，unknown 范围采用 Supervisor 指令 `sup1789-scope-unknown-02`。唯一启动链与职责分别见 [docs/README](../../../README.md)、[DELIVERY](../../../core/DELIVERY.md)；catalog 由本 PM 唯一写入。

## 首轮 provider 反证与 unknown 边界

基线 `ee536b0c`：`internal/node/agent/run.go` 生产注册 `snapshot` 与 `deploy.apply`；snapshot 的 running 段经 `metrics/slot_snapshot.go` → `slots/service.go` → `state/slots/repository.go`，只读单例持久行。该行没有 boot/采集时间/限制收据；`state/enforcement/repository.go` 也仅保存 scope/allowed/reason，明示不证明当前 Core。`runtime.status` handler 仍是相同持久读取，未在 RunAgent 注册。ApplyService 每请求仍 `Previous=nil`；成功行可在下一次未知实际运行变化后保持旧值。故新 SSH 读取的旧 confirmed 行不证明本次成功，中心不得据此推进 applied。

最小可直接实现边界：丢失回执后真实调用既有 SSH `xnode snapshot --json` 和 PM09 ParseNodeSnapshot，保存本次待核 revision、读取到的实际持久标识及原字段可用性/错误；即使标识相同也只记录观察，结果继续 unknown，不自动重放、不将旧行升级为当前成功证据。成功回执按本次 node/revision/running、整体 ok/status/runtimeState、候选限制 Complete/身份及真实阶段完整配对后才 finalize。

Supervisor 已接受最小观察边界，本轮不扩 Node。明确获准债：丢回执后凭现场运行证据确认成功尚未闭合。退出条件是后继 PM09 运行读取（必要 PM08）提供有真实运行/限制依据的 provider，再由 PM07 消费后才能推进 applied；不将此次 snapshot 观察称为 unknown 恢复确认或全部中心状态闭合。仅注册旧 runtime.status 或增加持久/跨调用成功收据不满足合同。

## 唯一 Worker 与版本

- Worker 标识 `WORKER-PM07-1789`，直接上级 `PM07-1789`，共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，统一入口 `/work/xui/tools/role-mailbox/role-mailbox`。读取 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md) 连接和通信章节；首核后 report status，最终 delivered/final，由 PM 独立验收/合并/归档。
- assigned cwd `/work/xui/.worktrees/worker-pm07-center-push-1789`，detached 于包含 v1 任务的 PM 冻结提交；准确 SHA/原生 thread/turn/config/materialization 记录在 PM README 和 assigned `.local/worker-created-result.json`。返回小步提交，由 PM 集成到唯一产品分支/PR；不另建实现分支或 PR。
- 初始 `gpt-6.1-sol/max`：同一结果跨 composition、Task 生命周期、持久 applied 与真实远端成功/partial/unknown，需要整体实现与最小真实验证，故从 DELIVERY 获准档中选择 max；本轮无逐 Function 拆分或辅助 agent。完全访问/never，使用本人环境，Git 精确 per-command safe.directory。

## 完整适用行为与直接依赖

按 [PRODUCT](../../../core/PRODUCT.md)“中心保存与节点应用/高级配置与用户身份/两层流量与限制”、[ARCHITECTURE](../../../core/ARCHITECTURE.md)“总体框架/单一生成路径/注册方式/依赖方向”和 [PM07 current](../README.md#当前领域合同)实现，不恢复 Slot/旧 stack。Node 语义读取 [PM08 current](../../PM08/README.md#当前领域合同)的生产入口、成功链、失败/Previous 和公共汇总；wire 读取 [API_COMMANDS](../../../catalog/API_COMMANDS.md#deployapply-生产入口1779)。

完整 Function 索引：C02-F22、C19-F01/F02/F03/F04/F06、C01-F26；必需 caller/provider C00-F04/F05、C02-F01、C05-F04/F05/F06、C06-F01/F02/F03、C01-F27/F28/F29、C01-F21/F23、C10-F06/F08、C23-F01/F09/F12、C22-F03。由 [catalog导航](../../../catalog/README.md)逐行读取 CSV、MD 和相关调用边，不以 ID 或旧签名反造产品需求。C19-F01 的旧独立 F05 Validate 调用不代表需要额外重读：本次 CompileFrozen 自带同次 Validation，使用其整体，不独立重复冻结。Function签名可按真实接入更新，永久 owner 不变。

现有代码 provider：

1. PM17 `drafts.NewPreviewService(tx, draftRepo, clientRepo).CompileFrozen(ctx,nodeID)` 一次短事务读取 Draft/Bindings/Clients，结束后真实编译；`NewRevisionService(draftRepo).CreateRevision(ctx,frozen)` 一次保存完整 typed revision。已有 Core type/version/APIAddress/raw patch 来自同次 Document，缺 Profile/配置保真实错误，无默认值。不得重写 compiler/CompileFrozen。
2. PM10 `storetraffic.NewRepository(db).GetNodeQuota`，`NewClientEligibilityService(realPolicyRepo,realLedgerRepo)`，PM07 `BuildMatchedPolicyBundle` 组成同 revision 的完整七字段策略/Bundle v2。A/B/state 全来自本生产 Controller DB，策略与 compiled maps 匹配；保四字段 collection 兼容。
3. PM03 `ConnectionManager.Upload(ctx,nodeID,local,remote)` 实际 SFTP；`Run/RunStream` 实际 SSH。中心生产 app 已有 Node/Credential/host-key/加密认证和同一个 manager，复用它。上传目标 canonical `/var/lib/xui/inbox` 的本次绝对路径；普通目录准备与临时文件生命周期由 Worker 决定，上传或 exit0 不当成功。
4. Node 命令唯一 `xnode deploy apply --json --bundle <absolute path>`；原单帧 NDJSON `type/request_id/ok/data/error`，data 内保原 `apply/enforcement/recovery?/failure_phase`、大小写与真实部分事实。非零 SSH exit 可能仍有有效失败 data，必须消费；截断/运输/协议失败不证明未执行。每请求 Previous=nil，连续独占/无mutation/可信来源门槛均保持。
5. PM00 已有 TaskCreator/HandlerRegistry/TaskRunner 与九字段 Task/opaque payload；当前 production 尚无 Push handler或dispatch。用真实注册与进程生命周期执行 Task，Task建立不等于节点生效。PM09 `ParseNodeSnapshot` 可复用；现 StoreNodeSnapshot 只入账traffic，本轮不伪造其 running/readiness 完成。

## 本轮输入输出与完成合同

- HTTP `POST /api/v1/nodes/{id}/push` 只消费节点已保存的 Draft/身份；本轮无可选业务行为，请求 `{}`，不接受 Slot/switch_after/Core override/配置正文等扩展输入。沿 common envelope 返回已持久 queued Task（202，含可定位 task ID）；任务状态与结果从既有 Task GET/List读取，公共九字段不扩造 logs/phases。
- 在本次 Push 中冻结一次完整保存内容/身份、生成并保存一次 revision、组装一次对应七字段匹配策略；随后排队/执行都保持这一个 revision/匹配内容，不在执行时读取新 Draft 重编译或拼最新 maps。真实预检/准备失败不上传/应用或推进 applied。
- 真实进程 runner/registry 接通，浏览器请求结束或断开不取消已接受 Push。正常 shutdown 先取消并收完本次任务再关 SSH/DB；进程中断的未确认任务不可重放。用最短足够实现，不扩成通用恢复调度框架。相同 Node 的实际执行/中心最终记录顺序保持一致。
- Task持久保存安全的本次 revision/阶段/传输与 Node整体结果，失败保真实候选部分和独立恢复结果；不把完整 Core JSON、认证、内部 Plan 或策略正文公开到 Task/日志。可以在 opaque payload 中保存本领域安全结果；不得改变 Task公共九字段或制造假日志。普通内部载体/调度/存储实现交 Worker 决定。
- 整体成功至少配对本次目标 node、revision、running revision、Core type、applied/succeeded 与候选 enforcement 的同次 NodeID/RevisionID、Complete、非空 boot/真实Core；按 Node完整成功语义消费，不以恢复/record/某阶段/退出码替代。只有配对的成功回包才 `FinalizeDeployment` → `SetAppliedRevision`。
- 中心 applied 持久化只更新已确认标识，保存/编译/revision/上传/失败/unknown均不推进；SetAppliedRevision 验证 revision 归属目标 Node，不覆盖最新 Draft Document/version/编辑时间，不清用量/策略。前向追加 migration，保留既有 migration身份。提供真实已应用读取（优先复用 Draft读取中的明确 applied字段或最小 deployment读取；不另造中心配置真相），并将最新编辑与已应用标识分开。
- 有效失败回包保 partial，整体失败且不改 applied。丢失/不完整/错配回包为 unknown，真实 SSH `xnode snapshot --json` → 既有 PM09 parser 一次读取，持久保存待核 revision 与实际观察/错误；标识相同仍不足升级 applied，旧 confirmed 行也不得补当前成功。snapshot失败继续 unknown，不自动重放。按照上述获准债交接后继读取 owner。

## 允许路径与共享写入

Worker 代码允许范围仅为：

- `internal/controller/deployment/**`、`internal/controller/httpapi/deployment/**`、`internal/contracts/bundle/**`（只限本链必要兼容，不破坏 wire）。
- `internal/controller/app/controller.go`、`start_controller.go`、`migrations.go`及对应/本目标新 `*_test.go`；`internal/controller/httpapi/router.go`、`router_test.go`；`internal/controller/tasks/**`、`internal/controller/store/tasks/**`仅运行/结果消费必需部分。
- `internal/controller/store/drafts/**`、`internal/controller/drafts/types.go`、`revision.go`；`migrations/controller/drafts/**`仅 applied直接依赖/前向迁移。
- `internal/controller/telemetry/**`、`internal/controller/store/snapshots/**`仅本次 Push结果/实际标识观察，复用已有解析，不建第二真相。

Worker 文档只更新本任务的实现/Reference/最小验证证据；PM负责 README、跨域文档、catalog与API，Worker返回精确变化建议。Node全领域、compiler、其他PM代码和未授权文档只读；需要越界先给 PM 精确反证，不擅改。已有 collection/fallback/业务代码不删；确需业务删除先沿原链。

冲突键：唯一产品分支/PR、controller/router/Task runner/Task表、draft applied/migration、bundle wire和 catalog；本 PM单写catalog，Worker单写代码，双方不同时修改任务正文。未启用 Zcode：本链为 composition/migration/Apply确认与状态一致性，公开四 label Issue/PR 于本轮规划查询均为空，没有独立合格旁路结果。

## Reference 实读与采用

- `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`：本地 `/work/xui/reference_projects/Xray-core/main/run.go`。实际读取配置/test/start与confdir流程；采用语法测试与实际 Start分离、显式同一配置输入；拒绝把 test0 或默认配置路径当应用证据。本轮复用既有 Node单配置 checker，不重新实现。
- `XTLS/Xray-install@e741a4f56d368afbb9e5be3361b40c4552d3710d`：[实际脚本](https://github.com/XTLS/Xray-install/blob/e741a4f56d368afbb9e5be3361b40c4552d3710d/install-release.sh)的 install_startup_service_file/start_xray/stop_xray（502–617）。采用明确 binary/config service绑定和安装/运行分离；拒绝安装脚本 is-active即整体部署成功、默认路径/空配置以及实例/多配置扩张。
- `remnawave/backend@b22970cc88481a7e278b5767721672a18f8b2ada`：本地 `/work/xui/reference_projects/remnawave__backend/src/queue/_nodes/processors/start-node.processor.ts` 和 `node-health-check.processor.ts`。实际读取准备含用户配置、调用 Node、按节点 isStarted/error更新中心，以及 health真实读取；采用保存输入→准备→节点结果→中心状态的顺序。拒绝 Redis/BullMQ、HTTP主动拓扑、自动重试、connected/isStarted替代 XUI revision/限制证据、force/商业扩展。本轮不复制外部源码。Worker仍应定向实读相关流程，不能据本记录免读。

## 足够完成的最小证据

一个真实核心场景可同时覆盖以下行为，不追加错误穷举或治理专项：

1. 同一 production迁移 Controller SQLite保存 Node/加密Credential/host-key、Draft/真实身份/Binding及显式 A/B；真实 BuildController/StartController→HTTP Push→Task→一次 frozen/revision/匹配策略→真实SSH认证/SFTP→真实CLI/UDS/RunAgent/Node同库→官方 Xray 26.7.28→回包→中心 applied读取。确认保存仍未应用；后来新编辑不被 finalize覆盖；候选实际用户/限制和本次标识配对。
2. 一次真实候选部分失败（可通过隔离 Node DB触发真实报告写入失败）与必要恢复，经生产运输到 Task，保候选/恢复事实、applied不改、计数不清。证明恰这条行为，复用已有上游，不重跑全部内部 Apply矩阵。
3. 一次真实执行后丢回包/断连，Task为unknown；随后真实 snapshot/parser观察到Node本次或旧标识且持久保存观察/错误，中心applied仍不改，实际执行次数不增加。已接受任务不得受浏览器ctx影响，且启动/shutdown数据流能说明。

最小测试放所属包；可复用 `cmd/xnode/deploy_integration_test.go` 的隔离 system-manager/官方Core思路与 `internal/controller/telemetry/poll_node_snapshot_integration_test.go` 的实际SSH/CLI fixture，Node代码不改。官方binary可只读复用 `/work/xui/.local/pm08-n04-f07-1524/xray`，使用前核版本；自身cache/临时材料放assigned `.local`。systemctl/busctl为隔离宿主daemon可受控，SFTP/SSH、CLI/UDS/生产Agent、真实DB、官方Core/process/proc/API必须实际执行。记录宿主system-manager与预备canonical Agent config/identity/service/binary/API的边界，不宣称Bootstrap或全部compiler已闭合。

PM在唯一产品PR exact head独立检查生产调用/数据流并亲跑上述关键链；只需本轮足够证据与受影响的定向回归。Worker返回小步commit、路径、实际命令、日志、结果/边界与普通技术反证；完成后自然 delivered/final，不自行轮询PM。

## Worker 实现与验证证据

- applied持久前置：追加2013 `add_node_applied_revision`，保留2008/2009及其他migration身份。Draft读取新增 `last_applied_revision`；`SetAppliedRevision`在同事务验证revision归属，仅更新该字段，不改Document/version/编辑时间。保存仍保留已确认标识。
- 定向命令：`go test ./internal/controller/store/drafts ./migrations/controller/drafts ./internal/controller/app -run 'TestAppliedRevision|TestRepository|TestDefinitions|TestRunControllerMigrations|TestSave|TestCreateRevision' -count=1`；真实SQLite的后续编辑→finalize→重开读取及异Node拒绝PASS，日志assigned `.local/applied-tests.log`。迁移另证明从原2008/2009已有行前向升级，保持原内容和空applied。
- Worker实读上述三组Reference固定源码：Xray-core `main/run.go`，Xray-install `install-release.sh` 的service writer/start/stop，remnawave两个Node processors；采用显式配置、准备→Node实际结果→中心记录的顺序，拒绝以test0/安装/isStarted替代本次整体运行与限制证明，未复制外部实现。
- 生产接入：`BuildController`复用同一Controller DB/transactor、PreviewService和SSH manager；实际构造RevisionService、NodeQuota/ClientPolicy repository与ContributionRepository/ClientEligibilityService。`POST /api/v1/nodes/{id}/push`仅接受`{}`，202返回完整持久queued Task；注册`node.push` handler，经进程Dispatcher/TaskRunner顺序执行。私有Bundle冻结在接受前，公开payload只保存revision、阶段、传输和Node安全汇总。
- SSH/SFTP：真实manager准备canonical inbox并上传本次Bundle，执行`xnode deploy apply --json --bundle <absolute path>`；非零exit仍解析真实失败data。成功须本次node/revision/running/Core、enforcement身份/Complete/boot/真实绑定及六个成功阶段配对，才调用`FinalizeDeployment`→`SetAppliedRevision`；候选partial与独立recovery原字段保留。Task既有四状态、九字段不变，unknown为failed状态下的phase/payload结果。
- 丢回包：只执行一次真实`xnode snapshot --json`→既有`ParseNodeSnapshot`，Task持久保存待核revision、实际持久标识、section可用性/错误；即使running标识相同仍unknown，applied不推进、不自动重放。启动将上个进程遗留queued/running Push写为unknown，不恢复私有输入。后继债仍owner PM09（必要PM08）、consumer PM07。
- 最小真实链命令：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray TMPDIR=/work/xui/.worktrees/worker-pm07-center-push-1789/.local/tmp go test ./internal/controller/app -run '^TestCenterPushProductionChain$' -v -count=1`，PASS，assigned `.local/center-push-real.log`。覆盖同库HTTP保存/冻结/revision/七字段策略、真实SSH认证/SFTP、实际CLI/UDS/RunAgent/Node SQLite、官方Xray 26.7.28/5ca6f4b的process/proc/API、Task GET/List/applied；浏览器请求结束时Node仍执行，后续Draft/version/时间/策略编辑保持独立。
- 同一场景实际执行3次Apply和3次SFTP；第二次通过Node DB trigger产生候选报告写入失败，真实非零SSH回包保partial和成功恢复，applied/计数不变；第三次在实际CLI执行完成后丢SSH channel，恰一次实际snapshot看到本次持久标识仍unknown，执行次数不增加。真实进程重启另证明遗留Task不重放。
- 受影响回归：`go test ./internal/controller/deployment ./internal/controller/tasks ./internal/controller/store/tasks ./internal/controller/httpapi/deployment ./internal/controller/httpapi ./internal/controller/app -count=1` PASS，assigned `.local/push-regression.log`；实际Core场景另以上述显式binary命令验证，不把默认skip当真实链通过。
- 验证边界：canonical Agent config/identity、binary/API与service绑定由场景显式预备；未验证Bootstrap或扩张compiler。仅systemctl/busctl受控，实际unit writer使用上游CLI smoke同一文件锁及“宿主xray.service必须不存在”门槛，清理测试新建unit后释放锁，不调用宿主daemon。CLI在私有chroot，SSH/SFTP使用canonical路径；因RunAgent在chroot外执行，fixture只把已上传文件路径映射到同一物理文件，CLI/UDS/业务handler/结果均真实。初次fixture未防护unit writer，文件birth time已核为本测试首次调用新建；测试文件已清理，daemon未reload。环境bind mount不支持，最终fixture采用上述上游门槛。
- PM文档同步实取：35f4e790→7690369d、4b76787e→e55ea281，及applied合同c0c6cf8d→20168ffe；已实际读取PM07/PM17 current、API、适用CSV/MD/调用边并逐项回执，未集成产品910da7b3。共享README/catalog/API保持PM单写。

- 收尾竞争定向证据：真实单连接SQLite中handler已完成并持久结果，runner等连接时取消进程，原收尾会漏写终态；`.local/task-shutdown-red.log`记录真实RED。TaskRunner现给开始/终态持久化分别独立5秒context，执行仍用进程ctx，无重试；同一场景GREEN，日志`.local/task-shutdown-green.log`。另验证running+queued两个已接受任务按顺序取消并持久收完、handler结果phase/payload保持，Shutdown返回后caller立即关闭DB，停止后不再接受任务。
- 回包自查补齐候选enforcement非空node/revision标识的配对；整体失败仍须真实非空failure_phase。候选错配/不完整保持unknown并读snapshot，独立recovery的旧revision继续原样保留。

## PM独立验收与终包

产品代码固定 `7884d260f4dd10a262664a1732cc8f4e78b87be3`，与Worker最终代码 `9c2320cbf60c2004b7bda51f1a9b4863e969936b` 的Controller/migration trees一致。PM已检查完整提交diff、实际 `cmd/xpanel-controller`→迁移/BuildController/StartController、生产同DB/provider/registry/Task数据流，以及Node公开receipt与成功门槛；没有用测试名或Worker PASS替代检查。最终产品head及merge精确事实由唯一 [PR #1790](https://github.com/wcyws/xui/pull/1790) 和 [tracking #7](https://github.com/wcyws/xui/issues/7) 终包保存，测试后只有领域合同/生命周期证据追加。

- PM实际命令：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray TMPDIR=/work/xui/.worktrees/pm07-center-push-1789/.local/tmp go test ./internal/controller/deployment ./internal/controller/tasks ./internal/controller/store/tasks ./internal/controller/httpapi/deployment ./internal/controller/httpapi ./internal/controller/app ./internal/controller/store/drafts ./migrations/controller/drafts -v -count=1 -timeout=3m`。148顶层PASS、0 SKIP；HTTP deployment包由真实生产HTTP场景覆盖，官方Core场景实际执行4.58s，app包10.375s；日志PM assigned `.local/pm-final-exact-head-tests.log`。
- PM实际race命令：`TMPDIR=/work/xui/.worktrees/pm07-center-push-1789/.local/tmp go test -race ./internal/controller/tasks -run 'TestDispatcherShutdownCollectsAcceptedTasks|TestTaskRunnerCollectsFinishedTaskDuringShutdownDatabaseWait' -v -count=1 -timeout=3m`。2顶层PASS、0 SKIP；真实SQLite连接等待中的取消仍完成已结束handler的结果收尾，已接受queued/running任务在DB关闭前收齐；日志 `.local/pm-final-task-race.log`。
- 关键真实场景同时证明成功applied/保留后来编辑与冻结quota、候选partial与独立恢复不假applied/不清计数、真正执行后丢channel→一次实际snapshot匹配持久行仍unknown。恰3次Apply/3次SFTP/1次snapshot，重启遗留任务不重放；Task九字段及安全payload保持。宿主daemon未调用，test-owned unit清理后实际不存在；生产Node前提预备、私有CLI chroot的同文件路径映射及后继unknown证据债仍按上节明确，不扩大完成边界。
- gofmt/diff-check PASS，无删除路径；Node、Bundle wire与compiler trees与基线相同。catalog仅主链/实际direct caller/provider字段及对应边，CSV/MD变更字段一致、Function IDs/顺序/owner/路径不变。保留collection/fallback及每请求Previous=nil。收口自然核四公开label Issue/PR均为空，此高风险结果保留Codex，未制造Zcode旁路。
- Worker完整最终交付消息558，文档5e2c97b4实际集成/读取为4c4a8e08并按消息557回执；原turn自然completed/error=null，PM已登记accepted。原六份交付/验证材料保存在PM assigned `.local/worker-evidence`，PM验收说明 `.local/pm-independent-acceptance.md`。归档精确thread、干净Worker树回收、产品远端/local分支及PM assigned收口事实随合并登记于上述最终包，PM由Supervisor接受后归档，不恢复历史角色。

本轮唯一获准未完成债仍是unknown之后凭现场运行/限制证据确认成功：后继owner PM09（必要PM08）、consumer PM07；当前snapshot只是实际持久观察，不是恢复确认、applied或readiness。

## 后继真实Task反馈 #2018

原历史验收版本保持。当前原Push通过C06-F04/F05在真实upload/apply/有限observation/finalize/结果处写Task阶段与安全system日志；runner写running/handler结果，日志失败保cause但不跳过原必要副作用、Finalize/结果/恢复尝试。Task九字段、安全payload、failed/unknown及原有限运行确认不变；GET/SSE纯读同库，关闭浏览器不取消执行。实现、独立新DB-key/正常embedded SPA/真实Core与同库重开验证见[PM00唯一合同](../../PM00/workers/task-feedback.md#pm独立验收)，不将system日志称作原远端stdout/stderr。
