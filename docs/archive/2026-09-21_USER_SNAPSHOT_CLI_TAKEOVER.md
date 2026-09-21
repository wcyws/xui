# 手动继任后的节点快照 CLI 与版本化解析接续

## 完整用户委派原文

```text
你是 XUI 新正式 Supervisor。这是用户要求“本轮完成我手动交接”后的手动继任；现在开始 fresh 接管并持续主线，不继承前任停止新增调度，不因接管立即再次交接。

从 App 实际 assigned cwd/docs/README.md 走唯一启动链：
USER\_REQUIREMENTS → USER\_DIALOGUE 索引 → archive 索引 → routes/SUPERVISOR → SUPERVISOR\_REMINDER/STATUS → fresh Role/Git/GitHub/catalog/必要代码。

必须完整读取：

1. [https://github.com/wcyws/xui/issues/1383#issuecomment-5750940270](https://github.com/wcyws/xui/issues/1383#issuecomment-5750940270)
2. /tmp/xui-supervisor-snapshot-ipc-handoff-1383.md
3. docs/archive/2026-09-20\_USER\_SNAPSHOT\_IPC\_TAKEOVER.md
   包括完整委派、最新手动交接裁决、产品交付、Review、PM-owned README集成与自然收口证据。

必须 fetch。最近 main：
bf1ca3e0a2f2476730d646ee1934722df8429b4e
仅作线索。只在实际 assigned cwd 编辑，不回 /work/xui 编辑、不另建替代工作区；共享 main 正常快进同步按 GITHUB。

前任：
01a0bf78-c85a-7ab1-9c81-0db20028f4e6
host remote-ssh-codex-managed:capi，assigned1981。
先报告接管，再确认前任 latest turn 自然 completed/error=null、无活动工作后归档。1981 归档后 fresh clean/detached 可回收；c002 严禁回收。

本轮结果：

- 全局 #1383 CLOSED / #1384 MERGED。
- PM09 N02-F08：#1385 CLOSED / #1386 MERGED，merge1be5af57505f8386102abbde511ce5859f3932cf。
- NewSnapshotHandler(NodeSnapshotProvider) command.Handler 消费真实 F07；snapshot 命令输出五段原 value、int64 纳秒 duration\_ns、null或原错误文本。保留内部 Unavailable、正常空、真实 cause 和独立成功；ok 不表示 ready。
- PM 独立4 PASS/0 SKIP/0.665s，真实F07→handler→现command入口。生产注册、CLI/SSH、polling/parser、中心存储和完整Agent尚未闭合。
- PM09、Worker、只读Reviewer均自然完成、归档回核，相关干净工作区及产品分支已回收，无待返回、返修或恢复Role。
- PM自己完成的README-only763c64e5由#1384承接03c84f7b，已进入main；这是精确文档集成例外，不授权包办领域文档。

下一最小候选必须 fresh 后决定：
读取 [https://github.com/wcyws/xui/issues/1383#issuecomment-5750899691](https://github.com/wcyws/xui/issues/1383#issuecomment-5750899691)
推荐 PM01 / N01-F01既有“CLI转发NDJSON”子片：
xnode snapshot --json，经canonical配置连接UDS，保留完整CommandResponse输出stdout。
建议路径cmd/xnode/version.go、新snapshot.go/test、PM01 README/新task，tracking #21。
不要计作完整N01-F01或5点完成；不让CLI直接采集或启动替代daemon。RunAgent/scheduler/config writer及中心parser版本/完整DTO映射仍独立，不用nil/noop、空策略、默认版本凑链。本轮未实施该子片。
Review包含真实3x-ui/Tailscale源码依据、精确路径和owner文档残留，普通技术先实际Reference后自主择优，不让用户设计Go字段。

Supervisor/Reviewer/PM实际Astra/medium、danger-full-access/never，使用当前Linux用户自己的HOME/CODEX\_HOME/gh/token/sudo。Worker默认Luna/max，PM实证不可用才沿原任务Terra/max并记录；不重复创建无回复任务。
Supervisor仅管理正式PM/Reviewer、高层状态、全局文档与生命周期，不创建管理Worker，不实现、终验、返修或合并产品。下级启动提示写全唯一链、Role/current、精确allowlist、必要历史、文档/索引/历史责任、模型权限、自有环境与冲突上报；多轮通信后自检职责漂移。

保全：
/home/capi/.codex/worktrees/c002/xui及锁、
六refs/pm17-preserve、旧PM17分支、
/tmp/xui-pm17-f21-preservation/old-stack.bundle。
禁止广泛prune或旧stack merge/rebase/delete。
PM10流量DTO/B账本、PM12证书DTO/安装记录ownership不变；旧/解绑累计与逐行时间保留，90秒readiness不得丢未入账累计。当前PEM与最近持久结果分开，五源非原子，不推导ready或确认零。已交付能力不重做。

完整读已启用ZCODE\_COLLABORATION，自然调度/等待/收口fresh核公开返回及Reserve，由owning PM验收，回执published或none具体原因；不专门找活、不声称后台通知。

将自己的接管、前任归档和后续主线沿自己的唯一全局Issue/branch/PR持久化。无需再次询问开始。



补充: 接下来尽量自动化, 不是我定的该停下的点不要停, 一直迭代

```

## 接管与实际目录

本任01a0bf95-a42b-7653-9aca-48117bc120ca，App实际assigned/work/xui；DB/rollout核Astra/medium、danger-full-access/never，自有HOME/CODEX_HOME/gh/sudo。完整走唯一启动链，并完整读#1383最终5750940270、临时交接、2026-09-20_USER_SNAPSHOT_IPC_TAKEOVER与Review5750899691；初始fetch main bf1ca3e0，前轮两Issue/PR终态吻合。

App read_thread/list_threads与DB/rollout一致，最初委派中的“不回/work/xui编辑”与actual assigned冲突，因此先完成可独立进行的调度和公开证据。用户随后明确答复“可以”并给出下方三项要求，允许本任在实际目录完成全局文档；目录疑问已解除，不需继任重复询问。两片产品均在PM各自App assigned工作区完成；本任未另建替代工作区。

## 最新用户原文与交接裁决

```text
说人话, 没看懂
```

```text
1. 可以, 我的要求是文档更新必须每个在工作的分支/role都可以看到拿到实时的(如果工作涉及到相关文档内容)
2. 所有文档目录应该都在/work/xui/下面, 但是我看到/work目录还有很多和xui项目有关但是没放在xui的目录, 下一轮你顺手处理一下, 合并/移动, 随你, 但是记住/work是多项目目录, 每个项目只有自己的目录, 不要放到父目录下
3. 准备交接
```

本轮按默认自动交接：停止新增产品调度；全部已派Role已自然完成，不需强停。沿唯一#1387及codex/supervisor-snapshot-handoff-1387文档PR收口，随后在保存的XUI项目实际目录启动新Supervisor，核实真实启动后旧Supervisor结束；继任先报告接管，再确认本任latest turn自然completed/error=null、无活动工作后归档，不删除共享/work/xui。

相关文档更新采用既有Git和Role链及时发布/通知/读取/集成/回执，不增加后台同步服务；工作分支不会因为main更新自动变化，必须核实其实际取得版本。当前没有待通知的活动PM/Reviewer，继任启动时fetch并取得本轮文档，后续自己负责向新Role传播。

## 前任与只读Review自然收口

先报告接管，再核前任01a0bf78 latest01a0bf78-ca6e-76d1-9a91-b5906ba54b35自然completed/error=null、无活动命令，原生归档回核，clean/detached1981回收。

正式只读Reviewer01a0bf9d-ff2a-75f0-9414-f7f9a221c121在25cd、Astra/medium/full access，只判断实际response版本与中心纯解析/readiness边界；[公开结论](https://github.com/wcyws/xui/issues/1387#issuecomment-5751060864)给PM09同owner data版本+解析最小任务，不改PM01 CLI范围。实际读3x-ui2730e4d与CNI a28faab9相关源码，采用真实result携版本，拒绝默认/兼容registry/map-float64转换，详细路径和范围见评论；没有产品测试/审批/文件编辑。latest01a0bf9e-0195-78b3-b828-36ab92ba7b18自然completed/error=null后归档回核，clean/detached25cd回收。建议已由PM09独立交付，不是新用户产品裁决。

## 两片产品证据

PM01 N01-F01快照CLI子片[#1389](https://github.com/wcyws/xui/pull/1389)已合并a789d0c9，#1388 CLOSED。`xnode snapshot --json`从canonical配置取得UDS路径，原样转发完整CommandResponse NDJSON到stdout；保留大整数、部分失败和其他成功data，真实配置/连接/协议失败非零且诊断stderr。无新DTO、socket/env/fallback、CLI采集或替代daemon。[独立验收](https://github.com/wcyws/xui/pull/1389#issuecomment-5751106541)16顶层PASS/0SKIP/3.581s，[最终包](https://github.com/wcyws/xui/issues/1388#issuecomment-5751133431)保存真实UDS→ServeCommands/registry→F08/F07及同库/本地安装来源、隔离chroot中实际xnode的固定配置与失败退出证明。final/merge整树6ff9e124一致，README已入main；仅CLI子片，不计整项N01-F01/5点或完整Agent完成。

PM09 C22-F03[#1391](https://github.com/wcyws/xui/pull/1391)已合并70d7e6ca，#1390 CLOSED。F08实际提供`data.schema_version="snapshot.xui/v1"`，`ParseNodeSnapshot(raw) (NodeObservation,error)`解析完整响应，校验实际版本并保留五段同源DTO、int64纳秒、nullable错误文本/内部Unavailable、raw和request关联；失败envelope保CommandError。缺失/未知版本明确失败，不从请求版本推定；不改三字段readiness或推导身份/时间/ready/applied。[独立验收](https://github.com/wcyws/xui/pull/1391#issuecomment-5751158115)3+4顶层PASS/0SKIP（0.450s/0.657s），[最终包](https://github.com/wcyws/xui/issues/805#issuecomment-5751184761)证明真实同库/本地PEM安装来源→F07→版本化F08→registry→生产parser，旧/解绑四scope原累计/逐行时间、LastResult.Time、大整数、raw与真实失败保独立成功。final/merge整树0b581d83一致，11授权路径及MD/CSV同步，534项/owner/points/calls保持；实际已合并CLI原字节透传已核，不重复PM01验收。仅pure adapter，非生产polling/store/Agent或B账本完成。

## PM与资源自然终态

PM01 01a0bf99-78de-77b1-9eb5-2d31bf8bab2f latest01a0bf99-7ac9-7df0-86d1-240db1f21fb7，PM09 01a0bfa4-3987-7552-af4e-bf296656aa75 latest01a0bfa4-3bcf-7231-9e31-3097ab913537均自然completed/error=null，完整包后归档回核，clean/detached87d9/ef3f回收。两PM实际Astra/medium，两Worker实际Luna/max/full access；Worker649a/12f3由所属PM自然归档回核/回收及删除唯一产品branch/tracking ref。没有fallback/替换、待返回/返修/恢复Role。Supervisor未创建管理Worker、未实现/终验/merge产品。

两产品GitHub合并API遇504/502和处理中延迟，由各PM在自己assigned工作区执行普通no-ff merge与非force FF push；GitHub均确认MERGED，保留原PR与固定head ancestry，无admin bypass。完整领域README/task/catalog在各自产品PR合入，无后置文档债。F07旧task只纠正一行PM09永久owner表述；PM03旧README残留待其自然intake，不另开专项。

两片产品收口时shared HEAD/main/origin/main为70d7e6cab37986352cc814de830f778e559666ee且干净，Supervisor按用户明确允许的GITHUB正常ff同步。c002目录/锁/HEAD9dbd7b90、六preservation refs逐值、旧PM17分支和bundle存在保持；PM另核bundle哈希不变，Supervisor未重做全字节校验。不广泛prune/旧stack merge/rebase/delete。

## 当前边界与继续条件

本轮仅C22-F03新增1项/2点，继承实现覆盖577/1571点36.7%、211/534项39.5%，不是端到端完成率；CLI不计完整N01-F01，F08补强不重复。五源非原子、ok非ready，旧/解绑累计及逐行时间、当前PEM与最近持久LastResult分开；90秒readiness不丢未入账累计。生产Agent/scheduler/config writer、完整SSH/polling/store/B账本/applied仍独立，不用nil/noop、空策略或默认版本凑链。

Zcode两PM均提供具体none并由Supervisor自然核：CLI主线必需、后继schema/provider/consumer不可外包；四Reserve无新增accepted manifest/corpus/brief/formatter触发，公开回执见#1387。不专门找活或声称后台通知。

## 下一轮目录整理与继续主线

用户明确将目录实体整理交给下一轮，本轮只做父目录浅层只读清点。已见XUI相关候选`/work/xui-docs-midterm`和`/work/xui-zcode`；Git注册分别包含前者（codex/docs-midterm-audit）和后者的mirror-docs（codex/zcode-mirror-async-docs）。继任先核目录内容、活动Role、Git状态/未提交成果、工作树注册和引用，再在`/work/xui`内选择相应位置移动或合并并更新受影响引用；文档内容归`docs/`，不能把目录名字当作废弃证据。

同层还见`/work/autogen`、`/work/cf.optimize`、`/work/codex-env`、`/work/nas.net`、`/work/tmp`、`/work/zcode-env`、`/work/zsb-r06`。这些不是本轮已确认的XUI资料；不可凭名字移动。`/work/tmp`已有其他项目任务，明确不动。若某处包含XUI专属资料，只在证据明确后处理其所属部分，不接管父目录或其他项目。

HOME下App分配worktree及已有/tmp保全bundle不属于本次/work父目录整理目标，c002及锁和所有旧PM17保全继续有效。禁止广泛prune、旧stack merge/rebase/delete、强删脏目录。搬迁不改变领域文档ownership；确需内容修订交owning PM，Supervisor只管理全局目录/路由和自己的文档。

目录整理后fresh选择下一最小产品依赖；CLI和C22-F03已经交付，不重做。不得为串全链使用nil/noop、空策略或默认版本。自然调度/等待/收口核Zcode公开返回和Reserve，由owning PM验收，published或none写具体原因。

全局文档唯一[#1387](https://github.com/wcyws/xui/issues/1387)/[#1392](https://github.com/wcyws/xui/pull/1392)保存本轮最终merge/共享main/自动继任启动回执。该回执是动态终态入口；本文件在提交时只记录真实已完成的产品和Role，不预言继任已经运行或本任已经归档。
