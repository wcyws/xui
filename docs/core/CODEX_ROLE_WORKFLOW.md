# Codex Role 工具与会话操作

职责、模型、并发、回执与验收边界只见 [DELIVERY](DELIVERY.md)，启动只见 [docs/README](../README.md#唯一启动链)，
Git 与文档同步只见 [GITHUB](GITHUB.md)。所有正式 Role 使用项目附属工具
[role-mailbox](../../tools/role-mailbox/README.md) 登记、通信、读取摘要和交接；工具不替 Role 判断业务。

工作链：创建者分配工作树 → 现有 App Server 创建独立持久会话并登记 → 非空 turn 与配置核验 →
原会话指令/回执 → 下级交付摘要与持久证据 → 上级实际验收、Git 收口 → 归档及精确回收。
创建与 Git 机制沿用现有方式，不依赖桌面创建按钮，也不自动重派。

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
当前验证版本 0.156.1；升级不支持接口时直接报告错误，不退回全量聊天。批准或额外交互请求仍由原客户端处理，工具不猜测批准。

`rpc METHOD --file params.json` 保留创建、命名、定位和归档等原有机械接口；只在本 Role 权限内使用。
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

创建者准备 `create.json`，其中 `cwd` 为已分配路径，`model`、`config.model_reasoning_effort` 按 DELIVERY，
`approvalPolicy` 为 `never`、`sandbox` 为 `danger-full-access`：

```sh
"$RM" rpc thread/start --file create.json > created.json
```

立即保存响应的 `thread.id`；之后可用 `thread/name/set` 命名。核返回 model、reasoningEffort、cwd、权限，
再把本人及直接上级的已知 threadId 登记（`register` 只读元数据，不启动会话）：

```sh
"$RM" register --role SUPERVISOR --kind Supervisor --thread SUPERVISOR_THREAD_ID --goal '本轮协调目标' --contract /path/to/coordination.md
"$RM" register --role PM04-1411 --kind PM --parent SUPERVISOR --thread PM_THREAD_ID --goal '冻结领域目标' --contract /path/to/task.md
# Reviewer 用 --kind Reviewer；Worker 由自己的 PM 登记 --kind Worker --parent PM_ROLE_ID。
```

本人已登记时不重登。登记完成后对原 threadId 执行 `rpc turn/start --file start.json`，
`start.json` 明确 `model`、`effort`、`approvalPolicy=never`、`sandboxPolicy={"type":"dangerFullAccess"}`，
`input=[{"type":"text","text":"非空启动提示"}]`。提示使用 DELIVERY 的最小上下文清单，要求首次核验后 `report --kind status`，
阻塞/待裁决/交付按下节上报；启动回执与任务证据仍写本人允许的任务材料。

保存真实 threadId/turnId、基线和实际配置，用 `status --live`、`rpc thread/list` 的 cwd/分页过滤及可用桌面列表核独立可见。
排队 clientThreadId、桌面 projectId/hostId 不能替代 App Server threadId；空 thread/start 不能证明已执行。
请求结果不明时只查原请求、cwd、时间及完整分页，不再创建。已有 ID 就沿原 ID 处理，不以查询失败重派。

## 通信等待与续跑

上级将临时指令或文档版本通知写入 UTF-8 文件，用稳定且唯一的指令 ID 发送；模型/effort 取 DELIVERY 的目标 Role：

```sh
"$RM" send --from SUPERVISOR --to PM04-1411 --id priority-A-001 --file instruction.txt --model MODEL --effort EFFORT
"$RM" outbox --role SUPERVISOR
"$RM" status --viewer SUPERVISOR --role PM04-1411
"$RM" wait --role SUPERVISOR --seconds 60
"$RM" inbox --role SUPERVISOR
```

PM 以自己的标识执行同样命令管理 Worker。运行中自动 `turn/steer` 并核 fresh expectedTurnId；已结束 turn 则原 thread 的 `turn/start`；
未加载先 `thread/resume(excludeTurns=true)`。原权限保持，model/effort 按本次参数显式设置；运行中不支持改变这两项，发现不符即停在原结果供管理者处理。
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
普通回执留在 inbox；wait 只为未处理的 blocked/decision/delivered 返回，没有消息时用 Linux inotify 阻塞等待本地提交，
不轮询上级模型或 App Server。管理客户端退出时消息仍保存；报告不会启动父任务。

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

PM 对 Worker 执行同一动作；Reviewer 由 Supervisor 验收其判断交付。`handle` 不代替 `accept`，工具不代做代码/验证检查。
按 GITHUB 完成收口，再核自然终态、用 `rpc thread/archive` 归档精确 threadId 并读 archived 列表。
必要中断仍用 `rpc turn/interrupt` 的 threadId/turnId，由本 Role 管理者决定并等终止；不凭超时中断。
归档不删除工作树，资源按 GITHUB 精确回收，保全资源不动。
确需恢复归档可见性时由管理者显式 `rpc thread/unarchive`；不会因此启动新turn。

管理客户端重连直接读取同一消息箱。确已安排新管理会话接手时，由继任执行：

```sh
"$RM" takeover --role SUPERVISOR --thread NEW_SUPERVISOR_THREAD_ID
"$RM" inbox --role SUPERVISOR
"$RM" outbox --role SUPERVISOR
```

保持管理 Role 标识、待处理事项与下级原 threadId；不创建、复制、启动或归档任何会话。旧指令仍绑定原收件会话，不自动改投。
若尚未登记，继任先 register，不能伪造前任消息状态。是否自动/手动交接及停止新派遣只按 Supervisor route 和本轮用户边界；
实际交接仍须持久化文档/GitHub、状态、保全与下一步，不依赖隐藏聊天。会话创建/归档沿上文处理。

## 工具维护与验证

从仓库根运行 `.local/role-mailbox/venv/bin/python -m unittest discover -s tools/role-mailbox -p 'test_*.py'`。
需实测时用同一解释器执行 `tools/role-mailbox/live_test.py --run <新的项目.local测试目录> --model MODEL --effort EFFORT`，
只创建明确标记的 TEST 会话，使用独立测试消息箱；正常管理不运行此脚本。已核来源与实际验证由 archive 索引按“Role 工具”定位。
