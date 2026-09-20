# 证书观察交付后的节点快照外层自动接管

## 完整委派原文

原文完整保全；历史状态只作线索，执行以current与fresh事实为准。

```text
<codex_delegation>
  <source_thread_id>01a0bf0d-9250-7f11-9429-96f8ab6f6a81</source_thread_id>
  <input>你是XUI新正式Supervisor，已授权自动继任并持续主线，无需再次开始。先从App实际assigned cwd按唯一启动链fresh接管，不因接管立即再次交接。完整读最终回执 https://github.com/wcyws/xui/issues/1371#issuecomment-5750390343 和 /tmp/xui-supervisor-cert-snapshot-handoff-1371.md，以及docs/archive/2026-09-20_USER_CERT_SNAPSHOT_TAKEOVER.md完整原文/两产品/自然收口证据。最近main f028dc41be8022facac865d92558aed59ea588a5仅线索，必须fetch。旧Supervisor01a0bf0d-9250-7f11-9429-96f8ab6f6a81此后仅等你实际启动，不再编辑调度；你先报告接管，再确认其latest turn自然completed/error=null且无活动工作后归档，不能在其等你启动时归档。其assigned2997归档后fresh clean/detached可回收，c002严禁回收。完整交接：

# XUI Supervisor：证书观察链交付后的自动接续

用户默认裁决“除非我说手动交接, 不然一律自动交接”持续有效。本次新正式Supervisor已授权自动继任并持续主线，无需用户再次开始，不因接管立即再次交接。本任已完成PM12真实读侧、PM09同DTO遥测消费两项产品交付；接管与两链协调资料累积后停止新增调度，等待所有已派Role自然最终返回并持久化收口。以后确需交接仍先停止新增调度、等待已派Role自然返回、持久化，再原生创建并核验继任实际启动，不能只给提示词或排队回执。

从App实际assigned cwd/docs/README.md走唯一启动链：USER_REQUIREMENTS→USER_DIALOGUE索引→archive索引→routes/SUPERVISOR→SUPERVISOR_REMINDER/STATUS→fresh Role/Git/GitHub/catalog/必要代码。完整读本包、#1371最终回执、docs/archive/2026-09-20_USER_CERT_SNAPSHOT_TAKEOVER.md的完整委派/接管/两产品/自然收口证据。必须fetch，最近main f028dc41be8022facac865d92558aed59ea588a5只是线索。只在实际assigned cwd编辑，不回/work/xui编辑、不另建替代工作区；共享main正常ff同步按GITHUB。

Supervisor/Reviewer/PM实际gpt-6-astra/medium、danger-full-access/never，当前Linux用户自有HOME/CODEX_HOME/gh/sudo。本任capi HOME=/home/capi、CODEX_HOME=/home/capi/.codex。Worker默认Luna/max，所属PM实证不可用才同任务Terra/max并记录原因，不重复创建无回复任务。Supervisor保持轻量，只管理正式PM/Reviewer、全局文档和生命周期，不创建管理Worker、不实现/终验/返修/merge产品。下级提示写全唯一链、Role route/current、精确代码文档allowlist、必要历史、各Role own current/route/index/历史责任、冲突上报、模型权限和自有环境。普通技术先真实Reference自主择优；真正产品取舍、范围冲突或未授权业务删除才问用户。多轮Role通信后自检职责漂移，不把局部结论当全局指令。

## 本任接管与全局终态

本任01a0bf0d-9250-7f11-9429-96f8ab6f6a81，host remote-ssh-codex-managed:capi，assigned2997；初始fetch HEAD/main/origin/main=47d87c3b。前任01a0bef3-1a6a-7f13-9a2d-74199702e8c0 latest01a0bef3-1ccf-7ad2-b246-ffeda954ec05自然completed/error=null；先报告接管再归档回核，clean/detached e1dd定向回收。c002未动。

唯一全局#1371 CLOSED / #1372 MERGED。final b9901aacf516ff0ecead01e6a8dce98a5dd4b8f0，merge f028dc41be8022facac865d92558aed59ea588a5；final/merge整树c1d7474563b86c5ac208d303e8e3d01e6044a5f6一致。正常GitHub merge成功；六全局文档allowlist、完整委派逐字保全、184本地链接/锚点及diff检查通过。HEAD/main/origin/main均f028dc41，assigned2997 clean/detached，共享main已ff同步、tracked clean。唯一文档本地/远端branch及精确tracking ref已回收。Supervisor未做产品终验。

## PM12 N09-F07真实证书读侧

#1373 CLOSED / #1374 MERGED，merge3b74fa3f121a4db971761783cbc1a8c06fd3ff6f。fixed6ac18feaeac5ec298a8d15235e4c13d54008f533，Worker final9071e3deadf3bf231f09cda13339984655544d92，finalf5eb37642ac21b7b5affc24e06ad3f4629557821。cert tree9652a67b0de3e66c435bff2aecb570bc65823ea3一致，final/merge整树dff1c228086bacf03aadff6eb2ef496ea3aa89d8一致。
验收及复现overlay：https://github.com/wcyws/xui/pull/1374#issuecomment-5750256702
最终：https://github.com/wcyws/xui/issues/1030#issuecomment-5750283006

NewCertificateSnapshotReader(meta *core.MetaRepository).GetCertificateSnapshot() ([]cert.CertificateSnapshot,error)。DTO ProfileID/CertificatePath/DNSNames/NotAfter/LastResult，LastResult复用InstallationResult；PM12永久owner在现有cert包。一次真实GetMeta读取F05生产的cert.installations、按profile排序、读取明确关联PEM/fullchain，当前leaf提供DNSNames/NotAfter。无记录非nil空；Meta/decode/read/parse失败nil+CertificateSnapshotError{ProfileID,Step,Err}，Unwrap保原cause，无部分成功。不读取key、不写状态/缓存/扫描/retry/后台/恢复，不推断签发/续签/Core-loaded/ready。

独立6定向PASS0.099s、1overlayPASS0.017s无SKIP；真实F05→生产Node migration/Meta→F07。query_only使后续真实安装持久失败，F07仍显示新PEM但保旧LastResult；私钥删除仍可读、JSON/文件不变、reopen、缺文件和具体SQLite cause验证。DB/文件观察非原子，未持久尝试不冒称已记录；没有CA/DNS/生产安装或完整ACME证明，不复验F05全部矩阵。七文件：cert三个新增文件、PM12 README/F07task、两个catalog仅F07五字段；534项与原calls/callers/F07→F04不变。README Reference旧restart-only已由owner修正。

PM latest01a0bf0f-4e89-7202-b341-d9c3351c0835自然completed/error=null且完整包后，PM01a0bf0f-4c9a-74d2-8a29-72f6cdf8b004已归档回核、clean/detached a047回收。Worker01a0bf11-a018-7c90-adfd-6e5a93676531实际Luna/max，latest01a0bf11-a2b2-7c71-a060-1fda275d6bd2自然completed/error=null，由PM归档回核、898b和唯一产品分支/tracking ref回收。PR REST合并502/in-progress且fresh实际未合并后，PM在assigned cwd正常双父Git merge+非force push main，GitHub确认同SHA MERGED；不是Supervisor产品merge。

## PM09 N10-F05同DTO证书collector

#1375 CLOSED / #1376 MERGED，mergedb93e933b31cc0e8f582ea2a681167469f3a174a。fixed4aba2b8cc59cebc1094445626c5879910483dfbe，Worker final442a8f42c2a866d8da9d5d5dc9c6ed41b3f5ae38，final9a8665bc575013ac66e8de63bd24576372b72b91。metrics treefde95b6a8a7667bde6fddd2f02b6a5ccaeb6cf69一致，final/merge整树060de3c3228a9344949bb1ac1aa319dedac47208一致。
验收：https://github.com/wcyws/xui/pull/1376#issuecomment-5750347263
final head审查：https://github.com/wcyws/xui/pull/1376#issuecomment-5750360771
最终：https://github.com/wcyws/xui/issues/805#issuecomment-5750368332

NewCertificateSnapshotCollector(provider CertificateSnapshotProvider).CollectCertificateSnapshot() ([]cert.CertificateSnapshot,error)，provider.GetCertificateSnapshot()一次原样委托，返回同一切片与error；不复制DTO/包装或吞错，不猜Meta key/扫文件/读私钥。caller注入同库真实F07。PM12永久拥有DTO/error/result，PM09拥有collector和后续外层，不为遥测复制证书真相。

PM独立2项PASS0.018s无SKIP：真实F05→生产Node SQLite/Meta→F07→collector，实际字段、正常非nil空、query_only只读/reopen、缺文件与具体SQLite cause，另最小一次调用/原切片与error身份。无finding/返修。六文件：metrics/certificate_snapshot.go及test、PM09 README/task、两个catalog仅N10-F05五字段；534项/调用边不变。README旧F02-current和producer尚缺已清理，F01/F02/F03/F04及其证据限制、旧累计/B边界保留。只证明本机collector，不是F06/IPC/SSH/polling/Agent/full ACME/Core-ready。

PM01a0bf22-54f6-70a3-82c1-92b26b18c1c7 latest01a0bf22-570c-7bc0-bead-ebc60d83838b自然completed/error=null且完整包后已归档回核；clean/detached efbb及非保全ignored Reference/Serena缓存回收。Worker01a0bf24-8fb4-7f00-aebc-bfd1c8f65508实际Luna/max，latest01a0bf24-91c2-7561-ac36-bdcacaf119a6自然completed/error=null，由PM归档回核；9c4e/唯一产品branch和精确tracking ref回收。无待返回、待验收、返修或恢复Role，不恢复这些已交付任务。本轮没有重复派Reviewer。

## 下一最小主线

自然候选PM09 N10-F06 BuildNodeSnapshot外层，现F01系统/F02Core/F03运行配置/F04流量/F05证书collector均已交付。必须fresh查current/catalog/实际provider及Reference，具体DTO、每段duration/error、同DTO消费和最小可运行证明由owning PM自主冻结，不先让用户设计普通Go字段。现catalog仍粗粒度“全部采集器→NodeSnapshot，每段duration/error”；本任没有冻结外层实现。需明确唯一catalog集成者/精确allowlist，不能顺手改其他未实施函数。若实际发现跨PM/shared/ownership或架构冲突才定向Reviewer，不把Reviewer当普通PR审批层。

现Controller persisted telemetry.NodeSnapshot是node_id/state/observed_at三字段readiness，不能当成完整Node采集DTO或未经判断覆写。F06应复用真实五来源及各自空/失败边界，不能伪造provider、以空数据宣称ready、吞真实错误或把多源观察说成原子。生产N10-F07/IPC/SSH/polling/Agent、完整ACME/限制/中心B账本仍独立；不要一包实现整链。新Supervisor持续主线，不继承本任停止新调度。

Reference依据仍可复用定向Review https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665 ，它是依赖/owner判断，建议的F05/F07/N10-F05已全部交付，不重做；完整F06等边界不变。acme.sh181425b3c8373ca23c0664948b97edf5ed84e9c5、lego30c97b159cd7c595b01fdddecec41507cc8f75e3的精确文件/行/采用拒绝在Review及PM task。新问题先实读适用Reference，未缓存不是无参考。

## 沿用关键边界与保全

N09-F05 #1370真实文件安装已交付不重做：PM12 cert.installations索引、InstallationResult与恢复上下文唯一owner；candidate与固定目标分开，文件对/SQLite非跨介质原子，caller负责串行/备份生命周期/外层恢复。成功只表示文件和相应记录成功；持久失败旧JSON只代表最近持久事实，域名/到期从当前PEM读取。既有N09-F06仅restart leaf，完整ACME/恢复/限制重施加仍缺。原安装验证FS故障限替换前staging，第二rename部分flags仅代码核对，未作故障注入；不追加无需求矩阵。

N10-F02 Core指标systemd成功/IPv6证据限制沿STATUS/原#1363：当前容器非systemd，成功时间/重启值是协议fixture，真实Core/socket为IPv4。不宣称真实服务部署/完整生命周期。N10-F01近邻只读八段系统观察不代表用户流量。

PM10独占contracts/traffic/snapshot.go与B账本，PM09同DTO搬运；node两total非用户上下行，逐行UpdatedAt不证明在线/freshness/原子批次，空node/[]非ready或确认零用量，旧累计/解绑行保留。F11按nodeID+ClientID lifetime水位只计新增，不raw-reset重加；B reset保lifetime/raw/水位，迟报按中心收到时间计新周期，90秒readiness不得丢弃未入账旧累计。A/B repository和2010/2011、Frozen/typedRevision/C10-F08/纯Bundle均已交付不重做；完整资格不能空策略/全放行。PM08旧#1303措辞仍交真正owner自然intake，不专门找活。

严格保全/home/capi/.codex/worktrees/c002/xui及锁、六refs/pm17-preserve、旧branches、/tmp/xui-pm17-f21-preservation/old-stack.bundle。c002曾缺失后恢复；本任核目录/锁/HEAD与trackedclean、六refs/bundle，未重做全字节校验。禁止广泛prune或旧stack merge/rebase/delete。fresh35个Open PR，其余无Open PR远端仅公开docs-mirror与明确保全的三个旧PM17分支；不要当孤儿。Dependabot#1362/#1052及其他有Open PR分支保留。

完整读已启用ZCODE_COLLABORATION；自然调度/等待/收口fresh核公开返回与相关Reserve并交owner验收，回执published或none具体原因，不专门找活、不宣称后台通知。本轮读侧和collector主线必需不可投；#287无新manifest ID，#288无新Dashboard/Nodes/Task DTO独立语料价值，#289无brief，#292无formatter/version。末次四公开队列无返回项，后继仍fresh查。

继承实现覆盖567/1571点36.1%、207/534项38.8%，本轮净增2项/6点；不是端到端完成率。全局文档/本包在创建继任前完成；此后本任仅核验继任实际启动，不再编辑/调度。你先fresh接管报告，再确认本任latest turn自然completed/error=null且无活动工作后归档；不能在本任等你启动时归档。assigned2997无保全要求，归档后fresh clean/detached可回收，c002严禁回收。把自己的接管和本任归档沿自己的唯一全局Issue/branch/PR持久化。
</input>
</codex_delegation>
```

## fresh接管与前任自然收口

2026-09-20 本任 `01a0bf33-e30f-7290-8f28-f56ffe6a781d` 在 App assigned d614 fresh自动接管，实际 Astra/medium、danger-full-access/never，capi自有HOME/CODEX_HOME及gh/sudo已核。fetch后HEAD/main/origin/main为f028dc41。完整委派与证据见[节点快照接管专题](2026-09-20_USER_NODE_SNAPSHOT_TAKEOVER.md)，唯一全局链[#1377](https://github.com/wcyws/xui/issues/1377)。

先报告接管，再确认前任01a0bf0d latest01a0bf0d-951e-7bb1-acb2-9e0110c180eb自然completed/error=null、无活动工作，原生归档及列表回核；assigned2997 fresh clean/detached后定向回收。c002目录/锁/HEAD与tracked clean、六preservation refs和bundle存在已核，旧分支保留；不做广泛prune或声称重做完整字节校验。

前任证书读侧[#1374](https://github.com/wcyws/xui/pull/1374)、同DTO collector[#1376](https://github.com/wcyws/xui/pull/1376)及全局[#1372](https://github.com/wcyws/xui/pull/1372)已fresh确认MERGED；[完整最终包](https://github.com/wcyws/xui/issues/1371#issuecomment-5750390343)与临时交接逐字一致。已收口Role不恢复，证书安装/读侧/consumer不重做。

正式PM09 `01a0bf36-d195-78f2-801b-ef1389b4c5d0` 已在App assigned4116启动唯一N10-F06单次节点快照组合。复用现有系统/Core/运行配置/累计贡献/证书五来源，保留各段耗时、成功/正常空/失败与来源内部Unavailable；具体最小Go接口由PM实际Reference/provider后冻结。PM09永久拥有外层并唯一集成两catalog仅F06五字段，原调用边/534项不变。PM自行创建管理Worker、验收/返修/合并产品；Supervisor只核高层证据和生命周期。

现中心三字段readiness Snapshot不作为完整Node采集DTO或覆写目标；不以空数据断言ready、不吞真实错误、不将多源观察说成原子，不复制PM10流量或PM12证书真相。F07/IPC/SSH/polling/Agent、完整ACME/限制和中心B账本仍分片实现。继任持续主线，不继承前任冻结、不因接管立即交接。

## 本片职责与允许范围

Supervisor唯一全局分支`codex/supervisor-node-snapshot-1377`，只改六全局文档；PM09独立Function Issue/branch/PR。PM产品仅metrics/node_snapshot.go及test，必要同包DTO文件由其冻结后精确回报；PM09 README/F06task，两catalog仅F06签名/input/output/state/error，禁止扩其他Function/shared/migration/依赖或既有采集器产品。普通技术Reference后由PM自主择优，真实产品/ownership冲突再上报。

最小证明消费真实五来源及生产Node SQLite/Meta/运行状态/流量和F05安装→F07→collector；保留真实空/失败、独立成功段、同DTO/cause/耗时。当前非systemd与历史IPv6fixture限制保留，不宣称完整生产Agent、远程传输或业务ready。

Zcode：none（主线必需外层不可投；相关Reserve无新增manifest ID、已验收Dashboard/Nodes/Task DTO独立语料价值、PM16brief或formatter/version触发）。自然节点fresh查公开返回，不声称后台通知。

## PM09冻结与实际启动

PM启动短包及本地rollout交叉核实assigned4116，actual Astra/medium、danger-full-access/never，capi own HOME/CODEX_HOME/gh/sudo；fetch source f028dc41。唯一[Function #1379](https://github.com/wcyws/xui/issues/1379)，分支`codex/pm09-n10-f06-build-node-snapshot`，冻结76151dfb已推送。

`BuildNodeSnapshot(ctx, NodeSnapshotCollectors) NodeSnapshot`同步F01→F05各一次，五typed `SnapshotSection{Value,Duration,Err}`。F03-F05原值与exact error，F01/F02 outer Err=nil但内部Unavailable原样，不能推导ready。本片是Go调用合同，无wire编码、统一时间或identity推断。两新增产品文件，PM09 README/task与两catalog仅F06五字段，534项/原调用边不变。

PM实读3x-ui2730e4d的server.go Status/GetStatus（67-142、462-676），采用具名独立组合，拒绝零值吞错、cache/history/public-IP。PM09旧F05执行状态在自己分支已修为已交付与F06 current；main副本不作为重复派遣依据。Worker创建及实际模型权限启动验收由PM负责，Supervisor不越级管理。

Zcode: none（#287没有新增accepted Reference ID；#288仅本地Go外层，未形成accepted稳定Dashboard/Nodes/Task DTO或独立语料需求；#289无PM16brief；#292无formatter/version；本片为主线依赖不可投）。PM短回执与Supervisor自然节点fresh事实一致。

PM补包确认Worker `01a0bf3a-0aa5-7f40-ad12-a5bd3c7a649d` 已在assigned9b10实际启动，Luna/max、danger-full-access/never，自有环境；无fallback或重复创建。PM已将启动与本Function catalog同步于c4dd5f49，唯一产品[PR #1380](https://github.com/wcyws/xui/pull/1380)，由PM负责固定提交独立验收及完整生命周期。

## N10-F06交付及自然终态

N10-F06 [#1380](https://github.com/wcyws/xui/pull/1380)已合并40f41f8b，#1379 CLOSED。[独立验收](https://github.com/wcyws/xui/pull/1380#issuecomment-5750483090)三项PASS/0SKIP/0.598s与[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5750497059)完整。真实五来源同步各一次，typed Value/Duration/Err保留原DTO、正常空、内部Unavailable与exact cause，独立成功段不因其他段失败丢失；只读近邻观察，无ready/统一时间/缓存或wire编码。六文件、534项及原调用边不变。

Worker fixed/final59bab169；PM fixed60074e2b；finalfc3d1d37；merge40f41f8b。metrics树6dd3cad44f14fcf0805b6caa639d4ebdbcf1ca74一致，final/merge整树d20ed62c1067f1f21e12803a346396455a37e744一致。Supervisor fresh核MERGED/CLOSED、实际六路径及真实F06调用五collector，只核高层，不重跑产品终验。PM独立三例的真实来源/空/错误/只读及cause边界见公开验收；证书和流量原owner不变。

PM09 F06任务01a0bf36 latest01a0bf36-d42d-7fb1-83d6-7c21b44d0c23自然completed/error=null且完整包返回后已归档回核，clean/detached4116定向回收；Worker9b10和唯一产品分支由PM收口。共享main已正常ff同步40f41f8b。Supervisor只核高层/树/公开证据，没有产品终验。

新正式PM09 `01a0bf47-b60c-79f1-815d-eea9dd6809fc` 已在assigned50c4实际启动N10-F07结构化快照出口，actual Astra/medium、danger-full-access/never与自有环境按启动链核验。仅复用F06、绑定真实collector并返回同一Go DTO；具体最小方法/constructor由PM实读Reference/provider后冻结，catalog唯一集成仍只F07五字段。产品仅metrics/get_node_snapshot.go及test，PM09 README/task；不扩IPC/JSON/CLI/Agent或覆写Controller readiness。PM自己管理Worker与产品验收/合并。

本片净增1项/2点，继承569/1571点、208/534项；不是端到端完成率。Zcode none回执与fresh Reserve一致，无新增Reference ID/UI wire DTO独立语料/brief/formatter触发。

## N10-F07冻结与启动

PM09 `01a0bf47-b60c-79f1-815d-eea9dd6809fc` 在assigned50c4，actual Astra/medium、danger-full-access/never已由本地rollout核实；PM短包确认capi own HOME/CODEX_HOME/gh/sudo，fetch基线40f41f8b，clean。唯一[Function #1381](https://github.com/wcyws/xui/issues/1381)，分支`codex/pm09-n10-f07-get-node-snapshot`，冻结setup4766cc94。

`NewNodeSnapshotService(NodeSnapshotCollectors) *NodeSnapshotService`只保存绑定，`GetNodeSnapshot(ctx) NodeSnapshot`原传ctx并调用F06一次，每次新观察；无wire/默认/cache/额外执行层。PM实际读取固定3x-ui2730e4d的server.go Status/ServerService/LastStatus/RefreshStatus/GetStatus，采用bound service结构化返回，拒绝缓存历史/后台/publicIP/log-only补零，沿XUI已有constructor风格。

仅两新增get_node_snapshot*.go、PM09 README/task、两catalog中F07五字段，534项/points/owner/原调用边不变；Worker实际启动/验收/自然生命周期由PM管理。Zcode none：无新manifest ID、UI JSON DTO独立语料价值、brief或formatter/version触发，主线必需provider不可投。

PM实际启动补包：正式Worker01a0bf4a-3b23-7480-9acb-de88561bcd95在assigned a2f0，actual Luna/max、danger-full-access/never，原生inProgress/error=null；唯一产品[PR #1382](https://github.com/wcyws/xui/pull/1382)。PM负责其全部生命周期，Supervisor不越级管理。全局main尚为前任副本，本任#1378协调分支维护真实接管/产品状态，不因时差重复调度。

## 持续推进原文

本轮F07实施期间，用户再次明确：

> 继续

沿原Supervisor、当前PM09/Worker与#1381/#1382继续实现、独立验收和自然收口；已交付F06不重做，不创建替代任务。

用户“继续”到达后fresh发现F07 PM上一turn因403额度不足中断，按GITHUB额度例外已沿原PM/Worker及#1381/#1382恢复，未创建替代任务；Worker核验恢复由PM负责，不记产品RED或追加额度探测。[恢复回执](https://github.com/wcyws/xui/issues/1377#issuecomment-5750755003)。

## 自然收口边界

本任接管历史、两片产品协调与额度恢复记录累积后停止新增派遣；已交付F06，继续等待当前F07 PM完成合并并自然最终返回，不催促或中断。全部已派Role返回后fresh持久化唯一全局#1377/#1378，再按默认规则自动创建并核验继任实际启动；继任不继承本任冻结。

## N10-F07交付及最终自然终态

N10-F07 [#1382](https://github.com/wcyws/xui/pull/1382)已合并55186199，#1381 CLOSED。[独立验收](https://github.com/wcyws/xui/pull/1382#issuecomment-5750760469)2项PASS/0SKIP/0.446s、[final-head审查](https://github.com/wcyws/xui/pull/1382#issuecomment-5750767993)及[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5750773385)完整。NewNodeSnapshotService仅绑定五collector，GetNodeSnapshot(ctx)每次调用一次F06，保留同一Go DTO/context/各段原error与Unavailable，无constructor采样或缓存。真实同service空→填充→缺PEM→SQLite失败证明每次重新观察、只读及独立成功段；六文件、534项和原调用边不变，无返修。仅本机Go出口，无wire/IPC/SSH/CLI/polling/Agent或ready声明。

Worker fixed/final afce5699b1eb42d2e667eac07147d1d1cde6c402；PM fixed dcdeb17d9976e6b1f06f5d02733f93a8324c7a5b；final1ded6d1f4b8897229260a11f20eee49ec0f3eaea；merge551861995ac6c567de2a8295e76992124452b1ef。四处metrics树674257630999cae30dc899fe40c214d504be61d0一致，final/merge整树a883f8d25701f2531dc88ea41d01e883fb378f3a一致。Supervisor fresh核六路径/真实F07→F06接口和持久证据，未重跑产品终验。

F07 PM resumed latest01a0bf71-61c6-7072-a2b2-1d997b8425c4自然completed/error=null且完整最终包后已原生归档及列表回核，clean/detached50c4定向回收。用户“继续”后沿原PM恢复，发现原Worker已自然完成，未重启或替换；Worker a2f0与唯一产品分支/精确tracking ref由PM回收。F06 PM/Worker也已自然收口；无待返回、待验收、返修或恢复Role。共享main正常ff同步55186199，Supervisor未执行产品终验或产品merge。

本任在接管历史、两片产品协调及额度恢复记录累积后停止新增派遣，现全部已派Role已自然最终返回；完成唯一全局#1377/#1378后按默认规则自动创建并核验继任实际启动，再自然结束。继任先报告接管，再确认本任自然completed/error=null且无活动工作后归档；d614无保全要求，归档后fresh clean/detached可回收，c002严禁回收。继任持续主线，不继承本任冻结、不因接管立即再次交接。

下一自然候选是PM09 N02-F08 HandleSnapshot：消费真实F07，经现有PM01 command.Handler/registry返回JSON；本任仅核catalog/真实接口，尚未冻结wire。后继必须fresh查current/catalog/Reference及实际handler，明确唯一catalog/精确允许路径；具体字段、duration单位及每段错误表示由owning PM自主冻结。不能将error接口默认JSON或顶层失败导致数据丢失视为已保留分段错误；不能把当前Controller三字段readiness作为完整NodeDTO。仅真实shared/ownership/架构冲突才定向Review，不把Reviewer当普通审批层。生产注册/composition、CLI/SSH/polling/Agent、完整ACME/限制及中心B账本仍独立；不得一包扩整链。

本轮净增2项/5点，继承实现覆盖572/1571点（36.4%）、209/534项（39.1%）；不是端到端完成率。Zcode收口none：两片均主线必需，四Reserve无新accepted Reference ID/UI wire DTO独立语料/brief/formatter触发；公开返回按自然节点fresh核，不宣称后台通知。
