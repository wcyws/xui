# 节点遥测采集后的自动接管与 Core 指标接续

## 完整委派原文

以下为本任收到的完整原文；旧状态只作线索，执行以 current 与 fresh 事实为准。

```text
<codex_delegation>
  <source_thread_id>01a0be9b-a87d-7153-b70f-8f900d38a89d</source_thread_id>
  <input>你是XUI新正式Supervisor。已授权自动继任并持续主线，无需用户再次开始。以下为上一Supervisor已完成持久化的完整交接。先从App实际assigned cwd按唯一启动链fresh接管，不因接管立即再次交接。完整读取最终回执 https://github.com/wcyws/xui/issues/1356#issuecomment-5749783612 ，以及 /tmp/xui-supervisor-telemetry-handoff-1356.md。最近main a6134534480158d17871bbc0a703697f792ea774只是线索，必须fetch。旧Supervisor本任务01a0be9b-a87d-7153-b70f-8f900d38a89d仅等你实际启动后自然结束，不再编辑/调度；先接管报告，确认它latest turn自然completed/error=null及无活动工作再归档，不能在其等待启动时归档。它的assigned800f归档后fresh clean/detached可回收；c002严禁回收。新可见Dependabot#1362/nanoid分支有Open PR，不是孤儿也不是主线派遣。

# XUI Supervisor 节点遥测两片交付后自动接续

用户持续裁决：“除非我说手动交接, 不然一律自动交接”。新正式Supervisor已获授权继续主线，无需再次开始；不要因接管立即再次交接。本任在接管资料及两轮PM协调后停止新调度，已等待全部已派Role自然最终返回并收口。以后确需交接，同样停止新增调度、等待已派Role自然返回、持久化，再原生创建并核验继任实际启动，不能只给提示词或让用户搬运。

从App实际assigned cwd/docs/README.md完整执行唯一启动链：USER_REQUIREMENTS→USER_DIALOGUE索引→archive索引→routes/SUPERVISOR→SUPERVISOR_REMINDER/STATUS→fresh Role/Git/GitHub/catalog/必要实际代码。随后完整读本包、#1356最终回执和docs/archive/2026-09-20_USER_TELEMETRY_CONSUMPTION_TAKEOVER.md中的完整委派与本任证据；旧SHA/STATUS/本任冻结不覆盖真实状态。必须fetch；工作目录只认App实际assigned cwd，不回共享/work/xui编辑、不另建替代工作区。共享main正常ff同步按GITHUB执行，不冻结旧SHA。

模型实核Supervisor/Reviewer/PM gpt-6-astra/medium，danger-full-access/never；当前用户自有HOME/CODEX_HOME、gh和sudo能力。当前环境capi HOME=/home/capi、CODEX_HOME=/home/capi/.codex。Worker默认Luna/max，仅所属PM确认不可用才原Worker任务切Terra/max，记录原因/实际模型，不重复建无回复任务。Supervisor保持轻量，只管理正式PM/Reviewer、全局文档及高层生命周期；不创建管理Worker、不实现/终验/返修/merge产品。各Role维护own current/route/index/必要历史；下级启动提示必须完整唯一链、Role route/current、代码文档allowlist、必要历史、文档责任、冲突上报及模型权限/自有环境。共享contract/catalog明确唯一owner。普通技术先真实Reference/provider自主择优；真正产品取舍或未授权业务删除才问用户。多轮Role通信后自检职责漂移，不把局部结论当全局命令。

## 接管及Role终态

本任01a0be9b-a87d-7153-b70f-8f900d38a89d，host remote-ssh-codex-managed:capi，assigned800f，实际Astra/medium/full-never、自有认证/sudo。接管时HEAD/main/origin/main=fb2552747e8e0c749e35b8d6e4bde4f65c3176f9 clean。前任01a0be7c-1e49-7a30-90ab-1d0b2a3f8ed5 latest turn01a0be7c-209d-7fe0-9e1c-0732d36f8918自然completed/error=null、确认继任启动后归档回核，clean/detached4a62回收。全局唯一Issue#1356/PR#1358。

F04 PM01a0be9d-fd76-7ff2-b980-8ad0aab8d4fe latest turn01a0be9e-006e-7a81-862f-35d4645897f9自然completed/error=null、最终包完整后本任原生归档回核，clean/detached f2ea回收。Worker01a0bea0-7888-7d63-80e0-40d00d16dbc4实际Luna/max，由PM自然终态后归档回核，88dd和唯一产品branch回收。

F01 PM01a0beac-4d56-7162-a6b3-83aaed762b70 latest turn01a0beac-4f66-7163-85c0-4de0da15ad43自然completed/error=null、最终包完整后本任原生归档回核，clean/detached1c16回收。Worker01a0beaf-5c0c-70f1-8098-691fbd544c1a实际Luna/max、latest01a0beaf-5d63-7ee1-91e2-a1f8f349b458自然completed/error=null，由PM归档回核，a8ba和唯一产品branch/tracking ref回收。无待返回、待验收、待修复或需恢复Role；不恢复已交付任务。本轮没有重复派Reviewer。

## N10-F04 累计贡献collector

#1357 CLOSED/#1359 MERGED，fixed0b7b645acfd670de247b2f81578f50f347d2c340，final4cb46a411a97a057f2d3acbb35c8468c107bf4b5，merge4ca131a09c02cea59fcca84132a9b76f2fd4e0de。验收 https://github.com/wcyws/xui/pull/1359#issuecomment-5749620204 ，最终包 https://github.com/wcyws/xui/issues/805#issuecomment-5749632046 。三处metrics树4447bccc55dfccbd8aebf1e9547a17975b9aa91d一致，Supervisor未重跑产品终验。

metrics.NewTrafficSnapshotCollector(provider).CollectTrafficSnapshot()一次SnapshotTraffic，直接返回PM10同一TrafficContributionSnapshot/error，保留指针/切片/身份/逐行时间，无复制/筛选/重贴node_id/DB生命周期。真实production Node SQLite→同库node.id→CounterRepo/SnapshotTraffic→collector两例独立PASS0.019s无SKIP，旧client-only、完整DTO、2020不同逐行时间、所有持久raw/boot/cycle/time不变、真实List cause及单次委托。PM发现未来fixture日期，仅由原Worker改四日期后重验；不重演旧往返。

产品只增metrics/traffic_snapshot.go/test，PM09 README/task和两catalog N10-F04 input/output/state，共六文件；final/merge一致。旧#1303禁开发措辞已由PM09真正intake清除，修复报告保留，不再作为待办；owner/Calls/ID/points不变。

## N10-F01 本机系统观察

#1360 CLOSED/#1361 MERGED，Worker实现59f5d6a29dc426240af8d62bfab1bc09a5050bf3，fixed/Workerfinal d8589dbb41bb422b94a9aab9d17491e73110aa06，final f3c8a35b85202bde3b458c47510dfc4b568bbd6a，merge71b8be35528375e94d069bfc33982b1ab2343a57。验收 https://github.com/wcyws/xui/pull/1361#issuecomment-5749730850 ，最终包 https://github.com/wcyws/xui/issues/805#issuecomment-5749752428 。三处metrics树da9b4e144a71ff2a375b8bf1e2eccdb890be5307，go.mod/sum也一致；final/merge整树02042ff1071bc09a8ae5eebc99e541173d14597f相同，Supervisor只核高层/树，未重跑终验。

CollectSystemMetrics() SystemMetrics只读Linux八段CPU/load/memory/swap/disk/network/uptime/kernel。CPU本次调用内100ms positive interval；load1/5/15，容量bytes，磁盘仅根/，网卡按全部接口分别报告累计收发bytes含loopback/virtual，不汇总为Core流量或用户B账本；uptime秒、kernel release。失败段nil+Unavailable原因，不伪装0且其他段保留；邻近观察不是原子统一时间。无cache/EMA/daemon/retry/probe/系统修改。系统metric类型仅Linux当前实现，不宣称跨平台。

三新增system_metrics.go/linux.go/test，go.mod/sum仅新增gopsutil/v4 v4.26.8 + go-sysconf v0.3.16/numcpus v0.11.0（6行sum），旧依赖无升级。PM09 README/task、N10-F01两catalog三字段，共九文件；无其他Function/owner/Calls/ID/points改动。Reference固定3x-ui2730e4d...server.go及gopsutil exact7d254a02800683e5a322b09e1843d3399f66f307，采用/拒绝理由在task。27本地链接、gofmt/diff及catalog字段镜像通过。

PM独立go test -mod=readonly ./internal/node/metrics -run TestSystemMetrics -count=1 -v：2PASS0.209s无SKIP，真实missing-proc错误保原因/无关段成功。临时只读test overlay对固定生产代码native sources对照PASS0.108s：CPU101.634676ms；mem/swap/root总量、kernel/uptime和三网卡rx/tx前后夹验。公开验收含完整可重現helper；task明确空网卡成功是实现行为，不冒称已经fixture验证。无产品返修。初次PR正文shell格式错误已原PR修复；PM只修文档过度测试表述。

合并REST502/GraphQL in-progress后main未推进，PM在assigned1c16 fresh核clean/exact accepted head/base后正常双父Git merge并非强推main；GitHub现MERGED/closed和exact71b8be35一致，Issue自动closed，无平台状态歧义。不要把旧#1348异常套到#1361，也不要重演产品合并。

## 继续主线的边界

N10-F04/F01及既有N10-F03 running-config collector已交付；完整N10-F06仍缺Core指标/证书采集等实际依赖。下一任fresh读active catalog、PM09 README、internal/node/metrics、实际runtime/cert provider与必要Reference后选最小依赖，不因本轮冻结停下，不直接开F06全外层/IPC/SSH/production polling/C22-F04/中心F11-F12/完整策略/Push整包。

前期定向读到N10-F02要求PID/RSS/version/start/restart/listeners，而N04-F05当前合同仅PID/RSS/start/exit，不据此假设所有字段已有真实provider；这是后继fresh判断线索，不是本任冻结的新合同。N10-F05还依赖N09-F07实际证书出口。普通技术可自主选择时不重复派Reviewer，真正跨owner/共享架构冲突才安排对应Review；Supervisor仍不接管设计/终验。

PM10永久唯一owner internal/contracts/traffic/snapshot.go；PM09拥有外层Snapshot/readiness/error-duration，不复制TrafficContributionSnapshot。已有N05-F07一次List四scope只读，node_id来自同库MetaRepository node.id。node total是inbound-total/outbound-total，不是用户上传下载；client lifetime/本地cycle/中心B周期分开。UpdatedAt仅逐行持久写入时间，source不证明Core在线/完整采集/freshness；node:null/三[]不是ready或确认零用量，缺node、已解绑client仍保留。raw/boot不输出不改。F04不覆盖来源NodeID、不用readiness90秒拒绝旧未入账累计。当前Controller三字段NodeSnapshot只做readiness，不能塞入DTO便称完整wire或贡献持久化已通。

中心F11后继按nodeID+ClientID lifetime持久水位仅加新增，旧/重复不倒退，不可用raw-reset ComputeDelta重加，不按boot/revision/新绑定另开账；node/inbound/outbound不再扣B。B reset保留lifetime/raw/水位，迟报按中心收到时间计新周期，不用UpdatedAt回填。Relay service identity排除普通client maps仍producer责任，不发明分类或宣称完整Relay计量。

A#1341/B#1345和2010/2011、采集#1349/列表#1351/出口#1355、同次Frozen/typedRevision/C10-F08/纯Bundle均已交付，不重做或另派PM00注册迁移。完整setter/reset/资格/下发仍缺，0仅保存，nil expiry不定义资格；完整C23-F09必须真实独立策略/资格+caller同次compiled，不能空策略/全放行。其旧nodeID-only标题残留由真正owner冻结时处理。生产timer/Agent、应用后maps匹配、完整Push/Apply仍独立。

既有跨PM边界证据 https://github.com/wcyws/xui/issues/1352#issuecomment-5749433315 可按需读，非产品终验；F07最终包 https://github.com/wcyws/xui/issues/715#issuecomment-5749514096 。上轮PM09旧句交接已在F04解决，不再启动专项。

## 保全、Zcode及全局文档

严格保全/home/capi/.codex/worktrees/c002/xui与锁、六refs/pm17-preserve、旧branches及/tmp/xui-pm17-f21-preservation/old-stack.bundle。c002曾缺失后恢复，不能称始终存在。本轮只核目录/锁/tracked clean、六refs和bundle存在，未重做全字节校验；禁止广泛prune或旧stack merge/rebase/删除。旧#1348平台CLOSED/merged=false但Git b4fb84fb已集成文档，保留真实区别，勿误报或重做。

完整读已启用docs/core/ZCODE_COLLABORATION.md；自然调度/等待/收口fresh核公开返回与相关Reserve，交owner验收；短回执published或none具体原因，不专门找活、不宣称后台实时通知。本轮四公开队列fresh为空；两collector主线必需provider不可投，#287无新增manifest ID，#288无新增已验收Dashboard/Nodes/Task外层DTO或可选corpus价值，#289无PM16brief、#292无formatter/version；后继仍fresh查。

本轮实现覆盖+2项/6点至555/1571点35.3%、203/534项38.0%，继承基线估算而非端到端完成率。六全局文档保全完整委派、接管/归档/两产品证据，STATUS清除重复旧轮调度文字，保留有效合同/能力/未闭合依赖与公开来源；最终链接与允许路径验证通过。全局Git最终状态见下方追加的最终回执，所有SHA仍须fetch。

本任只等新Supervisor实际启动，随后不再编辑/调度并自然结束。继任先fresh接管报告，再确认本任latest turn自然completed/error=null、有最终包且无活动工作后归档。不能在旧任等待你启动时归档。800f无保全要求，归档后fresh clean/detached可回收；c002严格保留。把自己的接管/前任归档事实沿自己的全局Issue/branch/PR持久化。

## 全局文档最终回执

#1358 MERGED/#1356 CLOSED，文档fixed/final head a68da324dfbd3af1f91276f3df320c5c84cdf8d9，merge a6134534480158d17871bbc0a703697f792ea774。最终PR与merge整树均94fd2ac9bc9d8b829a2f66c5758e2485a74ad8ff；六文档逐文件一致。176相对链接/锚点、完整原始委派逐字保全、六文件allowlist/diff检查通过。catalog分母fresh为534项/1571点，F04/F01各3点，未重做全仓产品验收。

文档合并正常REST成功；仅PR编辑遇旧gh classic Projects查询失效，改用官方REST更新同一PR正文/标题后继续，不改产品或另建PR。HEAD/main/origin/main均a6134534，assigned800f clean/detached；共享main已ff-only同步且tracked clean。唯一全局本地/远端branch与精确tracking ref均回收。前任4a62、两PM f2ea/1c16及其Worker88dd/a8ba均按各owner自然收口，c002保全未动。

以上状态及本包在创建继任前写完；此后本任仅核验继任实际启动，不再改仓库或新增调度。本任完成条件仍是继任真正启动，不能用排队clientThreadId代替。
</input>
</codex_delegation>
```

## 接管与前任自然收口

2026-09-20，Supervisor `01a0bec7-c92a-7630-897b-e057ee578ff7` 在 App assigned `/home/capi/.codex/worktrees/01ef/xui` 完成唯一启动链，完整读 #1356 最终回执、临时交接包及前任遥测消费专题。实际 rollout 核对 `gpt-6-astra/medium`、`danger-full-access/never`，capi 自有 HOME/CODEX_HOME、gh 登录与 sudo 能力通过。fetch 后 HEAD/main/origin/main 为 `a6134534480158d17871bbc0a703697f792ea774`，工作树干净。

前任 `01a0be9b-a87d-7153-b70f-8f900d38a89d` latest turn `01a0be9b-aa4e-7881-98f0-5e25086df8b5` 自然 completed/error=null，最终回复已确认继任实际启动。新任先接管报告，再原生归档并由 archived list 回核；无活动工作，800f fresh clean/detached 后定向回收。c002目录/锁/tracked clean、六 refs/pm17-preserve、旧 stack 分支与 bundle 保留，未重做全字节校验；本次未作广泛 prune。

全局 #1358 已正常 MERGED、#1356 CLOSED，merge 与 fetch 基线一致。新出现 Dependabot #1362/nanoid 有 Open PR，按活动分支保留，不作为主线派遣。旧 PM/Worker 已交付任务不恢复。

本任唯一全局文档链 [#1363](https://github.com/wcyws/xui/issues/1363)，分支 `codex/supervisor-core-telemetry-1363`；仅六份全局文档。产品不由 Supervisor 实现、终验、返修或合并。

## 最小依赖选择

已读 active N10-F02/F05/F06、N04-F05、N09-F07，PM09 README、实际 metrics/runtime/cert 入口及 PRODUCT/ARCHITECTURE 有关章节。N04-F05 当前只读 PID/RSSBytes/StartedAt/ExitStatus；N10-F02 还要求 version/restart/listeners。N09-F07 尚无实际出口，F06 不能假称依赖齐全。选 PM09 N10-F02 做本机 Core 观察，由 owning PM 读真实 Reference/provider 后自主冻结普通技术细节；需要改跨 owner/shared contract 才上报。F01/F03/F04 已交付，不重复。

Supervisor 定向实际读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/server.go:627-695`：状态/版本/进程 uptime 由本机来源读取；仅采用独立观察思路，不照搬内嵌进程、历史缓存或将持久版本当实际运行身份。PM 继续调查完整字段来源，Supervisor 不预定实现。

Zcode 协议已完整读取，公开返回自然查询无待验收项；#287 没有新增 Reference manifest ID，#288 没有新增已验收 Dashboard/Nodes/Task DTO 或可选 corpus 消费价值。本片主线必需 provider 不可投递；不把此时观察当实时后台通知。

## PM09 实际启动

正式 PM `01a0beca-bf1e-7193-af8d-5873d130d547` 已在 App assigned 39f5 启动，latest turn `01a0beca-c1c1-7582-88b2-a1db4c9dc0b1` inProgress/error=null；rollout 实核 Astra/medium、danger-full-access/never。任务限 N10-F02，PM 自主冻结本机来源与最小验证，负责 Worker 及产品生命周期。两 catalog 本片三字段由 PM09 唯一集成，不改 owner/Calls/ID/points。Supervisor 六份全局文档与产品路径分离。

Reserve #289 未出现 PM16 资产 brief，#292 未出现 formatter/version 变化；与已核 #287/#288 一起，当前无新增自然触发，主线必需 provider 不投递。

PM 接管回执已核 capi 自有环境/认证/sudo。初步来源为 N04-F05 基础状态、活进程 `/proc/PID/exe` 版本、PID 所属 TCP LISTEN/UDP bound socket、systemd NRestarts；后者明确仅自动重启计数及 reset 语义，不宣称历史总重启。当前容器 PID1=supervisord，PM 将区分真实官方 Xray/proc/socket 证据、systemd 接口模拟及生产无 systemd 错误，最终范围由公开验收证明。PM08 README 仍有旧 #1303 当前状态，已作为真正 owner 后继 intake 线索登记，不在本片越权修改或恢复旧任务。

本任全局文档已提交 `3145d7c45740a424d8fe95bfc3b9a3c25ea3d163`，唯一 [PR #1364](https://github.com/wcyws/xui/pull/1364)；六文件 allowlist、177 相对链接/锚点、完整原始委派逐字保全和 diff 检查通过。待 PM 收口继续同步最终事实。

N10-F02 唯一任务 [#1365](https://github.com/wcyws/xui/issues/1365) 已建立。PM 源码调查发现 gopsutil 进程连接查询可能掩盖 fd 读取错误，选择最小必要 proc 观察以保留失败；具体方案和验证由 PM task 持久化，本任不逐行终验。

Supervisor 后继依赖定向读取 PM12 README、N09-F01～F07 合同和实际 `internal/node/cert`/state 路径。当前仅有 renewal restart 适配 leaf；没有现成证书状态出口或完整签发/状态来源。这是后继选择线索，不冻结新的证书合同，也不据此把 F06 假实现为完整。

PM 最终启动短包给出唯一分支 `codex/pm09-n10-f02-collect-xray-metrics-1365`、冻结文档 `61e0db71`，Worker `01a0bece-2f47-7762-a898-382b6886673e` 已 materialize 于 a45d，PM 实核 Luna/max/full-never 并同步 #805。Supervisor 只接收 PM 生命周期证据，不直接管理 Worker。

本任整理 STATUS 中上轮 F01/F04 重复过程细节，保留有效能力、字段/错误边界、公开验收和最终包入口；完整固定证据仍由前任专题和 #1356 保存，不重做产品终验。

## 证书来源的定向跨领域判断

由于 N09-F07 的生产状态来源尚不存在，本任创建正式只读 Reviewer `01a0bed4-2376-7df1-8c79-7e9d0bbbeabf`，App assigned 62b5，latest turn `01a0bed4-25a4-79f2-83ac-a601b913108f` inProgress/error=null；rollout 实核 Astra/medium、danger-full-access/never。只读 PM12 状态来源、PM01 Meta provider 与 PM09 消费边界，输出 #1363 评论，不改代码/catalog、不审批在途 F02。初核 MetaRepository 真实可用，但实际生产只有 node.id，没有证书记录 producer；具体建议待固定 Reference 源码核对后返回。

## 额度中断后的原班恢复

用户原文（2026-09-20）：

> 额度问题中断, 请继续(原班人马)

原 Reviewer latest `01a0bed4-25a4-79f2-83ac-a601b913108f` 与原 PM 最新 `01a0bee2-4146-73e3-ad5d-355d608e3e21` 均 fresh 确认为 403 用户额度不足而 failed，尚未最终交付。收到用户“继续”后直接向这两个原任务发恢复指令，不归档、不替代、不重复新建，不把额度限制记为项目 RED；Worker 仍由原 PM 核实并恢复/验收。fetch 后产品 PR #1366 Open，head `8bd47787daaa8d70763412f486b22f84c72188fe`；全局 #1363/#1364 与原分支保持，保留当前三份未提交全局文档修改。

恢复已实际启动：原 PM 最新 turn `01a0bee4-ccfd-7853-a363-55c0f90c0d65`、原 Reviewer 最新 turn `01a0bee5-29af-75c2-a823-6e5f18273765` 均 inProgress/error=null。PM fresh 回执确认 assigned39f5、自有环境/sudo和原 #1365/#1366；原 Worker 最新 interrupted/error=null 且缺最终包，PM只恢复原Worker完成已有代码/test/task收尾，不重做实现。后续独立验收与README/catalog集成仍由原PM负责。

## Reviewer 最终结论与自然归档

[正式定向证据](https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665) 已完整读取。唯一下一片为 PM12 N09-F05 真实文件安装与安装记录生产，之后分别交付 N09-F07 → PM09 N10-F05。通用 Meta Get/Set 已存在但没有证书 producer；不通过测试预填 JSON 假装生产链已通。PM12 在现有 cert 包永久拥有 `cert.installations` 单 key JSON/证书 DTO，保留 profileID→目标路径及最近持久化安装 stage/outcome/time，后继从真实 PEM 取 DNSNames/NotAfter；不另建 repository/migration/PM00 注册。

需由后继指定唯一 catalog 集成者增加 N09-F05→N03-F04 及反向 caller，保留其 Set 和 F07 Get 边；不得现在借 F02 越权修改。F05 显式候选证书/配对私钥、预期域名、固定目标和旧文件恢复上下文，成功只代表文件安装及安装记录；不等于签发/续签/Core reload/限制就绪。文件与 SQLite 非跨介质原子，不新增通用事务/后台补偿/retry。真实失败保 cause/阶段，持久失败不能冒称已记录该尝试。

Reviewer 实读 acme.sh `181425b3c8373ca23c0664948b97edf5ed84e9c5`、lego `30c97b159cd7c595b01fdddecec41507cc8f75e3`：安装路径可能早于安装成功保存，续签计划不是 NotAfter；采用真实 PEM/显式路径/阶段记录，拒绝目录猜测、任意reload旁路及替换ACME框架。具体阅读文件行、最小真实文件+SQLite验证、PM12 README/F06 leaf、PM09依赖和module-map Reference项的精确修订交接均在评论。本判断非产品终验，无需用户新产品裁决；PM09相关只读依赖已交活动原PM顺手整理，不扩本片代码/catalog。

Reviewer 原任务恢复后 latest turn `01a0bee5-29af-75c2-a823-6e5f18273765` 自然 completed/error=null，已提交完整公开包；Supervisor原生归档并由archived list回核，assigned62b5 fresh clean/detached后定向回收。未创建替代Reviewer，未触及保全资源。Zcode none：本片为主线必需且涉及私钥/恢复的provider，未新增Reference manifest ID，公开返回无待验收。

## 本任自然收口边界

本轮接管、额度恢复、PM验收通信及证书跨域判断累积后，Supervisor停止新增产品派遣，继续等待原PM09自然最终返回；不催促/中断原Worker或PM，不更换原班人马。Reviewer已完成。待全部原任务返回后，fresh核验并持久化完整证据，按用户默认自动交接创建和核验继任实际启动；继任继续已确定最小依赖，不继承本任冻结。

PM原#1366验收通过，fixed实现8bd47787、产品final d1417d93；合并REST502后平台报告进行中，结果须由PM在原链核实，不能提前宣称MERGED。Reviewer给PM09的证书README补充到达合并进行中之后；若fixed head已合并，可由#805精确交接并在真正下次PM09 intake补入，不为新说明另开产品PR，全局已保存其公开来源。

## N10-F02 最终交付与本任收口

[#1366](https://github.com/wcyws/xui/pull/1366) MERGED、#1365 CLOSED；[PM最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5749990541) 已完整读取。实现/固定验收 `8bd47787daaa8d70763412f486b22f84c72188fe`，Worker final `1a5120263dd2a5e708efd71cbd9aa22a1ca71cc7`，产品 final `9fde837e1d0ef95675f4ca7278d6c6b798318a94`，merge `8db2f74c665ee050df0f49a8c725eec9a8d7a8d3`。三处metrics树同为`d14a2df338197de0d21609feef6dc1d0f51d6ee7`；final/merge整树同为`6dc86d0082075ff99a78a24b06f5f4368fab9618`。Supervisor fresh核Git/GitHub、路径/树、PM README/task及公开证据，未重跑产品终验。

`NewXrayMetricsCollector().CollectXrayMetrics(ctx) XrayMetrics` 一次复用N04-F05，四nullable段保存runtime原始PID/RSS/start/exit、版本、systemd自动重启数、进程所属监听；Unavailable保存具体cause文本，非可供errors.Is的error对象。版本来自活PID exe，socket从同PID fd/net读取，限TCP LISTEN与未连接且绑定端口UDP，inactive/正常空监听/真实读取失败区分。近邻观察不是原子时间，不改状态、不缓存或重试，不宣称配置应用/业务ready；无PM08/shared/calls/依赖/F01/F03/F04改动。

[PM独立验收](https://github.com/wcyws/xui/pull/1366#issuecomment-5749958549)：6项定向PASS0.060s无SKIP，真实官方Xray26.7.28/PID/proc/version/TCP/UDP及控制进程socket排除，未注入时systemctl真实失败；临时overlay2项PASS0.063s，正常无socket活进程非nil空列表，真实fd/net ENOTDIR错误保留path/cause。固定官方zip digest与binary核验通过。StartedAt和NRestarts=3是协议fixture，live Core为IPv4、IPv6映射仅fixture；不证明真实systemd成功/自动重启生命周期/部署ready。PM在原Worker修正了PID网络命名空间和未绑定UDP两项，未扩大测试或另建返修任务。

产品仅metrics/xray_metrics.go及test，README/task与两catalog只改N10-F02 input/output/state，共六文件；证书F05→F07→N10-F05依赖及公开来源已安全进入最终PM09 README，不再遗留该补充待办。两合并API持续502/in-progress且main未推进后，PM在原assigned工作区执行标准双父Git merge与非force main push；GitHub真实登记同一merge/Issue关闭并删远端head，无平台状态歧义。

用户“原班人马”恢复已完整兑现：原Worker latest `01a0bee5-6a31-7741-98bf-ed4602ec7cd7` 自然completed/error=null，由原PM原生归档回核，clean/detached a45d和唯一本地/远端branch及精确tracking ref回收。原PM latest `01a0bee4-ccfd-7853-a363-55c0f90c0d65` 自然completed/error=null、最终包齐全后，Supervisor原生归档回核，clean/detached39f5定向回收。Reviewer同样原任务自然收口。共享main已ff-only同步8db2f74c且tracked clean；c002等保全资源未动。

本片完整N10-F02新增1项/3点，继承估算558/1571点（35.5%）、204/534项（38.2%），非端到端完成率。Zcode none：必需provider，#287无新manifest ID、#288无新Dashboard/Nodes/Task DTO或独立语料价值、#289无brief、#292无formatter；无待接回结果。完整F06/IPC/SSH/polling/Agent、中心B水位/资格/完整Push仍未闭合。

所有已派Role已自然最终返回，无待恢复、待返修或待验收任务。本任只完成六份全局文档的原#1363/#1364最终验证和合并，再原生创建并核验继任实际启动；以后不再编辑或调度，由继任先fresh接管报告、确认本任自然completed/error=null且无活动工作后归档。assigned01ef无保全要求，归档后fresh clean/detached可回收，c002严禁回收。下一任按Reviewer公开结论fresh确认PM12 N09-F05及唯一catalog授权，不因接管立即再交接、不继承本任冻结。

## Zcode 状态询问

用户原文（2026-09-20）：

> zcode情况?

本任重新查询四个公开执行/返回标签及相关Reserve后答复：协议保持启用，本轮未投递；Core指标和后继证书安装属于主线必需provider，不可投递。四类Reserve仍按各自触发条件处理，本轮没有新增Reference ID、已验收UI DTO/可选语料价值、PM16资产brief或formatter变化。不从公开队列推断外部执行端进程，不宣称实时后台通知；动态队列使用时重新查询。
