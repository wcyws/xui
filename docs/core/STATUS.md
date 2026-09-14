# XUI 当前状态

最近核对：2026-09-14。Git/GitHub/Role与代码使用前fresh查询；本页保留当前能力与依赖，不保存逐轮调度日志。

## 本次工作

第二轮文档总任务 [#1303](https://github.com/wcyws/xui/issues/1303) / 唯一草稿 PR [#1304](https://github.com/wcyws/xui/pull/1304)仍未收口。所有后续修订继续原总分支；本次仅文档与协作模板，不启动产品开发。Supervisor使用用户授权的共享工作区，所有Role和工具按本轮临时要求串行。

用户优先关注的组织架构、项目框架、Role职责、用户要求与文档规则已完成本次全文复核和静态场景核对，见[治理结论](REVIEW_2026-09-14_ROUND2.md#全局治理收敛)。已修正新建/恢复混淆、文档与产品合并权限、PM归档责任、共享契约ownership及Reference免读旧豁免；Supervisor已同步README启动语句、PR模板、提醒和索引。本结论限于报告所列正文与场景，不保证未来零错误；工具状态延迟、状态漏同步和上下文漂移仍须按既有职责处理。

已合并的独立文档交付：PM05 #1309、PM17 #1308、PM01 #1312、跨域Reviewer #1313、PM00 #1314；原Role已返回并完成对应归档/干净工作区回收。后续PM06/07/09/04/13/02/03/08/10/16及Reviewer修订均已进入总PR，尚未随总PR合并。详细范围和独有证据从[archive索引](../archive/README.md#本轮有效审查与修订记录)定位，不以PR状态替代全文审查。

[续批报告](REVIEW_2026-09-14_ROUND2_BATCH2.md)的既定113份README/task/WEB已全部全文读取；PM09/04/13/02指定文档待办及PM02两项共享catalog残留已清。PM06本轮仅重读README及13份task，另18份沿前轮证据未重读，不计为本轮全文。其他独立批次范围以各owner报告为准。

PM03自下载/Agent/consumer文档已修，见[领域报告](../pm/PM03/DOCUMENT_REPAIR_1303.md)；源码内旧注释保留为本轮范围外建议。PM08三组指定文档待办已由[领域报告](../pm/PM08/DOCUMENT_REPAIR_1303.md)记录修正。PM10计量/策略/身份文档已修，见[报告](../pm/PM10/DOCUMENT_REPAIR_1303.md)。PM16四GET/rich Task与已合并状态已由[报告](../pm/PM16/DOCUMENT_REPAIR_1303.md)记录修正。已指派PM全部最终返回并归档，领域已知待办均已修入总PR；原Reviewer现在收敛报告、1Panel旧待确认口吻与已解决表项，完成最终文档结构核对。随后由Supervisor完成总PR/Issue、本地远端main及Role生命周期；不得提前以领域返回声明总任务已完成。

## 上轮已交付范围

上一轮限定范围的文档清理已交付：PM04 [#1300](https://github.com/wcyws/xui/pull/1300)、PM06 [#1301](https://github.com/wcyws/xui/pull/1301)清理领域说明；全局 [#1302](https://github.com/wcyws/xui/pull/1302)删除18份失效交接/请求，精简30份Review，修正current、索引、三处错误调用关系与精确消费说明。用户原文、有效合同与必要验证证据保留；本次未修改产品代码或增加功能完成数。

旧共享文档已在仓库外备份并更新，原224项文档差异已消除，不再冻结在06ccb0e3。本地main与远端同步、任务归档/分支回收的最终回执见[Issue #1297](https://github.com/wcyws/xui/issues/1297)。本次范围为相关全局文档和PM04/PM06领域文档，其他PM仅精确引用/消费说明同步，不冒充全仓全文审查；未派遣新的产品任务。

## 已交付能力

| 能力 | 当前边界与主要证据 |
|---|---|
| Controller与通用API | 启动、SQLite、密钥/HTTPS、嵌入SPA、Task读写/列表/重试及Dashboard持久快照装配；[PM00](../pm/PM00/README.md) |
| 持久Draft与绑定读取 | F21/F22真实初始化/保存；PM04显式事务读已供PM17同次冻结，绑定/凭据不复制为第二份Draft真相；[PM17](../pm/PM17/README.md)、[PM04](../pm/PM04/README.md) |
| 配置生成与预览 | 完整typed聚合、CompileNode、raw patch保护与最终Trace已被真实持久预览消费；[PM05](../pm/PM05/README.md)、[PM06](../pm/PM06/README.md)、[#1264](https://github.com/wcyws/xui/pull/1264) |
| 中心读取/保存/编译HTTP | GET、PATCH、compile均接真实Controller/Services/router；分别[#1294/#1296](https://github.com/wcyws/xui/pull/1296)、[#1278/#1280](https://github.com/wcyws/xui/pull/1280)、[#1284/#1286](https://github.com/wcyws/xui/pull/1286)。GET缺行可初始化，F08失败仍保留该初始化；不承诺跨读取快照。保存不推进节点已应用状态，编译不保存Draft |
| 单运行配置基础 | Bundle v2、目标检查、运行状态存取/IPC、服务绑定、Core启动与VLESS热移除已交付；[PM07](../pm/PM07/README.md)、[PM08](../pm/PM08/README.md)。这些基础不等于完整Apply或资格执行 |

最近GET装配的[PM独立验收](https://github.com/wcyws/xui/pull/1296#issuecomment-5660742091)与[最终包](https://github.com/wcyws/xui/issues/17#issuecomment-5660775887)证明真实SQLite初始化、既有完整Draft不变、绑定视图和错误后的初始化保留/reopen；验收与merge产品树一致。adapter三项注入依赖测试的边界及更正见[PM17证据](https://github.com/wcyws/xui/issues/1253#issuecomment-5660603270)，不冒充生产集成。

实现覆盖估算为193/534项、520/1571点（33.1%），来自[固定基线统计](PROGRESS_2026-09-13.md)加已交付增量；装配补强不重复计数。这不是全产品端到端完成率，本次文档整理不重新计数。

## 尚未闭合的主链

1. 其余Draft编辑/校验/差异入口、UI与真实Profile来源；缺Profile时应保留真实解析错误。已有GET/PATCH/compile不得重复派遣。
2. PM03→PM01同源Agent API配置传写；已有Agent config reader不能替代上游来源。
3. PM07/08固定revision与Bundle、节点Apply、限制重施加、真实运行回报与中心已应用确认。上传、检查、policy落库或unknown均不能冒充成功。
4. PM10同次编译产物/身份/资格消费、限制评估执行、跨节点贡献账本与资格同步，以及生产Agent装配。计数与policy存储已有，不能写成持久层整体缺失。

5. PM01 Agent健康查询的组件unhealthy结果尚未符合成功data保留目标：provider返回partial与error，公共IPC错误响应丢弃partial。目标仍以[API合同](../catalog/API_COMMANDS.md)和[PM01](../pm/PM01/README.md)为准；本轮只记录差距，不改产品。

上述是产品缺口，不是恢复旧stack的任务队列。下一产品任务须按真实依赖和用户授权选取；本轮仅整理文档。

## 协作与保全

Zcode公开协议继续启用；Supervisor/PM在自然调度和收口按[协议](ZCODE_COLLABORATION.md)查询返回及Reserve触发，不因队列空制造工作。#291/#1265已验收并合入mirror，不重接。本次文档清理不满足独立低成本产品投递条件。

本地main在自然收口后与origin/main同步；存在他人未交付修改时先确认归属。c002原ref/完整归档、PM17六个preservation refs及旧stack依赖仍按明确保全要求保留，不能因旧说明删除而清理实体。具体保全证据由[既有公开记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)定位；使用前核对，历史任务状态不作为执行指令。
