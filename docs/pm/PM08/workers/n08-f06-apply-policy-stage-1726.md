# N08-F06 #1726 — 同次匹配策略的 apply-policy 公共阶段

本片交付：直接 Go caller 从现有 ApplyMatchedBundle 取得同次候选策略保存阶段，区分限制已确认但策略提交失败，与策略已保存后的后续失败。只追加一个共享 `apply-policy` 阶段，消费已有真实结果；不新增应用动作。

## 指派与启动

- Owner 为正式 PM08-1726，直属 SUPERVISOR；PM thread `01a0f4f1-c47a-7e71-99cf-ebda364581b1`。任务 [#1726](https://github.com/wcyws/xui/issues/1726)，[tracking #41](https://github.com/wcyws/xui/issues/41)。
- 唯一产品分支 `codex/pm08-n08-f06-next-1726`，PM 原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` 保留；产品基线 `f4e5268c58bf0c2244bad82b60af0ee2b6f1240f`。
- PM 在 `/work/xui/.worktrees/pm08-n08-f06-apply-policy-worker-1726` 分配 clean detached Worker，从本任务首次冻结提交启动，完整 SHA 由创建提示给出。本文件和指定文档须在该 HEAD；Worker 只返回提交，不另建产品分支或 PR。
- Worker 消息箱 `WORKER-PM08-1726`，直属 `PM08-1726`，共享 DB `/work/xui/.local/role-mailbox/state.sqlite3`，统一入口 `/work/xui/tools/role-mailbox/role-mailbox`。按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)连接/通信/收口，report 只写上级消息箱，不启动父 turn。
- Worker 显式 `gpt-6.1-sol/high`、danger-full-access/never，首次核实际 turn、capi 自有 HOME/CODEX_HOME/config/auth/sudo、cwd/detached/HEAD 与文档 blob 后报告。PM 独占指导、固定验收、集成合并与生命周期；Worker 不用辅助 agent。

## 读取范围和真实调用价值

先完整读实际 assigned [docs/README](../../../README.md)、USER_REQUIREMENTS、DELIVERY，本文件为 Worker route。PM08 README 取当前领域合同、#1726 状态和直接前片 #1721；PRODUCT 取中心保存与节点应用/两层流量与限制/流量计数清零；ARCHITECTURE 取总体框架/Node owner/单配置生成路径/依赖方向。
按 catalog 导航正常解析 CSV 和调用边，完整读适用 N08-F06、N08-F07、N07-F04、直接 N08-F04/N03-F23/N06-F05/N06-F01 合同与共享 bundle StageResult/ApplyResult。按动作读 GITHUB 和 CODEX_ROLE_WORKFLOW；Worker 不读、管理或等待 Zcode。
本轮历史仅两份 2026-10-01 接续/原文、#1721/#1724 直接证据；旧 #1651 仅定向读取仍有效 PolicyCommit 技术合同，不恢复其派遣或旧历史。

实际链：持久 Controller revision/BuildMatchedPolicyBundle → 同次 Bundle/生产 Node target/完整七字段候选策略/准确 CycleUsage/显式 now → F01 → Install 检查/Stop/唯一文件/Start → F05 → N08-F04/同库 N03-F23 保存匹配策略 → 原 wire/成功运行记录 → FailureOutcome 必要的一次恢复 → ApplyMatchedBundle。
ApplyMatchedBundle 现场 caller 仍只有直接测试。本片使其公共结果消费已有 PolicyCommit，后继 PM08 继续其他必要阶段、真实 consumer、完整 ApplyBundle(path)、其他失败身份/记录及 Agent/IPC；周期/跨节点限制同步由原 owning PM 接续。本阶段不改变 ownership。

必读真实源码：`apply_matched_bundle.go`、`install_matched_bundle_policy_commit.go`、`apply_policy.go`、`install_matched_bundle_enforcement.go`、SourceRetention/RunningRecord/FailureOutcome、RestoreConfirmedConfig 及直接 integration harness；核同库 `trafficpolicy.Repository.ReplaceCurrentTrafficPolicy` 和 F05 原结果/错误来源，不用字段名推断整链。

## 冻结输入输出

签名保持 `ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)`。原 input 含同库 Running/CurrentPolicy/PolicyStore/Reports/Counter/StateDBPath，实际 Core/API/Node/时间，同次不可变 Bundle 和 caller 独占窗口；不新增依赖、参数或请求 ID。
返回仍是 `MatchedBundleApplyResult{Apply bundle.ApplyResult, Outcome MatchedBundleFailureOutcomeResult}` 和原 error。

1. 原 `InstallMatchedBundleWithFailureOutcome` 只执行一次。已交 check-config/apply-config/reconcile-limits 的规则、顺序、Detail、Error、全部 provider 和恢复执行保持。
2. 只取 `outcome.RunningRecord.SourceRetention.PolicyCommit` 的候选同次结果。只有原 `Policy.Applied=true` 或该层原 `FailurePhase="policy"`，才追加恰一个 `bundle.StageApplyPolicy`，位于已有候选 reconcile-limits 之后。该层 policy 失败由实际 N08-F04 调用后设置；不得用更深 Matched 的 policy 解析失败、零 Applied、外层总错误、当前持久行或 Recovery 推断发生过提交。
3. 原 `Policy.Applied=true` 为 succeeded；实际提交失败、该层 `FailurePhase="policy"` 且 Applied=false 为 failed。前段 input/检查/安装/F05 失败无 apply-policy，不造 pending/skipped。后续 source/record/恢复错误不反写已成功的候选策略阶段，恢复不追加为候选提交。
4. failed Error 精确取本次原 application 错误分支：普通原 err，或现有 FailureOutcome 顶层 Join 的第一项。保原包装、N08-F04/PM10/SQLite cause，不拿恢复、观察或失败 writer 错替代；不解析错误字符串或递归剥包装。原 Outcome/error/全部 Join causes 原样返回。
5. Detail 仅 `revision_id` = 原 PolicyCommit.Matched.Manifest.RevisionID，`applied` = 原 Policy.Applied bool 字符串。无认证、完整配置/策略、旧运行 ID或新生成身份；完整输入/策略/F05/恢复事实保留在原 Outcome。
6. applied 只证明本次完整匹配策略已保存，不能证明候选最终仍运行或整体成功；直接 caller 同时读取整体 Status/RuntimeState/RunningRevisionID、Outcome 和原 error。

## 允许路径和保持边界

Worker 只修改：

- `internal/node/deploy/apply_matched_bundle.go`
- `internal/node/deploy/apply_matched_bundle_integration_test.go` 的直接必要证据
- 本任务 `docs/pm/PM08/workers/n08-f06-apply-policy-stage-1726.md` 的实际实施/验证证据

PM 另维护 `docs/pm/PM08/README.md`。其余 deploy provider、quota/xray/state/shared/schema/migration/go.mod/go.sum、Agent/IPC/周期、global/catalog 默认只读。必要扩路先给原因、owner、精确路径；无新增业务删除或技术债授权。
保持 metadata/整体 Status/运行 ID、全部原 causes、完整七字段策略、准确 CycleUsage/累计/raw/F05、既有一次恢复。阶段只表达同次真实事实；unknown/unavailable 不补旧 ID、不覆盖 confirmed 恢复选源；早期无 manifest 请求字段空保持。
Previous 仍仅此前 err=nil 生产成功 RunningRecord 的原样收据，从成功到本次检查拒绝 caller 连续持同一独占窗口，无其间 Core/config mutation 且同 boot；不是跨调用身份。新增 mutation 前结束使用。

## 最小完成证据

复用现有 `TestApplyMatchedBundleProductionSummary` 的真实持久 Controller CreateRevision/BuildMatchedPolicyBundle → 迁移 Node DB/完整策略/准确 CycleUsage=8、累计/raw/F01/官方 Xray/F05；既有 CompiledNode 为 seeded harness，不称完整编译器。
只补本阶段必要证据及一次真实策略写失败，不新建矩阵：

- 成功链四个候选阶段，apply-policy 的原 revision/applied 对应实际完整七字段 singleton 保存；原检查/安装/F05 失败无第四阶段。
- 一次真实 `current_traffic_policy` SQLite UPDATE 拒写，在候选 Install/F05 已成功后发生。候选与当前持久七字段策略在该点可辨；原 PC.FailurePhase=policy/Applied=false、完整 F05 报告、部分安装事实及原 SQLite cause 保留。原一次恢复和可能的原错误沿已有链，阶段 Error 精确等于 application 分支；旧策略/计数/confirmed 选源保持，零新 source/成功 running 写入。
- 复用现有后续 applied running writer 拒写：候选 Policy.Applied=true，第四阶段仍 succeeded，原 restored/旧 ID/恢复 F05、原 cause 和持久最新策略保持。候选与恢复事实不混合。
- 原准确动作/命令/写数和一次恢复不多执行；原早错/unchanged 窗口/F05 部分失败/unavailable 证据保持。关闭重开同库核完整策略、周期/累计/raw、confirmed 旧源、完整原 wire/认证和既有 F05 行。只补直接必要的计数断言。

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

gofmt/diff-check/允许路径/任务引用检查。受控 Start 隔离宿主，不代表生产 systemd/Agent；证据充分且无新具体问题即 delivered + 自然 final，不重跑无关测试或为错误穷举补机制。

## Reference、版本和文档责任

PM 已 fresh 实读共享 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go:73–108`，1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 `agent/app/service/nginx.go:132–170`、`nginx_utils.go:241–260`。实际路径 `/work/xui/reference_projects/Xray-core`、`/work/xui/reference_projects/1panel-20260912`。
采用单配置、检查与运行事实分开、保存与运行确认分开及真实 cause；拒绝忽略恢复写错、未经确认旧进程、全局锁/cache/热失败 restart fallback。Worker 自己定向读以上适用源码，普通技术按当前链自主择优，不复制外部商业流程。

本任务基线已原样取得 Supervisor 未合并 #1728 四文档初版 `c9dc8aa571ffa0b86366361e6bcb48f7ce3a51de` 和两文档增量源/PM 实际 ff `297969ee5eb929c4c4018b1dc00f980ed0f7d737`。当前 STATUS blob `70e7ff34c9a87f7cd7d6b357fec45cab3a02d608`，接续 blob `af390a2de4bc544f2f2d833fb15eb7904b67e1da`；原文/索引未改。Worker 首报告写实际 HEAD/blob/读取范围，不冒称全文。
文档一经发布由 PM 通知，在继续依赖前 fetch/read/实际集成并 ack 源 SHA/本树 SHA/完整 blob，由 PM 核；不自行改 global/README 或建副本。Worker 只填本任务必要证据；PM 维护领域 current/tracking/PR，跨权限 catalog 的 N08-F06 五字段及邻接后继说明交 Supervisor，输入/owner/ID/points/provider/共享类型与原调用边保持。
真实产品/ownership/未授权业务删除冲突暂停冲突部分沿 Worker→PM08-1726→SUPERVISOR，其余继续。多轮通信/范围变化与收口按 DELIVERY 决策边界自查并原位修正任务/current；不重派 #1604 同题 Reviewer。
共享 c002/锁、PM17保全 refs/旧 stack/bundle/role-probe、四 Zcode heads/#1498及更早额度失败不动。PM 负责 Worker 自然终态/精确归档/干净树回收，原 PM assigned 树最终 clean detached main 保留交 Supervisor，PM 不归档自己。

## Worker 实施证据

正式 `WORKER-PM08-1726` thread `01a0f4f9-be49-7f10-a8be-2be50c26ac37` / 首 turn `01a0f4f9-bf12-7f51-923c-49ce69f0d640`，实际 assigned clean detached 初 HEAD `b685eb500a91d2b7c9561b9e6f535154c4327aec`。App Server 0.159.3 与本 turn_context 双核 `gpt-6.1-sol/high`、danger-full-access/never；capi uid1002 自有 HOME/CODEX_HOME/config/auth、sudo uid0、GitHub wcyws 可用，未改 provider/daemon。首次证据 `/work/xui/.local/pm08-policy-stage-1726/worker-first-fresh.json`。

完整实读入口、USER_REQUIREMENTS、DELIVERY、本任务、GITHUB、catalog README、REFERENCES及两份本轮2026-10-01接续/原文；PM08 README仅当前领域合同、#1726状态和#1721固定证据，PRODUCT/ARCHITECTURE/CODEX/STATUS/archive索引按本任务指定章节，不称历史全文。正常CSV解析七个适用Function及邻接调用边，完整读对应FUNCTION_CONTRACTS；#1651只取有效输入输出/调用顺序。实际读ApplyMatchedBundle与完整直接验证、MatchedInstall/Enforcement/PolicyCommit/ApplyPolicy、SourceRetention/RunningRecord/FailureOutcome、RestoreConfirmedConfig/CurrentBundleSource/Install、共享StageResult/ApplyResult，以及PM10同库singleton写、F01/F05真实输入/错误与报告写入、Controller持久revision/Bundle及受控Start harness。

初 task blob `77c3380bdcc230a72c82a41a760cbf187e4ba00a`，STATUS `70e7ff34c9a87f7cd7d6b357fec45cab3a02d608`、接续 `af390a2de4bc544f2f2d833fb15eb7904b67e1da` 均与HEAD/工作文件一致。README-only源 `e2f1010efefe791f64da734c8a44bf5c1d7f3bbb` 已fetch/read完整差异、原detached ff为同SHA，README blob `6e1094d824a7e3def0e251238e3ee7c521403fb0` / task原blob保持，handled440。未合并global#1728两文档源 `b6fd5eeab1b2efafca59961c7241b4f828cf6b33` 完整差异已读并原样cherry-pick为 `ccf8044baadc9648555c86f8ec717f4379b09cd3`，STATUS `90083885812d50ca431e387ab7bcea9f313fc338` / 接续 `ee0b75972e30515eb206f11bb2c6cb21701beeb2` 与源/本树工作文件一致，handled442。Worker未编辑global或README。

交付前README-only源 `9da1faf7d27f5d6795fc3b19fc942c3c484d5769` 完整差异已fetch/read并原样cherry-pick为 `e5fc7bd575e537525ce07c5346bba57e93d381a7`，README `fdff66605f971f2fdf27e7ea49f7f9cd35dfe2ed` 与源一致；本任务冻结内容保持，仅本实施证据后段由Worker更新。原产品代码blob/已通过验证不变，global两blob保持，精确handled回执已给PM。唯一draft PR#1729由PM持有。

Reference自己定向实读共享Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` main/run.go73–108、1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` nginx.go132–170/nginx_utils.go241–260，并核实际HEAD与manifest。采用检查/运行/保存事实分开和真实cause；不复制忽略恢复写错或restart fallback，未复制外部业务代码。1Panel共享目录Git ownership提示仅以该命令 `-c safe.directory=<exact path>`只读核版本，没有改全局配置。

代码提交 `b618f896f427babed8b6bee94daeb8e5abf8762e`，该提交tree `7304082eb6216e8cee1c33c511bb1fff501d7935`；生产blob `7f8190145fd28f2fab94659c4c8e85b931c29716`、直接验证blob `4a1676193f71302874f7467485afbdd3ce229542`。生产仅追加22行：原一次FailureOutcome返回后取候选PC，Applied或该层policy失败才追加第四阶段；失败只取原application分支/顶层Join第一项，Detail仅原manifest revision_id/applied。三个原阶段、原Outcome/error/所有cause及全部执行provider保持。

2026-10-01按上方指定命令，Go1.27.1/官方Xray26.7.28、5ca6f4b，最终 **1 PASS、0 FAIL、0 SKIP**（test7.92s/package7.926s）；日志 `/work/xui/.local/pm08-policy-stage-1726/worker-validation.log`。复用持久Controller CreateRevision/BuildMatchedPolicyBundle、迁移Node DB、完整七字段策略、准确CycleUsage8累计raw、真实F01/Install/F05；CompiledNode仍为seeded harness，受控Start仍非生产systemd/Agent。

仅新增一次真实策略SQLite UPDATE拒写：当前完整策略A=16、候选A=15，其余字段原样且两者均允许准确CycleUsage8。候选Install/F05已成功、7条完整报告/0动作/真实boot；PC.FailurePhase=policy、Applied=false，原SQLite/PM10/F04包装cause保留，第四阶段failed Error精确等于原application错误。原一次恢复仍restored/旧ID，恢复7条报告/0动作/不同boot；无候选source或成功running写入，仅原restored失败记录写入。total_changes差16=候选7报告+恢复7报告+失败running行及原计数trigger各1；精确命令序列/Stop-Start次数通过。重开同库核旧完整七字段策略、周期/累计/raw和旧confirmed原始认证源保持。

复用后续真实applied running writer拒写：候选匹配策略已保存，第四阶段仍succeeded；整体failed/restored/旧ID、恢复F05与原writer cause保持。最终重开核候选完整七字段singleton、准确计数/raw、原7条F05、旧confirmed选源及完整wire/未过滤认证保持。原缺Bundle/缺binary/exit23/unchanged窗口/F05部分拒写/双Start失败unavailable仍通过，未实际提交无第四阶段；原F05部分错的8条已写、一次恢复与零新source/成功running证据保持。

gofmt（使用Go1.27.1绝对路径）、diff-check、三路径allowlist与任务本地引用检查通过。最终交付commit/tree/三blob另在 `/work/xui/.local/pm08-policy-stage-1726/worker-delivery.json` 和delivered消息精确记录，避免自引用任务blob。直接caller仍只有测试；策略保存不证明候选最终仍运行或整体成功，其余必要阶段/真实consumer/完整ApplyBundle/其他失败身份记录/Agent/IPC/周期由原owner后继。无业务删除、扩路、新债或额外恢复；PM独立fixed验收、集成合并、精确归档与干净树回收尚待其履职。
