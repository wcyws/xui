# Role框架整理：依据、范围与验证

本轮为[文档任务 #1773](https://github.com/wcyws/xui/issues/1773)，用户先要求只读方案，之后批准角色分工及精确模型范围，见[原文](2026-10-02_USER_ROLE_FRAMEWORK.md)。规则只在[DELIVERY](../core/DELIVERY.md)，本记录不是第二套执行规范。

## 项目依据与取舍

基线 `fdceeccdbb4990a90f8e3e4f9c2d00a163cdec6e`；实际root自有HOME/CODEX_HOME，config/auth归root且0600，仅核归属不输出内容，GitHub身份wcyws。Git仅per-command精确safe.directory。未接管原SUPERVISOR、改消息箱、启动产品Role、自动创建继任或修改业务代码。

定向读8月至10月治理演进、当前入口/规则/工具操作、PM08相关合同和公开案例，不宣称全仓产品审核：

| 已核事实 | 本轮采用的修正方向 |
|---|---|
| [8月文档与监督纠偏](2026-08-20_SUPERVISOR_BEHAVIOR_CORRECTIONS.md)、[9月启动精简](2026-09-24_STARTUP_CONTEXT_REVIEW.md)后，STATUS仍累积旧轮流水 | current替换失效状态；用户原文、有效合同和历史证据各有唯一用途 |
| #1772生产增加一个OR、测试+118/-5、任务166行/31,303 bytes；相邻失败分支各有配套全局PR | 按可验收结果派工，小步提交与Role/Issue/PR粒度分开；不据代码行数否定修复价值 |
| [#1552过度验证纠偏](https://github.com/wcyws/xui/issues/1552#issuecomment-5857194193)与[#1564真实运行证据不足](https://github.com/wcyws/xui/issues/1564#issuecomment-5863063099) | PM保留独立关键验收，取消逐层错误穷举和重复探索 |
| [PM17错误合同上的多级stack](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)，同tracking后续有catalog精确授权先例 | 单一integrating PM可获必要跨域路径授权，尽早验证关键接口，不无限扩大PR |
| role-mailbox已处理原会话通信/回执/等待；idle与验收等事实仍不同 | 复用工具，保留真实生命周期，不把机械回执作为全局判断 |
| Zcode允许产品P，旧Reserve只是有限候选；当前Apply主线明确禁投 | 正常领域规划识别独立真实结果，不逐函数重复none，不制造旁路工作 |

调研时fresh确认#1769/#1770 CLOSED、#1771/#1772 MERGED，最新main为上述基线；原项目仍暂停。Zcode四公开标签的open Issue为空、#260与四Reserve仍OPEN；这不能证明外部执行端是否运行，也不证明所有Reserve的领域触发条件永远未满足。未做完整token账单统计或模型A/B，不推算节省百分比。

## 模型与工具核验

2026-10-02本机 `codex-cli 0.160.0`，只读现有daemon的`model/list`：`gpt-6.1-sol`与`gpt-6-astra`都列出high/xhigh/max等effort，ultra描述为“Maximum reasoning with automatic task delegation”。客户端支持项大于本项目授权范围，执行以DELIVERY更窄矩阵为准，没有切换本会话配置或修改用户config。

- [官方App Server](https://learn.chatgpt.com/docs/app-server)：运行中`turn/steer`不接受model等turn override；同thread的`turn/start`技术上可接受配置覆盖。首轮按当时用户要求在创建前选定并同任务保持，后续新turn升档校正见本页末节。现场`tools/role-mailbox/mailbox.py`的send也明确拒绝运行中model/effort不同。
- [官方Models](https://learn.chatgpt.com/docs/models)：Max用于更充分的单任务推理；Ultra通过subagents并行处理独立部分。因此Ultra不能简单描述为纯加速，它也不是[Fast/Ultrafast速度模式](https://learn.chatgpt.com/docs/agent-configuration/speed)。用户禁止Ultra的要求已采纳。
- [Sol官方说明](https://developers.openai.com/api/docs/models/gpt-6.1-sol)建议在实际任务上比较质量/成本；不同模型effort不直接等价。创建者按任务难度在用户允许组合内选择，不宣称Astra medium对所有工作必然优于Sol max。

## 外部参考与适用边界

[Cursor长期编码实验](https://cursor.com/blog/scaling-agents)及[后续架构记录](https://cursor.com/blog/self-driving-codebases)支持明确全局责任、向上反馈并减少中央集成瓶颈；[Anthropic简化agent工作流](https://www.anthropic.com/engineering/building-effective-agents)支持仅在独立评价有收益时引入评价者。采用这些分工经验，不采用实验中容忍中间错误的发布策略，不外推本项目成本改善比例。

## 落地范围与交付入口

当前规则归DELIVERY；入口/routes/用户要求、GITHUB/CODEX_ROLE_WORKFLOW、Zcode、catalog导航与GitHub模板一致更新。STATUS恢复当前状态用途；PM08 README及N08-F06/F07相关catalog仅归并有效合同与证据，永久owner/签名/调用边和产品语义保持。其余17个PM README仅替换统一任务粒度和Supervisor职责两句；534条catalog的implementation_rule统一引用DELIVERY，其他业务字段仅上述两行精简。必要历史任务不删除，旧执行指令不重新进入启动链。

验收核对：允许路径与产品/工具实现无变化、模型矩阵精确组合、角色决策/反证/跨域整合/独立验收场景、文档按影响同步、Zcode异步兼容、本地链接锚点和`git diff --check`；定向检查合同保留与CSV/MD同文，本轮检查通过：17个其他PM仅两句公共规则变更；534行catalog中532行仅改通用规则、2行仅改六合同字段及该规则，12字段CSV/MD同文，807调用边及模块映射未变；模型组合与用户允许矩阵一致；变更文档本地链接和全仓Markdown对变更标题的入链无新增或存留断链，两份Issue模板通过YAML解析，diff-check通过。独立复核确认Previous门槛、五类零manifest例外、阶段/cause顺序、生产边界及原证据链接保留。精确结果及最终commit/PR见#1773终包。未运行产品测试，文档修订不重新证明产品能力。

最终项目交接与框架复核提示词使用handoff技能保存在`/tmp/xui-handoff-20261002/`，完成后写入实际最终commit/PR和最新取版方法。产品恢复必须由用户另开项目对话；不照旧矩阵或“下一最薄片”续派。

## 校正与复核（#1775）

用户随后明确默认至上限的中间档均可，并要求核验同对话切换和再次审核，原话见[后续表达](2026-10-02_USER_ROLE_FRAMEWORK.md#中间档新-turn-切换与再次审核)。[#1775](https://github.com/wcyws/xui/issues/1775)补齐Reviewer Astra/medium，并将首轮“同任务不得切换”改为自然新turn可按Role范围向上调整；实际配置和最近生效记录仍以DELIVERY及操作文档为准。

官方核验范围为Models、[Developer commands](https://learn.chatgpt.com/docs/developer-commands)、[App Server](https://learn.chatgpt.com/docs/app-server)及[Prompt cache diagnostics](https://developers.openai.com/api/docs/guides/prompt-caching/diagnostics)。前两类入口支持当前chat选模型，App Server给出原thread的turn/start model/effort参数且steer不接受override；缓存文档明确换模型可能减少复用。在这些来源中未找到“同一对话换模型会降低回答质量”的结论；没有做本项目切换A/B，不能保证零质量差异，也不能把缓存影响写成质量退化。

只读核`tools/role-mailbox/mailbox.py`的send：运行中配置不同直接拒绝，非运行中turn/start显式接受model/effort，notLoaded时先resume；项目矩阵由管理者校验，工具不硬编码。无需改工具或发起真实Role试跑。

独立审核另发现GITHUB原“回main”无条件指令与STATUS保全树占用main的事实冲突；已在唯一Git规则明确main可用则快进、被保全树占用则assigned根clean detached到已核最新origin/main，不修改保全树/ref。审核覆盖入口、18PM公用规则、职责/跨域权限/任务粒度/验收/通信/交接及对应工具路径；PM中间status与最终accept锁定、Worker单一管理者、同PR必要合同均相容。未重新审核全仓产品业务，也未进行真实角色运行演练，不以文档审核保证以后不会漂移。

验证：复用首轮合同/镜像/链接/模板检查并更新Reviewer组合，全部通过；当前变更仅8份文档。用项目现有venv运行两项既有mailbox单元测试（新turn显式配置/运行中拒换、直接管理者/原thread身份），2项通过，使用临时SQLite与模拟RPC，不触碰原消息箱或实际Role。初次系统Python缺websocket依赖，改用既有venv后通过，没有安装新依赖。最新提交/PR与最终事实见#1775终包。
