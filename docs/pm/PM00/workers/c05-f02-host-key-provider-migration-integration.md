# C05-F02-HOST-KEY-PROVIDER migration integration

任务：修复 PM00-owned Controller migration composition test，使其匹配已冻结的 Node migration 2005。

目标：只更新测试期望；production composition 已通过 `nodemigrations.Definitions()` 自动消费 migration 2005，不修改任何 production code。

包含的 Function IDs：C05-F02-HOST-KEY-PROVIDER 的跨 ownership integration repair；不是新 Function，不完成 C05-F02。

输入/输出与调用接口：`app.RunControllerMigrations` 的既有真实 SQLite 调用边界；期望五个 migration、current 2005、metadata/table/log/empty-row 证据包含 `node_ssh_host_keys`。

主要代码路径：`internal/controller/app/migrations_test.go`。

允许修改的代码路径：仅 `internal/controller/app/migrations_test.go`。

允许修改的文档路径：仅本文件，用于留下 exact Worker evidence。PM00 README、#17、Issue/PR 由 PM00 自己维护。

需要保持的错误/日志行为：保持 nil context/DB、pre-canceled context、closed DB cause chain、metadata name conflict、schema failure atomicity及敏感日志检查的既有语义；成功日志更新为 applied_count=5/current_version=2005。

Reference 文件：无。冻结事实来自 #972/#973、`migrations/controller/nodes/migrations.go` 和 production `internal/controller/app/migrations.go`。

完成后如何证明行为：先引用 PM 已复现的旧 4/2004 断言失败；修改后运行 `gofmt -w internal/controller/app/migrations_test.go`、`go test ./internal/controller/app -run '^TestRunControllerMigrations' -count=1`、`go test ./internal/controller/app -count=1`、`git diff --check`。必要时运行 PM02 三包，但不得修改其文件。

Negative control：baseline 已证明 production 实际返回五个 migration/current 2005，而旧四个 migration/current 2004/缺 `node_ssh_host_keys` 的硬编码期望失败；证据必须记录在本文件。

修改链路、调用关系与数据流闭环：只调整 composition test 对 production 自动组合结果的期望；不得修改 migration definition、schema、provider 或 composition root。

GitHub PM issue / Worker issue：PM00 tracking #17；integration Issue #974；stacked PR target 必须是 `pm02/c05-f02-host-key-provider`。

明确允许但尚未完成的技术债及退出条件：无。PM02 #972/#973、provider final review 和后续 PM03/C05-F02 不属于本任务，不得宣称完成。

不在本任务处理：`internal/controller/app/migrations.go`；PM02 所有实现、测试、migration、docs；sshtransport/credentials；其他 PM；catalog/core/source/archive；Zcode；任何 production code。

文档整理：本文件是唯一 Worker current/evidence；不要创建其他文档。完全作废内容删除；无历史归档任务。

上下文规则：按 `docs/README.md` 唯一启动链读取 `docs/user/USER_REQUIREMENTS.md`、完整 `docs/core/DELIVERY.md` 与 `docs/core/GITHUB.md`，然后只读本任务文件和目标代码；普通 Worker 不读取 Zcode、PM route、其他 PM 或 archive。

文档冲突：无；如发现冲突，写明路径、事实和影响并只报 PM00，不自行猜测。

Zcode：Worker 不读取、管理、投递或等待；发现候选只向 PM00 返回短标记。

## Worker 启动与边界

- 正式 Role：唯一 PM00 Worker；模型 `gpt-5.6-luna`，reasoning `max`，独立可见/可恢复 Session。
- 启动后先 fresh 核验 task/session ID、模型/reasoning、当前用户/uid、`HOME`、`CODEX_HOME`、filesystem unrestricted、approval disabled、实际 `sudo -n` root、assigned cwd/worktree、branch/baseline 与 GitHub `wcyws` auth；任一不满足立即向 PM00 返回 blocker，不修改文件。
- exact baseline：`9b3bddc4a6a89a66bebeba41a60357af1c8ff211`；branch：`pm00/c05-f02-host-key-migration-integration`；禁止以 main 替代。
- 不进入、修改或清理 `/work/xui`、Supervisor、PM02/原 Worker 或其他 Role worktree。只在 assigned worktree 工作。
- Worker 不创建 Issue/PR、不更新 PM tracking、不合并、不删 branch/worktree；完成后提交一个最小代码+evidence commit，推送同一 branch，向 PM00 返回 exact head、changed paths、验证与遗留项。
- 冲突/审批链：Worker -> PM00；不要联系用户或 Supervisor，不请求用户审批。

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
