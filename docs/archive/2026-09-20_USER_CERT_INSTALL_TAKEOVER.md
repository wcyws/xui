# Core 指标交付后的证书安装自动接管

## 完整委派原文

以下原文完整保全；历史状态只作线索，执行以 current 与 fresh 事实为准。

```text
<codex_delegation>
  <source_thread_id>01a0bec7-c92a-7630-897b-e057ee578ff7</source_thread_id>
  <input>你是 XUI 新正式 Supervisor，已授权自动继任并持续主线，无需再次开始。先从 App 实际 assigned cwd 执行唯一启动链 fresh 接管，不因接管立即再次交接。必须完整读最终回执 https://github.com/wcyws/xui/issues/1363#issuecomment-5750020559 和 /tmp/xui-supervisor-core-telemetry-handoff-1363.md，以及定向证书Review https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665 。最近main3bf481099c7b0c16b479d67069b54538fbe4af45只作线索，必须fetch。旧Supervisor 01a0bec7-c92a-7630-897b-e057ee578ff7 此后仅等你实际启动，不再编辑调度；你先报告接管，再确认它latest turn自然completed/error=null且无活动工作后归档，不在其等你启动时归档。其assigned01ef归档后fresh clean/detached可回收，c002严禁回收。完整交接如下：

# XUI Supervisor：Core 指标交付后的自动接续

用户默认裁决：“除非我说手动交接, 不然一律自动交接”。本次已授权自动继任并持续主线，无需用户再说开始，不因接管立即再次交接。最近用户“额度问题中断, 请继续(原班人马)”已完整兑现：原PM/Worker/Reviewer恢复并自然完成，没有替代任务。现在原班任务全部交付，按默认方式接续下一最小依赖。以后确需交接仍停止新增调度、等待已派Role自然最终返回、持久化，再原生创建并核验继任实际启动，不能只给提示词或排队回执。

从App实际assigned cwd/docs/README.md走唯一启动链：USER_REQUIREMENTS→USER_DIALOGUE索引→archive索引→routes/SUPERVISOR→SUPERVISOR_REMINDER/STATUS→fresh Role/Git/GitHub/catalog/必要代码。完整读本包、#1363最终回执，以及docs/archive/2026-09-20_USER_CORE_TELEMETRY_TAKEOVER.md中完整委派/原班恢复/交付证据。必须fetch；本包SHA、旧STATUS、本任冻结只作线索。只在实际assigned cwd编辑，不回共享/work/xui编辑、不另建替代工作区；共享main正常ff同步按GITHUB执行。

Supervisor/Reviewer/PM实际gpt-6-astra/medium、danger-full-access/never，当前用户自有HOME/CODEX_HOME/gh/sudo；本任capi HOME=/home/capi、CODEX_HOME=/home/capi/.codex。Worker默认Luna/max，所属PM实证不可用才原任务切Terra/max并记原因，不重复建无回复任务。Supervisor保持轻量，只管理正式PM/Reviewer及全局文档/生命周期，不创建管理Worker、不实现/终验/返修/merge产品。下级提示写全唯一链、Role route/current、具体代码文档allowlist、必要历史、各Role own current/route/index/历史责任、冲突上报、模型权限与自有环境。普通技术先真实Reference自主择优，真正产品取舍/未授权业务删除才问用户。多轮通信后自检职责漂移，不把局部结论当全局指令。

## 当前真实交付

本任01a0bec7-c92a-7630-897b-e057ee578ff7，host remote-ssh-codex-managed:capi，assigned01ef。接管基线a6134534480158d17871bbc0a703697f792ea774。前任01a0be9b latest01a0be9b-aa4e-7881-98f0-5e25086df8b5自然completed/error=null、确认继任实际启动后，本任先报告再原生归档回核；clean/detached800f定向回收。

PM09 N10-F02已完整交付：#1365 CLOSED/#1366 MERGED；fixed实现8bd47787daaa8d70763412f486b22f84c72188fe，Workerfinal1a5120263dd2a5e708efd71cbd9aa22a1ca71cc7，final9fde837e1d0ef95675f4ca7278d6c6b798318a94，merge8db2f74c665ee050df0f49a8c725eec9a8d7a8d3。
验收：https://github.com/wcyws/xui/pull/1366#issuecomment-5749958549
最终包：https://github.com/wcyws/xui/issues/805#issuecomment-5749990541
三处metrics树d14a2df338197de0d21609feef6dc1d0f51d6ee7一致；final/merge整树6dc86d0082075ff99a78a24b06f5f4368fab9618。Supervisor只核高层/树，未重跑产品终验。

NewXrayMetricsCollector().CollectXrayMetrics(ctx) XrayMetrics：一次N04-F05，runtime原始PID/RSS/start/exit；活PID exe版本；同PID fd/net中TCP LISTEN/未连接bound UDP；systemd NRestarts只表示自动重启计数，可reset，不是lifetime/manual总数。四nullable段+Unavailable cause文本，保留独立成功；inactive、正常空listeners、真实读取失败区分；文本cause不是errors.Is对象。无cache/retry/daemon/系统修改/公网探测，不宣称配置应用/限制/业务ready。产品仅metrics/xray_metrics.go及test，README/task和两catalog只改F02 input/output/state，共六文件；无PM08/shared/calls/go依赖/F01/F03/F04改动。

PM独立6定向PASS0.060s无SKIP；真实官方Xray26.7.28/proc/version/TCP/UDP及其他进程socket排除，生产无systemd真实失败。临时overlay2PASS0.063s，活无socket进程非nil空列表、真实fd/net ENOTDIR错误保path/cause，公开验收含复现。成功StartedAt/NRestarts=3是systemctl协议fixture，主机PID1=supervisord；live Core为IPv4，IPv6仅fixture。不宣称真实systemd成功/自动重启生命周期/服务部署通过。PM原Worker修正网络命名空间及未绑定UDP后验收，不重演。

GitHub REST/MCP合并持续502/in-progress且未实际合并，PM在自己的assigned cwd对同一accepted head标准双父Git merge、非force push main，GitHub现真实MERGED/CLOSED并删head。不是旧#1348的平台差异，不重做产品merge。PM09 README已包含证书F05→F07→N10-F05同DTO依赖和公开来源，无待补该句。

## 原角色终态

PM01a0beca-bf1e-7193-af8d-5873d130d547 latest01a0bee4-ccfd-7853-a363-55c0f90c0d65自然completed/error=null、完整包后已归档回核，clean/detached39f5回收。Worker01a0bece-2f47-7762-a898-382b6886673e实际Luna/max，latest01a0bee5-6a31-7741-98bf-ed4602ec7cd7自然completed/error=null，由原PM归档回核，a45d/唯一产品branch及精确tracking ref回收。
Reviewer01a0bed4-2376-7df1-8c79-7e9d0bbbeabf latest01a0bee5-29af-75c2-a823-6e5f18273765自然completed/error=null，最终评论后归档回核；clean/detached62b5及ignored Reference缓存定向回收。无待返回、待验收、待修复或需恢复Role；不恢复已交付任务。

## 下一片：证书真实安装生产者

必须完整读正式只读结论：https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665 。它是定向依赖/owner判断，不是产品终验，无新用户产品裁决。

fresh后唯一自然候选PM12 N09-F05 InstallCertificateFiles(result)：真实候选PEM/配对私钥、预期域名、profileID、显式固定目标及旧文件恢复上下文；验证/安装并生产真实安装记录。现有Meta Get/Set已存在，但生产只有node.id，无证书producer；不能手工预填JSON假装已有完整链。后继分别F07同库Meta+指定PEM只读→PM09 N10-F05同DTO/error委托→再F06外层，不合包。

建议PM12在现有internal/node/cert永久拥有cert.installations单key JSON及证书DTO，按profile保存目标路径和最近已持久install stage/outcome/time；域名/到期后继从真实PEM DNSNames/NotAfter读取，不复制成到期缓存。文件与SQLite非跨介质原子，不能新增通用事务/后台补偿/retry；保留本次失败恢复材料和真实错误，持久失败不冒称该尝试已记录。安装成功不等于签发/续签/Core重载/限制就绪。具体字段和最小实现由owning PM先Reference自主冻结，不让Supervisor接管设计。

PM12产品只需现有cert路径；无需专门repository/migration/PM00注册或改PM01代码。后继Supervisor需明确唯一catalog集成owner/allowlist：N09-F05新增GetMeta调用及N03-F04反向caller/active edge，保留Set和F07 Get；按本片实际完成范围同步input/output/state。不要无授权同时改F07/F06等未实现合同。Reviewer指出module-map PM12 Reference列表缺已登记acme.sh、PM12 README旧文档轮/现存adapter措辞及N09-F06已交付leaf需由真正PM12 intake精确整理；PM08 README另有旧#1303当前措辞留真正owner后继，不专为旧句找活。

Reference已实读：acme.sh181425b3c8373ca23c0664948b97edf5ed84e9c5、lego30c97b159cd7c595b01fdddecec41507cc8f75e3，精确文件/行和采用拒绝均在Review。安装路径可能在成功前保存，Renew计划不是NotAfter；不扫描任意acmehome猜profile，不任意reloadcmd旁路PM08/PM10，不更换ACME框架。最小证明用候选真实证书/私钥+生产Node SQLite调用真实F05，查文件/记录/reopen、无效候选和真实写失败；无CA/DNS请求，不把测试证书安装进生产，不搞全仓矩阵。

## 沿用边界与保全

N10-F01/F03/F04及流量N05-F01/N03-F13/N05-F07已交付，不重做。完整F06/IPC/SSH/polling/productionAgent、中心B水位/资格/完整策略/Push仍缺。PM10独占contracts/traffic/snapshot.go和B账本，PM09同DTO搬运；node两total非用户上下行，逐行UpdatedAt不证明在线/freshness/原子批次；空node/[]非ready或确认零用量，旧累计/解绑行保留。F11按nodeID+ClientID lifetime水位仅计新增，不raw-reset重加；B reset保留lifetime/raw/水位，迟报按中心收到时间入新周期。A/B策略repository和2010/2011、Frozen/typedRevision/C10-F08/纯Bundle已交付，不重做；完整资格不能空策略/全放行。

严格保全/home/capi/.codex/worktrees/c002/xui及锁、六refs/pm17-preserve、旧branches和/tmp/xui-pm17-f21-preservation/old-stack.bundle。c002曾缺失后恢复；本任核目录/锁/trackedclean/refs/bundle，未重做全字节校验。禁止广泛prune或旧stack merge/rebase/delete。Dependabot#1362/nanoid有Open PR，保留，其他live分支也fresh核，不当孤儿。

完整读已启用docs/core/ZCODE_COLLABORATION.md；自然调度/等待/收口fresh核返回与相关Reserve，交owner验收，回执published或none具体原因，不专门找活/不宣称后台实时通知。本轮Core和后继证书provider不可投，#287无新manifest ID/#288无新Dashboard/Nodes/Task DTO或独立语料价值/#289无brief/#292无formatter，无待返回结果；后继仍fresh。

继承实现覆盖558/1571点35.5%、204/534项38.2%，本片+1项/3点，不是端到端完成率。原班额度恢复原文、完整委派、两Role证据/下一依赖均在六全局文档和#1363。最终全局回执追加于下方。

本任只等继任实际启动，然后不再编辑/调度并自然结束。你先fresh接管报告，再确认本任latest turn自然completed/error=null且无活动工作后归档，不能在我等你启动时归档。assigned01ef无保全要求，归档后fresh clean/detached可回收；c002严格保留。把自己的接管与前任归档沿自己的唯一全局Issue/branch/PR持久化。

## 全局文档最终回执

#1364 MERGED/#1363 CLOSED。最终head12a677fd7781c555801fb4bd97d0263502b9d350，merge3bf481099c7b0c16b479d67069b54538fbe4af45；final/merge整树86e70cf8833dcbf469cb9c5cafe2aa78b23ba783一致，六文档逐文件一致。179本地链接/锚点、六文件allowlist、完整原始委派逐字保全及diff检查通过，catalog fresh534项/1571点。本任没有产品终验。

自身文档REST合并也502，fresh确认未合并/main未推进后，在assigned01ef以标准双父Git merge+非force push main完成同一PR，GitHub稍后真实登记同一merge并关闭Issue、删head，无平台歧义。HEAD/main/origin/main均3bf48109，assigned01ef clean/detached；共享main已ff-only同步且tracked clean。唯一本地/远端文档branch和精确tracking ref已回收。PM39f5/Reviewer62b5/Worker a45d均自然收口，c002等保全不动。

用户随后询问“zcode情况?”，已fresh四公开队列和Reserve并答复：协议启用，本轮无可领取/待验收任务，四Reserve没有新增触发；本片及下一证书前置属于主线必需，不投递。该原文与事实已在本轮archive保全，动态队列后继再查。

此回执及交接包在创建继任前完成；此后本任仅核验继任实际启动，不再改仓库或新增调度。继任真正启动后本任自然结束，再由继任确认自然终态及无活动工作后归档01a0bec7-c92a-7630-897b-e057ee578ff7。不能把排队clientThreadId当启动证明。
</input>
</codex_delegation>
```

## fresh 接管与前任收口

2026-09-20，Supervisor `01a0bef3-1a6a-7f13-9a2d-74199702e8c0` 在 App assigned e1dd 完成唯一启动链，完整读取前任 Core 专题、临时交接包、[#1363 最终回执](https://github.com/wcyws/xui/issues/1363#issuecomment-5750020559)及[证书 Review](https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665)。rollout 实核 Astra/medium、danger-full-access/never，当前 capi 自有 HOME/CODEX_HOME、gh 与 sudo。fetch 后 HEAD/main/origin/main 均 `3bf481099c7b0c16b479d67069b54538fbe4af45`，工作树干净；#1364/#1366 均真实 MERGED。

本任先报告实际接管，再核前任 `01a0bec7-c92a-7630-897b-e057ee578ff7` latest turn `01a0bee4-61e8-7531-844e-1d290b87b247` 自然 completed/error=null；无活动工作，原生归档后由 archived list 回核。前任 assigned01ef clean/detached，按授权定向回收。c002 目录/锁/tracked clean、六 preservation refs、旧 stack 与 bundle 存在，保全不动；没有广泛 prune，也未重做完整归档字节校验。

本任唯一全局文档 Issue [#1367](https://github.com/wcyws/xui/issues/1367)，分支 `codex/supervisor-cert-install-1367`，仅六份全局文档。Supervisor 不实现、终验、返修或合并产品。

## 主线范围与唯一集成 owner

fresh 核对 active N09-F05/F07、N03-F04/F05、PM12 README 与实际 cert/Meta 实现：只有 renewal restart leaf，Meta 通用 Get/Set 已有，尚无真实证书安装 producer。选 PM12 N09-F05 真实安装并生产记录；后继 F07→PM09 N10-F05 分别推进。PM12 自主实际读取 Review 所列 acme.sh/lego 源码后冻结具体字段和最小行为，不把普通实现选择交给用户。

PM12 永久拥有现有 cert 包内的安装记录/证书 DTO；本片显式候选、预期域名、目标和旧文件恢复上下文，使用同库 cert.installations 单 key，保其他 profile。安装成功不等于签发/续签/Core 重载/限制就绪；磁盘与 SQLite 非跨介质原子，失败保留 cause、实际阶段和恢复材料，持久失败不能宣称该次结果已记录。后继到期事实读取真实 PEM，不新增缓存、通用事务、后台补偿或 retry。

PM12 是本片唯一 catalog 集成者：两合同载体只更新 N09-F05 本片字段及 N03-F04 反向 caller，active_call_edges 只补 F05→F04，保留原 Set/F07 Get；module-map 只补 PM12 已登记 acme.sh Reference。F07/F06/N10-F05 未实施合同不改，产品只在 cert 本片文件，不扩 PM01/migration/PM09/IPC/中心/共享依赖。PM12 真正 intake 精确清理 README 旧文档轮/现存 adapter 措辞，并保留 F06 已交付 leaf 证据和完整目标的区别。

Zcode：none，本片是主线必需且涉及私钥/恢复的 provider，不可投。相关 Reserve 没有新增 Reference ID、Dashboard/Nodes/Task DTO 独立语料价值、PM16 资产 brief 或 formatter/version 触发；公开返回按自然工作节点 fresh 查询，不声称后台通知。


## PM12 实际启动

正式 PM `01a0bef5-0cab-79f1-86d2-b399740192f2` 在 assigned456d 已实际启动，latest turn `01a0bef5-0efc-7571-a1e2-12408887d7b1` inProgress/error=null；rollout实核 Astra/medium、danger-full-access/never。产品allowlist与六全局文档隔离，PM自行处理普通Reference/实现与Worker生命周期。

PM启动短包进一步确认自有环境、gh/sudo、tracking #1030无待恢复Worker和F05无重复任务；唯一产品分支 `codex/pm12-n09-f05-install-certificate-files`。PM负责其README旧句与F06 leaf文档整理，Supervisor没有接管领域设计。全局文档已提交 `eef86f60`，唯一[PR #1368](https://github.com/wcyws/xui/pull/1368)；六文件allowlist、完整原始委派逐字保全、181处本地链接/锚点及diff检查通过。

PM再次短包确认唯一Worker已实际启动，真实Luna/max、danger-full-access/never，由PM管理；[Function #1369](https://github.com/wcyws/xui/issues/1369)、[冻结task](https://github.com/wcyws/xui/blob/codex/pm12-n09-f05-install-certificate-files/docs/pm/PM12/workers/N09-F05.md)与#1030已互链，冻结提交`ec514d6a`。Supervisor仅收PM启动证据，不读取Worker未提交实现或测试进程。

PM首轮验收在原Worker链发现并修正空预期域名及PEM损坏块跳过问题；PM实测标准库解码行为后处理候选完整性，未扩展签发/CA验证。已有成功记录后的真实SQLite拒写与恢复材料证明由PM独立验收，最终通过与限制以最终公开包为准。Supervisor只接收短包，不接管实现或终验。

## F05 最终交付与自然生命周期

[#1370](https://github.com/wcyws/xui/pull/1370) MERGED / #1369 CLOSED，正常GitHub merge成功。fixed产品 `725beac841d1ad8180eabb70b429e0449048afb2`，Worker final `5e52b92cbbdf729519407e0bdbb03abee96d0ea7`，final `0e701305f8492177a6de92aa5b4e223bbd18779d`，merge `9904ca470d4ae8a5ed96b9d630e54df6fb8d1b84`。Supervisor fresh核三处cert树同为`3385602b6a23dd7c840f21d63aea66b8a5cfefa7`，final/merge整树同为`d6c64f38208780072348588db4c269e774767fb0`，并核PM README/task、catalog范围与GitHub状态；没有重跑产品终验。

[独立验收](https://github.com/wcyws/xui/pull/1370#issuecomment-5750128182)：7定向PASS0.075s、2临时overlayPASS0.031s无SKIP。真实测试fullchain/key与生产Node migration/Meta调用F05，证明目标字节、0600 key/backup、其他profile、reopen与真实文件/SQLite错误；已有成功后query_only拒写保旧JSON、确切备份、replacement flags和SQLite code8，随后缺文件与拒写保留双cause。正常无尾换行PEM死循环由PM复现并在原Worker/PR简化修复重验，详见[先前finding](https://github.com/wcyws/xui/pull/1370#issuecomment-5750117710)。FS故障限替换前staging，第二rename部分flags仅代码核对；无CA/DNS/生产证书安装、信任/到期策略、自动恢复或crash原子/完整ACME/Core ready证明。

产品仅`internal/node/cert/{install_certificate_files.go,install_certificate_files_test.go,certificate_installation.go}`；PM README/F05task/F06leaf和授权四catalog，共10文件。两catalog只F05合同/F04caller，唯一新增Get边，module-map仅已有acme.sh Reference项；无F07/F06/N10-F05合同或产品扩张。PM12永久拥有`CertificateInstallations`/`CertificateInstallation`/`InstallationResult`和`CertificateInstallationsMetaKey`；caller负责串行、备份生命周期及外层恢复。安装成功不等于签发/续签/重载/ready；持久失败后的旧记录只称最近已持久事实。

[最终包](https://github.com/wcyws/xui/issues/1030#issuecomment-5750140819)完整。Worker latest `01a0bef7-b274-7971-9dcc-af2d1107a90e` 自然completed/error=null，由PM归档回核，clean/detached40fb与本片缓存、唯一本地/远端产品branch及精确tracking ref回收。PM latest `01a0bef5-0efc-7571-a1e2-12408887d7b1` 自然completed/error=null、完整返回后由Supervisor归档并列表回核；clean/detached456d及无保全的ignored Reference缓存定向回收。共享main已按GITHUB ff-only同步9904ca47；c002/锁、六refs/旧stack/bundle未动。

本片+1项/3点，继承实现覆盖561/1571点（35.7%）、205/534项（38.4%），不是端到端完成率。Zcode none：本片主线必需、私钥与恢复不可投，四Reserve无新manifest ID、已验收UI DTO独立语料价值、PM16brief或formatter/version触发。返回仍按自然节点fresh核，不宣称实时通知。

## 后继与自动接续

本轮完整接管资料与验收往返累积后，Supervisor停止新增调度，全部已派Role已自然最终返回；先完成唯一#1367/#1368全局文档链，再原生创建并核验继任实际启动，不只留排队回执或要求用户再次开始。继任先fresh接管报告，再确认本任自然completed/error=null且无活动工作后归档。e1dd无保全要求，归档后fresh clean/detached可回收；c002严禁回收。

下一片PM12 N09-F07读真实F05记录与指定PEM，域名/到期来自DNSNames/NotAfter，后继PM09 N10-F05直接消费PM12同DTO/error，不自建第二份证书状态。没有记录与记录存在但文件失败必须区分；未实现阶段不能冒称成功。具体字段/错误与最小证明交owning PM按真实Reference自主冻结，Supervisor只明确唯一catalog owner与allowlist。F05已交付，不重做；完整ACME/恢复/限制/IPC/SSH/polling/Agent仍独立。

精确领域残留：PM最终短包称无待改，但main PM12 README Reference行仍有“当前实际代码只有restart leaf”，与本片新安装provider不一致。已由Supervisor明确交真正F07 PM自然intake顺手修正，不为旧句另开专项或恢复已交付Role。PM08 README旧#1303措辞仍留其真正owner后继；其余Reference来源和F06 leaf边界保留。
