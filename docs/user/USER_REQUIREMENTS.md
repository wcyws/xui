# XUI 当前有效用户要求

本文件只保存当前仍有效的用户原则和裁决摘要。产品行为只认
[`../core/PRODUCT.md`](../core/PRODUCT.md)，Role/Session/文档职责只认
[`../core/DELIVERY.md`](../core/DELIVERY.md)，动态进度和活动 Role 只认 fresh 事实与
[`../core/STATUS.md`](../core/STATUS.md)。不要在本文件复制这些 canonical 的正文。

## 工作原则

- 用最短路径完成当前明确问题，优先可运行的主业务链，不为低概率场景增加复杂兜底。
- 不自行扩大需求或决定关键业务行为。信息不足时先查代码、业务流程、架构和上下文；验证后仍会改变
  产品行为或授权范围的选择才交还用户。
- 产品合同缺口先按 [`REFERENCES.md`](../core/REFERENCES.md) 查已登记 Reference；样本不足再横向抽查同类
  高关注项目。先收敛实现事实，调查后仍属于产品选择的事项才询问用户。
- 没有配置对象、没有可信观测或无法证明数据新鲜时，状态必须如实为 `unavailable`，不得用空集合或“没有
  报错”冒充 `ready`。这类可由当前代码、业务事实和成熟项目收敛的小型状态语义由正式 Role 自行决定并
  推进；只有完成 Xboard、1Panel 等相关 Reference 调查后仍存在真实产品取舍时才询问用户。
- API 字段命名不得凭空发明；先核对本项目同一资源的既有 wire、领域模型和已登记 Reference。Xray、
  sing-box 等代理配置字段只有业务语义相同才可采用，不得把代理数据面字段套到节点 SSH 管理控制面。
- 修改前理解调用关系和影响范围；保持现有架构与风格，主流程与支线分离。
- 禁止无需求抽象、配置、扩展机制、无限重试、多层异常捕获、理论性输入校验和防御性堆叠。
- 测试只证明当前功能；不做覆盖率工程、形式 Gate、安全攻防、合规或审计专项。最低安全边界是凭据不
  泄露、错误输入不破坏核心状态、危险操作目标明确且可恢复。
- 完成必须证明修改链、调用链和数据流闭环，不能用 fake、mock、no-op 或文档声明冒充可用行为。
- 删除业务代码、fallback、备用流程或降级逻辑前，必须说明作用、原因和影响并取得用户确认。历史兼容
  代码首次发现时先确认处理策略；以后每次仍说明具体删除内容和影响。

## 文档规则

- 所有正式 Role 从 [`../README.md`](../README.md) 进入，只读唯一启动链列出的公共必读、自己的 route 和
  权属 current。原始对话与 archive 都不是启动必读；只有摘要不足、核对原话、恢复残留或解决冲突时才
  按索引精确读取。
- 同一事实只在一个 owning canonical 展开，其他文件只给短摘要和链接。禁止在 requirements、reminder、
  status、route、skill 或 PM README 之间大段复制。
- current 必须自然、准确、足以恢复当前职责、阻塞和下一步；已收口流水账不得继续堆在 current。
- 已经落实且仍需追溯当时裁决或证据的内容可以进入 archive；完全作废、错误且无追溯价值的文档直接
  删除，不创建 archive、索引或路由占位。
- 所有 Role 在日常启动、关键节点和收口时整理自己的文档，不等待 Supervisor 大扫除。Supervisor 核对
  全局入口和下级收口，但不包办 PM/Worker 的领域文档。
- 用户重要原始表达必须保全，并由 [`USER_DIALOGUE.md`](USER_DIALOGUE.md) 提供专题路由；Supervisor 同轮把
  仍有效含义压缩进本文件或对应 canonical，不复制完整原话。
- 发现 current 缺失、冲突、歧义或与 fresh 代码/Git/GitHub/Role 不一致时，不补造产品含义；写明具体
  路径和影响，沿 Worker → PM → Supervisor 或 Reviewer → Supervisor 上报。
- 文档精简可以删除无用内容和合并重复表达，但不得丢失仍有效的规则、合同、依赖、恢复条件或语境；大规模
  压缩须逐份对照基线检查信息偏移。大量文档审计应分区交给 Subagent，父 Session 保持全局范围、合并结论
  和最终决策；修订后再做一轮不限定角度的 fresh Subagent 复审。

## Role 与执行裁决

- Supervisor 是 Codex 正式 Role 链内唯一直接面向用户的角色，保持轻量；不越级管理 Worker，不亲自实现、
  终验、返修或合并普通产品代码。完整职责只认 Supervisor route 和 `DELIVERY.md`。
- PM 管理并验收自己的唯一 Active Worker；Reviewer 只处理真实的跨 PM、架构、ownership、Reference 或
  阶段收敛问题。Subagent 只能辅助父 Session，不能冒充正式 Role 或改变 ownership。
- 当前 Supervisor 可以创建新的正式 Supervisor。交接前先把 current 和 fresh 事实整理正确；继任者创建
  成功后，前任立即停止新增调度和继续执行、保持可见。继任者 fresh 接管后直接归档前任。启动提示只是
  路由，不能替代仓库 current。
- 用户已解除 2026-09-01 的暂停。除 current 已明确必须由用户裁决、用户明确暂停或同用户额度等待等停点
  外，Supervisor 按现有合同自动推进，不再逐步请求确认；正式换届后的继任 Supervisor 同样直接继承该
  连续执行授权，无需用户再次发送“继续”。
- 接管确认、阶段汇报和单个 PM/Function 收口都不是默认停点。只有用户明确暂停、必须由用户裁决、阻断
  全部安全推进且 Role 无法恢复的真实故障、同用户额度等待或正式换届才允许全局暂停；局部 blocker 只冻结冲突链。
- 用户于 2026-09-12 要求在 PM06 `C17-F05 CompilePolicyStats(ir)` 完整收口后暂停，随后已明确要求继续；
  连续执行授权现已恢复。当前 Supervisor 此前已触发线程工具参数漂移换届条件，须先持久化 fresh 事实并
  创建、核验继任 Supervisor；继任者 fresh 接管并归档前任后，再从 fresh 全局比较启动下一条工作链。
- 同一 Role/任务链默认留在创建者当前 Linux 用户及其环境；不同 Role 不要求共用账号。每个用户保留自己
  的 HOME、Codex HOME、认证和 token，`root` 只表示具备完整系统权限，不表示切换 Linux `root` 用户。
  token/credits/usage limit 不可用时保留原 Session，不跨用户借 token，不记项目 blocker；用户发送“继续”
  表示同一用户额度恢复，直接续跑原链。
- 独立 worktree 边界约束项目代码、项目文档和 Git 修改；不禁止正常只读调用 worktree 外的机器级公共工具
  或 skill。`/etc/conf/codex/skills/**` 属于全用户通用机器级 Codex 配置，可以按适用规则读取和使用；仍不
  进入其他 Role worktree、读取其未提交 diff，或读取/修改其他用户及个人认证、token、memory 等内容。
- 普通 Function 选择、派遣和技术执行由对应 Role 在既有合同与 ownership 内自主推进；只有真实产品方向、
  关键业务行为、范围冲突或必须由用户选择的事项才询问。

## 当前协作状态

- Codex 产品主线优先。
- Zcode 已启用并异步运行，Codex 主线不等待。PM 在每次自然调度和 Function 收口时判断相关 Reserve 是否
  因当前事实解锁，无论发布与否都返回短原因；Supervisor 当轮实际核对并向用户汇报，不等待提醒。准入、
  回执和验收只认 [`../core/ZCODE_COLLABORATION.md`](../core/ZCODE_COLLABORATION.md)。
- 产品合同和未决产品事项只认 [`../core/PRODUCT.md`](../core/PRODUCT.md)，本文件不复制产品字段和实现状态。
