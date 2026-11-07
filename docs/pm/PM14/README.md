# PM14 — DD/Reinstall & Backup/Restore

- 建议波次：Wave 5
- 范围规模：16 个 Function ID / 93 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 当前独立能力 #2239：正常 Xray 导入 Draft JSON

唯一 integrating PM14-2239 直属稳定SUPERVISOR，assigned `/work/xui/.worktrees/pm14-draft-json-import-2239`、分支 `codex/pm14-draft-json-import-2239`、产品基线 `77920df46a3ae5a2730a12ed17dee6cd30d08940`；tracking#1081/父#1403。3955完整修正已审，SUP3957精确产品/材料/共享字段权限保持；SUP3980原生指令 `sup3980-2239-kind-compatible-first-proof` 明确续接同PM/同W原剩余段：先在原五材料最小子集闭合法CredentialKind与纯中心无SSH准备，再由PM首集成并用原派前seal亲跑原一次正常独立proof，首结果checkpoint到界。唯一[完整任务](workers/draft-json-import.md)保留原3966创建区间、SUP3980原有限段三区间与SUP3986当前收口三区间和已审合同，Reference采用取[本题依据](REFERENCE_NOTES.md#2239-正常-xray-导入-draft-json)。PM首完整集成与原一次正常独立亲验passed，proof=1；SUP完整核读checkpoint3986后，SUP3986明确授同版唯一产品PR/最终review/正常合并/main同步、原W真实验收归档及完整能力收口；正式Git/Role结果见原#2239/#2240与终包。

核心仍是完整Document→明确目标当前Version+1→一次同库F03/SaveTx→实际保存值；File bytes/lossless/四文本/原编辑Compile贯通，Save≠Push，source不盲恢复target身份/metadata/applied，不写独立Client/Binding/A-B/history。nullable只读适配含两Copy及RelayPanel、HostnameBindingEditor、TemplatesPage，保已有Clients/文本guard、显式选择/required条件和持久null；C27-F06 name/input/output/MD镜像同文，不扩三个领域业务。

PM继续capi/gpt-6.1-sol/max/never/full；唯一W14-2240继续Sol/high，独立assigned `/work/xui/.worktrees/w14-draft-json-import-2240`、detached原seed `58a2c801d4cb2c7f128b375606b74fa8f31bbbb5`、thread `01a1b495-1ee5-77d1-aee0-dfc13f6f2fe1`，原request/result不重建。产品01f21792、五材料60052d78、首包终HEAD145bfe9e/clean及唯一第一新接口normal-interface-v3-first passed已交回并自然completed/null/fullqueue空，初包交回时W未accepted；SUP3980本次三材料终包bda9a4d6/875bb01e已delivered3984，PM已核完整diff/静态检查/语法/setup build与空namespace准备及自然completed/fullqueue空，首集成产品cc8d8f58和最终五材料0b545a1d；**不授第二W正常run**。PM独占W管理/材料审查/集成/独立亲验和原11文档、8行精确字段/4边；当前SUP3986允许原唯一产品PR/正常push/merge/main同步；不追加正常run、产品或执行材料变更、第二链或远端测试。原一次provider/Compiler/Reference按未变版复用，#2237/#2235及旧accepted、2232/mask暂停和所有旧资源保全。

原PM thread `01a1b455-57ec-70d3-9cf8-297f3ae67797` 因上下文可靠性下降交回3966，其原 `pm3957/pm-handoff.md`/准备稿/旧接口r4及失败保留；本PM thread `01a1b4ca-8c15-7b62-a7f1-bd25fe2f43a8` 已沿原3966 result实际finish，旧归档complete，一次takeover-complete事实报告3973保持。运行前静态反证3979定位setup额外private_key-only限制，与公开合法Go CredentialKind及原封存不兼容，原checkpoint在 `.local/draft-json-import/pm3966/pre-run-interface-checkpoint.md`，3979当时PM未launch，九件seal未改；材料兼容闭合并首集成后，PM在48bb6c4e自构建原一次正常亲验已passed/13.728s；完整原封存值、七snapshot/65 schema/29表45行+BLOB、两次14字段Compile和四PID退出已核。SUP3980材料/首proof段已交首passed，当前SUP3986明确同版产品收口，不再等普通ack；当前SUP正式指令所载thread `01a1b502-f2d8-7353-8eaf-56c7e9301d1f`，始终向稳定SUPERVISOR发报告。完整必要正常启动/polling/auth/dial源码已定向核，既有启动配置没有polling开关，本机新的空网络namespace能力已核可用；最终材料同时保原合法Kind和新独立仅lo/无外向route或listener、HTTP/CDP避SSHPort、capi原HOME/CODEX_HOME；原polling/正常root保留，真实正常运行已由PM原一次亲验通过；原9件hash/0400和包装未变，源metadata/独立状态保持、五消费者仅只读及optional/fixture未验边界取Task首结果。连续性、可靠性与首结果/新反证提前失效点取Task对应节；W结果不冒PM独立proof，seal/input/expected/DB/key不给SUP/W。

SUP3986本任收口区间（原3966/3980区间及首结果原件保留；到界完整能力delivered交稳定SUP，PM接受/归档由SUP负责）：

```json
{
  "scope": "沿原PM14-2239/#2239/assigned/唯一分支，在SUP已核3986首完整独立proof passed的同版产品基础上，完成已有精确权限内文档收口、唯一产品PR/最终review及正常合并/main同步、原W14-2240接受归档和本能力Git/Issue/资源保全交清，以完整PM能力delivered交SUP；不建新W或第二链、不跨第二能力。",
  "end_condition": "唯一产品PR合并、必要current/领域/API/catalog与Task完整整理，原W已由PM真实验收并归档或明确原机械待办，原Issue/分支与保全责任交清，完整PM能力delivered及证据交稳定SUP；SUP在处理turn核全目标、接PM生命周期并实际落实项目下一有限段或唯一同任务接续。真实依赖且独立工作穷尽则准确交回，机械归档pending不挡已交清职责。",
  "review_triggers": "新用户停令或关键业务/删除决策，原owner/单写冲突，产品或setup/run/input/expected需变化、证明source不匹配、需要第二正常run/改seal、新反证或实质材料范围增长，unknown/上下文可靠性下降；提前交SUP，不自动扩段或第二能力。"
}
```

连续性、当前可靠证据和下一失效点取Task的SUP3986对应节；STATUS仅记录能力/证明边界与负责入口，精确PR和W生命周期落原Issue/终包。

## 已交独立能力 #2237：已保存 Draft JSON

唯一 integrating PM14-2237 直属 SUPERVISOR，本任为 SUP 创建并实际换绑的原 #2237 同任务继任，承接3936/3941；tracking #1081、父目标 #1403，原唯一分支 `codex/pm14-draft-json-export-2237`、产品基线 `8b9eeb65df5a626f7d281a61e3d593fd7a84f110` 保持。完整行为合同和实际证明边界取 [唯一任务](workers/draft-json-export.md)，固定/fresh Reference 与实际复用差异取 [采用依据](REFERENCE_NOTES.md#2237-已保存-draft-json)。

已实际集成原唯一 W14-2237 的 service/HTTP/same-DB/ApiClient/正常 Xray 原 Blob 下载，复用同库一次 WithTx→GetTx→完整 typed Draft 六字段 JSON；固定附件 `xui-node-draft.json`，导出不改编辑或保存状态。Worker 完整正常材料已交，本 PM 使用原派前封存的不同输入独立亲跑嵌入 SPA Save→实际下载→保四组编辑→同 DB/key 新 PID/profile 无另 Save 再下载；两次12410字节附件与 HTTP 原 body一致，原 typed 期望/146数值 token及完整63项 schema/28表纯读均通过。独立正常证明、原失败/修正、唯一产品 PR review/merge、W 验收归档与 PM 能力交付分别取唯一任务及 [原 Issue](https://github.com/wcyws/xui/issues/2237)/消息箱实际记录。原 W/thread/detached树与 PM 配置保持，不另建 Role/PR；C27-F05→C10-F01旧边已按真实纯读调用纠正，535 Functions与永久ownership不变，C02-F54仍为DD。YAML/C27-F06与整项备份恢复仍未交；#2232/mask暂停、全部accepted和旧资源保持，本题无VM/NAS/真实SSH或身份Binding/A-B业务写。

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

唯一PM14-2184/Worker2185、原分支和[PR2186](https://github.com/wcyws/xui/pull/2186)保持。当前[DD合同](workers/dd-reinstall.md#正式-role本任区间与单写者)已完成2981文档/spec审查，2991明确扩段至同六资产正式发行、原PR和完整生命周期；PM独占最终review、current/catalog、发行/merge与Worker验收。

不同预封输入的正常System确认、真实key候选/Cancel/CAS/fresh、一次prepare/reboot/最终系统、匹配干净管理/Restore首次B0、非零双向新增精确原B及同DB-key新Controller/browser五GET零写已由前任PM实际核过。Hccb31c88/Rf155ad28/v0.1.6六原资产已匿名复核并转正式；旧首browser、去重算法/窄中断和原失败/unknown/raw按版复用。原件入口取唯一DD合同，不复制私料或重跑现场。

Controller启动分类后的完整verify-only继续已以6aeb6f13独立复核：保全准入、历史和原receipt，已完成步骤不重放；本地17项通过，不冒新增现场。普通Apply window_invalid及空sourceRevisionId语义保持，无fresh-limits新能力。当前文档/spec已完成，原v0.1.6六资产已正式发行；产品合并、Worker完整交付/验收归档及PM生命周期由2991原段收口，精确事实分别取Issue2184/2185及消息箱。writer=null，正常产品Agent/Core保留，无新现场grant。

## 已交 Controller 能力与证据

[#2133 正常 Controller 完整备份恢复](workers/controller-recovery.md#pm-独立验收与交付)已接通并经PM派前不同literal/新DB-key/oracle独立亲验：正常System原包下载/预检/确认、root真实排空/换库/重建、同原Task、整轮纯补账后周期/F12，错key/坏包拒绝和真实listener失败保原件，以及Linux/Docker新实例原key/目标配置TLS均有原件。离线partial/unknown、安装与执行分开，旧Task不重放；源码/许可/最小材料/四旧Go失败的基线复现边界取唯一任务。

R1-A已决并落PRODUCT/确认页：备份中心身份/Binding/启停/额度/周期成为新权威，接受后续中心编辑/manual reset丢失及可能重允，Node现配置/累计/source/A/ACME保持。XUI provider直接调用；适用3x-ui片段实际移植并保GPL来源/必要差异，3x-ui仅本题起点。该#2133时点不含Node备份恢复；当前正常Node能力由上方#2139接续，DD与Relay仍相应owner后继。

Controller结果的Worker[#2134](https://github.com/wcyws/xui/issues/2134)、产品[PR#2135](https://github.com/wcyws/xui/pull/2135)及原件保全、实际验收归档和资源交回事实只取原[#2133](https://github.com/wcyws/xui/issues/2133)终包/正式消息箱，不构成本轮Node执行权。领域tracking仍为[#1081](https://github.com/wcyws/xui/issues/1081)；当前Node目标与唯一Worker/产品PR沿上方[#2139任务](workers/node-recovery.md)及其原Issue，本题唯一Worker已在原记录明确排空交回，PM以派前封存的独立输入完成正常入口、真实进程/原账本/限制/灾损与故障亲验，本题活动已排空且正常资源保全。产品review/merge、Worker验收归档及静态原件/执行权的最终交清由PM负责，精确事实只取#2139终包/正式消息箱，不与#2133混写。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM14/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C27-F01 BackupController](workers/C27-F01.md) 保存 SQLite Artifact leaf 的交付证据，不表示配置打包、HTTP/UI 下载或恢复整链完成。
