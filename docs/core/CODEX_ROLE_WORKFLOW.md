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
| 所有Role日常通信 | [回执与报告](#回执与报告) |
| 管理者发送指令、处理提醒或回执 | [管理者操作](#管理者指令与事项处理) |
| 投递异常、unknown或证据不足 | [定向核查](#投递与异常核查) |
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
4. 为本次 Role 任务确定消息箱标识：产品主线 Supervisor 使用 `SUPERVISOR`；用户明确独立且无parent的维护任务使用独立标识，不换绑产品主线。PM/Reviewer/Worker 标识带所属任务 Issue，例如 `PM04-1411`。
   新任务用新标识；同一任务换继任会话按下文 `finish-handoff`。创建提示带本人/直接上级标识、消息箱路径和本页通信章节。

## 创建与启动

用户在已信任的 XUI 项目根目录手动新开 Supervisor 对话时，[项目配置](../../.codex/config.toml)提供 Supervisor 默认模型和 effort。需要升档时按 DELIVERY 显式选择。其他正式 Role 由直属创建者在下面的创建与首 turn 请求中显式传入该 Role 的配置。

创建前按 DELIVERY 明确[本任工作区间](DELIVERY.md#本任工作区间)，再按[当前模型表](DELIVERY.md#role-模型与-session-生命周期)的默认/允许升档选定 model/effort，连同完整非空提示、已分配 `cwd`、Role/上级/目标/合同写入一个 `request.json`。新建及继任都取当前模型版本；同任务继任按 DELIVERY 将最近配置对应到当前允许范围，不直接复制历史请求中的旧版本或已不允许的 effort。工具原样传递显式参数，不内置第二份模型矩阵或自动改写旧请求。保存初始配置；同一会话后续默认沿用最近已核值，新 turn 升档按 DELIVERY 和下方通信章节，不在运行中修改：

```json
{
  "role": "PM04-1411",
  "kind": "PM",
  "parent": "SUPERVISOR",
  "goal": "冻结领域目标",
  "contract": "/path/to/task.md",
  "work_interval": {
    "scope": "本任完成已选能力的合同冻结、集成及验收",
    "end_condition": "本能力交付及必要收口完成，在承接另一能力前复议",
    "review_triggers": "证明材料或返修明显增长、依赖变更、上下文负担增加"
  },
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

新Role和同任务继任都须提供`work_interval`的三个非空文本字段；`end_condition`包含[到界接续](DELIVERY.md#本任工作区间)的结果与接续动作。工具在原生创建前校验，将区间与反思指针附入首turn并保存到原结果文件；材料齐全不证明范围或完成判断正确。已登记会话在原任务补区间，用首次适用status引用，不重复register/create。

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

日常取[回执与报告](#回执与报告)；管理者发送指令、处理事项再取[管理者操作](#管理者指令与事项处理)；投递异常、unknown或证据不足时取[定向核查](#投递与异常核查)。等待与是否继续只取[DELIVERY](DELIVERY.md#空闲等待与唤醒)。

## 回执与报告

`send`附原指令标识、可执行回执命令、本节指针及本任区间复核提示；报告用法以本节为准，不随每条指令重发。下级理解后明确填写安排；未处理可先 received，处理后 handled：

```sh
"$RM" ack --role PM04-1411 --id priority-A-001 --stage handled --summary 'A 正在执行，B 尚未启动，已调整安排'
"$RM" report --role PM04-1411 --kind status --phase implementing --summary '当前阶段与安排'
"$RM" report --role PM04-1411 --kind blocked --phase waiting --summary '阻塞原因、影响与所需输入' --evidence /path/to/evidence.md
"$RM" report --role PM04-1411 --kind decision --phase waiting --summary '需要上级裁决的问题、选项与影响' --evidence /path/to/decision.md
"$RM" report --role PM04-1411 --kind checkpoint --phase scope-frozen --summary '能力范围、真实调用链与剩余边界' --evidence /path/to/task.md
"$RM" report --role PM04-1411 --kind delivered --phase ready --summary '交付摘要、验证及剩余边界' --evidence PR_URL --evidence /path/to/verification.md
```

每次 report 替换当前阶段、摘要、阻塞/待决策项、证据及更新时间；普通阶段变化才用 status，不定时汇报。
无parent的Role允许本地`status`、`blocked`、`delivered`，返回`message_id=null`，不向自己排队。顶层 blocked 除原 summary 与 evidence 外，须传 `--wait-for user-decision` 或 `external-input`、`--remaining-work '剩余用户流程为什么都要等该输入'`。前者引用用户保留的具体取舍或会改变用户行为的冲突，后者引用缺失输入、实际提供者或已查明的来源及恢复动作。本任窗口结束、单机占用和普通修正由原链调度；若只有某一步受限，记在原任务并继续可执行部分。工具在写入前校验声明，事实判断归主管；既有等待、显式暂停与下级报告沿原规则。完整目标delivered同样须证据；两者结清已被此决定取代的continuation_missing事项及其待执行提醒，保留用户输入与合并的其他真实事项。普通阶段status恢复working但不解除pause。持续授权的Supervisor按[到界接续](DELIVERY.md#本任工作区间)判断，单能力完成仍保留岗位责任；交接继续用request-handoff，不用blocked替代。
`report/send/handle`仅返回精简执行回执，错误、unknown及投递结果仍保留，不证明业务完成。完整原文与证据已持久保存，按需从status、attention/inbox、instructions及获授权review-evidence读取，不为核回执额外查询一遍。
`status`输出将初始目标放在`registration.goal`，当前任务事实在`role.summary/contract_ref/evidence`；历史诊断在`diagnostics.last_runtime_anomaly/last_check_error`。存储记录保持完整。只有`--live`的`live`及`observed_at`是本次原生核验；未查询不推断恢复。旧诊断没有可靠发生时间/thread时不补造，按原异常turn定向取证；新绑定健康不删除旧问题或消息，也不把旧503当当前失败。
PM同一能力目标内的中间任务/PR完成用`status`携带结果证据，在本任区间内继续，整个获派目标完成才`delivered`；Worker/Reviewer按各自独立任务交付。[能力检查点](DELIVERY.md#能力检查点)用`checkpoint`，不把普通取版回执或每次提交转成检查点。

## 管理者指令与事项处理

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

收到原生提醒，先执行：

```sh
"$RM" attention --role SUPERVISOR
"$RM" handle --role SUPERVISOR --message MESSAGE_ID --note '处理结论或所发后续指令ID'
```

`attention`一次读取当前未处理重要事项；本Role或上级链paused/accepted时返回`state=held`及空事项，结束本turn。正常返回附`continuation_review`提醒，先核本任区间及续任依据的有效性；已有有效判断复用，不把每条消息当作续任审批。随后按[DELIVERY消息分类](DELIVERY.md#空闲等待与唤醒)处理；事项完成才handle，交付仍须独立验收后accept。普通回执用`inbox`读取，查看本身不处理消息。

`outbox`默认省略已验收任务中传输accepted且回执handled的旧指令流水；未收口下级的指令及未确认传输/回执仍返回。`inbox`始终保留未handle的回执及重要消息，包括accepted任务的ack_handled。`task_state`标明所属任务状态，旧任务的未确认记录不表示应重启accepted Role。查询不删除、handle或推定动作完成；追溯旧流水时显式加`--all`，inbox仍只返回未handle消息。已有`--current`调用与默认相同。同任务继任的`instructions`仍返回完整原指令，已handle但动作未完的事项仍按DELIVERY交接包承接。

文档通知与回执的精确版本要求只见GITHUB。跨PM普通接口仍在对应Issue/PR直接对齐；需要安排某个Role执行时，由其直接上级发送工具指令。

## 投递与异常核查

重要report先落盘，提交前完成资格核验，再尝试直属上级当前thread的`thread/queue/add`；忙碌时排在当前turn之后，loaded-idle可自动启动，notLoaded时通过同一原thread的`thread/resume(excludeTurns=true)`消费。普通status/ack不进入此链；发送方或管理客户端退出不丢消息，通知不更换原任务model/effort。
同一管理者已有待执行或结果未明的提醒时合并；提醒只要求读取当前消息箱，不冻结一份旧消息列表。mailbox消息ID与持久投递记录负责去重，已处理的同一未变事件不再启动管理者；重要报告保存当次phase，按该事件去重；phase变化是新事件，不受中间status覆盖影响。历史phase为空，不反推。原生clientUserMessageId不能当幂等保证；提交结果不明先核原队列/原请求输入，保留unknown，不盲目重发。管理者需明确核投递时可执行`push --role 本人标识`，仍受同一门槛与去重约束。
提交前读取失败不登记未知提交；queue/add明确拒绝记rejected，原消息保留待下次正常check/push投递。已提交但回包不明，或提交成功后resume失败，继续核原请求，不能当未发送另投。
定向诊断投递用`notifications --role 本人标识`读持久账本；cancelled表示原生delete确认删除，retired表示原输入已确认消费，不能据此宣称撤回了turn。清理时队列与原turn/items均找不到请求，仍是未知结果：保留`cancelling`和消息关联，不换绑、不释放重投；原执行者核同一请求，后续check只续核和清理。

读取边界按DELIVERY：日常status/inbox/outbox/attention只看摘要。明确异常或证据不足时先`status --live`取最新turn的ID/status/error，
需要细节再用 `rpc thread/items/list` 限定 threadId/turnId/分页；不默认 `thread/read(includeTurns=true)`。

原生cwd与登记assigned不符时，先定向核原turn的配置变更，保留原assigned与未送达指令；不能把登记改成错误目录来绕过检查。由本人或直属管理者在原turn已终止、确认无在途执行且原队列为空后，用`rpc thread/resume`传原`threadId`、`excludeTurns=true`及明确的原assigned `cwd`恢复默认目录，再fresh核cwd、原turn与model/effort。已加载线程可能忽略resume覆盖；若响应仍为旧cwd，在同一无执行/空队列前提下，可经统一入口对原ID archive→unarchive使其卸载，再显式cwd resume并读回。保存修复前暂停标记；仅由此次archive产生的本地暂停按原值恢复，用户既有暂停保持。failed/interrupted仍保留真实终态，不把目录修复当作额度恢复或业务续跑。该操作不代表发出了指令；结果未明先查原ID，运行中不试改目录或强停凑条件。恢复后仍由原管理者通过`send`发送剩余工作；原`not_sent`已证实未提交的指令保留原回执，用新ID说明接续，`unknown`仍只核原请求。实际下一turn的cwd另核，不以恢复响应代替。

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

本人暂停/解除时`--from`和`--role`相同，使用当前授权，不因接手或升级擅自解除生产暂停。`unpause`仅清指定Role本地标记，恢复受该暂停影响的后代原交接检查；祖先及后代自身暂停仍保留，unknown仍核原请求，不直接启动turn。原生最新turn为interrupted时，自动投递会重新标记暂停；需要继续原任务时，由直接管理者在获准解除后显式send续跑原thread，再处理保留事项，不用queue/start绕过手动停止。

自动queue与resume之前，工具fresh核当前绑定及上级链的暂停、accepted、归档和原生运行状态；发现原生手动停止即置paused并清本集成提醒。通过统一`rpc thread/archive`或`rpc turn/interrupt`操作已登记的本人/直属下级时，也先登记暂停并清提醒，再执行原生动作；不要绕开统一入口后假设消息箱同步完成。
桌面操作与队列自动消费存在竞态：已消费为turn的提醒不能靠queue/delete撤回，清队列不等于中断已有执行，不承诺原子零唤醒。提醒turn先读attention门槛，held即结束；已执行工作仍按原授权处理。归档态原生queue接口可能拒绝操作，因此先清本集成待执行项再归档。

## 收尾短等

已登记直属下级的delivered，或确需等退出的交接decision，使用其原消息ID：

```sh
"$RM" settle --from SUPERVISOR --message MESSAGE_ID
```

该只读命令静默观察原thread/turn，最多60秒（含连接/RPC预算），内部约两秒取一次精简状态；等待不持消息箱锁、不启动模型、不改状态或处理消息。已有自然completed/error=null、idle/notLoaded且无排队输入则立即返回settled。它不证明产品合格或子链安全，accept/archive仍核最新事实。

返回pending表示到期或仍有排队输入；保留原报告，按DELIVERY继续未被实际gating的工作，不重复调用。仅待归档时保留归档待办；没有可执行工作才结束turn。changed表示原报告/绑定/turn已变；held为暂停或已验收；handled为decision已处理；failed或命令错误保留真实异常，由管理者定向处理。超时的观测错误随结果返回，不当作已结束。

宿主返回session_id时只续同一命令，不重启计时、不写等待进度。未绑定继任不适用此命令，按下方[同任务继任](#同任务继任与账号切换)登记待交接接续。

## 手动等待诊断

`wait`保留用于明确的手动诊断或测试，不承担常态监管：

```sh
"$RM" wait --role SUPERVISOR
```

默认600秒，重要事项到达即返回；无消息时由Linux inotify阻塞本地提交，普通status/ack不使其返回。`timed_out=true`只表示期限内无待处理事件，不证明业务失败或交付；诊断完成后按实际事项继续或结束，不循环续挂管理者turn。
宿主返回running/session_id时续同一调用；遵守宿主输出/调用时限，不为凑进度查状态或写业务事件。进程已阻塞不证明整个会话零推理/token，不能靠提示词或屏蔽事件宣称静默。

## 项目级机械检查

一个项目级入口每300秒检查运行异常、原重要事项的自然终态、原继任接续和投递问题，并处理`close/finish-handoff`已经明确请求的归档尾项。只取必要runtime/turn摘要、队列及持久记录；不读全量聊天、不作业务验收、不创建或中断会话。单个服务读取失败保留真实错误并继续其余对象，未查到不当健康。

```sh
"$RM" check --quiet
```

无新问题时无stdout、不调用模型；quiet日志未更新不能证明cron停止。诊断须核原cron条目、实际进程及一次定时执行/退出，不把“已安装”或手工exit0当成定时执行证据。新运行异常生成一次`runtime_error`给直属上级；普通等待仍在执行的下级不报警。本人及全部未验收直属下级均正常completed、runtime idle/notLoaded且队列为空，又无暂停/待交接时，仍标working的有上级Role按未报告交付、阻塞或裁决去重通知。检查器不推断业务完成或自动替Role填写blocked。

无parent的Role在working状态正常结束、无队列/本人交接，且所属未验收链和已有继任均无活动执行时，生成一次本地`runtime_error / continuation_missing`并通知原thread。已返回且等本人决定的下级不豁免；合法本地blocked、完整目标delivered、显式暂停和本人交接保持原路径。该事项要求负责人按[到界接续](DELIVERY.md#本任工作区间)落实动作，检查器不选择业务或创建继任。

顶层提醒按原终态去重；必要时只读最新turn的输入，纯粹消费本检查提醒的回合不再制造下一次同类提醒，避免自唤醒循环。新用户输入或其他实际事项仍作为新事实处理。事项的动作完成后才handle；只回复“已读”没有解决原责任，原诊断继续保留。投递unknown、暂停、原继任均复用现有处理，不重复创建或盲发。

未accepted的delivered、未handle的decision在最新turn自然completed/error=null且runtime idle/notLoaded时，生成一次`runtime_settled`引用原报告/thread/turn。同一turn不重发；原提醒未消费时合并，已消费则接续上级。handle处理decision及关联终态提醒，accept处理交付及相关终态事项；普通status/ack保持静默。队列消费、handle、accept各自取证，不按未handle时长循环唤醒。

继任接续在`create --successor`取得原ID时登记，已有结果可用`defer-handoff`补登记；checker在前任职责已明确交回或自然结束后，向同一继任投递原结果入口。接续不代替理解核验或换绑；只有对应执行权、队列或运行/暂停条件影响该动作时才保留pending/held。已排队或unknown只核原通知，不重复创建或重放。此处按300秒发现新事实，不承诺即时唤醒。

归档待办与待交接分开保存于同一消息箱。`close/finish-handoff`已请求的原ID在真实终态、原cwd/service及空队列满足后由checker完成归档并精确读回；这只是先前授权的机械尾项，不运行模型、不重新验收、也不恢复accepted Role。显式暂停保留待办；未请求归档的idle对象不自动归档。未知提交只读原归档结果，明确拒绝才可在后续检查重试。Role被正常唤醒时也可用原命令续核。

当前用户已有cron的安装入口：

```sh
/work/xui/tools/role-mailbox/setup.sh --install-check
```

普通setup安装依赖并init或migrate；`--install-check`另登记唯一每五分钟的`check --quiet`。日志为共享`.local/role-mailbox/check.log`，cron固定调用Git common-dir对应主工作区源码，不依赖可回收工作树。已有项目项由其owner原位更新，不在每个用户重复安装；不另起daemon或桌面模型定时任务。

源码取版、数据库迁移、cron安装与实际执行分别取证。新增字段/表先用已验证版本显式migrate，再切换运行入口；现有绑定、暂停、accepted和历史消息保持，只有没有事件表的旧库首次迁移置paused。启用检查不解除生产暂停。既有部署范围见[实施边界](../archive/2026-10-03_USER_ROLE_EVENT_PUSH.md#实施边界)。

## 收口与自动交接

下级完成本人工作与应作的验收/交回后delivered并简短final，准确保留归档及资源尾项。产品由integrating PM亲验、合并和验收Worker；Supervisor核PM能力短包，文档由获授权集成者验收。全部按[DELIVERY](DELIVERY.md#文档与完成责任)执行，不能把中间PR当整个能力目标完成。

验收证据写入成功、实际判断完成后执行：

```sh
"$RM" close --from SUPERVISOR --role PM04-1411 --delivery DELIVERY_MESSAGE_ID --evidence /path/to/acceptance.md
```

PM对Worker、Supervisor对Reviewer相同。`close`先核本地证据文件存在且非空（HTTP(S)引用仍由管理者实核）、当前delivered、原绑定/cwd、无失败或用户排队输入、直接子任务结果已accepted，再复用accept登记验收并清本集成提醒。清理导致新turn时停止，重新检查新事实；已交付且仅回复收尾的同一active turn不阻塞业务验收。工具只能核前置与引用，不能判断证据内容是否证明产品合格。

验收成功后持久登记原thread的归档请求，再fresh核原ID/cwd/service/终态/空队列并归档读回。结果分别包含`role.state`和`archive.state`：`complete`含精确归档条目；`pending`含仍活动、排队或暂停原因；`unknown`保留原提交与错误。后两者不是整项业务gating，调用者继续可执行工作并保留尾项。下次唤醒用同一delivery/验收证据重调，只续剩余步骤；checker也处理原归档请求，不重验或唤醒accepted Role。

`accept`保留给仅登记业务验收的明确操作，不自行请求归档；管理者仍须核真实证据和当前目标。accepted保持终态，清理失败沿同一证据重调，不unpause/takeover或重开任务；`handle`仅证明事项处理。close请求前的失败不得继续依赖动作，命令链检查exit_code，不能让后一步成功掩盖前置失败。

诊断或用户已手工创建继任的尾项可用`rpc thread/archive`：fresh核原ID无活动执行，当前绑定先暂停及清本集成提醒，再复核并按原cwd/服务读回。跨服务列表用`rpc thread/list --runtime-thread THREAD_ID --file params.json`。必要中断仍由有权管理者决定，用原`rpc turn/interrupt`并等实际终止，不能因超时或为了归档中断。`rpc thread/unarchive`只恢复可见性，不启动turn或解除pause。Git回收另按GITHUB，不从归档推导目录可删除。

## 同任务继任与账号切换

本节接续原 Role 与原任务。先读共用操作，再读实际情形分支；职责、交接包及授权只取 DELIVERY。普通重连读原消息箱，原对话“继续”按[账号情形](DELIVERY.md#账号切换与原链恢复)恢复原链，不进入继任流程。

### 交接共用操作

1. **核原任务并保留交接决定。** 读取稳定Role、原ID/service、合同/Git成果、暂停、原请求/结果与已有继任。已按[DELIVERY](DELIVERY.md#role-的防漂移与交接)确认当前需要交接、尚无继任结果时，本人或直属管理者先登记；正常自查和将来的手动交接安排不登记：

```sh
"$RM" request-handoff --from ROLE --role ROLE --reason '本次到界或承压事实、缺少充分续任依据或具体偏移，以及接续点' --evidence /path/to/original-task.md --mode auto
```

管理者代直属下级登记时`--from`为管理者、`--role`为下级；只有本人与直属管理者有权决定。当前交接明确由用户手动完成时用`--mode manual`。工具沿原parent生成并通知decision；无parent的决定保留在本人attention/inbox，auto和manual均不把已知决定排回本人线程，换绑后由继任读取并handle。manual不允许自动create继任，但不暂停原链。它不判断续任理由是否充分、不按压缩/时长触发，也不创建继任。

决定复用原handoff记录，普通status/checkpoint保留`needs_decision`和交接依据，不能用delivered、handle或创建新子任务替代交接。attention/status及报告返回待交接事实；真实换绑完成后才能handle原decision，新任继续原任务。重复登记复用原消息，投递unknown只核原请求。已进入交接的同一结果沿下方接续，不重复登记决定或另建台账。

PM/Reviewer继任由Supervisor创建，Worker由PM创建，无parent的Supervisor由可运行前任或获授权人工终端创建。用户已创建或已有结果时只核原对象，不create/register替代。执行权、单写者与交回条件只取[DELIVERY](DELIVERY.md#安全交回与换任)。

2. **创建并登记原接续。** 请求包含原`role`及[创建与启动](#创建与启动)的`create/start/work_interval`，按剩余任务重新确定继任本任区间，按 DELIVERY 将最近配置对应到当前允许的版本与 effort，显式写入一致的 create/start 配置；提示带同一原包、允许路径、停止位置及核验后动作。

```sh
"$RM" create --successor --file successor.json --result /path/to/new-successor-result.json
```

同一连接创建并启动首turn；原ID先独占落盘，再将已登记决定接入旧/新ID与result入口，交接依据和原decision保留。此时不换绑，不证明准备完成或前任已交回。已记录创建尝试后禁止换结果路径再次创建；失败或unknown保留原请求/ID，退出码2含义见创建章节。首turn临时重叠计入并发，不扩PM/Worker业务槽。

继任按唯一启动链核适用来源、环境、model/effort/权限、真实turn及持久列表，写回原包指定位置。元数据用`thread/read(includeTurns=false)`，最新turn用限定页数的`thread/turns/list`，仅有缺项时定向取items；不加载全量聊天。旧资料只读，不resume旧模型。未换绑前不得冒用稳定Role的report/ack。

3. **交回对应执行权。** 已有创建结果但缺待办时，前任、继任或直属管理者用下式补登记；同一结果重复登记复用原记录；已换绑且交接已清不因归档pending重开，不发送新模型指令：

```sh
"$RM" defer-handoff --file /path/to/new-successor-result.json
```

前任或其直属管理者已核成果/剩余项、控制权及单写者交清时，用同一入口明确交回当前旧turn的执行权：

```sh
"$RM" defer-handoff --file /path/to/new-successor-result.json --release --evidence /path/to/handover.md
```

证据须先成功保存，说明职责、在途请求/写入及接续owner。`--release`不是推测ready，也不是新审批：由有权owner陈述已发生的交回事实。继任不能替前任自报release。旧任此后只完成回复与移交，不继续已转交的业务；无需等归档或自然final才让继任接管。新turn/新用户排队输入不能沿用旧turn交回记录。前任已自然结束且无冲突执行时不必额外补release turn。

4. **换绑并继续，归档独立。** 继任核理解、当前授权及实际单写者后执行：

```sh
"$RM" finish-handoff --file /path/to/new-successor-result.json
"$RM" instructions --role WORKER_TASK
"$RM" inbox --role WORKER_TASK
"$RM" outbox --role WORKER_TASK
```

`finish-handoff`先补全原结果的接续登记，核同一旧/新ID、当前绑定及暂停；active旧任必须有对应turn的release，用户排队输入或未明提醒清理仍阻塞换绑。清旧提醒前后fresh核，复用takeover保持Role/parent/合同/暂停/消息/下级绑定。清理使新turn产生时旧release失效，保留原对象检查。已消费输入不称撤回，用户输入不删除。

换绑后单独持久登记旧ID归档、完成本次接续登记，返回实际绑定及`archive.state`。`pending/unknown`只保留归档尾项；继任立即通知直属未收口下级、承接消息并沿原目标继续，不等待归档读回才续派。归档按前节核原ID/cwd/service/终态/队列，原命令重调和checker只续剩余，不以当前新绑定推算旧ID。归档pending不妨碍后续必要换任，原归档对象仍单独保留。

用户已创建且没有create结果时，可显式`takeover --role ROLE --thread NEW_ID`保持暂停；尚无继任ID的交接决定在实际换绑后完成，不伪造结果。未有已记录执行权交回的活动前任不能强行接管。该命令只换绑与迁移未处理提醒，不创建下级或默认请求归档，旧ID归档仍需显式请求和读回。原服务/清理不可核时保留原绑定及未知结果；旧元数据因已归档不可访问时由有权者显式unarchive恢复可见性，不改DB绕过。

`instructions`返回原指令、接收thread与回执，新任不得替旧任ack；unknown由原直接上级reconcile，仍找不到就保留。新指令只表达剩余工作，不重放已执行部分。上级换任由稳定Role承接outbox和下级消息，下级照常report原parent，不查或私发历史thread。

有上级的新任一次`report --kind decision --phase takeover-complete`说明实际绑定、成果/剩余项、归档待办和可执行安排；无上级只更新自身status并在用户任务报告。该回执不申请许可。管理者把接续人和原任务安排合入给直属未收口下级的下一条send，在依赖恢复前送达；不逐层广播或等待全员ack，不唤醒accepted Role。暂停下级通知留原任务，获准恢复时送达。

| 尚未满足的条件 | 原对象接续 |
|---|---|
| 创建/首turn/队列提交结果不明 | 保留request/result/原ID，定向查原请求；unknown不重发、不另建 |
| 未交清执行权、冲突写入或新用户排队输入 | 只停依赖部分，记录具体对象/原因/解除条件/owner；按原链交清后续同一继任 |
| 本Role或祖先显式paused | 自动接续held，保留待办；takeover不会解除暂停，不用raw queue绕过 |
| 关键合同缺失或旧服务不可核 | 停受影响步骤，补原来源/服务后继续；其他独立工作按授权推进 |
| 仅旧任active收尾或归档未确认 | 已交清对应turn职责即可换绑继续；归档独立pending/unknown并核原结果 |
| failed/error非null | 保留真实错误，按原链恢复或已授权账号迁移处理；不改称自然final |

### 同账号上下文交接

沿直属链停新增并交清当前段，原目标未完用decision保留成果、未决及剩余项，不提前delivered/accept。创建权与业务槽保持，不能用raw创建绕过职责或暂停。新任核理解、执行权及单写者后沿原任务继续；原会话仍active只在它确实持有相关职责/写入时阻塞对应动作。归档仅按前节作独立尾项。

有上级者将原包、触发和已有请求/继任ID交直属管理者，由其安排唯一继任并确认交回；无parent的Supervisor自行执行共用操作，专用接续见下节。

### 账号迁移

先按 [DELIVERY 账号情形](DELIVERY.md#账号切换与原链恢复)确定整链迁移或指定旧 Role 一轮收尾，核同一任务及各层创建权。获准收尾者等该轮结束；对应继任从持久成果取原包，核旧任真实终态、所属服务及无在途执行，不要求无额度旧模型重新运行、回归或补报告，也不把 failed/error 改写为自然 completed。旧服务不可核时停在共用操作的对应步骤。

新建使用新 Linux 用户自有 HOME/CODEX_HOME、配置、认证和额度，不复制旧认证；共享资源须可访问。旧 thread 缺映射时，由获授权维护者在其所属用户环境执行 bind-runtime，无需旧模型运行。各继任定向读对应前任必要资料，Supervisor 不越级读 Worker 实现或创建 Worker。

用户手动移交主管后要求沿原链自动推进时，已在新账号换绑的直属管理者负责创建下级继任。若旧账号的下级已登记 manual，先核没有已创建的继任或在途结果，再在原 `create --successor` 请求顶层填写 `account_migration_decision`（原决定的整数 ID）。工具核对原决定、直属绑定与新旧服务，沿同一决定保存创建结果。用户明确指定亲自创建某个下级时沿手动 takeover 办理。

迁移不重建 Git 任务、重做已交成果或唤醒 accepted Role；原指令接收 thread/ack 和暂停保持。整链完成、指定旧账号收尾退出条件按 DELIVERY 判断，留旧账号者仍通过已登记服务通信，未整体迁完如实报告。

### Supervisor同账号自动接续

按共用操作创建唯一继任，create已登记原接续。前任核实际启动与理解、交清职责后以原结果`defer-handoff --release --evidence`记录对应turn，并立即自然final；继任核理解后可在首turn直接finish-handoff、报告自身status并继续原授权，无须先结束准备turn或等前任归档。

继任若缺前任交回记录，先核实际条件并补原待办；只在确有gating且无可执行工作时自然结束。原checker在前任交回或自然结束后向同一继任投递原result入口；notLoaded按同一ID加载。继任已接手则不重复唤醒，归档走独立机械尾项。

接续通知与普通业务提醒分别去重，已排队/unknown只核原请求，明确拒绝可后续检查重试。同一前任turn的提醒已消费不周期重发；新turn/新终态按原条件核接续。暂停保留待办并清本集成提醒，恢复须有当前授权；不因旧任回复用户或短等结束新造等待门槛。接手后有未被gating的原目标工作就继续，原产品验收与PM管理仍归稳定SUPERVISOR。

## 压缩后软提醒

项目定义在[`.codex/hooks.json`](../../.codex/hooks.json)，只用`SessionStart`的`^compact$`给出一次静态提示。其唯一作用是在同一长turn内、没有消息或派工入口时补一个复核机会：核原工作区间与续任依据是否仍有效，未变复用，失效按[DELIVERY](DELIVERY.md#上下文恢复自查)重新决定。每次压缩不要求重写理由、重读未变文档或汇报；本任到界、扩段、长对话及实际偏移的判断不依赖钩子。

不读transcript/DB、不调用模型或mailbox、不计数、不自动换任或阻断工具，不扩展到每次工具调用/每条消息。创建、send和重要事件入口同时指向同一规则，工具不判断语义。钩子不按Role筛选，只覆盖宿主实际支持并已启用的根会话压缩；根会话指独立会话，不专指Supervisor，也不指Linux root用户。不保证提前压力提示、辅助agent覆盖或识别全部误解。

启用由实际用户/项目维护者按[官方Hooks流程](https://developers.openai.com/codex/hooks)操作：先取得指定版本，在实际cwd用公开`/hooks`或`hooks/list`核source、定义和精确hash，再通过公开界面审核信任该定义。项目层信任与hook信任分别核，不全局默装、不用bypass或直接修改信任存储。历史0.160.0在linked worktree的实测与[固定源码](https://github.com/openai/codex/blob/7f892275e31002f0422477c6219189284560e689/codex-rs/config/src/loader/mod.rs#L1787)表明hook声明来自主checkout对应的`.codex`；仅在worktree写文件不代表已加载。共享根取版由有权维护者处理，不能借启用越过assigned写入边界。

配置交付、列表发现、信任启用和实际注入分别取证。在独立TEST核一次手动压缩后的下一模型请求，以及一次turn内自动压缩后的同turn续跑：应能找到本提示进入上下文的真实记录，并沿原thread继续。手动compact API不算auto样本，静态JSON/printf成功不算注入；测试不诱发生产Role压缩。原thread是否刷新配置以实际记录为准，不为加载提醒强制换任；未信任、失败或未加载的覆盖如实记未验证。合并后的精确版本与各用户实际加载/覆盖回执落原Issue，按[GITHUB](GITHUB.md#相关文档的及时同步)沿直属链同步，不借取版解除暂停。

## 工具维护与验证

在待验证的仓库 checkout 根运行，解释器取共享运行区：

```sh
/work/xui/.local/role-mailbox/venv/bin/python -m unittest discover -s tools/role-mailbox -p 'test_*.py'
/work/xui/.local/role-mailbox/venv/bin/python tools/role-mailbox/live_test.py \
  --run /work/xui/.local/role-mailbox/NEW_TEST_RUN --model MODEL --effort EFFORT
```

第二条只在需要实测时执行：替换MODEL/EFFORT，并选尚不存在的测试目录；创建四个明确标记的TEST会话和独立消息箱。脚本使用默认完整300秒quiet检查，覆盖原生busy/idle/notLoaded、提醒合并、暂停、takeover和真实父会话处理；创建/通信/验收使用公开命令，正常管理不运行此脚本。

改动顶层结束处理时，另用对应最小原生场景：

```sh
/work/xui/.local/role-mailbox/venv/bin/python tools/role-mailbox/live_supervisor_test.py \
  --run /work/xui/.local/role-mailbox/NEW_SUPERVISOR_TEST_RUN --model MODEL --effort EFFORT
```

此脚本在新独立消息箱创建三个TEST会话，核原生检查提醒后实际生成结果、能力到界后有据续任、普通输入自主准备及用户保留业务取舍时blocked；完整观察300秒无额外turn，再精确归档本次ID。行为通过和归档完成分别保存，整体成功须二者均完成。失败保留原ID/请求/错误供定向处理，不重复创建替代对象冒成功；不使用生产角色进行故障注入。
unknown、丢回包等协议异常由`test_events.py`在隔离SQLite中做行为测试，不把故障注入称为原生实测。源码、结果与各项覆盖/限制见[工具README](../../tools/role-mailbox/README.md)；已核来源与实际验证由archive索引按“Role事件推送”或#1818定位。
