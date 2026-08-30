# Worker Task — N03-F01 Root-Portable Test Baseline

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 状态：PM accepted；Ready PR #62 保持 OPEN，未合并
- Role：PM01 Worker
- Function ID：`N03-F01`
- Worker issue：#61
- PM tracking issue：#21
- 基线：`d463a1246093c6de11c5a87abf73732c686a9cb7` (`main`)
- 任务分支：`pm01/n03-f01-root-portable-test`
- 允许路径：`internal/node/state/core/*_test.go`、`docs/pm/PM01/**`
- 明确禁止：生产代码、PM01 README、N03-F03/F04/F05、新 schema/migration/repository、PM08/Controller、`go.mod`、`go.sum`；Function 数不变

## 目标

修复 root 环境下现有只读 SQLite failure test 的基线失败，并将其诚实命名为 `TestOpenStateDB_RejectsMissingReadOnlyDatabaseAndClosesNewDatabase`。测试输入必须表达 root 与普通 Linux 用户都真实、稳定的只读 SQLite/文件系统语义，不使用 `os.Geteuid() == 0` skip。

测试仍须证明：

- `OpenStateDB` 返回 `nil` database；
- 错误为结构化 `node.db_open_failed`，操作为 `core.OpenStateDB`，包含精确 `path`/`phase`/事件上下文与底层 cause；
- 本次打开失败后没有遗留数据库文件描述符。

优先只改测试；若无法仅靠测试可靠表达而必须修改 production，先停止并在本 note 与任务回报中明确证明，不自行扩范围。

## 完成证据

- RED：基线中的只读 failure test（现重命名为 `TestOpenStateDB_RejectsMissingReadOnlyDatabaseAndClosesNewDatabase`）在 root 下因 `0555` 可被 root 绕过而失败；`OpenStateDB` 返回 database 并记录 `NODE_DB_OPEN`。
- GREEN focused test：root 下 `go test -run '^TestOpenStateDB_RejectsMissingReadOnlyDatabaseAndClosesNewDatabase$' -count=100 ./internal/node/state/core` 通过；输入为预先不存在的 `file:<path>?mode=ro` SQLite URI，不依赖 chmod，保留 `nil` DB、`node.db_open_failed`、`core.OpenStateDB`、`phase=connect`、精确 URI path、底层 cause 和 `/proc/self/fd` 检查。
- 普通 Linux 用户语义验证：编译 core test binary 后以 `runuser -u wcyws` 直接执行同一 focused test，`PASS`。
- focused race：`go test -race -run '^TestOpenStateDB_RejectsMissingReadOnlyDatabaseAndClosesNewDatabase$' -count=1 ./internal/node/state/core` 通过。
- negative proof：临时将该测试的 expected phase 改为 `wrong-phase-negative-proof` 后 focused test 失败并报告实际 `phase=connect`；恢复正式 `phase=connect` 后通过，证明 helper 现在逐项校验 `event`/`phase`/`path`，并继续检查必需 key 不缺失。
- package/full verification：`go test -count=1 ./internal/node/state/core/...`、`go test -race -count=1 ./internal/node/state/core/...`、`go vet ./...`、`go test -count=1 ./...` 均通过。
- `gofmt`：`gofmt -l internal/node/state/core/*_test.go` 无输出。
- `git diff --check`：相对基线 `d463a1246093c6de11c5a87abf73732c686a9cb7` 通过。
- 允许路径审计：Worker code head 相对基线仅 `internal/node/state/core/state_test.go` 与本 note；PM 验收后同一 PR 另同步 `docs/pm/PM01/README.md`。三者均在允许路径内；无 production、Controller/migration/schema/repository、PM08、`go.mod`/`go.sum` 变更。
- Function count：core Go function declarations 基线/HEAD 均为 54；无新增 Function ID。
- Worker commits：`51cbb698c13a66cea3b35be48ecceb2e5e854ceb`（测试修复与初始 note）、`4a1f23d52fa6d6bc931d1bd1dc9a66a4c593e969`（evidence sync）、`e894f693e90f3800facc2742e4e25fdba552b6a2`（PR/note 状态 sync）、`cc5ed9ef29ea752362e770e936e96ac995d28ed7`（逐项 context assertion 与测试重命名）、`61297e1bbdf3df9c7bcfb5c62616b1274f8e50d0`（返修证据 sync）；PM 验收文档继续提交到同一任务分支。
- PR：[#62](https://github.com/wcyws/xui/pull/62)，标题 `[PM01][N03-F01] make OpenStateDB failure test root-portable`，Ready、OPEN、未合并；正文关联 `Closes #61` 与 tracking #21。
- 限制/技术债：仅修复测试 portability baseline；不改 production 行为；fd 检查沿用现有 Linux `/proc` 语义，非 Linux 会由既有 helper 跳过。

## PM 验收

- 首轮固定 head `e894f693e90f3800facc2742e4e25fdba552b6a2`：Standards hard violation 0、judgement call 1（测试名不再匹配输入）；Spec missing/scope creep 0、incorrect 1（helper 未比较 `event`/`phase` value）。findings 已记录到 PR #62，并由同一 Worker 在同一分支/PR 修正。
- 返修固定 code head `61297e1bbdf3df9c7bcfb5c62616b1274f8e50d0`：Standards hard violation 0、judgement call/smell 0；Spec missing/partial、scope creep、incorrect implementation 均为 0。
- PM fresh：root focused ×100、普通用户 `wcyws` focused、focused race、package race、`go vet ./...`、`go test -count=1 ./...`、`gofmt -l`、`git diff --check`、允许/禁止路径与 Function declarations `54 -> 54` 全部通过。
- 结论：这是 N03-F01 已有测试的 portability baseline repair，不是新 Function，不改变 Function points/count；PR #62 Ready、OPEN、未合并，交回 Supervisor。
