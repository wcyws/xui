# Wave 2 下一切片复核：N03-F05（2026-08-08）

## 结论

从 `main` `95db5298f1b5d26a83bf3920f9408f284d5ef8d2` 唯一启动 PM01 `N03-F05 SetMeta(key, value)`，2 points。只实现一个 Function，不合并 `N03-F03`、`N00-F01` 修复、任何 N03 Slot Repository 或相邻 N08 Function。

该切片复用已合入的 `OpenStateDB`、`MigrateStateDB`、`node_meta` schema 与 `MetaRepository.GetMeta`，补齐最小通用写入 provider。它本身**不等于**生产生命周期已经写入 `node.id`；完成后仍须重新验收既有 `N00-F01 InitNode(config)` 的原始契约欠账，才能使已合入的 `N08-F02` 获得生产 happy path。

## `node.id` 生产责任裁决

- `N08-F02` 只消费固定 vocabulary `node.id`，不得承担 seed 或身份生成。
- `N03-F05` 是 generic key/value persistence provider，不决定 Node ID、不生成 ID，也不把 `node.id` 特判进 repository。
- 生产语义属于既有 PM01 `N00-F01 InitNode(config)`：原始 contract 的输入包含 `node_id`，责任包含创建 `state.db` 与默认 meta。当前实现的 `InitNodeConfig` 无 Node ID，并且实际编排只有 detect → dirs → agent → units，未 open/migrate/write state DB；这是已计完成 Function 的真实契约欠账。
- PM03 `C07-F06 InitializeNodeState(plan)` 是未来 Controller Bootstrap 把权威 Node ID 送给远端 `xnode init --json` 的既有 lifecycle trigger；它目前被 `C05-F05`/SSH 链和远端 CLI seam 阻塞。
- 因此应先补生产写入链再继续 N08，但本轮仍严格只做其最小前置 `N03-F05`。`N03-F05` 合入后，下一次裁决应优先核验 `N00-F01` contract completion；不得声称本切片已经解除 `N08-F02` 的生产 blocker，也不得发明新的产品 Function ID。

## 冻结接口与行为

- 包：`internal/node/state/core`。
- 复用现有 `MetaRepository` 与 `NewMetaRepository(db)`；精确 operation：

  ```go
  func (r *MetaRepository) SetMeta(key, value string) error
  ```

- key 与 `GetMeta` 一致：拒绝空或纯空白 key，但合法 key 按调用者原始字节精确使用，不 trim、normalize 或改名。
- value 原样持久化；空字符串是合法 value。错误与日志不得包含 value。
- 使用一条 SQLite UPSERT 原子完成 insert/update；冲突更新 `value` 和 `updated_at`。同 key/同 value 重放成功且最终值不变。
- repository 只使用 caller-owned DB；不 open、migrate、close DB，不启动额外 transaction，不 retry，不创建 schema。
- nil receiver、nil DB、blank key、closed DB、missing schema/SQL failure 必须稳定失败；底层 DB cause 保持 `errors.Is`/`errors.As` 链。
- debug event 固定为 `NODE_META_SET`，operation 固定为 `core.MetaRepository.SetMeta`。沿用现有 `node.meta_invalid`、`node.meta_unavailable` 分类；写 SQL 失败使用 `node.meta_set_failed`。
- 不 hardcode、seed 或验证 `node.id`；生产者未来向该 generic seam 传入已冻结的 exact key `node.id`。

## 路径边界

实现 Worker 允许：

- `internal/node/state/core/meta.go`、`internal/node/state/core/meta_test.go`；如为清晰拆文件，可用同目录 `meta_set.go` / `meta_set_test.go`；
- 一个 PM01 Worker handoff 文档与 `docs/pm/PM01/README.md` 状态更新。

禁止：

- `internal/node/install/**`、`cmd/xnode/**`、`internal/node/deploy/**`；
- `internal/node/state/slots/**`、任何 Controller/IPC/Xray/policy/certificate 路径；
- `migrations/**`、`docs/catalog/**`、`go.mod`、`go.sum`；
- `N00-F01`、`N03-F03`、N03-F06..F09、任何 N08 Function 或生产 seed。

## 依赖与 Reference

- 已满足：`N03-F01 OpenStateDB`、`N03-F02 MigrateStateDB`、v1 `node_meta`、`N03-F04 GetMeta`。
- 无新 Go dependency；标准 `database/sql` 与现有 SQLite driver 足够。
- 本切片是现有本地 SQLite schema 上的窄 UPSERT，不需要外部 Reference，也不修改 `reference_manifest.yaml`。

## TDD 与完成证据

1. RED 先覆盖 insert → `GetMeta`、update → `GetMeta`、同值重放、空 value、exact key/value 与重开 DB 持久化。
2. 覆盖 blank key、nil receiver、nil DB、closed DB、未 migration DB；错误 code/event/op 稳定，底层 cause 可经 `errors.Is`/`errors.As` 到达，错误文本不含 value。
3. 验证一条 UPSERT 的原子结果与 `updated_at` 写入语义；失败不得留下新行或破坏旧值。
4. 最小调用方集成使用公开 seam：`OpenStateDB -> MigrateStateDB -> NewMetaRepository -> SetMeta -> GetMeta -> close/reopen -> GetMeta`。测试不得替代生产 `N00-F01` producer。
5. fresh `gofmt`、`git diff --check`、focused `-count=100`、focused race、`go vet ./...`、`go test -count=1 ./...`、允许/禁止路径审计全部通过。
6. PR 必须明确写出：`N03-F05` 已完成；`node.id` production writer 仍未完成；不得用测试 SQL seed 或 repository happy path宣称 N08 生产链可用。

## 已知 blocker 与技术债

- `N00-F01` 当前实现与原始 contract 在 Node ID/state DB/default meta 上不闭合；它是 `node.id` 生产 blocker，不能由 `N03-F05` 的完成状态掩盖。
- `C07-F06` 仍等待 PM03 SSH RunStream 与远端 `xnode init --json` seam。
- active call edges 目前只记录 `N09-F05 -> N03-F05`，未记录原始 `N00-F01` 对 state/meta 的生产依赖；本 Reviewer 不在实现前猜改 catalog。待 `N00-F01` contract completion 冻结时，由 Reviewer/PM 对真实调用边作最小同步。
- PM01 README 的 PR #62 状态文字已落后于 `main`，但不影响本次 Function 选择；本 Reviewer 不制造无关状态 churn，后续 PM01 接手时按真实 main 修正自己的领域状态。
