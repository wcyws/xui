# N08-F06 #1731 — 同次真实 restore 公共阶段

本片交付：直接 Go caller 从现有 ApplyMatchedBundle 取得一次真实恢复的结果，区分恢复失败与恢复已完成后失败记录写错。只公开一个共享 restore 阶段，消费已有 Recovery；其余 record/validate/extract 阶段、真实 consumer、完整 ApplyBundle/Agent/IPC 与其他失败身份记录由后继 PM08 接续，周期/跨节点限制归原 owner。

## 指派与读取

- 正式 PM08-1731 直属 SUPERVISOR；PM thread 01a0f513-85ba-77b2-aa4e-bd34b49f0876，上级 thread 01a0f50d-a8b4-7500-abf9-b8115952e3a9。任务 [#1731](https://github.com/wcyws/xui/issues/1731)，[tracking #41](https://github.com/wcyws/xui/issues/41)。
- 唯一产品分支 codex/pm08-n08-f06-next-1731，PM 原 assigned /home/capi/.codex/worktrees/node-traffic/xui 保留；产品基线 origin/main 8fb939b16eafb7490b526e2f2447517b4f0437e7。
- PM 在 /work/xui/.worktrees/pm08-n08-f06-restore-worker-1731 分配 clean detached 冻结树，精确冻结 SHA 由启动提示给出。Worker 只返回提交，不另建产品 branch/PR。
- Worker 标识 WORKER-PM08-1731，直属 PM08-1731；共享消息箱 /work/xui/.local/role-mailbox/state.sqlite3，入口 /work/xui/tools/role-mailbox/role-mailbox。按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)连接/通信/收口，只 report 直接上级，不启动父 turn。PM 独占指导、独立固定验收、产品合并与 Worker 生命周期。
- Worker 显式 gpt-6.1-sol/high、danger-full-access/never；首次核实际 turn/权限、capi 自有 HOME=/home/capi、CODEX_HOME=/home/capi/.codex、config/auth 与 sudo，cwd/detached/HEAD/任务和文档 blob，report status。不使用辅助 agent。

从实际 assigned [docs/README](../../../README.md)唯一链完整读 USER_REQUIREMENTS/DELIVERY，本文件为 Worker route。PM08 README 取当前领域合同、本片状态和直接 #1726；PRODUCT 取中心保存与节点应用/两层流量与限制/清零，ARCHITECTURE 取总体框架/Node owner/单配置生成路径/依赖方向。
正常 CSV 解析 N08-F06/F07/N07-F04/N03-F07/F08/N06-F01/F05 与直接调用边，完整读对应 [Function 合同](../../../catalog/FUNCTION_CONTRACTS.md)和共享 bundle.StageResult/ApplyResult。GITHUB/CODEX 按动作取；Worker 不读、管理或等待 Zcode。
本轮两份 archive [接续](../../../archive/2026-10-01_AFTER_POLICY_CONTINUATION.md)/[原文](../../../archive/2026-10-01_USER_AFTER_POLICY_TAKEOVER.md)完整读取，archive/README 只本轮入口/维护；STATUS 只当前协调/主链缺口/保全。旧任务只按技术问题取 #1672/#1679 的有效恢复输入/输出与调用，不继承旧签名或派遣步骤。每次 functions.exec 总输出不超过6000，长文分段，截断补读，blob不代替全文。

## 真实 provider 与 frozen 输入输出

实际链：持久 Controller revision/BuildMatchedPolicyBundle → 同次 Bundle/Node target/完整七字段候选策略/准确 CycleUsage/Now → F01 → Install 检查/Stop/唯一文件/Start → F05 → 匹配策略提交/原 wire/成功运行记录 → FailureOutcome 必要的一次 RestoreConfirmedConfig → ApplyMatchedBundle。
Recovery 实际由 FailureOutcome 调 RestoreConfirmedConfig 后赋指针；失败也保留该指针，包括尚无旧 revision 的 input/source 失败。恢复依生产 Running.Get/ReadCurrentBundle 选择旧 confirmed 完整原始源，以调用时当前完整策略/准确计数 F01 重建，实际 Install/F05 无错才 Restored=true。写失败记录发生在恢复之后，不改变这个恢复事实。
必读源码：apply_matched_bundle.go、install_matched_bundle_failure_outcome.go、restore_confirmed_config.go、current_bundle_source.go、SourceRetention/RunningRecord、MatchedInstall/Enforcement/PolicyCommit、InstallEffectiveConfig；直接 ProductionSummary 与 revision/Bundle/受控 Start harness、同库 Running.Upsert、F01/F05 原错误和部分报告。真实 ApplyMatchedBundle caller 当前仍仅测试，不以 catalog 规划边冒称生产接线。

签名保持 ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)。输入与同库 Running/CurrentPolicy/PolicyStore/Reports/Counter/StateDBPath、实际 Core/API/Node/时间、同次不可变 Bundle 及 caller 独占窗口原样保持；不新增参数或依赖。输出仍为 MatchedBundleApplyResult{Apply bundle.ApplyResult, Outcome MatchedBundleFailureOutcomeResult} 与原 error。

1. 原 FailureOutcome 仅执行一次；四个已交候选 check-config/apply-config/reconcile-limits/apply-policy 的判断、顺序、Detail/Error及所有 provider 原样保持。
2. 仅 outcome.Recovery != nil 才在本次已发生候选阶段后追加恰一个 bundle.StageRestore。nil 不造 pending/skipped；不凭失败总错误、旧行、正 PID、FailureRecorded 或候选结果猜有恢复。Recovery.RevisionID 为空仍可是真实失败尝试。
3. 仅原 Recovery.Restored=true 为 succeeded，Error空；否则 failed。后续 restored-record 写错或整体 failed 不反写已完成恢复；成功恢复仍保原应用错误与整体 failed/restored/旧ID。
4. failed Error 精确取现有 FailureOutcome 顶层 errors.Join 的第二项，即 recoveryErr.Error()；第一项为原 application error，观察错误为第三项。该顺序由真实 provider 固定；不解析字符串、递归剥包装或用全部 Join 文本替代。原 Outcome/error/所有 cause 原样返回。
5. Detail 只含 revision_id=原 Recovery.RevisionID、restored=原 Restored bool 字符串；原 FailurePhase 非空时附 failure_phase。不补候选/持久旧ID，不输出完整配置/认证/策略。完整恢复 Install/F05/当前限制与部分事实仍在原 Outcome，不拆成候选阶段。
6. 不公开 record，不更改恢复选源、失败 writer、观察或状态 owner。unknown/unavailable 仍空运行ID，不覆盖 confirmed；早期无manifest请求字段仍空。Previous只为此前 err=nil 生产成功原收据，从成功到检查拒绝连续同一独占无Core/config mutation且同boot，不能当跨调用身份。

## 允许路径与必要证明

Worker 只修改：

- internal/node/deploy/apply_matched_bundle.go
- internal/node/deploy/apply_matched_bundle_integration_test.go 的本片必要证据
- 本任务 docs/pm/PM08/workers/n08-f06-restore-stage-1731.md 的实施/取版/验证证据

PM 另维护 docs/pm/PM08/README.md。其他 deploy provider、shared/schema/migrations/go.mod/go.sum、quota/xray/state、Agent/IPC/周期、global/catalog 默认只读；必要扩路给原因、owner、精确路径。无新增业务删除授权、新债或无需求抽象/锁/cache/retry。

复用 ProductionSummary 的真实持久 Controller revision/Bundle→迁移 NodeDB/完整policy/准确CycleUsage8累计raw/F01/官方Xray26.7.28 5ca6f4b/F05。只为本片增加阶段断言和一个必要的后续 restored writer 真错场景：

- 正常成功、真实检查拒绝及尚未检查前错 Recovery=nil，无 restore；已有四阶段及 metadata/Status/运行ID保持。
- 既有候选 applied running writer SQLite 真错后，一次旧源恢复/当前限制 F05完成，restore succeeded，保原应用 cause、整体 failed/restored/旧ID、真实新boot/7报告和当前完整策略/计数/raw/旧原始源。
- 紧接同一真实链增加 restored/failed writer 的 SQLite 拒写：恢复已完成仍 restore succeeded，FailureRecorded=nil，原 application 与 restored-record 两cause均保留，旧 confirmed 行/原始选源不变。
- 复用已有真实 F05 部分失败和/或双 Start 失败，restore failed 精确取第二cause，保原应用与恢复 causes、Recovery的真实失败阶段/部分报告；unknown/unavailable 空运行ID，不混候选或追加执行。
- 最终重开同库核最新完整策略、准确周期/累计/raw、confirmed原wire与F05持久事实；沿已有动作/写数只补本片必要计数，不重跑旧全矩阵。

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

gofmt/diff-check/allowlist/任务本地引用验证。CompiledNode是seeded产物，受控Start非生产systemd/Agent；未设置XRAY_BINARY的SKIP不计官方Core通过。证据足够即delivered并自然final，PM独立fixed验收再收口。

## Reference、取版与文档责任

PM fresh实读 Xray-core 5ca6f4b7d4dc20a881d4330e498892697627ec0c main/run.go73–108，以及1Panel e7ef35740ccd5ea026e091ee15168a2ba35ab923 agent/app/service/nginx.go132–170、nginx_utils.go241–260。路径 /work/xui/reference_projects/Xray-core 与 /work/xui/reference_projects/1panel-20260912。
采用单配置、检查/运行/保存与恢复事实分开、保真实cause；不采用忽略恢复写错、未经确认旧进程、全局锁/cache/热失败restart fallback。Worker自己定向读适用源码，普通技术自主择优，未复制外部业务代码。

冻结前PM完整取得本轮两archive与global初版d248b6ad；Supervisor未合并[#1733](https://github.com/wcyws/xui/pull/1733)纯文档增量源d923f9419c0e75d32ae644c6138b7ec85a17fad8已fetch/read并原样ff同SHA。STATUS工作/HEAD blob 28c42ba1fea7dd9a6056637e373be3770ff8237c、接续894cd360a9aad128319a03d45708c13f16ca140a；原文02e0fe5ac4206af897e13e479ae7318c4811fa92、索引b2dc45412d65fc0fb5847f1e6e7145c9bdc6e800保持。Worker从含此版冻结启动；后续发布版本由PM即时通知，依赖前fetch/read/集成并ack源SHA、本树SHA/blob，PM现场核。

Worker只补本任务后段证据，不改README/global；PM维护领域current/tracking/唯一PR及验收。跨路径catalog的N08-F06 output/responsibility/state_contract/debug_event/test与邻接后继说明交Supervisor；输入/owner/ID/points/原调用边/provider/共享类型保持。真实业务/ownership或未授权删除冲突暂停冲突部分沿原链上报，独立工作继续；派遣、冻结、多轮通信、范围变化和完成按DELIVERY任务决策边界自检。
共享c002/锁、PM17 refs/旧stack/bundle/role-probe、Zcode heads/#1498和早期额度失败不动。PM收口Worker，原PM assigned树最终clean detached main保留给Supervisor，PM不归档自己。

## Worker实施证据

正式 `WORKER-PM08-1731` thread `01a0f51f-58ee-7f92-979b-b33290638eea` / turn `01a0f51f-59be-7f30-813b-a029c3e35be2` 首次核 assigned cwd 为 clean detached `15ae8bb577acaf2f0df7fffae7d8ef5f15b90beb`，任务 blob `095ed8992b192c08f65eedffc0c8995ca2c1c307`。live 与实际 rollout turn_context 均为 gpt-6.1-sol/high、danger-full-access/never；capi 自有 HOME/CODEX_HOME/config-auth 所有权、sudo 与 GitHub 读取通过。fetch 后 #1731/#41 OPEN、直接 #1726 CLOSED、唯一产品分支无 PR；不另建分支、PR 或工作区。

实读 docs/README、完整 USER_REQUIREMENTS/DELIVERY/本 route；CODEX 连接/通信/收口、GITHUB；PM08 README 当前领域合同/本片/直接 #1726；PRODUCT 中心应用/两层限制/清零，ARCHITECTURE 总体/Node owner/单配置生成/依赖方向；两本轮 archive 全文、STATUS 当前协调/主链缺口/保全及 archive 索引本轮入口/维护。正常 CSV 解析完整 N08-F06/F07/N07-F04/N03-F07/F08/N06-F01/F05 与直接边，完整对应 Function 合同及共享 StageResult/ApplyResult。长输出截断均定向补读，不以 blob 代全文。已读真实 Apply/FailureOutcome/Restore/CurrentBundle/SourceRetention/RunningRecord/MatchedInstall/Enforcement/PolicyCommit/Install、同库 Running.Get/Upsert、F01/F05、ProductionSummary 的持久 revision/Bundle producer 和受控 Start harness；实际 Apply caller 仍仅测试。Worker 未使用辅助 agent，未读写管理 Zcode。

Reference 自行核实际 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 main/run.go73–108，1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 nginx.go132–170/nginx_utils.go241–260；采用检查、运行、保存和恢复事实分开及真实 cause，不采用参考中的忽略恢复写错，也不引入额外重启/锁/cache。未复制外部业务代码。

取版已沿原树完成并向 PM 精确回执：README-only 源 `ae0b1ea527c193cff22d2a3e0704377f45e34eb9` 完整读增量并 ff 同 SHA，README 工作/HEAD blob 均 `f768270d7ec1e8e84f71a263ef195264587de7ce`，handled448；global 源 `47be9ffb986d9c903b2c95ee212a9714baaf1f73` / PM 提供 `c209b3949d7b69005c241950716e6b3170ae8f57` 完整读两文件增量并原样 cherry-pick 为 Worker `11a0e5cc31078a84c6b67b1812844a5773d248a2`，handled451。STATUS 工作/HEAD blob 均 `b8fcedce7102563a37c41f60e6d4c6b19e21266c`，接续均 `7f96195962d4920ee27625d5135101fccebc244e`，逐项与源/PM 相同；产品 WIP 未混入文档提交，冻结任务与原文/索引保持。同步不新增测试。

生产只新增20行 restore 投影：同次 Recovery 非 nil 才在原候选阶段之后追加一个 StageRestore；原 Restored 为真则 succeeded/Error空，否则 failed/Error 精确取原 FailureOutcome 顶层 Join 第二项。Detail 原样 revision_id/restored 和非空 failure_phase，输入/source失败的空 Recovery.RevisionID不补旧ID。剔除这20行可逐字还原冻结生产文件；签名、一次执行、原四阶段、全部 provider、原 Outcome/error/cause、metadata/整体 Status/运行ID保持。生产 blob `60a8692e0be215b496ecf9b60add04500b204ecf`，直接 integration blob `9daf9b31b54cddfef1af59ce77b31f40095b347c`。

Go1.27.1/官方 Xray26.7.28 `5ca6f4b` 执行上列唯一 ProductionSummary 命令：最终 **1 PASS、0 FAIL、0 SKIP，9.668s**。首轮新增断言误将 F05 执行顺序与 repo.List 排序比较而 FAIL；改用原执行收据后同一定向测试通过，生产未因此变更。gofmt 使用 `/home/capi/.local/go1.27.1/bin/gofmt`（普通 PATH 无 gofmt）；diff-check、严格三路径 allowlist、冻结合同前缀及本任务本地引用检查 PASS。

证据沿真实持久 Controller revision/BuildMatchedPolicyBundle → 迁移 Node DB/完整七字段策略/准确 CycleUsage8 与累计/raw → F01/官方 Core/F05：正常成功、检查拒绝/未启动及早期缺 Bundle 的 Recovery=nil 均无 restore；原 applied writer SQLite 错后旧源真实恢复/F05完成仍 restore succeeded、整体 failed/restored/旧ID。新增恰一次真实 restored/failed writer SQLite 拒写，同时保原应用 record 与 restored-record 两个 DomainError/SQLite cause、FailureRecorded=nil、四候选阶段及 restore succeeded；候选/恢复各7报告、不同真实 boot、当前 Plan与有效文件保持。精确命令序列只含原候选与一次恢复，total_changes 增量15=一次policy+两次7条F05，成功running写计数仍3，拒写不覆盖 confirmed/旧原始选源。复用原 F05 部分失败：候选与恢复各4条已提交报告、不同boot/总写8、restore failed 精确第二cause与 failure_phase=enforcement；复用双Start真实失败：restore failed 精确第二cause与 failure_phase=install，整体 unavailable/空运行ID，最终 Stop/Start各11（新增场景仅增加各2）。最终重开同库完整策略、准确周期/累计/raw、旧confirmed行/完整原wire和七条F05持久事实保持。

本片无新增业务删除、新债或扩路。CompiledNode仍seeded而非完整compiler，受控Start不证明生产systemd/Agent；record/其他必要阶段、真实consumer/完整ApplyBundle、其他失败身份记录/Agent/IPC及周期由原owner后继。Worker只交付上述三路径及本任务证据，PM独占fixed验收、README/tracking/Issue/唯一PR和生命周期收口。
