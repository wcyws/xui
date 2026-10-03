# Codex Role 工具与会话操作

职责、模型、并发、回执与验收边界只见 [DELIVERY](DELIVERY.md)，启动只见 [docs/README](../README.md#唯一启动链)，
Git 与文档同步只见 [GITHUB](GITHUB.md)。所有正式 Role 使用项目附属工具
[role-mailbox](../../tools/role-mailbox/README.md) 登记、通信、读取摘要和交接；工具不替 Role 判断业务。

工作链：创建者分配工作树 → 现有 App Server 创建独立持久会话并登记 → 非空 turn 与配置核验 →
原会话指令/回执 → 下级交付摘要与持久证据 → 上级实际验收、Git 收口 → 归档及精确回收。
创建与 Git 机制沿用现有方式，不依赖桌面创建按钮，也不自动重派。机械核对复用本工具和Git结果；业务判断仍由Role负责，不追加另一套调度系统。

按动作读取：首次使用读“连接现有 App Server”；创建者再读“准备与分配工作树/创建与启动”；
所有 Role 读“通信等待与续跑”，管理者收尾读“收口与自动交接”。不递归加载调查或历史试验。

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

工具用 `codex app-server daemon version` 取得当前用户已有 daemon 的 socket，按[官方协议](https://developers.openai.com/codex/app-server)
在 Unix socket 上执行 WebSocket/JSON-RPC initialize。不会启动/重启 daemon、更换用户或 HOME/CODEX_HOME/认证。
版本与实测证据按 archive 索引中的“Role 工具”或“Role框架”定位；当前环境使用前核实际版本，接口不支持时直接报告错误，不退回全量聊天。批准或额外交互请求仍由原客户端处理，工具不猜测批准。

`rpc METHOD --file params.json` 保留命名、定位和归档等机械接口；正式新 Role 只用下文 `create` 创建并启动。
JSON 从文件或 `--file -` 的 stdin 读取；输出原响应且不重试。日常通信使用下文语义命令，不反复拼 RPC。

## 准备与分配工作树

1. 按唯一启动链核任务、直接上级、当前 Git/GitHub/Role、基线和允许路径，先排除已有交付。同一未完成任务保留原 threadId、Issue、分支与 PR。
2. 创建者用 `git worktree add -b <唯一任务分支> <项目.worktrees下的绝对路径> <冻结提交>` 分配需要写入的下级工作区。
   同一产品任务的 Worker 可用 `git worktree add --detach <Worker路径> <冻结提交>` 返回提交，不另建第二条产品分支/PR。
   只读 Reviewer 可使用明确只读的既有 cwd；Supervisor 可在 assigned 共享根协调。
3. 工作树应包含冻结任务文件及适用文档版本。核路径、branch/detached、HEAD、允许路径；保留他人未提交成果和指定保全资源，不另建共享文档副本。
4. 为本次 Role 任务确定消息箱标识：Supervisor 使用 `SUPERVISOR`；PM/Reviewer/Worker 标识带所属任务 Issue，例如 `PM04-1411`。
   新任务用新标识；同一管理任务换管理会话用 `takeover`。创建提示带本人/直接上级标识、消息箱路径和本页通信章节。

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
启动回执与任务证据仍写本人允许的任务材料。已登记的 Role 不重复普通 create；管理会话换代按下文 `create --successor` / `takeover`。
已有用户会话首次绑定 Supervisor 消息箱时，用 `register --role SUPERVISOR --kind Supervisor --thread <已有真实threadId> --goal <目标> --contract <合同>`；
这是登记已有会话，不创建新会话。

核结果文件中的 threadId/turnId、基线和实际配置，用 `status --live`、`rpc thread/list` 的 cwd/分页过滤及可用桌面列表核独立可见。
`thread/start` 先公布预定 rollout 路径，首次 turn 前该文件尚不存在；独立执行 `rpc thread/start`、再等人工登记/命名、最后 `rpc turn/start`
可能在首 turn 前打开侧栏时遇到缺失文件；若连接已断开且空会话被卸载，后续首 turn 也可能失败。跨连接不等于必然失败，
但正式 Role 不采用这种允许人为停顿的分步创建用法。工具把创建、登记、首 turn 连续执行，缩短这个窗口；
App Server 0.158.0 尚无创建时强制落盘参数，底层发布至首次 turn 落盘之间的极短窗口仍需上游修复。
排队 clientThreadId、桌面 projectId/hostId 不能替代 App Server threadId。
退出码2表示尚未确认完整成功：`stage` 可为 `pending`、`thread_created`、`registered` 或 `turn_started_unverified`，失败时还含 `error`/`outcome`。
其中 `turn_started_unverified` 表示已有首turn ID但本次尚未确认文件，不等于首turn被拒绝。保留文件与原 ID，只查该请求、cwd、时间和完整分页；
不改结果路径重派、不补造第二条会话。没有确认原首 turn 的情况下不把空 thread 当作已执行。

## 通信等待与续跑

上级将临时指令或影响依赖的文档版本通知写入 UTF-8 文件，用稳定且唯一的指令 ID 发送；model/effort 默认沿用目标任务最近已核配置；原 turn 自然结束且任务仍需继续时，可按 DELIVERY 在原 thread 的下一 turn 升档。原指令写明新配置、原因和仍适用的目标/合同，不重新套默认值覆盖升档选择：

```sh
"$RM" send --from SUPERVISOR --to PM04-1411 --id priority-A-001 --file instruction.txt --model MODEL --effort EFFORT
"$RM" outbox --role SUPERVISOR
"$RM" status --viewer SUPERVISOR --role PM04-1411
"$RM" wait --role SUPERVISOR
"$RM" inbox --role SUPERVISOR
```

PM 以自己的标识执行同样命令管理 Worker。运行中自动 `turn/steer` 并核 fresh expectedTurnId；已结束 turn 则原 thread 的 `turn/start`；
未加载先 `thread/resume(excludeTurns=true)`。原权限保持；运行中 send 必须传当前配置，拟升档留待下一 turn，不能用不同配置 steer 或为此打断。新 turn 显式传入本次选定值，随后用 `status --live` 核实际 turn/model/effort并更新原任务记录；工具不会校验项目允许矩阵，由直接管理者按 DELIVERY 判断。发现配置不符或请求结果不明时先核原结果，不重复新建。
已验收或归档任务不自动重启，同一指令 ID 永不重发。结果 `unknown` 时用 `reconcile --id 指令ID` 定向核原输入，找不到仍保留 unknown，不换 ID 盲发。

`send` 自动附带可直接执行的回执命令。下级理解后明确填写安排；未处理可先 received，处理后 handled：

```sh
"$RM" ack --role PM04-1411 --id priority-A-001 --stage handled --summary 'A 正在执行，B 尚未启动，已调整安排'
"$RM" report --role PM04-1411 --kind status --phase implementing --summary '当前阶段与安排'
"$RM" report --role PM04-1411 --kind blocked --phase waiting --summary '阻塞原因、影响与所需输入' --evidence /path/to/evidence.md
"$RM" report --role PM04-1411 --kind decision --phase waiting --summary '需要上级裁决的问题、选项与影响' --evidence /path/to/decision.md
"$RM" report --role PM04-1411 --kind delivered --phase ready --summary '交付摘要、验证及剩余边界' --evidence PR_URL --evidence /path/to/verification.md
```

每次 report 替换当前阶段、摘要、阻塞/待决策项、证据及更新时间；普通阶段变化才用 status，不定时汇报。
PM 同一能力目标内的中间任务/PR完成用 `status` 携带结果证据并继续，只有整个获派目标完成才 `delivered`；Worker/Reviewer 按各自独立任务交付。
空闲是否等待或结束 turn 按 [DELIVERY](DELIVERY.md#空闲等待与唤醒)。普通回执留在 inbox；`wait` 只为未处理的 blocked/decision/delivered 返回，没有消息时用 Linux inotify 阻塞等待本地提交，不轮询上级模型或 App Server。
默认等待期限为 600 秒，事件到达即返回，不等满期限；`--seconds` 仅在测试或有具体核查期限时显式设置，不把短超时循环当日常监控。期限保留未报告运行错误的核查机会，不是每十分钟汇报一次。
一次启动等待；宿主工具返回 running/session_id 时只续等同一进程，在宿主允许的等待时限内续等，不插入 status/inbox、GitHub查询或代码重读。600秒是消息箱进程的事件期限，不是每次宿主工具调用必须阻塞600秒。
仓库规则不能覆盖宿主要求的进度输出/调用时限；必须输出时只给必要的简短状态，不为凑进度查询、推理候选或发下级指令，也不把输出写成消息箱事件。区分消息箱已阻塞、宿主续等、模型仍被唤起三个事实；验证事件过滤不能证明整个会话完全静默或零token。不得通过替换系统提示、屏蔽真实事件或另起常驻服务制造“静默通过”。
返回 `timed_out=true` 后按 DELIVERY 定向核异常，正常继续等待；返回消息则处理原 ID 并 `handle`，交付仍须另行验收。管理客户端退出时消息仍保存；报告不会启动父任务，也不承诺结束 turn 后后台自动唤醒。

读取边界按 DELIVERY：日常 status/inbox/outbox/wait 只看摘要。明确异常或证据不足时先 `status --live` 取最新 turn 的 ID/status/error，
需要细节再用 `rpc thread/items/list` 限定 threadId/turnId/分页；不默认 `thread/read(includeTurns=true)`。
超时或未报告的运行错误不产生业务完成通知，仍须管理者定向核原会话。证据验收不因摘要入口而取消。

文档通知与回执的精确版本要求只见 GITHUB。查看不会自动处理消息；处理用：

```sh
"$RM" handle --role SUPERVISOR --message MESSAGE_ID --note '处理结论或所发后续指令ID'
```

跨PM普通接口仍在对应Issue/PR直接对齐；需要安排某个Role执行时，由其直接上级发送工具指令。

## 收口与自动交接

下级用 delivered 返回最终包，并留下 final 与持久证据。直接上级实际检查后登记验收：

```sh
"$RM" accept --from SUPERVISOR --role PM04-1411 --delivery DELIVERY_MESSAGE_ID --evidence /path/to/acceptance.md
```

PM 对 Worker 执行同一动作；Reviewer 由 Supervisor 验收其判断交付。`accept` 按 DELIVERY 的终态边界锁定新工作，包括该 Role 发出/收到的新 `send`、`report`、创建下级及 `create --successor`；不能把 PM 中间 PR 当成整个 PM 目标验收。已有指令 ID 的幂等查询、摘要读取和必要收口保留。`handle` 不代替 `accept`，工具不代做代码/验证检查。
按 GITHUB 完成收口，再核自然终态、用 `rpc thread/archive` 归档精确 threadId 并读 archived 列表。
必要中断仍用 `rpc turn/interrupt` 的 threadId/turnId，由本 Role 管理者决定并等终止；不凭超时中断。
归档不删除工作树，资源按 GITHUB 精确回收，保全资源不动。
确需恢复归档可见性时由管理者显式 `rpc thread/unarchive`；不会因此启动新turn。

管理客户端重连直接读取同一消息箱。同一管理任务需要新继任会话时，创建者使用已有 Role 标识，
准备只含 `role`、`create`、`start` 的 `successor.json`；后两项结构、非空提示、配置及结果核验沿用“创建与启动”。
Role 类型、直接上级、目标和合同沿用已有登记，不另填一套。Supervisor 继任由前任创建；PM 继任由其 Supervisor 创建：

```sh
"$RM" create --successor --file successor.json --result /path/to/new-successor-result.json
```

此模式仍在同一连接创建并启动首 turn，保存原 ID/结果文件，但**不登记第二个 Role，也不立即更换原绑定**。
结果含 `successor=true` 和 `previous_thread_id`；失败/未确认时保留该结果及原 ID 定向核查，不能改文件名重派。
首 turn 提示应要求先核交接材料和实际配置，满足既定移交条件后才 takeover，再 report；接手前的 `status --live` 仍指向旧管理者，
核新会话须用结果文件的 `thread_id` 定向 `rpc thread/read` / `thread/turns/list`。
已有用户创建的继任会话可直接接手，无需再次 create。继任会话必须尚未绑定其他 Role；不要先 register 一个新 Role、删除登记或改库绕过。
确认接手时，由继任执行：

```sh
"$RM" takeover --role SUPERVISOR --thread NEW_SUPERVISOR_THREAD_ID
"$RM" inbox --role SUPERVISOR
"$RM" outbox --role SUPERVISOR
```

`takeover` 保持管理 Role 标识、待处理事项与下级原 threadId；不创建、复制、启动或归档任何会话。旧指令仍绑定原收件会话，不自动改投。
只有消息箱中根本不存在该 Role 的首次接入才用 register；已有 Role 换会话只用 takeover。是否自动/手动交接及停止新派遣只按 Supervisor route 和本轮用户边界；
实际交接仍须持久化文档/GitHub、状态、保全与下一步，不依赖隐藏聊天。会话创建/归档沿上文处理。

## 工具维护与验证

在待验证的仓库 checkout 根运行，解释器取共享运行区：

```sh
/work/xui/.local/role-mailbox/venv/bin/python -m unittest discover -s tools/role-mailbox -p 'test_*.py'
/work/xui/.local/role-mailbox/venv/bin/python tools/role-mailbox/live_test.py \
  --run /work/xui/.local/role-mailbox/NEW_TEST_RUN --model MODEL --effort EFFORT
```

第二条只在需要实测时执行：替换 MODEL/EFFORT，并选尚不存在的测试目录；创建三个明确标记的 TEST 会话和独立消息箱。
创建/继任/通信/验收全程使用公开命令；reconcile 的丢失响应注入只改测试箱。正常管理不运行此脚本。
已核来源与实际验证由 archive 索引按“Role 工具”定位。
