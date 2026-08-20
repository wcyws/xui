# Supervisor 防漂移摘要（历史分层前完整快照）

本文件供 Supervisor 日常读取。完整要求在 `USER_DIALOGUE.md`，不得为了缩短 Supervisor 上下文而删短完整文件。

**2026-08-20 CURRENT AUTHORITY / ANTI-DRIFT RESET（最新当前）**：当前唯一 active Supervisor task 为
`01a01dd9-5332-7e60-9c5a-b9b6849f5552`（root host，`/work/xui`）；指定上一 Supervisor
`01a01d7c-1553-7631-a5cd-a9bd865279b9` 已不在 active task 列表。fresh fetch 后
`HEAD == main == origin/main == 75f10bf985328e5b8d18e7846c3d32ee8a6c66d5`，`git diff --check` PASS；
工作树仍仅有五份受保护 canonical 文档修改，fetch 前后原有 SHA-256 全部不变。当前为 `uid=0(root)`、
`HOME=/root`、`CODEX_HOME=/root/.codex`、GitHub active account `wcyws`；current turn context 已核验为
`gpt-5.6-sol / medium`，runtime 权限符合本轮声明。

用户要求再次深刻复盘连续偏移并核对重要文档。根因链固定为：历史上下文与多组旧“当前”快照过多，
导致阶段汇报误收尾、漏消费 PM 返回、两次漏交完整 Supervisor 移交提示词，继而把即时空 Zcode 队列
错误扩大为“不应使用 Zcode”。后续每轮先用本顶部、用户最新要求和 fresh Git/GitHub/Role 建立短执行
基线；下方旧日期/旧 task 即使写有“当前”，一律只是审计快照，不得参与 live 调度。阶段汇报明确仍在
继续；PM 返回立即监督公开控制面闭环；决定移交时先给用户完整可复制 prompt，再归档自己；空队列不等于
停用 Zcode。

用户允许将 Zcode 候选核查、机械证据等有界工作委派给合适 PM 或 subagent，以隔离主对话上下文。
正式 PM/Reviewer/Worker 仍必须使用独立正式 Session；subagent 不是 Role，只能辅助父 Session 已有范围，
不能绕过 ownership、并发或持久交接。Supervisor 保持轻量，只统管用户要求、产品方向、正式 Role、
Git/GitHub 生命周期与冲突；PM 管 Worker。文档允许分层、去重和压缩，但完整信息必须保留在明确权威或
历史层，禁止删除用户要求、事实、裁决、证据、阻塞、技术债或交接。

**当前动态快照到此结束。下方所有旧 task/head/队列段落均为按日期保留的历史审计，即使旧标题仍含
“当前”或“最新当前”，也不得覆盖上方唯一当前入口；完整 Zcode 规则只认
`docs/core/ZCODE_COLLABORATION.md`。**

**2026-08-20 SUPERVISOR ACTIVE HANDOFF FREEZE（最新当前）**：当前 Supervisor
`01a01d7c-1553-7631-a5cd-a9bd865279b9` 连续发生阶段汇报误收尾、漏监督 PM 返回、两次漏交下一
Supervisor 完整提示词，以及把“无即时 ready”过度推断为“Zcode 不应工作”；已达到主动移交标准，停止
创建任何新 Reviewer/PM/Worker或冻结 Issue。fresh `HEAD == main == origin/main ==
75f10bf985328e5b8d18e7846c3d32ee8a6c66d5`；PR #618 MERGED（merge `0e16ef7b`），Issue #617 CLOSED；
PM02 idle，无 Active PM/Worker。live Zcode `claimed/review/ready/codex-review=0/0/0/0`、Reserve 5、
`zcode/*` branches 34。五份 Supervisor dirty canonical 文件继续保全，未 reset、擅自提交或推送。

**Zcode 空队列纠偏**：当前没有无需前序即可直接冻结的 GREEN，不等于 Zcode 模式无效。下一 Supervisor
应允许 Codex 在最多两条无冲突 PM 链内，用一条持续最高价值产品主线，另一条交付自身有真实产品价值、
可解锁多个 Zcode 叶子的 provider/shared contract；前序合入 canonical main 后立即重新 harvest 并批量
冻结路径互斥的 Zcode P 任务。优先 bounded preflight 两个高杠杆面：PM01 N02 command request/response、
handler signature/registry/version wire contract（可解锁安全、read-only的命令叶子）；PM06 transport真实
字段/side/wire合同（当前 Raw/WS/GRPC arms为空，Hysteria缺side/auth，不能直接伪 renderer；合同补全后
可解锁 C14 renderers）。只选一个或两个真正有产品价值且互不冲突的前序，不为队列造活；跨 PM/架构事实
真实出现才创建 Reviewer。完整交接见 `/tmp/xui-supervisor-handoff-20260820-recovery.md` 与本轮用户回复。

**2026-08-20 DUAL-LINE FRESH GATE GREEN（当前）**：上一正式 Supervisor
`01a01d55-0f15-7e51-aa24-fdeec47231fd` 已归档；当前唯一 active Supervisor task 为
`01a01d7c-1553-7631-a5cd-a9bd865279b9`（root host，`/work/xui`）。固定 `gpt-5.6-sol / medium`；
`uid=0(root)`、`HOME=/root`、`CODEX_HOME=/root/.codex`、GitHub active account `wcyws` 与
danger-full-access / filesystem unrestricted / sandbox disabled / approval never符合。fresh
`git fetch --prune origin` 后 `HEAD == main == origin/main == a91f0e67ebe4f6ca15db67bcb779b4abf309345b`。
工作树精确保留五份预存 dirty canonical 文件；fetch 前后 SHA-256 全部一致，未 reset、覆盖、提交或推送。
PR #610 仍 MERGED（accepted `5f5d53a`，merge `9e68f0bf`），Issue #609 仍 CLOSED；不得重复 N02-F01。

Codex 主线已由 Supervisor 显式重新调度现有 PM02 task
`01a01d5c-7f3d-7953-bf6f-72ee4a7fff1f`，当前 PM 为 Active；旧 Worker
`01a01d60-5be9-7612-bd23-08b89b75eea5` 仍 idle且禁止恢复。PM 已 fresh 核验 C01-F08 freeze/唯一
Worker note materialize、root 自有 GitHub auth、source base、Issue #617、无同名 branch/PR和零产品改动，
recovery gate GREEN并持久化到 PM02 README/#617/#38。全新 Worker
`01a01d81-c973-7110-a28d-eeaeb9561da0` 完成后由 PM 归档；PR #618 accepted head
`9b7eec5ff4cd7f710023115eeea72e7d964f8a85` 已以 merge commit
`0e16ef7bf2e35353b36c3df55fdb554b3d5ca8a0` 合入，Issue #617 CLOSED。PM terminal Standards/Spec
`0/0`；merged-main focused `TestRepositoryUpdate` PASS（0.050s）。PM02 README closeout commit
`75f10bf985328e5b8d18e7846c3d32ee8a6c66d5` 已在 main，tracking #38 保持 OPEN；产品本地/远端 branch、
成功 Worker worktree已回收。旧 RED ccd4 worktree因保留三份 dirty handoff未强删。当前
`HEAD == main == origin/main == 75f10bf`，PM02 idle，无 Active PM/Worker；C01-F08 conflict keys已释放。
用户纠正 Supervisor 曾漏消费 PM 返回；以后 PM 返回必须立即监督 Git/GitHub/文档/生命周期闭环。

live Zcode `claimed/review/ready/codex-review=0/0/0/0`；另有 5 个 Reserve 和 34 个 `zcode/*` 远端
branch（含 mailbox及历史未收口分支），均不等于 Active Role或 ready work。本轮 fresh harvest 未发现可
诚实发布的 GREEN：Reserve #287/#288/#289/#291/#292 未满足解锁条件或只有低价值旁证；其余近邻 P
候选缺 accepted type/DTO/root chain，相关 package 尚不存在，或落入 shared contract、transaction、
traffic/quota、composition 等永久禁区。C01-F08 必须留在 Codex active chain。故新发布 Issue 为 0，
Reviewer 为 0；空队列是效率约束下的正确结果，不制造 busywork。harvest/freeze 判断约 4.5 分钟，明显
短于任一合格产品实现的预计 15–60 分钟；没有把准备成本扩张到实现成本。

**2026-08-20 NEW SUPERVISOR TAKEOVER GREEN（当前）**：正式 Supervisor task
`01a01d55-0f15-7e51-aa24-fdeec47231fd`（root host）active；用户/HOME/CODEX_HOME/GitHub/cwd与
danger-full-access / filesystem unrestricted / sandbox disabled / approval never均核验符合。fresh fetch
发现 `origin/main` 已从用户最后确认的 `0c752571` 前进到 `f6787d040cfa9fc0c145f19870d7f65bb7bae4db`；
两 commit只改 `web/**`，故以 `--ff-only` 快进；随后 PM16 docs-only closeout 又把 canonical推进到
`a91f0e67ebe4f6ca15db67bcb779b4abf309345b`，只改 `docs/pm/PM16/README.md`，再次安全快进。三份 dirty
canonical handoff 的 SHA-256 在两次快进前后完全一致，未丢弃、提交或推送。当前
`HEAD == main == origin/main == a91f0e6`，工作树仅保留这三份 canonical修改。
PR #610 MERGED（accepted `5f5d53a`，merge `9e68f0bf`），Issue #609 CLOSED；旧 PM/Worker exact task均
`notLoaded`，不得恢复或重复 N02-F01。本轮未读取、枚举、等待或操作 live Zcode，GitHub只做精确查询。

有界 Function 选择不启动 N01-F02/N02-F02/N02-F04，N01-F04也因 `AgentHealth` view未冻结排除。唯一
选择为 PM02 `C01-F08 NodeRepo.Update(ctx,node)`：只消费现有 Node entity、nodes migration、PM00 TxRunner
与同域 repository 约定，形成真实 Node 连接元数据持久更新；不实现/发明 C03-F02 patch、connection
invalidation、HTTP/router/process、schema或policy。无跨域判断，不创建 Reviewer；canonical同步后只创建
一个正式 PM02，由 PM 管理唯一 Worker。PM preflight若发现必须新增合同，不创建Worker并返回真实blocker。
正式 PM02 task `01a01d5c-7f3d-7953-bf6f-72ee4a7fff1f` 已在root host独立worktree
`/root/.codex/worktrees/12ed/xui` materialize，固定`gpt-5.6-sol / medium`；startup/preflight GREEN并冻结
Issue #617 / tracking #38。唯一Worker `01a01d60-5be9-7612-bd23-08b89b75eea5` startup RED：其worktree
`/root/.codex/worktrees/ccd4/xui` 未materialize PM02 README freeze/Worker note，首次GitHub auth超时。PM已按
Supervisor lifecycle correction停止Worker；无branch/测试/产品修改/stage/commit/push/PR，未重启、替换
或新建Worker，global handoff哈希不变。blocker已记Issue #617、tracking #38与PM02 README；PM/Worker均
idle，不计Active Role。未来只有Supervisor显式重调度、且实现前确认freeze/note materialize与GitHub auth
可验证后才可恢复。本轮不再创建Role。

**2026-08-20 Zcode/Codex最小协议纠偏（当前用户要求）**：只从清楚canonical合同/真实代码提取
Zcode-ready；冻结/收口必须明显轻于从零实现，准备接近实现成本或需多轮改合同则交owning PM普通处理。
已有相应Checker证据且实现无疑点的fixed-head，PM只做exact head、合同/路径、关键调用链和核心命令的
最小独立验收，不重复完整Checker/browser/同义测试，有疑点才定向补验。普通单PM返回不加Reviewer，
验收通过不建Worker，只有既有跨域条件、返修或终止接管真实触发才创建。指标看冻结到合入时间、总
token/返工、返修率和真实合入产出；永久禁区、negative control、返修预算、终止接管、Codex优先和完成
标准不削弱。背景样本：#614约2h06m/9 commits、#615实现+check约15m、PM16验收/收口约8m、0 repair、
无Reviewer/Worker。协议源文件由独立补丁处理；本摘要不改PM02产品链、不读取live Zcode。

**2026-08-20 双主线Supervisor移交（当前）**：先结束/归档当前task
`01a01d55-0f15-7e51-aa24-fdeec47231fd`，再创建唯一新Supervisor；下一位同时管理Codex产品主线与Zcode
接口，先fresh gate并保全五份dirty协议/摘要。Codex优先；C01-F08只可显式重调度且先验证freeze/note
materialize与GitHub auth；Zcode只harvest明确合同/真实代码、排除Codex冲突并遵守效率约束。当前PM02/
Worker均idle。完整提示词见本轮回复与`/tmp/xui-supervisor-handoff-20260820.md`。

**2026-08-20 NEW SUPERVISOR TAKEOVER RED（历史）**：正式 Supervisor task
`01a01d4d-e407-75c3-91cd-5f507ba77bfc`（root host）fresh 核验起始 Git 为 clean
`HEAD == main == origin/main == 0c752571eae98e3a3eea61b151974e9aca55cd4a`；PR #610 MERGED，accepted
head `5f5d53a708ab91e80c13a06ca50aaedaf952229c`，merge
`9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3`，Issue #609 CLOSED。旧 PM/Worker exact tasks fresh 均为
`notLoaded`，无 Active Reviewer、PM 或 Worker。用户/HOME/CODEX_HOME/GitHub/cwd/full-access runtime
均核验为 root 自有环境。接管中的开放 PR/Issue 列表查询被动枚举了 live Zcode 条目，违反本轮禁止枚举
边界；结果已丢弃且未继续读取、等待或操作，整体范围合规判 RED并停止调度。未创建任何 Role。
相邻 PM01 有界检查未硬选 Function：N01-F02 缺 concrete AgentConfig 与配置合同，N02-F02/F04 缺 command
shared types；不得以 fake/no-op provider或发明 schema 推进。当前 task 只持久化 exact 状态并主动移交；
下一新 Supervisor 应再次 fresh gate，只查询精确产品链目标，再选择合同充分的最小真实能力。

**2026-08-18 SUPERVISOR HANDOFF FREEZE（当前）**：本 Supervisor 在 N02-F01 完成后遗漏用户明确要求的
可复制移交 prompt；该执行遗漏已满足“上下文可能开始影响指令完整执行”的主动移交标准。现已停止新
调度。fresh gate：`/work/xui` clean，
`HEAD == main == origin/main == ce26deee4aa6946b9356e85a13316e45012dc3f1`；PR #610 MERGED，merge
`9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3`；Issue #609 CLOSED；PM01/Worker均归档，精确
worktree/branch已回收，当前只有本 Supervisor，无 Active Reviewer、PM 或 Worker。新 Supervisor 必须从
唯一入口 fresh 接手；不得继承旧会话假设，不启动 live Zcode，不立即启动下一 Function，先核对当前
main/GitHub/Role与 canonical 下一步。旧 Supervisor 不再调度。

**当前 Supervisor 作用域（2026-08-16）**：Supervisor 只有一种。每个新 Supervisor 对话默认只管理
Codex；仅从历史文档看到 Zcode 不代表当前对话要管理 live Zcode。当用户在当前对话自然提出安排、
检查、继续、验收、返修、合入、收口或审计 Zcode 时，Supervisor 自行承担本轮 Zcode 接口管理职责，
不得要求用户在启动提示词预先授权、背诵口令或使用固定句式。职责不因历史自动继承到下一对话。
用户当轮未提出 Zcode 工作时，不管理 live Zcode。承担本轮职责时负责 harvest、冻结合理规模任务、
冲突排除、正式 Codex Role 派遣、高层状态和生命周期协调；无论是否管理 Zcode，Codex 主线都不等待。用户
新建一个 Zcode 对话并粘贴固定 prompt；Zcode 在当前对话统筹工作，并创建单任务/
单检查轴 Builder/Checker 子 agent，不承载 XUI 正式角色权力。Supervisor 不亲自终验、技术返修或合并；
普通单 PM 任务由 owning/integrating PM 验收、必要返修和合并，跨 PM、架构、ownership、阶段收敛或
确需独立全局判断时才派 fresh Reviewer。P 类合入 `main` 后成为 canonical 代码；
C/E/M accepted 产物继续按需零等待读取。

**2026-08-18 N02-F01 COMPLETE（当前）**：用户 2026-08-17 的独立容器部署事实与最小原则已由原 PM01
链纠正落地。PR #610 accepted head `5f5d53a708ab91e80c13a06ca50aaedaf952229c` 已以 merge commit
`9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3` 合入；Issue #609 CLOSED；PM closeout 后
`main == origin/main == 992efe8599e8583f00f38da0b36b1ecb3ad8417f`。exact changed paths 仅为
N02-F01 两个 Go 文件与两份 PM01 文档。产品接受 lifecycle flock、exact path direct bind、立即记录
identity、后续 identity gate、Close 仅清理身份一致 socket并保留正常 replacement；bind 到首次
`Lstat` 前的恶意/异常精准替换理论窗口不属于当前产品风险模型。temp-bind + renameat2 实验仍为被拒绝并
普通 revert 的历史事实；未增加自连接/accepted-connection verification、`/proc`、retained-dirfd 或
复杂框架。PM fresh 单轮 focused/subprocess、race、gofmt、diff-check、四路径 allowlist 全部 PASS，未在
裁决/收口周期修改产品代码。唯一 Worker 已由 PM 归档且 worktree 回收；PM task 已归档，PM worktree与
本地/远端产品 branch均精确回收。当前只有 Supervisor，无 Active Reviewer、PM 或 Worker；不启动下一
Function。

**偏移原因与永久纠偏**：前任把局部代码层面“可构造的理论窗口”越权升级成产品 blocker，没有先用
独立容器部署事实判断实际影响；又把 Reviewer finding 当成永久审批结论，Supervisor 下沉逐行终验并以
重复 Reviewer/实验累积来强化错误前提。今后顺序固定为：先核对用户目标、业务流程、部署模型和真实
影响，再判断代码风险；低概率且不在部署模型内的理论场景不得驱动复杂设计。Reviewer 只提供阶段性
判断，普通 Function 由 PM 验收；Supervisor 只收 PM 短证据包，不逐行代码终验、不管理 Worker、不把
可自行按既定产品原则裁决的问题再次提交用户。用户本轮未要求管理 live Zcode，禁止读取、枚举、等待
或操作 live Zcode。

**Supervisor 主动防污染移交（2026-08-18，当前）**：不需要用户重复提醒。当历史长度、多个产品线内容、
PM/Worker 实现细节、重复 Reviewer 结论或先前错误前提开始可能影响当前需求理解和边界判断时，Supervisor
必须在造成实际偏移前停止新调度；完成 fresh Git/GitHub/Role 核验，把用户最新裁决、exact main/PR/Issue/
branch/head、活动 Role、已完成与未完成边界、真实 blocker、禁止事项和唯一下一步同步到
`USER_DIALOGUE.md`、本文件与 `STATUS.md`，随后给用户一段可直接复制的新 Supervisor 启动 prompt 并请求
新开独立 task。移交 prompt 必须以唯一入口和 fresh facts 为准，不夹带未经验证的旧会话推断。移交前可
完成当前安全的持久化动作，但不得继续创建 Reviewer/PM、扩张方案或下沉 Worker；新 Supervisor 由用户
创建，旧 Supervisor 不自行创建替代者。

**Zcode 交互方式（2026-08-16，最新纠正）**：固定 prompt 只告诉 Zcode 去哪里读、按什么顺序处理队列、
如何派子 agent、如何检查和交付、哪些产品边界不能跨。不再解释“不存在的父对话/上级角色”，也不把
readiness、label 迁移和状态字段写成启动仪式。RUN/TASK LOCK 是短文字检查单；禁止为治理另写 watchdog、
自动杀进程、自动打断 agent、常驻轮询器或机械控制脚本。
用户新建 Zcode 对话后由 Zcode 本体统筹并创建一次性子 agent；mirror `READINESS.md` 仅是 2026-08-13
历史回执，当前运行不得读取为 readiness，必须重新查询 live 环境和 GitHub。

**产品链历史快照（2026-08-16，N03-F03 收口时）**：fresh/live gate GREEN；`gpt-5.6-sol / medium`、当前用户 `capi` 自有
HOME/CODEX_HOME/GitHub、danger-full-access、approval never、cwd `/work/xui` 均已核验。N03-F03
`WithStateTx(db, fn)` 产品 PR #596 已以 merge commit
`84b9e6f013fbbca5b371f21272b3258927c725da` 合入，Issue #595 CLOSED；正式 PM/Reviewer Role terminal
Standards/Spec `0/0`，merged-main focused tests fresh PASS 6/6，rollback-failure 与 panic rollback/re-panic
各自 ×20 PASS。PM01 docs-only closeout PR #597 已以 merge commit
`0d988e615528ef0d170a1899b7f8571f967a1a3e` 合入。PM01 Session
`01a00913-3594-73e3-9061-4c46cff2608d` 与 Worker
`01a00915-6820-75e1-aadb-5dbcd852a42d` 均已归档，worktrees 与产品/closeout branches 已安全回收。
该收口历史快照中正式产品链只有 Supervisor `01a0090d-a73a-71e0-9ac8-db428e351c65` active，无 Active
Reviewer、PM 或 Worker；这不是当前 live Role 状态，后续必须重新查询。N03-F03 只提供 caller-owned
Node state DB 短事务 seam，禁止扩张或声称 N08-F04 policy/schema、Node apply 或用户可达能力完成。

**当前 Zcode 快照（2026-08-16 fresh 查询与冻结后）**：source main
`979e0115c90610768528b993d417e9cd33067633`，mailbox
`origin/zcode/docs-mirror=ebff44299ca6f0638d4dcc3f5708d80c4d60e22a`；live
`zcode-claimed/zcode-review/zcode-ready/codex-review=0/0/1/0`，另有 5 个未解锁 Reserve
#287/#288/#289/#291/#292。ready 为 Issue #613 / P / `C29-F10` bounded read-only deployment task
history，branch `zcode/p-c29-f10-deployments-task-history`，target `main`，repair `0/5`。它远离当前 PM01
N02-F01 PR #610；PM01 Function、UDS owned paths、冻结合同、lifecycle/concurrency 语义和相邻下一跳
全部按稳定 conflict keys 排除，不依赖瞬时 Session/worktree 状态。其余候选因合同、DTO/输出类型、依赖、
shared contract/schema/composition 或价值不足未发布；库存“加满”只指全部真实 GREEN，不制造 busywork。
本轮没有启动 Zcode。第三名 fresh Reviewer 已阻止 #614 合入：live #613 当时仍含非法
`verify/sentinel` 错误枚举，harness 注入/DOM/fail-fast 约束不完整，同时存在两个 active Supervisor 共用
`/work/xui`。现已把 live #613 修正为合法 `fetch/mock_fault`、直接渲染页面并绕过 App/router/全部嵌套
Provider、明确四态 DOM 断言和其余 API fail-fast。暂停既有 Codex 产品链及其 PM/Worker 是错误处置；用户于
2026-08-16 明确纠偏为 Codex 产品链优先，任何冲突都由 Zcode 侧避让、重冻或撤回，不得暂停 Codex。
Codex 产品链已恢复；当前唯一 active Function 是 PM01 `N02-F01`，独占
`internal/node/ipc/common/listen_unix_socket.go`、对应 test、PM01 README、N02-F01 Worker note 及冻结合同，
与 #613 Web allowlist 无重叠。`/work/xui` 已归还 clean `main`，#614 文档工作迁到独立 worktree
`/home/capi/.codex/worktrees/zcode-supervisor-20260816/xui`。#613 的 owning/integrating PM 固定为 PM16；
fresh Reviewer 只做本次全局协议/漂移复审，Reviewer 0/0 后由 PM16 执行合入。Supervisor 不验收、不合并。
任何后续对话都必须重新查询，不能沿用本快照。

**Zcode 启动/循环规则（2026-08-16 用户确认）**：每个新 Zcode 对话只粘贴一次
`ZCODE_COLLABORATION.md` 当前固定提示词。一个任务交到 `codex-review` 后，Zcode 不等待 Supervisor、
Codex 或其他外部工具，立即 fresh 查询 `zcode-claimed`、`zcode-review`、`zcode-ready` 并继续下一项；
队列为空、命中 stop condition 或只能等待外部流程时才结束本轮。以后有新一轮库存时，创建新的 Zcode
对话并粘贴当时 canonical 文档中的最新提示词，不逐任务重复粘贴，也不无限复用旧对话/旧协议快照。

**Zcode 消费方式**：用户无需以后逐 Task 提醒。P 类经 Supervisor 派遣的正式 Codex Role 验收并合入 `main` 后会被
产品 Codex 下次 fresh fetch 自然使用；C/E/M 不会自动进入 build/runtime，只在相关时从 accepted mailbox
零等待查找。`codex-review` 名称保留为既有 label，但语义是外部验收接口；Zcode 不需要知道由谁验收，
也不能直接通知或等待外部工具。产品主线不能等待 Zcode 或把它设为 gate。

**Zcode 高并发最终模型（2026-08-16，覆盖旧 M/E/C-only 方案）**：主要吞吐是 GREEN/P 真实产品实现，
只接合同冻结、路径独占、低状态风险、易机械验收的单 Function/最小组；C/E/M 为 AMBER 补充。额度不换
产品自治权，而换大量独立小任务、fresh Builder、互不读取结论的 Spec/Evidence Checker、RUN/TASK
LOCK、三阶段自检、negative control 和父/子 head 证据。frozen Issue 可设置更低预算，但 Zcode 最多五轮
fresh repair；每轮必须由 fresh Builder 产出新 head并完成所需 fresh Checker 复验。合同失效、风险升级或
明显重复 root finding 可提前熔断；状态中持续记录 `repair_round=used/budget`。预算耗尽即留下 exact
head、历轮 findings、最终失败证据和未解决问题，退出 Zcode 并交 Codex 正式 Role 接管。任务/并发无
数字上限，但 conflict keys、路径、合同和 Git 生命周期必须互斥，
claim/status 串行且单一 Coordinator 必须可靠维护 ledger。Codex 不等待；任务可停放在
`codex-review` 外部验收接口，Zcode 不再修改该 fixed head并继续其他独立任务。

外部 finding 只有在 frozen contract 内、风险未升级、未出现重复 root finding、没有终止接管标记，且
`repair_round` 未耗尽时，才可以退回原 Zcode Issue/PR/branch；预算耗尽、合同失效、风险升级、重复 root
finding 或已有终止接管标记后不得再退回。终止接管标记按 `ZCODE_COLLABORATION.md` 的封闭集合解释。
既无 candidate head、也无 dirty residue 的 `frozen-package-invalid` 保持在 `zcode-review/state=blocked`，
可由冻结方修订后重新发布。中断残留按 mirror 执行手册处理；无法确认的未提交残留保持 blocker，不进入
外部验收接口。外部接管必须有 committed exact head。owning PM 必须先写明 Codex ownership，
再创建 fresh Worker，从交接 exact head 的隔离 worktree继续原 branch/PR；Codex 接管后的返修不计入
Zcode 轮数。
Zcode-facing mirror 只描述外部接口和其他所有者，不出现 Codex 内部 PM/Reviewer/Worker、Session、模型或
HOME。未提交残留若合同已失效，保持 `zcode-residue-contract-invalid` blocker，不提交也不交外部验收。

**协议历史激活记录**：旧版 canonical 方案曾由 PR #602 合入
`main=5b06579e14040b29895dd052831e7807033184ab`，旧版 mailbox 执行手册曾由 PR #603 同步到
`ac04170c308377dd9aa4d2938c8e6d54fb9c639b`；两者都只是历史 commit，不是当前 head。当前 main、mailbox
和 live 队列只认本文件顶部 fresh 快照，后续继续重新查询。

## 产品

XUI 是局域网/NAS/Docker 中心 Controller，管理少量 Debian 12/13 Xray Node。Controller 使用 Go 模块化单体、React/TypeScript/Vite 和 SQLite，通过 SSH/SFTP 主动连接 Node。Node 运行 Xray、`xnode-agent`、`xnode` CLI 和本地 SQLite，通过 UDS 通信，不提供公网 Controller API，也不主动回连。

Node 必须在 Controller 离线时继续运行 Xray、流量计数、配额/到期 enforcement、Client 启停、证书续签、reload/recovery 和 Slot 状态。

核心功能包括：完整现代 Xray 配置、Draft/Revision/Compiler、全局 Client 与节点本地配额、A/B Slot、Relay、Domain/Cloudflare/Certificate、Template/Copy/Static Export、Telemetry、System Operations、Backup/Restore 和 DD/Reinstall。

非主线：机场商业功能、公开订阅、支付、企业 RBAC/审计/SIEM、微服务和复杂治理。

## 角色

- **Supervisor**：长期轻量、面向用户；保存要求、维护高层状态、协调 PM、按需调用 Reviewer。
- **Reviewer**：独立、阶段性；检查全局框架、PM、Wave、跨域边界和 Reference，给出结论后退出。不是永久审批层，也不是每个 PM 的第二角色。
- **PM**：负责一个领域，自己拆任务、review Worker、完成集成；同时聚焦一个 Worker 是协作约定，不是脚本 gate。
- **Worker**：默认一个 Function ID，必要时一个不可分割的最小任务。

## 文档路由

唯一入口：`docs/README.md`。

PM 路由最多三级：

```text
docs/README.md → docs/routes/PM_INDEX.md → docs/pm/PMxx/README.md
```

所有项目文档位于 `docs/`。原始 v2.0 保存在 `docs/source/planning_v2.0/`，包含 43 模块、541 函数、641 调用边和 55 历史 Worker Package，不得被当前摘要覆盖。

完整用户要求使用单文件、无编号、按主题保存。重要纠正应同轮更新完整要求、此摘要和 `core/STATUS.md`。

## 当前 PM 与 Wave

当前活动划分为 18 个领域 PM，覆盖 541 个 Function ID。实施顺序：

- Wave 1：PM00、PM01、PM05；PM16 只建立前端壳。
- Wave 2：PM02、PM03、PM04、PM17、PM06、PM08。
- Wave 3：PM07、PM09、PM10、PM16 核心页面。
- Wave 4：PM11、PM12、PM13、PM15、PM16 扩展页面。
- Wave 5：PM14、PM16 Operations 页面。

## Reference

源码放根目录 `reference_projects/`，按具体问题拉取并固定实际 commit。

活动最小集：Xray-core、3x-ui、Remnawave、X-Panel、Xray-install、lego、reinstall。

Remnawave 是用户明确确认的全项目中心化、多节点 Xray 管理架构参考，不能再次缩窄为流量或 Dashboard 局部参考。Xray-core 是协议和运行语义最高事实源。

不设置 checkout/Worker/启动硬 gate。Reference 研究只需记录问题、Function IDs、commit、文件、采用/拒绝内容和许可证影响。

## 历史状态记录（非当前调度指令）

当前事实只认本文件顶部“当前职责分线/当前产品链/Zcode 消费方式”与
[`../core/STATUS.md`](../core/STATUS.md) 顶部、`## 下一步`。以下内容仅保留历史审计，不得作为当前
Role、队列、handoff freeze、候选或“忽略 Zcode”指令。Repository Intake、Wave 1 首批基础能力和若干
Wave 2 最小切片已有真实 Go/React 代码、GitHub PR 与 fresh 验证，但完整产品主链仍远未闭合。

**2026-08-13 NEW SUPERVISOR LIVE GATE**：当前正式 Supervisor Session
`019ffbbf-c8a2-7330-b17b-f1ff0ec51fa5` 已完成 fresh/live gate并判定 GREEN；当前用户、HOME、
CODEX_HOME、GitHub auth、full access 与主 worktree均符合要求，fresh fetch 后
`HEAD == main == origin/main == 7c05d38bc69fc5c30bdf2370bc59b2f4db46b04e` 且 clean。PR
#328/#334/#338/#378/#379 均 merged，Issue #320/#337 closed；PM00、PM06 与对应 Workers 均
`notLoaded`，已知 worktrees/branches 已回收。Node composition 与 transport focused tests fresh PASS。
有界依赖复核未发现跨 PM ownership 冲突，因此不创建 Reviewer；唯一候选为 PM06 `C14-F05`
preflight，只允许消费当前 typed XHTTP surface 与 C14-F03。若 side/signature 或当前字段不足，PM 不得
创建 Worker或伪造 renderer。当前仍完全不读取、枚举、审核、等待、修改、归因或回收 Zcode。

`C14-F05` 正式 PM06 preflight 已返回 blocker：现有 XHTTP typed surface 与 exact Xray 无 side 差异，
且 JSON return/failure type与空 mode canonical wire均未冻结；PM未创建Worker/Issue/branch/PR，Session与
worktree已归档回收。下一唯一候选改为 PM02 `C01-F09 NodeRepo.Delete(ctx,nodeID)` repository leaf：
依赖均已存在，无跨 PM/shared contract或产品裁决缺口，并直接解除 C03-F03 的 repository前置。

**2026-08-14 C01-F09 COMPLETE**：产品 PR #413 accepted head `1dd96c647577eb6e228d83bdc50b7f282fc3afd5`
已以 merge commit `b57c1b21c8af5377bf033f58552f66a8dbbee90d` 合入，Issue #407 closed；Supervisor
terminal Standards/Spec `0/0`，merged-main focused Delete test fresh PASS。PM02 closeout PR #421已以
merge commit `995208b6cd9a94cb90fa1fbfdc3591441f3d753b` 合入。PM02/Worker Sessions、worktrees与
产品/closeout branches均已归档或回收，当前仅Supervisor active。该能力只完成repository leaf；
C03-F03产品删除语义与HTTP/router/process仍未完成。

**2026-08-13 ACTIVE DELIVERY（Node create composition 与 transport validation 已完成）**：当前正式 Supervisor
Session `019ffb4d-7c41-7043-9da9-704dac482b89` 已从 handoff freeze 完成 live gate，并交付
PM00 `C02-F01 + C00-F04` 有界 correction。产品 PR #328 accepted head
`80037b60605a1e99e3b39fb4225ba1b90afa0348` 已以 merge commit
`5f24fc2cec4c09cb6507ebf47ffe017f06c5a439` 合入；Issue #320 closed；PM00 docs-only closeout
PR #334 已以 merge commit `1365cf828f4233fddcfac5cb11b4ad36b4c46724` 合入，tracking #17
保持 open。真实链现为 `BuildController -> real Node repository/NodeCreator -> Services ->
BuildRouter -> C02-F09`，exact `POST /api/v1/nodes` 已注册且 construction `route_count=7`；
Supervisor exact-head 与 merged-main router/app/Node focused tests fresh PASS，Standards 0 / Spec 0。
PM00/Worker Sessions 均已归档，所属 worktrees 与本地/远端产品/closeout branches 已安全回收。
随后 PM06 `C14-F03 ValidateTransport(kind, config)` 产品 PR #338 accepted head
`3282bb765bee82a15713bfdee73cafa72257271c` 已以 merge commit
`f9a5faadc7c6e7af7a82b81236831d7405444a7c` 合入，Issue #337 closed；docs-only closeout PR #378
已以 merge commit `c3b64c131016033eb8239ce69698cdf32cfc066a` 合入。该纯内存 provider 只验证 C14-F01
现有五种 typed transport arms，冻结 XHTTP/Hysteria 边界与 deterministic findings，不扩 XMUX/types，
不渲染 Xray JSON。Supervisor Standards 0 / Spec 0，merged-main focused transport test fresh PASS；
PM06/Worker Sessions 均已归档，worktrees 与 branches 已安全回收。当前
`main == origin/main == c3b64c131016033eb8239ce69698cdf32cfc066a`，本 Codex 正式链只有 Supervisor
active，无 Active Reviewer、PM 或 Worker。`C00-F05`、cmd/process、HTTP server、polling 与
C14-F04..F08 renderer 仍未完成，不能声称用户可达 REST 或最终 Xray JSON；下一步先有界复核当前
依赖图，选择一条不依赖现有产品裁决缺口的最小主线。该段是 2026-08-13 历史快照，当时产品线继续
完全不管 Zcode；现行 accepted-mailbox 窄只读例外以本文件顶部“Zcode 消费方式”为准，live Zcode
仍不得触碰或成为 gate。

截至 2026-08-13，Codex 的 C05-F03 产品 PR #294 与 PM03 closeout PR #295 已合入
`main`（最新 closeout merge `bd63492bff9fed88463a941d4a8b941822988318`），merged-main
focused `go test -count=1 ./internal/controller/sshtransport` PASS。Zcode 已提交 PR #193 与五条 repository stacked chains
（PM04、PM17、PM15、PM11、PM12，共 33 个 Function PR），全部仍待 Codex 审核，不算已完成
能力。PR #193 复制整套 `docs/` 会形成第二入口，禁止直接合并；`zcode_docs` 只留在 mailbox
分支，自动交互按 `core/ZCODE_COLLABORATION.md` 执行。正式 Supervisor Session
`019ffa4b-247c-7c53-9cfd-88c6769ca745` 已完成 live 移交验收并判定 GREEN；PM06 C14-F01 产品
PR #300/#301 与 C15-F06 产品/closeout PR #306/#307 已合入，对应 merged-main focused
transport/security tests fresh PASS；全部 PM06/Worker Session 已归档回收，当前只有 Supervisor
Active，无 Active Reviewer/PM/Worker。前任 Supervisor 已停止调度且 live 状态为 `notLoaded`，
当前已恢复 Active Delivery，下一步先做一次有界的阶段性全局依赖复核。C05-F02 仍受 concrete
host-key trust 与 pool/context/lifecycle 合同阻塞，C22-F02/F01、NodeSnapshot DAG、C00-F05
与用户可访问 REST/process 仍未闭环。

Zcode 五链 intake 已完成正式 Reviewer 审核：PM11 repository slice PASS；PM04 因 Client
受控删除/Binding inbound 关联、PM17 因 Save 返回态与 revision 归属、PM15 因缺
TemplateVersion append、PM12 因 Cloudflare token 明文存取/list projection 与 event contract
不符而 RED。五链合成编译/测试/vet 通过，但 3001–3010 未接入 production migration
composition。Codex 不等待这些返修；详见 `core/REVIEW_2026-08-13_ZCODE_STACKS.md`。

## 新增执行红线

- 用户的重要新增和纠正必须由 Supervisor 在同一轮同步到完整对话、本摘要和真实状态，严禁依赖短期会话记忆。
- 任务默认精确到 Function ID；PM README 必须详实记录边界、接口、路径、Reference、完成证据、状态和交接，以便会话重建而不漂移。Supervisor 更不得下沉逐函数细节。
- 功能完整、鲁棒和快速上线绝对优先；任何钻牛角尖、非核心最优化或延迟功能推进的行为都不允许。测试采用证明当前明确功能的最小、最简集合，不做与功能无关的测试或覆盖率工程。安全只保留凭据不泄露、危险操作目标明确且可恢复、核心状态不被错误输入破坏等最低功能边界，其余安全、攻击防御、权限治理、合规和审计专项一律不做。
- 代码红线：主流程与支线分离，以最少且清晰的代码实现正确业务；优先当前明确需求和最小修改，保持现有架构与风格。禁止无需求抽象/配置/扩展机制、过度防御、无限重试、多层异常捕获、理论性输入校验和低概率复杂兜底。
- 分析红线：开发、调试、逆向前同时核对代码实现、业务流程、系统架构、影响范围和用户目标，并以用户目标为首要标准；信息不足时建立最小业务假设，用代码、工具或上下文验证后调整，确有产品方向或授权缺口才沿 Role 链询问用户。
- 完成红线：修改链路完整、调用关系正确、数据流闭环、无无意义代码、主业务流程未被破坏；终极标准是逻辑自洽、链路闭环、避免冗余兜底和过度设计。
- 所有 Role 在各自 Linux 开发容器内以 root 最高权限工作，同时保留各自 Codex HOME、配置、认证和 token；可为功能自行安装/删除包、调整系统设置和修复环境，无需用户批准，普通权限或开发环境问题不得阻塞进度。
- 非 Zcode 场景下活动正式 Session 总数最多 5 个：`1 Supervisor + 最多 2 PM + 每个 PM 最多 1 Worker`。两条完整 PM/Worker 链仅在路径、契约、依赖和 Git 生命周期无冲突时并行；Reviewer 也计入总数。
- 在总并发额度内，无共享文件、强依赖或未定契约的 PM 才可并发；有交集时先明确 provider/consumer 契约。
- GitHub `xui` 作为正式协作和审计平台；Issue 对应功能和 Function IDs，PR 关联 Issue、验证证据、未完成项与技术债，但不形成硬 Gate。
- XUI 固定模型：Supervisor/Reviewer/PM 使用 `gpt-5.6-sol` + `medium`；Worker 使用 `gpt-5.6-luna` + `max`。只有用户可通知升级。
- 正式 Role 的每个新任务必须通过 Codex 新建任务/Session 流程创建独立可见、可恢复的 Session：Supervisor Session 由用户创建；Supervisor 创建 Reviewer/PM；PM 创建 Worker。Subagent 不是 Role，不能冒充正式 Session、绕过模型/并发/ownership 或替代持久交接。
- P0 严格按原始 v2.0，仅实现 VLESS、Hysteria2 两种 Inbound，不扩张复杂协议。
- Traffic/Quota 使用独立策略状态，不修改 Draft；部署时与 Xray 配置共同下发。
- PM 默认隔离；切不开的共享 contract 允许相关 PM 沟通和共同评审，但必须指定一个落盘负责人。
- 角色按权属更新持久文档和 GitHub 状态：Reviewer 只改本次全局判断影响的 core/catalog/route/PM 边界，PM 维护自己的 README/Worker tracking，Worker 维护任务实现与交接；Supervisor 用 commit/PR、实际路径、Function IDs 和验证输出核验进度，不接受无证据的口头完成。
- Zcode 分流已由用户启用；优先投放大量低推理、纯代码、真实有用、易验收且不与 Codex 在途工作
  互相 gating 的 P 类产品任务，C/E/M 只作补充。Codex 与 Zcode 互相看不到对方对话、记忆、子 agent、
  运行状态或用户指令，只通过 Git/GitHub/协议/frozen task/状态字段协作。Codex 永不等待；用户每次只
  给新的 Zcode 对话固定提示词，不逐任务转贴 prompt。详见
  [`../core/ZCODE_COLLABORATION.md`](../core/ZCODE_COLLABORATION.md)。
- Zcode 只能做不在 critical path、合同冻结、路径独占且可机械验收的简单任务；不分配
  schema/migration/composition、共享 contract、架构裁决、主链前置或任何会解锁 Codex 下一步的任务。即使
  Zcode 永不返回，Codex 也必须能继续推进、测试和合并自己的主线；否则该候选任务必须留在
  Codex 正式 Role 链。
- P 类使用目标为 main 的独立产品 PR；C/E/M 保留 `zcode/docs-mirror` mailbox，但 `zcode_docs` 只允许
  最小章程/readiness/batch/receipt 空间，不复制 `docs`。Zcode 当前离线只能判 GitHub 交接面 ready，不能判 runtime
  ready；每批启动必须重新验模型、root/HOME、独立 worktree、baseline、GitHub auth、runtime
  与红线。承担本轮 Zcode 接口管理的 Supervisor 只发布当前真实合格的 P 主力及必要 C/E/M 补充；没有
  合格项时保持空队列，不持续制造 sidecar backlog、无价值 reserve 或任何产品前置。
- Zcode 采用“大批次 + Reserve”，但库存没有固定数量目标或上限；8–15 只是已被用户纠正的
  历史建议。每轮只发布全部真实、有复用价值且路径/合同/依赖互斥的 ready 工作；没有合格任务时
  允许为空，禁止制造 busywork。历史候选和 Reserve 只按 live label/Issue 判断当前状态。
- Supervisor 不分型。用户在当前对话自然提出安排、检查、继续、验收或收口 Zcode 时，本轮即可处理
  live Zcode；不要求启动提示词授权口令。仅从历史看到 Zcode 不触发，职责也不自动继承到下一对话。
  Zcode 返回后先真实验收，再发布全部合格任务；任务数量不设上限，但上述红线一项也不能放宽。
- 当前 live handoff 只认本文件顶部 fresh 快照。历史 Batch/队列数字全部是审计记录，后续不得复用。
- 历史 Batch #272 曾发布 #273–#285 共13项和 Reserve #286–#292共7项；这些数量不得当作当前
  队列。2026-08-14 live快照为0个`zcode-ready`、#285一个`zcode-review`外部集成blocker，其余交付
  多数曾停放在`codex-review`外部验收接口；以后每次都以 live 查询为准。Zcode离线时runtime unverified。
- Codex 侧仍使用正式 Role 链：Supervisor 新建 Reviewer/PM Session，PM 新建 Worker Session；普通任务
  由 owning/integrating PM 验收、返修和合并，需要跨 PM/架构/ownership/阶段判断时 Reviewer 才介入；
  Supervisor 只负责派遣、短证据收口、全局状态和生命周期协调。
- Supervisor 负责分支生命周期而不是逐行代码工作：一任务一分支一 PR，纯评审直接写目标 PR；每批并发任务前后检查孤儿分支，PR 合并/关闭后同轮回收远端 head、干净 worktree 和本地分支。脏 worktree 禁止强删，记录负责人和处理条件。
- 历史 Zcode 批次仍保留审计证据，但不再构成当前调度方式。正式 Codex 任务同样禁止增加无用测试、安全工程、空抽象或越过依赖门禁。
- 所有 Role 对自己的 Docker/隔离开发环境拥有完整权限；缺少依赖、系统包、运行时、CLI 或普通权限时直接 root/`sudo -n` 修复并继续，不询问用户。Supervisor 每轮调度和收口都要回看“功能开发优先、快速上线、禁止钻安全牛角尖”红线，同时只做全局统管，不下沉代替 PM/Reviewer。
- 在 Codex 正式 Role 链中，用户只与 Supervisor 对话，不直接管理 Reviewer、PM 或 Worker。Zcode 是
  独立工具；用户每轮只需新建一个 Zcode 对话并粘贴固定提示词，不参与其内部 Coordinator、Builder、
  Checker 调度。严禁 Codex Reviewer、PM、Worker 直接要求用户批准普通任务、工具、权限或实现方案；
  只有产品方向或授权范围确需变化时，下级先报告 Supervisor，由 Supervisor 决定是否向用户提问。
- 当前开发容器权限很高：能由 Supervisor 根据规则、代码、测试或 Reference 决定的事项直接批准，不把决定转交用户。仅当 Supervisor 也拿不准、现有 Reference/文档没有依据，并且确实需要产品方向或授权范围裁决时才询问用户。
- Supervisor/PM 创建新的正式 Codex 对话时，必须在创建界面将权限选项全部勾选为“完全访问”，并在启动后核验真实权限；prompt 中写“已授权”不能替代实际权限档位。无法确认完全访问就不启动，下级遇到 approval UI 只能改用替代路径或向 Supervisor 报告 blocker，严禁直接请求用户批准。
- 当前机器由多个 Linux 用户共同参与 XUI；所有用户均以 root 权限执行项目工作，但必须保留各自独立的 HOME、Codex 配置、认证凭据和 token 额度。当前用户额度耗尽时不改配置、不借用他人 token、不向用户请求 approval；用户会从另一用户环境创建新 Supervisor，新 Supervisor 直接按文档、Git/PR 和任务交接续接。
- 用户于 2026-08-08 临时允许 Supervisor 接手两个卡在批准界面的 Reviewer 工作；仅用于解除本次阻塞。后续继续严守 Supervisor 本职，不把临时接管扩张为常态 Reviewer/PM 实现工作。
- 当前 Supervisor 在本用户 token 额度允许期间持续推荐最高价值的下一项目并监控活动链；只在关键状态、风险、阻塞和验收节点汇报，不用无变化轮询刷屏。额度耗尽前必须留下真实 Git/GitHub、Role、验证、阻塞和下一推荐交接。
- 历史 usage-limit HANDOFF FREEZE 和“当前先不管 Zcode”只描述旧会话，当前均已失效；不得用它们
  覆盖本文件顶部的自然语言职责触发和 fresh live 状态。多用户仍各自使用独立 HOME/Codex 配置、
  凭据和 token，禁止混用。
- Supervisor 负责 PM Session 的创建、保留、结束和重建；PM 继续负责自己唯一 Active Worker 的生命周期。Supervisor/PM 分别监督下一级防漂移，不越级接管日常实现。
- Role Active 的唯一依据是正式 Session 独立可见、可恢复且状态为 `active`；worktree、dirty diff、进程、branch 或 Issue/PR 文本都不能替代。Supervisor 对 Worker 只做轻量、间接监控，只收所属 PM 的短证据包并管理 PM 生命周期，不查看 Worker 未提交 diff/测试进程，不联系、重启、替换或验收 Worker。PM 必须验收 Worker 启动、记录 exact Session/环境/baseline、bounded wait 并在 conflict/stopped/systemError 时保全 worktree、停止新 Worker、更新 tracking 后上报 blocker；若 PM 也停止汇报且正式 Session 停止或不可见，Supervisor 只能判 PM 链失联并恢复/替换 PM Session，不得下沉管理 Worker。
- Supervisor 必须主动监控自身防漂移：历史内容明显过多并影响当前需求理解时，立即停止新调度，写全持久交接并主动结束当前 Session，请用户创建新 Supervisor；不得在受污染上下文中继续推进。
- 上一 Supervisor 的“一轮后移交”要求已完成；当前用户已授权新 Supervisor 持续推进。未来移交前
  仍须 fixed-head 验收并合入或留下可复现 blocker、完成 PM/Worker 生命周期回收、保持
  main/GitHub/状态文档一致并确认没有悬空 Active Role；新 Supervisor 仍只能由用户创建。
- Supervisor 决定移交后，必须在最终回复向用户提供可直接复制的完整新 Supervisor 启动提示词；
  提示词必须覆盖固定模型/正式 Session、必读入口、live gate、防漂移、本职边界、当前状态与阻塞、
  下一主线选择原则和再次移交条件。只写仓库状态或临时 handoff 文件而未把提示词交给用户，不算
  完成移交。
- 所有 Role 必须严格沿唯一入口和角色路由执行，并阶段性整理自己的权属文档；可以分层、去重和压缩，但不得丢失用户要求、事实、裁决、边界、Function/接口、证据、状态、阻塞、技术债或交接。Supervisor 对全局入口、路由、摘要、状态与真实 Git/GitHub 一致性负首要责任，确保新 AI 可快速恢复且不漂移。
- Supervisor 日常可以只读本摘要，但任何用户新增、纠正或否定都必须同轮归纳进完整 `USER_DIALOGUE.md`；摘要不得替代、删减或覆盖原始信息。
