# N08-F06 #1770：候选检查器未启动后的真实 unchanged

唯一产品 [#1770](https://github.com/wcyws/xui/issues/1770)，[tracking #41](https://github.com/wcyws/xui/issues/41)。PM `PM08-1770` 直属 `SUPERVISOR` thread `01a0fbc7-d6ca-7dd2-b677-c817cb4bacd0`；PM thread `01a0fbd3-8d0d-7750-b852-421699c39ce6`。产品唯一分支 `codex/pm08-n08-f06-next-1770`，产品基线 `263a84f74e03ae52b88ad7623a3f51f5a41ff6ee`；保留 assigned PM 树 `/home/capi/.codex/worktrees/node-traffic/xui`。初始四 global `6bfbc8d45fc1778fde6ce6e42cdfb9f7c8f97aae` 本轮适用内容、两 archive 全文及新纯文档两文件完整增量已实读，实际 ff 集成 `d7ef7718b793efc958b9302ab0af75b6106fbbad`，四 work/HEAD/source 同 blob；后两文件纯增量 `a04e494786a9162fc97be3dd31dacc56f4e041b6` 已完整实读并实际 ff 同 SHA，四 blob 再核一致，冻结含此版。只 carry，不编辑或合并 global。

## 选择与冻结合同

现有 `InstallEffectiveConfig` 在临时有效候选上调用 `CheckCandidateConfig`→生产 `xray.TestConfig`，错误即在 Stop/rename/Start 前返回。`ConfigCheckResult.RevisionID` 非空证明实际 checker 调用；`Started=false` 的零 ExitCode 没有成功含义。现有 FailureOutcome 只让已启动非零退出及五类前错进入 unchanged 配对，实际 checker 启动失败直接 unknown。这是本片唯一缺口，不改变 checker/provider 或合包其他失败。

签名及所有类型保持：

```go
func InstallMatchedBundleWithFailureOutcome(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleFailureOutcomeResult, error)
func ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)
```

仅在原 unchanged 准入 OR 中增加 `matched.Install.Check.RevisionID != "" && !check.Started`。原已启动非零退出、read/target/收到 policy/evaluate/内层 input、后段成功/必要恢复代码保持。空 Check.RevisionID 的 prepare/write/外层 input 不纳入；原五类零 manifest 比较例外逐字保持，本片已保 manifest，必须继续比较本次 NodeID/CoreType。

输入仍取同一已迁移 Node DB 的 Running/CurrentPolicy/PolicyStore/Reports/Counter/StateDBPath、同次不可变 Bundle、实际 Core/API/Now 与 caller 独占窗口。Previous 仅此前 err=nil 生产成功 RunningRecord 原样结果；从成功到本次失败连续同一 caller 独占，无 Core 运行进程或配置 mutation，同库 confirmed/Core/API/同 boot，不作跨调用身份/cache。完整 [#1701](n08-f06-confirmed-unchanged-1701.md) 的成功 Recorded、SourceRetained、Policy.Applied、manifest/Install/F05 完整配对、ConfigReplaced、正 PID、Complete/非空 boot、实际 Core/API gates 均保持。原一次 Running.Get 配对 confirmed revision/Core/path/空 Source，再一次 production GetXrayBootID 配对同 PID:starttime。

- 缺 Previous/成功证据、当前绑定或 boot 不符：unknown/空 running ID，零失败写入，不借旧行补 ID 或覆盖恢复源。观察错保持原 checker 和 unchanged-observe 两完整 cause。
- 所有原门槛成立：unchanged/旧 running ID，一次原 Upsert 保存本次 retained manifest requested、旧 running/原 Core 元数据、unchanged/failed，成功才 FailureRecorded 非 nil。拒写保持原 RunningRecord、已观察身份及 nil 指针，原 checker 第一/unchanged-record DomainError、SQLite 第二完整 cause，不重试、不恢复。
- 现有公共 wrapper 原样直接消费：请求 NodeID/RevisionID/CoreType 来自本次 manifest；validate succeeded → check-config failed（started=false，Detail 无 exit_code，Error 原 typed TestConfigError）→ 一个实际四字段 record，整体 failed。record 仅证该次持久化，拒写 Error 仍第二 writer 分支；不造 apply-config/F05/policy/restore。

真实 producer/consumer：CheckCandidateConfig/TestConfig 的同次失败结果→原 FailureOutcome 配对/观察/Upsert→现有 ApplyMatchedBundle 公共汇总/Outcome/error/阶段；actual public caller 仍仅测试。原一次执行、必要至多一次恢复、全部 cause、完整七字段 policy/准确 CycleUsage/累计 raw/F05/confirmed 原 wire 选源保持。无新增业务删除或债。

## 唯一 Worker、路径与足够证明

唯一 `WORKER-PM08-1770` 直属 PM08-1770。创建者分配 `/work/xui/.worktrees/pm08-n08-f06-checker-start-worker-1770` clean detached 含本任务的冻结 commit；启动提示提供精确 SHA。只返回提交，不创建第二条产品分支/PR。实际 model/effort 为 `gpt-6.1-sol/high`、danger-full-access/never；当前 Linux 用户 root，自有 HOME=/root、CODEX_HOME=/root/.codex/config/auth。不切换用户/认证/provider/daemon，Git safe.directory 仅 per-command 指定自己的实际树。

Worker 仅写三路径：

1. `internal/node/deploy/install_matched_bundle_failure_outcome.go`：原条件中的一个 OR 分支。
2. `internal/node/deploy/apply_matched_bundle_integration_test.go`：原 ProductionSummary 内本片直接证明与新增 UPDATE 后的累计写数调整。
3. 本任务：冻结 marker 后追加实际配置/取得/实现/验证/交付证据，冻结前缀含 marker LF 逐字保持。

PM 另维护 `docs/pm/PM08/README.md`、#1770/#41/产品唯一 PR。public wrapper、其他 deploy provider、xray/quota/state/slots、shared/API/AgentIPC、migrations/go.mod/go.sum、global/catalog 只读。不新增 wrapper/helper/锁/cache/事务、状态来源、完整 Apply/AgentIPC/日常 Coremaps/F12。精确范围冲突沿 Worker→PM→Supervisor；普通实现选择按 Reference 自主解决。

复用原 `TestApplyMatchedBundleProductionSummary` 的生产 Controller migrations/CreateRevision/BuildMatchedPolicyBundle→迁移 NodeDB/七字段 policy/CycleUsage8/累计 raw/F01→官方 Xray26.7.28/5ca6f4b、真实 process/proc/API/Install/F05/source/成功 RunningRecord。为不碰共享 binary，在测试 TempDir 复制官方 binary，整条真实旧成功链使用该私有副本；不改其字节/路径绑定。成功到本次拒绝不停止或重启运行 Core、不改有效配置。只临时移除私有文件执行位，使生产 os/exec 真正返回 permission denied，原已运行 Core/boot 保持；请求后恢复执行位，后段原链继续。此为测试错误注入，不是新增产品输入或放宽运行窗口。

最小新增证明：同一合法 next Bundle/当前 Core 绑定的实际 not-started checker，无 Previous 时 unknown/空 running、零观察和写入；原样 Previous/当前 confirmed/同 boot 时 unchanged/旧 ID，一次 show、一次原 UPDATE（现有计数 trigger 令 total_changes 增量2），准确本次 requested 与原 cause/结果；validate/check/唯一 record/整体 failed。核真实 exec permission cause 可 errors.As/Is 达到，Started=false/ExitCode零，零 Stop/Start/config replace/F05/策略/来源新写，完整 policy/counter/raw/既有 F05/旧 wire 和选源保持。保留现有缺证/错绑定与 SQLite 拒写、恢复等证明，不逐层新增矩阵；仅调整本片新增成功 UPDATE 后累计次数及相应当前请求值。

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

Go executable 是现有公共工具，执行仍用 root 自有 HOME/CODEX_HOME/cache/env。必要行为证明通过后提交；gofmt/diff-check、三路径和冻结前缀/引用核对。PM 在 clean fixed head 亲自独立运行上述最小测试，核完整 diff、数据流及前后 commit/tree/clean、PASS/FAIL/SKIP/exit；不因纯 docs 重跑。CompiledNode seeded、Start 受控，不称完整 compiler/生产 systemd/Agent。

## 读取、Reference、通信与收口

从 assigned docs/README 唯一链完整 USER_REQUIREMENTS/DELIVERY，本文件为 Worker route；PM08 README 基本职责、当前领域合同与本片。完整当前直接前片 [#1765](n08-f06-input-failure-1765.md)、适用 Previous [#1701](n08-f06-confirmed-unchanged-1701.md)/record [#1736](n08-f06-record-stage-1736.md)，旧指派/模型/停派只为来源证据，不继承。PRODUCT 中心保存与节点应用/两层限制/清零、ARCHITECTURE 总体/Node owner/单配置/依赖、N08-F06/F07/N07-F04 完整 MD 与正常 CSV/直接边及 shared Apply/Stage/RuntimeState；真实 FailureOutcome/公共 wrapper、RunningRecord/SourceRetention/PolicyCommit/Enforcement/MatchedInstall/Install/Check/TestConfig、Running.Get/Upsert/boot 与原 ProductionSummary/真实 producer/harness。其他历史只具体问题展开，不递归全部 PM/archive。

本轮两 archive 全文及初始四 global 适用内容/发布增量取版；GITHUB 完整，CODEX_ROLE_WORKFLOW 连接/通信。每次 exec 输出≤6000 tokens，长文分批，截断补全；可核正常 CSV 字段与对应完整 MD 同文，去重阅读只跳已实读的相同文本，不能以 blob/前人已读代本人读取。

PM 已实核并读 `/work/xui/reference_projects/Xray-core` pin `5ca6f4b7d4dc20a881d4330e498892697627ec0c` main/run.go73–108；1Panel `/work/xui/reference_projects/1panel-20260912` pin `e7ef35740ccd5ea026e091ee15168a2ba35ab923` nginx.go132–170/nginx_utils.go241–260。Worker 自己实际读。采用 test 在 server.Start 前、单配置及检查/运行/保存/恢复分段事实；检查调用失败不能变成功，不凭旧进程猜运行 revision。不采用吞恢复写错、未经确认旧进程、额外 restart fallback/锁/cache；不复制外部源码。

统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享 `/work/xui/.local/role-mailbox/state.sqlite3`，本人/上级 `WORKER-PM08-1770`/`PM08-1770`，创建已登记不 register。首次 actual fresh 后 report status，只入父 inbox，不启动父 turn。新版本在依赖工作前 fetch/完整读增量/实际集成并 ack 源 SHA/集成 SHA/工作-HEAD-source blobs，PM 亲核。Worker 不读、管理或等待 Zcode，不维护 PM tracking 或合并 PR。

delivered 带精确 commit/tree/blob、实际模型/权限/环境/取版、最小完整日志与剩余边界后自然 final。PM 独占 fixed 验收、产品合并、领域/GitHub/Worker accepted、自然 completed/error=null/final 后精确 archive/跨 provider 读回和自己创建的 clean Git 树正常回收。指定 PM 树最终 clean detached 最新 origin/main 保留；不动共享 .local/c002锁/PM17六 refs/bundle/role-probe/#1498/早期失败/其他历史 native 树。PM delivered/final 后由 Supervisor接受归档，不自归档；Supervisor继续选择下一片。

## 本轮指派原文

以下由 PM 从自己原会话初始 user 输入逐字保全；UTF8 4999 bytes，SHA256 `ca69a6f1e2731df43492a77b45d1be33aa8cf3e5021e1ee140264f673dcfff24`。当前自动推进按上文执行，旧任务停派不延伸本轮。

```text
你是新正式PM08-1770，唯一直接上级SUPERVISOR(thread01a0fbc7-d6ca-7dd2-b677-c817cb4bacd0)。完成一片真实最薄产品及完整收口；不是只preflight/冻结结束。用户本轮持续自动迭代，不继承旧轮手动交接停派；你完成本片返回后由Supervisor继续选择。

assigned cwd=/home/capi/.codex/worktrees/node-traffic/xui，明确保留移交的原PM树；branch=codex/pm08-n08-f06-next-1770，clean初始HEAD=6bfbc8d4（以git核完整SHA），产品main263a84f74e03ae52b88ad7623a3f51f5a41ff6ee。创建者已安全分配四global文档6bfbc8d4；只carry、不编辑/自行合并global，完整实读后核work/HEAD/source并report取得。产品Issue#1770、tracking#41、global#1769/唯一docs PR#1771。PM负责冻结、唯一正式Worker、固定head最小独立验收、产品唯一PR合并、领域/Worker/资源收口。Supervisor不管理/联系/验收Worker。

先从actual cwd/docs/README唯一链完整USER_REQUIREMENTS/DELIVERY→routes/PM_INDEX→PM08 README基本职责/完整current领域/#1765当前交付，读本轮archive/2026-10-02_AUTOMATIC_ITERATION.md与2026-10-02_USER_AUTOMATIC_ITERATION.md。历史仅按本片直接合同定向读，不递归所有档案。核actual gpt-6.1-sol/max、danger-full-access/never、当前root自有HOME=/root/CODEX_HOME=/root/.codex/config与auth文件归属可用、root权限、cwd/branch/HEAD/fetch/Issue/Role。树名在capi HOME不改变本轮当前用户，禁止切换用户/认证或改provider/daemon。Git safe.directory仅per-command指定实际目录，不改全局。Worker按DELIVERY gpt-6.1-sol/high，用当前用户自有环境。

统一工具/work/xui/tools/role-mailbox/role-mailbox，共享/work/xui/.local/role-mailbox/state.sqlite3；本人PM08-1770，上级SUPERVISOR。连接/创建/通信/收口按CODEX_ROLE_WORKFLOW对应章节，首次fresh后report。阶段变化、blocked/decision/delivered主动报告，不定时噪声；普通实现与Reference细节由你解决。正式Worker是独立持久会话，不能辅助agent替代。PM只管唯一Worker，Worker不得读管等Zcode。

先读PRODUCT中心保存应用/两层限制/计数，ARCHITECTURE总体/Node owner/单配置/依赖，完整N08-F06/F07/N07-F04 MD及正常CSV/直接边与实际provider/consumer。当前ApplyMatchedBundle公共caller仍仅测试。由你沿真实直接consumer、剩余必要阶段或失败链自主择一最薄真实缺口，原位冻结#1770与唯一任务后执行，不按名称合包全部Apply/所有错误/AgentIPC/日常Coremaps/F12，不重派已交#1595–#1768或#1604同题Reviewer。参考实际源码先行：pinned Xray-core5ca6f4b7 main/run.go73–108、1Panel e7ef3574 nginx.go132–170/nginx_utils.go241–260；按具体片再展开，记录采用/不采用原因。

允许internal/node/deploy薄服务及直接必要验证、docs/pm/PM08/README.md及唯一新Worker任务。其他provider/shared/API/AgentIPC/quota/state/migration/global/catalog默认只读；若真实直接consumer需要范围调整，报告精确最小路径/合同依据给Supervisor，不自己扩大。不替Supervisor改全局。完整#1765任务是当前直接前片；触及Previous或record时完整#1701/#1736，触及阶段按实际范围取#1741/#1746/#1751/#1756/#1761，不用摘要代合同，不继承前人已读。

原一次执行/必要一次恢复/全部cause、完整七字段policy/准确CycleUsage/累计raw/F05/confirmed恢复源保持。Previous仍原样真实err=nil生产成功RunningRecord收据，成功到本次失败连续同一caller独占无Core/config mutation、同库confirmed/Core/API/同boot，不作跨调用身份或cache。unknown/unavailable不借旧行补ID或覆盖恢复源。无新业务删除/债授权。证明实际范围，不把seeded CompiledNode/受控Start当完整compiler/生产systemd/Agent。不逐层添加矩阵；关键行为证据足够即收口，Supervisor不代产品终验。

及时提交领域文档/实现与最小证明；在途global发布需完整读增量/实际集成commit/ack，Worker版本由你实际核，不能只转通知。PM给catalog精确字段/调用边建议及产品事实，由Supervisor维护。全局PR由Supervisor合并，产品PR由你独立验收后合并，避免产品替global合并；已有明确版本通知按原链执行。保留当前PM树供后继，Worker普通Git树用正常工具回收；不动c002锁、PM17六refs/bundle、role-probe/#1498/早期额度失败/其他归档native树与共享.local，不强删。

按ZCODE_COLLABORATION自己的职责自然核四label和Reserve287/288/289/292。本片无新ReferenceID/UI DTO/PM16brief/PM15formatter且Apply/enforcement禁投，预计none但须fresh短回执；不找活/不等待。最终包含真实能力/消费/未完成边界，fixed/final/merge与最小独立验证、文档取得、Zcode、Worker自然终态/归档/资源与Issue/PR。完成后report delivered及final，由Supervisor接受并归档你，不自归档。
```

<!-- PM08-1770 FROZEN CONTRACT END; append execution evidence only below -->

## WORKER-PM08-1770 实施证据 — 2026-10-02

本人唯一直属 PM08-1770，thread `01a0fbee-e3a1-7650-a467-93c36315c9c8` / turn `01a0fbee-e497-7801-b92c-1502ef5d1895`。role-mailbox live 与本人实际 rollout 的 turn_context 双核 `gpt-6.1-sol/high`、`approval_policy=never`、`sandbox_policy=danger-full-access`、assigned cwd 一致。实际 uid0/root，HOME=/root、CODEX_HOME=/root/.codex；config.toml/auth.json root:root 0600 可读，只核归属/可用、不输出内容。Go1.27.1 公共 executable 在 capi 路径，实际 GOCACHE=/root/.cache/go-build、GOPATH=/root/go、GOENV=/root/.config/go/env；首跑下载依赖至 root 自有 cache。未换用户/认证/provider/daemon、改全局 safe.directory、创建下级或新 branch/PR。

初始 clean detached `8a8a7e1dfcdd1053163d307bb84859c4e0a4a82f`，实际 fetch 后 #1770 OPEN / 唯一 #1772 OPEN，产品 head 为 `codex/pm08-n08-f06-next-1770`。实读 assigned docs/README、完整 USER_REQUIREMENTS/DELIVERY/本任务、GITHUB、CODEX_ROLE_WORKFLOW 连接/通信；PM08 基本职责/完整当前领域合同/#1770，完整直接 #1765/#1701/#1736，两本轮 archive 全文和 global 适用章节及 d7ef7718/a04e4947 完整增量。PRODUCT 中心保存应用/两层限制/清零，ARCHITECTURE 总体/Node owner/单配置/依赖；N08-F06/F07/N07-F04 完整 MD，正常 CSV 实际解析与 MD 同文核对、其余字段及全部直接边，shared Apply/Stage/RuntimeState；真实 FailureOutcome/Apply/RunningRecord/SourceRetention/PolicyCommit/Enforcement/MatchedInstall/Install/Check/TestConfig、Running.Get/Upsert/boot、恢复/选源和原 ProductionSummary 全文及生产 revision/Bundle producer、受控 Start harness。长文截断已补齐，未继承前人已读、旧停派或用户环境；未读管理等待 Zcode。

冻结已经含初始 global `6bfbc8d45fc1778fde6ce6e42cdfb9f7c8f97aae`、两次纯 docs `d7ef7718b793efc958b9302ab0af75b6106fbbad` / `a04e494786a9162fc97be3dd31dacc56f4e041b6`。实际 work/HEAD/a04 source 四 global 同 blob：STATUS `ce9209b34f763a84e4ac686e8f4e14366b681284`；archive 索引 `61bbfa27aa837a6a02ba5dba361c84de8dab7d62`；接续 `6acb12839b26a3600f527e679b4204fee75e2a5e`；用户原文 `f606dfc1cf32b36f7c1c52eb61e9c02426190211`。首报另核的四入口文件与这里四 global 路径不同，已明确向 PM 更正，不混作 global 取得证据。README-only 通知 `pm08-1770-start-docs-001` 已 fetch/完整读本片增量，无 WIP 时原树安全 ff 实际 `1773baec8ed9c510699320f01046f8e803443c18`，work/HEAD/source README 同 `ca5a9d5aff8ec3a2c155f0283dec7d5acbea0683`，handled531。global/README 只 carry，未编辑；没有为文档扩大验证。

Reference 本人实际核目录 HEAD 并读源码：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go:73–108`；1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 `agent/app/service/nginx.go:132–170` 与 `nginx_utils.go:241–260`。采用 test 早于 server.Start、单配置及检查/运行/保存/恢复各段事实分开；检查调用失败保持原错误，同成功来源及实际 boot 才确认旧运行身份。不采用先写后查、吞恢复写错、未经确认旧进程、额外 restart fallback/锁/cache；未复制外部源码。Git 仅 per-command 指定实际树 safe.directory。

生产只在原 unchanged 准入 OR 增加 `matched.Install.Check.RevisionID != "" && !check.Started`；删去这一个新增分支可逐字节还原取版后的生产文件。原五类零 manifest 比较例外逐字保持，新的 retained manifest 仍比较本次 Node/Core。全部原成功 Recorded/SourceRetained/Policy.Applied/manifest-Install-F05/正 PID/Complete/非空 boot/Core/API/confirmed gates，一次 Running.Get 和 production boot、原 writer、错误/观察/拒写原因及成功/必要恢复保持。public wrapper/provider/shared/API/AgentIPC/quota/state/migrations/global/catalog 未改。

仅扩原 ProductionSummary：整条旧成功链使用 TempDir 内官方 binary 原字节副本，保持同一 binary/config 绑定；成功后保持运行 Core 和有效文件，仅 chmod0600 制造原 os/exec 的真实 `fork/exec: permission denied`。同一合法 next Bundle 缺 Previous 时 unknown/空运行 ID、仅 validate succeeded→check-config failed、零 show/观察写/total_changes；原样成功 Previous/同库 confirmed/同 boot 时 unchanged/旧 ID，一次 show、一次原 UPDATE（计数 trigger 令 total_changes+2），本次 requested=next、running=old/原 Core 元数据/unchanged-failed，FailureRecorded 非 nil。完整 typed TestConfigError/PathError/permission cause 可 errors.As/Is 到达，实际 Started=false/ExitCode0/空输出，原 install/check 阶段与 retained manifest/配置/七字段策略/Plan 事实保持。公共阶段恰 validate succeeded→check-config failed（started=false、无 exit_code、原 typed Error）→唯一四字段 record succeeded；整体 failed。

两次新请求均零 Stop/Start/config replacement/F05/策略/来源新写；当前完整 policy、准确 CycleUsage8/lifetime/raw、原七条 F05、有效文件、旧原始 wire 及 confirmed 恢复选源逐项保持；前后 production boot 同原收据，binary 原字节相同。随后恢复 chmod0700，原后段链继续。旧缺证/错误绑定、真实 SQLite unchanged 拒写与全部原 cause/原结果、F05 部分失败/恢复、双 record 和双 Start 失败、重开读回保持。仅后续累计 running UPDATE 断言加1（6/7/8→7/8/9），本次新增成功 writer 后的 current requested 为 next；原 4+4/7+7 不同 boot、total_changes8/16/15 和 Stop/Start11 断言不变。

首跑两个产品 WIP 基于 HEAD `1773baec8ed9c510699320f01046f8e803443c18` / base tree `a173dd85fff55e2b41e10ef2d1ba6b7be03f4377`，exit0、1PASS/0FAIL/0SKIP、test9.78s/package9.805s。工具返回捕获上限截断189tokens，故没有冒报首跑完整日志。关键证明通过即提交 `64467530b6304777656dd23ee2f9e3c7c1805264` / tree `49df37b74a9bc214491af06f5b6ae9b05111402f`，两产品 blob 为 FailureOutcome `81c3f9ef651af8d7ff8b3dda56961b8b15fb70b8` / ProductionSummary `bbbabee1aec9b955bea2455e483271e1ff21a26b`。没有产品修改或扩场景，仅在该 fixed code commit（产品两文件 clean、仅本任务证据 WIP）重跑同一最小命令，下面保存一次完整捕获及其真实 hash/exit；日志直接在本允许任务内，不写共享 .local。

```sh
HOME=/root CODEX_HOME=/root/.codex GOCACHE=/root/.cache/go-build GOPATH=/root/go XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

官方 Xray26.7.28/5ca6f4b，原共享 binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`，不改共享 binary。gofmt/diff-check、生产逆向逐字保持、允许三路径、冻结 prefix16035bytes/SHA256 `1449a6d60f128d7491eb775b9efa70939b06b39cf850ecb7b25ac642d753f9bd` 及任务本地引用核对已 PASS，最终提交后再核 clean detached 和三 blob。

完成边界：生产 revision/Bundle/NodeDB/官方 process-proc-API/Install/F05 为真实链，CompiledNode seeded、Start 受控；不称完整 compiler、生产 systemd/AgentIPC 或完整 Apply。actual public caller 仍仅测试，Previous 只在连续同 caller 独占无运行 Core/config mutation 窗口内有效。无新业务删除/债/抽象/兜底/helper/锁/cache；Worker 只返回 clean detached 提交，delivered 后自然 final，PM 独占 fixed 独立验收、产品合并、accepted/archive/资源收口。catalog 建议仅 N08-F06/F07 六语义字段及对应 MD 邻接更新本片真实 checker未启动准入/retained manifest 比较/原成功窗口/一次原 writer 与 validate-check-record 直接消费及最小证明；其他字段、ID/owner/signature/points/调用边不变，交 PM 转 owning Role。

### 同一最小验证完整捕获

```json
{
  "tested_commit": "64467530b6304777656dd23ee2f9e3c7c1805264",
  "tested_tree": "49df37b74a9bc214491af06f5b6ae9b05111402f",
  "exit": 0,
  "PASS": 1,
  "FAIL": 0,
  "SKIP": 0,
  "bytes": 6766,
  "sha256": "b85c24dfc1effb6f4dade30c9487280732bd0f4aca0d460fa1c02f929532785b",
  "wall_seconds": 10.491,
  "before_after_head_tree_and_status_equal": true
}
```

以下 text fence 内原始 UTF8 字节为完整合并 stdout/stderr 日志（含末尾 LF）；hash 仅覆盖 fence 内日志。

```text
=== RUN   TestApplyMatchedBundleProductionSummary
2026/10/02 17:38:45 INFO APP_DB_OPEN database_path=/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/controller.db
2026/10/02 17:38:45 INFO APP_DB_MIGRATION_START
2026/10/02 17:38:45 INFO APP_DB_MIGRATION_DONE applied_count=12 current_version=2012
2026/10/02 17:38:45 INFO controller transaction completed tx_id=tx-1 duration=368.478µs
2026/10/02 17:38:45 INFO APP_DB_OPEN database_path=/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/controller.db
2026/10/02 17:38:45 INFO APP_DB_MIGRATION_START
2026/10/02 17:38:45 INFO APP_DB_MIGRATION_DONE applied_count=0 current_version=2012
2026/10/02 17:38:45 INFO controller transaction completed tx_id=tx-2 duration=594.231µs
2026/10/02 17:38:45 INFO APP_DB_OPEN database_path=/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/controller.db
2026/10/02 17:38:45 INFO APP_DB_MIGRATION_START
2026/10/02 17:38:45 INFO APP_DB_MIGRATION_DONE applied_count=0 current_version=2012
2026/10/02 17:38:45 INFO controller transaction completed tx_id=tx-3 duration=455.253µs
2026/10/02 17:38:45 INFO NODE_DB_OPEN path=/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/node.db
2026/10/02 17:38:46 INFO APP_DB_OPEN database_path=/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/controller.db
2026/10/02 17:38:46 INFO APP_DB_MIGRATION_START
2026/10/02 17:38:46 INFO APP_DB_MIGRATION_DONE applied_count=0 current_version=2012
2026/10/02 17:38:46 INFO controller transaction completed tx_id=tx-4 duration=790.874µs
2026/10/02 17:38:46 INFO NODE_DB_OPEN path=/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/node.db
    apply_matched_bundle_integration_test.go:510: evaluate without receipt or with mismatched API: unknown, empty identity, zero observation/write
    apply_matched_bundle_integration_test.go:528: input without receipt or with mismatched API: unknown, empty identity, zero observation/write
    apply_matched_bundle_integration_test.go:739: evaluate same receipt/boot: unchanged, one show, empty request, one running UPDATE; cause=deploy.InstallMatchedBundleWithRunningRecord phase=install: deploy.InstallMatchedBundleWithSourceRetention phase=install: deploy.InstallMatchedBundleWithPolicyCommit phase=install: deploy.InstallMatchedBundleWithEnforcement phase=install: deploy.InstallMatchedBundleConfig phase=evaluate: quota: EvaluateAllPolicies: node counter: counters.CounterRepo.Get: node.counter_repo_get_failed: traffic counter get failed (event=COUNTER_REPO_GET, phase=read, scope_type=node, scope_id=apply-result-node): sql: database is closed
    apply_matched_bundle_integration_test.go:768: input same receipt/boot: unchanged, one show, empty request, one running UPDATE; cause=deploy.InstallMatchedBundleWithRunningRecord phase=install: deploy.InstallMatchedBundleWithSourceRetention phase=install: deploy.InstallMatchedBundleWithPolicyCommit phase=install: deploy.InstallMatchedBundleWithEnforcement phase=install: deploy.InstallMatchedBundleConfig phase=input: configured Core, counter reader, runtime, and evaluation time are required
    apply_matched_bundle_integration_test.go:858: checker not started: unknown, total_changes delta=0, original typed cause=deploy.InstallMatchedBundleWithRunningRecord phase=install: deploy.InstallMatchedBundleWithSourceRetention phase=install: deploy.InstallMatchedBundleWithPolicyCommit phase=install: deploy.InstallMatchedBundleWithEnforcement phase=install: deploy.InstallMatchedBundleConfig phase=install: node deploy: InstallEffectiveConfig phase=check: xray config test: binary="/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/xray" config="/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/.xui-effective-85526741.json": xray configuration test failed, exec cause=fork/exec /tmp/TestApplyMatchedBundleProductionSummary4246012976/001/xray: permission denied
    apply_matched_bundle_integration_test.go:858: checker not started: unchanged, total_changes delta=2, original typed cause=deploy.InstallMatchedBundleWithRunningRecord phase=install: deploy.InstallMatchedBundleWithSourceRetention phase=install: deploy.InstallMatchedBundleWithPolicyCommit phase=install: deploy.InstallMatchedBundleWithEnforcement phase=install: deploy.InstallMatchedBundleConfig phase=install: node deploy: InstallEffectiveConfig phase=check: xray config test: binary="/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/xray" config="/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/.xui-effective-817727329.json": xray configuration test failed, exec cause=fork/exec /tmp/TestApplyMatchedBundleProductionSummary4246012976/001/xray: permission denied
    apply_matched_bundle_integration_test.go:1015: evaluate writer rejected: unchanged, one show, zero committed writes, original result retained; causes=deploy.InstallMatchedBundleWithRunningRecord phase=install: deploy.InstallMatchedBundleWithSourceRetention phase=install: deploy.InstallMatchedBundleWithPolicyCommit phase=install: deploy.InstallMatchedBundleWithEnforcement phase=install: deploy.InstallMatchedBundleConfig phase=evaluate: quota: EvaluateAllPolicies: node counter: counters.CounterRepo.Get: node.counter_repo_get_failed: traffic counter get failed (event=COUNTER_REPO_GET, phase=read, scope_type=node, scope_id=apply-result-node): sql: database is closed
        deploy.InstallMatchedBundleWithFailureOutcome phase=unchanged-record: slots.RunningConfigRepo.Upsert: node.running_config_upsert_failed: running configuration write failed (event=NODE_RUNNING_CONFIG_UPSERT, phase=write): constraint failed: apply result writer failure (1811)
    apply_matched_bundle_integration_test.go:1050: input writer rejected: unchanged, one show, zero committed writes, original result retained; causes=deploy.InstallMatchedBundleWithRunningRecord phase=install: deploy.InstallMatchedBundleWithSourceRetention phase=install: deploy.InstallMatchedBundleWithPolicyCommit phase=install: deploy.InstallMatchedBundleWithEnforcement phase=install: deploy.InstallMatchedBundleConfig phase=input: configured Core, counter reader, runtime, and evaluation time are required
        deploy.InstallMatchedBundleWithFailureOutcome phase=unchanged-record: slots.RunningConfigRepo.Upsert: node.running_config_upsert_failed: running configuration write failed (event=NODE_RUNNING_CONFIG_UPSERT, phase=write): constraint failed: apply result writer failure (1811)
2026/10/02 17:38:50 INFO NODE_DB_OPEN path=/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/node.db
2026/10/02 17:38:55 INFO NODE_DB_OPEN path=/tmp/TestApplyMatchedBundleProductionSummary4246012976/001/node.db
--- PASS: TestApplyMatchedBundleProductionSummary (9.75s)
PASS
ok  	github.com/wcyws/xui/internal/node/deploy	9.763s
```
