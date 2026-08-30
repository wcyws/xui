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
- Supervisor 必须主动判断并执行换届，不得等待用户提醒；触发条件、冻结、持久化、继任确认和旧任务归档
  只由 [`Supervisor route`](../routes/SUPERVISOR.md) 定义，本文件不复制交接流程。
- Supervisor 在不需要用户产品决策且无需正式交接时持续推进；接管确认、阶段汇报和单 Function 收口都不是
  停点，不以中间汇报代替执行或等待用户再次发送“继续”。
- 只要仍有已指派 PM 尚未返回且不需要用户裁决，Supervisor 的阶段汇报就不结束当前工作；汇报后继续
  高层监控和等待 PM，不把向用户发送回复本身当作停点。
- 新 Supervisor 完成接管确认后必须立即按 current 自动继续主链；接管成功、单个 PM/Function 收口或
  阶段汇报都不是等待用户再次发送“继续”的停点。只有重大产品裁决、真实故障/blocker 或按 route
  触发的正式换届允许暂停新增推进。
- 当前例外：用户明确要求 C16-F07 本轮自然收口后暂停；在用户恢复前不创建新的 Reviewer、PM 或 Worker。

## Role 与委派原则

- Supervisor 保持轻量，只管理全局入口、高层状态、PM 派遣、冲突和文档路由；不越级管理 Worker，
  不亲自实现、终验、返修或合并产品代码。
- PM 管理并验收自己的 Worker；Reviewer 只用于真实的跨 PM、架构、ownership、Reference 或阶段收敛
  问题。subagent 只能辅助父 Session 的既有范围，不能冒充正式 Role 或改变 ownership。
- Supervisor、Reviewer、PM、Worker 都必须阶段性整理各自权属文档、路由内容、索引和历史交接；
  Supervisor 对全局一致性负首要责任，但不得包办其他 Role 的领域整理。整理频率、有效完成标准与索引
  闭环只由 [`DELIVERY.md`](../core/DELIVERY.md#文档与完成责任) 定义，本文件不复制操作清单。
- 普通 Function 的选择、PM 派遣、技术执行和生命周期收口由对应 Role 在既有产品合同与 ownership 内自主
  推进，不逐项向用户申请授权；只有真实产品方向、关键业务行为、范围冲突或必须由用户选择的事项才询问。
- Supervisor 每次派遣前 fresh 核对 `main/origin/main`、相关 Issue/PR、Active Role、branch/worktree、
  active catalog、调用依赖与实际代码；交接 SHA、进度数字、旧 STATUS 和旧 task 只作为线索。
- Supervisor 创建 Reviewer/PM、PM 创建 Worker 时，必须在启动提示中明确提醒文档责任；具体清单以
  `DELIVERY.md` 的正式 Codex Role 规则为准。
- 产品合同出现缺口时，先定向检查已登记 Reference；样本不足则抽查同类高关注项目（包括相关节点程序
  与安装脚本），先收敛可复用事实和架构差异，再把确实无依据的产品选择交给用户。
- 在 Codex 正式 Role 链内，用户只与 Supervisor 对话；bootstrap 独立 Zcode 执行端不属于正式 Role。
  正式 Role 必须是独立、可见、可恢复的 Session，并使用当前 Linux 用户自己
  的环境、凭据和 token；项目 Role 不绑定 Linux 用户名，“root 级权限”只要求当前用户具备完全访问及
  所需系统操作能力，不要求有效 UID 或用户名为 `root`，也不得把用户所说的“root 账号/Root 账号权限”
  解释成切换 Linux `root` 用户。具体模型、并发和活动状态以 current Role 路由及 fresh 状态为准。
- “项目 Role 不绑定 Linux 用户名”只表示不同 Role/参与者不统一锁到某个账号；同一 Role/任务链的恢复、
  替换和 handoff 默认保持创建者当前 Linux 用户与项目环境。只有用户明确指定时才可跨用户迁移。token、
  credits 或 usage limit 不可用时不记为项目 blocker：保留原 Session，不归档、不创建替代 Role、不切换到
  另一 Linux 用户或 token，等待用户重置。用户随后发送“继续”即表示同一 Linux 用户下的额度已恢复；
  Supervisor 直接续跑原 Role/任务链，不再询问或额外探测额度。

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
- C14-F07 gRPC transport 使用 pinned Xray-core `v26.7.28@5ca6f4b7` 的八字段完整 typed surface：
  `serviceName`、`authority`、`multiMode`、`idle_timeout`、`health_check_timeout`、
  `permit_without_stream`、`initial_windows_size`、`user_agent`；不得缩减为仅三字段或改用 Raw passthrough。
- 测试保持最小化，功能测试满足当前明确需求即可。旧 source 的大型测试清单只作候选案例参考，不是
  固定 DoD、全量矩阵或额外 Gate。
- Codex 产品主线绝对优先；Zcode 已启用并自然持续到用户明确关闭。PM 只在正常领域工作中顺手投递已经
  冻结、非下一步必需依赖、路径隔离、低状态风险、易机械验收且有真实用户价值的任务，发布后 Codex
  立即继续其他工作，不等待 Zcode。Supervisor 不亲自找活或准备任务，只核对价值、依赖和冲突，并在
  自然调度点主动 fresh 查询并发现返回项、交 owning/integrating PM 异步回收。准备与验收不明显轻于直接实现时由
  Codex 自己完成；单任务额外冻结不能在正常领域工作中约 10–15 分钟完成，或需要专项分析、Reviewer、
  实验时也由 Codex 完成。不得为保持并发制造工作、让 Zcode 与主线争用，或维护/复述动态队列。
- Zcode 相关指令必须形成单一权威链：PM 经唯一启动链和 PM route 必读协作协议，18 份 PM README 不复制
  通用协议；Worker 不管理 Zcode，候选只报 PM。current、历史 prompt/report、Worker lifecycle 与 mirror
  必须边界清楚，指令精简、可直接执行且不产生第二真相源。

## 未决事项

- 其余产品未决项统一记录在 [`../core/PRODUCT.md`](../core/PRODUCT.md)，任何 Role 不得自行选边。
