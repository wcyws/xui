# XUI 当前状态（历史分层前完整快照）

- 活动文档版本：v3.6 P0 架构裁决落地版
- 更新时间：2026-08-20
- 当前阶段：Wave 1 首批基础能力已合并；Wave 2 先做不依赖尚缺 Store/State core 的最小可运行切片
- GitHub：已在认证账户 `wcyws` 下创建私有仓库 `wcyws/xui`
- Git：`main` 与 `origin/main` 的 exact commit 以实时 `git rev-parse` 为准；状态更新后必须保持两者对齐并记录实际验证
- **CURRENT SUPERVISOR GATE / DOCUMENT RESET（2026-08-20，唯一当前入口）**：当前唯一 active
  Supervisor task 为 `01a01dd9-5332-7e60-9c5a-b9b6849f5552`；上一 task
  `01a01d7c-1553-7631-a5cd-a9bd865279b9` 已不在 active task 列表，无竞争 Supervisor。当前 root
  自有 `HOME=/root`、`CODEX_HOME=/root/.codex`、GitHub account `wcyws`、cwd 与权限符合，current turn
  context 为 `gpt-5.6-sol / medium`；fresh
  `git fetch --prune origin` 后 `HEAD == main == origin/main ==
  75f10bf985328e5b8d18e7846c3d32ee8a6c66d5`，`git diff --check` PASS。fetch 前后五份受保护 dirty
  canonical 文件原有 SHA-256 一致，未 reset、覆盖、提交或推送。本轮只做用户要求/文档/治理校准，
  尚未创建正式 Reviewer/PM/Worker、产品 Issue/PR 或 Zcode frozen Issue，也未进入产品实现。
- **ANTI-DRIFT / DELEGATION CORRECTION（2026-08-20，最新用户要求）**：连续偏移根因是历史上下文与
  多组旧“当前”快照抢占执行基线，继而出现阶段汇报误收尾、漏监督 PM 返回、两次漏交完整移交 prompt，
  并把即时空 Zcode 队列过度推断为停用 Zcode。当前调度只认用户最新要求、本文件顶部、唯一入口与
  fresh Git/GitHub/Role；下方旧 task/旧日期的“当前”均为审计快照。用户允许将 Zcode 候选核查、机械
  证据等有界工作委派给合适 PM 或 subagent，避免污染 Supervisor 主对话；正式 Role 仍须独立 Session，
  subagent 不能冒充 Role、绕过并发/ownership或替代持久交接。文档可分层、去重、压缩，但不得丢失
  用户要求、事实、裁决、Function/接口、证据、状态、阻塞、技术债或交接；Supervisor 仍负责三份
  canonical 同轮同步、产品方向和公开控制面，PM 继续管理 Worker。
- **CURRENT SNAPSHOT BOUNDARY**：当前动态状态到此结束。下方在 `## 历史状态记录` 之前保留的旧
  task/head/队列块同样只作按日期审计，即使旧标题仍含“当前/最新当前”也不得参与 live 调度；动态
  Zcode 数量只从 live GitHub 查询，完整协议只认 `docs/core/ZCODE_COLLABORATION.md`。
- **SUPERVISOR HANDOFF FREEZE / REPEATED DRIFT（2026-08-20，最新当前）**：当前唯一 Supervisor task
  `01a01d7c-1553-7631-a5cd-a9bd865279b9` 因阶段汇报误收尾、遗漏 PM 返回监督、两次遗漏完整交接提示词，
  并把“当前无即时 ready”过度推断为“Zcode 不应工作”，已停止新调度并主动移交。fresh
  `HEAD == main == origin/main == 75f10bf985328e5b8d18e7846c3d32ee8a6c66d5`；PR #618 MERGED
  （merge `0e16ef7bf2e35353b36c3df55fdb554b3d5ca8a0`），Issue #617 CLOSED。PM02 idle，无 Active
  Reviewer/PM/Worker。live Zcode `claimed/review/ready/codex-review=0/0/0/0`，Reserve 5，远端
  `zcode/*` refs 34。五份 dirty Supervisor canonical 文件继续保全；不创建新 Role/Issue，不提交或推送。
- **ZCODE UNLOCK-LANE CORRECTION（2026-08-20，最新用户纠正）**：即时 ready 为 0 不代表 Zcode 不应
  使用。Codex 可在最多两条无冲突正式 PM 链中，用一条持续最高价值产品主线，另一条先交付自身有真实
  产品价值且能解锁多个 Zcode 叶子的 provider/shared contract；只有前序合入 canonical main 后才冻结
  consumers，Zcode 不等待未合入 branch。下一 Supervisor 应 bounded preflight：PM01 N02 command wire/
  request-response/handler signature/registry/version contract，或 PM06 transport real fields/side/wire contract。
  当前 PM06 Raw/WS/GRPC arms为空、Hysteria缺side/auth，直接做 C14-F04/F06/F07/F08会是 no-op或猜语义；
  Codex owning PM 补全真实合同后，可批量交 Zcode 做路径独占 pure renderers。N02 shared contract由 Codex
  PM01先完成后，可再筛选安全、read-only且provider/output已存在的handler/version叶子。前序自身必须是
  真实产品切片，禁止只为填队列造活；Codex主线不等待，跨PM/架构条件真实出现才创建Reviewer。
- **DUAL-LINE SUPERVISOR FRESH GATE GREEN（2026-08-20，当前）**：上一正式 Supervisor task
  `01a01d55-0f15-7e51-aa24-fdeec47231fd` 已归档；当前唯一 Active Supervisor 是 root host task
  `01a01d7c-1553-7631-a5cd-a9bd865279b9`，cwd `/work/xui`，固定 `gpt-5.6-sol / medium`。当前
  `uid=0(root)`、`HOME=/root`、`CODEX_HOME=/root/.codex`、GitHub active account `wcyws`；runtime 为
  danger-full-access / filesystem unrestricted / sandbox disabled / approval never。fresh
  `git fetch --prune origin` 后 `HEAD == main == origin/main == a91f0e67ebe4f6ca15db67bcb779b4abf309345b`。
  五份预存 dirty canonical 文件在 fetch 前后 SHA-256 完全一致，未 reset、覆盖、提交或推送。PR #610
  仍为 MERGED（accepted `5f5d53a708ab91e80c13a06ca50aaedaf952229c`，merge
  `9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3`），Issue #609 仍 CLOSED；不得重复 N02-F01。
- **C01-F08 COMPLETE / PM02 CLOSEOUT（2026-08-20，当前）**：Supervisor 显式重新调度正式
  PM02 task `01a01d5c-7f3d-7953-bf6f-72ee4a7fff1f` 后完成 C01-F08。
  旧 Worker `01a01d60-5be9-7612-bd23-08b89b75eea5` 保持 idle且不得恢复。PM 必须先 fresh 证明
  C01-F08 freeze/唯一 Worker note materialize、当前 root 自有 GitHub auth、source base、Issue #617、
  无同名 branch/PR与零产品改动；该 recovery gate 已 GREEN并更新 PM02 README/#617/#38。全新 Worker
  `01a01d81-c973-7110-a28d-eeaeb9561da0` 已完成并由 PM 归档；PR #618 accepted head
  `9b7eec5ff4cd7f710023115eeea72e7d964f8a85`，产品 commit
  `5099bcdbdd7ab92af8afaee4ff22e24e5850c4d6`，已以 merge commit
  `0e16ef7bf2e35353b36c3df55fdb554b3d5ca8a0` 合入；Issue #617 CLOSED。PM terminal Standards/Spec
  `0/0`，merged-main focused `TestRepositoryUpdate` PASS（0.050s）。PM02 README closeout commit
  `75f10bf985328e5b8d18e7846c3d32ee8a6c66d5` 已在 main，tracking #38 更新并保持 OPEN；产品远端/本地
  branch均删除，成功 Worker worktree已回收。旧 RED ccd4 worktree含三份 dirty handoff，原样保全。
  fresh `HEAD == main == origin/main == 75f10bf`，PM02 idle，无 Active PM/Worker；C01-F08 conflict keys已
  释放。本轮未创建 Reviewer、未启动下一 Function。用户纠正 Supervisor 曾遗漏 PM 返回后的即时监督；
  后续必须立即消费 PM 短证据并监督 merge、Issue、main、branch/worktree与文档生命周期闭环。
- **ZCODE LIVE HARVEST EMPTY（2026-08-20，当前）**：fresh live
  `zcode-claimed/zcode-review/zcode-ready/codex-review=0/0/0/0`。另有 5 个 `zcode-reserve` 与 34 个
  `zcode/*` 远端 branch（含 mailbox和历史未收口分支），均不能冒充 Active/ready。Reserve
  #287/#288/#289/#291/#292 未满足 accepted Reference/DTO asset brief/compiler/formatter 解锁条件，或仅会
  生成无当前消费价值的旁证；当前其余最接近 P 候选也缺 accepted type/DTO/root chain、对应 package尚未
  存在，或落入 shared contract、transaction、traffic/quota、composition等永久禁区。C01-F08 与 Codex
  active Function/owned paths/transaction contract直接冲突且必须留在Codex。故本轮新发布Issue为0、未创建
  Reviewer；接受空队列，不制造busywork。harvest/freeze判断约4.5分钟，明显低于任一合格实现预计15–60
  分钟，未让准备成本接近实现成本。Codex主线已继续且不等待Zcode。
- **SUPERVISOR TAKEOVER GATE GREEN（2026-08-20，当前）**：新正式 Supervisor task
  `01a01d55-0f15-7e51-aa24-fdeec47231fd` 在 root host 上 active，cwd `/work/xui`；当前用户 `root`，
  `HOME=/root`、`CODEX_HOME=/root/.codex`，GitHub active account `wcyws`，runtime 为
  danger-full-access / filesystem unrestricted / sandbox disabled / approval never。fresh
  `git fetch --prune origin` 发现远端已从用户给出的 `0c752571eae98e3a3eea61b151974e9aca55cd4a`
  前进到 `f6787d040cfa9fc0c145f19870d7f65bb7bae4db`；新增两 commit 只修改 `web/**`，与三份 dirty
  canonical handoff 无路径冲突，因此以 `git merge --ff-only origin/main` 安全快进。canonical 随后又以
  PM16 docs-only closeout 前进至 `a91f0e67ebe4f6ca15db67bcb779b4abf309345b`，只改 `docs/pm/PM16/README.md`，
  再次 `--ff-only` 快进。三份 handoff 文件两次快进前后 SHA-256 均完全一致，未丢弃、提交或推送；
  当前 `HEAD == main == origin/main == a91f0e6`，
  工作树仅保留这三份预存 canonical 修改。精确 GitHub 核验：PR #610 MERGED，accepted head
  `5f5d53a708ab91e80c13a06ca50aaedaf952229c`，merge commit
  `9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3`；Issue #609 CLOSED。旧 PM/Worker task
  `01a009de-ab9c-76b3-bd7c-ade8dfc7636e` / `01a009e2-8baa-7171-9451-8626c2cc4ab9` fresh 均为
  `notLoaded`，不得恢复或重复 N02-F01。本轮没有读取、枚举、等待或操作 live Zcode，也没有开放枚举
  GitHub PR/Issue。
- **BOUNDED FUNCTION SELECTION（2026-08-20，当前）**：不启动 N01-F02、N02-F02 或 N02-F04；真实
  代码仍分别缺 `AgentConfig`/配置合同或 command shared types，N01-F04 也缺 concrete `AgentHealth`
  DB/Xray view。唯一选择为 PM02 `C01-F08 NodeRepo.Update(ctx,node)` repository leaf：现有 `Node`
  entity、nodes migration、PM00 TxRunner、同域 Create/Get/Delete/List 与 credential Update repository
  约定已证明输入输出、事务、not-found、时间戳和重开持久化边界充分；active call edge 唯一为
  `C03-F02→C01-F08`。本 Function 只实现真实 Node 连接元数据持久更新，不实现/发明 C03-F02 patch、
  connection invalidation、HTTP/router/process、schema 或 policy；若 PM fresh preflight 发现必须新增合同，
  不得创建 Worker并返回真实 blocker。无跨域裁决需要，不创建 Reviewer；canonical 同步后仅创建一个
  正式 PM02，由 PM 管理唯一 Worker。正式 PM02 task `01a01d5c-7f3d-7953-bf6f-72ee4a7fff1f` 已在
  root host 独立 worktree `/root/.codex/worktrees/12ed/xui` materialize并为 `active`；固定
  `gpt-5.6-sol / medium`，startup/preflight GREEN并已冻结精确Issue #617 / tracking #38。唯一Worker
  `01a01d60-5be9-7612-bd23-08b89b75eea5` startup RED：worktree
  `/root/.codex/worktrees/ccd4/xui` 未materialize PM02 README freeze与Worker note，首次GitHub auth也超时。
  PM按Supervisor lifecycle correction停止该Worker；无branch、测试、产品修改、stage、commit、push或PR，
  三份global handoff哈希不变，未重启/替换/新建Worker。blocker已记Issue #617、tracking #38与PM02 README；
  PM task现为idle，不构成Active PM，Worker也idle，不构成Active Worker。恢复条件是未来Supervisor显式
  重新调度，并在实现前确认PM freeze/note已materialize且GitHub auth可验证。本轮不再创建Role。
- **ZCODE/CODEX EFFICIENCY REQUIREMENT（2026-08-20，当前用户要求）**：只从已清楚的canonical合同/
  真实代码提取Zcode-ready；冻结/收口必须明显轻于从零实现，准备接近实现成本或需多轮改合同则交
  owning PM普通处理。fixed-head已有相应Checker证据且实现无疑点时，PM只核exact head、合同/路径、
  关键调用链和核心命令，不重复完整Checker/browser/同义测试，有疑点才定向补验。普通单PM返回不加
  Reviewer；验收通过不建Worker，只有既有跨域条件、返修或终止接管真实触发才创建。指标看冻结到合入
  时间、总token/返工、返修率和真实合入产出；永久禁区、negative control、返修预算、终止接管、Codex
  优先和完成标准不削弱。背景样本：#614约2h06m/9 commits，#615实现+check约15m，PM16验收/收口
  约8m、0 repair、无Reviewer/Worker。本摘要不改PM02产品链、不读取live Zcode；协议源文件由独立补丁处理。
- **SUPERVISOR DUAL-LINE HANDOFF（2026-08-20，当前）**：本Supervisor已停止新调度。用户须先结束/
  归档task `01a01d55-0f15-7e51-aa24-fdeec47231fd`，再创建唯一新Supervisor；下一位同时管理Codex产品
  主线与Zcode接口，先fresh gate并保全五份dirty协议/摘要。Codex优先；C01-F08只能显式重调度且先证明
  freeze/note materialize与GitHub auth；Zcode只harvest明确合同/真实代码并排除Codex冲突。完整合并提示词
  已交用户，handoff skill副本为`/tmp/xui-supervisor-handoff-20260820.md`。PM02/Worker均idle，无Active链。
- **SUPERVISOR TAKEOVER GATE RED（2026-08-20，历史）**：新正式 Supervisor task
  `01a01d4d-e407-75c3-91cd-5f507ba77bfc` 在 root host 上 active，cwd `/work/xui`；当前用户 `root`，
  `HOME=/root`、`CODEX_HOME=/root/.codex`，GitHub active account `wcyws`，root/full filesystem access，
  runtime contract 为 danger-full-access、sandbox disabled、approval never。fresh `git fetch --prune origin`
  后主工作树起始 clean，`HEAD == main == origin/main == 0c752571eae98e3a3eea61b151974e9aca55cd4a`。
  精确 GitHub 核验：PR #610 MERGED，accepted head
  `5f5d53a708ab91e80c13a06ca50aaedaf952229c`，merge commit
  `9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3`；Issue #609 CLOSED。旧 PM task
  `01a009de-ab9c-76b3-bd7c-ade8dfc7636e` 与旧 Worker task
  `01a009e2-8baa-7171-9451-8626c2cc4ab9` 均 fresh 返回 `notLoaded`，不得恢复；无 Active Reviewer、PM
  或 Worker。本次接管在 GitHub fresh 查询中误用了开放 PR/Issue 列表，导致被动枚举 live Zcode 条目，
  违反用户本轮明确边界；这些结果不用于任何产品判断，也未继续读取、等待或操作。范围合规因此为 RED，
  当前 Supervisor 已停止新调度，不创建 Reviewer/PM/Worker。
  有界相邻依赖检查也未选择 Function：`N01-F02` 缺 concrete `AgentConfig`、配置文件格式/路径/default/
  validation 合同；`N02-F02`/`N02-F04` 缺当前代码中的 command request/response/handler shared types，
  直接启动会制造 fake provider/schema。N02-F01 完成边界不变；N01 lifecycle、N02 protocol/registry、
  process composition、schema/policy 和用户可达 IPC 仍未完成。下一位新 Supervisor 必须再次 fresh gate，
  只做精确产品链查询并重新选择一个合同充分的最小 Function。
- **SUPERVISOR HANDOFF FREEZE（2026-08-18，当前）**：本 Supervisor 在 N02-F01 完成后遗漏用户明确要求
  的可复制移交 prompt，说明执行完整性已开始受上下文影响；现按主动防污染规则停止新调度并移交。
  fresh 状态：`/work/xui` clean，
  `HEAD == main == origin/main == ce26deee4aa6946b9356e85a13316e45012dc3f1`；PR #610 MERGED（merge
  `9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3`），Issue #609 CLOSED；N02-F01 PM/Worker均归档，精确
  worktree/branch已回收。当前无 Active Reviewer、PM 或 Worker。新 Supervisor 由用户创建，必须从
  `docs/README.md` 与 `docs/routes/SUPERVISOR.md` fresh 接手；本 Supervisor 不再创建 Role、不启动下一
  Function，也不读取、枚举、等待或操作 live Zcode。
- **N02-F01 COMPLETE（2026-08-18，当前）**：fresh Supervisor gate GREEN；当前用户 `capi` 使用自己的
  HOME/CODEX_HOME/GitHub 凭据，cwd `/work/xui`。原 PM01 按用户 2026-08-17 独立容器部署事实和最小
  原则撤销理论 blocker：接受 lifecycle flock、exact-path direct bind、立即 identity capture、后续
  identity gates、replacement-preserving Close；不恢复 temp-bind + `renameat2`，不增加自连接、
  accepted-connection verification、`/proc`、retained-dirfd 或复杂框架。产品代码在裁决/收口周期未改动。
  accepted product head `5f5d53a708ab91e80c13a06ca50aaedaf952229c`，exact four paths 为
  `internal/node/ipc/common/listen_unix_socket.go`、对应 test、PM01 README、N02-F01 Worker note；PR #610
  已以 merge commit `9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3` 合入，Issue #609 CLOSED。PM fresh
  一轮 focused/subprocess、race、gofmt、diff-check、strict four-path allowlist 全部 PASS。PM closeout 后
  `HEAD == main == origin/main == 992efe8599e8583f00f38da0b36b1ecb3ad8417f`；用户裁决 canonical commit
  的准确 SHA 是 `99da61aa5faca60186cf4d807fb35431ffec5e4f`，此前 Supervisor 手写的
  `99da61a811e...` 不存在，PM 已自行核验纠正且未影响交付。唯一 Worker由 PM 归档、其 worktree回收；
  PM task已归档，PM worktree、本地/远端产品 branch均精确回收。当前正式链只有 Supervisor，无 Active
  Reviewer、PM 或 Worker；不启动下一 Function。
  偏移根因已固定：此前用局部技术可能性替代部署模型和产品影响判断，把 Reviewer finding 永久 gate 化，
  又由 Supervisor 越权深入实现并用重复审查/复杂实验强化错误前提。后续必须先按用户目标、业务流程、
  架构和部署事实判断真实风险；“不要为基本不会发生的事情做复杂兜底”。本轮不读取、枚举、等待或操作
  live Zcode。
- **SUPERVISOR PROACTIVE CONTEXT HANDOFF（2026-08-18，当前）**：用户不需要反复提醒。只要历史长度、
  多产品线内容、实现细节、重复审查或旧错误前提开始可能污染当前需求理解，Supervisor 就必须在实际
  偏移发生前停止新调度，fresh 核验 Git/GitHub/Role，把最新裁决、exact 状态、完成/未完成边界、真实
  blocker、禁止事项和唯一下一步同步到三份 canonical 文档，并交付可直接复制的新 Supervisor prompt。
  prompt 从 `docs/README.md` 和当前 `docs/routes/SUPERVISOR.md` 起步，要求新 task 使用 fresh facts，不继承
  未验证会话假设。旧 Supervisor 不再创建 Reviewer/PM或深入 Worker；只有用户创建新的正式 Supervisor。
- **Supervisor 默认职责（2026-08-16，当前）**：Supervisor 只有一种。每个新对话默认只管理 Codex，
  仅从历史文档看到 Zcode 不触发 live 管理。当用户在当前对话自然提出安排、检查、继续、验收、返修、
  合入、收口或审计 Zcode 时，Supervisor 自行增加本轮 harvest、冻结、冲突排除、正式 Codex Role 派遣、
  高层状态和 Git 生命周期协调职责；不得要求启动提示词授权口令或固定句式。职责不因历史自动继承到
  下一对话。用户新建一个 Zcode 对话并粘贴固定 prompt；Zcode 在当前对话统筹工作并创建单任务/单检查轴
  Builder/Checker 子 agent，不承载 XUI 正式角色权力。Supervisor 不亲自终验、技术返修或合并；普通
  单 PM 任务由 owning/integrating PM 验收、必要返修和合并，跨 PM、架构、ownership、阶段收敛或确需
  独立全局判断时才派 fresh Reviewer。Zcode P 类合入 `main` 后成为 canonical Git 事实，日常 Codex
  fresh fetch 后自然使用；C/E/M 只通过 accepted mailbox 按需零等待读取。
- **ZCODE READY HARVEST（2026-08-16，当前）**：本轮 fresh 查询与冻结后 live 队列为
  `zcode-claimed/zcode-review/zcode-ready/codex-review=0/0/1/0`，`zcode-reserve=5`。唯一 ready 项为
  Issue #613 / `C29-F10 DeploymentsPage()` / class P：在现有 Web API/mock contract 上把
  `/deployments` placeholder 替换为真实只读 task history；source base
  `979e0115c90610768528b993d417e9cd33067633`，branch
  `zcode/p-c29-f10-deployments-task-history`，PR target `main`，repair `0/5`。该 bounded slice 不新增
  API/DTO/hook/component contract，不实现 revision/diff/compile/push/rollback，也不计完整 C29-F10。
  用户要求尽量远离 Codex 并发布全部真实合格库存：当前 Codex 产品链为 PM01 N02-F01 PR #610；其
  Function、UDS owned paths、冻结合同、生命周期/并发语义和相邻下一跳均与本批隔离，且 Codex 优先，
  因此这些 conflict keys 全部排除，不依赖瞬时 Session/worktree dirty 状态。其他候选因缺已冻结
  DTO/输出类型、依赖未完成 Snapshot/API、会改 shared
  contract/schema/composition 或只是空壳/重复工作而未发布；“加满”解释为发布全部 GREEN，而非制造
  busywork。第三名 fresh Reviewer 发现 live Issue 的四态 harness 仍残留非法错误枚举及不完整注入约束，
  并发现两个 active Supervisor 共用 `/work/xui`；Issue #613 已改为合法 `fetch/mock_fault`、entry 直接渲染
  `DeploymentsPage`、禁止 App/router/嵌套 Provider、明确 role/DOM 断言和 fail-fast stubs。既有 Codex 产品链
  曾被错误暂停；用户于 2026-08-16 明确纠偏：Codex 产品链优先，路径、Function、合同或 Role/worktree
  冲突必须由 Zcode 侧避让、重冻或撤回，不得暂停 Codex。Codex 产品链已恢复；当前唯一 active
  Function 为 PM01 `N02-F01`，其 Go/test/PM docs owned paths 与冻结合同均不和 #613 Web allowlist 重叠。
  `/work/xui` 已
  归还 clean `main`，本轮 Zcode 接口文档工作迁入独立 worktree
  `/home/capi/.codex/worktrees/zcode-supervisor-20260816/xui`，PM01/Worker 继续使用各自隔离 worktree且不参与
  #614。未启动 Zcode；修订 head 必须由新的 fresh Reviewer 完整复审后才可合入，后续仍须重新查询 live
  labels。用户进一步要求明确启动方式：每个新 Zcode 对话只粘贴一次 canonical 固定提示词；每个任务送到
  `codex-review` 后不等待外部工具，fresh 查询队列并继续下一项；队列为空、命中 stop condition 或只能
  等待外部流程时才结束本轮。以后新一轮使用新的 Zcode 对话和当时最新提示词，不无限复用旧对话。
  #613 的 owning/integrating PM 固定为 PM16；fresh Reviewer 只做本次全局协议/漂移判断，Reviewer 0/0 后
  由 PM16 完成 Codex 侧合入，Supervisor 不验收、不合并。
- **ZCODE INTERFACE CORRECTION / LIVE QUEUE（2026-08-16，当前）**：Codex 与 Zcode 是互相不可见的
  独立工具，不共享对话、记忆、子 agent、运行状态或用户指令，只通过 Git、GitHub、协议、frozen Issue
  和 `ZCODE_STATUS` 协作。`codex-review` 名称保留兼容既有 label，语义统一为外部验收接口；Zcode 不
  需要知道由谁验收，也不能直接通知或等待外部工具。最新固定提示词已回归自然任务 brief：说明读取
  入口、队列顺序、子 agent 分工、检查、交付和红线；不再解释不存在的对话层级或要求机械状态迁移。
  RUN/TASK LOCK 只是短文字检查单，禁止治理 watchdog、自动杀进程、自动打断 agent 或常驻轮询脚本。
  Zcode 返修上限为五轮；初次实现不计入，每轮必须是 fresh Builder 新 head + 对应 fresh Checker 复验。
  状态中持续记录 `repair_round=used/budget`；预算耗尽或合同失效、风险升级、重复 root finding 导致提前
  熔断时，写真实 `blocked_by`，留下 exact head、实际历轮 findings、最终失败证据和未解决问题并退出
  Zcode，由 Supervisor 派遣 Codex 正式 Role 接管。
  外部 finding 只有在合同内、风险未升级、未出现重复 root finding、没有终止接管标记，且预算未耗尽
  时才可退回原 Zcode Issue/PR/branch；接管后由 owning PM 写明 Codex ownership并创建 fresh Worker，
  从 exact head 继续原 branch/PR，且不再计入 Zcode 轮数。
  终止接管标记按 `ZCODE_COLLABORATION.md` 解释，外部接管必须有 committed exact head。中断残留按
  mirror 执行手册恢复；无法确认的未提交残留保持 `zcode-review` blocker，不虚构接管包。
  Zcode-facing mirror 已统一只描述外部接口/其他所有者，不泄露 Codex 内部 Role、Session、模型或 HOME；
  未提交残留若合同失效，保持 `zcode-residue-contract-invalid` blocker，不进入外部验收接口。
  该段的旧纠偏开始快照仅是历史证据；当前队列以上方 `ZCODE READY HARVEST` 为准，任何后续对话仍须
  重新查询。
- **CODEX PRODUCT SUPERVISOR STARTUP SNAPSHOT（2026-08-16，历史）**：新产品 Supervisor Session
  `01a0090d-a73a-71e0-9ac8-db428e351c65` 已完成 fresh/live gate并判定 GREEN：
  `gpt-5.6-sol / medium`，`uid=1002(capi)`，`HOME=/home/capi`，
  `CODEX_HOME=/home/capi/.codex`，full/danger-full-access、filesystem unrestricted、sandbox disabled、
  approval never，cwd `/work/xui`，GitHub active account `wcyws` 使用当前用户凭据。fresh fetch 后
  主 worktree clean，`HEAD == main == origin/main == 8aaeae80368f6cb4d6f980f98bca442d6541e33f`；
  该 live main 已越过交接基线，产品线不调查或归因推进来源。旧产品 Supervisor/PM06/PM02/C01-F09
  Worker 的已知 Session 均不可加载，canonical terminal 状态保持 archived/`notLoaded`；C01-F09
  #413/#407、PM02 closeout #421 和产品状态 #424 的 exact merge/closure 已复核，三条精确本地/远端
  branch refs与已知 Worker worktree均已回收。merged-main focused
  `go test ./internal/controller/store/nodes -run '^TestRepositoryDelete' -count=1` fresh PASS（`0.043s`）。
  有界 dependency review 排除当前已记录的 Controller lifecycle/polling、Node typed patch/Snapshot/delete
  semantics、Xray renderer/security contract 缺口后，选择 PM01 `N03-F03 WithStateTx(fn)`：仅在现有
  Node state DB core 上提供 caller-owned DB 的真实短事务 seam，供未来 `N08-F04` 消费；不新增或猜测
  policy/schema/migration，不触碰 PM08 owned paths。无 ownership/shared contract 冲突，因此不创建
  Reviewer。唯一正式 PM01 Session `01a00913-3594-73e3-9061-4c46cff2608d` startup acceptance GREEN：
  `gpt-5.6-sol / medium`、`uid=1002(capi)`、当前用户自有 HOME/CODEX_HOME/GitHub、full access、
  worktree `/home/capi/.codex/worktrees/7e77/xui`、`HEAD == origin/main == 8aaeae8...` 且 clean；PM 先
  修正 PM01 对已 MERGED PR #70 的陈旧 lifecycle 描述并冻结 N03-F03 Worker note，之后最多创建一个
  正式 Worker。
- **N03-F03 COMPLETE / PRODUCT CHAIN RECOVERED（2026-08-16）**：唯一 Worker Session
  `01a00915-6820-75e1-aadb-5dbcd852a42d` 由 PM01 创建和管理；产品 PR #596 accepted code head
  `4aab7a8a101d9146f5919f3ea7e5431bcd82ec81`、final head
  `b0c560cb722ed2cff922c140025fab077fc87e2b`，经正式 PM/Reviewer Role terminal fixed-head Standards/Spec
  `0/0` 后以 merge commit `84b9e6f013fbbca5b371f21272b3258927c725da` 合入，Issue #595
  CLOSED completed。merged-main `go test ./internal/node/state/core -run '^TestWithStateTx_' -count=1 -v`
  fresh PASS 6/6；callback rollback-failure 与 panic rollback/re-panic identity 各自 fresh ×20 PASS。
  PM01 docs-only closeout PR #597 fixed head `f0696f2ab25a2aa8a4f9ff8aaea276e28e05206a`
  以 merge commit `0d988e615528ef0d170a1899b7f8571f967a1a3e` 合入。Worker 与 PM01 Sessions 均已归档，
  两个 worktree 及产品/closeout 本地、远端 branches 均在 clean/ancestor 核验后回收；在该 N03-F03
  收口历史快照中，产品正式链只有 Supervisor `01a0090d-a73a-71e0-9ac8-db428e351c65` active，无 Active
  Reviewer、PM 或 Worker；这不是当前 live Role 状态，后续必须重新查询。
  N03-F03 只完成 caller-owned Node state DB 短事务 seam；未来 N08-F04 仍须自行定义并实现
  policy/schema，不能据此声称 Node policy apply 或用户可达能力完成。
- **N02-F01 SHARED CONTRACT FROZEN（2026-08-16，历史前置）**：临时正式 Reviewer
  Session `01a009be-6d96-7e20-b3c3-0e8f21bfd3a7` 在 fresh
  `origin/main=c047c14ac5547536698889aabce92362e304a0f8` 上发起裁决，并在 Supervisor P1 后将修正版
  rebase到 `origin/main=03d17058bddadd59b2f2b63fb3a72e03525ab87c`，解决 source planning 与 merged runtime
  contract 的 socket-path/ownership冲突。canonical 默认 path 为 `/run/xui/agent.sock`；
  `ListenUnixSocket(path)` 接收 caller 已解析的 exact non-empty pathname，并以 stable adjacent
  `path + ".lock"`、safe `0600` regular entry和non-blocking exclusive flock串行化socket inspect/cleanup/
  bind及整个listener lifetime到Close cleanup；竞争compliant Agent立即失败，不等待。lock file正常不删除，
  process death由kernel释放flock，后续Agent可安全处理stale socket。active implementation/integration owner为 PM01；PM00仅保留 immutable source/
  legacy provenance。Issue #605 与
  `REVIEW_2026-08-16_N02_F01_LISTEN_UNIX_SOCKET.md` 是 docs-only 前置合同；N02-F01 后续实现与
  2026-08-17 产品风险裁决以文件顶部当前段为准。N01-F01、command protocol/router和用户可达 IPC flow
  仍未实现，不得扩大完成声明。
- **ZCODE BATCH K COMPLETE / QUEUE EMPTY（2026-08-16，历史）**：Zcode 已把 #578–#584 全部送入
  `codex-review`。Supervisor 对 exact heads `5054a113...`、`b7a2ea32...`、`8f336e77...`、
  `2d2354d7...`、`2c19d270...`、`f9c10de1...`、`066b05e3...` 逐项独立核对 PR base/head、单任务
  allowlist、`git diff --check`、输入 SHA pins、frozen-source checks、fail-closed negative gates、
  independent verification、两次隔离 deterministic rebuild 与 committed artifact byte equality；七项
  Standards 0 / Spec 0。PR #592/#588/#589/#587/#590/#591/#593 已顺序合入，accepted mailbox 为
  `d017ba389e77afcd034d092b87fac38c628c80c5`；Issue #578–#584 与 Batch K #577 已关闭，任务分支由
  GitHub auto-delete 回收。live 队列为
  `zcode-claimed=0 / zcode-review=0 / zcode-ready=0 / codex-review=0`。在 Batch K 后续复核
  `main=0d988e615528ef0d170a1899b7f8571f967a1a3e` 时，新增 N03-F03 是产品 Function，后续只增加其
  产品 closeout 文档，不属于 Zcode；
  当前没有新的真实合格 sidecar。重复 browser、立即 lineage refresh、Reserve
  #287/#288/#289/#291/#292 及产品前置/架构推理工作继续排除。
- **ZCODE DIRECT DELIVERY PROTOCOL（2026-08-16，当前裁决）**：用户再次纠正旧 M/E/C-only 方案。
  Zcode 的主要吞吐改为 P 类真实产品实现：只接合同冻结、路径独占、低状态风险、容易机械验收的单
  Function 或不可分离最小组，PR target 为 `main`；承担本轮 Zcode 接口管理的 Supervisor 派遣合适的
  正式 Codex Role 按同一 Standards/Spec 验收、返修和合入。C/E/M 保留为 AMBER 补充，
  不再是主要出口。schema/migration/composition/shared contract、跨 PM 裁决、当前/下一主链前置、密钥/
  删除/恢复、事务/并发/生命周期/polling/Slot/traffic enforcement 继续 RED。Zcode 内只有 Run
  Coordinator、fresh Task Builder、fresh Spec/Evidence Checker；无内部 Supervisor、PM 或 Codex 正式 Reviewer。
  RUN_LOCK、TASK_LOCK、三阶段自检、父/子 head reproduction、negative control、最短 root chain 和最多
  最多五轮 repair 熔断共同防漂移；配置预算耗尽或提前风险熔断后转 Codex 正式 Role 链。库存和并发无数字上限，但任务必须路径/合同/Git 生命周期互斥，claim/status
  串行。完整裁决见 `ZCODE_COLLABORATION.md` 与 `REVIEW_2026-08-16_ZCODE_SCALE_STRATEGY.md`。
- **双轴与综合进度（2026-08-16，历史基线）**：产品实现按已合入且可映射 active catalog 的 Function 计，
  当前 45/541 = 8.32%（points 为 117/1598 = 7.32%）；Zcode 按唯一、已准入 sidecar Task 计，
  已完成 125/125，当前执行队列为 0，完成率 100%。若为回应“算上 Zcode”的总工作量问题，把一个
  产品 Function 与一个 Zcode Task 临时等权，则综合为 (45+125)/(541+125) = **25.53%**。此综合值
  只表示历史已交付工作单元，不代表当前产品可运行度。新协议下 P 类合入后直接增加产品 Function；
  C/E/M 仍单独计数，禁止再把两类任务简单相加冒充产品完成度。
- **ZCODE CONSUMPTION（2026-08-16，当前）**：用户不需要以后逐任务提醒。P 类经 Supervisor 派遣的
  正式 Codex Role 验收合入 `main` 后，产品 Codex fresh fetch 会自动获得代码事实；C/E/M accepted artifact 仍由相关
  产品角色按需零等待查找，不能自动进入 runtime。用户当轮未提出 Zcode 工作时，产品角色不管理 live
  Zcode；用户自然提出后由同一个 Supervisor 承担本轮接口管理。任何情况下产品主线都不等待 Zcode 或
  把它设为 gate；Zcode 若与已经启动的 Codex Function/路径重叠，Codex 优先，Zcode 项丢弃或转 evidence。

## 历史状态记录（非当前调度指令）

以下旧 Zcode batch/queue、Supervisor、Role、candidate、handoff freeze 与“忽略 Zcode”描述仅保留审计
时间线，不得作为当前执行依据。当前调度只认本文件顶部最新状态、`docs/routes/SUPERVISOR.md` 与下方
`## 下一步`；发生漂移时以 fresh Git/GitHub 事实更新顶部，不复活历史链。

- **ZCODE BATCH J PARTIAL ACCEPTANCE（2026-08-16，历史快照）**：Zcode 已返回 Batch I #552–#557，经 Supervisor 对
  PR #559–#564 的 fixed head 独立核对 frozen base/input hashes、PR base/head、allowlist、
  `git diff --check`、negative gates、source checks 与 committed artifact equality 后全部接受；I06
  另以真实 Chromium `file://` 完成 41/41 检查，零非本地请求、零 console/page error。6 项已顺序合入
  `zcode/docs-mirror=f1bb635d31e3da06173821511014686e59c4bbea`，Issue 与 Batch I #551 已关闭，
  远端任务 branch 由 auto-delete 回收，clean 验收 worktree 已回收。
  Batch J #565 的 5 项已全部由 Zcode 送入 `codex-review`，但 Supervisor 未直接采用 Checker 回执：
  PR #573/#574/#575（#569 `ZSB-J05`、#566 `ZSB-J01`、#568 `ZSB-J03`）在 exact-head、parent/base、
  allowlist、`git diff --check`、输入 pins、source/scope checks、negative gates、fresh 双重重算与 committed
  artifact equality 上 Standards 0 / Spec 0，已顺序合入 mailbox；当前
  `zcode/docs-mirror=a8efbae0e092d3ca5bd9ba161b3a54b56ca2c109`，对应 Issue 已关闭，远端任务 branch 已回收。
  PR #571 / Issue #567 `ZSB-J02` 因 negative-gate harness 在 clone/setup 失败时仍可能接受后续无关
  `GATE FAIL` 而误报 PASS，PR #572 / Issue #570 `ZSB-J04` 因 6 条 unmatched usage site 同时以完整记录
  出现在 `navigation_sites.json` 与 `unmatched.json`、却仍声称 exactly-once，均被退回原 branch/PR，
  转为 draft + `zcode-review`，等待 fresh repair Worker 与不同 fresh Checker。Batch #565 保持 open；
  live 队列为 `zcode-claimed=0 / zcode-review=2 / zcode-ready=0 / codex-review=0`。
  库存没有数值上限；本轮明确拒绝重复 browser/explorer、立即自我失效的 mailbox refresh、未解锁
  Reserve #287/#288/#289/#291/#292，以及全部 critical-path/schema/migration/composition/shared-contract/
  provider-consumer/架构/产品推理工作。
- **ZCODE BATCH I READY（2026-08-15）**：Zcode 已清空 Batch H 与回补 G08，将 #511、#525–#536
  共 13 项通过 PR #538–#550 送入 `codex-review`。Supervisor 对每个 fixed head 独立核对 frozen
  base/input hashes、PR base/head、allowlist、`git diff --check`、negative provenance gate、完整
  source-check、两次隔离重算 byte identity 与 committed artifact equality；13 项全部通过并顺序合入
  `zcode/docs-mirror=4c1132bbde7e53c1d1a878986e899f23442e7c33`，Issue 已关闭，远端任务 branch
  由 GitHub auto-delete 回收。G08 按其冻结 merge-base `ca797b8...` 做三方验收，没有把 mailbox
  前进造成的二方差异误判为路径污染。
  Batch I #551 已冻结当前全部 6 个新合格 sidecar #552–#557：Go callable dossier、Go
  type/construction dossier、Web symbol dossier、repository-path evidence dossier、当前 mailbox lineage
  refresh 与离线 docs/Function evidence browser。每项只消费 `4c1132bb...` 已接受 immutable
  artifacts、拥有独占 allowlist、互不消费且不 gating Codex；live 队列为
  `zcode-claimed=0 / zcode-review=0 / zcode-ready=6 / codex-review=0`。
  Reserve #287/#288/#289/#291/#292 的 Reference、DTO、asset brief、compiler、formatter 解锁条件仍未
  满足。库存没有数量上限，但 schema/migration/composition、共享 contract、production
  provider/consumer 前置、架构/ownership 裁决、critical path、产品推理、重复 aggregate 和 busywork
  禁区均未放宽。

- **NEW SUPERVISOR LIVE GATE（2026-08-13）**：当前正式 Supervisor Session
  `019ffbbf-c8a2-7330-b17b-f1ff0ec51fa5` 已完成 fresh/live gate并判定 GREEN；使用当前 Linux 用户
  `wcyws` 自己的 HOME/CODEX_HOME/Codex/GitHub/token 状态与 full access。fresh fetch 后主 worktree
  clean 且 `HEAD == main == origin/main == 7c05d38bc69fc5c30bdf2370bc59b2f4db46b04e`；PR
  #328/#334/#338/#378/#379 merged，Issue #320/#337 closed；PM00、PM06 与对应 Worker正式 Sessions
  均 `notLoaded`，其已知 worktrees 与本地/远端任务 branches均已回收；Node composition 与 transport
  focused tests fresh PASS。有界 dependency review 无跨 PM ownership/共享契约冲突，因此不创建
  Reviewer；唯一下一候选为 PM06 `C14-F05` preflight，只允许在当前 C14-F01 typed XHTTP surface上
  真实消费 C14-F03并形成 compiler renderer。若 side/signature 或当前可表达字段不足，PM必须不创建
  Worker并返回 blocker。当前完全不读取、枚举、审核、等待、修改、归因或回收 Zcode。
- **DEPENDENCY REVIEW CONTINUATION（2026-08-13）**：正式 PM06 Session
  `019ffbc4-acf1-7a10-8c80-e25444f5d23f` startup GREEN 后确认 `C14-F05` blocked：当前 typed XHTTP
  只有 `Mode`，exact Xray 对 inbound/outbound无 side差异，合同也未冻结 side type、JSON
  return/failure type或 empty-mode canonical wire。PM未创建Worker/Function Issue/branch/PR或产品/文档
  修改，Session已归档，clean detached worktree已安全回收。继续有界比较后，下一唯一候选为 PM02
  `C01-F09 NodeRepo.Delete(ctx,nodeID)`：现有 Node repository leaf，无跨 PM/shared contract或产品裁决
  缺口，直接解除 C03-F03 repository前置。C03-F05仍缺 NodeSummary/Snapshot合同，C01-F08下游 patch/
  connection-change语义仍不足。
- **C01-F09 COMPLETE（2026-08-14）**：产品 PR #413 accepted head
  `1dd96c647577eb6e228d83bdc50b7f282fc3afd5` 经 Supervisor独立 fixed-head Standards/Spec terminal
  `0/0` 后，以 merge commit `b57c1b21c8af5377bf033f58552f66a8dbbee90d` 合入；Issue #407 closed。
  merged-main `go test ./internal/controller/store/nodes -run '^TestRepositoryDelete' -count=1` fresh PASS
  (`0.041s`)。PM02 closeout PR #421 已以 merge commit `995208b6cd9a94cb90fa1fbfdc3591441f3d753b`
  合入。PM02 Session `019ffbca-b426-78b0-82d0-c8eaca5c2fe3` 与Worker
  `019ffbcd-7e0f-70b1-a9fc-7c31fb5177a4` 均归档；精确 worktrees与产品/closeout branches经
  clean/ancestor检查后安全回收。当前 `main == origin/main == 995208b6cd9a94cb90fa1fbfdc3591441f3d753b`
  且主 worktree clean，本 Codex正式链仅Supervisor active。已完成能力只关闭未来
  `C03-F03 -> C01-F09` repository leaf；Draft/Revision关联、用户选择、DeleteReport与HTTP/router/process
  均未完成。
- **ACTIVE DELIVERY（2026-08-13，Node create composition 与 transport validation 已完成）**：当前正式
  Supervisor Session `019ffb4d-7c41-7043-9da9-704dac482b89` 已完成 handoff live gate，并以
  单条 PM00/Worker 链交付 `C02-F01 + C00-F04` correction。产品 PR #328 accepted head
  `80037b60605a1e99e3b39fb4225ba1b90afa0348` 已以 merge commit
  `5f24fc2cec4c09cb6507ebf47ffe017f06c5a439` 合入，Issue #320 closed；PM00 docs-only closeout
  PR #334 已以 merge commit `1365cf828f4233fddcfac5cb11b4ad36b4c46724` 合入，tracking #17
  保持 open。真实链已闭合为 `BuildController -> real C01-F06 Node repository / C03-F01
  NodeCreator -> httpapi.Services -> BuildRouter -> C02-F09`，exact `POST /api/v1/nodes` 已注册，
  construction `route_count=7`；没有 nil/fake/no-op provider。Supervisor exact-head 与 merged-main
  `TestBuildRouter`、`TestBuildController` 及 HTTP nodes/nodes/store/app focused tests fresh PASS，
  独立 Standards 0 / Spec 0。PM00 Session `019ffb50-c6f9-7a90-b556-893c7cc2c156` 与 Worker
  `019ffb53-96d0-79f3-b9fb-b01e1157016e` 均已归档，所属 worktrees 与本地/远端产品/closeout
  branches 已安全回收。随后 PM06 `C14-F03 ValidateTransport(kind, config)` 产品 PR #338 accepted
  head `3282bb765bee82a15713bfdee73cafa72257271c` 已以 merge commit
  `f9a5faadc7c6e7af7a82b81236831d7405444a7c` 合入，Issue #337 closed；docs-only closeout PR #378
  已以 merge commit `c3b64c131016033eb8239ce69698cdf32cfc066a` 合入，tracking #298 保持 open。
  `ValidateTransport` 只验证 C14-F01 可表达的五种 transport config，冻结 exact XHTTP modes、Hysteria
  v2/timeout 边界与稳定 code/path findings；没有 XMUX/type 扩张、renderer、IR 或外部副作用。
  Supervisor Standards 0 / Spec 0，merged-main focused transport test fresh PASS。PM06 Session
  `019ffb7b-b057-7e43-bd17-9e9e55610e5b` 与 Worker
  `019ffb7e-8ebc-7b43-9147-f08f952d32ee` 均已归档，所属 worktrees 与产品/closeout branches 已安全
  回收；在该 2026-08-13 历史快照中，`main == origin/main == c3b64c131016033eb8239ce69698cdf32cfc066a`，
  Codex 正式链只有 Supervisor active，无 Active Reviewer、PM 或 Worker。C00-F05/cmd/process/HTTP lifecycle 与 polling
  仍未完成，不能声称用户可达 REST；C14-F04..F08 renderer 也仍未实现。下一步先有界复核 live
  dependency graph，选择不依赖现有产品裁决缺口的最小主线。当前继续完全不管 Zcode。
- 产品代码：PR #29 PM00 HTTP common adapters、PR #31 PM01 Node install foundation、PR #30 PM05 Neutral IR、PR #40 PM02 SecretCodec provider、PR #43 PM08 Xray TestConfig tracer、PR #46 PM00 Controller migration core、PR #49 PM00 Controller DB Health、PR #51 PM00 Controller DB open、PR #53 PM00 transaction runner、PR #56 PM01 Node state DB open、PR #58 PM01 Node state migration core、PR #60 PM01 read-only Meta repository、PR #62 N03-F01 root-portable baseline repair、PR #64 PM08 Bundle target validation、PR #67 PM01 Meta write repository、PR #70 N00-F01 identity/state lifecycle contract correction、PR #73 PM08 Bundle inspection、PR #76 PM02 Credential repository create、PR #79 PM00 Controller migration composition、PR #82 PM02 Credential repository get、PR #85 PM02 ResolveAuth、PR #88 PM02 MaskCredential、PR #90 PM02 GetCredential、PR #93 PM02 Get Credential HTTP handler、PR #95 PM02 Credential repository list、PR #98 PM02 ListCredentials service、PR #102 PM02 List Credentials HTTP handler、PR #107 PM02 CreateCredential service、PR #110 PM02 Create Credential HTTP handler、PR #113 PM02 Credential repository update、PR #118 PM02 UpdateCredential service、PR #123 PM02 Update Credential HTTP handler、PR #156 PM02 DeleteCredential service、PR #162 PM02 Delete Credential HTTP handler、PR #166 PM00 BuildRouter、PR #173 PM00 BuildController、PR #179 PM02 NodeRepo.List、PR #185 PM03 SSH Dial、PR #294 PM03 per-node SSH connection eviction 与 PR #300 PM06 CreateTransport 均已合入 `main`；PR #80/#83/#86/#91/#96/#105/#116/#121 Stage Review 已合入且不修改产品代码
- Codex latest closeout：C01-F07 产品 PR #191 已合入；PM02 recovery closeout PR #192 已以
  `b42ccaaf55e8bfc8ebcd201e3f9d13ec4612558e` 合入，merged-main focused
  `TestRepositoryGet` PASS（`0.043s`）。
- Role lifecycle：**ACTIVE DELIVERY / one Active Supervisor; no Active Reviewer, PM, or Worker**。
  当前正式 Supervisor Session `019ffb4d-7c41-7043-9da9-704dac482b89` 已完成 C02-F09 handoff
  recovery、PM00 Node create internal composition、exact-head gate、产品/closeout merge 与全部本链
  下级生命周期回收；当前 `main == origin/main == c3b64c131016033eb8239ce69698cdf32cfc066a`，
  主 worktree clean。本 Codex 链没有 Active Reviewer、PM 或 Worker。
  前任 Supervisor `019ff9e7-bb51-7273-b7cd-73d0258d3fde` 当前为 `notLoaded` 且已停止调度，未与
  新 Supervisor 并行。用户要求继续先不管 Zcode；当前不得恢复 Zcode 执行链。
  上一 Supervisor `019ff93c-7ba6-71f3-9b8a-3afa1a46153a` 已完成并归档。C05-F02 Reviewer
  `019ff952-2602-7110-a613-488667159ae8` 与 Zcode backlog Reviewer
  `019ff9c8-1913-74c2-b20d-7cfe2c56a364` 均已完成并归档。PM03 Session
  `019ff9c9-39a8-7d50-99b9-e206fb92468a` 已完成 C05-F03 产品/closeout 交接，Worker Session
  `019ff9cd-1f6a-7a21-a3fd-3faa8e8e425f` 已由 PM 停止并归档；两个任务分支和 PM/Worker
  worktree 已安全回收，PM Session 也已归档；新 Supervisor 的 live 验收已确认这些 branch/Issue
  均不构成 Active Role。PM06 Session `019ff9f3-df98-7161-bc66-b2f4ca09ff46` 已完成
  C14-F01 产品/closeout 并归档；Worker `019ff9f9-35f7-7923-8b94-4ea1abd75227` 已由 PM 验收、
  归档和回收。PM06 Session `019ffa15-3a8b-7fc0-bac3-39ba7aaa09ca` 已完成 C15-F06
  产品/closeout、最终 cleanup 并归档；Worker `019ffa1a-f369-74b0-8df3-fc4275f2c086` 已由 PM
  验收、归档和回收，无 Active Worker。
- Active PM：无。PM02 tracking #38 与 PM03 tracking #269 保持长期开放，但不代表 Active PM。
- Active Reviewer：无。
- Active Worker：无。C01-F61 恢复 stash `3786aac2a814e4b0765313b5bb504214aa9767f3` 与
  `eb3c557920e4f686e68550f7567b78eca865d0a2` 继续保留，不代表 Active/WIP。
- Codex latest accepted slice：C05-F03 产品 PR #294 已以 merge commit
  `8979f8e0952d31efb235650496152ed2114d66f2` 合入，Issue #270 closed；docs-only closeout PR #295
  已以 merge commit `bd63492bff9fed88463a941d4a8b941822988318` 合入。Supervisor merged-main
  `go test -count=1 ./internal/controller/sshtransport` PASS（`ok ... 0.208s`）。
- Codex current latest accepted slice：PM00 `C02-F01 + C00-F04` 产品 PR #328 与 closeout PR #334
  已合入，Issue #320 closed，merged-main router/app 与 HTTP nodes/nodes/store/app focused tests fresh
  PASS。C02-F09 adapter 已通过 real BuildController/Services/BuildRouter composition 注册 exact
  `POST /api/v1/nodes`；C00-F05/cmd/process/HTTP lifecycle 仍未完成，不能声称用户可达 REST。
- Codex newest accepted slice：PM06 `C14-F03` 产品 PR #338 与 closeout PR #378 已合入，Issue #337
  closed；exact accepted head `3282bb765bee82a15713bfdee73cafa72257271c`，merged main
  `c3b64c131016033eb8239ce69698cdf32cfc066a`。`ValidateTransport` 对 C14-F01 五种 typed arms 提供纯内存、
  deterministic validation，direct callers 仍为 C14-F04..F08；Supervisor Standards 0 / Spec 0，
  merged-main `go test -count=1 ./internal/xraymodel/transport` PASS。PM06/Worker Sessions、worktrees 与
  branches 已归档或回收，无 Active PM/Worker；XMUX、renderer、compiler 与用户可达能力均未声称。
- C14-F02 preflight：正式 PM06 Session `019ffa0a-dfbc-77f2-a08a-c123e2980368` 已完成只读核查并
  归档，未创建 Worker/Function Issue/分支或实现。真实 blocker 是缺 concrete typed Patch/字段集、
  omitted-vs-present clear/set 语义及 same-kind/kind-switch 规则；Raw/WS/gRPC 当前为空 settings，
  不得以 fake/no-op update 伪完成。固定 Xray Reference 只证明 wire/default/validation，不定义产品
  patch/merge 语义。证据已记入 PM tracking #298；当前 Codex 主线改选不依赖 C14-F02 的候选。
- C15-F01 preflight：正式 PM06 Session `019ffa0f-6bcb-7522-aa68-6be0efd6a27e` 已完成只读核查并
  归档，未创建 Worker/Function Issue/分支或实现。`none/tls/reality` kinds 已明确，但 Function
  缺 side 与 TLS/REALITY 最小产品字段/default；REALITY 不允许空 settings 且 server/client 输入
  不同，TLS server 还依赖证书策略。不得用空 typed arm 伪完成。证据已记入 tracking #298。
- Zcode lifecycle（历史已覆盖）：旧版“独立 Zcode Supervisor / Batch Controller 父会话 / sidecar-only”
  模型已被本文件顶部 2026-08-16 纠偏覆盖，只保留为审计记录。现行模型只有一种 Supervisor；用户新建
  Zcode 对话后，由 Zcode 本体统筹本轮工作并创建一次性 Builder/Checker 子 agent，以 P 类真实产品任务
  为主、C/E/M 补充；GitHub mailbox control 仍为 Issue #260，Codex 主线永不等待。
- Zcode environment/mailbox：`zcode/docs-mirror` 已通过 PR #321 收敛掉完整 `docs` 镜像；详细
  Controller/Worker/Checker 准则只保留在该分支的 `zcode_docs/WORKING_RULES.md`。每批 runtime仍须
  live readiness，离线时一律视为 **RUNTIME UNVERIFIED**。2026-08-14 live 队列核对为 1 个
  `zcode-review`（#285，外部集成 blocker）、0 个 `zcode-ready`，其余大量交付在`codex-review`；
  Zcode不得处理后者，除非Codex退回原Issue。库存无数量目标或上限，只发布全部真实合格任务。
- Zcode intake review：PM11 #237→#245 为 repository-slice PASS；PM04 #195→#225、PM17
  #197→#215、PM15 #227→#235、PM12 #247→#259 为 RED，具体 finding 见
  `core/REVIEW_2026-08-13_ZCODE_STACKS.md`。五链 clean 合成后的 `go test -count=1 ./...`、
  `go vet ./...`、`git diff --check` PASS，但 production migration composition 仍未注册
  3001–3010。现有 intake 不阻塞 Codex 主线，也不触发 Zcode 返修等待。
- Reference 源码：忽略目录中的 Xray-core 已固定到 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，同 commit 的 Xray 26.7.28 binary 已构建并完成 config-test smoke

## 交付历史与持久证据

本节按时间保留已合并能力、裁决和验证证据，供审计与恢复，不是当前任务入口。当前活动状态和下一步只看文件顶部与“下一步”；详细领域状态回到对应 PM README/Worker note/GitHub Issue/PR，避免新 AI 从历史段落误判当前任务。

- 唯一文档入口和角色路由；
- 完整、无编号、主题化用户要求文件；
- Supervisor 防漂移摘要；
- 四角色 Skill；
- 18 个领域 PM 工作包；
- 541 个 Function ID 唯一 ownership；
- 648 条活动调用边（原始 source 641 条保持不可变；active 删除与 canonical bodyless path route 冲突的 C02-F73→C02-F02、C02-F75→C02-F02，并保留另增的 4 条 N00-F01 生产编排边、C04-F09/C04-F01/C04-F02 各自到 C04-F05 的 3 条安全 projection 边、C22-F01→C01-F10 node-source 与 C05-F02→C01-F07 production Node provider）；
- Wave 和端到端产品链；
- 7 个 Reference 的功能映射和 Manifest；
- 原始 v2.0 规划逐文件保全；
- 最终阶段性 Reviewer 全面沙盘。
- 用户新增的对话记录、防漂移、功能优先、root 开发、PM 并发和 GitHub Issue/PR 要求已进入正式文档。
- XUI Role 模型与 Session 层级已固定：Supervisor/Reviewer/PM 使用 `gpt-5.6-sol medium`，Worker 使用 `gpt-5.6-luna max`；正式 Role 每个新任务必须新建 Session，Subagent 不按 Role 管理。
- P0 Inbound 仅为 VLESS/Hysteria2；Traffic Policy/Binding 独立保存且不修改 Draft。
- PM 默认隔离；`internal/contracts/bundle` 由 PM07 唯一落盘，PM08 评审并消费，最小 contract 必须早于 PM08 Bundle Apply。
- 角色状态闭环已明确：Reviewer/PM/Worker 各自更新权属文档，Supervisor 通过 Git/PR、修改路径和验证命令抽查真实进度。
- 用户外部分流预留两个低交集 PM：PM16 `WEB-SCAFFOLD`（Issue #5）和 PM07 `BUNDLE-CONTRACT`（Issue #7）。Zcode 使用 GLM，因此对应提示词不携带 Codex 模型/reasoning 要求；Role ownership、独立 Session、文档和 GitHub 记录规则仍然适用。
- Reviewer 架构更正 PR #8 已合入 `main`（merge commit `b6cb124`），PM07 `BUNDLE-CONTRACT` 的启动门禁已满足，可以从该 commit 或更新的 `main` 开始。
- Zcode 已返回 PM16 PR #10 与 PM07 PR #12。Supervisor 已在隔离 worktree 独立复验：PM16 `npm ci`、`npm run typecheck`、`npm run build` 通过；PM07 使用 Go 1.25.0 执行 build、vet、test 通过，且 package imports 仅为 `encoding/json`、`errors`、`fmt`。
- Zcode 对 PR #10 和 PR #12 的正式评审均为 APPROVE；两项已分别通过 merge commit `4d77d59` 与 `15bc653` 合入 `main`。
- 用户指定持续采用 Zcode 实现→Zcode 评审→Supervisor 核验/合并模式，直到用户明确说结束；Zcode 可并发，最多 8 个 Session，同时继续遵守 PM 路径隔离、依赖顺序和单 PM 单 Active Worker。
- 分支泛滥确认为框架缺口：旧规则只约束创建，没有规定结束后的回收。现已补充一任务一分支一 PR、纯评审不建分支、合并后同轮删除远端 head、干净 worktree/本地分支回收、脏 worktree登记阻塞，以及每批 Zcode 前后由 Supervisor 做孤儿分支审计。
- 用户要求下一批优先交给 Zcode 承担耗 token/耗时但不需要复杂架构推理的有效工作。已准备 PR #19 Reviewer 提示词；通过后并发 PM00 C02-F02/F03/F04、PM01 N00-F01..F06、PM05 C11-F01/F02/F03/F05，三个任务路径隔离，预计总工作量超过 8 小时。
- 用户再次确认所有 Role 对各自 Docker/隔离开发环境拥有完整权限：缺少依赖、包、工具或权限时直接以 root 安装处理，不询问用户。功能开发、快速上线和鲁棒性优先，禁止在安全专项、攻击防御、权限治理或非核心最优方案上浪费时间；Supervisor 必须持续回看该红线并保持全局职责边界。
- PM00 PR #19 已通过独立 Zcode Review：APPROVE，无 Blocker/Important；build、vet、tests、consumer probe 和依赖边界通过。PR 已合入 `main`（merge commit `abc7047`），远端任务分支已自动回收，Issue #23/#24/#25 启动门禁已解除。
- 用户于 2026-08-08 明确结束 Zcode 参与。后续由 Supervisor 按正式 Codex Reviewer/PM/Worker 层级自行安排，除非用户再次明确启用 Zcode。
- Supervisor 已为 PR #29、#30、#31 分别创建新的正式 Reviewer Session；三项并行评审，不创建评审分支，也不由 Reviewer 实现修复。
- 用户补充：非 Zcode 场景下本地新对话总并发最多 2–3 个，所有正式 Reviewer/PM/Worker 对话都计入；当前已经启动的本批任务允许继续，下一批起严格执行，不再叠加高并发。
- 用户再次纠正职责边界：用户只与 Supervisor 对话，不负责批准 Reviewer/PM/Worker 的任务、工具或权限请求。下级 Role 必须自行处理普通执行问题，只向 Supervisor 返回需要全局裁决的 blocker。
- 用户明确审批路由：容器权限充足，Supervisor 能判断的事项直接批准；只有 Supervisor 拿不准、项目文档与 Reference 也无依据且确需人工产品/授权裁决时才询问用户。本次仅临时允许 Supervisor 接手两个卡住 Reviewer 的收尾，不改变 Supervisor 长期职责。
- 用户进一步明确新对话权限：Supervisor/PM 创建任何正式 Codex 新对话时，必须在创建界面将权限全部勾选为“完全访问”并在启动后验权；不能用 prompt 内的口头授权代替真实权限档位。当前 PM05/Worker 已收到停止 approval 请求与等待的纠偏指令。
- 多用户续接规则已明确：各 Linux 用户均以 root 权限参与，但使用各自独立环境、Codex 配置、凭据与 token；某用户额度耗尽后，由用户在另一用户环境创建新 Supervisor，按持久文档与 Git/PR 真实状态继续，不迁移或混用认证配置。
- 用户新增全角色文档红线：严格遵守唯一入口和角色路由，阶段性整理权属文档；可分层、去重和压缩，但不得丢失要求、事实、裁决、边界、Function/接口、证据、状态、阻塞、技术债或交接。Supervisor 负责系统核对入口、路由、摘要、状态与真实 Git/GitHub，保证新 AI 可恢复且不漂移。
- 用户再次强化 Supervisor 执行红线：同轮保存完整用户对话；功能推进绝对优先；测试只做证明当前功能的最小、最简集合；除凭据不泄露、核心状态不被错误输入破坏、危险操作明确且可恢复外，其余安全/攻击防御/合规/审计专项一律不做；所有 Role 在各自 Linux 开发容器内以 root 最高权限、完全访问开发并保留独立 Codex 环境，可自行安装/删除包和调整系统设置，无需用户批准，普通权限/环境问题不得阻塞。
- 2026-08-11 用户将正式并发更新为总数最多 5：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`，并强化全角色实现红线：当前需求和主业务链优先，最小修改、最少清晰代码、最小功能测试和最低安全边界；禁止无需求抽象/配置/扩展、过度防御、无限重试、多层异常捕获、理论校验和低概率复杂兜底；完成必须证明修改链路、调用关系和数据流闭环且未破坏主流程。Supervisor 控制 PM 生命周期并在自身上下文过载影响需求理解时持久交接后主动结束，由用户新建 Supervisor；PM 继续控制 Worker 生命周期并监督其防漂移。
- 上述框架收敛已由 PR #131 以 merge commit `4f4b3fe` 合入 `main`；正式 Reviewer 已完成并归档，远端任务分支、临时 worktree 和本地分支均已回收。规则已进入唯一入口、角色路由、交付/验收和项目 Skill，不再只依赖会话记忆。
- PM00 `C00-F02` pooled-connection foreign-key correction 已通过 PR #134 以 merge commit `41c6a80202b609fb563722e3dde14788efa570a8` 合入 `main`：production DSN 对每个物理连接启用 `foreign_keys=ON`，focused 真实 SQLite 测试证明多连接与 reopen 后 `PRAGMA foreign_keys=1`，保持既有 WAL、busy timeout、Health 和 close-on-failure 语义。Issue #130 已关闭，PR #135 以 merge commit `a250e33a4aaf4721e42643b94406b2030735ab04` 完成 PM00 状态收口，PM00/Worker Session、任务分支和 worktree 已回收；C01-F06 前置阻塞已解除。
- PM02 `C01-F06 NodeRepo.Create` 已通过 PR #138 以 merge commit `85be43117c034f80844aed949eea9ad09fd40b9c` 合入 `main`：交付最小 Node entity、version `2002/create_nodes` provider、immediate credential RESTRICT FK/index，以及 caller-owned DB + injected TxRunner 的单事务 Create。首轮唯一冗余 helper finding 已窄修复，terminal Standards/Spec/Fowler 为 0/0/0；Supervisor fresh focused test 与 7-path audit 通过。Issue #136 已关闭，PR #139 以 merge commit `7d69a50f48e658a0d0da041d11700f7a04c5260b` 完成状态收口，PM02/Worker Session、分支和 worktree 已归档或回收；production composition 明确留给后续 C00-F03。
- PM00 `C00-F03` nodes migration composition correction 已通过 PR #142 以 merge commit `3a553cfd50896a9ed83e5bfca789408a1e98584c` 合入 `main`：既有 `RunControllerMigrations` 在 credentials 后显式 append nodes `Definitions()`，继续使用唯一 Migrator；真实 RED→GREEN证明 production composition 创建 nodes schema 并记录 2001/2002 metadata。PM review 发现并窄修复两处仍假设 2001-only 的旧测试期望，terminal Standards/Spec 为 0/0；Supervisor fresh focused composition test通过。Issue #140 已关闭，PR #143 以 merge commit `fa04df52616ce5782306463de52094c768497876` 完成状态收口，PM00/Worker Session、分支和 worktree 已归档或回收。
- Role lifecycle truth 已由 PR #149 以 merge commit `5f3554ab4c6193e3ec7a30ab6820f34b66b31697` 合入：只有正式 Session 独立可见、可恢复且状态为 `active` 才算 Active；PM必须 bounded wait并管理Worker启动/停止/替换，Supervisor只管理PM生命周期并消费PM短证据，不以worktree/diff/process替代Session或越级管理Worker。
- PM02 `C01-F61` narrow correction 的真实合同已由 Reviewer PR #151 以 merge commit `518af63e7e2a57bd58f4fdead4cbbe79f7856f4c` 冻结：当前 production migrations与modernc v1.54.0的immediate `ON DELETE RESTRICT` 返回 `*sqlite.Error` code `1811` 与 exact message，而不是787。产品 PR #152 以 merge commit `37bf804d4cfe468c81653469777be4d4d3732d5e` 合入 exact type+code+message classifier并保留driver cause、not-found、单TxRunner/rollback和caller-owned DB语义；Supervisor合并后focused Delete PASS。Issue #145已关闭，PR #153以merge commit `5f778c5daabfcf18339bc156ef7238a4693c70b0` 完成PM closeout，全部正式Roles、worktrees和task branches已回收。
- PR #29 与 PR #31 已完成独立复审并分别以 merge commit `5b1e653`、`b83cca1` 合入 `main`；合并后的 `go test -count=1 ./...` 通过，远端 head、本地分支和干净 worktree 已同轮回收。
- PR #30 第一轮 findings 已修复，但第二轮复审发现 C11-F05 数字 token 未做无精度损失的 canonicalization，以及可选 Profile Name 进入 semantic fingerprint；已回到原 PM05/Worker 会话做最小修复。
- PR #30 后续 oversized exponent 与证据漂移均已修复；最终 Reviewer 对 `3314dc9` 实质结论 APPROVED、0 findings。GitHub 因 reviewer 与 PR 作者同为 `wcyws` 拒绝原生 APPROVE 状态，Review #4888128256 以锚定 head 的 COMMENT 记录实质批准。
- PR #30 已以 merge commit `71f45f8` 合入 `main`；合并后 `go test ./... -count=1` 的 7 个实际包全部通过。远端任务分支、本地分支和 3 个干净 PM/Worker/Reviewer worktree 已同轮回收。
- PM02 `C04-F06/C04-F07` 已落地 AES-256-GCM SecretCodec 与 PM03 可消费的内存态 `CredentialRef/AuthMaterial` 边界；PR #40 以 merge commit `7219e64` 合入 `main`，合并后 `go test ./... -count=1` 的 8 个实际包全部通过。Worker issue #39 已关闭，PM02 tracking #38 保持开放；远端任务分支、本地分支和 3 个干净 PM/Worker/Reviewer worktree 已同轮回收。
- 历史已完成 Worker issues #23/#24/#25 已按真实合并状态关闭，修复 GitHub 生命周期漂移。
- PM08 `N04-F01` 已通过 PR #43 以 merge commit `e25b107` 合入 `main`：`TestConfig(binary, configPath)` 使用参数数组执行官方 `xray run -test -c <config>`，保留 stdout/stderr、启动状态与退出码，并稳定分类 exit 23、其他非零和 missing binary。Worker issue #42 已关闭，tracking #41 保持开放；合并后 `go test ./... -count=1` 全部通过。
- PM00 `C01-F01` 已通过 PR #46 以 merge commit `4d1e448` 合入 `main`：Controller migration core 唯一拥有 `schema_migrations`，按版本顺序幂等应用领域 migration，并保证单项 schema 变更与版本记录同事务。Worker issue #45 已关闭，tracking #17 保持开放；合并后全量测试通过。
- PM00 `C01-F05` 已通过 PR #49 以 merge commit `fb16e66` 合入 `main`：Controller DB Health 在同一固定连接核验 WAL、正数 busy timeout，并以事务内 `user_version` 读写探针证明可写后完整回滚；稳定错误码为 `controller.db_unhealthy`，保留 phase 与底层 cause。Worker issue #48 已关闭，tracking #17 保持开放；Supervisor 合并前 focused ×100、race、vet、全量测试以及合并后全量测试均通过。
- PM00 `C00-F02` 已通过 PR #51 以 merge commit `632f94a` 合入 `main`：`OpenControllerDB` 设置 WAL，通过 DSN 为每个物理连接设置 busy timeout，再调用唯一 Health seam；任一步失败均关闭新 DB并返回保留 cause 的 `DB_OPEN_FAILED`。任务 issue #50 已完成，tracking #17 保持开放；Supervisor 合并前 focused ×100、race、全仓 vet/测试及合并后全量测试均通过。
- PM00 `C01-F02` 已通过 PR #53 以 merge commit `9f94a44` 合入 `main`：统一 transaction runner 单次 begin，成功才 commit，错误与取消均 rollback，保留 callback/rollback/commit cause，panic rollback 后原值重抛，并记录唯一 `tx_id` 与耗时。Worker issue #52 已关闭，tracking #17 保持开放；Supervisor 合并前 focused ×100、race、全仓 vet/测试及合并后全量测试均通过。
- PM01 `N03-F01` 已通过 PR #56 以 merge commit `b32eccc` 合入 `main`：Node 本地 SQLite 采用 WAL，DSN 对每个物理连接设置精确 5 秒 busy timeout，返回前在真实连接验证策略，失败关闭新 DB并保留 phase/path/cause。Worker issue #55 已关闭，tracking #21 保持开放；Supervisor 合并前 focused ×100、race、全仓 vet/测试及合并后全量测试均通过。
- PM01 `N03-F02` 已通过 PR #58 以 merge commit `a22a47d` 合入 `main`：唯一 Node migration runner 独立拥有 Node `schema_migrations`，v1 `create_node_meta` 只创建 metadata 与 `node_meta` 两张表，definition 写前校验，schema/version record 同事务，重跑幂等、冲突稳定失败、回滚后可重试，并保留 nil/closed DB cause。Worker issue #57 已由 PR 关闭，tracking #21 保持开放；Standards/Spec 均为 0 findings，Supervisor 合并前 focused ×100、race、全仓 vet/测试以及合并后全仓 vet/测试均通过。
- PM01 `N03-F04` 已通过 PR #60 以 merge commit `392b075` 合入 `main`：DB-bound `MetaRepository.GetMeta(key)` 对 exact 非空 key 严格只读查询 `node_meta` 并逐字节返回值，missing 可经共享 `ErrNotFound` 区分，invalid/nil/closed/SQL 失败保留结构化诊断与底层 cause，不 open/migrate/close/write。Worker issue #59 已由 PR 关闭，tracking #21 保持开放；Standards/Spec 均为 0 findings，Supervisor 合并前 focused ×100、race、全仓 vet/测试以及合并后全仓 vet/测试均通过。
- N03-F01 的 root 基线测试可移植性已通过 PR #62 以 merge commit `0cae142` 修复：失败输入改为 root 与普通用户都会真实失败的只读 SQLite URI，不使用 UID skip；结构化错误 helper 精确比较 event/phase/path。Issue #61 已关闭，Function 完成数不变；Supervisor 独立验证 focused ×100、race、全仓 vet/测试及合并后全仓 vet/测试均通过，PM/Worker task、远端 head、本地分支和 worktree 已回收。
- PM08 `N08-F02` 已通过 PR #64 以 merge commit `cab5c67` 合入 `main`：`BundleTargetValidator` 按 schema、非空 Node ID、A/B Slot 顺序校验后只读一次固定 `node.id`，exact match 本机身份；typed-nil reader 安全失败，Meta reader/closed DB cause 保持 `errors.Is`/`errors.As` 链，且不读取 payload、不修改 manifest/Meta/Slot。Issue #63 已关闭；Standards/Spec 均为 0 findings，Supervisor 合并前 focused ×100、race、全仓 vet/测试以及合并后全仓 vet/测试均通过。生产生命周期写入 `node.id` 仍是后续 provider blocker。
- PM01 `N03-F05` 已通过 PR #67 以 merge commit `b2155b0` 合入 `main`：`MetaRepository.SetMeta(key,value)` 使用单条 SQLite UPSERT 原子插入/更新 value 与 `updated_at`，保留合法 key/value 原始字节并允许空 value；invalid/unavailable/SQL cause 可区分且诊断不泄漏 value，失败不留下新行或破坏旧行。Issue #66 已关闭；Standards/Spec 均为 0 findings，Supervisor 合并前 focused ×100、race、全仓 vet/测试以及合并后全仓 vet/测试均通过。该 generic provider 不等于 `node.id` production writer 已完成。
- PM01 既有 `N00-F01` 合同已通过 PR #70 以 merge commit `918106f` 完成纠偏：`InitNode` 在写入前 exact 校验 Node ID，按 detect→目录→state DB open/migrate/get-or-set/close→agent→units 编排，same-ID 重放幂等、different-ID 冲突不覆盖，并由真实 `xnode init --json` 与兼容 `bootstrap` CLI 提供生产入口。Issue #69 已关闭；Standards/Spec 均为 0 findings，Supervisor 合并前 install/CLI focused ×100、race、source audit 22/22、hash、全仓 vet/测试以及合并后全仓 vet/测试均通过。该纠偏不重复增加 Function 或 points，总数保持 541 / 1598；`node.id` production writer blocker 已解除。
- Stage Reviewer 已通过 PR #71 以 merge commit `3ea88a5` 冻结 PM08 `N08-F01 InspectBundle(path)` 为下一唯一切片：复用 PM07 Bundle v1 codec、现有 N08-F02 validator 与 PR #70 production `node.id` writer，只读取并完整解码真实本地 Bundle wire file，不吞并 target validation、Slot、staging、IPC 或完整 Apply。Supervisor 独立纠正 Manifest descriptor 携带 opaque RawMessage 且仅浅复制的事实后，fresh 通过 source audit 22/22、23 个 hash、ownership 541/541、1598 points、edges 645/645、全仓 vet/测试；计数与调用边不变。
- PM08 `N08-F01` 已通过 PR #73 以 merge commit `b10cf67` 合入 `main`：`InspectBundle(path)` 对 exact 非空路径执行单次 `os.ReadFile`，通过 public `bundle.Bundle` JSON contract 完整解码并返回 shared shallow-copy `Manifest`，保留 opaque RawMessage；path/read/decode error 保持 stable event/op/code/phase/cause，target validation 仍显式属于 N08-F02。Issue #72 已关闭；PM 最终 Standards/Spec 0/0，Supervisor fresh 通过 focused ×100、race、4-path 审计、22/22、23 hash、541/1598/645、全仓 vet/测试及合并后全仓 vet/测试。该既有 3-point Function 不重复增加总数，N02-F09、N08-F03..F08、Slot、IPC 与完整 Apply 仍未完成。
- Stage Reviewer 已通过 PR #74 以 merge commit `2b09c5b` 冻结 PM02 `C01-F57 CredentialRepo.Create` 为下一唯一切片：只保存 SecretCodec 输出的 opaque ciphertext，复用 PM00 DB/migration/transaction core，并携带不可分离的 `SSHCredential` persistence entity 与 version 2001 credentials migration provider；duplicate ID 使用单条 `ON CONFLICT(id) DO NOTHING` 稳定映射 conflict，nil/typed-nil dependency安全失败，其余 transaction failure保留 cause。Supervisor 修正 tx error可实现性、duplicate机制与 PM08 chronology 后，fresh 通过 22/22、23 hash、541/1598/645、全仓 vet/测试；计数不变。
- PM02 `C01-F57` 已通过 PR #76 以 merge commit `cf39c09` 合入 `main`：新增 ciphertext-only `SSHCredential` persistence entity、version 2001 `create_ssh_credentials` domain migration 与显式 TxRunner repository Create；单次 `ON CONFLICT(id) DO NOTHING` 稳定拒绝 duplicate overwrite，UTC timestamps、typed-nil、context/closed/callback/commit、exact diagnostics/cause 和 bytes isolation 均有真实 SQLite/重开证据。Issue #75 已关闭；首审 1 minor + 3 important 及 Supervisor 追加证据均由同一 Worker修复，最终 Standards/Spec 0/0。Supervisor fresh 通过三包×100、race、8-path、22/22、23 hash、541/1598/645、全仓 vet/测试及合并后全仓 vet/测试；既有 2-point Function 不重复增加总数。
- Stage Reviewer 已通过 PR #77 以 merge commit `454a37e` 冻结 PM00 `C00-F03 RunControllerMigrations(ctx, db)` 为下一唯一切片：在 app composition root显式聚合当前真实 non-empty credentials `Definitions()`并消费唯一 Migrator；ctx仅为调用期plumbing，不新增可配置provider/registry/entrypoint，逐类保留现有 migration错误与 nil/empty report语义。Supervisor 修正接口措辞、错误分类和重跑验收后，fresh 通过22/22、23 hash、541/1598/645、全仓 vet/测试；计数不变，真实 Controller process entrypoint仍未完成。
- PM00 `C00-F03` 已通过 PR #79 以 merge commit `2710613` 合入 `main`：`app.RunControllerMigrations(ctx, db)` 每次构造 fresh local definitions、显式聚合 credentials v2001 provider并调用唯一 Migrator；START每次一次、DONE仅成功，nil ctx只供logger临时Background且原值传core，所有report/error/DB ownership语义保持。Issue #78已关闭；两轮评审与6个threads修正文档状态、raw cause证据和handoff层级，最终 Standards/Spec 0/0。Supervisor fresh通过focused×100、race、4-path、22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试；既有3-point Function不重复增加总数。
- Stage Reviewer 已通过 PR #80 以 merge commit `c87a1eb` 冻结 PM02 `C01-F58 CredentialRepo.Get` 为下一唯一切片：只读复用现有 Repository、credentials v2001 schema 与 C01-F57 Create，直接消费 caller-owned DB且不使用 transaction；精确区分 invalid/unavailable/not-found/query/timestamp failure，返回独立 ciphertext bytes 与 UTC timestamps，并以真实 Create→关闭→重开→Get 证明持久化边界。Supervisor 修正 SQLite `query_only` 连接范围、timestamp cause 表述和 C00-F03 状态漂移后，fresh 通过 22/22、23 hash、541/1598/645、全仓 vet/测试及合并后全仓 vet/测试；计数不变，不吞并 C04-F04 ResolveAuth。
- PM02 `C01-F58` 已通过 PR #82 以 merge commit `f0138b8` 合入 `main`：`CredentialRepo.Get` 在 caller-owned DB 上执行单条固定七列参数化查询，不使用 TxRunner 或任何写/迁移/DB lifecycle，返回独立 opaque ciphertext 与 UTC timestamps，并稳定区分 invalid/unavailable/not-found/context/query/timestamp errors及其 causes。初审 1 项历史 Standards chronology 与 3 项 Spec evidence均由同一 Worker修复；Supervisor 独立追加 nil receiver证据后再次由同一 Worker修复，5/5 threads 全部 resolved，最终 Spec 0/current actionable Standards 0。Supervisor fresh通过focused×100、race、22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试；Issue #81已关闭，既有2-point Function不重复增加总数。
- Stage Reviewer 已通过 PR #83 以 merge commit `bb61800` 冻结 PM02 `C04-F04 ResolveAuth` 为下一唯一切片：依次消费 C01-F58 Get 与 C04-F07 Decode，返回现有 `AuthMaterial` 且 Password/PrivateKey只填一项；PM03 transport边界未来构造 signer，PM02禁止引入 SSH library或第二套 SSHAuth。Supervisor 复审修正 caller-side integration解释、Reviewer/PM任务边界和完成状态后，最终 Standards/Spec 0/0；fresh通过22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试，计数不变。
- PM02 `C04-F04` 已通过 PR #85 以 merge commit `04cd6b6` 合入 `main`：`AuthResolver` 以窄 `CredentialGetter` 依次读取 opaque credential、校验 username/kind、调用现有 SecretCodec Decode并返回只填 Password或PrivateKey一项的 caller-owned `AuthMaterial`；getter/codec errors原样保留，无DB写、transaction、cache、SSH或secret日志。PM首审2项handoff文档漂移、Supervisor追加1项PM状态真实性均由同一Worker修复，3/3 threads resolved，最终 Standards/Spec 0/0。Supervisor fresh通过focused×100、race、22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试；Issue #84已关闭，C03-F06/C05-F02与PM03 signer仍未完成。
- Stage Reviewer 已通过 PR #86 以 merge commit `34dfc2e` 冻结 PM02 `C04-F05 MaskCredential` 的跨 PM/API seam：唯一 `CredentialView` 只含 `name/type/updated_at`，不含 ID、username、secret/ciphertext或createdAt；PM02 owns projection，未来 PM00 common serializer只负责 envelope。Supervisor确认本次 Reviewer只解决真实 ownership/ID whitelist歧义，不形成逐Function gate，并将 caller-side要求收敛为可等价组织的真实 serializer compatibility evidence；最终 Standards/Spec 0/0，fresh通过22/22、23 hash、541/1598/645、全仓vet/测试。
- PM02 `C04-F05` 已通过 PR #88 以 merge commit `01474d4` 合入 `main`：新增唯一三字段 `CredentialView{name,type,updated_at}` 与无error、无副作用的 `MaskCredential` 纯投影；包外测试将真实输出交给 PM00 `WriteAPIResult`，验证success envelope及 forbidden字段/值均不出现，未实现或fake C04-F08/C02-F73。PM与Supervisor发现的3项均为handoff chronology/status并由同一Worker修复，3/3 threads resolved，最终 Standards/Spec 0/0。Supervisor fresh通过focused×100、race×100、22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试；Issue #87已关闭。
- PM02 `C04-F08` 已通过 PR #90 以 merge commit `051066a` 合入 `main`：`CredentialReader.GetCredential` 复用唯一 C01-F58 getter与 C04-F05 MaskCredential，exact传递context/ID、原样返回 repository error、失败zero view，且无DB lifecycle/write/tx/cache/log/HTTP/SSH；包外真实链覆盖Create→reopen→GetCredential→serializer与closed-DB repository error identity。PM首审3 Standards/2 Spec均由同一Worker修复，4/4 threads resolved；Supervisor最终 Spec 0/actionable Standards 0，并接受非阻塞test-helper duplication不扩scope。Fresh通过focused×100、race×100、22/22、23 hash、541/1598/645、全仓vet/测试及合并后全仓vet/测试；Issue #89已关闭，C02-F73仍未完成。
- Stage Reviewer 已通过 PR #91 以 merge commit `61b308c` 裁决 C02-F73 的真实 ownership/API/call-edge 冲突：active owner 维持 PM02；canonical `GET /api/v1/credentials/{id}` 只通过 Go 1.25 `r.PathValue("id")` 提供 logical `credential_id`，不得制造 GET body或 fake/no-op DecodeJSON，因此 active `C02-F73→C02-F02` 删除，直接 callees 精确为 C04-F08/C02-F03。source planning 641 edges与22/22/23 hashes不变；active总量精确为541 Functions/1598 points/644 edges。最终 Standards/Spec 0/0，Supervisor 合并后全仓 vet/测试通过；C02-F73 现可启动，router/process仍是后续未完成项。
- PM02 `C02-F73` 已通过 PR #93 以 merge commit `5757fb5` 合入 `main`：isolated credential GET handler只取 `r.PathValue("id")` 与原 request context，精确调用现有 C04-F08 reader并经 C02-F03 context-aware serializer输出三字段 `CredentialView`；不读body/query，不越过service访问repository，不注册router/process。reader与writer双cause、nil/typed-nil、取消、request-id、稳定错误映射、replay/read-only及真实Create→reopen→handler证据均覆盖。PM首审1项状态P2与Supervisor追加2项P3 smell均由同一Worker修复，3/3 threads resolved，最终 Standards/Spec/smells 0/0/0。Supervisor exact-head通过focused×100、race、22/22、23 hash、541/1598/644、全仓vet/测试及合并后全仓vet/测试；Issue #92已关闭，router/process与其余credential CRUD仍未完成。
- PM02 `C01-F60` 已通过 PR #95 以 merge commit `328d539` 合入 `main`：`CredentialRepo.List(ctx)` 使用固定七列无参数查询并按ID升序返回既有entity，empty为非nil空slice，opaque ciphertext逐项独立，RFC3339Nano timestamps转UTC；caller-owned DB、无tx/write/migration/lifecycle，nil/cancel/closed/query/scan/iteration/timestamp failure均保持stable diagnostics/cause且无partial rows。真实Create多条→close/reopen→List与controlled driver覆盖完整边界。PM首审2项docs P2、Supervisor overlap P2及后续thread-count/chronology漂移均由同一Worker修复，live 3/3 threads resolved；最终 Standards/Spec 0/0。Supervisor exact-head通过focused×100、race、22/22、23 hash、541/1598/644、全仓vet/测试及合并后全仓vet/测试；Issue #94已关闭，C04-F09/C02-F71仍未完成。
- Stage Reviewer 已裁决 C04-F09 的真实 entity→view/provider 冲突：C01-F60 按 deterministic ID order 返回 `[]SSHCredential` entities，而 C04-F09/C02-F71 要求 masked `[]CredentialView`；唯一现有 projection 是 C04-F05 `MaskCredential`。active catalog 因此新增 direct `C04-F09→C04-F05` 并同步双方 caller/callee lists，active edges 644→645；source planning 641 edges及22/22/23 hashes保持不变。冻结实现边界仅为按 repository 顺序逐项调用现有 pure projection，保持 order/read-only/error，不得返回或复制 entity projection，也不得暴露 ID、username、ciphertext/secret、createdAt。本次 Reviewer 因真实 catalog/provider 矛盾介入，不形成逐 Function gate。
- Role Session/路由系统收敛已通过正式 Reviewer PR #99 以 merge commit `2594af91b403d447d2a41c163a11ec8feca8b8dc` 合入：正式 Role 必须是独立可见可恢复的新 Codex Session，Subagent 不得冒充；该次收敛采用的历史总并发 3 规则已于 2026-08-11 被用户更新为 `1 Supervisor + 最多 2 PM + 每 PM 最多 1 Worker`、总数最多 5；PM 负责 review/返修/Ready handoff，Supervisor 负责独立 gate/merge/recovery；Ready 过渡态以 `core/STATUS.md` exact head、live PR metadata 和 PR 分支 README 交叉核对。
- PM02 `C04-F09` 已通过 PR #98 以 merge commit `f8c992df567f6ab6e2a53656cb59f7fe6e3fe62c` 合入 `main`：`CredentialListReader.ListCredentials(ctx)` 精确传递 context，按 C01-F60 deterministic order读取 entity并逐项复用唯一 C04-F05 `MaskCredential`，返回 fresh/non-nil-empty 三字段 views；error identity/cause原样保留且失败无 partial output，nil/typed-nil安全，无 DB/write/transaction/migration/codec/HTTP/SSH/cache/log lifecycle。PM terminal Standards/Spec/smells 0/0/0、2/2 threads resolved；Supervisor exact-head diff/允许路径/契约核对与最小 C04-F09、ResolveAuth/GetCredential dependency功能测试通过，合并后同组最小 focused回归通过。Issue #97关闭，PR #100 完成 PM README/tracking收口，所有任务分支/worktree/Role Session已回收。
- PM02 `C02-F71` 已通过 PR #102 以 merge commit `a7c3bc55e318dbaf0575b1d3b18eed3c336941a6` 合入 `main`：bodyless list handler 精确传递 request context到 C04-F09，成功与空列表均经既有 C02-F03 context-aware serializer输出，nil结果稳定为 JSON `[]`，service/writer cause保持既有语义；未注册 router/process或扩张其他 CRUD。PM fixed-head Standards/Spec 0/0；Supervisor 仅执行 diff/授权路径/契约检查和单次 credential HTTP focused测试，合并后同一最小测试通过。Issue #101关闭，PR #103 完成 PM README/tracking收口，全部任务分支/worktree/Role Session已回收。
- Stage Reviewer 已在 issue #104 裁决 C04-F01 的 ID/return/projection 冲突：request 仍只有 name/type/username/secret，C04-F01 service 生成 opaque ID，再经 C04-F06 Encode→C01-F57 Create→C04-F05 MaskCredential 返回唯一三字段 `CredentialView`；C01-F57 仍只接收 exact caller ID 并生成 UTC timestamps，C02-F72/common serializer 不接收或过滤 entity。active catalog 新增 C04-F01→C04-F05 并同步 caller/callee/output，edges 645→646；immutable source planning 仍为 641 edges/22 audits/23 hashes。本裁决只解除 Worker 前 blocker，不实现 C04-F01/C02-F72/router/process。
- PM02 `C04-F01` 已通过 PR #107 以 merge commit `d7fb6d4b58ae96c99dd52090bf2ada2e11ed1c40` 合入 `main`：四字段输入先校验，再由 service生成 opaque ID，严格执行 Encode→Create→MaskCredential并返回三字段 `CredentialView`；无效输入与依赖错误在副作用前短路，cause保持可观察且诊断不泄露 credential material。PM fixed-head Standards/Spec 0/0；Supervisor仅执行四路径/契约检查和单次 focused TestCredentialCreator，合并后同一最小测试通过。Issue #106关闭，PR #108 完成 PM README/tracking收口，全部任务分支/worktree/Role Session已回收。
- PM02 `C02-F72` 已通过 PR #110 以 merge commit `8b8c65ab428db44e27804933e5d0d543725563ad` 合入 `main`：HTTP adapter经既有 DecodeJSON读取精确四字段 DTO，将 exact request context和单次 CreateCredential调用交给 C04-F01，再由 context-aware serializer输出三字段 `CredentialView`；bad JSON/validation/service/writer错误保持既有映射与 cause，不接触entity或MaskCredential，不注册router/process。初审唯一 Standards P2为README历史块归属漂移，由同一Worker纯文档修复，terminal Standards/Spec 0/0；Supervisor单次 focused create/get/list测试通过，合并后同一最小测试通过。Issue #109关闭，PR #111 完成状态收口，全部分支/worktree/Role Session已回收。
- PM02 `C01-F59` 已通过 PR #113 以 merge commit `613a39b24411d4547847b10e9d9bde53074a0263` 合入 `main`：caller-owned DB + TxRunner事务内读取原CreatedAt，只更新name/kind/username/encrypted_secret与repository-owned UTC UpdatedAt，ID/CreatedAt保持；缺行稳定not-found，callback/commit失败回滚且保留cause。PM Standards/Spec 0/0，局部事务测试重复P3因单Function/no-expansion裁决为非行动项；Supervisor单次focused Update测试通过，合并后同一最小测试通过。Issue #112关闭，PR #114完成状态收口，全部分支/worktree/Role Session已回收。
- Stage Reviewer 已在 issue #115 裁决 C04-F02 output/projection/invalidation 冲突：optional name/type/username/secret patch 先 Get，secret absent 保留 ciphertext、present 非空则 Encode，再 Update 并用唯一 C04-F05 MaskCredential 返回三字段 `CredentialView`；active catalog 新增 C04-F02→C04-F05，edges 646→647，immutable source 保持 641/22/23。C04-F02 禁止 fake/direct SSH pool call；真实失效只经未来 credential event-source→C00-F08→C05-F03，当前是明确 integration blocker。本裁决不实现产品代码、C02-F74、event source、C05-F03、C00-F08、router/process 或其他 Function。
- PM02 `C04-F02` 已通过 PR #118 以 merge commit `dc3458227f1b641f70db88d54c5451aebe92433f` 合入 `main`：optional patch 严格执行 Get→optional Encode→Update→MaskCredential，secret 缺省保留原 ciphertext、present 非空才编码，最终只返回唯一三字段 `CredentialView`；失败无 partial view/非法写入，credential material 不进入 view 或 diagnostics。PM terminal Standards/Spec/smells 0/0/0；Supervisor exact-head 只执行四路径/契约检查、gofmt/diff-check 和单次 focused `TestCredentialUpdater`，合并后同一最小测试通过。Issue #117 关闭，PR #119 完成 PM README/tracking 收口，全部任务分支/worktree/Role Session 已回收。SSH invalidation/event-source、C00-F08/C05-F03、C02-F74、HTTP/router/process 和其他 CRUD 仍未实现或伪造。
- PM02 `C02-F74` 已通过 PR #123 以 merge commit `12c259102ccb52a552f9e5f48a92c3e48a55f870` 合入 `main`：HTTP adapter 解码四字段 optional patch、只取 path ID与 exact request context、单次调用 C04-F02，并经既有 context-aware serializer返回唯一三字段 `CredentialView`；present secret 使用 fresh bytes，omitted/null保持nil，unknown-key与 primary/writer cause沿用既有 common语义。PM terminal Standards/Spec/smells 0/0/0并拒绝越过最小测试预算的排列扩张；Supervisor exact-head只执行四路径/契约/gofmt/diff-check与单次 focused `TestHandleUpdateCredential`，合并后同一最小测试通过。Issue #122关闭，PR #124完成PM README/tracking收口，全部任务分支/worktree/Role Session已回收；router/process、SSH invalidation/event-source和其他CRUD仍未实现。
- PM02 `C01-F61` 已通过 PR #126 以 merge commit `5b7f571219143f7dc7d93d1cd9d8b40508b90025` 合入 `main`：caller-owned DB + 既有 TxRunner上验证 exact ID、一次 WithTx/一次参数化 DELETE、RowsAffected-zero not-found、target-only close/reopen persistence与begin/delete/commit cause/rollback边界。首审唯一 Standards docs-truth finding由同一Worker纯文档修复，terminal Standards/Spec 0/0；Supervisor exact-head只执行四路径/契约/gofmt/diff-check与单次 focused `TestCredentialRepositoryDelete`，合并后同一最小测试通过。Issue #125关闭，PR #127完成PM README/tracking收口，全部任务分支/worktree/Role Session已回收。C04-F03/CREDENTIAL_IN_USE/reference lookup/C02-F75未实现或伪造。
- PM02 `C04-F03` 已通过 PR #156 以 merge commit `bbe16648066c3ddc1bd55420f216a2766a12edb9` 合入 `main`：valid path精确一次调用现有 C01-F61 repository Delete并返回最小 `DeleteReport{ID}`；仅 repository `CodeConflict` 映射为 service `CREDENTIAL_IN_USE` 且保留 repository/driver cause，其余 repository error exact identity passthrough，invalid/dependency不调用repository。PM terminal Standards/Spec 0/0；Supervisor fixed-head只读两轴审查发现的唯一 docs权属P2由同一Worker单行修复，final gate与合并后单次 focused `TestCredentialDeleter`通过。Issue #155关闭，PR #157完成PM02 docs closeout，Worker/PM Sessions、worktrees及本地/远端任务分支均已归档或回收；未启动C02-F75/HTTP/router/process/SSH或相邻Function。
- PM02 `C02-F75` 已通过 PR #162 以 merge commit `d4555de64bea562e2d150562bd86273a5a7edd02` 合入 `main`：canonical bodyless `DELETE /api/v1/credentials/{id}` 只读取 exact `r.PathValue("id")`/request context并精确一次调用C04-F03，success/error经既有context-aware C02-F03 serializer与typed `DeleteReport` envelope，service/writer双cause沿用`joinErrors`；不读取body/query、不访问repository/SQLite、不重复`CREDENTIAL_IN_USE`分类。PM terminal Standards/Spec 0/0；Supervisor exact-head与合并后focused `TestHandleDeleteCredential`分别PASS。Issue #161关闭，PR #163完成PM02 docs closeout，Reviewer/PM/Worker Sessions、worktrees及本地/远端任务分支均已归档或回收；用户可访问REST仍受C02-F01 router/process composition阻塞。
- PM00 `C02-F01` 已通过 PR #166 以 merge commit `a8cfd342bc1d49b437b570297ddf486ecc36aa96` 合入 `main`：`BuildRouter(Services)` 只组合五个既有 credential service seams 与 caller-owned SPA handler，注册 exact GET/POST collection、GET/PATCH/DELETE item routes，隔离 `/api/v1/` 与 SPA fallback，并仅记录一次 `HTTP_ROUTER_BUILT route_count=6`。PM fixed-head与Supervisor独立两轴审查均为 Standards 0 / Spec 0；Supervisor exact-head及合并后focused `TestBuildRouter`均PASS。Issue #165关闭，PR #167完成PM00 docs closeout，PM/Worker Sessions、worktrees及本地/远端任务分支均已归档或回收。该交付只返回 injected `http.Handler`，不代表真实服务、SPA文件、HTTP server或process已启动。
- PM00 `C00-F04` 已通过 PR #173 以 merge commit `3c082ee6f30def67a11634566a33f0375f5a8a24` 合入 `main`：`BuildController(Dependencies)` 在 caller-owned 已迁移 DB 上构造唯一 transactor/repository 与五个真实 credential services，保留 injected SPA、HTTPServer 与 NodePollingScheduler seams，且不调用 BuildRouter/server/polling、不接管 DB lifecycle。PM 与 Supervisor fixed-head Standards/Spec 均为 0/0；Supervisor 合并后 focused `TestBuildController` PASS。Issue #172关闭，PR #174以 merge commit `42249c76532291e0731ef9989f3f207ecca13093` 完成 PM00 docs closeout，PM/Worker Sessions、worktrees及本地/远端任务分支均已归档或回收。下一依赖仍是 PM09 real C22-F01 provider；C00-F05 与用户可访问 REST/process 闭环仍未完成，禁止 production no-op polling。
- PM02 `C01-F10` 已通过 PR #179 以 merge commit `1ed1cb8d81fee7e0c7086650214498411d265900` 合入 `main`：`NodeRepo.List(ctx, NodeFilter{})` 从 caller-owned migrated DB 直接固定七列读取全部 Node，按 ID 升序、empty non-nil，失败保持 `NODE_REPO_LIST` cause 且无 partial rows；无 transaction/migration/lifecycle/credential/telemetry/polling。PM terminal Standards/Spec/Fowler 与 Supervisor Standards/Spec 均为 0；Supervisor 合并后 focused `TestRepositoryList` PASS。Issue #178关闭，PR #180以 merge commit `1586796cd3728c2f5b1da2afbb0c590a2fec029c` 完成 PM02 docs closeout，PM/Worker Sessions、worktrees及任务分支均已归档或回收。该交付只关闭 C22-F01 的 node-source leaf，不代表 polling ready。
- C05-F01 transport contract 已由 Reviewer PR #182 以 merge commit `5d46a12f21136439efca1868211b8181b262fb63` 冻结：PM03 下一唯一切片使用 `golang.org/x/crypto/ssh v0.53.0`、`net.Dialer.DialContext`、`ssh.NewClientConn`、mandatory injected host-key verifier、PM03-owned signer construction 与 caller-owned idempotent `SSHConnection`；稳定保留 `SSH_DNS/SSH_CONNECT/SSH_AUTH` cause。C05-F01 不启动 keepalive，不实现 pool/C05-F02/C05-F04/Run/SFTP/bootstrap；Reviewer Session/branch/worktree已归档或回收。
- PM03 `C05-F01` 已通过 PR #185 以 merge commit `b07575281965d76ee546663eb0b81b2e710101c4` 合入 `main`：新增 context-aware DNS/TCP + authenticated SSH Dial、mandatory injected host-key verifier、password/private-key auth、稳定 `SSH_DNS/SSH_CONNECT/SSH_AUTH` cause与 caller-owned concurrent-safe/idempotent `SSHConnection`，直接依赖固定为 `golang.org/x/crypto v0.53.0`；不含 keepalive、pool、Run/SFTP/bootstrap或相邻Function。PM与Supervisor fixed-head Standards/Spec最终均为0/0；Supervisor merged-main `go test -count=1 ./internal/controller/sshtransport` PASS（0.241s）。Issue #184关闭，PR #186以merge commit `d644e22186ce850d344b3375c30beb60d5d5723a`完成PM03 docs closeout，PM/Worker Sessions、worktrees及本地/远端任务分支均已归档或回收。C05-F02仍受production Node endpoint、CredentialRef、host-key trust source与pool ownership合同阻塞。
- C05-F02 dependency review Issue #188 / PR #189 已合入并增加真实 `C05-F02→C01-F07`；C01-F07 随后已由 PR #191 合入。2026-08-13 post-C01-F07 Reviewer 复核确认下一唯一 implementation leaf 是 PM03 `C05-F03 CloseConnection(nodeID)` 的 exact per-node atomic eviction/idempotent Close；C05-F02 仍不得启动，必须先由用户裁决 Node 首次 host-key enrollment 与 key/endpoint 变化后的 re-accept 规则。pool/keepalive/context/concurrent miss/whole-pool lifecycle只冻结现有需求可证明的 ownership，禁止发明策略。详见 `core/REVIEW_2026-08-13_C05_F02_POST_C01_F07.md`。

完整结论见 `docs/core/READINESS.md`。

## 下一步

1. 每个新 Supervisor 对话默认只管 Codex；仅从历史看到 Zcode 不触发 live 管理。用户在当前对话自然
   提出安排、检查、继续、验收或收口 Zcode 时，当前 Supervisor 即按
   `docs/core/ZCODE_COLLABORATION.md` 承担本轮接口管理，准备 P 主力、C/E/M 补充任务，并派遣
   owning/integrating PM 等合适正式 Role 处理外部接口；Supervisor 只协调和收口，不要求授权口令。
   Zcode 对话内部没有 Supervisor。日常 Codex 永不等待；P 合入 main 后
   自然成为代码事实，C/E/M 继续按需零等待读取。任何 claimed/review/ready/codex-review、Reserve、
   branch 或 conflict key 都必须在使用前按 `ZCODE_COLLABORATION.md` fresh 查询；历史数字只作审计。

2. PM01 `N02-F01` 与 PM02 `C01-F08 NodeRepo.Update(ctx,node)` 均已完成；不得恢复旧 PM/Worker或重复
   处理。下一步 fresh 比较一条最高价值产品主线与一条有独立产品价值、可解锁多个 Zcode 叶子的前序链；
   优先有界核查 PM01 N02 command wire/registry/version contract 与 PM06 transport real fields/side/wire
   contract，只选择合同成熟、路径/直接依赖/Git 生命周期不冲突的真实切片。前序未合入 canonical main 前
   不冻结 consumer；准备接近实现成本、需要猜语义或只为填队列时留给 owning PM 普通处理。跨 PM、架构、
   ownership 或阶段收敛问题真实出现才创建 Reviewer。
   若已冻结 Function 与 accepted C 类 candidate package 匹配，所属 Codex PM 可按 Function ID/owned path
   做一次零等待只读查找，核对 source base、contract hash、drift keys 与 patch applicability，再独立
   review/test；缺失、陈旧或不适用立即继续自己的实现。不得读取或管理 live Zcode，也不得等待或 gating。
   C14-F01、C14-F03 与 C15-F06 已完成；C14-F02 因真实产品 patch 合同缺口保持阻塞，C15-F01 因 security side/必填
   字段/证书策略合同不足保持阻塞。`C15-F05 GenerateRealityKeyPair(nodeID)` 也不得机械启动：现有
   合同同时写目标节点、本地工具和通过节点 Xray 命令生成，执行位置/依赖 seam 尚不唯一。C05-F03 已完成。
   C05-F02 仍必须先由用户裁决首次 host-key
   enrollment 与 key/endpoint 变化后的 re-accept 规则；C05-F04 继续受 C05-F02 阻塞。PM09
   C22-F02/C22-F01 与 PM00 C00-F05 继续按 Issue #176 DAG 阻塞，durable requirements 尚不足以
   冻结 concrete NodeSnapshot schema。禁止 fake/no-op provider/schema/policy invention或用户可访问
   完成声明。未来 `cmd/xpanel-controller` 仍须闭合 config、Controller DB/migrations、real codec/
   repository/five services、built `web/dist` SPA handler、BuildRouter、HTTP server/lifecycle/error logging；
   N02-F01 只完成 listener leaf；N01 Agent lifecycle、N02 command protocol/handler registry、process
   composition、schema/policy 和用户可达 IPC 仍未完成，不得扩大完成声明。
3. C04-F05 的 `CredentialView` 精确只有 name/type/updated_at，不含 ID、username、ciphertext/secret、createdAt；未来 C04-F08与 HTTP consumer复用唯一类型，若真实 UI证明 ID 必需再做跨 PM/API contract纠偏；
4. PR #79 `C00-F03` 已在 db-only app composition root显式聚合 PR #76 credentials provider；未来新增领域 `Definitions()` 仍只在 app显式追加，禁止空列表伪完成、全局 registry或领域 `init()`自注册，真实 Controller process entrypoint仍缺；
5. 领域 PM 只提供 migration，不得重建 DB core；写 Repository 必须消费 C01-F02，C01-F58 等只读 Repository 直接消费 caller-owned DB且不得制造 transaction；
6. 活动正式 Session 总数最多 5 个：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`。正式 Role 必须是独立可见、可恢复的新 Codex Session，Subagent 不得冒充 Role 或绕过总数、PM 数或 Active Worker 上限；
   Supervisor 一旦判断当前上下文开始可能污染需求理解，必须主动执行上述 canonical handoff 并提供新
   Supervisor prompt，不等待用户提醒，也不得带着风险上下文继续调度。
7. PM02、PM04、PM17 后续只贡献领域 migration，不得自行创建 `schema_migrations`、第二套 runner、DB lifecycle 或 driver policy。
8. C02-F01 已作为 injected router composition 消费五个既有 credential handler seams与 Node create seam；C00-F04 已构造 real Node repository/NodeCreator。后续 C00-F05/cmd composition 只负责真实 lifecycle、SPA与HTTP/polling消费，不得重复 handler/repository/service/error分类、扩张SSH/event wiring或吞并相邻CRUD。
9. C01-F06 同时提供PM02 nodes `Definitions()`但不接管PM00 app composition；provider合入后由PM00 C00-F03显式追加到`RunControllerMigrations`，不得用全局registry/`init()`或只在测试中迁移来声称production table已接入。

## 真实未完成项

- Controller migration composition/其余启动链、Node 领域 state migrations、SSH transport、完整 Xray compiler、真实 Xray 运行时与 Node 自治验证；
- Xray process wrapper 后续能力与其他 Reference 的按需 checkout。

因此当前结论是：**Wave 1 首批能力已有可编译代码和验证，但 PM00/PM01/PM05 领域并未全部完成；Wave 2 只启动不依赖缺失基建的最小切片。**

2026-08-07 更新：Repository Intake 发现的三个 P0 冲突已按用户裁决落地，详见 `docs/core/REVIEW_2026-08-07.md`；后续仍按 Wave 和 PM 隔离规则启动，不一次性激活全部 PM。
