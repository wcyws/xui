任务：C01-F11 — `ClientRepo.Create(ctx, client)`
Worker：Zcode subagent（GLM）
PM：Zcode（PM04）
分支：`zcode/pm04-c01-f11-client-repo-create`（代码）；本任务文件在 `zcode/docs-mirror`。

## 目标

实现 PM04 客户端持久化的第一个切片：全局 Client 的 repository `Create`。这是 PM04 未开垦区的起步，模式与已合入 main 的 `C01-F57 CredentialRepo.Create`（credentials）、`C01-F06 NodeRepo.Create`（nodes）完全同构。**纯复制现有模式到新 entity，不做架构推理。**

## 包含的 Function IDs

- `C01-F11` ClientRepo.Create(ctx, client) — repository / 2 点

## Contract（来自 docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md 与 catalog）

- Logical input / output：`GlobalClient` → `GlobalClient`
- Responsibility：插入全局客户端。
- Direct callee：none；Direct caller：`C09-F01` CreateClient（本切片不实现）。
- Error/debug：事件 `CLIENT_REPO_CREATE`；code `clients.repo_create_failed`。
- Required verification：SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。
- Forbidden：不改跨模块接口/共享 DTO/他人 schema/API 路由/错误码/调用图；遇此停止上报。

## 字段契约（PM freeze；PM04 owned path 内的新 schema）

实体 `internal/controller/clients` Client（package `clients`）：

```go
type Client struct {
    ID        string    // caller 提供的 opaque 内部主键
    VLESSID   string    // VLESS UUID，全局唯一协议身份（PM05 client identity）
    Name      string    // 展示名
    CreatedAt time.Time // repository 拥有，caller 不可信
    UpdatedAt time.Time // repository 拥有，caller 不可信
}
```

表 `global_clients`（`migrations/controller/clients`）：

```sql
CREATE TABLE global_clients (
    id         TEXT PRIMARY KEY,
    vless_id   TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)
```

- repository 不生成 ID/UUID，只持久化 caller 提供 的值；时间戳由 repository 在事务前一次性捕获（UTC，RFC3339Nano），与 credentials/nodes 一致。
- 唯一冲突来自 `id`（`ON CONFLICT(id) DO NOTHING` → rows==0）与 `vless_id`（UNIQUE 约束触发 SQLite 错误）；两者都归为 conflict 诊断。本切片按 credentials 模式：以 `id` 的 `ON CONFLICT DO NOTHING`+rows==0 作为主冲突判定；若 SQLite 因 `vless_id` UNIQUE 抛错，归入 failed/insert 相位（与 nodes 处理外键错的方式一致，归类为 conflict 即可，无需新 code）。

## 主要代码路径（新增，PM04 owned）

- `internal/controller/clients/types.go` — Client 实体（+ doc.go 包注释：PM04 client/binding 边界）
- `internal/controller/store/clients/repository.go` — Repository / NewRepository / Create
- `internal/controller/store/clients/repository_test.go` — 真实 SQLite 临时库测试
- `migrations/controller/clients/migrations.go` — Definitions()，version 选 `3001`，name `create_global_clients`（避开 credentials 2001、nodes 2002 已用版本号）
- `migrations/controller/clients/migrations_test.go` — 最小 migration 证明

## 必须参照的模板（逐字对齐风格，仅替换 entity）

- `internal/controller/store/credentials/repository.go`（C01-F57 Create 主模板）
- `internal/controller/store/nodes/repository.go`（C01-F06 Create，含 foreign-key/依赖校验的较新变体）
- `internal/controller/nodes/types.go`（domain entity 极简范式）
- `migrations/controller/credentials/migrations.go`（migration Definitions 范式）
- `internal/controller/store/credentials/repository_test.go`（真实 SQLite 临时库测试范式）

## 需要保持的错误/日志行为

- `WithTx` 调用**恰好一次**（callback 内完成所有 SQL）。
- 校验顺序与 credentials 一致：ctx(nil/Err) → entity(validate) → dependencies(r/db/tx nil-like)。
- diagnostic 走 `internal/contracts/errors`：`CodeInvalid` / `CodeUnavailable` / `CodeConflict` / `clients.repo_create_failed`，带 op、event、phase、client_id、（非敏感）上下文。
- 时间戳格式 `time.RFC3339Nano`；`EncryptedSecret` 式的字节克隆此处不需要（无密文字段），不要照抄无关 helper。
- 包注释：store 包描述“PM04 client/binding 持久化 seam”，**不要**把 credentials 的 “SSH credential” 文案带过来。

## 完成后如何证明行为（最小测试集，真实 SQLite 临时库）

- happy：Create 一个 client → 重开库后 Get（或直接 SELECT）能读到一致的字段与时间戳。
- 唯一约束：同 id 二次 Create → conflict 诊断（rows==0 路径）。
- vless_id UNIQUE：不同 id、相同 vless_id → conflict/failed 归类稳定。
- 无效输入（空 id/vless_id/name、前后空白）→ invalid。
- nil ctx / nil-like tx → invalid/unavailable。
- 事务性：callback 内返回 err 时不落库（用可观测手段，如注入失败 callback 或重复行触发）。
- 不做覆盖率工程；不测与 Create 无关的 Get/List/Update/Delete（后续切片）。

## 修改链路、调用关系与数据流闭环

Caller(C09-F01,未实现) → ClientRepo.Create → WithTx(单次) → INSERT global_clients ON CONFLICT(id) DO NOTHING → rows==1 返回带时间戳的 Client。本切片无 callee，不接 service/router。

## GitHub

- PM tracking issue：#38（[PM04] tracking，已 open）
- Worker issue：本切片开一个新 issue `[PM04][C01-F11] Implement ClientRepo.Create`
- PR：`zcode/pm04-c01-f11-client-repo-create` → main（**只提交，不合并**，等 Codex）

## 允许的临时变通和后续技术债

- 若 `vless_id` 的 UUID 格式校验在 repository 层处理会越界（属于 service C09-F01 的“身份唯一性检查”），则 repository 只做非空+无前后空白校验，与 credentials/nodes 一致；UUID 格式留给 C09-F01。
- migration version 3001 的最终编号待 PM00 composition 确认；若与 PM00 既定编号冲突，停止并上报。

## 不在本任务处理

- C01-F12 Get / C01-F13 Update / C01-F14 Delete / C01-F15 List（后续同模式切片）
- C01-F16..F20 Binding 相关（binding 表 `node_client_bindings` 不在本切片）
- C09 service、C02 REST adapter
- router/BuildController composition 注册（PM00 owned）
- vless_id 的 UUID 格式校验、enable/disable、quota/expiry（PM10）
