# N02-F01 — ListenUnixSocket(path)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：只实现 PM01-owned `N02-F01 ListenUnixSocket(path)` 及证明该 Function 的 focused tests。

包含的 Function ID：N02-F01（仅此一项）。

产品 Issue：#609；PM tracking：#21；shared-contract 决策：#605 / merged PR #607。产品分支与 Draft PR 由 PM 创建和管理；PM 不自行 merge 产品 PR 或关闭产品 Issue。

## 冻结输入、输出与调用边

- 输入是 caller 已解析的 exact non-empty filesystem Unix socket pathname。canonical default producer 仍是 `internal/node/install.DefaultAgentUDSSocket = /run/xui/agent.sock`；本函数不二次 default、trim、clean、rewrite，也不创建 parent。
- 输出是最小 owned listener wrapper。直接 caller 仍只有未来 N01-F01；本任务可以加入 N01-F01 caller-facing contract seam，但不得实现或编辑 N01-F01。
- `lockPath` 必须精确为 `path + ".lock"`。

## 必须实现的 lifecycle

1. 在任何 socket inspect/probe/remove/bind 前，验证 immediate parent 是已存在的真实 directory、owner 为 effective Agent UID、group/other 不可写；不得 mkdir/chmod parent。
2. 在该可信 parent 中以 Linux `O_RDWR|O_CREAT|O_CLOEXEC|O_NOFOLLOW`、create mode `0600` 打开 lock entry；`fstat` 验证 effective-Agent-owned exact `0600` regular file，再 `Lstat(lockPath)` 验证 pathname 仍指向同一 inode。symlink、非 regular、错误 owner/mode、replacement 或 unsafe parent均在 socket mutation前 fail closed。
3. 在同一 fd 上 non-blocking `flock(LOCK_EX|LOCK_NB)`；竞争立即返回 `phase=lock_acquire` 并保留 `EWOULDBLOCK`/`EAGAIN`，无 wait/retry/poll/gating。
4. 同一 lock fd 覆盖 socket inspect、bounded probe、stale cleanup、bind、listener lifetime、Close listening fd、owned socket cleanup、unlock和lock close。lock path正常永不 unlink/rename；process death依靠kernel释放flock。
5. stale cleanup 仅在持锁、entry 是 exact Unix socket、bounded local probe 明确为 `ECONNREFUSED`、unlink前 identity 未变化且 lock identity 仍稳定时允许。active、non-socket、symlink、race、timeout、permission或其他 ambiguity全部保留路径并 fail closed。
6. 禁用 Go `UnixListener` blind unlink-on-close。Close 必须并发安全、幂等且只执行一次，后续调用返回同一 terminal result；顺序为 listening close →（仅 close 成功且 identities稳定时）owned socket cleanup → unlock → lock-fd close。每一步失败仍继续其余 release；replacement不得删除，cleanup失败后仍释放lock。
7. close、cleanup、unlock、lock-close 多个错误用 error chain 全部保留，后者不得覆盖 primary cause。

## 稳定诊断

- code：`node.ipc_listen_failed`
- event：`NODE_IPC_LISTEN`
- op：`ipc.ListenUnixSocket`；Close 可使用 `ipc.UnixListener.Close`
- context：`phase`、`path`、`lock_path`
- phase：`validate | parent | lock_open | lock_validate | lock_acquire | inspect | probe | remove | listen | close | cleanup | unlock | lock_close`
- 所有 OS/network cause 必须可由 `errors.Is/errors.As` 观察；active listener 使用 `phase=probe` 并保留/归一 `EADDRINUSE`。

## 允许路径与最小证明

产品代码和 focused tests优先且限于 `internal/node/ipc/common/**`；只有真实 Go package layout需要时才向 PM 报告精确小调整。Worker 可更新本任务 note 与 `docs/pm/PM01/README.md` 的任务状态/交接，不得改其他 PM、core/catalog/source planning、go.mod或相邻产品路径。

最低验证：default/override lock derivation与parent不创建；unsafe parent/lock entry；真实跨进程立即竞争；子进程死亡释放flock但保留lock file，后续stale cleanup/bind；active/stale/non-socket/probe ambiguity；Close ordering、owned cleanup、replacement retention、lock retention、cleanup失败后释放；joined causes；repeated/concurrent Close；相关 package focused tests与 race、gofmt、`git diff --check`、allowlist。只跑证明本 Function 的最小集合，不跑无关 full suite。

## 明确不做

N01-F01、N02-F02..F07、command protocol/router/handler registry、accepted connections、process composition、schema/policy、用户可达 IPC、额外安全/coverage框架、Zcode查询或等待。

## 启动状态

- PM task/session：`01a009de-ab9c-76b3-bd7c-ade8dfc7636e`，`gpt-5.6-sol / medium`，startup acceptance GREEN。
- PM baseline：`ad5839a1186c052b67786af7cfc79293455d7860 == main == origin/main`，startup worktree clean。
- Worker task/session：`01a009e2-8baa-7171-9451-8626c2cc4ab9`，正式可见/可恢复、状态 `active`；模型 `gpt-5.6-luna`，reasoning `max`。
- Worker live access：user `capi`，`uid=1002`、effective group `root`；`HOME=/home/capi`，`CODEX_HOME=/home/capi/.codex`；full/danger-full-access，filesystem unrestricted，sandbox disabled，approval `never`；GitHub CLI 已以 `wcyws` 登录，HTTPS remote，`repo` scope 可用。
- Worker worktree/branch：`/home/capi/.codex/worktrees/2eb7/xui`，clean；branch `codex/pm01-n02-f01-listen-unix-socket`，upstream `origin/codex/pm01-n02-f01-listen-unix-socket`。
- Worker baseline：kickoff `0c98d4ceb7487bb7d9b547b7fa1a3fc59280be5e == HEAD == origin/codex/pm01-n02-f01-listen-unix-socket`；frozen product base `ad5839a1186c052b67786af7cfc79293455d7860 == main == origin/main`；`ad5839a...` is an ancestor of kickoff HEAD。
- GitHub live metadata：Issue `#609` OPEN；Draft PR `#610` OPEN/Draft, `main` base, expected head branch and kickoff head。
- Reproducible acceptance evidence：`printf '%s' "$CODEX_THREAD_ID"` → `01a009e2-8baa-7171-9451-8626c2cc4ab9`；`git status --short --branch` → clean `codex/pm01-n02-f01-listen-unix-socket...origin/codex/pm01-n02-f01-listen-unix-socket`；`git rev-parse HEAD`/remote → `0c98d4ceb7487bb7d9b547b7fa1a3fc59280be5e`；`gh auth status --hostname github.com` → active `wcyws`, HTTPS, `repo` scope；`gh issue view 609` → OPEN；`gh pr view 610` → OPEN, Draft, head `0c98d4ceb7487bb7d9b547b7fa1a3fc59280be5e`。
- Startup timeline：首次验收发现 RED（同一 worktree 为 detached HEAD，虽 HEAD 为 kickoff head）；Worker 未改代码、未跑测试、未提交/推送。PM01 修复同一正式 Worker worktree/branch 后，第二次完整验收于 2026-08-16 GREEN；未创建第二 Worker、未切换分支、未读取/管理 Zcode 或 mailbox。

## 恢复、fresh review 与最终交接

- 继续使用同一 Worker task/session：`01a009e2-8baa-7171-9451-8626c2cc4ab9`；未创建替代 Worker、未切换/重置/清理 branch，未丢弃 PM 修复后的本地提交。上一 Worker turn 曾因用户额度不足触发 systemError 403；额度恢复后于 2026-08-16 在同一 worktree/branch 恢复。
- 固定产品 base：`ad5839a1186c052b67786af7cfc79293455d7860`；kickoff：`0c98d4ceb7487bb7d9b547b7fa1a3fc59280be5e`；fresh code head：`5e55dcb119801f1c1f3116b14a30c4ed7307c29b`。
- Fresh fixed-head self-review（本次恢复后重新执行，未假定旧辅助结果）：确认 `f1710f2` 已以 `renameat2(RENAME_NOREPLACE)` 防止原 pathname TOCTOU 删除 replacement，`AcceptUnix` 未保留，产品/文档改动仍在 allowlist；发现 setup 失败的 unlock/lock-close raw causes 未带合同 phase，已在 `5e55dcb` 结构化为 `phase=unlock` / `phase=lock_close` 并保留 `errors.Is/As` cause。未发现新的 scope creep 或产品路径越界。
- Fresh verification at code head `5e55dcb`：
  - `go test ./internal/node/ipc/common -run 'TestListenUnixSocket|TestUnixListener' -count=1 -v` → PASS（focused/subprocess proof tests及helper）。
  - `go test ./internal/node/ipc/common -count=100` → PASS。
  - `go test -race ./internal/node/ipc/common -count=10` → PASS。
  - `GOFLAGS=-mod=readonly go test ./internal/node/ipc/common -count=1` → PASS；`go vet ./internal/node/ipc/common` → PASS。
  - `gofmt -l internal/node/ipc/common/*.go` 无输出；`git diff --check` → PASS；allowlist → PASS。
- Final changed paths：`internal/node/ipc/common/listen_unix_socket.go`、`internal/node/ipc/common/listen_unix_socket_test.go`、本 note、`docs/pm/PM01/README.md`。未改 `go.mod`、core/catalog/source planning、其他 PM 或相邻产品路径。
- Scope/boundaries：只完成 N02-F01 `ListenUnixSocket(path)`；不实现 N01-F01、N02-F02..F07、accepted connections、command protocol/router/handler registry、process composition、schema/policy 或用户可达 IPC；不 merge PR、不关闭 Issue、不启动下一 Function。deterministic bind-to-gate seam 仅存在于本 package proof；当前实现依赖 compliant Agent 共享 lifecycle lock，并在关键阶段以 parent pathname identity fail closed，未引入额外 dirfd/安全框架。
- Prior reviewed/pushed head：`51060a8d1b770a70f6a51c246bd2a69768c4e85a`；prior final pushed branch head：`79ab0c4c69294d23ff41c72104eb91d9db4e2cc3`；本 correction cycle 的 restored product code head：`5656f2fe73049ef862202591cc517ba71dd1fcab`（内容等同 Supervisor RED 基线 `ec288b2e6ef298ee582c865c0ab6fb974a91f0d2`）。current exact branch head 以 PR #610 metadata 与 PM final report 为 authoritative record。

## PM fixed-head RED 修复

- PM01 对 pushed head `1e7feacf5f4237b30745a218b6adb274f206498f` 的 independent fixed-head gate 于 2026-08-16 判定 RED，确认：bind 前 parent/lock 检查后仍可 parent swap；P2 缺少 canonical/override、wrong-owner、post-bind interleaving、listening-fd close failure proof；PM README Active Worker 仍将 kickoff `0c98d4c` 写成 current/fresh head；`Close` 保留 unsupported nil/zero-value listener fallback。
- 同一 Worker/session/branch 修复：
  - 在 bound socket identity capture 后增加 post-bind `ensureLockStable` / `ensureParentStable` gate；其失败清理语义随后由本轮 second fixed-head correction 收紧为：状态 ambiguous 时只关闭 listening fd、保留 socket pathname，再继续 structured unlock/lock-close 并 join causes。
  - 增加严格 package-private `postBindGateHook` 仅用于 deterministic parent/lock interleaving proof；增加 exact `deriveLifecycleLockPath` seam 证明 canonical `/run/xui/agent.sock` 与 explicit override 均只派生 `path + ".lock"`。
  - 增加 wrong-owner parent/lock synthetic `FileInfo` proof、post-bind parent/lock replacement proof、listening-fd close failure→lock release→下一次 stale cleanup/bind proof；移除 `Close` 的 nil/zero-value fallback。
- Previous correction product code head：`4d9531839032a41e6aad97f9d920c2470c879ef3`。startup kickoff/base history 保持不变：kickoff `0c98d4ceb7487bb7d9b547b7fa1a3fc59280be5e`，frozen base `ad5839a1186c052b67786af7cfc79293455d7860`。
- 本次修复 changed product paths 仍仅为 `internal/node/ipc/common/listen_unix_socket.go` 与 `internal/node/ipc/common/listen_unix_socket_test.go`；docs 更新仍仅为本 Worker note 与 `docs/pm/PM01/README.md`。无 go.mod、catalog/source planning、其他 PM 或相邻 Function 修改。
- Previous correction fresh minimum verification at code head `4d9531839032a41e6aad97f9d920c2470c879ef3`：
  - `go test ./internal/node/ipc/common -run 'TestListenUnixSocket|TestUnixListener|TestDeriveLifecycleLockPath|TestValidation' -count=1 -v` → PASS，覆盖 existing focused/subprocess proof 与本次新增 four proof slices。
  - `go test ./internal/node/ipc/common -count=100` → PASS。
  - `go test -race ./internal/node/ipc/common -count=10` → PASS（11.623s）；`GOFLAGS=-mod=readonly go test ./internal/node/ipc/common -count=1` → PASS。
  - `go vet ./internal/node/ipc/common` → PASS；`gofmt -l internal/node/ipc/common/*.go` 无输出；`git diff --check` → PASS；exact four-path allowlist → PASS。

## PM second fixed-head RED correction

- PM01 对 prior reviewed/pushed head `51060a8d1b770a70f6a51c246bd2a69768c4e85a` 的 independent gate 于 2026-08-16 判定 RED：post-bind lock/parent identity gate 失败时状态已 ambiguous，`failAfterBind` 不得再检查、rename 或 unlink socket pathname；同时要求移除剩余的 Accept/Addr、lock-file 与 diagnostic/joined-cause 无契约 fallback。
- 同一 Worker/session/branch 修复至 code head `c248e6e72ac2b4f2a3239e67a2eaa763117f9a57`：`failAfterBind` 只关闭 listening fd，保留不确定 socket entry，随后继续 structured unlock/lock-close 并 join causes；lock replacement proof 断言 pathname 保留，并证明下一次稳定调用可取得 lock、清理 stale owned socket、完成 bind；parent replacement proof 保留 replacement pathname 且不修改其内容。
- 移除 `Accept`/`Addr` 的 nil/zero-state checks、`closeUnheldLock`/`releaseLockedLock` 的 nil-file guards、`diagnosticFailure` 的 nil-cause fallback 与 `joinedCause` 的 nil-cause guard；未扩大 zero-value API。按 PM adjudication，不构建 retained-dirfd 或 `/proc/self/fd` bind framework；实现边界是 compliant XUI Agent 通过 stable lifecycle lock 串行化，保留现有 post-bind lock+parent gate 与 deterministic single-replacement proof。
- Fresh verification at code head `c248e6e72ac2b4f2a3239e67a2eaa763117f9a57`：
  - `go test ./internal/node/ipc/common -run 'TestListenUnixSocket|TestUnixListener|TestDeriveLifecycleLockPath|TestValidation' -count=1 -v` → PASS，含 post-bind retained-socket recovery 与 subprocess proofs。
  - `go test ./internal/node/ipc/common -count=100` → PASS；`go test -race ./internal/node/ipc/common -count=10` → PASS。
  - `GOFLAGS=-mod=readonly go test ./internal/node/ipc/common -count=1` → PASS；`go vet ./internal/node/ipc/common` → PASS。
  - `gofmt -l internal/node/ipc/common/*.go` 无输出；`git diff --check`、exact four-path allowlist → PASS。
- Current exact branch head 以 PR #610 metadata 与 PM final report 为 authoritative record；PR #610 保持 OPEN/Draft，Issue #609 保持 OPEN。changed paths 仍限于 `internal/node/ipc/common/listen_unix_socket.go`、`internal/node/ipc/common/listen_unix_socket_test.go`、本 note 与 `docs/pm/PM01/README.md`。

## Correction-cycle resume timeline

- 2026-08-16：PM second gate 后收到立即冻结指令；该指令随后被用户明确纠正为错误，授权恢复 Codex 产品链且 N02-F01 优先。冻结期间未 reset、丢弃、清理、切换 branch，也未提交/推送；现有 dirty `docs/pm/PM01/README.md` 得以保留。
- 恢复后继续同一正式 Worker task/session `01a009e2-8baa-7171-9451-8626c2cc4ab9`、同一 worktree/branch；外部任务若与 N02-F01 四路径或直接合同重叠，必须让行。本链不读取、等待、评审或合并 PR #614，不触碰 Issue #613。

## Latest PM fixed-head RED correction

- PM01 对 pushed head `d2ee77d6b66dbdcee2a55849777d131abf915f18` 的 fresh independent Standards/Spec gate 于 2026-08-16 共同确认一个 P2：`probeSocket` 成功 dial 后若 `conn.Close()` 失败，只返回 close cause，caller 因此无法保留 active listener 的 `errors.Is(err, syscall.EADDRINUSE)` 证明。
- 同一 Worker/session/branch 修复至 product code head `3e448800fcab8d25f02cfecc0aceabb6cae68f30`：增加严格 package-private probe-dial seam，并在 close failure 返回 `socketProbeActive` 与原 close cause；caller 对 active+error 使用 `errors.Join(syscall.EADDRINUSE, probeErr)`，仍通过 phase=`probe` 的既有 structured diagnostic 保留 `errors.Is/As` cause。新增 focused proof 断言 phase、`EADDRINUSE` 与 close error 同时可观察；seam 由 `t.Cleanup` 恢复。
- Fresh verification at code head `3e448800fcab8d25f02cfecc0aceabb6cae68f30`：focused/subprocess（含 active-probe close-failure causes）PASS；`go test ./internal/node/ipc/common -count=100` PASS；`go test -race ./internal/node/ipc/common -count=10` PASS；`GOFLAGS=-mod=readonly go test ./internal/node/ipc/common -count=1` PASS；`go vet ./internal/node/ipc/common` PASS；gofmt、diff-check、strict four-path allowlist PASS。
- PM adjudication retained：docs 不在自身 commit 内嵌该 commit 自有 SHA；current exact branch head 继续以 PR #610 metadata 与 PM final report 为 authoritative record。PR #610 保持 OPEN/Draft，Issue #609 保持 OPEN；不 merge、close 或启动下一 Function。

## Latest Supervisor P1 bound-socket identity correction

- Supervisor terminal gate 对 exact pushed head `860cfcd048c17e5973170374fcf4d8497815d7be` 于 2026-08-16 判定 Spec RED：post-bind hook 可能只替换 socket pathname entry，而 parent/lock 稳定，旧实现仍会返回一个 exact pathname 已不可达的 listener。
- 同一 Worker/session/branch 修复至 product code head `fa11ad93ff14ff903aaffb1d6ff68aeabe5a6f14`：hook 后重新 `Lstat(path)`，要求当前 entry 为 Unix socket 且 `os.SameFile(boundInfo,current)`；missing/Lstat error/non-socket/identity change 均以 phase=`listen` 进入现有 `failAfterBind`，只关闭 listening fd，保留 ambiguous pathname，继续 structured unlock/lock-close 并 join causes。
- 新增 deterministic focused proof：hook 仅将原 socket entry 移走并在同一 pathname 建立 replacement Unix socket，parent/lock 保持稳定；setup 必须失败，replacement inode/pathname 保留，后续稳定调用取得 lock、清理 stale replacement 并成功 bind/Close。既有 parent replacement proof 的 regular-file replacement 现在由更早的 socket gate 以 phase=`listen` fail closed。
- Fresh verification at code head `fa11ad93ff14ff903aaffb1d6ff68aeabe5a6f14`：focused/subprocess（含 post-bind socket replacement retention/recovery）PASS；`go test ./internal/node/ipc/common -count=100` PASS；`go test -race ./internal/node/ipc/common -count=10` PASS；`GOFLAGS=-mod=readonly go test ./internal/node/ipc/common -count=1` PASS；`go vet ./internal/node/ipc/common` PASS；gofmt、diff-check、strict four-path allowlist PASS。
- PM adjudication retained：不引入 retained-dirfd、`/proc` 或 alternating-parent framework；docs 不在自身 commit 内嵌自有 SHA；current exact branch head 继续以 PR #610 metadata 与 PM final report 为 authoritative record。PR #610 保持 OPEN/Draft，Issue #609 保持 OPEN；不 merge、close 或启动下一 Function。

## Latest PM P1 lexical-parent correction

- PM01 对 pushed head `bec0743a3b2a9aab90ad0f1359031cfd71529bc5` 的 second fresh fixed-head gate 于 2026-08-16 判定 Spec RED，确认 `filepath.Dir(path)` 会清理 `.`/`..`，导致 parent validation 可能与 kernel 对 symlink + `..` pathname 的 effective parent 不一致。
- 同一 Worker/session/branch 修复至 product code head `0e3f8523c39c8338877d46f21129242c45353f15`：`lexicalParent` 仅移除最终 pathname component、保留前序 path components 原样；parent validation、stability checks 与 cleanup temp allocation 均使用该 raw lexical parent。socket path 本身不 rewrite、不 clean、不创建 parent。
- 新增 deterministic focused proof：`safe/link` 指向 `unsafe/sub` 时，`safe/link/../agent.sock` 的 effective parent `unsafe` 若 group-writable，必须在 `phase=parent` fail closed，且不创建 effective lock；另加 `.`/`..` direct lexical-parent cases。未引入 retained-dirfd、`/proc/self/fd` 或 alternating-parent attack framework，保留既有 cooperative-agent/lifecycle-lock adjudication。
- Fresh verification at code head `0e3f8523c39c8338877d46f21129242c45353f15`：focused/subprocess（含 lexical parent、symlink+`..` unsafe-parent rejection）PASS；`go test ./internal/node/ipc/common -count=100` PASS；`go test -race ./internal/node/ipc/common -count=10` PASS；`GOFLAGS=-mod=readonly go test ./internal/node/ipc/common -count=1` PASS；`go vet ./internal/node/ipc/common` PASS；gofmt、diff-check、strict four-path allowlist PASS。
- PM adjudication retained：docs 不在自身 commit 内嵌该 commit 自有 SHA；current exact branch head 继续以 PR #610 metadata 与 PM final report 为 authoritative record。PR #610 保持 OPEN/Draft，Issue #609 保持 OPEN；不 merge、close 或启动下一 Function。

## Latest PM P2 bound verification release correction

- PM01 对 pushed head `79ab0c4c69294d23ff41c72104eb91d9db4e2cc3` 的 fresh gate 于 2026-08-16 判定 Standards RED：初始 bind 后 `boundInfo` 的 Lstat error 与 non-socket failure 手工 close/release，未复用现有 `failAfterBind`。
- 同一 Worker/session/branch 修复至 product code head `2d09ed3228cfdd9703886d950f35349ba33c0c7c`：两处 initial bound verification failure 均以 phase=`listen` primary 进入 `failAfterBind`；listener close failure 现在作为 phase=`close` structured cause 加入，随后继续 unlock/lock-close 并保留 joined causes。ambiguous pathname 不做 inspect/rename/unlink cleanup。
- 新增 minimal focused proof `TestFailAfterBindPreservesBoundVerificationAndCloseCauses`：验证 phase=`listen` primary、原始 verification cause、`EBADF`/phase=`close` cause 同时可观察，socket pathname 保留，后续调用取得 lock、stale-cleanup、bind/Close 成功；未新增生产 seam 或框架。
- Fresh verification at code head `2d09ed3228cfdd9703886d950f35349ba33c0c7c`：focused/subprocess（含 initial bound verification + phase=close joined causes）PASS；`go test ./internal/node/ipc/common -count=100` PASS；`go test -race ./internal/node/ipc/common -count=10` PASS；`GOFLAGS=-mod=readonly go test ./internal/node/ipc/common -count=1` PASS；`go vet ./internal/node/ipc/common` PASS；gofmt、diff-check、strict four-path allowlist PASS。
- PM adjudication retained：不引入新 abstraction；docs 不在自身 commit 内嵌自有 SHA；current exact branch head 继续以 PR #610 metadata 与 PM final report 为 authoritative record。PR #610 保持 OPEN/Draft，Issue #609 保持 OPEN；不 merge、close 或启动下一 Function。

## Latest PM P3 dead helper cleanup correction

- PM01 对 pushed head `9efec1a0b5575f20ef6454d0e77112f059d35a47` 的 fresh gate 于 2026-08-16 判定 Standards RED：`rg` 确认 `joinedCause` 只剩定义，已无调用方。
- 同一 Worker/session/branch 修复至 product code head `8811a5af4548acce7395794e1c7ce198f25b7b5b`：仅删除零调用的 `joinedCause` helper；不新增 replacement abstraction，不改变业务或错误行为，不做相邻编辑。`fmt` 保留因文件其他位置仍有独立使用。
- Fresh verification at code head `8811a5af4548acce7395794e1c7ce198f25b7b5b`：focused/subprocess PASS；`go test ./internal/node/ipc/common -count=100` PASS；`go test -race ./internal/node/ipc/common -count=10` PASS；`GOFLAGS=-mod=readonly go test ./internal/node/ipc/common -count=1` PASS；`go vet ./internal/node/ipc/common` PASS；gofmt、diff-check、strict four-path allowlist PASS。
- PM adjudication retained：current exact branch head 继续以 PR #610 metadata 与 PM final report 为 authoritative record；PR #610 保持 OPEN/Draft，Issue #609 保持 OPEN；不 merge、close 或启动下一 Function。

## Historical PM adjudication: rejected temp-bind + renameat2 experiment

- PM01 对 pushed head `8ed70f85791d5105b8b06adbc88736b551a1ad7b` 于 2026-08-16 判定 RED/BLOCKED：temp-bind + `renameat2(RENAME_NOREPLACE)` 不能满足冻结合同。不得 patch around、弱化 exact-path/accepted-connection scope，或继续推送该机制。
- 同一 Worker/session/branch 通过普通 forward/revert commits 非破坏性恢复：`68d502126b2693a96348f681100a7c15d1261862` 撤回实验 docs，`5656f2fe73049ef862202591cc517ba71dd1fcab` 撤回实验 code/tests；恢复产品 code head `5656f2fe73049ef862202591cc517ba71dd1fcab` 的产品代码内容与 Supervisor RED 基线 `ec288b2e6ef298ee582c865c0ab6fb974a91f0d2` 一致，已知 bind→first-identity P1 保持 unresolved。
- Reproducible blocker evidence：
  1. Direct exact bind 在 bind 返回与首次 pathname stat 之间没有 allowed Linux primitive 可独立捕获 bind-created filesystem identity；replacement 可占据该窗口。
  2. Listener-fd `fstat` inode 与 filesystem socket pathname `Lstat` inode 不匹配，不能把 fd identity 当作 pathname created identity；本次 Linux AF_UNIX bind probe 直接比较两者返回 `same_inode=false`。
  3. Temp-bind 的临时 pathname 自身仍有同样的 bind→first-Lstat race；wrapper `Addr` 虽可伪装 exact path，但 accepted `net.UnixConn.LocalAddr` 仍返回 kernel temp bind address；near-limit 合法 caller path 还可能因生成 temp suffix 超限；`net.ListenUnix` 在 temp entry 创建后失败时没有已证明的 owned cleanup。
  4. Allowed alternatives explicitly excluded：`/proc`、retained-dirfd/broad temp-name framework、accepted-connection verification machinery；contract weakening 也禁止。
- Restored-head fresh verification：focused/subprocess suite PASS；`go test ./internal/node/ipc/common -count=100` PASS；`go test -race ./internal/node/ipc/common -count=10` PASS；`GOFLAGS=-mod=readonly go test ./internal/node/ipc/common -count=1` PASS；`go vet ./internal/node/ipc/common` PASS；gofmt、`git diff --check`、strict four-path allowlist PASS。
- Historical handoff/status：该实验在 2026-08-16 被拒绝并普通 revert；恢复产品代码 head 为 `5656f2fe73049ef862202591cc517ba71dd1fcab`，内容等价于 `ec288b2e6ef298ee582c865c0ab6fb974a91f0d2`。历史 RED/BLOCKED 评论保留，不删除，但已由后续产品风险裁决 supersede。

## 2026-08-17 product risk adjudication and terminal handoff

- Canonical adjudication commit：`99da61aa5faca60186cf4d807fb35431ffec5e4f`。独立容器部署中没有正常复杂进程争抢或替换 UDS pathname；direct bind→首次 `Lstat` 的恶意/异常微秒级精准替换不属于当前产品风险模型，因此不再是 blocker。
- Accepted product boundary：保留 lifecycle flock、exact-path direct bind、立即 identity capture、后续 identity gates，以及 Close 只清理 identity 一致 socket并保留正常 replacement。禁止恢复 temp-bind + renameat2，禁止自连接/accepted-connection verification、`/proc`、retained-dirfd 或其他复杂框架。
- 2026-08-18 PM fresh minimum verification：focused `-count=1` PASS；focused race `-count=1` PASS；gofmt 无输出；`git diff --check` 与 strict four-path allowlist PASS。未修改产品代码。
- Terminal closeout：N02-F01 listener leaf 由 PM01 接受为 GREEN，并通过 PR #610 以 merge commit `9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3` 合入 `main`；Issue #609 已关闭。Worker task/session `01a009e2-8baa-7171-9451-8626c2cc4ab9` 已 terminal/归档，final branch head `5f5d53a708ab91e80c13a06ca50aaedaf952229c`；clean worktree、本地 branch 与远端 branch 均已精确回收。未创建替代 Worker，不启动下一 Function，不触碰 PR #614/Issue #613 或 live Zcode。
