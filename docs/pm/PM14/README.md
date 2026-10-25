# PM14 — DD/Reinstall & Backup/Restore

- 建议波次：Wave 5
- 范围规模：16 个 Function ID / 93 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 Controller/Node 备份恢复、DD 状态机、重连、重新 Bootstrap 和状态恢复。

## 边界

**负责：**
- `internal/controller/dd`
- `internal/controller/backup`
- `internal/controller/httpapi/recovery`

**不负责：**
- 常规系统升级
- 云厂商全生命周期管理
- 自动执行破坏性动作

## 输入与交付

**主要输入：**
- PM00 task/store core
- PM03 transport/bootstrap
- PM17 draft import/export
- PM09 telemetry/probe
- PM12 certificate restore where applicable

**主要交付：**
- 实现 Controller/Node 备份恢复、DD 状态机、重连、重新 Bootstrap 和状态恢复。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **DD/Reinstall 工作流** — C26-F01, C26-F02, C26-F03, C26-F04, C26-F05, C26-F06, C26-F07, C26-F08, C26-F09
2. **Backup/Restore** — C27-F01, C27-F02, C27-F03, C27-F04, C27-F05, C27-F06
3. **Recovery REST adapter** — C02-F54

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 1 | C02-F54 |
| C26 | 9 | C26-F01, C26-F02, C26-F03, C26-F04, C26-F05, C26-F06, C26-F07, C26-F08, C26-F09 |
| C27 | 6 | C27-F01, C27-F02, C27-F03, C27-F04, C27-F05, C27-F06 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 task/store core
- PM03 transport/bootstrap
- PM17 draft import/export
- PM09 telemetry/probe
- PM12 certificate restore where applicable

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| DD/Reinstall | `bin456789/reinstall` | 网络、磁盘、引导和重连 |
| 重装后 Xray 布局 | `XTLS/Xray-install` | 目录和 systemd |
| Controller SQLite 备份恢复 | `MHSanaei/3x-ui` | 本题固定源码的上传暂存、校验、保原库与失败重开、附件与文件上传 UI；XUI 原在线备份直接调用，必要不足按 REFERENCES 功能映射取其它来源 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## Node 完整能力与后续边界

[正常 Node 完整自治备份恢复](workers/node-recovery.md#pm-独立验收与交付)已形成同一正常入口结果：C27-F03/F04、真实 Node 生命周期、累计衔接和首次当前限制均由 PM 以派前不同输入独立亲验。DD/Reinstall 仍由相应 owner 独立承接。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-10-20）

- Controller 正常 System 导出完整 SQLite 状态包及安全配置/版本/依赖说明；目标原 SecretCodec key、listen/path/TLS 外部输入不被源配置替换。包含密文等敏感状态，导入前实际 integrity/schema/全部 SSH/CF 解密预检，preview 无 Task/live 写，明确确认再验并接受原 Task。
- DB-owning root 实际排空旧 HTTP/SSE、Task/Dispatcher、C22、B、proxy/probe 和 SSH，再关 DB/保原件/安装/重开/全依赖重建；同一恢复 Task ID/created_at 可回读，旧 Task 不重放。整轮纯 F11 补账后原周期检查及 F12，partial/unknown 与 DB 已安装分开。用户 R1-A 以备份中心身份/Binding/启停/配额/周期为权威，接受后续中心编辑和 manual B reset 丢失。
- Controller 恢复保持 Node 现运行配置/累计/counter-source/A/到期/ACME，不隐式 Push、清零或重装。Node backup/restore已由#2139统一交付；DD/重连/Bootstrap的完整后继由下方#2184统一集成，复用PM07/08单配置、PM10账本及PM12证书规则，不恢复旧A/B Slot管理。
- 本轮 Node 恢复按 [PRODUCT 状态权威](../../core/PRODUCT.md#node-完整备份恢复的状态权威)：当前本地事实可读先保全，真灾损从包内 A/用量/周期/进度继续并披露未保存区间；当前中心身份/Binding/B/账本保留。按包全部普通 members 核当前身份/Binding；[Relay services](../PM11/workers/normal-reality-relay.md)另核当前 link/version/角色/owned inbound-outbound/认证 SHA，Node 同时从完整源重派生校验。无 Relay 的旧包兼容，MembersVerified 仍仅普通 members；删除/不兼容服务不补造恢复。首次业务重建前施加当前限制，显式持久恢复关联使旧包之后真实新增立即准确计入原账本，也供较旧 Controller 原纯 F11 消费。

## 已交 Node 能力 #2139

[#2139](https://github.com/wcyws/xui/issues/2139) 正常包下载/预检/取消/确认、同逻辑 Node 原机或已准备替代目标、真实退出重建/首次当前限制与原账本衔接已经接受。完整合同、PM不同输入的独立亲验及原件保全只取 [node-recovery.md](workers/node-recovery.md) 和原Issue/消息箱终包；不唤醒旧Role或重做已验矩阵。DD复用该真实provider，既有结果不证明公开发行/清盘/最终系统已闭合。

## 当前 DD/Reinstall 能力 #2184

唯一 integrating `PM14-2184` 直属稳定 `SUPERVISOR`，完整目标仍为正常 System 单 Node 整盘确认、完整包/计划持久保存、一次安装重启、真正最终系统识别、现 Nodes 信任确认、可信匹配管理基础/同 Node 恢复及首次当前限制。原 [#2184](https://github.com/wcyws/xui/issues/2184)、branch `codex/pm14-dd-reinstall-2184`、唯一 [Open Draft PR2186](https://github.com/wcyws/xui/pull/2186) 保持，完整 PM/Worker/DD 未 delivered/accepted、未合 main；原 v1.3/2552/2566 全合同及产品名单保于 [dd-reinstall.md](workers/dd-reinstall.md)。

本2695唯一同任务 capi PM 已实际绑定 `01a170b4-3a2f-7fd1-8db5-be7bef26d944`，直属稳定 Supervisor 当前 `01a170b0-40b4-7b32-b4c1-68ee17ceecf1`；实际 sol/max、never/full、自有 HOME/daemon、非空 turn、assigned/cwd 持久列表及承接基线 `f14c6c69fe86410bd577505e923d451b37ca15d9` 已本人核。唯一创建对/三字段/本人身份理解在 `/work/xui/.local/supervisor-dd-after-download-20261025/pm14-2695/`。旧72最新 b0 对应原交回/release、自然 completed/errornull/queue0、独立 archive complete 已核；不沿旧99或重建2684/2668/2659/2622。直属已实核换绑、原链/stage接收并 handle2695/2704，本人已 handled `sup2696-pm2695-actual-takeover-confirm`，确认不新增 grant。

唯一 Worker `WORKER-PM14-2185` / capi `01a17052-b3cb-7300-a446-a3136ce3a704`、parent PM14、原 assigned 保持。原2672及2692/2693承接前任已独立核交；本任不重建、重新采样或让 Sup 越级验收。管理接续通知 `dd2185-pm2695-takeover-zero-field` 已 received/handled，回执2705已由本PM处理；Worker最新 bc turn仅机械接收、自然 completed/errornull。原7b一轮 CLI/Agent/Core curl及digest各一次全0，三payload/56原件及Source保持的原核对复用，不刷新现场预算。

本任唯一范围取 `/work/xui/.local/supervisor-dd-after-download-20261025/scope-decision-2695.md`：只作一次产品/Source只读、零现场的原 DD BootstrapAttempted 接续可行性/最小缺项提案。本人已直接核现 provider 与适用 PRODUCT/ARCHITECTURE/PM03/固定 e741a4f Reference；12个有关 provider 与 H21a27bc6 逐字相同，9个原交回本地证据 SHA 相符。完整本地结论和核对分界在 assigned `.local/dd-reinstall/after-download2695/local-conclusion.md`、`provider-and-received-evidence-verification.json`；没有新 Source SQL、VM或Controller复验。

准确结果：现 `dd/execute.go:300-325` 对 `Bootstrap.Attempted && !Completed` 必停，不再次调用 ExecutePlan；`recovery.go:437-503` 的原 resume 即使经 fresh trust/target/完整包/全成员和 binding 准入接受同 kind 新 Task，也在该 gate 停。`checkNewStart:398-426` 拒绝原 unknown/危险步骤 Attempted；普通 `bootstrap/service.go:55-87` retry_of 只接受同 Node 的 failed node.bootstrap、同 Plan.ID/Outcome failed，公共计划仅26.7.28，原 DD 固定26.9.9且拒绝非空 RetryOf。因此三件下载成功、普通 retry 或新 DD 都不能放行旧 Bootstrap。

最小缺项是 DD 对原已知、CLI调用前 `failed/download/download_failed` 的显式再准入与原 attempt 关联。已有 ExecutePlan/CLI stopped/absent/同 Root-Node-Plan/Started/文件与DB保护可复用；不提供消费诊断stage直接安装入口。候选仅改现 DD gate/原 resume admission及必要私有fact关联，公共 Bootstrap、Node provider、Task九字段、ValidateTarget和owner账本不扩。它将改变现“任何 Attempted 未完成都不重放”的行为，须直属新 scope；unknown/缺receipt/不匹配/已安装或Started始终不放行，原Attempted/unknown历史不清。下一 owner 为稳定 Supervisor 决定该精确例外与下一本任区间，再由 PM14→原唯一 Worker52 最小实现；永久 Bootstrap owner PM03保持。本2695只提出，不实施。

原 `scope-decision-2668.md` 唯一 download-only grant 已执行一轮耗尽。stage `/var/tmp/xui-dd-download-diagnosis2668` 为稳定 PM14 私有0700保全、三payload及56证据0600，无活动租约；随实际Role责任接收，不挡接管，不执行/清理。原精确交回在 `diagnostic2668/current2684-boundary-handover.md/json`、`current2684-current-download-PM-conclusion.md`，最新旧turn交回为同目录 `current2695-mechanical-handback-01a170b0-b5ef-73a0-9656-b10a0e3bd533.md/json`；原stage disposition和2692/2693核验不另采样。

全 Source 所有成员B/current bindings、Trust3、05206fc5/九entries、H0541/R825/v0.1.5/Core26.9.9、DBa6582db0/335872B、private plan6d9b5fd4/23996B、Root6ce/Taskb167、27表原tasks+1/logs+2/其余25表及九保全按原件保持。Bootstrap Step.ID 属 Root6ce，latest b167 不是原Bootstrap owner；真正 Plan.ID 与私有文件SHA分列。原首 Root failed/wait-system/unknown/FinalSystemnull、新 Task failed/bootstrap/DDunknown/dd.bootstrap_not_complete、Bootstrap download_failed/Attempted1/Completedfalse及原prepare/archiveDownload/reboot各1均保留；CLI install/restoreprepare/import0。原网络、安装、c266/previous DB-WAL-SHM/be5938dd unknown/晚8192未归因和所有保全入口取原合同/原证据，不再搜索旧丢失stderr。

本任新 SSH/下载/APT/Controller启动/ExecutePlan/CLI安装/产品Task/POST/CAS/prepare/reboot/import及产品/Source写全部0；仅本地结论、原两doc当前段、原Issue与同Draft PR发布。结果足以交清即到界，发布和准确 decision/checkpoint 是本段剩余收口；无已授相邻实施收益，按 DELIVERY 原任务登记同任务capi接续建议，下一接续点为直属的 DD 私有例外范围决定。完整原root恢复、changed-key正常UI/新贡献去重/正常Controller-Task-browser中断、PM不同预封亲验、正式发行/main/current/catalog及生命周期仍未完成，本段不扩段或验收完整DD。

## 已交 Controller 能力与证据

[#2133 正常 Controller 完整备份恢复](workers/controller-recovery.md#pm-独立验收与交付)已接通并经PM派前不同literal/新DB-key/oracle独立亲验：正常System原包下载/预检/确认、root真实排空/换库/重建、同原Task、整轮纯补账后周期/F12，错key/坏包拒绝和真实listener失败保原件，以及Linux/Docker新实例原key/目标配置TLS均有原件。离线partial/unknown、安装与执行分开，旧Task不重放；源码/许可/最小材料/四旧Go失败的基线复现边界取唯一任务。

R1-A已决并落PRODUCT/确认页：备份中心身份/Binding/启停/额度/周期成为新权威，接受后续中心编辑/manual reset丢失及可能重允，Node现配置/累计/source/A/ACME保持。XUI provider直接调用；适用3x-ui片段实际移植并保GPL来源/必要差异，3x-ui仅本题起点。该#2133时点不含Node备份恢复；当前正常Node能力由上方#2139接续，DD与Relay仍相应owner后继。

Controller结果的Worker[#2134](https://github.com/wcyws/xui/issues/2134)、产品[PR#2135](https://github.com/wcyws/xui/pull/2135)及原件保全、实际验收归档和资源交回事实只取原[#2133](https://github.com/wcyws/xui/issues/2133)终包/正式消息箱，不构成本轮Node执行权。领域tracking仍为[#1081](https://github.com/wcyws/xui/issues/1081)；当前Node目标与唯一Worker/产品PR沿上方[#2139任务](workers/node-recovery.md)及其原Issue，本题唯一Worker已在原记录明确排空交回，PM以派前封存的独立输入完成正常入口、真实进程/原账本/限制/灾损与故障亲验，本题活动已排空且正常资源保全。产品review/merge、Worker验收归档及静态原件/执行权的最终交清由PM负责，精确事实只取#2139终包/正式消息箱，不与#2133混写。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM14/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C27-F01 BackupController](workers/C27-F01.md) 保存 SQLite Artifact leaf 的交付证据，不表示配置打包、HTTP/UI 下载或恢复整链完成。
