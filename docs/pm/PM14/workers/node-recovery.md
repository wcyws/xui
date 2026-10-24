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
- 包的全部普通 members 须与当前中心身份/Binding核对；[正常 Relay](../../PM11/workers/normal-reality-relay.md)另在可缺 manifest.services 保存 source outbound 与 landing service 的 link_id/service_id/version/role、owned inbound_id/stat_identity 或 outbound_id、authentication_sha256。Node 从完整 policy/raw config 重派生并核一致，Controller 在 preview 与执行前核当前同库 link/version/owned 关联和认证摘要。已删除/不兼容服务拒绝，不补造 link/Client/Binding；无 Relay 的旧包缺此项保持兼容，MembersVerified 仍只数普通 members。普通身份已删除、认证不兼容、解绑亦不凭空造资格/reason，不用当前 F12 目标枚举代替全部包成员。旧包时间早、revision旧或累计低本身不能拒绝；不回退中心Draft/revision/LastApplied、不隐式Push。干净目标支持已有可信管理基础的Debian12/13、同受支持架构/版本；同一NodeID，旧实例明确停用后才允许替代目标业务启动，不把初始化零counter/直接start的bootstrap原封当恢复。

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

### 结果与采用

Worker 保持 detached 小步提交，唯一产品分支/PR2141 由 PM 持有。完整 Node 自治备份恢复、正常 System UI 和三份参数化材料已完成；Worker 交付不代替 PM 独立亲验、能力 accept 或 PR 合并。首次联合 checkpoint 为消息1968，原 run08 保持原件；最终完整材料为 assigned .local/node-recovery/run-13 与其 continued。

Node 同库 traffic.recovery 保存 kind/node_id/restore_id/package_sha256/established_at/clients/previous，每成员保实测 S0 和原账本 H。原 TrafficSnapshotter 透传，原 ContributionRepository.IngestClientContributions 在原事务投影 E=S+(H-S0)，继续原正方向 watermark/usage/history。不改真实四 scope counter/cycle/raw，不另建账本或重试。Previous 随 Node 持久，较旧中心 DB 视图无需后来 Task 即可由原纯 F11 消费。

SQLite 在线备份/只读 schema/原件保留/换库直接移植 XUI Controller 原语，保 MHSanaei/3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e GPLv3 来源；Node 不导入 Controller。本题新复制而无 caller 的 RecoverNodeDB 按 PM 指令以9ad84ac3移除，原 Controller 恢复保持。HTTP/staging/tar/gzip/digest 适配原 Controller 入口；Task/Dispatcher/shared SSH/SFTP/pollMu、cert.Service、连续 owner、F01/Prepare/Install/F05/RunAgent 直接使用已有 provider。runtime_dependencies.go 采用固定 Xray 5ca6f4b7d4dc20a881d4330e498892697627ec0c 的 asset/relative certificate 来源规则并保 MPL2，只保存实际进程环境选中依赖。

普通备份关闭并排空证书作业，由 owner 配对采集、停 Core、复制一致 DB/完整不可变源 Bundle/实际配置/三程序/依赖/证书自治私有树，随后沿当前限制重建业务，释放窗口后压缩；它不保持最终清盘冻结。普通恢复由外部 CLI 停原 Agent，等待 handlers/cert jobs/owner/DB 退出，候选库写全成员当前 B 和明确关联、生成受限配置，才重建 RunAgent/Core。可读现事实先保全全部 scope/A/用量/周期/进度；灾损按包点恢复并披露缺口，当前中央身份/Binding/B/原账本保留。

### 接口、UI 与临时产物

HTTP 为 bodyless POST /api/v1/nodes/{id}/backup 附件；POST .../restore/preview multipart file；POST .../restore 同原文件及 previous_instance_stopped=true，202 原 Task；GET .../restore/{taskID}/state 只读核原 Node/Task/包摘要。CLI 为 xnode state inbox|export|preview|prepare|import|status|cleanup --json：preview/prepare/cleanup 用 --file ABS，prepare/status 用原 --id，import 仅 stdin 一份 StateImportPlan JSON。unknown 只核原 Task/receipt，不从旧 payload 重造或重放 import。 #2184复用的`ExecuteRestore(ctx,nodeID,restoreID,reader,save)`先原stage/target preview，再与public handler共用原同步恢复体；`ReadRestoreReceipt`只读精确Node/原ID/包hash。DD caller持新鲜内存准入、调用前保存attempt，不enqueue子Task或外套pollMu；public准入和已验2139边界保持。DD专用最终冻结CLI的v1.3合同见[唯一DD任务](dd-reinstall.md)，普通export/prepare行为不由该授权改变。

7dd72ab1 的 NodeRecoveryPanel 沿原 File/Task UI：下载、同 File 预检、一次影响确认、202、原 Task 和只读 receipt；文件/API source/目标变化清旧结果，Cancel 不恢复，没有自动重发。确认披露灾损用量/A/清零缺口、当前中央限制、旧实例停用、目标准备及实际采集/停 Core 切点。run13 的 browser-*-result.json、requests.json、正常页面文字与截图记录实际 embedded SPA，没有 route mock；restore 仅一次 POST，预检取消零 import。

8e54b71d 关闭请求临时产物：压缩后释放冗余 capture 原文件，下载结束/失败释放已知 Node archive；preview 完成/失败/Cancel、未接受上传失败释放已知 Node upload 和本地 staging。cleanup 仅接受 StateDB 父目录下规范 .node-capture-*/node-state.tar.gz 或 .node-upload-*/selected.tar.gz，不扫描，不加 retention/daemon。已接受 Task 的 input/candidate/original/recovery 和明确旧备份保留。run13 after-normal-download.json、after-normal-preview-cancel.json 均为空；before/after-bad-package-runtime.json 的实际文件摘要、活 Core/Agent PID/start_ticks 相同，原400/Task数/策略也不变。

Upload 原 copy 点以6f490e19调用固定 pkg/sftp v1.13.11 有界并发，保认证/池/context/cause/Close；Bytes 是 reader 实际读取量，copy 或 Close 失败时读满也不成功，不截数。WAN 进度样本仅是目标文件 stat 大小，不冒持久 ACK；通过判断使用完整成员摘要、实际 Task/receipt 和真实账本。

### 最终正常证明

同一逻辑 Node 为5a5dfc1d82dfaf71497358588a34d861。同机原 Task dfa4095342a02c5796f512c68b15e4ef 成功，Agent781141→782950、Core782973:67926869；真实当前四 scope/A/manual-fixed 事实保全，B0 在 Agent unit 的首次 Core 启动文件即无业务 Client，并拒绝实际新连接。

r13 初次目标 SSH test 返回500，尚未创建替代 Task，原响应和 cleanup errors=[] 保留，原因未归定。continued 沿同一 Controller DB/原包/原 source Task 接续：源业务保持停止，重新打开已保全的同一 clean 目标准备实例与正常 Controller；新 manager 的原 XUI 观察返回 SSHTrustRequired，准备侧按该实例公钥认证 true，随后正常 API409、显式确认、SSH-ready 成功。没有重新执行 source 恢复或已有 target import。

替代原 Task fdf1dd88367037710c099b801f227fe1 成功，Agent53980→56412、Core56435:162496548，handlers/owner 排空、DB关闭和限制完成均为真。continued/replacement-package-point.json 直接核同轮原包 node.db、preparation.package/start 和实际持久读侧：四 scope 总量/周期及包点 A/manual-fixed 进度相同；当前中央 Node/Client/Binding/B/账本保留。包 A 为64MiB/sum_in_out，中心后改 A128MiB/outbound_only 保留；gap_after=2026-10-20T10:30:08.400079575Z，与原 cut 相同并有缺口披露。

P<W 的实测 S0=(7479,33102)、H=(22440,99306)，官方 Core/客户端新量=(7476,33102)，原 B lifetime/cycle/history 精确同增，E/watermark=(29916,132408)。continued/exact-new-directional-oracle.json、checkpoint.json 及 older-controller-*.json 证明较旧中心真实 DB 视图、原纯 F11、另进程重复0和旧段0；reopen-duplicate-book-result.json 为实际成功原 probe Task，正常 Controller 重开后无重复增加。六个原 book probe Task 均 succeeded，另存 original-probe-status-audit.json。

正常 API 又导出40725736字节完整 replacement-associated-backup.tar.gz，reexported-explicit-association.json 从其中 node.db 读回原 fdf1 关联。另一次原 Task 6e7eefb9589be535db6dd038ce1eac12 在实际安装 DB/alignment 后，唯一注入的 Core start 退出29，结果 failed/partial，previous.db 原件存在；两次原 ID state 回读不重放，目标 SSH log 总 import 恰为2（成功替代和此独立失败）。continued/post-switch-failure-boundary.json、result.json passed=true、cleanup.json errors=[] 为原结果。

本次原包20个文件条目。固定 acme.sh 181425b3c8373ca23c0664948b97edf5ed84e9c5 的真实离线 create-account-key/create-domain-key 在实际 Service profile 内创建独立受控私有输入；private-input-provenance.json 和 same-node/replacement-private-restored.json 核 account.key、domain.key/conf 随包及恢复后的摘要/字节长度/0600一致。安装 PEM/key 为自有本地 fixture 经原 F05；真实 cert.Service issue 作业在自有 TCP 输入等待 TLS，备份实际取消/排空。它不证明账户注册、CA/DNS成功或宿主 systemd 接受；服务管理 adapter 只在私有 mount namespace 控制真实 Agent/Core。未复制318/166/613旧包，不读 PM 封存输入/密钥/私有DB。

### 第一次联合证明及版本绑定

run05 同机原 Task569e6b055b10472633312b469c5e1173 仅为早期同机结果。首次联合 run08 的 source Task f9a616f88c2d602072f428ac82764215、target Task e7f72e1a6c479e2ad12c50ff82e4bcab、包 SHA256 e378c5c8c4fdb9b0f4284f5b369ad1808c4d8c6be7589e29200a2adf52c4c82c 保持。它已证明同样真实新增方向量/原账本/较旧中心；continued/package-point-readback/result.json 后补只读原包、原 preparation、实际 before-new-marker wire 和保全 DB，验证四 scope/A/进度/current identity/Binding/B/原账本及 gap，不冒最初时点的新 live 观察。

run-08/proof-source.py 不覆盖。其 continued/binding/continue-run08.original.py 原脚本实际 import 当时 tools/verification/node-recovery.py；wholemodule 未在 import 时封存且不与 run08 全版相同，review-snapshot 不冒原件。binding/source-binding.json 保这一缺口与函数级绑定：实际 http/start_client/marker_request/poll/pure_f11/close 与原 run08 AST 相同，connect_admin 仅增 keepalive15，continuation 自身也显式采用。

最终 run13/proof-source.py 为78caa26f，continued/proof-source.py 为c93974ab；各自同时封存 browser、原 Controller helper、实际复用 node_runtime.go adapter，读取封存 adapter/browser。launcher-source.py、continuation-source.py 与 resource/preparation-reuse-binding.json 绑定实际入口。Worker 仅在准备阶段只读复用 run10 own storage 中摘要完全相同的四程序并由原函数核解压字节；旧 DB/身份/密钥/输入不复用。continued 复用同一案例已保全 clean 管理状态，操作前原 DB 证明只有 source success、无 target Task/import。辅助诊断 Go 源/binary 后封时间在 diagnostic-binding.json 明示，不用于伪补业务原件。

最新4b14c2fe只比已执行 c939 加强原 probe succeeded 断言并把附件观察从240延至3600秒；原六个成功 Task 和238秒完成的下载已独立核对，不冒另一 wholemodule 已重跑。三产品实际 binary metadata 均为6b66627d/modified=false，此后 Git 差量仅 Worker材料和验证工具，无产品 Go/Web 差量。actual-product-build-info.stdout、source-binding.json 和实际程序摘要可复核。Go1.25 在嵌套 worktree 默认可能取祖先 VCS metadata；构建显式作用域 GIT_DIR=$(git rev-parse --absolute-git-dir)、GIT_WORK_TREE=$(git rev-parse --show-toplevel)，旧 metadata 原件保留。

### 正常入口与检查

三份最小材料为 tools/verification/node-recovery.py、node-recovery.browser.mjs、node-recovery.example.json。example 给完整外部 input/oracle/命令，凭据仅原授权 profile/pointer 定向读。正常入口不依赖 Worker cache：

    PYTHONDONTWRITEBYTECODE=1 .local/node-recovery/venv/bin/python tools/verification/node-recovery.py --input .local/node-recovery/worker-input-wan-r2.json --oracle .local/node-recovery/worker-oracle-wan-r2.json --out .local/node-recovery/NEW_RUN --binary .local/node-recovery/bin/xpanel-controller --xnode .local/node-recovery/bin/xnode --agent .local/node-recovery/bin/xnode-agent --core .local/node-recovery/bin/xray --node-profile /work/xui/.local/user-resources/node-test-vm-20261012.json --replacement-authorization /work/xui/.local/user-resources/certificate-frt-20261020/authorization.json --playwright-module .local/node-recovery/browser-deps/node_modules/playwright-core/index.mjs --chrome /opt/google/chrome/chrome

先准备两机管理基础再启动固定周期材料；完整请求单次观察3600秒，同机浏览器300秒，不自动重发。target restore 自身用原 stageNode 全量预检后才创建 Task，独立 preview 已由正常 browser/Cancel 覆盖。原 worker-input/oracle 保零修订；wan-r2-fixture-binding.json 明示新 scenario 和4h首清零 horizon，业务 oracle规则、quota、请求/响应字节不改，新旧 SHA 均封存，避免慢传期间原定清零影响包点字节核对。它不是更改产品清零行为或伪改失败预期。

实际先前失败均保留且不计通过：run04 nil sink、run06 WAN观察超时、run07材料BLOB/TEXT比较、run08管理通道失联、run09 Chrome socket路径长、run10的240秒预检超时和20秒退出等待、run11的900秒上传超时、run12/13原 SSH test500。run10 cleanup-followup 证原进程随后退出；run11/12/13 cleanup=[]，超时/500均无替代恢复 Task，未重放未知 import。Controller/Docker/CA旧矩阵和 migration 不重开。

go build 三程序、events/证书/IPC/原账本 focused/最小 Upload 检查、web typecheck 和正常生产 SPA 构建已通过。正常 SPA 用 bash web/build-production.sh；Node core 既有测试依赖环、Agent 三个需指定外部环境的既有生产入口限制保留，未修旧 migration。Python AST/JSON与实际 browser、原 Task/完整包/持久状态/账本和故障材料完成验证。

### 活动排空与交回

仅两机 /var/tmp/xui-node-recovery/worker-pm14-2139、SSH22249/31541–31549、私有 namespace；实际路径/端口/原件保全/单一执行人在每次远端前的 resource-reservation.json 及 assigned resources.json。最终 continued/final-drain.json 和两 host-final-drain.json 读回：本题进程/监听均0，local product进程0，正常 Agent/Core PID/状态和 canonical AgentConfig SHA 与原 baseline 相同；Controller DB 无 queued/running Task，三 restore Task 为 source success、target success、故障 failed。

静态原件保留在 run13/source-owned-static.tar.gz、run13/replacement-owned-static.tar.gz、continued/replacement-owned-static.tar.gz；完整目标状态保在原0700 storage-466e656daa，旧 own storage/失败原件保持。normal实例、用户443/DNS/私钥/ACME/counter-source及旧原件保持，Docker无操作，包/私钥原文不入 Git。产品与远端单写交回 PM14-2139，正式交回时间和边界以 assigned execution-release.json 及角色 execution-returned/delivered 报告为准；PM 后续按派前封存输入独立亲验。


## PM 独立验收与交付

PM本人先完整读最终三工具、实际输入/断言、产品接线和Worker原件，按合同与工程约定分别审查。固定产品比较基线为630ae089；PM完整业务亲验的三程序由13e272cd、显式GIT_DIR/GIT_WORK_TREE构建，后续Go/Node业务文件零差量。最终截图发现大Task JSON撑宽4507px，PM仅在NodeRecoveryPanel复用现有task-payload换行并折叠原记录；5748e924最终生产构建通过，实际原Task内容的独立布局检查在1440/390px、展开/折叠均无横溢且文本不变（这是呈现检查，不冒充另一轮API/Core实证）。实际执行工具为最终4b14c2fe内容，在PM集成c353e415启动时同时封存self/browser/原Controller helper/实际adapter；不是复述Worker PASS。原Worker9b8f78f2及1975交付仍保独立来源与run08 wholemodule限制。

本人派前原seal输入/oracle零修订：Otter/Junco、A83886080/B125829120、227秒与准备UTC+911秒、请求9967/响应45751字节，新外置key/DB/browser，实际业务输入不冒Core字节。字段adapter只改形状、不改literal或oracle。PM原件均在assigned `.local/node-recovery/pm-run-01/`，launcher/原封存和源码/构建绑定取其父目录 `pm-run-01-launch.json`、`pm-independent-seal.json`、`pm-material-read-13e272cd.json`、`pm-final-scope-and-build-binding.json`、`pm-final-ui-binding.json`；无Worker DB/身份/key复用。

正常embedded SPA实测完整下载、同File预检/Cancel零restore、确认一次202、原Task及只读state回读；原包20个文件条目、1个业务成员，固定acme.sh离线创建的3项account/domain私有输入在包与两处恢复后摘要/长度/0600相同，PEM/key经原F05的自有fixture来源与真实cert.Service等待/取消/排空边界明确，无CA/DNS或宿主systemd新声明。

| 真实步骤 | PM独立结果与原件 |
|---|---|
| 同机原Task | 58b3bbd645b88360187d820254fb5975 succeeded/complete；Agent788595→792427，原始四scope/A/manual-fixed事实保全，首次Core文件即B0无业务成员且新连接拒绝。`browser-*-result.json`、`same-node-result.json`、`current-*-restore.stdout`、`first-business-start-denied.json` |
| 已准备替代目标 | 正常API改原Node host、首次409/显式confirm/200，无额外Controller重开或import重放。Task29c369c835596bb57be54bd714ffaac0 succeeded/complete；Agent680→2281，Core2304:162748061。`replacement-accepted.json`、`replacement-result.json` |
| 灾损包点与权威 | 直接从原包SQLite、原preparation/start与恢复持久读侧核真实四scope总量/周期、80MiB/sum_in_out与包点进度；当前中央Node/Client/Binding/B/中央A及原账本保留，gap_after=2026-10-20T11:27:16.138716357Z与cut一致。`pm-raw-before-target-oracle.json`、`pm-independent-package-point-verdict.json` |
| 第一条联合准确新增 | 实测S0/P=(10134,45866)<H=(30404,137598)，新marker真实ΔS=(10131,45866)，原B lifetime/cycle/正历史精确同增，E/水位=(40535,183464)。PM从实际Node wire和只读中心SQLite独立重算。`pm-independent-first-joint-proof.json` |
| 较旧中心与幂等 | 原备份中心JSON/真实DB视图没有后来node.restore Task，原纯F11消费实际Node carrier差为(30401,137598)；另进程重复、旧段迟到及正常Controller重开均零新增。原wire、DB和`older-controller-*.json`/`old-segment-arrives-late.json`保留 |
| 关联再备份与原fixed | 正常API完整再备份后从node.db读回29c369c8关联。派前+911秒计划在11:42:20.446275Z真实到期、原owner完成并保留进度；没有延长horizon或改预期。`reexported-explicit-association.json`、`pm-original-fixed-plan-readback.json` |
| 拒绝与真实安装后失败 | 坏包400无Task/有效替换，实际文件摘要和活Core/Agent PID/start代相同。另Task108bf98759cfe06accf6270fa9a95a17在DB/alignment安装后注入一次Core start29，结果failed/partial；静态原件previous.db完整性ok、保原29c关联。两次原IDstate相同，目标总import恰2次（明确成功与此独立故障），不重放。`pm-independent-final-fault-and-authority.json` |

完整正常工具一次通过、进程exit0，`result.json passed=true`及`cleanup.json errors=[]`。正常生产SPA/三程序构建、原账本/依赖/Upload定向检查、Node events/cert/IPC及SystemPage检查通过；原广泛REST的既有B fixture在基线630ae089同公开方法精确复现invalid_response，未改旧合同。旧Node core测试依赖环、Agent三个需外部环境的既有生产入口、#2133旧四Go失败、通用500及证书公信/证书自然due的原证明边界按原版本保留，不扩旧矩阵。

PM现场只读最终核两机：本题进程/监听/namespace均0，本地产品/browser进程0，中心queued/running Task0；正常Agent/Core PID与active状态、canonical AgentConfig SHA及用户443 socket/PID与本轮baseline一致。完整原件为本轮source/replacement-owned-static.tar.gz，均0600、目录0700；正常实例/443/DNS/私钥ACME/counter-source/旧318/166/613及旧树/ref保留，无Docker操作。原件与精确资源取 `pm-final-remote-drain.json`、`pm-final-local-drain.json`，Worker静态原件仍只引用其 `execution-release.json`，不逐层复制。Worker树保当前证明原件、PM树/分支保本目标复核用途；解除保全后才沿GITHUB回收。

PM负责唯一PR2141的精确版本review/merge、原Worker1975独立验收与归档、静态原件owner及执行权最终交清；最终原生/Git精确终态只落原#2139/#2140和消息箱，不为写merge SHA另造产品PR。完整能力及资源收口完成后才PM delivered；checkpoint1977是本人第一条联合能力证据而非批准门槛。
