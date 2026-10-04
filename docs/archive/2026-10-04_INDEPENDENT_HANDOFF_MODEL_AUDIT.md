# 2026-10-04–05 独立交接、模型与Role协作调查

本页保存用户原文、证据和取舍，不是第二套执行规则。任务为 [#1871](https://github.com/wcyws/xui/issues/1871)及后续整合[#1874](https://github.com/wcyws/xui/issues/1874)，独立对用户负责；当前规则分别在 [DELIVERY](../core/DELIVERY.md#role-模型与-session-生命周期)、[Supervisor route](../routes/SUPERVISOR.md#持续推进与交接)和[收口操作](../core/CODEX_ROLE_WORKFLOW.md#收口与自动交接)。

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

产品/spec只读调查为[#1872](https://github.com/wcyws/xui/issues/1872)。本任务获准独立调查、必要文档优化、唯一PR审阅/合并与按影响同步；后续用户允许只读辅助调查并明确本次审批，以上批准后的规则不逐次报批。不注册或接管SUPERVISOR，不控制PM/Worker，不接管#1856或工具维护，不改产品/工具/DB，不删除业务或fallback，不动保全资源。

## 方法与证据边界

起点 `6ace7dbe74bb690969b91a3384154f95177a8b75`，assigned `.worktrees/docs-handoff-model-audit-1871`，唯一分支 `codex/docs-handoff-model-audit-1871`；初次PR#1873合并到`a10de972`后，新增的框架整合结果归#1874，沿原assigned与分支名，不开并行实现分支。按入口完整读USER_REQUIREMENTS/DELIVERY、Supervisor route/reminder及指定STATUS章节，Git/会话/Zcode按动作读取；原始任务、当时规则、已提交合同与PR先行，矛盾处再定向取原turn/items。没有重跑产品fixture、读取在途Worker未提交diff或用创建者总结验证其总结。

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

证据搬运、资源收尾和反复自述会增加负担，但本题不凭聊天长度估算耗时或认定所有保全要求多余。产品必要性与具体保全投入由#1872独立核查；本次进一步核PM工作构成及工具支持，取舍见后文。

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
| 同Role只换一个执行会话已有支持 | `mailbox.py`的`takeover`只换thread/cwd，保留原Role、parent、消息和任务；先拒绝前任active/inProgress，清旧提醒后向新绑定投递。下级未完成不妨碍换管理者。旧整链迁移TEST不能冒充本次“下级持续执行、仅换管理者”已实测。 |
| pause影响下级，不能代替本任交接冻结 | `events.py`的`local_gate/native_gate/cancel_tree`沿祖先门槛；本次仅停止旧任继续扩展，原下级继续原合同，已有业务暂停不解除。 |
| 自动提醒与模型选择分工 | `events.push`不传模型覆盖；`send`只在新turn显式换档；`create --successor`需要调用者提供配置，不自动复制前任。沿用配置是创建者责任，不是工具保证。 |
| 身份、交付和运行结束不同 | 旧任换绑后不能以原Role发消息；新任不能伪造旧ack；handle不等于accept；completed不等于delivered。保留原指令，缺失结果按原请求查，不盲重发。 |
| 满槽不能先造第六会话 | create继任立即启动首turn，工具不替项目算槽。前任仍执行时须有余量；直属管理者可在旧下级自然结束后创建继任承接原槽。Supervisor满槽先留准确包并停扩展，等自然余量，不突破压缩上限或假验收。 |

#1861与#1865的原任务将正常SPA/SQLite/网页Push/Core终验交给PM，Worker完成字段/组件或同库Save→Compile集成。原PM命令确实另写Go和浏览器证明入口：#1861 turn `01a1064f-1fa7-7593-886f-d20d897af1b4` 的`exec-6d83a391-dc24-4f99-9bc7-1d5dfbf2d857`、`exec-41ec65ad-449d-4835-99a9-ac3fed9c0b3e`；#1865 turn `01a10715-75c5-7cc0-a5d5-2906c3cf121b` 的`exec-997f1999-b5df-4c5f-b407-cc5be7c0357c`、`exec-a7339e16-69fc-4457-baf7-8a1328a0bcc3`。后来PM修正本地探针路径、隔离路由等，不应转嫁成Worker漏实现。

| 任务 | Worker turn经过分钟 | PM turn经过分钟 | Worker结束后PM继续分钟 |
|---|---:|---:|---:|
| #1861 | 7.59 | 32.62 | 16.70 |
| #1865 | 7.14 | 38.73 | 22.97 |

数值由原生turn元数据计算，含工具和等待，不是CPU工时或浪费比例。Worker完成原合同后自然停止合理；可优化的是将必要可运行证明入口随实现交付，使PM保留独立判断和亲验，减少另做大量证明开发。[#1872终报](https://github.com/wcyws/xui/issues/1872#issuecomment-5981620952)未发现八项产品新增无需求复杂fallback；重复全历史bundle是有依据的简化候选，但未证明占主要工时，既有包和所有保全资源继续保留。

本轮定向证据在`rules/continuation/`及`rules/framework/{mailbox,rules,division}.md`，原始任务/命令入口在各报告中。STATUS当前协调混入历史细节、Zcode恢复PM措辞及暂停时取版是另外的阅读风险；既有canonical已约束accepted与暂停，不据本次发现扩成全项目文档重写或恢复历史Role。

## 最终取舍：以防漂移划分会话

| 采用、修正或拒绝 | 依据和落点 |
|---|---|
| 恢复压缩/用户指出理解偏移就触发，并统一各Role | 旧`906b7a43` route明确“会话发生上下文压缩，或用户指出一次需求理解/关键术语漂移时，直接视为已满足交接触发条件”；`0921f53a`差异删除了该句。本次用户明确重申并加强为最多一次压缩。DELIVERY为统一来源，不恢复旧模型、旧工具或整链排空等无关旧制度。 |
| 首次压缩即进入交接；第二次前结束本任 | 这是2026-10-05新增明确授权，替换#1870/#1873“压缩本身不触发”的立场。状态在原任务记录，未知不当零；已发生第二次则记越界、只保全交接。没有新增工具计数器或声称能阻止宿主自动压缩。 |
| 会话按可准确接续的工作段划分 | 用户修正过于机械的“完整能力完成才换任”提议。能力可以跨会话，防漂移触发优先于产品结束；新独立目标前利用自然接续点分段，不按Function/PR固定数换人。 |
| 哪个Role偏移就同级替换，通知直属上级 | 用户明确不要求再错一次；保留单次纯工具纠错与实际理解偏移的区别。按原创建权限由直属管理者安排，Supervisor无上级；原下级/任务/Git/暂停/成果保持。既有同Role工具足够，不重建整链。 |
| 取消不适任者必须先排空全部下级 | #1870/#1873虽明确冻结，但仍让不适任者承担较长收口。改为只结束自身不能交叠的操作，待验收和资源尾项交继任。并发上限、自然终态和实际换绑/归档不削弱。 |
| 交接准确性由来源与继任核对证明 | 保留用户原文、最新裁决、完整合同、规则版本、真实身份/Git/消息/成果/阻塞与下一步；新任读取实际来源、fresh核事实并说明理解，关键缺项补齐后才执行。摘要、创建、ready不能代替接管。 |
| Worker交必要实现/接线/可运行证明，PM独立亲验 | 两例PM承担较多证明开发。派工时点名材料路径、运行前提、单写者；PM检查代码和证明入口，不只接受PASS，也不默认重造实验室。原未验收Worker返修；PM自己的探针错误自行处理。 |
| 保留模型按难度选择和依赖操作顺序 | 八项及较难正例未证明一律缺升档；矩阵/上限不变，实际配置显式核验。#1873“前步失败停止依赖动作”有原始错误支持，继续保留。 |
| 拒绝额外常驻监管、无限重试、全项目改写 | 既有checkpoint负责语义纠偏，mailbox负责重要消息和运行门槛。强制压缩触发是用户指定边界，不外推新的时间/PR计数器、全局周期评审或业务删除。 |

## 验证与适用边界

最终diff按下列正反场景人工核对；这是规则分支验证，不是新生产Role实测：

| 场景 | 预期行为 |
|---|---|
| 原能力未完成，但已接近压缩或首次压缩 | 在安全接续点同Role交接，不等能力/下级全收口 |
| 首次压缩后仍认为思路清楚 | 无主观豁免，当次准备并接续交接，第二次前结束 |
| 第二次压缩已由宿主发生 | 记录越界，只保全现状和交接，不继续业务 |
| 用户指出一次需求理解偏移 | 立即触发，不等再错一次；普通调用笔误仍正常修正 |
| PM触发、原Worker仍执行 | PM通知Supervisor并自然结束；新PM接管原Worker |
| Worker/Reviewer触发 | 通知各自直属管理者，同级接替；不越级扩大权限 |
| 继任仅拿到摘要、关键合同/未完成项缺失 | 定向取得实际来源并核清，再接管执行 |
| 旧任仍active、旧提醒已消费或创建结果不明 | 核原请求/自然终态，不重复创建或冒报接管 |
| 满五槽、显式pause、accepted历史Role | 不造第六条；不借交接解除暂停；不复活accepted |
| Worker已完整交付，PM还需验收文档合并 | 正常；不要求保持Worker活动或按时长追责 |
| 未验收结果缺必要接线/证明，或PM探针写错 | 前者原Worker返修，后者PM修；不统一推责 |
| 任务变难、原turn仍执行或已到模型上限 | 原直属管理者依矩阵判断；自然新turn显式选型，不中断/越权升档 |
| 用户明确换账号 | 按原账号迁移分支，不能将整链迁移误缩为单Role换任 |

本独立会话在2026-10-05新要求到达时核到本人一次真实`compacted`记录（2026-10-04T15:46:07.340Z），已保存`framework/final/handoff.md`，本轮只完成已批准文档的必要收口，不继续扩大调查。三个辅助spawn曾省略DELIVERY要求的显式Sol/max配置，按宿主继承规则沿用主会话配置，属于本调查的执行偏差；发现后收束并自然结束，未另核辅助实际turn/config，也未借新建重跑改写事实。主对话Astra/high授权不外推。

唯一PR、受审head、验证、merge和真实同步状态归#1874及#1871终包。发布者仅在#1403提交精确版本及通知请求，由正式Supervisor沿层级取版；无在途依赖的历史Role不唤醒，暂停/故障时保留明确待同步事项。当前工具不检测压缩次数或理解混淆，文档硬要求不能冒称软件硬拦截；也不承诺零偏移、零旧提醒唤醒或替代额度/服务故障恢复。
