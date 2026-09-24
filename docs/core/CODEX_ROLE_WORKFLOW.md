# Codex 独立会话与工作树操作方式

本文件说明怎样执行 [DELIVERY](DELIVERY.md) 的正式 Role 模型；职责、模型、并发、权限和完成责任仍由
DELIVERY 唯一定义，启动链仍只在 [docs/README](../README.md#唯一启动链)。Git 文档同步与收口按
[GITHUB](GITHUB.md)。2026-09-24 用户接受本方式替代旧桌面创建依赖，原文及实测见
[采用记录](../archive/2026-09-24_USER_ROLE_WORKFLOW.md)。

正式工作链为：创建者分配工作树 → 现有 App Server 创建持久会话 → 启动与配置核验 → 原会话通信/续跑
→ 下级返回证据 → 按 Role 验收与 Git 收口 → 归档及精确回收。Supervisor 管理 PM/Reviewer，PM 管理
Worker；工具可用不改变 ownership。此链不依赖桌面 `create_thread`、自动工作树或用户搬运消息。

按当前动作读取：首次连接读“连接现有 App Server”；创建者读“准备与分配工作树/创建与启动”；
管理原任务读“通信等待与续跑”；完成时读“收口与自动交接”。已掌握且版本未变的示例无需重复加载，
不创建下级的 Worker 不因通用启动而读取本手册。Role/权限判断仍只认 DELIVERY。

## 准备与分配工作树

1. 先走唯一启动链，核对当前用户自己的环境、实际任务、Git/GitHub、已分配 Role、允许路径及冻结基线。
   新任务先排重；同一未完成任务保留原 threadId、Issue、分支、PR 和 cwd。
2. 在目标主机以当前用户运行 `codex app-server daemon version`，取得实际 `status`、`socketPath` 和版本。
   连接该用户现有 daemon，不为每个 Role 启动一套服务，不改 HOME/CODEX_HOME 或借另一用户认证。
   daemon 不可用时先核实际错误；本说明不授权重启其他活动任务依赖的服务。
3. 创建者给需要隔离写入的下级分配项目 `.worktrees/<task>/`，核对目录/分支尚未被占用。新实现分支使用
   `git worktree add -b <唯一任务分支> <已确定绝对路径> <冻结提交>`；同一产品任务的 Worker 可使用
   `git worktree add --detach <Worker绝对路径> <已含任务文档的冻结提交>`，由 PM 将返回提交集成到原
   唯一实现分支/PR。不为 PM 与 Worker 各建一条产品实现分支。使用已有分支时先检查 worktree 登记。
4. `thread/start.cwd` 填写已经存在的分配路径。启动提示记录该路径、分支或 detached HEAD、基线、直接
   上级、任务文件与允许路径；接收者现场核对。Supervisor 可继续在共享 assigned cwd 履职；只读
   Reviewer 可使用明确只读的既有 cwd。分配下级工作树不等于替换创建者自己的 assigned cwd。
5. 工作树应已经包含冻结任务文件和适用文档提交。普通交付使用 Git 取得版本，不用共享可写文件或自动
   覆盖来模拟跨分支同步。记录写入归属，保留其他人的未提交成果及指定保全资源。

## 连接现有 App Server

[官方协议](https://developers.openai.com/codex/app-server)使用双向 JSON-RPC；当前验证版本是
CLI/daemon 0.156.1。Unix 控制 socket 承载 WebSocket，不能直接往 `codex app-server proxy` 的字节流
写裸 JSON 并据超时认定服务故障。每个连接先 `initialize`，成功后发 `initialized`，再调用生命周期方法。
升级后按实际版本的 `codex app-server generate-ts --out <项目内临时目录>` 核对字段，不凭旧记忆改协议。

下面是可复制的最小调用示例，不是项目硬 gate 或常驻调度服务。依赖可安装到项目内的临时 venv：

```sh
python3 -m venv .local/codex-role/venv
.local/codex-role/venv/bin/python -m pip install websocket-client
```

将下段保存为项目内 `.local/codex-role/rpc.py`，使用该 venv 的 Python 运行。每次调用原样返回结果或报错，
不自动重试任何创建/消息操作；请求 JSON 从 stdin 读取，避免把多行提示插入 shell 命令。连接成功不等于
任务完成，结果仍按下面的启动/回执步骤核验。

```python
import json
import socket
import subprocess
import sys

import websocket


def call(method, params):
    daemon = json.loads(subprocess.check_output(
        ["codex", "app-server", "daemon", "version"], text=True))
    if daemon["status"] != "running":
        raise RuntimeError("当前用户的 App Server 未运行")
    sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    sock.settimeout(45)
    sock.connect(daemon["socketPath"])
    ws = websocket.create_connection("ws://localhost/", socket=sock, timeout=45)

    def request(request_id, name, arguments):
        ws.send(json.dumps({"id": request_id, "method": name, "params": arguments}))
        while True:
            message = json.loads(ws.recv())
            if message.get("id") == request_id:
                if "error" in message:
                    raise RuntimeError(message["error"])
                return message["result"]

    try:
        request(1, "initialize", {
            "clientInfo": {"name": "xui_role_client", "version": "1.0"}})
        ws.send(json.dumps({"method": "initialized", "params": {}}))
        return request(2, method, params)
    finally:
        ws.close()


if __name__ == "__main__":
    print(json.dumps(call(sys.argv[1], json.load(sys.stdin)), ensure_ascii=False))
```

这个短连接示例用于请求/回执及直接读取；它不持续订阅事件、不处理需要用户批准的额外请求、不提供
后台唤醒。正式任务已按 DELIVERY 配置完全访问/never；遇到额外批准或不支持的方法时报告原请求状态，
不得用猜测回复或重复新建来规避。使用事件流客户端时可保持连接读取 `turn/completed` 等通知。

## 创建与启动

以下 `MODEL`、`EFFORT` 按 DELIVERY 中本 Role 的矩阵填写，`CWD`、`NAME`、`PROMPT` 是已冻结的分配
结果。它们是示例变量，不是直接发送的字符串。配置字段在 thread 与 turn 层的拼写不同：

```python
created = call("thread/start", {
    "cwd": CWD, "model": MODEL, "approvalPolicy": "never",
    "sandbox": "danger-full-access",
    "config": {"model_reasoning_effort": EFFORT},
})
# 立即持久保存 created，包括 thread.id；写入失败时也不可重新创建。
thread_id = created["thread"]["id"]
call("thread/name/set", {"threadId": thread_id, "name": NAME})
started = call("turn/start", {
    "threadId": thread_id, "model": MODEL, "effort": EFFORT,
    "approvalPolicy": "never", "sandboxPolicy": {"type": "dangerFullAccess"},
    "input": [{"type": "text", "text": PROMPT}],
})
```

- 在 `turn/start` 前核 `created.model`、`reasoningEffort`、`cwd`、`approvalPolicy`、`sandbox`。
  不匹配时先修正同一 Session，不派工作。启动后核实际 thread settings、turn 和现场环境回执；提示里
  写了模型或 cwd 不能代替运行证据。
- 必须发送非空任务 turn；空 `thread/start` 回执不能证明桌面可见或已有执行。保存 threadId、turnId、
  基线和原始返回，用 `thread/read` 读取实际执行，用 `thread/list` 及桌面任务列表核验独立可见。
- 新建超时/失败且没有可靠回执时停止创建，只读按分配 cwd、时间及列表核对是否已产生任务；不再调用
  `thread/start` 或换另一入口重派。已有 threadId 时沿该 ID 查原结果；未加载才按下节恢复。
- 桌面按钮或应用任务工具若存在，可用于同一生命周期，但不是启动前提；排队 clientThreadId、桌面
  projectId 和 hostId 不是 App Server threadId。App Server 不接受臆造的 projectId 参数。

## 通信等待与续跑

| 目的 | 同一主机/用户的 App Server 操作 | 必须核对 |
|---|---|---|
| 只读状态/返回 | `thread/read`，`threadId`、`includeTurns=true` | 最新 turn 的 id/status/error 与最终证据 |
| 查找已有任务 | `thread/list`，可用 cwd/archived/cursor | 精确任务身份；有下一页时不得据首屏认定不存在 |
| 恢复未加载的原任务 | `thread/resume`，原 threadId 及本 Role 的 model/config/approvalPolicy/sandbox | 原 cwd、原任务和实际返回配置 |
| 已结束 turn 的接续/返修/文档同步 | 对原 threadId 发 `turn/start`，显式 model/effort/权限 | 原 turn 已终止，新输入未扩大允许路径 |
| 运行中补充约束/文档版本 | `turn/steer`，threadId、fresh `expectedTurnId`、input | 不匹配时先重读；不重建任务或盲重发消息 |
| 必要的中断 | `turn/interrupt`，threadId、turnId | 仅由该 Role 的管理者在已有授权范围内操作，等终止回执 |
| 归档/恢复可见 | `thread/archive` / `thread/unarchive`，threadId | 已完成且无待返回工作；归档后查 archived 列表 |

正常等待优先使用可用的有界 `wait_threads` 或持续事件流。桌面 `read_thread` / `wait_threads` 可能返回
旧进度；与直接结果冲突时读取同一 App Server 的最新 turn。短连接可在当前管理任务内间隔有界等待后
直接读取，不密集轮询、不新建后台监控。超时、idle/notLoaded 或缓存陈旧都不是重派依据。

恢复不创建新 ID；参数使用 `thread/start` 同名 model、config、approvalPolicy、sandbox，只增加原
`threadId`，保持已分配 cwd。随后发非空 `turn/start`，显式 `effort` 覆盖恢复回执中可能仍保留的旧值，并核对实际 turn；不能仅凭 `thread/resume.config` 推定 reasoning 已改变。创建者重连不代表子任务必须重启，先读实际状态。
所有发消息动作仍按 Supervisor→PM/Reviewer、PM→Worker 的职责链执行；下级完成后留下 final 与持久
证据，由上级读取，禁止为“回传”主动启动父任务的新 turn、让已结束主线意外复工。

文档通知必须携带路径、commit/PR、变化和允许操作；接收者按 GITHUB fetch/read/集成并返回精确版本。
只说“已发送”“主分支已更新”或让接收者停留在旧分支不算同步完成。使用应用层工具时 hostId 从现场
列表取得，不写死账号或沿用旧主机 ID。

## 收口与自动交接

PM 验收 Worker 的真实结果与 Git 差异，完成原 PR/Issue 和领域文档收口后，核自然终态，再归档 Worker；
Supervisor 管理 PM/Reviewer 的结束。归档对话不等于删除工作树：按 GITHUB 只回收本任务明确归属且
已交付的干净工作树和已合并分支，脏目录先记录保全/处理条件，禁止强删共享根或保全资源。

Supervisor 自动交接仍须先等所有已派 PM 最终返回、持久化真实状态，然后用本方式创建新 Supervisor、
发送完整交接提示并核实际启动；旧 Supervisor 结束自己的对话，继任者确认无活动工作后归档旧任务。
无需原生 `handoff_thread` 或自动弹窗。用户明确手动交接时才提供手动提示。

已验证的工作能力是独立可见会话、明确 cwd/权限/模型、任务交接、同一会话续跑和真实结果读取；归档等
操作以当前官方协议和实际回执执行。桌面自动跳转、独立系统窗口、实时缓存刷新不是本 Role 工作链的
完成条件，也不声称旧桌面创建故障已经修复。用户级记忆、其他项目规则和历史实际执行证据不由本次
项目规则更新覆盖。
