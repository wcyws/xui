# Worker Task — N03-F01 Root-Portable Test Baseline

- 状态：verified；Ready PR #62 已创建，未合并
- Role：PM01 Worker
- Function ID：`N03-F01`
- Worker issue：#61
- PM tracking issue：#21
- 基线：`d463a1246093c6de11c5a87abf73732c686a9cb7` (`main`)
- 任务分支：`pm01/n03-f01-root-portable-test`
- 允许路径：`internal/node/state/core/*_test.go`、`docs/pm/PM01/**`
- 明确禁止：生产代码、PM01 README、N03-F03/F04/F05、新 schema/migration/repository、PM08/Controller、`go.mod`、`go.sum`；Function 数不变

## 目标

修复 root 环境下现有 `TestOpenStateDB_RejectsUnwritableParentAndClosesNewDatabase` 的基线失败。测试输入必须表达 root 与普通 Linux 用户都真实、稳定的只读 SQLite/文件系统语义，不使用 `os.Geteuid() == 0` skip。

测试仍须证明：

- `OpenStateDB` 返回 `nil` database；
- 错误为结构化 `node.db_open_failed`，操作为 `core.OpenStateDB`，包含精确 `path`/`phase`/事件上下文与底层 cause；
- 本次打开失败后没有遗留数据库文件描述符。

优先只改测试；若无法仅靠测试可靠表达而必须修改 production，先停止并在本 note 与任务回报中明确证明，不自行扩范围。

## 完成证据

- RED：root 下 `go test -run '^TestOpenStateDB_RejectsUnwritableParentAndClosesNewDatabase$' -count=1 ./internal/node/state/core` 失败；`OpenStateDB` 因 root 可绕过 `0555` 目录权限而返回 database，并记录 `NODE_DB_OPEN`。
- GREEN focused test：root 下 `go test -run '^TestOpenStateDB_RejectsUnwritableParentAndClosesNewDatabase$' -count=100 ./internal/node/state/core` 通过；输入为预先不存在的 `file:<path>?mode=ro` SQLite URI，不依赖 chmod，保留 `nil` DB、`node.db_open_failed`、`core.OpenStateDB`、`phase=connect`、精确 URI path、底层 cause 和 `/proc/self/fd` 检查。
- 普通 Linux 用户语义验证：编译 core test binary 后以 `runuser -u wcyws` 直接执行同一 focused test，`PASS`。
- focused race：`go test -race -run '^TestOpenStateDB_RejectsUnwritableParentAndClosesNewDatabase$' -count=1 ./internal/node/state/core` 通过。
- package/full verification：`go test -count=1 ./internal/node/state/core/...`、`go test -race -count=1 ./internal/node/state/core/...`、`go vet ./...`、`go test -count=1 ./...` 均通过。
- `gofmt`：`gofmt -l internal/node/state/core/*_test.go` 无输出。
- `git diff --check`：相对基线 `d463a1246093c6de11c5a87abf73732c686a9cb7` 通过。
- 允许路径审计：相对基线仅 `internal/node/state/core/state_test.go` 与本 note；无 production、PM01 README、Controller/migration/schema/repository、PM08、`go.mod`/`go.sum` 变更。
- Function count：core Go function declarations 基线/HEAD 均为 54；无新增 Function ID。
- commits：`51cbb698c13a66cea3b35be48ecceb2e5e854ceb`（测试修复与初始 note）、`4a1f23d52fa6d6bc931d1bd1dc9a66a4c593e969`（evidence sync）；本次 PR/note 状态同步为当前分支最后一个 docs commit。
- PR：[#62](https://github.com/wcyws/xui/pull/62)，标题 `[PM01][N03-F01] make OpenStateDB failure test root-portable`，Ready、OPEN、未合并；正文关联 `Closes #61` 与 tracking #21。
- 限制/技术债：仅修复测试 portability baseline；不改 production 行为；fd 检查沿用现有 Linux `/proc` 语义，非 Linux 会由既有 helper 跳过。

不修改 PM01 README。完成后向 PM 返回 branch、commits、PR、实际 diff paths、验证证据、风险与剩余限制。
