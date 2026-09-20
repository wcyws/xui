# XUI 当前状态

最近核对：2026-09-20。Git/GitHub/Role与代码使用前fresh查询；本页保留当前能力与依赖，不保存逐轮调度日志。

## 当前接管

2026-09-20 依默认自动交接规则继续主线，协调[#1356](https://github.com/wcyws/xui/issues/1356)。Supervisor `01a0be9b-a87d-7153-b70f-8f900d38a89d` 在 assigned 800f 完成唯一启动链、完整交接及定向产品/架构/catalog/provider核对，实际Astra/medium、danger-full-access/never、自有环境及gh/sudo。fetch后HEAD/main/origin/main=`fb2552747e8e0c749e35b8d6e4bde4f65c3176f9`，clean。

前任 `01a0be7c-1e49-7a30-90ab-1d0b2a3f8ed5` 最新turn自然completed/error=null，已确认继任启动，有最终包且无活动工作，已原生归档回核；clean/detached 4a62回收。[完整委派与接管证据](../archive/2026-09-20_USER_TELEMETRY_CONSUMPTION_TAKEOVER.md)。前轮全局#1353正常MERGED/#1352 CLOSED；旧#1348平台CLOSED/merged=false但真实Git已集成，不重复交付。

N05-F07 #1355已交付；其同一DTO已由PM09 N10-F04 [#1359](https://github.com/wcyws/xui/pull/1359)消费，#1357 CLOSED。PM09 `01a0be9d-fd76-7ff2-b980-8ad0aab8d4fe` 已提交[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5749632046)，latest turn自然completed/error=null后原生归档回核；clean f2ea回收，Worker88dd和唯一产品分支由PM先行回收。main/origin/main已ff同步至merge `4ca131a0`。共享DTO永久归PM10，外层快照归PM09，Supervisor未重跑产品终验。

下一片选择无未交付provider前置的PM09 N10-F01本机系统指标，新正式PM09 `01a0beac-4d56-7162-a6b3-83aaed762b70` 已实际启动于assigned 1c16，rollout实核Astra/medium、danger-full-access/never，latest turn正常进行。只读CPU/load/memory/swap/disk/network/uptime/kernel，失败段明确unavailable；字段与取样技术由PM实际Reference后自主冻结。外层Snapshot/IPC/SSH/polling、中心账本/资格仍分别推进，不打包。产品/领域文档和N10-F01两catalog input/output/state由PM09唯一落盘；六份全局文档仍沿#1358由Supervisor维护。

本任完成接管、F04收口及F01派遣后，上下文已较长，停止新增Function调度；只等待已派N10-F01 PM自然最终返回，再核验、持久化并自动交接。该冻结仅约束本任，不中断PM/Worker，也不成为继任禁令。Supervisor保持轻量，不实现、终验、返修或合并产品；c002/锁、六preservation refs、旧branches/stack/bundle继续严格保全。

## 当前产品推进

已保存配置校验链由 PM17 服务 [#1320](https://github.com/wcyws/xui/pull/1320)、HTTP [#1322](https://github.com/wcyws/xui/pull/1322) 和 PM00 生产装配 [#1324](https://github.com/wcyws/xui/pull/1324) 完整接通，对应 Issue/Role/分支均已收口。[生产独立验收](https://github.com/wcyws/xui/pull/1324#issuecomment-5732967458)的21项 app/router 测试通过，[完整回执](https://github.com/wcyws/xui/issues/17#issuecomment-5733005734)记录链路、只读边界与产品树；不重复实施。

此前按[Reviewer 依赖结论](https://github.com/wcyws/xui/issues/1325#issuecomment-5740303066)交付 PM17 C10-F06：[#1328](https://github.com/wcyws/xui/pull/1328) 合并 `8378ac5c`，#1327 CLOSED。CompileFrozen 一次返回同次 Draft、Bindings/Clients 与 Compiled，现有 CompilePreview/HTTP 不变；纯读、失败零整体、原cause保留。[17项独立验收](https://github.com/wcyws/xui/pull/1328#issuecomment-5740359557)及[完整回执](https://github.com/wcyws/xui/issues/1253#issuecomment-5740376958)已核对，验收与merge产品树均 `34050542077524ff71963bf38b287af286fe5058`。PM/Worker已自然完成归档，干净目录与唯一任务分支已回收。Worker多跑一次全仓测试的范围偏差已由PM纠正并入task，不扩张本轮验收。

PM17 C01-F23 已沿原任务恢复并交付：[#1329](https://github.com/wcyws/xui/pull/1329) 合并 `2c6d6718`，#208 CLOSED。新增 typed NodeRevision 与真实SQLite append-only CreateRevision，保存显式revision_id和完整Frozen，不重读/编译/推进applied，重复ID不覆盖。migration2009由既有app动态组合；获批的单一app测试文件只同步版本期望。[26项独立验收](https://github.com/wcyws/xui/pull/1329#issuecomment-5748478239)与[最终包](https://github.com/wcyws/xui/issues/1253#issuecomment-5748498792)已核验，四处产品树与固定验收9146737b一致。PM/Worker均自然completed/error=null并归档，7474/297c干净目录与新任务分支已回收。旧#209按[继承记录](https://github.com/wcyws/xui/pull/209#issuecomment-5748405851)关闭未合并；原head/branch、六refs/旧stack保留，后四级不自动接管。

PM17 C10-F08 已由 [#1333](https://github.com/wcyws/xui/pull/1333) 合并 `51f8da4e`，#1332 CLOSED。`NewRevisionService(writer).CreateRevision(ctx,frozen)` 生成一次随机ID并把完整同次Frozen交F23保存，返回repository真实结果；不重读/编译、保存Draft或推进applied。[PM独立验收](https://github.com/wcyws/xui/pull/1333#issuecomment-5748600198)的8项定向测试通过，真实SQLite/reopen与源后续编辑分离、失败无新增记录及cause成立；Supervisor已核固定验收与merge的drafts树同为`7e9135620b8d82968fa2d993a95f6e0e3e8a5cd7`。Worker已由PM自然完成后归档，PM最终返回且自然completed/error=null后已归档，3627/39c7干净目录和唯一任务分支均回收；[最终记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5748622931)。

配置冻结与版本保存之后，按[Reviewer定向结论](https://github.com/wcyws/xui/issues/1330#issuecomment-5748645629)交付PM06 C17-F09：[#1335](https://github.com/wcyws/xui/pull/1335)合并`d36caf8e`，#1334 CLOSED。纯函数接revision ID、同次compiled及caller opaque policy，复用既有v2容器；真实SQLite→CompileFrozen→CreateRevision→Bundle wire→Inspect/Extract已通过[PM独立验收](https://github.com/wcyws/xui/pull/1335#issuecomment-5748700110)的4项测试与3个错误子例。Supervisor已核fixed92a185a6与merge compiler树同为`b6cc4b6352fd7288c8ea72be8015799ecd629396`。policy只证明原值传输，不是完整资格或Apply成功；[最终包](https://github.com/wcyws/xui/issues/298#issuecomment-5748710953)。PM/Worker均自然完成后归档，2515/8677干净目录及唯一分支回收。

前轮PM/Reviewer均已自然完成归档，产品终态见[#1330](https://github.com/wcyws/xui/issues/1330#issuecomment-5748726024)，规则与进度见[#1336](https://github.com/wcyws/xui/issues/1336#issuecomment-5748792354)。没有待恢复的旧角色。

PM10 C23-F01节点A额度/模式repository前置已由[#1341](https://github.com/wcyws/xui/pull/1341)合并`04156b96`，#1340 CLOSED。typed NodeID/QuotaBytes/Mode可独立Put/Get，migration2010已接入生产RunControllerMigrations；业务service/runtime尚未调用repository。[PM独立验收](https://github.com/wcyws/xui/pull/1341#issuecomment-5748907489)通过1个真实SQLite主用例、8项app迁移测试（含2子例），覆盖2009升级仅新增2010、重开不重复迁移、三模式和0原值、节点隔离与错误保因。固定855e40ec后只有一处测试改名，改名用例独立重验；Supervisor核3f134a35/最终head32e08ec0/merge六个产品路径一致，未重跑产品终验。catalog只修C23-F01三mode及部分交付边界，完整setter目标/签名/calls/ID/points/owner保留。

[最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5748912678)与PM README/task已合入main；Worker由PM自然完成后归档并回收f016与唯一任务分支。PM `01a0be08-d8de-7851-9cb5-431b18a52dc6` 已最终返回，最新turn自然completed/error=null，Supervisor已归档并回收干净6c5c。该片PM/Worker生命周期已闭合，#1339全局文档已合并；产品独立验收仍由PM负责，Supervisor未重做。

PM10 C23-F03全局用户B策略持久化前置已由[#1345](https://github.com/wcyws/xui/pull/1345)合并`427a893d`，#1343 CLOSED。typed `GlobalClientPolicy{ClientID,QuotaBytes,Enabled,ExpiresAt}`与真实SQLite PutClientPolicy/GetClientPolicy已具备，新增2011经既有traffic.Definitions接入生产。显式0、启用状态、可空到期原值持久化；nil只表示无已保存到期，不定义资格，repository没有业务service/runtime caller。完整setter/reset表示与执行、账本和资格下发仍未交付，不增加完整Function数。

[PM独立验收](https://github.com/wcyws/xui/pull/1345#issuecomment-5749019487)通过2项真实SQLite存取与8项生产迁移（含2子例）：2010→2011仅新增一项、重开不重复迁移、非空到期/NULL和0/启用值保留，非空身份/Binding/Draft/Node A保持原值；[最终head说明](https://github.com/wcyws/xui/pull/1345#issuecomment-5749048042)。Supervisor已核固定464ff1dd、最终67a20f44与merge六个产品路径相同，未重跑产品终验。PM README/task与C23-F03定向catalog已合入；N05-F01已准确改为单次入口，周期调用/生产装配单列缺口。

PM10 N05-F01真实单次采集已由[#1349](https://github.com/wcyws/xui/pull/1349)合并`ef1f43d2`，#1347 CLOSED。`NewTrafficCollector(...).CollectTrafficOnce(ctx)` 将一次真实非reset Stats经匹配运行Core的持久maps写入既有Node SQLite累计，caller提供稳定node.id并串行调用。provider/read/boot变化失败零写；逐行提交、node最后，中途write失败保留前行并返回真实report/cause，不承诺跨scope原子。

[PM独立验收](https://github.com/wcyws/xui/pull/1349#issuecomment-5749223957)在固定`30e6e4df`通过5主用例与3mode子例、无SKIP：同次compiler JSON/maps启动pinned官方Xray、同用户两入口真实流量，Client raw/lifetime精确54/54、cycle108，node106/108、cycle214；production SQLite/reopen不重复累加，同boot下降/重启保历史、部分提交重开续计及错误保因通过。Supervisor已核验收/final `cce2860c`/merge的traffic树同为`6e91498aed0be8e3b81165f4408b78d3e2d5d864`，未重跑产品终验。

[最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5749263393)及PM README/task、N05-F01 catalog input/state已入main，Calls/ID/points/owner未变。Worker由PM确认自然completed/error=null后归档，clean bacd与唯一产品分支已回收；PM已返回最终包，latest turn自然completed/error=null后由Supervisor原生归档并回核，clean af97回收。该入口不等于生产周期采集或完整已应用映射匹配，N05-F07贡献出口现已交付；PM09本机collector已接，外层远程搬运、中心账本/资格与Push/Apply仍未闭合。

原[Reviewer定向依赖结论](https://github.com/wcyws/xui/issues/1342#issuecomment-5749020624)仍提供采集/贡献/资格的边界证据，发布时尚未交付的B存储与N05-F01现已分别由#1345/#1349交付，不重复派遣。PM09旧#1303禁开发措辞已由owner在#1359自然intake清除，原修复报告证据保留。

N05-F07直接依赖的PM10 N03-F13现已由[#1351](https://github.com/wcyws/xui/pull/1351)合并`7ea205ce`，#1350 CLOSED。`CounterRepo.List(CounterFilter{ScopeType,ScopeID})`按非空字段精确AND筛选、scope_type/id升序，返回全部原始持久字段；空匹配为正常空集合，读/解析错误保cause且无部分列表。不修改Get/AddDelta/采集/schema，不重新解释node通道，F07现已通过#1355消费。

[PM独立验收](https://github.com/wcyws/xui/pull/1351#issuecomment-5749332273)固定`da79f1b1`的3主例/4筛选子例PASS、无SKIP，真实production SQLite证明原值/顺序/空集合、List后重开/Get不变、SQLite与时间解析cause。Supervisor核fixed/final`6bcb8773`/merge counters树同为`f5400de6ceb50fee959a5c6454c9eddcbd64c57c`，未重跑产品终验。[最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5749341266)及README/task、N03-F13 input/output/state已入main；两旧counter任务文档仅按精确追加授权修正采集caller已交付状态，固定历史证据不变。Worker由PM自然终态归档，6137和唯一分支回收；PM最终返回并自然completed/error=null后由Supervisor归档回核，7a5d已由PM在clean/detached后回收。

PM10 N05-F07已由[#1355](https://github.com/wcyws/xui/pull/1355)合并`700dc635`，#1354 CLOSED。`NewTrafficSnapshotter(nodeID,CounterRepo).SnapshotTraffic()`一次List导出共享`TrafficContributionSnapshot`，PM10唯一维护流量DTO，PM09保留外层快照归属。四scope保留持久累计/cycle/逐行写入时间；node明确为inbound-total/outbound-total。正常空集合与node:null、缺node保留client、解绑行不滤，错误保cause且零DTO；不重采集、不重算、不写库，不宣称完整批次或新鲜度。

[PM独立验收](https://github.com/wcyws/xui/pull/1355#issuecomment-5749483884)固定`c18f99f0`的6主例/5子例PASS、无SKIP：同次compiler双入口同用户真实Core→SQLite→出口，client54/54/cycle108、node106/108/cycle214，逐行时间/重复纯读/reopen全字段不变，部分提交与恢复按真实行导出。Supervisor核fixed/final`e25b9f14`/merge的node traffic树均`e61c5a3d814a2576fda099639d09939d9f32d385`，shared traffic树均`644d1990ae235af5e65e1e2e05cbbdd61178ba09`，未重跑产品终验。

五产品文件及PM10 README/task、定向catalog共十文件已入main；共享DTO路径归PM10，CSV44行重复owned_paths仅机械同步；N05-F07/N10-F04 input/output/state与N03-F13末句消费状态已同步，Calls/ID/points/owner保持。旧F13 task仅记录当时List交付范围，原证据保留。PM09已通过[#805](https://github.com/wcyws/xui/issues/805#issuecomment-5749442208)收到DTO/时间/空状态及旧#1303措辞精确交接，本机collector现已由#1359交付，外层远程搬运尚未实现。中心F11水位去重/F12资格、生产timer/Agent、完整策略与Push仍独立；不能用三字段readiness替代贡献或用raw-reset ComputeDelta处理旧累计。

PM09 N10-F04已由[#1359](https://github.com/wcyws/xui/pull/1359)合并`4ca131a0`，#1357 CLOSED。`NewTrafficSnapshotCollector(provider).CollectTrafficSnapshot()`一次N05-F07委托，直接返回PM10同一DTO/error；不复制、不重贴node身份、不筛旧累计/解绑行，不改逐行时间或持久值。正常空和真实失败保留，系统readiness与中心账本仍独立。

[PM独立验收](https://github.com/wcyws/xui/pull/1359#issuecomment-5749620204)固定`0b7b645a`，真实Node生产SQLite→同库node.id→CounterRepo/SnapshotTraffic→collector两例PASS0.019s无SKIP；旧client-only/完整四scope/2020不同逐行时间/全部持久字段不变/真实List cause及单次DTO/error直传成立。PM发现未来fixture日期并要求原Worker仅修四日期后独立重验。Supervisor核fixed/final`4cb46a41`/merge的metrics树同为`4447bccc55dfccbd8aebf1e9547a17975b9aa91d`，未重跑产品验收。

[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5749632046)及PM09 README/task、N10-F04两catalog三字段已入main，共六文件；旧#1303禁开发措辞已由owner清除，修复报告保留。两Role自然completed/error=null后分别由owner归档回核，88dd/f2ea和唯一产品分支回收，无遗留债。F06外层、IPC/SSH/production polling、Agent及中心F11/F12仍未接通，不能把本机collector当远程持久链已完成。

C23-F01额度/模式、C23-F03额度/启用/到期持久化均只是部分前置；完整reset/setter/下发仍缺，不发明周期或默认放行，不另派PM00重做2010/2011生产注册。

四字段collection policy与Node严格消费不等于完整额度/资格；C09-F08只有绑定与身份。完整C23-F09须消费真实独立策略、资格与caller同次compiled；依赖未闭合前不启动完整PrepareDeployment/Push，不用空策略或全放行冒充。GetRevision、PM07 Push、节点Apply/真实回报仍为独立后继。

## 2026-09-14 文档修复结果

第二轮限定范围的文档内容修订与复核已完成，证据集中在 [#1303](https://github.com/wcyws/xui/issues/1303) / [#1304](https://github.com/wcyws/xui/pull/1304)。该批合并、main同步及Role/分支回收的终态以#1303最终回执为证据，不从历史状态恢复任务。该文档专项没有产品开发或产品测试；本轮产品推进见上节。

用户优先关注的组织架构、项目框架、Role职责、用户要求与文档规则已全文复核，并核对新建/恢复、共享目录、产品/文档合并、PM归档、Reference与shared ownership等实际执行场景。确定性歧义、入口启动语句与PR模板已修，见[治理结论](REVIEW_2026-09-14_ROUND2.md#全局治理收敛)。这些结论限于报告所列正文和场景；不保证未来零错误，工具状态延迟、漏同步和上下文漂移仍按既有职责处理。

原PM05/17/01/Reviewer/PM00独立修订及后续各领域补漏均有逐项证据；[续批报告](REVIEW_2026-09-14_ROUND2_BATCH2.md)的113份README/task/WEB已全文读取，已确认owner待办全部修正并定向复核。PM06另18份本轮未重读、沿前轮证据，不虚增覆盖；其他批次实际范围见[唯一索引](../archive/README.md#本轮有效审查与修订记录)。1Panel已决离线语义、报告旧待办与五项历史证据入链均已同步。

最终结构验证覆盖全部docs链接/锚点及catalog图；534个Function、788条双向调用边、ownership/points一致。本轮改动合同字段与CSV一致；其余表示存在历史详略差异，未冒称所有合同逐字相等或全部源码审查。新增改动仅文档与PR协作模板，产品缺口仍见下方；三处源码旧注释仅作为范围外建议留报告，没有改产品代码。

## 上轮已交付范围

上一轮限定范围的文档清理已交付：PM04 [#1300](https://github.com/wcyws/xui/pull/1300)、PM06 [#1301](https://github.com/wcyws/xui/pull/1301)清理领域说明；全局 [#1302](https://github.com/wcyws/xui/pull/1302)删除18份失效交接/请求，精简30份Review，修正current、索引、三处错误调用关系与精确消费说明。用户原文、有效合同与必要验证证据保留；本次未修改产品代码或增加功能完成数。

旧共享文档已在仓库外备份并更新，原224项文档差异已消除，不再冻结在06ccb0e3。本地main与远端同步、任务归档/分支回收的最终回执见[Issue #1297](https://github.com/wcyws/xui/issues/1297)。本次范围为相关全局文档和PM04/PM06领域文档，其他PM仅精确引用/消费说明同步，不冒充全仓全文审查；未派遣新的产品任务。

## 已交付能力

| 能力 | 当前边界与主要证据 |
|---|---|
| Controller与通用API | 启动、SQLite、密钥/HTTPS、嵌入SPA、Task读写/列表/重试及Dashboard持久快照装配；[PM00](../pm/PM00/README.md) |
| 持久Draft与绑定读取 | F21/F22真实初始化/保存；PM04显式事务读已供PM17同次冻结，绑定/凭据不复制为第二份Draft真相；[PM17](../pm/PM17/README.md)、[PM04](../pm/PM04/README.md) |
| 配置生成与预览 | 完整typed聚合、CompileNode、raw patch保护与最终Trace已被真实持久预览消费；[PM05](../pm/PM05/README.md)、[PM06](../pm/PM06/README.md)、[#1264](https://github.com/wcyws/xui/pull/1264) |
| 中心读取/保存/编译HTTP | GET、PATCH、compile均接真实Controller/Services/router；分别[#1294/#1296](https://github.com/wcyws/xui/pull/1296)、[#1278/#1280](https://github.com/wcyws/xui/pull/1280)、[#1284/#1286](https://github.com/wcyws/xui/pull/1286)。GET缺行可初始化，F08失败仍保留该初始化；不承诺跨读取快照。保存不推进节点已应用状态，编译不保存Draft |
| 已保存配置校验HTTP | C10-F05/[#1320](https://github.com/wcyws/xui/pull/1320) 经 C02-F19/[#1322](https://github.com/wcyws/xui/pull/1322)、生产装配 [#1324](https://github.com/wcyws/xui/pull/1324) 接通 POST `/api/v1/nodes/{id}/draft/validate`：同次真实 Draft/PM04读取、身份投影与 BuildNodeIR；保留成功warning，配置无效仍以200返回 valid:false/findings，零report运行失败走common错误。只读、不初始化/保存/编译，缺Draft返回404且不插入；Push消费仍待后继；[服务验收](https://github.com/wcyws/xui/pull/1320#issuecomment-5732506449) |
| 同次配置与编译整体 | C10-F06 [#1328](https://github.com/wcyws/xui/pull/1328) 新增 CompileFrozen，保留一次读取的完整源Draft、Bindings/Clients与同次Compiled，原预览HTTP不暴露完整身份；本入口纯读，后继F23/F08已负责持久化，仍非Push，见[PM17](../pm/PM17/README.md) |
| 不可变配置版本持久化 | C01-F23 [#1329](https://github.com/wcyws/xui/pull/1329) 保存显式ID及完整Frozen，migration2009与重复ID不覆盖已验证；repository不生成ID、不代表节点已应用，C10-F08已由#1333消费；见[PM17](../pm/PM17/README.md) |
| 配置版本创建服务 | C10-F08 [#1333](https://github.com/wcyws/xui/pull/1333) 消费同次Frozen、生成ID并调用F23；失败零值且原cause，保存不等于节点应用；见[PM17](../pm/PM17/README.md) |
| 部署Bundle纯组装 | C17-F09 [#1335](https://github.com/wcyws/xui/pull/1335) 接同次revision/compiled与显式opaque policy，真实wire及Node检查/提取通过；无完整策略、SSH或Apply；见[PM06](../pm/PM06/README.md) |
| 独立节点与全局用户策略存储 | PM10 C23-F01[#1341](https://github.com/wcyws/xui/pull/1341)和C23-F03[#1345](https://github.com/wcyws/xui/pull/1345)部分前置：A额度/模式，B额度/启用/可空到期，真实Put/Get与生产2010/2011具备；无业务runtime/完整reset/下发，不计完整Function；[PM10](../pm/PM10/README.md) |
| 单次真实流量采集 | PM10 N05-F01[#1349](https://github.com/wcyws/xui/pull/1349)：真实Core→稳定身份→既有SQLite累计，重开/恢复不重复；贡献出口已接，尚无周期caller/中心账本；[PM10](../pm/PM10/README.md) |
| 持久计数列表读取 | PM10 N03-F13[#1351](https://github.com/wcyws/xui/pull/1351)：已有SQLite全字段只读、scope筛选及稳定顺序；F07已消费；[PM10](../pm/PM10/README.md) |
| 持久累计贡献出口 | PM10 N05-F07[#1355](https://github.com/wcyws/xui/pull/1355)：真实采集累计只读导出，保留逐行时间与四scope；PM09本机collector已消费，尚无外层远程搬运或中心水位入账 |
| 累计贡献遥测collector | PM09 N10-F04[#1359](https://github.com/wcyws/xui/pull/1359)：同一共享DTO/error只读委托，真实SQLite验收通过，外层和传输待接 |
| 单运行配置基础 | Bundle v2、目标检查、运行状态存取/IPC、服务绑定、Core启动与VLESS热移除已交付；[PM07](../pm/PM07/README.md)、[PM08](../pm/PM08/README.md)。这些基础不等于完整Apply或资格执行 |

最近GET装配的[PM独立验收](https://github.com/wcyws/xui/pull/1296#issuecomment-5660742091)与[最终包](https://github.com/wcyws/xui/issues/17#issuecomment-5660775887)证明真实SQLite初始化、既有完整Draft不变、绑定视图和错误后的初始化保留/reopen；验收与merge产品树一致。adapter三项注入依赖测试的边界及更正见[PM17证据](https://github.com/wcyws/xui/issues/1253#issuecomment-5660603270)，不冒充生产集成。

2026-09-20 实现覆盖估算为 **552/1571功能点（35.1%，约三分之一）**，对应 **202/534个Function（37.8%）**。依据[固定基线](PROGRESS_2026-09-13.md)的181项/479点，定向核对其后main合并历史与current catalog，新增21个原未计入Function共73点；既有Function的补强/装配与文档不重复计数；此前#1341/#1345仅为C23-F01/F03部分持久前置，不增加完成数；前轮#1349完整N05-F01与#1351完整N03-F13新增2项/7点，前轮#1355完整N05-F07新增1项/3点，本轮#1359完整N10-F04新增1项/3点。当前ID/点数分母与基线一致，此前增量见[#1336](https://github.com/wcyws/xui/issues/1336)，前轮增量见[#1346](https://github.com/wcyws/xui/issues/1346)，前轮见[#1352](https://github.com/wcyws/xui/issues/1352)，本轮见[#1356](https://github.com/wcyws/xui/issues/1356)。这是继承基线的实现覆盖估算，未重做全仓逐项验收，不能换算成完整用户流程完成率；完整策略、Push/Apply与回报、流量账本及相关UI仍未闭环。

## 尚未闭合的主链

1. 其余Draft编辑/差异入口、UI与真实Profile来源；缺Profile时应保留真实解析错误。已有GET/PATCH/validate/compile不得重复派遣；模型校验不等于compiler对Core/API/raw patch的检查或Push接入。
2. PM03→PM01同源Agent API配置传写；已有Agent config reader不能替代上游来源。
3. PM17配置冻结/版本创建、PM06纯Bundle组装已交付；PM07完整策略装配/Push编排、PM08节点Apply、限制重施加、真实运行回报与中心已应用确认。上传、检查、policy落库或unknown均不能冒充成功。
4. PM10同次编译产物/身份/资格消费、限制评估执行、跨节点贡献账本与资格同步，以及生产Agent装配。节点计数与四字段采集policy存储已有；中心A额度/模式及全局B额度/启用/到期repository与生产2010/2011已交付；单次采集、计数列表及贡献出口已交付；周期调用、重置、完整setter、账本及资格仍缺，不能混为同一存储能力。

5. PM01 Agent健康查询的组件unhealthy结果尚未符合成功data保留目标：provider返回partial与error，公共IPC错误响应丢弃partial。目标仍以[API合同](../catalog/API_COMMANDS.md)和[PM01](../pm/PM01/README.md)为准；9月14日文档专项只记录差距，后继按实际依赖选择。

上述是产品缺口，不是恢复旧stack的任务队列。下一产品任务须按真实依赖和本轮明确范围选取，不从已结束文档专项的旧待办直接派遣。

## 协作与保全

Zcode公开协议继续启用；Supervisor/PM在自然调度和收口按[协议](ZCODE_COLLABORATION.md)查询返回及Reserve触发，不因队列空制造工作。#291/#1265已验收并合入mirror，不重接。前轮采集/列表回执见#1346；本轮N05-F07是主线必需provider且涉及共享合同，不可投递。#287无新accepted Reference ID；#288本片只交付流量DTO，尚无新的Dashboard/Nodes/Task已验收provider或PM09外层消费；#289无PM16资产brief，#292无formatter/version变化。PM短回执与公开返回已fresh核对。前轮A/B存储回执见[#1342最终包](https://github.com/wcyws/xui/issues/1342#issuecomment-5749081729)。前轮F08/F09回执见#1330/#1332/#1334。前轮F06/F23证据见#1325、#1327和#208。

本地main在自然收口后与origin/main同步；存在他人未交付修改时先确认归属。c002曾在前任最终检查时目录缺失，已从完整校验归档恢复；本轮已核目录/锁/HEAD与tracked clean。原ref/完整归档、PM17六个preservation refs及旧stack依赖仍按明确保全要求保留，不能因旧说明删除而清理实体，也不能声称目录始终存在。具体保全证据由[既有公开记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)定位；使用前核对，历史任务状态不作为执行指令。
