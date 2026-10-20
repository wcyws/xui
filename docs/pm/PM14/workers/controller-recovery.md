# 正常 Controller 完整备份恢复 — #2133

合同 v1.2，2026-10-20。能力 Issue [#2133](https://github.com/wcyws/xui/issues/2133)，领域 [#1081](https://github.com/wcyws/xui/issues/1081)。唯一原指派 `/work/xui/.local/supervisor-controller-recovery-20261020/pm-assignment.md`；R1 原裁决与 accepted Reviewer 报告同目录。本文是本结果的 Worker route；原指派给出上限，本文明确实现阶段与 PM 亲验责任。v1.1 加入 SUPERVISOR 原指令 `pm14-2133-mock-api-path-1935` 批准的 mockApiClient 三方法直接依赖路径；v1.2 将已决 R1 落 PRODUCT 并补全既有 Docker test runtime 的只读现状与保全，产品行为和28路径不变。

## 结果与责任

正常 System 页面不选择 Node 也能导出完整 Controller 状态包、预检所选原文件、明确确认恢复。相同实例，或按原 Docker/Linux 合同准备的同支持版本目标，使用原 SecretCodec key、目标显式配置/TLS 恢复后，可从正常 UI 和原 Task ID 回读时间点中心状态及每 Node 补账/资格同步的真实结果。数据库安装成功、服务重新可访问、各 Node 补账和执行是分别取证的事实。

- integrating PM `PM14-2133`，直属稳定 `SUPERVISOR`，当前 thread `01a15732-1688-7ab0-adc9-d5d723913a58`。PM thread `01a15757-865b-7c62-9c67-9b6ddb19a1d1`，root 自有 HOME/CODEX_HOME，`gpt-6.1-sol/max`、never/full。
- PM assigned `/work/xui/.worktrees/pm14-controller-recovery`，唯一产品 branch `codex/pm14-controller-recovery`，原基线 `47c0e608bee0a6b69893e2e392b5ea7db429b946`。产品只一个 PR，PM 负责集成、独立亲验、review/merge、current/catalog、Worker 和必要资源收口；整个能力完成才 delivered。
- 唯一正式 Worker `WORKER-PM14-2133`，直属 `PM14-2133`，任务 [#2134](https://github.com/wcyws/xui/issues/2134)，唯一产品 [PR #2135](https://github.com/wcyws/xui/pull/2135)；真实 thread/turn 和启动回执在 #2133 与 PM README 指向的原启动包中维护。assigned `/work/xui/.worktrees/worker-pm14-controller-recovery-2133`，从本文冻结提交创建干净 detached worktree，不另建产品 branch/PR。
- Worker 初始 `gpt-6.1-sol/max`、never/full：同一恢复状态转换涉及真实 root drain/rebuild、Task 跨库、首轮纯补账和适用源码移植，选择 max 以保持跨接缝判断完整；不是新增审查层。只管理这个正式 Worker，不创建辅助 agent。
- Worker 按最小内聚结果实现、接线、小步提交并交完整可运行材料；完成后 report delivered、自然 final，PM 继续亲验和收口。普通阻塞、纠偏及后续返修仍沿原任务/会话；checkpoint 纠偏不是审批。

## 用户要求与已决边界

理解后直接复用是实现选择第一优先级。可以充分查读、比较和理解；XUI provider 能调用就直接调用，外部适用源码实际移植，只适配真实差异。Reviewer 的链接、hash、建议不是本人已读或实际复用。每处采用须记固定 commit/文件/函数、实际移植范围、GPL 来源、必要改动及未采用原因，不以字节数为目标。

3x-ui 只是本题 SQLite 恢复的直接起点，不是全项目主要或唯一 Reference。按 [REFERENCES](../../../core/REFERENCES.md) 功能映射处理必要不足：中心多节点 Remnawave，协议/字段 Xray-core 优先于面板，安装 Xray-install，跨节点流量 Xboard，证书 acme.sh/lego，Relay/CF 流程 X-Panel，节点选择/配置交互 1Panel。不为覆盖方向遍历全部仓库，不因框架不同整段自写替代适用源码。

**R1-A 已由用户明确选择，不再询问：按备份恢复策略/周期，补账后重新下发；接受备份后中心修改和手动清零记录丢失。** [PRODUCT 策略权威](../../../core/PRODUCT.md#controller-备份恢复的策略权威) 已承接本裁决。备份中的身份、Binding、启停、额度和周期成为新的中心权威，可能以新 F12 放宽或收紧后来收到的 B 决定。Node 当前运行配置、本地 A/expiry、counter/source/raw、ACME 状态不回滚，不隐式 Push、清零或重装。正常最终确认说明这些时间点恢复含义以及短时中心中断。不能增加 B 方案的持久隔离/第二确认系统。

只交本项完整 Controller 恢复；不接 DD、Node backup/restore、Relay、旧 migration 修复、证书变更、治理/memory 或七旧 PR 清理。无业务/fallback 删除授权。范围外删除或关键业务冲突给具体反证沿 Worker→PM→Supervisor；普通技术自主解决。

## 必须直接阅读

从 [docs/README](../../../README.md) 唯一链，完整 USER_REQUIREMENTS、DELIVERY 的通用及本角色/创建通信/验收/交接适用章节，再读本文及 PM14 当前合同。GITHUB、CODEX_ROLE_WORKFLOW 的连接、回执报告/管理者操作/收口适用章是正式通信入口，socket `/root/.codex/app-server-control/app-server-control.sock`。

按完整语义读 PRODUCT 的 Controller 运行交付、中心保存与节点应用、两层流量/清零、Task、恢复/测试边界；ARCHITECTURE 的总体、Controller process、状态 ownership 和依赖方向；STATUS 只读当前协调、尚未闭合主链、协作与保全；DELIVERY_STAGES 的 Wave5/Program Integration。

直接合同：PM00 `CONTROLLER_DEPLOYMENT.md`、`workers/controller-runnable-config-startup-contract-640.md` 与 README 的 DB/Task/启动 current；PM09 README 的 C22 生命周期/F02/F04；PM10 README 当前领域合同、`workers/c23-f11-contribution-ledger.md` 的输入/同事务语义、`workers/client-eligibility-sync.md` 的 wire/owner/成功保存次序及失败行为、`workers/client-b-auto-cycle.md` 的周期/取消/首轮语义；PM16 README 的 System/Task current。旧精确证据按版本复用，不沿任务旧角色/路径重新执行。

catalog 按原指派的 19 ID 读完整原行；CSV 与 FUNCTION_CONTRACTS 同义字段核同文后读一次，API 和相关边同时取证。PM 已核当前这 19 行的 176 个同义字段无差异，原件在 PM assigned `.local/controller-recovery/pm-catalog-*`；这不是 Worker 免读依据。catalog 规划边不证明实际调用。

源码必须实读 `main.go`、Build/Start/HTTP lifecycle、Dispatcher/runner/Task create/store、C22 poll/store/schedule、B fixed/proxy loop、F11 repository/coordinator、F12/getter 和原 Node资格接收相关段；以当前 source 确认全部 DB holder 和首轮顺序。不能只读本合同重写一套恢复框架。

## 包、HTTP 与 UI

- 一个简单版本化状态包，包含整份一致 SQLite、非秘密 effective 运行配置快照、源版本/创建时间和必要外部依赖说明。可采用标准 tar.gz 的 `controller.db`、`config.json`、`manifest.json`，不引第三方打包依赖或兼容框架。schema_migrations 与所有业务表/Task/log、usage/watermark/history/cycle 一起保存；不按表挑选导出。
- 外层 consumer 直接调用现 `backup.NewController(..., storecore.BackupControllerDB).BackupController`；原 `backup.go` 与 `store/core/backup.go` 保持语义。成功、错误和断连的临时 Artifact 均由真实 consumer 清理。
- config 只序列化当前已加载的明确安全字段，不打包整 env、SecretKeyValue、key 文件内容或 TLS 私钥；DB 自身含秘密密文，页面不能称整包无秘密。目标路径/listen/TLS 仍由目标自己的原配置决定，不套用源机器绝对路径/地址。
- 下载为既定 bodyless `POST /api/v1/backup/controller` 的实际附件。导入为既定 `POST /api/v1/restore/controller`，唯一 multipart 文件字段 `file`，拒绝其它输入 alias。附属 `POST /api/v1/restore/controller/preview` 用同一 `file` 完整预检、只返回源包/目标/兼容与依赖摘要，不创建 Task、不改 live DB；预检临时输出随请求清理，无持久 token/cache。Confirm 再提交所选同一文件，服务端再次预检，接受后返回 HTTP202 原九字段 queued Task，`node_id=null`；未知接受不自动重传。
- 预检真实 SQLite integrity、支持 schema/migration identities 和必要列/表、备份中全部实际 SSH/CF 密文可被目标原 codec 解密。不承诺全部历史 migration；未知/不支持明确拒绝，不把合法 32-byte 新 key 当匹配旧密文。包无密文时仍明确原 key 是部署外部输入。
- System 的 Controller 区独立于 Node selection/Node 列表错误；沿现 ApiClient/common Result/error、原 Task getter和 `/tasks?task_id=...` 入口。可按当前安全字段呈现本次恢复结果，TasksPage 继续 opaque payload；不虚构 logs/phases/percent/wire，也不把202当恢复完成。切换、Cancel、unmount 隔离迟到读写；关闭浏览器不取消已接受恢复。

## 先证明的生产生命周期与 Task

先取得一次真实 executable 的恢复切换、旧 holder 完成和首轮顺序证据，再扩完整下载/UI 材料。不是先交独立 store leaf 或下载页。

恢复执行权由真正持有 DB 的 root 接收，使用现 TaskCreator/store 表达本次一次性请求，原 Dispatcher/其它 Task 框架保持。不能让正在运行的 Task handler 等自己的 Dispatcher.Shutdown；不得从持久 payload 重建恢复授权。

候选预检完成后停止准入，取消并等待已接受 HTTP/SSE、Dispatcher/Task terminal 持久化、B fixed loop、polling、proxy/manual probe，解除凭据失效绑定、关旧 SSH，最后由 caller 关闭旧 DB。现 C22 Schedule 返回 nil 仅表示启动；补最小完成等待并由 Start 实际 join，不只 cancel。保原硬退出/关闭错误，确认不了停止就不能进入换库。

本次恢复 Task 在当前库创建，安装前只把这条准确记录接入 staging，保 ID/created_at 及实际状态；原 Create 会重设时间且只接受初始 queued，不能拿它冒充 receipt copy，不放宽原 Create。旧 Task 历史保留、不重放；恢复 Task 的 pending/running 若遭真实进程中断，只标 unknown，不从旧 payload 重做。

复用 C01-F03 留切换前一致性原副本；仅在旧连接全关后安装候选，保旧原件/sidecar，不让旧 WAL/SHM 配候选主库。直接移植适用 ImportDB 的 stage→validate→保原库→rename→重开/失败恢复片段，结合 XUI root。任何安装/重开失败保原件和真实失败；如原服务也无法重开，明确 unavailable 与原副本定位，不自动 retry/no-op。新库已安装后的 Node failure 不回滚中心。

新 DB 通过原 Open/Health/migration，再重新 Build 全部 repositories/services/readers/SSH/router/server；不保旧 DB 指针、不退出容器等待宿主重启，不加 Docker socket、通用进程管理器或第二队列。新代完成恢复首轮后才开放正常后台及业务准入，正常 HTTP/HTTPS 可用性用真实观察证明。

## 恢复首轮补账与限制

首次从当前真实 Node 拉 `xnode snapshot --json`，沿原 parser/真实目标校验，把成功 traffic 交原 **纯** ContributionRepository；全部 Node 这一轮结束后，才做恢复策略的 F12。普通 ContributionCoordinator 会在每个 Node 入账后立即 F12，因此不能用于证明首轮纯补账，也不能塞 no-op synchronizer 伪造收据。

原逐方向 `max(lifetime-watermark,0)`、usage/watermark/history 同事务及重复0不改。恢复后的 due 处理选定顺序为：整轮纯补账→一次原 CheckClientCycles（按原成功提交次序处理 latest due/原 F12）→对恢复中心当前真实 Client 执行原资格同步→启动正常 B/poll/proxy/Task/HTTP。若重复 F12 合并可按真实已调用事实最小化，不改周期算法或其旧收据。

每 Node 补账成功/失败、实际正增量与每 Client/Node F12 safe receipt 分列；离线/缺段/部分/未知不补零或假装全体成功。已接受恢复的最终 payload 只保存安全摘要和本次真实结果；domain success 仍由原 HTTP 映射 succeeded。补账/同步 partial 不是完整成功，持久 Task outcome 与 service/DB 安装事实分开。

## 固定来源、实际采用与必要差异

3x-ui 固定 `2730e4d071ae7d05225d44930463fccfa89b630e`，只读 `/work/xui/reference_projects/MHSanaei__3x-ui`，用 `git -c safe.directory=<该精确路径> -C ... show <固定commit>:<文件>` 读取，不改共享 checkout。已核 LICENSE 为 GNU GPL v3 文本。

必须实读并移植适用片段：`internal/web/service/server.go` 的 `saveUploadedFile/stageSQLiteUpload`、`ImportDB` 预检/保原库/rename/重开失败恢复；`internal/database/db.go ValidateSQLiteDB`；`internal/web/controller/server.go getDb/importDB` 的附件/FormFile/错误收尾；`frontend/src/pages/index/BackupModal.tsx` 的文件选择/FormData/取消/错误与 IndexPage 的真实调用。PM 已本人读过这些固定函数及调用，Worker 同样须理解其输入、依赖、状态变化和失败行为。

必要适配是 XUI sql.DB/DI 替换全局 GORM，现 common/Task/组件替换 Gin/AntD/HttpUtil，完整包拆出 DB、schema/key 校验和多 holder 生命周期。不采用 Postgres/dump/keepHostSettings、本机 Xray 重启、restartPanel+sleep5、忽略 Close 错误、删除旧 fallback。不是要求先复制无关业务再删除；实际采用函数保来源/许可与必要修改说明。现有 XUI online backup 优先于再移植上游同功能。

1Panel 固定 `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的既有定向研究说明恢复依赖部署环境；不移植 whole-host/11阶段/自动 RestartPanel。本题指定来源不足时再按功能映射查适用实现，落实际选择，不列一个全项目主要参考。

## 单写者与精确允许路径

PM 冻结期间持有产品/current 写权；Worker 启动后独占下列产品/随交材料路径，PM 不并发编辑或试改 Worker 工作树。Worker 不写 current/catalog/PM README，只在自己的 `.local/controller-recovery/` 给证据和必要文档建议。PM 集成后亲验并单写原指派授权文档，与产品同一个 PR。

```text
internal/controller/backup/controller_package.go
internal/controller/backup/restore_controller.go
internal/controller/backup/restore_controller_test.go
internal/controller/httpapi/recovery/controller.go
internal/controller/store/core/restore.go
internal/controller/store/core/restore_test.go
internal/controller/store/tasks/recovery.go
cmd/xpanel-controller/main.go
internal/controller/app/controller.go
internal/controller/app/start_controller.go
internal/controller/app/production_polling.go
internal/controller/httpapi/router.go
cmd/xpanel-controller/controller_recovery_integration_test.go
internal/controller/telemetry/schedule_node_polling.go
internal/controller/telemetry/schedule_node_polling_test.go
internal/controller/telemetry/schedule_node_polling_integration_test.go
internal/controller/telemetry/poll_node_snapshot.go
web/src/pages/SystemPage.tsx
web/src/features/system/ControllerRecoveryPanel.tsx
web/src/api/ApiClient.ts
web/src/api/restApiClient.ts
web/src/api/types.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/tests/ControllerRecoveryPanel.component.test.mjs
tools/verification/controller-recovery.py
tools/verification/controller-recovery.browser.mjs
tools/verification/controller-recovery.example.json
```

额外文件确有直接 consumer 需要时给 PM 精确文件/原因/影响，PM 沿原指派申请一次窄增；不能改 go.mod、migration、Node 产品代码或整目录。PM 文档上限和 catalog 精确字段/19 ID 只取原指派，不改 owner/points，不把构造当业务 calls。原 Task DTO/来源限制不放宽。

`mockApiClient.ts` 为 v1.1 唯一补充路径，仅本次 backup/preview/restore 三方法及必要准确类型 import，各方法委托现 `unavailableApiClient`，真实返回 unavailable。该类显式 implements ApiClient，补其必需接口以通过现有编译；不造恢复数据、不把新必需方法改 optional、不改无关方法或删除业务。开始此文件前实际取得并集成 v1.1 提交，向 PM 回执读取版本与实际集成 HEAD；原已允许工作继续。永久 PM16/原单写者不变。

## 最小随交材料与 PM 独立亲验

Worker 交参数化 `controller-recovery.py/browser.mjs/example.json`，运行真实正常 Controller/embedded SPA，不做替代 server/恢复测试专用 executable。输入/oracle 从外部文件取得；包原字节/hash、实际命令/退出、DB/HTTP/DOM/Task/Node 观察保原件，不凭 PASS 文本判断。只验证本题核心状态转换和受影响编译/最小测试，足够即止。

1. 页面保存代表性非空 Draft/Client/Binding、SSH/CF 密文、usage/watermark/history/cycle/Task/log，导出；随后改中心、手动 B reset/disabled 并让真实 Node 累计推进；同 key 导入原文件，正常页面/查询回到备份中心状态、密文真实可消费，水位正增量一次、重复0，R1-A 回退与重新下发可观察，Node 配置/累计不回滚。
2. 在实际 SSE、长 Task、poll/B/probe 活动下恢复，证明旧调用退出/收尾后才换库，新代从恢复 DB 工作；同 Task ID/created_at 及真实结果可查，旧 Task 不重放，首次 F12 不早于整轮纯补账。公共入口行为及原件证明，不用 mock/private helper/call-count。
3. 一项错 key/坏包预检拒绝当前服务/库不损；一项真实重开失败保原副本且结果明确；一项真实离线 Node 呈现 partial/unknown。保必要输入与旧失败，不扩全故障矩阵。
4. 按原 Linux 和 Docker 正常部署合同各跑最小新实例恢复 smoke；复用原输入/key/TLS/发行依赖，不重做公网/CA/全协议或旧 provider 矩阵。

PM 派前固定独立不同 literal、新 DB/key 和 oracle 于 assigned `.local/controller-recovery/pm-independent-input.json` 与 `pm-independent-oracle.json`，并保 hash。Worker 不修改它们。PM 收到材料后先读完整实现/断言/前提和实际 provider-consumer，再本人用这些独立输入亲跑同一关键路径；缺约定材料仍交原未验收 Worker 完成，PM 不把结果先 accept 后自行长期补材料。

## 资源与保全

原授权允许使用用户测试 Node VM 和受限 Docker 宿主；本题更窄保全优先。PM 已经只读核 `10.1.2.22:22/root`：原 Agent PID624668/Core PID626384 active，canonical config hash `bd70c9ba1960885ee2e68e84cc80f381bb3c6cc8fc9add8d029326cc36e53c21`，unshare/nsenter/sshd可用。`10.1.2.3:22/wcyws` 已有 test 内 rootlesskit PID3830125/dockerd3830175，exact config `/volume2/docker/test/xui-controller-2032/daemon.json`；其 data/exec/socket均在该 test root，storage-driver=vfs，唯一host `unix:///volume2/docker/test/xui-controller-2032/docker.sock`。只读原件入口为 PM assigned `.local/controller-recovery/pm-docker-runtime-readonly.json`，没有启动/构建/停止行为。

本结果只可在 `.22` 新 `/var/tmp/xui-controller-recovery-2133/` 内创建自己的隔离 Agent/Core/SSH 输入和证据，预留 SSH 22243、Core/API/业务/marker 31433–31439，先核端口实际无冲突。canonical config 如需定位，仅在独立 mount namespace 内 bind 本题文件，不改宿主 `/etc/xui` 或旧 `/var/lib/xui`、units、二进制/配置/证书/原私钥/counter-source/备份。生产 command/SSH/CLI/UDS/Agent/官方 Core 均真实；服务管理 adapter 隔离到自己的 Core 进程，不冒宿主 systemd/Bootstrap 证明。离线 Node 用本题明确不可达目标，不改旧正常 Node。

Docker 只写 `/volume2/docker/test/`，本题运行/DB/输入/材料放新 `xui-controller-recovery-2133/`；可复用上述既有 test-only daemon/工具/缓存，无需另建同类 runtime，但必须显式 socket/data/exec/cache/temp 全在 test，禁止默认 daemon 的 test 外写入。既有 daemon/config/containers/images 保留，结束只停止/移除本题自己创建的 container/clients 与本题新启动进程，不停止或重配既有 daemon。Controller 开发验证本地，Docker 仅必要 smoke。两机器现状/具体 namespace/端口/动作/唯一写者先落 #2133；默认 Worker 持本题远端阶段唯一写权，PM 在其交回前只读且不并发 mutation。新资源/不能保全时带必要最小方案报 PM，不自行扩到其它机器或覆盖旧状态。

凭据只从原公开资源页点名的 root 受限 profile 读取，不打印/进 Git/GitHub；Worker 自己的临时文件、cache、日志、秘密均在 assigned `.local/controller-recovery/`，秘密0600。原两机正常 Agent/Core、用户 x-ui/443/DNS、原件树/ref/branch、#2124 的613原件/169864158 bytes及#2127的166原件全部保留，不重核全包。#2127 staging/force/now/timer不冒生产公信/自然due；#2121 expected7/log8失败与pre-fix exe缺项继续披露。

结束关闭本题 Controller/SSH/client/隔离 Agent-Core/测试容器与独立 daemon 的本次活动；保原 DB/key、包、失败/成功原件并给精确引用。Worker 产品结果交回后 PM 接受资源单写权用于亲验，最终合并/Worker验收归档/必要资源收口完成，才向 Supervisor delivered。

## 通信与下一动作

唯一正式工具 `/work/xui/tools/role-mailbox/role-mailbox`，本人 `WORKER-PM14-2133`、上级 `PM14-2133`；首次写真实 thread/非空turn、model/effort、权限、root环境、assigned detached HEAD/allowlist、cwd过滤持久列表、实际取得的规则/合同版本及缺项，再 report status。第一条真实 root/Task/首轮接缝证据 report checkpoint 后继续原授权。

普通 status/ack不等上级；blocked/decision/checkpoint/delivered按 WORKFLOW 持久报告和直接链处理。真正依赖且无独立工作时登记具体对象/解除条件/接续owner后自然结束，不自造轮询/短等循环或重建。PM 的冻结/能力集成 checkpoint 同样不是审批。Worker不得将内部 provider/下载页/202/PR Ready当整项完成。
