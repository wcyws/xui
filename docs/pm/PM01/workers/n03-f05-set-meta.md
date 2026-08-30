# N03-F05 — SetMeta(key, value)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## 任务

- Role：PM01 Worker
- Function：N03-F05 `SetMeta(key, value)`（2 points）
- Worker issue：[#66](https://github.com/wcyws/xui/issues/66)
- PM tracking：[#21](https://github.com/wcyws/xui/issues/21)
- Ready PR：[#67](https://github.com/wcyws/xui/pull/67)（非 Draft，未合并）
- 分支：`pm01/n03-f05-set-meta-66`
- 基线：`9c6c631c0643a38512224de980112a23f203c79c`
- 固定代码 head（PM review correction）：`ca6ab85`

## 冻结契约

实现精确接口：

```go
func (r *MetaRepository) SetMeta(key, value string) error
```

复用 caller-owned `*sql.DB` 与现有 `MetaRepository`/`NewMetaRepository`。合法 key 按原始字节精确保存和查找；空或纯空白 key 失败；value 原样保存，空 value 合法。写入使用一条 SQLite `INSERT ... ON CONFLICT(key) DO UPDATE`，冲突时同时更新 `value` 与 `updated_at`，不 open、migrate、close、retry 或创建 schema。

SetMeta 的诊断 identity 固定为 `NODE_META_SET` / `core.MetaRepository.SetMeta`；输入错误沿用 `node.meta_invalid`，无 DB 沿用 `node.meta_unavailable`，SQL 写失败为 `node.meta_set_failed`。错误保留 SQL cause，错误和 debug event 不带 value。

## 已实现

- `internal/node/state/core/meta.go`：增加 `SetMeta`、固定错误 helper 和单条 UPSERT。
- `internal/node/state/core/meta_test.go`：覆盖 insert/update、exact key/value、空 value、同值重放、重开持久化、nil/blank/closed/unmigrated 输入、错误 code/event/op、cause、脱敏，以及 rejected update 保留旧行和 rejected insert 不留下新行的失败原子性。
- 测试使用公开生命周期 `OpenStateDB -> MigrateStateDB -> NewMetaRepository -> SetMeta -> GetMeta`；未把测试 seed 变成 production writer。

## TDD commits

1. `e07a307` — `test(state): specify meta repository SetMeta`（RED）
2. `9304d48` — `feat(state): add writable meta repository`（GREEN）
3. `ca6ab85` — `test(state): cover rejected meta insert atomicity`（PM review correction）

## Fresh 验证（最终代码 head `ca6ab85`，最终分支 head 由 PR #67 记录）

- `go test -count=100 ./internal/node/state/core`：通过（100 次，5.901s）。
- `go test -race -count=1 ./internal/node/state/core`：通过。
- `gofmt -l internal/node/state/core`：无输出。
- `git diff --check origin/main...HEAD`：通过。
- 允许路径审计：实现阶段仅 `internal/node/state/core/meta.go`、`internal/node/state/core/meta_test.go`；禁止路径无输出。
- `go vet ./...`：通过。
- `go test -count=1 ./...`：通过；Go packages 全部通过，migration 无测试包正常报告 `[no test files]`。

## 交接边界与遗留项

- N03-F05 已完成实现和 PM findings correction；formal Worker 已在 handoff 后停止，PR #67 留给 PM/Supervisor 复核，本 Worker 不 merge。
- `node.id` production writer 仍未完成：本切片不 seed、hardcode 或 validate `node.id`，也不修复 N00-F01。
- N03-F03、Slot/N08、Controller、IPC、Xray、policy、certificate、migrations、catalog、`go.mod`/`go.sum` 均未启动且不属于本切片。
- PR #67 是本任务唯一的 Ready、非 Draft PR，关联 #66 与 #21；任何 review finding 继续在同一分支/PR 修复。
