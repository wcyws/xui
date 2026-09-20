# XUI 当前状态

最近核对：2026-09-20。Git/GitHub/Role与代码使用前fresh查询；本页保留当前能力与依赖，不保存逐轮调度日志。

## 当前接管

2026-09-20 依默认自动交接规则继续主线，协调[#1356](https://github.com/wcyws/xui/issues/1356)。Supervisor `01a0be9b-a87d-7153-b70f-8f900d38a89d` 在 assigned 800f 完成唯一启动链、完整交接及定向产品/架构/catalog/provider核对，实际Astra/medium、danger-full-access/never、自有环境及gh/sudo。接管时fetch后HEAD/main/origin/main=`fb2552747e8e0c749e35b8d6e4bde4f65c3176f9`，clean。

前任 `01a0be7c-1e49-7a30-90ab-1d0b2a3f8ed5` 最新turn自然completed/error=null，已确认继任启动，有最终包且无活动工作，已原生归档回核；clean/detached 4a62回收。[完整委派与接管证据](../archive/2026-09-20_USER_TELEMETRY_CONSUMPTION_TAKEOVER.md)。前轮全局#1353正常MERGED/#1352 CLOSED；旧#1348平台CLOSED/merged=false但真实Git已集成，不重复交付。

N05-F07 #1355已交付；其同一DTO已由PM09 N10-F04 [#1359](https://github.com/wcyws/xui/pull/1359)消费，#1357 CLOSED。PM09 `01a0be9d-fd76-7ff2-b980-8ad0aab8d4fe` 已提交[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5749632046)，latest turn自然completed/error=null后原生归档回核；clean f2ea回收，Worker88dd和唯一产品分支由PM先行回收。该片收口时main/origin/main已ff同步至merge `4ca131a0`。共享DTO永久归PM10，外层快照归PM09，Supervisor未重跑产品终验。

PM09 N10-F01 [#1361](https://github.com/wcyws/xui/pull/1361)已合并、#1360 CLOSED，产品main/origin/main已ff同步至`71b8be35`。PM `01a0beac-4d56-7162-a6b3-83aaed762b70` 已提交[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5749752428)，latest turn自然completed/error=null后原生归档回核；clean 1c16回收。Worker a8ba与唯一产品分支由PM收口。本轮全部已派Role自然最终返回，没有待恢复或待验收任务。

本任接管资料和两轮协调后已停止新增Function调度，现完成六份全局文档唯一[#1358](https://github.com/wcyws/xui/pull/1358)收口后自动交接。继任fresh接管后持续主线，不把本任冻结当禁令；不因接管立即再次交接。系统/流量collector和running-config collector已存在，完整F06仍须按真实Core/证书provider和Reference确定剩余最小依赖，不直接打包外层、IPC/SSH/polling或中心账本。Supervisor未实现、终验、返修或合并产品；c002/锁、六preservation refs、旧branches/stack/bundle继续严格保全。

## 当前产品推进

PM09 N10-F04已由[#1359](https://github.com/wcyws/xui/pull/1359)合并`4ca131a0`，#1357 CLOSED。`NewTrafficSnapshotCollector(provider).CollectTrafficSnapshot()`一次N05-F07委托，直接返回PM10同一DTO/error；不复制、不重贴node身份、不筛旧累计/解绑行，不改逐行时间或持久值。正常空和真实失败保留，外层Snapshot、IPC/SSH/production polling、Agent及中心F11/F12仍未接通。

[PM独立验收](https://github.com/wcyws/xui/pull/1359#issuecomment-5749620204)固定`0b7b645a`，真实Node生产SQLite→同库node.id→CounterRepo/SnapshotTraffic→collector两例PASS0.019s无SKIP；旧client-only/完整四scope/不同逐行时间/全部持久字段不变/真实List cause及单次DTO/error直传成立。PM修正四个未来fixture日期后独立重验。Supervisor核fixed/final`4cb46a41`/merge的metrics树同为`4447bccc55dfccbd8aebf1e9547a17975b9aa91d`，未重跑产品验收。[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5749632046)及PM09 README/task、N10-F04两catalog三字段已入main，旧#1303禁开发由owner清除，修复报告保留；Role/资源已自然收口。

N10-F01 [#1361](https://github.com/wcyws/xui/pull/1361)已交付`CollectSystemMetrics() SystemMetrics`：Linux八段单次观察，CPU调用内100ms，容量和逐网卡累计bytes、uptime秒、kernel release；根文件系统仅`/`，全部接口含loopback/virtual分别报告。失败段nil并保留Unavailable原因，成功段和真实0保留；邻近读取不承诺统一原子时间，无缓存/EMA/后台/公网探测。新增gopsutil/v4 v4.26.8及go-sysconf v0.3.16/numcpus v0.11.0，旧依赖和checksum未改。

[PM独立验收](https://github.com/wcyws/xui/pull/1361#issuecomment-5749730850)固定`d8589dbb`：两项定向测试PASS0.209s、无SKIP，真实missing-proc错误保留原因且无关段成功；临时只读native-source验证PASS0.108s，采样101.634676ms、内存/swap/根盘总量及kernel/uptime匹配，三网卡累计位于前后读数之间。该临时证明可从公开验收重现，不新增产品测试文件。Supervisor核fixed/final`f3c8a35b`/merge `71b8be35` metrics树同为`da9b4e144a71ff2a375b8bf1e2eccdb890be5307`，go.mod/sum亦相同；final/merge整树一致，未重跑终验。

[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5749752428)记录九文件范围、README/task及N10-F01两catalog三字段，27链接与字段镜像检查通过。产品无需返修，PM修正task中过度表述的测试说明；最初PR正文shell格式错误已在原PR纠正。合并API502/in-progress后，PM在assigned cwd fresh核accepted head/base并执行正常双父Git merge、非强推main；GitHub已确认同一merge与Issue关闭，没有遗留平台状态歧义。Role和资源已自然收口。

已交付的真实采集[#1349](https://github.com/wcyws/xui/pull/1349)、持久列表[#1351](https://github.com/wcyws/xui/pull/1351)、贡献出口[#1355](https://github.com/wcyws/xui/pull/1355)是F04的真实来源，不重复实施或终验。F07 [PM验收](https://github.com/wcyws/xui/pull/1355#issuecomment-5749483884)与[最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5749514096)证明同次compiler双入口同用户真实Core→SQLite→出口、纯读/reopen与部分提交；PM10永久唯一拥有共享TrafficContributionSnapshot，PM09直接消费并拥有外层。node两total为inbound-total/outbound-total；client lifetime、本地cycle和中心B周期分开。逐行UpdatedAt只是持久写入时间，source不证明Core在线/完整采集/新鲜度；正常node:null/三[]不是ready或确认零用量，缺node和已解绑client行仍保留。raw/boot不输出不改变。

中心F11后继仅从同一nodeID+ClientID的lifetime水位计新增，旧/重复累计不能倒退水位或用raw-reset ComputeDelta重加，不按boot/revision/新绑定另开账；node/inbound/outbound不能再扣用户B。B reset保留lifetime/raw/水位，迟报新增按中心收到时间计新周期，不能按UpdatedAt回填。PM09 latest/readiness或图表不是账本；90秒readiness阈值不得用于丢弃未入账旧累计。Relay producer仍须保证managed service identity不进入普通client maps，本轮不宣称完整Relay计量。

上游同次Frozen、typed NodeRevision、C10-F08及纯Bundle均已交付；A节点额度/模式与B用户额度/启用/可空到期repository和生产2010/2011已具备，见下方能力表与对应PM证据，不重做迁移注册。A/B仍缺完整setter/reset/资格/下发，0仅保存、nil到期不定义资格。四字段collection policy不等于完整额度策略；完整C23-F09需真实独立策略/资格和caller同次compiled，不能空策略或全放行。生产timer、应用后maps匹配、完整Push/Apply与运行确认仍独立。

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
| 本机系统指标 | PM09 N10-F01[#1361](https://github.com/wcyws/xui/pull/1361)：真实Linux八段单次观察、分段unavailable，系统网卡累计不代表Core流量或用户B账本；完整外层/传输待接 |
| 单运行配置基础 | Bundle v2、目标检查、运行状态存取/IPC、服务绑定、Core启动与VLESS热移除已交付；[PM07](../pm/PM07/README.md)、[PM08](../pm/PM08/README.md)。这些基础不等于完整Apply或资格执行 |

最近GET装配的[PM独立验收](https://github.com/wcyws/xui/pull/1296#issuecomment-5660742091)与[最终包](https://github.com/wcyws/xui/issues/17#issuecomment-5660775887)证明真实SQLite初始化、既有完整Draft不变、绑定视图和错误后的初始化保留/reopen；验收与merge产品树一致。adapter三项注入依赖测试的边界及更正见[PM17证据](https://github.com/wcyws/xui/issues/1253#issuecomment-5660603270)，不冒充生产集成。

2026-09-20 实现覆盖估算为 **555/1571功能点（35.3%，约三分之一）**，对应 **203/534个Function（38.0%）**。依据[固定基线](PROGRESS_2026-09-13.md)的181项/479点，定向核对其后main合并历史与current catalog，新增22个原未计入Function共76点；既有Function的补强/装配与文档不重复计数；此前#1341/#1345仅为C23-F01/F03部分持久前置，不增加完成数；前轮#1349完整N05-F01与#1351完整N03-F13新增2项/7点，前轮#1355完整N05-F07新增1项/3点，本轮#1359完整N10-F04和#1361完整N10-F01新增2项/6点。当前ID/点数分母与基线一致，此前增量见[#1336](https://github.com/wcyws/xui/issues/1336)，前轮增量见[#1346](https://github.com/wcyws/xui/issues/1346)，前轮见[#1352](https://github.com/wcyws/xui/issues/1352)，本轮见[#1356](https://github.com/wcyws/xui/issues/1356)。这是继承基线的实现覆盖估算，未重做全仓逐项验收，不能换算成完整用户流程完成率；完整策略、Push/Apply与回报、流量账本及相关UI仍未闭环。

## 尚未闭合的主链

1. 其余Draft编辑/差异入口、UI与真实Profile来源；缺Profile时应保留真实解析错误。已有GET/PATCH/validate/compile不得重复派遣；模型校验不等于compiler对Core/API/raw patch的检查或Push接入。
2. PM03→PM01同源Agent API配置传写；已有Agent config reader不能替代上游来源。
3. PM17配置冻结/版本创建、PM06纯Bundle组装已交付；PM07完整策略装配/Push编排、PM08节点Apply、限制重施加、真实运行回报与中心已应用确认。上传、检查、policy落库或unknown均不能冒充成功。
4. PM10同次编译产物/身份/资格消费、限制评估执行、跨节点贡献账本与资格同步，以及生产Agent装配。节点计数与四字段采集policy存储已有；中心A额度/模式及全局B额度/启用/到期repository与生产2010/2011已交付；单次采集、计数列表及贡献出口已交付；周期调用、重置、完整setter、账本及资格仍缺，不能混为同一存储能力。

5. PM01 Agent健康查询的组件unhealthy结果尚未符合成功data保留目标：provider返回partial与error，公共IPC错误响应丢弃partial。目标仍以[API合同](../catalog/API_COMMANDS.md)和[PM01](../pm/PM01/README.md)为准；9月14日文档专项只记录差距，后继按实际依赖选择。

上述是产品缺口，不是恢复旧stack的任务队列。下一产品任务须按真实依赖和本轮明确范围选取，不从已结束文档专项的旧待办直接派遣。

## 协作与保全

Zcode公开协议继续启用；Supervisor/PM在自然调度、等待和收口按[协议](ZCODE_COLLABORATION.md)查询返回及Reserve触发，不因队列空制造工作。#291/#1265已验收并合入mirror，不重接。本轮F04与F01均为主线必需collector，不能投递；#287无新增Reference manifest ID，#288未新增已验收Dashboard/Nodes/Task DTO或可选语料消费价值，#289无PM16资产brief，#292无formatter/version变化。PM短回执已核，公开返回在自然监控时fresh查询；本记录不代表实时后台通知。两片及全局收口以[#1356](https://github.com/wcyws/xui/issues/1356)和对应PM最终包为证据。

本地main在自然收口后与origin/main同步；存在他人未交付修改时先确认归属。c002曾在前任最终检查时目录缺失，已从完整校验归档恢复；本轮已核目录/锁/HEAD与tracked clean。原ref/完整归档、PM17六个preservation refs及旧stack依赖仍按明确保全要求保留，不能因旧说明删除而清理实体，也不能声称目录始终存在。具体保全证据由[既有公开记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)定位；使用前核对，历史任务状态不作为执行指令。
