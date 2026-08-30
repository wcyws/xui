# Wave 2 下一切片复核：C00-F03 RunControllerMigrations（2026-08-09）

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer 输出摘要

- 检查范围：`main@d153286d` 后的 C00-F03、C01-F58、C04-F01/C04-F04、C01-F06，以及 PM08/PM05/PM06 对照候选；核对 canonical docs、active catalogs、原始合同与真实代码。
- 结论：唯一选择 PM00 `C00-F03 RunControllerMigrations(db)`；首个真实 non-empty credentials migration provider 已解除历史 blocker。
- PM/Wave 建议：只启动一条 PM00 / 一个 C00-F03 Worker 链；不并行其他 PM，完成并复核后再重新选择。
- 接口或路径决定：db-only app composition seam，ctx仅调用期 plumbing；`internal/controller/app` 显式聚合 PM02 `Definitions()`，不修改 provider/core或创建 entrypoint。
- Reference 动作：无；本裁决由 XUI 原始合同、catalog 与现有 SQLite代码完全决定，不需要 checkout或研究外部 Reference。
- 真实阻塞：无 C00-F03 启动 blocker；真实 `cmd/xpanel-controller`、Credential Get/ResolveAuth、Node endpoint/repository与 SSH链仍缺，禁止闭环声明。
- 下一步：Supervisor以本文冻结合同创建独立 PM00 Session；本 Reviewer提交文档 PR后退出，不启动 PM/Worker、不实现。

## 结论

从精确代码与 catalog 基线 `d153286d2627d1c4e1d072d8bb635c0e546bfbbe` 唯一启动 **PM00 `C00-F03 RunControllerMigrations(db)`**。PM00 创建一个 Worker，只实现这个既有 3-point Function：在 `internal/controller/app` 显式聚合当前唯一真实 Controller 领域 provider `migrations/controller/credentials.Definitions()`，再消费既有 `C01-F01` Migrator。

这是首次可证明的 non-empty Controller migration composition，不是空列表、SQL seed、全局 registry、领域 `init()` 自注册或第二套 migration runner。它仍是 catalog 冻结的 **db-only composition-root seam**：不打开/关闭 DB，不新增可配置 provider/config 参数（`context.Context` 仅为调用期 plumbing），不创建 Controller process entrypoint，不构造 Repository/SecretCodec/SSH，也不声称 Credential、Node onboarding 或 Controller 启动闭环。

`C00-F03` 已包含在 541 个 Function / 1598 points 中。完成本切片后 catalog 总量仍为 **541 / 1598 / 645**；只把一个既有 Function、3 个既有 points 从未完成变为完成，不新增 Function、points 或 active call edge。

## 现场基线与证据

- 环境：Linux `root`，隔离工作树 `/root/.codex/worktrees/stage-review-wave2-next-3/xui`，分支 `reviewer/wave2-next-slice-3`；`HEAD` 精确为 `d153286d2627d1c4e1d072d8bb635c0e546bfbbe`，目录可写，unrestricted / approval-never 已核验。`origin/main` 仅新增 Active Reviewer 状态，不改变本裁决代码/catalog基线。
- `internal/controller/app/database.go` 只有 `C00-F02 OpenControllerDB`；`cmd/xpanel-controller` 仍不存在。`C00-F03` 的真实 process caller、`C00-F01` config loading、`C00-F04` BuildController 与 `C00-F05` StartController 均未实现。
- `internal/controller/store/core/migrate.go` 已提供唯一 `Migration`、`MigrationReport` 与 `NewMigrator(db, definitions).Migrate(ctx)`；它显式复制并验证 definitions，创建唯一 `schema_migrations`，按 version 排序且每条 schema/metadata 同事务，重跑已应用同名版本为 no-op。
- PR #76 已提供首个真实 Controller 领域 provider：`migrations/controller/credentials.Definitions()` 每次返回 fresh non-empty slice，固定 version `2001` / `create_ssh_credentials`，只创建 `ssh_credentials`；无 `IF NOT EXISTS`、seed、registry、`init()`、DB lifecycle 或第二个 metadata table。
- C00-F03 active owner 是 PM00、implementation owner 是 Worker、3 points，唯一 direct callee 是 `C01-F01`，actor 是 process entrypoint/container lifecycle；冻结事件为 `APP_DB_MIGRATION_START/DONE`。active call edge `C00-F03 -> C01-F01` 已存在，故不改 catalog。
- fresh source audit 为 22/22；source planning 23 个 hash 全部 `OK`。active ownership 为 541 rows / 541 unique IDs / 1598 points / 0 missing PM；active calls 为 645 rows / 645 unique edges / 0 missing endpoint。fresh `go vet ./...` 与 `go test -count=1 ./...` 通过。

## 候选矩阵

| 候选 | 已有真实 provider | 当前缺口 / 价值 | 裁决 |
|---|---|---|---|
| PM00 `C00-F03 RunControllerMigrations(db)` | OpenControllerDB、C01-F01 Migrator、真实 non-empty credentials Definitions | 历史唯一 blocker 已解除；首次把领域 schema 接入 app composition。真实 entrypoint 仍缺，但不属于 db-only Function | **唯一选择** |
| PM02 `C01-F58 CredentialRepo.Get` | credentials table/entity、C01-F57 Create、caller-owned DB | 可直接解锁 C04-F04、C04-F02、C04-F08 的 read provider，价值高；但 app 尚未聚合现有 schema，先闭合 composition seam | 下一优先候选，不自动启动 |
| PM02 `C04-F01 CreateCredential` | SecretCodec.Encode、C01-F57 Create | 原始 input 没有 ID；当前无 ID generator contract，输出又要求 UI masked 字段而 C04-F05/SSHCredentialView 尚未落地。硬塞 UUID/mask 会吞并合同 | 暂缓 |
| PM02 `C04-F04 ResolveAuth` | SecretCodec.Decode、AuthMaterial type | direct callee C01-F58 未实现；原始 `SSHAuth`/signer output与后续冻结的 `AuthMaterial` handoff仍需按当前架构消歧。不得用 map、fake repository 或 SQL seed替代 | 阻塞于 C01-F58 |
| PM02 `C01-F06 NodeRepo.Create` | PM00 DB/migration/transaction core、credential row provider | Node entity、endpoint表达、nodes Definitions与 credential FK/delete策略均不存在；Controller连接也未启用/验证 SQLite FK enforcement，只做裸 row 会提前冻结错误 seam | 暂缓 |
| PM03 `C05-F01 Dial` | PM02 `AuthMaterial` 内存边界 | Node endpoint、ResolveAuth、connection ownership均缺；只能用手工输入证明 SSH library，不闭合产品路径 | 暂缓 |
| PM08 Slot / Bundle Apply | Node DB/migration core、N08-F01/F02、Bundle v1、production `node.id` | N03-F06缺 slots schema/双初态；N08-F03缺 staging container；F04缺 policy provider；F05/F06缺 Slot lifecycle；F07/F08缺 record/retention/IPC | 阻塞，不能机械续号 |
| PM05 builder / PM06 `C14-F01` | Neutral IR 基础、固定 Xray-core | C11-F04仍缺 C12-F09/F10与C13-F05..F11；孤立 transport factory没有完整 IR/compiler consumer，易形成第二模型 | 可研究但不选 |
| PM04 / PM17 repository leaf | Controller Store core | 可各自携带领域 migration，但不比先消费已存在 credentials Definitions 更直接；并行会制造多 composition input 与跨 PM 调度 | 不选，不跨 PM 并行 |

## 唯一 Function、owner 与冻结接口

- Function：`C00-F03 RunControllerMigrations(db)`，既有 3 points。
- PM/interface owner：**PM00**；implementation owner：**Worker**；active Worker unit：`C00-F03`。
- 落盘路径：`internal/controller/app`。PM00 app composition root是唯一 aggregator；credentials migration schema仍由 PM02拥有，PM00只消费其 public `Definitions()`。
- 冻结 Go seam保持 catalog 的 db-only composition依赖；与既有 C00-F02 一样，`context.Context`只是调用期取消/诊断 plumbing，不是可注入 migration provider，也不修改 catalog logical input：

```go
func RunControllerMigrations(ctx context.Context, db *sql.DB) (storecore.MigrationReport, error)
```

- implementation在调用 C01-F01 前构造 fresh local definitions slice，并显式追加 `credentialmigrations.Definitions()...`。当前必须恰好 non-empty且包含 `(2001, create_ssh_credentials)`；未来领域 provider只在这个 composition root显式追加。
- 不引入 `MigrationProvider` interface、variadic provider、global mutable slice、registry或动态发现。一个真实 provider不需要先造扩展框架。
- Function把 caller传入的原始 context（包括 nil）原样传给现有 Migrator；只允许为 nil-context日志临时使用 `context.Background()`，不得用它执行 migration或吞掉 process cancellation，也不把 context/definitions保存到全局状态。

## 错误、幂等与副作用

- 每次调用在迁移前发出 `APP_DB_MIGRATION_START`；成功后才发出 `APP_DB_MIGRATION_DONE`，并只记录安全的 applied count/current version。失败不得误发 DONE。nil context只可临时以 `context.Background()`供 logger使用，传给 Migrator的原始 ctx仍须为 nil，不能把 invalid调用偷偷变成可执行迁移。
- C00-F03不解析、降级、重包或替换 C01-F01错误，逐类保持当前真实分类：nil ctx/db为 `CodeMigrationInvalid` `DomainError`；pre-canceled ctx原样返回 `context.Canceled` / `DeadlineExceeded`；closed DB或 metadata读写失败为 `CodeMigrationMetadata` `DomainError`并保留 cause；已记录 version/name不一致为 `CodeMigrationConflict`；schema/begin/up/record/commit失败为 `*core.MigrationError`，其内包装 `CodeMigrationFailed`并保留 version/name与底层 cause。所有既有 `errors.Is/errors.As`链必须可见。
- 不新增未在原始合同冻结的 app failure code；事件仅用于 lifecycle可观测性，稳定错误分类继续由唯一 Migrator负责。
- 首次成功副作用仅为 Migrator创建 `schema_migrations`、应用 version 2001 `ssh_credentials`并写一条 metadata；不插入 credential row。相同 DB重跑返回 `len(Applied) == 0`、`CurrentVersion == 2001`，保留既有 nil/empty report语义且 schema/metadata不变。
- C00-F03不是 replay command、不是 schema repair。预建冲突 table、同 version异名 metadata或 provider SQL失败必须失败并保留现状，不以 `IF NOT EXISTS` 或 seed掩盖漂移。
- DB由 caller拥有；无论成功或失败都不得 open、Health、close、重连或改 busy-timeout/WAL。不得构造 transaction runner、Repository或任何业务服务。

## 允许与禁止路径

允许产品路径：

- `internal/controller/app/**`，只用于 C00-F03及其 focused/integration tests；
- PM00 Worker note与 `docs/pm/PM00/README.md` 状态，由后续 PM/Worker维护。

禁止：

- `cmd/xpanel-controller/**`、C00-F01/F02/F04..F08、HTTP/router/task runtime；
- `internal/controller/store/core/**`、`migrations/controller/core/**`、`go.mod/go.sum`；
- 修改 `migrations/controller/credentials/**`、credentials Repository/entity/codec，或新增其他领域 migration；
- Node/Client/Draft/SSH/Xray/Slot/Bundle路径；
- 空 definitions、SQL seed、fake provider、global registry、`init()` registration、第二套 schema metadata/runner/DB lifecycle、动态 plugin/DI框架。

## Acceptance

1. TDD RED证明 `app.RunControllerMigrations` 不存在；GREEN只在 app层显式消费真实 `credentialmigrations.Definitions()`与既有 `core.NewMigrator`。
2. 使用真实 `OpenControllerDB` 打开临时 Controller SQLite，再调用 C00-F03；首次 report精确包含一条 `(2001, create_ssh_credentials)`、`CurrentVersion == 2001`，DB中只新增 `schema_migrations`与`ssh_credentials`且 credentials row count为0。
3. 由 external `app_test` package充当 synthetic caller boundary，执行 `OpenControllerDB -> RunControllerMigrations -> C01-F01 -> credentials Definitions`；关闭并重开 DB 后再次调用，report满足 `len(Applied) == 0`、`CurrentVersion == 2001`，不额外规范化 nil/empty，metadata精确一行、schema不变。这满足当前 public app seam的 caller-boundary integration，但不是 catalog actor所指的真实 process entrypoint完成证据；production caller仍是明确 remaining gate。
4. exact error acceptance：nil context/DB分别为 `CodeMigrationInvalid`；pre-canceled context原样可 `errors.Is(context.Canceled)`且零写；closed DB为 `CodeMigrationMetadata`并保留 driver cause；version 2001已记录异名为 `CodeMigrationConflict`；预建冲突 `ssh_credentials` 为 `*core.MigrationError` wrapping `CodeMigrationFailed`与 schema cause。schema冲突失败可以留下唯一 runner拥有的空 `schema_migrations` table，但不得写 version 2001 metadata，不 seed/repair/删除旧对象。
5. 以可捕获 logger验证每次调用 START恰好一次；DONE只在成功时恰好一次，且 diagnostics不含 SQL、ciphertext、credential字段或DB内容。
6. 定向依赖审计证明 `app` 显式 import credentials migration provider；领域 provider不反向 import app，不出现 registry、`init()`或第二个 migration runner。产品 diff只在允许路径。
7. focused tests fresh `-count=100`、focused race、`gofmt -l`、`git diff --check`、source audit 22/22、23 hashes、ownership 541/1598、edges 645/endpoints、`go vet ./...`、`go test -count=1 ./...` 全部通过。
8. PM/PR交接明确只完成 C00-F03 composition。Controller entrypoint/config/build/start、C01-F58/C04-F04、C04-F01、Node endpoint/repository、SSH与用户可见 REST均仍未完成；不得把 provider存在或 table可创建误报为产品闭环。

## 后续 gate

C00-F03 合入后不自动启动 C01-F58。新的 Stage Reviewer应基于真实 main重新比较：

1. PM02 `C01-F58 CredentialRepo.Get` 是否以最小只读 seam直接解锁 C04-F04/C04-F08；随后 ResolveAuth须显式沿用当前 `AuthMaterial` handoff或另做合同裁决，不能静默恢复跨 PM signer ownership；
2. C04-F01 的 ID generator、masked output/view合同是否已有 provider，不能把内部 ciphertext entity直接返回 UI；
3. C01-F06 NodeRepo.Create 的 endpoint、credential FK与Node Definitions是否已能独立冻结；
4. PM00真实 process entrypoint或 PM05/PM06/PM08 provider图是否出现更高价值的单 Function。

本 Reviewer停止于合同和裁决，不启动 PM/Worker、不实现、不合并。

## Stage findings

- 产品/ownership blocker：**0**；C00-F03可按上述边界启动。
- Important 文档漂移：PM02 README仍把已由 PR #76 合并的 C01-F57写成 OPEN/Ready；本 Reviewer仅做最小完成状态纠正。
- Remaining gate：真实 `cmd/xpanel-controller` process entrypoint不存在；这不阻塞 db-only C00-F03，但阻止任何 Controller startup或用户可用闭环声明。
