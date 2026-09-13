# N02-F01 ListenUnixSocket shared contract review

### 1. Canonical default path

`/run/xui/agent.sock` 是唯一 canonical 默认 UDS path。

### 2. `path` parameter semantics

`ListenUnixSocket(path)` 接收调用方已经解析完成的 **精确、非空、filesystem Unix socket pathname**：

- 默认值由 `N01-F01`/Agent config composition 解析为 `install.DefaultAgentUDSSocket`；
- 显式 override 必须逐字传入并监听该值；
- N02-F01 不再次选择默认值、不把空值改写为默认值、不 clean/trim、不改目录，也不创建第二套配置来源；
- 本合同只覆盖 pathname socket，不扩张 abstract namespace socket、TCP、socket activation 或 command protocol。

因此 `N01-F01` 仍是唯一直接 caller；active call edge 无需新增或改写。

### 3. Cooperative lifecycle lock

仅靠 socket identity check 不能原子覆盖 check→unlink；两个都遵守旧合同的 Agent 仍可能在该间隙删除、
重绑并误删 replacement。N02-F01 因此必须使用一个稳定、相邻且完全由 `path` 派生的 cooperative lock：

```text
lockPath = path + ".lock"
```

- 在任何 socket `Lstat`、probe、remove 或 bind 之前，以 Linux `O_RDWR|O_CREAT|O_CLOEXEC|O_NOFOLLOW` 打开 `lockPath`，create mode 为 `0600`；不新增配置字段或 caller 参数；
- socket immediate parent 必须已由 caller/install/runtime 准备好。N02-F01 不创建或 chmod parent；它只接受真实 directory、owner 为 effective Agent UID、且 group/other 不可写的 immediate parent。canonical `/run/xui` 由现有 systemd `RuntimeDirectory=xui` / `RuntimeDirectoryMode=0755` contract提供；
- open 后以 `fstat` 验证 lock inode 是 owner 为 effective UID、mode 精确 `0600` 的 regular file，再以 `Lstat(lockPath)` 验证 path 仍指向同一 inode。symlink、非 regular、错误 owner/mode、path replacement 或不安全 parent全部 fail closed；
- 在该 fd 上执行 non-blocking exclusive `flock(LOCK_EX|LOCK_NB)`。已有 compliant owner 时立即以 `EWOULDBLOCK`/`EAGAIN` cause失败；不得等待、轮询、retry或形成启动 gate；
- lock 在成功返回的 listener 整个 lifetime 内持续持有，并覆盖 Close 的 listening-fd close 与 socket cleanup；所有失败路径在完成必要的 fail-closed cleanup后释放自身 fd；
- lock regular file及其 pathname在正常启动、失败、Close和shutdown中都不 unlink、不 rename。进程异常退出时，kernel关闭 fd并释放 flock；稳定 lock inode仍保留，后续 Agent可重新获取锁并处理 stale socket。

该合同保证 **compliant XUI Agent processes** 使用同一 stable lock inode 串行化 socket pathname lifecycle。
它不建立 lock daemon、PID file、lease、timeout、retry/backoff或对任意非协作进程的额外 protocol。

### 4. Safe stale-socket cleanup under the lock

持有 exclusive lifecycle lock 后，初次 socket `Lstat` 返回 `ENOENT` 表示没有旧 entry，可直接进入 bind。
只有以下条件全部成立时才可清理 exact socket path：

1. `Lstat` 看到的是 Unix socket本身，而不是 symlink、regular file、directory或其他类型；
2. 有界本地 `unix` dial probe只以明确 `ECONNREFUSED` 证明没有活动 listener；dial成功表示已有活动 listener；timeout、permission、probe期间 `ENOENT` race或其他错误都属于不确定状态；
3. unlink前再次 `Lstat`，socket identity与probe前相同，并再次确认当前进程仍持有同一 stable lock inode；
4. 任一检查、probe或remove失败均 fail closed，保留原路径并返回可观察错误。

禁止无锁或无条件 `os.Remove(path)`。活动 listener、非 socket entry或不确定状态不得删除。因为第二个
compliant Agent无法在 lock holder释放前进入 inspect/remove/bind，所以旧 finding中的 compliant
check→unlink replacement race被关闭。

### 5. Listener ownership, Close, socket cleanup and unlock

- 只有成功 bind 后返回的 owned-listener同时拥有本次创建的 socket identity与已获取的 lifecycle lock fd；调用方拥有该 wrapper lifetime，并由后续 `N01-F01`/Agent shutdown path调用 `Close`；
- bind失败时 N02-F01不获得 socket ownership；它不删除本次调用未创建的 entry，但必须释放所持 lock fd；lock file保留；
- Go `UnixListener` 默认 unlink-on-close必须关闭；不得绕过 lifecycle lock或由标准库盲目 unlink pathname；
- `Close`并发安全、幂等且所有副作用只执行一次，后续调用返回同一 terminal result。首次 Close在仍持有 exclusive lock时按顺序执行：
  1. close listening fd；若失败则不 unlink socket，继续执行 unlock/lock-fd close；
  2. 仅在 listening close成功、lock fd/path仍是已记录同一 regular inode时，检查 socket path；`ENOENT`为已清理成功，same owned socket identity才unlink，replacement/类型变化则保留并返回 cleanup failure；
  3. 对 lock fd执行 `LOCK_UN`，随后 close lock fd；任何步骤失败仍继续剩余 release步骤；
- listener close、socket cleanup、unlock与lock-fd close errors必须全部保留；后者不得覆盖前者。即使 cleanup失败，仍释放 cooperative lock，使下一次明确启动可以重新检查；
- accepted connections lifecycle不属于N02-F01，后续由 command handling/Agent shutdown合同管理。

### 6. Minimal stable error/cause semantics

N02-F01 只冻结一个 domain failure identity：

```text
code:  node.ipc_listen_failed
event: NODE_IPC_LISTEN
op:    ipc.ListenUnixSocket (Close cleanup 可使用 ipc.UnixListener.Close)
context: phase + path + lock_path
```

`phase` 最小集合为
`validate | parent | lock_open | lock_validate | lock_acquire | inspect | probe | remove | listen | close | cleanup | unlock | lock_close`。所有 OS/network cause
必须通过 Go error chain 保留，供 `errors.Is/errors.As` 观察；不得只返回格式化字符串或吞掉 primary cause。
已有活动 listener 使用 `phase=probe` 并保留/归一为 `EADDRINUSE` cause，使调用方可区分冲突；空 path、
unsafe parent/lock entry、检查/删除失败和 bind失败使用同一 code、不同 phase与原始 cause；竞争 compliant
owner使用 `phase=lock_acquire` 并保留 `EWOULDBLOCK`/`EAGAIN`。若 close、cleanup、unlock或lock close
同时失败，返回值保留全部 cause，不以较晚 release error覆盖较早 primary cause。

本裁决不增加 command response code、wire schema、API mapping、logging framework 或 retry policy。

### 7. Minimum implementation proof

PM01 Worker只需最小 focused proof：

1. canonical default/explicit override导出 exact `lockPath=path+".lock"`，不创建 parent；
2. safe parent + absent lock创建 `0600` regular file；symlink、non-regular、wrong owner/mode和unsafe parent均在 socket mutation前fail closed；
3. 一个 process持锁/listen期间，第二个 process non-blocking立即得到 `lock_acquire` + `EWOULDBLOCK/EAGAIN`，且不 inspect/remove socket；
4. subprocess被终止后kernel释放 flock但 lock file保留；下一 process获取同一 lock、清理 stale socket并成功bind；
5. active listener、stale socket、non-socket path及probe ambiguity保持既定fail-closed行为；
6. Close持锁覆盖 listening close与owned cleanup，正常删除owned socket但保留 lock file；tampered replacement不删除，且cleanup失败后仍unlock；
7. close/cleanup/unlock/lock-close双重或多重失败保留全部 cause，repeated/concurrent Close无重复副作用并返回同一结果。

不要求 broad race/coverage/security matrix，不实现 N01 caller、command router或handler。

### 8. Ownership

N02-F01由PM01实现与集成，路径为`internal/node/ipc/common/**`；N01-F01消费已解析的Agent配置并调用listener。当前函数与调用见[目录](../catalog/README.md)。
