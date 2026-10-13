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

- PM14：DD/Reinstall、Backup/Restore。
- PM16 里程碑 C：Deployment、Statistics、Certificate、System、DD UI。

### Program Integration

Reviewer复核产品主链：

1. Node 添加和 Bootstrap；
2. Client + Draft + Xray 编译；
3. 中心保存配置并 Push，节点原子应用单套运行配置；
4. Controller 离线时 Node 继续服务并执行本地节点限制及最近下发的用户限制；恢复后补账、汇总跨节点用户用量并同步限制，接受可能超额；证书按已下发策略自治；
5. Relay、Template、Export、System、DD/Restore；
6. UI 能看到最终 JSON、Diff、Task 阶段、日志和状态。#2018已闭合runner/原node.push→同SQLite安全system日志→SSE/replay→正常/tasks与同库重开，原亲验见[Task合同](../pm/PM00/workers/task-feedback.md#pm独立验收)；#2020新增正常System固定apt→同Task/共享SSH真实双流→Tasks/原kernel独立GET，并完成PM独立正常生产亲验。#2022另已闭合正常System准确三字段选择/最终确认→原POST202/同Task-单Dispatcher→共享SSH真apt/dpkg→原Tasks/同DB-key新Controller-browser，PM不同预先Debian12包与fresh DB-key亲验真安装/官方镜像及依赖/initramfs/hooks、真锁失败/B保持、旧任务不重放/原日志一致通过，见[kernel合同](../pm/PM13/workers/kernel-install.md#pm-独立验收与收口)。独立[#2024](../pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收)另闭合真实installed/menu/default读取与full ID/snapshot确认→原202Task/共享SSH标准GRUB预览、具名fixed-ID配置生成和有效回读→原Tasks/同DB-key重开；PM独立Bookworm50→47、真实write2失败、SQL-SSE-DOM及全17表/远端字节保全已核。安装及默认设置均不等于运行；现存next/prev覆盖保持。独立[#2026](../pm/PM13/workers/node-reboot.md)闭合明确Node/断连影响确认→一次bodyless202原Task/标准SSH reboot→300秒只读恢复，不同boot_id及同boot完整SystemInfo才rebooted/100；PM用户VM独立53→52、真实block拒绝/延迟unknown、SQL=SSE=DOM/同key新Controller-browser/旧任务不重放和完整中心/节点保全已核。实际kernel与default/next/prev分开，不推Coreready；其它领域输出/旧rich历史、模板与独立Node IPC仍后继。 [#2035](../pm/PM13/workers/system-upgrade.md)再接明确两模式/Node影响确认→原202Task/认证SSH标准apt→原Tasks真实退出/包变化与具名kernel提示；普通upgrade和可能新增/移除依赖的dist-upgrade分开，不自动索引刷新/重启、不把exit0当所有最新/Core ready。 [#2041](../pm/PM13/workers/custom-command.md)再闭合正常System准确Node/完整shell命令确认→原commands202/同Task-单Dispatcher→原共享认证RunStream一次非交互执行→原Tasks真实原文本双流/exit或unknown、同DB-key新Controller-browser持久回看不重放；原输出分块/分页与complete证据边界保持，命令exit0不推整个System ready。 [#2044](../pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验)闭合正常System明确Node/唯一三键preset影响确认→原tuning202/同Task-单Dispatcher-认证SSH→运行与marked自有file准确回读→原Tasks/同DB-key重开；PM不同派工前输入、新normalbinary-DBkey亲验applied、immutable真实write1 partial且运行保持、SQL-SSE-DOM/14旧Task不重放与17表/远端字节保全通过。只证明运行fq/bbr/3及标准持久输入，不保证加速、重启后或全连接/应用/Core ready，原资源及七操作pending/来源确认隔离保持。

这是一轮全局复核，不扩张为独立治理工程。

## 关键纵向链路

| 用户能力 | 主要 PM 链路 | 边界说明 |
|---|---|---|
| 添加、维护并接管 Node | PM16 UI → PM02 Node/Credential → PM03 SSH/Bootstrap → PM01 Node Platform → PM09 Snapshot；同ID认证来源/映射 → PM00 C00-F08 → PM03 shared CloseConnection | Node 不主动回连；Bootstrap 完成后通过 SSH/IPC 读取状态。[#2001已有Node维护](../pm/PM16/workers/node-edit.md#pm-独立验收与交付)已接正常四字段编辑→原PATCH→真实列表/管理目标→同DB-key新Controller/browser控件回读，PM不同literal/freshDB-key亲验及完整15表/schema保全通过；只变化字段，原trust/pool与独立Draft/身份/A-B保持。编辑与同目标管理互斥，连接变化旧前提失效/旧Task保原关联；[#2003同ID认证失效](../pm/PM02/workers/credential-invalidation.md)以提交后精确Node映射/同步绑定复用原Close和generation，后续正常consumer读新认证。name-only/保存失败不失效，已提交映射/close失败保saved view与安全cause；[#2005凭据编辑](../pm/PM16/workers/credential-edit.md#pm-独立验收与交付)已接通 C29-F02→原 C02-F74，同 ID 安全四字段/变化 name-type/可选原 UTF-8 替换/真实 list、新 Controller-browser 控件和显式新认证亲验通过；PM不同新literal/freshDB-key正常生产链、真SQLite失败恢复及完整15非空表/schema保持已核；相关管理局部互斥，认证成功或可能提交 unknown 清旧前提，name-only/明确失败保输入，旧 Task 保原关联。新 SSHTest 主动 Close 只证认证消费，复用 #2003 原完整失效证明；保存不自动SSH/confirm/bootstrap/Compile/Push，旧1817/2001证明保持各自边界；[#2007无引用凭据单删](../pm/PM16/workers/credential-delete.md#pm-独立验收与交付)已接通原bodyless exact-ID DELETE/SQLite RESTRICT，同ID报告与本页创建-NodeEdit-Clone真实safe selector刷新。取消零写，引用拒绝保原HTTP500 INTERNAL_ERROR/generic，SQL AFTER DELETE abort零partial与原确认恢复、同key新Controller-browser/15非空表完整schema已由Worker完整随交及PM本人不同预先新输入亲验通过，25结果/16完整snapshot只三个目标credential行消失，八组focused/TS/normalbuild与typed信任/幸存Clone确认回执保全通过；局部删除/相关Save互斥到实际settle，原管理输入/Task关联/A-history保持，无自动解绑/删Node/级联/新pool失效/远端动作；[#2009未使用Node删除](../pm/PM02/workers/unused-node-delete.md#pm-独立验收与收口)已接通新bodyless exactID/同DB原tx八表任意行无才删一Node、409占用/404缺失/SQL原500。PM不同派工前literal/freshDB-key正常SPA/HTTP/SQLite独立亲验40结果/19完整快照/15非空表全行列BLOB/schema通过：真实误建/Cancel/单删、emptyDraft-zeroA占用、AFTER DELETE非FK先写后ABORT零partial原confirm恢复、同key新Controller-browser幸存控件回读；12normal命令exit0，五Go/七Web按未变代码复用。原genericDelete/schema不改，页面真实settle局部互斥/迟到隔离、幸存Clone确认回执/原Task-Node/独立history保持，无级联/远端卸载 |
| 编辑并部署 Xray | PM16 UI → PM17 Draft/Revision → PM05 IR → PM06 Compiler → PM07 Controller Deployment → PM03 SSH → PM08 Node Apply | Web 不拼 JSON；Compiler 不连 SSH；PM07 落盘共享 Bundle contract，PM08 评审并消费；中心持久保存配置并 Push；Node 只有一套运行配置，负责原子应用。[#1999六普通出站本地删除](../pm/PM16/workers/outbound-delete-form.md#pm-独立验收与交付)已接当前同Node明确单对象/最终确认、typed存活引用精确ID-tag阻止且定位、lossless幸存配置/顺序/三文本保全→原Save/同DB-key新Controller-browser/完整Compile。复用shared/no-op/两guard，未Save读旧，不清引用/补Freedom，隐式default可能变化；C13-F03仍未接Go服务，无新API/调用边。local/typed/renderer/运行分列，原polling/全15表schema含snapshot保持；PM独立不同新literal/freshDB-key正常embeddedSPA取消/四引用阻止/六单删/原Save/新Controller-browser原控件及完整12Compile亲验通过，无Core网络/Push运行声明 |
| 流量、配额和到期自治 | PM10 Policy/Counter/Quota/Enforcement → PM07 Bundle contract/Deployment → PM08 Apply/Xray runtime → PM09 Snapshot/Dashboard → PM16 UI | 节点额度独立，耗尽禁用本节点全部用户；用户额度跨节点累计；Node 执行本地及最近下发限制，中心恢复连接后补账汇总并同步限制；离线继续服务并接受可能超额；#2011原30秒采集后独立保存同库最近完整观察，正常Nodes只读详情，历史时间/确认不推当前执行或ready |
| 域名和证书 | PM16 UI → PM12 Controller policy/Cloudflare → PM03 transport → PM12 Node ACME → PM08 Xray reload → PM09 status | 首次策略由中心 Push，续签由 Node 自治 |
| System apt索引刷新、准确内核包安装、GRUB默认设置、显式Node重启、明确模式包升级、单次用户命令与有限网络调优 | 原System → C02-F01/C25-F02固定apt刷新、C02-F51/C25-F05准确安装，或C29-F13→C02-F01附属default GET/POST→C25-F06实际installed/menu/default读取及准确设置 或C29-F13→C02-F52 bodyless reboot→C25-F07一次命令/真实新boot-SystemInfo 或C29-F13→C02-F49严格mode→C25-F03固定upgrade/dist-upgrade、dpkg前后对照/可选kernel probe，或C29-F13→C02-F53 strict command→C25-F11原账号shell单次执行，或C29-F13→C02-F01 strict唯一preset→C25-F08三键运行/marked自有file写回读 → PM00原Task/单Dispatcher → PM03共享SSH Run/RunStream及精确Close → 原Task GET/events/Tasks与System显式GET | 原[apt](../pm/PM13/workers/apt-update.md#pm独立验收与交付)/[kernel](../pm/PM13/workers/kernel-install.md#pm-独立验收与收口)证明保持；[#2024](../pm/PM13/workers/kernel-default.md#worker-交付与-pm-验收)full ID/snapshot与当前默认、next/prev/saved影响明确确认，取消零POST，原202仅接受。标准GRUB真实退出和有效配置回读才确认set/100；PM预先独立Bookworm50→47、新DB-key正常SPA/SSH亲验成功、另一节点write2失败且默认保持、SQL-SSE-DOM及同key新Controller-browser/全表与远端字节保全。保完整env/其它菜单参数，不重放旧授权；设置及安装不等于运行新内核。[#2026](../pm/PM13/workers/node-reboot.md)不同Linux boot_id及同boot完整SystemInfo才确认真实重启/100，接受/断连/SSH恢复不足，unknown不重放；PM用户VM独立成功、真实拒绝/超时未知及同库重开/完整保全已核，不推Core业务ready。[#2035](../pm/PM13/workers/system-upgrade.md)确认mode/准确Node/服务影响，原Task保存真实exit0或非0/null与包变化/部分未知，needrestart.kernel KSTA2/3才提示重启，其余未知；不自动索引刷新/重启，exit0不冒所有最新/Core ready。[#2041](../pm/PM13/workers/custom-command.md)准确Node/完整command/权限与非交互影响确认，Cancel零POST、Confirm一次原202；合法UTF8/普通URI/长行/无末尾换行经独立producer→原TaskLog/Tasks，真实exit或unknown和complete分开，同库重开不恢复旧授权。[#2044](../pm/PM13/workers/network-tuning.md#worker交付与pm独立亲验)完整三设置/准确Node/权限与运行-持久影响确认，Cancel零POST、Confirm一次202；五真实stage/exit/null及before-after/file字节沿原Task/SSE/Tasks，准确runtime与自有file字节才applied，immutable真实write1 partial保运行事实、无rollback/retry。PM不同预先输入/normalbinary-DBkey正常生产亲验成功/partial、SQL-SSE-DOM/同key新Controller-browser/14旧Task不重放与17表/其它远端字节保持通过。七POST真实settle互斥/来源与旧确认隔离，BBR新连接/FQ不tc改现接口/TFO仍需应用支持，持久input不保证加速、重启后或所有连接/应用/Core ready；模板、其它运维操作与独立Node IPC仍后继 |
| DD/重装和恢复 | PM16 UI → PM14 Backup/DD plan → PM03 SSH/reconnect → PM01 Bootstrap foundation → PM08/PM12/PM10 恢复运行状态 | 破坏性动作仍由用户显式触发，但不增加额外治理系统 |
| Template/Copy/Export | PM16 UI → PM15 Template/Export → PM04 Client（入站）/PM17 Draft → PM05/PM06 config semantics | [#1962入站](../pm/PM15/workers/cross-node-inbound-copy.md)保原完整typed/独立Binding同事务与身份路由；[#1965六非Relay出站](../pm/PM15/workers/cross-node-outbound-copy.md)闭合保存源完整typed、明确目标dependency/dialer、单Tx原Patch与原控件独立Save/重开/Compile显式路由，保源local/旧目标及typed悬空引用。出站不写Client/Binding、不补Freedom/自动路由或保证隐式默认出口；六类单值子集及历史默认Freedom集合缺口分列。[#1978两P0 raw静态导出](../pm/PM15/workers/static-links.md)已接通同库来源/当前限制、Clients预览与同Blob真实客户端消费；applied保历史认证、saved标未应用、unknown不造执行。[#1980](../pm/PM15/workers/vless-transport-links.md)在同条导出链补 VLESS WS/gRPC/XHTTP final 参数子集及同Blob固定原v2rayN/Xray三marker；extra/TrimEx/本地调优按该任务。[#1982](../pm/PM15/workers/subscription-file-import.md)已接同条链raw/Base64、F05包原F04完整列表/同次Blob→原AddBatchServers/真实持久两Profile/导入VLESS原生成链及代表marker，PM独立新fixture实际退出0已核；source/身份/限制及原 consumer/CA/隔离边界保持。[#1984](../pm/PM15/workers/xray-client-json.md)已交同链单连接native文件：显式local端口、F06调原F04一次、同次完整预览/原Blob直接固定Xray分别VLESS/HY2 marker，PM独立新p2及原runner退出0已核；native leaf pin与旧URI CA边界分开。[#1986集合/ZIP](../pm/PM15/workers/all-clients-export.md)已接通逐Client原F09一次/完整原结果与同次ZIP Blob，任一selected blocked/unsupported整包null、内层三格式原字节与信任边界保持；PM独立新p2正常Clients两真实不同认证Client/标准解出原native直接固定Xray两marker、hash不变/exit0已核。[#1988六类单outbound模板](../pm/PM15/workers/outbound-templates.md)已接CRUD/独立当前版本快照/同tx显式实例化/正常Templates与原Save/新Controller-browser重开Compile，PM15独立新p2亲验及15表其他非零状态保持退出0；模板更新/删除不改旧实例、原3006 SQL身份保持。[#1990两P0入站模板](../pm/PM15/workers/inbound-templates.md)已接同一原模板payload/API/页面新增inbound配置定义/当前版本，同tx只读全部target Binding避ID、C12-F01完整深副本后仅原Patch追加Inbounds，用户原Save/Clients关联已有GlobalClient/新Controller-browser Compile真实身份路由；实现与PM独立新p2、48阶段15表/schema及真实SQL失败亲验已通过，原outbound carrier-wire/3006 SQL保持。[#1993整份node模板](../pm/PM15/workers/node-templates.md)已接通并由PM全新p2亲验38阶段：独立整个保存Document/当前版本→已有未配置无applied且全Binding空target→仅明确APIAddress/原四组Patch-SaveTx→用户原Save/Clients关联/同DB-key新Controller-browser身份Compile，完整15表/schema含非零snapshot与真实SQL500零data/原cause/零partial及相关Go/REST-page/TS/正常build已通过。[#1995新NodeClone](../pm/PM15/workers/node-clone.md)已接通同一保存生成链的正常Nodes→F16→F05一次caller tx读源/新Node/F21空target/F03显式Version2-SaveTx/可选源A；两P0/六outbound/inactiveVLESS及完整引用保值，只明确APIAddress，0/missing分开，不继承身份/成员/B/信任/envelope/Task/资源。用户原Save/Clients关联/同DB-key新Controller-browser Compile，后段真SQL故障全15表schema零partial/显式retry，PM独立fresh DB-key 26阶段/31子命令和九Go包无skip、REST-page/TS/normalbuild通过，polling保持且snapshot全含。[#1997已有配置显式整份替换](../pm/PM15/workers/node-template-replace.md)已接通并由PM独立27阶段亲验通过：正常Templates最终确认replace_document:true、原同tx全Binding空/完整四组仅API/原Patch-SaveTx，保旧applied/revision与独立A-B/身份账本Task snapshot；原未配置guard保持，PM本人独立新literal/freshDB-key与替换前完整oracle核原Save-Clients-新Controller/browser两P0Compile及target写后SQL500原cause/无data/request_id全15表完整schema零partial/retry，三Go包完整/REST-page/TS/normalbuild exit0。最多15 Worker/12 PM同PR路径与新proof模式取任务；有Binding覆盖、合并、完整VLESS-Relay Copy/defaultFreedom及内部VLESS出站编辑仍后继，无自动Push |

这些链路用于理解端到端责任，不表示每次调用都要经过 Reviewer。普通接口由相关 PM 直接对齐。


### Node 最近完整观察与正常详情 #2011

原30秒polling复用共享SSH/CLI/Agent/parser，把实际目标完整五段与可空确认的原stdout和中心received_at保存同库node_observations（3007）。先完成原F11及提交后F12，再独立保存；任一阶段失败保各自cause和已提交事实，traffic错误不抹掉其他成功段。正常Nodes明确选择/重读经bodyless GET只读Node与已存观察，精确64位十进制字符串、逐行旧时间、段error/unavailable与历史确认分开呈现；不SSH、不写、不据ok推ready或据旧runtime推当前执行。对应Node/telemetry纵向能力已接通；新附属表纳入原DeleteUnused同tx九来源保护。history/applied/可信readiness及完整命令不纳入本次完成范围，合同与PM独立正常生产证据见 [唯一任务](../pm/PM09/workers/node-latest-details.md)。
