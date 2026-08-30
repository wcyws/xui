# C05-F03 — CloseConnection(nodeID)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM tracking: [#269](https://github.com/wcyws/xui/issues/269)
- Worker issue: [#270](https://github.com/wcyws/xui/issues/270)
- The implementation-time Review was removed after its stale host-key blocker was superseded. Current host-key behavior is in [`PRODUCT.md`](../../../core/PRODUCT.md#ssh-节点身份自动持久化); retained C05-F02 pool ownership/context/shutdown boundaries are in [`PM03 current`](../README.md#current).
- Startup baseline: `7b24f2dcbcf8d0be53bf8f8c57bc7beb985daeab`
- Branch: `pm03/c05-f03-close-connection-270`

## 任务

实现 PM03 `C05-F03 CloseConnection(nodeID) -> error`。

## 输入、输出与数据流

- 输入是 exact non-empty/untrimmed `nodeID`；输出是 `error`。
- manager/cache 只持有按 exact Node ID 发布的 cached `*SSHConnection`。
- 在并发保护内原子摘除 exact entry，再在保护外调用既有幂等
  `SSHConnection.Close`。
- missing/repeated/concurrent close 是成功 no-op；同一 cached connection 最多触发一次
  底层 close，相邻 Node 不受影响。
- close error 保留底层 cause，但 entry 继续保持 evicted，禁止回池。
- invalid input/dependency 必须 zero close。

## 允许路径

- `internal/controller/sshtransport/**`
- 本 Worker note
- Issue #270 / 本任务唯一 PR 的证据

Worker 不修改 PM README；PM 独立维护 README 与 tracking #269。

## 最小证明

same-package focused tests 可直接 seed internal cache，证明 exact target、相邻 Node 隔离、
missing/repeated/concurrent idempotence、close error cause + permanent eviction、invalid/dependency
zero close。只运行：

```text
go test -count=1 ./internal/controller/sshtransport
gofmt -l <touched Go files>
git diff --check
```

## 不在本任务处理

C05-F02 trust/cache publish/Dial/NodeRepo/ResolveAuth/keepalive/health/concurrent dial/retry/
connect_count、credential mapping/event wiring、whole-pool shutdown、production-only insertion API、
C05-F04、Run、SFTP、bootstrap、shared catalogs 或相邻 PM 路径。

## Implementation evidence

- Added the minimal `ConnectionManager` cache shape under `internal/controller/sshtransport/**`.
- `CloseConnection` validates exact non-empty/untrimmed Node IDs, atomically evicts under the
  cache mutex, and calls the existing idempotent `SSHConnection.Close` after unlocking.
- Same-package tests seed the private cache directly and cover exact target eviction, adjacent
  Node isolation, missing/repeated/concurrent idempotence, close-error cause with permanent
  eviction, invalid input, nil manager, and nil cached entry.
- Verification: `go test -count=1 ./internal/controller/sshtransport` passed; touched Go
  `gofmt -l` produced no output; `git diff --check` passed.
- No C05-F02/Dial/publish/trust/health/keepalive/retry/shutdown or production-only insertion API
  was added.
