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

### 已实现的原账本接点（尚非真实集成 checkpoint）

Node `traffic.recovery` 元数据保存明确恢复的 `kind/node_id/restore_id/package_sha256/established_at/clients/previous`；每成员保实测起点 S0 和原已入账 H，原始四 scope counter/cycle/raw 不变。原 `TrafficSnapshotter` 通过同库可选 reader 透传，原纯 F11 在原事务内先投影 E=S+(H-S0)，继续原正方向差、watermark/usage/history 同事务。Previous 原依据随 Node 保留，不以 source 或时钟发现新恢复段。未知/错误关联拒绝，不猜零。

直接复用 `ContributionRepository.IngestClientContributions` 和 `TrafficSnapshotter`，只增加本题 carrier/换算；未另建账本或采集。`TestNodeRestoreCoordinatesUseOriginalLedgerAndOlderController` 用真实生产迁移 SQLite、Worker 自选 W=(181,293)、P=(109,307)、新增(17,29)，核先补(0,14)、新量精确入账、重复/旧段0、缺后来中心记录的较旧视图原纯 F11 及原history；focused检查通过。它是接点行为证据，尚不证明真实 Core/SSH/退出重建。

Node SQLite `backup.go/restore.go` 已按同版本 XUI Controller 原函数直接移植，Node 不导入 Controller；原 `ValidateSQLiteDB/ImportDB` 的 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` GPLv3 来源注释保留。HTTP、私有staging、tar/gzip、digest直接适配原Controller恢复入口；证书作业、限制重建、Task、SSH池及账本直接调用XUI已有provider。`runtime_dependencies.go` 采用固定Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的asset/relative certificate解析与文件查找规则，保MPL2来源：只保实际依赖，不下载更新。PM独立结果及产品/生命周期终态不在本节代报。

### 已验证同机闭环与实际接口（未到联合 checkpoint）

当前实现直接移植 Node SQLite 在线备份/只读schema核验/原DB-WAL-SHM保留和原子换库原语，复用实际 `cert.Service`、连续 traffic owner、F01/Prepare/Install/F05、`RunAgent` 和中央 Task/Dispatcher/shared SSH/SFTP/pollMu/原纯F11。备份先取消并排空证书写者，再由owner配对采集、停Core、复制DB及完整文件，释放owner后压缩。恢复由外部 `xnode` 停原Agent后换库，不由活handler停止自身；首启动前候选库写全成员当前B及明确恢复关联，并先生成受限有效配置。

实际HTTP为 bodyless `POST /api/v1/nodes/{id}/backup` 附件；`POST .../restore/preview` multipart `file`；`POST .../restore` 同文件及 `previous_instance_stopped=true`，202返回原Task；`GET .../restore/{taskID}/state` 只读核原ID。CLI为 `xnode state inbox|export|preview|prepare|import|status --json`：preview/prepare用 `--file ABS`，prepare/status用原 `--id`，import仅stdin单份 `StateImportPlan` JSON，不从历史payload重造请求。普通预览/结果只含安全manifest、成员认证摘要和实际receipt；包本身含敏感原件，仅保受限目录。

Worker原结果在 assigned `.local/node-recovery/run-05/`：`same-node-result.json`、`same-node-original-Task.json`、`original-download.tar.gz`、`normal-preview.json`、`materialized-input.json`、`input.json`/`oracle.json`及逐命令原stdout/stderr。实际原Task `569e6b055b10472633312b469c5e1173`，Node `ffc6ff05ad78d4d7e00cd9104d32bccc`，原Agent 754656退出后新Agent 755364，真实Core boot `755387:67047497`，原Task succeeded/complete且DB/alignment安装、handlers/owner排空/DB关闭/限制完成。包后当前A/累计/周期保全，当前B0在首业务重建即拒绝真实新连接，随后正常B放行。固定官方Xray 26.7.28与真实官方客户端/SOCKS/HTTP marker；服务管理adapter只在私有mount namespace控制真实进程，未声称宿主systemd或公信CA验证。

此结果尚未完成 P<W 后新量精确B入账、较旧中心视图、完整UI与最终材料，不代报能力交付。run04真实RunStream调用未给sink导致Controller退出，原请求原件保留且不重放；现已按原接口给非nil sink，run05通过。run05替代机仅到可信二进制准备，未提交替代恢复Task；慢上传中止后两机本题静态原件分别保在 `source-owned-static-final.tar.gz`/`replacement-owned-static-final.tar.gz`，`cleanup-final.json`记两个namespace已关闭，宿主正常服务未动。任务远端单写仍属Worker。

本步 `go build ./cmd/xpanel-controller ./cmd/xnode ./cmd/xnode-agent`、events/cert/IPC测试及原账本focused测试通过；events核真实进程环境选中的精确asset与relative certificate来源。Agent包普通测试通过，但三个既有生产集成入口因未提供其指定环境变量失败，本题不借此重跑旧矩阵。Node core既有内部测试依赖环保持原样，未修旧migration。

正在形成的参数化入口为 `tools/verification/node-recovery.py --input INPUT --oracle ORACLE --out NEW_DIR --binary CONTROLLER --xnode CLI --agent AGENT --core OFFICIAL_CORE --node-profile AUTH_PROFILE --replacement-authorization AUTH_POINTER`。最小F05/helper源码已内置工具并只在调用者NEW_DIR构建；不再需外置`--cert-fixture`。工具只读外部input/oracle，每轮保实际脚本原件`proof-source.py`及全部原stdout/stderr。完整包WAN预检使用一次180秒HTTP观察，不重发；可信二进制准备仅压缩传输、解压后核原字节摘要，实际产品恢复包不删成员。原Upload在授权copy点用固定pkg/sftp有界并发，真实Bytes是reader读取量，copy或Close失败均不能因读满而成功；最小Upload行为检查通过，提交`6f490e19`。最终仍需补浏览器/示例并完整亲跑，当前草稿未冒齐交材料。PM可本地读本题Worker源码和实际输入/原结果，不需远端执行权。
