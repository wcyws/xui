# N08-F06 #1736 — 公开同次真实 record 尝试

本片让直接 Go caller 从现有 `ApplyMatchedBundle` 取得已发生记录尝试的公共阶段：候选成功记录或拒写、真实 unchanged/restored 失败结果记录或拒写。仅投影原事实，不新增 writer、恢复或状态来源。完整 `RecordDeployment`、其余必要阶段/真实 consumer/`ApplyBundle(path)`、其他失败身份以及 Agent/IPC/周期由原 owner 后继。

## 身份、版本与读取

- PM `PM08-1736`，直属 `SUPERVISOR` thread `01a0f52f-6428-72f2-ab3a-d924f76d8d5e`；PM thread `01a0f536-e98f-7882-8dd4-7ad52eb6ca03`。任务 [#1736](https://github.com/wcyws/xui/issues/1736)，[tracking #41](https://github.com/wcyws/xui/issues/41)，唯一产品分支 `codex/pm08-n08-f06-next-1736`。
- PM 原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` 保留，初 clean HEAD `5d6c59b82b26be828736a1bb175ca92d367ab87c`，产品基线 `6d4779ce0bc3bd062b2c98785670f856d381cb37`。Supervisor 未合并 [#1738](https://github.com/wcyws/xui/pull/1738) 四 global 原样携带；纯文档 `dd287b4fa8e01ffecc824a4202ba6298bada38a4` 已 fetch/read 并原样 ff，同 SHA。新 Worker 从包含新版和本 route 的冻结提交启动，精确 SHA 由创建提示给出。
- 唯一正式 `WORKER-PM08-1736` 直属 PM08-1736，assigned `/work/xui/.worktrees/pm08-n08-f06-record-worker-1736`、clean detached；只返回提交，不另建产品分支/PR。PM 独占管理、独立固定验收、返修/合并与 Worker 收口。
- 消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`；按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)连接、通信及收口。只 report 直接上级持久 inbox，不启动父 turn。Worker 显式 `gpt-6.1-sol/high`、danger-full-access/never，首次 fresh 核 actual turn、capi 自有 HOME/CODEX_HOME/config/auth/sudo、cwd/detached/HEAD 与文档，报告实际取版。不得使用辅助 agent。

沿实际 assigned [docs/README](../../../README.md)唯一链完整读 USER_REQUIREMENTS/DELIVERY，本文件为 Worker route。PM08 README 取当前领域合同、本片、直接 [#1731](n08-f06-restore-stage-1731.md)；完整适用 [PRODUCT](../../../core/PRODUCT.md) 中心保存与节点应用/两层流量与限制/清零，及 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体框架/Node owner/单配置生成/依赖方向。
按正常 CSV 解析 N08-F06/F07/N07-F04/N03-F07/F08/N06-F01/F05 的直接字段与调用边，实读 [Function 合同](../../../catalog/FUNCTION_CONTRACTS.md)对应完整章节及 shared `StageResult/ApplyResult/RuntimeState`。GITHUB/CODEX 按动作取；Worker 不读取、管理或等待 Zcode。
本轮 [接续](../../../archive/2026-10-01_AFTER_RESTORE_CONTINUATION.md)/[原文](../../../archive/2026-10-01_USER_AFTER_RESTORE_TAKEOVER.md)全文；STATUS 仅当前协调/主链缺口/保全，archive/README 仅本轮入口/维护规则。#1731 是直接前片，需要完整读其仍适用合同/证据；#1665/#1701/#1686 只按原记录事实定向定位，不继承旧派遣步骤。每次 exec 总输出6000以内，按实际大小分批，截断定向补读，blob不代全文。

## 实际调用与冻结输入输出

生产链：持久 Controller revision/Bundle → 同次 Node target/原始完整 JSON/七字段策略/准确 CycleUsage/Now → F01 → Install 检查/Stop/唯一有效文件/Start → F05 → 匹配策略提交/原 wire → RunningRecord → FailureOutcome 必要的一次恢复及原失败记录 → ApplyMatchedBundle。现有公共 caller 仍只有测试，catalog 规划边不作生产接线证据。
必读 `apply_matched_bundle.go`、`install_matched_bundle_failure_outcome.go`、RunningRecord/SourceRetention/PolicyCommit/Enforcement/MatchedInstall/Install、Restore/CurrentBundle，同库 Running.Get/Upsert 与 F01/F05 原 cause/部分事实；直接 `ProductionSummary`、其真实 revision/Bundle producer 和受控 Start harness。

签名及返回保持 `ApplyMatchedBundle(ctx, MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult,error)`，输出为原 `Apply bundle.ApplyResult`、原 `Outcome` 与原 error；仅原 `err=nil` 为整体 succeeded。
同一已迁移 Node DB 的 Running/CurrentPolicy/PolicyStore/Reports/Counter/StateDBPath、同次不可变 Bundle、实际 Node/Core/API/Now 与 caller 独占窗口保持。Previous 仅此前 err=nil 生产成功 RunningRecord 原样收据，从成功到检查拒绝连续同一独占无 Core/config mutation、同 boot；不扩大成跨调用身份。

原四候选阶段和 restore 的触发、Detail/Error/Status 保持。本片只新增 `bundle.StageRecord`，按原实际尝试顺序插入；单次结果可以有两个同名 record，分别表示两个真实 Upsert 尝试，不能合成一次或吞掉其中失败。

1. **候选记录**：仅原 `RunningRecord.Recorded != nil` 或 `RunningRecord.FailurePhase == "record"` 才有一个 record，位于候选 apply-policy 后、任何 restore 前。Recorded 非 nil 为 succeeded/Error空；否则 failed，Error 精确为原 application error；原顶层 Join 存在时只取第一项 `.Error()`，不递归剥包装。前段 source/policy/F05/install/input 失败不造候选 record。
2. 候选 Detail 恰四字段：`revision_id`=本次已校验 manifest.RevisionID、`running_revision_id`=该次尝试写入的同一 manifest.RevisionID、`runtime_state`=`applied`、`recorded`=原 Recorded 是否非 nil 的 bool 字符串。这是尝试写入的值；拒写后不能拿该 Detail 推断最终运行 ID/身份。
3. **失败结果记录**：原 Outcome.RuntimeState 为 `unchanged` 或 `restored` 才在原 restore 后（若存在）追加一个 record。真实 provider 在设置这两个状态后立即调用一次 Running.Upsert，失败也保该状态；其他 unknown/unavailable/读取错/缺证/恢复错不生成失败记录阶段。
4. 原 `FailureRecorded != nil` 为该 record succeeded/Error空，即持久保存了失败结果；整体仍 failed。否则该 record failed，Error 精确为原 FailureOutcome 顶层 Join 第二项的完整 `.Error()`，分别为 unchanged-record/restored-record writer cause；第一 application cause 和可发生的其他原 cause 继续原样返回。不得解析字符串找 phase 或递归剥包装、用总 Join 代替写入 cause。
5. 失败记录 Detail 恰四字段：`revision_id`=原本次 manifest.RevisionID、`running_revision_id`=原 Outcome.RunningRevisionID、`runtime_state`=原 unchanged/restored、`recorded`=FailureRecorded 是否非 nil 的 bool 字符串。两种真实写入的本次/旧 running/Core 元数据保留，不额外读 DB/旧行补 ID，不复制配置、认证或策略 payload。
6. 原一次 FailureOutcome、至多原一次恢复、所有 provider/记录次数/Outcome/error/cause/metadata/整体 Status 与运行 ID 保持。unknown/unavailable 仍空 ID、不覆盖 confirmed 单例；当前完整七字段策略、准确 CycleUsage、累计量/raw、F05 与旧原始恢复选源保持。record succeeded 只证持久事实；恢复后 record 拒写不反写 restore succeeded，候选 record 拒写不反写已完成候选阶段。

## 允许路径与最小真实证明

Worker 只写：

- `internal/node/deploy/apply_matched_bundle.go` 的上述最薄投影；
- `internal/node/deploy/apply_matched_bundle_integration_test.go` 的直接必要断言；
- 本任务 `docs/pm/PM08/workers/n08-f06-record-stage-1736.md` 后段实施/取版/验证证据。

PM 另维护 PM08 README/current/领域索引及 #1736/#41/唯一 PR。其他 deploy provider、shared/API/Agent/IPC/周期、quota/xray/state、migrations/go.mod/go.sum、其他 PM/global/catalog 默认只读。无新增业务删除授权或新债；普通细节按 Reference 自主择优，必要扩路/冲突/删除说明作用、原因、影响沿 Worker→PM→Supervisor，独立工作继续。

复用已有 `TestApplyMatchedBundleProductionSummary` 的真实持久 CreateRevision/BuildMatchedPolicyBundle → NodeDB/完整 policy/准确 CycleUsage8 及累计/raw → F01/官方 Xray26.7.28/F05，仅补 record 断言。已有写入真错场景足够，不新开全矩阵或追加执行：

- 正常成功：四候选阶段后一个 succeeded/applied record；真实 checker 未启动、缺 Previous 的拒绝、早期无 manifest：无 record。
- 原同成功收据/同 boot unchanged：check failed 后一个 succeeded/unchanged record，整体 failed；已有 SQLite 拒写变 failed/recorded=false，Error 精确第二 cause，原拒绝/观察身份/写数保持。
- 原候选 F05 部分失败或双 Start 失败：无候选/失败记录阶段，原 restore/部分报告/cause 与 unknown/unavailable 空 ID 保持。
- 原 policy 拒写后真实恢复：无候选 record，restore succeeded 后一个 succeeded/restored record，仍保 policy cause。
- 原 applied writer 拒写后恢复：候选 failed record → 原 restore succeeded → 失败结果 succeeded record，保 application cause及原三次成功 running UPDATE 计数。
- 原 applied 与 restored writer 双拒写：同序两个 failed record，中间 restore 仍 succeeded；各 Error 精确第一/第二 DomainError/SQLite cause，FailureRecorded=nil、原两次7条 F05/不同 boot/当前 Plan/有效文件/total_changes增量15保持。
- 已有阶段断言随新增 record 调整索引/数量，仍验证原五阶段内容及相对顺序；新增断言明确实际 record 个数、位置、Detail、Status/Error，不放松旧事实。最后按已有重开核完整七字段策略、周期/累计/raw、confirmed原 wire/F05；原动作/写数不变。

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

gofmt/diff-check、严格三路径及任务本地引用核对。CompiledNode 是 seeded 产物，受控 Start 非生产 systemd/Agent；未设官方 binary 的 skip 不计通过。必要证明满足即 delivered 并自然 final，由 PM 独立 exact-head 验收后收口，不跨 Role 重跑旧矩阵。

## Reference、取版与收口责任

PM 冻结前已实读 `/work/xui/reference_projects/Xray-core` commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c` main/run.go73–108、1Panel commit `e7ef35740ccd5ea026e091ee15168a2ba35ab923` agent/app/service/nginx.go132–170/nginx_utils.go241–260。Worker 实读同起点并按实际技术问题补查；1Panel 仅 `git -c safe.directory=/work/xui/reference_projects/1panel-20260912` 局部读取，不改全局配置。
采用单配置、检查/运行/保存/恢复事实分开及原 cause；不采用忽略恢复写错、未经确认旧进程、热失败额外 restart 或锁/cache/retry/fallback，不复制外部业务代码。

初版四 global 的工作/HEAD/start blob 与新版源/实际集成/blob 在 `/work/xui/.local/pm08-next-1736/fresh-start.json`、`global-launch-sync.json`。Worker 初次实取新版，后续文档通知先 fetch/read/集成并回执源 SHA、实际 SHA/工作与 HEAD blob，PM 核原树；已完成后不为取版唤醒。
跨路径建议：仅 N08-F06 output/responsibility/state_contract/debug_event/test 及对应 MD 邻接说明补实际 record 语义/后继边界，交 Supervisor。N08-F07/provider/shared/API/owner/ID/points/输入/调用边不变，不冒称完整 RecordDeployment。派遣、范围变化、多轮通信及收口按 DELIVERY 的职责/framework/spec 与最短需求自检，必要更正原位落实本任务和 README。
Worker delivered 包带精确 commit/tree/三路径 blob、原实际配置/取版、上述定向验证与未完成边界；PM 独占独立验收/唯一产品 PR 合并、Worker accepted/自然 completed/error=null/final 后精确归档与干净树回收。原 PM native 树最终 clean detached origin/main 保留给后继；共享根/.local/c002锁、PM17六 refs/旧 stack-bundle/role-probe、四 Zcode heads/#1498及额度失败保持。PM 不归档自己。

## Worker 实施证据

待正式 Worker 在此追加实际结果；以上冻结合同不由 Worker 改写。

正式 `WORKER-PM08-1736` thread `01a0f543-38c7-7f52-80b5-4923e44994f4` / 首 turn `01a0f543-39a7-7322-adf9-a3a59f3fa9bd` 首次核 assigned cwd 为 clean detached `f6f885049e4eafd3d3d8a4ce40c289e8e6dcb3b4`，task blob `d7a6f365c0cc91828b6d089193ee747c885f268f`。消息箱 live 和本人实际 rollout turn_context 均为 gpt-6.1-sol/high、danger-full-access/never；capi 自有 HOME=/home/capi、CODEX_HOME=/home/capi/.codex，config.toml/auth.json uid=1002 可读、sudo通过，未改 provider/daemon。fetch 后 #1736/#41 OPEN、直接 #1731 CLOSED、唯一产品分支无重复 PR。首次 implementing 回执已持久报告给唯一 PM；未使用辅助 agent。

实读 actual docs/README、完整 USER_REQUIREMENTS/DELIVERY/本 route；CODEX连接/通信/收口和GITHUB；PM08 README当前领域合同/本片/直接#1731及#1731任务全文；PRODUCT中心应用/两层限制/清零、ARCHITECTURE总体/Node owner/单配置生成/依赖。两本轮archive全文、STATUS当前协调/主链缺口/保全、archive索引本轮入口/维护按范围读取；长输出截断已定向补读。正常CSV解析完整N08-F06/F07/N07-F04/N03-F07/F08/N06-F01/F05及直接边，完整对应Function章节和shared StageResult/ApplyResult/RuntimeState已核。实读Apply/FailureOutcome/RunningRecord/SourceRetention/PolicyCommit/Enforcement/MatchedInstall/Install/Restore/CurrentBundle、Running.Get/Upsert、F01/F05原cause与部分报告，ProductionSummary及其持久CreateRevision/BuildMatchedPolicyBundle producer、受控Start harness。真实ApplyMatchedBundle caller仍仅测试；未读管理或等待Zcode。

Reference本人核并实读Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` main/run.go73–108和1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` nginx.go132–170/nginx_utils.go241–260；对应manifest定位已核。仅局部safe.directory读取1Panel，未改全局配置。采用单配置及检查/运行/保存/恢复各段事实分开、保完整cause；不采用忽略恢复写错或额外restart/锁/cache/retry，未复制外部业务代码。

初次四global按指定范围实读，源 `dd287b4fa8e01ffecc824a4202ba6298bada38a4` 已含于冻结HEAD；工作/HEAD/源逐项相同：STATUS `084670480c4130e8a19e6f03d545964875da2d82`、archive索引 `683285e41770d379f2f742982546637b0e793fd3`、接续 `f38fe231d54733a0123d3dea87450b387e33e56d`、原文 `166367fb51d89a309df3346779849c329abfed3b`，已报PM核版。README-only源 `32631c1884f559d334dda0a5c599d5bf87e663b0` 完整读增量后原树ff同SHA，工作/HEAD README blob `49b3b34957b0930be4903c598311433d5e19128f`，handled459。后续两global源 `969673408db2c9a2573f6e406d6e3abfc0fecc31` / PM提供 `7b73742980ddbbcb2b6be85c24f15c797c77f499` 完整读增量后原树cherry-pick实际 `77ac1d253268c0a618eb8c26558a384b4167cccc`，handled461；STATUS工作/HEAD `9193863e554a09cd32cb194e859d91939c3b1dc8`、接续工作/HEAD `2cd08a6efc3ba56904150715cea209088a4064d8` 与源相同。产品WIP保持，同步未改变合同或增加测试。

生产仅新增41行record投影：候选Recorded非nil或原FailurePhase=record，在四候选后/restore前追加一个record；unchanged/restored在原restore后（若存在）追加一个失败结果record。两指针非nil分别决定该次持久succeeded，否则failed，Error分别为完整原application/顶层Join第一项及失败writer第二项，不解析字符串或递归剥包装。Detail恰四字段revision_id/running_revision_id/runtime_state/recorded，候选拒写仍描述尝试写入本次ID/applied，最终ID仍原Outcome。双拒写保持两个record，中间restore仍succeeded。剔除两个新增块可逐字还原冻结生产文件；签名、原一次FailureOutcome、四候选/restore、所有provider/写入/恢复、Outcome/error全部cause、metadata/整体Status/运行ID保持。

仅给原ProductionSummary场景补record数量/位置/四字段/Status/Error断言，并调整旧阶段数量及restore索引；原动作、SQLite触发器、命令序列、写数和重开检查保持。Go1.27.1/官方Xray26.7.28 `5ca6f4b` 按上列唯一命令取得 **1 PASS、0 FAIL、0 SKIP，9.683s**。首次调用工具编排只返回output、未保留session ID，进程自然结束但未取得最终输出；再次运行同一定向命令取得上述完整终态，未增加场景或扩大矩阵。

正常成功四候选后一个succeeded/applied record；checker未启动/缺Previous检查拒绝/早期无manifest、原F05部分失败及双Start失败均无record。unchanged有一个succeeded记录，SQLite拒写变failed/recorded=false且Error完整第二cause，整体仍failed/旧ID；policy拒写后restore成功再一个succeeded/restored记录且原policy cause保持。applied writer拒写后候选failed record→restore succeeded→失败结果succeeded record；双writer拒写各保第一/第二DomainError/SQLite cause、FailureRecorded=nil、两个failed record及真实恢复。原7+7 F05/不同boot/当前Plan/有效文件、total_changes增量15、成功running UPDATE计数仍3；F05部分失败原4+4报告/增量8，双Start后Stop/Start仍各11。重开同库完整七字段policy、准确CycleUsage8/累计raw、confirmed旧完整wire/F05保持，unknown/unavailable空ID且不覆盖恢复选源。

gofmt、diff-check、严格三路径allowlist、冻结任务前缀和本任务本地引用核对PASS。完成按职责/framework/spec与最短路径自查：无新writer/业务删除/债/扩路/状态来源，记录成功只证持久事实，Previous仍原样此前err=nil成功收据/连续独占无mutation同boot。CompiledNode为seeded产物、受控Start非生产systemd/Agent；完整RecordDeployment/其余必要阶段/真实consumer/ApplyBundle(path)、其他失败身份和Agent/IPC/周期由原owner后继。catalog仅N08-F06 output/responsibility/state_contract/debug_event/test及MD邻接record语义建议交PM转owner；Worker只返回三路径提交和持久delivered，由PM独占fixed验收、README/tracking/唯一PR及生命周期收口。
