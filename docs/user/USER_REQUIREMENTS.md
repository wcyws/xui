# XUI 当前有效用户要求（主题压缩）

本文件是不丢失当前含义的主题压缩要求，供路由按需读取；它不是原始对话日志。已完成、被替代、失效或
仅用于审计的原始对话与快照不留在默认阅读链，按需从
[`../archive/README.md`](../archive/README.md) 定位。历史原文不得删除或压缩丢失。

## 文档、路由与防漂移

- 所有会话从 `docs/README.md` 进入，必须读取本摘要、`USER_DIALOGUE.md` 原始对话索引和
  `docs/archive/README.md` 历史索引，再沿角色路由读取当前任务文件；索引内容按需展开，禁止递归通读。
- 文档不是只追加不整理的日志。所有 Role 按当前工作相关性持续整理自己权属文档：当前直接相关、近期
  仍会消费的要求、事实、阻塞、依赖证据和下一步留在 current；与当前工作关联弱/无关联、已被替代或
  短期不会再消费的内容主动无损迁入 `docs/archive/`，并登记对象、关键词和何时按需读取。
- 历史只在追溯具体裁决、旧 commit/Issue/PR、恢复残留或解决事实冲突时按需读取；不得作为默认 intake，
  不得让旧标题中的“当前”覆盖 live 事实。
- 允许分层、去重和压缩当前文档，但不得丢失用户要求、产品事实、架构裁决、职责边界、Function/接口、
  验证证据、Git/GitHub 状态、阻塞、技术债或交接。完整历史原文必须可定位。
- 归档不是每轮机械动作，也不要求反复通读再分离；只有相关性下降时增量迁移。以后工作再次相关时，
  通过索引精确恢复对应历史，不得遗失或重新猜测。
- Supervisor 必须轻量，只维护全局入口、短摘要、真实高层状态、PM 派遣/冲突和 archive 路由一致性；
  Reviewer 整理本次全局判断；
  PM 整理领域 README/PLAN/Worker 记录；Worker 整理任务 note、实现证据与交接。不得只记录、不优化。
- Supervisor 历史上下文开始影响理解时，立即停止新调度，先持久化当前要求、Git/GitHub、活动 Role、
  阻塞和下一步，再向用户提供完整新 Supervisor 提示词并结束当前 Session。Supervisor 禁止直接归档
  自己；必须保持当前任务可见，由用户拿到提示词后手动归档。
- 用户要求文档工作优先：此前已表达的要求必须先进入 current 摘要、原始表达索引、全局状态和所有 Role
  的必读路由，再启动新的产品 PM/Worker/Zcode 工作。文档链未闭环时不得用实现进度绕过。
- 任一 Role 发现文档缺失、冲突、歧义或与 fresh 代码/Git/GitHub/Role 不一致时，不得自行补造产品含义；
  先沿 Role 链上报 Supervisor，由 Supervisor 把具体问题、影响和需要的裁决直接反馈给用户。

## 当前连续偏移纠正

连续偏移根因是默认文档混入多组旧“当前”快照和过多历史细节，导致阶段汇报误收尾、漏消费 PM 返回、
两次漏交完整 Supervisor 移交提示词，并把即时空 Zcode 队列过度推断为停用 Zcode。永久纠正：

- 每轮只用用户最新要求、当前文档顶部和 fresh Git/GitHub/Role 建立执行基线；
- 阶段汇报明确工作仍在继续，不冒充最终收尾；
- PM 返回后立即监督公开交付、Issue/PR、main、branch/worktree 和文档生命周期闭环；
- 决定移交时先把完整可复制 prompt 交给用户，再归档自己；
- `zcode-ready=0` 只表示当前没有合格任务，不表示 Zcode 模式失效。

## Role、Session 与委派

- Supervisor/Reviewer/PM 使用 `gpt-5.6-sol / medium`；Worker 使用 `gpt-5.6-luna / max`。
- Supervisor 由用户创建；Supervisor 创建正式 Reviewer/PM；PM 创建正式 Worker。正式 Role 必须是独立
  可见、可恢复的 Codex Session，并使用当前 Linux 用户自己的 HOME、CODEX_HOME、配置、凭据和 token。
- 活动正式 Session 总数最多 5：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`；Reviewer 计入总数。
- 用户只与 Supervisor 对话。Supervisor 管 Reviewer/PM 生命周期，不直接联系、检查、重启、替换或验收
  Worker；PM 管理并验收自己的 Worker。Supervisor 不亲自实现、终验、返修或合并产品代码。
- Supervisor 不通读原始对话、历史、PM 实现细节或 Zcode Builder/Checker材料；它先读短摘要/状态，
  把领域工作交 PM，只在具体冲突或决策需要时按索引读取最小历史证据。
- 合适的有界工作可委派给 PM 或 subagent，以隔离 Supervisor 主对话。subagent 不是正式 Role，只能辅助
  父 Session 已有范围，不能冒充 Role、改变 ownership、绕过 Session/并发限制或替代持久交接。
- Zcode 由 Supervisor 指派 owning/integrating PM 管理，按“特殊的大 Worker”进入现有控制链。PM 负责
  frozen package、branch/PR、执行返回、验收/返修和文档整理；Supervisor 只管理 PM、冲突和高层状态，
  接收短证据包，不直接加载 Zcode 实现与检查细节。
- Reviewer 只在真实跨 PM、架构、ownership、Reference 或阶段收敛问题出现时创建，不是永久 gate。

## 产品与实现原则

- XUI 是局域网/NAS/Docker 中心 Controller，管理少量 Debian 12/13 Xray Node；Node 通过 UDS 使用
  `xnode-agent`/`xnode`，不提供公网 Controller API，也不主动回连。
- Node 在 Controller 离线时仍须保持 Xray、计量、配额/到期 enforcement、Client 启停、证书续签、
  reload/recovery 和 Slot 状态。P0 Inbound 只实现 VLESS 与 Hysteria2。
- Remnawave 是中心化多节点管理的全项目参考；Xray-core 是协议与运行语义最高事实源。Reference 只按
  具体问题读取并记录 commit/文件/采用与拒绝，不一次性拉取或通读。
- 功能完整、鲁棒和快速上线优先。采用最短主业务链、最小修改和最少清晰代码；主流程与支线分离。
- 禁止无需求抽象、配置、扩展机制、过度防御、无限重试、多层异常捕获、理论输入校验和低概率复杂兜底。
- 测试只保留证明当前功能的最小集合；安全只保留凭据不泄露、错误输入不破坏核心状态、危险操作目标
  明确且可恢复的最低功能边界，不做安全/攻击防御/合规/审计/覆盖率专项。
- 所有 Role 在各自 Linux 开发容器以 root 完全访问工作，可自行修复环境；普通权限/依赖问题不是 blocker。
- 完成必须证明调用关系、修改链路和数据流闭环，逻辑自洽且主流程未被破坏；不得制造 fake/no-op
  provider、schema、policy 或完成声明。
- 用户已裁决 Controller 启动策略：后台 HTTP/API 和网页必须可以先启动；polling/telemetry 未实现或暂时
  不可用时不得阻塞 Controller 启动。界面/接口应如实表示节点状态功能尚不可用，不得伪造状态。
- Controller 的 HTTP 与 HTTPS 必须可独立启用：允许只开 HTTP、只开 HTTPS 或两者同时开启，但至少启用
  一个；默认启用 HTTP、禁用 HTTPS，HTTP 默认端口 `80`，HTTPS 默认端口 `443`。
- `SecretCodec` 加密密钥必须能跨容器 rebuild 迁移，支持从持久化文件和/或环境变量提供同一密钥；密钥
  缺失或无效时必须启动失败，不得静默生成或替换，否则既有密文会不可读。文件名、环境变量名、优先级、
  编码、长度与校验规则尚未形成 canonical contract，任何实现不得自行发明。
- 生产 SPA 必须在编译时嵌入 Controller executable；运行时不得依赖单独部署的 `web/dist` 目录。
- HTTPS 证书与私钥的输入来源仍未裁决；在明确 production certificate/key contract 前，不得实现 HTTPS
  启动，不得生成、信任或以测试/fake 证书冒充生产输入。

## Codex 与 Zcode 当前边界

- Codex 产品主线绝对优先，Supervisor 必须持续派遣合同充分、能形成真实用户价值的 Codex
  Reviewer/PM/Worker 链，不得因文档整理或 Zcode 管理长期暂停产品选择。Codex 不暂停、不等待 Zcode。
  Zcode 与 Codex 只通过 Git/GitHub、canonical 协议、
  frozen Issue 和状态交接，互相看不到对方对话或运行状态。
- Zcode 以合同冻结、路径独占、低状态风险、易机械验收且有真实用户价值的 P 类产品任务为主，C/E/M
  仅作有消费价值的补充；队列可空，禁止 busywork。
- Zcode 最适合与 Codex 主线并发执行不阻塞主链的独立叶子任务；每次新的 canonical contract/provider/
  format 合入后，由 owning PM重新检查是否解锁这类任务。当前没有满足条件的叶子时保持为空，不把
  缺合同、缺消费者或仅为“保持并发”的工作强行发布。
- schema/migration、composition root、shared contract、跨 PM 裁决、凭据、危险删除/恢复、复杂事务/
  并发/生命周期、polling、Slot apply、traffic/quota enforcement 和需要猜产品语义的任务不得交给 Zcode。
- Codex 可用一条有独立产品价值的 provider/shared-contract 前序链解锁多个 Zcode 叶子，但前序必须由
  owning PM 合入 canonical main；Zcode 不等待未合并分支。准备接近实现成本或需多轮改合同则留给 PM。
- Zcode 候选整理和机械证据可交有界 subagent；正式产品合同、Role 派遣、冲突和 Git 生命周期仍由
  Supervisor 指定的 owning/integrating PM 按职责处理。完整协议与固定 prompt 只认
  [`../core/ZCODE_COLLABORATION.md`](../core/ZCODE_COLLABORATION.md)。

## 当前接手事实

- 当前唯一 active Supervisor task 是 `01a01ee3-422e-77f3-8151-6acd97a104d8`。用户要求先完成全部文档
  同步，因此在文档链闭环前不创建 PM/Worker，也不制造或等待 Zcode 工作。
- 本轮 fresh Git、Role、环境和 Zcode 接口事实见 [`../core/STATUS.md`](../core/STATUS.md)。
- 历史分层前的完整用户对话原文保存在
  [`../archive/2026-08-20_USER_DIALOGUE_FULL_PRE_HISTORY_SPLIT.md`](../archive/2026-08-20_USER_DIALOGUE_FULL_PRE_HISTORY_SPLIT.md)。
