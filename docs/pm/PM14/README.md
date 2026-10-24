# PM14 — DD/Reinstall & Backup/Restore

- 建议波次：Wave 5
- 范围规模：16 个 Function ID / 93 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 Controller/Node 备份恢复、DD 状态机、重连、重新 Bootstrap 和状态恢复。

## 边界

**负责：**
- `internal/controller/dd`
- `internal/controller/backup`
- `internal/controller/httpapi/recovery`

**不负责：**
- 常规系统升级
- 云厂商全生命周期管理
- 自动执行破坏性动作

## 输入与交付

**主要输入：**
- PM00 task/store core
- PM03 transport/bootstrap
- PM17 draft import/export
- PM09 telemetry/probe
- PM12 certificate restore where applicable

**主要交付：**
- 实现 Controller/Node 备份恢复、DD 状态机、重连、重新 Bootstrap 和状态恢复。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **DD/Reinstall 工作流** — C26-F01, C26-F02, C26-F03, C26-F04, C26-F05, C26-F06, C26-F07, C26-F08, C26-F09
2. **Backup/Restore** — C27-F01, C27-F02, C27-F03, C27-F04, C27-F05, C27-F06
3. **Recovery REST adapter** — C02-F54

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 1 | C02-F54 |
| C26 | 9 | C26-F01, C26-F02, C26-F03, C26-F04, C26-F05, C26-F06, C26-F07, C26-F08, C26-F09 |
| C27 | 6 | C27-F01, C27-F02, C27-F03, C27-F04, C27-F05, C27-F06 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 task/store core
- PM03 transport/bootstrap
- PM17 draft import/export
- PM09 telemetry/probe
- PM12 certificate restore where applicable

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| DD/Reinstall | `bin456789/reinstall` | 网络、磁盘、引导和重连 |
| 重装后 Xray 布局 | `XTLS/Xray-install` | 目录和 systemd |
| Controller SQLite 备份恢复 | `MHSanaei/3x-ui` | 本题固定源码的上传暂存、校验、保原库与失败重开、附件与文件上传 UI；XUI 原在线备份直接调用，必要不足按 REFERENCES 功能映射取其它来源 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## Node 完整能力与后续边界

[正常 Node 完整自治备份恢复](workers/node-recovery.md#pm-独立验收与交付)已形成同一正常入口结果：C27-F03/F04、真实 Node 生命周期、累计衔接和首次当前限制均由 PM 以派前不同输入独立亲验。DD/Reinstall 仍由相应 owner 独立承接。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-10-20）

- Controller 正常 System 导出完整 SQLite 状态包及安全配置/版本/依赖说明；目标原 SecretCodec key、listen/path/TLS 外部输入不被源配置替换。包含密文等敏感状态，导入前实际 integrity/schema/全部 SSH/CF 解密预检，preview 无 Task/live 写，明确确认再验并接受原 Task。
- DB-owning root 实际排空旧 HTTP/SSE、Task/Dispatcher、C22、B、proxy/probe 和 SSH，再关 DB/保原件/安装/重开/全依赖重建；同一恢复 Task ID/created_at 可回读，旧 Task 不重放。整轮纯 F11 补账后原周期检查及 F12，partial/unknown 与 DB 已安装分开。用户 R1-A 以备份中心身份/Binding/启停/配额/周期为权威，接受后续中心编辑和 manual B reset 丢失。
- Controller 恢复保持 Node 现运行配置/累计/counter-source/A/到期/ACME，不隐式 Push、清零或重装。Node backup/restore已由#2139统一交付；DD/重连/Bootstrap的完整后继由下方#2184统一集成，复用PM07/08单配置、PM10账本及PM12证书规则，不恢复旧A/B Slot管理。
- 本轮 Node 恢复按 [PRODUCT 状态权威](../../core/PRODUCT.md#node-完整备份恢复的状态权威)：当前本地事实可读先保全，真灾损从包内 A/用量/周期/进度继续并披露未保存区间；当前中心身份/Binding/B/账本保留。按包全部普通 members 核当前身份/Binding；[Relay services](../PM11/workers/normal-reality-relay.md)另核当前 link/version/角色/owned inbound-outbound/认证 SHA，Node 同时从完整源重派生校验。无 Relay 的旧包兼容，MembersVerified 仍仅普通 members；删除/不兼容服务不补造恢复。首次业务重建前施加当前限制，显式持久恢复关联使旧包之后真实新增立即准确计入原账本，也供较旧 Controller 原纯 F11 消费。

## 已交 Node 能力 #2139

[#2139](https://github.com/wcyws/xui/issues/2139) 正常包下载/预检/取消/确认、同逻辑 Node 原机或已准备替代目标、真实退出重建/首次当前限制与原账本衔接已经接受。完整合同、PM不同输入的独立亲验及原件保全只取 [node-recovery.md](workers/node-recovery.md) 和原Issue/消息箱终包；不唤醒旧Role或重做已验矩阵。DD复用该真实provider，既有结果不证明公开发行/清盘/最终系统已闭合。

## 当前 DD/Reinstall 能力 #2184

唯一integrating `PM14-2184`直属稳定`SUPERVISOR`，在[#2184](https://github.com/wcyws/xui/issues/2184)负责正常System单Node整盘确认、完整包/计划持久保存、一次安装重启、真正最终系统识别、现Nodes信任确认、可信匹配管理基础/同Node恢复及首次当前限制。完整行为/精确名单/材料和本人独立亲验合同在[dd-reinstall.md](workers/dd-reinstall.md)；原Issue、branch `codex/pm14-dd-reinstall-2184`及唯一[Open Draft PR2186](https://github.com/wcyws/xui/pull/2186)保持，完整PM/Worker/DD未delivered/accepted，未合main。

原auto2659已实际换绑唯一正式capi PM `01a17011-ea90-7801-b3fb-33bd1346f517`，直属稳定SUPERVISOR当前 `01a1700c-caa8-7293-b2a6-198bd5486704`。自有账号/native sol/max never/full、非空turn/按cwd持久列表和起始clean pushed `c4f217e1221b09d922092768662c17ab829ed090`已核；旧PM70最新turn12自然completed/error=null、queue0，换绑与旧归档complete分别取证。唯一原2659 request/result及identity/understanding在 `/work/xui/.local/supervisor-dd-download-result-20261025/pm14-2659/`，本任范围取同包 `pm-interval-2659.md`，一次takeover-complete报告2663已发，直属确认已handled。2622创建对/区间和已耗尽grant只保历史，不重建或复用。

唯一Worker `WORKER-PM14-2185` / Issue2185、parent PM14、原assigned worker-pm14-dd-reinstall-2184已沿原2657唯一创建并实际换绑capi `01a1701f-7160-7f83-81d7-2b86b6a5d7be`；旧91最新ef自然completed/error=null、queue0及完整field-handback已核，旧归档独立complete。PM亲核新任actual sol/max never/full、非空turn/按cwd持久列表及96442dd7实际fetch/read/ff、两完整SHA/Git字节和本人亲读回执，原2657/关联2658及新takeover2665已在实际换绑后handle。唯一创建对/本任identity/understanding/PM核版本入口在 `.local/dd-reinstall/worker-successor-2657/`；2632只历史，不重建或唤醒旧任补ack。新任当前只读短诊断仍在进行，Supervisor不越级，归档与完整业务验收分列。

**本任只读诊断**原Root `6ce00aa958557fb711dc37779978932d` 唯一resume接受新Task `b16779527aeec75da2ebad370c1121f5` 的首次download_failed：读现存HTTP/Task/private plan/controller.log/完整Source比较/保全原件及实际downloadScript→SSH Run→ExecutePlan/persist→DD attempt/result→Task runner/Dispatcher。PM独立核可证事实、具体资产/curl原stderr缺项能否从现存证据恢复，并交一个最小后续方案、需新增范围与owner；交清即按DELIVERY反思。产品代码只读，可写仅本题.local诊断/原2657接续材料、原Issue必要事实及本README/任务合同当前段。无现场grant、第二POST/CAS/prepare、额外下载/APT、新DD/独立重装、第三依赖、日志产品改动、扩大返修、独立终验或发行merge权，进入前由直属重新决定；不能收证重跑或补造原stdout/stderr。

以下为原已验结果，不代新现场核验。最小两下载前提实现clean H `21a27bc655b9bf91da68f3c2f95a998803eeaa94` 已PM独立review/快进；原ExecutePlan/完整隔离sh亲证缺任一curl或默认CA先单次APT、两者齐备零APT、准备失败单安全stdout receipt且零资产，fixture与真实HTTPS/安装分开。此前PM实际APT update1/install1、curl7.88.1-10+deb12u15/ca-certificates20250419~deb12u2和三冻结CLI/Agent/Core HEAD200仅各自时点事实，未取完整资产bytes/digest。正常下载合同和证明入口见任务[最小下载前提](workers/dd-reinstall.md#本段最小正常下载前提)，永久owner PM03不变。

唯一grant `dd2185-original-root-sole-resume-grant2622`、正常Controller start1及原Root POST1/body16B已消耗，HTTP202接受同root/previous/installation的新Task；实际Controller H21a/modified=false/SHA29717a9d已原PM独立核。新Task首次自然 **failed/bootstrap/DD outcome unknown，dd.bootstrap_not_complete**；Bootstrap安全receipt **failed/download/download_failed**、Attempted1/Completedfalse，Node CLI install/restoreprepare/import0。原capture/freeze/installer prepare/archiveDownload/reboot保持各1，旧accepted reboot仅在真正同installation/newboot最终系统核对后complete。首次failed/wait-system/unknown/dd.trust_confirmation_required的原Root整行/FinalSystemnull保持，与本次新Task分列。

正常SIGTERM1、actual wait exit0、六holder drain、PID/原Source FD holder/32185 listener/同Node本地连接消失及WAL/SHM absent已原PM亲核，不概称VM全局idle。原Source DB335872B/SHAa6582db0、private plan23996B/SHA6d9b5fd4正常记录本次结果；27表仅tasks新增1/task_logs新增2，原5条Task/14条log及其余25表含Trust3/完整Source-B/账本相同，key/config和九保全SHA-size-mode保持。精确原件从PM `.local/dd-reinstall/pm2622-bootstrap-prerequisite/PM-independent-sole-original-resume/review.json` 追本次Worker `worker-successor-2632/one-original-resume/`。本任亲核55项metadata全部相符，原DB/plan字节与原review相同，原27表完整比较依该字节边界复用，未重开SQL或做新现场。当前只读结论及精确来源在 `.local/dd-reinstall/diagnostic2659/{conclusion.md,retained-facts.json,original-metadata-verification.json}`：curl三处失败同一三字段receipt；SSH Run分离双流，实际ExecutePlan只持久decoded receipt，DD callback/Task日志无原stderr。冻结CLI/Agent/Core候选URL/digest可恢复，具体失败件、原curl退出码/双流bytes/此前成功件数在现存材料范围不可恢复；空Assets来自receipt.Arch缺失，不能断言首CLI失败。HEAD200/poll127/时长不作原因。Bootstrap已Attempted不重放、旧grant耗尽，普通新DD也受原unknown/attempt gate保护。最小后续仅提议由下任PM14取得直属一个新download-only现场段，以同冻结三件curl/digest顺序、独立私有stage、逐件原双流/exit私存收证；永久Bootstrap owner PM03、唯一执行Worker2185保持，不实施产品日志接线或第二DD请求。新结果只说明当时下载事实，完整DD如何继续另由直属明确。

同Node `9acece2f9024a0f05e04c73819d0aa56`、installation `0ca75cfa12ddec87d0d1792a4e88de8c`、OS12/amd64/整vda保持。原首实际Controller H7792448f/产品0f308、archive89,794,560B/SHAdf857ae5、完整kernel/raw2387/mod1376/两index/全部3包/rdisc6闭包/357ko/NIC依赖等原证明边界及当时storage取得加载unknown保留；不因最终系统驱动已运行补旧历史。原2611正常Nodes候选HTTP409、四字段CAS一次Trust2→3/fresh-test HTTP200及真正Debian12/systemd/vda1ext4/5G/newbootb40d/installer5c697ad/原MAC-IP-gateway、最终cloud50 virtio/SLAAC事实在 `.local/dd-reinstall/pm2611-trust-resume/`，不冒changed-key浏览器UI或完整DD已验。原首独立四核验入口 `.local/dd-reinstall/pm2591-first-site/PM-review-7792448f/` 和0f308本地链入口 `.local/dd-reinstall/capi-scope-2573/PM-review-0f30881d/` 按未变版本复用。

完整Source全部members/Binding-B/currentB及原包05206fc5/9entries/1 ordinary member/0 services沿现ValidatePackageMembers，不筛成员/归一化/改账本；retained eligible=true、frozen enforcement=false/quota_exhausted、currentB false分别保事实。原Worker DB/key/Task为唯一输入，PM不同预封input/oracle不提供给Worker。原c266/previous DB-WAL-SHM/upload plan离盘入口 `.local/dd-reinstall/capi-scope-2531/accepted-c266-originals/manifest.json`、be5938dd缺cause unknown/隔离probe未重现/晚8192未归因保持。旧pm-handover严格止于2531启动历史标题前，不代实际消息箱。v1.3/SHA382a7886、2552/2566精确范围、七helper/debian.cfg460b、Bundle仅!Prepare.Attempted及shared/ValidateTarget/owner/迁移/账本边界保持。

[v0.1.5显式预发行](https://github.com/wcyws/xui-releases/releases/tag/v0.1.5)仍为clean H0541cc2f1145ec0e5c712c8089c40fb12f258c2b/metadata R825e36d5cd653859f34671aa161fceea64de5d28；原六资产/manifest按已验版本保持，amd64实跑/arm64构建分列，新Node产品须new clean H/new tag。完整DD/原root恢复、正常changed-key UI/新贡献去重/Controller-Task-browser正常中断、PM不同预封亲验/正式发行/main/current/catalog及Worker-PM全生命周期保留。准确缺项与最小后续owner交清后无充分已授连续收益即同任务capi交接，不因完整目标未完扩段。

## 已交 Controller 能力与证据

[#2133 正常 Controller 完整备份恢复](workers/controller-recovery.md#pm-独立验收与交付)已接通并经PM派前不同literal/新DB-key/oracle独立亲验：正常System原包下载/预检/确认、root真实排空/换库/重建、同原Task、整轮纯补账后周期/F12，错key/坏包拒绝和真实listener失败保原件，以及Linux/Docker新实例原key/目标配置TLS均有原件。离线partial/unknown、安装与执行分开，旧Task不重放；源码/许可/最小材料/四旧Go失败的基线复现边界取唯一任务。

R1-A已决并落PRODUCT/确认页：备份中心身份/Binding/启停/额度/周期成为新权威，接受后续中心编辑/manual reset丢失及可能重允，Node现配置/累计/source/A/ACME保持。XUI provider直接调用；适用3x-ui片段实际移植并保GPL来源/必要差异，3x-ui仅本题起点。该#2133时点不含Node备份恢复；当前正常Node能力由上方#2139接续，DD与Relay仍相应owner后继。

Controller结果的Worker[#2134](https://github.com/wcyws/xui/issues/2134)、产品[PR#2135](https://github.com/wcyws/xui/pull/2135)及原件保全、实际验收归档和资源交回事实只取原[#2133](https://github.com/wcyws/xui/issues/2133)终包/正式消息箱，不构成本轮Node执行权。领域tracking仍为[#1081](https://github.com/wcyws/xui/issues/1081)；当前Node目标与唯一Worker/产品PR沿上方[#2139任务](workers/node-recovery.md)及其原Issue，本题唯一Worker已在原记录明确排空交回，PM以派前封存的独立输入完成正常入口、真实进程/原账本/限制/灾损与故障亲验，本题活动已排空且正常资源保全。产品review/merge、Worker验收归档及静态原件/执行权的最终交清由PM负责，精确事实只取#2139终包/正式消息箱，不与#2133混写。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM14/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C27-F01 BackupController](workers/C27-F01.md) 保存 SQLite Artifact leaf 的交付证据，不表示配置打包、HTTP/UI 下载或恢复整链完成。
