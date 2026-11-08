# XUI 阶段与跨领域交付链

本页保存阶段规划和产品能力分工，按调度或集成问题读取，不是每次启动必读。
当前职责、模型、并发和生命周期返回 [DELIVERY](DELIVERY.md)；实际进度使用 [STATUS](STATUS.md) 并核 fresh 事实。

### Repository Intake

Reviewer 查看真实仓库、工具链和现有代码，核对 Git 基线，确认代码目录和 Wave 1 起步方式。基线缺失时先报告；只有明确授权文档集成及允许路径后才落盘。Reviewer 不代写领域实现。

### Wave 1 — 基础骨架

- PM00：Controller 启动、SQLite core、Task、HTTP common。
- PM01：Node install/agent/UDS/state core。
- PM05：Xray Neutral IR、Inbound、Outbound 和基础校验。
- PM16：历史 Wave 1 仅建立 React/Vite 壳、路由和 API client 边界；production mock 已移除。测试 fixture
  只能用于验证，不得进入生产 read path 或冒充真实状态。

推荐顺序：PM00先明确 Go module、result/error/task 的最小形态；PM01、PM05 可并行。PM16 的前端壳独立进行，不等待后端 API。

### Wave 2 — 配置与节点执行主链

- PM02：Node/Credential。
- PM03：SSH/SFTP/Bootstrap。
- PM04：Client/Binding。
- PM17：Draft/Revision/Workspace。
- PM06：Transport/Security/Compiler。
- PM08：Node Core runtime/Bundle Apply（单运行配置）。

关键协作：

- PM02 与 PM03 对齐 `AuthMaterial` 和 SSH executor 接口；
- PM05/PM06 提供 IR 和编译结果，PM17 做 Draft 预览，PM08 消费部署产物；
- PM01 提供 Node command 注册方式，各 Node 领域实现自己的 handler。
- PM07 在 PM08 开始 Bundle Apply 前提前落盘最小 `internal/contracts/bundle` contract；PM08 评审 Node Apply 语义并消费该 contract，不能自行维护第二份 Bundle 类型。PM07 的 Controller deployment 实现仍留在 Wave 3。

### Wave 3 — 部署、状态和核心 UI

- PM07：Controller deployment 和中心 Push 编排。
- PM09：Telemetry/Event/Dashboard read model。
- PM10：Traffic/Quota/Node autonomy。
- PM16 里程碑 A：SPA shell、Dashboard、Node、Xray 配置页面。

UI 的开发预览/测试可以使用隔离 fixture，但 production 必须消费真实 API；provider 暂缺或状态未就绪时
如实显示 unavailable，不得使用 mock/fake 状态填充。

### Wave 4 — 扩展核心能力

- PM11：Encrypted Relay。
- PM12：Domain/Cloudflare/Certificate。
- PM13：System Operations。
- PM15：Template/Copy/Static Export。
- PM16 里程碑 B：Client、Template、Export UI。

### Wave 5 — 恢复与运维界面

- PM14：正常Controller备份恢复[#2133](../pm/PM14/workers/controller-recovery.md)与正常Node完整自治恢复[#2139](../pm/PM14/workers/node-recovery.md)按已验版本复用。当前[#2184 DD](../pm/PM14/workers/dd-reinstall.md)已接正常System、完整冻结包、一次安装/最终系统、可信管理与同Node恢复；PM独立正常组合证明已具备，v0.1.6同六资产已正式发行，原PR/Worker/Issue与资源闭环由该任务统一负责，不将子步骤PASS冒完整交付。
- PM16 里程碑 C：Deployment、Statistics、Certificate、System、DD UI。

### Program Integration

Reviewer复核产品主链：

1. Node 添加和 Bootstrap；
2. Client + Draft + Xray 编译；
3. 中心保存配置并 Push，节点原子应用单套运行配置；
4. Controller 离线时 Node 继续服务并执行本地节点限制及最近下发的用户限制；恢复后补账、汇总跨节点用户用量并同步限制，接受可能超额；证书按已下发策略自治；
5. Relay、Template、Export、System、DD/Restore；
6. UI 能看到最终 JSON、Diff、Task 阶段、日志和状态。正常Tasks原九字段与持久TaskLog/SSE/显式回放、同DB-key重开已交；System固定apt索引刷新、准确内核安装、GRUB默认、显式reboot、明确upgrade/dist-upgrade、单次用户shell命令与有限网络调优的原正常SPA→202Task/单Dispatcher→共享认证SSH→原Tasks真实结果/不重放亲验分别取[Task](../pm/PM00/workers/task-feedback.md#pm独立验收)、[apt](../pm/PM13/workers/apt-update.md#pm独立验收与交付)、[kernel-install](../pm/PM13/workers/kernel-install.md#pm-独立验收与收口)、[kernel-default](../pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收)、[reboot](../pm/PM13/workers/node-reboot.md)、[upgrade](../pm/PM13/workers/system-upgrade.md)、[command](../pm/PM13/workers/custom-command.md)与[network-tuning](../pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验)。#2046明确服务stop/包remove沿同原链补prepare/snapshot最终确认、actual V3 dpkg前核全部实际删除范围和before/after_stop/after，独立亲验与收口取[唯一task](../pm/PM13/workers/provider-cleanup.md)，Worker已交回且PM本人预先不同输入正常生产亲验通过；真实completed/partial100/unknown-null、同库重开不重放及保全/退出按唯一task记录。八POST真实settle互斥/来源隔离保持；202只接受，安装/default不等于运行，reboot须真实新boot完整info，升级不冒所有最新，调优持久输入不保证加速/全连接或重启后，stop不disable/remove保conffile且包自有unit消失按实际解释，partial/unknown不重试/回滚。其它领域输出/旧rich历史、模板与独立Node IPC仍后继，OS/命令结果不推Core/config/limit ready。

这是一轮全局复核，不扩张为独立治理工程。

## 关键纵向链路

| 用户能力 | 主要 PM 链路 | 边界说明 |
|---|---|---|
| 添加、维护并接管 Node | PM16 UI → PM02 Node/Credential → PM03 SSH/Bootstrap → PM01 Node Platform → PM09 Snapshot；同ID认证来源/映射 → PM00 C00-F08 → PM03 shared CloseConnection | Node 不主动回连；Bootstrap 完成后通过 SSH/IPC 读取状态。[#2001已有Node维护](../pm/PM16/workers/node-edit.md#pm-独立验收与交付)已接正常四字段编辑→原PATCH→真实列表/管理目标→同DB-key新Controller/browser控件回读，PM不同literal/freshDB-key亲验及完整15表/schema保全通过；只变化字段，原trust/pool与独立Draft/身份/A-B保持。编辑与同目标管理互斥，连接变化旧前提失效/旧Task保原关联；[#2003同ID认证失效](../pm/PM02/workers/credential-invalidation.md)以提交后精确Node映射/同步绑定复用原Close和generation，后续正常consumer读新认证。name-only/保存失败不失效，已提交映射/close失败保saved view与安全cause；[#2005凭据编辑](../pm/PM16/workers/credential-edit.md#pm-独立验收与交付)已接通 C29-F02→原 C02-F74，同 ID 安全四字段/变化 name-type/可选原 UTF-8 替换/真实 list、新 Controller-browser 控件和显式新认证亲验通过；PM不同新literal/freshDB-key正常生产链、真SQLite失败恢复及完整15非空表/schema保持已核；相关管理局部互斥，认证成功或可能提交 unknown 清旧前提，name-only/明确失败保输入，旧 Task 保原关联。新 SSHTest 主动 Close 只证认证消费，复用 #2003 原完整失效证明；保存不自动SSH/confirm/bootstrap/Compile/Push，旧1817/2001证明保持各自边界；[#2007无引用凭据单删](../pm/PM16/workers/credential-delete.md#pm-独立验收与交付)已接通原bodyless exact-ID DELETE/SQLite RESTRICT，同ID报告与本页创建-NodeEdit-Clone真实safe selector刷新。取消零写，引用拒绝保原HTTP500 INTERNAL_ERROR/generic，SQL AFTER DELETE abort零partial与原确认恢复、同key新Controller-browser/15非空表完整schema已由Worker完整随交及PM本人不同预先新输入亲验通过，25结果/16完整snapshot只三个目标credential行消失，八组focused/TS/normalbuild与typed信任/幸存Clone确认回执保全通过；局部删除/相关Save互斥到实际settle，原管理输入/Task关联/A-history保持，无自动解绑/删Node/级联/新pool失效/远端动作；[#2009未使用Node删除](../pm/PM02/workers/unused-node-delete.md#pm-独立验收与收口)已接通新bodyless exactID/同DB原tx当前十来源（原八表加node_observations/node_traffic_history）任意行无才删一Node、409占用/404缺失/SQL原500。PM不同派工前literal/freshDB-key正常SPA/HTTP/SQLite独立亲验40结果/19完整快照/15非空表全行列BLOB/schema通过：真实误建/Cancel/单删、emptyDraft-zeroA占用、AFTER DELETE非FK先写后ABORT零partial原confirm恢复、同key新Controller-browser幸存控件回读；12normal命令exit0，五Go/七Web按未变代码复用。原genericDelete/schema不改，页面真实settle局部互斥/迟到隔离、幸存Clone确认回执/原Task-Node/独立history保持，无级联/远端卸载 |
| 编辑并部署 Xray | PM16 UI → PM17 Draft/Revision → PM05 IR → PM06 Compiler → PM07 Controller Deployment → PM03 SSH → PM08 Node Apply | Web 不拼 JSON；Compiler 不连 SSH；PM07 落盘共享 Bundle contract，PM08 评审并消费；中心持久保存配置并 Push；Node 只有一套运行配置，负责原子应用。[#1999六普通出站本地删除](../pm/PM16/workers/outbound-delete-form.md#pm-独立验收与交付)已接当前同Node明确单对象/最终确认、typed存活引用精确ID-tag阻止且定位、lossless幸存配置/顺序/三文本保全→原Save/同DB-key新Controller-browser/完整Compile。复用shared/no-op/两guard，未Save读旧，不清引用/补Freedom，隐式default可能变化；C13-F03仍未接Go服务，无新API/调用边。local/typed/renderer/运行分列，原polling/全15表schema含snapshot保持；PM独立不同新literal/freshDB-key正常embeddedSPA取消/四引用阻止/六单删/原Save/新Controller-browser原控件及完整12Compile亲验通过，无Core网络/Push运行声明 |
| 流量、配额和到期自治 | PM10 Policy/Counter/Quota/Enforcement → PM07 Bundle contract/Deployment → PM08 Apply/Xray runtime → PM09 Snapshot/Dashboard → PM16 UI | 节点额度独立，耗尽禁用本节点全部用户；用户额度跨节点累计；Node 执行本地及最近下发限制，中心恢复连接后补账汇总并同步限制；离线继续服务并接受可能超额；#2011原30秒采集后独立保存同库最近完整观察，正常Nodes只读详情；[#2048 fixed](../pm/PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)已接正常UI明确输入/原A同步、唯一owner离线latest准确cycle与进度短事务及当前A/最近B/expiry实际施限，独立周期历史段同库raw/GET与正常binary新browser已PM亲验；[#2050 B fixed](../pm/PM10/workers/client-b-auto-cycle.md#pm独立验收与产品收口)接明确 B 计划、正常 Controller 独立 latest 短事务、原 F12/Node 当前限制与纯读有限关联结果，PM 预选不同输入正常生产/同 DB-key 重开亲验通过；[#2160 UTC 日历](../pm/PM10/workers/calendar-auto-cycle.md#完整行为合同)已交 fixed/daily/weekly/monthly，原两 owner/latest 短事务/当前限制与历史结果保持；[#2168](../pm/PM10/workers/client-sync-readback.md#pm-独立验收与产品收口)已接普通F12同库有限尝试→纯GET→正常Clients，PM不同预封输入/新DB-key真实Node及同key新normalPID独立亲验通过，历史commit/执行/确认不推当前执行或ready |
| 管理健康与逐入口代理检查 | PM01真实HealthService → PM09独立snapshot/持久writer/全Node卡；PM15原applied/native → Controller固定客户端 → 所选Node入口 → HTTPS204 → PM16只读结果/手动Task | 每待监测入口明确现有用户、正常计量、10分钟错开；管理30秒/summary90秒与代理12分钟freshness分开。完整合同与PM独立证明见[PM09 #2056](../pm/PM09/workers/node-health-probe.md)，最近system/Xray资源由[PM16 #2061](../pm/PM16/workers/dashboard-node-resources.md)经既有详情GET独立呈现，[#2063](../pm/PM16/workers/dashboard-node-traffic.md)复用同份traffic四scope并纯读中心当前A；历史cycle与当前quota不相减推余额/施限。Node计量接收历史由[#2065](../pm/PM09/workers/node-traffic-history.md)接独立Statistics真实范围点表/续读；[#2067系统/Xray范围历史](../pm/PM09/workers/node-resource-history.md)复用同份持久raw/原校验与安全投影接正常Statistics独立资源面板，真实接收时间离散点、精确详情/零未知错和固定上界续读保持；[#2069三类scope历史](../pm/PM09/workers/node-scope-history.md)沿同份raw/QueryTraffic接C28-F03附属范围GET与独立Statistics原ID发现/选择、精确行和真实续页，缺行不补零；[#2071中央B入账范围](../pm/PM10/workers/client-b-history.md)从原F11同tx正新增→PM10范围provider→C28-F03安全GET→独立Statistics，历史ID发现/单Client跨Node精确B和真实续页保小计边界，不从raw回填或冒当前cycle/执行；[#2073总览](../pm/PM16/workers/client-b-overview.md)复用相同已加载事件提供全体/按原ClientID/按来源NodeID的双向BigInt合计，保原明细/历史身份/后页新组；有cursor或失败仅小计，耗尽限本范围本次上界内全部已记录入账，重读清组取新上界。来源Node贡献非Node A/接口/发生期，无新backend/writer/API；[#2077每Node在线身份历史](../pm/PM09/workers/node-online-history.md)复用原raw与resource-history第三resource接原Statistics，原ID/数量/三时间、可信空和缺错、真实续页/同库重开保持，不推连续在线/时长；[#2079跨Node最近保存身份总览](../pm/PM16/workers/dashboard-online-overview.md)在原各卡同次GET集合上直接取原ID并集，保逐ID全部来源Node及各观察/接收/同次读取时间与覆盖，沿原30秒/局部重读无新增请求；全部成功才完整/全部成功空才0，缺错/部分不冒全体；自然人数/精确连接、完整reset轨迹、当前全局执行及缺专属来源的F07连接/traffic仍后继 |
| 域名和证书 | PM16 UI → PM12 Controller policy/Cloudflare → PM03 transport → PM12 Node ACME → PM08 Xray reload → PM09 status | 首次策略由中心 Push，续签由 Node 自治 |
| System apt索引刷新、准确内核安装、GRUB默认、显式Node重启、明确模式包升级、单次用户命令、有限网络调优与明确服务/包清理 | 原System C29-F13 → 各既有HTTP adapter：C02-F01/C25-F02固定apt，C02-F51/C25-F05安装，C02-F01附属default GET/POST→C25-F06，C02-F52→C25-F07 reboot，C02-F49→C25-F03 upgrade，C02-F53→C25-F11 command，C02-F01→C25-F08 tuning，C02-F01附属services/remove GET/POST→C25-F09 cleanup → PM00原Task/单Dispatcher → PM03共享认证Run/RunStream → 原Task GET/events/Tasks与显式System GET | 原七能力亲验按上方唯一task/版本复用：真实命令exit/观察/partial/unknown与同DB-key新Controller-browser不重放、必要完整中心及远端保全分别已核。#2046先准备完整实际服务/包状态/传播/APT动作与snapshot最终确认，额外删除或活动stop目标blocked不自动加入；Task reprepare/持久before后一次stop，after_stop证明真实停止且启用保持才remove，actual V3 hook在dpkg前核全部批准REMOVE；after依真实包拥有unit/removed/文件消失解释not-found/null/缓存，conffile保持。Worker固定实现已交回且PM预先不同Cedar/Heron/Cormorant输入、新normalbinary/DB-key正常生产亲验completed、prerm100 partial和SIGKILL unknown/null通过；SQL-GET-SSE完整字段/Tasks payload-log、同库重开新旧kind不重放、17表及远端保全/资源退出亦本人核通过，实际命令和证明限制只取[清理task](../pm/PM13/workers/provider-cleanup.md#worker交付与pm独立亲验)。八POST共享pending到实际settle，source/Node ABA/list/Refresh/所有输入改回/重新prepare/Cancel/unmount及互相review隔离迟到，Cancel零POST/Confirm一次202。stop不disable、remove不purge/autoremove，不自动reboot/重试/回滚或承诺任意标准scripts无副作用/永久停止；非0保partial，缺退出/观察unknown。安装/default不等于运行；不同boot与同boot完整info才rebooted；upgrade只证本次包变化，tuning只证运行/持久输入，不推加速/重启后/全连接或Core ready。C25-F10 参数化受控模板、其它运维写操作、独立 Node IPC 和其它领域输出仍后继 |
| System 自存快捷命令 | C29-F13 中心库 → C02-F01 四条 CRUD → 原 SQLite/Transactor。显式 Load → 原 `onCommand` → 编辑和明确 Node 确认 → C02-F53/C25-F11 → 原 Task、认证 SSH 和 Tasks | PM 用预封 Maple 和新 build/DB-key/browser 独立亲验保存、更新、同库重开、同值载入失效、编辑后 Cancel 零提交、一次真实执行与同库回看、精确删除。 [#2235 亲验](../pm/PM13/workers/command-presets.md#pm-独立亲验结果) |
| Controller正常备份恢复 | System独立Controller区 → C27包/纯预检/原Task → DB-owning root排空/保原件/安装/重开/重建 → 整轮纯F11 → 原周期/F12 → 正常准入 | [#2133](../pm/PM14/workers/controller-recovery.md)正常UI/原Task/活动holder/补账-R1/拒绝与失败保全/Linux-Docker已独立亲验；原key和目标config/TLS外部输入，R1-A备份中心策略/周期为权威，Node现配置/累计/source/A/ACME保留，partial/unknown与安装事实分开 |
| DD/重装和Node恢复 | PM16 UI → PM14 Backup/DD plan → PM03 SSH/reconnect → PM01 Bootstrap foundation → PM08/PM12/PM10 恢复运行状态 | #2139恢复已验复用；#2184同Task全链和PM独立正常组合已核，显式DD/resume、unknown不重放与原权威保持；v0.1.6同六资产已正式发行，合并/生命周期事实取唯一DD合同及原Issue，不扩Controller恢复权限 |
| Template/Copy/Export | PM16 UI → PM15 Template/Export → PM04 Client（入站）/PM17 Draft → PM05/PM06 config semantics | [#1962入站](../pm/PM15/workers/cross-node-inbound-copy.md)保原完整typed/独立Binding同事务与身份路由；[#1965六类原出站](../pm/PM15/workers/cross-node-outbound-copy.md)与[#2117普通VLESS四matching保存源完整Copy](../pm/PM15/workers/cross-node-vless-outbound-copy.md)共用原一次Tx/Patch-Save及原target控件独立Save/新PID-profile/full12 Compile显式ID路由；ordinary id/level/download独立、三目标ID/两精确tag、optional下载wire及inactive/dangling保留，保source local/旧target/全库独立状态。#2117已由PM派前不同完整literal/newDB-key首次正常生产亲验通过、预期零修订，精确收口取本任务；#1965旧六证明不改写。出站不写身份Binding/账本，不补Freedom/自动route或保证implicit default；旧模板pure未传下载覆写保原值，单出站模板#2117的six gate是历史时点；当前[#2119](../pm/PM15/workers/vless-outbound-templates.md)完整普通CRUD/current/三引用原单Tx实例化及source Save不追随/Update-Delete旧实例保全已接通，PM不同预封literal/新DB-key首次正常生产、原控件Save/同库新PID-profile六实例回读/10次full12/显式IDroute和46schema/22表49行7BLOB保全已通过，原30文件/source/seal零修订；精确收口取原任务/Issue。[#2121普通整份复用](../pm/PM15/workers/vless-node-reuse.md)已沿共享nodeProtocols接通ordinary四matching资格，整份node CRUD/current/两原target分支/新NodeClone与正常Templates-Nodes→原Save/同DB-key新PID-profile/full12消费同一结果；完整四组/内部ID-tag引用只APIAddress覆写，替换保目标A、Clone仅源quota-mode不带fixed/recent计划。Clone REST仅本policy校验对齐实际四键/reset_policy严格null，原三事务/HTTP/页面/root/schema/生成链保持。PM以派前不同完整Document/full12和本人新DB-key首次正常生产独立亲验通过，三目标Save/新PID-profile实际控件及15次full12、全当前schema表行BLOB保全与二十二文件原seal保持，精确证据/生命周期取该任务；internalRelay/defaultFreedom集合缺口保留，#2119及1993/1995/1997原亲验仅属各自版本。[#1978两P0 raw静态导出](../pm/PM15/workers/static-links.md)已接通同库来源/当前限制、Clients预览与同Blob真实客户端消费；applied保历史认证、saved标未应用、unknown不造执行。[#1980](../pm/PM15/workers/vless-transport-links.md)在同条导出链补 VLESS WS/gRPC/XHTTP final 参数子集及同Blob固定原v2rayN/Xray三marker；extra/TrimEx/本地调优按该任务。[#1982](../pm/PM15/workers/subscription-file-import.md)已接同条链raw/Base64、F05包原F04完整列表/同次Blob→原AddBatchServers/真实持久两Profile/导入VLESS原生成链及代表marker，PM独立新fixture实际退出0已核；source/身份/限制及原 consumer/CA/隔离边界保持。[#1984](../pm/PM15/workers/xray-client-json.md)已交同链单连接native文件：显式local端口、F06调原F04一次、同次完整预览/原Blob直接固定Xray分别VLESS/HY2 marker，PM独立新p2及原runner退出0已核；native leaf pin与旧URI CA边界分开。[#1986集合/ZIP](../pm/PM15/workers/all-clients-export.md)已接通逐Client原F09一次/完整原结果与同次ZIP Blob，任一selected blocked/unsupported整包null、内层三格式原字节与信任边界保持；PM独立新p2正常Clients两真实不同认证Client/标准解出原native直接固定Xray两marker、hash不变/exit0已核。[#1988六类单outbound模板](../pm/PM15/workers/outbound-templates.md)已接CRUD/独立当前版本快照/同tx显式实例化/正常Templates与原Save/新Controller-browser重开Compile，PM15独立新p2亲验及15表其他非零状态保持退出0；模板更新/删除不改旧实例、原3006 SQL身份保持。[#1990两P0入站模板](../pm/PM15/workers/inbound-templates.md)已接同一原模板payload/API/页面新增inbound配置定义/当前版本，同tx只读全部target Binding避ID、C12-F01完整深副本后仅原Patch追加Inbounds，用户原Save/Clients关联已有GlobalClient/新Controller-browser Compile真实身份路由；实现与PM独立新p2、48阶段15表/schema及真实SQL失败亲验已通过，原outbound carrier-wire/3006 SQL保持。[#1993整份node模板](../pm/PM15/workers/node-templates.md)已接通并由PM全新p2亲验38阶段：独立整个保存Document/当前版本→已有未配置无applied且全Binding空target→仅明确APIAddress/原四组Patch-SaveTx→用户原Save/Clients关联/同DB-key新Controller-browser身份Compile，完整15表/schema含非零snapshot与真实SQL500零data/原cause/零partial及相关Go/REST-page/TS/正常build已通过。[#1995新NodeClone](../pm/PM15/workers/node-clone.md)已接通同一保存生成链的正常Nodes→F16→F05一次caller tx读源/新Node/F21空target/F03显式Version2-SaveTx/可选源A；两P0/六outbound/inactiveVLESS及完整引用保值，只明确APIAddress，0/missing分开，不继承身份/成员/B/信任/envelope/Task/资源。用户原Save/Clients关联/同DB-key新Controller-browser Compile，后段真SQL故障全15表schema零partial/显式retry，PM独立fresh DB-key 26阶段/31子命令和九Go包无skip、REST-page/TS/normalbuild通过，polling保持且snapshot全含。[#1997已有配置显式整份替换](../pm/PM15/workers/node-template-replace.md)已接通并由PM独立27阶段亲验通过：正常Templates最终确认replace_document:true、原同tx全Binding空/完整四组仅API/原Patch-SaveTx，保旧applied/revision与独立A-B/身份账本Task snapshot；原未配置guard保持，PM本人独立新literal/freshDB-key与替换前完整oracle核原Save-Clients-新Controller/browser两P0Compile及target写后SQL500原cause/无data/request_id全15表完整schema零partial/retry，三Go包完整/REST-page/TS/normalbuild exit0。最多15 Worker/12 PM同PR路径与新proof模式取任务；有Binding覆盖、合并、完整内部VLESS-Relay Copy/defaultFreedom及其余内部VLESS出站编辑仍后继，无自动Push |

这些链路用于理解端到端责任，不表示每次调用都要经过 Reviewer。普通接口由相关 PM 直接对齐。


### Node 最近完整观察与正常详情 #2011

原30秒polling复用共享SSH/CLI/Agent/parser，把实际目标完整五段与可空确认的原stdout和中心received_at保存同库node_observations（3007）。先完成原F11及提交后F12，再独立保存；任一阶段失败保各自cause和已提交事实，traffic错误不抹掉其他成功段。正常Nodes明确选择/重读经bodyless GET只读Node与已存观察，精确64位十进制字符串、逐行旧时间、段error/unavailable与历史确认分开呈现；不SSH、不写、不据ok推ready或据旧runtime推当前执行。对应Node/telemetry纵向能力已接通；[#2061 Dashboard](../pm/PM16/workers/dashboard-node-resources.md)复用原安全详情GET显示全部卡片的最近system/Xray；[#2063](../pm/PM16/workers/dashboard-node-traffic.md)复用同份traffic并独立读中心当前A quota/mode，原30秒纯GET、精确整数/B、逐行/接收/读取时间及零/未知/独立错误/迟到隔离保持。[#2075在线身份](../pm/PM09/workers/node-online-observation.md)另在同份详情GET呈现固定Core最近采集的去重ClientID/身份数及原观察/接收/读取时间；Agent单owner只读同代/能力/身份配对，原snapshot/defaultpoll/raw自然承载，可信成功空才0、缺/失败独立unavailable。新Compiler flag/raw patch冲突仅影响新编译，旧revision/Bundle不重写或自动Push；读取不恢复、不改旧流量/Apply gate，不冒自然人数/连接数或现在在线。不新增采集或调用SSH getNodeTraffic，不以历史cycle和当前设置推余额/当前ready或执行，Node计量接收范围历史由#2065、system/Xray范围历史由[#2067](../pm/PM09/workers/node-resource-history.md)独立Statistics资源面板消费，同DB完整raw/安全GET、原sample_id/received_at、精确字段与read_at、真实续页/显式恢复及重开保持；无新writer/schema/采集。[#2069三类scope历史](../pm/PM09/workers/node-scope-history.md)复用同份raw和原目标检查，接client/inbound/outbound精确原行/历史ID发现与真实续页，不按当前Binding过滤，缺行不补零；中央B单Client正入账范围由[#2071](../pm/PM10/workers/client-b-history.md)独立同tx来源/纯GET/Statistics承接，每Node在线身份历史由[#2077](../pm/PM09/workers/node-online-history.md)沿原资源面板/纯GET消费相同raw：原列表/身份数/三时间、section:null/错误与成功空、固定上界真续页/恢复和同库重开保持；[#2079跨Node总览](../pm/PM16/workers/dashboard-online-overview.md)复用原NodeResources同次GET/读取状态和C28-F02全部配置Node目录，对原ClientID直接字符串相等去重，每ID全部来源Node/source/revision/Core/version/observed_at/received_at/同次read_at可读。目录及全部当前在线段成功才完整覆盖，全部成功空才0；缺错/加载不计零，局部已取得集合不冒完整，原30秒/两局部详情重读及API/Node含ABA/移出移入/卸载迟到隔离保持。不同Node是不同采样的最近保存观察，非共同瞬时或当前全局在线；无新GET/timer/backend/采集/缓存。自然人数/精确连接及F07缺连接/traffic来源部分仍后继。原完整观察与history均纳入DeleteUnused同tx十来源保护。applied/可信readiness及完整命令不纳入原#2011完成范围，合同与PM独立正常生产证据见 [唯一任务](../pm/PM09/workers/node-latest-details.md)。
