# 2026-10-04–05 独立交接、模型与Role协作调查

本页保存用户原文、证据和取舍，不是第二套执行规则。调查[#1871](https://github.com/wcyws/xui/issues/1871)、整合[#1874](https://github.com/wcyws/xui/issues/1874)、独立接续[#1876](https://github.com/wcyws/xui/issues/1876)、回归/软上限收敛[#1878](https://github.com/wcyws/xui/issues/1878)及撤销压缩次数限制[#1882](https://github.com/wcyws/xui/issues/1882)均直接对用户负责；当前规则分别在 [DELIVERY](../core/DELIVERY.md#role-模型与-session-生命周期)、[Supervisor route](../routes/SUPERVISOR.md#持续推进与交接)和[收口操作](../core/CODEX_ROLE_WORKFLOW.md#收口与自动交接)。

## 用户原文与授权

> 这都多少轮了？为什么还没有启动交接程序？文档坏了吗？

> 你判断一下文档是否需要修复，这类问题已经反复出现了，不会自动交接

> 我觉得你来进行文档纠偏已经不合适了, 上下文已经过, 请启动一个新对话, 使用astra high, 让他仔细阅读文档，遵循文档规则，搞清楚前因后果之后再进行这部分的优化, 同时我已经多轮没有看到角色根据任务难度进行模型调整的动作了, 这部分也要让新对话调查清楚. 我不希望以后还发生这类偏移事件

> 同时再启动一个对话，调查最近的几轮supervisor是否遵守项目spec, 没有在产品功能之外的地方花过多时间, 比如为各种发生概率极低的情况进行复杂兜底

> supervisor/PM交接我希望你仔细想想, 以及现在经常出现PM一直工作而worker几分钟停止的情况, 这正常吗? 我的主要目的是为了抑制漂移.  我认为你需要想出一套简单但是有效的方案而不是流于表面

> 同意, 但是你没有一个全局视图, 最近还调整过mailbox tool等, 对整个role协作框架都有改动, 请有一个全局人认知后提出最佳方案, 仔细思考 (可以派遣agents来避免上下文污染)
>
> 请务必按照文档规则来操作. 禁止流水账/追加/注释方式来修改.

> 换之前给我说明一下要怎么做

> 我来审批

对审批范围的原回答：

> 这次方案先审批，后续按批准的规则执行

2026-10-05审批及修正原文：

> 1. 同意, 但是太准确, 我的初衷依然是防止漂移, 请以防止漂移为目标进行会话划分/接替
> 2. PM/supervisor均遵从该条, 等有下属role的, 都可以遵守. 我要的是哪个role对话出现了偏移, 就换人(平级换人交接, 但是要通知上级, supervisor没有上级除外), 换人务必保证交接准确, 防止新对话信息不全造成偏移
> 3. 同意, 当前worker/PM工作内容完全不协调容易造成漂移
>
> 同时我希望你可以参考之前的换届方式, 应该是有一个兜底, 当上下文经过压缩/接近压缩/模型对指令已经开始混淆模糊时, 必然要换届, 这一条可以清晰一些. 另外硬性要求是上下文不允许超1次以上的压缩, 做多1次必须准备交接, 这点是为了防止模型本身无法判断交接需求的强制兜底

对已合#1875的纠正原文：

> 开新对话来继续完成,  我转述给你的是我的观点"以防漂移划分会话", 你直接原话照抄, AI怎么理解? 能做好吗, 我让你做的是达成我的目的不是对我的原话转述. 你需要有自己的理解和行动方案.  请让新对话理解之后再行动, 必须有全局观了解始末和框架

对#1877方案的继续审视与修正原文：

> 1. 你认为现在是否足够保证我提到的两点需求, 文档是否已经足够完善?  &#x20;
> 2. 修正下: 最好是不要在还有下级未回归的情况下交接, 我不想引入额外风险
>
> 请严肃思考后回答问题

用户当时批准“提前停派、下级自然回归、必要收口后换任；明确偏移或无法守住压缩硬边界才异常交接”的答复，并明确并发边界：

> 同意, 另外补充一下:  5个上下文并发是软上限, 交接可以突破这个值, 同样也不能作为常态.  请根据文档规则继续完善

2026-10-05完整循环后，用户撤销压缩次数限制并要求调查替代方式：

> 现在已经过了一轮完整的supervisor接替循环, 请你结合role整体框架(含mailbox等), 看下还有没有需要调整的
> 另外!!特别注意!!, 我设置的1次压缩交接在过去的对话中似乎严重影响到了任务的连贯性, 而且反而增加了token用量(每次交接), 先取消这条限制, 帮我想想更合适的方式,  仅靠模型自行判断任务长度(切片), 或者强制机械都不能很好的处理任务, 你需要深入思考应该怎么办(agent调查)

此前“最多一次压缩”的原文保留为裁决来源，执行含义已被本条撤销；新规则只取DELIVERY。

用户随后要求审核旧建议、补足长期累积，并用新独立对话重新评估：

> 太长了, subagent的说法你最好审核一下, 按照你的理解, 告诉我应该怎么改, 改哪些, 预期效果是什么. 回复不要太长

> 但是之前supervisor连续工作5轮, 压缩若干次的问题怎么解决? 长时间过长上下文造成的漂移呢, 你必须有全局观

> 基本同意, 但是请你派subagent (astra medium)从不同角度, 你从全局角度再做一次评估, 从最近轮次数据/表现, 想一套详细方案. 请用新对话完成. 你本次上下文过长不适合继续了, 新对话必须了解全面

三路actual Astra/medium调查和新独立Astra/high主对话复核、详细方案交付后，用户批准实施：

> 同意, 请落实, 务必按照文档规则修改

该次授权已由PR1884交付有限范围与独立续任、有界只读和状态区分；正式[取版/启用回执](https://github.com/wcyws/xui/issues/1882#issuecomment-5989069772)已闭合，不再列为待部署。本独立任务不接管生产、不解除暂停，不扩为定时审核或调度器。

连续性方案交付后，用户继续要求增强本人自查触发并限制在途换任：

> 当前怎么判断是否交接的? 有没有保障措施, 比如压缩触发软提醒是否需要交接?  以及是否禁止强制交接避免带来之前遇到的额外消耗/新任漏信息等系列问题

> 第三条, 上级按照现在的mailbox应该是沉睡状态, 怎么核查? 实时监工?  而且supervisor本身都没反应过来怎么派遣reviewer审核?  我理解现在的提醒途径有下面几条保证
>
> 1. 按照任务目标划分交接周期 (可行, 但会出意外, 例如评估失误, 实际工作量更大, 或用户介入问其他事情造成额外污染)
> 2. 自我检查, "AI" 认为已经偏移/理解出现偏差后选择交接(鲁棒性最弱)
>
> 所以针对第二条, 我认为上下文接近用满或每次压缩后, 可以设置规则让AI自我反省检查, 而不是靠外部监管(更难触发), 辅助以明确的条件, 增加触发机制, 增强第二点的鲁棒性
>
> 与此同时, 我认为如果下级依然工作时强制交接可能会引发一系列不可控因素, 可能比污染更容易造成偏移. 因此我不希望自动触发下级依然存在工作时上级交接
>
> 以上只是我的理解, 如果不准确请你指出来.  另外这是我的想法, 我需要你多思考, 把它变成执行方案, 在当前方案上判断是否需要进一步优化/修复

对“下级安全交回当前段且无在途，长期目标未完是否允许交接”的回答：

> 允许安全交回后交接（推荐）：保留原任务，由新任安排剩余工作。

用户否决新候选的工具硬拦截，并要求新独立对话再次审查、先审核方案：

> 第三点, 我理解不需要动到工具, 我不是要把它做死, 即有下级强制不交换, 而是规则上不允许就足够
> 额度已经恢复, 带着全部成果, 新开对话, 务必保证交接信息没有遗漏. 与此同时让新对话在做一轮审查, 并完成最终修改(务必遵守文档修定规则).  新对话也可以自行研究更好的方案, 先提给我, 我审核后执行

> 新对话用agent, 你的对话出问题了估计用不了 只能自己上 (提醒, 本条不打断你)

新独立主对话完成两路实际Astra/medium反审及本人全局核验，提出单文件压缩软提醒、短自查与规则约束的安全交回方案后，用户批准并补充通知要求：

> 同意, 提醒一下, 有上级的通知上级派遣接替(或者直接平替, 但是要通知上级, 我理解这种方式更好, 直接交接避免中转遗漏信息), 没有上级的平替, 可以不通知. 这样是为了避免上级找不到人(之前遇到过上级更换, 下级不知道导致反馈到已结束上级的情况), 我们应该考虑全面一下避免类似问题.  请再审核一下, 没问题就执行

此次批准包含压缩后的静态软提醒及独立TEST验证；第三点只修规则，不增加mailbox子链硬锁。通知补充经再次核源码：稳定Role/parent和动态thread绑定已支持换任后可达；采用用户允许的直属上级创建、前后任直接读同一原包，避免转述遗漏。新任向上回执、向直属未收口下级通知身份与安排，不改变创建权限，不要求全链广播或全员确认。操作只取WORKFLOW。

独立TEST发现linked worktree的hook须从共享主checkout取源。就“仅将PR1886已审的`.codex/hooks.json`暂存到`/work/xui/.codex/hooks.json`及必要目录，经公开流程信任并完成原TEST手动/自动验证，再继续合并发布”的明确询问，用户答复：

> 允许，仅此文件及必要目录

正式Supervisor完成#1889后，用户再次要求核对原意：

> 当前supervisor已经过了一个任务周期, 但是依然启动了reviewer来判断是否可以不交接.  我之前好像不是这么说的吧?  请仔细阅读你上一任中, 我说过的话. 需要把事情复杂化吗? 交接边界/软提醒这些请你重新检查一下

> 找我说过的话, 仔细理解, 理解不了问我

本独立会话实际读取前任`01a10a2c-e34b-7281-b2ec-39594a0e44a4`原始用户消息及相邻答复：初期总方案曾获批准，后续用户强调“按照任务目标划分交接周期”和压缩后本人检查“而不是靠外部监管”。前任及本任仍保留了Reviewer续任分支。#1889已完成原公开周期，Supervisor按该分支[派出续任审核](https://github.com/wcyws/xui/issues/1403#issuecomment-5991562119)，不是hook自动创建Reviewer。问题是方案保留的额外路径，不能归咎执行者无视当时文档。

就“本任预先确定的任务周期完成并收口后直接交接，不再通过Reviewer申请续任；周期内压缩、可信压力或工作超预期只触发本人短自查，发现偏移则安全交回后提前交接”的直接澄清，用户答复：

> 准确，不设 Reviewer 续任分支

用户进一步明确任务划分和职责：

> 我理解划分任务时就应该考虑到紧密任务可以划分为一块, 交接边界应该是很明确的非紧密任务, 这一条就可以保证关联性以及是否需要交接. 切分任务这一块应该是预设的, 经过思考的天然交接边界.  与此同时, reviewer简直是浪费token, 我没理解哪里需要review, 如果role自己都想不明白, review纯粹浪费token, 软提醒就是兜底提醒role是否需要交接了, role本身应该比reviewer更清楚自身情况, 只要交接条件清晰, 规则清楚. 不需要额外引用才对
>
> 请你执行时按照文档规则执行. 不要引入偏移

> 当前reviewer的对话我理解应该是supervisor的工作, 下一段应该怎么做, 下一段边界等等, 你可以简单看看reviewer正在做的事情

> 每届supervisor分配自己这一段的工作, 下一段的工作下一段负责更好, 我的意思是reviewer是否正在做这种事情? 侧面印证了reviewer来管交接是多余的?

定向只读Reviewer实际thread `01a10b59-a557-7b01-8854-6c86f9919d57`的指派和公开进展：下一段候选已由Supervisor提出，Reviewer正在核续任依据、下一段准入与失效条件，观察时仍inProgress，不冒称最终交付。最新裁决取消这层续任审核：每任预先将紧密任务归为自己的周期，到自然边界收口交接；新任自行规划下一段，软提醒仅兜底触发本人自查。当前规则原位修正，保留安全交回与上下级通知；mailbox及hook定义不变。原对话逐条来源见`.local/role-handoff-operational-20261005/final-revision-successor/cycle-boundary-predecessor-dialogue.json`，本轮事实见`cycle-boundary-current-facts.json`与`cycle-boundary-current-reviewer.json`。

产品/spec只读调查为[#1872](https://github.com/wcyws/xui/issues/1872)。早期#1871获准独立调查、必要文档优化、唯一PR审阅/合并与按影响同步，当时不含工具修改；#1882的工具最小改动已由PR1884交付，本轮修订范围见上方最新批准。持续边界为不注册或接管SUPERVISOR、不控制PM/Worker、不接管#1856，不改产品或直接操作生产DB，不删除业务或fallback，不动保全资源；不逐次重报已经批准的动作。

## 方法与证据边界

初次起点 `6ace7dbe74bb690969b91a3384154f95177a8b75`，assigned `.worktrees/docs-handoff-model-audit-1871`，唯一分支 `codex/docs-handoff-model-audit-1871`；#1873合并到`a10de972`，#1874由PR#1875合并到`5ed6f311864496a70d1036afe07698a451bdab45`。#1876在此基线的新assigned `.worktrees/docs-role-handoff-operational-1876`、唯一分支 `codex/docs-role-handoff-operational-1876`重新审视可执行性，不把旧合并当作目标已达成。按入口完整读必需规则、Supervisor route/reminder及指定STATUS章节，PM/Reviewer、完整WORKFLOW/GITHUB及Zcode职责/公开返回边界按本题取用；先原任务、当时规则和已提交PR，矛盾处再定向取原turn/items。没有重跑产品fixture、读取在途Worker未提交diff或用创建者总结验证其总结。

证据根为 `/work/xui/.local/independent-supervisor-audits-20261004/rules/`。`startup.json`记录本独立thread `01a10767-0e97-7c03-aee0-e565327998a0`、首turn `01a10767-0ef0-7e10-b2d5-c36d9e33465f`及取证时当前turn，实际Astra/high、never/full、自有环境/sudo、cwd/HEAD、各规则hash和独立未归档列表可见。仅检查认证文件归属，不读取secret；列表可见不冒充桌面视觉核验，客户端配置不冒充服务端内部模型路由证明。

`issue-*.json`保存定向GitHub读回，`*-runtime.json`保存只读RPC元数据/分页turn摘要，`primary-excerpts.json`定位关键原调用。原始items仅为指定问题的turn，不作为新启动材料。下文用任务/提交/turn定位证据，不搬运完整资源manifest。使用writing-for-agents检查触发/完成条件，使用OpenAI Docs核配置证据口径，PR按pr技能组织。

#1876证据在 `/work/xui/.local/role-handoff-operational-20261005/`：`startup.json`核新独立thread `01a107c1-366a-79a3-a226-b1b64f6541a2`、actual Astra/high、never/full、自有环境、持久列表与各规则版本；`understanding.md`在编辑current前形成全局责任/信息流、样本解释及行动方案。`mailbox-evidence.md`与`division-evidence.md`定向核代码、原合同和原items；两辅助实际Sol/max，各自有启动证据。#1878从#1877的`cb5366ee`在同assigned树/分支名继续，最新取证与验证保存在该证据根的`return-first-soft-limit/`，复用未变证据，仅核本次规则差异和直接工具依赖。原生产Role只读，未接管/恢复；前任独立对话核最新自然final、completed/error=null且无在途后精确归档，保留其树/证据。`predecessor-archived-readback.json`只证明独立文档交接，不是生产管理者换任测试。

## 交接：规则和执行分别出了什么问题

| 时点与当时依据 | 原始证据与判断 |
|---|---|
| #1857以前，`190d2a9`的route | 已有“上下文开始影响判断或判断可能污染”就冻结、自然排空并默认继任，但触发主要依赖自评，没有明确派遣前判断点。不能说原文没有自动交接；可以说触发较含糊。 |
| #1809后的主动交接正例 | 当时handoff记载F12与raw-effective新旧合同累积后的混淆风险，主动冻结。原 `supervisor-after-f12-next-20261003/{successor-created.json,ready-verified.json,takeover-gate.json,predecessor-archived-readback.json}` 分别证明创建/取版、原链75个accepted且无活动项、旧ID归档读回；[接管记录](https://github.com/wcyws/xui/issues/1403#issuecomment-5965884454)。旧服务本次定向读返回not loaded，未resume或重建，故只按当时原始工具结果使用，不称当前实核。 |
| 前任1849/1852/1855这一任 | [用户询问与冻结](https://github.com/wcyws/xui/issues/1403#issuecomment-5977810439)后，原链自然完成；#1857补了自身适任责任、派遣前轻量判断及冻结优先。派1855本身没有足够证据被判越权，不能因用户追问倒推每一任都拖延。 |
| 前任→本任实际交接 | [创建及ready](https://github.com/wcyws/xui/issues/1403#issuecomment-5978320322)与[真正接管](https://github.com/wcyws/xui/issues/1403#issuecomment-5978326322)是分开的。定向RPC重取本任turn `01a10623-c2dd-75d2-83e4-6b555289d6e0`：先核前任final，再takeover原SUPERVISOR、archive前任、列表读回。与原 `supervisor-handoff-after-inbound-20261004/takeover-complete.json`一致。证明操作可完成，不能据此证明触发总是主动。 |
| 本任1861，已适用#1857 | turn `01a1066c-3072-7780-a58e-2f0504a67c7b` 中 `exec-504afd08-ead5-429d-b1d3-165bb75b86d6` 的accept把from/role写反，退出1；下一归档调用成功，之后才正确accept。原调用顺序与[公开补记](https://github.com/wcyws/xui/issues/1861#issuecomment-5978991048)一致。产品证据和自然final已有，问题是前置失败后依赖动作继续，不能仅归类为已阻断的普通参数错误。 |
| 本任1863，再次发生 | turn `01a10711-a192-7d10-99fa-da8d08e44a00` 中 `exec-edbbec03-4021-47af-8597-3b53db004755`：Python资源集合断言失败，验收文件未写成，shell下一行仍执行accept且整条命令退出0。之后修正集合、补文件再归档；[公开补记](https://github.com/wcyws/xui/issues/1863#issuecomment-5980406022)。没有证明产品未验或资源丢失，但再次越过收口前提成立。 |
| 1863后继续1865、1867 | 原 `supervisor-hysteria-masquerade-20261004/assignment.md` 和 `supervisor-hysteria-form-20261004/assignment.md` 仍以短包/current/新目标清楚判断适任，没有回应上述重复偏差。#1857已有适任责任，执行者应把已知偏差纳入判断；同时旧条款偏向“能否理解下一题”，对可靠执行收口的含义不够直接。 |
| 用户追问后冻结及#1870 | [14:42 UTC冻结](https://github.com/wcyws/xui/issues/1403#issuecomment-5981188593)、`handoff-preparation.json`明确只剩原PM1867，后合#1870。初次调查fresh见#1869已合/1867已关、PM已自然final，而Supervisor最新turn为额度403失败，仍无实际继任证据。这一尾项尚未完成，不能归因为补丁再次被健康运行中的Supervisor忽略，也不能把额度失败改称自然final。该生产链由原管理者处理，本独立会话不接手。 |

**结论：触发含糊与执行偏差同时存在，未发现“自动创建接口坏了”能解释这些样本。** 成功交接反驳“从来不会交接”；1861/1863原调用证明此次并非只有用户主观担忧。最直接的失误是依赖动作没有随前步失败停住，以及适任判断没有吸收已发生的重复偏差。没有证据把原因全部归于上下文长度或某个模型，也没有统计全部任期的拖延率。

证据搬运、资源收尾和反复自述会增加负担，但本题不凭聊天长度估算耗时或认定所有保全要求多余。产品必要性与具体保全投入由#1872独立核查；本次进一步核PM工作构成及工具支持，取舍见后文。

### 完整循环后的连续性调查

#1882使用三个actual Sol/max只读辅助，分别核原生turn与交接包、mailbox源码与状态、官方上下文机制与可取得的成本证据。报告及各自启动实证在项目`.local/role-handoff-operational-20261005/compaction-policy-rethink/`的`cycle-evidence.md`、`mailbox-design.md`、`context-cost.md`；综合建议为`recommendation.md`。不读取DB、不运行生产Role、不重跑产品终验。

| 观察 | 证据与限度 |
|---|---|
| 压缩次数确实拆开了同一能力的最后收口 | #1880已合并、PM已交付764并自然final；Supervisor于03:00:50.993首次压缩后，被旧规则禁止开始高层accept和资源尾项，必须另建01a10a04继任。[停止依据](https://github.com/wcyws/xui/issues/1403#issuecomment-5987369726)、[新任理解](https://github.com/wcyws/xui/issues/1403#issuecomment-5987387012)、[实际接管](https://github.com/wcyws/xui/issues/1403#issuecomment-5987399427)均有独立证据；没有该时点新增语义偏移的证据 |
| 取消次数限制还不能消除按领域分段的换任 | 01a109aa→01a109c6的原`supervisor-handoff-after-pm750-20261005/predecessor-context-state.json`记录压缩0、规则未变；因下一组领域合同而交接。稳定业务结果是合理分段点，却不单独证明管理者需要换会话；现行这部分条款尚未在#1882修改 |
| 用户特批保住了PM的连续执行 | 原PM先因压缩换任；继任02:38:22再压缩，02:38:39用户特批本轮无需交接，同thread随后完成亲验、02:52:44合并和02:58:38交付764。原文在`pm16-inbound-tls-form-1880-20261005/requests/user-current-round-exception.json`，并已定向核原turn；单例不证明任意长会话可靠 |
| 重复读取有事实，净token增量未知 | 两个继任版本检查点间八份规则未变，仅STATUS随产品变化；相同六份规则仍全文重读，部分准备turn又重复读DELIVERY。目标thread的read/turn摘要无usage，持久输出字节或耗时不能换算模型输入、token或费用。当前provider的缓存/计价未知 |
| 当前生产终态正常，状态字段仍有旧残留 | [最终收口](https://github.com/wcyws/xui/issues/1403#issuecomment-5987455127)和[最终暂停](https://github.com/wcyws/xui/issues/1403#issuecomment-5987458694)证明本轮已闭合、paused=1、held/messages=[]；旧goal“先核定PM10 C09-F07”及旧thread的503仍留在状态。不能据残留认定当前失败，也不能把用户暂停当接替中断 |

[Codex官方指引](https://developers.openai.com/cookbook/examples/gpt-5/codex_prompting_guide)支持压缩后继续长任务；[App Server](https://developers.openai.com/codex/app-server)区分原thread恢复与新建，Role换绑本身不复制模型历史。[缓存说明](https://developers.openai.com/api/docs/guides/prompt-caching)要求比较实际usage；没有“一次压缩后必须换人”或“换人必省token”的依据，也不将官方API实现外推为当前provider的实测行为。

旧方案曾用独立续任依据约束原会话扩展；用户本轮明确取消该分支，改为预定任务周期完成并收口后直接交接。周期内压缩只触发本人短查，缺项定向恢复，明确偏移则安全交回后提前交接。有效技术结论与已验成果仍复用，不逐PR/领域机械换人。执行唯一见[DELIVERY](../core/DELIVERY.md#role-的防漂移与交接)，操作唯一见[WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)。

新独立主对话01a10a2c在前任真实final后启动三路Astra/medium，逐个核实际首turn；研究和主对话原始复核在项目`.local/role-handoff-operational-20261005/global-plan-successor/`。`recent-evidence.md`定向核1861/63原items：1861两个await在同批次未检查exit_code，1863同shell断言失败后仍accept；依赖动作发生在模型收到整批结果之前，不能写成已读错误后主动忽略。首次压缩在1861收口、第二次晚于1867派遣，不能据关联证明因果。`continuity-cost.md`指出重复全文命令可能因首响应截断补读，不把持久字节等同模型token；`governance-execution.md`核Reviewer原权限不足、checker不判语义且不续未绑定继任。主对话自行重取关键原items/编排、当前终态和GitHub事实，详细取舍见`global-plan.md`。

本次工具将审查区间作为创建者在原Reviewer任务固定的只读授权，原角色/管理树/暂停保持；status分别呈现登记目标、当前摘要、历史诊断与fresh原生结果。持久旧错误不删除，不伪造未知发生时间。STATUS仅调整当前协调读取面，产品证明移到已有能力区，原任务与保全资源继续保留。代码交付、生产启用及实际取版证据取[#1882](https://github.com/wcyws/xui/issues/1882)，不以本文预写完成。

### 前序协调来源

前任协调记录（历史，非当前停派指令）：用户[2026-10-03 要求](../archive/2026-10-03_USER_AUTOMATIC_RESUME.md)及[本任原文](https://github.com/wcyws/xui/issues/1403#issuecomment-5962284987)授权最大程度自动推进。本任已在前任自然结束后接管同一 SUPERVISOR、精确归档读回并关闭 [#1799](https://github.com/wcyws/xui/issues/1799)；#1795/#1791 不重复。本轮 [fresh Reviewer 判断](https://github.com/wcyws/xui/issues/1403#issuecomment-5962653223)已接受、自然结束并归档；PM04 Client/Binding 交付已接受、自然结束并精确归档读回，整个 local 证据保全后干净工作树已回收。本任因上下文较长冻结新增派遣，已派角色全部自然收口，按 route 自动交接；最后接管/前任归档尾项见 [#1803](https://github.com/wcyws/xui/issues/1803)。继任 fresh 接管同一 SUPERVISOR，不重启 accepted 角色。临时框架自评仍在 `.local/supervisor-20261003/role-framework-review.md`，保留 PM07 合并后停滞及精确 interrupt/resume、两轮 PM16 自然收口与本轮 PM04 实际观察，不能称全框架完全合格。

## 模型：确有按难度选型，没有发现一律用默认的事实

对照 `d165a104`、`190d2a9`、`9d21a804`、`6e04ca15`、`42eb1420`、`d16e4c6c`、`6bf6e063`、本次基线的DELIVERY：默认/可选档/上限、仅向上、新turn才能换档一直一致；期间只调整过Supervisor创建者的账号说明。精确段落保存于 `model-rule-history.json`，不把今天规则追溯套给不同授权时期。

本次8个产品PM初始/最新实核均为Sol/max；7个Worker初始/最新为Sol/high，1849的Worker为Sol/xhigh。配置名称按DELIVERY完整slug理解；“Sol/max”是PM默认，仍有Astra/medium上限，不能说已经无档可升。

| 任务 | 难点与当时选择理由 | 配置/后续证据及限度 |
|---|---|---|
| [1849历史恢复](../pm/PM17/workers/revision-restore.md) | 同库历史、保存、REST/SPA及当前身份与新历史边界共同判断，Worker初始选中间档xhigh。 | [原创建回执](https://github.com/wcyws/xui/issues/1849#issuecomment-5977239516)，thread `01a1058e-7937-7780-aa69-5d696b1ab7d6` 的唯一turn自然completed，fresh配置仍xhigh。这是较高初始选型，不是后续换档。 |
| [1852独立解绑](../pm/PM04/workers/client-unassign-workspace.md) | 既有schema单行CRUD、现HTTP/Web，普通实现用high。 | 原[合同及选择](https://github.com/wcyws/xui/issues/1852#issuecomment-5977506638)、创建回执与fresh唯一Worker turn/high一致。 |
| [1855基础表单](../pm/PM16/workers/inbound-basic-form.md) | 既有provider上的有界UI，high。 | 两个Worker turn中首个额度403、后续completed，初始/最新high。额度恢复不构成需要提高推理档位的证据。 |
| [1859 XHTTP字段](../pm/PM06/workers/xhttp-inbound-fields.md) | 字段/presence/consumer需贯通，PM已核Reference语义，Worker有界实现选high。 | 原 `pm06-xhttp-inbound-1859-20261004/worker-created.json` 实际high；Worker及PM各一个自然完成turn。字段多本身不等于必须升档；本审计不重做产品终验。 |
| [1861 XHTTP表单](../pm/PM16/workers/xhttp-inbound-form.md) | lossless编辑/Keep-Set-Unset，provider及Reference已清楚，high。 | 原创建实值、已提交合同、fresh Worker唯一完成turn一致。未发现其反复无法解决同一难点的证据。Supervisor自身收口错误不能转嫁为Worker需升档。 |
| [1863 WS/gRPC表单](../pm/PM16/workers/ws-grpc-inbound-form.md) | 复用现局部编辑/provider，high。 | PM/Worker均有额度403后原thread续跑，最新配置保持max/high；原Supervisor处理的是已恢复运行的旧错误，不是模型难度升级。 |
| [1865 masquerade](../pm/PM06/workers/hysteria-inbound-masquerade.md) | 现carrier/renderer上的有界类型扩充，high；PM负责模式及认证边界独立证明。 | [创建回执](https://github.com/wcyws/xui/issues/1865#issuecomment-5980533234)、PM/Worker各一个完成turn及fresh配置相符。新增HTTP3证明不自动改变Role权限或要求最高档。 |
| [1867 Hysteria表单](../pm/PM16/workers/hysteria-inbound-form.md) | 已有typed/lossless控件可复用，high。 | 首create为turn_started_unverified，原ID随后实核high，没有重建。PM自然续跑中发现statusCode提示不准确，以原指令 `pm16-1867-statuscode-hint-accuracy` 启动原Worker第二turn，显式Sol/high；修复后completed。是一次有界文案返修，没有充分证据要求升档。 |

为检验“所有较难任务也只用默认”，只扩查直接相关正例#1809：原 `supervisor-f12-20261003/pm-prompt.txt`明确跨PM生产链、资格/Push顺序和partial生命周期复杂，初始选Astra/medium；`pm-created.json`记录真实thread `01a0ffe6-2e84-7702-849f-a3f82902da44`、首turn `01a0ffe6-2f5e-7772-b165-297f56c4eeac`及actual配置，匹配当时DELIVERY。该旧服务本次读拒绝not loaded，不唤醒；只作为已保存的原始创建证据。

本任与前任Supervisor首配/最新实核为Astra/medium。按当时矩阵，Supervisor不能自行任意升档；自身适任问题应按交接处理。用户直接指定本独立调查Astra/high是独立授权，不外推给PM/Worker。

**结论：近期配置确实多数未变化，但有具体初始选择和较高档正例，不成立“完全没有判断”。** 8项中未找到真正生效的后续升档，也未找到必须升档而被拒绝/遗漏的充分证据；不能由完成结果证明默认永远足够。原始启动实值与最新RPC并不证明服务端所有内部路由，未把拟议配置、模板或错误重试当作已生效升档。需要补足的是实际难点变化时的判断入口，以及把非默认选型/实际变化在原短报中说明，不能用“一律最高”修复可见性。

[官方App Server文档](https://developers.openai.com/codex/app-server)本次实际取回确认：turn/start可显式model/effort且成为后续默认，turn/steer不接受这些覆盖，thread/read/list可不恢复会话读取事实；符合当前项目自然turn及原thread边界。该官方事实不代替项目模型授权矩阵。

## 全局协作与PM工作构成

近期框架变化已按实际commit/源码核对：#1775允许原thread自然新turn升档；#1785澄清自然turn结束；#1818/#1821交付并部署重要事件与机械检查；#1842明确能力checkpoint先报告再继续收口，不等审批；#1845按thread所属App Server路由；#1847扩展四类Role的同任务继任、保留原指令和暂停。这些机制承担运行与通信，不能替Role判断语义漂移。

| 框架事实 | 一手依据与本次影响 |
|---|---|
| 同Role只换一个执行会话已有支持 | `mailbox.py`的`takeover`只换thread/cwd，保留原Role、parent、消息和任务；先拒绝前任active/inProgress，清旧提醒后向新绑定投递。工具不核子链，不能据允许调用推导可以跳过用户要求的安全交回。旧账号迁移TEST不替代本轮上下文交接验证。 |
| pause影响下级，不能代替停派及回归安排 | `events.py`的`local_gate/native_gate/cancel_tree`沿祖先门槛；停止新增工作应沿直属链指令明确，使下级能完成当前段并正常报告，已有业务暂停不解除。 |
| 自动提醒与模型选择分工 | `events.push`不传模型覆盖；`send`只在新turn显式换档；`create --successor`需要调用者提供配置，不自动复制前任。沿用配置是创建者责任，不是工具保证。 |
| 身份、交付和运行结束不同 | 旧任换绑后不能以原Role发消息；新任不能伪造旧ack；handle不等于accept；completed不等于delivered。保留原指令，缺失结果按原请求查，不盲重发。 |
| 五会话是软上限，交接可临时超过 | create继任立即启动首turn，没有五会话硬校验。用户允许交接临时重叠后，可运行的前任Supervisor能直接创建唯一继任，不必因无空槽拖延或转人工。工具能力不等于常态扩容授权；下级回归优先、旧任停止后才接管、旧任退出及不增产品业务槽仍需由Role执行。 |
| 未完成目标的当前段返回有现成报告语义 | `report`将`status/checkpoint`映射为working、`decision`映射为needs_decision；`check`会将无未收口下级的working Role自然completed报为异常。因此当前段回归但等待新任接续的PM用decision交回结果/剩余事项；不能仅checkpoint后停住，也不能虚报整个目标delivered/accepted。 |
| ready后的接续和归档仍有运行边界 | 未绑定继任不能Role report/ack，send仍按Role绑定发旧任；已有继任准备turn结束后只能由有权者定向原生续该ID。takeover核旧任与清提醒/换绑不是跨系统原子操作；归档前须再核旧ID最新turn。零旧提醒唤醒不在现工具保证内。 |

#1861与#1865的原任务将正常SPA/SQLite/网页Push/Core终验交给PM，Worker完成字段/组件或同库Save→Compile集成。原PM命令确实另写Go和浏览器证明入口：#1861 turn `01a1064f-1fa7-7593-886f-d20d897af1b4` 的`exec-6d83a391-dc24-4f99-9bc7-1d5dfbf2d857`、`exec-41ec65ad-449d-4835-99a9-ac3fed9c0b3e`；#1865 turn `01a10715-75c5-7cc0-a5d5-2906c3cf121b` 的`exec-997f1999-b5df-4c5f-b407-cc5be7c0357c`、`exec-a7339e16-69fc-4457-baf7-8a1328a0bcc3`。后来PM修正本地探针路径、隔离路由等，不应转嫁成Worker漏实现。

| 任务 | Worker turn经过分钟 | PM turn经过分钟 | Worker结束后PM继续分钟 |
|---|---:|---:|---:|
| #1861 | 7.59 | 32.62 | 16.70 |
| #1865 | 7.14 | 38.73 | 22.97 |

数值由原生turn元数据计算，含工具和等待，不是CPU工时或浪费比例。Worker完成原合同后自然停止合理；可优化的是将必要可运行证明入口随实现交付，使PM保留独立判断和亲验，减少另做大量证明开发。[#1872终报](https://github.com/wcyws/xui/issues/1872#issuecomment-5981620952)未发现八项产品新增无需求复杂fallback；重复全历史bundle是有依据的简化候选，但未证明占主要工时，既有包和所有保全资源继续保留。

本轮定向证据在`rules/continuation/`及`rules/framework/{mailbox,rules,division}.md`，原始任务/命令入口在各报告中。STATUS当前协调混入历史细节、Zcode恢复PM措辞及暂停时取版是另外的阅读风险；既有canonical已约束accepted与暂停，不据本次发现扩成全项目文档重写或恢复历史Role。

## 实施判断与取舍

要降低的是决策历史累积、管理者陷入证明开发、交接遗漏这三类负担；两例不足以证明错误全由长上下文引起。#1877–#1878先明确回归和软上限；#1882撤销次数限制并曾采用有限范围/独立续任，PR1886补本人压缩短查、安全返回与通知。#1889后出现到界续任审核，用户再次澄清后撤去该分支，周期到界直接交接。以下保留样本取舍，具体执行只取current。

| 判断 | 具体取舍与依据 |
|---|---|
| 在派工时就为回归和交接留出余量 | 原任务留下本段结果、依据和未决前提，同一调用边保持内聚；计划换任后停止新派遣，沿直属链完成当前段及必要收口，再进入新上下文。PM能力未全完可真实交回当前段并保留原任务，不要求假验收或把整段大能力一次做完 |
| 明确偏移先停不可靠动作，安全交回后换任 | 未决事项若可安全保留就交给继任，不要求失准旧任先验收或裁决。只有安全返回本身缺必要判断/执行者时才沿原链请求具体处理；不自动带在途子链换任。#1861/#1863仍支持依赖操作逐步确认，不把已阻断的笔误一律定性漂移 |
| 压缩给自查机会，不决定换任 | 906b7a43与0921f53a及#1874–#1878的次数规则是历史。每次压缩、可信压力、工作量低估或实质新题触发短核；正常原任务继续，不产生逐次Reviewer审核债，不另造阈值或PASS台账 |
| 新任理解应能支持下一动作 | 从原文/当前合同反向核下一步的授权、版本、已有证明、未完动作和仍在写入的owner；这些能说清才接管。缺关键资料定向补齐，完整历史/manifest保留入口。取版、ready、takeover、archive分别取证 |
| 证明开发与独立验收应分清 | #1861/#1865原合同把生产亲验交PM，Worker没有已证违规。新派工把必要可运行材料一起授权，PM检查脚本输入/断言并亲跑关键路径；约定材料缺口或合同遗漏交原未验收Worker，自己的探针错误由PM修。原#1861探针路径`/after-1861`→`/after-1861/`、#1865错误overlay路径均属后者。薄adapter不新造整套实验室 |
| 不把模型调整当换任替代 | 八项及1809正例支持按难度判断；保留矩阵、实际新turn配置核验和非默认说明，不一律升档，也不因额度错误要求升档 |
| 交接临时超过五会话，只放宽这一项 | 必要继任首turn仍计入并发，记录旧/新任、原因和退出条件；不增加独立产品任务或常态业务槽，不放宽下级回归、暂停和单写者。创建结果不明仍查原请求，接管/旧任结束归档后退出重叠 |
| 旧软上限与次数撤销无需工具修改 | create没有五会话硬拦截，无需改代码或新增满槽创建执行器。既有原请求核验/归档步骤保留；服务真的不可用或已停任且无接续者仍需有权owner处理。撤销次数限制无需工具改动，不新增常驻Reviewer、后台计数器或逐次审批来替代判断 |

## 场景走查与工具证据范围

下表是依据源码逐步核对的文档场景，不是生产Role实测。原软上限调查时，工具从`5ed6f311`至该次基线`cb5366ee`未变，共享部署当时与该版一致；`create`见`mailbox.py:208–295`，`takeover`见`:475–504`，报告状态映射见`:409–432`，机械检查见`events.py:248–319`。身份/原生RPC与暂停证据沿本页原报告。既有#1847测试证明原任务/指令保留与账号整链路径，不证明本次软上限和回归流程已生产验证。

| 新任/创建者面对的事实 | 能执行的步骤与停止条件 |
|---|---|
| Supervisor已决定预防性交接，PM仍在实现，尚有收口余量 | S停止新派并通知PM收住当前段→PM管理Worker完成及必要收口→PM真实回归→S核结果再创建继任；不先留下运行中的PM换人，也不用新选题填等待 |
| PM当前段及Worker已收口，但能力还有下一段 | PM以decision交回当前结果/剩余事项，明确等待新任安排并自然结束当前turn；保留原Role/目标，S不accept未完成能力。新S接管后由原链续同一PM任务 |
| PM已明确混淆合同或把未成立前置当完成，Worker尚未回归 | PM停不可靠判断及新增，沿原链让Worker安全交回成果/未决/剩余项→核无在途→decision通知S并自然final→S创建唯一PM继任，直接读原包→接管/通知/归档。未完成业务不假accept |
| 同一调用边仍未闭合且无触发 | 同一Worker继续实现/返修/最小证明，PM依原合同验收；不为每次小PR创建新Role |
| 只有短摘要，缺允许路径或实际验证版本 | 新任从原任务/PR取得具体版本与授权，不能只回ready就改代码；无关历史无需补读 |
| 继任已ready后自然final但未换绑 | 创建者/获授权终端向该新ID显式原生续交接，必要时resume excludeTurns；Role send仍指旧ID，不能重建第二继任 |
| 已满足安全交回条件，当前计数为五 | 有权创建者可启动必要继任，暂时第六会话只准备交接；核旧任停止后换绑/归档并退出临时重叠。软上限不成为等空槽或转人工的理由 |
| 以交接超限为由增加第三个产品PM、第二Worker或跳过下级回归 | 不成立：软上限例外只用于必要继任，业务槽/回归条件保持。已有继任不重复创建，接管后不能把旧任留作常驻并行执行者 |
| 旧提醒在终态检查后起turn | 保留唯一继任、旧任仅续交接；接管和归档前分别fresh核旧ID，无执行后才继续。不能用archive中断，也不声称原子无重叠 |
| create退出2/回包不明，或旧服务不可访问 | 前者定向核原请求/ID/turn，后者停在终态或清提醒步骤交有权owner；都保留原资料，不重建、不改DB |
| 明确换账号，旧账号已无额度 | 对应继任从原任务/成果/摘要取包，定向核真实终态和无在途后逐层转交；不要求旧模型运行回归或额外report，不把额度失败改成自然final。明确允许旧Role一轮收尾则等该轮结束；原对话“继续”仍走原链恢复 |
| paused或accepted | pause不因换任解除，自动create拒绝；用户已有继任可保pause换绑。accepted正常收口，不takeover/复活 |
| 发生压缩，同一任务未完且没有明确偏移 | 短核目标/约束、前置证据、在途和下一动作，一致则保持原Role/thread继续；只补变化/缺项，不因次数换任。静态软提醒的加载、信任和注入分别取证 |
| 上级换任，下级尚未读新身份通知 | 下级仍向稳定parent Role报告，新投递解析当前绑定；新上级承接原未处理消息并通知直属下级。旧thread仅供取证，不是反馈地址，不要求下级越权查询上级status |
| 旧指令unknown或已handle但动作未完成 | 原ID核结果、原包保留未完动作；新任不代旧任ack、不重放已执行请求。接手通知不是业务验收，不假称清队列撤销了已消费turn |
| 表单需Save/重开/Compile及合同指定的Push/Core | Worker提供必要运行材料，PM读diff/入口并亲跑；缺材料回原未验收Worker，自身探针错误自行修；不重做未变全协议矩阵 |
| 薄adapter、Worker已完整delivered | 依最小编译/smoke/实际caller证据验收。Worker自然final、PM继续验收/文档/合并正常，不按时长比例追责 |

PR1883仅撤销次数限制，PR1884交付有界只读/状态呈现并已有正式启用回执；原循环证据仍在`.local/role-handoff-operational-20261005/compaction-policy-rethink/`。本轮只修订自查、安全返回、换任通知规则和单文件压缩提醒，不再改mailbox或追加子链硬拦截。

本轮通知复核确认：report面向稳定parent Role，新投递解析其当前thread；takeover保留原消息/任务，清理本集成旧提醒并转送未处理重要消息，不能撤回已消费turn或替旧任ack。直属创建者直接引用原交接包；新任向上回执接手，管理者向直属未收口下级告知接续人。现有五项SQLite/CLI测试覆盖消息保留、显式换绑、直属创建权、旧提醒转送和继承暂停，均通过；原生服务由测试模拟，不是生产换任实测。详细复核与实际返回见`.local/role-handoff-operational-20261005/final-revision-successor/`及#1882。

软提醒先在linked worktree实测未发现；0.160.0现象与[官方固定源码](https://github.com/openai/codex/blob/7f892275e31002f0422477c6219189284560e689/codex-rs/config/src/loader/mod.rs#L1787)一致：hook来源映射到共享主checkout，worktree本地inline hooks被移除。该源码SHA不冒充本机二进制构建SHA。按用户上述窄授权暂存单文件后，既有capi daemon立即发现定义；公开TUI逐条审查/信任，列表确认source、hash和trusted/enabled，无bypass、隐藏trust写入或新daemon。

同一独立根TEST `01a10ae3-0a38-7d62-89de-18112cbcccc7`（actual Astra/medium）验证两条真实链：手动compact turn `01a10af4-a574-78e2-bcf9-80ee23421158`结束后，下一turn `01a10af5-4285-75e0-a24b-9675ae11508c`收到developer提示并零工具复用规则；auto turn `01a10af6-128c-7680-87a8-90fa756d11ea`用一次无文件写入的填充输出跨过仅TEST设置的24000阈值，原生contextCompaction后同turn收到相同developer提示并自然final。auto没有调用手动compact。两条原始注入及实际返回见`hook-runtime-validation.json`；未创建Reviewer/继任、重读全规则或操作生产。该阈值仅为有界测试，不是项目压缩策略。

定义文件SHA256为`0aa3fb93e43e63b7d16aede93a5a5a741079e123c73634e361e1573fd76b59f1`；验证后仅清理本临时根文件/空目录，使共享checkout恢复干净，原TEST自然completed/error=null、空队列后精确archive/list读回。capi公开信任记录保留，正式维护者仍须正常取版并核各用户/实际会话加载；本样本不证明生产、其他用户、未刷新旧thread或辅助agent已覆盖。实际合并与正式取版状态落PR1886/#1882，不把测试成功写成全链启用。

前任独立thread `01a10767...`在2026-10-04T15:46:07.340Z发生一次压缩后完成移交；其三个辅助spawn曾省略显式Sol/max，属已披露执行偏差，未核实际配置，不改写历史。#1876使用全新独立会话与显式Sol/max辅助，不能据此抹去前次偏差或外推Astra/high授权。

#1876及后续#1878/#1882各自唯一PR、受审head、验证、merge与真实取版状态在对应Issue终包，并回链#1871/#1874。发布者在#1403提供精确版本，请正式Supervisor按依赖沿链同步；暂停/故障和无回执如实留待项，不唤醒历史Role。文档合并和场景走查不证明生产已经执行或偏移率下降；不把文档发布当作连续性或token成本改善的实证，也不承诺零漂移或故障下自动成功。
