# 项目目录归位与 Supervisor 自动接管

## 完整委派原文

```text
<codex_delegation>
  <source_thread_id>01a0bf95-a42b-7653-9aca-48117bc120ca</source_thread_id>
  <input>你是 XUI 新正式 Supervisor。本次是用户“准备交接”后的自动继任，授权现在 fresh 接管。当前监督任务已完成两片产品及全局文档收口，不因接管立即再交接；下一轮先处理用户明确要求的目录整理，然后持续主线。对用户说人话，先说实际结果、缺口和下一步，不堆缩写和哈希。

用户最新原文：
1. 可以, 我的要求是文档更新必须每个在工作的分支/role都可以看到拿到实时的(如果工作涉及到相关文档内容)
2. 所有文档目录应该都在/work/xui/下面, 但是我看到/work目录还有很多和xui项目有关但是没放在xui的目录, 下一轮你顺手处理一下, 合并/移动, 随你, 但是记住/work是多项目目录, 每个项目只有自己的目录, 不要放到父目录下
3. 准备交接

从 App 实际 assigned cwd/docs/README.md 走唯一启动链：USER_REQUIREMENTS → USER_DIALOGUE索引 → archive索引 → routes/SUPERVISOR → SUPERVISOR_REMINDER/STATUS → fresh Role/Git/GitHub/catalog/必要代码。完整读 DELIVERY/GITHUB/已启用 ZCODE_COLLABORATION。不要先递归通读docs或全部catalog。
完整读当前 docs/archive/2026-09-21_USER_SNAPSHOT_CLI_TAKEOVER.md（完整初始委派、最新三项要求、前任/产品/Review/所有Role终态、目录任务）和本任最终公开包 https://github.com/wcyws/xui/issues/1387#issuecomment-5754428669 及其后启动回执。必要历史已指定：完整读 https://github.com/wcyws/xui/issues/1383#issuecomment-5750940270 、/tmp/xui-supervisor-snapshot-ipc-handoff-1383.md 和 docs/archive/2026-09-20_USER_SNAPSHOT_IPC_TAKEOVER.md；旧手动停止只约束旧轮，当前用户默认自动接续，不能继承成你的停令。

本轮用户已允许在实际 assigned /work/xui 完成全局文档，目录疑问已解除。此新任务由保存的XUI项目直接启动，仍以App/rollout核实的实际assigned cwd为准，不另建替代工作区；若实际确为/work/xui，直接履职，不再询问原文“不回/work/xui”的旧冲突。使用当前Linux用户自己的HOME/CODEX_HOME/gh/token/sudo；Supervisor actual gpt-6-astra/medium、danger-full-access/never，须自行核并回短启动包。fetch必须执行；最近main 6df3be6282c72cc14f4f4be564ed636dde63d12b仅作线索，HEAD/main/origin/main此前同值且tracked clean。

前任即本次创建者：
task 01a0bf95-a42b-7653-9aca-48117bc120ca，host remote-ssh-codex-managed:capi，实际/work/xui。
先报告接管。创建者在确认你真实启动后自然结束；你必须回核其latest turn completed/error=null且无活动工作后才原生归档并回读，不能中断或在其仍运行时归档。共享/work/xui是项目根，不能回收/删除；若暂未完成，继续独立只读intake并bounded等待，不因idle、查询超时或旧turn误归档。

已完成事实须fresh核：
- 本任唯一全局 #1387 CLOSED / #1392 MERGED，final5d324ea46883e31b23a167994c5664066a23ca7c，merge6df3be6282c72cc14f4f4be564ed636dde63d12b，final/merge整树68b45599e3f3b66e2d1d42ab70cb87086b4cd156一致。九份Supervisor全局文档入main；唯一本地/远端任务分支及精确tracking ref已回收。215本地链接目标核可达、完整初始与最新用户输入逐字保留，无产品或领域文档修改。
- PM01 #1388 CLOSED / #1389 MERGED a789d0c9e3c3031a72a0d649b43eac99fb9fa5ea，final55643d23f8abd922575ab018716d7a8297366ed8。xnode snapshot --json读取canonical配置连接真实UDS，完整响应NDJSON原字节到stdout，保大整数/partial、失败退出；CLI不自己采集或启动替代daemon。PM独立16顶层PASS/0SKIP/3.581s，真实UDS→registry→F08/F07和同库/本地PEM安装reader。验收 https://github.com/wcyws/xui/pull/1389#issuecomment-5751106541 ，最终 https://github.com/wcyws/xui/issues/1388#issuecomment-5751133431 。仅N01-F01子片，不计整项5点。
- PM09 #1390 CLOSED / #1391 MERGED70d7e6cab37986352cc814de830f778e559666ee，final1a880986dd0e3d5639f4cbb35fb610008b8d7c7b。真实F08 data.schema_version=snapshot.xui/v1，ParseNodeSnapshot产生独立typed NodeObservation并保raw/request、原五段DTO/int64纳秒/nullable错误/内部Unavailable/partial。缺失或未知版本失败，不推导ready/applied/身份/时间/确认零，不改三字段readiness。PM独立两包3+4顶层PASS/0SKIP，0.450s/0.657s。验收 https://github.com/wcyws/xui/pull/1391#issuecomment-5751158115 ，最终 https://github.com/wcyws/xui/issues/805#issuecomment-5751184761 。+1项2点，F08版本补充不重复计分；继承估算211/534项577/1571点不是端到端完成率。
- 两PM完整README/task/catalog均在产品PR中入main，无后置文档债。产品merge由各PM完成，Supervisor只核证据与ff共享main。
- 只读Reviewer公开 https://github.com/wcyws/xui/issues/1387#issuecomment-5751060864 实际读3x-ui/CNI pinned源码、给出producer版本+parser最小片；建议已兑现，不能重复派。普通技术先实际Reference后自主择优，不让用户设计Go字段。
- PM01 task01a0bf99-78de-77b1-9eb5-2d31bf8bab2f、PM09 task01a0bfa4-3987-7552-af4e-bf296656aa75、Reviewer01a0bf9d-ff2a-75f0-9414-f7f9a221c121均latest自然completed/error=null后原生归档回核；87d9/ef3f/25cd清洁目录定向回收。两Worker由各PM自然归档并回收649a/12f3及产品分支。更早前任01a0bf78也自然归档/1981回收。无待返回、待返修、恢复或验收Role，不恢复已完成任务。

下一轮目录任务现在由你执行：
/work是多项目父目录，XUI资料应归/work/xui，项目文档在docs。只读浅清点发现 /work/xui-docs-midterm（已注册Git工作树codex/docs-midterm-audit）和 /work/xui-zcode（其中mirror-docs注册codex/zcode-mirror-async-docs）。这是候选清单，不是删除授权；先核实际内容、工作树注册、未提交/未合入成果、Role状态、引用与owner，再选择最短正确方式移动或合并到项目内并修正受影响引用。不要只做计划后停下。其他同层autogen、cf.optimize、codex-env、nas.net、tmp、zcode-env、zsb-r06不是已确认XUI资料，不能凭名字移动。/work/tmp明确另有项目任务。不移动整个/work或别的项目；如发现其他位置有XUI专属部分，先核证据再只处理该部分。HOME下App worktree不在本次/work散落目录任务内。用户授权资料移动/合并，不授权丢失成果或业务代码删除。
你可维护自己权属全局路径：docs/README.md、docs/core/DELIVERY.md、docs/core/GITHUB.md、docs/core/STATUS.md、docs/user/USER_REQUIREMENTS.md、docs/user/USER_DIALOGUE.md、docs/user/SUPERVISOR_REMINDER.md、docs/archive/README.md及自己的新用户原文/目录接管archive；目录迁移涉及的XUI资源按上述用户范围处理，领域文档内容仍交owning PM，不能借搬迁包办领域修订。建立你自己的唯一全局Issue/codex分支/PR，持久化接管、前任归档、目录迁移结果及后续高层状态，不续改已经关闭的#1387充当新链。

文档更新必须及时让涉及该内容的每个活动Role及工作分支取得：按新DELIVERY/GITHUB立即发布精确路径/commit/PR，按Supervisor→PM/Reviewer、PM→Worker通信；接收者继续相关工作前fetch/read/集成适用文档并回执版本，创建者核真正取得。已合并正常集成origin/main，未合并文档明确版本并由owner精确集成，不顺带合并未验收产品，不覆盖未提交成果、不改变ownership。不等待整项收口才告知，也不声称独立分支会自动同步。当前没有其他活动下级，你的启动回执须确认取得#1392的新规则。

完成目录整理后fresh决定最小后继并持续迭代，不继承本轮为交接而停止新调度。生产Agent/RunAgent/scheduler/config writer、SSH/polling/store、PM10 B账本/PM07 applied仍独立；不拿nil/noop、空策略、默认版本凑链。PM10流量DTO/B账本、PM12证书DTO/安装结果ownership保持，旧/解绑累计/逐行时间保留，90秒readiness不能丢未入账累计；当前PEM和最近持久结果分开，五源非原子、ok非ready。

严格保全：/home/capi/.codex/worktrees/c002/xui及锁，HEAD9dbd7b90b31ac4406ea44be030233511b4fd7ce5；六refs/pm17-preserve与旧PM17分支；/tmp/xui-pm17-f21-preservation/old-stack.bundle，SHA256 c278e7ac33dd89e35eee698cc56ca3438dff6cbd2994ccc71e8a50521ffa3746。禁止广泛prune或旧stack merge/rebase/delete。bundle和c002在本任收口已fresh核存在/哈希和clean，目录整理不能误清。

职责：Supervisor只管理正式PM/Reviewer、高层状态、全局文档和生命周期；不创建管理Worker、不实现/终验/返修/合并产品。Reviewer/PM实际Astra/medium/full access；Worker默认Luna/max，实证不可用才由PM在原任务切Terra/max并记录，不重复无回复创建。每个正式下级启动提示写全唯一启动链、Role/current、精确代码/文档allowlist、必要历史、阶段文档/索引/历史责任、及时同步责任、模型权限、自有环境、冲突上报；多轮通信后自检职责漂移。共享main按GITHUB正常ff，先核唯一写入者。

ZCODE_COLLABORATION已启用，完整读协议，正常调度/等待/收口fresh核公开返回和Reserve，由owning PM验收并给published或none具体原因。末次四公开标签Issue/PR各0；#287无新accepted manifest，#288无独立Dashboard/Nodes/Task corpus，#289无PM16brief，#292无formatter/version触发；schema/provider/主线consumer不可外包。不专门找活、不声称后台通知。
现在开始，不再询问用户是否开始。</input>
</codex_delegation>
```

## 接管与前任自然归档

本任 01a0c1b0-c1a8-70e2-bc57-7f984522d3bc，实际 assigned /work/xui，Astra/medium、danger-full-access/never，自有 Linux 环境、gh 与 sudo 已核。完整读取唯一启动链、DELIVERY/GITHUB/ZCODE_COLLABORATION、指定两份 archive、#1387 最终与启动回执、#1383 最终及临时交接全文；fetch 基线 6df3be6282c72cc14f4f4be564ed636dde63d12b，已取得 #1392 文档规则。

先报告接管，再核前任 01a0bf95-a42b-7653-9aca-48117bc120ca latest 01a0c1aa-6630-7a52-8ff6-b102041d5797 completed/error=null、无活动工作，原生归档后回读及 archived=1 核实。共享项目根保留。此前产品 #1389/#1391 与全局 #1392 已 fresh 核 MERGED，相关 #1388/#1390/#1387 CLOSED；不恢复完成的角色。

## 已执行目录迁移

| 原位置 | 当前位置 | 保留内容与归属 |
|---|---|---|
| /work/xui-docs-midterm | /work/xui/.worktrees/docs-midterm | codex/docs-midterm-audit，HEAD ab9a6992c2e4e0e065574a501d136ef044855c0a；历史文档任务 #958/#961 已合入 main |
| /work/xui-zcode/mirror-docs | /work/xui/.worktrees/zcode-mirror-docs | codex/zcode-mirror-async-docs，HEAD 9abd6804d96659a7276ef300263d0355e9ed2b55；#956 已合入 zcode/docs-mirror |

使用 git worktree move 更新双向登记，未合并或改写任一旧分支。迁移前两树均无 tracked/untracked 改动；无本账号登记任务或进程 cwd 占用，App 无其他活动 XUI Role。两树分别 725、1686 个条目（不计必须更新的 .git 指针）的内容 SHA256、权限、目录和链接逐一对比不变。镜像内 zcode_docs 的工具、产物与回执全部保留，仍仅属于镜像分支，不并入 main；产品文档唯一入口仍是项目 docs/README.md，旧工作树不作为 current 合同来源。

原 /work/xui-zcode/README.md 的有效布局和保全说明已迁入本节，旧父目录空后移除；XUI 相关两个同级目录已不再存在。工作树是完整 Git checkout，放在项目 .worktrees/，不是另建文档真相。该本机目录用 .git/info/exclude 排除，不把嵌套工作树提交为 gitlink。未来确需本机 XUI 工作树时归项目目录，并以 git worktree move/remove 管理；正式 Role 仍只用 App 实际 assigned cwd，不自行另建替代工作区。

引用核对：main 文档中的旧路径仅出现在本次用户原文与历史证据，保持原文；current 状态和入口已改为新位置。两被迁工作树相关 docs/tools/zcode_docs/.github 未发现旧绝对路径引用，领域内容未修改。

## 保全与范围

/work/autogen、cf.optimize、codex-env、nas.net、tmp、zcode-env 未确认属于 XUI，全部保留；尤其 /work/tmp 是其他项目。HOME 工作树不在本次目录范围。c002 目录、锁、HEAD 9dbd7b90b31ac4406ea44be030233511b4fd7ce5 与 tracked clean，六 refs/pm17-preserve、旧 PM17 分支保留；bundle SHA256 fresh 为 c278e7ac33dd89e35eee698cc56ca3438dff6cbd2994ccc71e8a50521ffa3746。没有广泛 prune、业务代码删除或产品验收。

本任唯一全局链 [#1393](https://github.com/wcyws/xui/issues/1393)，分支 codex/supervisor-directory-1393。目录任务完成后继续 fresh 判断最小产品依赖，不继承前任的交接停点。相关文档更新立即沿 Role 链发布、取得并回执；本次迁移时无活动下级待通知，新 Role 启动须取得本链指定版本。

## 主线依赖判断启动

正式只读 Reviewer 01a0c1b4-e63c-7b11-bd10-5fcbc29db2d7 已在 App assigned 0f75 实际启动，rollout 核 Astra/medium、danger-full-access/never。范围仅实际代码/Reference/cross-PM 依赖判断，公开 #1393，禁止产品实现、终验、编辑及 Worker 管理；目标是已交付 CLI/parser 后唯一最小后继。当时文档发布为 63378c60 / #1394，提示列全七路径；随后实际取得 db02008f 回执已核，最终角色状态见下文。

## 用户补充：ZSB-R06 工具缓存同样归位

```text
zsb-r06是不是也是你创建的.  同样遵循不要超出项目目录的要求, 你处理一下
```

fresh 核 /work/zsb-r06 包含 Go 1.25.0、Xray 26.7.28 / 5ca6f4b、下载包及 Go build cache，共约 420 MB。Xray binary SHA256 64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d、zip SHA256 8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40，与 [#291](https://github.com/wcyws/xui/issues/291)/[#1265](https://github.com/wcyws/xui/pull/1265) 固定验证来源完全一致。确认是 XUI 历史示例任务的工具/缓存，非本任新建；未追定具体创建会话，不把 Linux 文件 owner 当作角色身份。

该目录不是 Git 工作树，未发现使用其 cwd/exe 的活动进程或符号链接。已完整移动到 /work/xui/.local/zsb-r06，17324 条目的 inode、权限及内容 SHA256 全部不变，旧路径已不存在；工具仍可执行。此本机依赖目录在 .git/info/exclude 精确排除，未提交工具或缓存。相关 main/mirror 文档与脚本未发现需要改写的当前运行引用；旧用户原文保持原样，缓存中的历史编译路径不是运行配置，不改写缓存。没有重跑示例产品验收，也没有重新领取已完成 #291。

用户“不要超出项目目录”同样适用于工具、下载包和缓存等项目专用资源，不能只整理以 xui 命名的目录；其他父目录资产仍须先核归属。

## 用户纠正：来源、保留价值、影响与修复须闭环

```text
你移动目录最好搞清楚什么任务留的, 需不需要保留, 以及会影响什么, 别只移动. 前因后果, 影响, 怎么修复要一起做了
```

补查与最终处置如下，替代上方迁移中间状态的保留决定：

| 资源 | 原任务与保留价值 | 影响和最终处理 |
|---|---|---|
| docs-midterm 工作树 | #958/#961 的历史全局治理修订，HEAD已在origin/main ancestry，无未提交、未跟踪或ignored独有文件，无活动任务 | 不需保留工作副本；用git worktree remove定向回收，codex/docs-midterm-audit与全部Git提交保留，可从ab9a6992恢复；没有删除仓库中的业务实现或历史 |
| zcode-mirror-docs 工作树 | #956镜像异步规则修订，目标zcode/docs-mirror；原目录README明确保全ZSB工具/产物/回执且不并入main | 保留完整工作树与分支，Git登记改为项目内路径；该旧分支并非最新镜像，当前协议从fetch后的origin/main与origin/zcode/docs-mirror读，不把旧checkout docs当current、不擅自改变其HEAD |
| ZSB-R06工具/缓存 | #291/#1265 compiler示例验证，正式receipts在固定c19fa351明确记录旧/work/zsb-r06工具和src路径；Go/Xray版本及二进制哈希一致 | 固定Go1.25与Xray26.7.28/原下载包有重现价值，留项目.local/zsb-r06；gocache仅可重建中间产物，无成果/凭据/配置，清理72MB，下次按项目内新GOCACHE重建 |
| 临时trace-check与run1 | /tmp/zsb-r06-trace-check.py及/tmp/zsb-r06-run1属于同一固定示例；四个输入/输出JSON与c19fa351逐字一致 | 原helper BASE指向早已不存在的/work/zsb-r06/verify-src，不是本次移动删除了src。两资源迁至.local/zsb-r06/trace-check.py与recorded-run；BASE改为脚本相邻相对路径，机械trace/maps核对通过，两种输出各6个trace pointers，无产品重新验收 |

迁移影响核对覆盖main/mirror的相关文档和脚本、本用户shell启动文件、系统profile、Git配置、Codex配置及当前进程cwd/exe：无当前运行配置依赖旧路径；发现的临时helper已修。正式receipts里的旧绝对路径是当次真实执行证据，保持原文，不能修改它伪称旧验收使用了新目录。仅tmp→work跨文件系统与tmp sticky权限需要复制校验及定向sudo移除原入口；新文件内容已核，不改用户环境。

本机恢复入口：`python3 /work/xui/.local/zsb-r06/trace-check.py` 可验证留存样例；完整历史重现仍按固定c19fa351的README，从f5b411fc源码和该提交的ZSB-R06目录恢复到项目内临时目录，指定`ZSB_R06_XRAY=/work/xui/.local/zsb-r06/xray/xray`及项目内GOCACHE，使用`.local/zsb-r06/tools/go/bin/go`。原src/verify-src工作副本已在本次接管前不存在，不新造常驻源码副本；Git固定对象与重现输入都可取得。

只有明确保全对象不清理。目录限制仍不授权删除独有业务成果；以上工作副本回收保留Git对象，缓存删除不涉及业务源码。未移动其他/work项目或c002/旧stack/bundle。

## Review自然收口与PM10实施启动

Reviewer完整结论已发布[#1393评论](https://github.com/wcyws/xui/issues/1393#issuecomment-5754501795)，实际Xboard pinned源码与依赖判断推荐唯一PM10 C23-F11事务入账repository前置。完整F11→F12资格同步未具备，不计整项3点。取得db02008f文档后，latest01a0c1b4-e88d-79f3-8297-51cce59c0657自然completed/error=null，原生归档回核，clean/detached0f75定向回收。

PM10 task01a0c1bb-fbe9-7df3-851f-55fac9f6a332在assigned9f17实际启动，rollout Astra/medium、danger-full-access/never、自有环境短包已核。精确九路径按Review，唯一额外PM00测试特许为app/migrations_test.go随新迁移更新旧2011/表集断言；生产composition不改。允许其产品分支精确取得owner-authored63378c60/78a29dab/db02008f七份全局文档，不包办编辑全局内容；Worker由PM取得并回执。PM负责产品实现、独立验收、merge和完整领域文档，Supervisor只核高层。

PM10已精确取得be23f140为ff403498，无全局正文编辑；唯一产品#1395/#1396，分支codex/pm10-c23-f11-contribution-ledger-1395。PM报告原Worker已实际Luna/max/full access，版本取得由PM核。其fresh发现两个自有旧测试也硬编码2011，Supervisor授权原PR新增internal/controller/store/traffic/node_quota_test.go和client_policy_test.go，仅同步新增2012的版本/列表/metadata期待，不改业务语义或生产范围。此为普通实现配套，不是新产品裁决。

## 本轮收敛与自动交接条件

目录追溯/用户纠正/资源修复与跨Role记录累积后，Supervisor停止新增调度，等待唯一已派PM10自然完成当前产品、文档和生命周期收口，再fresh持久化并自动启动继任。不是用户要求暂停主线，也不催停/中断PM或Worker；继任继续fresh选择下一项，不继承本轮交接停点。目录核验与修复工作已完成，PM独立6项最小验收通过，产品已合并；完整生命周期及最终证据见下方收口记录。


## PM10 产品交付与文档取得终态

[#1396](https://github.com/wcyws/xui/pull/1396)已由PM合并，#1395 CLOSED；final cbb9bde68e1f849bdb16f5ad2a9b3de4946e2424，merge 23e81b8d6a400cd3161edd2ac9245e8df6038183。PM固定7f1e9cff与Worker eaa5cb52七产品/测试文件一致。接口为 `storetraffic.NewContributionRepository(db).IngestClientContributions(ctx,snapshot)`，复用同一TrafficContributionSnapshot并返回独立ContributionIngestResult，不冒充完整GlobalUsageUpdate。迁移2012创建Client水位与全局历史/B周期两表；不改变旧迁移、DTO、production root或其他owner生产路径。

[独立验收](https://github.com/wcyws/xui/pull/1396#issuecomment-5754634404)真实Node迁移/Meta node.id/CounterRepo→F07与实际F08/registry/parser→同DTO→中心生产迁移/repo，4+2项PASS/0SKIP（0.273s/0.092s）。shared累计150/120与node-a水位120/50，既有history1000/2000与cycle7/8只加25/64，2020来源行未丢，reopen/重报无重加；已有Client成功SQL后第二Client真实写失败，所有水位/用量全回滚，保SQLite cause，恢复重报一次。F08其他段为测试空provider，未证明完整五源采集/生产Agent或SSH/polling。旧/解绑、缺node、逐行来源时间与中心收到时间保留；90秒readiness不能丢未入账累计。完整F11→F12资格同步仍缺，不增加整项/3点；估算211/534项、577/1571点保持，非端到端完成率。

PM README/task/catalog与[PM09 #805交接](https://github.com/wcyws/xui/issues/805#issuecomment-5754647996)、[PM00 #17测试特许交接](https://github.com/wcyws/xui/issues/17#issuecomment-5754648141)均在产品merge前完成，无领域文档债。PM取得be23f140→ff403498520b9f53e26f36474fc59aa13a7ac6c7，Worker取得→bb5b8bb6540f9b37fbd6be33b0a4ccc3e3bd1c88；PM逐一比对七全局文件blob一致。Supervisor后续7acb3bf7/da94fc11仅动态状态，无需污染正在固定的产品树；产品main七份全局文件与be23f140完全相同。正常集成已合并产品时仅三份Supervisor状态文档因cherry-pick祖先重复冲突，保留自身较新版本，产品/领域内容沿origin/main，无产品改写或终验。

本任临时清点清单、GitHub正文及校验输入收在 `/work/xui/.local/directory-1393/`，已从/tmp定向移入并排除Git提交。项目专属资料继续按归属/价值/影响/修复一起处理，不凭名字搬其他项目；固定工具和证据保留、可重建缓存与已合入无独有成果工作副本已定向回收。


## Role 与本任全局收口

[PM10最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5754676412)已fresh读取，final/merge整树均为43bd0e214c2029d1784d70299464a717540f987d。PM latest turn 01a0c1bb-fe53-73e1-ac29-c78743148052 自然completed/error=null，无活动工作；Supervisor原生归档后read_thread及本机archived=1回核。9f17为clean detached merge23e81b8d，本片缓存由PM清除，仅余自动生成的Serena空项目配置，无独有成果，正常git worktree remove回收。Worker自然归档及dd41/产品分支回收由PM负责并公开回执，Supervisor未管理Worker。Reviewer/PM均不恢复；本任共享/work/xui是项目根，不回收。

本任只合并自己的全局文档PR #1394，并按GITHUB正常ff共享main；最终commit/merge/精确任务ref回收与继任真实启动回执在[#1393](https://github.com/wcyws/xui/issues/1393)公开，避免在待提交文件内伪造未来SHA。已合并产品和领域文档保持原树。接续者从唯一启动链读本记录及#1393最终包后fresh接管，不因目录任务/Review或当前产品完成而再交接；继续最小主线，完整F11/F12及生产调用链仍须独立判断。

本轮七份全局文档208个本地链接目标全部可达，完整初始委派和两条后续纠正逐字核对通过；diff检查无误，无产品测试重跑。末次公开四标签Issue/PR均空，具体none和四Reserve触发由Reviewer/PM10公开，未把历史无标签stack当新返回。c002/锁/HEAD与clean、六refs及bundle哈希再次核验保持。
