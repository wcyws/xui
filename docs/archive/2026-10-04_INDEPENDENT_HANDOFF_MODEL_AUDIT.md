# 2026-10-04 独立交接与模型选择调查

本页保存用户原文、证据和取舍，不是第二套执行规则。任务为 [#1871](https://github.com/wcyws/xui/issues/1871)，独立对用户负责；当前规则分别在 [DELIVERY](../core/DELIVERY.md#role-模型与-session-生命周期)、[Supervisor route](../routes/SUPERVISOR.md#持续推进与交接)和[收口操作](../core/CODEX_ROLE_WORKFLOW.md#收口与自动交接)。

## 用户原文与授权

> 这都多少轮了？为什么还没有启动交接程序？文档坏了吗？

> 你判断一下文档是否需要修复，这类问题已经反复出现了，不会自动交接

> 我觉得你来进行文档纠偏已经不合适了, 上下文已经过, 请启动一个新对话, 使用astra high, 让他仔细阅读文档，遵循文档规则，搞清楚前因后果之后再进行这部分的优化, 同时我已经多轮没有看到角色根据任务难度进行模型调整的动作了, 这部分也要让新对话调查清楚. 我不希望以后还发生这类偏移事件

> 同时再启动一个对话，调查最近的几轮supervisor是否遵守项目spec, 没有在产品功能之外的地方花过多时间, 比如为各种发生概率极低的情况进行复杂兜底

最后一条对应另一个只读调查 [#1872](https://github.com/wcyws/xui/issues/1872)，本任务不代替其产品/spec审计。用户明确授权本独立会话完成必要文档优化、唯一PR审阅/合并、按影响同步和自身分支收口，不需原Supervisor批准结论。不注册或接管SUPERVISOR，不控制PM/Worker，不接管#1856或工具维护，不派子agent，不改产品/工具/DB，不删除业务或fallback，不动保全资源。

## 方法与证据边界

起点 `6ace7dbe74bb690969b91a3384154f95177a8b75`，assigned `.worktrees/docs-handoff-model-audit-1871`，唯一分支 `codex/docs-handoff-model-audit-1871`。按入口完整读USER_REQUIREMENTS/DELIVERY、Supervisor route/reminder及指定STATUS章节，Git/会话/Zcode按动作读取；原始任务、当时规则、已提交合同与PR先行，矛盾处再定向取原turn/items。没有重跑产品fixture、读取在途Worker未提交diff或用创建者总结验证其总结。

证据根为 `/work/xui/.local/independent-supervisor-audits-20261004/rules/`。`startup.json`记录本独立thread `01a10767-0e97-7c03-aee0-e565327998a0`、首turn `01a10767-0ef0-7e10-b2d5-c36d9e33465f`及取证时当前turn，实际Astra/high、never/full、自有环境/sudo、cwd/HEAD、各规则hash和独立未归档列表可见。仅检查认证文件归属，不读取secret；列表可见不冒充桌面视觉核验，客户端配置不冒充服务端内部模型路由证明。

`issue-*.json`保存定向GitHub读回，`*-runtime.json`保存只读RPC元数据/分页turn摘要，`primary-excerpts.json`定位关键原调用。原始items仅为指定问题的turn，不作为新启动材料。下文用任务/提交/turn定位证据，不搬运完整资源manifest。使用writing-for-agents检查触发/完成条件，使用OpenAI Docs核配置证据口径，PR按pr技能组织。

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

证据搬运、资源收尾和反复自述会增加负担，但本题不凭聊天长度估算耗时或认定所有保全要求多余。针对本题，只让冻结状态引用一份短记录、未变判断不重复陈述、handoff引用资源映射；产品必要性与具体保全投入由#1872按其范围核查。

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

## #1870的独立取舍与本次最小修改

| 采用或拒绝 | 理由与最终落点 |
|---|---|
| 保留重复实质偏差触发，不要求证明污染成因 | 原1861/1863失败后继续依赖动作直接支持；route聚焦“经纠正仍越过已知前提”，排除正确阻断并修复的普通错误，避免任意两个无关工具错误就机械换任。 |
| 保留冻结跨turn、排空当次做交接、ready不等于takeover/archive | 已冻结后不会因下一题或局部补救自行解除；成功正例支持原协议可用。真实工具/额度阻塞如实记录，不能强制产生成功状态。 |
| 压缩个案解释及重复适任声明 | 具体accept反写/文件未生成的流水留本页；未变依据引用一次，冻结记录由Issue引用，route保留可观察条件，不累加每轮报告负担。 |
| 澄清blocker与排空 | #1870一处允许返回明确blocker，下一处却要求所有验收/归档尾项完成。修为无在途执行、已完成项正常收口；明确blocker保留原任务/owner/条件交接，不强行accept或归档。是消除既有分支冲突，不增后台或重派机制。 |
| 增补依赖操作顺序 | CODEX_ROLE_WORKFLOW在accept入口明确证据写成、前步成功再继续，失败停住依赖动作。直接对应原始shell失误；不改工具、不写额外校验器或审批。 |
| 模型判断和变化说明仍只有DELIVERY一处 | 保留全部矩阵及创建者权限；初配理由指向主要难点，实际难点变化/反复返修时由直接管理者判断维持或升档，核真正新turn配置。没有变化不定时复审，不为展示调整而换档。 |
| 不扩大其余入口和产品文档 | reminder已直达触发章节，README/GITHUB无此次缺口，保持不变；没有证据支持改产品合同、重验历史成果、计数器、常驻Reviewer、全局模型复审或新增Role。 |

## 正反场景与完成边界

文档验证逐条对照最终diff，属于规则分支推演，不是新生产Role实测：

| 场景 | 预期行为 |
|---|---|
| 正常完成普通产品，证据/职责清楚，原适任依据未变 | 引用依据并继续授权，不按轮数/token换任。 |
| 单次参数或路径失败，后续被阻断并原位修复 | 正常纠错，不单独换任；一次失败不夸为污染。 |
| 已纠正后再越过验收/事实前提，产品最终补救成功 | 当次冻结；补救不抹去重复偏差，不再以“下一题清楚”放行。 |
| 证据脚本失败，下一步原拟accept/archive | 停住依赖动作，修正并核原结果后再继续，不依赖整条shell最后退出0。 |
| 已冻结，原PM仍执行；后续turn发现新产品缺口 | 仅处理原链，正常事件续跑；不解除冻结、不强停PM/Worker。 |
| 原链完成或明确blocker且无活动执行 | 已完成项收口；blocker保留原任务/owner，不冒报完成，接续唯一继任操作。 |
| 继任ready，但前任当前turn未自然final | 不takeover、不archive；ready不是完成，不重复创建。 |
| 用户仅询问交接／明确手动／要求换账号 | 分别判断、按该轮手动要求、进入DELIVERY账号分支；不混同三者。 |
| 有界普通任务／复杂纵向状态链的新任务 | 由创建者给具体理由选默认／允许较高初始档，不将高档当额外权限。 |
| 实际难点变化，需要升档但旧turn仍运行 | 原管理者记录判断，等原任务确需自然新turn时显式选型并核实，不steer换档或为换档中断。 |
| 额度失败／一次简单提示返修／已到上限仍有难题 | 分别处理环境原因／有依据维持当前档／沿原职责链处理具体问题；不自动升档或越权。 |
| accepted任务或只剩历史记录，模型规则更新 | 不唤醒；实际在途依赖才沿正确层级取得版本，PM独占Worker管理。 |

唯一PR、精确head审阅、链接/场景结果、merge与同步回执以[#1871](https://github.com/wcyws/xui/issues/1871)终包为准。发布者只在#1403提交版本及通知请求，由正式Supervisor沿原层级处理；仅通知不等于取得/集成。无依赖的已结束Role不唤醒，受影响Role无法运行时如实保留待取版状态，不伪造回执。文档能降低含糊和重复负担，不能保证模型零偏移，也不能替代执行者落实或修复额度中断。
