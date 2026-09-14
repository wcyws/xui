# 技术合同：N03-F05（2026-08-08）

## `node.id` 生产责任裁决

- `N08-F02` 只消费固定 vocabulary `node.id`，不得承担 seed 或身份生成。
- `N03-F05` 是 generic key/value persistence provider，不决定 Node ID、不生成 ID，也不把 `node.id` 特判进 repository。
- `N00-F01 InitNode(config)` 负责创建 `state.db` 与默认 `node.id`；Controller Bootstrap 的 `C07-F06 InitializeNodeState(plan)` 向远端 `xnode init --json` 传入权威 Node ID。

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
- 不 hardcode、seed 或验证 `node.id`；生产者向该 generic seam 传入 exact key `node.id`。

## 依赖与 Reference

- 已满足：`N03-F01 OpenStateDB`、`N03-F02 MigrateStateDB`、v1 `node_meta`、`N03-F04 GetMeta`。
- 无新 Go dependency；标准 `database/sql` 与现有 SQLite driver 足够。
- SetMeta 是现有本地 SQLite schema 上的窄 UPSERT。

## 验证行为

1. 覆盖 insert → `GetMeta`、update → `GetMeta`、同值重放、空 value、exact key/value 与重开 DB 持久化。
2. 覆盖 blank key、nil receiver、nil DB、closed DB、未 migration DB；错误 code/event/op 稳定，底层 cause 可经 `errors.Is`/`errors.As` 到达，错误文本不含 value。
3. 验证一条 UPSERT 的原子结果与 `updated_at` 写入语义；失败不得留下新行或破坏旧值。
4. 最小调用方集成使用公开 seam：`OpenStateDB -> MigrateStateDB -> NewMetaRepository -> SetMeta -> GetMeta -> close/reopen -> GetMeta`。测试不得替代生产 `N00-F01` producer。
