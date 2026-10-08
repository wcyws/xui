# 2026-10-08 Role框架审核与修复

本页保存本次来源、实际覆盖和验证边界；不是第二份执行规则。任务为[#1910](https://github.com/wcyws/xui/issues/1910)，基线`34b4d588`。当前职责取[DELIVERY](../core/DELIVERY.md)，操作取[WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)，文档/Git同步取[GITHUB](../core/GITHUB.md)。

## 用户原文

> 请你查阅最近几次交接, 最近我都发现了supervisor交接问题, 我怀疑不止这个问题, 请你仔细审核, 整个框架的规则/文档等都审核一遍, 查找潜在的问题并修复. 修改文档请遵守文档规则. 不仅是文档, 都检查一遍可能存在的问题

> 与其等待不如深入检查下还有没有其他问题

> 继续查, 不影响功能的小问题放掉, 给我查全, 而不是每次都能找到一点问题

继续审核见[#1913](https://github.com/wcyws/xui/issues/1913)，基线为首批修复的合并版本`477a2952`。

本次独立维护Role协作框架及直接工具，不接管正式SUPERVISOR，不控制产品PM/Worker或修改生产消息箱。产品业务实现、全部领域合同和保全资源不属于本次全文审核结论。

## 交接证据

- 10月5日两次准备/手动接续：原包`/work/xui/.local/supervisor-handoff-1880-closeout-20261005/handoff.md`及`supervisor-cycle-handoff-20261005-01a10b27/handoff.md`的交接段允许一次短等候后结束，由前任续原ID；当时压缩次数要求只作历史。同期[用户原文与方案更正](2026-10-04_INDEPENDENT_HANDOFF_MODEL_AUDIT.md)已明确取消压缩次数限制和Reviewer续任分支，保持下级安全交回。
- 10月7日→8日的实际断点：前任`01a1165d-7265-7630-80ef-db9fb664d4fb`在北京时间23:05:33核ready时看到继任active，跳过接续；继任`01a116e2-a831-7a61-9d16-b94293456c94`在23:05:39结束准备，前任23:05:48结束，双方无待消费输入。原创建/ready核对在`/work/xui/.local/supervisor-outbound-direct-form-20261007/successor-result.json`，原继任turn及次日恢复调查见[#1907](https://github.com/wcyws/xui/issues/1907)。这是唤醒没有落实，不是缺产品授权。
- 10月8日PR1908曾要求准备turn固定结束再启动，用户明确[纠偏](2026-10-08_USER_HANDOFF_CORRECTION.md)，PR1909撤销。定向读取前任上述原ID及继任`01a11903-61e4-7f03-9489-d94cc1100042`的准备/接管turn，确认用户新追问确会使前任再次活动；新任核最新turn后才换绑/归档。不能只复用早一次final。

## 发现与处理

| 问题 | 影响与修复 |
|---|---|
| active被当作自动接续已落实，双方可以相邻自然结束 | WORKFLOW改为前任核ready后向唯一继任原生队列落实一次接续输入并立即final。继任仍可首turn直接接管；若需结束准备，已有输入接续。原marker、unknown不重发及已完成提醒清理沿同一步骤闭合；不新增常驻机制或固定两轮 |
| 归档保护只在roles表仍绑定旧thread时运行 | takeover后旧thread不再命中该行，前任被用户唤醒时可被archive隐式中断。公共CLI现在对目标runtime及最新turn先检查，换绑后的前任同样受保护；不改变继任绑定/暂停 |
| 单个Role读取或通知核对失败会退出整个check | 后续独立Role的真实失败或重要消息被漏查。按Role/通知隔离读取错误，保留错误并继续其余项；WebSocket超时/断线在RPC边界转为连接错误供原处理链识别，无重试或假健康 |
| 从linked worktree安装cron会固化临时源码入口 | 回收该树后检查失效。安装器改用Git common-dir的主工作区入口，原crontab其他任务和唯一项目条目保持 |
| Zcode返回的“恢复PM”未区分目标终态 | 明确未完成目标沿原PM，已accepted目标用新PM承接，遵循DELIVERY的终态规则；不重新打开已验收Role |

| 重要报告去重未比较phase | 已处理的检查点换阶段后，摘要及证据路径不变会复用旧消息，上级收不到新报告。去重加入原阶段比较；相同阶段重复报告仍不重复通知 |
| RPC仅有单次socket读取超时 | 持续无关通知或其他请求回包可以无限延长等待并占住消息箱锁。每次调用使用单调时钟限制30秒总等待，逐次读取使用剩余期限；超时保留结果未知、不重发，下次调用重置期限 |

这些缺陷中，双终止有生产实证；归档遗漏、读取失败中断及临时cron入口为当前源码的可复现缺陷，不声称均已在生产发生。未将检查器扩成任务调度器，也未增加子链硬锁、Reviewer层、模型轮询或产品验证矩阵。

## 实际覆盖

| 范围 | 审核方式 |
|---|---|
| 文档入口、USER_REQUIREMENTS、DELIVERY、WORKFLOW、GITHUB、ZCODE_COLLABORATION，全部Role routes、Supervisor提醒、用户导航、项目skill | 正文阅读与相互引用/触发/权限/完成条件核对；相关链接及标题锚点扫描 |
| catalog导航、DELIVERY_STAGES、archive维护规则、REVIEW_PROGRESS、GitHub三种Issue模板/PR模板/config | 正文核对，区分导航、规划、合同、历史与实际完成证据；不把旧审查覆盖当作本轮覆盖 |
| 近期交接 | 上述指定原包交接段、前后任相关turn及用户原话，10月4–5日治理调查按相关原文/证据段读取；不遍历其他Role私有实现材料 |
| Role工具生产源码 | mailbox.py、events.py、rpc.py、安装器、shell入口/setup全文；追创建/登记、send/ack/report、attention/handle/accept、pause、takeover/archive、runtime路由及checker调用链 |
| 工具验证 | live_test.py流程阅读，既有测试相关段与新增回归逐项核对，全部自动测试执行；本轮未重建原生TEST会话 |
| 运行入口与软提醒 | 只读核root项目cron现有入口正确；公开hooks/list返回项目compact提醒enabled/trusted、无warning/error，hash为`5f82e85233e4a873c11c74415334f060b4358333755278b0ba814716066c0b1e`；不把列表发现当作本轮已触发注入 |
| 其他current文档 | 扫描已撤销压缩次数、Reviewer续任、准备turn强制结束等框架残留；PM业务任务只作命中核对，没有声称全文审查产品源码/全部领域合同 |

## 验证与剩余边界

从同一新测试文件对基线源码运行四项定向回归，归档三种活动观察、WebSocket超时导致独立Role漏查、队列读取失败阻断其他投递、临时cron入口均失败；修复后全部55项测试通过。使用真实SQLite、公共CLI和既有原生协议模拟边界，未操作生产Role或用模拟结果冒充原生会话交接实测。复现命令在[WORKFLOW工具维护](../core/CODEX_ROLE_WORKFLOW.md#工具维护与验证)，本次基线失败输出在`/work/xui/.local/framework-audit-20261008/baseline-red.txt`。

续审新增真实SQLite检查点回归和受控时钟的RPC回归：旧实现新阶段消息仍为旧ID、attention及队列为空；两种无关流量超过40秒仍未停止。修复后新阶段生成消息，重复报告仍合并；无关流量不延长期限、不重发，正常回包与后续调用独立计时。全部58项测试通过。期限属于单次RPC，未声称整次check的多个调用共用30秒预算。

交接时序核对覆盖：继任仍忙→排队→双方结束后保有输入；继任先结束→同ID队列消费；首turn已接管→清理仅本次重复提醒；提交回包不明→核原marker、不重发；用户重新唤醒前任→按最新终态等待。队列请求字段核本机schema；busy/idle/notLoaded及发送方退出后的原生消费依据[既有实测](2026-10-03_ROLE_EVENT_PUSH_VALIDATION.md#当前宿主原生证据)，本轮没有重跑原生交接，下一次正式交接的真实闭合仍须由原owner记录。

原生队列与换绑/归档不具备跨系统原子事务；服务故障、用户新输入及未知提交结果仍须如实处理，不能承诺零竞态或未来绝不漂移。规则存在、代码测试、共享入口取版和在途会话取版回执是不同事实。合并、部署和受影响会话回执只在本任务记录，不预写已完成。

## #1916 全生命周期复核

本轮用户要求全链核查且忽略不影响功能的小问题；任务[#1916](https://github.com/wcyws/xui/issues/1916)，冻结基线`08cf50dd`。按命令及状态迁移核规则、实现、调用与既有测试，再针对可复现缺口补行为测试；不以逐个找到小问题作为停止条件。覆盖范围是Role协作框架及其工具，未扩成XUI全部产品源码审计。

| 链路 | 核查内容和证据 | 结论 |
|---|---|---|
| 唯一入口、职责、派工、模型、并发、文档及Git收口 | docs/README、USER_REQUIREMENTS、DELIVERY、各route/reminder、项目skill、GITHUB与模板；对照create/register/send/accept及原用户裁决 | 无新增需要修改的功能性规则冲突；权限与业务验收仍由直接owner判断，不加通用硬锁 |
| 创建/登记/首turn | register/create、独占结果文件、实际配置、持久ID、失败返回、首turn未落地、继任不提前换绑；test_mailbox既有行为回归 | 保留原ID和成果；不因失败重建 |
| 指令/回执/核原请求 | send/ack/instructions/outbox/reconcile及分页；恢复、活动turn、已归档、accepted、未知回包和原收件人 | **修复resume后的旧状态派工**：原队列可能已开始turn，必须fresh选择start/steer |
| 重要报告/去重/推送 | report/push/queued/find_input/reconcile、已处理与新事件、提交前失败、明确拒绝、提交后丢回包与resume失败 | **修复未提交被错误锁成unknown**：资格读取前移，明确拒绝独立记rejected并释放关联；真实未知仍不重发 |
| 暂停/继承/恢复 | local/native gate、pause/unpause/cancel_tree、用户队列保留、原生interrupted、已消费但未处理事项 | **修复恢复后漏提醒**：暂停清理覆盖尚有未处理事项的consumed记录，恢复后正常投递，已处理不重放 |
| 同账号/跨账号换任、归档 | takeover、旧端清队列、新绑定投递、rpc archive/interrupt、socket路由；test_runtimes全部场景 | **修复清理后旧观察失效**：换绑/归档前再核runtime及最新turn，队列已消费成活动turn则停止依赖动作 |
| 验收/处理/终态/失败收尾 | handle/accept及其清理链，已验收禁止新send/report/create/takeover/unpause | **修复部分成功后无法收尾**：同一delivery及原证据可续清理，验收时间/证据保持，不重开任务 |
| 检查器与RPC | 所有独立Role/通知错误、异常去重、活动/等待/失败区别、总期限、原生拒绝与未知 | 前两批修复及本轮回归保持；不因检查失败推断业务完成或重派 |
| 安装/升级/共享入口 | setup、shell、install_check、schema迁移、common-dir、跨用户服务登记、hooks配置与现有启用证据 | 沿原入口/运行区和显式迁移，未新增daemon、schema或后台任务 |
| Zcode及业务边界 | 公开状态、冻结输入、返回owner、accepted目标、新旧PM、Git完成与资源保全 | 未发现新增功能性冲突；不查外部私有运行状态、不把框架审核当产品验收 |

本轮代码缺口集中在四类原因：通知提交事实分类、已消费提醒的恢复、原生操作使快照失效、验收部分成功后的接续。对应七条基线失败路径（包含submit前读取/明确拒绝、send/takeover/archive三个调用点）；新增第八条对照保证add成功后resume拒绝仍使用原队列请求。失败输出与独立探针保存在`/work/xui/.local/framework-audit-20261008/systematic/`。修复后全套66项测试通过；测试使用真实SQLite及公开命令/协议边界，未在生产注入故障。

核查结束条件为上述各链路均完成规则→调用→状态迁移→验证对照，所有已复现的功能缺陷完成修复、同类调用点检查和回归；纯措辞/格式及不影响功能的小问题不另立任务。本轮不声称数学上穷尽所有组合：原生队列、用户新输入、SQLite及归档仍无跨系统原子事务；最终fresh读取与下一原生动作间仍可能有外部变化。真正结果未知、旧服务不可读或继任无可执行接续人时保留原请求和明确owner，不能把自动测试当正式交接的实际闭合证据。

## #1918 生产停滞与审核遗漏

用户原文：
> 检查一下, 当前没有活动角色, 怎么回事. 修复做进去了? 则能感觉又出bug了

[#1918](https://github.com/wcyws/xui/issues/1918)实查共享入口与PM原树均已取`fb350c26`；先前修复已部署，但审核漏掉了报告与最终结束分离的生产时序，66项通过不能证明这条链已闭合。

北京时间2026-10-08 09:55:04–09:56:52，Supervisor `01a11903-61e4-7f03-9489-d94cc1100042`的turn `01a11938-a441-7450-92d0-c13a5bcdcc69`消费PM交付817，核PM仍活动，结束等待同步和自然终态。PM `01a1190e-9266-7b01-9971-1de318660c66`在10:00:01发普通handled819，原turn `01a11923-beed-74c3-bd04-872315ce64e1`于10:00:16自然completed/error=null；普通回执不唤醒，上级已消费的交付提醒无新终态接续，双方idle。原turn/回执/版本的定向摘录在`/work/xui/.local/framework-audit-20261008/terminal-gap/evidence.json`。维护者沿既有同步核回执授权向同一Supervisor传递一次已核终态，使原链继续收口；未重开Worker或接管产品验收。

修复沿现有checker补`runtime_settled`：已报告交付/待决且最新turn自然结束，记录一次引用原报告的运行事件，复用原消息表持久去重及原推送链。原提醒尚在队列时合并；已消费时重新接续。handle过交付仍不等于accept，终态事件不能被这个处理标记吞掉；实际accept时一并处理该Role的终态提示，避免验收后残留提醒。普通ack/status不改为重要消息，无schema迁移、新daemon或新定时任务。

新增生产顺序回归（交付→上级消费并结束→普通ack→下级final）和已handle未accept路径均在基线失败；相反顺序、重开数据库后的同turn去重、暂停/accepted以及跨服务原测试一并验证，全部70项通过。证明边界为真实SQLite/公开CLI和原生协议模拟；本次运行恢复依靠已授权的一次现场事实通知，未用生产角色注入故障。后续同类结束由既有每600秒checker发现，非即时原生turn订阅；该事件不替owner核最新队列、子链、安全交回、验收或归档。正式交接是否闭合仍按真实owner记录。

## #1918 独立新上下文复核

用户最新原文：
> 我不希望每次遇到问题你才发现, 我们已经审核了几轮了, 还能遇到问题说明你没有审核到位, 如果是你上下文太长, 可以新开一个对话交给它处理

用户授权的新独立维护会话从`63d031c9`、同Issue/PR及原工作树接续，独占修复写入权，不登记正式Role或接管产品。启动事实与理解在`/work/xui/.local/framework-audit-20261008/terminal-gap/successor-ready.json`；不以先前“全链核查”或测试数量作为正确性前提。

从原始事故重新取证：对上述精确Supervisor/PM turn使用原生`thread/items/list`分页，只保留final；与保存的交付先到、上级先结束、下级随后结束的顺序吻合。原事故基线`fb350c26`亲跑相同终态回归，4项中3失败。另核公开tracking #1403及当前正式Supervisor `01a11945-00bf-7b62-b875-283225ee75f2`的最新runtime/turn：原链已收口并完成同Role交接，新任已派#1920；本维护会话没有重新发送事故接续。原生定向证据在同目录`independent-native.json`。

本次按“下一动作属于谁、报告和终态谁先到、哪些事实因操作失效、失败后原请求如何接续”追完整框架链，范围和判断如下：

| 生命周期 | 本次核验与接续责任 |
|---|---|
| 授权、职责、选题、创建与首次启动 | 完整读唯一入口、USER_REQUIREMENTS、DELIVERY、WORKFLOW、GITHUB、三Role routes及Worker模板、提醒、Zcode协议、项目导航skill和GitHub模板；读ARCHITECTURE总体/依赖方向及STATUS协调/保全。沿create/register独占result、同连接首turn、实际配置、原ID及失败stage追调用；创建者核materialization，未知不重建。未新增派工层或业务规则 |
| 指令、普通回执、阶段与能力报告 | 追send/ack/report/instructions/reconcile及原服务映射；核start/steer与resume后重新观察、阶段去重、原接收thread回执、accepted终态。普通status/ack静默保持，明确新安排由直属管理者发原任务指令 |
| 重要消息、自然终态与接续 | 追持久报告→queue→消费→attention→handle，与自然completed先后两种顺序；亲跑原事故及handle未accept、同turn重开DB去重、未消费提醒合并。终态只交直属上级核剩余事项，不推定子链安全或任务验收 |
| 暂停、未知提交、恢复 | 核显式/祖先/原生interrupted、用户队列保留、queued/consumed/unknown及清理重入。**新增实质修复**：清理不能以队列为空推断未知请求已撤销；必须确认删除或找到原消费输入，否则保留cancelling及原关联，阻止恢复/换任后重投。新事实也不能越过未完成清理另发提醒 |
| 验收、部分成功与归档 | **新增实质修复**：accept此前能关闭仍活动的Role，使之后final不再可观察；首次验收改为清本集成提醒前后都核无活动执行，再登记accepted。清理失败或清理期间消费成turn时仍为delivered，后续自然终态可接续；已登记验收后的管理者提醒清理失败仍可用原证据重入，不修改验收记录。archive再次fresh核原ID，不能隐式中断 |
| 同账号换任、跨账号原链恢复 | 全文追takeover/rpc/路由及跨服务回归，核旧端清提醒前后观察、同Role换绑、旧任再次活动、暂停继承、旧指令不重放。自动Supervisor交接由前任落实一次原生输入、继任核原来源和最新终态后换绑归档；当前真实闭合取#1403及原包，不把准备active当完成。服务/真实未知不可核仍留原请求，不创建替代 |
| 检查器、安装、部署与资源 | 全文读生产Python、shell入口/setup/安装器及live_test.py，核逐Role/通知失败隔离、RPC总期限、common-dir共享入口、显式迁移及compact静态提醒。源码更新、共享入口部署、原链取版和Git/资源清理分别取证，不因测试通过预报完成 |
| 外部协作与文档完成 | Zcode公开状态/冻结/返回验收与accepted边界同DELIVERY一致；仅审核接口规则，不检查外部私有运行状态。canonical维护行为，archive只记原文和验证，动态同步/清理留#1918；产品任务、其他工作树未提交diff和生产消息箱DB不读取 |

在未加补充修复的`63d031c9`上，活动期提前accept、accept清理期间消费成turn、未知提交经暂停/换任释放三条回归均失败；证据同目录`independent-additional-red/red.txt`。修复后全部73项通过，覆盖真实SQLite、公共CLI/Store和原生协议边界；跨服务、原验收部分成功、未知不重发和暂停恢复控制均保持。没有生产故障注入，没有重建原生TEST会话；本轮不将旧原生实验或模拟回归称为新版本的现场故障实验。

已列生命周期逐一完成规则、生产调用与行为证据核对，确认缺陷在同一PR修复。有限审核不证明任何未来输入下零问题：业务语义仍靠能力检查点和owner验收，原生队列与本地DB没有跨系统原子事务，真正未知请求或不可访问服务须由原owner核清；十分钟checker也不是即时订阅。部署、精确版本回执及本任务资源收口在#1918记录实际结果。
