# XUI 当前有效用户要求

本文件只保留稳定的当前用户裁决、工作原则和未决事项。产品行为以
[`../core/PRODUCT.md`](../core/PRODUCT.md) 为 canonical；[`../core/STATUS.md`](../core/STATUS.md) 只保存
高层阶段、阻塞、下一步和带日期的最近观察，动态 Git、GitHub、Role 与代码事实必须 fresh 查询。原始表达与历史证据按需从
[`USER_DIALOGUE.md`](USER_DIALOGUE.md) 和 [`../archive/README.md`](../archive/README.md) 定位。

## 工作原则

- 用最短路径解决当前明确问题；优先完整、可运行的主业务链，不为低概率理论场景增加复杂兜底。
- 不自行扩大需求，不自行决定关键业务行为。信息不足时先验证；仍无法判断时按最小边界处理，并把会
  改变产品行为的选择交还用户。
- 修改前先理解现有代码、业务目标、调用关系和影响范围；优先最小修改，保持现有架构与风格。
- 主流程与支线分离。禁止无需求抽象、配置、扩展机制、无限重试、多层异常捕获、理论性输入校验和
  防御性堆叠。
- 测试只证明当前明确功能；不做覆盖率工程、形式 Gate、安全攻防、合规或审计专项。最低安全边界是
  凭据不泄露、错误输入不破坏核心状态、危险操作目标明确且可恢复。
- 完成必须证明调用链、修改链和数据流闭环，不能以 fake、mock、no-op provider/schema/policy 或文档
  声明代替可工作的产品行为。
- 删除业务代码、fallback、备用流程或降级逻辑前必须向用户说明作用、原因和影响并取得确认。历史兼容
  代码首次发现时先询问保留或删除策略；策略确定后，同类处理仍须每次说明具体删除内容和影响。

## 文档与事实边界

- 所有会话从 `docs/README.md` 进入，按 Role 路由读取 current 文档；历史只在追溯裁决、解决冲突或恢复
  残留时按索引精确读取，不得让旧文档中的“当前”覆盖 fresh 事实。
- current 文档按相关性持续去重、压缩和归档；不得丢失用户裁决、产品合同、架构边界、接口、阻塞、
  验证证据或可恢复交接。
- 正式 Role 交接优先保证仓库 current 文档正确、完整、可独立恢复；启动提示只负责指向唯一启动链、Role
  route、权属 current 和需要 fresh 核验的对象，不得成为职责、状态、阻塞或下一步的唯一载体。口头提示
  与 current 文档冲突时，按用户最新要求、current canonical 和 fresh 事实裁决，不从提示恢复动态结论。
- current 摘要可以压缩，但用户原始表达必须在对话/历史层无损保留并可通过索引定位，不得用摘要替换
  或删除原文。
- 项目文档统一放在 `docs/`；仓库根目录只保留代码、工具、配置和非文档资源。
- `docs/source/planning_v2.0/` 只保存原始规划与细节证据，不定义 current Role、PM ownership、启动、
  Git、合并或并发规范；与 current canonical 冲突时，以本文件、`PRODUCT.md`、Role 路由和 fresh 状态为准。
- 任一 Role 发现文档缺失、冲突、歧义或与 fresh 代码/Git/GitHub/Role 不一致时，不得补造产品含义；
  应沿 Role 链上报，并把具体冲突、影响和待裁决项反馈给用户。
- Supervisor 主动监控上下文污染和职责漂移，不等待用户提醒；尤其在与 Reviewer/PM 多轮通信后，自检
  是否仍在 Supervisor 边界内、是否误把局部结论当成全局指令、是否扩大范围，发现偏离时按 Role 路由、
  current 文档和 fresh 事实纠正。察觉上下文污染可能开始影响需求理解时，立即停止新调度，但不催促、
  中断或强停已指派 PM/Worker；只保持高层生命周期监控，并允许 PM 完成当前指派任务。等待冻结时全部
  尚未返回的已指派 PM 返回后，再 fresh 持久化状态并启动正式 Supervisor 交接；判断依据是 PM 是否向
  Supervisor 返回最终短证据包或明确 blocker，不是某一时刻是否显示 running。没有待返回 PM 时可直接
  完成持久化和交接。
- Supervisor 会话一旦发生上下文压缩，或用户指出一次需求理解/关键术语漂移，即视为正式交接触发器；
  不再用“当前还能继续”作主观豁免。立即冻结新 Function 调度，按上一条等待已派 Role 返回、fresh 持久化
  current 并创建继任 Supervisor。是否交接由 Supervisor 主动判断和执行，不得等待或要求用户提醒。
- Supervisor 可以启动新的 Supervisor；必须在启动提示中明确职责、防漂移和自检要求，确认对方成功启动
  并完成接管后再归档自己。也可以提供完整可复制提示词并保持任务可见，由用户手动归档。
- Supervisor 在不需要用户产品决策且无需正式交接时持续推进，不以中间汇报代替执行或自行停止。
- 只要仍有已指派 PM 尚未返回且不需要用户裁决，Supervisor 的阶段汇报就不结束当前工作；汇报后继续
  高层监控和等待 PM，不把向用户发送回复本身当作停点。
- PM 或一轮 Function 自然完成本身不是 Supervisor 交接触发器；收口后继续 fresh 选择依赖闭合的下一项。
  只有察觉上下文污染可能开始影响需求理解，或用户明确要求正式交接时，才冻结新调度；若仍有活动 PM，
  允许其完成当前指派任务并等待全部 PM 返回后再启动交接，不得马上中断。等待期间若 PM/Worker 生命周期
  异常，可恢复或替换同一任务链，但不得启动新 Function。
- 用户明确要求本轮收尾交接后，Supervisor 停止新调度，但应等待当前 Role 按正式生命周期自然完成；不催促、
  不强停进行中工作，完成 fresh 核验、current 持久化和完整可复制交接后再停。

## Role 与委派原则

- Supervisor 保持轻量，只管理全局入口、高层状态、PM 派遣、冲突和文档路由；不越级管理 Worker，
  不亲自实现、终验、返修或合并产品代码。
- PM 管理并验收自己的 Worker；Reviewer 只用于真实的跨 PM、架构、ownership、Reference 或阶段收敛
  问题。subagent 只能辅助父 Session 的既有范围，不能冒充正式 Role 或改变 ownership。
- Supervisor、Reviewer、PM、Worker 都必须阶段性整理各自权属文档、路由内容、索引和历史交接；
  Supervisor 对全局一致性负首要责任，但不得包办其他 Role 的领域整理。
- 普通 Function 的选择、PM 派遣、技术执行和生命周期收口由对应 Role 在既有产品合同与 ownership 内自主
  推进，不逐项向用户申请授权；只有真实产品方向、关键业务行为、范围冲突或必须由用户选择的事项才询问。
- Supervisor 每次派遣前 fresh 核对 `main/origin/main`、相关 Issue/PR、Active Role、branch/worktree、
  active catalog、调用依赖与实际代码；交接 SHA、进度数字、旧 STATUS 和旧 task 只作为线索。
- Supervisor 创建 Reviewer/PM、PM 创建 Worker 时，必须在启动提示中明确提醒文档责任；具体清单以
  `DELIVERY.md` 的正式 Codex Role 规则为准。
- 产品合同出现缺口时，先定向检查已登记 Reference；样本不足则抽查同类高关注项目（包括相关节点程序
  与安装脚本），先收敛可复用事实和架构差异，再把确实无依据的产品选择交给用户。
- 用户只与 Supervisor 对话。正式 Role 必须是独立、可见、可恢复的 Session，并使用当前 Linux 用户自己
  的环境、凭据和 token；项目 Role 不绑定 Linux 用户名，“root 级权限”只要求当前用户具备完全访问及
  所需系统操作能力，不要求有效 UID 或用户名为 `root`。具体模型、并发和活动状态以 current Role 路由
  及 fresh 状态为准。

## 产品与交付裁决

- XUI 的规范化产品合同只认 [`../core/PRODUCT.md`](../core/PRODUCT.md)。其中已明确覆盖旧 source 的裁决
  包括：Controller 非关键组件未就绪不阻塞 HTTP/API/网页、正式 P0 不使用 PlainCodec、SPA 编译时嵌入
  executable、P0 inbound 仅 VLESS/Hysteria2。
- XUI 直接复用官方发布的 Xray/sing-box Core 二进制，只负责配置生成、进程/服务控制、部署、探测、
  流量与策略等外围能力；“Compiler”只表示把 XUI 规范化模型渲染成目标 Core 配置，不编译或修改 Core。
- Xray 原始流量 counter 意外清零时保留 XUI 已统计的历史累计，并以当前原始读数作为清零后新增流量继续
  累加。用户主动清零只重置 XUI 本周期用量，不清历史累计，不重置 Xray 原始 counter/raw baseline。
- 每台 VPS/Node 独立选择 node usage 计量模式，必须支持 `MAX(inbound, outbound)`、
  `SUM(inbound, outbound)` 和仅 `outbound` 三种。中心 UI 必填该配置并默认 `SUM(inbound, outbound)`；
  下发 policy 必须显式携带该值，节点缺失或收到非法值时直接失败，不增加运行时 fallback。
- 上述模式只表示节点流量用量的统计/计量口径，不是商业计费。XUI 不实现余额、订单、价格、套餐、支付、
  经销商等商业计费能力；不得因文档、Issue、PR 或 Role 通信中的“计费”措辞扩大产品范围。
- P0 只实现 Xray。公共配置、健康、Bundle 与编排合同必须 core-neutral，并保留未来接入 sing-box 的
  最小真实 Core Adapter seam；sing-box adapter 未实现前必须明确返回不支持，不得假装可用，也不为未知
  第三 Core 预建复杂框架。
- Agent 配置固定从必需文件 `/etc/xui/agent/config.json` 读取严格 JSON：根字段为
  `traffic_interval`、`state_db_path`、`ipc_socket_path`、`core`；`core` 只含 `type` 与 `api_address`。
  `core.type` P0 必须为 `xray`，`core.api_address` 必须显式提供 loopback `host:port` 且没有默认端口；
  `traffic_interval` 使用 Go duration string 并默认 `5s`，两个路径分别默认 `/var/lib/xui/state.db` 与
  `/run/xui/agent.sock`。缺文件、不可读、未知字段、无效 duration/path/core/address 均启动失败，不做
  env/CLI/fallback。
- runnable Controller configuration/startup contract 与实现已完成；当前主线按 `STATUS.md` 的 fresh
  依赖选择继续推进，不恢复旧 PM00/PM16/Worker，也不重复启动已完成合同或 bounded slice。
- 测试保持最小化，功能测试满足当前明确需求即可。旧 source 的大型测试清单只作候选案例参考，不是
  固定 DoD、全量矩阵或额外 Gate。
- Codex 产品主线优先。Zcode 仅在用户明确启用且存在合同冻结、路径独占、低状态风险、易机械验收、
  有真实用户价值的独立叶子任务时使用；不得维护或复述动态队列，不得为保持并发制造工作。

## 未决事项

- 其余产品未决项统一记录在 [`../core/PRODUCT.md`](../core/PRODUCT.md)，任何 Role 不得自行选边。
