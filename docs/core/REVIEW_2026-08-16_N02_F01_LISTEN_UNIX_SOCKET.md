# N02-F01 ListenUnixSocket shared contract review

- Reviewer task/session: `01a009be-6d96-7e20-b3c3-0e8f21bfd3a7`
- Delegating Supervisor: `01a0090d-a73a-71e0-9ac8-db428e351c65`
- Fresh intake base: task start `HEAD == origin/main == c047c14ac5547536698889aabce92362e304a0f8`; published review head is recorded in the PR
- GitHub architecture issue: #605
- Scope: docs-only contract decision for `N02-F01 ListenUnixSocket(path)`; no product implementation

## 检查范围

- Reviewer route default documents、`docs/skills/xui-multi-agent-delivery/SKILL.md`、Supervisor reminder、PM01 README；
- immutable source planning 中 `N01-F01`、`N02-F01`、`WP-PM00-014` 与原始 call edge；
- active ownership/call-edge/module catalogs 中 `N01-F01 -> N02-F01`；
- merged Node install/runtime contract：`DefaultAgentUDSSocket`、systemd `ExecStart --socket`、CLI help 与 focused unit tests；
- Go 1.25 `net.UnixListener` 的 bind/unlink ownership behavior，仅用于确认实现边界。

未读取或管理 live Zcode queue、Reserve、Session/worktree、未验收 branch/head 或 mailbox；本任务无 Zcode artifact。

## 结论

### 1. Canonical default path

`/run/xui/agent.sock` 是唯一 canonical 默认 UDS path。

理由：该值已经由 merged production contract `internal/node/install.DefaultAgentUDSSocket` 使用，进入
`xnode-agent --socket` systemd unit、`xnode init/bootstrap -uds-socket` help 与 unit tests。原始 source
planning 中 `/run/xnode/xnode.sock` 是被后续已合入 runtime contract 取代的历史规划值；不得为了尚未实现的
N02-F01 反向破坏已合入 producer contract。

### 2. `path` parameter semantics

`ListenUnixSocket(path)` 接收调用方已经解析完成的 **精确、非空、filesystem Unix socket pathname**：

- 默认值由 `N01-F01`/Agent config composition 解析为 `install.DefaultAgentUDSSocket`；
- 显式 override 必须逐字传入并监听该值；
- N02-F01 不再次选择默认值、不把空值改写为默认值、不 clean/trim、不改目录，也不创建第二套配置来源；
- 本合同只覆盖 pathname socket，不扩张 abstract namespace socket、TCP、socket activation 或 command protocol。

因此 `N01-F01` 仍是唯一直接 caller；active call edge 无需新增或改写。

### 3. Safe stale-socket cleanup

初次 `Lstat` 返回 `ENOENT` 表示没有旧 entry，可直接进入 bind；不需要也不允许执行 cleanup。“启动时清理旧
socket”只允许解释为以下全部条件同时成立时清理该 exact path：

1. `Lstat` 看到的是 Unix socket 本身，而不是 symlink、regular file、directory 或其他类型；
2. 有界本地 `unix` dial probe 只以明确的 `ECONNREFUSED` 证明没有活动 listener；dial 成功表示已有活动 listener；timeout、permission、probe期间的 `ENOENT` race 或其他错误都属于不确定状态；
3. unlink 前再次 `Lstat`，socket identity 与 probe 前相同；发生消失、替换或类型变化时不删除；
4. 任一检查、probe 或 remove 失败均 fail closed，保留原路径并返回可观察错误。

禁止无条件 `os.Remove(path)`。活动 listener、非 socket entry 或不确定状态不得被删除。该最小边界防止
第二个 Agent 抢占正在使用的地址，也防止错误删除普通文件；不引入 lockfile、retry/backoff、PID policy
或额外 lifecycle protocol。

### 4. Listener ownership, Close and path cleanup

- 只有成功 bind 后返回的 listener 拥有本次创建的 socket；调用方拥有 listener lifetime，并由 `N01-F01`/Agent shutdown path 调用 `Close`；
- bind 失败时 N02-F01 不获得 ownership，也不得清理本次调用未创建的 entry；
- 返回 listener 的 `Close` 必须并发安全且幂等：关闭 listening fd，并且只清理本 listener 成功 bind 后记录的 socket identity；
- 若 path 已消失或在 cleanup identity check 前已被替换，Close 不删除 observed replacement；无法证明仍是 owned socket 时保留路径并返回 cleanup failure；
- 实现不得直接依赖 Go `UnixListener` 默认 unlink-on-close 来声称 replacement-safe ownership；需要关闭默认自动 unlink，并由最小 owned-listener wrapper 执行上述 identity check；
- accepted connections 的 lifecycle 不属于 N02-F01，后续由 command handling/Agent shutdown 合同管理。

该 identity check 是 XUI 的 ownership boundary，不声称能对非协作进程在最终 check 与 unlink 之间的
外部 pathname swap 提供 filesystem 不存在的 compare-and-unlink 原子保证；本任务不为理论竞态引入
lock daemon 或额外 protocol。

### 5. Minimal stable error/cause semantics

N02-F01 只冻结一个 domain failure identity：

```text
code:  node.ipc_listen_failed
event: NODE_IPC_LISTEN
op:    ipc.ListenUnixSocket (Close cleanup 可使用 ipc.UnixListener.Close)
context: phase + path
```

`phase` 最小集合为 `validate | inspect | probe | remove | listen | close | cleanup`。所有 OS/network cause
必须通过 Go error chain 保留，供 `errors.Is/errors.As` 观察；不得只返回格式化字符串或吞掉 primary cause。
已有活动 listener 使用 `phase=probe` 并保留/归一为 `EADDRINUSE` cause，使调用方可区分冲突；空 path、
非 socket entry、检查/删除失败和 bind 失败使用同一 code、不同 phase 与原始 cause。若 close 与 cleanup
同时失败，返回值保留两者，不因 cleanup 覆盖 close primary cause。

本裁决不增加 command response code、wire schema、API mapping、logging framework 或 retry policy。

### 6. PM01 / PM00 ownership interpretation

- active implementation、PM integration、owned paths 与直接 caller/callee 都属于 PM01；
- source planning 中 PM00 `interface_owner`、`WP-PM00-014` 和 PM00 module edge 是 immutable historical provenance；
- `active_function_ownership.csv` 的 `legacy_pm/legacy_worker_package` 正是保存该来源的字段，不能把它解释为当前 PM00 ownership；
- 只更新 active N02-F01 semantics 与 PM01 handoff。不得扩 catalog schema，不批量改 source planning snapshots，也不新增 policy、command protocol 或 call edge。

## PM/Wave 建议

Issue #605 的 shared-contract blocker 已由本文件解除。Supervisor 可在 fresh main 上创建新的正式 PM01
Session，由 PM01 再创建一个 N02-F01 Worker；Worker 只实现本合同、focused tests 和 N01-F01 caller-facing
seam，不顺手实现 N01-F01、N02-F02..F07、handler registry 或 process composition。

## 接口或路径决定

- canonical default：`/run/xui/agent.sock`；
- product implementation owner：PM01；
- expected product path：`internal/node/ipc/common/**`，必要的 PM01-owned focused tests同路径；
- direct call graph 保持 `N01-F01 -> N02-F01`，541 Function IDs 与 active edge count均不变；
- immutable source planning 不修改。

## Reference 动作

无外部 Reference checkout。socket path 与 ownership 冲突可由当前 repository contracts 和 Go standard
library source直接裁决；不需要引入新项目或版本。

## 真实阻塞

合同冲突已解除；产品实现仍未开始。N01 Agent lifecycle、command protocol/router、领域 handlers、
`xnode` client transport 和用户可达 IPC flow 均未完成。

## 下一步

PM01 / N02-F01 `ListenUnixSocket(path)` 按本文件实现。Reviewer 不创建 PM/Worker、不写产品代码、
不合并本 PR，也不关闭 Issue #605。
