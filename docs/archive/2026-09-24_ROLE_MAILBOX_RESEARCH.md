# 实现前调查（2026-09-24）

本记录保存首版选型依据：实际读取了指定的六份XUI current文档、两份Python RPC脚本及历史试验记录。随后用户明确将工具作为XUI附属产品纳入运行框架，源码现位于 `tools/role-mailbox/`；当前操作只见 [CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)。

## 已有能力和缺口

现有工作链已具备创建者分配工作树、独立持久会话、非空 turn、同 threadId 续跑、运行中 steer、状态读取、归档及上级验收/Git 收口。CLI 和当前共享 daemon 实际均为 **0.156.1**。

`doc-rpc.py` 每次通过 `daemon version` 定位当前用户 socket，WebSocket initialize 后只等一个请求响应即断开。`rpc.py` 使用同样方式，带实验接口能力。二者都没有持久消息箱、语义回执或后台订阅，并忽略不属于当前请求的消息。历史记录证明两轮同会话续跑，没有证明 daemon 重启恢复。

关键缺口是：服务端接受不等于角色处理；短连接结果无法成为离线保留的待处理收件箱；缺少显式摘要，迫使上级读聊天；读到 turn completed 也不能证明任务已交付。

## 复用调查

| 候选 | 当次核实 | 取舍 |
| --- | --- | --- |
| 官方 App Server | 官方文档支持 Unix socket 上的 WebSocket、双向 JSON-RPC、read/resume/start/steer、事件通知；本机 schema 支持 `excludeTurns` 和 `itemsView=notLoaded` | 复用现有 daemon；摘要读取只取元数据 |
| 官方 Python SDK | 当前源码 `CodexClient` 明确为 stdio；`start()` 调用 `subprocess.Popen` 启动 `app-server --listen stdio://`。配置没有共享 Unix WebSocket transport | 不安装另一套 runtime，也不私改 SDK transport |
| 官方 codex mcp-server | 公开工具为 `codex`、`codex-reply` | 不能替代所需完整 read/steer/生命周期；不额外套 MCP |
| 原生 Subagents | 当前任务内分工工具，不自动提供现有独立正式 Role、工作树及本消息箱交接 | 不迁移角色到 subagents |
| Vibe Kanban | 当前 Codex executor 在 `resume_session=Some(...)` 时调用 `thread_fork`，随后采用新 threadId | 不符合原会话续跑要求 |
| Agent Orchestrator | 原 ComposioHQ URL 当前指向 Untrivial-ai 的桌面/daemon/工作区/任务平台；README 明确管理每个任务的 branch/worktree/会话/PR/CI | 整体迁移范围超出本需求 |
| Worktrunk | CLI 管理 Git worktree，包含创建、切换、回收和 hooks | 当前工作树方式已经可用，首版无需替换 |
| websocket-client + SQLite + inotify | 标准 WebSocket 组件、Python 内置 SQLite、Linux 文件事件 | 最薄实现；一个外部 Python 依赖，无后台服务 |

官方文档：

- [App Server](https://developers.openai.com/codex/app-server)
- [Codex SDK](https://developers.openai.com/codex/codex-sdk)
- [MCP Server](https://developers.openai.com/codex/mcp-server)

核实源码使用固定提交，避免随 main 漂移：

- [Python SDK client.py](https://github.com/openai/codex/blob/53446f90a56692dede3c8f413e8d486a6adb77b5/sdk/python/src/openai_codex/client.py#L196)：196–280 行，配置与 stdio 启动。
- [Vibe Kanban codex.rs](https://github.com/BloopAI/vibe-kanban/blob/d5cbb5380fa0b32e98ef9b8d987f63decce4be3a/crates/executors/src/executors/codex.rs#L593)：593–622 行，恢复使用 fork。
- [Agent Orchestrator README](https://github.com/Untrivial-ai/agent-orchestrator/blob/fe173024ef7c283a8d6ca188e54eaa2b5137d22a/README.md)。
- [Worktrunk README](https://github.com/max-sixty/worktrunk/blob/96a00efbe13b81cd047896ec1603e643336b4ec4/README.md)。

当次使用 `codex app-server generate-json-schema --experimental` 生成协议，未启动daemon。源码快照和本机schema现保留于项目 `.local/role-mailbox/research/`，不是运行时依赖。

## 采用边界

选择显式上报、SQLite持久消息箱与本地文件事件等待，避免持续采集聊天及唤醒父任务。该选择已经纳入XUI运行框架；职责、读取边界与验收只见 [DELIVERY](../core/DELIVERY.md)，命令只见统一操作文档，不在本调查复制规则。
