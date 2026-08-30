# N03-F04 — GetMeta(key)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## 任务

实现 N03-F04 `GetMeta(key)`（2 points），建立 Node core state 的只读 Meta Repository seam。GitHub Worker issue #59，Tracks PM01 #21。

## 冻结契约

- 包：`internal/node/state/core`。
- 精确 API：`NewMetaRepository(db *sql.DB)` 与 `(*MetaRepository).GetMeta(key string) (string, error)`。
- repository 绑定调用方传入的 `*sql.DB`；F01 `OpenStateDB` 与 F02 `MigrateStateDB` 仍是唯一 open/migration seam。
- `GetMeta` 对非空 key 做 exact match，从 `node_meta` 读取一次，并把数据库值逐字节返回为 Go `string`。
- 严格只读：不得 insert/upsert/default seed，不得更新 value 或 `updated_at`，不得创建表或运行 migration。
- nil receiver、nil DB、空 key 或纯空白 key 必须安全返回结构化错误，不得 panic。
- missing key 使用共享 `internal/contracts/errors.DomainError`，并保持 `errors.Is(err, derrors.ErrNotFound)` 可区分；`errors.As` 可取得结构化错误。
- SQL 失败（包括 closed DB）保留底层 cause，供 `errors.Is` / `errors.As` 穿透。
- 诊断 identity：`NODE_META_GET`。错误只带必要的 op/key context，不得包含 value 或 secret。

本契约不扩张 context/signature，不添加 `SetMeta`、transaction API、retry/cache/global singleton，也不隐藏 DB open/close。

## TDD 与验收 seam

唯一生产 seam 是上述 public repository API；集成 seam 为已存在的 `OpenStateDB` / `MigrateStateDB` 加显式 SQL seed，再经 repository 读取。按小步 RED → GREEN：

1. exact hit，包含可证明逐字节保持的 value；missing key 的 `errors.Is` / `errors.As` 稳定分类。
2. nil receiver、nil DB、空和纯空白 key 的安全结构化失败。
3. closed DB 保留底层 cause，且错误文本/context 不泄漏已存 value。
4. 严格只读：调用前后 row/value/`updated_at` 不变，不创建表。
5. integration：`OpenStateDB -> MigrateStateDB -> SQL seed -> repo -> GetMeta`；关闭并重开后仍读到同一 value。

测试通过 API 观察行为；只读证明允许在测试中以独立 SQL snapshot 比较数据库状态。必须先提交 RED，再提交最小 GREEN，最后提交 handoff 文档证据。

## 允许路径

- `internal/node/state/core/**` production/tests
- 本文件
- `docs/pm/PM01/README.md`（由 PM 维护）

## 禁止路径与范围

- `migrations/node/core/**`
- Controller、PM08/PM12、`internal/contracts/**`、`cmd/**`、`go.mod`、`go.sum`
- router/IPC/Agent lifecycle、N03-F03/F05
- 任何领域 schema/repository/global registry
- SetMeta、transaction API、默认 seed、retry/cache、隐藏 open/close

若实现要求新 call/signature、shared schema、API route、DB owner 或错误/event code，停止并交回 PM；不得自行扩张。

## Worker 交付约束

Worker 使用独立正式 task，`gpt-5.6-luna` / max，project worktree 完全访问，不得创建 subagent。只 commit，不 push、不建 PR、不关闭 issue。做小步 RED/GREEN/handoff commits；最终报告 fixed HEAD、commit 列表、验证、允许/禁止路径审计，并保持 detached、clean，供 PM cherry-pick。

## Kickoff 状态

- PM baseline：`b4b7b728221aca7ca514b4ab53b15c6cd0d55548`（包含 PR #58 merge `a22a47d`）。
- Worker issue：#59。
- PM tracking：#21。
- 实现：Worker 与 PM 验收均已完成；Ready PR #60 已开放，等待 review/merge。

## Worker handoff

日期：2026-08-08

### 已实现

- 分支：`codex/pm01-n03-f04-issue-59`，起点精确为 PM kickoff `4f45d20bdb2a508fd84109e645c7609806294c10`。
- `NewMetaRepository(db *sql.DB) *MetaRepository` 只绑定调用方 DB；不打开、迁移、关闭或写入数据库。
- `(*MetaRepository).GetMeta(key string) (string, error)` 对非空/非纯空白 key 保持原始 key 做一次参数化 exact `SELECT`，将值逐字节返回；不 trim 合法 key。
- nil receiver、nil DB、空/纯空白 key 返回结构化 `DomainError`，不会 panic。
- missing key 返回共享 `derrors.ErrNotFound` 可 `errors.Is` 的 `DomainError`；SQL/closed DB 错误包住底层 cause，可继续 `errors.Is`/`errors.As`。
- 所有诊断错误携带 `NODE_META_GET`、`core.MetaRepository.GetMeta` 和 key context；不携带 value/secret。成功 debug event 同样只记录 op/key。
- 测试验证 exact hit、二进制字节保持、missing 分类、无效输入、closed cause/脱敏、调用前后 row/value/`updated_at` 不变、fresh DB 不建表，以及 Open/Migrate/SQL seed/close/reopen 持久化。

### Commits

1. `23fa7e2be702beb7bd874aebfa54084484122fdf` — `test(state): specify meta repository lookup`（RED tests）
2. `309e95d98cc07ba2d4d4828ae4943f1490dbbdc2` — `feat(state): add read-only meta repository`（最小 GREEN implementation）
3. `ae7f8ec1ad904d130c598fac9a4e2b34bfcf51c9` — `docs(pm01): hand off N03-F04 meta repository`（final handoff）。

### Fresh verification

- `go test -count=100 ./internal/node/state/core`：通过。
- `go test -race -count=1 ./internal/node/state/core`：通过。
- `gofmt -l internal/node/state/core`：无输出；`git diff --check`：通过。
- `go vet ./...`：通过。
- `go test -count=1 ./...`：通过。
- 从 kickoff 到实现提交的允许/禁止路径审计：仅 `internal/node/state/core/meta.go`、`internal/node/state/core/meta_test.go`；本 handoff 只新增本文件；无 migrations、shared contracts、Controller、cmd、PM README、go.mod/sum 或其他禁区改动。

### 交接边界

- F01 `OpenStateDB` 与 F02 `MigrateStateDB` 仍是唯一 open/migration seam；调用方负责生命周期与 schema 前置。
- 本切片未添加 `SetMeta`、`WithStateTx`、context 参数、retry/cache/global singleton、默认 seed、迁移或领域 schema。
- Worker 只 commit，不 push、建 PR 或关闭 issue；完成最终 clean 检查后 detach，PM 可 cherry-pick 上述三个 commit。

## PM acceptance

日期：2026-08-08

- Worker fixed commits `23fa7e2` / `309e95d` / `ae7f8ec` 已按序 cherry-pick 为 PM commits `5449efb` / `3c9a57d` / `2a56862`。
- 固定 PM review head `2a56862`：先 Standards、后 Spec 顺序审查，均为 0 findings，无返修。
- PM fresh `go test -count=100 ./internal/node/state/core`：通过。
- PM fresh `go test -race -count=1 ./internal/node/state/core`：通过。
- PM fresh `gofmt -l internal/node/state/core` 无输出；`git diff --check origin/main...HEAD`：通过。
- PM fresh `go vet ./...` 与 `go test -count=1 ./...`：通过。
- 允许路径审计仅有 `internal/node/state/core/meta.go`、`meta_test.go`、本 Worker 文档与 PM01 README；禁止路径为零；production `meta.go` 不含写 SQL、migration、open 或 close。
- 结论：N03-F04 契约已满足；F01/F02 仍是唯一 open/migration seam；N03-F03/F05 与其他 Function 未启动。
- 发布：Ready、非 Draft PR #60；`Closes #59` / `Tracks #21`；PM 未 merge。
