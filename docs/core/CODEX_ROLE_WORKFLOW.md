# Codex Role 工具与会话操作

职责、模型、并发、回执与验收边界只见 [DELIVERY](DELIVERY.md)，启动只见 [docs/README](../README.md#唯一启动链)，
Git 与文档同步只见 [GITHUB](GITHUB.md)。所有正式 Role 使用项目附属工具
[role-mailbox](../../tools/role-mailbox/README.md) 登记、通信、读取摘要和交接；工具不替 Role 判断业务。

工作链：创建者分配工作树 → 现有 App Server 创建独立持久会话并登记 → 非空 turn 与配置核验 →
原会话指令/回执 → 下级交付摘要与持久证据 → 上级实际验收、Git 收口 → 归档及精确回收。
创建与 Git 机制沿用现有方式，不依赖桌面创建按钮，也不自动重派。机械核对复用本工具和Git结果；业务判断仍由Role负责，不追加另一套调度系统。

按动作读下列完整章节或小节，到下一同级或更高级标题即止；已读且版本未变的内容复用。

| 触发 | 读取章节 |
|---|---|
| 首次使用 | [连接](#连接现有-app-server) |
| 所有Role日常通信 | [通信等待与续跑](#通信等待与续跑) |
| 创建/分配下级 | [工作树](#准备与分配工作树)、[创建与启动](#创建与启动) |
| 收到delivered或交接decision，确需等发送者退出 | [收尾短等](#收尾短等) |
| 交付验收或普通归档 | [收口](#收口与自动交接) |
| 本人或直属下级同账号换任，或同账号继任启动 | [共用操作](#交接共用操作)、[同账号交接](#同账号上下文交接)；Supervisor 自动交接另读[专用接续](#supervisor同账号自动接续) |
| 用户明确换账号、指定旧 Role 收尾，或账号迁移继任启动 | [共用操作](#交接共用操作)、[账号迁移](#账号迁移) |
| 额度/服务故障或原对话“继续” | 先按[DELIVERY账号情形](DELIVERY.md#账号切换与原链恢复)确定原链恢复或获准迁移，不直接创建继任 |
| 暂停/恢复 | [暂停与恢复](#暂停与恢复) |
| Reviewer获准查控制链 | [有界核查](#reviewer有界只读核查) |
| 安装/诊断检查器、手动等待、维护软提醒或工具 | 仅取下方对应章节；不预加载实验 |

## 连接现有 App Server

共享主工作区 `/work/xui` 的维护者首次执行：

```sh
/work/xui/tools/role-mailbox/setup.sh
```

源码在 `tools/role-mailbox/`；依赖、唯一消息箱在主工作区 `.local/role-mailbox/venv`、
`.local/role-mailbox/state.sqlite3`。入口通过 Git common-dir 定位同一运行区，各 linked worktree 不另建消息箱。
运行数据不提交 Git；它只保存角色映射、摘要、指令/回执和处理状态，合同及交付事实继续引用文档/GitHub。
只读 Reviewer 也可向该消息箱写自己回执/报告，不因此获得产品或文档写权限。

下文命令中的入口：

```sh
RM=/work/xui/tools/role-mailbox/role-mailbox
```

新建会话用 `codex app-server daemon version` 取得操作者自有 daemon 的 socket，按[官方协议](https://developers.openai.com/codex/app-server)
在 Unix socket 上执行 WebSocket/JSON-RPC initialize。创建、登记和接管时持久记录thread所属socket；指令、事件、检查、清队列及归档按目标thread路由，前后任可属于不同Linux用户。不会启动/重启daemon或切换HOME/CODEX_HOME/认证。跨用户socket无法直接访问时，仅用既有`sudo -n`权限打开连接并交回本进程，不读取或复制对方配置、认证、聊天文件。
版本与实测证据按 archive 索引中的“Role 工具”或“Role框架”定位；当前环境使用前核实际版本，接口不支持时直接报告错误，不退回全量聊天。批准或额外交互请求仍由原客户端处理，工具不猜测批准。

`rpc METHOD --file params.json` 保留命名、定位和归档等机械接口；正式新 Role 只用下文 `create` 创建并启动。
JSON 从文件或 `--file -` 的 stdin 读取；输出原响应且不重试。日常通信使用下文语义命令，不反复拼 RPC。

既有消息箱升级先执行`migrate`：补齐thread服务映射及可空的Reviewer只读授权，保持绑定、暂停、accepted及原记录；既有Role不自动取得审查权限。更旧的首次事件迁移仍按下方暂停规则。跨用户接管前，由前任所属环境或获授权维护者在该服务的自有环境执行一次：

```sh
"$RM" bind-runtime --thread ORIGINAL_THREAD_ID
```

该命令只核验既有项目thread并登记当前socket，不换绑Role、不清提醒、不启动会话。新建/登记后的thread自动记录，无需逐次补登记；服务不匹配即报错，不扫描其他用户目录或猜测端点。共享运行目录、数据库和锁文件须允许参与用户读写；本机sudo能力仍按DELIVERY，增加系统权限不能替代thread服务映射。

## 准备与分配工作树

1. 按唯一启动链核任务、直接上级、当前 Git/GitHub/Role、基线和允许路径，先排除已有交付。同一未完成任务通常保留原 threadId、Issue、分支与 PR；明确账号切换按[同任务继任](#同任务继任与账号切换)换绑原Role，Git任务保持唯一。
2. 创建者用 `git worktree add -b <唯一任务分支> <项目.worktrees下的绝对路径> <冻结提交>` 分配需要写入的下级工作区。
   同一产品任务的 Worker 可用 `git worktree add --detach <Worker路径> <冻结提交>` 返回提交，不另建第二条产品分支/PR。
   只读 Reviewer 可使用明确只读的既有 cwd；Supervisor 可在 assigned 共享根协调。
3. 工作树应包含冻结任务文件及适用文档版本。核路径、branch/detached、HEAD、允许路径；保留他人未提交成果和指定保全资源，不另建共享文档副本。
4. 为本次 Role 任务确定消息箱标识：Supervisor 使用 `SUPERVISOR`；PM/Reviewer/Worker 标识带所属任务 Issue，例如 `PM04-1411`。
   新任务用新标识；同一任务换继任会话按下文 `finish-handoff`。创建提示带本人/直接上级标识、消息箱路径和本页通信章节。

## 创建与启动

创建前评估任务并按 DELIVERY 的默认/允许升档选定 model/effort，连同完整非空提示、已分配 `cwd`、Role/上级/目标/合同写入一个 `request.json`。保存初始配置；后续默认沿用最近已核值，新 turn 升档按 DELIVERY 和下方通信章节，不在运行中修改：

```json
{
  "role": "PM04-1411",
  "kind": "PM",
  "parent": "SUPERVISOR",
  "goal": "冻结领域目标",
  "contract": "/path/to/task.md",
  "create": {
    "cwd": "/path/to/assigned/worktree",
    "model": "DELIVERY_MODEL",
    "config": {"model_reasoning_effort": "DELIVERY_EFFORT"},
    "approvalPolicy": "never",
    "sandbox": "danger-full-access"
  },
  "start": {
    "model": "DELIVERY_MODEL",
    "effort": "DELIVERY_EFFORT",
    "approvalPolicy": "never",
    "sandboxPolicy": {"type": "dangerFullAccess"},
    "input": [{"type": "text", "text": "非空启动提示；包含本人/直接上级和首次核验后的状态报告要求"}]
  }
}
```

Worker 将 `kind` 设为 `Worker`、`parent` 设为自己的 PM 标识；Reviewer 的直接上级为 Supervisor。
若创建的是新 Supervisor Role，省略 `parent`。创建者在自己的 Role 身份下执行：

```sh
"$RM" create --file request.json --result /path/to/new-created-result.json
```

工具在**同一 App Server 连接**中执行 `thread/start`、立即把返回的 threadId 写入独占结果文件并同步落盘、登记 Role、
对该原 ID 执行首个非空 `turn/start`。成功结果含真实 `thread_id`、`turn_id` 和 `rollout_exists=true`；
之后可用 `rpc thread/name/set` 给原 ID 命名。提示按 DELIVERY 的最小上下文清单，要求首次核验后 `report --kind status`；
启动回执与任务证据仍写本人允许的任务材料。已登记的 Role 不重复普通 create；同任务继任按下文 `create --successor` / `finish-handoff`。
已有用户会话首次绑定 Supervisor 消息箱时，用 `register --role SUPERVISOR --kind Supervisor --thread <已有真实threadId> --goal <目标> --contract <合同>`；
这是登记已有会话，不创建新会话。

核结果文件中的 threadId/turnId、基线和实际配置，用 `status --live`、按 cwd 过滤的 `rpc thread/list` 及可用桌面列表核独立可见。列表在工具侧分页定位指定 ID，只返回匹配条目和分页是否结束；找到后停止，结果不明才扩大范围，不把全局或归档列表正文带入模型。
`thread/start` 先公布预定 rollout 路径，首次 turn 前该文件尚不存在；独立执行 `rpc thread/start`、再等人工登记/命名、最后 `rpc turn/start`
可能在首 turn 前打开侧栏时遇到缺失文件；若连接已断开且空会话被卸载，后续首 turn 也可能失败。跨连接不等于必然失败，
但正式 Role 不采用这种允许人为停顿的分步创建用法。工具把创建、登记、首 turn 连续执行，缩短这个窗口；
App Server 0.158.0 尚无创建时强制落盘参数，底层发布至首次 turn 落盘之间的极短窗口仍需上游修复。
排队 clientThreadId、桌面 projectId/hostId 不能替代 App Server threadId。
退出码2表示尚未确认完整成功：`stage` 可为 `pending`、`thread_created`、`registered` 或 `turn_started_unverified`，失败时还含 `error`/`outcome`。
其中 `turn_started_unverified` 表示已有首turn ID但本次尚未确认文件，不等于首turn被拒绝。保留文件与原 ID，只查该请求、cwd、时间和完整分页；
不改结果路径重派、不补造第二条会话。没有确认原首 turn 的情况下不把空 thread 当作已执行。

## 通信等待与续跑

日常使用重要事件推送；`send`保留给直接管理者的明确指令、纠偏和影响依赖的文档通知。上级将内容写入UTF-8文件，用稳定且唯一的指令ID发送；model/effort默认沿用目标任务最近已核配置；原turn自然结束且任务仍需继续时，可按DELIVERY在原thread的下一turn升档。原指令写明新配置、原因和仍适用的目标/合同，不重新套默认值覆盖升档选择：

```sh
"$RM" send --from SUPERVISOR --to PM04-1411 --id priority-A-001 --file instruction.txt --model MODEL --effort EFFORT
"$RM" outbox --role SUPERVISOR
"$RM" status --viewer SUPERVISOR --role PM04-1411
```

PM 以自己的标识执行同样命令管理 Worker。运行中自动 `turn/steer` 并核 fresh expectedTurnId；已结束 turn 则原 thread 的 `turn/start`；
未加载先 `thread/resume(excludeTurns=true)`，随后重新读取runtime/最新turn，再决定start或steer；resume可能消费已有队列，不能复用恢复前的空闲状态。原权限保持；运行中 send 必须传当前配置，拟升档留待下一 turn，不能用不同配置 steer 或为此打断。新 turn 显式传入本次选定值，随后用 `status --live` 核实际 turn/model/effort并更新原任务记录；工具不会校验项目允许矩阵，由直接管理者按 DELIVERY 判断。发现配置不符或请求结果不明时先核原结果，不重复新建。
已验收或归档任务不自动重启，同一指令 ID 永不重发。每次RPC调用最多等待30秒，无关通知不延长期限；超时不自动重发。结果 `unknown` 时用 `reconcile --id 指令ID` 定向核原输入，找不到仍保留 unknown，不换 ID 盲发。
暂停任务先按下方“暂停与恢复”处理原授权，`send`不绕过本Role或上级链的本地暂停/accepted门槛。

`send`只附原指令标识、可执行回执命令及本节指针；报告用法以本节为准，不随每条指令重发。下级理解后明确填写安排；未处理可先 received，处理后 handled：

```sh
"$RM" ack --role PM04-1411 --id priority-A-001 --stage handled --summary 'A 正在执行，B 尚未启动，已调整安排'
"$RM" report --role PM04-1411 --kind status --phase implementing --summary '当前阶段与安排'
"$RM" report --role PM04-1411 --kind blocked --phase waiting --summary '阻塞原因、影响与所需输入' --evidence /path/to/evidence.md
"$RM" report --role PM04-1411 --kind decision --phase waiting --summary '需要上级裁决的问题、选项与影响' --evidence /path/to/decision.md
"$RM" report --role PM04-1411 --kind checkpoint --phase scope-frozen --summary '能力范围、真实调用链与剩余边界' --evidence /path/to/task.md
"$RM" report --role PM04-1411 --kind delivered --phase ready --summary '交付摘要、验证及剩余边界' --evidence PR_URL --evidence /path/to/verification.md
```

每次 report 替换当前阶段、摘要、阻塞/待决策项、证据及更新时间；普通阶段变化才用 status，不定时汇报。
`report/send/handle`返回精简执行回执：report保留Role身份/绑定、state/phase/paused、更新时间、消息ID及投递结果；send省略重复指令正文；handle省略原消息正文/证据，保留处理人、时间和实际处理结论。错误、unknown状态及投递结果仍返回，执行回执不证明业务完成。完整原文和证据仍持久保存，按需从status、attention/inbox、instructions及已授权的review-evidence读取，不为核回执额外查询一遍。
`status`输出将初始目标放在`registration.goal`，当前任务事实在`role.summary/contract_ref/evidence`；历史诊断在`diagnostics.last_runtime_anomaly/last_check_error`。存储记录保持完整。只有`--live`的`live`及`observed_at`是本次原生核验；未查询不推断恢复。旧诊断没有可靠发生时间/thread时不补造，按原异常turn定向取证；新绑定健康不删除旧问题或消息，也不把旧503当当前失败。
PM同一能力目标内的中间任务/PR完成用`status`携带结果证据并继续，整个获派目标完成才`delivered`；Worker/Reviewer按各自独立任务交付。[能力检查点](DELIVERY.md#能力检查点)用`checkpoint`，不把普通取版回执或每次提交转成检查点。

重要report先落盘，提交前完成资格核验，再尝试直属上级当前thread的`thread/queue/add`；忙碌时排在当前turn之后，loaded-idle可自动启动，notLoaded时通过同一原thread的`thread/resume(excludeTurns=true)`消费。普通status/ack不进入此链；发送方或管理客户端退出不丢消息，通知不更换原任务model/effort。
同一管理者已有待执行或结果未明的提醒时合并；提醒只要求读取当前消息箱，不冻结一份旧消息列表。mailbox消息ID与持久投递记录负责去重，已处理的同一未变事件不再启动管理者；重要报告的phase变化视为新事件，即使摘要和证据路径相同。原生clientUserMessageId不能当幂等保证；提交结果不明先核原队列/原请求输入，保留unknown，不盲目重发。管理者需明确核投递时可执行`push --role 本人标识`，仍受同一门槛与去重约束。
提交前读取失败不登记未知提交；queue/add明确拒绝记rejected，原消息保留待下次正常check/push投递。已提交但回包不明，或提交成功后resume失败，继续核原请求，不能当未发送另投。
定向诊断投递用`notifications --role 本人标识`读持久账本；cancelled表示原生delete确认删除，retired表示原输入已确认消费，不能据此宣称撤回了turn。清理时队列与原turn/items均找不到请求，仍是未知结果：保留`cancelling`和消息关联，不换绑、不释放重投；原执行者核同一请求，后续check只续核和清理。

收到原生提醒，先执行：

```sh
"$RM" attention --role SUPERVISOR
"$RM" handle --role SUPERVISOR --message MESSAGE_ID --note '处理结论或所发后续指令ID'
```

`attention`一次读取当前未处理重要事项；本Role或上级链paused/accepted时返回`state=held`及空事项，结束本turn。正常返回后按[DELIVERY消息分类](DELIVERY.md#空闲等待与唤醒)处理；事项完成才handle，交付仍须独立验收后accept。普通回执用`inbox`读取，查看本身不处理消息。

`inbox/outbox`默认省略已验收任务中传输accepted且回执handled的旧指令流水；未收口下级的全部指令及未处理回执（含ack_handled）、任何未确认传输/回执及所有未处理重要消息仍返回。`task_state`标明所属任务状态，旧任务的未确认记录不表示应重启accepted Role。查询不删除、handle或推定动作完成；追溯旧流水时显式加`--all`，inbox仍只返回未handle消息。已有`--current`调用与默认相同。同任务继任的`instructions`仍返回完整原指令，已handle但动作未完的事项仍按DELIVERY交接包承接。

读取边界按DELIVERY：日常status/inbox/outbox/attention只看摘要。明确异常或证据不足时先`status --live`取最新turn的ID/status/error，
需要细节再用 `rpc thread/items/list` 限定 threadId/turnId/分页；不默认 `thread/read(includeTurns=true)`。
文档通知与回执的精确版本要求只见GITHUB。跨PM普通接口仍在对应Issue/PR直接对齐；需要安排某个Role执行时，由其直接上级发送工具指令。

## Reviewer有界只读核查

仅用于明确的[具体治理问题核查](../routes/REVIEWER.md#具体治理问题核查)，不用于周期到界后的续任审核。Supervisor在原Reviewer任务写明问题、来源区间及为何需要读取自己的控制链；创建请求顶层可加：

```json
"review_scope": {"since": "2026-10-05T00:00:00+00:00", "until": "2026-10-05T03:00:00+00:00"}
```

时间是示例，实际按原问题限定必要来源区间，含时区且终点不晚于创建时。新登记的既有Reviewer可由创建者用`register --review-scope scope.json`授予相同字段。授权只在原创建/登记时固定，subject自动取直接上级；已有角色不重复register，继任保留原范围，不能在successor请求扩大。普通Reviewer无此字段即无权限。

Reviewer以自己的身份执行，无需连接或唤醒任何原生会话：

```sh
"$RM" review-evidence --role REVIEWER_TASK
```

返回其直接上级收到的messages及发出的instructions，保留原ID、正文/证据、传输、回执和处理字段。纳入截止until已存在、since起新增的记录，以及更早仍未处理或在since之后处理/更新的延续事项；until之后新建的记录不纳入。处理字段是`observed_at`读取时最新事实，不是until时刻快照，工具不重建历史状态。区间不足由原任务明确另一个判断范围，不由Reviewer改参数扩权。

查询只读，不handle/ack/accept、不投递、不解除pause，不授予Supervisor身份或Worker实现读取权。来源区间需由Reviewer对原任务核完整性；该命令也不能证明公开/native来源中的所有语义错误已被识别。

## 暂停与恢复

暂停本人或直属下级时先保存明确标记和原因，再清除该Role及其所属链尚未执行的本集成提醒；业务消息、指令和回执保留，不删除用户自己的队列输入。已消费提醒所关联的未处理事项也解除旧投递关联，获准恢复且原生状态允许后由正常check/push接续；已处理事项不重放。父级暂停由链继承，不需要把每个下级的本地标记改写一遍：

```sh
"$RM" pause --from SUPERVISOR --role PM04-1411 --reason '本任务明确暂停原因'
"$RM" unpause --from SUPERVISOR --role PM04-1411
```

本人暂停/解除时`--from`和`--role`相同；使用当前授权，不因接手或工具升级擅自解除生产暂停。`unpause`仅清除指定Role的本地标记，不启动turn、不解除祖先暂停。原生最新turn为interrupted时，自动投递会重新标记暂停；需要继续原任务时，由直接管理者在获准解除后显式send续跑原thread，再处理保留事项，不用queue/start绕过手动停止。

自动queue与resume之前，工具fresh核当前绑定及上级链的暂停、accepted、归档和原生运行状态；发现原生手动停止即置paused并清本集成提醒。通过统一`rpc thread/archive`或`rpc turn/interrupt`操作已登记的本人/直属下级时，也先登记暂停并清提醒，再执行原生动作；不要绕开统一入口后假设消息箱同步完成。
桌面操作与队列自动消费存在竞态：已消费为turn的提醒不能靠queue/delete撤回，清队列不等于中断已有执行，不承诺原子零唤醒。提醒turn先读attention门槛，held即结束；已执行工作仍按原授权处理。归档态原生queue接口可能拒绝操作，因此先清本集成待执行项再归档。

## 收尾短等

已登记直属下级的delivered，或确需等退出的交接decision，使用其原消息ID：

```sh
"$RM" settle --from SUPERVISOR --message MESSAGE_ID
```

该只读命令静默观察原thread/turn，最多60秒（含连接/RPC预算），内部约两秒取一次精简状态；等待不持消息箱锁、不启动模型、不改状态或处理消息。已有自然completed/error=null、idle/notLoaded且无排队输入则立即返回settled。它不证明产品合格或子链安全，accept/archive仍核最新事实。

返回pending表示到期或仍有排队输入；保留原报告，按DELIVERY结束，不重复调用。changed表示原报告/绑定/turn已变；held为暂停或已验收；handled为decision已处理；failed或命令错误保留真实异常，由管理者定向处理。超时的观测错误随结果返回，不当作已结束。

宿主返回session_id时只续同一命令，不重启计时、不写等待进度。未绑定继任不适用此命令，按下方[同任务继任](#同任务继任与账号切换)登记待交接接续。

## 手动等待诊断

`wait`保留用于明确的手动诊断或测试，不承担常态监管：

```sh
"$RM" wait --role SUPERVISOR
```

默认600秒，重要事项到达即返回；无消息时由Linux inotify阻塞本地提交，普通status/ack不使其返回。`timed_out=true`只表示期限内无待处理事件，不证明业务失败或交付；诊断完成后按实际事项继续或结束，不循环续挂管理者turn。
宿主返回running/session_id时续同一调用；遵守宿主输出/调用时限，不为凑进度查状态或写业务事件。进程已阻塞不证明整个会话零推理/token，不能靠提示词或屏蔽事件宣称静默。

## 项目级机械检查

用一个项目级入口每300秒检查：原生turn失败、下级异常结束而未报告交付/阻塞/待裁决，已报告交付/待决事项的自然终态，已登记Supervisor交接的前任终态，以及重要消息未解决的投递问题。只取必要runtime/turn摘要和持久投递记录，不读全量聊天或分析代码，不自动重派、中断、验收；单个Role/通知的服务读取失败记录原错误并继续核其余项，不把未查到当健康；管理者空闲但仍有下级执行是正常状态，turn completed不作为交付。

```sh
"$RM" check --quiet
```

该命令执行一次机械检查；无新事件时无stdout、不调用模型、不发聊天消息。新运行异常生成`runtime_error`给直属上级，同一异常只通知一次，有新事实才更新；投递结果未明核原请求，不制造新的提交来试探。

检查器对尚未accepted的delivered、尚未handle的decision观察最新turn自然completed/error=null且runtime idle/notLoaded，生成一次`runtime_settled`给直属上级，引用原报告和实际thread/turn；去重保存在原消息记录，同一turn不会每轮重发。已处理decision不再触发终态提醒；handle同时处理关联该decision的既有终态消息，清理仅限本集成未消费提醒。原提醒未消费时合并，已消费则接续上级核原事项、最新队列及子链事实；普通status/ack仍静默，不把该事件当验收或子链已安全返回。它按现有300秒检查周期发现，不承诺即时唤醒。暂停/accepted门槛保持。队列消费不等于事项已处理；同一未变事项不会仅因未handle就每轮重发。

Supervisor待交接按下方`defer-handoff`登记，由同一check观察前任自然结束，向指定继任投递接续提醒。它不创建会话、代替理解核验或自动换绑/归档；条件未满足时静默，完成后清待办。

在当前用户已有cron启用唯一项目级检查项：

```sh
/work/xui/tools/role-mailbox/setup.sh --install-check
```

普通`setup.sh`安装依赖并init或migrate；`--install-check`另安装每五分钟的`check --quiet`，日志在共享运行区`.local/role-mailbox/check.log`，cron固定调用Git common-dir对应主工作区入口，不依赖可回收的linked worktree。不为每个Role起守护进程，不另起daemon；原生桌面定时任务会调用模型，不作为此检查入口。安装与真实启用须分别记录，仓库交付或TEST成功不表示生产已启用。
尚无事件表的旧库必须显式`migrate`，保留Role、消息、指令和回执，并将所有旧Role置paused；新库新登记Role本地paused默认为0，仍受上级链限制。迁移、检查安装和恢复是不同动作，不能用启用检查来自动复工旧任务。本轮旧库新增的待交接字段不改变已有Role暂停；修改源码后须先migrate并更新原cron项，不能只改文档。首轮真实部署范围见[实施边界](../archive/2026-10-03_USER_ROLE_EVENT_PUSH.md#实施边界)。

## 收口与自动交接

下级完成本人收尾后用delivered返回最终包并自然final。产品由 integrating PM 亲验、合并并收口 Worker；Supervisor 核 PM 的能力证据短包与生命周期，文档由获授权集成者验收合并，均按[DELIVERY](DELIVERY.md#文档与完成责任)各自职责执行；报告先到时用一次[收尾短等](#收尾短等)。证据写入成功后，正常收口只执行：

```sh
"$RM" close --from SUPERVISOR --role PM04-1411 --delivery DELIVERY_MESSAGE_ID --evidence /path/to/acceptance.md
```

PM对Worker、Supervisor对Reviewer相同。`close`依次核原绑定、自然completed/error=null、无活动执行/用户排队输入及直接子任务已accepted，复用原`accept`登记验收并清本集成提醒，再fresh核旧ID、归档及按所属服务精确读回。结果包含验收后的Role和归档条目；任一步失败停止，不隐式中断。验收后归档失败不撤销验收：核原结果，用**同一delivery和同一验收证据**重调，已归档则只读回，不重发归档。它不代做产品验收或证明完整资源回收；不能把PM中间PR当整个目标完成。

`accept`仍用于只登记验收的明确场景：锁定新工作并处理相关终态提醒，accepted不得takeover/unpause。清理失败按原证据重调，不重开任务；`handle`仅登记事项处理，不能代替验收。诊断或已有手动继任仍可使用`rpc thread/archive`：当前绑定及前任均fresh核无活动执行，当前绑定先清本集成提醒再复核；按原cwd/服务精确读回。跨服务列表使用`rpc thread/list --runtime-thread THREAD_ID --file params.json`。

必要中断由管理者决定，用`rpc turn/interrupt`并等实际终止，不凭超时中断。确需恢复归档可见性时显式`rpc thread/unarchive`，不启动新turn或解除暂停。依赖命令须检查前步exit_code，不能让后一步成功掩盖前置失败。

## 同任务继任与账号切换

本节接续原 Role 与原任务。先读共用操作，再读实际情形分支；职责、交接包及授权只取 DELIVERY。普通重连读原消息箱，原对话“继续”按[账号情形](DELIVERY.md#账号切换与原链恢复)恢复原链，不进入继任流程。

### 交接共用操作

1. **核原包与创建权。** 读取原 Role 摘要、持久任务/Git成果、旧 threadId 与所属服务、已有请求/结果及继任 ID。前后任直接读同一原包，不经上级转述另造一份。PM/Reviewer 继任由当前 Supervisor 创建，Worker 由当前 PM 创建；Supervisor 由可运行的前任或获授权人工终端创建，用户已创建则直接使用。满足对应分支前提后再创建，接管前确认旧任无在途执行，新旧任不同时执行业务。
2. **启动唯一继任并核理解。** `successor.json` 包含原 `role`、`create`、`start` 三项，后两项结构沿[创建与启动](#创建与启动)。提示带原包、停止位置和核验后动作；Role 类型、parent、目标和合同自动沿用，model/effort 依 DELIVERY 显式传最近已核配置或获准升档，工具不自动复制。

```sh
"$RM" create --successor --file successor.json --result /path/to/new-successor-result.json
```

同一连接创建并启动非空首 turn；结果含 `successor=true`、`previous_thread_id`，不登记第二个 Role，也不立即换绑。保存原请求和结果，退出码2或结果不明只核原请求，不改结果路径重派。首 turn 准备计入并发；临时重叠必要性由创建者判断，工具不代判，按 DELIVERY 记录新旧任、重叠原因及退出条件，不扩业务槽。

继任首 turn 按 DELIVERY 的本次接续范围核来源/理解、环境/配置及目标会话持久可见性，在原包指定位置写回事实与下一动作。元数据取 `thread/read(includeTurns=false)`，最新终态限定 `thread/turns/list` 页数；有缺项才按 threadId/turnId/条目定向读 `thread/items/list`。大 JSON、清单和命令输出先在工具侧提取所需字段或完整相关段落，模型只接收当前判断所需内容；截断时补缺段，不反复重放整个输出。旧资料读取不 resume、不启动旧 turn；创建者按新 ID 核回执和配置；未换绑时 `status --live` 仍指旧任，继任不得冒用 Role 的 report/ack。

3. **接管、归档并读回。** fresh 核前任无活动执行或用户排队输入、继任核验已完成；下级返回事实出现新执行或矛盾时先按 DELIVERY 处理原链。继任本身或获授权人工终端执行下列命令，其余 Role 换用自己的标识：

```sh
"$RM" finish-handoff --file /path/to/new-successor-result.json
"$RM" instructions --role WORKER_TASK
"$RM" inbox --role WORKER_TASK
"$RM" outbox --role WORKER_TASK
```

`finish-handoff` 核原结果旧/新 ID 和当前绑定，拒绝活动前任或用户排队输入，复用 takeover 换绑后 fresh 核旧任、归档并按原 cwd/服务精确读回。换绑后归档失败用同一结果重调，不误认新绑定或重建继任。Role、parent、目标、合同、暂停、业务记录及下级绑定保持；真实 error 依分支保留，interrupted 仍置 paused。登记的待交接在归档读回并清理本次提醒后完成，归档未完保留待办。工具不核业务 ready，也不通知下级。

用户已创建且无 create 结果时，显式 `takeover --role ROLE --thread NEW_ID`，不伪造结果或重复 create/register。该命令在清旧提醒前后核无活动执行，清理失败保持原绑定；只换 thread/cwd 并投递符合门槛的事项，不创建或迁移下级。随后自行 `rpc thread/archive` 旧 ID 并精确读回；`finish-handoff` 已返回归档条目的不重复手工归档。

归档前须再核旧 ID 最新 turn 与在途执行：队列可能在前次检查后消费，换绑不保证跨系统零竞态。旧提醒已成 turn 时等其按原安排自然结束，不用 archive 中断；已消费提醒不称撤回，用户输入保留。原生手动归档不换绑；旧元数据或清提醒明确因已归档而被拒绝时，获授权者先 `rpc thread/unarchive` 恢复可见性（不 resume），再接管原继任；清理失败不改库绕过、不再新建。

4. **承接消息并通知接续。** 读回绑定、原任务/成果、下级状态、暂停及未处理事项；完成前任归档读回后再发可能唤醒下级的通知或续派，退出临时重叠。`instructions` 返回自己的原指令全文、原接收 thread、传输及回执；查询不重投、不改回执，新任不得 ack 前任指令。unknown 由直接上级按原 ID reconcile，找不到仍保留；结合成果以新指令 ID 只表达剩余工作，不重放已执行部分。上级换任后原 outbox 和下级未处理消息仍由稳定 Role 承接。

有直属上级的新任一次 `report --kind decision --phase takeover-complete`，报告旧/新 thread、绑定/归档、原包、成果/剩余项与可执行安排；无上级不发。该回执不再申请许可，也不解除停新增安排。管理者新任还用 send 通知直属未收口下级接续人、同一 Role 及原任务安排，优先合入下一条接续指令，在依赖工作恢复前到达；不逐层广播、不等全员 ack、不唤醒 accepted Role。暂停下级的通知留原任务，获准恢复时送达，不为通知解除 pause。

通信面向稳定 Role：下级用 report 反馈原 parent，上级用 send --to ROLE，新投递解析当前绑定。下级不查上级绑定、不改 parent 或私发历史 thread。换绑处理旧 thread 本集成提醒并向新绑定投递未处理重要消息，不代表已消费 turn 撤回。创建/ready、换绑、归档、通知各自取证，接手不等于产品验收或待决已解决。结果、保全及下一步落原任务/GitHub，不依赖隐藏聊天。

| 当前阻塞 | 处理 |
|---|---|
| 创建或首 turn 结果不明 | 保存原 request/result，定向查原 ID/turn/列表，只续原请求；未找到仍 unknown，不重复 create |
| 旧任 active 或旧提醒已成 turn | 保留当前继任，旧任只续保全交接；依分支核终态再接管/归档。有上级者由上级接续原继任，已登记 Supervisor 交接由同一 check 接续 |
| 本 Role 或祖先显式 paused | 自动 create 拒绝；未获解除授权保持暂停。用户已创建继任可显式 takeover 并保留暂停，不用 raw 新建/queue 绕过 |
| 旧服务不可访问、终态/清提醒不可核或关键合同缺失 | 记缺项及 owner，停在当前步骤；恢复原服务或补来源后续原请求，不改 DB 或假称已读 |
| failed/error 非 null | 保留真实错误，原链判断服务恢复、额度或获准迁移，不改称自然 final 或以换人掩盖故障 |

所有阻塞都保留原任务，不以 accepted 腾槽。

### 同账号上下文交接

沿直属链停新增，按[安全交回与换任](DELIVERY.md#安全交回与换任)核下级及其子链当前段安全返回，再创建继任。未完 Role 用 decision 交回成果、未决和剩余项并自然结束 turn，不须先解决全部未决，不假 delivered/accept；新任沿原链续未完目标。

有上级者以 decision 通知上级，带原包、Role、触发和已有请求/继任 ID，由其按原创建权安排。PM/Reviewer/Worker 同账号继任创建前，核对应旧任最新自然 final、completed/error=null 及无在途执行；Supervisor 自动交接另读下方专用接续。工具不强制查子链，创建者不能以 raw 创建绕过安全返回、暂停或原权限。

### 账号迁移

先按 [DELIVERY 账号情形](DELIVERY.md#账号切换与原链恢复)确定整链迁移或指定旧 Role 一轮收尾，核同一任务及各层创建权。获准收尾者等该轮结束；对应继任从持久成果取原包，核旧任真实终态、所属服务及无在途执行，不要求无额度旧模型重新运行、回归或补报告，也不把 failed/error 改写为自然 completed。旧服务不可核时停在共用操作的对应步骤。

新建使用新 Linux 用户自有 HOME/CODEX_HOME、配置、认证和额度，不复制旧认证；共享资源须可访问。旧 thread 缺映射时，由获授权维护者在其所属用户环境执行 bind-runtime，无需旧模型运行。各继任定向读对应前任必要资料，Supervisor 不越级读 Worker 实现或创建 Worker。

迁移不重建 Git 任务、重做已交成果或唤醒 accepted Role；原指令接收 thread/ack 和暂停保持。整链完成、指定旧账号收尾退出条件按 DELIVERY 判断，留旧账号者仍通过已登记服务通信，未整体迁完如实报告。

### Supervisor同账号自动接续

前任在下级安全返回后创建唯一继任。继任完成来源/理解核验，再核前任最新自然 final、completed/error=null、无在途执行及空队列，按共用操作换绑归档后续原授权；可在首 turn 直接完成，无须先结束准备 turn。

前任核真实启动和理解回执后，退出前用原 create 结果登记，随后立即自然 final：

```sh
"$RM" defer-handoff --file /path/to/new-successor-result.json
```

`deferred` 只证明旧/新 ID 及原结果入口已持久保存，不换绑或发送提醒；同一结果重复登记复用原待办。仅该 Supervisor 原任、相同继任或获授权人工终端可登记。结果不明只核原 ID，不重 create；前任不另编排 queue/add 或 turn/start。

继任可静默短等一次最多60秒；仍不满足接管条件则保存未完项并自然结束。项目级 check 观察前任最新自然 completed/error=null、无活动执行及排队输入后，向原继任投递原结果入口；notLoaded 按原 ID 加载，正在执行则留原队列。直接完成交接时清本次未消费提醒，check 不代核理解、换绑或归档。

接续与普通业务提醒分别去重，复用同一持久通知账本及原生队列。已排队或结果未明只核原请求；明确拒绝可后续检查重试。同一前任 turn 的提醒已消费时不周期重发，前任新 turn 结束才是新接续事实。暂停保留待办并清本提醒，已消费提醒也不绕过暂停；明确恢复后续原待办。异常、旧服务不可核或 unknown 记问题及 owner，不把用户新输入或失败 turn 当自然交回，不改变接管前提。

## 压缩后软提醒

项目定义在[`.codex/hooks.json`](../../.codex/hooks.json)，只用`SessionStart`的`^compact$`输出一条静态提示；自查内容唯一见[DELIVERY](DELIVERY.md#上下文恢复自查)。不读transcript/DB、不调用模型或mailbox、不计数、不阻断工具，不因提示创建Reviewer或继任。它提供根会话压缩后的检查机会，不保证提前压力提示、辅助agent覆盖或识别全部误解。

启用由实际用户/项目维护者按[官方Hooks流程](https://developers.openai.com/codex/hooks)操作：先取得指定版本，在实际cwd用公开`/hooks`或`hooks/list`核source、定义和精确hash，再通过公开界面审核信任该定义。项目层信任与hook信任分别核，不全局默装、不用bypass或直接修改信任存储。当前0.160.0在linked worktree的实测与[固定源码](https://github.com/openai/codex/blob/7f892275e31002f0422477c6219189284560e689/codex-rs/config/src/loader/mod.rs#L1787)表明hook声明来自主checkout对应的`.codex`；仅在worktree写文件不代表已加载。共享根取版由有权维护者处理，不能借启用越过assigned写入边界。

配置交付、列表发现、信任启用和实际注入分别取证。在独立TEST核一次手动压缩后的下一模型请求，以及一次turn内自动压缩后的同turn续跑：应能找到本提示进入上下文的真实记录，并沿原thread继续。手动compact API不算auto样本，静态JSON/printf成功不算注入；测试不诱发生产Role压缩。原thread是否刷新配置以实际记录为准，不为加载提醒强制换任；未信任、失败或未加载的覆盖如实记未验证。合并后的精确版本与各用户实际加载/覆盖回执落原Issue，按[GITHUB](GITHUB.md#相关文档的及时同步)沿直属链同步，不借取版解除暂停。

## 工具维护与验证

在待验证的仓库 checkout 根运行，解释器取共享运行区：

```sh
/work/xui/.local/role-mailbox/venv/bin/python -m unittest discover -s tools/role-mailbox -p 'test_*.py'
/work/xui/.local/role-mailbox/venv/bin/python tools/role-mailbox/live_test.py \
  --run /work/xui/.local/role-mailbox/NEW_TEST_RUN --model MODEL --effort EFFORT
```

第二条只在需要实测时执行：替换MODEL/EFFORT，并选尚不存在的测试目录；创建四个明确标记的TEST会话和独立消息箱。脚本使用默认完整300秒quiet检查，覆盖原生busy/idle/notLoaded、提醒合并、暂停、takeover和真实父会话处理；创建/通信/验收使用公开命令，正常管理不运行此脚本。
unknown、丢回包等协议异常由`test_events.py`在隔离SQLite中做行为测试，不把故障注入称为原生实测。源码、结果与各项覆盖/限制见[工具README](../../tools/role-mailbox/README.md)；已核来源与实际验证由archive索引按“Role事件推送”或#1818定位。
