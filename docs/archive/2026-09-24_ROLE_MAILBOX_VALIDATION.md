# Role工具初版验证与项目集成（2026-09-24）

以下“最小自动验证/真实daemon”记录的是迁移前初版实测。原目录已按用户要求移入XUI，历史会话中的cwd与原始记录不改写。当前执行入口只见 [CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)。

环境：当前用户 `capi`，Codex CLI / 共享 daemon **0.156.1**，Python 3，websocket-client **1.9.0**。没有改 HOME、CODEX_HOME、认证、daemon 或 XUI 产品/活动会话/工作树。XUI 前后 `git status --short` 都只有原有 `?? .local/`。

## 最小自动验证

`.venv/bin/python -m unittest -v test_mailbox`：**8 项通过**。

真实 SQLite 与独立 CLI 进程验证持久化、接手、等待；仅协议错误条件使用假服务端。覆盖原 turn/start/steer 选择、指令去重、回执关联、查询失败不派发、归档不恢复、安静等待、重新打开数据库、上级显式验收及层级/原会话限制。

## 真实 daemon 与模型验证

初版实际使用 gpt-6-sol/high 执行 live_test.py，运行记录目录名为 run-20260924。

只创建三个名称带 **TEST role-mailbox** 的独立 fixture，当时均位于独立测试目录，没有启动 XUI PM/Worker。测试模型是调用者提供的参数，没有进入工具角色策略。

| fixture | App Server threadId | 工作 |
| --- | --- | --- |
| supervisor | `01a0d24a-f1b9-7913-8e05-7aa1b66b8809` | 只回复 TEST READY；供管理客户端绑定 |
| pm | `01a0d24a-f448-7b41-95e9-ea2c69992abf` | 真实执行回执、状态、阻塞及交付命令 |
| successor | `01a0d24a-f6d7-7240-b31e-c04f2dfd6ea6` | 只回复 TEST READY；供继任管理客户端绑定 |

管理操作由退出后重新启动的本地 CLI 客户端执行；没有让两个 fixture 管理模型自主作业务裁决。PM 回执、阻塞、文件交付均由 PM 原会话中的真实模型执行。

| 要求 | 实际结果 |
| --- | --- |
| 指令送到原会话 | `start-A` 使用 `turn/start`，`priority-A` 使用 `turn/steer`；threadId 都是上述 PM |
| 运行中原 turn 收指令 | 两者 turnId 都是 `01a0d24b-0d98-7081-b38c-ef6b803a163e` |
| 回执对应原指令 | PM 对 `start-A`、`priority-A`、`resolve-A` 分别写入 `handled` 回执 |
| 摘要即可知道阻塞 | 本轮已 `completed`，角色状态仍为 `blocked`；收件箱有缺少测试值的消息，未判交付 |
| 正常工作安静 | 普通回执已到时 `wait` 超时且无待处理通知；真实 `blocked` 到达后等待返回 |
| 客户端断开后接续 | 每次 CLI 都退出；重连仍读到原消息。`takeover TEST-S` 前后未处理消息完全一致，PM threadId 不变 |
| 原会话继续原任务 | `resolve-A` 新 turn 为 `01a0d24b-b960-77b0-8094-c99a0421fd03`；同一 PM 写出 `{"A":7,"B":"not_started"}` |
| 交付与验收分开 | 报告后状态为 `delivered`；管理客户端实际检查结果文件，再显式 `accept` 才为 `accepted` |
| 不重复发送/创建 | 重复同一指令 ID 返回原结果，最新 turnId 未变；每个测试 cwd 始终只有一个 thread |
| 未知结果先核对 | 只在测试 DB 隐去 `resolve-A` 服务端回执，模拟结果丢失；`reconcile` 从已归档原会话定向找到输入标记，恢复原 turnId，没有重发或恢复会话 |

首次测试的业务流程和验收均通过；收尾脚本误把来源仅过滤为 `appServer`，而本机实际返回 `vscode`。修正测试来源过滤后，沿原三个 fixture 完成列表核验和归档，没有重建角色或重跑工作。三个测试会话均已确认归档。

原始证据：项目 `.local/role-mailbox/prototype-tests/run-20260924/` 中的 `results.json`、`pm/result.json`、`review.md`（本机保全资源，不随Git发布）。测试 SQLite 保留于同一目录，可重连查询；不会用于正式任务。

## 尚未覆盖

没有测试 daemon 重启、跨机器恢复、审批/交互请求代答。状态依赖角色显式报告；未报告的运行错误不自动通知，需定向 `status --live`。本工具不承诺桌面推送或唤醒已结束管理会话，不以初版测试冒充所有正式Role实际运行；框架集成的当前状态见 STATUS。

## 纳入XUI框架

迁移与集成由 [#1416](https://github.com/wcyws/xui/issues/1416) 交付。源码在 `tools/role-mailbox/`，依赖/唯一消息箱/研究及测试资源在项目 `.local/role-mailbox/`；外部独立目录已移除，原始证据保持。迁移前SHA256清单保存在同一运行区。

本轮只读核对唯一入口、用户要求、DELIVERY、GITHUB、三份Role路由、提醒/原文导航、archive索引、STATUS指定章节、导航skill及相关操作脚本；其余领域只做相关引用搜索，不声称全项目全文审核。

实际App Server loaded列表只有前任Supervisor和本维护会话，前任最新turn completed/error=null；PM04和Reviewer均已终止/归档，#1414 CLOSED。没有在途产品Role需要通知/集成新版本；未唤醒历史角色。

项目集成后定向测试 **11项通过**，包含真实临时Git仓库的main/linked worktree共用默认消息箱与解释器、Supervisor本地短状态、显式model/effort及运行中禁止改模型。原454份研究/测试资源搬迁后SHA256逐一一致。

迁移后的独立live_test全流程一次通过：PM测试会话 `01a0d267-8726-7cd2-8ce8-ea18cc3b83d9` 保持同一threadId执行start/steer/后续turn，回执、阻塞、安静等待、重连接手、交付与显式验收均通过；同ID重发未增加turn，模拟丢失结果后定向核回原指令。三个TEST会话均核归档；创建后首次非空turn前的元数据读取也通过。

本机完整结果在 `.local/role-mailbox/integration-20260924/results.json`，独立测试DB在同目录；正式 `state.sqlite3` 已初始化且没有伪造/导入历史Role。产品STATUS其余章节逐字不变，产品代码/catalog/原工作树和认证未改。

本轮16份变更/新增Markdown的291个本地链接/锚点检查通过，用户两次原文与本任务实际输入逐字一致。无在途Role需要取得新版本；原导航skill与既有Worker入口继续经唯一启动链消费DELIVERY，无需复制规则。

原文专题保留输入自带的CRLF和末尾空格，单独与本任务输入逐字核对；其余变更通过 `git diff --check`。这是用户原始文本的保全，不将格式提示当作删改原文的理由。发布版本见 [PR #1417](https://github.com/wcyws/xui/pull/1417)。
