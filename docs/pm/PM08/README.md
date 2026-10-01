# PM08 — Node Core Runtime & Deployment Apply

- 建议波次：Wave 2
- 范围规模：29 个 Function ID / 97 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现节点Core进程、单运行配置状态、Bundle检查/应用与deployment IPC。

## 边界

**负责：**
- `internal/node/xray`
- `internal/node/slots`
- `internal/node/deploy`
- `internal/node/ipc/deployment`
- `internal/node/state/slots`
- `migrations/node/slots`

**不负责：**
- Controller 侧部署编排
- 业务 Draft 编辑
- 流量配额策略
- `internal/contracts/bundle` 的落盘或维护

## 输入与交付

**主要输入：**
- PM01 node platform/state core
- PM05 IR types
- PM06 compiler output contract
- PM07 落盘的最小 Bundle `manifest/apply-result` contract

**主要交付：**
- 实现节点Core进程、单运行配置状态、Bundle检查/应用与deployment IPC。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **运行配置状态** — N03-F07, N03-F08
2. **Xray 进程控制** — N04-F01, N04-F02, N04-F03, N04-F04, N04-F05, N04-F06, N04-F07, N04-F08, N04-F09, N04-F10, N04-F11
3. **单配置应用生命周期** — N07-F01, N07-F02, N07-F03, N07-F04, N07-F07, N07-F08
4. **Bundle Apply 与恢复** — N08-F01, N08-F02, N08-F03, N08-F04, N08-F05, N08-F06, N08-F07, N08-F08
5. **Deployment IPC handlers** — N02-F09, N02-F10

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| N02 | 2 | N02-F09, N02-F10 |
| N03 | 2 | N03-F07, N03-F08 |
| N04 | 11 | N04-F01, N04-F02, N04-F03, N04-F04, N04-F05, N04-F06, N04-F07, N04-F08, N04-F09, N04-F10, N04-F11 |
| N07 | 6 | N07-F01, N07-F02, N07-F03, N07-F04, N07-F07, N07-F08 |
| N08 | 8 | N08-F01, N08-F02, N08-F03, N08-F04, N08-F05, N08-F06, N08-F07, N08-F08 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM01 node platform/state core
- PM05 IR types
- PM06 compiler output contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## 分阶段依赖说明

- 运行配置状态、Core process wrapper和基础应用状态可以在 PM01 的 Node core 完成后开始。
- PM08 是共享 Bundle contract 的评审方和消费者；在 N08 Bundle Apply 开始前评审 PM07 提供的最小 contract，但不在自己的路径复制或另建 Bundle 类型。
- PM07 Bundle v2 与 N08-F02 直接迁移已由 PR #1172 交付，不再等待最小 Bundle contract。N08-F06 已复用 N07-F04 有效安装并接通同次 F05/策略/来源/成功运行记录的内部链；#1679 接通内部失败恢复选择，#1686 接通真实恢复后的失败单例，#1693 接通恢复错误后零 MainPID 的即时不可用观察，#1706 接通直接 Go caller 的公共汇总与原 Outcome/error，#1711/#1716/#1721/#1726/#1731 已公开同次四候选阶段及 restore。#1736 已在固定版本公开原记录尝试的公共 record 投影，见唯一 [PR #1739](https://github.com/wcyws/xui/pull/1739)。完整 Apply 的运行身份判定、其他失败分支/记录、其余必要阶段及实际 consumer、生产 Agent/IPC 和周期调用仍后继；叶子完成不表示编排完成。

## Reference 提示

既有 [Xboard流量/用户同步](../../core/REFERENCE_2026-09-12_XBOARD.md) 与 [1Panel配置应用](../../core/REFERENCE_2026-09-12_1PANEL.md) 提供固定commit、文件与采用/拒绝理由；按具体接口问题精读，不照搬商业模型或通信拓扑。

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Xray 进程/Stats/API | `XTLS/Xray-core` | 配置测试、运行和统计 |
| Node 安装布局 | `XTLS/Xray-install` | service和目录；不采用旧双Slot管理 |

实现细节按 [参考项目与提问顺序](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)先实际阅读适用源码、模板与调用流程，结合 XUI 择优并记录 commit、文件及采用/不采用原因；本地副本放在 `reference_projects/<owner>__<repository>/`。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- [#1761 当前冻结](workers/n08-f06-evaluate-failure-1761.md)：只将检查前 `Matched.FailurePhase=evaluate` 接原 unchanged gate 与零 manifest 例外。收到的合法七字段策略由原 F01/生产 CounterRepo 精确 node scope 评估，失败尚未执行 checker/Core；原生产成功 Previous、成功到本次失败连续独占无 Core/config mutation、同库/confirmed/Core/API/同 boot 全部成立才 unchanged/旧 ID、空 requested 一次原 writer。原错误链/观察与 writer cause、零 manifest/公共请求、validate succeeded/唯一 record/整体 failed 保持。产品只两个条件，实际 Apply caller仍仅测试；完整合同、允许路径及同库真实 closed-reader 最小证明见任务。
- [#1756 已固定验收](workers/n08-f06-policy-failure-1756.md)：仅收到的匹配策略解码/ValidateFull 拒绝（Matched.FailurePhase=policy）接原 unchanged 准入及零 manifest 比较豁免。原成功 Previous/连续同一独占窗口无 Core-config mutation/同库/confirmed/Core/API/同 boot全部成立才报告 unchanged/旧 ID并一次原失败 Upsert；空 manifest、请求三字段/requested保持，原策略 cause及 writer第二 cause完整保留。现有 validate仍 succeeded，唯一实际 record如实投影，整体 failed；签名/public wrapper和安装后策略提交失败恢复链保持。两条件产品及独立验收已交，唯一Worker已accepted/自然final/精确archive与clean树回收；产品merge与分支终态由本节及tracking精确证据定位。
- [#1751 已固定验收](workers/n08-f06-target-failure-1751.md)：仅 target 校验失败在原成功 RunningRecord收据/连续独占无Core或config mutation/同库/当前confirmed/同boot全部成立时，复用原unchanged观察与一次失败Upsert。原零manifest与公共Node/请求/Core身份、requested空保持；整体failed，validate只投影原application分支，record只投影原失败写入事实/第二cause。read/其他早期拒绝/候选四阶段/restore/双record保持，actual ApplyMatchedBundle caller仍仅测试；精确签名、输入输出、gate、路径及最小证明见唯一任务。
- [#1741 已固定验收](workers/n08-f06-validate-stage-1741.md)：仅给既有 ApplyMatchedBundle 的同次目标校验增加首个 validate 阶段；原 matched 的 target 为 failed，input/policy/evaluate/install 或 retained manifest 为 succeeded，read/外层未调用不造阶段。Detail 只取 retained revision_id，早期可空；不重读或借旧身份。原四候选/record/restore 的内容和相对顺序、一次 FailureOutcome/至多一次恢复、原 Outcome/error/全部 causes、metadata/整体状态和持久边界保持。校验成功只证该阶段，actual caller 仍仅测试；精确签名/条件/错误与最小证明见唯一任务。
- [#1736 已固定验收](workers/n08-f06-record-stage-1736.md)：现有 ApplyMatchedBundle 仅投影原真实 record 尝试；候选 Recorded 非 nil 或 FailurePhase=record 才在候选阶段后、restore 前有一个 record。unchanged/restored 的原失败结果 Upsert 在 restore 后（若存在）有一个 record。原指针非 nil 才是该次持久成功，拒写分别保原 application/顶层 Join 第一项与 unchanged-record/restored-record 的第二项完整 cause。可有两个同名 record 表示实际两次尝试，按原顺序保事实，不新增执行/写入/恢复/状态来源；完整输入输出及 Detail 只在唯一任务。整体 Status/运行 ID、四候选与 restore、Previous 连续独占同 boot、unknown/unavailable 空 ID及 confirmed恢复选源保持。record 成功只证持久事实，其余 consumer/完整 Apply/其他失败身份/Agent/IPC/周期仍后继。
- [#1731 已固定验收](workers/n08-f06-restore-stage-1731.md)：ApplyMatchedBundle 原一次 FailureOutcome/四候选阶段保持，仅在原 Recovery 非 nil 时公开一个 restore。Restored 才 succeeded；失败 Error 为原顶层 Join 第二项恢复 cause，Detail 仅原 recovery revision_id/restored 与非空 failure_phase。后续失败记录写错不反写恢复成功，nil 不造阶段；完整恢复部分事实仍在 Outcome。无新增执行/观察/状态来源，原记录点的公共投影已由#1736交付；完整 RecordDeployment/其他必要阶段、真实 consumer/ApplyBundle/Agent/IPC及其他失败身份记录仍由 PM08后继。
- [#1726 已固定验收](workers/n08-f06-apply-policy-stage-1726.md)：ApplyMatchedBundle 原一次 FailureOutcome 和三个公共阶段保持，仅在候选同次 PolicyCommit.Policy.Applied 为真或该层 FailurePhase=policy 时追加 apply-policy。Applied 才 succeeded，真实提交失败为 failed/原 application 分支；Detail 只含原 manifest revision_id/applied。前段失败不造提交阶段，后续 source/record/恢复错不反写，恢复不混候选；原 Outcome/error/全部 causes、metadata/整体状态和持久语义保持。策略保存不表示整体成功或候选最终仍运行；其余阶段/真实 consumer/Agent/IPC 仍后继。
- [#1721 已固定验收](workers/n08-f06-reconcile-limits-stage-1721.md)：ApplyMatchedBundle 仅追加同次候选 F05 的 reconcile-limits；原 Report.RevisionID 非空才公开，Complete 才 succeeded，失败 Error 只取原 application 分支/顶层 Join 第一项。Detail 为原 revision_id/complete/action_count/recorded_count，CoreBootID 非空才带 core_boot_id；原 Outcome/error/所有 cause 及两个阶段保持，后续写入或恢复错不反写，恢复 F05 不混候选。完整其余阶段/真实 consumer/Agent/IPC 仍后继。
- 消费 PM07唯一 Bundle合同：目标 Node、本次配置标识、Core元数据/配置及独立策略。PM08维护节点唯一运行配置、检查、应用、真实结果和必要失败恢复。
- [#1716 已固定验收](workers/n08-f06-apply-config-stage-1716.md)：现有 ApplyMatchedBundle 在本次候选真实检查通过后，只追加同次 Stop/唯一文件替换/Start 的一个 apply-config。安装失败沿原 Matched.FailurePhase，Error 只取本次 application 原错误分支（现有 Join 第一项）；Detail 为原 Install.RevisionID/ConfigReplaced 的 revision_id/config_replaced，真实正 PID 才有 rebuilt_pid，快照不证明候选仍运行。后续 F05/policy/source/record/恢复错误不反写该阶段，恢复不混成候选；原 check-config、一次 FailureOutcome、Outcome/error/所有 Join causes 与 metadata/整体状态保持。未检查或检查失败不生成 apply-config；完整 Stages/实际 consumer 和 Agent/IPC 仍后继。
- [#1711 已固定验收](workers/n08-f06-check-stage-1711.md)：保持 ApplyMatchedBundle 签名与一次执行，在共享 Apply.Stages 中仅公开同次真实 check-config。Check.RevisionID 空即未调用 checker，不造 check-config；#1741 在真实校验调用时另投影 validate，无其他实际阶段才 Stages=nil；实际进程未启动/非零退出为 failed，Error取原 typed TestConfigError.Error；Started 且 exit0 才 succeeded，后续错误不改写检查事实。Detail仅原样 revision_id / started，Started 时才有真实 exit_code。原 Outcome/error/Join、当前策略计数、旧 confirmed 恢复选源与 Previous 连续独占窗口保持。其他必要阶段及实际 consumer、完整 Agent/IPC与其他失败链由后继 PM08 继续。
- [#1706 已固定验收](workers/n08-f06-apply-result-1706.md)：新增 deploy 薄服务 `ApplyMatchedBundle(ctx, MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)`，一次实际执行既有 FailureOutcome，向直接 Go caller 同时返回现有 `bundle.ApplyResult` 汇总、原 Outcome 和原 error。仅无错为 succeeded；所有失败沿真实 RuntimeState/运行 ID，unknown/unavailable 不用持久旧行猜填。公共 Stages 不造全阶段状态，真实阶段/部分事实由 Outcome 与 cause 保留；无额外写入、观察或恢复。unknown/unavailable 单例覆盖会清空恢复选源 running ID，本片保持旧确认行与原始源。完整逐阶段 wire/ApplyBundle/Agent/IPC及其他必要失败记录仍后继。
- [#1701 检查拒绝后的真实 unchanged](workers/n08-f06-confirmed-unchanged-1701.md) 已在固定头 `d64512ea` [独立验收](https://github.com/wcyws/xui/pull/1704#issuecomment-5910096106)：现有 `MatchedBundleFailureOutcomeInput` 新增可选 `Previous *MatchedBundleRunningRecordResult`，仅接此前真实成功链的原样结果；caller 从该成功动作到本次检查拒绝持续持同一独占应用窗口、无其他 Core/config mutation。只有实际候选非零退出、成功 record/manifest/Install/F05 与当前 running/Node/Core/API配对，并由 production N04-F10 核同 PID:starttime boot，才给 `unchanged`/旧 ID并一次保存本次 requested 的 `unchanged/failed`。缺证或 boot变化仍 unknown；Get/boot读取错保 `unchanged-observe` 与原拒绝两 cause，写错保已观察 unchanged/旧 ID但指针nil及 `unchanged-record` 两 cause。有效文件、当前完整策略、准确计数/累计/raw、旧源和F05报告保持，原恢复/不可用观察代码保持。外层 Apply/Agent/IPC caller和其他失败分支仍后继。
- [#1693 真实服务不可用观察](workers/n08-f06-unavailable-observation-1693.md) 已在固定产品头 `bd0cf341` [独立验收](https://github.com/wcyws/xui/pull/1698#issuecomment-5883204857)：现有 N08-F06 内部失败入口只在一次真实恢复返回错误后读固定 `xray.service` N04-F05 状态；零 MainPID 返回即时 `unavailable`/空运行 ID，正 PID 或读取错误保 `unknown`，读取错将 `phase=observe` cause 与原应用、恢复两 cause 一同返回。旧行/源/PID 不证明旧 revision 仍运行；不写 N08-F07 不可用失败单例，保留恢复选源所需旧确认行。完整 Apply/Agent、其他运行身份与失败分支仍后继。
- 唯一正式 `WORKER-PM08-1693` 从干净 detached 冻结 `fbbcc22c` 在 `/work/xui/.worktrees/pm08-n08-f06-unavailable-worker-1693` 启动，原生 thread `01a0e9d7-31ae-73d3-876d-968049c529d3` / 首 turn `01a0e9d7-3263-7dc1-817e-6d310c2f01b2`，实际 `gpt-6-sol/high`、danger-full-access/never。首 turn 因额度 403 中断，原树 WIP 保留；同一 thread 的续跑 turn `01a0eb3f-57cf-7481-be64-a9687f36cce3` 自然 `completed/error=null/final_answer`。Worker 最终 `d452fa95` 与 PM 固定 `bd0cf341` 各自 tree 均 `7f5d896c`、三产品/任务 blob 相同，delivery #392 已由 PM 独立验收并 accepted。精确归档与树终态在 [tracking #41](https://github.com/wcyws/xui/issues/41) 续记。
- `N08-F06 ApplyBundle(path)`是规划中的 Apply 主入口，尚未实现；应串联校验、候选配置检查、应用、限制确认与结果记录；`N08-F05 CheckBundleConfig`不单独提交运行状态。
- [#1679 已交片](workers/n08-f06-failure-outcome-1679.md)在 `internal/node/deploy` 新增 N08-F06 内部 `InstallMatchedBundleWithFailureOutcome`：一次消费现有成功运行记录链，候选检查已经成功、后续可能改变 Core 时才调用现有 `RestoreConfirmedConfig` 一次；保原阶段/原因与恢复部分事实，真实恢复无错才报告旧 revision `restored`。前段既有成功链会提交本次匹配策略，后续记录失败时恢复使用并保留这份最新策略；本片不额外写入或回退策略，也不清零/回退 Counter 和 raw baseline。#1679 当时缺真实观察而保 `unknown`，不凭旧行/PID补造运行身份；#1686 已接恢复成功后的 restored/failed 单例，#1693 已接恢复错误后零 MainPID 的即时不可用观察，其余失败记录与完整身份判断仍后继。
- [#1686 已验收片](workers/n08-f06-restored-failure-record-1686.md)只为上述真实 restored 结果接一次现有单例失败运行记录：旧源真实重装及当前限制 F05 无错后保存 requested=本次、running=旧 ID、restored/failed 与旧 Core 元数据；成功才返回 FailureRecorded，原应用错误仍返回，记录写错另保 cause 和恢复事实。N04-F05 快照没有加载的 revision 身份；#1693 仅在恢复错误且零 MainPID 时给即时不可用观察，完整身份判断、其他失败记录和公开 Apply 仍后继。本片已在固定 head ca38d259 独立验收；不表示完整 Apply/Agent ready。
- 检查通过前不提交有效配置或策略；允许短暂断流。应用失败准确区分仍运行旧配置、已恢复旧配置与不可用，返回实际运行标识；不能把文件写入或命令接受当作成功。
- 配置应用、重启与恢复后重新施加 PM10已知限制，确认后再成功；禁止Push恢复已被额度停用的用户。Traffic策略、累计用量和raw baseline不由PM08重置。
- PM07拥有共享 Bundle类型，PM10拥有策略/账本，PM09读取运行结果；PM08不复制这三者的状态owner。slots 路径保留现有 ownership，承载单运行状态，不保留 A/B 产品流程。
- PM10 [#1494 完整匹配策略](../PM10/workers/c23-f09-matched-policy.md) 已交七字段 `TrafficPolicyDocument`（原 mode/三映射 + `node_quota_bytes/client_eligibilities/inbound_memberships`）经现有 Bundle/Inspect/Extract→`ApplyPolicyDocument` strict decode/`Validate()`→PM10 同一 singleton store。`Validate()` 严格接受原四字段或完整七字段；旧四字段 Bundle 的显式 Apply/store 与采集读取保持可用，`Applied=true` 仍只表示保存。新 `CurrentTrafficPolicy` 用 `ValidateFull()` 拒绝缺 A/B/成员的旧行，不能补默认资格或 A=0。此直接消费子片已在 [PR #1497](https://github.com/wcyws/xui/pull/1497) 固定 head `ff8354cc` 通过 PM10 真实 Bundle→Node 单例重开、旧四字段显式写入及失败保旧策略/counters 验收；PM08 生产 `apply_policy.go` 未改。
- PM10 [N06-F01 #1523](https://github.com/wcyws/xui/pull/1523) 已交可调用 `EvaluateAllPolicies`；Plan 保留 final tag/统计身份和决定，不含 VLESS UUID/Flow，也不是已执行回报。N04-F07 必须由 caller 显式给实际配置的入站 tag、UUID、Core 统计身份和 Flow；[N06-F07 #1533](https://github.com/wcyws/xui/pull/1533) 已消费 N04-F07。[N06-F05 #1601](https://github.com/wcyws/xui/pull/1601) 也已交可调用执行；[#1644](workers/n08-f06-bundle-enforcement-1644.md) 已提供 N08-F06 生产内部 caller，在同次 Bundle 安装成功后向 F05 交原始/有效配置、Plan、实际 Core/RebuiltStatus 与 API。匹配策略提交已由 #1651 接通，原始来源保留已由 #1658 接通；#1665 已接通同次成功运行记录；#1672 已交可调用旧配置恢复及当前限制重施加；#1679 已接内部失败恢复选择；#1686 已接真实恢复后的失败单例记录；#1693 已交恢复错后零 MainPID 的即时 unavailable；#1701 已交真实成功收据/同 boot 下检查拒绝的 unchanged/failed。其他失败身份/持久记录、完整公开 Apply及生产 Agent/日常 Core/maps 配对仍后继。
- 已交 N04-F09 `NewRuntimeStatusProvider().ReplaceHysteriaUsers(ctx, ConfiguredCore{Binary, ConfigPath}, filteredConfig)`：caller 交同次真实配置生成的完整 Xray JSON，其中所有 Hysteria 入站的完整 `settings.clients` 已按限制过滤，Auth/Email 不从 F01 Plan/maps 推导；provider 在同目录候选复用一次 TestConfig、替换唯一有效文件、至多一次 RestartActive，成功须取得正 PID。结果只返回 `ConfigReplaced` 与 `RuntimeStatus`；失败保原 cause 和阶段，检查拒绝保旧文件、零重启。未请求配置由 caller 保持，provider 不过滤/评估/写策略；重建后 F05 重施加全部当前限制才可业务 ready。精确合同见[任务说明](workers/n04-f09-replace-hysteria-users.md)。
- 已交 [#1575](https://github.com/wcyws/xui/issues/1575) 的 PM08 `NewUserProvider(endpoint).RemoveInbound(ctx, actualTag) error`：使用显式 Core API endpoint/context/实际 tag 对 pinned 官方 `HandlerService.RemoveInbound` 发一次 RPC，保留真实 cause。PM10 [#1572](https://github.com/wcyws/xui/issues/1572) 已消费并完成稳定入站目标选择与同次配置映射；这只移除当前 handler，不修改文件、重启/停止 Core、写策略/账本/运行状态或完成恢复。精确证据见[任务说明](workers/n06-f09-remove-inbound-provider.md)。
- 已交 [#1594 N08-F06 必要来源子片](workers/n08-f06-current-bundle-source.md) 保留收到的同一 Bundle v2 原始 wire，按生产 `RunningConfigState.RunningRevisionID` 重开读取完整未过滤 `CoreConfig` 与实际 Core binary/config 绑定。源文件是不可变接收工件，持久 running state 才选择当前版本；N08-F08 后继清理不得删除当前源。读取不确认 Core 运行，不推进 applied/ready；同次生产来源保留已由 #1658 接通，#1665 已接通成功 running writer；#1672 已在恢复入口真实消费读取，#1679 已接内部失败恢复选择；#1686 已接真实恢复后的失败单例记录；完整观察与 Apply 仍后继。
- 已交 [#1607 N07-F04 有效配置准备子片](workers/n07-f04-effective-core-config.md) 的 `xrayconfig.PrepareEffectiveConfig(original []byte, plan quota.EnforcementPlan) ([]byte, error)`：同次未过滤完整 Xray JSON + 真实 F01 Plan → 双协议按当前 Node A/入站/成员决定过滤的纯候选 JSON。`quota.EnforcementPlan` 不含认证；允许用户原对象、其他配置和原始来源保持，空 `settings.clients` 明确 `[]`，可观察错配零产物。P0 专用解析留在 `internal/node/deploy/xrayconfig`，不改共享 Bundle 中立边界；F05 对有效候选的消费已由 [#1624](https://github.com/wcyws/xui/pull/1624) 交付，`InstallEffectiveConfig` 已在生产函数中调用准备函数，#1637 又接入同次 Bundle 候选；完整 N07-F04/N08-F06 仍后继。
- 已交 [#1612 N07-F04 运行用户读取必要子片](workers/n07-f04-runtime-users-1612.md) 的 `NewUserProvider(actualAPIEndpoint).GetInboundUserEmails(ctx, actualTag) ([]string,error)`：经官方 HandlerService.GetInboundUsers 只读当前 VLESS/Hysteria 入站全体原样统计 email，合法空集与真实错误区分，不返回认证账号。PM10 [#1624](https://github.com/wcyws/xui/pull/1624) 已在 F05 生产函数消费该读取，并核同次 Plan、原始/有效配置及真实运行代；[#1644](workers/n08-f06-bundle-enforcement-1644.md) 已交安装成功后调用 F05 的生产内部 caller，#1658 已交原始来源保留；#1665 已接通成功运行记录；#1672 已接入恢复入口；#1679 已接内部失败恢复选择；#1686 已接真实恢复后的失败单例记录；完整观察、其他失败记录和 Agent/IPC ready 仍缺，本读取不改 N04-F05 进程快照。
- [#1628 N07-F04 有效候选置入子片](workers/n07-f04-effective-install-1628.md) 的 `InstallEffectiveConfig(ctx, runtime, input)` 在同次完整原始 JSON/F01 Plan 上准备有效候选，真实检查通过后停止旧 Core（须核零 PID）、原子置入唯一有效文件并受控启动。成功才返回可交 F05 的实际 `RebuiltStatus`；失败保留阶段、原 cause 与已发生的检查/停止/置入/启动事实。固定产品 head `979a78a5` 已由 PM [独立验收](https://github.com/wcyws/xui/pull/1633#issuecomment-5874118934)：真实 Node DB/F01、官方 Xray 双协议及生产 F05 消费；拒绝检查保旧且零 Stop，后续启动错误保部分事实。同次 Bundle Install→F05 生产内部 caller 已由 [#1644](workers/n08-f06-bundle-enforcement-1644.md) 接通，来源保留已由 #1658 接通；#1665 已接通成功运行记录；#1672 已交 N07-F04 可调用恢复；#1679 已接内部失败恢复选择；#1686 已接真实恢复后的失败单例记录；完整观察与其他失败记录仍待后继，不称完整 Apply/ready。
- 已交 [#1637 N08-F06 同次 Bundle 安装必要子片](workers/n08-f06-matched-bundle-install-1637.md) 的 `InstallMatchedBundleConfig(ctx, MatchedBundleInstallInput{ReceivedPath,Target,Counter,Runtime,Core,Now})`：一次读取 PM07 Bundle v2 的同版 manifest、原始完整 Core JSON 与七字段匹配策略，经生产 Node 元数据验证和策略 `ValidateFull()`，只读以收到的候选值及准确 node `CycleUsage`/显式 `now` 调真实 F01，再交既有 Install。返回 `MatchedBundleInstallResult{ReceivedPath,Manifest,CompleteConfig,TrafficPolicyJSON,TrafficPolicy,Plan,Install,FailurePhase}`；安装失败保同次来源/Plan、原 cause 与检查/Stop/置入/Start 部分事实。旧持久策略不被拿来评估候选，也不提前保存新策略。固定产品 head `39a48dd1` 已由 PM [独立验收](https://github.com/wcyws/xui/pull/1642#issuecomment-5874731381)；此为内部阶段能力；[#1644](workers/n08-f06-bundle-enforcement-1644.md) 已把其成功安装结果接到 F05 生产内部 caller，#1651 接通策略提交，#1658 接通原始来源保留；#1665 已接通成功运行记录，#1672 已交可调用恢复；#1679 已接内部失败恢复选择；#1686 已接真实恢复后的失败单例记录；完整观察/其他失败记录仍后继，不称完整 Apply/ready。
- 已交 [#1644 N08-F06 安装到 F05 子片](workers/n08-f06-bundle-enforcement-1644.md) 的生产内部入口 `InstallMatchedBundleWithEnforcement(ctx, MatchedBundleEnforcementInput)`：复用同次 `MatchedBundleInstallResult`，仅安装成功才将其中 Plan、原始 `CompleteConfig`、有效 `Install.EffectiveConfig`、manifest revision/Core type、实际 Core/`RebuiltStatus` 连同显式 API 和 caller-owned `EnforcementRepo` 交既有 F05；返回安装和 `ApplyReport` 两阶段事实，安装/F05 错误保原 cause 与实际部分事实。无旧 singleton/重复评估/提前策略提交；F05 `Complete` 只确认本次限制执行。#1651/#1658 已接通同次策略提交/原始来源保留；#1665 已接通成功运行记录；#1672 已交可调用恢复；#1679 已接内部失败恢复选择；#1686 已接真实恢复后的失败单例记录；完整观察/其他失败记录仍后继。

- 已交 [#1651 N08-F06 同次策略提交最小片](workers/n08-f06-policy-commit-1651.md) 的 `InstallMatchedBundleWithPolicyCommit(ctx, MatchedBundlePolicyCommitInput{Enforcement,PolicyStore})`：`Enforcement` 为既有同次 Install→F05 输入，`PolicyStore` 为 caller 从同一已迁移生产 Node DB 建的 PM10 singleton repo。先核 store，复用既有组合一次；仅安装和 F05 均无错才以其原始完整七字段 `Matched.TrafficPolicyJSON` 调 `ApplyPolicyDocument` 一次。返回 `MatchedBundlePolicyCommitResult{Matched,Enforcement,Policy,FailurePhase}`；input/install/enforcement/policy 错保前两阶段事实、旧策略/计数和原 cause，策略写错不伪造恢复。PM 在固定产品 `b086c0c5` [独立验收](https://github.com/wcyws/xui/pull/1656#issuecomment-5875762297)：生产 Bundle/Node DB/F01/官方 Xray 新入口定向 1 PASS、0 FAIL/SKIP，完整策略重开与计数保持、三个真实错误边界。该内部结果不表示完整 Apply/Agent/IPC ready；来源保留已由 #1658 接通，#1665 已接通成功运行记录，#1672 已交可调用恢复；#1679 已接内部失败恢复选择；#1686 已接真实恢复后的失败单例记录；完整观察/其他失败记录仍由后继闭合。
- 已交 [#1658 N08-F06 同次成功链后的原始来源保留](workers/n08-f06-source-retention-1658.md) 的生产内部入口 `InstallMatchedBundleWithSourceRetention(ctx, MatchedBundleSourceRetentionInput{PolicyCommit,StateDBPath}) (MatchedBundleSourceRetentionResult,error)`：既有 Install→F05→匹配策略提交无错后，以同次返回的 `ReceivedPath`、manifest 和实际安装 Core 调 `RetainAppliedBundle` 一次，原字节保存收到的 wire。结果带完整 `PolicyCommit`、`SourceRetained` 和 `FailurePhase`；前段错误原阶段/事实/cause 原样暴露，来源错误为 `source` 并保留前阶段事实/cause。PM 在固定产品 `8fb0eb91` [独立验收](https://github.com/wcyws/xui/pull/1663#issuecomment-5876149236)官方 Xray/生产 Bundle/Node DB 新入口定向 1 PASS、0 FAIL/SKIP；原 wire 保留被有效配置过滤的认证、旧源/counter 保持，真实安装拒绝零新源、来源冲突保前阶段事实。本片不写最终 running state 或完成恢复；来源成功不表示完整 Apply/ready。

## 当前状态

### 当前冻结 #1761：限制评估失败 unchanged

本片只补同次合法 Bundle/完整 policy 在 F01 准确 node counter 评估失败后，对仍实际运行的旧确认代报告 unchanged。复用原成功收据/连续独占无 mutation/同库 confirmed/Core/API/同 boot 与一次原失败 writer，原请求字段空、完整 evaluate/counter/writer cause、validate succeeded→唯一 record/整体 failed；缺证仍 unknown。其他成功、恢复、不可用、策略/计数/raw/F05/confirmed 选源保持。

正式 `PM08-1761` 直属 SUPERVISOR（thread `01a0f601-b834-7900-b163-6eb956bb2562`），[产品 #1761](https://github.com/wcyws/xui/issues/1761)/[tracking #41](https://github.com/wcyws/xui/issues/41)，唯一[Draft PR #1764](https://github.com/wcyws/xui/pull/1764)/分支 `codex/pm08-n08-f06-next-1761`，唯一[冻结任务](workers/n08-f06-evaluate-failure-1761.md)。原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` 保留复用；产品基线 `79dd940a510556b26a5580fa7d38725d260762f3`、初始 clean `96633aca8db74b2486f36053a74638da0404bcbf`。本 PM thread `01a0f65a-d656-7ad1-8a05-0e015e6512ff` / turn `01a0f65a-d720-7b10-b028-5e0663ed1501` 实际 App Server/turn_context 双核 gpt-6.1-sol/max、never/full、自有 capi HOME/CODEX_HOME、真实 config/auth readable 及 sudo root；唯一 `WORKER-PM08-1761` 已在 `/work/xui/.worktrees/pm08-n08-f06-evaluate-failure-worker-1761` clean detached 冻结 `d00536a2c29936aa428db88b5a0da7e87310b31b` / tree `5ac1849e2236ca9d6485137415c36d1dadc7e710` 非空启动；thread `01a0f66d-6275-7cb3-8b34-3e4320d520cc` / turn `01a0f66d-633e-74d1-9de8-f37e4d563b9e`。App Server 与实际 turn_context 双核 Sol/high、never/full/cwd，rollout落盘，modelProviders=[] 精确列表独立可见，证据 `.local/pm08-next-1761/worker-start-verified.json`。创建不代实际文档取版/交付，首次 fresh 待 Worker 回执。

本 PM 完整实读实际 docs/README 唯一链、USER_REQUIREMENTS/DELIVERY/PM_INDEX、基本职责/完整当前领域合同/#1756 current、完整 #1756/#1701/#1736/#1746/#1751/#1741 任务、两个 policy archive；按动作完整 GITHUB、CODEX_ROLE_WORKFLOW 连接/创建/通信/收口、PRODUCT 中心保存/节点应用/两层限制/清零、ARCHITECTURE 总体/Node owner/单配置/依赖、N08-F06/F07/N07-F04 正常 CSV/完整 MD/直接边、实际 provider/producer/caller、两 pinned Reference 适用源码与采用/拒绝理由；截断均补读，不递归历史或用 blob 代全文。完整 RunningRecord/Previous 与原行为按任务冻结，不重做已交链，无新删除或债。

Supervisor global #1763 初始四文档 `96633aca` 的完整增量已实读，新源 `42d361cad43351f4b4b85e7e9dd3773b24e992c4` 三文件完整增量已原样 clean ff 同 SHA，tree `a4175534c1a6e1114b37831e4771e3b0feca8d1b`；四 work/HEAD/source blob现场同版：STATUS `57bab5a4cc6d50ad4d4a85edb6480608e641fed2`、CONTINUATION `07d35a5cbea16d38335fa6d9191a814f5680fc4e`、USER_TAKEOVER `e09d34321b7d544aece967df79842d12fdc20d5e`、archive README `a66e0b94b7ad0fee9e14f37e0840fbd8f9959ed5`。handled503（bfafe）/handled505（42d361ca），`.local/pm08-next-1761/global-docs-receipt.json` 与 `manual-handoff-global-receipt.json`；只携带不编辑或合并 global。重要本轮 user 原文已逐字保全在任务，原文件6846字节/SHA256 `d2bdb5738157987a381734ab4e40cf3da822c74d6966284db95ce145707ce920`。

Supervisor 后续纯 global 源 `e032527e5f39a58665298be82939c25c6287a89c`（相对42d361ca仅STATUS/CONTINUATION）完整增量已实读，原样 cherry-pick 集成 `e949b36fab842c03c800edb351d873ed14fcb852`，四 work/HEAD/source 同版：STATUS.md `1d4b6c6c5c43ea8bd413b79bab89bfb27c6941f4`、2026-10-01_POLICY_REJECTION_CONTINUATION.md `4355f38e7fae55d458196eb4d9f5b041ddcb6a38`、2026-10-01_USER_POLICY_REJECTION_TAKEOVER.md `e09d34321b7d544aece967df79842d12fdc20d5e`、README.md `a66e0b94b7ad0fee9e14f37e0840fbd8f9959ed5`。本 PM 只carry不改/合并global，证据 `.local/pm08-next-1761/frozen-global-integration.json`；在途 Worker 由本PM原thread同步并核实际回执，产品冻结前缀不变。

用户本轮追加“本轮完成后我手动交接(不打断现有工作)”已在 Supervisor canonical 无损保全；本 PM 完整实读三增量并纳入冻结基线，产品/Worker/独立验收合并与自然收口照常，不扩减产品合同。

Zcode 冻结 fresh：四公开 label Issue/PR 均空；Reserve287无新 ReferenceID、288无适用 UI DTO、289无 PM16 brief、292无 PM15 formatter，Apply/限制执行禁投，none。catalog/跨 owner 实现只读；未发现必要跨 owner 缺口。实际 public caller仍仅测试，完整 ApplyBundle/AgentIPC/其余必要阶段或失败链/日常 Coremaps/周期 F12 留后继。

### 固定验收 #1756：收到的匹配策略拒绝 unchanged

收到的匹配策略被 strict decode/ValidateFull 拒绝时，只有原生产成功 Previous、成功到本次失败连续同一独占窗口无 Core/config mutation、同库/当前confirmed/Core/API/同boot全部成立，才准确报告旧运行 unchanged并一次原失败Upsert。原manifest/公共请求三字段/requested保持空，原策略type cause与writer第二完整cause返回；validate仍succeeded，唯一record只证该次写入，整体failed。无新业务删除/债，安装后策略提交失败及原恢复链保持；actual ApplyMatchedBundle caller仍仅测试，完整ApplyBundle/AgentIPC/其他必要阶段或失败链/日常Coremaps/周期F12留后继PM08自主择一。

正式 `PM08-1756` 直属 SUPERVISOR（thread `01a0f5d8-8ef5-7773-badb-dd0dd07990e9`），[任务 #1756](https://github.com/wcyws/xui/issues/1756)/[tracking #41](https://github.com/wcyws/xui/issues/41)，唯一[产品 PR #1759](https://github.com/wcyws/xui/pull/1759)/分支 `codex/pm08-n08-f06-next-1756`，唯一[完整任务](workers/n08-f06-policy-failure-1756.md)。原assigned `/home/capi/.codex/worktrees/node-traffic/xui` clean移交，产品基线 `767aaa57bcdf9df21e6e91f3c6c7b4b62e9493b0`、初始 `519cc3f9a3274f243f438834840d4b21cff07836`；PM thread `01a0f5de-a718-7f32-890d-b946fcbe6937` / turn `01a0f5de-a7f8-7c70-bdb4-84ebc5905398` 双核actual Sol/max、never/full、capi HOME=/home/capi、CODEX_HOME=/home/capi/.codex、自有真实config.toml/auth.json/sudo root。

本PM完整实读实际docs/README唯一链、USER_REQUIREMENTS/DELIVERY/PM_INDEX、基本职责及完整当前领域和#1751 current、完整本轮两archive/#1751唯一任务；PRODUCT中心保存/节点应用/两层限制/计数清零，ARCHITECTURE总体/Node owner/单配置/依赖，正常N08-F06/F07/N07-F04完整CSV/MD及调用边，Previous/record完整#1701/#1736和实际邻接read/validate#1746/#1741，真实provider/producer/caller和官方Xray/1Panel Reference均实读，截断补读，未递归全部PM/旧会话或用blob代全文。只选择检查前Matched.FailurePhase=policy，安装后PolicyCommit.FailurePhase=policy已有恢复；普通技术自主择优。

冻结 `3a892899f4659b2f385c6f6c657333dfa4b74c6f` / tree `146b9dd45d28c591049dcafdfadf7deecc49deab`。唯一正式Worker `WORKER-PM08-1756` 从clean detached `/work/xui/.worktrees/pm08-n08-f06-policy-failure-worker-1756`启动，thread `01a0f5ee-193a-75d1-afc0-8012dfd49de6` / 首turn `01a0f5ee-1a24-7f10-b5a5-b5535a4b0d34`，App Server/turn_context双核Sol/high、never/full/cwd、rollout落盘与跨provider持久列表可见。首fresh实际读取/取版由Worker状态与任务证据确认，创建不代实读/交付。README-only `aa5d58dea1a16d9a0766a551634dc95ae64c6028`全文读增量clean ff/handled495，PM亲核README工作/HEAD/source同 `814f8d4af08308c517e1f0280db23ecd0dd4ff86`。

Supervisor未合并global #1758初源c4fb7c51两增量完整读、原树ff同SHA/handled494；新源 `31c0ddea74a268c8151d5692b930ebaa068f47e4` 两文件完整增量已由PM原样cherry-pick `b88ec3ae3952b812ef554d7452e84e21a260c3af`，Worker当时未完成，实际完整读增量clean ff同commit/handled498。PM亲核四global work/HEAD/source同版：STATUS `2f284cb34deca3b35a5209871641968de14ac483`、AFTER_TARGET `59d654ae1a1319874906a6fbf758e80fdd979252`、USER_AFTER_TARGET `688802d21aebecd83618f1a0f5fb48c79aa6e49d`、archive `686596881bbfe3831d4ffdf58e33869eb99ce243`。handled497集成短号与498两blob尾部抄写错误已按现场完整程序值status/handled499/本任务原位纠正；实际文件一直同源。只携带不改/合并global，不因纯docs补测试；完成Worker不为后文档重启。

Worker产品 `8f8a613759c596a3dfc8294a461c64ef816092ce` → PM fixed `6923d4b6f04a737740d273156b80488d3a6bb8aa`，各自tree `a2b23d777788950a4627e465d5d1c7b83740472d`；两产品/task blob同：FailureOutcome `bd21e20d01f15f3e381dc9c893a81cf40b1e6b76`、ProductionSummary `d2445d89b5725b34567a95cd456136ab7470fc81`、task `3d7621f2f62c6d65a17c43c4e19ab005253932eb`。public wrapper原blob `51d66f482b14eeb706374659a54139a422d43713` 保持。全文diff/链路已亲读，逆去两policy条件后FailureOutcome逐字等基线；三Worker路径、完整初始任务11191字节及含marker结尾LF前缀11161字节保持，Worker前缀hash少该LF的口径已核。gofmt/完整产品基线diff-check/本地引用均通过。

[PM独立fixed验收](https://github.com/wcyws/xui/pull/1759#issuecomment-5925432850)：本PM在原assigned clean fixed亲自执行Go1.27.1/官方Xray26.7.28的ProductionSummary，**1 PASS/0 FAIL/0 SKIP、exit0、9.677s**，前后HEAD一致且clean。真实Controller migration/CreateRevision/BuildMatchedPolicyBundle→迁移NodeDB/七字段policy/CycleUsage8/lifetime/raw/F01→官方Core/process-proc-API/Install/F05/source/生产成功RunningRecord→原Apply消费。只改变收到policy quota类型，缺Previous/API错配unknown空请求零观察零写；同原收据/confirmed/同bootunchanged空请求一次原Upsert、validate succeeded→record succeeded整体failed；真实SQLite拒写零提交，policy type cause第一/unchanged-record DomainError和SQLite第二完整保留、record只含writer、失败指针nil/原RunningRecord与已确认身份保持。新成功UPDATE恰一次（count trigger使total_changes增量2）；原policy/计数raw/F05/有效文件/旧wire/恢复选源、4+4/7+7不同boot、8/16/15、StopStart11和双record中间真实restore保持。seeded CompiledNode/受控Start不称完整compiler/生产systemd/Agent。完整证据`.local/pm08-next-1756/acceptance.json`、`pm-production-summary.log`（SHA256 `edf75ee9a287decea89325d0558f10376e19dd911a0e3dc658445ea322880d5b`）。

delivery500经本PM独立accepted；原Worker turn自然completed/error=null/实际最后final_answer现场核后精确archive，modelProviders=[] archived列表有/未归档无该ID。clean detached Worker树用正常git worktree remove回收，路径/Git记录缺席，其余worktree记录不变；证据worker-natural-final.json/worker-archive-verified.json/worker-resource-reclaimed.json。唯一产品最终head/tree、merge、READMEblob和分支清理/原PM clean detached同步main终态由本PR及tracking最终包定位；PM树保留供Supervisor再分配，不占旧main/不自归档或建Supervisor继任。共享.local/c002锁/PM17六refs/旧stack.bundle/role-probe/四zcode heads/#1498/早期额度失败及其他归档树保全。

[精确catalog owner建议](https://github.com/wcyws/xui/issues/1756#issuecomment-5925440254)：仅N08-F06/F07六语义字段及对应MD相邻read/target说明补本片收到policy拒绝/原收据窗口/空请求/validate succeeded/原一次writer及两cause证明；ID/owner/其他532行/807调用边保持，两catalog文件由授权全局owner原位处理，本片只读，未见跨owner实现缺口。Zcode收口fresh **none**：Reserve287/288/289/292原文/标签实读且无新ReferenceID/UI DTO/PM16 brief/PM15 formatter，Apply/限制执行禁投，四公开label Issue/PR均空；不找活或等待。

### 固定验收 #1751：目标校验失败 unchanged 最薄片

本正式 PM `PM08-1751` 直属 SUPERVISOR，tracking #41；原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` 明确移交使用，唯一产品分支 `codex/pm08-n08-f06-next-1751`，产品基线 `c895179e27362347428ccdf3dd9ca53f0755fec2`，clean初始HEAD `7e0f9186391d9a1a8fafb65beb1d3012bfbcade3`。PM thread `01a0f5ad-3294-71d2-b012-f8f17860e7df` / turn `01a0f5ad-3375-7201-ad49-6dfa4ecb575c`，App Server及Supervisor启动现场核 gpt-6.1-sol/max、never/full、capi HOME/config/auth与sudo root。实际CODEX_HOME=/home/capi/.codex；指派config-auth不存在，未变更既有认证/daemon。

完整适用职责/框架/PRODUCT/原Function/provider/consumer/必要Reference已读，唯一 [任务](workers/n08-f06-target-failure-1751.md) 选择当前 target校验拒绝后的准确unchanged，唯一 [产品PR #1754](https://github.com/wcyws/xui/pull/1754) 已建立。真实公共caller只有原入口测试，直接Agent/IPC会越本轮路径；不扩整个Apply或全部失败记录。没有关键业务/owner冲突，不为普通技术等待审批。

Supervisor #1753启动纯global源 `281fef2d647d935420df0c0dfdd67dd19e6d0362` 已fetch、完整实读四文件及两文件增量、原树ff同SHA，tree `f868f6506180e7322e32ef5768c0493219c9bdfe`；STATUS `0c7fd41173aedea1aeaf80c28101e3e9ed8cc106`、接续 `b699a9cf1a68222b7a775116ca6696fd1883bf0f`、用户原文 `7a1457ace060472adae1f6b782cbb65051a8c233`、archive索引 `e918fa40d13fe693de148e687cbfa1e5a3c2b5ee` 的工作/HEAD/source逐项一致，handled484。仅携带，不改/merge global PR；下级启动时取本实际源。

本轮自然Reserve核验：#287需新已接收Reference manifest ID、本片复用原pin；#288需相关稳定UI DTO、本片无UI DTO；#289需PM16已接受asset brief、本片无brief；#292需PM15已接受formatter/format、本片无formatter。Apply/限制执行主线禁投，相关触发未满足；`Zcode: none(287无新ReferenceID/288无UI DTO/289无PM16 brief/292无PM15 formatter，Apply禁投)`。实际GitHub原文/标签证据在 `/work/xui/.local/pm08-next-1751/`，不把队列数量写入协议。

唯一正式 `WORKER-PM08-1751` 已从冻结 `d781cc5f9f4621540627c60f907177149ed52ff4` / tree `20b90936fe9889c4be0d34fbabed354f3f5f627c` 在 `/work/xui/.worktrees/pm08-n08-f06-target-failure-worker-1751` clean detached非空启动；thread `01a0f5bf-79b4-7b91-bc3b-d37036f2a3e3` / 首turn `01a0f5bf-7a9d-7213-bcf5-f746531de548`。App Server/实际turn_context双核 gpt-6.1-sol/high、danger-full-access/never与assigned cwd，rollout落盘且跨provider列表精确可见。create仅一次，注册parent为本PM；Worker原Role首次fresh已报告；本PM现场核实际取得版本，创建响应不当作实读/交付。实际证据 `/work/xui/.local/pm08-next-1751/worker-created-result.json`、`worker-turn-config.json`、`worker-live-list.json`。

README-only源 `163589f8a8b5b634489d59b78bcc8f5218b7677b` 已由当时未完成Worker全文实读增量、clean ff同SHA并handled485；本PM亲核README工作/HEAD/source同 `10e3e7c28d0ae604dc4eb9163acc3544a6d9a2ae`。后续global `fb85a7081dbbbad8ee97b2ee867067c3cd30e6c6` 两文件完整增量由PM实际cherry-pick `56bd38ef9c3dbdf9c763d7bef28eb48591554cf3`，Worker原树ff同实际commit，handled488；PM四blob亲核、向Supervisorhandled487，证据 `worker-global-freeze-sync-verified.json`。

Worker delivered489 的产品 commit `5906829e61397d1721aaddd8720e6be422dd7457` 与PM fixed `3b673c892b154de1b0aa74137688e5f215cce6f8` 各自tree同 `8a9e40b0d6326c71c9cb9b75800f8a403e840e67`；允许三产品/task共四路径，冻结前缀12800字节保持。三产品blob分别 failure outcome `fb6c255b71c0d33d786eb91d6530a7e7ba4961e7`、public Apply `51d66f482b14eeb706374659a54139a422d43713`、入口test `3ef1d9328c6609a94510a130c9fa79d00175f8be`，task `2538d178c388f35e632eadeac6bac876871f4aa7`；Worker与PM各版相同。

PM亲自完整读本片diff、真实直接服务/provider/producer和原测试，逆去仅新增两target条件及target validate cause投影后原两生产文件逐字等基线。gofmt/路径/冻结正文/引用检查通过。PM在上述fixed exact HEAD clean前后不变，Go1.27.1/官方Xray26.7.28的 `TestApplyMatchedBundleProductionSummary -count=1 -v` 实际1PASS/0FAIL/0SKIP、exit0、9.661s：无Previous/API错配target保unknown/空请求/仅validate且零观察零写；同原成功收据/confirmed/同boot保持零manifest/request三字段/requested，unchanged/旧ID，一次原Upsert、validate failed→唯一record succeeded且整体failed。原SQLite拒写保第一完整target DomainError/错误target context与第二unchanged-record/DomainError/SQLite cause，validate/record只各自第一/第二、原RunningRecord/旧运行身份保持且指针nil。新成功UPDATE仅一次、count trigger使total_changes增量2，拒写零提交；七字段policy/CycleUsage8/lifetime累计/raw/F05七行、唯一有效配置/原始完整wire/ReadCurrentBundle选源保持。原4+4/7+7不同boot、8/16/15与StopStart11、两record中间真实restore等原断言通过。受控seed/Start非完整compiler/systemd/Agent。证据 `acceptance.json`、`pm-production-summary.log`；本PM已独立accept489。

原Worker首turn自然completed/error=null且实际final已核，证据 `worker-natural-final.json`。其自然返回后发布纯global源 `28ede37a71bcba04993c34fe913fb11ba6d182df`，PM完整实读两文件增量并集成为 `1b6e56e8a87b5512205a0a6ddcaf68041e1fc084` / tree `0c31b18f43284a3e4a5b9626223b3ae519df778c`；原文仅少一个原文外EOF分隔LF，内容及原结尾不变，完整产品基线diff-check通过。最新四blob：STATUS `641a08a104375a8f915b40fbbcb258021971864c`、接续 `a009e1385e21f70ab38bc91a5519c180c3a27255`、原文 `6b933ed0b5a298f62e3f5ebff4f8546913bd6f13`、archive `e918fa40d13fe693de148e687cbfa1e5a3c2b5ee`，PM工作/HEAD/source一致；该源不再唤醒已结束Worker。fixed到final仅随后纯文档源和本README，三产品/task blob保持，不因纯docs补测。

只读catalog的精确后继建议在 `/work/xui/.local/pm08-next-1751/catalog-owner-suggestion.md`：N08-F06与其直接记录职责N08-F07的CSV/完整MD把read例外补本片target/原窗口输入、target空manifest豁免/单次失败记录；F06保validate第一cause，F07保原writer第二cause和证据。其余Function/ownership/调用边不动；精确建议及授权owner后续修订由本片Issue定位。沿原Supervisor链交授权owner原位更新，不由本片越权改catalog。真实ApplyMatchedBundle consumer仍仅测试，其他早期失败/必要阶段/ApplyBundle/AgentIPC/日常Coremaps/周期F12仍留后继独立择一，不重做已交。

唯一PR的最终commit/tree、与fixed的纯docs差异、merge和精确归档/资源终态由 [tracking #41](https://github.com/wcyws/xui/issues/41) 最终包定位。产品merge、领域收口和Worker自然archive/干净树回收均由本PM，Supervisor仅核PM高层生命周期；本原树clean detached同步main后保留。共享.local/c002锁/PM17六refs和旧bundle/role-probe/四zcode heads/#1498/早期额度失败及其他归档树保全。

### 固定验收 #1746：读取失败后的真实 unchanged

正式 PM08-1746 直属 SUPERVISOR，任务 [#1746](https://github.com/wcyws/xui/issues/1746)/[tracking #41](https://github.com/wcyws/xui/issues/41)，唯一[产品 PR #1749](https://github.com/wcyws/xui/pull/1749)/分支 `codex/pm08-n08-f06-next-1746`，沿原 assigned `/home/capi/.codex/worktrees/node-traffic/xui`，起始 clean `3669658f62b706e95992456034c4ed73731b1cf4`、产品基线 `27296c57cc35c7806c89e8697d6d40a23296313f`。PM thread `01a0f582-1cb9-7770-add1-dab3da20979e` 实核 actual gpt-6.1-sol/max、danger-full-access/never、capi 自有 HOME/CODEX_HOME/config/auth 与 sudo root。唯一[Worker 任务](workers/n08-f06-read-failure-1746.md)已按下述固定头独立验收，产品合并与资源终态见 tracking。

本PM从实际 docs/README 唯一路由完整实读用户要求/DELIVERY/PM_INDEX、本轮两 archive、当前领域及 #1741/#1736 任务，按直接收据展开 #1701；PRODUCT 中心应用/两层限制/流量清零，ARCHITECTURE 总体/Node owner/单配置/依赖，正常 CSV 与完整适用 N08-F06/F07/N07-F04、实际 target/meta/running/boot/F01/F05/shared 和原 ProductionSummary/revision-Bundle producer/受控 Start 已按本片展开，截断补读。实际公共 caller 仍仅测试。

选择的最薄新缺口只为原 `Matched.FailurePhase=read`。成功 Previous 原样收据仍限连续同一独占窗口、无其间 Core/config mutation；复用原成功事实/当前 Core-API 绑定/confirmed 单例与同 boot 观察，确认旧运行后一次保存空 requested 的 unchanged/failed。请求 NodeID/RevisionID/CoreType 仍空、原 read 错仍返回、整体 failed；原公共 record 直接展示这次真实 writer。缺证或 boot 变化保 unknown/空 ID/零写及完整 confirmed 恢复源；其他早期分支不扩大。非零 checker unchanged、四候选/validate/restore/两个同名 record 与中间恢复、一次 FailureOutcome/至多一次恢复及所有 cause 保持。

Worker 仅改 `install_matched_bundle_failure_outcome.go`、原 `apply_matched_bundle_integration_test.go` 的 ProductionSummary 和唯一任务的证据尾部；PM另维护本README/GitHub。原成功/恢复/不可用/restored writer 块保持，public wrapper/provider/quota/state/shared/global/catalog 均只读，无新 ownership/跨路径裁定或业务删除/债。必要证明只在原真实成功链上接无 Previous 的读失败、同收据/同 boot 的空 requested 保存与原 SQLite writer 拒绝；完整七字段策略/CycleUsage=8/lifetime/raw/F05/原始来源及原恢复主链保持。CompiledNode seeded、Start受控，不称生产 compiler/systemd/Agent。

Supervisor #1748 启动增量 `91f0b481120c01d77ecf14b28eca764a459bf02e` 已 fetch/完整实读/原树 ff 原样集成，handled475。工作/HEAD/source 四 blob 同版：STATUS `54fc34a10f33960adc0feecdc25dae4defe89a02`、接续 `ad39cab86ef8e181459008c28d7687dc3bd4031f`、原文 `e617f8fecd686c8072ede866bb97ca134052fc3c`、archive索引 `c1c41712e5a6126f13ae4ab9f7d9a696e954532d`；证据 `/work/xui/.local/pm08-next-1746/global-launch-sync.json`。新文档只同步尚未完成的 Worker，PM核其真实版；不编辑/合并global PR。

Reference 实核 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` run.go73–108、1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` nginx.go132–170/utils241–260（仅 per-command safe.directory），采用单配置与各段真实事实/原 cause。Zcode自然实核 Reserve287/288/289/292/四label，无本片新 ReferenceID/UI DTO/PM16 brief/PM15 formatter，Apply/限制执行禁投，none；证据 `zcode-selection.json`，无派遣。本片收口由PM独立 fixed 验收、唯一产品PR合并与 Worker 自然 final 后归档回收；其他必要失败身份或真实直接 consumer 仍由后继PM08选择，精确 catalog 建议交Supervisor。

唯一正式 Worker `WORKER-PM08-1746` 已在 clean detached 冻结 `5ff6aa666e3e7f57fba852f8599abbd5d4af7981` / task blob `47e61a98bad60f3fe5d345d57102b3152393a309` 启动，cwd `/work/xui/.worktrees/pm08-n08-f06-read-failure-worker-1746`；thread `01a0f597-79b6-7ca3-a878-1a5958207ef7` / 首 turn `01a0f597-7aa0-7da1-bae8-df0ebf3cd70f`。App Server 与实际 turn_context 双核 gpt-6.1-sol/high、danger-full-access/never 和 cwd，rollout 落盘且跨 provider 列表精确可见；创建回执不代 Worker 实读取版或交付。证据 `worker-created-result.json`、`worker-turn-config.json`、`worker-live-list.json`。本PM只创建和管理该一个 Worker，未唤醒旧 Role。

后续 global 纯文档源 `8650c3e4adf16fe7a39a4e7e4440d5e1ee96b914` 已完整实读增量、原样集成为 PM `0dbd7042473381ca96fdddb6ca3d68de852a8261`；STATUS `c99586cbcb979031df632835cc96c8c8cf15b363`、接续 `a4c9a47cb62524a43c39c32f235568282d12561d` 工作/HEAD/source 同版，另外两初版文件保持。handled478后已用现场全blob证据纠正回执中的抄写尾部；证据 `global-freeze-sync.json`。唯一 Worker 在未完成时收到 `pm1746-doc-sync-freeze`，完整实读README启动/PR与两global增量，README ff 到 `5fcf8888052c48008adfe9001dd8ce62c4c1d9e9`、global 实际集成为 `bd50d1d5d5ac5e36bc897acc284b24ead0c1cb8e`，handled479；本PM亲核其README/四global工作/HEAD/source一致，证据 `worker-global-sync-verified.json`。本次同步无实现/测试范围变化。

README-only源 `b40e56deb3ae820e5e397659041eac22cccd50b5` 已由当时未完成 Worker 完整实读零上下文增量、原样集成 `baf6e98b93e1364b05c69fc04d0bb4af5b162a4b`，handled480。本PM亲核 README 工作/HEAD/source 同 `b7d6849ddbf7b5e0d5e50ae024148fb990dd5992`，证据 `worker-readme-sync-verified.json`；后续收口文档不唤醒已交Role。

Worker 产品及 final 同一提交 `3a3123feac9aa2a790313c84f253111bafbbb32e` 已原样集成为 PM fixed `61a55266ffdc49cc91bc03a27820ab322468d71e`，各自完整 tree 均 `56f61a274a7e08526641123cb7f9853f9ebb46f4`；production/test/task blob同 `8b3e78ff8d97493e41dea23f7487e5fc27c04137` / `74ec9c549f69519e1a04a63098435b96a39b5b9e` / `fcc35d7202a39446f4a9aa3e22da40f112fbc8b3`。本PM完整实读三路径增量，只有两处生产条件，逆向还原后原生产文件逐字同版；签名/原成功/恢复/不可用/各writer和public wrapper保持。三路径allowlist/12118-byte冻结前缀/gofmt/diff-check及本地引用PASS，证据 `product-fixed.json`、`fixed-static.json`、`production-reversion.json`。

[PM 独立验收](https://github.com/wcyws/xui/pull/1749#issuecomment-5924471187)在上述 fixed 原assigned树亲自 Go1.27.1/官方Xray26.7.28执行原ProductionSummary：**1 PASS、0 FAIL、0 SKIP，9.618s，exit0**，执行前后HEAD一致且clean。生产持久revision/Bundle与NodeDB/七字段policy/CycleUsage8/lifetime/raw/F01/Core/F05完整链上，无Previous/API错配read为unknown/空ID/nil stages/零观察零写；同原成功收据/confirmed/同boot的missing file为unchanged/旧ID、早期请求三字段/manifest/requested空，原一次Upsert真实成功，公共唯一四字段record succeeded而整体failed。原SQLite拒写保第一read PathError/包装与第二完整unchanged-record/DomainError/SQLite cause、原RunningRecord及已确认身份/指针nil，record Error恰第二项。仅一次新增成功UPDATE，含counting trigger的total_changes增量2；完整策略/计数/F05/有效文件/原始旧wire及ReadCurrentBundle选择保持。原双record与中间restore、4+4/7+7不同boot、F05/策略/恢复/不可用、total_changes8/16/15及Stop/Start11保持。证据 `acceptance.json`、`pm-production-summary.log`。

Worker delivery481已由本PM独立accepted；原首turn自然completed/error=null、最后final_answer现场核实，证据 `worker-natural-final.json`。唯一PR的fixed→final仅本README，最终commit/tree与原产品/任务blob、产品合并和精确归档/干净树终态由 tracking #41 最终包定位。PM负责全部Worker收口，Supervisor仅验高层PM成果。本片无业务删除/新债；其他早期失败身份与真实直接consumer仍归后继PM08，公共caller仍仅测试。

### 固定验收 #1741：同次目标校验公共阶段

正式 PM08-1741 直属 SUPERVISOR，任务 [#1741](https://github.com/wcyws/xui/issues/1741)/[tracking #41](https://github.com/wcyws/xui/issues/41)，唯一[产品 PR #1744](https://github.com/wcyws/xui/pull/1744)/分支 `codex/pm08-n08-f06-next-1741`。沿用户明确移交的原 assigned `/home/capi/.codex/worktrees/node-traffic/xui`，初 clean HEAD `f631c027b0eada0a969399df880187375dcef86a`，产品基线 `de5627288a5c0c250eb8652070471c6f51596ab7`；PM thread `01a0f55a-09e9-7631-8db4-a225407b6594` / turn `01a0f55a-0aba-7c80-9d86-5204a7fc0ac3`，App Server/turn_context 双核实际 gpt-6.1-sol/max、danger-full-access/never，capi 自有环境/config/auth/sudo root。历史56直属Role均accepted，本任务新 Worker 由本PM独占管理，不唤醒旧 Role。

本PM已从实际 docs/README 唯一链完整实读要求/DELIVERY/PM_INDEX、当前领域/直接#1736、本轮两 archive、按动作 GITHUB/CODEX；STATUS仅current/主链缺口/保全，archive索引只本轮入口/维护。PRODUCT中心保存与应用/两层限制/计数清零，ARCHITECTURE总体/Node owner/单配置/依赖，完整适用 N08-F06/F07/N07-F04 与直接 target/meta/running/F01/F05/shared、真实 provider/caller及既有 ProductionSummary/生产 revision producer/受控 Start已按字节分段实读，截断定向补齐。原 public caller 仍仅测试。

Supervisor 未合并 #1743 四 global 原样携带。初版 f631c027 工作/HEAD/source 四 blob 见 `/work/xui/.local/pm08-next-1741/first-global-blobs.json`；追加启动记录的纯文档源 `1113097c56479976f79336cc7ef51381aa1b7ed9` 已 fetch/read 增量并原树 ff 同 SHA，handled465。当前 STATUS `718e5fafe56bd0b8ccd7a11443f0dd293fa7a105`、archive索引 `568e16d86810033af9de06703412419bcbb84dcf`、接续 `1772b8f515ca25306f9542354894e6a859dd5298`、原文 `94805bfbc8a039f46bd06ee74083220c1971c05c` 的工作/HEAD/source 一致，证据 `global-launch-sync.json`。后续版只通知当时未完成 Worker并核实际取版；不编辑/合并 global PR。

唯一[冻结任务](workers/n08-f06-validate-stage-1741.md)只投影原真实目标校验。Worker 仅改既有 public wrapper/ProductionSummary/该任务；PM另维护本README和GitHub。必要证明沿原生产 Controller/NodeDB/policy/CycleUsage8/raw/F01/官方Xray/F05场景补断言，只增真实目标拒绝、校验后input失败和外层未调用负控制；不新增低概率矩阵/provider调用/状态来源/业务删除/债。CompiledNode seeded、Start受控，不称完整compiler/生产systemd/Agent。PM独立fixed验收、返修、产品合并、领域及Worker自然收口，Supervisor仅高层核。

Reference 已按 REFERENCES/manifest 自核 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` run.go73–108、1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` nginx.go132–170/utils241–260（仅局部safe.directory）：采用单配置和校验/运行/保存/恢复各自事实与原cause，拒绝忽略恢复写错、未经确认旧进程、热失败restart fallback/锁/cache。Zcode 本次 `none`：自然实核 Reserve287/288/289/292/四公开label，没有新ReferenceID/UI DTO/PM16 brief/PM15 formatter，Apply/限制执行禁投；证据 `zcode-selection.json`。N08-F06五字段及MD相邻边界的精确catalog建议交Supervisor，其他owner/调用边不变。

唯一正式 `WORKER-PM08-1741` 已从 clean detached 冻结 `a005ad05f116080e3b23d87a08182ae00949e7bb` / task blob `0ddfd1374aae4b8478cf846eeed779bf5dd95312` 在 `/work/xui/.worktrees/pm08-n08-f06-validate-worker-1741` 非空启动；thread `01a0f56a-d5e2-71d1-8dd6-ee89d08dd572` / 首 turn `01a0f56a-d6a2-7ac3-bf8c-c1ca883a1604`。App Server/turn_context 双核实际 gpt-6.1-sol/high、danger-full-access/never、assigned cwd；rollout实际落盘，跨provider独立列表精确可见。创建仅一次，创建回执不作Worker实读取得或交付证明；Worker初次fresh已report implementing，初版四global按指定范围实际实读核工作/HEAD/source；README启动版769efe54已实读ff，handled467，本PM现场核README三blob同783f9405bba4309495d0cebb5b6782fb566e9df8。证据 `/work/xui/.local/pm08-next-1741/worker-created-result.json`、`worker-turn-config.json`、`worker-live-list.json`。

后续global源 `7c75e52346516c4ec942c2084243c79719aaaaee` 仅STATUS/接续追加真实冻结/取版；PM完整实读增量、原样集成 `07e875729e335c53ed0a9265c7223052dea76387`，handled469。唯一Worker当时未完成，已完整实读并原树原样集成 `c114d2da418d019a919fef4f89629354f7e045bd`，handled470；本PM现场核两文件工作/HEAD/source同 STATUS `4cbf0dc97680abe3831fe4a9fcd240b785b3b57a`、接续 `dd84598634798a6e4c5b430e414c358cd356b9d7`。无范围/测试变化，证据 `global-freeze-sync.json`、`worker-global-sync-verified.json`。

README-only源 `4fc0f060291986fed2babbe284e9cbdd60071836` 已由当时未完成Worker完整实读零上下文增量、原样集成 `79a870cbe6bb63cbd68265fec70a9983078e68eb`，handled471；本PM现场核README工作/HEAD/source同 `6fa7a3979a47254cd3dc45e8f3f416d0c87d6256`，证据 `worker-readme-receipts-sync.json`。后续本片收口文档不唤醒已交Worker。

Worker产品 `4eff9d886b959f960fd80a89091879477478bc73` 已原样集成为PM fixed `9a3de16c74be28b35d94b6d8a6ac2b962e15a755`，完整tree均 `4eaa8b83b5db92177ebb6d3891633e151f76f8a9`；production/test/task blob分别 `00be6213be058c100bb5ccf48261bd198475d537` / `539cb1f650bfa50bc9094e3fad1ef21a90fa51fa` / `83477dd4ed617bd70bd87a12da89b3da24d5d2c8`。PM独立完整实读三路径diff及原provider/调用链：只13行validate投影和原check改append，逆向还原后原生产逐字相同，签名/一次FailureOutcome/至多一次恢复、原四候选/record/restore相对顺序/全部Outcome/error及完整cause保持。target Error为原err.Error，成功与无调用条件符合冻结；早期请求字段/Detail保持空。三路径allowlist/10380-byte冻结前缀/gofmt/diff-check/本地引用PASS。

PM在上述fixed亲自Go1.27.1/官方Xray26.7.28执行原ProductionSummary：**1 PASS、0 FAIL、0 SKIP，9.646s，exit0**；执行前后HEAD一致且clean。原场景只补validate/索引；新增真实生产Bundle目标拒绝、正确目标但Now零、外层Running=nil，missing file复用前段验证。未校验nil、target failed、校验通过后input failed但validate succeeded区分准确；前段零checker/Core命令/Node写入/恢复，confirmed行/旧完整wire及当前七字段policy/CycleUsage8/lifetime/raw/F05保持。原双writer第一/第二完整cause、两个record和中间restore、7+7不同boot报告、total_changes15/成功running UPDATE3/StopStart各11断言PASS。证据 `/work/xui/.local/pm08-next-1741/acceptance.json`、`pm-production-summary.log`。

交付472已由本PM独立fixed验收登记accepted；Worker原首turn自然completed/error=null，最新agentMessage.phase=final_answer，证据 `worker-natural-final.json`。唯一PR最终README-only提交/合并、精确归档与干净树/分支回收的真实终态见 [tracking #41](https://github.com/wcyws/xui/issues/41)，不由Supervisor代终验或管理Worker。actual public caller仍仅测试；其他必要阶段/真实consumer/完整Apply/失败身份记录/Agent/IPC/日常Coremaps/F12仍归PM08后继。本片无业务删除/债。

### 固定验收 #1736：同次真实记录尝试公共阶段

新正式 PM08-1736 直属 SUPERVISOR，任务 [#1736](https://github.com/wcyws/xui/issues/1736)/[tracking #41](https://github.com/wcyws/xui/issues/41)，唯一 [产品 PR #1739](https://github.com/wcyws/xui/pull/1739)/分支 `codex/pm08-n08-f06-next-1736`。原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` 初 clean HEAD `5d6c59b82b26be828736a1bb175ca92d367ab87c`，产品基线 `6d4779ce0bc3bd062b2c98785670f856d381cb37`；PM thread `01a0f536-e98f-7882-8dd4-7ad52eb6ca03` / turn `01a0f536-ea61-71c3-9e9c-edbf051b9270`，App Server/turn_context 双核 gpt-6.1-sol/max、danger-full-access/never、capi 自有环境/sudo root。

已从实际 docs/README 唯一链完整实读要求/DELIVERY/PM_INDEX、当前领域/直接#1731、本轮两 archive及按动作 GITHUB/CODEX；STATUS仅当前协调/主链缺口/保全、archive索引只本轮入口/维护。完整适用 PRODUCT中心应用/两层限制/计数、ARCHITECTURE总体/Node owner/单配置/依赖、N08-F06/F07/N07-F04及直接 Running/F01/F05/shared 合同、真实 provider/caller与 ProductionSummary/revision producer/受控 Start均核，截断定向补读，不以blob代全文。actual caller仍仅测试。Reference自行实读Xray-core5ca6f4b7/run73–108及1Panel e7ef3574/nginx132–170/utils241–260，局部safe.directory；采用各段事实分开与原cause，不扩恢复或第二状态来源。

Supervisor未合并#1738四global原样携带，初版工作/HEAD/start blob逐项相同见 `/work/xui/.local/pm08-next-1736/fresh-start.json`；新增六行源 `dd287b4fa8e01ffecc824a4202ba6298bada38a4` 已fetch/read并原样ff，源=实际HEAD。STATUS `084670480c4130e8a19e6f03d545964875da2d82`、archive索引 `683285e41770d379f2f742982546637b0e793fd3`、接续 `f38fe231d54733a0123d3dea87450b387e33e56d`、原文 `166367fb51d89a309df3346779849c329abfed3b` 的源/工作/HEAD一致；持久handled457原摘要简写笔误以本处完整blob和 `global-launch-sync.json` 为准。

唯一[冻结任务](workers/n08-f06-record-stage-1736.md)选择原三个记录点的最薄投影，不重做writer/恢复或合包完整Apply。最小证明只在现有ProductionSummary补record断言，已有SQLite applied/unchanged/restored写错及真实F05/双Start场景够用，不新增场景/状态来源/业务删除/债。CompiledNode seeded、受控Start不称生产systemd/Agent。本片已完成独立固定验收，PR 合并及资源终态见 tracking #41。

唯一正式 `WORKER-PM08-1736` 已从 clean detached冻结 `f6f885049e4eafd3d3d8a4ce40c289e8e6dcb3b4` / task blob `d7a6f365c0cc91828b6d089193ee747c885f268f` 在 `/work/xui/.worktrees/pm08-n08-f06-record-worker-1736` 非空启动；thread `01a0f543-38c7-7f52-80b5-4923e44994f4` / 首 turn `01a0f543-39a7-7322-adf9-a3a59f3fa9bd`。App Server/turn_context双核 gpt-6.1-sol/high、danger-full-access/never、assigned cwd；rollout落盘，跨provider列表已精确读回。创建仅一次，消息箱直接上级为本PM；初次文档取版已由Worker fresh报告并经本PM现场核，创建回执未作取得或交付证明。实际证据 `/work/xui/.local/pm08-next-1736/worker-created-result.json`、`worker-turn-config.json`、`worker-live-list.json`。

README-only源 `32631c1884f559d334dda0a5c599d5bf87e663b0` 已由Worker完整读增量并原树ff同SHA，handled459；README工作/HEAD blob `49b3b34957b0930be4903c598311433d5e19128f`。后续global源 `969673408db2c9a2573f6e406d6e3abfc0fecc31` 两文件完整实读，PM原样集成 `7b73742980ddbbcb2b6be85c24f15c797c77f499`，Worker原WIP保全后原样集成 `77ac1d253268c0a618eb8c26558a384b4167cccc`、handled461；STATUS工作/HEAD/source同 `9193863e554a09cd32cb194e859d91939c3b1dc8`，接续同 `2cd08a6efc3ba56904150715cea209088a4064d8`。PM逐项现场核，未扩合同或追加测试，精确证据 `global-freeze-sync.json`/`worker-global-sync-verified.json`。

Worker产品 `a95d76b6eeaadec64fbbc0a45b6967125520acee` 已原样集成为PM fixed `1bf4739dbdf1bcec50520a15945b0ce649470b04`，完整tree同 `808751d671cb4bea2aa3ff7957eb7c36feadcdbd`；生产/test/task blob分别 `778faeb667e37bb47caee6acadb171e47dde2194` / `e4b075b00d165fd87e69f65000048f98eae24a46` / `2bebb954fbd33717bb0caefe8760bc13aa0ff52e`。PM独立完整实读生产/断言/任务diff及原RunningRecord/FailureOutcome provider，候选失败record→restore→失败结果record真实顺序、第一/第二完整cause、恰四Detail/原指针持久语义符合冻结。生产仅插入41行，其余逐字保持；三路径、冻结全文前缀、gofmt/diff-check/本地引用PASS。

PM在fixed亲自Go1.27.1/官方Xray26.7.28运行原ProductionSummary：**1 PASS、0 FAIL、0 SKIP，9.631s**，执行前后HEAD一致/clean。只补现有record断言和旧索引，原七字段policy/准确CycleUsage8/累计raw、confirmed旧wire、7+7 F05/不同boot、total_changes15/成功running写3/StopStart11及原一次恢复保持。独立证据 `/work/xui/.local/pm08-next-1736/acceptance.json`/`pm-production-summary.log`。交付462已登记accepted；Worker原首turn自然completed/error=null/最后agentMessage.phase=final_answer，核验在 `worker-natural-final.json`。后续不为文档唤醒已交Worker，PR合并、精确归档/干净树回收与唯一分支终态见 [tracking #41](https://github.com/wcyws/xui/issues/41)。

Zcode: none（本片无新ReferenceID、相关稳定UI DTO/PM16 brief或PM15 formatter触发，Apply/限制执行禁投；Reserve287/288/289/292及四公开label已自然fresh核，初选/收口证据 `/work/xui/.local/pm08-next-1736/zcode-selection.json`/`zcode-close.json`）。相关catalog N08-F06五字段/MD邻接精确建议随实际产品交Supervisor，其他Function/调用边/owner保持。

### 固定验收 #1731：同次真实恢复公共阶段

直属 SUPERVISOR，任务 [#1731](https://github.com/wcyws/xui/issues/1731)/[tracking #41](https://github.com/wcyws/xui/issues/41)，唯一 [产品 PR #1734](https://github.com/wcyws/xui/pull/1734)/分支 `codex/pm08-n08-f06-next-1731`。原 assigned `/home/capi/.codex/worktrees/node-traffic/xui`首次 clean，初 HEAD `d248b6ad7ef8b39ac9e12e2e0b78fd7406c01b89`，产品基线 `8fb939b16eafb7490b526e2f2447517b4f0437e7`。PM thread `01a0f513-85ba-77b2-aa4e-bd34b49f0876` / turn `01a0f513-8686-78b1-af28-b4d03c3abf73`，App Server/turn_context双核gpt-6.1-sol/max、danger-full-access/never、capi自有HOME/CODEX_HOME/config/auth与sudo。

入口/要求/DELIVERY/PM_INDEX/GITHUB/CODEX、本轮两archive全文实读；本README1–164当前合同/直接前片与接口索引、PRODUCT中心应用/两层限制/清零、ARCHITECTURE总体/Node owner/单配置/依赖、完整N08-F06/F07/N07-F04及直接F01/F05/Running合同和真实provider/caller已分段核，截断补读。STATUS仅当前协调/主链缺口/保全，archive索引只本轮入口/维护，不冒称历史全文。真实caller仍仅测试，按现有Recovery选择[最薄restore片](workers/n08-f06-restore-stage-1731.md)，PM独占正式Worker创建/指导、独立固定验收、产品合并及领域/生命周期收口。

global初版四blob：STATUS `c96149531c1ce23417426d4baf8aaa3a95dfcf3a`、archive索引 `b2dc45412d65fc0fb5847f1e6e7145c9bdc6e800`、接续 `04d349540e0ef091a5b655454b18e8a0a66461c8`、原文 `02e0fe5ac4206af897e13e479ae7318c4811fa92`。未合并#1733增量源 `d923f9419c0e75d32ae644c6138b7ec85a17fad8`已fetch/read、原分支ff同SHA，该版STATUS `28c42ba1fea7dd9a6056637e373be3770ff8237c`/接续 `894cd360a9aad128319a03d45708c13f16ca140a`工作与HEAD相同，handled447；原文/索引保持。精确首次范围/blob在 `/work/xui/.local/pm08-next-1731/fresh-start.json`；global原样携带，不编辑。

后续纯global源 `47be9ffb986d9c903b2c95ee212a9714baaf1f73` 两文件完整增量已实读，PM原样集成为 `c209b3949d7b69005c241950716e6b3170ae8f57`；Worker在途fetch/read/cherry-pick实际 `11a0e5cc31078a84c6b67b1812844a5773d248a2`，handled451现场核STATUS工作/HEAD `b8fcedce7102563a37c41f60e6d4c6b19e21266c` / 接续 `7f96195962d4920ee27625d5135101fccebc244e` 与源/PM逐项相同。README-only启动版 `ae0b1ea527c193cff22d2a3e0704377f45e34eb9` / blob `f768270d7ec1e8e84f71a263ef195264587de7ce` 也已Worker原树ff并核handled448。原WIP保留、冻结/必要证明不变、不为同步加测试；精确证据 `/work/xui/.local/pm08-next-1731/global-freeze-sync.json`。

Reference fresh实读Xray-core5ca6f4b7/run73–108、1Panel e7ef3574/nginx132–170及utils241–260，采用单配置/检查、运行、保存和恢复分证，保真实cause。最小证明复用持久revision/Bundle→NodeDB/完整policy/准确CycleUsage8累计raw/F01/官方Xray/F05，仅补restore断言与真实后续restored writer拒写；受控Start不是生产systemd/Agent，CompiledNode仍seeded。Previous连续独占无mutation/同boot、unknown/unavailable空ID和confirmed选源、一次恢复/全部provider保持，无扩路/删除/新债。唯一正式Worker从clean detached冻结 `15ae8bb577acaf2f0df7fffae7d8ef5f15b90beb` / task blob `095ed8992b192c08f65eedffc0c8995ca2c1c307`，在 `/work/xui/.worktrees/pm08-n08-f06-restore-worker-1731` 非空创建；thread `01a0f51f-58ee-7f92-979b-b33290638eea` / 首turn `01a0f51f-59be-7f30-813b-a029c3e35be2`。App Server/实际turn_context双核gpt-6.1-sol/high、danger-full-access/never、assigned cwd及跨provider列表可见，rollout已落盘。

Worker产品 `414e6d52b1207b79ce359e3c358eb07c28960d7d` 已原样集成为PM fixed `e3d2b11922efd21d18c5867ec03771e4562ba2d2`；README-only通知与原交付452有竞态，原会话只取版源 `ed48ced2b75746aa92a5567b12e0de4c2ef54e0d` / 实际Worker `8f13ede7710c5befc6f0ca4b3c40458208a2e5a7` / README blob `8f16a69994faf2d05a3e3e4f0ed93ed7b59cba17` 后精确回执453、更新交付454，未追加测试。PM fixed和最新Worker完整tree同为 `18a6ab90be813f618bba4469238f818807688b48`；生产/test/任务blob分别 `60a8692e0be215b496ecf9b60add04500b204ecf` / `9daf9b31b54cddfef1af59ce77b31f40095b347c` / `e82f329881a10289498ecad497346ab94bf8770a`。PM独立实读diff/provider/任务与真实证据，delivered454已accepted；最新turn `01a0f524-499a-74e0-b53e-07f5d5bd2cdf`自然completed/error=null/最后agentMessage.phase=final_answer。后续不为文档唤醒已交Worker，合并/精确归档/干净树和分支终态见tracking #41。

PM在原assigned fixed头亲自执行Go1.27.1/官方Xray26.7.28 `ProductionSummary`，**1 PASS、0 FAIL、0 SKIP，9.676s**；前后HEAD不变且clean。生产仅20行restore投影，剔除逐字还原冻结文件。正常/检查拒绝/早错Recovery=nil不造restore；F05部分失败和双Start失败精确第二cause/真实阶段及部分事实，unknown/unavailable空ID；原applied writer拒写后restore succeeded，新增恰一个真实restored writer SQLite拒写仍保成功恢复、原应用与restored-record两个DomainError/SQLite cause、FailureRecorded=nil、两次7报告/不同boot/当前Plan与旧有效文件。精确命令只原候选及一次恢复、total_changes增量15、成功running写仍3；重开同库七字段policy/准确周期累计raw/confirmed旧完整wire/F05保持。gofmt/diff-check/三路径/冻结前缀/111个本地引用PASS；fixed到最终PR仅PM README，不因文档重跑旧矩阵。精确验收 `/work/xui/.local/pm08-next-1731/pm-acceptance.md`。

多轮通信与完成按DELIVERY自检，本片仍为Node owner单配置同次恢复事实投影，候选四阶段/一次FailureOutcome/全部provider/原Outcome-error-cause/metadata/Status/ID保持，无ownership或业务冲突。record/其余必要阶段、真实consumer/完整ApplyBundle与其他失败身份仍PM08后继，Agent/IPC/周期按原owner；跨路径catalog五字段及邻接后继建议交Supervisor，领域任务/README/Issue/PR与Worker收口由PM完成。

Zcode: none（fresh四公开label Issue/PR均空，Reserve287/288/289/292 OPEN；本片无新ReferenceID/UI DTO/PM16 brief/PM15 formatter，Apply/限制执行禁投）。

### 固定验收 #1726：同次匹配策略提交公共阶段

正式 `PM08-1726` 直属 SUPERVISOR，任务 [#1726](https://github.com/wcyws/xui/issues/1726)/[tracking #41](https://github.com/wcyws/xui/issues/41)，唯一 [产品 PR #1729](https://github.com/wcyws/xui/pull/1729)/分支 `codex/pm08-n08-f06-next-1726`。原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` clean，初 HEAD `c9dc8aa571ffa0b86366361e6bcb48f7ce3a51de`，产品基线 origin/main `f4e5268c58bf0c2244bad82b60af0ee2b6f1240f`；不改名重建。PM thread `01a0f4f1-c47a-7e71-99cf-ebda364581b1` / turn `01a0f4f1-c550-7db2-a2d2-58ce1c38fdb2`，App Server/turn_context 双核 gpt-6.1-sol/max、danger-full-access/never、capi 自有 HOME/CODEX_HOME/config/auth、sudo uid0及 GitHub wcyws 认证。

实读唯一启动链全文、PM08 当前领域合同/状态及直接 #1721/#1724；PRODUCT 中心保存与节点应用/两层限制/清零，ARCHITECTURE 总体/Node owner/单配置/依赖。正常 CSV/完整适用 N08-F06/F07/N07-F04/N08-F04/N03-F23/N06-F05/N06-F01 及直接 provider/consumer/共享 StageResult 已核；ApplyMatchedBundle 真实 caller 仍仅测试。自主冻结[唯一薄片](workers/n08-f06-apply-policy-stage-1726.md)，只公开已有同次匹配策略保存事实，不重复三个已交阶段或扩完整 Apply。

首次四 global blob：接续 `459484f6b49f7db8ff9266973a0347956ef9ac0d`、原文 `c4782dc9c867fa5e4f0ff486b3b31fb66988c42a`、archive 索引 `30d9a7ace640442f4cdfa6c566148a80fb6da6c5`、STATUS `778c2416d98f2a7e6f894e15d8696caced614876`。两份本轮 archive 全文实读；索引仅本轮入口/维护，STATUS 仅当前协调/未闭合主链/保全，不冒称历史全文。Supervisor 未合并 #1728 增量源 `297969ee5eb929c4c4018b1dc00f980ed0f7d737` 已 fetch/read 两文件变更、原产品分支 ff 同 SHA；当前 STATUS `70e7ff34c9a87f7cd7d6b357fec45cab3a02d608` / 接续 `af390a2de4bc544f2f2d833fb15eb7904b67e1da`，handled439。首次精确证据 `/work/xui/.local/pm08-policy-stage-1726/first-fresh.json`；global 不编辑。

Reference fresh 实读 Xray-core5ca6f4b7/main/run.go73–108、1Panel e7ef3574/nginx.go132–170/nginx_utils.go241–260，采用单配置/检查与运行及保存事实分开/真实 cause，拒绝忽略恢复写错/未经确认旧进程/锁/cache/restart fallback。最小证明复用持久 revision/Bundle→Node DB/完整七字段策略/准确 CycleUsage8累计raw/F01/官方 Xray/F05，在现有入口补一次真实策略拒写及后续 writer 阶段保持；受控 Start 不称生产 systemd/Agent。Previous 连续独占无 mutation/同 boot 原收据、unknown/unavailable 空 ID与 confirmed 选源、一次恢复均保持，无扩路/业务删除/新债。

唯一正式 `WORKER-PM08-1726` 已从含完整冻结任务/新版 global 的 `b685eb500a91d2b7c9561b9e6f535154c4327aec` / task blob `77c3380bdcc230a72c82a41a760cbf187e4ba00a`，在 clean detached `/work/xui/.worktrees/pm08-n08-f06-apply-policy-worker-1726` 非空 create。thread `01a0f4f9-be49-7f10-a8be-2be50c26ac37` / 首 turn `01a0f4f9-bf12-7f51-923c-49ce69f0d640`，App Server/turn_context 双核 gpt-6.1-sol/high、danger-full-access/never、实际 cwd/HEAD，rollout 存在且 modelProviders=[] 独立列表可见。首 fresh 与全部取版已现场核；delivery444经PM独立固定验收登记accepted，原turn自然completed/error=null且最后agentMessage.phase=final_answer。PM负责合并后精确归档及干净树回收，实际终态留[tracking #41](https://github.com/wcyws/xui/issues/41)；跨路径catalog五字段与邻接说明由Supervisor集成。

Worker 首次 fresh 和 README-only 源 `e2f1010efefe791f64da734c8a44bf5c1d7f3bbb` 已原树 ff 同 SHA，handled440 现场核 README `6e1094d824a7e3def0e251238e3ee7c521403fb0` / task `77c3380bdcc230a72c82a41a760cbf187e4ba00a`。global 两文档源 `b6fd5eeab1b2efafca59961c7241b4f828cf6b33` 已 PM 实读、原样集成为 `ffdfb616e02369f0de0ddf22e094b94f627ca2fb`，Worker fetch/read/cherry-pick 为 `ccf8044baadc9648555c86f8ec717f4379b09cd3`；handled442 的实际 HEAD/工作文件 STATUS `90083885812d50ca431e387ab7bcea9f313fc338` / 接续 `ee0b75972e30515eb206f11bb2c6cb21701beeb2` 与源逐项相同。message442 处理备注曾误抄完整 SHA，准确值以本段及 `/work/xui/.local/pm08-policy-stage-1726/global-freeze-worker-receipt.json` 为准；取版本身通过。冻结/最小证明不变，不为同步加测试。

交付前README-only源 `9da1faf7d27f5d6795fc3b19fc942c3c484d5769` 已由在途Worker完整fetch/read、原样集成 `e5fc7bd575e537525ce07c5346bba57e93d381a7`，README blob `fdff66605f971f2fdf27e7ea49f7f9cd35dfe2ed`，handled443；global两blob保持。本段最终PM验收记录发布时Worker已自然终态，无未完成依赖工作，不为文档重启Worker。

Worker final `133408a288b95a07d0eef837150bfbdb1fca20ce` → PM fixed `6b95dcfc36f13b8ecc9446c9dff881b62ced2256`，完整tree均 `dcc29369c1c03a74e6c6136dcb224db649863ac8`，生产/test/任务blob分别为 `7f8190145fd28f2fab94659c4c8e85b931c29716` / `4a1676193f71302874f7467485afbdd3ce229542` / `61f76a4eb72173b484e3c80c3676463b5dd502e7`。[PM固定产品独立验收](https://github.com/wcyws/xui/pull/1729#issuecomment-5922676956)：在原assigned fixed头用Go1.27.1/官方Xray26.7.28独立执行ProductionSummary，**1 PASS、0 FAIL、0 SKIP，7.932s**；gofmt/diff-check/允许路径/冻结前缀通过，生产扣除新增22行与原文件逐字一致。fixed→最终PR只更新本README，不改交付三blob；最终exact-head/merge值和生命周期实际回执留tracking。

新增一次真实singleton策略UPDATE拒写：当前完整七字段A16/候选A15可辨，原候选Install/F05成功、7条完整报告/0动作/真实boot；原SQLite/PM10/F04包装cause与部分事实、failed策略阶段保持。原一次恢复仍restored/旧ID，恢复7条报告/不同boot，重开保旧完整policy、准确CycleUsage8/累计raw与confirmed原wire；无候选source/成功running写入，total_changes差16及精确Stop/Start序列证明无额外执行。已有后续applied running writer失败仍第四阶段succeeded、整体failed/restored，保已提交策略、恢复事实和全部cause。原早错/unchanged窗口/F05部分失败/unavailable通过；恢复不混候选，成功策略阶段不证明整体成功或候选最终运行。实际caller仍仅测试，完整其余阶段/真实consumer/ApplyBundle(path)、其他失败身份记录及Agent/IPC/周期由原owner后继。

Zcode: none（本片无新 Reference manifest ID、适用 UI DTO、PM16 brief、PM15 formatter 触发，Apply/限制执行禁投；四 Reserve 的 fresh 具体回执留 tracking，不另找活/等待）。

### 固定验收 #1721：同次 F05 限制执行公共阶段

正式 `PM08-1721` 直属 SUPERVISOR，[Issue #1721](https://github.com/wcyws/xui/issues/1721)/[tracking #41](https://github.com/wcyws/xui/issues/41)，唯一 [PR #1724](https://github.com/wcyws/xui/pull/1724)/产品分支 `codex/pm08-n08-f06-next-1721`，原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` clean `3dac077b` 启动，产品基线 origin/main `b8e3e5d1`。PM thread `01a0f272-45e0-77c0-8d52-ff2dc1cc400d` / 原 turn `01a0f272-46c2-7181-b0ba-3dc221a7e789`，App Server/turn_context 双核 `gpt-6.1-sol/max`、danger-full-access/never、capi 自有 HOME/CODEX_HOME/config/auth 和 sudo0；未改 provider/daemon。

已实读唯一链全文及 PM08 当前领域合同/直接前片 #1716；STATUS 仅本轮当前协调/未闭合主链/保全，PRODUCT 中心应用/两层限制/清零、ARCHITECTURE 总体/Node owner/单配置/依赖与完整 N08-F06/F07/N07-F04/N06-F05/N06-F01 的适用合同和 CSV，现场核原 provider/caller/共享 StageResult。冻结时 ApplyMatchedBundle caller 仅测试、只公开检查与安装；同次候选 F05 已有实际 Report/FailurePhase。自主冻结[唯一最薄任务](workers/n08-f06-reconcile-limits-stage-1721.md)，让公共阶段消费这份现有事实，不新增执行或改 provider；Reference 实际 Xray-core5ca6f4b7 main/run.go73–108/command.go125–148、1Panel e7ef3574 nginx.go132–170/nginx_utils.go241–260，采用单配置/分别确认与真实 cause，拒绝忽略恢复写错/未经确认旧进程/锁/cache/restart fallback。

本轮四 global 与启动 3dac 实际 blob 已逐项核验：STATUS `3b8d7fd2cca5a55ec92ed3be00c668c58f133c23`、接续初版 `edbd1c3477b34050e18276668781bfbca6f5dfa0`、本轮原文 `669aa578f0158417115d48909d55cfcc49587f8e`、archive 索引 `6abd9db3b91f874cec78417cd65e96efc116c585`。两本轮 archive 全文已实读，索引仅本轮入口/维护；blob 核验不冒称全文。未合并增量源 `a8199c733a649a2bc027e2d2072fc1873219ae82`/PR#1723 已 fetch完整实读并在产品分支 ff 集成为同 SHA，接续实际工作文件/HEAD blob `400ac598052642c250bc882f6aa1c02fba09d04f`；ack428误抄完整值已通过 handled429纠正，取版本身通过。首次精确证据 `/work/xui/.local/pm08-reconcile-1721/first-fresh.json`。

唯一正式 `WORKER-PM08-1721` 已从冻结 `66ed6e6d1bf0d7db03f080f428a4b472bda49658`/task blob `8fa8b9c9c600e8e6d860f5d010250da8d8f2dc18` 分配 clean detached `/work/xui/.worktrees/pm08-n08-f06-reconcile-limits-worker-1721` 并非空 create；thread `01a0f27a-797c-73e2-a3de-16b65099d053` / 首 turn `01a0f27a-7a51-75a2-85e9-72b5f36cc160`，App Server/turn_context 双核 `gpt-6.1-sol/high`、danger-full-access/never、actual cwd/HEAD、rollout存在且 modelProviders=[] 独立列表可见。PM 独占指导、固定验收、合并与生命周期。最小证明复用持久 Controller revision/Bundle→迁移 Node DB/完整七字段策略/准确 CycleUsage8/累计raw/F01/官方 Xray/F05 的现有入口，仅补本阶段及一次真实 F05 部分写错；受控 Start 非生产 systemd/Agent。Previous 原收据连续独占/无 mutation/同 boot，unknown/unavailable空 ID、confirmed选源、一次恢复与全部 cause 保持，无业务删除/新债/扩路。跨权限 catalog 精确建议交 Supervisor，README/本任务互链。

2026-10-01用户“继续”后，原 PM 首 turn 和 Worker 首 turn 的额度403失败均保留原链；PM 实际续 turn `01a0f4d9-abae-71b2-9253-475bd0afeb01` / Sol/max，Worker 实际续 turn `01a0f4da-9be4-7482-ba5d-d86b4681f605` / Sol/high，AppServer/turn_context双核完全访问/never；未新建替代 Role 或探测额度/改 provider。README-only 源 `bbf3dfa04c71d97b3dc66009c32dcec812de8a87` 已于 Worker 原树实际集成为 `ff2cdb7fce863eb446a2ba9a6669962a98f93b7f`，README blob `c90c53417c91a2511c79296363771ab6d0489e50` / task `8fa8b9c9c600e8e6d860f5d010250da8d8f2dc18`，handled434恢复后现场核，不重复取版。global 源 `97d4aa7e317a58a300835875e5f261d973f128da` → PM `ce855baa174c04de1420d2ca0da5f712448803da` → Worker `03f233fd8eb7def5cb2285fe5df16f8b82eb0ae3`；源 `1c1c1a64139ecf4ccdb4e42e151e4d9c47b06e32` → PM `3750f04540412a96e13e8e7bdda69d31a2ed73dc` → Worker `5e5318e13e6dbf8e0d7f904319c4d37d7117325c`，仅owner纯文档原样集成。最终 STATUS `ff12f7d6f6f9b9d2739643cde1ca681d3506851b` / 接续 `a3d48e59ec41921859d0a72ee7af23730cfb6bd8` / 本轮原文 `077621af41604c75d58e0b07f150b5f1a1e91cde` 与工作文件/HEAD同源，handled435已PM核。冻结与最小证明未变；README-only源 `59ba2582d72692222d129875f77a04521d0e5a13` → Worker实际 `6e29739fd7b200f6334ab3da2408e253e4ad6768`，README blob `5c7ff2791cc31cb5ad3a2a523705a92322c0c434` 同源，handled436已现场核。

Worker 最终 commit **`328ba969697cbd221fa6e349b13e7da414858d5a`** 原样集成为 PM 固定 commit **`a4fce33bc3dbe908b6df5324217bfb6d6ff55785`**，实际 tree 均 **`f1caa35856d95616a349b448f69c54f549a2e404`**；生产/test/任务三个 blob 为 `356937021ce7dc41eabd14f633fc7f60df566573` / `d5b11d6885f6587432d434ed10deb3a6ed21fa91` / `38122993de5b0fae0915353e61156ae3e54ad459`，逐项相同。[PM 固定头独立验收](https://github.com/wcyws/xui/pull/1724#issuecomment-5922286055)通过后，delivery437已 accepted；定向 RPC 核原恢复 turn 自然 completed/error=null，最后一项为 final_answer。最终 README 由 PM 整理，不唤醒已交 Worker；产品 final/merge、精确归档和资源实际终态由 tracking #41 续记。

PM 在原 assigned 树 fixed HEAD 以 Go1.27.1/官方 Xray26.7.28 执行 `TestApplyMatchedBundleProductionSummary`，**1 PASS、0 FAIL、0 SKIP，test6.11s/package6.119s**；gofmt/diff-check/允许路径/文档引用通过。复用持久 Controller CreateRevision/BuildMatchedPolicyBundle→迁移 Node DB/完整七字段策略/准确 CycleUsage=8、累计/raw/F01/官方 Core/F05；既有 harness 的 CompiledNode 为 seeded 对象，不称完整编译器。成功候选三阶段、F05 0动作/7报告；新增真实 SQLite inbound F16 拒写发生在4条client提交后，候选与原一次恢复各保4条报告/不同真实boot，total_changes差8。阶段 failed 的 Error 等于原 application 分支，含 F05 包装与 SQLite 原因；原候选/恢复两 cause、unknown/空ID、旧confirmed选源及零running/source新写保持。后续applied writer真实拒写时，候选F05已Complete/7条，阶段仍succeeded，原restored/旧ID、恢复报告与cause保持。早错/未实际F05无第三阶段；命令/动作/写数和一次恢复、重开当前完整策略/准确计数/累计raw/原7条F05/完整原wire认证保持。受控 Start 隔离宿主，不代表生产 systemd/Agent。未重跑旧矩阵，无业务删除/扩路/新技术债。

实际直接调用仍为 `result, err := deploy.ApplyMatchedBundle(ctx, input)`，真实 caller 只有测试。读公共 `check-config`、`apply-config`、`reconcile-limits` 时同时保留整体 Apply、Outcome 和原 err；候选限制阶段成功不证明整体成功或候选最终仍运行。原 Report.RevisionID 标记同次F05实际调用，Complete只确认这次限制；Detail仅原revision_id/complete/Actions与Recorded长度及非空CoreBootID。后错不反写、Recovery.F05不混候选。Previous只用真实成功收据/连续同一独占窗口/无Core-config mutation/同boot，不作为持久跨调用身份；unknown/unavailable不补旧ID、不覆盖confirmed恢复选源，前链无manifest请求字段空是已知边界。其余必要阶段、真实consumer、完整ApplyBundle(path)、其他必要失败身份/记录和Agent/IPC/周期由原owner后继。

跨路径 catalog 由 Supervisor/global#1722/#1723 owner 按[精确建议](https://github.com/wcyws/xui/issues/1721#issuecomment-5922294221)（本地原值 `/work/xui/.local/pm08-reconcile-1721/catalog-advice.json`）的 N08-F06 五字段及相邻后继说明收口；本产品不自行改 catalog。其他CSV字段/Function/owner/ID/points、807原调用边、N08-F07/N07-F04/N06-F05/provider/shared/API_COMMANDS保持。唯一 Worker 产品仅三个允许路径，最终PM只整理本README；获准global提交原样保留。

Zcode: none（本片没有新Reference ID/UI DTO/PM16 brief/PM15 formatter触发，Apply/限制执行不可投递；收口fresh证据和Reserve287/288/289/292实际状态仅在tracking，不另找活或等待）。

### 固定验收 #1716：同次实际 apply-config 公共阶段

正式 `PM08-1716` 直属 SUPERVISOR，[Issue #1716](https://github.com/wcyws/xui/issues/1716) / [tracking #41](https://github.com/wcyws/xui/issues/41)，唯一 [PR #1719](https://github.com/wcyws/xui/pull/1719)、分支 `codex/pm08-n08-f06-stages-1716`；原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` 收口后 clean detached 保留交 Supervisor。PM thread `01a0f24f-bd47-7762-8009-9e3ad5ae2f0b` / 首 turn `01a0f24f-be1e-7281-bf45-17459739fe5f`，App Server/turn_context 双核 `gpt-6.1-sol/max`、danger-full-access/never、capi 自有配置认证及 sudo root，启动 clean `7602f896`，产品基线 origin/main `97dc3b36`。

已实读唯一链、当前产品中心应用/两层限制/清零、架构总体/Node组织/单配置/依赖，完整 N08-F06/F07/N07-F04、真实安装/失败/恢复/provider 与共享 StageResult、现有 producer/harness、固定 Xray-core/1Panel 源码。启动公共仅 check-config，在 `318205ae338df5e85622abb4f644f6c795b58fbe` 自主冻结[一个 apply-config 最薄片](workers/n08-f06-apply-config-stage-1716.md)；PM 独占正式 Worker、指导、固定验收、合并与生命周期。多轮通信后重核职责/spec/框架与范围，仍仅两个 deploy Go 文件、本任务及领域 README，无 provider/shared/schema/go.mod/Agent/IPC/周期产品改动，无新债或业务删除。

唯一正式 `WORKER-PM08-1716` 从冻结 `318205ae` 分配 clean detached `/work/xui/.worktrees/pm08-n08-f06-apply-config-worker-1716` 并非空 create；thread `01a0f259-e8f8-7ce2-9e4f-e8303ec8f6d8` / 首 turn `01a0f259-e9f2-7da1-93e8-18f4e71b50c7`，App Server/turn_context 双核 `gpt-6.1-sol/high`、danger-full-access/never、实际 cwd/HEAD、rollout及 modelProviders=[] 独立列表；首次完整合同/Reference阅读回报已核。Worker 最终 commit **`6cf4d7abf25d588f220c166393b84a8f012d3e21`** 原样集成为 PM 固定 commit **`9b5ad6cb8d7b53ca55d730c01fd8e01bbb0992f2`**，各自 tree 均 **`154699e19835a0f6e5b9a908736a43f7c21c2c8b`**；生产/test/任务 blob `455b06833a02f141f71939b922cffcb5d608b39f` / `eb62adcbd846292ed7ceca4082b0218115b246db` / `8f9e35cefcc4a28b90572d6067ce3aaef20f345c` 逐项相同。[固定头独立验收](https://github.com/wcyws/xui/pull/1719#issuecomment-5911733670)后 delivered425 已 accepted，原首 turn 自然 completed/error=null/最后 final_answer 已精确核。最终 README 不再唤醒已结束 Worker；final/merge、精确归档及干净树回收实际终态由 tracking #41 续记。

PM 在原 assigned 树固定头以 Go1.27.1/官方 Xray26.7.28 执行 `TestApplyMatchedBundleProductionSummary`：**1 PASS、0 FAIL、0 SKIP，4.419s**；gofmt/diff-check/允许路径及任务/README引用通过。复用真实持久 Controller revision/Bundle→迁移 Node DB/完整七字段策略/准确 CycleUsage=8、累计/raw/F01/官方 Core/F05；成功为 check-config + apply-config，旧拒绝/缺binary/缺Bundle保持原检查或 nil。新增一次真实 applied writer SQLite trigger 后错与一次旧源恢复，安装阶段仍 succeeded；原候选及恢复 Start 双失败仅候选阶段 failed，Error 等于 Join 第一 application 原分支，两个原 cause 保持。准确动作/写数、重开 confirmed 选源/完整未过滤原 wire认证身份、当前完整策略、计数及七条 F05 保持；本片无新增产品执行动作。受控 Start 不是生产 systemd/Agent。

直接调用仍为 `result, err := deploy.ApplyMatchedBundle(ctx, input)`；读取 `Apply.Stages` 时同时保留 `Outcome` 和原 `err`。apply-config succeeded 不证明整体成功或候选仍运行；恢复事实只在 Recovery，后错不反写前阶段。Previous 仍限原样成功收据/连续同一独占窗口/无 Core-config mutation/同 boot；unknown/unavailable不借旧行补ID、不覆盖恢复选源，早期无 manifest 请求字段空是实际边界。当前真实 caller 仍只有测试；其余必要阶段、实际 consumer、完整 ApplyBundle(path)、其余必要失败身份/记录及 Agent/IPC/周期由 PM08 和原 owning Role 接续。

启动四 global 实读与 blob 核验分别记录：HEAD `7602f89632e1466c6d9af269b9d38cdd74d37354`，STATUS `04c649aa3b1ec526a14ad26348d9894035032c0f`、接续 `8bd6a38db405608b744e079f987026cb5739baa2`、本轮原文 `a556e982a0a722f8858e108fc7d61ba647906b48`、archive索引 `5027fd745f0b7f7780cd38219a94178c58b4f5b0`。STATUS读本轮协调/主链/保全、接续与原文全文、索引本轮入口/维护；不以blob核验代替实读。源 `c7713f34` 原样 ff 同 commit，STATUS `873ebebd` / 接续 `2d6b7467` 同源，handled420。后续源 `ca4e1e34` / `b500075f43aecd8306807ec8237192adeada01e9` 已 fetch实读并原样 cherry-pick为 PM `95551136` / `0a926672eb52710c4570e0b3b5b4527f8541a094`，handled423；STATUS `caf4794d5b479ae925cec65620972f47dbc80b9b` / 接续 `2f7ecb2353b3ba64f762fd1bdf1447c1effe9827`。仍在途 Worker 已取得实际 `72d1d3b9` / `6596a89cb3c8e5082b26d5e3d8f4e9215537cb0f`、两blob相同并核handled424。README发布源 `4d35c84c` → Worker实际 `b3d51cac` 同blob；ack421集成SHA初误写源SHA已更正并现场核验。跨路径 global/catalog 由 Supervisor 维护，本页与唯一任务互链。

Zcode: none（本片无新 Reference ID/适用 UI DTO/PM16 brief/PM15 formatter 触发，Apply/恢复禁投；四公开 label 队列及 Reserve287/288/289/292 的 Function 收口 fresh 状态见 tracking #41）。

### 固定验收 #1711：公开同次真实候选检查阶段

正式 `PM08-1711` 直属 SUPERVISOR，[#1711](https://github.com/wcyws/xui/issues/1711) / [tracking #41](https://github.com/wcyws/xui/issues/41)，唯一 [PR #1714](https://github.com/wcyws/xui/pull/1714)、分支 `codex/pm08-n08-f06-consumer-1711`。原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` 启动 `98efeadd`，clean、未复用其他 native 树；PM thread `01a0f22e-d93a-7fe3-b04c-e0585b289fd9` / turn `01a0f22e-da19-72c3-8a51-c97036217ce1`，App Server/turn_context 双核 `gpt-6.1-sol/max`、danger-full-access/never、capi 自有 HOME/CODEX_HOME/config.toml/auth.json 及 sudo root。提示串 `/home/capi/.codex/config/auth` 实际不存在，保持真实 `/home/capi/.codex` 环境和 provider/daemon。

唯一链、当前 PRODUCT/ARCHITECTURE、完整 N08-F06/F07及直接 provider、共享 StageResult、真实 caller 与 Reference 已实读；仅测试 caller、Stages=nil 是真实缺口。自主冻结 `7fd1d8abaf45eed73915a4b2a76025de45445086` 的[最薄合同](workers/n08-f06-check-stage-1711.md)为现有入口的 check-config 阶段，不叠 wrapper、不改 provider 或共享 owner。由 PM 独占启动/联系/指导/返修/固定验收/合并/归档，Supervisor只高层核已提交成果。必要证明复用现有生产 revision/Bundle/Node DB/官方 Xray harness，不重做旧矩阵。

唯一正式 `WORKER-PM08-1711` 已由 PM 从上述冻结提交分配 clean detached `/work/xui/.worktrees/pm08-n08-f06-check-stage-worker-1711` 并非空 create。thread `01a0f237-26c5-7ae1-8c82-f8b3a3193e07` / 首 turn `01a0f237-27de-7d53-8823-cb94c48da58a`，App Server/turn_context 双核 `gpt-6.1-sol/high`、danger-full-access/never，rollout存在、实际 cwd/HEAD 与跨 provider 独立列表可见。首次完整合同/Reference实读回报已核。Worker最终 commit `a3335af6dc2bfab54f1e3469ff2be3bd567682a1` 原样集成为 PM固定 commit **`b99f81be787bfd36d8580f06a5024f38daab1321`**，各自 tree 均 **`763dda857ac3fc498c1d834bfdc019d88d4984d2`**，生产/test/任务 blob `e58daad9` / `c22e8ef6` / `a4b5d86c`逐项相同。delivery416已 PM独立验收 accepted；原首turn自然 completed/error=null/最后 final_answer 已精确核。合并、精确归档与干净树终态见 tracking #41。

PM [固定独立验收](https://github.com/wcyws/xui/pull/1714#issuecomment-5911074132)：实读入口、直接验证与真实provider链；在原PM树固定 b99f81be，用持久 Controller revision/BuildMatchedPolicyBundle→迁移NodeDB/完整七字段策略/准确CycleUsage8/F01/官方Xray26.7.28/F05 经现有入口定向 **1 PASS、0 FAIL、0 SKIP**（2.70s/package2.707s）。核心断言包括成功检查、官方exit23拒绝及unchanged writer Join两cause、缺binary时实际checker未启动且没有exit_code/零Stop、缺文件前错Stages=nil、候选检查成功后两次真实Start失败且只恢复一次，检查阶段仍succeeded而整体failed/unavailable。原重开confirmed行/完整原wire认证来源/current policy/周期累计raw/7条F05及命令/写数保持，gofmt/diff-check通过。所有旧FailureOutcome/运行记录/恢复/来源和provider逐字节保持，没有新增执行、状态或共享owner，不重跑旧矩阵。

下游读 `result.Apply.Stages` 时，只把这一项解释为本次候选检查；阶段成功不等于整个Apply成功，仍消费原整体Status、Outcome和error。恢复检查不混入本次阶段，stdout/stderr与全部Join cause仍由原TestResult/error取得。Previous连续同一独占窗口/无mutation/同boot保持；unknown/unavailable不补旧行或覆写旧confirmed恢复选源。后继PM08继续其余必要阶段及N02-F09真实consumer/完整Apply-Agent-IPC/其他失败身份记录，周期F12仍相应owner。受控Start隔离宿主，不证明生产systemd/Agent，无业务删除/新债/扩路。catalog精确建议交Supervisor：N08-F06 output/responsibility/state_contract/debug_event/test及对应FUNCTION_CONTRACTS更新此真实阶段边界；input/ID/owner/points/调用边、N08-F07 writer和所有provider不变，API_COMMANDS不报deploy.apply就绪。

启动四 global 指定范围实读与 blob 核验分别完成：STATUS `3ac431b2`、接续 `f95269f3`、本轮原文 `30b17e1d`、archive新索引 `918aa652`；Supervisor 纯 global 源 `da962381` 已实读原样集成 `43bdbf39`，STATUS `38717a4f` / 接续 `0868ba67` 同源，回执411。后续源 `8834b4d0`→PM `53fbc250`→当时未完成Worker `075a4793`，两blob `849b0a11` / `cd77279f`现场同源，handled415已PM核；README-only源 `7ac3a5e5`→Worker `db5fd449` / blob `a142796e`已核，首回执误写同SHA由Worker status/任务证据及PM现场纠正，实际取得blob保持。global/catalog仍由Supervisor独占；已交付且自然结束Worker不为最终README再唤醒。本页及本片任务互链，既有接口/证据保持。

Zcode: none（未触发且不可投）：四公开 label 与 Reserve287/288/289/292 已 fresh 核，本片无新 manifest ID/适用UI DTO/PM16 brief/PM15 formatter，Apply/恢复禁投。

### 固定验收 #1706：外层汇总结果直接消费

新正式 `PM08-1706` 直属 SUPERVISOR，[#1706](https://github.com/wcyws/xui/issues/1706) / [tracking #41](https://github.com/wcyws/xui/issues/41)，唯一 [PR #1709](https://github.com/wcyws/xui/pull/1709)、分支 `codex/pm08-n08-f06-next-result-1706`。assigned 原 node-traffic native 树明确保留复用，启动 `1ca9957e` / main `a0eab016`，fresh clean、实际 PM `gpt-6.1-sol/max`、danger-full-access/never、capi 自有环境与 sudo root；thread `01a0f217-b826-75c1-849e-c41d0ae78900` / turn `01a0f217-b8e2-7741-bcb7-caf3f2deecb0` App Server/turn_context 双核。

已按唯一链读适用产品/框架/完整 Function、真实前链/repo/源/caller 与 Reference，冻结 `55212b506a3bbc2a0775d9d70e2b2a6e11478f9b` 的 [最薄产品合同](workers/n08-f06-apply-result-1706.md) 为一次调用及公共汇总消费。原 unknown/unavailable 单例不携 running ID，直接覆盖会切断 ReadCurrentBundle 的旧确认源选择，故不改 repo/schema 或新增状态 owner。PM维护本领域/任务/下游索引；精确 catalog 建议交 Supervisor。

唯一正式 `WORKER-PM08-1706` 从上述 clean detached 冻结在 `/work/xui/.worktrees/pm08-n08-f06-apply-result-worker-1706` 启动，thread `01a0f21d-e175-7220-940a-fb430fb49096` / 非空首 turn `01a0f21d-e259-7e32-9b59-b839d26e22d1`。App Server/turn_context 双核 `gpt-6.1-sol/high`、danger-full-access/never，rollout存在、cwd与独立列表可见；首核及指定完整合同/Reference实读报告已核。Worker代码 `04a299d2` / 最终任务证据 `f6cfbd9a` 原样集成为 PM `c2a31181` / 固定 **`489921798b6f623fd5f28003af726472921d7f96`**，最终 Worker/PM固定 tree 同为 `c34a870401a7f188f7df3646411fec71549790fa`，生产/test/任务 blob `9896c84b/9878e266/6173ee0f`逐项相同。delivery408 已由 PM accepted；原 turn 精确核自然 completed/error=null/最后 final_answer，合并/归档/干净树终态见 tracking #41。

PM [固定独立验收](https://github.com/wcyws/xui/pull/1709#issuecomment-5910534695)：实际读34行新服务/323行验证与真实 producer/provider链，生产 Controller CreateRevision/BuildMatchedPolicyBundle不同持久revision/JSON/wire→迁移NodeDB/完整七字段policy/准确CycleUsage8/F01/官方Xray26.7.28/F05经新入口定向 **1 PASS、0 FAIL、0 SKIP**（2.63s）；gofmt/diff-check通过。官方exit23拒绝缺收据unknown、同成功收据/连续窗口/同boot unchanged/failed；真实SQLite writer错仍保observed旧ID、nil FailureRecorded与原两cause；早期文件错元数据空；两次实际Start失败仅恢复一次后零PID unavailable/空ID/failed，旧持久行不被当成正在运行。命令/写次数无额外动作，重开旧完整源/wire、当前policy、cycle/累计/raw和七条F05保持。旧FailureOutcome/RunningRecord/Restore/ReadCurrentBundle与基线逐字节相同，不重跑旧矩阵。

下游直接消费：`result, err := deploy.ApplyMatchedBundle(ctx, input)`；读取 `result.Apply` 的同次汇总时同时保留 `result.Outcome` 和 `err`。unchanged/restored/FailureRecorded非nil仍为失败，记录写错的nil指针不抹掉已观察运行ID；unknown/unavailable空ID不可用旧行猜填。`Previous`只沿#1701原成功收据/连续独占窗口无mutation合同；本入口不缓存或生成它。前链尚无manifest的请求字段空；#1706当时Stages=nil，现#1711仅公开真实候选check-config，其他具体阶段/部分事实仍在Outcome/cause。完整逐阶段wire/ApplyBundle/Agent/IPC/其他必要失败身份记录和周期F12仍后继。受控Start只隔离宿主，不证明生产systemd/Agent，无新扩路/业务删除/债。catalog N08-F06字段及N08-F07交叉说明建议见#1706终包，由Supervisor owner处理；同Function内部消费不增调用边/Function/points。

global [#1708](https://github.com/wcyws/xui/pull/1708) 四文件在启动 `1ca9957e`：STATUS 当前顶部、接续/本轮原文完整与新 archive 索引项已实际读；四 blob `31ab1477/12651b97/e9632eec/604d87db` 与源相同，全文读取和 blob 核验分别记录。后续纯global源 `6bbc2319` 原样集成 PM `69358664` / 未完成Worker `76807e82`，两blob `5563da58/494091a8`现场同源；README-only `751525ec`→Worker `4298e435` / blob `e9e31cae`实际同版，handled403/406已PM核。四global仍Supervisor独占，最终文档不唤醒已交Worker。Zcode: none（Reserve287/288/289/292 无本片新 manifest ID/适用UI DTO/PM16 brief/PM15 formatter 触发，Apply/恢复禁投）。

### 固定验收 #1701：真实成功收据后的检查拒绝结果

新正式 `PM08-1701` 直属 SUPERVISOR；[#1701](https://github.com/wcyws/xui/issues/1701) / [tracking #41](https://github.com/wcyws/xui/issues/41)，唯一 [PR #1704](https://github.com/wcyws/xui/pull/1704)、分支 `codex/pm08-n08-f06-failure-result-1701`。assigned 原 node-traffic 树保留复用，启动 `18e5529f`；实际 `gpt-6.1-sol/max`、danger-full-access/never、capi 自有环境。完整[任务合同与实施证据](workers/n08-f06-confirmed-unchanged-1701.md)冻结 `bb126b7dca8400a75c51744a286c23029250bf29`：只交检查真实拒绝后的身份配对和直接失败单例，不重做已交恢复片或扩大完整 Apply。

唯一正式 `WORKER-PM08-1701` 从干净 detached `/work/xui/.worktrees/pm08-n08-f06-unchanged-worker-1701`、冻结 `bb126b7d` 启动；原生 thread `01a0f203-3838-7362-80de-71705670e596` / 首 turn `01a0f203-391a-7760-9bf9-765c7242b6b9`，App Server/turn_context 双核 `gpt-6.1-sol/high`、danger-full-access/never，rollout存在、独立列表可见。README-only `820041b7` 已由其 fetch/read/原样集成为 `1a00d361`，blob `9bf28673`一致。纯 global 初始四文件实读进入 `18e5529f`，源 `3e5b03cc` / `a638c859` 分别原样集成为 PM `4add4798` / `d09f95d6` 并进入冻结；最新源 `ca03a1de` 原样集成为 PM `9b9d6126`、未完成 Worker `4b2996a2`，STATUS/接续 blob `4f9e1986011b56b81995c7068af1d078e46be9b6` / `adb0387b14025662e8924945400a6ac284be86ea`一致，handled398/400。PM未合并global，后续最终文档不唤醒已交付Role。

Worker 产品 `2c0d4f197c04f539eba182f7df1ffc8494b85d6c`、最终任务证据 `4e5647edb6b620b5a929197a476f539042d091bc` 原样集成为 PM `f8cf61fd` / 固定验收 **`d64512ea9ed2c41356a2cf74dd9a992ef4aba8d7`**；双方 tree `210ed858f6f0bf4824b0a3bc7f44d199e1af6e41`、生产/test/任务 blob `ccfcbc26` / `f8468bc6` / `eab93fb8`相同。PM [独立验收](https://github.com/wcyws/xui/pull/1704#issuecomment-5910096106)在该头用官方 Xray26.7.28/5ca6f4b、生产 Controller CreateRevision/匹配Bundle、迁移Node DB、完整七字段策略/准确CycleUsage8/F01/Install/F05，经现有入口定向 **1 PASS、0 FAIL、0 SKIP**（1.81s）；gofmt/diff-check clean。真实同boot检查exit23拒绝保存恰一次新requested/旧running/unchanged/failed；缺收据正PID和真实重启后旧收据为unknown，真实Get/boot读错与SQLite写错保cause/已观察事实及原行，关库重开核当前策略、周期/累计/raw、七条F05报告与旧源保持。原成功/前错/恢复/不可用观察/restored writer块逐字节保持。delivery401已PM accepted，原turn自然 `completed/error=null/final_answer`。产品合并、精确归档与干净树终态见tracking #41。

下游接口：后继 PM08外层caller只在上述连续独占窗口内，把此前 `err==nil` 的原样 `RunningRecord` 放入下次 `input.Previous`；本次即使 `RuntimeState=unchanged` / `FailureRecorded!=nil` 仍返回原候选拒绝错误，不能当Apply成功。`FailureRecorded=nil`不否定已观察身份；现有N07-F01运行service/PM09读取同库 `requested=本次/running=旧/unchanged/failed`，读取本身不重新证明当前boot。N08-F06→N04-F10为新增真实读取边，catalog逐字段建议由[#1701终包](https://github.com/wcyws/xui/issues/1701)交Supervisor owner，不在产品PR改catalog。受控Start仅隔离宿主，不证明生产systemd/Agent；其他失败身份/记录、公开Apply/Agent/IPC、日常Core/maps及周期F12仍后继，无新债/业务删除。

Zcode: none（未触发且不可投）：本片不新增Reference manifest ID（Reserve287）、UI DTO（288）、PM16资产brief（289）或PM15 formatter（292）；Apply/失败恢复禁投。公开label/status与Reserve的现场查询证据留本轮Issue/tracking，不写动态队列数。

### 已交 #1693：恢复错误后的真实不可用观察

[#1693](https://github.com/wcyws/xui/issues/1693) / 唯一 [PR #1698](https://github.com/wcyws/xui/pull/1698) 的[任务](workers/n08-f06-unavailable-observation-1693.md)仅在现有 N08-F06 内部 `InstallMatchedBundleWithFailureOutcome` 中，候选检查成功且一次恢复返回错误后消费固定 `xray.service` 的真实 N04-F05 状态一次。MainPID 零时即时返回 `unavailable`/空运行 ID；正 PID 或状态读取错误保 `unknown`，读取错以 `phase=observe` 包裹并加入原应用/恢复两 cause。既有成功、候选前拒绝、恢复成功和 restored/failed 单例路径不变。本片不保存 unavailable 单例，旧确认行仍供恢复选源；最新完整策略、准确周期/累计/raw 与已有 F05 报告按实际阶段保持，完整身份判断、其他失败记录与公开 Apply/Agent 仍后继。

Worker 最终 `d452fa95cb62ed92719c3097f2410e3ce4b11db4` 与 PM 固定验收 `bd0cf341b1e74374fde81d2aafb343cb78e7dd65` 各自 tree `7f5d896ca0d6525c3d519b232b64cfb0ca732ba9` 相同，生产/验证/任务 blob `4d09456a`/`fad53b9b`/`cd55575b` 同版。[PM 独立验收](https://github.com/wcyws/xui/pull/1698#issuecomment-5883204857)用官方 Xray `26.7.28/5ca6f4b`、生产旧新持久 revision/Bundle、迁移 Node DB、当前完整策略、`CycleUsage=8`/F01/F05，经现有入口定向 **1 PASS、0 FAIL、0 SKIP**；真实双 Start 失败后零 PID、正 PID 未停与状态读取错三场景各保其证据，gofmt/diff-check clean。受控 Start 隔离宿主，不证明生产 systemd/Agent。Worker delivery #392 已 accepted；自然完成的续跑 turn、文档取版与最终归档/树终态由 [tracking #41](https://github.com/wcyws/xui/issues/41) 定位。

未合并纯 global Draft [#1697](https://github.com/wcyws/xui/pull/1697) 的最新源 `58f93009b9bf582c591099044dbbe7fa1a80f105` 已由 PM fetch/read，并仅将 STATUS、运行接续、本轮原文三文件原样集成 `3bc901a6`；三 blob `905f6f5e`/`9ca4e5f2`/`28217e1b`。Worker 在未完成时实际 fetch/read/集成到 `c625ea1e`，连同 PM README-only 启动版 blob `cedb9ea4` 均与 PM 版本一致，handled #390/#391；本轮用户手动交接要求不改变 #1693 合同，不新派后继。

### 前片 #1686：已验收的真实恢复失败记录

[#1686](https://github.com/wcyws/xui/issues/1686) / [tracking #41](https://github.com/wcyws/xui/issues/41) 的[任务](workers/n08-f06-restored-failure-record-1686.md)已在 N08-F06 现有生产内部入口交付必要的 N08-F07 restored 失败记录一步。`RestoreConfirmedConfig` 真实重建旧源并完成当前策略 F05 后，原入口才以本次请求 ID、旧运行 ID/实际 Core 元数据调用现有 `RunningConfigRepo.Upsert` 一次保存 `restored/failed`；成功才返回 `FailureRecorded`，仍保原应用错误。写错保原阶段/恢复事实和原应用、记录两个 cause，`FailureRecorded=nil`；旧 running 行在恢复选源前不覆盖。无孤立 helper、schema 或跨调用事务。N04-F05 快照没有加载的 revision 身份；真实 `unchanged/unavailable` 观察、其他失败记录、完整 Apply/Agent/IPC、日常 Core/maps 配对及周期/F12 仍后继。

正式 PM08-1686 thread 01a0e9b4-5783-7971-b400-5f5434216549 / 首 turn 01a0e9b4-585d-7ce0-ba50-fe19f71367c9 实核 Sol/max、danger-full-access/never、capi 自有环境及原 native assigned 树；唯一分支从 #1688 merge 07de4f575d8705192adbfff3ae9e8a9e567e46df clean 起步。唯一 [PR #1691](https://github.com/wcyws/xui/pull/1691) 冻结 436ebc1868acaccb6e7cf3300f91f830fff468b7，任务/README blob a0a7f9d301bc2dc7b39ecbb5681c1b12b1af9d5c / 9ce6b69d7a5295c2b6f7c95eb6b498684c595a3d；[#1686](https://github.com/wcyws/xui/issues/1686#issuecomment-5878008459) 与 [#41](https://github.com/wcyws/xui/issues/41#issuecomment-5878009985) 已公开冻结边界。

Supervisor Draft [#1690](https://github.com/wcyws/xui/pull/1690) 第一版源 9dadc94c0b59cbab5a4bf2d69e7473e137d7fc23 两纯文档已 fetch/实读并原样集成为 PM d66ccbb65d89e87bf198b3a7a2af7011e5f013ac，STATUS/接续 blob 9e4212f5de83fd6dd60ccd9970c7263a5743e3f8 / b73db0a783fe3bdf9a3baa853dc9bb2a8b604084。新增源 73fc9b1d9e822063f0448db72940bfa613015b23 已实读并仅将同两文件原样集成为 PM 7c7e9df5444aeb45a4e35902ca0d7a5ea00a22dd，最新 STATUS/接续 blob c888648fe47424bb451c45933b99330cbad4f67d / 5435fdbb41bef6ea0beabe324c3f90e6b70a2e32；无产品合同变化。

唯一正式 `WORKER-PM08-1686` 从 436ebc18 的干净 detached `/work/xui/.worktrees/pm08-n08-f06-restored-record-worker-1686` 启动，原生 thread 01a0e9ba-f361-7081-bf4d-96a1c6ba7481 / 首 turn 01a0e9ba-f435-7f30-935c-7fa8f5557793；create/result、rollout turn_context、live status 与指定 cwd 的独立列表实核 Sol/high、danger-full-access/never、冻结任务/README/两全局 blob 与 PM 发布版一致。第二版 global 源 73fc9b1d 已由 Worker fetch/read 集成为 b48ef9cd，PM README-only 18517882 已由其 fetch/read 集成为 72c896fe；PM 现场核 Worker STATUS/接续/README blob `c888648f`/`5435fdbb`/`1444d587` 与源一致，handled #379/#381。

Worker 产品及任务证据 `74944e0f0fd997e8f03b8c744006fa3d388ebf59` 原样集成为 PM 固定 head `ca38d25903510de79f5a694874d6adae8dcc4c06`，双方 tree `cb140658d51f03308ba523053a5e529bf8f66547` 相同，生产/test/任务 blob `2954e808`/`c9bf1310`/`bd3a2002`。PM [独立验收](https://github.com/wcyws/xui/pull/1691#issuecomment-5878115716)官方 Xray26.7.28/生产旧新持久 revision/Bundle/迁移 Node DB/当前完整七字段策略/准确 CycleUsage=8/F01/F05，经新入口定向 **1 PASS、0 FAIL、0 SKIP**，gofmt/diff-check clean。真实来源冲突后恢复旧源、新 policy/原计数、运行用户/boot/有效文件/七条 F05 与重开失败单例相符；第二次真实 SQLite applied/restored 写错保两个 cause、恢复事实和旧持久单例，`FailureRecorded=nil`。受控 Start 不证明生产 systemd/Agent。Worker delivery #382 已由 PM 接受，原 turn 自然 completed/error=null/最后 final；合并、精确归档与资源终态见 [tracking #41](https://github.com/wcyws/xui/issues/41)。派遣前四公开 Zcode 标签的 Issue/PR 队列均空，Reserve #287/#288/#289/#292 OPEN；本片无新 manifest ID/UI DTO/PM16 brief/PM15 formatter 触发且 Apply 禁投，Zcode: none（未触发且不可投）。

### 固定验收 #1679：同次失败恢复选择与真实内部结果

[#1679](https://github.com/wcyws/xui/issues/1679) / [tracking #41](https://github.com/wcyws/xui/issues/41) 的[冻结任务](workers/n08-f06-failure-outcome-1679.md)只纳入 N08-F06 一个内部入口及一份直接真实验证。实际成功链 `InstallMatchedBundleWithRunningRecord` 和恢复 `RestoreConfirmedConfig` 均已交；本片在同次错误后按真实候选检查结果决定是否恢复，并把旧运行行留作 `ReadCurrentBundle` 选源。前段成功链的策略提交事实保留；`CurrentPolicy` 从同库当前完整 singleton 读取，其他 Core/DB/F01/F05 输入复用同次安装输入；本片无额外策略写入、策略回退、计数清零、新 DB、重试或额外观察机制。完整 Apply 的 `unchanged/unavailable` 实际观察、N08-F07 失败 writer、Agent/IPC 与周期仍留后继，不以内部结果冒称业务 ready。

正式 `PM08-1679` 首 turn `01a0e994-2881-7801-ac4a-a111592cb884` 实核 Sol/max、danger-full-access/never、capi 自有环境和 assigned 唯一分支；从 #1681 基线 `f9438727` clean 起步。原冻结 `9e959904` 的策略/后继措辞由 `80691150` 原位澄清；Supervisor Draft [#1683](https://github.com/wcyws/xui/pull/1683) 的纯文档源 `b4a2b182`→PM `7447910b`、源 `c6731c4b`→PM `6267666c` 已 fetch/实读/原样集成，最新 `STATUS`/接续 blob 为 `91310e56`/`6bbedf7f`。唯一 `WORKER-PM08-1679` 在干净 detached `/work/xui/.worktrees/pm08-n08-f06-failure-outcome-worker-1679` 从 `6267666c` 正式启动，原生 thread `01a0e99d-e48e-7482-ac3f-1d4a474e9a3c`、首 turn `01a0e99d-e562-7d30-909b-359525fbaef9`；PM 核 create/result、rollout turn_context、live status 与独立列表，实际 Sol/high、danger-full-access/never、cwd/HEAD/detached 一致，冻结任务/README/两全局 blob 为 `1b06904e`/`60480a1f`/`91310e56`/`6bbedf7f`。Worker 随后 fetch/实读 PM README-only `af3edac2` 并集成为 detached `fd633dc2`，PM 现场核 README/任务/两全局 blob `e074cc3c`/`1b06904e`/`91310e56`/`6bbedf7f` 与源同版，回执 #371 handled。派遣点 fresh 八个公开 Zcode Issue/PR 标签队列均空，Reserve #287/#288/#289/#292 OPEN；本片无新 Reference ID/UI DTO/PM16 brief/PM15 formatter 触发，且 Apply 主线禁投，`Zcode: none（未触发且不可投）`。

Worker 产品 `6e946022`、任务证据 `3e87d46b` 已原样集成为 PM 固定产品 `12759bc7`、证据 `874f426c`；双方 tree 同为 `80486b2d`，生产/test/任务 blob `17cba1f5`/`d0c8db36`/`02a388ec`。PM [独立验收](https://github.com/wcyws/xui/pull/1684#issuecomment-5877596968)固定 head `874f426c`，生产 Controller revision/Bundle、同一迁移 Node DB、当前完整策略/准确 Counter/F01、官方 Xray `26.7.28/5ca6f4b` 与真实 F05 经新入口定向 **1 PASS、0 FAIL、0 SKIP**，`gofmt`/diff-check clean：官方 exit23 前错零 Stop/恢复且 unknown；新 revision 前段 Install/F05/策略/来源成功后真实 SQLite running 写错，保原阶段/cause/部分事实，旧行选旧原始认证源并按**已提交的新策略**重装/F05，结果仍有原应用错误且为 `restored`/旧 ID；运行配置/用户/boot/F05 报告与持久旧 running、新 policy、counter/raw 分证。受控 Start 不证明生产 systemd/Agent；完整 Apply 的 `unchanged/unavailable` 观察、N08-F07 失败 writer、Agent/IPC、日常 Core/maps 配对、周期/F12 均后继。Worker delivery #372 已 accepted，首 turn 自然 `completed/error=null/final`；精确归档与树回收在产品合并后核。

### 固定验收 #1672：旧已确认配置恢复与当前限制

[#1672](https://github.com/wcyws/xui/issues/1672) / [tracking #41](https://github.com/wcyws/xui/issues/41) 的唯一 [PR #1677](https://github.com/wcyws/xui/pull/1677) 交付 [N07-F04 恢复子片](workers/n07-f04-recovery-1672.md) `RestoreConfirmedConfig(ctx, ConfirmedConfigRecoveryInput) (ConfirmedConfigRecoveryResult, error)`。它在 caller 独占的应用窗口内，经生产 `ReadCurrentBundle` 取持久旧确认 revision 的未过滤完整原始配置；以**当前**同库七字段策略与准确 node 周期计数调用 F01；复用 `InstallEffectiveConfig` 的检查、Stop、唯一有效文件置入、Start；安装成功后向 F05 交同一旧源、当前 Plan、实际新 Core boot 与 API 重新施加限制。仅 F05 无错后 `Restored=true`；input/source/evaluate/install/enforcement 错保阶段、原 `%w` cause 和已发生的 provider 事实。旧 Bundle policy 不参与恢复授权，过滤文件不反造认证；最新策略与旧源错配由既有严格 provider 报错。恢复不写策略、counter/raw baseline 或 running state。

唯一正式 `WORKER-PM08-1672` 从冻结 `b02f93e1` 的干净 detached `/work/xui/.worktrees/pm08-n07-f04-recovery-worker-1672` 启动；原生 thread `01a0e97c-49e9-71e0-ac8f-32b3ca085d65` / 首 turn `01a0e97c-4ac0-7b93-952f-576bdbd34712`，实核 Sol/high、danger-full-access/never、capi 自有环境、指定 cwd/HEAD、rollout 和跨 provider 独立列表。其已 fetch/实读 PM README-only `c15dd2d3` 并 cherry-pick 为 detached `c5f72a63`；README/任务 blob `b1b0cfb5`/`34847bf0` 同版。Worker 产品 `bb5343b7`、任务证据 `d3b4a6cd` 已原样集成为 PM 产品 `97a1c321`、证据 `b1142cd9`；三个交付 blob 相同，双方最终 tree `b1a628359b501f8389784cfd3274167a058af151` 相同。delivery #362 已由 PM [固定产品独立验收](https://github.com/wcyws/xui/pull/1677#issuecomment-5877033368)并登记 accepted，原 turn 自然 `completed/error=null/final`。PM 在产品固定头用官方 Xray `26.7.28/5ca6f4b`、生产持久原始 Bundle/Node DB/当前七字段策略/准确 counter/F01/F05 复验 **1 PASS、0 FAIL、0 SKIP**，`gofmt`/diff-check clean：旧 Bundle 允许而当前策略拒绝的用户在真实重启后被过滤，原 wire 保完整认证，F05 七条报告/实际用户/新 boot 匹配；真实 SQLite F05 部分写错留下四条报告和新 boot，保 `enforcement`/cause 但 `Restored=false`。受控 Start harness 仅隔离宿主，不证明生产 systemd/Agent。

PM08-1672 原生 thread `01a0e975-dedf-7070-b649-36d4461a8eef` / 首 turn `01a0e975-dfaf-7a61-bc96-5f1d25c8be5f` 实核 Sol/max、danger-full-access/never、capi 自有环境、原 assigned 树 clean 基线 `e002dea3`。#1674 已合并四 blob 为 STATUS `afd0af82`、archive 索引 `0d1b1a55`、接续 `c7416428`、原文 `56755ccb`；Supervisor 纯全局 `fd5e48c0` 三文档已由 PM fetch/实读/cherry-pick 为 `55dfcb22`，STATUS/接续/原文 blob `60c1c8fc`/`daa0ce39`/`69b2d72c` 同版并包含于 Worker 冻结。完整 N08-F06 Apply 的恢复选择、`unchanged/restored/unavailable` 分类、N08-F07 失败 writer、Agent/IPC、日常 Core/maps 配对、周期/F12 仍由后继接入。本片是生产可调用恢复入口，尚无外层 Apply caller；PR/Issue 和 Worker 归档/资源终态以 [tracking #41](https://github.com/wcyws/xui/issues/41) 的 live 收口记录为准。派遣前公开四个 Zcode Issue/PR 标签均空，Reserve #287/#288/#289/#292 OPEN；本片无新 Reference ID/UI DTO/PM16 brief/PM15 formatter 触发，且 Apply/恢复主线禁投，Zcode: none（未触发且不可投）。

### 已验收 #1665

[N08-F07 真实运行记录成功子片 #1665](https://github.com/wcyws/xui/issues/1665) 已在唯一 [PR #1670](https://github.com/wcyws/xui/pull/1670) 的 PM 固定产品 head `7856175a4530cdb1588c2690c0bd3ae2e5b44691` [独立验收](https://github.com/wcyws/xui/pull/1670#issuecomment-5876574268)；精确接口、允许路径、Reference 与证据见[任务文件](workers/n08-f07-running-record-1665.md)。PM `PM08-1665` 原生 thread `01a0e95a-3b64-7a11-b4b6-00d9c0e55bae` 已实核 Sol/max、danger-full-access/never、assigned 原 node-traffic 树；从 #1667 merge `86ed9153` clean 起步。#1668 纯全局 `5e6853f` 两文档已实读并在本产品分支集成 `b05ac37f`，STATUS/接续 blob `711a64fa`/`586bd5b5` 相同；#1667 四 blob 实取为 STATUS `fc0d0b76`、archive 索引 `b05fe1c4`、接续 `063f8796`、原文 `de242c98`。

生产内部入口 `InstallMatchedBundleWithRunningRecord` 仅在既有同次 Install→F05→匹配策略提交→原 wire 保留全成功后，取返回 manifest 与实际安装 Core 写同库 `RunningConfigRepo.Upsert`，成功才返回 `Recorded`。前段错误沿原阶段/部分事实/cause，实际记录写错返回 `record`/原 cause 与此前事实，不假称持久或恢复。PM 独立用生产持久 revision/Bundle builder、迁移 Node DB/准确 `CycleUsage=8`/F01、官方 Xray `26.7.28/5ca6f4b` 验证 1 PASS、0 FAIL、0 SKIP：首次成功重开 `Get`/`ReadCurrentBundle` 选回原始完整配置；真实官方 exit 23 前段拒绝零新记录；第二个不同持久 revision 前段全成功而实际 SQLite Upsert 失败时，旧 running revision/counter 保持。受控 Start harness 不证明生产 systemd/Agent。完整 Apply 的失败恢复/错误结果、Agent/IPC、周期/F12、生产读取 caller 与最终 ready 仍由后继独立片闭合；本片不冒称完整 Apply/UI ready。

唯一正式 `WORKER-PM08-1665` 从冻结 `46b4268167a2036d9c1ae50198375169c7eaf451` 的干净 detached `/work/xui/.worktrees/pm08-n08-f07-running-record-worker-1665` 经 role-mailbox create 启动；原生 thread `01a0e95f-82d5-76f0-a274-719d69b3138e`、首 turn `01a0e95f-839c-7493-9a59-291144f2b26e` 实核 Sol/high、danger-full-access/never、指定 cwd/HEAD、rollout 和独立列表。冻结任务/README blob `852882de`/`697315aa`；README-only `798b0cc1` 已由 Worker fetch/read/cherry-pick 为 detached `2ff4eb11`，实际 README/任务 blob `36d649dd`/`852882de`。Worker 最终干净 detached `8551fc87608ceea7854f278b1e6603e4738fcb7d`，产品/证据与聚焦返修四提交由 PM 集成为 `ed7ad820`/`9b259821`/`91ca8946`/`7856175a`，三个对应文件 blob 与 Worker 完全一致。`delivered #356` 已登记 accepted；第二 turn `01a0e962-e443-7341-95d3-852b5456674a` 自然 `completed/error=null/final`。PR merge、Issue、Worker 归档与资源终态见 [tracking #41](https://github.com/wcyws/xui/issues/41)。验收收口时四公开 Zcode Issue/PR 标签均空，Reserve #287/#288/#289/#292 OPEN 且无新 Reference ID/UI DTO/PM16 brief/PM15 formatter 触发；Apply 主线禁投，Zcode: none（未触发且不可投）。

### 已交 #1658

[#1658](https://github.com/wcyws/xui/issues/1658) / [tracking #41](https://github.com/wcyws/xui/issues/41) 的[来源保留最小组合](workers/n08-f06-source-retention-1658.md)已在唯一 [PR #1663](https://github.com/wcyws/xui/pull/1663) 固定产品独立验收；PR/Issue 的最终 GitHub 状态以这些链接及 tracking 收口回执为准。唯一产品分支 `codex/pm08-n08-f06-source-retention-1658` 从 #1660 merge `f972259946b2082009073bcb0fa998905de18382` 起步；正式 `PM08-1658` thread `01a0e942-7cc9-7403-843c-cfd6a27f81dd` / 首 turn `01a0e942-7d9c-7e10-aeb7-2189ea26aa5d` 已由 App Server/turn_context 实核 `gpt-6-sol/max`、danger-full-access/never、指定原 node-traffic 树与列表可见。#1660 四文档实际 blob：接续 `2fdfda04`、原文 `9b66c206`、archive 索引 `9f4ef029`、STATUS `e9b7c367`。当时独立的 #1662 纯全局文档 `a61c0e4a` 已由 PM 实读并 cherry-pick 为 `d4f1dad4`，两 blob 为 STATUS `3af4c782`、接续 `9c75f13e`；Worker 冻结基线包含此版。派遣时四公开 Zcode Issue/PR 标签为空，Reserve #287/#288/#289/#292 均 OPEN 且无本片新 Reference ID/UI DTO/PM16 brief/PM15 formatter 触发；本 Apply 主线不可投，Zcode: none（未触发且不可投）。

冻结 `690b4f4e4265180d0c44a8e3f5cdf018728f03ae` 已推送并开唯一 [PR #1663](https://github.com/wcyws/xui/pull/1663)，任务 blob `4f5bef5a`、README blob `e58abaf1`；[Function 冻结回执](https://github.com/wcyws/xui/issues/1658#issuecomment-5876076632)与 [tracking 回执](https://github.com/wcyws/xui/issues/41#issuecomment-5876076634)已发布。PM 从该冻结提交分配干净 detached `/work/xui/.worktrees/pm08-n08-f06-source-retention-worker-1658` 并创建唯一正式 `WORKER-PM08-1658`：原生 thread `01a0e947-ad93-7380-ae0e-7e0ef3278a39` / 非空首 turn `01a0e947-ae62-7b53-8202-55f68c712a06`，App Server/turn_context 实核 `gpt-6-sol/high`、danger-full-access/never、assigned cwd/HEAD、rollout 与列表可见；冻结任务/README/两全局文档 blob 与 PM 发布版相同。

PM 最小化修订 `89cb0a1501ee209387974cf8587e64b1eed50e74`（任务/README blob `3ffe9ca9`/`aace16b0`）已由 Worker 实读并集成为 detached `8b68235043702af1c5c292744ccc6bca9fee1e83`；[#1658](https://github.com/wcyws/xui/issues/1658#issuecomment-5876112901)/[#41](https://github.com/wcyws/xui/issues/41#issuecomment-5876113324) 的修订回执已发。Worker 产品 `ded51c4e12d66443cdbed0340cda680bf0a224f2` 与任务证据 `ca1e6f487403311cea0e70217e2cf6b957eec97b` 已由 PM 分别集成为 `cd844aefe8462998dc479ebcf23145880036fb91`/固定 `8fb0eb9164af09393b41d0b750581bfbcb056c0c`，三个文件 blob 与 Worker 版相同。PM [独立验收](https://github.com/wcyws/xui/pull/1663#issuecomment-5876149236)：官方固定 Xray/生产 Bundle/Node DB/F01/F05/策略/来源新入口 1 PASS、0 FAIL/SKIP，真实安装拒绝与来源冲突按阶段/cause 返回；gofmt/diff-check 干净。Worker `delivered #347` 已由 PM 登记 accepted，首 turn 自然 `completed/error=null` 且最后 `final_answer` 可见，精确 thread 已在 archived 列表，干净 detached Worker 树经 `git worktree remove` 正常回收。固定验收收口时四公开 Zcode Issue/PR 标签仍为空，Reserve #287/#288/#289/#292 仍 OPEN 且未触发；本片 Apply 主线禁投，Zcode: none（无触发且不可投）。#1665 已接通成功 running writer；必要失败恢复及完整 Apply/ready 仍后继。

### 已交更早前片

[#1651](https://github.com/wcyws/xui/issues/1651) / [tracking #41](https://github.com/wcyws/xui/issues/41) 的[同次安装/F05 后策略提交子片](workers/n08-f06-policy-commit-1651.md) 已在唯一 [PR #1656](https://github.com/wcyws/xui/pull/1656) 固定产品并由 PM 独立验收。原 assigned node-traffic 树的唯一分支 `codex/pm08-n08-f06-policy-commit-1651` 从 #1653 merge `29573a40` 起步；正式 `PM08-1651` thread `01a0e929-cc5a-70b1-aeb6-bfe0bdad7b10` / 首 turn `01a0e929-cd2a-7383-a432-a0869b922ed4` 实核 Sol/max、danger-full-access/never。#1653 四文档实际读得 STATUS `db2164b8`、archive 索引 `d83acf83`、本轮接续 `9afaec0c`、用户原文 `c29dce95`；#1655 两纯全局文档 `c36021de` 已在本分支集成 `4a5cc300`，STATUS/接续 blob 为 `edb78eb4`/`a288fecc`。冻结 task `3f5a3b56`、README `d7f7aebe` 已发布，README-only 启动记录 `7dad450e` 的 blob 为 `648a3867`。

固定产品 `b086c0c569ce4808f655a3b29bc43ca63a5fbfba` 与 Worker 原产品 `a03cb38daa276587dda16d26c2436ced2fe01708` 的两 Go blob 相同；Worker 任务证据已集成为 `16796a2b`（原证据 `c1764d3c`）。[PM 固定独立验收](https://github.com/wcyws/xui/pull/1656#issuecomment-5875762297) 使用官方 Xray 26.7.28/5ca6f4b、生产 Bundle builder/已持久 revision、生产 Node DB/F01 经新入口 Install→F05→policy，1 顶层 PASS、0 FAIL/SKIP：同版七字段策略重开可读且计数保持，安装/F05 错零策略提交，真实 SQLite policy 写错保旧策略、成功安装/真实 F05 报告和 cause；gofmt/diff-check/允许路径通过。受控 Start harness 不代表生产 systemd/Agent。

唯一正式 `WORKER-PM08-1651` 从干净 detached 冻结 `4ed9a634` 启动：thread `01a0e92f-4d9b-7772-b4cc-703ef84a8e61` / 首 turn `01a0e92f-4e58-7622-9cc3-2218369ad98a`，实际 Sol/high、danger-full-access/never。README-only `7dad450e` 已由 Worker fetch/read/cherry-pick 为其 detached `919ba45b`；所读 README/task blob `648a3867`/`3f5a3b56`、后续祖先关系均由 PM 核。Worker delivery #339 已由 PM 固定产品验收登记 accepted，原 turn 自然 completed/error=null/最后 final 可见；归档与产品 merge/资源终态见 tracking #41。当时尚缺来源保留；现已由 #1658 接通来源、#1665 接通成功运行记录，必要失败恢复仍后继；本片 `Policy.Applied`、F05 `Complete` 或 PID 不称业务 ready。Zcode: none（派遣及固定验收收口时四公开 Issue/PR 队列 fresh 为空；本片 Apply/traffic 主线禁投，Reserve #287/#288/#289/#292 均保持 OPEN 且无本片新 Reference ID/UI DTO/PM16 brief/PM15 formatter 触发）。

[#1644](https://github.com/wcyws/xui/issues/1644) / [tracking #41](https://github.com/wcyws/xui/issues/41) 由前任正式 `PM08-1644` 交付上述[生产限制消费子片](workers/n08-f06-bundle-enforcement-1644.md)。原生 thread `01a0e90a-ceec-7bb1-afb4-674d439434cb` / turn `01a0e90a-cfc0-77b1-937f-3a018faafbb6` 实核 `gpt-6-sol/max`、danger-full-access/never、assigned 原 node-traffic 树；唯一分支 `codex/pm08-n08-f06-bundle-enforcement-1644` 从 `e6e514756731abe2775a97d5376567bce28e7f41` 起。全局 #1646 的 `STATUS`、archive 索引、Bundle 接续、用户接管四 blob 分别为 `94155afc`、`66e82903`、`fbe18556`、`22502b01`，来自基线中的 `7d547751`；#1648 的纯全局文档 `f6b9a537` 已实读并集成 `19b5e654c2fadaa770d3de2bc9a3ab583507d4f7`，集成后 `STATUS`/Bundle 接续 blob 为 `9250bd3a`/`c79f6e98`。四公开 Zcode 队列 fresh 空，本片 Apply/traffic enforcement 主线禁投；Reserve #287 无新增 Reference ID、#288 无本片 UI DTO、#289 无 PM16 brief、#292 无 PM15 formatter，Zcode: none。

唯一 [PR #1649](https://github.com/wcyws/xui/pull/1649) 冻结提交 `13397154e2369e4cbaaf7bf48819cd796be13380`、产品提交 `3ef1cd2798b44fe5389e3e551492b1c62c9caa9f` 和 Worker 任务证据提交 `42140f2f57fe48f289c894ef7f3f8110656990f8` 均在同一分支。PM 在固定 `42140f2f` [独立验收](https://github.com/wcyws/xui/pull/1649#issuecomment-5875269981)：官方 Xray 26.7.28/5ca6f4b 下，生产 Bundle/Node DB/F01 经新入口 Install→F05 定向 1 PASS、0 FAIL/SKIP；双协议实际限制、同次 boot 和 7 条真实 F16 行成立，安装检查错零 F05，真实 F16 错保成功安装与 6 条已提交部分报告；`gofmt`/diff-check 干净。受控 Start harness 不证明生产 systemd/Agent 绑定。最终合并/Issue 与资源终态见 [tracking #41](https://github.com/wcyws/xui/issues/41)。

唯一正式 `WORKER-PM08-1644` 在干净 detached `/work/xui/.worktrees/pm08-n08-f06-bundle-enforcement-worker-1644` 由 role-mailbox `create` 启动，原生 thread `01a0e910-e00b-7703-8ab2-79b05339c851` / 首 turn `01a0e910-e0eb-79e2-8716-f17212f3c612` 实核 `gpt-6-sol/high`、danger-full-access/never。README-only `ffcbe036` 在途通知后 Worker 已 fetch/read/快进并回执 blob `f709686a`。Worker `delivered #332` 后，PM 已按上述固定产品验收 `accept`；同一首 turn 实核自然 `completed/error=null/final`，精确 thread 已在 archived 列表，干净 detached Worker 树经 `git worktree remove` 回收。catalog 的 N08-F06→N06-F05 既有边只需标实际消费，字段与边建议交获授权全局文档集成者，本片不改 global catalog。

[#1637](https://github.com/wcyws/xui/issues/1637) / [tracking #41](https://github.com/wcyws/xui/issues/41) 由正式 `PM08-1637` 交付上述[同次 Bundle 到有效安装子片](workers/n08-f06-matched-bundle-install-1637.md)。assigned 树 `/home/capi/.codex/worktrees/node-traffic/xui` 在唯一分支 `codex/pm08-n08-f06-bundle-install-1637` 从 #1639 merge `df6d2a3f3b9ef601e768bb5e2204630b57c931e2` clean 起步；原生 thread `01a0e8e7-dc58-70a2-9e0b-1656cefe4457` / turn `01a0e8e7-dd2a-7a81-a80e-fe57f2aa15ba` 实核 `gpt-6-sol/max`、danger-full-access/never。#1639 四文档实际取得，其中用户原文 blob 为 `30f0cb974f2e6d39979e815bd1c6b8156eebbff3`；[#1641](https://github.com/wcyws/xui/pull/1641) 两份纯全局文档已读并集成 `2622cc628f07e0768d179a1e56ef8858664691f0`。冻结 `f514d40414a12e80007e791b0fd3589b7825c4d1` 已显式推送唯一产品分支并开 [PR #1642](https://github.com/wcyws/xui/pull/1642)；任务 blob `8e03f34e68419d983b0156311b47c48f6898d6a1`、README blob `5cc741ef8b82f3e96a5fd608c158c4c496a5381b`，[#1637 冻结回执](https://github.com/wcyws/xui/issues/1637#issuecomment-5874605865)与 [#41 领域回执](https://github.com/wcyws/xui/issues/41#issuecomment-5874606295) 已发布。PM 已在固定产品 `39a48dd18679ac0fcfa0cccaf650862d9f9968fe` [独立验收](https://github.com/wcyws/xui/pull/1642#issuecomment-5874731381)：生产 Bundle/Node DB/官方 Xray 定向 1 PASS、0 FAIL/SKIP，`gofmt`/diff-check 干净；唯一结果/资源终态见 tracking #41。

唯一正式 `WORKER-PM08-1637` 从冻结提交在干净 detached `/work/xui/.worktrees/pm08-n08-f06-bundle-install-worker-1637` 创建；原生 thread `01a0e8ef-c557-70f0-9321-368fdac2613e`、非空首 turn `01a0e8ef-c624-7471-982f-2b9e5cdb3f54`，创建结果及 live 状态实核 `gpt-6-sol/high`、danger-full-access/never、cwd/HEAD 和独立列表可见。README-only `912f0a7a` 已由 Worker fetch/read/快进取得（README blob `f1e6137c`，task blob不变），PM 现场核证并 handled 回执。Worker 在干净 detached 树交付 `39a48dd1`、delivery #325 经 PM 固定产品验收 accepted；原 turn 自然 completed/error=null，最后 final 已定向核。归档与干净树回收见 tracking #41。四公开 Zcode 队列派遣前 fresh 为空；本片 Apply 主线必需不可投，Reserve #287 无新 Reference manifest ID、#288 无 UI DTO、#289 无 PM16 asset brief、#292 无 PM15 formatter 触发。Zcode: none（以上触发未满足且 Apply 禁投）。

[#1628](https://github.com/wcyws/xui/issues/1628) / [tracking #41](https://github.com/wcyws/xui/issues/41) 由正式 `PM08-1628` 独立验收 [N07-F04 有效候选检查、唯一文件置入与受控启动最小片](workers/n07-f04-effective-install-1628.md)，唯一产品 [PR #1633](https://github.com/wcyws/xui/pull/1633) 承载固定 head `979a78a5`。分支 `codex/pm08-n07-f04-effective-install-1628` 起于 `3d1b3b2d`，已实际读入并快进全局 [#1632](https://github.com/wcyws/xui/pull/1632) `1cd23ab4`；PM thread `01a0e8c0-1f50-7322-b6db-1eed7c7f8ab3` 实核 `gpt-6-sol/max`、danger-full-access/never。本片调用 `PrepareEffectiveConfig`、`CheckCandidateConfig`、`StopActive`、`StartConfiguredCore`，给已交 F05 同次有效 JSON 与真实 `RebuiltStatus`；不计完整 Apply 或 ready。四公开 Zcode 标签在派遣时 fresh 空；本片为主线 Apply 必需不可投，Reserve #287 无新 Reference manifest ID、#288 无 UI DTO、#289 无 PM16 asset brief、#292 无 PM15 formatter 触发。Zcode: none（上述触发未满足且 Apply 禁投）；最终公开队列复核与资源收口见 tracking #41。

冻结 `8780c3c1b615792bfdbdeace53e5cae2c028cab5` 的 task blob `cceb9542f84476478145b6f4d04bf8fae7a439f6`；[#1628 冻结回执](https://github.com/wcyws/xui/issues/1628#issuecomment-5873911492)与 [#41 领域回执](https://github.com/wcyws/xui/issues/41#issuecomment-5873911978) 已发布。唯一正式 `WORKER-PM08-1628` 从该提交在干净 detached `/work/xui/.worktrees/pm08-n07-f04-effective-install-worker-1628` 启动，原生 thread `01a0e8c8-12d5-79d0-9e1a-3139cb9cd3dd`、首 turn `01a0e8c8-13a3-7e20-8a69-879e92fe07ee`，实际 `gpt-6-sol/high`、danger-full-access/never；README-only `0fc8a3ed` 已由其 fetch/read/集成并回执。Worker 产品 `dde93b7e` 与同 detached 链便携性返修 `979a78a5` 均保持四个允许路径，最终 turn `01a0e8cf-3adb-7972-be0c-14e520186e09` 自然 completed/error=null 且有 final；delivery #320 经 PM 固定 head 验收登记 accepted。[独立验收记录](https://github.com/wcyws/xui/pull/1633#issuecomment-5874118934) 是产品接受证据；最终 PR 合并、Issue 和 Worker 归档/工作树回收见 tracking #41。

[#1612](https://github.com/wcyws/xui/issues/1612) / [tracking #41](https://github.com/wcyws/xui/issues/41) 的唯一 [PR #1616](https://github.com/wcyws/xui/pull/1616) 承载只读运行用户 provider。`PM08-1612` 使用用户移交的 assigned `/home/capi/.codex/worktrees/node-traffic/xui` 与唯一产品分支，从已含 #1613 的 `2e79a683` 起步，实读/快进 #1615 的 `8cae133e`，再将其已合并的 `origin/main` `099bce5c` 集成为 `4058bb93`；最终两全局文档 blob 为 STATUS `b2c73b76`、接续 `60e51dbb`，#1613 archive 索引/原文 blob 仍为 `51aae88a`/`f86ed36e`。[冻结回执](https://github.com/wcyws/xui/issues/1612#issuecomment-5871239619) 保存原任务发布 `c1ea84f2`/`0426e553`。

唯一正式 `WORKER-PM08-1612` 从冻结 `c1ea84f2` 在干净 detached `/work/xui/.worktrees/pm08-n07-f04-runtime-users-worker-1612` 创建；原生 thread `01a0e847-f28a-7c62-9d83-3c407b1eb1fb`、非空 turn `01a0e847-f363-77f2-9b09-67bd21e47950`，实际 `gpt-6-sol/high`、danger-full-access/never。其已实读/快进 README-only `2c2dee9f`，交付原样产品提交 `448dc28b50028105c1e1de932e0de1ffbbb62854`、delivery #293；后来实读/快进已合并的 #1615 两文档至 `4058bb93`，README/task blob `31d0407e`/`9974fd98` 不变。两 turn 自然 `completed/error=null` 且最后为 final，没有因后续文档发布重开实现。[PM 固定产品独立验收](https://github.com/wcyws/xui/pull/1616#issuecomment-5871383901) 用官方 Xray 26.7.28 对 VLESS/Hysteria 运行用户变化和空集、目标/对照只读保持、未知 tag/context cause 定向 4 PASS、0 FAIL/SKIP，独立 protobuf 再生逐字节相同、gofmt/diff-check 通过；delivery #293 已接受。唯一 PR 合并、Worker 原生归档/树回收与下游接口回执见 tracking #41。

[#1607](https://github.com/wcyws/xui/issues/1607) / [tracking #41](https://github.com/wcyws/xui/issues/41) 由正式 `PM08-1607` 在用户显式移交的活动树、唯一分支 `codex/pm08-n07-f04-effective-config-1607` 交付纯准备；唯一产品 [PR #1608](https://github.com/wcyws/xui/pull/1608) 承载固定 Worker 产品提交 `f3022a16c7b4a57b5ba6528ce181cf5bbfe67aaf` 和本 README/任务记录。PM 已独立验收固定产品，合并与最终资源终态记录于 tracking #41。该片未交完整 Apply；F05 的后续有效输入消费已由 #1624 交付。#1606 全局文档已在 `6d2f3c45` 实际快进取得。

唯一正式 `WORKER-PM08-1607` 从已发布冻结 `b5668b329e8363275c47c79d36f54ba1471d24b3` 在干净 detached `/work/xui/.worktrees/pm08-n07-f04-worker-1607` 启动；原生 thread `01a0e82d-f11c-7922-8d95-da1f38740612`、非空 turn `01a0e82d-f1f3-7cf3-9fc9-423443d5bb50`，实际 gpt-6-sol/high、danger-full-access/never、assigned cwd/HEAD 与独立列表可见。冻结任务 blob `60700189aaf27016f9c3c043425b54c4d0eff165`；Worker 已 fetch/read/集成 README-only `c5d4354d`，实际 README blob `126dc040f5487918a1f07435472a4ab702926473`、任务 blob 不变并 handled 回执。Worker 在干净 detached 树交付 `f3022a16`，原 turn 自然 completed/error=null；delivery 288 经 PM 固定产品独立验收登记 accepted。

PM 在 `f3022a16` 独立读实现与测试，并运行 `go test ./internal/node/deploy/xrayconfig -run '^TestPrepareEffectiveConfig' -count=1 -v -timeout=180s`：生产七字段策略 builder、持久 Node A 周期计数、真实 F01 → 混合允许/拒绝及 A 耗尽候选 → 固定官方 Xray 26.7.28 `TestConfig`，1 个顶层测试 PASS、0 FAIL/SKIP；原始/允许认证和非请求配置保持，tag 错配 nil/error。`go test ./internal/node/quota -run '^$' -count=1 -timeout=180s` 编译通过，`gofmt`/`git diff --check` 干净。后继 caller 须用同次完整来源和 Plan 配对、写入/检查/启动及限制执行；本片不证明 Core 运行或业务 ready。

前片 [N08-F06 当前已应用 Bundle 原始配置来源 #1594](https://github.com/wcyws/xui/issues/1594) / [tracking #41](https://github.com/wcyws/xui/issues/41) 由 PM08-1594 在唯一 [PR #1595](https://github.com/wcyws/xui/pull/1595) 交付，基线 `bb442ea5e0a37a104d8628588cacf937956ed699`，固定产品提交 `75063544de46c39c7f37aff8f6116a9c1eb2785b`。`RetainAppliedBundle(receivedPath, stateDBPath, observed, actualCore)` 原字节保留已确认观察对应的 Bundle v2；`ReadCurrentBundle(stateDBPath, running, actualCore)` 经生产 running repo 按原样 `RunningRevisionID` 重开，返回完整未过滤 JSON 与同版实际 Core 绑定。API、持久位置、错误、Reference 和证明见[任务说明](workers/n08-f06-current-bundle-source.md)。来源读取不探测 Core、不推进 applied/ready；完整 ApplyBundle、已可调用 F05 的生产 caller 和 Agent caller 尚未接线。

PM08-1594 新 turn `01a0e7e2-ba67-7543-a8ef-ada7c6f6e520` 实际 gpt-6-sol/max、danger-full-access/never，assigned 树在基线 clean 且无重复产品 PR。唯一正式 Worker `WORKER-PM08-1594` 从文档冻结 `2ea1b53ef2506beaa2017b62d8adad4a29aab721` 分配干净 detached `/work/xui/.worktrees/pm08-n08-f06-worker-1594`；原生 thread `01a0e7e9-860a-79e3-abed-939b9516e3bd`、非空 turn `01a0e7e9-86c3-7410-a722-7bbdc72a4d7d` 实际 gpt-6-sol/high、danger-full-access/never。README-only `9409aeb0` 已由 Worker fetch/read/集成并由 PM 核实原样 README blob `9230be90`、任务 blob `8c86e494`；Worker delivery #275 为干净产品提交 `75063544`，原 turn 自然 completed/error=null。PM 在固定产品 head 独立读四个允许文件并运行 `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestCurrentBundleSource' -count=1 -v -timeout=180s`：真实 Bundle→生产 running-state→F08/F09 过滤→重开仍得原 `auth/email/level`，错版/缺源/损坏无可用结果，三个顶层测试 PASS、0 FAIL、0 SKIP；`gofmt` 与 `git diff --check` 均干净。该证明只覆盖来源子片，不把正 PID、持久状态或源可读称为 F05/Agent ready。Worker 接受、PR 合并和资源终态见 tracking #41。

前片 [#1575/#1580](https://github.com/wcyws/xui/pull/1580) 已交，不恢复旧 PM08/Worker：Worker `WORKER-PM08-1575-R2` 产品提交 `fd196d886ea1689f5f93be934a5a7e0445e0dd68` 集成于固定 PM head `caad31ee2201a53b38a4ccfdfe8c4a2c5f42ca08`，delivery `249` 已接受。PM 固定 head 的官方 pinned Xray 目标移除、控制入站/API 保持及 Add/RemoveUser 回归三项真实测试均 PASS、0 FAIL/SKIP，proto 再生/gofmt/diff-check 通过。PM10 #1572 已完成消费者，F05 已交可调用但 production caller/完整 Apply/Agent 仍后继；旧 Worker 生命周期偏移与 R2 保留事实见[前片任务说明](workers/n06-f09-remove-inbound-provider.md)。

已交 [N04-F09 #1552](https://github.com/wcyws/xui/issues/1552) / [tracking #41](https://github.com/wcyws/xui/issues/41) 只由唯一 [PR #1555](https://github.com/wcyws/xui/pull/1555) 交付，原始基线 `aaf954c546c1389408778470df04b1ad3853dde9`。初版冻结 `f7bc335a`，按用户功能优先纠偏在 `4d50c67c` 原位精简合同；#1554、#1557、#1559、#1561 全局文档已沿 main 实际读入/集成，最新版 `7f215fe20c1f7809457d0043d749d540c93341d4`、USER_REQUIREMENTS blob `151cc0211ebf71b2ba0132ec5b00aca0b4b2b776`、STATUS blob `29560c6e75e0c316e3870efd51e061d2427d66f9`。接口、Reference、边界和证据在[任务说明](workers/n04-f09-replace-hysteria-users.md)；N06-F08/F05 已分别真实消费，后继缺 production caller/完整 Apply，不把本叶子当配额上线。

唯一正式 `WORKER-PM08-1552` 由 PM 从冻结 `f7bc335a` 建立干净 detached `.worktrees/pm08-n04-f09-worker-1552`；原生 thread `01a0e374-4312-7b43-857f-f127fd2ccfbe`、非空 turn `01a0e374-d2ac-77a3-8d76-61cab7f50798`，实际 `gpt-6-sol/high`、danger-full-access/never、capi 自有环境与指定 cwd/HEAD/列表可见。Worker clean 产品提交 `813490044b2e327eb6d35571d31487795176937c`、mailbox delivery #200；#1561 已由其 fetch/read 并集成至 `27870ba631c1411a6c89e04199f2651270b4a0bb`，USER_REQUIREMENTS/任务 blobs 为 `151cc021`/`b9a13e83`，原产品仍是祖先。PM 将产品原样集成到固定 `e2c24126c505f363c9f864c7216cd3f8d0585cf0`，三 Go/任务 blobs 与 Worker 完全一致；[独立验收](https://github.com/wcyws/xui/pull/1555#issuecomment-5857332175)重跑真实官方 Xray 核心三项 PASS、0 FAIL/SKIP，七允许路径及 catalog 534 行仅 F09 六语义字段通过。Zcode: none（本片为主线必需的 runtime/quota 前置不可投；#287 无新 Reference ID 触发，#288/#289/#292 无关；收口时公开 ready/review 四队列均空）。

### 已交 N04-F07

[N04-F07 #1524](https://github.com/wcyws/xui/issues/1524) 的官方固定 Xray/现有 provider [签名、九路径与真实 Core 证明](workers/n04-f07-add-vless-user.md)已由唯一 [PR #1527](https://github.com/wcyws/xui/pull/1527) 的固定产品 head `bb3cd3e7` 实现，PM [独立验收](https://github.com/wcyws/xui/pull/1527#issuecomment-5855817621)通过。该历史片仅交热添加 provider；N06-F07/F05 后来已分别交可调用能力，生产 Apply/Agent 调用仍未接通。

唯一正式 `WORKER-PM08-1524` 从冻结提交 `fe603419f2507ca0b80333deeb98cd07da93b917` 在独立干净 detached `.worktrees/pm08-n04-f07-worker-1524` 启动；原生 thread `01a0e2d2-6ac6-7650-ada8-69e92ebd8c5d`、非空 turn `01a0e2d3-1a46-75c1-a9cc-e28f665557de`，实际 `gpt-6-sol/high`、danger-full-access/never、capi 自有环境、assigned cwd/HEAD 与独立列表可见。冻结树 STATUS blob `87b8016f61eeffd876c18692faeb6068ff8db0bc` 已核；README-only `a43130ac` 已由 Worker fetch/read/集成，blob `51ae7d84`。Worker 在干净 detached 树交付 `bb3cd3e736c650a0a14ae0f04c05b71982472b4c`，自然 completed/error=null，delivery 145 由 PM 固定 head 验收并登记 accepted；唯一 PR #1527 承载同一产品提交。

PM 在 fixed head 独立读 Go provider、三层 protobuf 与双入站测试，三个生成 pb 由所提交 proto 用 `protoc 33.5`/`protoc-gen-go v1.36.11` 再生后逐字节一致。官方 Xray 26.7.28/`5ca6f4b` 的目标添加前失败、添加后真实 Core 用户/认证/payload 往返、两对照用户及未请求入站保持、unknown tag 原 cause/取消/空统计身份均通过；同次定向既有 Remove 回归共 7 项 PASS，0 FAIL/SKIP，gofmt/diff-check 通过。产品行为只到 N04-F07；PR/Issue 合并与 Worker 资源终态见 [tracking #41](https://github.com/wcyws/xui/issues/41)。

历史 [#1303/#1304](https://github.com/wcyws/xui/pull/1304) 是已结束的 PM08 文档修复；逐文件证据见 [DOCUMENT_REPAIR_1303](DOCUMENT_REPAIR_1303.md)，不恢复原 PM/Worker 或旧分支。下列固定测试均是原产品版本的证据，本次 #1494 未重跑其终验。#1494 的产品和跨 owner 文档当时由 PM10 唯一集成，PM08 永久 owner 不变。

下列测试均是原交付版本的证据。

[N04-F08 / #1199](https://github.com/wcyws/xui/issues/1199) 已通过 PM 独立验收，交付 [PR #1200](https://github.com/wcyws/xui/pull/1200)，[接口与复现证据](workers/n04-f08-remove-vless-user-1199.md)、[PM 验收](https://github.com/wcyws/xui/pull/1200#issuecomment-5651335873)、[Reviewer 原结论](https://github.com/wcyws/xui/issues/41#issuecomment-5651222086)。`NewUserProvider(endpoint).RemoveVLESSUser(ctx, inboundTag, email)` 通过真实 Xray HandlerService 热移除指定认证用户，实际 dial/encode/RPC error 保留 cause。PM 独立使用官方 pinned Xray 26.7.28 验证双用户初始数据往返、目标移除后 Core 列表/新认证失效、对照用户仍可用及未知 tag/user/取消错误；xray 包测试、gofmt/diff 检查通过。

交付初始观察 `45333d46`，实际分支基线 `cb2ab109`、冻结 `4097201b`；实现 `b48ef93a`，验证补强 `b3bd0bef`，Worker handoff `e54792ed`。唯一分支 `codex/pm08-n04-f08-1199`，最终 merge/Issue、Worker/分支/干净工作区回收证据见 [tracking #41](https://github.com/wcyws/xui/issues/41)。

N06-F06 真实消费者已通过 [PR #1205](https://github.com/wcyws/xui/pull/1205) 实现并调用 N04-F08；N06-F05 已交可调用执行，production Agent/Apply caller 仍缺，生产目标映射不由本片推导。[PM10 最终证据](https://github.com/wcyws/xui/issues/715#issuecomment-5651415472) 已确认 provider 消费；catalog 调用边不变。仅移除认证用户，不承诺存量连接全部断开，不降低全部用户限制要求，也不代表完整配额/Apply 或真实节点上线。

[N04-F02 / #1185](https://github.com/wcyws/xui/issues/1185) 已通过 PM 独立验收，交付 [PR #1190](https://github.com/wcyws/xui/pull/1190)，[唯一接口与证据](workers/n04-f02-start-configured-core-1185.md)。`NewRuntimeStatusProvider().StartConfiguredCore(ctx, ConfiguredCore{Binary, ConfigPath})` 消费 PM01 已合并的 N00-F03 binding（#1194，`dfdac1a7`），确认停止/首次未安装后启动固定 xray.service，复用 N04-F05 并核对真实 executable、单配置 argv 和 confdir。inactive/不匹配返回错误，保留 provider 实际快照/cause；不自动恢复或声称完整 Apply/业务 ready。

交付冻结 `dbf86a01`；实现 `811e9453`，测试隔离 `28603298`。PM 独立 install+xray 联测、trafficpolicy 指定回归、gofmt/diff-check 通过。两项 Supervisor 测试例外分别保留原 #1184 v6 迁移行为与 Bootstrapper→MetaRepository→validator 证明，未改 PM01/PM10 生产。最终 merge/Issue 与分支/干净临时工作区回收见 [tracking #41](https://github.com/wcyws/xui/issues/41)；唯一交付分支 `codex/pm08-n04-f02-1185`。

单运行状态五 ID 组 N03-F07/F08、N07-F01、N02-F10、PM09 N10-F03 已由 [PR #1184](https://github.com/wcyws/xui/pull/1184) 合并为 `0b19d8bd076fc67c3b5cf45a213faa3d5ed92711`，[#1182](https://github.com/wcyws/xui/issues/1182) CLOSED。旧 PM/Worker 均归档且临时工作区/分支已回收；[接口与验证](workers/running-state-1182.md)继续可用，不恢复旧执行链。读取事实不等于 Core 启动或 revision 确认。

N08-F05 [PR #1176](https://github.com/wcyws/xui/pull/1176) 已合并为 `fff391646abb456b0875f938148261b32c41566b`，#1175 CLOSED；旧 PM/Worker 均已归档且干净工作区/分支回收。[候选检查证据](workers/n08-f05-check-bundle-config-1175.md)保留：真实 Bundle→候选检查，结果/error/cause及unsupported行为、候选/有效配置/策略不变通过 Go1.27.1 deploy/xray 验证，不代表完整 Apply。

N07-F03 [#1173](https://github.com/wcyws/xui/issues/1173) 已由 [PR #1174](https://github.com/wcyws/xui/pull/1174) 合并至 `31b9fdda`，Issue关闭，旧 PM/Worker 已归档且干净工作区/分支回收。其[候选检查接口与证据](workers/n07-f03-check-candidate-config-1173.md)已由 N08-F05 CheckBundleConfig 在 production 源码直接消费；N08-F06 上层仍未实现，不恢复旧任务。

已交付 TestConfig、StopActive、RestartActive、GetRuntimeStatus、GetXrayBootID、ReadRecentLogs，以及 N08-F01/F02/F03/F04 的 inspect/target/extract/policy 叶子能力。N08-F03 [PR #787](https://github.com/wcyws/xui/pull/787) 固定物化 `core/config.json` 与 `policy/traffic-policy.json`；N08-F04 [PR #824](https://github.com/wcyws/xui/pull/824) 原子保存当时四字段 PM10 policy。#1494 已交完整七字段 codec/同单例存取的直接消费证明，固定验收见 [PR #1497](https://github.com/wcyws/xui/pull/1497#issuecomment-5854995440)。`Applied=true` 只代表存储成功，不证明限制已经执行。读取链已由 #1182 迁移为 runtime.status。当前规划直接 Apply 上层为 N08-F06：N02-F09 → N08-F06 → N08-F03/N08-F04；Extract 的旧 N02-F09-shaped harness 仅是测试 helper。N08-F04 catalog 另有 N02-F03 registry 关系，也不证明实际接线。

[GetXrayBootID production provider](workers/n04-f10-production-provider.md) 已从 systemctl MainPID、/proc starttime
读取进程事实并调用 [纯 formatter](workers/n04-f10-get-xray-boot-id.md)；N05-F01 规划调用只传 context。
[QueryStats](workers/n04-f06-query-stats.md) 的显式 endpoint/context gRPC provider 已交付。
PM10 N05-F04 → N03-F12 已由 [PR #814](https://github.com/wcyws/xui/pull/814) 闭合独立 cycle delta、raw/boot
同次原子写回，不再是等待项；PM10 [N05-F01 单次真实采集](../PM10/workers/n05-f01-collect-traffic-once.md)已交，production Agent 的周期调用及实际 Core/maps 配对仍缺。

2026-09-13，Issue [#1171](https://github.com/wcyws/xui/issues/1171) 授权 PM07 作为唯一 integrating owner 迁移共享 Bundle 与本领域 target/直接 fixture；永久 ownership 不变，无新 PM08/Worker Session。新合同为 bundle.xui/v2、revisionId 与真实运行/恢复结果，N08-F02 移除 A/B 校验并仅接受新 schema/目标 Node；精确合同见 [目标校验说明](workers/n08-f02-validate-bundle-target.md) 与 [PM07 唯一任务](../PM07/workers/bundle-single-config-1171.md)。本片实现提交 `9742ddefbc88318aba72bc16e87170274b0c9e3b` 已通过 PM 验收：新 Bundle→Inspect→真实 MetaRepository target→Extract、错误 schema/Node、真实结果 round-trip 与原有 policy/counter 测试通过；交付 [PR #1172](https://github.com/wcyws/xui/pull/1172)，tracking #41 同步合并及直接消费事实。

#1672 已交 N07-F04 旧源恢复与当前限制；#1679 已在 N08-F06 内部入口消费同次成功记录链与该恢复，并在真实恢复后返回旧 ID/restored、保原应用错误。#1686 已由同一入口在确认恢复后保存 requested=本次/running=旧 ID 的 restored/failed 单例，成功才返回 FailureRecorded，写错仍保恢复事实和两 cause。#1693 又在恢复错误后读取真实受管服务状态，零 MainPID 即时报 unavailable/空运行 ID，正 PID 或观察错仍 unknown，不覆盖旧确认行；完整 unchanged 身份、其他失败分支/记录、公开 Apply 结果及生产 Agent/IPC、周期/F12 仍后继。#1182 单状态存取与两条直接读链保留；旧行与 PID 不自证当前运行。

## 接口与任务证据

- [N08-F06 限制评估失败 unchanged #1761](workers/n08-f06-evaluate-failure-1761.md)
- [N08-F06 同次真实 validate 阶段 #1741](workers/n08-f06-validate-stage-1741.md)
- [N08-F06 同次真实 record 尝试 #1736](workers/n08-f06-record-stage-1736.md)
- [N08-F06 同次真实 restore 阶段 #1731](workers/n08-f06-restore-stage-1731.md)
- [N08-F06 同次匹配策略 apply-policy 阶段 #1726](workers/n08-f06-apply-policy-stage-1726.md)
- [N08-F06 同次 F05 reconcile-limits 阶段 #1721](workers/n08-f06-reconcile-limits-stage-1721.md)
- [N08-F06 同次真实 check-config 阶段 #1711](workers/n08-f06-check-stage-1711.md)

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM08/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。已交付 leaf 不等于完整业务链完成。

- [N04-F01-test-config](workers/N04-F01-test-config.md)
- [n02-f10-handle-slot-list](workers/n02-f10-handle-slot-list.md)
- [n03-f06-slot-repo-get-pair](workers/n03-f06-slot-repo-get-pair.md)
- [n04-f02-start-configured-core-1185](workers/n04-f02-start-configured-core-1185.md)
- [n04-f03-stop-active](workers/n04-f03-stop-active.md)
- [n04-f04-restart-active](workers/n04-f04-restart-active.md)
- [n04-f05-get-runtime-status](workers/n04-f05-get-runtime-status.md)
- [n04-f06-query-stats](workers/n04-f06-query-stats.md)
- [n04-f07-add-vless-user](workers/n04-f07-add-vless-user.md)
- [n04-f08-remove-vless-user-1199](workers/n04-f08-remove-vless-user-1199.md)
- [n04-f09-replace-hysteria-users](workers/n04-f09-replace-hysteria-users.md)
- [n04-f10-get-xray-boot-id](workers/n04-f10-get-xray-boot-id.md)
- [n04-f10-production-provider](workers/n04-f10-production-provider.md)
- [n04-f11-read-recent-logs](workers/n04-f11-read-recent-logs.md)
- [n07-f01-get-slots](workers/n07-f01-get-slots.md)
- [n07-f03-check-candidate-config-1173](workers/n07-f03-check-candidate-config-1173.md)
- [n07-f04-effective-core-config](workers/n07-f04-effective-core-config.md)
- [n07-f04-effective-install-1628](workers/n07-f04-effective-install-1628.md)
- [n07-f04-recovery-1672](workers/n07-f04-recovery-1672.md)
- [n07-f04-runtime-users-1612](workers/n07-f04-runtime-users-1612.md)
- [n08-f01-inspect-bundle](workers/n08-f01-inspect-bundle.md)
- [n08-f02-validate-bundle-target](workers/n08-f02-validate-bundle-target.md)
- [n08-f03-extract-bundle](workers/n08-f03-extract-bundle.md)
- [n08-f04-apply-policy-document](workers/n08-f04-apply-policy-document.md)
- [n08-f05-check-bundle-config-1175](workers/n08-f05-check-bundle-config-1175.md)
- [n08-f06-current-bundle-source](workers/n08-f06-current-bundle-source.md)
- [n08-f06-matched-bundle-install-1637](workers/n08-f06-matched-bundle-install-1637.md)
- [n08-f06-bundle-enforcement-1644](workers/n08-f06-bundle-enforcement-1644.md)
- [n08-f06-policy-commit-1651](workers/n08-f06-policy-commit-1651.md)
- [n08-f06-source-retention-1658](workers/n08-f06-source-retention-1658.md)
- [n08-f06-failure-outcome-1679](workers/n08-f06-failure-outcome-1679.md)
- [n08-f06-restored-failure-record-1686](workers/n08-f06-restored-failure-record-1686.md)
- [n08-f06-unavailable-observation-1693](workers/n08-f06-unavailable-observation-1693.md)
- [n08-f06-confirmed-unchanged-1701](workers/n08-f06-confirmed-unchanged-1701.md)
- [n08-f07-running-record-1665](workers/n08-f07-running-record-1665.md)
- [running-state-1182](workers/running-state-1182.md)
