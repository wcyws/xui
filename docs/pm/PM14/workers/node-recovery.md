# #2139 正常 Node 完整自治备份恢复

合同 v1.1，2026-10-20。能力 [#2139](https://github.com/wcyws/xui/issues/2139)，领域 [#1081](https://github.com/wcyws/xui/issues/1081)。唯一 integrating `PM14-2139` 直属 `SUPERVISOR`；唯一正式 `WORKER-PM14-2140` / [#2140](https://github.com/wcyws/xui/issues/2140)、唯一产品分支 `codex/pm14-node-recovery-2139` 和一个产品 PR。永久领域 owner/Function 数量不变。v1.1 依原指令 `node-recovery-upload-scope1963` 追加现 Upload 两个精确路径，产品状态权威和完整结果不变。

## 结果、权威与本人要求

从正常 System/Node 下载完整一致自治包，纯预检、取消、明确确认，经真实 SSH/CLI 恢复同一逻辑 Node 到原机或已准备干净目标，原 Task 回读真实安装、运行、限制、累计衔接和缺失区间。不是 SQLite leaf、CLI exit0 或 PR Ready。PM负责集成判断、独立亲验、review/merge、current/catalog、Worker验收与资源交清；Worker交完整必要产品、接线和可运行最小材料，不管理其他正式 Role，不建第二分支/PR。

当前有效含义只取 [PRODUCT Node 状态权威](../../../core/PRODUCT.md#node-完整备份恢复的状态权威) 及本合同。原授权 `/work/xui/.local/supervisor-node-recovery-20261020/pm-task-draft.md`（名称保留，已经正式授权执行）完整必读；同目录 reviewer-result.md/json 第五节/proposed_allowlist、reviewer-reference-index.json、reviewer-source-index.json 是 accepted 判断/精确路径/固定来源。原记录 R-N1 待决及建议 B 已撤销，不作为等待门槛；按参考常规时间点恢复自主最小适配，不称用户逐字选择 A。[两条用户原文](../../../archive/2026-10-20_USER_NODE_RECOVERY_CONTINUE.md) 保持原样。

理解后优先复用，XUI provider能调用就调用，适用外部片段直接移植、保来源和许可，只写必要差异。不能只列参考链接后整段重写，不懂不能照搬。普通技术由Worker自己决定；具体所需越界路径、关键业务/授权冲突先给反证沿 Worker→PM→Supervisor，独立工作继续。无业务/fallback 删除授权，不改治理、memory、DD/Relay、events list/ack、旧 migration 或旧全量 Go 失败。

## 启动、配置与读取范围

从 assigned `docs/README.md` 唯一链完整读 USER_REQUIREMENTS、DELIVERY 适用完整章节，Worker route 即本文；正式通信取 CODEX_ROLE_WORKFLOW 的连接、回执与报告，必要时定向核查。GITHUB 适用于提交/交付。本人/上级消息箱用 `WORKER-PM14-2140` 与 `PM14-2139`；共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3` 只能通过 `/work/xui/tools/role-mailbox/role-mailbox`，不直读 DB/其他 Role 聊天或未提交 diff。

PM assigned `/work/xui/.worktrees/pm14-node-recovery-2139`，初始基线 `630ae0890050967357eef308ed81b6c0472a9e5e`。Worker assigned `/work/xui/.worktrees/worker-pm14-node-recovery-2139`，由PM在本文冻结提交创建 detached；以原 create 结果的确切冻结 HEAD 为准，返回小步提交，由PM集成唯一分支。Worker初始 `gpt-6.1-sol/max`：需共同处理真实生命周期、证书作业与原账本衔接，使用获准 max，never/full、root 自有 `/root` 与 `/root/.codex`。新建只用正式 create；unknown 核原请求，不建替代。

首 turn 核本人实际 thread/非空 turn、model/effort/权限、环境、cwd/detached/HEAD 与按 cwd 过滤持久列表，写 assigned `.local/node-recovery/worker-ready.json`，`report --kind status`；未核项如实记录。原请求/结果只在 PM `.local/node-recovery/worker-request.json`、`worker-result.json` 保存一次，原 Issue/消息箱引用。

本人须完整读本题 PRODUCT 的产品定义、Controller运行交付、中心保存与节点应用、两层流量/清零、Node恢复权威、Core/Agent配置、Node修改/usage/自下载及不可违反边界；ARCHITECTURE 总体、状态ownership/注册/依赖方向。直接领域合同：PM01/03 当前合同及管理准备，PM08 当前完整产品来源/生产入口/失败恢复与Previous，PM09 N10-F04/N02-F08/C22-F03/F04和polling，PM10当前领域合同/F11-F12，PM12当前合同及 node-certificate-autonomy.md 的Node策略/同owner/持久结果，PM16 System/Task合同。按本题ID读catalog原完整合同/相关API/直接边；accepted同文判断可复用，不能据旧规划称已实现。

## 完整包与只读预检

- 包保存整个一致 Node SQLite（含schema/Meta/全部scope counter、cycle/raw/boot、A/B收到状态、manual/fixed进度、running），其实际引用的完整不可变未过滤 Bundle、实际有效文件及 canonical AgentConfig，准确 Core/Agent/CLI版本/架构/路径/service binding、运行所需精确依赖，已安装 PEM/key 和证书自治 private account/domain/policy/state/client 原件/权限。不是整机、SSH secret 或 Controller key 导出。真实认证JSON、CF token、PEM/key/账户原文不进preview/Task/log/Issue/Git。
- 复用既有包格式/私有staging/tar/gzip/digest/HTTP/FormData原语，Node SQLite适用代码移植到Node state层，保3x-ui来源/GPL，Node不导入Controller。原件树/旧备份保留；当前Bundle只读来源不能从有效过滤JSON反造用户。
- 正常入口沿既定 `POST /api/v1/nodes/{id}/backup` 下载实际附件；`POST /api/v1/nodes/{id}/restore/preview` 与 restore 使用所选同一 multipart `file`。preview实际校验包成员/摘要/schema/平台/精确依赖、Node身份/当前完整成员认证与Binding、配置来源/Core/TLS/ACME及目标准备，不创建Task/换库/签发/重建。确认再次校验同文件和当前事实；普通DTO/CLI细节由Worker据真实接口决定并原位记执行材料/API_COMMANDS，不加输入aliases或第二确认系统。
- 包全部成员须与当前中心身份/Binding核对；已删除、认证不兼容、解绑不凭空造资格/reason，不用当前F12目标枚举代替全部包成员。旧包时间早、revision旧或累计低本身不能拒绝；不回退中心Draft/revision/LastApplied、不隐式Push。干净目标支持已有可信管理基础的Debian12/13、同受支持架构/版本；同一NodeID，旧实例明确停用后才允许替代目标业务启动，不把初始化零counter/直接start的bootstrap原封当恢复。

## 切换、累计与限制

1. 备份在明确维护窗口停止相关准入，先排空/取消证书作业及文件写者，owner仍能处理其最后提交；再经原owner作最后配对非reset采集/限制处理，冻结Core/文件并把完整集合和DB复制私有staging。复制完即释放，压缩/下载不持owner。记录实际最后计数切点和停止之间无法证明的缺口，不宣称墙钟无缝。
2. 恢复准备先核候选/目标并交回相关作业。旧Agent/handlers/owner/DB真实退出关闭后保原DB/WAL/SHM和文件原件，再安装/重开/全holder重建。不能活动handler等自己停止、持owner等cert drain或Task handler等自己的Dispatcher。采用原RunAgent/cert.Service/连续owner，不建第二队列/常驻恢复daemon/通用重试框架。
3. 当前本地事实可读，保全真实四scope累计、A规则/准确周期/manual/fixed进度和当前已收限制，不逐行MAX/清零冒保全。真灾损不可读，包中本地A/用量/周期/进度作为起点，沿原周期逻辑继续并明确备份后缺失；不添手工设额或清零审批。当前中心身份/Binding/B/usage/history/watermark/cycle始终保留。
4. 排空原pollMu覆盖的真实Read→F11→F12链，在一次明确恢复建立持久ID及真实起点。先通过原纯F11处理包/现本地可证明未入账贡献；中央H保当前已记方向水位与已证明贡献，Node真实S0/历史/raw不改。明确恢复元数据O=H−S0；未来真实S的贡献依据E=S+O，沿原F11正增量/同事务usage-watermark-history入账，重复/旧段迟到/重开不多扣。包若已有恢复关联，先保其原依据，不丢前段。实际最少carrier字段/关联存储交Worker实现，不把建议机械拆成全框架。
5. 关联与一次基线随Node持久、自描述，正常再备份和第二次明确恢复保它；以后较旧Controller时间点包没有新中心Task/换算记录时，原#2133纯F11仍可消费可信Node依据。普通切换只认已授权关联；陌生source/时钟不自动授权新段，不新建账本/清水位/伪造lifetime、cycle或采集事件。计划、安装、中央激活和业务开放分别有真实事实，丢回执只读核原ID/包hash/实际关联，不重放import。
6. 真实未入账处理后，取当前B/启停/到期并覆盖全部恢复成员；当前已知限制在首次业务重建前落入同NodeDB。复用 ReadTrafficRuntimeBundle/RestoreConfirmedConfig/F01→Prepare/InstallEffectiveConfig→F05，按当前A/最近B/expiry受限启动，不能先完整启动再F12。新boot按真实Core进程处理；不恢复Previous/confirmable/online内存收据，不把恢复变成旧Push成功。
7. 原TaskCreator/registry/单Dispatcher/shared authenticated SSH/SFTP链接回同一Task，NodeID/ID/created_at不变。安全结果分别表示安装、alignment、runtime/enforcement、source/revision/boot、缺失区间和failed/partial/unknown。恢复旧queued/running只按原域分类unknown，不从payload重建授权。上传/202/health/PID不是成功，断连unknown只读核本Task与Node实际状态。一次切换后失败保原件与事实，原有有界恢复/blocked行为不删。

## 第一条垂直证明与随交材料

最先同时跨真实Agent/cert/handler/owner/DB退出重建及旧包P<W后真实新增立即精确B入账，再补完整UI。用固定官方Core/真实客户端、真实SSH/CLI/IPC/SQLite/原provider；不能SQL手改counter、伪IPC/假Core/只测helper冒真实运行。服务管理隔离adapter必须说明与真实Core/进程证明各自边界，不动保全正常服务。

Worker交 `tools/verification/node-recovery.py`、`.browser.mjs`、`.example.json` 中实际需要的最小参数化入口；适用旧controller-recovery/certificate材料直接复用必要函数，不带入旧Docker/CA/中心恢复矩阵。输入/oracle由外部文件提供，工具只读且不修预期；失败原件保留。至少覆盖：

- 正常System明确Node下载原包、真实preview、Cancel零restore、同文件confirm/202与同Task回读；完整原件/manifest与安全输出。
- 当前事实可读的保全；真灾损时间点分支/已准备干净替代目标，同NodeID/当前中央事实，旧实例停用；当前拒绝在业务第一次重建前生效，一次允许marker及一次拒绝连接。
- P<W、真实非零新marker的两方向精确入账；原账本/history读回、重复/旧段迟到/重开不再扣，较旧Controller来源通过原纯F11消费同一Node自描述关联。可用最小定向实例证明旧中心，不重跑root/Docker矩阵。
- 一次坏包或身份前置拒绝无有效替换；一次真实切换后失败/断连保原件、partial/unknown和只读核对，不重放。证书作业停止/排空与实际计数切点有现场证据，不重跑DNS/CA。

实际source/binary/build、命令/输入/断言/输出/限制落Worker任务执行材料及 assigned `.local/node-recovery/`，小步验证后提交。首次真实集成 `report --kind checkpoint` 给PM，报告后继续，不等待批准；完整交付前交回产品和远端执行权，说明活动排空与静态保全入口，再 delivered/final。

## PM 派前独立输入与 oracle

以下由PM在Worker创建前预选，Worker自证用不同literal/端口，不修改这些输入或预期。PM新DB/新外置key/新browser profile独立运行；本人先读实际材料的输入与每条关键断言，再亲跑正常入口与中央/Node持久读回，不能复述Worker PASS。

- 场景 `pm14-2139-otter-r1`，Node alias `Otter recovery source`，Client `Junco recovery user`，cert profile `pm14-2139-junco-tls`，源/目标标记 `otter-source-2139` / `otter-replacement-2139`；真实ID由正常API创建后封存关联，不复用WorkerDB/身份。
- A quota `83886080`、mode `sum_in_out`，B quota `125829120`；预选fixed间隔 `227` 秒，首边界为准备时UTC+`911`秒。包前marker `junco-before-2139`，包后 `junco-between-2139`，恢复后 `junco-new-2139`，真实HTTP请求body `9967`字节/响应body `45751`字节；这些是业务输入，不冒充Core计数（协议字节单独从官方非resetStats/真实持久行读回）。当前拒绝通过正常B设置为0并确认已收到，另保持独立A/expiry语义。
- 精确账本oracle：每方向记录正常产生的包P、排空前W、可读现量/恢复实际S0、原关联及真实marker前后S；明确H=max(已排空W,所有真实可证明有效贡献)，O=H−S0。无新流量时恢复/重复不增加旧账，只有P>W的真实差计入；一次新marker后原usage lifetime/current-cycle和正新增history的方向变化恰为本次真实ΔS，水位恰E=S+O，Node四scope真实计数/cycle/raw不被O改写。fixed/manual不在本次观测窗口到期时，cycle按同实际新量；到期另按原执行记录解释。
- 较旧Controller来源消费：以恢复前已封存的中心DB视图（缺后来关联记录）调用原纯F11消费当前Node真实carrier，精确差为max(E−W_old,0)，重复0；不重做#2133生命周期矩阵。必要定向关联算例预选P=(137,419)、W=(211,397)、新量(13,23)，H=(211,419)、O=(74,0)、E=(224,442)，先补(0,22)、再新增(13,23)；此算例只是独立算术oracle，不能替代真实流量证明。
- 原Task ID/created_at/Node目标不变；坏包前有效状态不变；当前B0在第一次新Core出现时已阻断新连接；真灾损确用包内A/cycle/进度并披露缺口；原件不泄露。PM实际输入/oracle/封存摘要在 PM assigned `.local/node-recovery/pm-independent-*`，实际结果随后记录，不预写PASS。

## 精确允许路径及文档单写者

唯一授权全集是原执行合同点名的 `reviewer-result.json.proposed_allowlist` 与 reviewer-result.md 第五节（已逐项定位），不是整个目录写权。包括34个已核现有代码文件、拟新增Node包/CLI/IPC/Node state/恢复关联及必要同目录本题文件和对应行为测试；只为本结果直接适配。没有列出的现有文件或迁移目录先报具体路径/调用理由，独立工作继续。新增建议落点不要求照造全框架。

原任务 decision1963 的 Supervisor 指令 `node-recovery-upload-scope1963` 另授权现有 `internal/controller/sshtransport/upload.go`、`internal/controller/sshtransport/upload_test.go`：仅原copy点直接调用现固定`pkg/sftp`有界并发上传原语，保认证/pool/context/cause/错误阶段/Close及真实Bytes语义，不升级依赖、不加栈/重试/配置或裁包。Bytes是实际读取量，错误时短文件也可能读满，不能伪造partial或据满额判成功。直接验证精确内容、取消/复制失败的实际错误/计数与原池仍可用即可，不扩性能专项/旧矩阵。原执行合同已同步追加；永久PM03 ownership不变。

Worker写产品代码、必要测试与随交三个工具，以及本文“Worker执行材料”章节；PM单写PM14 README、PRODUCT/ARCHITECTURE/STATUS/DELIVERY_STAGES与其余已授权PM README、catalog和两archive路径，Worker给精确接口/字段差量，PM同唯一产品PR整理，不夹第二PR。

catalog仅同步C27-F03/F04、N03-F21/F22、N12-F04/F05、N02-F20/F21的responsibility/input/output/calls/called_by_or_actor/state_contract/debug_event/paths/active_worker_task/test；直接依赖C23-F11/F12、N05-F07、N10-F04、N02-F08、C22-F03/F04、N01-F01/F03、C00-F04/F05、C02-F01、C29-F13只改本题carrier/consumer/路径/状态。CSV与FUNCTION_CONTRACTS同文、active_call_edges只实际恢复直接边（C26规划不实现）、API_COMMANDS的Node备份/恢复/preview/state命令/CLI与安全receipt、active_module_map只对应outcome/路径/依赖、reference_manifest保固定pin/实际采用与不采用。永久owner与Function数不改。

## 资源单写与保全

原资源唯一入口 `/work/xui/.local/supervisor-controller-recovery-20261020/handoff-next-cycle/handoff.md` 的“已完成能力及独立证明”“资源交回及唯一原件保全”“必须如实传递的限制”。旧318/166/613及旧PM/Worker树/ref只按原包引用，不复制、不重hash、不重开accepted；旧四Go失败/generic500/公信与自然due证明限制保持。

两机 `10.1.2.22` / `154.36.144.141` 的现正常Agent/Core、用户x-ui/443/DNS、私钥/ACME/counter-source/备份全部保留。只在 `/var/tmp/xui-node-recovery/worker-pm14-2139/` 和 `/var/tmp/xui-node-recovery/pm14-2139/` 各自独立命名/StateDB/profile/配置/端口/namespace中操作；不在宿主canonical挂载写文件、不停止正常服务腾资源。Worker拟用SSH `22249`，API/业务/marker端口 `31541–31549`；PM预选SSH `22251`、`31561–31569`，使用前本人只读核空闲，冲突沿原任务改具体临时端口。先在原任务记真实两机路径、端口、保全与唯一执行人，再首次远端操作。

凭据仅本题有权执行者沿原受限profile入口定向使用，原工具Node VM入口为 `/work/xui/.local/user-resources/node-test-vm-20261012.json`；替代机如需凭据只沿上述原件入口定向取已有受限profile，不打印/不入Git。PM与Worker分时单写：创建后Worker持本题远端执行权，PM本地文档/只读源码独立推进；Worker明确排空交回后PM才亲验。Docker本题无执行需要，不重跑旧Controller/CA矩阵；其test-only限制保持。新的本地运行/私有输入/包仅各assigned `.local/node-recovery/`。

## Worker 执行材料

### 实现与采用

本 Worker 保持 detached 小步提交，唯一产品分支/PR2141 由 PM 持有。已实现完整 Node 包、外部退出后恢复、当前限制首启动生效、Node 持久关联及原纯 F11、正常 System 页面。第一次联合 checkpoint 为消息1968；最终正常材料 run11 在途，尚未 delivered 或 PM accept。

Node 同库 traffic.recovery 保存 kind/node_id/restore_id/package_sha256/established_at/clients/previous，每成员保实测 S0 和原账本 H。原 TrafficSnapshotter 透传，原 ContributionRepository.IngestClientContributions 在原事务投影 E=S+(H-S0)，继续原正方向 watermark/usage/history。不改真实四 scope counter/cycle/raw，不另建账本或重试。Previous 随 Node 持久，较旧中心无需后来 Task 即可消费。

SQLite 在线备份/只读 schema/原件保留/换库直接移植 XUI Controller 原语，保 MHSanaei/3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e GPLv3 来源；Node 不导入 Controller。本题新复制但无 caller 的 RecoverNodeDB 按 PM 指令以9ad84ac3移除，原 Controller 业务保留。HTTP/staging/tar/gzip/digest 适配原 Controller 恢复入口；Task/Dispatcher/shared SSH/SFTP/pollMu、cert.Service、连续 owner、F01/Prepare/Install/F05/RunAgent 直接使用已有 provider。

runtime_dependencies.go 采用固定 Xray 5ca6f4b7d4dc20a881d4330e498892697627ec0c 的 asset/relative certificate 来源规则并保 MPL2，只保实际进程环境选中依赖。Upload 原 copy 点用固定 pkg/sftp v1.13.11 有界并发（6f490e19），保认证/池/context/cause/Close；Bytes 是 reader 真实读取量，copy/Close 失败时读满也不成功，不截数、不重试。

备份先关闭并排空证书作业，再由 owner 配对采集、停 Core、复制一致 DB/完整不可变源 Bundle/实际配置/二进制/依赖/证书自治私有树，再释放 owner 并压缩。外部 CLI 停原 Agent，等待 handlers/cert jobs/owner/DB 退出，候选库写全成员当前 B 和明确关联、生成受限配置，才重建 RunAgent/Core。可读现事实先保全全部 scope/A/用量/周期/进度，灾损从包时间点继续并披露缺口；当前中央身份/Binding/B/原账本保留。

### 接口与正常 UI

HTTP：bodyless POST /api/v1/nodes/{id}/backup 附件；POST .../restore/preview multipart file；POST .../restore 同原文件及 previous_instance_stopped=true，202 原 Task；GET .../restore/{taskID}/state 只读核原 Node/Task/包摘要。CLI：xnode state inbox|export|preview|prepare|import|status|cleanup --json，preview/prepare/cleanup 用 --file ABS，prepare/status 用原 --id，import 仅 stdin 一份 StateImportPlan JSON。unknown 只核原 Task/receipt，不重造或重放。

7dd72ab1 的 NodeRecoveryPanel 沿原 File/Task UI，下载/同 File 预检/一次影响确认/202/原 Task/只读 receipt；文件、API source、目标变化清旧结果，取消不恢复，没有自动重发。确认披露缺失时间段、灾损用量/A/清零影响、当前中央限制、旧实例停用和目标准备。

8e54b71d 关闭请求临时产物：成功压缩释放冗余 capture 原文件，下载结束/失败清已知 Node archive；preview 完成/失败/Cancel、未接受上传失败清 Node upload 和本地 staging。cleanup 只接受 StateDB 父目录下规范 .node-capture-*/node-state.tar.gz 或 .node-upload-*/selected.tar.gz，不扫描、不加 retention/daemon。已接受 Task 的 input/candidate/original/recovery 与明确旧备份保留。run10 和 run11 的 after-normal-download.json、after-normal-preview-cancel.json 均读回空临时路径。run11 还用实际 effective 文件摘要及 /proc 的 Core/Agent PID/start_ticks 前后核坏包无有效替换，原400/Task数/策略事实保留。实际浏览器三入口已通过，最终替代证明仍在执行。

### 第一次联合证明及原件

run05 同机原 Task 569e6b055b10472633312b469c5e1173、Agent754656→755364，原结果/输入在 assigned .local/node-recovery/run-05；它不是完整联合证明。第一次完整证明为 run08：同机 Task f9a616f88c2d602072f428ac82764215，替代 Task e7f72e1a6c479e2ad12c50ff82e4bcab，Node99b92c697101a6fe7e6c713f98278d14，Agent27221→28904、Core28926:161756753，complete 且退出/关闭/限制字段完整。

run08 包 SHA256 e378c5c8c4fdb9b0f4284f5b369ad1808c4d8c6be7589e29200a2adf52c4c82c；P<W 实测 S0=(7479,33102)、H=(22440,99306)。产品 Task 已完成，独立管理 SSH 闲置失联；continuation 新通道回读同一 Task/活 Agent/Core，没有 prepare/import 重放。真实客户端新增 counter=(7476,33102)，原 B lifetime/cycle/history 精确同增，E/watermark=(29916,132408)，重复/旧段0。较旧中心真实 DB 视图仅用实际 Node wire 和原纯 F11，精确增量/另进程重复0通过。原件在 run-08/continued/checkpoint.json、additional-original-F11.json、result.json，continuation cleanup errors=[]。

按 PM 最终断言反馈补读的原件在 run-08/continued/package-point-readback/result.json，审计源为 continued/package-point-audit.py：原包 node.db、原 preparation/start 与原 before-new-real-marker wire 的四 scope 总量/周期完全相同；保全替代 DB 的 A/manual-fixed 元数据及原更新时间与包完全相同；Client/Binding/B/Node 身份与原中心 DB 相同，原替代前账本等于首次新增 marker 前。当前中心 A 保留128MiB，灾损 Node A 为包点64MiB，gap 等于原 cut 并有缺口披露。它是后补只读审计，不冒当时新的 live 观察，不覆盖原证明。

run-08/proof-source.py 是第一次启动封存原件，不覆盖。continuation 固定原脚本为 continued/binding/continue-run08.original.py，实际 import 当时 tools/verification/node-recovery.py；整个 module 未在 import 时封存，且与 run08 全版不同，review-snapshot 不冒原件。binding/source-binding.json 保这一缺口、固定原 Controller helper 和方法级绑定：http/start_client/marker_request/poll/pure_f11/close 与 run08 AST 相同，connect_admin 仅增加 keepalive15，continuation 自身也显式采用。

run04 nil RunStream sink、run06 WAN 观察超时、run07 BLOB/TEXT 材料比较、run08 管理通道失联、run09 Chrome socket 路径过长均保原失败且不重放未知恢复。已对应修正原 sink 调用、单次有界观察、业务 JSON 比较、keepalive 和 assigned 内短临时路径，不把失败计通过，不重开旧矩阵或迁移。

### 参数化入口与来源边界

随交三工具为 tools/verification/node-recovery.py、node-recovery.browser.mjs、node-recovery.example.json。example 给完整输入/oracle/命令；外部 input/oracle 只读并封摘要，credentials 仅原授权 profile/pointer 定向读。实际 Worker 入口：

    PYTHONDONTWRITEBYTECODE=1 .local/node-recovery/venv/bin/python tools/verification/node-recovery.py --input .local/node-recovery/worker-input.json --oracle .local/node-recovery/worker-oracle.json --out .local/node-recovery/NEW_RUN --binary .local/node-recovery/bin/xpanel-controller --xnode .local/node-recovery/bin/xnode --agent .local/node-recovery/bin/xnode-agent --core .local/node-recovery/bin/xray --node-profile /work/xui/.local/user-resources/node-test-vm-20261012.json --replacement-authorization /work/xui/.local/user-resources/certificate-frt-20261020/authorization.json --playwright-module .local/node-recovery/browser-deps/node_modules/playwright-core/index.mjs --chrome /opt/google/chrome/chrome

正常生产 SPA 用 bash web/build-production.sh，并由同产品 commit 构建 CLI/Agent。嵌套 worktree 下 Go1.25 默认 VCS discovery 会取祖先 metadata，实际 GOMOD/source 仍为 assigned；旧原 build-info 保留。每次 build 显式作用域 GIT_DIR=$(git rev-parse --absolute-git-dir)、GIT_WORK_TREE=$(git rev-parse --show-toplevel) 可准确绑定。run10/run11 三产品 metadata 均为6b66627d、modified=false；actual-product-source.stdout/build-info.stdout 与 source-binding.json 保存精确版本/摘要。4aa2ce93 工具封存执行 Python/browser/原 Controller helper/实际复用 node_runtime.go adapter，且从封存 adapter/browser 读取执行。先完成两机管理准备再启动固定周期材料，完整包一次900秒 HTTP 观察（同机浏览器300秒），不重发、不减成员，close 按实际 owner 记执行权。run11 的 Worker launcher 另封 launcher-source.py/preparation-reuse-binding.json：仅只读复用 run10 本题 own storage 中摘要相同的四准备程序，复制后原函数再核解压字节；不复用旧 DB/身份/密钥/输入，完整产品包仍经原 Go SSH/SFTP 全传。PM 可直接使用正常参数化入口，不依赖 Worker cache。

Worker 使用独立 Wren/Siskin literal 和原 input/oracle，不读 PM 私钥/DB/封存输入。官方 Core/客户端26.7.28，真实 SSH/SFTP/CLI/IPC/Agent/cert.Service/owner/DB；服务管理 adapter 仅在私有 mount namespace 控制真实进程，未声称宿主 systemd 接受。安装 PEM/key 为自有本地 fixture 经原 F05。固定 acme.sh 181425b3c8373ca23c0664948b97edf5ed84e9c5 离线 create-account-key/create-domain-key 在实际 Service profile 目录创建独立私有输入，包与恢复核字节/0600；真实 issue 作业由自有 TCP 输入阻住 TLS，核取消/排空。未声称账号注册、CA/DNS 成功，不复用318/166/613旧包。

构建/events/证书/IPC/原账本 focused/最小 Upload 检查、web typecheck 和正常生产构建已通过。Node core 既有测试依赖环、Agent 三个需指定外部环境的既有生产入口限制保留，未修旧 migration。run10 在替代预检240秒观察中超时，未创建替代恢复 Task；原 cleanup 的20秒 Controller等待错误保留，cleanup-followup.json 证原进程随后已退出、两 namespace/SSH已关闭，原源码版本6b封存不改。run11 目标完整包预检一次824秒已通过，当前实际 restore admission 在途；最终替代/重开/故障材料及排空交回待本轮结束补齐。

### 执行权

assigned .local/node-recovery/resources.json 与各轮 resource-reservation.json 在实际远端操作前记录路径、端口、保全和唯一执行人。仅两机 /var/tmp/xui-node-recovery/worker-pm14-2139、SSH22249/31541–31549、私有 namespace；替代0700独立 disk storage 在原根内。正常实例、用户443/DNS/私钥/ACME/counter-source及旧原件保留，Docker无操作。静态原件只在 assigned .local 受控保留，不入 Git。当前产品/远端单写仍 WORKER-PM14-2140，PM仅本地文档/只读源码；尚未交回或能力 accept。
