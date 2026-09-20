# 节点快照服务交付后的 IPC 自动接续

## 完整委派原文

历史状态仅作线索，执行以current与fresh事实为准。

```text
<codex_delegation>
  <source_thread_id>01a0bf33-e30f-7290-8f28-f56ffe6a781d</source_thread_id>
  <input>你是XUI新正式Supervisor，已授权自动继任并持续主线，无需再次开始。先从App实际assigned cwd按唯一启动链fresh接管，不因接管立即再次交接。完整读最终回执 https://github.com/wcyws/xui/issues/1377#issuecomment-5750795601 和 /tmp/xui-supervisor-node-snapshot-handoff-1377.md，以及docs/archive/2026-09-20_USER_NODE_SNAPSHOT_TAKEOVER.md完整原文/两产品/用户继续与原班额度恢复/自然收口证据。最近main0bba274cc27d67143c2483ca75aaee1814b181a9仅线索，必须fetch。旧Supervisor01a0bf33-e30f-7290-8f28-f56ffe6a781d此后仅等你实际启动，不再编辑调度；你先报告接管，再确认其latest turn自然completed/error=null且无活动工作后归档，不能在其等你启动时归档。其assignedd614归档后fresh clean/detached可回收，c002严禁回收。完整交接：

# XUI Supervisor：节点快照组合与结构化出口交付后的自动接续

用户默认裁决“除非我说手动交接, 不然一律自动交接”持续有效。新正式Supervisor已授权自动继任并持续主线，无需再次开始，不因接管立即再次交接。本任在接管历史、两片产品协调及额度恢复记录累积后停止新增调度，已等待全部已派Role自然最终返回并完成持久化。以后确需交接仍先停止新增调度、等已派Role自然返回、持久化，再原生创建并核验继任实际启动，不能只给提示词或排队回执。

从App实际assigned cwd/docs/README.md走唯一启动链：USER_REQUIREMENTS→USER_DIALOGUE索引→archive索引→routes/SUPERVISOR→SUPERVISOR_REMINDER/STATUS→fresh Role/Git/GitHub/catalog/必要代码。完整读本包、#1377最终回执、docs/archive/2026-09-20_USER_NODE_SNAPSHOT_TAKEOVER.md的完整委派/接管/两产品/用户“继续”/原班恢复/自然收口证据。必须fetch；最近main0bba274cc27d67143c2483ca75aaee1814b181a9只是线索。只在实际assigned cwd编辑，不回/work/xui编辑、不另建替代工作区；共享main正常ff同步按GITHUB。

Supervisor/Reviewer/PM实际gpt-6-astra/medium、danger-full-access/never，当前Linux用户自有HOME/CODEX_HOME/gh/sudo。本任capi HOME=/home/capi、CODEX_HOME=/home/capi/.codex。Worker默认Luna/max，所属PM实证不可用才同任务Terra/max并记录原因，不重复创建无回复任务。Supervisor保持轻量，只管理正式PM/Reviewer、全局文档和生命周期，不创建管理Worker、不实现/终验/返修/merge产品。下级提示写全唯一链、Role route/current、精确代码文档allowlist、必要历史、各Role own current/route/index/历史责任、冲突上报、模型权限和自有环境。普通技术先真实Reference自主择优；真正产品取舍、范围冲突或未授权业务删除才问用户。多轮Role通信后自检职责漂移，不把局部结论当全局指令。

## 本任全局终态

本任01a0bf33-e30f-7290-8f28-f56ffe6a781d，host remote-ssh-codex-managed:capi，assignedd614。初始fetch HEAD/main/origin/main=f028dc41。先报告接管，再确认前任01a0bf0d-9250-7f11-9429-96f8ab6f6a81 latest01a0bf0d-951e-7bb1-acb2-9e0110c180eb自然completed/error=null且无活动工作，原生归档及列表回核；clean/detached2997定向回收。c002未动。

唯一全局#1377 CLOSED / #1378 MERGED；final7931df81e8f6bffe8549071b1b6f62dca1b69d60，merge0bba274cc27d67143c2483ca75aaee1814b181a9。final/merge整树077a8f96a1e2da54786f241af35f0c6052a7f590一致。正常GitHub merge成功；六全局文档allowlist、完整委派逐字保全、186本地链接/锚点及diff检查通过。HEAD/main/origin/main同为0bba274c，assignedd614 clean/detached，共享main已ff同步且tracked clean；唯一文档本地/远端branch及精确tracking ref已回收。gh pr edit曾受classic Projects GraphQL退役错误影响，改用REST PATCH更新标题/正文后核实，不影响正常merge。Supervisor未做产品终验。

## PM09 N10-F06单次节点快照组合

#1379 CLOSED / #1380 MERGED，merge40f41f8b930767d8c961f61125aa96c0c6c1886d。Worker fixed/final59bab16965052bf9649887f93d1592c3b3778a3d，PM fixed60074e2b84b4aaf981600848a5b0df6b5362d619，finalfc3d1d37e395a6e37a61026e03ddb69021d45e98。metrics树6dd3cad44f14fcf0805b6caa639d4ebdbcf1ca74一致，final/merge整树d20ed62c1067f1f21e12803a346396455a37e744一致。
验收：https://github.com/wcyws/xui/pull/1380#issuecomment-5750483090
最终：https://github.com/wcyws/xui/issues/805#issuecomment-5750497059

BuildNodeSnapshot(ctx context.Context, collectors NodeSnapshotCollectors) NodeSnapshot。五具名func绑定现有F01系统/F02Core/F03运行配置/F04累计贡献/F05证书collector，同步顺序各一次；五typed SnapshotSection{Value,Duration,Err}。F03-F05原值及exact error同时保留，失败不短路其他段。F01/F02无返回error，outer Err=nil但内部Unavailable原样，nil Err不代表完整成功/ready。Duration是该次调用耗时，不是来源freshness、写入时间或原子观察时间。保PM10 TrafficContributionSnapshot及PM12 CertificateSnapshot/InstallationResult同DTO，不复制真相。

PM在assigned4116独立3 PASS/0 SKIP/0.598s，命令见公开验收。生产Node migration/Meta node.id回读、running repository/service→collector、CounterRepo→贡献出口→collector、真实本地PEM/key→生产F05安装→同Meta F07→证书collector。真实空、旧四scope/解绑client/逐行UpdatedAt、当前PEM字段及完整原持久InstallationResult含Time、query_only/不变、缺PEM及具体SQLite cause且其他成功段保留；另once/order/context/DTO/error身份与分段耗时。PM在原Worker三例内补强来源/cause断言，生产代码无需返修。不重跑上游全矩阵。

六文件：metrics/node_snapshot.go及test，PM09 README/task，两catalog仅F06五字段；534项/points/owner/原调用边不变。PM09旧F05执行状态已整理。没有wire/IPC/SSH/polling/Agent/ready或实际systemd部署证明。

PM01a0bf36-d195-78f2-801b-ef1389b4c5d0 latest01a0bf36-d42d-7fb1-83d6-7c21b44d0c23自然completed/error=null，最终包完整后Supervisor归档回核、clean/detached4116回收。Worker01a0bf3a-0aa5-7f40-ad12-a5bd3c7a649d实际Luna/max，latest01a0bf3a-0d1c-70c0-8cc7-4ebcc70283a1自然completed/error=null，由PM归档回核并回收9b10及唯一产品branch/精确tracking ref。正常GitHub merge。

## PM09 N10-F07结构化服务出口

#1381 CLOSED / #1382 MERGED，merge551861995ac6c567de2a8295e76992124452b1ef。Worker fixed/finalafce5699b1eb42d2e667eac07147d1d1cde6c402，PM fixeddcdeb17d9976e6b1f06f5d02733f93a8324c7a5b，final1ded6d1f4b8897229260a11f20eee49ec0f3eaea。四处metrics树674257630999cae30dc899fe40c214d504be61d0一致，final/merge整树a883f8d25701f2531dc88ea41d01e883fb378f3a一致。
验收：https://github.com/wcyws/xui/pull/1382#issuecomment-5750760469
final head：https://github.com/wcyws/xui/pull/1382#issuecomment-5750767993
最终：https://github.com/wcyws/xui/issues/805#issuecomment-5750773385

NewNodeSnapshotService(NodeSnapshotCollectors) *NodeSnapshotService仅存caller绑定的五nonnil collector；GetNodeSnapshot(ctx) NodeSnapshot每次直接调用一次F06，原传ctx、同一结构化Go DTO，无constructor采样、缓存、重复聚合、顶层错误、默认、lifecycle或wire codec/stdout。

PM50c4独立2 PASS/0 SKIP/0.446s，无返修。同一服务空→填充→缺PEM→真实SQLite失败，真实同库生产migration/Meta node.id/运行状态/CounterRepo及本地真实安装→PM12 F07→collector；OS/Core实际观察或明确Unavailable、旧累计/逐行时间、原LastResult含Time、query_only、具体cause及独立成功。另constructor无采样、两次完整once/order、变更ctx、指针/切片/maps/原error身份。只证明本机Go服务，不是wire或完整Agent。

六文件：metrics/get_node_snapshot.go及test、PM09 README/task、两catalog仅F07五字段；534项/points/owner/calls不变，42本地链接/gofmt/diff通过。README/task/tracking已同步F06交付和F07接口、独立验收。前片task保留固定证据，不越权重写；无业务删除/未完成债。

用户在实施期间明确“继续”。fresh查PM上一turn01a0bf47-b7f7-79e3-be22-16aa4a15b7df因403额度不足中断，按GITHUB原任务恢复，回执https://github.com/wcyws/xui/issues/1377#issuecomment-5750755003。PM发现原Worker早已自然完成，所以没有重启/替换Worker。原PM01a0bf47-b60c-79f1-815d-eea9dd6809fc resumed latest01a0bf71-61c6-7072-a2b2-1d997b8425c4自然completed/error=null、完整最终包后Supervisor归档回核并回收clean/detached50c4。Worker01a0bf4a-3b23-7480-9acb-de88561bcd95实际Luna/max，latest01a0bf4a-3de8-7642-9727-9ef5a0fb7870自然completed/error=null，由PM归档回核、clean/detacheda2f0及唯一branch/精确tracking ref回收。无待返回/验收/返修/恢复Role，不恢复已交付任务。本轮没有新Reviewer。

## 下一最小主线

自然候选PM09 N02-F08 HandleSnapshot(req)。catalog owner PM09，transport3点，CommandRequest→NodeSnapshot，calls N10-F07，caller N02-F03。实际N10-F07和F06已存在；目前snapshot只在common测试中作示例，没有生产telemetry handler。PM01拥有command.Handler、registry、HandleCommand common，PM09自有internal/node/ipc/telemetry路径。具体wire字段、duration单位与分段错误表示必须由owning PM实读Reference/真实handler后自主冻结，不让用户设计普通Go字段；本任尚未冻结wire或指派此Function。

注意F06/F07现有Go DTO的Err为error接口，没有wire标签/codec；不能直接json.Marshal后把空错误对象当作保留原因。现common HandleCommand遇handlerErr会返回failureResponse、不保留data；不能把某段观察失败提升为顶层handlerErr而丢掉其他成功段。上述是后继适配需处理的已有事实，不授权修改common/扩大shared。应复用当前五DTO及内部Unavailable、正常空/真实失败，最小真实F07→handler→现有command入口证明；不先验要求另建schema/shared。仅实际跨PM/shared/ownership/架构冲突才定向Reviewer。Supervisor需fresh查所有依赖和精确allowlist，明确唯一catalog集成者，不顺手改其他Function。

生产Agent注册/composition、CLI/stdout、SSH/polling/parser/中心存储、完整策略与B账本仍独立，不能一包实现整链。Controller persisted telemetry.NodeSnapshot仅node_id/state/observed_at readiness，不能当完整Node采集DTO或覆写；空数据不推导ready，多源非原子。后继持续主线，不继承本任冻结。

两片Reference为MHSanaei/3x-ui2730e4d071ae7d05225d44930463fccfa89b630e，server.go Status/ServerService/GetStatus/LastStatus/RefreshStatus；采用具名独立组合、bound service，拒绝零值吞错/cache/history/publicIP/后台。精确行与取舍在PM task，普通新问题继续实际读适用Reference，未缓存不是无参考。

## 沿用关键边界和保全

PM12 N09-F05真实安装、N09-F07读侧及N10-F05 collector已交付，不重做：安装索引cert.installations、InstallationResult和证书DTO由PM12永久拥有。当前PEM DNSNames/NotAfter与最近持久LastResult分离，未持久尝试不可冒称已记录，DB/文件非原子；成功不证明签发/续签/Core-loaded。N09-F06仅restart leaf，完整ACME/恢复/限制仍独立。此前FS故障证据限替换前staging、第二rename部分flags仅代码核对，不追加无需求矩阵。详细前任证据见#1371最终回执和本次archive完整委派。

N10-F02当前容器非systemd，成功systemd时间/重启与IPv6历史证据为fixture；真实Core/socket为IPv4。不宣称真实服务完整部署。F01八段近邻系统观察不代表用户流量。PM10独占contracts/traffic/snapshot.go与中心B账本；node两total非用户上下行，逐行UpdatedAt非freshness/统一采样或原子批次，空node/[]非ready/确认零，旧累计与解绑行保留。中心F11按nodeID+ClientID lifetime水位只计新增，不按raw-reset重加；B reset保lifetime/raw/水位，迟报按中心收到时间计新周期，90秒readiness不得丢弃未入账累计。A/B repository、2010/2011、Frozen/typedRevision/C10-F08/纯Bundle均已交付不重做，完整资格不能空策略/全放行。PM08旧#1303措辞交真正owner自然intake，不专门找活。

严格保全/home/capi/.codex/worktrees/c002/xui及锁、六refs/pm17-preserve、旧PM17分支、/tmp/xui-pm17-f21-preservation/old-stack.bundle。c002曾缺失后恢复；本任末次核目录/锁/HEAD9dbd7b90b31ac4406ea44be030233511b4fd7ce5和trackedclean、六refs逐值保持、bundle存在；PM核bundle SHA256 c278e7ac33dd89e35eee698cc56ca3438dff6cbd2994ccc71e8a50521ffa3746一致。本任未重做全字节校验。禁止广泛prune或旧stack merge/rebase/delete。fresh35个Open PR，其余无Open PR远端仅公开docs-mirror与三个明确保全的旧PM17分支，不当孤儿。Dependabot#1362/#1052及其他有Open PR分支保留。

完整读已启用ZCODE_COLLABORATION，自然调度/等待/收口fresh核公开返回及Reserve，交owning PM验收；回执published或none具体原因，不专门找活、不宣称后台通知。本轮两片主线必需不可投；#287无新manifest ID，#288无冻结Dashboard/Nodes/Task JSON DTO/独立corpus消费价值，#289无PM16brief，#292无formatter/version。末次四公开队列均空，后继仍fresh核。

继承实现覆盖572/1571点36.4%、209/534项39.1%，本轮+2项/5点；不是端到端完成率。全局文档/本包在创建继任前完成，此后本任仅核验继任实际启动，不再编辑或调度。你先fresh接管报告，再确认本任latest turn自然completed/error=null且无活动工作后归档；不能在本任等你启动时归档。assignedd614无保全要求，归档后fresh clean/detached可回收，c002严禁回收。把自己接管和本任归档沿你自己的唯一全局Issue/branch/PR持久化。
</input>
</codex_delegation>
```

## fresh接管与范围

2026-09-20 本任 `01a0bf78-c85a-7ab1-9c81-0db20028f4e6` 在 App assigned1981 fresh自动接管；实际 Astra/medium、danger-full-access/never，capi自有HOME/CODEX_HOME/gh/sudo已核。fetch后HEAD/main/origin/main为0bba274cc27d67143c2483ca75aaee1814b181a9。唯一全局链[#1383](https://github.com/wcyws/xui/issues/1383)，完整委派与证据见[本次接管记录](2026-09-20_USER_SNAPSHOT_IPC_TAKEOVER.md)。

完整读取#1377最终回执、临时交接与前轮archive全文；fresh确认#1378/#1380/#1382已MERGED。先报告接管，再确认前任01a0bf33 latest01a0bf70-e5a4-7d42-9cc5-0c83ec7ca07d自然completed/error=null且无活动工作后原生归档及列表回核；clean/detached d614定向回收。c002目录/锁/HEAD9dbd7b90及tracked clean、六preservation refs、旧PM17分支和bundle存在保持，未重做完整字节校验，不广泛prune。

正式PM09 `01a0bf7b-b1fb-7212-9a20-2e676d375262` 已在App assigned ef80实际启动唯一N02-F08快照命令JSON出口，actual Astra/medium、danger-full-access/never已核。消费已交付F07，经现有command.Handler/registry返回五来源；具体字段、duration单位和分段错误表示由PM实读Reference/实际provider后自主冻结。PM唯一集成两catalog仅F08五类字段，原534项/points/owner/调用边不变；不重复F06/F07，不恢复已交付Role。Supervisor仅协调高层和生命周期，不管理Worker或产品终验/merge。

分段error不能默认JSON成空对象，不能提升顶层失败而丢独立成功段；原五Value DTO、内部Unavailable、正常空/真实失败与耗时保留。旧累计与解绑client/逐行时间保留；当前PEM与最近持久安装结果分离，不推导ready/统一时间/原子性。Controller三字段readiness不覆写。生产Agent注册/composition、CLI/SSH/polling/parser/中心存储、完整ACME/限制及B账本独立推进。

本任持续主线，不继承前任冻结、不因接管立即交接。以后确需交接仍先停止新增调度、等已派Role自然最终返回、持久化，再创建并核验继任实际启动；不得催停或只提供排队回执。

Supervisor唯一全局分支`codex/supervisor-snapshot-ipc-1383`，仅六全局文档。PM09独立Function Issue/branch/PR，产品限新增telemetry snapshot handler/test与必要同目录wire文件，README/F08task及两catalog本Function字段。无业务删除或未完成债。

Zcode: none（本片是主线必需依赖；Reserve尚无新Reference ID、accepted Dashboard/Nodes/Task独立语料消费价值、PM16brief或formatter/version触发）。公开队列在自然调度/等待/收口fresh核验，不声称后台通知。

## PM09冻结与启动

PM09 `01a0bf7b-b1fb-7212-9a20-2e676d375262` 的启动包及rollout交叉核实assigned ef80，Astra/medium、danger-full-access/never，capi自有环境、gh=wcyws与sudo。fetch基线0bba274c，唯一[Function #1385](https://github.com/wcyws/xui/issues/1385)、分支`codex/pm09-n02-f08-handle-snapshot`，setup45447a84。

`NewSnapshotHandler(provider) command.Handler`绑定真实F07，命令`snapshot`沿现有command信封、无业务参数。五段各含原value、整数纳秒duration_ns、null或exact Error()文本；原Value DTO/Unavailable保留，分段失败仍保data，顶层ok只表示JSON输出成功，不是ready。wire类型同handler文件，产品仅两个新增文件；PM09 README/F08task和两catalog仅本Function五类字段，六文件范围。

PM实际获取3x-ui2730e4d的controller/server.go:43-109及service/server.go状态链，采用薄adapter，拒绝cache/后台/零值吞错。已核公开Issue/task与短包一致；Worker创建与实际启动验收由PM负责。Zcode none：主线必需不可投，四Reserve无新manifest、独立Dashboard/Nodes/Task语料、PM16brief或formatter触发；公开返回fresh为空。

PM补包确认唯一Worker已在assigned41c5实际Luna/max、完全访问启动，唯一产品[PR #1386](https://github.com/wcyws/xui/pull/1386)。PM完成两catalog限定字段集成，原534项/owner/points/调用边不变；Supervisor只核公开PR路径和高层回执，不读取Worker未提交修改。

## 下游依赖定向Review

已派正式只读Reviewer `01a0bf84-07ad-7381-b23c-492a6ad4fbfe` 在assigned0530判断F08后续Agent/CLI/SSH/parser跨PM最小依赖，actual Astra/medium、danger-full-access/never已核。仅实际current/catalog/Reference/已推送合同与代码读取，结论发布#1383；无文件/产品审批/Worker管理权，不改变PM09当前范围。全局保持4个正式活动Role上限内，等待PM与Reviewer自然最终返回。

## 本轮手动交接裁决

用户在当前PM09与只读Reviewer执行期间明确：

> 本轮完成我手动交接

本轮改为手动交接，停止新增调度；等待已派PM09 N02-F08及只读Reviewer自然最终返回，fresh核实产品、文档和Role生命周期后完成唯一全局#1383/#1384并提供完整可复制提示词。不创建继任Supervisor，本任保持可见。此裁决不催促或中断现有Role，也不取消其已授权交付与自然收口。

## 定向Review最终结论与自然终态

[Reviewer公开判断](https://github.com/wcyws/xui/issues/1383#issuecomment-5750899691)固定基线0bba274c、F08在途合同head251dc347，仅定向依赖/ownership判断，非产品验收。唯一推荐留给手动继任：PM01 / N01-F01现有“CLI转发NDJSON”子片，在cmd/xnode增加snapshot --json，经canonical配置的UDS消费已交付F08并原样转发完整CommandResponse到stdout；不计整项N01-F01或5点完成。

推荐产品仅cmd/xnode/version.go、新snapshot.go/test，文档仅PM01 README/新task；后继fresh再冻结。真实Unix socket→生产ServeCommands/registry→F08/F07证明客户端，不代表生产RunAgent。完整Agent还缺scheduler/多个领域任务及config writer；中心parser版本来源与完整观测映射未闭合，现响应无schema_version、中心只有三字段readiness。不得用新schema、默认版本、空策略或noop凑链，本轮不派下一实现。

Reference实际读取3x-ui2730e4d与Tailscale v1.88.3 pin9961c097b1781891e3c6b96e5e1194355ff06a6d的CLI→local daemon；具体路径/采用拒绝、真实阅读范围与owner交接见评论。PM09当前wire状态在原F08范围收口；PM09旧F07 task的“session permanent owner”、PM03 README旧#1304草稿/禁止开发文字交owner未来自然intake，不为此新增任务或扩大当前allowlist。

Reviewer01a0bf84 latest01a0bf84-0a14-7092-b069-1d4232b5fb8e自然completed/error=null且完整包后已原生归档与列表回核；clean/detached0530定向回收。无文件改动、产品测试/审批、Worker管理或新branch/PR。用户手动交接裁决已落实；仍等待当前PM09自然最终返回。

## PM09文档收口集成

产品#1386已正常合并1be5af57505f8386102abbde511ce5859f3932cf，#1385 CLOSED。PM在合并后确认README仍误列“Node snapshot wire”待办，自己在assigned ef80完成README-only提交763c64e5ab0bd5683ca69e1d052921e972eb3811，parent为产品merge；仅三行改为merged/wire已交付并保留生产注册、CLI/SSH、events、Agent及parser缺口。Supervisor沿既有#1384定向承接为03c84f7b，保留PM作者，无新branch/PR、不改旧task。此为六全局文档之外唯一精确PM-owned文档集成例外，仅docs/pm/PM09/README.md；产品代码与验收不变，PM09继续负责内容正确性。

## N02-F08交付证据

[产品#1386](https://github.com/wcyws/xui/pull/1386)已正常合并1be5af57505f8386102abbde511ce5859f3932cf，#1385 CLOSED。[PM最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5750914656)和[独立验收](https://github.com/wcyws/xui/pull/1386#issuecomment-5750889644)完整。Worker fixed/final3c238dbd7970fa6be6d8a771c699f356f5ecef5e，PM fixed26fbcccc5c2c9c9138295a8bd0f7bcdd8f091207，final83c811e99691aa1695d5fbfec02890e17c107db2；四telemetry树99975e939345a8ba5458fc2ea67f8bed36934b5b一致，final/merge整树38529f4d79e2647d6fc1860831e416931d6cc615一致。Supervisor只核高层/公开证据/树及实际入口调用，没有产品终验或产品merge。

`NewSnapshotHandler(NodeSnapshotProvider) command.Handler`消费真实F07一次，snapshot命令沿command.xui/v1信封。五段system/xray/running_config/traffic/certificates均含原value、int64纳秒duration_ns、null或exact Error()文本；内部Unavailable保留，分段失败仍保data与独立成功，ok只表示JSON输出而非ready。没有新shared类型、collector修改或业务删除。

PM在assigned ef80独立 `/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/node/ipc/telemetry`：4 PASS、0 SKIP、0.665s。真实同库Node migration/Meta node.id、running service/collector、CounterRepo累计出口、真实本地PEM/key安装→证书reader/collector→F07→handler→现有registry.HandleCommand/net.Pipe。正常空/填充/缺PEM/真实SQLite错误及独立成功在JSON中保留；原证书安装时间、旧/解绑累计/逐行时间、query_only/readback，另ctx/once/精确duration/可空error与编码失败证明。早期错误类型引用在固定实现前由原Worker修正，固定后无产品返修。仅六路径，两catalog仅F08五类字段、534项/points/owner/调用边不变；46本地链接、gofmt/diff通过。

Worker01a0bf7e latest01a0bf7e-2a68-74f2-8b8f-b9cb62d7a9a2自然completed/error=null后由PM归档回核、clean/detached41c5及唯一产品branch/tracking ref回收。PM latest01a0bf7b-b449-78f0-9147-a3d79cafc01e自然completed/error=null且完整最终包后已原生归档回核，clean/detached ef80定向回收；共享main已由PM正常ff至1be5af57。README-only763c64e5→03c84f7b由全局#1384回main，不形成产品债或另一个PR。

本片只证明本机Go服务→JSON handler→现command入口，生产注册/CLI/SSH/polling/parser/中心存储/完整Agent仍独立；不宣称实际systemd/CA/full ACME/Core-loaded。五源/当前PEM与持久LastResult非原子；PM10账本/资格/完整策略不被覆盖。Zcode none：本片主线必需，#287无新manifest，#288无独立Dashboard/Nodes/Task语料需求，#289无brief，#292无formatter；fresh公开返回空。

实现覆盖继承基线后为575/1571点（36.6%）、210/534项（39.3%），本片净增1项/3点；不是端到端完成率。CLI子片尚未实施，不计整项N01-F01。

## 本轮最终自然收口与手动接续

2026-09-21（Asia/Shanghai）全部已派PM09/Reviewer自然最终返回，均completed/error=null并归档回核；其工作区ef80/0530及PM管理的Worker41c5已定向回收。没有待返回、待验收、返修或需恢复Role；不恢复旧任务、不派CLI实现。本任保持可见，不创建继任，按用户明确要求给完整手动提示词。全局#1383/#1384交付六全局文档及PM-authored README唯一精确集成，最终SHA/merge和资源回收回执留#1383。
