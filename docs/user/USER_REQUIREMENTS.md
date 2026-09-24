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

- 量化进度必须说明分母、证据和局限，区分实现覆盖与产品主链完成；具体快照放在 STATUS 指向的报告。
- 正式接管须先完整理解相关 current 与最近持久记录，再核对真实 Role/Git/GitHub/代码。使用当前用户自身环境和认证，不覆盖他人未提交成果及仍明确指定保留的 worktree/ref/证据包；不从旧快照恢复已结束任务。当前共享 main 应在任务收口后与远端同步，不冻结在历史SHA。用户已授权本次将旧本地文档备份后覆盖同步；后续正常更新按 DELIVERY/GITHUB 执行。
- 所有会话从 `docs/README.md` 进入，按 Role 路由读取 current 文档；历史只在追溯裁决、解决冲突或恢复
  残留时按索引精确读取，不得让旧文档中的“当前”覆盖 fresh 事实。
- 修改文档前先理解完整相关内容及引用关系。current 文档按相关性清理：直接删除无效、过时、错误和冗余内容，不以直接追加或仅加标注代替整理；只保留仍有用的用户裁决、产品合同、架构边界、接口、真实阻塞、验证证据及必要来源。用户原文单独保全，不把旧角色指令和失效状态快照堆入历史。
- 阅读或审查按实际范围报告证据；目录扫描、ID计数与抽样不算全文审核。分批处理时保留已读范围和下一步，不假称完成全局审查。
- current 摘要可以压缩，但用户原始表达必须在对话/历史层无损保留并可通过索引定位，不得用摘要替换
  或删除原文。
- `/work` 是多项目父目录，每个项目只使用自己的目录，不在父目录散放项目资料。XUI资料统一归入 `/work/xui/`；项目文档统一放在其 `docs/`，仓库根目录只保留代码、工具、配置和非文档资源。用户指定下一轮核实后移动/合并 `/work` 下 XUI 相关散落目录，不触碰其他项目或已有保全资源；Git工作树先核状态、归属及引用，不把整理授权扩大成删除业务成果。用户补充明确 ZSB-R06 同样归位；目录限制也适用于项目专用工具、下载包和缓存，不只按目录名识别。移动前须查原任务、当前用途与保留必要性，评估引用和运行影响，并同步完成修复及验证，不能只搬目录。
- 涉及相关文档内容的每个在工作 Role/分支必须及时看到并取得文档更新，不能等整项任务结束才告知。按 DELIVERY/GITHUB 通过既有Git和Role通信及时发布、通知、fetch/read/集成并回执版本；不得声称独立分支会自动实时同步。
- 对用户用直白语言说明结果、缺口与下一步，证据放链接，避免只堆Function编号、缩写和哈希。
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
- Supervisor 交接一律自动完成，只有用户明确说“手动交接”时才采用手动方式，不自行让用户复制提示词或再确认。自动交接仍须等待已派PM自然返回、持久化真实状态，再创建新Supervisor；启动提示明确职责、防漂移和自检要求。新任务实际启动后旧Supervisor停止自己的对话，继任者fresh接管并确认旧任务自然完成、无活动工作后归档旧任务。用户明确要求手动时，才提供完整可复制提示词并保持任务可见。
- 无需用户裁决或正式交接时持续推进；接管确认、进度汇报和普通PM/Function收口均不是停点。已派PM未最终返回时继续高层监控，收口后fresh选择依赖闭合的下一项。用户明确要求收尾交接时停止新调度，等待已派Role自然完成，核验并持久化状态和完整提示后再交接。

## Role 与委派原则

- 2026-09-24 用户优先要求统一所有当前文档/规则：Supervisor使用`gpt-6-astra` / `high`，Worker使用`gpt-6-sol` / `high`，Reviewer、PM及其余Codex辅助角色使用`gpt-6-sol` / `max`；`HIGN`更正为`high`。新矩阵替代旧默认和Luna→Terra切换规则；先完成此项再继续主线，唯一模型矩阵见`DELIVERY.md`。原文见[本轮接管记录](../archive/2026-09-24_USER_ROLE_MODELS_TAKEOVER.md)。
- Supervisor 保持轻量，只管理全局入口、高层状态、PM 派遣、冲突和文档路由；不越级管理 Worker，
  不亲自实现、终验、返修或合并产品代码。
- PM 管理并验收自己的 Worker；Reviewer 只用于真实的跨 PM、架构、ownership、Reference 或阶段收敛
  问题。subagent 只能辅助父 Session 的既有范围，不能冒充正式 Role 或改变 ownership。
- 2026-09-24 用户接受已验证的独立会话/工作树方式，要求正式替代旧工作方式并同步所有相关文档和规则，先读维护/同步规矩再修改。创建者预先分配工作树，通过现有 App Server 创建、通信、读取、续跑和收口正式会话；不依赖桌面创建工具或自动弹窗。唯一操作说明见 [CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)，Role/模型/并发仍只认 DELIVERY。文档发布、各在途分支取得与回执仍按 GITHUB，用户原文见 archive 同日专题。
- 根据实际需求创建正式 Session，无需逐次批准；新建失败或响应不明时立即停止创建，不重复新建或另建替代任务，只读核对原请求结果。排队回执仍须核验真实 threadId；收到 threadId 后处理原 Session，不重派。
- 文档维护是各Role主动履行的职责，不等待用户重复提醒。Supervisor、Reviewer、PM、Worker 都必须阶段性整理各自权属文档、路由内容、索引和历史交接；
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

- 已批准并交付的删除范围：Bundle Slot字段、暂存/切换阶段、N08-F02的A/B校验及直接消费者；N03-F07/F08、N07-F01、N02-F10、N10-F03的旧A/B状态与查询、slot.list兼容。迁移保留唯一active元数据但不伪造运行成功。上述范围不重问、不重做；历史migration、其他state/计数/raw baseline、物理配置/二进制和失败恢复能力继续保留，范围外业务删除仍须确认。具体迁移依据见[Review](../core/REVIEW_2026-09-13_RUNNING_STATE.md)，两次批准原文由[archive索引](../archive/README.md)定位。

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
- Codex 产品主线优先，Zcode 的公开异步接口已启用。PM 在每次自然调度/Function 收口顺手判断相关 Reserve，合格即冻结发布，未触发或不可投递则返回短原因；Supervisor 同轮核对并汇报，不专门找活、不逐项要求用户再启用。准入、禁止任务与状态机唯一以 [ZCODE_COLLABORATION](../core/ZCODE_COLLABORATION.md) 为准；接口启用不等于外部执行端运行，不把队列空当作停主线的理由。 对用户提供固定 Zcode 启动提示时，直接引用该协议的“启动独立 Zcode 执行端”，不维护另一版提示词。
- Zcode 返回发现与验收安排由 Supervisor 主动负责，不等待用户逐次提醒。持续履职时，等待 PM 的正常高层监控轮次也检查公开返回队列；正式交接必须带上待验收项、固定 head 与 owning PM。不得把自然检查描述为已建立实时通知或后台唤醒。

## 当前接管与文档维护

- 2026-09-24 用户因模型与工作方式更换指定新 Supervisor，要求重新仔细阅读文档、明确职责并开始工作。本任按最新 DELIVERY/CODEX_ROLE_WORKFLOW 与 fresh 事实接续；前一工作方式文档任务的“只交付文档”不作为本任停令。原文与实际读取边界见[接管记录](../archive/2026-09-24_USER_SUPERVISOR_WORKFLOW_TAKEOVER.md)。

- 2026-09-24 用户指定新正式Supervisor接管，完整读取前轮入账接续记录及手动继任提示，fresh核对#1397最终包、Git/GitHub与Role，确认前任自然完成且无活动工作后归档。共享`/work/xui`永不回收；不重做已交付能力，不把上一轮手动收尾当成本轮停令。优先统一模型规则后继续最小主线；[完整原文](../archive/2026-09-24_USER_ROLE_MODELS_TAKEOVER.md)。

- 2026-09-21 目录归位及入账仓库交付后自动继任，fresh接管并持续最小主线，不重复已完成目录整理或恢复旧Role。目录来源/保留/影响修复见[目录记录](../archive/2026-09-21_USER_DIRECTORY_TAKEOVER.md)，本任完整委派与自然接管见[入账接续记录](../archive/2026-09-21_USER_LEDGER_CONTINUATION.md)。文档即时取得和项目目录边界继续有效，前轮交接不是继任停令。

- 2026-09-20 用户在额度中断后要求“额度问题中断, 请继续(原班人马)”。沿原 Supervisor/PM/Reviewer/Worker 及原 Issue/branch/PR 恢复，已交付能力不重做、不创建替代 Role；原文和 fresh 终态见[本次接管记录](../archive/2026-09-20_USER_CORE_TELEMETRY_TAKEOVER.md#额度中断后的原班恢复)。

- 2026-09-18 用户指定新的 Supervisor，要求先仔细阅读文档、弄清当前状态并开始工作；接管完成后回复“开始吧”，明确恢复产品开发主线；[原文](../archive/2026-09-18_USER_SUPERVISOR_TAKEOVER.md)。按现行职责和真实依赖自主安排 PM 推进，不重复已交付能力或恢复已结束的文档专项；旧轮仅文档与临时串行限制不延伸为本轮禁令。
- 用户关注组织架构、项目框架、Role职责、用户要求和文档规则的质量；应说明实际修正、证据范围和剩余风险，不能以领域task阅读数代替治理结论。第二轮文档修复已由 [#1303 最终回执](https://github.com/wcyws/xui/issues/1303#issuecomment-5664495295)收口；该轮仅文档、临时串行及复用原任务的要求按[原文](../archive/2026-09-14_USER_DOCUMENT_REPAIR_ROUND2.md)追溯，不作为新的在途派遣。
- 文档维护继续按上方职责与事实边界执行：直接清除已失效内容，保全用户原文与有效证据；各 Role 完成自身内容修正、验证和生命周期同步，不用 PR 关闭或链接通过代替内容核实。

## 未决事项

- 其余产品未决项统一记录在 [`../core/PRODUCT.md`](../core/PRODUCT.md)，任何 Role 不得自行选边。
