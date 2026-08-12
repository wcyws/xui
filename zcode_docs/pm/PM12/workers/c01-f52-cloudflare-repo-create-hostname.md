任务：C01-F52 — `CloudflareRepo.CreateHostname(ctx, hostname)`（stacked on C01-F51）
Worker：Zcode subagent（GLM）／PM：Zcode（PM12）
代码分支：`zcode/pm12-c01-f52-cloudflare-repo-create-hostname`（基于 `zcode/pm12-c01-f51-cloudflare-repo-list-providers`，stacked）。

## 目标

store/cloudflare 包追加 `CreateHostname`（新 Hostname entity + hostnames 表）。模式对齐 C01-F50 CreateProvider。Hostname 配置（fqdn/node/address/proxied）作 opaque payload；ProviderID 为 caller 提供的关系字段（repository 不校验 FK，callee none）。**追加 + 新 migration entry（不改 3008 dns_providers）。**

## Contract（C01-F52）

- input/output `Hostname`；callee none；caller service（不实现）；事件 `CLOUDFLARE_REPO_CREATE_HOSTNAME`；code `cloudflare.repo_create_hostname_failed`。
- 验证：SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。

## 字段契约（PM freeze）

实体 `internal/controller/certificates` 追加：

```go
type Hostname struct {
    ID         string
    ProviderID string    // 关联 dns_providers.id（caller 提供，repository 不校验 FK）
    Payload    []byte    // opaque JSON：fqdn/node/address/proxied（spec CreateHostname input）
    CreatedAt  time.Time
    UpdatedAt  time.Time
}
```

表 `hostnames`（`migrations/controller/certificates` 追加 version `3009` name `create_hostnames`，保留 3008 dns_providers entry）：

```sql
CREATE TABLE hostnames (
    id          TEXT PRIMARY KEY,
    provider_id TEXT NOT NULL,
    payload     BLOB NOT NULL CHECK (length(payload) > 0),
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
)
```

## Create 语义（参照 CreateProvider）

- `INSERT INTO hostnames (id, provider_id, payload, created_at, updated_at) VALUES (?,?,?,?,?) ON CONFLICT(id) DO NOTHING`，单次 WithTx。
- `now := time.Now().UTC()`；payload 克隆；RowsAffected==0→conflict。
- 校验：ctx==nil/Err、validate（id/provider_id 非空无前后空白、payload 非空）、r/db/tx nil-like→unavailable。**不校验 provider_id 存在**（callee none，留 service）。
- 返回 `Hostname{ID, ProviderID, Payload: <克隆>, CreatedAt: now, UpdatedAt: now}`。
- 诊断 op/event/phase/hostname_id（opaque，不输出 payload）。

## 主要代码路径

- `internal/controller/certificates/types.go` 追加 `Hostname`
- `migrations/controller/certificates/migrations.go` Definitions 追加 3009 entry（不改 3008）
- `migrations/controller/certificates/migrations_test.go` 随 3009 更新数量断言（保留 3008）
- `internal/controller/store/cloudflare/repository.go` 追加 CreateHostname（常量 `EventCloudflareRepoCreateHostname`/`Code...CreateHostnameFailed`/`operationCreateHostname`、`insertHostnameSQL`、方法 + 诊断 helper `*CreateHostname*` 命名段避开 CreateProvider/ListProviders）
- `internal/controller/store/cloudflare/repository_test.go` 追加 CreateHostname 测试

## 测试要求（最小集，真实 SQLite 临时库）

- Create 一条 → 重开库后读回字段/payload/时间戳一致
- 同 id 二次 → Conflict
- invalid（空 id/provider_id、空 payload）→ invalid
- nil ctx → invalid；nil/typed-nil tx → unavailable
- 事务失败不落库

## 边界
- 只追加 types.go(Hostname) + migrations.go(3009 entry) + migrations_test.go(数量断言) + store/cloudflare/repository.go(CreateHostname 段) + repository_test.go。**不改** CreateProvider/ListProviders 与 3008 entry。
- 不校验 provider_id 存在性（技术债，留 service）。
- stacked：PR base 为 `zcode/pm12-c01-f51-cloudflare-repo-list-providers`。
