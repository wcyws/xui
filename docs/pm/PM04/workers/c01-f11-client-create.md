# Worker current — C01-F11 ClientRepo.Create

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## 任务与边界

- Role：PM04 唯一 Worker；Function：C01-F11 `ClientRepo.Create(ctx, client)`。
- 目标：实现 PM04-owned 最小 `GlobalClient` typed model、Controller SQLite migration definition、真实
  repository Create provider，并把 definition 最小接入现有 production Controller migration composition。
  本能力是内部基础 provider，尚不宣称用户可达。
- Function Issue：[GitHub #831](https://github.com/wcyws/xui/issues/831)；PM tracking：
  [GitHub #830](https://github.com/wcyws/xui/issues/830)。Worker 启动后在本文件记录 exact Session/branch/PR。

## 输入、输出与数据流

- 输入/输出：调用方显式提供并接收同一 `clients.GlobalClient`。最小字段为 stable `client_id`、display
  name/email、VLESS UUID、HY2 auth、独立 `xray_user_stat_identity`。
- repository 必须保存调用方原值，不生成、推导或改写 credential/stat identity。stable `client_id`、display
  字段、协议凭据与 Xray stat identity 始终分离。
- 生产链：`app.RunControllerMigrations → clients.Definitions → PM00 Migrator → caller-owned DB`；创建链：
  后续 C09-F01 → `store/clients.Repository.Create → PM00 TxRunner → SQLite clients row`。
- 成功时返回值与持久化行一致；失败不产生部分状态。直接 consumer 只有 C09-F01；本 Worker 不实现它。

## 允许路径

- `internal/controller/clients/**`
- `internal/controller/store/clients/**`
- `migrations/controller/clients/**`
- `docs/pm/PM04/workers/c01-f11-client-create.md`
- 仅为让 production composition 消费新 definition 所不可缺的最小
  `internal/controller/app/migrations.go` 与 `internal/controller/app/migrations_test.go` 修改。不得重构 PM00
  migration runner、DB lifecycle 或共享 schema abstraction。

## 实现与错误合同

- 延续相邻 Controller repository 风格，使用 caller-owned `*sql.DB` 与 injected PM00 transaction runner；
  不自行 open/migrate/health-check/close database。
- SQLite schema 对 stable client ID、VLESS UUID、HY2 auth、Xray stat identity 使用与 frozen contract 相符的
  唯一约束；display name/email 不得成为 traffic/stat key。Create 必须返回结构化 invalid/conflict/
  persistence error，并保留底层 cause 与 C01-F11/`CLIENT_REPO_CREATE` 可诊断上下文。
- 不增加 fallback、retry、理论性输入防御、多层异常捕获或额外配置/抽象。不得删除业务、fallback、兼容或
  降级代码；若发现必须删除，立即停止并按 Worker → PM → Supervisor 上报作用、原因和影响，等待用户确认。

## 不在本任务处理

Binding functions、C09 service/HTTP、C09-F08、C23-F09、Traffic Policy、compiler/maps、N05-F01、UI、其他
CRUD、credential/stat identity 生成、共享 migration runner 重构、fallback/retry 或相邻 PM 代码。
C09-F08/N05-F01 本轮继续 blocked；后续链为 C01-F16 → C01-F18 → C09-F08 → C23-F09。

## 验证与 Ready handoff

- focused tests 证明真实 SQLite migration + Create、调用方 stable ID 与各 identity 字段原样保存、唯一冲突
  结构化错误、失败无额外行、close/reopen 后持久化。
- 运行本 diff 的 affected tests、build、vet、race，并记录 exact command/result；使用 `git diff --check` 和
  strict allowlist 核对路径。
- Ready handoff 前提交全部 diff，更新本文件：exact Worker Session ID、模型/reasoning、权限、cwd/worktree、
  baseline、branch、PR、committed head、修改路径、验证、已知限制和技术债。文档按相关性去重；若发现需要
  跨 PM04 ownership 的 archive/index 修改，只给 PM 精确交接，不越权修改。

## 启动与冲突规则

- 从 `docs/README.md` 唯一启动链完整读取：`USER_REQUIREMENTS` → `USER_DIALOGUE` 索引 → archive 索引 →
  Worker route/current；按本任务只展开 PM00 SQLite/migration seam、PM05 stable identity 和相邻 repository
  代码事实，不读取旧 Role 未提交 diff。
- 只在 Codex 创建流程实际分配的 cwd/worktree 工作；不得 `cd` 或切换 `/work/xui`、Supervisor、PM 或其他
  Role worktree。只使用当前 root 用户的 `HOME=/root`、Codex HOME、配置、GitHub 认证和 token，不跨用户
  fallback。Worker 不列举、读取、恢复、管理或等待 Zcode，候选只报 PM。
- current 文档、代码、catalog 或 GitHub 如有会改变业务合同/ownership 的冲突，停止受影响实现并按
  Worker → PM → Supervisor 报告精确路径、事实与影响；不自行补造关键行为。

## Lifecycle

- 状态：Accepted and merged；Worker 已归档，clean worktree 已回收。
- Worker Session：`01a04b46-0937-7f72-a608-8fb15b5aef7e`；模型/reasoning：`gpt-5.6-luna/max`。
- 环境：Linux user `root` / uid 0，`HOME=/root`，`CODEX_HOME=/root/.codex`，完全访问、filesystem
  unrestricted、sandbox disabled、approval `never`；assigned cwd/worktree：
  `/root/.codex/worktrees/4615/xui`。
- Fresh baseline：`origin/main@c2ce7020fcd49c249bf3c6b32e0ff912048e807a`；唯一实现 branch：
  `codex/pm04-c01-f11-client-create-831`；产品 PR：[#834](https://github.com/wcyws/xui/pull/834)
  已合并，远端 branch 已删除。PM accepted/final head：
  `b2458279cbefd63a3fb593d6e15a34fe80e35e94`；implementation：
  `bfb1cd3bd40986678022efc6cd869a50851eecbc`；merge/current：
  `568e9b576276f02c558a0064e61d635af3ec449d`。
- Recovery evidence：original turn 因 usage limit 失败，后续 recovery turn 可见性异常；committed remote head
  与 PR #834 证明 handoff 已完成，因此 PM 未创建 replacement Worker。PM04 lifecycle docs 继续使用已存在的
  branch/PR #833 收口，不创建第二个 Issue、tracking、branch 或 PR。
- 已实现：`clients.GlobalClient` typed model；`clients` migration version `2003/create_clients`，对
  `id`、`vless_uuid`、`hy2_auth`、`xray_user_stat_identity` 设置唯一约束；
  `store/clients.Repository.Create` 使用 caller-owned DB 与注入 TxRunner，原样保存六个调用方字段，
  repository-owned UTC timestamps，返回结构化 invalid/conflict/persistence errors，并保留底层 cause、
  phase、`CLIENT_REPO_CREATE` 与 opaque `client_id` context；app migration composition 追加该 definition。
- 修改路径：`internal/controller/clients/types.go`、`internal/controller/store/clients/repository.go`、
  `internal/controller/store/clients/repository_test.go`、`migrations/controller/clients/migrations.go`、
  `migrations/controller/clients/migrations_test.go`、`internal/controller/app/migrations.go`、
  `internal/controller/app/migrations_test.go` 及本文件。
- 验证：`go test -count=100 ./migrations/controller/clients ./internal/controller/store/clients` PASS；
  `go test -count=100 ./internal/controller/app -run '^TestRunControllerMigrations_'` PASS；三包 focused
  race PASS；`go build ./...` PASS；`go vet ./...` PASS；`git diff --check` 与 strict allowlist PASS。
  测试覆盖真实 `RunControllerMigrations → Repository.Create → close/reopen → SQL readback`、显式 ID/credential/
  stat identity 原值、四种唯一冲突、失败无额外行、invalid 与 persistence cause。
- PM fixed-head 复验：三包 focused tests、三包 race、`go build ./...`、`go vet ./...`、`git diff --check`
  全部 PASS；strict allowlist 与上述闭环现场审阅通过。
- Full-suite 限制：`go test -count=1 ./...` 除未改动的
  `internal/node/ipc/common/TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe` 外通过；该
  root 环境 permission probe 实际返回 nil（既有测试失败，路径不在本 diff）。
- 范围/债务：未删除业务、fallback、兼容或降级代码；未实现 C09-F01、C01-F16/C01-F18、C09-F08、C23-F09、
  N05-F01 或其他 CRUD；未引入新增技术债。产品实现提交：`bfb1cd3bd40986678022efc6cd869a50851eecbc`；本
  Ready handoff docs commit 在该实现提交之后，仅更新本文件并保留同一产品 PR。
