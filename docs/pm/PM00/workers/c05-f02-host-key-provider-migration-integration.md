# C05-F02-HOST-KEY-PROVIDER migration integration

原交付：修复 PM00-owned Controller migration composition test，使其匹配当时新增的 Node migration 2005。

目标：只更新测试期望；production composition 已通过 `nodemigrations.Definitions()` 自动消费 migration 2005，不修改任何 production code。

包含的 Function IDs：C05-F02-HOST-KEY-PROVIDER 的跨 ownership integration repair；不是新 Function，不完成 C05-F02。

输入/输出与调用接口：`app.RunControllerMigrations` 的既有真实 SQLite 调用边界；原 fixed-head 测试期望五个 migration、current 2005、metadata/table/log/empty-row 证据包含 `node_ssh_host_keys`。

主要代码路径：`internal/controller/app/migrations_test.go`。

原修订仅涉及上述测试与本文件；production code 未改。当前 migration 集合已增加 Task/Snapshot/Draft，2005 的五项期望只用于以下固定提交验证，不是当前全库版本。

Reference：#972/#973、`migrations/controller/nodes/migrations.go`、`internal/controller/app/migrations.go`。交付 Issue #974；保留原 stack 与指定保全资源，不据文档清理操作它们。

## Evidence

- Negative control（修改前，HEAD `1e2137e032d5a5aabe08799093ac9b310ea01781`）：
  - 命令：`go test ./internal/controller/app -run '^TestRunControllerMigrations' -count=1`
  - 结果：exit `1`（预期失败）。production 实际日志为 `APP_DB_MIGRATION_DONE applied_count=5 current_version=2005`；旧断言分别报告实际 `Applied` 含 `{Version:2005, Name:"create_node_ssh_host_keys"}`/`CurrentVersion:2005` 而期望四项/`2004`，成功日志旧期望为 `applied_count=4`/`current_version=2004`，metadata conflict 旧期望为 current `2004`。
- Fixed-head table-list negative control（临时 mutation 已恢复）：
  - 临时仅从 `migrations_test.go` 的 expected table list 移除 `node_ssh_host_keys`，保持 migration count/current 为 `5`/`2005`。
  - 命令：`go test ./internal/controller/app -run '^TestRunControllerMigrations_RealCallerBoundaryIsIdempotentAcrossReopen$' -count=1`
  - 结果：exit `1`（预期失败）；日志为 `APP_DB_MIGRATION_DONE applied_count=5 current_version=2005`，断言为 `first tables = []string{"clients", "node_client_bindings", "node_ssh_host_keys", "nodes", "schema_migrations", "ssh_credentials"}`，证明 actual table list 含 `node_ssh_host_keys` 而临时期望缺失。
  - 随后恢复 `node_ssh_host_keys` expected table entry；`git diff -- internal/controller/app/migrations_test.go` 无输出，临时 mutation 未保留。
- 修改后验证：
  - 命令：`gofmt -w internal/controller/app/migrations_test.go`
  - 结果：exit `0`。
  - 命令：`go test ./internal/controller/app -run '^TestRunControllerMigrations' -count=1`
  - 结果：exit `0`，`ok  github.com/wcyws/xui/internal/controller/app  0.039s`。
  - 命令：`go test ./internal/controller/app -count=1`
  - 结果：exit `0`，`ok  github.com/wcyws/xui/internal/controller/app  5.138s`。
  - 命令：`git diff --check`
  - 结果：exit `0`，无输出。
- Changed paths：`internal/controller/app/migrations_test.go`、本 evidence 文件。
- 自查：仅调整 composition test 期望及证据；production migration、nil/pre-canceled/closed-DB cause chain、metadata conflict、schema-failure atomicity、敏感日志检查均保持原失败语义；无遗留项。
