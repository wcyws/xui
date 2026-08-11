任务：C01-F15 — `ClientRepo.List(ctx, filter)`（stacked on C01-F14，PM04 repository 收尾）
Worker：Zcode subagent（GLM）／PM：Zcode（PM04）
代码分支：`zcode/pm04-c01-f15-client-repo-list`（基于 `zcode/pm04-c01-f14-client-repo-delete`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

在 store/clients 包追加 `List`（查询全部 client）。镜像 `C01-F10 NodeRepo.List`（`internal/controller/store/nodes/list.go`）。**纯追加，不改 Create/Get/Update/Delete。** 这是 PM04 repository 层最后一片。

## Contract

- 输入 `ClientFilter` → 输出 `[]GlobalClient`；职责：查询客户端。
- 错误/事件：`CLIENT_REPO_LIST` / `clients.repo_list_failed`。
- 验证：SQLite 临时库测试；空集合、重开库后读取一致、事务(read-only)、确定性排序。
- callee none；caller C09-F12（不实现）。

## List 语义（PM freeze）

- `SELECT id, vless_id, name, created_at, updated_at FROM global_clients`（`ClientFilter` 当前无字段，**不**把 filter 翻译成 WHERE；预留空 struct，未来字段待 filter contract 冻结）。
- **纯读**：`r.db.QueryContext`，不走 WithTx（对齐 nodes list）。
- 空集合返回 `make([]client.Client, 0)`（**非 nil 空切片**，对齐 nodes list 与 PM05 IR 约定）。
- 时间戳 RFC3339Nano→UTC。
- 排序：按 `created_at` 升序、同则按 `id` 升序（保证确定性；对齐 nodes list 的确定性排序做法——若 nodes list 用其他确定性排序则镜像其字段顺序）。
- 校验：ctx==nil/Err；r/db nil→unavailable（filter 无字段故无 entity 校验）。
- 诊断 op/event/phase/client_id（opaque，list 场景 phase 用 query/scan/rows 等）；helper 用 `*ListError` 后缀。

## 实现要点

- `internal/controller/clients/types.go` 追加：
  ```go
  // ClientFilter 是 PM04 client 列表过滤 seam；当前无字段，待 filter contract 冻结。
  type ClientFilter struct{}
  ```
- `internal/controller/store/clients/repository.go` 追加：
  - 常量 `EventClientRepoList`/`CodeClientRepoListFailed`/`operationList`、`selectClientListSQL`。
  - `func (r *Repository) List(ctx context.Context, filter client.ClientFilter) ([]client.Client, error)`：参照 nodes/list.go 的 QueryContext + make([]…,0) + 逐行 scan + 解析时间戳 + 确定性排序结构。
- `repository_test.go` 追加 List 测试：空库→`[]Client{}` 非 nil len 0；Create 多个→List 返回一致且确定性排序；重开库后一致；nil ctx→invalid；nil db→unavailable。

## 边界

- 只追加 `clients/types.go`（ClientFilter）+ `store/clients/repository.go`（List 段）+ `repository_test.go`（List 测试）。**不改** Create/Get/Update/Delete/migration。
- stacked：PR base 为 `zcode/pm04-c01-f14-client-repo-delete`（合并顺序 #195→#199→#203→#205→本 PR）。
- 不实现 filter 字段语义；不注册 composition；不 commit/push 由 PM 处理。

## 完成意义

本切片后 PM04 repository 层（Create/Get/Update/Delete/List）全部交付（5 片 stacked chain），等 Codex 按链顺序审核合并。
