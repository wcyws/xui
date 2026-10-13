# 第二轮跨域文档复核

首批为 [Reviewer #1307](https://github.com/wcyws/xui/issues/1307)，父任务 [#1303](https://github.com/wcyws/xui/issues/1303)。首批阅读与代码核对基线 `4fe503f2d6766d3b5bb7c873f14911e813565163`；恢复后已集成 `1a6d65f4bae24dbeab70a0439a551a084396d1c7`，核对两基线间 `internal/`、`cmd/`、`migrations/` 无差异，以下源码证据继续适用。本报告记录本批实际范围、修订及交给 owning PM 的具体问题，不代表全部文档或产品验收。

## 实际阅读范围

| 范围 | 本批实际读取 |
|---|---|
| 启动与职责 | 全文：docs/README、USER_REQUIREMENTS、USER_DIALOGUE 索引、archive/README 索引、routes/REVIEWER、DELIVERY、GITHUB、ZCODE_COLLABORATION、REVIEW_PROGRESS。历史索引目标未默认展开。 |
| PM README | 全文16份、基线2321行：PM00/01/02/03/04/06/07/08/09/10/11/12/13/14/15/16。PM05/17 README 未全文读取，其领域修订已随 main 集成；恢复后全文重读 PM01 最新 README，保留 #1312 已合并内容。 |
| Task | 全文5份：PM00 `c00-f03-nodes-composition-140.md`、`C01-F29.md`；PM01 `n00-f03-xray-service-1188.md`；PM07 `bundle-single-config-1171.md`；PM09 `dashboard-summary-read-contract-625.md`。恢复后全文重读 PM01 已修订的同一份 N00-F03 task。其他 task 未全文读取，包括 PM04/06 的前轮报告所称范围；不承接为本批全文证据。 |
| Catalog | README 全文；FUNCTION_CONTRACTS 与 active CSV 定向读取 C01-F10/F29、C02-F02/F17/F18/F20/F56/F58、C06-F03/F04、C10-F02/F06、C28-F01、N00-F03/N04-F02及对应 caller/callee。API_COMMANDS 只读相关 GET/PATCH/compile 路由及冻结段；reference_manifest 仅检索定位，没有全文审查。 |
| 代码全文 | `internal/controller/tasks/{run,get}.go`、`internal/contracts/task/task.go`、`internal/controller/httpapi/tasks/handler.go`、`internal/controller/httpapi/dashboard/handler.go`、`internal/controller/dashboard/persisted_summary_reader.go`、`internal/controller/store/nodes/list.go`、`internal/controller/app/migrations.go`、`internal/node/xray/start_configured_core.go`、`migrations/node/slots/migrations.go`、`internal/controller/httpapi/drafts/{handler,compile}.go`、`internal/controller/drafts/patch.go`。 |
| 代码局部 | `app/controller.go`构造/Services注入段、`httpapi/router.go`注册段、`cmd/xpanel-controller/main.go`45–95、`drafts/preview.go`1–175。Task update_status、Xray runtime binder 等只作符号/调用定位；测试只定位既有证据，本批未运行产品测试。 |

GitHub fresh 核对了 #140 关闭，以及 #1172/#1184/#1190/#1194/#1280/#1286 的合并 metadata；这些事实仅佐证已读源码，不替代内容审核。未对其他领域全部 Issue/PR、Role 或旧远端任务目录进行全文审核。

## 已修订

1. PM01/02/03/04/06/07/09/10/11/12/14/15/16 共13份 README 的通用 Reference 规则统一链接 [用户要求](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)，要求先实际读适用源码/模板/调用流程，再结合 XUI 择优并记录来源。Supervisor 追加授权 PM13 同一段，删除其默认免读外部源码的豁免。领域参考表、有效规划与合同不变；PM05 同类模板由其自身文档 PR 处理，本批未代改。
2. C02-F56 Task GET 和 C02-F58 Dashboard GET 实际没有 DecodeJSON；删除两条错误 C02-F02 边，并同步 callee 反向 caller、CSV 与完整合同。C02-F58 不读取 range，修正其 Input。API_COMMANDS 的这两条 GET 路由正确，无需改动。
3. C28-F01 的真实 PersistedSummaryReader 先调 NodeRepo.List，再逐节点 GetLatest。补 `C28-F01 → C01-F10`，同步 NodeRepo.List 反向 caller；保留已有 Snapshot 读取边，不把 read model 可用误报为 polling 已完成。
4. C06-F03 实际返回持久 Task，terminal 是 `success`；只由 Task HTTP adapter 映射成 `succeeded`。同步 CSV/完整合同的 Output 与 Result，保留中断任务不得自动重放的有效要求。没有删除 SetPhase、其他 caller 或未实现的有效规划。
5. PM17 提供线索后，本批实际核对 C02-F18/C10-F02 的 PATCH 装配，以及 C02-F20/C10-F06 的预览装配，删除四处“router/app 留后继”的失效说明，同步 CSV `state_contract` 或 `debug_event` 对应字段。#1280 merge `0ff2f4c7`、#1286 merge `0f51283f`；API_COMMANDS 已正确。保存不等于 Push/Apply；其他 caller、Push/Revision/Agent writer 的后继边界保留。

Catalog 共修改10个 Function 行的相关字段，删除2条假边、增加1条真实依赖。Function 数量、点数、ownership、有效规划边均未因“未实现”而删除。

## 交给 owning PM 的已确认问题

以下位置基于上述阅读基线，不是另一套派遣指令；由 Supervisor 协调 owner 在各自文档任务修正，使用前核对当前行号和是否已被后续修订。

本批原 PM09 待办已由 `5f39de74` 修正；本次定向核实实际修订和装配，见[续批报告](REVIEW_2026-09-14_ROUND2_BATCH2.md#已解决-owner-问题的复核)。

原 PM01 N00-F03 消费说明问题已由 [#1312](https://github.com/wcyws/xui/pull/1312) 修正：恢复后逐字核对 README 与 task，均已说明 #1190 及真实 binder/start/进程核对。该项不再列为剩余问题；首批 #1313 相对当时 main 仅改变 PM01 通用 Reference 一行；该交付已进入本总 PR 的 main 基线。PM00 两项已由 [#1314](https://github.com/wcyws/xui/pull/1314) 修正，PM07 后续依赖与旧 Slot 说明也已整理；恢复时实际核对对应任务正文与 PM07 README 相关段，见[续批报告](REVIEW_2026-09-14_ROUND2_BATCH2.md)。

PM09 的 provider/read-model 与 polling 混写、Task List与单运行collector旧说明已清理；后续范围与精确证据见[续批报告](REVIEW_2026-09-14_ROUND2_BATCH2.md)。

当时未完整核验 PM01/03 的 Agent config writer/Core/API 传递和 health 运行行为；该未核范围不能继续作为当前欠账，后续交付见 [PM03 管理安装](../pm/PM03/workers/bootstrap-managed-node.md)。PM08/10/16 的40份正文由续批全文复核，文档发现经 owner 修正；原始阅读计数不随续批增加，本批未改 catalog/API 产品目标。

## 验证与索引交接

本批只验证文档。恢复后自查通过：19个允许文件；14份 README 各仅 Reference 段一行有差异；10个 Function 的指定字段与完整合同对应一致；相关 caller/callee 与 edge 正反向一致；只删除2条假边、增加1条真实边，其余调用边内容不变；534个 Function 的数量、点数、ownership及其余字段不变。253个本地链接/锚点检查通过，`git diff --check` 通过。相对最新 main 未修改业务代码。有效规划、领域 Reference 表、用户原文和保全资源保持。没有运行产品测试、宣称端到端验收或制造 Zcode 投递。

[REVIEW_PROGRESS](REVIEW_PROGRESS.md)登记本批实际范围。全局 `docs/archive/README.md`“本轮有效审查与修订记录”由 Supervisor 增加本报告入口，不由 Reviewer 越权修改。最终 PR、分支和任务收口回执见 #1307。

## 全局治理收敛

本节是同一第二轮总任务 #1303 / PR #1304 的治理复核，基线 `ee966aed875cc1e321de6db245fe36d3821b1114`；不以先前113份领域阅读代替结论。用户关注的组织、项目框架、职责和文档规则已有一致的主干，治理批次曾发现会诱发重复新建、越权收口或跳过参考源码的文字。下述修正已在允许路径落盘；Supervisor 的 `582551d0` 已同步入口、模板与 current/索引，本次逐项复核通过。已知领域文档发现亦已由 owner 修正；允许路径内已确认内容问题已处理；最终结构检查发现的5项历史入链缺口已由 Supervisor 补全并复验，位置见续批报告。总 PR #1304 已合并，生命周期终态见[#1303最终回执](https://github.com/wcyws/xui/issues/1303#issuecomment-5664495295)；结论不覆盖未读范围，也不能保证以后绝不出错。

### 逐文件实际范围

以下23份均在治理批次全文读取；本次最终收敛仅按变化定向复核，不重复计为全文，目录定位不计阅读：

| 文件 | 核对结论/处理 |
|---|---|
| [docs/README](../README.md) | 唯一启动链、权威顺序与职责主干一致；末尾启动语句与过度完成声明已由 582551d0 修正，本次定向核实。 |
| [USER_REQUIREMENTS](../user/USER_REQUIREMENTS.md) | 全文；最新复用授权、当前治理优先级、Reference顺序、文档删除/原文保全与产品目标明确；无需改产品裁决。 |
| [USER_DIALOGUE](../user/USER_DIALOGUE.md) | 全文；最新用户关注点已进入专题索引，历史仍按需展开。 |
| [SUPERVISOR_REMINDER](../user/SUPERVISOR_REMINDER.md) | 全文；职责/临时任务正确，PM02与治理结论已由 Supervisor 同步；总任务终态已在 #1303 最终回执闭合。 |
| [archive/README](../archive/README.md) | 全文；原文/必要证据与失效指令分界正确；治理入口及PM02 catalog结果已由 582551d0 登记。 |
| [routes/SUPERVISOR](../routes/SUPERVISOR.md) | 全文；改为按新建/恢复边界安排Reviewer/PM，避免把“安排”一律解释为新建。 |
| [routes/REVIEWER](../routes/REVIEWER.md) | 全文；澄清阶段返回不等于新任务、既有总PR集成不另建、授权文档交付完成后由Supervisor管理生命周期。 |
| [routes/PM_INDEX](../routes/PM_INDEX.md) | 全文含真实Worker模板；Reference栏不再只填“无”，须按canonical记录已查范围与实际依据。 |
| [DELIVERY](DELIVERY.md) | 全文；修复恢复/assigned cwd、文档共享目录、PM Session归档和高层验证责任歧义，默认并发与本轮限制分开。 |
| [GITHUB](GITHUB.md) | 全文；产品生命周期与文档集成者分开，同一总PR参与者不得自行merge/另建；额度恢复不免除正常fresh核对。 |
| [ZCODE_COLLABORATION](https://github.com/wcyws/xui/blob/46479658264e2cd90f40367e97a55f0b59c60d9c/docs/core/ZCODE_COLLABORATION.md) | 全文；接口启用、外部运行未知、自然发布/返回验收边界一致；禁止投递项旧“Slot apply”改为当前节点配置Apply。 |
| [ARCHITECTURE](ARCHITECTURE.md) | 全文；主链与PRODUCT的中心保存、单配置、A/B额度、Core边界一致；澄清共享包不等于全部归PM00。 |
| [PRODUCT](PRODUCT.md) | 全文；保留既有业务目标、离线/恢复、身份、Node PATCH、host-key确认等裁决；本次不改。 |
| [REFERENCES](REFERENCES.md) | 全文；删除契约明确免读、Supervisor一律不查源码和默认经Reviewer入链的歧义；实际阅读与是否clone分开。 |
| [STATUS](STATUS.md) | 全文；明确只是最近观察与产品缺口；PM02两项catalog和治理结论已同步，ac9310b5 已登记所有 owner 返回；最终 Review 结果已同步。 |
| [catalog/README](../catalog/README.md) | 全文；字段、函数目标、调用边与live状态边界正确，不把边存在等于生产已接通。 |
| [source/README](../source/README.md) | 全文；只指向current，无第二套Role入口；未将旧字段名当用户当前目标。 |
| [交付技能](../skills/xui-multi-agent-delivery/SKILL.md) | 全文；只引用canonical，没有独立模型/并发矩阵；其Reference入口随本次canonical修正生效，无需新增技能。 |
| [.github/ISSUE_TEMPLATE/config.yml](../../.github/ISSUE_TEMPLATE/config.yml) | 全文；允许blank issue，可承载文档任务，不强造Function。 |
| [.github/ISSUE_TEMPLATE/function-task.yml](../../.github/ISSUE_TEMPLATE/function-task.yml) | 全文；仅Function用途，目标/路径/最小证明与GITHUB一致。 |
| [.github/ISSUE_TEMPLATE/pm-tracking.yml](../../.github/ISSUE_TEMPLATE/pm-tracking.yml) | 全文；领域tracking、current与交接字段一致。 |
| [.github/ISSUE_TEMPLATE/zcode-frozen.yml](https://github.com/wcyws/xui/blob/46479658264e2cd90f40367e97a55f0b59c60d9c/.github/ISSUE_TEMPLATE/zcode-frozen.yml) | 全文；与协议frozen字段一致；填表不代替PM准入判断，不实际投递。 |
| [.github/pull_request_template.md](../../.github/pull_request_template.md) | 治理批次全文；582551d0 已改为 Role/Task 或 document Issue，产品 PM/Function/Worker 字段按适用填写，本次定向核实。 |

另全文读本报告、REVIEW_PROGRESS、BATCH2及PM02领域修复报告；历史仅全文展开本次第二轮用户原文与2026-09-14 Supervisor职责纠正原文，用于核对复用、目录及模型裁决，没有通读历史。PM02 `068d80e5` 的16份修订正文定向核对，不计新全文；此前40份PM08/10/16未重做。

代码仅全文读 `internal/controller/nodes/update.go` 与 `internal/controller/credentials/view.go`；catalog完整读C03-F02/C04-F05，API_COMMANDS只读HTTP目标段，module map仅读PM00/01段及相关shared owned paths定位。其他源码、测试、catalog、历史目标没有全文审查；本次是规则一致性和静态场景检查，不是全产品终验或新的外部源码研究。

### 已修根因与静态场景推演

| 场景 | 发现及修正后的路径 |
|---|---|
| 新建独立产品任务 | 仍由Supervisor安排PM、PM管理唯一Worker；模型矩阵与默认并发上限不变。启动提示含唯一链/owned current/代码及文档路径；产品合并仍由integrating PM。没有增加Reviewer常驻审批。 |
| 额度中断后继续同一任务 | 原“每个新任务必须新Session”容易吞掉同任务恢复。DELIVERY明确恢复/返修不属于新建，沿原Issue/branch/PR，按最新复用授权；GITHUB的“继续”只免重复额度询问，不能省略fresh任务/路径核对。已交付产品不重复做，文档总任务后续复核可继续。 |
| 恢复分配为共享cwd | assigned指创建或恢复实际分配，文档Reviewer/PM不因Role名被强迫另建worktree；明确写入归属并保护他人成果。产品PM/Worker仍默认隔离；目录许可不等于产品或他人文件写权限。 |
| 产品PR验收/合并 | 删除DELIVERY将PM Session一起交integrating PM收口的混写：PM验收、merge、收口Worker及其临时工作区，Supervisor管理PM结束/归档。Wave能力由PM给运行证据，Supervisor核对，不能据“抽查关键测试”转为自行产品终验。 |
| Reviewer向既有总文档PR提交 | GITHUB/Reviewer route明确沿指定对象、只写允许路径，按任务指定集成者merge；本次Reviewer只commit/push，总PR由Supervisor收口。获独立文档PR合并授权的Reviewer可完成自身交付，不再把产品禁merge误用为文档禁merge。 |
| 实现细节或参考冲突 | REFERENCES旧“契约清楚不拉源码”与用户顺序冲突；现为先实际读适用源码，再按XUI择优，clone是可选读取方式。模板、技能、PM路由均回到同一canonical，不把未指定Reference或本地无缓存当免读理由。 |
| 跨域shared contract修改 | ARCHITECTURE不再泛称PM00负责所有共享契约；按module map区分result/errors/task、command、bundle及领域类型，仍指定唯一落盘者；consumer可评审但不自动取得写权。 |
| 临时限制、旧状态与Zcode | 本轮限制按用户指定范围优先，未把临时串行/上下文数字写进长期矩阵。用户要求决定目标，fresh代码只证明实现，STATUS/历史只提供观察。Zcode协议继续启用；none必须说明具体未触发/不可投递原因，不能写成全局禁用。 |

PM02附带修订：C03-F02 responsibility精确为四字段Node PATCH，流量模式仍归独立TrafficPolicy；C04-F05保留含id目标并明确当前三字段实现差距。完整合同/CSV同步，调用及反向边不改。BATCH2已同步PM02与随后PM03/08/10/16的处理结果；产品缺口不因文档修正变成已实现。

### Supervisor 同步核验与最终收口

| 原请求 | 实际核验结果 |
|---|---|
| README 启动语句的新建/恢复边界 | `582551d0` 已引用 DELIVERY，并明确同任务用户复用授权；本次核对 diff/正文。 |
| README 的笼统“旧规划已删除” | 同提交已改为限定已清范围、引用 REVIEW_PROGRESS 与 owner 报告，不再宣称全仓清零。 |
| PR 模板只有产品 Role 字段 | 同提交已增加 Role、Task/document Issue，PM/Function/Worker 仅产品适用。 |
| 提醒、STATUS、archive 索引与 PM02 catalog 请求 | 同提交及后续 `ac9310b5` 已登记治理结论、PM02 catalog 和全部 owner 返回。本次获授权同步五份 PM 报告的已解决请求，未改其领域合同。 |
| Issue/PR 的“各 PM 新建 Issue/PR”旧指令 | 本次 live 核对 #1303/#1304 正文，均已采用原总分支集成。最终回执后Supervisor已同步PM16处理结果；不能据旧状态重启已交付任务。 |

Supervisor已同步本次最终Review、1Panel清理、验证结果与五份历史入链，PM10索引旧待办已清。合并、main与Role生命周期终态见#1303最终回执。没有新的产品裁决请求。

USER_REQUIREMENTS、USER_DIALOGUE与PRODUCT的当前裁决无须为本次修正改变。全局原文与索引仍由Supervisor维护；不新增第二份治理总报告或长期临时规则。

### 验证与仍需注意的执行风险

静态推演已消除本次授权文件内的上述矛盾，沿入口可判断谁读、谁改、谁验收、谁合并以及谁归档。治理提交 `46479658` 的结构验证通过：13个允许文档，455个本地链接/35个锚点；534行CSV仅两处指定字段变化，完整合同一致、相关正反向关系有效，edge文件逐字节不变；PM数量/点数映射与diff-check通过。产品目录相对main无差异；exact提交回执见#1303。规则核对本身没有启动新Role、Worker、产品测试或流程gate。最终总 PR 的结构验证、实际新增阅读与未读范围见 [续批最终核验](REVIEW_2026-09-14_ROUND2_BATCH2.md#最终定向核验与范围)。

文档不能保证模型每次执行正确：恢复工具可能返回延迟/错误状态；多份current可能再次漏同步；共享cwd的新写入可能改变归属；代码与产品目标可能继续不一致；长会话仍可能从旧摘要错误恢复。应按已有fresh核对、唯一写入者、PM证据验收、同轮文档责任与Supervisor防漂移规则执行，不新建一套脚本审批。已定位的PM03/08/10/16文档残留已核实修正；原有产品缺口仍在STATUS，不属于治理已解决的能力。三处源码旧注释仍在文档授权范围外，见续批报告最终核验。主干更明确，不等于未来零风险。

Zcode: none（本次只修治理文字及既有catalog两字段，没有新增Reference manifest ID，#287未触发；没有新增稳定DTO或独立场景包需求，#288不因文档复核自动触发。已自然读取相关Reserve触发条件及公开labels，动态查询回执只留#1303，不把队列状态固化为治理规则。没有制造投递，也没有关闭已启用接口）。
