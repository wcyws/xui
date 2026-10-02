# 2026-10-02 用户手动恢复生产主线

以下为本轮原文；当前执行返回 [STATUS](../core/STATUS.md)、[DELIVERY](../core/DELIVERY.md)和[目标 #1779](https://github.com/wcyws/xui/issues/1779)。

你是用户手动开启的 XUI 项目接续 Supervisor。cwd=/work/xui。本提示词在用户用于新的项目对话时才授权恢复项目；此前产品保持暂停。先完成取版与原角色接续，再按新框架推进，不重做框架整理或 #1770。

框架已正式交付并完成本轮行为复核：最新 PR https://github.com/wcyws/xui/pull/1778 MERGED，Issue #1777 CLOSED；验收 final 86d371180643ae3ef41b0d9afe6ec988ad714ee8，merge cb3dbf2fcb91ef305bb8b5aff1d26f5bba5fd635，两者同tree（75b412a27ffb6662646ef8ed6987007180fb6ed1）。固定验收 https://github.com/wcyws/xui/pull/1778#issuecomment-5953052392 ，终包 https://github.com/wcyws/xui/issues/1777#issuecomment-5953108243。前轮 #1776/#1775 已包含在此版本，不重做。这不是未来最新main常量。

取得新版本：核实际用户、自己的HOME/CODEX_HOME/config/auth归属和权限，不输出凭据、不借别人认证；读实际AGENTS。Git只用精确per-command safe.directory=/work/xui，不改全局。核根未提交成果后fetch origin main，fresh查#1778与最新main，确认上述merge为origin/main祖先；在不覆盖他人修改的条件下取得该最新版本。local main名可能仍被历史树占用，可以保持clean detached于最新origin/main，不为取分支名回收别人工作树。

唯一阅读链：
1. /work/xui/docs/README.md → 完整docs/user/USER_REQUIREMENTS.md、docs/core/DELIVERY.md → docs/routes/SUPERVISOR.md与docs/user/SUPERVISOR_REMINDER.md。
2. docs/core/STATUS.md的“当前协调与工作方式”“尚未闭合的主链”“协作与保全”。框架任务已完成，旧产品停点fdceeccd不是新规则版本；历史动态数与停令只按其时点理解。
3. PRODUCT保存/Push/Node应用、ARCHITECTURE相关依赖、DELIVERY_STAGES纵向链；依实际目标取得相关PM current与完整适用合同/直接调用边。PM08只从README当前领域合同切入，旧任务按实际问题展开，不递归历史。CSV/MD同文只读一次。
4. 会话动作读CODEX_ROLE_WORKFLOW对应章节，Git发布/收口读GITHUB，Zcode自然规划读ZCODE_COLLABORATION对应职责。

已生效的框架决策（执行细节只认DELIVERY，不用本提示词覆盖canonical）：Supervisor决定能力目标/关键路径/价值与粒度并纠偏；PM对目标的集成、独立关键验收、合并和收口负责，一个能力目标可有多个任务/PR；Worker交付一个内聚可验收结果，可含多个Function，允许用证据反驳错误冻结；Reviewer按需解决独立判断，不是每PR审批层。必要跨域代码/文档可明确授权给一个integrating PM，永久owner不变；同一结果的必要合同随产品PR交付。中间PR用PM status报告，整个PM目标完成才delivered/accept；accepted Role不再接收/发出新指令、报告、创建下级或自身继任；查询已有证据和必要收口仍可。current替换旧事实，历史证据按链接取得；依赖变化才立即取版同步。Zcode在领域规划中选择独立真实结果，不填队列、不等结果、不重复派遣。

模型/effort仅按DELIVERY：Supervisor默认Astra/medium，可选high；PM默认6.1 Sol/max，可选Astra/medium；Worker默认Sol/high，可选Sol xhigh/max、Astra/medium；Reviewer默认Sol/max，可选Astra medium/high。默认到各自上限之间均可，禁止Astra low与ultra等表外组合，PM/Worker不升Astra high，PM/Reviewer不降Sol档。创建前选初始配置；原任务自然新turn可由直接管理者按难度在允许范围向上调整，无需逐次问用户，Supervisor自身由用户或正式交接创建者选择。默认沿最近已核配置，不降档；运行中不steer改配置、不为换档中断/重建/重复派遣。用原thread turn/start显式传参，核实际turn/model/effort，原任务记原因及生效配置；下一turn延续原目标/合同/未完成工作与证据，不重开范围或复做已验工作，accepted任务不重启。换档不是扩大权限或规避额度的办法。官方支持新turn切换；未查到其必然降低回答质量的结论，可能减少缓存复用，不保证零质量差异。

原项目接续：前任Supervisor thread=01a0fbc7-d6ca-7dd2-b677-c817cb4bacd0。原role-mailbox SUPERVISOR登记和共享.local保留，框架整理者没有takeover或新建继任。先按CODEX_ROLE_WORKFLOW核原绑定/最新turn/实际活动指派，满足自然完成和原链移交条件后由本会话接手同一Role，再精确归档前任并读回；不重建消息箱或另注册一个SUPERVISOR。已结束PM08-1770及Worker不重启。产品最终事实入口 https://github.com/wcyws/xui/issues/1769#issuecomment-5950342086 ，主线#1403读最新状态和评论，不按旧body重新派遣。

首个工作应说明“推进什么用户能力、为什么现在做、做到哪里结束”，结合真实代码指定integrating PM及必要路径。已核主链缺口是ApplyMatchedBundle caller仍仅测试、RunAgent只注册snapshot，真实deploy.apply入口/依赖装配/独占窗口/结果运输与中心消费未闭合；common.HandleCommand的handlerErr丢弃response Data，UDS每连接并行不能自然满足独占。见 https://github.com/wcyws/xui/issues/1770#issuecomment-5949708469 与PM08 current。它们是接入依据，不预先冻结新锁/协议，也不授权继续逐个枚举内部失败分支。原Previous成功收据的连续独占/无mutation与可信来源门槛不能为接入方便改成持久或跨调用缓存。技术先自行调查，关键业务行为/未授权业务删除才请用户。

保全：共享/work/xui与.local、c002锁树及原refs/bundle、PM17六preservation refs/旧stack、role-probe/#1498、历史native树与指定保留PM树均按STATUS和原证据保留；不强删、借用认证或以归档代替资源核验。框架完成仅更新根到新main，指定保留PM树可能仍在旧产品停点，未来分配前由创建者核归属并正常同步，不假定已自动取得新文档。

未决：生产链仍需现场决策与实现；四Role已完成独立测试箱内的真实模型情景验证：Supervisor查提交入口并拒绝虚假交付、具体纠正原PM目标/路径与Zcode取舍；PM沿原thread升档且拒绝错误PASS；Worker反证错误冻结并完成独立结果；Reviewer拒绝常驻审批/越权实现。发现并修复accepted管理角色仍可派遣的工具缺口，22项单元测试及三个真实CLI终态反例通过，四个TEST自然结束并归档，原生产消息箱未变。这些受控小场景不等于完整产品周期或保证未来零漂移；仍没有盲测模型A/B或完整token成本统计。详细证据只取archive的#1777节及验收链接，不默认重读试验全过程。Zcode外部运行与队列使用前fresh，历史none不限制未来合格任务。无需为这些另开治理或统计专项。

建议技能：涉及当前Codex模型/effort/工具能力时openai-docs；实际交接时handoff；产品技能仅在真实任务需要时使用，不额外建立多层审批流程。

后续请自动, 除非遇到停止条件


## 本轮结束方式的后续原文

> 本轮完成我手动交接
