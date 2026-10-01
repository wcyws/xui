# N08-F06：读取失败后的真实 unchanged（#1746）

PM：PM08-1746，直属 SUPERVISOR；任务 [#1746](https://github.com/wcyws/xui/issues/1746)，[tracking #41](https://github.com/wcyws/xui/issues/41)。本文件是本轮唯一 Worker 合同。冻结部分到“Worker 追加证据”标题为止，Worker 只能在该标题后追加实际证据。

## 目标与选择依据

中心保存 revision 后由 Node 应用单配置；应用失败仍须准确报告实际运行状态。现有 `ApplyMatchedBundle` 已公开 validate、四候选阶段、restore 和真实 record 尝试，实际公共 caller 仍仅测试。尚未读取 Bundle 的失败不能给本次 manifest 身份，也不能只凭旧行或正 PID 报旧配置运行。

本片只闭合既有 `Matched.FailurePhase == "read"`：caller 连续持同一独占应用窗口、没有任何其间 Core/config mutation，持此前 `err == nil` 的生产成功 RunningRecord 原样收据；配对原成功事实、当前 confirmed 单例和同一真实 PID:starttime boot 后，报告旧配置 `unchanged`，以空 requested revision 保存一次 `unchanged/failed`。原读取错误仍返回，整体仍 failed。缺证、绑定不符或 boot 变化仍 unknown/空运行 ID，零失败写入，保留 confirmed 原始恢复源。

这是原 FailureOutcome 的新必要读失败消费分支；非零 checker 拒绝的 #1701 行为与 #1736 record 展示保持。不重做 validate、公共 wrapper、其他候选/恢复/记录服务，不合入 target/input/policy/evaluate/其他失败、Agent/IPC、日常 Coremaps 或周期 F12。

## 启动与真实取版

PM 原 assigned cwd `/home/capi/.codex/worktrees/node-traffic/xui`、唯一 branch `codex/pm08-n08-f06-next-1746`。起始 clean HEAD `3669658f62b706e95992456034c4ed73731b1cf4`，产品基线 `27296c57cc35c7806c89e8697d6d40a23296313f`。Supervisor 的纯文档 `91f0b481120c01d77ecf14b28eca764a459bf02e` 已在原树 ff 原样集成；冻结提交由 PM 在创建消息中提供，Worker 从该提交 clean detached 启动。

唯一正式 Worker `WORKER-PM08-1746`，parent `PM08-1746`，cwd `/work/xui/.worktrees/pm08-n08-f06-read-failure-worker-1746`；actual `gpt-6.1-sol/high`、danger-full-access/never，capi 自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、config/auth 可用及 sudo root。经统一 role-mailbox 持久创建，禁止辅助 agent 代替，不更改 provider/daemon。

唯一入口为自己实际 cwd `docs/README.md`：完整 USER_REQUIREMENTS、DELIVERY、PM_INDEX，PM08 README 当前领域和本片、直接 #1741；完整读 [#1741 唯一任务](n08-f06-validate-stage-1741.md)、[#1736 唯一任务](n08-f06-record-stage-1736.md) 和直接收据合同 [#1701](n08-f06-confirmed-unchanged-1701.md)。完整读本轮 AFTER_VALIDATE_CONTINUATION、USER_AFTER_VALIDATE_TAKEOVER；STATUS 仅当前协调/主链缺口/保全，archive 索引仅本轮入口/维护，不递归历史或其他 PM。

四 global 工作/HEAD/source blob 必须实核、原样携带：STATUS `54fc34a10f33960adc0feecdc25dae4defe89a02`；AFTER_VALIDATE_CONTINUATION `ad39cab86ef8e181459008c28d7687dc3bd4031f`；USER_AFTER_VALIDATE_TAKEOVER `e617f8fecd686c8072ede866bb97ca134052fc3c`；archive README `c1c41712e5a6126f13ae4ab9f7d9a696e954532d`。blob 不代全文。新文档通知须先 fetch/read 完整增量、原样集成并 ack；PM 核 Worker 实际版。每次 functions.exec 输出不超过 6000，长文按字节分批，截断补读。

## 精确路径与职责

Worker 仅可改：

1. `internal/node/deploy/install_matched_bundle_failure_outcome.go`：只扩展既有 unchanged 分支对读失败的准入；原成功、一次恢复、不可用观察、restored writer 块逐字保持。
2. `internal/node/deploy/apply_matched_bundle_integration_test.go`：在原 `TestApplyMatchedBundleProductionSummary` 接直接必要证据；保留原场景与真实断言，不另开穷举矩阵。
3. 本任务文件：仅“Worker 追加证据”之后。

PM 另维护 `docs/pm/PM08/README.md`、GitHub 产品 PR/Issue/tracking、验收与生命周期。`apply_matched_bundle.go`、其他 deploy 文件、provider/shared/API/Agent/IPC/quota/state/migrations/go.mod/其他 PM/global/catalog 一律只读。本片无业务删除授权、债或新抽象/配置项；确需跨路径先给产品缺口、owner、路径和影响，由 PM 沿原链请求范围裁定，独立工作继续。

## 签名与数据流

签名/类型保持：

```go
func InstallMatchedBundleWithFailureOutcome(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleFailureOutcomeResult, error)
func ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)
```

输入仍为 `RunningRecord`、`CurrentPolicy`、可选 `Previous *MatchedBundleRunningRecordResult`。嵌套 Install/Enforcement/PolicyCommit/SourceRetention/Running 的实际 Core、API 和同库依赖不变。Previous 只接受此前 `err == nil` 真实生产成功 RunningRecord 原样收据；从成功动作到本次读失败连续同一独占窗口、没有其间 Core/config mutation，不能把最近失败结果、旧持久行、手造收据或跨调用缓存当 Previous。

一次原 `InstallMatchedBundleWithRunningRecord` 后：既有非零真实 checker 分支，或本次 `Matched.FailurePhase == "read"` 且 Previous 非 nil，才进入同一个原 unchanged 配对/观察/writer 块。read 是原读取入口给的阶段（路径缺失、实际 read/decode 错），不解析错误字符串来判阶段；不放宽外层 input、target、input、policy、evaluate 等其他阶段。

原成功收据的全部 gate 保持：applied/succeeded 且 Requested=Running 的非空 ID、空 Source、SourceRetained、Policy.Applied、manifest/真实 Install revision/CoreVersion/CoreType/binary/config、ConfigReplaced、正 RebuiltStatus.PID、F05 Complete/非空 CoreBootID/NodeID/Core、当前输入 Core/API 配对。仅 read 没有 retained manifest，故不以空本次 manifest 的 NodeID/CoreType 阻挡该原收据；非 read 仍须原 manifest Node/Core 比较。不得把 Previous 的身份写入本次 manifest 或公共请求字段。

随后复用一次 `Running.Get()`，须仍为原 confirmed revision/CoreType/CoreVersion/binary/config、空 Source；再一次 production `GetXrayBootID(ctx)`，须与原 F05 收据同 PID:starttime。只有两者配对成功才 `RuntimeState=unchanged`、`RunningRevisionID=原成功 ID`。旧持久行本身或正 PID 都不单独证明身份。

确认后复用原一次 `Running.Upsert`：`RequestedRevisionID=matched.Manifest.RevisionID`（read 必须为空）、`RunningRevisionID=原成功 ID`，CoreType/CoreVersion/binary/config 为该已确认原配置，空 Source，`unchanged/failed`。成功才 `FailureRecorded != nil`；写错仍保已确认状态/运行 ID、指针 nil，并 Join 原应用错误与完整 `phase=unchanged-record` cause。Get/boot 读错仍 unknown/空运行 ID、零写，Join 原应用错误与完整 `phase=unchanged-observe` cause。缺证/boot 变化直接保原错误，不调用恢复。

原 public Apply 是直接 consumer，必须无需修改即可完整接通：NodeID/RevisionID/CoreType 仍原 retained manifest 空值；整体 failed、旧 RunningRevisionID/unchanged 沿 Outcome；只出现这次真实失败结果 `StageRecord`，Detail 恰 `revision_id=""`、旧 `running_revision_id`、`runtime_state="unchanged"`、`recorded` bool 字符串。writer 成功才该阶段 succeeded/Error 空；失败取顶层 Join 第二项完整 cause。没有 validate/check/apply/reconcile/policy/restore 的实际调用就不造那些阶段。StageRecord 成功仅证该次保存，不能变成整体成功。

保全一次 FailureOutcome/至多一次恢复、全部 Outcome/error metadata/cause 与原阶段顺序；两次 record 和中间真实 restore 不合并。unknown/unavailable 不覆盖 confirmed 单例，ReadCurrentBundle 继续据此选择完整原始来源；恢复不能从过滤 JSON 反建认证。当前七字段 policy、准确 CycleUsage、lifetime 累计/raw 和 F05 不变。

## 必要实读与 Reference

实读 PRODUCT 中心应用/两层限制/流量清零，ARCHITECTURE 总体/Node owner/单配置/依赖。用正常 CSV 解析完整适用 N08-F06/F07/N07-F04 行与 FUNCTION_CONTRACTS 对应全文、实际直接调用边；展开真正使用的 target/meta、running、F01/F05/boot/shared 合同。实读 ApplyMatchedBundle/FailureOutcome/RunningRecord/SourceRetention/PolicyCommit/Enforcement/MatchedInstall/Install/Restore/target/shared；原 ProductionSummary、生产 revision→Bundle producer 与受控 Start，不能只凭 Function 名设计。

按 REFERENCES/manifest 实核：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go:73–108`，1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` `agent/app/service/nginx.go:132–170`、`agent/app/service/nginx_utils.go:241–260`（仅 per-command safe.directory）。采用单配置、真实各段事实和原 cause；不采用忽略恢复写错、未经确认旧进程、额外 restart fallback/全局锁/cache。普通技术按真实 Reference 自主择优。

## 最小证明与收口

沿原 ProductionSummary 同一生产 Controller 持久 revision/Bundle、已迁移 Node DB、完整七字段 policy、CycleUsage=8/lifetime/raw、官方 Xray、原成功 Install/F05/源/record 做直接验证：

- 原 missing file 场景显式无 Previous，仍 unknown/空 ID/Stages=nil、原 read cause、无 Core 命令/写入/恢复；本片可在同一前段负控制用实际 API/Core 不匹配确认零观察/零写，不制造新环境故障。
- 同连续独占窗口、原样成功 Previous/当前 confirmed/同 boot 的真实 missing file，unchanged/旧运行 ID，所有早期请求字段及 requested revision 空，一次失败 Upsert 成功；公共只有一个四字段 record、整体 failed；原 PathError/读取包装保持。
- 复用原 SQLite unchanged writer 拒绝，读失败仍已确认 unchanged/旧 ID、FailureRecorded=nil，公共 record failed/Error 为第二项完整包装与 SQLite cause，原 read cause/Outcome 完整，零成功写入。
- 有效文件、原 wire/confirmed 选源、完整策略、准确周期及累计/raw、原 7 条 F05 报告保持；只增加一次真实成功 failure UPDATE，对原计数作有依据的精确调整。原 check 拒绝、后续 F05/策略/双 writer、record→restore→record、不同 boot 和恢复/不可用断言保持。

只运行上述必要核心链一次通过及 gofmt/diff/冻结路径核对；失败或新修改才针对性复验，不追加安全/低概率/全错误专项。命令：

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

seeded CompiledNode 和受控 Start 分别仅证明真实持久 revision producer 及真实 Core/process/proc/API，不称生产 compiler/systemd/Agent。Worker 保存 exact commit/tree/直接文件与 task blob、命令/真实 PASS-FAIL-SKIP/局限，向 parent-only inbox `report --kind delivered`，自然 final，不自行 PR/merge 或回收树。PM 在 fixed HEAD 亲自独立验收/返修/accept，再产品合并、领域/Issue/tracking 和自然 final 后精确归档/正常回收 Worker。Supervisor 只验高层 PM 成果，不联系或验收 Worker。

按 DELIVERY 的任务决策边界，在冻结/范围变化/通信/完成核职责、用户目标/spec/框架/最小原则。后继 PM08 自主选其他必要失败身份分支或真实直接 consumer；本片不是完整 ApplyBundle(path)/Agent/IPC。全局/catalog 仅由 PM 给 Supervisor 精确建议，不编辑或合并 global PR。Zcode 本片无新 ReferenceID/UI DTO/PM16 brief/PM15 formatter，Apply/限制执行禁投；按职责自然 fresh，none，不找活/等待。保留共享根/.local/c002 锁、PM17 六 refs/old-stack.bundle、role-probe/四指定 heads/#1498 与早期额度失败，不覆盖或强删旧 main managed 树。

## Worker 追加证据

尚未交付。此处只能追加实读取版、实现、直接验证和最终 commit/tree/blob 的真实证据；不得改写以上冻结合同。


正式 Worker `WORKER-PM08-1746` / thread `01a0f597-79b6-7ca3-a878-1a5958207ef7` / 首 turn `01a0f597-7aa0-7da1-bae8-df0ebf3cd70f` 从 assigned cwd clean detached `5ff6aa666e3e7f57fba852f8599abbd5d4af7981` 启动；任务工作/HEAD blob `47e61a98bad60f3fe5d345d57102b3152393a309` 匹配。实际 rollout turn_context 与 role-mailbox live 均核 gpt-6.1-sol/high，权限 danger-full-access/never，cwd 一致。capi 自有 HOME=/home/capi、CODEX_HOME=/home/capi/.codex，config/auth uid1002、0600且可读，sudo -n id 为 root；未改 provider/daemon、未创建辅助 agent/分支/PR或换树。fetch 后 #1746/#41 OPEN，直接 #1741/#1736/#1701 CLOSED，PM唯一 draft PR #1749 存在；Role parent/contract/thread 与原指派一致。

本人按 actual docs/README 完整实读 USER_REQUIREMENTS/DELIVERY/PM_INDEX、本任务及 PM08 当前领域/本片/直接#1741；#1741/#1736/#1701任务全文、本轮两 archive 全文、STATUS 当前协调/主链缺口/保全、archive 本轮入口/维护（不递归链接）。PRODUCT 中心应用/两层限制/计数清零、ARCHITECTURE 总体/Node owner/单配置/依赖方向；正常 CSV 解析完整 N08-F06/F07/N07-F04及 target/meta/running/boot/F01/F05 行与直接调用边，对应 Function 完整章节和适用 #1182/shared Bundle合同。实读 Apply/FailureOutcome/RunningRecord/SourceRetention/PolicyCommit/Enforcement/MatchedInstall/Install/Restore/target/Meta.Get/Running.Get-Upsert/ReadCurrentBundle/production boot/shared，原 ProductionSummary 全文及持久 CreateRevision/BuildMatchedPolicyBundle/BuildDeploymentBundle producer与受控 Start。长输出按字节拆批，所有截断定向补读，不以 blob 代全文。实际公共 caller 仍仅测试。

初版 global 源 `91f0b481120c01d77ecf14b28eca764a459bf02e` 已含于冻结树；四文件工作/HEAD/source逐项相同：STATUS `54fc34a10f33960adc0feecdc25dae4defe89a02`、接续 `ad39cab86ef8e181459008c28d7687dc3bd4031f`、原文 `e617f8fecd686c8072ede866bb97ca134052fc3c`、archive索引 `c1c41712e5a6126f13ae4ab9f7d9a696e954532d`。已向本人父 PM 短 report 实际取版。后续两通知均先 fetch/read 完整增量再原样集成：README 原样 ff `5fcf8888052c48008adfe9001dd8ce62c4c1d9e9`（blob `fd031223ba7b0785283a91317534917499751e41`）；global 源 `8650c3e4adf16fe7a39a4e7e4440d5e1ee96b914` 原样 cherry-pick 为 `bd50d1d5d5ac5e36bc897acc284b24ead0c1cb8e`，handled479并短状态补全实际SHA。STATUS `c99586cbcb979031df632835cc96c8c8cf15b363`、接续 `a4c9a47cb62524a43c39c32f235568282d12561d` 工作/HEAD/source同版。另外两初版global不变。README-only源 `b40e56deb3ae820e5e397659041eac22cccd50b5` 原样 cherry-pick 为 `baf6e98b93e1364b05c69fc04d0bb4af5b162a4b`，handled480；README工作/HEAD/source同 `b7d6849ddbf7b5e0d5e50ae024148fb990dd5992`。无WIP覆盖或范围/测试增量，report/ack只进父inbox未启动父turn。

Reference 本人核 manifest 和实际 pinned HEAD，并实读 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 main/run.go73–108，以及 1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 nginx.go132–170/nginx_utils.go241–260；1Panel只 per-command safe.directory。采用单配置、检查/运行/保存/恢复各段事实与原 cause；不采用忽略恢复写错、未确认旧进程、额外 restart fallback/锁/cache。未复制外部业务代码。

生产仅两处条件增量：原 unchanged 准入允许 matched.FailurePhase=read 且 Previous非nil；仅read免本次未保留manifest的Node/Core比对。原成功record/manifest/Install/F05完整gate、当前实际Core/API、一次Running.Get confirmed配对及一次production GetXrayBootID同PID:starttime保持，复用原一次Upsert空requested/旧running/unchanged/failed。逆向还原这两处条件后完整原生产文件逐字节相同，故原成功、一次恢复、不可用观察、restored writer和原unchanged观察/writer包装保持。Apply wrapper及所有provider/shared/quota/state只读，无新增状态来源/抽象/业务删除/债。

原 ProductionSummary 仅接本片直接证据：原missing read场景显式 Previous=nil，unknown/空运行ID/nil Stages及零命令/写入/恢复保持；同前段以实际API错配验证零观察零写。连续同一独占无mutation窗口中原err=nil成功RunningRecord原样Previous/当前confirmed/同boot，真实missing文件返回unchanged/旧ID，三个公共请求字段和manifest仍空，原read PathError与全部包装保持，唯一record恰四字段/空revision_id/recorded=true，整体仍failed。真实SQLite counting trigger证新增一次running UPDATE（含计数trigger的total_changes增量2），空requested真实持久读回。复用原unchanged SQLite ABORT trigger拒写，仍unchanged/旧ID/FailureRecorded=nil，唯一record failed/Error恰顶层Join第二项完整unchanged-record/DomainError/SQLite cause；第一项与原read包装完全相同，RunningRecord全部事实相同，零成功写入/零恢复。完整七字段policy、CycleUsage8/lifetime/raw、7条F05、旧原wire/ReadCurrentBundle恢复选择、有效配置保持。

按唯一必要命令亲自验证，运行时HEAD前后 `baf6e98b93e1364b05c69fc04d0bb4af5b162a4b`，只有本片两个产品文件WIP；产品blob：FailureOutcome `8b3e78ff8d97493e41dea23f7487e5fc27c04137`，Summary test `74ec9c549f69519e1a04a63098435b96a39b5b9e`。

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

结果 **1 PASS、0 FAIL、0 SKIP，9.650s，exit0**（顶层9.64s），一次测试执行通过。原check拒绝/unchanged拒写、F05真实部分错、policy写错、候选record→中间restore→失败record、双writer完整cause、不同boot/7+7与4+4报告、unknown/unavailable空ID、total_changes8/16/15及Stop/Start各11断言保持；仅新增一次成功失败结果UPDATE，后段累计running计数准确由1/2/3改2/3/4。重开完整policy/counter/raw/F05/confirmed原wire保持。初次shell PATH无gofmt，已直接使用同Go1.27.1 bin/gofmt完成格式化；没有扩大或重复测试。

提交前 gofmt、git diff --check、三路径allowlist、冻结前缀逐字和本任务本地引用检查PASS。产品/最终detached提交、tree及三路径最终blob以本人的持久delivered精确包报告（同一提交含本证据，避免自引用hash）。本片完成沿read真实链闭环；公共caller仍仅测试，CompiledNode seeded只证明真实持久revision producer，受控Start只证明真实Core/process/proc/API，非生产compiler/systemd/Agent。后继consumer/其他必要失败身份/完整Apply归PM08；catalog建议只将本read准入/空requested/未知边界增量交PM转owner，本Worker不改global/catalog/README。PM独占fixed验收、accept、merge与自然final后精确归档/回收，Worker不自行收树。
