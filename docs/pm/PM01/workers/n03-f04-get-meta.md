# N03-F04 — GetMeta(key)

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
- 实现与验收：待 Worker。
