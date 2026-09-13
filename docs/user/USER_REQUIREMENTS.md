# XUI 当前有效用户要求

本文件只保留稳定的当前用户裁决、工作原则和未决事项。产品行为以
[`../core/PRODUCT.md`](../core/PRODUCT.md) 为 canonical；[`../core/STATUS.md`](../core/STATUS.md) 只保存
高层阶段、阻塞、下一步和带日期的最近观察，动态 Git、GitHub、Role 与代码事实必须 fresh 查询。原始表达与历史证据按需从
[`USER_DIALOGUE.md`](USER_DIALOGUE.md) 和 [`../archive/README.md`](../archive/README.md) 定位。

## 工作原则

- 面向用户用通俗语言说明实际功能、问题和需要决定的事项，不以 Function ID、内部术语代替产品解释。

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

- 2026-09-13 编译交付后正式继任接替 `01a09948-5140-7d81-b776-dc265f309646`，fresh 接管后回报并归档前任，保全 851f 及其工作区保全包；自主继续，不恢复已结束 Role 或重复创建继任。原文见 archive 同日编译交付后继任专题。

- 2026-09-13 用户在意外停止后重申自动交接已获职责授权，要求继续完成；恢复时核对既有创建结果、完成生命周期并自动启动正式继任，不以留下手动提示代替执行。原文见 archive 同日自动交接恢复专题。

- 2026-09-13 VLESS 热移除与消费者交付后，正式新 Supervisor 接替 `01a09913-773d-70f0-be5a-dd40a7e23fc1`；按自身 assigned 工作区 fresh 接管、回报归档前任并保留 3bfa，同步 current 后持续自主推进。原派 Role 已全部最终返回；产品依赖按 fresh 合同和源码判断，不从旧 Review 恢复候选队列。原文见 archive 同日 VLESS 交付后继任专题。

- 2026-09-13 正式继任按合并交接文档和 fresh 事实接管：确认无待返回 PM 后回报并归档前任，保留其共享工作区、原始备份和 root 旧任务；同步 current 继任事实后自主继续，不等待逐函数派遣。旧 Bundle 首片与本次运行状态迁移的批准分别按下方具体范围执行，失败恢复未获删除授权。

- 2026-09-13 用户在文档收口后要求继续履行 Supervisor 职责；继续 fresh 高层核对与下一步协调，不以接管确认或前轮文档完成作为永久停点。新任务依据 current 产品合同、ownership 和实际依赖选择，不照旧恢复历史任务。用户随后纠正不得停在常规派遣：既有职责内自主创建和协调 Role，不重复索取已有授权；真实产品选择、范围冲突、业务代码删除及正式交接仍按相应规则处理。

- 2026-09-13 用户要求以当前 capi 身份接替因 token 中断的 root Supervisor，承接同一文档任务与 Issue #1167；使用当前用户自身环境与认证，保全已有文档及前任任务，不因接替扩大到产品开发。

- 2026-09-12 正式继任 Supervisor 先保全 `/work/xui` 既有未提交文档，收敛已决冲突并完成 commit/PR/merge 生命周期；禁止 reset/clean/checkout/merge/rebase 覆盖共享工作树，不恢复旧规划、Role 或 Zcode。fresh 接管确认后归档前任并保留其 worktree；文档安全收口前不启动产品开发。

- 2026-09-12 用户明确本任务专门负责全面文档处理：不止 spec，还须覆盖 Supervisor/Reviewer/PM/Worker 职责、启动与交接、PM/Worker文档义务、函数调用目录、路由/索引/历史。使用辅助 agent 分批全文审核，记录实际覆盖，一次同步已明确的相关修订；目录扫描或局部合同全读不能声称全局文档已审核。

- 所有会话从 `docs/README.md` 进入，按 Role 路由读取 current 文档；历史只在追溯裁决、解决冲突或恢复
  残留时按索引精确读取，不得让旧文档中的“当前”覆盖 fresh 事实。
- current 文档按相关性清理：直接删除无效、过时、错误和冗余内容，不仅标记后保留；只保留仍有用的用户裁决、产品合同、架构边界、接口、真实阻塞、验证证据及必要来源。用户原文单独保全，不把旧角色指令和失效状态快照堆入历史。
- current 摘要可以压缩，但用户原始表达必须在对话/历史层无损保留并可通过索引定位，不得用摘要替换
  或删除原文。
- 项目文档统一放在 `docs/`；仓库根目录只保留代码、工具、配置和非文档资源。
- `docs/source/` 只保留尚有用的产品字段/参考细节，不保留过时Role、启动、PM分组、测试Gate或重复函数目录。当前合同以本文件、`PRODUCT.md`、Role路由与active catalog为准；有用内容迁入current后删除被替代内容。
- 任一 Role 发现文档缺失、冲突、歧义或与 fresh 代码/Git/GitHub/Role 不一致时，不得补造产品含义；
  应沿 Role 链上报；普通实现缺口先按“参考项目与提问顺序”处理，仍需用户取舍的具体冲突、影响和待裁决项再反馈用户。
- Supervisor 主动监控上下文污染和职责漂移，不等待用户提醒；尤其在与 Reviewer/PM 多轮通信后，自检
  是否仍在 Supervisor 边界内、是否误把局部结论当成全局指令、是否扩大范围，发现偏离时按 Role 路由、
  current 文档和 fresh 事实纠正。察觉上下文污染可能开始影响需求理解时，立即停止新调度，但不催促、
  中断或强停已指派 PM/Worker；只保持高层生命周期监控，并允许 PM 完成当前指派任务。等待冻结时全部
  尚未返回的已指派 PM 返回后，再 fresh 持久化状态并启动正式 Supervisor 交接；判断依据是 PM 是否向
  Supervisor 返回最终短证据包或明确 blocker，不是某一时刻是否显示 running。没有待返回 PM 时可直接
  完成持久化和交接。
- Supervisor 可以启动新的 Supervisor；必须在启动提示中明确职责、防漂移和自检要求。新 Supervisor 创建后，
  旧 Supervisor 停止自己的对话；新 Supervisor 完成 fresh 接管并确认后归档旧 Supervisor。也可以提供完整
  可复制提示词并保持任务可见，由用户手动归档。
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

- 2026-09-12 用户升级默认模型：Supervisor、Reviewer、PM 使用 `gpt-6-astra` / `medium`；Worker
  保持 `gpt-5.6-luna` / `max`，其余 Role 规则不变。唯一模型矩阵仍在 `DELIVERY.md`。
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
- 实现细节与参考项目的处理顺序统一见下方“参考项目与提问顺序”；不得因合同未列出具体实现就直接把普通技术选择交给用户。
- 用户只与 Supervisor 对话。正式 Role 必须是独立、可见、可恢复的 Session，并使用当前 Linux 用户自己
  的环境、凭据和 token；项目 Role 不绑定 Linux 用户名，“root 级权限”只要求当前用户具备完全访问及
  所需系统操作能力，不要求有效 UID 或用户名为 `root`。具体模型、并发和活动状态以 current Role 路由
  及 fresh 状态为准。

## 参考项目与提问顺序

1. 遇到实现细节，先实际阅读适用参考项目的源码、模板与调用流程。优先已登记 Reference；样本不足时定向查同类项目，不把“本地没缓存”当成“没有参考”，不只读 README 或凭印象。
2. 结合 XUI 的目标、架构和已明确产品要求择优采用，普通技术选择自主执行。参考实现不同不自动成为产品冲突：已有裁决足以取舍时按裁决落实，不再询问。保留实际 commit、文件、采用/不采用的原因；不因参考项目功能多就扩大本任务。
3. 参考方案与本项目要求存在尚需用户取舍的冲突、没有适用参考，或查阅后仍无法决定时，再向用户说明已查证据、不确定点与具体选择。不得跳过前两步，先用“合同没写细”要求用户设计实现。

上述顺序适用于 Supervisor 与所有下级 Role，问题仍沿 Worker → PM → Supervisor 或 Reviewer → Supervisor 上报；不授权补造关键业务行为、改变 ownership 或越过业务代码删除确认。Supervisor 接到细节问题先核对参考调查与已有裁决是否足以解决，不机械转问用户。

## 产品与交付裁决

- 2026-09-13 用户批准高级 raw patch 不直接增删用户或修改用户认证信息；中心模型管理用户与稳定身份对应，patch 仍允许连接、加密、路由等高级参数。模板/生成/覆盖实现按上方“参考项目与提问顺序”处理。精确语义见 PRODUCT，批准原文见 archive 同日专题。

- 2026-09-13 用户已批准单运行状态迁移组（N03-F07/F08、N07-F01、N02-F10、N10-F03）：替换旧 A/B Go/IPC/PM09 读取，取消 slot.list 兼容；以前向事务保留唯一 active 元数据为未核实来源并删除旧槽表/非 active 元数据。保留历史 migration、其他 state/计数/raw baseline、配置/二进制和失败恢复能力，不停服务；不得从旧记录伪造运行成功。精确范围见[Review](../core/REVIEW_2026-09-13_RUNNING_STATE.md)，已批准范围不重问。

- 2026-09-13 用户明确同意首片删除旧 Bundle Slot 字段、暂存/切换阶段及 N08-F02 的 A/B 专属校验，同步直接消费者，不保留旧 Bundle 协议兼容层。范围为 PM07 `BUNDLE-CONTRACT + N08-F02` 最小合同组（Issue #1171）；旧状态库、slot.list 和失败恢复保留。该明确范围不重复询问，范围外业务删除仍按既有规则处理。

- XUI 的规范化产品合同只认 [`../core/PRODUCT.md`](../core/PRODUCT.md)。其中已明确覆盖旧 source 的裁决
  包括：Controller 非关键组件未就绪不阻塞 HTTP/API/网页、正式 P0 不使用 PlainCodec、SPA 编译时嵌入
  executable、P0 inbound 仅 VLESS/Hysteria2。
- XUI 直接复用官方发布的 Xray/sing-box Core 二进制，只负责配置生成、进程/服务控制、部署、探测、
  流量与策略等外围能力；“Compiler”只表示把 XUI 规范化模型渲染成目标 Core 配置，不编译或修改 Core。
- Xray 原始流量 counter 意外清零时保留 XUI 已统计的历史累计，并以当前原始读数作为清零后新增流量继续
  累加。用户主动清零只重置 XUI 本周期用量，不清历史累计，不重置 Xray 原始 counter/raw baseline。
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

## 本轮文档审查（2026-09-12）

- 用户已接受中心离线继续节点服务，执行节点本地限制及最近已下发的用户限制；恢复连接后补齐用量、汇总跨节点用户额度并同步限制，接受统计延迟或离线期间可能超额，不要求全局实时硬限制。

- 最新产品方向：配置在中心 UI 管理并由中心持久化保存，节点只有一套正在运行的配置，中心 Push 决定节点生效；节点额度独立，耗尽后该节点全部用户停用；用户额度跨节点累计。
- 必须实际读取参考项目，点名 1Panel、Xboard；用户不清楚的普通细节可根据参考选择最便于管理的方向。
- 必须分部分仔细读完产品、框架与函数文档并审查最终用户流程，不能把目录扫描或抽样当全读；逐批记录已读范围、发现和下一批，上下文过长时换新对话继续。
- 本轮只做文档工作：修改 Role 默认模型，并系统性审查产品 spec、函数合同与调用关系、整体框架。
- 审查可以按独立范围交给辅助 agent 或分对话继续，保留范围、证据、已完成项和下一步，避免上下文污染或漂移。
- 不清晰之处先查参考项目；参考仍不能确定的关键业务行为再询问用户，不以审查代替用户裁决。

## 未决事项

- 其余产品未决项统一记录在 [`../core/PRODUCT.md`](../core/PRODUCT.md)，任何 Role 不得自行选边。
