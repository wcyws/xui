# 正常单层 VLESS + RAW + REALITY Relay — PM11 #2143

## 唯一结果、职责与当前要求

管理员在现有 Xray 工作区，从已保存的 source 普通入口选择 landing，正常创建/维护 RelayLink；同一 Controller DB 原子保存 link、内部凭据及两端 Draft，重开回读。显式部署固定同次来源，先 landing 真正 applied，再 source；普通入口用户确实经 landing 出网，B 只入口计入，两端 A 各自执行。新 service 的在线观察和完整包成员兼容包含在结果内。无批准产品债。

唯一 integrating PM `PM11-2143`，直属 `SUPERVISOR`（thread `01a15943-258c-7a50-bc3b-3aad6fdddd3a`）；Worker 的唯一上级是本 PM，不联系或受派于 Supervisor。PM 管完整合同、current/catalog、不同输入亲验、review/返修/唯一产品 PR 合并与 Worker/资源收口；产品和随交材料由唯一正式 `WORKER-PM11-2144`（[#2144](https://github.com/wcyws/xui/issues/2144)）实现，PM 不代写。实际启动证据取 PM assigned `.local/normal-reality-relay/worker-created-result.json` 与 `worker-startup-verification.json`；不得用辅助 agent 替正式角色。

用户本次纠正：理解后直接复用优先，能调用/移植就复用，只做必要差异；不得看过后重写。能力目标包含 UI、可信身份、原 owner/Task 链、真实双端代理、A/B、本人独立亲验及合并收口，不能缩为 repository、JSON 或 PR Ready。普通技术自主继续，checkpoint 不等批准。新关键业务取舍、未授权业务删除或越界直接依赖沿 Worker→PM→Supervisor 附精确证据处理，只停受影响动作。

来源：[#2143](https://github.com/wcyws/xui/issues/2143)、已 accepted/archive complete 的 [Reviewer #2142 判断](https://github.com/wcyws/xui/issues/2142#issuecomment-6291425531)；原包 `/work/xui/.local/supervisor-relay-20261020/{pm-task.md,pm-identity.json,pm-allowlist.json,reviewer-result.md,reviewer-result.json,cycle.md}`。原用户授权/纠正及已交能力入口为 `/work/xui/.local/supervisor-node-recovery-20261020/handoff-next-cycle/{handoff.md,user-request.md,previous-final-delta.json}`；只按资源索引保全，不重读全历史。Reviewer 判断不是新审批，也不代替本 Role 实读 spec/源码。

## 启动、唯一 Git 与必读范围

PM assigned `/work/xui/.worktrees/pm11-normal-reality-relay-2143`；唯一产品分支 `codex/pm11-normal-reality-relay-2143`、[唯一产品PR #2145](https://github.com/wcyws/xui/pull/2145)（精确head及Git终态取原PR），基线 `6f3025b95a0cd70ae99312ed481477c569e64b68`。Worker 由 PM 在 `/work/xui/.worktrees/worker-pm11-normal-reality-relay-2143` 分配 detached checkout，从包含本合同的冻结提交启动，交小步 commits，不另建 branch/PR、不 merge。Worker 只读本 assigned checkout、指定同源固定 Git 对象和原安全交接包，不读其他 Role 的聊天或未提交 diff。

PM 默认 `gpt-6.1-sol/max`：跨域判断已核清，剩余有界整合。Worker 初始 `gpt-6.1-sol/max`：同一 service provenance 必须贯通严格编译/策略、受限安装重建和双端冻结部署，且需完整可运行材料，选择矩阵内的高档用于这一个内聚结果。均 root 自有 `HOME=/root CODEX_HOME=/root/.codex`、never/full。原 ID/request/result 只续不重建。

run-01 保全事故已触发同任务安全交接：原 Worker 在源机根盘 Available=0 后仍准备，解压失败未阻断，finally 在私有 bridge 尚未安装时误达宿主 systemctl，正常 Agent/Core 被停。配置 hash 未变，landing 未触碰；这不是正常基线保全或 Relay checkpoint。原 Worker 已停止新增、自然结束并明确交回控制权，证据取原 assigned `.local/normal-reality-relay/{decision-normal-service-preservation.md,incident-execution-handoff.json}`，PM协调记录取 PM assigned `.local/normal-reality-relay/pm-preservation-incident.md`。唯一同级继任保持 `WORKER-PM11-2144`、原 Issue/checkout/成果与完整目标；配置升为 `gpt-6-astra/medium`，因为已暴露运行前置与隔离生命周期判断失误，且当时可信身份/严格策略/原 owner 的完整结果尚待实证。PM 不因此代写产品。

启动从 assigned `docs/README.md` 唯一链，完整读 USER_REQUIREMENTS、DELIVERY 的适用完整章节及本任务。完整读 PRODUCT；其 Relay、两层计量/离线限制、中心保存与应用、高级 patch、Core/Agent、Node 包状态权威均适用。框架取 ARCHITECTURE 的总体/依赖、单生成来源、Bundle/连续 owner/有限确认/新 service 包成员相关完整正文。字段取 CONFIG_FIELDS C20.1。Git 及正式通信分别取 GITHUB 和 CODEX_ROLE_WORKFLOW 的连接、回执；Worker 不预读治理或接续实验。

按实际接缝读 PM11 README；PM04 current/PM17 生产身份读取；PM05 current/普通内部认证边界；PM06 current、F02 stable identities/F07 patch 完整技术合同及下游编译/修订/策略交接；PM07 current/生产 Push/Task；PM08 current 同源 Apply/恢复；PM09 current、runtime-confirmation 的最短链/输入输出及 online 冻结行为；PM10 current 与 node-traffic-autonomy 完整输入输出/生命周期、c23-f09-matched-policy wire；PM14 current 与 node-recovery 的完整包/切换限制，仅为新成员直接兼容；PM16 current 工作区保存/实际页面机制。已读未变按版本复用，不展开原验收历史。

Function 主体为 C20-F01..F13、C01-F45..F49、C02-F41..F45；直接消费者取授权 rows 与实际调用。catalog 正常解析 CSV，并核同 ID 的 FUNCTION_CONTRACTS 镜像和 API_COMMANDS 五 Relay 端点。源码若反证旧规划边，交 PM 按实际直接边修，不为旧图绕普通 gate。

## 完整行为、输入输出与来源

只支持当前 `vless_raw_reality` 单层独立 link；不新增其他协议/mode、多跳或共享 hop。source 与 landing 是不同的现存 Node，读真实已保存 Draft/Core/API 和所选现存 source inbound IDs。landing advertised address/监听端口、REALITY target/SNI/fingerprint 等是管理员明确连接输入，与 SSH 管理地址分开；普通工程字段组织、方法和安全 DTO 由 Worker 合理选定，实际 wire 交回 PM 同步 API_COMMANDS，不造方便 aliases。当前 flow 仅现有合法空/vision。缺真实配置/记录沿原错误，UI 指回现有配置入口，不造默认 Core/API/用户。

每条 link 产生协议判别的私有 credential（当前 VLESS UUID）和稳定 service/link ID、landing inbound、source outbound/stat identity 关联。REALITY pair/ShortID 直接调现 security.GenerateRealityKeyPair/GenerateRealityShortID，UUID 用原依赖。service 不成为普通 GlobalClient、Binding、B policy 或用户可管理账号；安全 Relay 列表/Task/log 不回显内部认证或 private key。原 typed Draft/编译正常管理边界保持。

Create 在一次 caller-owned WithTx 内 GetTx 两端 Draft、link/目标 Binding 占用，以移植的 copyDraftTx 小 adapter 调原 PatchService/SaveTx，连同 Relay Tx 一起 commit。只新建准确 owned 对象和明确选择的 source inbound DefaultOutboundID；landing managed inbound 显式指向其明确直出 Freedom 对象，调用现 builder/最小 routing。其他对象/顺序/GlobalClient/Binding/A-B/账本/历史/applied 不删不改；不靠全局首出站排序。

Update 固定 source/landing/入口集合与 mode，仅本题地址/端口/REALITY连接字段；稳定内部身份及 owned IDs 不重建。改变的组由原 Patch 保存，两端/link 一事务，Save 不 Push。Delete 沿存活显式引用 blocker：先由用户在现入口明确改选出口并 Save，之后才可删除精确 owned 对象/link；被其他 typed 引用占用给位置，不能暗改直连、清默认、级联普通用户/Binding或清账。返回两端保存/待 Push 的真实 plan，immutable revision/Bundle 保留。

PM11 同库 supplied-tx 内部成员 reader 注入 PM17；同一次冻结读取 link/credential/两端 owned 来源并核一致，不能以 ServiceUUID、UIOnlyFields 或前缀认权。用低层 typed 值/窄接口，避免 relay↔drafts import 环，compiler 不读 DB，Node 不依赖 Controller。落地只接受该 service，不让普通 Binding 混入。原普通认证和统计身份本义保持。

延伸现 typed carrier、CompiledNode 的独立 service maps/member 集合和 strict full policy/Plan，可信认证沿原 BuildNodeIR→builder→CompileNode→revision/Bundle→原 Node owner。full Relay 扩展形状必须明确且严格，service maps 与成员完全配对；保原四/七字段形状及 null/unknown/重复字段拒绝语义，不把 decoder 放宽。内部成员只受 Node A/父入站，不查普通 B、不复制额度。原用户拒绝仍保成员，按原 B/expiry 执行。

raw patch 后验证可信内部认证/REALITY/owned inbound-outbound/所选入口路由；冲突原字段错误，零产物，不静默改 patch。普通非 Relay 高级配置继续原合同。计量只用原 inbound/outbound tag map 累计两端 A；内部 service 的 user counter 不进入普通 client map/snapshot.Clients/B。原入口普通 counter→原 snapshot→F11 正增量水位去重/F12 复用，不给历史/删除普通用户加过滤。

原 RunAgent 唯一 owner、MatchRuntimeSource、F01→Prepare/Install→F05、受控恢复/重建、A/F12 resolver、partial失效/有界恢复全部复用，仅贯通 service 对应结构。A0、入口 B0/expiry、中心离线和重建不放行，不清 counter/source/raw/cycle，不持久化或跨 boot 补收据。

Delete 后 landing 最后一个 service 被移除、完整来源和有效候选整份JSON语义相等且均只剩同一保留的 `xui-api` 管理入站时，正常 Push 必须能实际应用这个无业务状态。F05 只对这一精确配对接受空业务 Plan，沿原 Core binding、boot、实际有效文件及重建事实或同 boot 完整收据核验，只记录当前 Node A 的真实决定；不为不存在的业务 handler 调 F10 或额外重建，不生成 Client/B 结果。空配置、缺管理入站、额外或遗漏业务、候选/来源失配仍在动作前拒绝，非空计划和原 partial/失败语义保持；本题适配限已授权两个 F05 文件与直接同包行为测试，实际删除后的双端 Push 已由 Worker 完整结果及下方 PM 本人运行核实，landing 生效配置与官方 live handler 均只剩管理入站。

只对新成员补两个直接消费者：online 精确识别同次可信 service key 并排除普通 Client 在线列表，其余 unknown 仍 unavailable；完整 Node 包有独立 service 关联，旧 verifier 按当前 RelayLink/credential 核全部 service，不能恢复已删/不兼容成员。原包/恢复/计量算法按已验版本复用，不重验 #2139/证书矩阵。

## 显式部署、Task 与 UI

接受前冻结同一 link/credential 版本及两端保存内容，通过原 CompileFrozen/Revision/BuildMatchedPolicyBundle 形成两端 prepared plan；接受后不重读新 Draft 代替本次授权。PM07 只暴露既有 prepared 执行主体的窄 seam，保持 Prepare/Upload/Apply/Finalize、原 TaskRunner/唯一 Dispatcher/shared SSH。

C02-F45 保 Task[] 目标和公共九字段。原 serial handler 可串行调用原 prepared executor/TaskRunner，不能等待同一个 Dispatcher 后面的子 Task。landing 本次 applied、对应 revision/Core/限制确认和持久结果全成功才执行 source。landing failed/partial/unknown 时 source 零执行且状态明确；landing applied/source failed 保双方事实，不自动回滚或重试。丢回执只用原一次有限 confirmation，真实失败不被读覆盖；重开只分类旧 Task，不重建执行授权。

UI 在现 XrayPage 附属 RelayPanel 选择 source 保存入口与 landing、正常 Create/Update/Delete/重读、安全关联、分别保存与显式部署结果；未 Save 的 local 编辑不是本次来源。复用原真实 REST client、Task query/details，显示两端的待应用、实际结果/unknown。mock/unavailable client 仅满足接口并返回 unavailable，不造新成功数据。沿现 source/Node/目标/pending 机制隔离迟到，mutation 互斥到实际 settle。

## 复用来源与必要差异

五旧 PR/head 均于本次 fresh 核为原值：#237 e1d3fc27222b2efe4dc3c274f40ce097821a3e03；#239 0578389058efd727e61424472136c5252f510708；#241 f5aab506b664e1cff0ced56d4e8212d36d2d3a7c；#243 2b94534ec31a3ba218c89d03138c4483ef3922fc；累计 #245 2ecf0822ce0cecc8659f0f7aad95c5722b8fe7c0。作者 wcyws。直接从累计 Git 对象移植 relay/{doc,types}.go、store/relay/repository.go、migrations/controller/relay/migrations.go 及适用测试，保来源作者；不 merge 旧基线、不重写 CRUD。必要差异是 supplied-tx 变体、当前同库生产注册及新前向 migration；旧3007已被占，3014于冻结前 fresh 核为空，使用前再查。旧 refs/PR/Issue 不关不删。

固定 X-Panel 2448d1bcbe2056e3014a6fef38ad095755fd1dd2 / GPL-3.0：实际读 web/html/xray.html 出站CRUD/排序/Save/restart、outbound model/REALITY、controller→xray_setting.SaveXraySetting→template持久及 xray.GetXrayConfig/RestartXray、reset=true 流量→outbound.AddTraffic。它证明单面板本地配置/进程/计量，未证明双 Node 编排。其 serializer、首项重排、reset计量、完整配置日志和本地restart不适配本题；不复制外部产品源码，直接调用现 XUI provider。原取回文件在交接包 reviewer-xpanel-*，只读相关方法。

官方 Xray v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c / MPL-2.0：使用原官方 binary 和已交 adapters，实读 infra/conf/{vless,transport_internet,transport_security}.go、app/router/router.go、proxyman inbound/outbound 及 dispatcher/stats command 对应方法。RAW/tcp映射、REALITY两侧、显式路由、tag/user计数及 reset=false 行为由这些源码确定。不 fork Core、不写第二 renderer/Stats/Apply/账本。实际新增和采用差异在 Worker 交包列到文件。

## 精确允许路径、文档与单写者

Supervisor 一次性 grant 为 `/work/xui/.local/supervisor-relay-20261020/pm-allowlist.json`：产品 `grant.code` 全部必要路径、直接同包行为测试/fixture 和本题 RelayPanel 局部组件由 Worker 单写；不是要求每文件都改。永久 ownership 不变。未列直接依赖附实际定义/调用位置、不能在已列路径解决的理由和最小增补交 PM，由 PM 沿原链处理；不自行扩权、不把技术反证虚称产品待决。

PM 单写 `grant.documentation` 全部 current/catalog、精确 primary/direct rows/列及真实直接边；Worker 不写 README/current/catalog，也暂不写本 task，先在自己 `.local/normal-reality-relay/` 交可引用材料与文档差量，PM整理。若需 Worker 填任务证据，必须 PM 明确交出单写时段。生产代码先小步 commit；PM在唯一产品分支集成这些 commits 与当前文档，Worker继续其 detached 提交，不拉入未验产品或另造PR。

原 grant revision3 已由 Supervisor补齐正常 Validate 的直接依赖：`internal/controller/drafts/validate.go` 只转发同一 typed supplied-tx service reader，保原三参 caller/短事务/只读；完整适用技术正文取 [F05 冻结合同与当前实现](../../PM17/workers/c10-f05-validate-draft.md#冻结合同)，不恢复其旧派遣/路径。C10-F05 五字段及 C00-F03 四字段 override、API 来源叙述/真实 reader 直边只取原 grant。此为同题遗漏补齐，Worker产品/PM文档单写不变，HTTP/业务行为和证明范围不扩张。

原件/日志只入本题 `.local/normal-reality-relay/`，不进 Git。Worker 随交 committed 参数化材料仅 `tools/relay-proof/{README.md,proof.py}`，不建设长期实验框架。原已适用 proof/process/provider 脚本可直接调用/最小移植，保出处，不修改旧矩阵。

## 运行资源及保全

两机 `10.1.2.22` 与 `154.36.144.141` 仅本题隔离目录、独立端口、Agent/Core/DB/实例；不得重启/替换正常服务或碰用户443/DNS/私钥/ACME/counter-source。Worker计划目录 `/var/tmp/xui-normal-reality-relay/pm11-2143/worker/`，测试管理/代理/API端口选空闲324xx并先登记；PM不同输入亲验使用空闲325xx、全新PM命名run及私有namespace；优先原计划 `/pm/`，其anchor不存在且source ordinary available=0时，串行复用本题已存在且已授权的 `/worker/` anchor，全新PM run不与旧run共用DB/进程。端口域由现有明确owner确定，Worker仍只324xx、PM只325xx；不新增宿主root目录、保留空间操作、路径fallback或正常服务权。实际启动前在原本地资源记录登记准确目录、端口、目标、唯一执行者和正常服务保全基线；隔离方式复用现证据材料，可使用真实 Core/Agent 与明确标识的 service bridge，不冒宿主systemd验收。不能因 canonical 路径/Push inbox而写入正常实例。

远端运行时段由 PM 在本题 `.local/normal-reality-relay/resource-ownership.json` 登记唯一执行者，仅限上述必要范围。Worker 与 PM 运行串行，Worker实际排空并交回后 PM 才运行；代码/文档仍各自单写。连接凭据从原文档受限入口最小使用，不输出、不复制到报告，Supervisor不提供或收集secret。若隔离不成立只停相应实机动作，准备/代码继续并具体报告。

隔离材料沿同任务已提交 `fdcb48c54a646d03b60feac979892873cbe4c958` 及原私有 binary tmpfs 方法修正：前置失败即停止、精确私有 bridge/挂载确认、namespace/executable/pidfd 配对、动态原件逐件取回并核可读后才关 keeper。PM 已亲核14项本地失败/retention反证，并在完整双端运行中核实际目标容量与正常服务保全；所有运行只在已存在且授权的 anchor 内使用新私有run，没有在已满根盘铺设新binary。事故原档与失败传输文件保留位置及已消耗恢复权限取下段。

上述事故恢复已按 Supervisor v4/v5 执行并经 v6 核定：PM逐件保全原字节后，仅移除 run-01 的失败 `bin/xnode` 与 `bin/xnode.gz`，其本地唯一原件及远端真实处置取 PM assigned `.local/normal-reality-relay/source-recovery/failed-transfer-originals/retention.json`，其余 run-01 原档保持。PM只显式启动原 Agent 一次，由原 owner 恢复受限 Core；原 revision/source/config/unit/policy、全部9项 traffic meta 和12个 scope 累计/cycle、实际成员/限制及管理健康已核，结果取同目录 `recovery-result.json`。不跨 boot 的原确认仍 false，不造新 Apply。一次性恢复/两文件权限已消耗，正常服务回到原保全边界。ordinary available仍0，约40MB root free只证明此次有界正常恢复，不能当 Relay上传、DB或打包空间；修正后的全私有tmpfs/namespace和精确pidfd/原件保全材料已由PM审查，真实输入预算及每阶段目标statvfs/MemAvailable前置保持；原 pm11-isolated-runtime-slot-02 为 Worker 的历史隔离时段；Worker 完整 run10 排空后已以消息2057及 worker-slot-handback.json 显式交回整个slot。此后仅 PM 登记并执行本人325xx/全新私有run，Worker无远端权；PM完整亲验后该run的两端namespace、进程与端口均已排空，当前执行权及原件owner只取PM原resource-ownership.json。单次run排空与整段执行权交回各自取证。

Docker如确需，10.1.2.3所有写仅 `/volume2/docker/test/`（daemon/cache/temp也在内），保原daemon/image-input；默认本题无须重跑Docker部署矩阵。旧318/166/613、Controller/Node/证书两树/ref和静态原件只取原handoff及execution-release索引保全，不重hash/复制/打包/清理。2139/证书/旧协议矩阵按未变已验版本复用，原systemd/CA/旧失败/源码封存限制原样保留。

## 首次集成、最小材料与 PM 独立亲验

第一个 checkpoint 先贯通最不确定生产 seam：同DB可信service投影→final maps/raw保护→strict full policy→原owner受限首次安装/重建/F05→A采集且无service client/B。一次能说明此链的真实集成后报告 PM，继续普通工作，不等批准；不要先堆无消费者仓储或UI。

Worker交一个参数化正常Controller/UI/REST及双Node证明入口，点名实际输入、官方Core版本、正常管理基础、独立DB/API/Core绑定、两端A模式、普通入口身份、advertised endpoint/REALITY target/SNI、可区别出口/marker和真实Task/revision/applied/boot关系。不得 SQL 种service/Client/policy/running冒生产流程，不只写PASS/比JSON。

最小证据：

1. 正常Create/维护/同DB-key新Controller-browser回读及两端精确保存，普通身份/Binding/历史保持；一次真实SQL后段失败零partial。原编译完整JSON/maps/路由和私有/普通身份分离。
2. 显式两端Push/真实代理到可区别landing出口/marker；两个真实独立Agent/Core/NodeDB，普通身份不能认证service入口。两端A各自mode增加，B增量只原入口贡献，landing无伪client/B；同份贡献重读零重复入账。
3. 逐端A0、入口B0/expiry在真实新连接拒绝；中心离线保持最近限制，Agent/Core受控重建仍拒绝且source/counter/raw/旧账保持。只证明当前链，不重跑旧协议/证书矩阵或承诺杀尽存量连接。
4. landing未applied时source零执行，landing已applied/source失败保双事实；审单Dispatcher无自等待。new-service online与完整包成员公共入口兼容，已删除/不兼容不能被包复活，无旧恢复重新验收。

PM派前保留不同输入/预封marker，亲审全部材料的输入/断言和生产provider，使用不同NodeIDs/端口/普通身份或预封marker，在独立实例亲跑：正常Save→同DB-key重开→双端Push/真实代理→B仅入口/A双端→一个当前限制下重建反证及landing失败source零执行。PM可调用Worker材料，不以Worker PASS代验收，不另写长期PM框架。

相关源码/兼容测试及正常Web production build足够后收口，不扩大全库矩阵。完整用户链、PM不同输入亲验、同PR current/catalog闭合、产品merge、Worker accepted/归档请求及资源交清后PM才delivered。Worker完成自己完整实现/材料及执行权交回后正常delivered/final，PM继续独立验收。实际阻塞用原消息箱blocked/decision保具体对象、解除条件、接续人；不靠final代登记。

## PM 本人独立亲验与证据入口

PM 审完整源、原 provider/输入断言和 Worker run10 原件后，以派前不同 alias/普通身份/统计身份/UUID/配额/流量及325xx，在本人新 DB/key/browser 和两台独立 Agent/Core/NodeDB 运行 `tools/relay-proof/proof.py`。`pm-spruce-2143-02` 全序列 exit0；同库原子回滚及重开、landing A0首次安装、真实先landing applied再source、可区别出口marker、A/B/去重、在线service排除、A0/B0/expiry/中心离线、两方向真实Core失败、四份新成员完整包及旧/删除拒绝、当前B0受限重建和维护删除均已实核。受限重建两个实际首启动配置均无允许用户，五个scope当前counter、policy/A元信息和四份旧source原字节保持；最终两端普通Push requested=running/applied，landing官方handler仅 `xui-api`。

PM初轮 `pm-spruce-2143-01` 的 Microsoft target/SNI 握手失败未算成功，原件与完整排空记录保留，未声称确切外部或上游原因。原派前seal的SHA256 `8e7b24b0de4ba0f71fed9df3c159b448e661ddbd5a54e1756feef4bc9fb16b80` 未改；下一派生只调整target/SNI为明确Cloudflare值及新run/marker后缀，保本人其余独立输入和原六项断言。实际成功输入SHA256为 `cce2f4c835638e312f88de0d544dc44e3f636344bf9a26eb7bcc8d8a8642e440`，不冒零修订首次成功。

PM assigned `.local/normal-reality-relay/PM-independent-full-review.json` 汇合本人实际进程/输入/二进制来源、关键原始Task/计量/在线/重建/包/维护及保全结果；原始文件在 `pm-spruce-2143-02/`。PM另逐件核全部 source81项/3SQLite、landing57项/1SQLite的hash/模式/可读性，两个namespace与本题本地/远端实例端口归零，正常Agent/Core PID、active/config前后相同。旧原件中的交权固定Worker文字原样保留，并由current唯一PM owner记录澄清；材料现按输入owner生成正确文字，产品/runtime无变。

相关Go/strict/routing/repository/migrations与正常Web production build、F05公开RED→GREEN及14项隔离失败材料按已验版复用；原两个Node完整test package的既有import cycle仍属setup失败，未记GREEN，也未为本题扩修旧矩阵。完整源码/current的fixed-head review、合并/main与Worker accepted/归档及保留资源责任在原 [#2143](https://github.com/wcyws/xui/issues/2143)、[#2144](https://github.com/wcyws/xui/issues/2144)、[PR2145](https://github.com/wcyws/xui/pull/2145)及消息箱记录实际终态，不预写未来收口。
