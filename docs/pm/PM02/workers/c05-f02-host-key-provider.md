# C05-F02-HOST-KEY-PROVIDER Worker task

## 任务与边界

- 任务：为 C05-F02 提供按 Node 持久化的 SSH host-key trust provider 前置切片。
- 标识：`C05-F02-HOST-KEY-PROVIDER`；不是新 active Function，不实现、关闭或宣称完成 C05-F02 connection pool。
- GitHub：PM tracking #38；Function-task #972；draft PR #973；唯一 branch
  `pm02/c05-f02-host-key-provider`。
- source base：`6ec7104258479eb8aeb06cbc9e07a0694a73ec6b`。
- Reference：原任务未记录外部 pinned 项目；PRODUCT 与 C05-F01 mandatory `HostKeyVerifier` callback 为接口依据。实现细节按 [参考项目与提问顺序](../../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)先实际阅读适用源码、模板与调用流程，结合冻结合同择优并记录来源；已有代码或合同不构成免读依据。

## 冻结合同

- provider 输入：`context.Context`、`nodeID`、`endpoint`、`algorithm`、marshaled SSH public-key bytes；输出
  `error`，nil 表示接受。内部可以区分 `first_seen`、`unchanged`、`replaced`，不得增加用户交互状态。
- fingerprint 使用唯一确定 helper：解析 marshaled public key 后计算 OpenSSH SHA256 fingerprint；无效 key
  material 必须失败，禁止 accept-all。
- 每个 Node 只保存当前 key；Controller 现有 SQLite 保存完整 public-key material、algorithm、fingerprint、
  首次/更新时间，不能只存 fingerprint。
- 数据流：callback key -> fingerprint/full material -> 单事务读取 -> 首次 insert / 相同 no-op / 变化 replace ->
  commit -> 仅 first/change 写一条事件 -> success。相同 key 不写 DB、不重复事件。
- 事件必须含 Node ID、endpoint、新 fingerprint；replacement 还含旧 fingerprint；不含 credential、private key、
  public-key bytes 或 secret。事件在 commit 后写且不阻断已接受连接；失败事务不得写事件。
- 错误覆盖 invalid、Node not found、repository unavailable、transaction/read/write；保留 cause。provider 失败必须
  拒绝握手，不允许异步保存后先接受。
- migration 使用 fresh 已确认的全局下一 version 2005，表名 `node_ssh_host_keys`；由现有
  `nodemigrations.Definitions()` 自动进入 production composition。

## 精确文件 allowlist

Worker 只能修改：

- `internal/controller/nodes/host_key_provider.go`
- `internal/controller/nodes/host_key_provider_test.go`
- `internal/controller/store/nodes/host_key.go`
- `internal/controller/store/nodes/host_key_test.go`
- `migrations/controller/nodes/migrations.go`
- `migrations/controller/nodes/migrations_test.go`
- `docs/pm/PM02/workers/c05-f02-host-key-provider.md`

`docs/pm/PM02/README.md` 只由 PM02 做 lifecycle 修改，虽属于本 PR ownership，但 Worker 不编辑。

## 禁止范围

- `internal/controller/app/migrations_test.go`、`internal/controller/app/migrations.go` 或其他 PM00 路径；
- `internal/controller/sshtransport/**`、`credentials/**`、PM03 docs、`cmd/**`；
- pool、keepalive、retry/backoff、health、concurrent-miss、C05-F01 修改；
- 临时 map、known_hosts、env、第二 registry、UI、manual confirm、历史 key 列表、审计系统；
- C13-F06、C15-F03、C17、Zcode、catalog/core/source/archive、其他 PM 路径；
- workaround、fallback、无需求抽象或声称 C05-F02 已完成。

## 最小验证与 negative control

使用真实 SQLite 和最小 focused tests 证明：

1. fresh migrated DB first record 并 success；
2. same key 无 write、无重复 event；
3. changed key 原子替换并 success；
4. DB reopen 后仍比较持久值；
5. Node FK/not-found；
6. nil/canceled context、无效 key、DB/repository/transaction/read/write failure 保留 cause 并拒绝；
7. `nodemigrations.Definitions()` 含 2005，现有 production composition 自动消费该 Definitions。

关键 negative control：替换事务注入失败时 provider 返回失败、旧 key 仍在、不得写 event。测试必须能识别
accept-all、memory-only、先接受后异步保存、fingerprint-only 和非原子替换。

运行并在本文件回填 exact head 与结果：

- `go test ./internal/controller/nodes ./internal/controller/store/nodes ./migrations/controller/nodes -count=1`
- `go test ./internal/controller/app -run '^TestRunControllerMigrations' -count=1`（预期可能只因 PM00-owned 旧
  4/2004/table-list 断言失败；必须诚实记录，不得修改 PM00 文件或伪装 PASS）
- `git diff --check`

## 跨域依赖与交付

- PM00-owned `internal/controller/app/migrations_test.go` 当前 hard-code 4 migrations/current 2004/table list；
  migration 2005 合入同一产品链时必须改为 expected 5/current 2005/包含 `node_ssh_host_keys`。
- Worker 提交 committed Ready head 后停止修改并向 PM02 返回：commit/head、PR、changed paths、focused tests、
  negative control、唯一 PM00 test failure（如发生）、遗留项。
- PM02 做 fixed-head review。PM00 修复进入同一产品链前，PR 保持 draft/open，Issue/branch/worktree 不回收。
- 向 PM03 的 exact seam：provider method `(ctx, nodeID, endpoint, algorithm, marshaledPublicKey) error`，由 PM03
  后续 fresh C05-F02 在已有 mandatory callback closure 中绑定；本任务不做 transport/pool 接入。

## 启动、文档和冲突规则

- 按 [docs/README 唯一启动链](../../../README.md#唯一启动链)读取用户要求和索引，再进入 [PM 路由](../../../routes/PM_INDEX.md)、本任务及直接 provider/consumer；历史按相关性展开。
- 模型、权限、实际 assigned cwd、当前用户自有配置认证与 fresh Git/GitHub 核验统一按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)和 [GITHUB](../../../core/GITHUB.md)执行，不从旧任务复制账号、目录或启动 gate。
- Worker 维护本 task 的实现证据，清理自己引入的无效内容；不管理 #38、PM README 或 Zcode。
- current/代码冲突不得猜测，立即按 Worker -> PM02 -> Supervisor 报告；不向用户请求审批。
- 明确允许但尚未完成的技术债：只有后续 PM03 C05-F02 integration；无其他债或 fallback。

## Completed evidence

Completed by PR #973 after PM02 accepted integrated head `2ad2c717177451391a9a969f86b765a035d3f628`；C05-F02 connection pool、PM03 transport/pool integration 未实现。

- Branch: `pm02/c05-f02-host-key-provider`; fixed-head implementation: `108589eab93b6a0dc95f7a8dc63d0d633ad2343c` (prior implementation `418ded6`); source base: `6ec7104258479eb8aeb06cbc9e07a0694a73ec6b`.
- Changed paths: `internal/controller/nodes/host_key_provider.go`, `internal/controller/nodes/host_key_provider_test.go`, `internal/controller/store/nodes/host_key.go`, `internal/controller/store/nodes/host_key_test.go`, `migrations/controller/nodes/migrations.go`, `migrations/controller/nodes/migrations_test.go`, `docs/pm/PM02/workers/c05-f02-host-key-provider.md`.
- Focused PASS: `go test ./internal/controller/nodes ./internal/controller/store/nodes ./migrations/controller/nodes -count=1`.
- Fixed-head repair PASS: after `ssh.ParsePublicKey`, algorithm mismatch returns invalid before the repository call; focused test proves zero repository calls and zero events.
- Real SQLite PASS: first insert stores full marshaled key/algorithm/fingerprint/timestamps; same key performs no DML and emits no event; close/reopen compares persisted state; changed key atomically replaces material while retaining `first_seen_at`.
- Negative-control PASS: injected replacement commit failure preserves the old row, returns the injected cause, and emits no replacement event. Node not-found, invalid/nil/canceled context, invalid key, repository unavailable, transaction, read, and write failures reject and preserve causes/phases.
- Event PASS: first/replacement each emit one post-commit `NODE_HOST_KEY_TRUSTED` diagnostic with node ID, endpoint, both fingerprint fields; first-seen uses stable `old_fingerprint=""`, replacement uses the real old fingerprint; unchanged/error/mismatch paths emit none; no key bytes, credential, private-key, or secret fields are logged.
- Migration PASS: `Definitions()` returns 2002 plus 2005 `create_node_ssh_host_keys`; production composition test observes version 2005 and `node_ssh_host_keys`.
- PM00 integration PASS: #974/#975 changed only `internal/controller/app/migrations_test.go` and PM00 evidence docs,
  updating production expectations to five migrations/current 2005/`node_ssh_host_keys`; provider/schema tree objects are
  unchanged from PM02 fixed head `e416d6d071a0903dfd593b486f7b0b42386db615`.
- PM02 integrated-head PASS: provider/store/migration packages, full `internal/controller/app`, focused
  `TestRunControllerMigrations`, targeted first/same/reopen/replacement and failure negative controls, `gofmt -d`, and
  `git diff --check`.
- Remaining dependency is only PM03 binding the exact `VerifyHostKey` seam in a fresh C05-F02 task; no blocker or fallback.
